package postgres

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
* Exists: Ejecuta SELECT EXISTS (SELECT 1 FROM … JOIN … WHERE …) en la transaccion de la consulta.
* @param ql *jdb.Ql
* @return bool, error
**/
func (s *Params) Exists(ql *jdb.Ql) (bool, error) {
	ql.Sql = ""
	ql.Sql = strs.Append(ql.Sql, "SELECT 1", "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlFrom(ql.Froms), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlJoin(ql.Joins), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlWhere(ql.QlWhere), "\n")

	if len(ql.Sql) > 0 {
		ql.Sql = strs.Format("SELECT EXISTS (%s);", ql.Sql)
	}

	if ql.IsDebug {
		console.Debug(ql.Sql)
	}

	// En la transaccion de la consulta (ItExistsTx abre una): con otra conexion del pool, cada
	// ItExists ocupaba dos y con DB_MAX_OPEN_CONNS llamadas a la vez se bloqueaban para siempre
	item, err := jdb.QueryTx(s.jdb, ql.Tx(), ql.Sql)
	if err != nil {
		return false, err
	}

	result := item.Bool(0, "exists")

	return result, nil
}

/**
* Count: Ejecuta SELECT COUNT(*) FROM … JOIN … WHERE … en la transaccion de la consulta; 0 si no hay filas.
* @param ql *jdb.Ql
* @return int, error
**/
func (s *Params) Count(ql *jdb.Ql) (int, error) {
	ql.Sql = ""
	ql.Sql = strs.Append(ql.Sql, "SELECT COUNT(*) AS Count", "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlFrom(ql.Froms), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlJoin(ql.Joins), "\n")
	ql.Sql = strs.Append(ql.Sql, s.sqlWhere(ql.QlWhere), "\n")

	if ql.IsDebug {
		console.Debug(ql.Sql)
	}

	// En la transaccion de la consulta si la hay (CountedTx abre una), como Exists
	result, err := jdb.QueryTx(s.jdb, ql.Tx(), ql.Sql)
	if err != nil {
		return 0, err
	}

	if result.Count == 0 {
		return 0, nil
	}

	return result.Int(0, "count"), nil
}

/**
* sqlSelect: Clausula SELECT: los Selects de la consulta o, si no hay, los campos por defecto sin los ocultos;
* columnas sueltas (sqlColumns) o un objeto jsonb "result" (sqlAtributes) segun TypeSelect. "" sin from.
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
* asField: Expresion SQL de un campo con el alias de la tabla: columna A."col", ruta JSON A."col"#>>'{"a","b"}' o
* atributo COALESCE(A."fuente"#>>'{"llave"}', default). Nombres y rutas escapados; "" si no aplica.
* @param field jdb.Field
* @return string
**/
func asField(field jdb.Field) string {
	tableAlias := ""
	if field.Model != nil {
		tableAlias = field.Model.As
	}

	if len(field.Path) > 0 {
		// Ruta JSON dentro de la columna: se lee como texto (#>>), con la ruta escapada.
		column := strs.Append(tableAlias, quoteName(field.Name), ".")
		result := strs.Format(`%s#>>%s`, column, jsonPath(field.Path...))
		return result
	}

	if field.TypeColumn == jdb.TpColumn {
		result := strs.Append(tableAlias, quoteName(field.Name), ".")
		return result
	} else if field.TypeColumn == jdb.TpAtribute && field.Model != nil && field.Model.SourceField != nil {
		// La llave del atributo puede venir de datos (atributos definidos en tiempo de ejecucion): va escapada.
		source := strs.Append(tableAlias, quoteName(field.Model.SourceField.Name), ".")
		result := strs.Format(`%s#>>%s`, source, jsonPath(field.Name))
		result = strs.Format(`COALESCE(%s, %v)`, result, quote(field.Default))
		return result
	}

	return ""
}

/**
* aliasAsField: asField con " AS alias" (quoteAlias) cuando el alias es distinto del nombre del campo.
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

	return strs.Append(result, quoteAlias(alias), " AS ")
}

/**
* agregationValue: Operando de una agregacion o CALC: un campo se renderiza con asField, un string se escribe crudo
* como SQL (no pasar entrada del usuario) y cualquier otro valor como literal con quote.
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
* agregationName: Nombre de la agregacion (SUM, COUNT, AVG, MIN, MAX, YEAR…SECOND), usado como llave en el objeto
* result cuando no tiene alias; "" si no la conoce.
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
* asAgregation: Expresion SQL de una agregacion (SUM/COUNT/AVG/MIN/MAX(valor) o EXTRACT(… FROM valor)) sin alias; con
* otro tipo devuelve solo el valor.
* @param agg *jdb.Agregation
* @return string
**/
func asAgregation(agg *jdb.Agregation) string {
	val := agregationValue(agg.Value)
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
		return strs.Format(`EXTRACT(YEAR FROM %s)`, val)
	case jdb.CommandExtractMonth:
		return strs.Format(`EXTRACT(MONTH FROM %s)`, val)
	case jdb.CommandExtractDay:
		return strs.Format(`EXTRACT(DAY FROM %s)`, val)
	case jdb.CommandExtractHour:
		return strs.Format(`EXTRACT(HOUR FROM %s)`, val)
	case jdb.CommandExtractMinute:
		return strs.Format(`EXTRACT(MINUTE FROM %s)`, val)
	case jdb.CommandExtractSecond:
		return strs.Format(`EXTRACT(SECOND FROM %s)`, val)
	default:
		return val
	}
}

/**
* aliasAsAgregation: asAgregation con " AS alias" (quoteAlias) si la agregacion tiene alias.
* @param agg *jdb.Agregation
* @return string
**/
func aliasAsAgregation(agg *jdb.Agregation) string {
	result := asAgregation(agg)
	if agg.As == "" {
		return result
	}

	return strs.Append(result, quoteAlias(agg.As), " AS ")
}

/**
* sqlColumns: Lista de columnas del SELECT (campos y agregaciones con su alias), separadas por coma; "*" si no hay.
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
			def := aliasAsField(*v)
			result = strs.Append(result, def, ",\n")
		case jdb.Field:
			def := aliasAsField(v)
			result = strs.Append(result, def, ",\n")
		case *jdb.Agregation:
			def := aliasAsAgregation(v)
			result = strs.Append(result, def, ",\n")
		case jdb.Agregation:
			def := aliasAsAgregation(&v)
			result = strs.Append(result, def, ",\n")
		}
	}

	return result
}

/**
* sqlAtributes: Proyeccion como un solo objeto: jsonb_build_object('llave', expr, …) con campos y agregaciones (llave =
* alias o nombre, escapada con quote), unido con "||" a la columna fuente si esta entre los selects; termina en AS result.
* @param selects []interface{}
* @return string
**/
func (s *Params) sqlAtributes(selects []interface{}) string {
	result := ""
	var sourceField *jdb.Field
	for _, sel := range selects {
		switch v := sel.(type) {
		case *jdb.Field:
			if v.Name == jdb.SOURCE {
				sourceField = v
				continue
			}
			def := asField(*v)
			if v.As != "" {
				def = fmt.Sprintf(`%s, %s`, quote(v.As), def)
			} else {
				def = fmt.Sprintf(`%s, %s`, quote(v.Name), def)
			}
			result = strs.Append(result, def, ",\n")
		case jdb.Field:
			if v.Name == jdb.SOURCE {
				sourceField = &v
				continue
			}
			def := asField(v)
			if v.As != "" {
				def = fmt.Sprintf(`%s, %s`, quote(v.As), def)
			} else {
				def = fmt.Sprintf(`%s, %s`, quote(v.Name), def)
			}
			result = strs.Append(result, def, ",\n")
		case *jdb.Agregation:
			def := asAgregation(v)
			if v.As != "" {
				def = fmt.Sprintf(`%s, %s`, quote(v.As), def)
			} else {
				def = fmt.Sprintf(`%s, %s`, quote(agregationName(v)), def)
			}
			result = strs.Append(result, def, ",\n")
		case jdb.Agregation:
			def := asAgregation(&v)
			if v.As != "" {
				def = fmt.Sprintf(`%s, %s`, quote(v.As), def)
			} else {
				def = fmt.Sprintf(`%s, %s`, quote(agregationName(&v)), def)
			}
			result = strs.Append(result, def, ",\n")
		}
	}

	if len(result) > 0 {
		if sourceField != nil {
			def := asField(*sourceField)
			result = strs.Format("%s || jsonb_build_object(\n%s)", def, result)
		} else {
			result = strs.Format("jsonb_build_object(\n%s)", result)
		}
	}
	result = strs.Append(result, "result", " AS ")

	return result
}

/**
* sqlFrom: Clausula FROM con el primer from de la consulta y su alias; "" si no hay.
* @param froms *jdb.QlFroms
* @return string
**/
func (s *Params) sqlFrom(froms *jdb.QlFroms) string {
	if len(froms.Froms) == 0 {
		return ""
	}

	from := froms.Froms[0]
	def := s.tableAs(from)
	result := strs.Format("FROM %s", def)

	return result
}

/**
* tableAs: Tabla del from con su alias ("schema"."tabla" AS A); "" si from es nil.
* @param from *jdb.QlFrom
* @return string
**/
func (s *Params) tableAs(from *jdb.QlFrom) string {
	if from == nil {
		return ""
	}

	table := tableName(from.Model)
	return strs.Append(table, from.As, " AS ")
}

/**
* sqlJoin: INNER/LEFT/RIGHT/FULL JOIN … ON … de cada join; la condicion ON se renderiza con whereConditions, como un
* WHERE. Omite los joins sin condicion.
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
			def = strs.Append(`INNER JOIN`, def, " ")
			result = strs.Append(result, def, "\n")
		case jdb.LeftJoin:
			def = strs.Append(`LEFT JOIN`, def, " ")
			result = strs.Append(result, def, "\n")
		case jdb.RightJoin:
			def = strs.Append(`RIGHT JOIN`, def, " ")
			result = strs.Append(result, def, "\n")
		case jdb.FullJoin:
			def = strs.Append(`FULL JOIN`, def, " ")
			result = strs.Append(result, def, "\n")
		}
	}

	return result
}

/**
* sqlWhere: Clausula WHERE con las condiciones; "" si no hay. Los valores van en linea, como literales.
* @param where *jdb.QlWhere
* @return string
**/
func (s *Params) sqlWhere(where *jdb.QlWhere) string {
	if where == nil {
		return ""
	}

	if len(where.Wheres) == 0 {
		return ""
	}

	result := whereConditions(where)
	result = strs.Append("WHERE", result, " ")

	return result
}

/**
* whereConditions: Condiciones unidas con el conector de cada una (AND/OR), sin parentesis.
* @param where *jdb.QlWhere
* @return string
**/
func whereConditions(where *jdb.QlWhere) string {
	result := ""
	for _, con := range where.Wheres {
		def := whereCondition(con)
		conector := whereConnector(con.Connector)
		result = strs.Append(result, def, conector)
	}

	return result
}

/**
* whereCondition: Una condicion como SQL: Search sobre un TextSearch va por searchCondition, Between por whereBetween y
* el resto como campo + operador + valor (con pathCast en las rutas JSON).
* @param con *jdb.QlCondition
* @return string
**/
func whereCondition(con *jdb.QlCondition) string {
	if con == nil {
		return ""
	}

	search, isSearch := textSearch(con.Field)
	if isSearch && con.Operator == jdb.Search {
		values := whereValue(con.Value)
		return searchCondition(search, values)
	}

	key := whereValue(con.Field)
	key = pathCast(con.Field, con.Value, key)
	if con.Operator == jdb.Between {
		return strs.Format("%v%v", key, whereBetween(con.Value))
	}

	values := whereValue(con.Value)
	def := whereOperator(con, values)
	return strs.Format("%v%v", key, def)
}

/**
* textSearch: El TextSearch de un campo de condicion, si lo es.
* @param field interface{}
* @return jdb.TextSearch, bool
**/
func textSearch(field interface{}) (jdb.TextSearch, bool) {
	switch v := field.(type) {
	case *jdb.TextSearch:
		return *v, v != nil
	case jdb.TextSearch:
		return v, true
	}

	return jdb.TextSearch{}, false
}

/**
* pathCast: Una ruta JSON se lee como texto (#>>); si el valor comparado es numero o booleano,
* convierte la ruta a ese tipo para que Postgres no falle con "text = integer" y para que
* More/Less comparen como numero y no como texto. En In/NotIn/Between mira el primer elemento.
* @param field interface{}, value interface{}, key string
* @return string
**/
func pathCast(field interface{}, value interface{}, key string) string {
	var path []string
	switch v := field.(type) {
	case *jdb.Field:
		path = v.Path
	case jdb.Field:
		path = v.Path
	}
	if len(path) == 0 {
		return key
	}

	sample := value
	if val, ok := value.(jdb.Value); ok {
		sample = val.Value
		if items := arrayItems(val.Value); items != nil && len(items) > 0 {
			sample = items[0]
		}
	}
	if val, ok := sample.(jdb.Value); ok {
		sample = val.Value
	}

	switch sample.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return strs.Format(`(%s)::numeric`, key)
	case bool:
		return strs.Format(`(%s)::boolean`, key)
	}

	return key
}

/**
* whereBetween: " BETWEEN bajo AND alto" con los dos limites del arreglo; "" si no son exactamente dos.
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
* arrayItems: Elementos de un arreglo, envuelto o no en jdb.Value, de cualquier tipo de elemento; nil si no es un slice.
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
* whereValueTyped: Renderiza un jdb.Value: ValueTypeArray (operando de In/NotIn) como lista separada por comas; el
* resto como un solo valor con quote (ValueTypeJsonArray queda como un JSON, no se expande).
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
* whereValue: Operando de una condicion como SQL: jdb.Value, campos (asField), Concat, TextSearch, columnas
* (quoteName), slices como lista separada por comas y el resto como literal con quote.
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
		return searchExpr(v.Fields)
	case jdb.TextSearch:
		return searchExpr(v.Fields)
	case jdb.Column:
		return quoteName(v.Name)
	case *jdb.Column:
		return quoteName(v.Name)
	case []interface{}:
		parts := make([]string, len(v))
		for i, vl := range v {
			vs := whereValue(vl)
			parts[i] = fmt.Sprint(vs)
		}
		vals := strings.Join(parts, ", ")
		return vals
	case []string:
		parts := make([]string, len(v))
		for i, vl := range v {
			vs := whereValue(vl)
			parts[i] = fmt.Sprint(vs)
		}
		vals := strings.Join(parts, ", ")
		return vals
	case []int:
		parts := make([]string, len(v))
		for i, vl := range v {
			parts[i] = fmt.Sprint(vl)
		}
		vals := strings.Join(parts, ", ")
		return vals
	case []float64:
		parts := make([]string, len(v))
		for i, vl := range v {
			parts[i] = fmt.Sprint(vl)
		}
		vals := strings.Join(parts, ", ")
		return vals
	default:
		return strs.Format(`%v`, quote(v))
	}
}

/**
* whereOperator: Operador con su valor (=v, !=v, IN (v), NOT IN (v), ILIKE v, >v, <v, >=v, <=v, IS NULL,
* IS NOT NULL; Search sin TextSearch es ILIKE '%' || v || '%'). Between devuelve "" (lo resuelve whereCondition).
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
		return strs.Format(" ILIKE %v", val)
	case jdb.More:
		return strs.Format(">%v", val)
	case jdb.Less:
		return strs.Format("<%v", val)
	case jdb.MoreEq:
		return strs.Format(">=%v", val)
	case jdb.LessEq:
		return strs.Format("<=%v", val)
	case jdb.Between:
		// Unreachable: whereCondition intercepts jdb.Between and renders it
		// via whereBetween before ever calling whereOperator, since BETWEEN
		// needs its two bounds joined with "AND", not the generic "(%v)"
		// wrapping every other operator here uses.
		return ""
	case jdb.IsNull:
		return " IS NULL"
	case jdb.NotNull:
		return " IS NOT NULL"
	case jdb.Search:
		return strs.Format(" ILIKE '%%' || %v || '%%'", val)
	default:
		return ""
	}
}

/**
* whereConnector: Conector entre condiciones: "\nAND ", "\nOR " o "".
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
* sqlGroupBy: Clausula GROUP BY con la expresion de cada campo, sin alias; "" si no hay grupos.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlGroupBy(ql *jdb.Ql) string {
	if len(ql.Groups) == 0 {
		return ""
	}

	// GROUP BY lleva solo la expresion de cada campo: un alias aqui es SQL invalido.
	result := ""
	columns := ""
	for _, field := range ql.Groups {
		def := asField(*field)
		columns = strs.Append(columns, def, ",\n")
	}
	if len(columns) == 0 {
		return result
	}

	result = strs.Format("GROUP BY %s", columns)

	return result
}

/**
* sqlHaving: Clausula HAVING con las condiciones de Havings (renderizadas como un WHERE); "" si no hay.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlHaving(ql *jdb.Ql) string {
	if ql.Havings == nil {
		return ""
	}

	result := ""
	havings := ql.Havings
	where := whereConditions(havings)
	if where == "" {
		return result
	}

	result = strs.Format("HAVING %s", where)

	return result
}

/**
* sqlOrderBy: Clausula ORDER BY: primero los campos ascendentes, luego los descendentes; "" si no hay.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlOrderBy(ql *jdb.Ql) string {
	if ql.Orders == nil {
		return ""
	}

	result := ""
	for _, fld := range ql.Orders.Asc {
		def := asField(*fld)
		def = strs.Append(def, "ASC", " ")
		result = strs.Append(result, def, ",\n")
	}
	for _, fld := range ql.Orders.Desc {
		def := asField(*fld)
		def = strs.Append(def, "DESC", " ")
		result = strs.Append(result, def, ",\n")
	}

	if len(result) != 0 {
		result = strs.Append("ORDER BY", result, "\n")
	}

	return result
}

/**
* sqlLimit: LIMIT n OFFSET m si hay pagina (Sheet > 0), LIMIT n si solo hay limite, "" si no.
* @param ql *jdb.Ql
* @return string
**/
func (s *Params) sqlLimit(ql *jdb.Ql) string {
	result := ""
	if ql.Sheet > 0 {
		result = strs.Format(`LIMIT %d OFFSET %d`, ql.Limit, ql.Offset)
	} else if ql.Limit > 0 {
		result = strs.Format(`LIMIT %d`, ql.Limit)
	}

	return result
}

/**
* Select: Arma el SELECT completo (select, from, join, where, group by, having, order by, limit), lo guarda en
* ql.Sql y lo ejecuta en la transaccion de la consulta.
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

	return result, nil
}

/**
* concatField: Campos de un jdb.Concat unidos con un espacio; concat_ws salta los nulos.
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
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "''"
	}

	return strs.Format(`concat_ws(' ', %s)`, strings.Join(parts, ", "))
}
