package jdb

import (
	"fmt"
	"maps"
	"sort"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/et"
)

/**
* getDetailsTx: Completa la fila con lo que no sale del select: hoy solo los rollups pedidos (Select o Detail); modifica item.
* @param tx *Tx, item et.Json
* @return et.Json, error
**/
func (s *Ql) getDetailsTx(tx *Tx, item et.Json) (et.Json, error) {
	for _, rollup := range s.Rollups {
		value, err := s.rollupValueTx(tx, rollup, item)
		if err != nil {
			return item, err
		}

		item[rollup.Name] = value
	}

	return item, nil
}

/**
* rollupValueTx: Valor de un rollup para la fila: consulta sus Fields en With por las llaves Fk y sus Wheres (cache por Ql para llaves iguales).
* Con ShowAtrib y un campo devuelve el valor; si no, un objeto. Sin llave o sin registro, los campos quedan en nil; MSG_MODEL_NOT_FOUND sin With.
* @param tx *Tx, rollup *Rollup, item et.Json
* @return any, error
**/
func (s *Ql) rollupValueTx(tx *Tx, rollup *Rollup, item et.Json) (any, error) {
	with := rollup.getWith(s.Db)
	if with == nil {
		return nil, fmt.Errorf(MSG_MODEL_NOT_FOUND, rollup.WithName)
	}

	// Orden fijo de las llaves: arma el mismo where y la misma llave de cache para filas iguales.
	fkNames := make([]string, 0, len(rollup.Fk))
	for fkName := range rollup.Fk {
		fkNames = append(fkNames, fkName)
	}
	sort.Strings(fkNames)

	found := et.Json{}
	complete := true
	query := From(with)
	cacheKey := rollup.Name
	for idx, fkName := range fkNames {
		value, ok := item[fkName]
		if !ok || value == nil {
			complete = false
			break
		}

		pkName := rollup.Fk[fkName]
		cacheKey += fmt.Sprintf("|%s=%v", pkName, value)
		if idx == 0 {
			query.Where(pkName).Eq(value)
		} else {
			query.And(pkName).Eq(value)
		}
	}

	// Condiciones fijas del rollup sobre With: se suman con AND a las llaves.
	for _, where := range rollup.Wheres {
		query.setWheres(where)
	}

	if complete {
		if cached, ok := s.rollupCache[cacheKey]; ok {
			return cloneRollupValue(cached), nil
		}

		// El select explicito no recorta las columnas en el driver: los campos se toman del resultado.
		row, err := query.OneTx(tx)
		if err != nil {
			return nil, err
		}

		if row.Ok {
			found = row.Result
		}
	}

	fields := et.Json{}
	for _, name := range rollup.Fields {
		fields[name] = found[name]
	}

	var result any = fields
	if rollup.Show == ShowAtrib && len(rollup.Fields) == 1 {
		result = fields[rollup.Fields[0]]
	}

	if complete {
		if s.rollupCache == nil {
			s.rollupCache = make(map[string]any)
		}
		s.rollupCache[cacheKey] = cloneRollupValue(result)
	}

	return result, nil
}

/**
* cloneRollupValue: Copia un objeto de rollup para que cada fila tenga el suyo (un valor simple se devuelve igual).
* @param value any
* @return any
**/
func cloneRollupValue(value any) any {
	if fields, ok := value.(et.Json); ok {
		return maps.Clone(fields)
	}

	return value
}

/**
* AllTx: Ejecuta la consulta y completa cada fila con sus rollups; sin tx abre una propia y la confirma o revierte al terminar.
* MSG_DATABASE_IS_REQUIRED si el Ql no tiene BD.
* @param tx *Tx
* @return et.Items, error
**/
func (s *Ql) AllTx(tx *Tx) (result et.Items, err error) {
	if s.Db == nil {
		return et.Items{}, fmt.Errorf(MSG_DATABASE_IS_REQUIRED)
	}

	if tx == nil {
		tx, err = s.beginTx()
		if err != nil {
			return et.Items{}, err
		}

		// Transaccion propia: se revierte si hay error y se confirma si no (antes un error la dejaba
		// abierta, reteniendo una conexion del pool)
		defer tx.finish(&err)
	} else if s.tx == nil {
		s.tx = tx
	}

	result, err = s.Db.Select(s)
	if err != nil {
		return et.Items{}, err
	}

	for _, data := range result.Result {
		_, err = s.getDetailsTx(tx, data)
		if err != nil {
			return et.Items{}, err
		}
	}

	return result, nil
}

/**
* FirstTx: Fila de la posicion n (0 es la primera; negativo cuenta desde el final, -1 la ultima), no «las primeras n filas».
* Trae todas las filas de la consulta; fuera de rango devuelve un et.Item vacio (Ok false) sin error.
* @param tx *Tx, n int
* @return et.Item, error
**/
func (s *Ql) FirstTx(tx *Tx, n int) (et.Item, error) {
	result, err := s.AllTx(tx)
	if err != nil {
		return et.Item{}, err
	}

	if !result.Ok {
		return et.Item{}, nil
	}

	count := len(result.Result)
	if n < 0 {
		n = count + n
	}

	if n < 0 || n >= count {
		return et.Item{}, nil
	}

	return et.Item{
		Ok:     true,
		Result: result.Result[n],
	}, nil
}

/**
* LastTx: Fila n contando desde el final (FirstTx con -n: 1 es la ultima); fuera de rango devuelve un et.Item vacio.
* @param tx *Tx, n int
* @return et.Item, error
**/
func (s *Ql) LastTx(tx *Tx, n int) (et.Item, error) {
	return s.FirstTx(tx, n*-1)
}

/**
* OneTx: Primera fila de la consulta (FirstTx con 0).
* @param tx *Tx
* @return et.Item, error
**/
func (s *Ql) OneTx(tx *Tx) (et.Item, error) {
	result, err := s.FirstTx(tx, 0)
	if err != nil {
		return et.Item{}, err
	}

	return result, nil
}

/**
* RowsTx: Ejecuta la consulta con LIMIT val y el offset de la pagina fijada con Page (sin pagina, desde la primera fila).
* @param tx *Tx, val int
* @return et.Items, error
**/
func (s *Ql) RowsTx(tx *Tx, val int) (et.Items, error) {
	s.Limit = val
	s.Offset = (s.Sheet - 1) * s.Limit
	if s.Offset < 0 {
		s.Offset = 0
	}
	return s.AllTx(tx)
}

/**
* ItExistsTx: Indica si la consulta tiene filas; sin tx abre una propia. MSG_DATABASE_IS_REQUIRED sin BD.
* @param tx *Tx
* @return bool, error
**/
func (s *Ql) ItExistsTx(tx *Tx) (result bool, err error) {
	if s.Db == nil {
		return false, fmt.Errorf(MSG_DATABASE_IS_REQUIRED)
	}

	if tx == nil {
		tx, err = s.beginTx()
		if err != nil {
			return false, err
		}

		// Transaccion propia: se revierte si hay error y se confirma si no (antes un error la dejaba
		// abierta, reteniendo una conexion del pool)
		defer tx.finish(&err)
	} else if s.tx == nil {
		s.tx = tx
	}

	result, err = s.Db.Exists(s)
	if err != nil {
		return false, err
	}

	return result, nil
}

/**
* CountedTx: Cuenta las filas de la consulta; sin tx abre una propia. MSG_DATABASE_IS_REQUIRED sin BD.
* @param tx *Tx
* @return int, error
**/
func (s *Ql) CountedTx(tx *Tx) (result int, err error) {
	if s.Db == nil {
		return 0, fmt.Errorf(MSG_DATABASE_IS_REQUIRED)
	}

	if tx == nil {
		tx, err = s.beginTx()
		if err != nil {
			return 0, err
		}

		// Transaccion propia: se revierte si hay error y se confirma si no (antes un error la dejaba
		// abierta, reteniendo una conexion del pool)
		defer tx.finish(&err)
	} else if s.tx == nil {
		s.tx = tx
	}

	result, err = s.Db.Count(s)
	if err != nil {
		return 0, err
	}

	return result, nil
}

/**
* All: Ejecuta la consulta y devuelve todas las filas (AllTx sin transaccion).
* @return et.Items, error
**/
func (s *Ql) All() (et.Items, error) {
	return s.AllTx(nil)
}

/**
* First: Fila de la posicion n (0 es la primera, negativo desde el final); no «las primeras n filas».
* @param n int
* @return et.Item, error
**/
func (s *Ql) First(n int) (et.Item, error) {
	return s.FirstTx(nil, n)
}

/**
* Last: Fila n contando desde el final (1 es la ultima).
* @param n int
* @return et.Item, error
**/
func (s *Ql) Last(n int) (et.Item, error) {
	return s.LastTx(nil, n)
}

/**
* One: Primera fila de la consulta.
* @return et.Item, error
**/
func (s *Ql) One() (et.Item, error) {
	return s.OneTx(nil)
}

/**
* Rows: Ejecuta la consulta con LIMIT n, respetando la pagina fijada con Page.
* @param n int
* @return et.Items, error
**/
func (s *Ql) Rows(n int) (et.Items, error) {
	return s.RowsTx(nil, n)
}

/**
* ItExists: Indica si la consulta tiene filas.
* @return bool, error
**/
func (s *Ql) ItExists() (bool, error) {
	return s.ItExistsTx(nil)
}

/**
* Counted: Cuenta las filas de la consulta.
* @return int, error
**/
func (s *Ql) Counted() (int, error) {
	return s.CountedTx(nil)
}

/**
* QueryTx: Ejecuta una consulta en JSON (select, join, where, group_by, having, order_by, page, limit, debug) en la transaccion dada.
* @param tx *Tx, params et.Json
* @return et.Json, error
**/
func (s *Ql) QueryTx(tx *Tx, params et.Json) (et.Json, error) {
	return s.queryTx(tx, params)
}

/**
* Query: Ejecuta una consulta en JSON (QueryTx sin transaccion); devuelve {ok, count, result} o un objeto con limit 1.
* @param params et.Json
* @return et.Json, error
**/
func (s *Ql) Query(params et.Json) (et.Json, error) {
	return s.QueryTx(nil, params)
}

/**
* setJoins: Agrega los joins del JSON ({with, field, operator, value}); with es un nombre, asi que Join lo ignora si el modelo no esta ya en Froms.
* @param joins []et.Json
* @return *Ql
**/
func (s *Ql) setJoins(joins []et.Json) *Ql {
	for _, join := range joins {
		with := join.Str("with")
		field := join.Str("field")
		operator := StrToOperator(join.Str("operator"))
		value := join.Str("value")
		s.Join(with, field, operator, value)
	}

	return s
}

/**
* setPage: Fija la pagina de la consulta (Page).
* @param page int
* @return *Ql
**/
func (s *Ql) setPage(page int) *Ql {
	s.Page(page)

	return s
}

/**
* setLimitTx: Ejecuta la consulta de Ql.Query segun limit: <= 0 todas las filas (sin tope), 1 la primera como objeto y > 1 las primeras
* limit filas (respeta page, tope QUERY_MAX_LIMIT) como {ok, count, result}; agrega sql solo si showSql.
* @param tx *Tx, limit int, showSql bool
* @return et.Json, error
**/
func (s *Ql) setLimitTx(tx *Tx, limit int, showSql bool) (et.Json, error) {
	s.Limit = limit
	var res et.Json
	if s.Limit <= 0 {
		result, err := s.AllTx(tx)
		if err != nil {
			return nil, err
		}

		res = result.ToJson()
	} else if s.Limit == 1 {
		result, err := s.OneTx(tx)
		if err != nil {
			return nil, err
		}

		res = result.ToJson()
	} else {
		rows := s.Limit
		if rows > QUERY_MAX_LIMIT {
			rows = QUERY_MAX_LIMIT
		}

		result, err := s.RowsTx(tx, rows)
		if err != nil {
			return nil, err
		}

		res = result.ToJson()
	}

	if showSql {
		res["sql"] = s.Sql
	}

	return res, nil
}

/**
* setQueryWheres: Agrega el where de Ql.Query y rechaza con MSG_QUERY_HIDDEN_FIELD las condiciones sobre campos ocultos
* (DefineHidden, idx, jdbid o una ruta JSON en una columna oculta). El Where fluido no cambia.
* @param wheres et.Json
* @return error
**/
func (s *Ql) setQueryWheres(wheres et.Json) error {
	if s.QlWhere == nil {
		s.QlWhere = newQlWhere()
	}
	n := len(s.QlWhere.Wheres)
	s.setWheres(wheres)
	for _, w := range s.QlWhere.Wheres[n:] {
		if field, ok := w.Field.(*Field); ok && field.Hidden {
			return fmt.Errorf(MSG_QUERY_HIDDEN_FIELD, field.Name)
		}
	}

	return nil
}

/**
* queryTx: Ejecuta una consulta en JSON: ignora columnas ocultas en select, order_by y group_by y las rechaza en where; limit omitido es 1000.
* El debug del cliente solo escribe el log; el sql va en la respuesta solo si el modelo o la BD estan en debug.
* @param tx *Tx, query et.Json
* @return et.Json, error
**/
func (s *Ql) queryTx(tx *Tx, query et.Json) (et.Json, error) {
	selects := query.Array("select")
	joins := query.ArrayJson("join")
	where := query.Json("where")
	groups := query.ArrayStr("group_by")
	havings := query.Json("having")
	orderBy := query.Json("order_by")
	page := query.Int("page")
	limit := query.ValInt(1000, "limit")
	debug := query.Bool("debug")
	serverDebug := s.IsDebug || (s.Db != nil && s.Db.IsDebug)

	if debug {
		console.Debug(query.ToEscapeHTML())
	}

	s.setJoins(joins)
	err := s.setQueryWheres(where)
	if err != nil {
		return et.Json{}, err
	}

	result, err := s.
		setGroupBy(groups...).
		setHavings(havings).
		setOrderBy(orderBy).
		setSelects(selects...).
		setDebug(debug || serverDebug).
		setPage(page).
		setLimitTx(tx, limit, serverDebug)
	if err != nil {
		return et.Json{}, err
	}

	return result, nil
}
