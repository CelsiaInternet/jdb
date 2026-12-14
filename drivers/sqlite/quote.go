package sqlite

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
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* jsonPathKeys: Devuelve el literal de ruta JSON '$."a"."b"' de las llaves de un campo con Path; quita las `"`
* y duplica las `'` de cada llave.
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
* quoteIdent: Devuelve el identificador entre comillas dobles, duplicando las internas (SQLite reserva palabras como index u order).
* @param name string
* @return string
**/
func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

/**
* jsonPath: Devuelve el literal de ruta JSON '$."key"' de una clave de primer nivel; quita las `"` y duplica las `'`.
* @param key string
* @return string
**/
func jsonPath(key string) string {
	key = strings.ReplaceAll(key, `"`, ``)
	key = strings.ReplaceAll(key, `'`, `''`)
	return strs.Format(`'$."%s"'`, key)
}

/**
* quote: Renderiza un valor Go como literal SQLite (texto con `'` duplicadas, bool como 1/0, bytes como X'..', JSON como texto);
* las agregaciones y los jdb.Value de tipo Field/Agregation/Calc salen como expresión SQL cruda.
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
		return fmt.Sprintf(format, v.Format("2006-01-02 15:04:05"))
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
		return fmt.Sprintf("X'%s'", hex.EncodeToString(v))
	case nil:
		return "NULL"
	default:
		return quoteOther(val)
	}
}

/**
* quoteOther: Literal para un tipo que quote no contempla (tipos propios, punteros, structs): nunca devuelve el
* valor crudo. Tipos con base string, numero o bool se tratan como su base; el resto se serializa a JSON y se
* escapa como texto.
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
* quoteValue: Renderiza un jdb.Value: un Field como columna, una Agregation como expresión, un Calc como SQL crudo
* (sin escapar) y cualquier otro como literal con quote.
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
* argValue: Devuelve el valor que se pasa como argumento ligado: los escalares tal cual y el resto como texto JSON (nil si falla).
* @param val interface{}
* @return any
**/
func argValue(val interface{}) any {
	switch v := val.(type) {
	case nil, string, bool, []byte, time.Time,
		int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return v
	case et.Json:
		return v.ToString()
	default:
		bt, err := json.Marshal(v)
		if err != nil {
			logs.Errorf("argValue", "type:%v, value:%v, error marshalling: %v", reflect.TypeOf(v), v, err)
			return nil
		}
		return string(bt)
	}
}

/**
* jsonArg: Codifica el valor como JSON (fechas en RFC3339Nano) para ligarlo dentro de json(?N) y conservar su tipo; "null" si falla.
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
