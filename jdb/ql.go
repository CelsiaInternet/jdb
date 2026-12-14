package jdb

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/celsiainternet/elvis/envar"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/utility"
)

type QlFrom struct {
	*Model
	As string
}

/**
* ToJson: Describe el from en JSON: schema y nombre del modelo, y su alias.
* @return et.Json
**/
func (s *QlFrom) ToJson() et.Json {
	return et.Json{
		"model": et.Json{
			"schema": s.Model.Schema,
			"model":  s.Model.Name,
		},
		"as": s.As,
	}
}

/**
* GetColumnsFields: Campos de las columnas reales (TpColumn) del modelo, con el alias del from; incluye las ocultas.
* @return []*Field
**/
func (s *QlFrom) GetColumnsFields() []*Field {
	result := []*Field{}
	for _, column := range s.Model.GetColumns() {
		if column.TypeColumn != TpColumn {
			continue
		}

		field := GetField(column)
		field.SetFromAs(s.As)
		result = append(result, field)
	}
	return result
}

/**
* DefaultFields: Columnas que trae una consulta sin select explicito: las del primer from menos las ocultas (DefineHidden)
* y las marcadas con Ql.Hidden; una columna oculta solo sale si se pide por nombre.
* @return []*Field
**/
func (s *Ql) DefaultFields() []*Field {
	result := []*Field{}
	if len(s.Froms.Froms) == 0 {
		return result
	}

	for _, field := range s.Froms.Froms[0].GetColumnsFields() {
		if field.Hidden || slices.Contains(s.Hiddens, field.Name) {
			continue
		}
		result = append(result, field)
	}
	return result
}

type QlFroms struct {
	Froms []*QlFrom
	index int
}

/**
* newForms: Crea una lista de froms vacia cuyo primer alias sera A.
* @return *QlFroms
**/
func newForms() *QlFroms {
	return &QlFroms{
		Froms: make([]*QlFrom, 0),
		index: 65,
	}
}

/**
* ToJson: Mapa alias -> nombre del modelo de los froms.
* @return et.Json
**/
func (s *QlFroms) ToJson() et.Json {
	result := et.Json{}
	for _, from := range s.Froms {
		result[from.As] = from.Model.Name
	}
	return result
}

/**
* getField: Resuelve un nombre a campo en los froms, con su alias; si no es un campo definido prueba como ruta JSON
* (_data->'a'->>'b' o _data.a.b). nil si no resuelve.
* @param name string
* @return *Field
**/
func (s *QlFroms) getField(name string) *Field {
	for _, from := range s.Froms {
		result := from.getField(name, false)
		if result != nil {
			result.SetFromAs(from.As)
			return result
		}
	}

	// Ruta JSON (_data->'a'->>'b' o _data.a.b): solo cuando el nombre no es un campo definido.
	for _, from := range s.Froms {
		result := from.getPathField(name)
		if result != nil {
			result.SetFromAs(from.As)
			return result
		}
	}

	return nil
}

/**
* add: Agrega el modelo como from con el siguiente alias (A, B, ...) y lo devuelve.
* @param m *Model
* @return *QlFrom
**/
func (s *QlFroms) add(m *Model) *QlFrom {
	as := string(rune(s.index))
	from := &QlFrom{
		Model: m,
		As:    as,
	}

	s.Froms = append(s.Froms, from)
	s.index++

	return from
}

/**
* getModel: Modelo del from en la posicion idx; panic si idx esta fuera de rango.
* @param idx int
* @return *Model
**/
func (s *QlFroms) getModel(idx int) *Model {
	if s.Froms[idx] == nil {
		return nil
	}

	return s.Froms[idx].Model
}

/**
* getFrom: Busca un from por nombre de modelo o alias (ignora un ":alias" en el nombre); nil si no existe.
* @param name string
* @return *QlFrom
**/
func (s *QlFroms) getFrom(name string) *QlFrom {
	for _, from := range s.Froms {
		split := strings.Split(name, ":")
		if len(split) == 2 {
			name = split[0]
		}
		if from.Model.Name == name || from.As == name {
			return from
		}
	}

	return nil
}

/**
* getFromByIndex: From en la posicion idx; panic si idx esta fuera de rango.
* @param idx int
* @return *QlFrom
**/
func (s *QlFroms) getFromByIndex(idx int) *QlFrom {
	return s.Froms[idx]
}

type TypeSelect int

const (
	Select TypeSelect = iota
	Source
)

type Ql struct {
	*QlWhere
	Id             string                    `json:"id"`
	Db             *DB                       `json:"-"`
	TypeSelect     TypeSelect                `json:"type_select"`
	Froms          *QlFroms                  `json:"froms"`
	Selects        []interface{}             `json:"selects"`
	Rollups        []*Rollup                 `json:"rollups"`
	Joins          []*QlJoin                 `json:"joins"`
	Hiddens        []string                  `json:"hiddens"`
	Details        map[string]*Relation      `json:"details"`
	CalcFunction   map[string]DataFunction   `json:"-"`
	CalcFunctionTx map[string]DataFunctionTx `json:"-"`
	Groups         []*Field                  `json:"group_bys"`
	Havings        *QlWhere                  `json:"havings"`
	Orders         *QlOrder                  `json:"orders"`
	Sheet          int                       `json:"sheet"`
	Offset         int                       `json:"offset"`
	Limit          int                       `json:"limit"`
	Sql            string                    `json:"sql"`
	tx             *Tx                       `json:"-"`
	wg             *sync.WaitGroup           `json:"-"`
	isExists       bool                      `json:"-"`
	isCounted      bool                      `json:"-"`
	rollupCache    map[string]any            `json:"-"`
}

/**
* From: Inicia una consulta sobre un *Model o el nombre de un modelo registrado. Si no existe (o es nil) devuelve un Ql
* sin modelo ni BD: los metodos encadenados no hacen nada y al ejecutarlo devuelve MSG_DATABASE_IS_REQUIRED.
* @param name interface{}
* @return *Ql
**/
func From(name interface{}) *Ql {
	var model *Model
	switch v := name.(type) {
	case *Model:
		model = v
	default:
		str := fmt.Sprintf("%v", v)
		model = GetModel(str)
	}

	tpSelect := Select
	var db *DB
	if model != nil {
		db = model.Db
		if model.SourceField != nil {
			tpSelect = Source
		}
	}

	result := &Ql{
		Id:             utility.UUID(),
		Db:             db,
		TypeSelect:     tpSelect,
		Froms:          newForms(),
		Selects:        make([]interface{}, 0),
		Rollups:        make([]*Rollup, 0),
		Joins:          make([]*QlJoin, 0),
		Hiddens:        make([]string, 0),
		Details:        make(map[string]*Relation, 0),
		CalcFunction:   make(map[string]DataFunction, 0),
		CalcFunctionTx: make(map[string]DataFunctionTx, 0),
		Groups:         make([]*Field, 0),
		Orders:         &QlOrder{Asc: []*Field{}, Desc: []*Field{}},
		Offset:         0,
		Sheet:          0,
		wg:             &sync.WaitGroup{},
	}
	result.QlWhere = newQlWhere()
	result.Havings = newQlWhere()
	if model != nil {
		result.IsDebug = model.IsDebug
		result.Froms.add(model)
	}
	max := envar.GetInt(1000, "DB_RECORD_LIMIT")
	if result.Limit > max {
		result.Limit = max
	}

	return result
}

/**
* Describe: Describe la consulta en JSON: from, join, where, group_by, having, order_by, select, limit y sql.
* @return et.Json
**/
func (s *Ql) Describe() et.Json {
	joins := []et.Json{}
	for _, join := range s.Joins {
		joins = append(joins, join.ToJson())
	}
	return et.Json{
		"from":     s.Froms.ToJson(),
		"join":     joins,
		"where":    s.getWheres(),
		"group_by": s.getGroupsBy(),
		"having":   s.Havings.getWheres(),
		"order_by": s.getOrders(),
		"select":   s.getSelects(),
		"limit":    s.getLimit(),
		"sql":      s.Sql,
	}
}

/**
* beginTx: Devuelve la transaccion de la consulta; si no tiene, abre una nueva y la guarda.
* @return *Tx, error
**/
func (s *Ql) beginTx() (*Tx, error) {
	if s.tx != nil {
		return s.tx, nil
	}

	var err error
	s.tx, err = newTx(s.Db.Db)
	return s.tx, err
}

/**
* Tx: Devuelve la transaccion de la consulta (nil si no se ha ejecutado con una).
* @return *Tx
**/
func (s *Ql) Tx() *Tx {
	return s.tx
}

/**
* setDebug: Activa o desactiva el modo debug de la consulta.
* @param value bool
* @return *Ql
**/
func (s *Ql) setDebug(value bool) *Ql {
	s.IsDebug = value
	return s
}

/**
* Debug: Activa el modo debug de la consulta (registra el SQL).
* @return *Ql
**/
func (s *Ql) Debug() *Ql {
	s.QlWhere.Debug()
	return s
}

/**
* GetModel: Busca un modelo por nombre en la BD de la consulta; nil si la consulta no tiene BD.
* @param name string
* @return *Model
**/
func (s *Ql) GetModel(name string) *Model {
	if s.Db == nil {
		return nil
	}

	return s.Db.GetModel(name)
}
