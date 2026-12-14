package sqlite

import (
	"encoding/json"

	"github.com/celsiainternet/elvis/et"
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* normalizeResult: Reemplaza cada fila de una sola columna `result` (texto JSON en SQLite) por su objeto;
* las filas que no se pueden decodificar quedan como están.
* @param items et.Items
* @return et.Items
**/
func normalizeResult(items et.Items) et.Items {
	for i, item := range items.Result {
		if len(item) != 1 {
			continue
		}

		var raw []byte
		switch v := item["result"].(type) {
		case string:
			raw = []byte(v)
		case []byte:
			raw = v
		default:
			continue
		}

		var result et.Json
		if err := json.Unmarshal(raw, &result); err == nil {
			items.Result[i] = result
		}
	}

	return items
}

/**
* selectTypes: Devuelve el tipo de dato de cada columna proyectada por nombre de salida (las columnas del
* primer from si no hay selects).
* @param ql *jdb.Ql
* @return map[string]jdb.TypeData
**/
func selectTypes(ql *jdb.Ql) map[string]jdb.TypeData {
	result := map[string]jdb.TypeData{}
	add := func(field *jdb.Field) {
		name := field.As
		if name == "" {
			name = field.Name
		}
		result[name] = field.TypeData
	}

	if len(ql.Selects) == 0 && len(ql.Froms.Froms) > 0 {
		for _, field := range ql.Froms.Froms[0].GetColumnsFields() {
			add(field)
		}
		return result
	}

	for _, sel := range ql.Selects {
		switch v := sel.(type) {
		case *jdb.Field:
			add(v)
		case jdb.Field:
			add(&v)
		}
	}

	return result
}

/**
* normalizeColumns: Convierte en cada fila los booleanos (0/1) a bool y las columnas JSON de texto a objeto,
* como llegan desde postgres.
* @param items et.Items, types map[string]jdb.TypeData
* @return et.Items
**/
func normalizeColumns(items et.Items, types map[string]jdb.TypeData) et.Items {
	for _, item := range items.Result {
		for name, tp := range types {
			val, ok := item[name]
			if !ok || val == nil {
				continue
			}

			switch tp {
			case jdb.TypeDataCheckbox:
				item[name] = toInt(val) == 1
			case jdb.TypeDataObject, jdb.TypeDataMultiSelect, jdb.TypeDataGeometry:
				str, ok := val.(string)
				if !ok {
					continue
				}
				var parsed interface{}
				if err := json.Unmarshal([]byte(str), &parsed); err == nil {
					item[name] = parsed
				}
			}
		}
	}

	return items
}
