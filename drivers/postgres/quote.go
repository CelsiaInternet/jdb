package postgres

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
* quote: Literal SQL de un valor Go: texto entre comillas simples con ' duplicada, numeros y booleanos tal cual, NULL,
* bytea '\x…', JSON y slices serializados como texto; jdb.Value y jdb.Agregation pasan a quoteValue/quoteAgregation
* (campos, agregaciones y CALC salen como SQL crudo). Otros tipos van por quoteOther.
* @param val interface{}
* @return any
**/
func quote(val interface{}) any {
	format := `'%s'`
	switch v := val.(type) {
	case string:
		v = EscapeJSON(v)
		return fmt.Sprintf(format, v)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return v
	case bool:
		return v
	case time.Time:
		return fmt.Sprintf(format, v.Format("2006-01-02 15:04:05"))
	case jdb.Value:
		return quoteValue(v)
	case *jdb.Value:
		return quoteValue(*v)
	case et.Json:
		// Como texto, para escapar sus comillas: un JSON con un apóstrofo cerraba el literal
		return quote(v.ToString())
	case jdb.Agregation:
		return quoteAgregation(v)
	case *jdb.Agregation:
		return quoteAgregation(*v)
	case map[string]interface{}:
		return quote(et.Json(v).ToString())
	case []string, []int, []int8, []int16, []int32, []int64, []uint, []uint16, []uint32, []uint64, []float32, []float64, []et.Json, []interface{}, []map[string]interface{}:
		bt, err := json.Marshal(v)
		if err != nil {
			logs.Errorf("Quote", "type:%v, value:%v, error marshalling array: %v", reflect.TypeOf(v), v, err)
			return strs.Format(format, `[]`)
		}
		return quote(string(bt))
	case []uint8:
		b := []byte(val.([]uint8))
		return fmt.Sprintf("'\\x%s'", hex.EncodeToString(b))
	case nil:
		return fmt.Sprintf(`%s`, "NULL")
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
* quoteValue: Renderiza un jdb.Value segun su tipo: un campo con asField, una agregacion con asAgregation, un CALC
* como SQL crudo (sin escapar) y el resto como literal con quote.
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
	case jdb.ValueTypeString,
		jdb.ValueTypeNumber,
		jdb.ValueTypeDateTime,
		jdb.ValueTypeBoolean,
		jdb.ValueTypeJson,
		jdb.ValueTypeJsonArray,
		jdb.ValueTypeArray,
		jdb.ValueTypeBinary,
		jdb.ValueTypeNull:
		return quote(v.Value)
	default:
		logs.Errorf("Quote", "unhandled jdb.ValueType:%v value:%v", v.Type, v.Value)
		return quote(v.Value)
	}
}

/**
* quoteAgregation: SUM/COUNT/AVG/MIN/MAX(valor) con su alias (quoteAlias) o EXTRACT(… FROM valor); el valor y los
* comandos VALUE/CALC se escriben crudos, sin escapar.
* @param a jdb.Agregation
* @return any
**/
func quoteAgregation(a jdb.Agregation) any {
	switch a.Agregation {
	case jdb.AgregationSum:
		if a.As != "" {
			return fmt.Sprintf(`SUM(%v) AS %s`, a.Value, quoteAlias(a.As))
		}
		return fmt.Sprintf(`SUM(%v)`, a.Value)
	case jdb.AgregationCount:
		if a.As != "" {
			return fmt.Sprintf(`COUNT(%v) AS %s`, a.Value, quoteAlias(a.As))
		}
		return fmt.Sprintf(`COUNT(%v)`, a.Value)
	case jdb.AgregationAvg:
		if a.As != "" {
			return fmt.Sprintf(`AVG(%v) AS %s`, a.Value, quoteAlias(a.As))
		}
		return fmt.Sprintf(`AVG(%v)`, a.Value)
	case jdb.AgregationMin:
		if a.As != "" {
			return fmt.Sprintf(`MIN(%v) AS %s`, a.Value, quoteAlias(a.As))
		}
		return fmt.Sprintf(`MIN(%v)`, a.Value)
	case jdb.AgregationMax:
		if a.As != "" {
			return fmt.Sprintf(`MAX(%v) AS %s`, a.Value, quoteAlias(a.As))
		}
		return fmt.Sprintf(`MAX(%v)`, a.Value)
	case jdb.CommandValue:
		return fmt.Sprintf(`%v`, a.Value)
	case jdb.CommandCalc:
		return fmt.Sprintf(`%v`, a.Value)
	case jdb.CommandExtractYear:
		return fmt.Sprintf(`EXTRACT(YEAR FROM %v)`, a.Value)
	case jdb.CommandExtractMonth:
		return fmt.Sprintf(`EXTRACT(MONTH FROM %v)`, a.Value)
	case jdb.CommandExtractDay:
		return fmt.Sprintf(`EXTRACT(DAY FROM %v)`, a.Value)
	case jdb.CommandExtractHour:
		return fmt.Sprintf(`EXTRACT(HOUR FROM %v)`, a.Value)
	case jdb.CommandExtractMinute:
		return fmt.Sprintf(`EXTRACT(MINUTE FROM %v)`, a.Value)
	case jdb.CommandExtractSecond:
		return fmt.Sprintf(`EXTRACT(SECOND FROM %v)`, a.Value)
	default:
		logs.Errorf("Quote", "unhandled jdb.Agregation:%v value:%v", a.Agregation, a.Value)
		return fmt.Sprintf(`%v`, a.Value)
	}
}

/**
* JsonQuote: Literal SQL con el valor serializado como JSON ('"texto"', '5', '{"a":1}'), con la comilla simple
* escapada en todas las ramas; nil da NULL.
* @param val interface{}
* @return interface{}
**/
func JsonQuote(val interface{}) interface{} {
	switch v := val.(type) {
	case nil:
		return "NULL"
	case time.Time:
		return quote(v.Format("2006-01-02 15:04:05"))
	case []uint8:
		return quote(string(v))
	case et.Json:
		return quote(v.ToString())
	case map[string]interface{}:
		return quote(et.Json(v).ToString())
	}

	bt, err := json.Marshal(val)
	if err != nil {
		logs.Errorf("JsonQuote", "type:%v, value:%v, error marshalling: %v", reflect.TypeOf(val), val, err)
		return quote(fmt.Sprintf("%v", val))
	}

	return quote(string(bt))
}

/**
* quoteIdent: Identificador entre comillas dobles, con la comilla doble duplicada.
* @param name string
* @return string
**/
func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

/**
* quoteAlias: Alias de un select o agregacion entre comillas dobles. Se pasa a minusculas para conservar la llave
* que Postgres devolvia cuando el alias iba sin comillas (los identificadores sin comillas se pliegan a minusculas).
* @param alias string
* @return string
**/
func quoteAlias(alias string) string {
	return quoteName(alias)
}

/**
* quoteName: Nombre de schema, tabla, columna, indice o restriccion entre comillas dobles y con las letras A-Z en
* minusculas: Postgres plegaba asi esos nombres cuando iban sin comillas (solo ASCII), de modo que la tabla, las
* columnas y los indices siguen siendo los mismos.
* @param name string
* @return string
**/
func quoteName(name string) string {
	folded := strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, name)

	return quoteIdent(folded)
}

/**
* quoteTable: Nombre calificado "schema"."tabla" (cada parte con quoteName); sin schema, solo la tabla.
* @param schema, table string
* @return string
**/
func quoteTable(schema, table string) string {
	if schema == "" {
		return quoteName(table)
	}

	return quoteName(schema) + "." + quoteName(table)
}

/**
* jsonPath: Literal de ruta JSON para #>> ('{"a","b"}'): cada llave entre comillas dobles, con " y \ escapados, y el
* literal entero escapado con quote. Postgres lo acepta con cualquier caracter en la llave y lo lee igual que
* '{a,b}', asi que los indices de expresion existentes siguen sirviendo.
* @param keys ...string
* @return string
**/
func jsonPath(keys ...string) string {
	parts := make([]string, len(keys))
	for i, key := range keys {
		key = strings.ReplaceAll(key, `\`, `\\`)
		key = strings.ReplaceAll(key, `"`, `\"`)
		parts[i] = `"` + key + `"`
	}

	path := "{" + strings.Join(parts, ",") + "}"
	return fmt.Sprintf(`%v`, quote(path))
}

/**
* EscapeJSON: Duplica la comilla simple para poner el texto dentro de un literal SQL; no escapa nada mas.
* @param val string
* @return string
**/
func EscapeJSON(val string) string {
	val = strings.ReplaceAll(val, `'`, `''`)
	return val
}

/**
* Normalize: Recorre mapas y slices y reemplaza cada texto de un mapa que sea JSON valido (objeto, arreglo, numero,
* booleano) por su valor decodificado; modifica el valor recibido y lo devuelve.
* @param v any
* @return any
**/
func Normalize(v any) any {
	switch x := v.(type) {

	case map[string]any:
		for k, val := range x {
			x[k] = Normalize(val)

			if s, ok := x[k].(string); ok {
				var j any

				if json.Unmarshal([]byte(s), &j) == nil {
					x[k] = j
				}
			}
		}

	case []any:
		for i, val := range x {
			x[i] = Normalize(val)
		}
	}

	return v
}
