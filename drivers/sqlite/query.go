package sqlite

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/strs"
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* Exists: Ejecuta `SELECT EXISTS (SELECT 1 FROM ... JOIN ... WHERE ...)` y devuelve si hay alguna fila.
* @param ql *jdb.Ql
* @return bool, error
**/
func (s *Params) Exists(ql *jdb.Ql) (bool, error) {
	ql.Sql = ""
	ql.Sql = strs.Append(ql.Sql, "SELECT 1", "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlFrom(ql.Froms), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlJoin(ql.Joins), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlWhere(ql.QlWhere), "\n")
	ql.Sql = strs.Format(`SELECT EXISTS (%s) AS "exists";`, ql.Sql)

	if ql.IsDebug {
		console.Debug(ql.Sql)
	}

	items, err := jdb.QueryTx(s.jdb, ql.Tx(), ql.Sql)
	if err != nil {
		return false, err
	}

	if items.Count == 0 {
		return false, nil
	}

	return toInt(items.Result[0]["exists"]) == 1, nil
}

/**
* Count: Ejecuta `SELECT COUNT(*)` con el from, los joins y el where de la consulta y devuelve el total.
* @param ql *jdb.Ql
* @return int, error
**/
func (s *Params) Count(ql *jdb.Ql) (int, error) {
	ql.Sql = ""
	ql.Sql = strs.Append(ql.Sql, `SELECT COUNT(*) AS "count"`, "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlFrom(ql.Froms), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlJoin(ql.Joins), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlWhere(ql.QlWhere), "\n")
	ql.Sql = strs.Format(`%s;`, ql.Sql)

	if ql.IsDebug {
		console.Debug(ql.Sql)
	}

	items, err := jdb.QueryTx(s.jdb, ql.Tx(), ql.Sql)
	if err != nil {
		return 0, err
	}

	if items.Count == 0 {
		return 0, nil
	}

	return toInt(items.Result[0]["count"]), nil
}

/**
* toInt: Convierte a int un valor numérico, booleano (1/0) o su texto; 0 si no se puede.
* @param val interface{}
* @return int
**/
func toInt(val interface{}) int {
	switch v := val.(type) {
	case int64:
		return int(v)
	case int:
		return v
	case float64:
		return int(v)
	case bool:
		if v {
			return 1
		}
		return 0
	default:
		var result int
		fmt.Sscan(fmt.Sprint(v), &result)
		return result
	}
}

/**
* sqlSelect: Arma la cláusula SELECT: columnas sueltas o un objeto JSON `result` según TypeSelect; sin selects
* usa las columnas por defecto (sin las ocultas). "" si no hay from.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlSelect(ql *jdb.Ql) string {
	if len(ql.Froms.Froms) == 0 {
		return ""
	}

	selects := []interface{}{}
	if len(ql.Selects) == 0 {
		// Sin select explicito: todas menos las ocultas (DefineHidden, Ql.Hidden)
		fields := ql.DefaultFields()
		for _, field := range fields {
			selects = append(selects, field)
		}
	} else {
		selects = ql.Selects
	}

	var result string
	if ql.TypeSelect == jdb.Select {
		result = s.sqlColumns(selects)
	} else {
		result = s.sqlAtributes(selects)
	}

	result = strs.Append("\nSELECT", result, "\n")

	return result
}

/**
* asField: Renderiza un campo como SQL: columna `alias."col"`, ruta JSON con `->> '$."a"."b"'` y atributo como
* `COALESCE(source ->> '$."attr"', default)`; "" para otros tipos de columna.
* @param field jdb.Field
* @return string
**/
func asField(field jdb.Field) string {
	tableAlias := ""
	if field.Model != nil {
		tableAlias = field.Model.As
	}

	if len(field.Path) > 0 {
		// Ruta JSON dentro de la columna: ->> devuelve el valor con su tipo (texto, numero o booleano).
		column := strs.Append(tableAlias, quoteIdent(field.Name), ".")
		return strs.Format(`%s ->> %s`, column, jsonPathKeys(field.Path))
	}

	if field.TypeColumn == jdb.TpColumn {
		return strs.Append(tableAlias, quoteIdent(field.Name), ".")
	} else if field.TypeColumn == jdb.TpAtribute && field.Model != nil && field.Model.SourceField != nil {
		source := strs.Append(tableAlias, quoteIdent(field.Model.SourceField.Name), ".")
		result := strs.Format(`%s ->> %s`, source, jsonPath(field.Name))
		return strs.Format(`COALESCE(%s, %v)`, result, quote(field.Default))
	}

	return ""
}

/**
* aliasAsField: Renderiza el campo con asField y agrega `AS "alias"` cuando el alias difiere del nombre.
* @param field jdb.Field
* @return string
**/
func aliasAsField(field jdb.Field) string {
	result := asField(field)
	alias := field.As
	if alias == "" {
		alias = field.Name
	}
	if field.Name == alias {
		return result
	}

	return strs.Append(result, quoteIdent(alias), " AS ")
}

/**
* jsonExpr: Adapta una expresión SQL para json_object/json_set conservando el tipo JSON: los booleanos (0/1)
* salen como true/false y las columnas JSON como objeto, no como texto.
* @param expr string, typeData jdb.TypeData
* @return string
**/
func jsonExpr(expr string, typeData jdb.TypeData) string {
	switch typeData {
	case jdb.TypeDataCheckbox:
		return strs.Format(`json(CASE WHEN %s IS NULL THEN 'null' WHEN %s THEN 'true' ELSE 'false' END)`, expr, expr)
	case jdb.TypeDataObject, jdb.TypeDataMultiSelect, jdb.TypeDataGeometry:
		return strs.Format(`json(COALESCE(%s, 'null'))`, expr)
	default:
		return expr
	}
}

/**
* jsonBuild: Arma un json_object con los pares; si hay source, los fija con json_set sobre `COALESCE(source, '{}')`
* (como `source || jsonb_build_object(...)` en postgres).
* @param source string, pairs []string
* @return string
**/
func jsonBuild(source string, pairs []string) string {
	if source == "" {
		return strs.Format("json_object(%s)", strings.Join(pairs, ",\n"))
	}

	source = strs.Format(`COALESCE(%s, '{}')`, source)
	if len(pairs) == 0 {
		return strs.Format(`json(%s)`, source)
	}

	return strs.Format("json_set(%s,\n%s)", source, strings.Join(pairs, ",\n"))
}

/**
* jsonPair: Devuelve el par `clave, expresión` para jsonBuild; con source la clave va como ruta '$."key"', si no como literal.
* @param key string, expr string, withSource bool
* @return string
**/
func jsonPair(key, expr string, withSource bool) string {
	if withSource {
		return strs.Format(`%s, %s`, jsonPath(key), expr)
	}

	return strs.Format(`%v, %s`, quote(key), expr)
}

/**
* agregationValue: Renderiza el operando de una agregación: un campo con asField, otro valor con quote y un string
* como SQL crudo (sin escapar: nunca le pases entrada del usuario).
* @param val interface{}
* @return string
**/
func agregationValue(val interface{}) string {
	switch v := val.(type) {
	case *jdb.Field:
		return asField(*v)
	case jdb.Field:
		return asField(v)
	case string:
		return v
	default:
		return fmt.Sprintf(`%v`, quote(v))
	}
}

/**
* agregationName: Devuelve el nombre de la agregación o extracción (SUM, COUNT, YEAR, ...), usado como clave por defecto; "" si no la conoce.
* @param agg *jdb.Agregation
* @return string
**/
func agregationName(agg *jdb.Agregation) string {
	switch agg.Agregation {
	case jdb.AgregationSum:
		return "SUM"
	case jdb.AgregationCount:
		return "COUNT"
	case jdb.AgregationAvg:
		return "AVG"
	case jdb.AgregationMin:
		return "MIN"
	case jdb.AgregationMax:
		return "MAX"
	case jdb.CommandExtractYear:
		return "YEAR"
	case jdb.CommandExtractMonth:
		return "MONTH"
	case jdb.CommandExtractDay:
		return "DAY"
	case jdb.CommandExtractHour:
		return "HOUR"
	case jdb.CommandExtractMinute:
		return "MINUTE"
	case jdb.CommandExtractSecond:
		return "SECOND"
	default:
		return ""
	}
}

/**
* asAgregation: Renderiza la agregación (SUM, COUNT, AVG, MIN, MAX) o la extracción de fecha con
* `CAST(strftime(...) AS INTEGER)` (SQLite no tiene EXTRACT); otra devuelve el operando.
* @param agg *jdb.Agregation
* @return string
**/
func asAgregation(agg *jdb.Agregation) string {
	val := agregationValue(agg.Value)
	extract := func(format string) string {
		return strs.Format(`CAST(strftime('%s', %s) AS INTEGER)`, format, val)
	}

	switch agg.Agregation {
	case jdb.AgregationSum:
		return strs.Format(`SUM(%s)`, val)
	case jdb.AgregationCount:
		return strs.Format(`COUNT(%s)`, val)
	case jdb.AgregationAvg:
		return strs.Format(`AVG(%s)`, val)
	case jdb.AgregationMin:
		return strs.Format(`MIN(%s)`, val)
	case jdb.AgregationMax:
		return strs.Format(`MAX(%s)`, val)
	case jdb.CommandExtractYear:
		return extract("%Y")
	case jdb.CommandExtractMonth:
		return extract("%m")
	case jdb.CommandExtractDay:
		return extract("%d")
	case jdb.CommandExtractHour:
		return extract("%H")
	case jdb.CommandExtractMinute:
		return extract("%M")
	case jdb.CommandExtractSecond:
		return extract("%S")
	default:
		return val
	}
}

/**
* aliasAsAgregation: Renderiza la agregación con asAgregation y agrega `AS "alias"` si tiene alias.
* @param agg *jdb.Agregation
* @return string
**/
func aliasAsAgregation(agg *jdb.Agregation) string {
	result := asAgregation(agg)
	if agg.As == "" {
		return result
	}

	return strs.Append(result, quoteIdent(agg.As), " AS ")
}

/**
* sqlColumns: Devuelve la lista de columnas del SELECT (campos y agregaciones con alias); "*" si no hay selects.
* @param selects []interface{}
* @return string
**/
func (s *Params) sqlColumns(selects []interface{}) string {
	if len(selects) == 0 {
		return "*"
	}

	result := ""
	for _, sel := range selects {
		switch v := sel.(type) {
		case *jdb.Field:
			result = strs.Append(result, aliasAsField(*v), ",\n")
		case jdb.Field:
			result = strs.Append(result, aliasAsField(v), ",\n")
		case *jdb.Agregation:
			result = strs.Append(result, aliasAsAgregation(v), ",\n")
		case jdb.Agregation:
			result = strs.Append(result, aliasAsAgregation(&v), ",\n")
		}
	}

	return result
}

/**
* sqlAtributes: Arma la proyección source: un solo objeto JSON por fila en la columna `result`, con los campos
* y agregaciones fijados sobre el source si se seleccionó.
* @param selects []interface{}
* @return string
**/
func (s *Params) sqlAtributes(selects []interface{}) string {
	var sourceField *jdb.Field
	fields := []*jdb.Field{}
	aggs := []*jdb.Agregation{}
	for _, sel := range selects {
		switch v := sel.(type) {
		case *jdb.Field:
			fields = append(fields, v)
		case jdb.Field:
			fields = append(fields, &v)
		case *jdb.Agregation:
			aggs = append(aggs, v)
		case jdb.Agregation:
			aggs = append(aggs, &v)
		}
	}

	for _, field := range fields {
		if field.Name == jdb.SOURCE {
			sourceField = field
		}
	}

	source := ""
	if sourceField != nil {
		source = asField(*sourceField)
	}

	pairs := []string{}
	for _, field := range fields {
		if field == sourceField {
			continue
		}

		key := field.Name
		if field.As != "" {
			key = field.As
		}
		pairs = append(pairs, jsonPair(key, jsonExpr(asField(*field), field.TypeData), source != ""))
	}
	for _, agg := range aggs {
		key := agg.As
		if key == "" {
			key = agregationName(agg)
		}
		pairs = append(pairs, jsonPair(key, asAgregation(agg), source != ""))
	}

	return strs.Format(`%s AS "result"`, jsonBuild(source, pairs))
}

/**
* sqlFrom: Devuelve `FROM tabla AS alias` del primer from; "" si no hay.
* @param froms *jdb.QlFroms
* @return string
**/
func (s *Params) sqlFrom(froms *jdb.QlFroms) string {
	if len(froms.Froms) == 0 {
		return ""
	}

	return strs.Format("FROM %s", s.tableAs(froms.Froms[0]))
}

/**
* tableAs: Devuelve `"tabla" AS alias` del from; "" si es nil.
* @param from *jdb.QlFrom
* @return string
**/
func (s *Params) tableAs(from *jdb.QlFrom) string {
	if from == nil {
		return ""
	}

	return strs.Append(tableName(from.Model), from.As, " AS ")
}

/**
* sqlJoin: Arma los INNER/LEFT/RIGHT/FULL JOIN ... ON de la consulta; omite los joins sin condición.
* @param joins []*jdb.QlJoin
* @return string
**/
func (s *Params) sqlJoin(joins []*jdb.QlJoin) string {
	result := ""
	for _, join := range joins {
		if len(join.Condition) == 0 {
			continue
		}

		on := whereConditions(&jdb.QlWhere{Wheres: join.Condition})
		def := strs.Format("%s ON %s", s.tableAs(join.With), on)
		switch join.TypeJoin {
		case jdb.InnerJoin:
			result = strs.Append(result, strs.Append(`INNER JOIN`, def, " "), "\n")
		case jdb.LeftJoin:
			result = strs.Append(result, strs.Append(`LEFT JOIN`, def, " "), "\n")
		case jdb.RightJoin:
			result = strs.Append(result, strs.Append(`RIGHT JOIN`, def, " "), "\n")
		case jdb.FullJoin:
			result = strs.Append(result, strs.Append(`FULL JOIN`, def, " "), "\n")
		}
	}

	return result
}

/**
* sqlWhere: Devuelve `WHERE` con las condiciones; "" si no hay ninguna.
* @param where *jdb.QlWhere
* @return string
**/
func (s *Params) sqlWhere(where *jdb.QlWhere) string {
	if where == nil || len(where.Wheres) == 0 {
		return ""
	}

	return strs.Append("WHERE", whereConditions(where), " ")
}

/**
* whereConditions: Une las condiciones con su conector (AND/OR), sin paréntesis.
* @param where *jdb.QlWhere
* @return string
**/
func whereConditions(where *jdb.QlWhere) string {
	result := ""
	for _, con := range where.Wheres {
		def := whereCondition(con)
		result = strs.Append(result, def, whereConnector(con.Connector))
	}

	return result
}

/**
* whereCondition: Renderiza una condición: campo, operador y valor (BETWEEN aparte); los valores van como literales
* en el SQL, no como argumentos ligados.
* @param con *jdb.QlCondition
* @return string
**/
func whereCondition(con *jdb.QlCondition) string {
	if con == nil {
		return ""
	}

	key := whereValue(con.Field)
	if con.Operator == jdb.Between {
		return strs.Format("%v%v", key, whereBetween(con.Value))
	}

	values := whereValue(con.Value)
	return strs.Format("%v%v", key, whereOperator(con, values))
}

/**
* whereBetween: Devuelve ` BETWEEN a AND b` si el valor es una lista de dos elementos; "" si no.
* @param val interface{}
* @return string
**/
func whereBetween(val interface{}) string {
	items := arrayItems(val)
	if len(items) != 2 {
		return ""
	}

	return strs.Format(" BETWEEN %v AND %v", whereValue(items[0]), whereValue(items[1]))
}

/**
* arrayItems: Devuelve los elementos de un slice (también dentro de un jdb.Value) como []interface{}; nil si no es slice.
* @param val interface{}
* @return []interface{}
**/
func arrayItems(val interface{}) []interface{} {
	switch v := val.(type) {
	case jdb.Value:
		return arrayItems(v.Value)
	case *jdb.Value:
		return arrayItems(v.Value)
	}

	rv := reflect.ValueOf(val)
	if rv.Kind() != reflect.Slice {
		return nil
	}

	result := make([]interface{}, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		result[i] = rv.Index(i).Interface()
	}

	return result
}

/**
* whereValueTyped: Renderiza un jdb.Value: un array como lista separada por comas y el resto con quote.
* @param v jdb.Value
* @return string
**/
func whereValueTyped(v jdb.Value) string {
	if v.Type == jdb.ValueTypeArray {
		if items := arrayItems(v.Value); items != nil {
			parts := make([]string, len(items))
			for i, item := range items {
				parts[i] = whereValue(item)
			}
			return strings.Join(parts, ", ")
		}
	}

	return strs.Format(`%v`, quote(v))
}

/**
* whereValue: Renderiza un operando del WHERE: campos, concat y búsqueda como expresión, columnas como identificador,
* listas separadas por comas y el resto como literal con quote.
* @param val interface{}
* @return string
**/
func whereValue(val interface{}) string {
	switch v := val.(type) {
	case jdb.Value:
		return whereValueTyped(v)
	case *jdb.Value:
		return whereValueTyped(*v)
	case jdb.Field:
		return asField(v)
	case *jdb.Field:
		return asField(*v)
	case *jdb.Concat:
		return concatField(*v)
	case jdb.Concat:
		return concatField(v)
	case *jdb.TextSearch:
		return concatField(jdb.Concat{Fields: v.Fields})
	case jdb.TextSearch:
		return concatField(jdb.Concat{Fields: v.Fields})
	case jdb.Column:
		return quoteIdent(v.Name)
	case *jdb.Column:
		return quoteIdent(v.Name)
	case []interface{}, []string, []int, []float64:
		items := arrayItems(v)
		parts := make([]string, len(items))
		for i, item := range items {
			parts[i] = whereValue(item)
		}
		return strings.Join(parts, ", ")
	default:
		return strs.Format(`%v`, quote(v))
	}
}

/**
* whereOperator: Renderiza el operador con su valor; LIKE de SQLite ya ignora mayúsculas (ASCII) y Search es
* `LIKE '%' || v || '%'` sin índice (`%` y `_` del valor actúan como comodines). "" si no lo conoce.
* @param condition *jdb.QlCondition, val interface{}
* @return string
**/
func whereOperator(condition *jdb.QlCondition, val interface{}) string {
	switch condition.Operator {
	case jdb.Equal:
		return strs.Format("=%v", val)
	case jdb.Neg:
		return strs.Format("!=%v", val)
	case jdb.In:
		return strs.Format(" IN (%v)", val)
	case jdb.NotIn:
		return strs.Format(" NOT IN (%v)", val)
	case jdb.Like:
		return strs.Format(" LIKE %v", val)
	case jdb.More:
		return strs.Format(">%v", val)
	case jdb.Less:
		return strs.Format("<%v", val)
	case jdb.MoreEq:
		return strs.Format(">=%v", val)
	case jdb.LessEq:
		return strs.Format("<=%v", val)
	case jdb.IsNull:
		return " IS NULL"
	case jdb.NotNull:
		return " IS NOT NULL"
	case jdb.Search:
		return strs.Format(" LIKE '%%' || %v || '%%'", val)
	default:
		return ""
	}
}

/**
* whereConnector: Devuelve el conector SQL (\nAND / \nOR) que precede a la siguiente condición; "" si no hay.
* @param con jdb.Connector
* @return string
**/
func whereConnector(con jdb.Connector) string {
	switch con {
	case jdb.And:
		return "\nAND "
	case jdb.Or:
		return "\nOR "
	default:
		return ""
	}
}

/**
* sqlGroupBy: Devuelve el GROUP BY con los campos sin alias (GROUP BY no admite "expr AS alias"); "" si no hay.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlGroupBy(ql *jdb.Ql) string {
	result := ""
	for _, field := range ql.Groups {
		result = strs.Append(result, asField(*field), ",\n")
	}

	if result == "" {
		return ""
	}

	return strs.Format("GROUP BY %s", result)
}

/**
* sqlHaving: Devuelve el HAVING con las condiciones de Havings; "" si no hay.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlHaving(ql *jdb.Ql) string {
	if ql.Havings == nil {
		return ""
	}

	where := whereConditions(ql.Havings)
	if where == "" {
		return ""
	}

	return strs.Format("HAVING %s", where)
}

/**
* sqlOrderBy: Devuelve el ORDER BY con los campos ASC y luego los DESC; "" si no hay.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlOrderBy(ql *jdb.Ql) string {
	if ql.Orders == nil {
		return ""
	}

	result := ""
	for _, fld := range ql.Orders.Asc {
		result = strs.Append(result, strs.Append(asField(*fld), "ASC", " "), ",\n")
	}
	for _, fld := range ql.Orders.Desc {
		result = strs.Append(result, strs.Append(asField(*fld), "DESC", " "), ",\n")
	}

	if len(result) != 0 {
		result = strs.Append("ORDER BY", result, "\n")
	}

	return result
}

/**
* sqlLimit: Devuelve `LIMIT n OFFSET m` si hay página, `LIMIT n` si solo hay límite, o "".
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlLimit(ql *jdb.Ql) string {
	if ql.Sheet > 0 {
		return strs.Format(`LIMIT %d OFFSET %d`, ql.Limit, ql.Offset)
	} else if ql.Limit > 0 {
		return strs.Format(`LIMIT %d`, ql.Limit)
	}

	return ""
}

/**
* Select: Arma y ejecuta el SELECT completo de la consulta y normaliza el resultado (columnas o el objeto `result`).
* @param ql *jdb.Ql
* @return et.Items, error
**/
func (s *Params) Select(ql *jdb.Ql) (et.Items, error) {
	ql.Sql = ""
	ql.Sql = strs.Append(ql.Sql, s.sqlSelect(ql), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlFrom(ql.Froms), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlJoin(ql.Joins), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlWhere(ql.QlWhere), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlGroupBy(ql), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlHaving(ql), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlOrderBy(ql), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlLimit(ql), "\n")
	ql.Sql = strs.Format(`%s;`, ql.Sql)

	if ql.IsDebug {
		console.Debug(ql.Sql)
	}

	result, err := jdb.QueryTx(s.jdb, ql.Tx(), ql.Sql)
	if err != nil {
		return et.Items{}, err
	}

	if ql.TypeSelect == jdb.Select {
		return normalizeColumns(result, selectTypes(ql)), nil
	}

	return normalizeResult(result), nil
}

/**
* concatField: Devuelve los campos de un jdb.Concat unidos con un espacio; un nulo cuenta como texto vacío ('' si no hay campos).
* @param concat jdb.Concat
* @return string
**/
func concatField(concat jdb.Concat) string {
	parts := []string{}
	for _, field := range concat.Fields {
		if field == nil {
			continue
		}
		if part := asField(*field); part != "" {
			parts = append(parts, strs.Format(`COALESCE(%s, '')`, part))
		}
	}
	if len(parts) == 0 {
		return "''"
	}

	return strs.Format(`(%s)`, strings.Join(parts, " || ' ' || "))
}
