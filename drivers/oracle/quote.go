package oracle

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/logs"
	"github.com/celsiainternet/elvis/strs"
	"github.com/celsiainternet/jdb/jdb"
	goOra "github.com/sijms/go-ora/v2"
)

/**
* jsonPathKeys: Literal de ruta JSON '$."a"."b"' para las llaves de un campo con Path; quita las " y duplica las '.
* @param keys []string
* @return string
**/
func jsonPathKeys(keys []string) string {
	parts := make([]string, len(keys))
	for i, key := range keys {
		key = strings.ReplaceAll(key, `"`, ``)
		key = strings.ReplaceAll(key, `'`, `''`)
		parts[i] = strs.Format(`"%s"`, key)
	}
	return strs.Format(`'$.%s'`, strings.Join(parts, "."))
}

/**
* quoteIdent: Identificador entre comillas dobles (duplica las " internas); sin ellas Oracle pasa todo a mayúsculas
* y rechaza nombres que empiezan por "_" (como _id o _data).
* @param name string
* @return string
**/
func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

/**
* jsonPath: Literal de ruta JSON '$."key"' para una clave de primer nivel; quita las " y duplica las '.
* @param key string
* @return string
**/
func jsonPath(key string) string {
	key = strings.ReplaceAll(key, `"`, ``)
	key = strings.ReplaceAll(key, `'`, `''`)
	return strs.Format(`'$."%s"'`, key)
}

/**
* quote: Renderiza un valor Go como literal Oracle (texto con ' duplicada, bool como 1/0, TIMESTAMP, JSON como texto, bytes con HEXTORAW);
* los jdb.Value de tipo Field/Agregation/Calc y las jdb.Agregation salen como expresión SQL cruda. Los tipos no contemplados van a quoteOther.
* @param val interface{}
* @return any
**/
func quote(val interface{}) any {
	format := `'%s'`
	switch v := val.(type) {
	case string:
		return fmt.Sprintf(format, strings.ReplaceAll(v, `'`, `''`))
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return v
	case bool:
		if v {
			return 1
		}
		return 0
	case time.Time:
		return fmt.Sprintf(`TIMESTAMP '%s'`, v.Format("2006-01-02 15:04:05"))
	case jdb.Value:
		return quoteValue(v)
	case *jdb.Value:
		return quoteValue(*v)
	case et.Json:
		return quote(v.ToString())
	case jdb.Agregation:
		return aliasAsAgregation(&v)
	case *jdb.Agregation:
		return aliasAsAgregation(v)
	case map[string]interface{}:
		return quote(et.Json(v).ToString())
	case []string, []int, []int8, []int16, []int32, []int64, []uint, []uint16, []uint32, []uint64, []float32, []float64, []et.Json, []interface{}, []map[string]interface{}:
		bt, err := json.Marshal(v)
		if err != nil {
			logs.Errorf("Quote", "type:%v, value:%v, error marshalling array: %v", reflect.TypeOf(v), v, err)
			return `'[]'`
		}
		return quote(string(bt))
	case []uint8:
		return fmt.Sprintf("HEXTORAW('%s')", hex.EncodeToString(v))
	case nil:
		return "NULL"
	default:
		return quoteOther(val)
	}
}

/**
* quoteOther: Literal para un tipo que quote no contempla (tipos propios, punteros, structs); nunca devuelve el valor crudo.
* Los tipos con base string, número o bool se tratan como su base; el resto se serializa a JSON y se escapa como texto.
* @param val interface{}
* @return any
**/
func quoteOther(val interface{}) any {
	rv := reflect.ValueOf(val)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return quote(nil)
		}
		return quote(rv.Elem().Interface())
	case reflect.String:
		return quote(rv.String())
	case reflect.Bool:
		return quote(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint()
	case reflect.Float32, reflect.Float64:
		return rv.Float()
	}

	bt, err := json.Marshal(val)
	if err != nil {
		logs.Errorf("Quote", "type:%v, value:%v, error marshalling: %v", reflect.TypeOf(val), val, err)
		return quote(fmt.Sprintf("%v", val))
	}

	return quote(string(bt))
}

/**
* quoteValue: Renderiza un jdb.Value: un Field como campo, una Agregation como agregación, un Calc como SQL crudo
* (nunca pases ahí datos del usuario) y lo demás como literal.
* @param v jdb.Value
* @return any
**/
func quoteValue(v jdb.Value) any {
	switch v.Type {
	case jdb.ValueTypeField:
		switch f := v.Value.(type) {
		case *jdb.Field:
			return asField(*f)
		case jdb.Field:
			return asField(f)
		default:
			return quote(v.Value)
		}
	case jdb.ValueTypeAgregation:
		switch a := v.Value.(type) {
		case *jdb.Agregation:
			return asAgregation(a)
		case jdb.Agregation:
			return asAgregation(&a)
		default:
			return quote(v.Value)
		}
	case jdb.ValueTypeCalc:
		return fmt.Sprintf(`%v`, v.Value)
	default:
		return quote(v.Value)
	}
}

/**
* dateLayouts: formatos de texto que se aceptan para columnas TIMESTAMP (el primero es el de elvis/timezone).
**/
var dateLayouts = []string{"2006/01/02 15:04:05", time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"}

/**
* argValue: Valor que se liga en INSERT/UPDATE según el tipo de la columna: booleanos como 1/0, fechas en texto como time.Time,
* JSON y texto largo como CLOB; los tipos no simples se codifican como JSON.
* @param typeData jdb.TypeData, val interface{}
* @return any
**/
func argValue(typeData jdb.TypeData, val interface{}) any {
	if val == nil {
		return nil
	}

	switch typeData {
	case jdb.TypeDataCheckbox:
		switch v := val.(type) {
		case bool:
			if v {
				return 1
			}
			return 0
		}
	case jdb.TypeDataDateTime:
		if str, ok := val.(string); ok {
			for _, layout := range dateLayouts {
				if t, err := time.Parse(layout, str); err == nil {
					return t
				}
			}
		}
	case jdb.TypeDataObject, jdb.TypeDataMultiSelect, jdb.TypeDataGeometry:
		if str, ok := val.(string); ok {
			return goOra.Clob{String: str, Valid: true}
		}
		return goOra.Clob{String: jsonArg(val), Valid: true}
	case jdb.TypeDataMemo, jdb.TypeDataFullText, jdb.TypeDataFilesMedia, jdb.TypeDataUrl, jdb.TypeDataAddress:
		if str, ok := val.(string); ok {
			return goOra.Clob{String: str, Valid: true}
		}
	}

	switch v := val.(type) {
	case string, []byte, time.Time,
		int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return v
	case bool:
		if v {
			return 1
		}
		return 0
	default:
		return jsonArg(v)
	}
}

/**
* jsonArg: Valor codificado como JSON (time.Time en RFC3339Nano); "null" si no se puede codificar.
* @param val interface{}
* @return string
**/
func jsonArg(val interface{}) string {
	if v, ok := val.(time.Time); ok {
		val = v.Format(time.RFC3339Nano)
	}

	bt, err := json.Marshal(val)
	if err != nil {
		logs.Errorf("jsonArg", "type:%v, value:%v, error marshalling: %v", reflect.TypeOf(val), val, err)
		return "null"
	}

	return string(bt)
}
