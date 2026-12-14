package jdb

import (
	"fmt"
	"strings"

	"github.com/celsiainternet/elvis/et"
)

var (
	QUERY_MAX_LIMIT = 100
)

/**
* SetQueryLimit: Cambia QUERY_MAX_LIMIT (tope y default de rows en RunQuery) para todo el proceso y devuelve el valor nuevo.
* @param max int
* @return int
**/
func SetQueryLimit(max int) int {
	QUERY_MAX_LIMIT = max
	return QUERY_MAX_LIMIT
}

/**
* RunQuery: Ejecuta una consulta JSON (join, wheres, search, selects, order_by, page, rows) sobre model y devuelve la pagina
* con el total. rows ausente o mayor que QUERY_MAX_LIMIT usa QUERY_MAX_LIMIT; ya no lee limit. Ver queryWhere.
* @param model *Model, query et.Json, rollups ...*Rollup
* @return et.List, error
**/
func RunQuery(model *Model, query et.Json, rollups ...*Rollup) (et.List, error) {
	if model == nil {
		return et.List{}, fmt.Errorf(MSG_MODEL_REQUIRED)
	}

	ql := From(model).AddRollups(rollups...)
	var err error

	ql, err = queryJoin(ql, query)
	if err != nil {
		return et.List{}, err
	}

	ql, err = queryWhere(model, ql, query.ArrayJson("wheres"))
	if err != nil {
		return et.List{}, err
	}

	// search: texto libre sobre los campos de busqueda del modelo (DefineSearch), una condicion por palabra.
	search := query.Str("search")
	ql = ql.WhereSearch(search)

	ql, err = querySelect(ql, query.ArrayStr("selects"))
	if err != nil {
		return et.List{}, err
	}

	ql, err = queryOrderBy(model, ql, query.Json("order_by"))
	if err != nil {
		return et.List{}, err
	}

	page := query.Int("page")
	if page < 1 {
		page = 1
	}

	rows := query.Int("rows")
	if rows < 1 {
		rows = QUERY_MAX_LIMIT
	} else if rows > QUERY_MAX_LIMIT {
		rows = QUERY_MAX_LIMIT
	}

	return ql.List(page, rows)
}

/**
* whereElement: Primer campo, operador y valor de un objeto { campo: { operador: valor } } (orden de mapa: no determinista si hay varios).
* @param where et.Json
* @return string, interface{}, interface{}
**/
func whereElement(where et.Json) (field string, operator interface{}, value interface{}) {
	for column := range where {
		field = column
		w := where.Json(column)
		for op, val := range w {
			operator = op
			value = val
			break
		}
		break
	}

	return
}

/**
* queryJoin: Aplica los join, left_join, right_join y full_join de RunQuery. Hoy todos van como Join (INNER), y un nombre
* que no es un from ya presente se ignora.
* @param ql *Ql, joins et.Json
* @return *Ql, error
**/
func queryJoin(ql *Ql, joins et.Json) (*Ql, error) {
	for _, kind := range []string{"join", "left_join", "right_join", "full_join"} {
		joins := joins.ArrayJson(kind)
		for _, join := range joins {
			for withName := range join {
				field, operator, value := whereElement(join.Json(withName))
				ql = ql.Join(withName, field, operator, value)
			}
		}
	}

	return ql, nil
}

/**
* queryWhere: Aplica la lista wheres de RunQuery ({campo: {op: v}}, {and|or: {...}}, concat). Una llave que no es campo se omite
* (sin error); un campo oculto da MSG_QUERY_HIDDEN_FIELD. Operadores no soportados (between, notIn) se ignoran.
* @param model *Model, ql *Ql, wheres []et.Json
* @return *Ql, error
**/
func queryWhere(model *Model, ql *Ql, wheres []et.Json) (*Ql, error) {
	var applyOperators func(operators et.Json)
	// hiddenErr: primera condicion sobre un campo oculto; corta el where y la consulta devuelve el error.
	var hiddenErr error

	// open: Abre la condicion de column con su conector (where, and, or) y aplica sus operadores. column es un campo
	// del modelo o concat ({ "fields": [...], "like": "%texto%" }: los campos unidos con un espacio). Lo que no se
	// reconoce se omite entero: sus operadores no deben caer sobre la condicion anterior.
	open := func(connector, column string, operators et.Json) bool {
		if hiddenErr != nil {
			return true
		}

		var fld interface{} = column
		if strings.EqualFold(column, "concat") {
			fields := []*Field{}
			for _, name := range operators.ArrayStr("fields") {
				if field := ql.getField(name); field != nil {
					if field.Hidden {
						hiddenErr = fmt.Errorf(MSG_QUERY_HIDDEN_FIELD, name)
						return true
					}
					fields = append(fields, field)
				}
			}
			if len(fields) == 0 {
				return false
			}
			fld = NewConcat(fields...)
			rest := et.Json{}
			for operator, value := range operators {
				if operator != "fields" {
					rest[operator] = value
				}
			}
			operators = rest
		} else if field := model.GetField(column); field == nil {
			return false
		} else if field.Hidden {
			hiddenErr = fmt.Errorf(MSG_QUERY_HIDDEN_FIELD, column)
			return true
		}

		if connector == "or" {
			ql = ql.Or(fld)
		} else {
			ql = ql.Where(fld)
		}
		applyOperators(operators)
		return true
	}

	applyWhere := func(where et.Json) {
		for column := range where {
			connector := strings.ToLower(column)
			if connector != "and" && connector != "or" {
				open("where", column, where.Json(column))
				continue
			}

			// { "and": { campo: {...} } } u { "or": ... }: la primera condicion reconocida
			group := where.Json(column)
			for inner := range group {
				if open(connector, inner, group.Json(inner)) {
					break
				}
			}
		}
	}

	applyOperators = func(operators et.Json) {
		for operator, value := range operators {
			switch operator {
			case "eq":
				ql = ql.Eq(value)
			case "neg":
				ql = ql.Neg(value)
			case "in":
				values, ok := value.([]interface{})
				if !ok {
					continue
				}
				ql = ql.In(values...)
			case "like":
				ql = ql.Like(value)
			case "search":
				ql = ql.Search(value)
			case "more":
				ql = ql.More(value)
			case "less":
				ql = ql.Less(value)
			case "moreEq":
				ql = ql.MoreEq(value)
			case "lessEq":
				ql = ql.LessEq(value)
			case "isNull":
				ql = ql.IsNull()
			case "notNull":
				ql = ql.NotNull()
			default:
				continue
			}
		}
	}

	for _, where := range wheres {
		applyWhere(where)
		if hiddenErr != nil {
			return nil, hiddenErr
		}
	}

	return ql, nil
}

/**
* querySelect: Aplica los selects de RunQuery; los campos ocultos y los nombres desconocidos se ignoran.
* @param ql *Ql, selects []string
* @return *Ql, error
**/
func querySelect(ql *Ql, selects []string) (*Ql, error) {
	for _, s := range selects {
		if ql.isHiddenName(s) {
			continue
		}
		ql = ql.Select(s)
	}

	return ql, nil
}

/**
* queryOrderBy: Aplica el order_by (asc, desc) de RunQuery; una columna desconocida u oculta da MSG_QUERY_COLUMN_NOT_VALID.
* @param model *Model, ql *Ql, orderBy et.Json
* @return *Ql, error
**/
func queryOrderBy(model *Model, ql *Ql, orderBy et.Json) (*Ql, error) {
	for _, direction := range []string{"asc", "desc"} {
		columns := orderBy.ArrayStr(direction)
		if len(columns) == 0 {
			continue
		}

		for _, column := range columns {
			if model.GetField(column) == nil || ql.isHiddenName(column) {
				return nil, fmt.Errorf(MSG_QUERY_COLUMN_NOT_VALID, column)
			}
		}

		if direction == "asc" {
			ql = ql.OrderByAsc(columns...)
		} else {
			ql = ql.OrderByDesc(columns...)
		}
	}

	return ql, nil
}
