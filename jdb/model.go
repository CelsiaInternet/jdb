package jdb

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/event"
	"github.com/celsiainternet/elvis/strs"
	"github.com/celsiainternet/elvis/timezone"
	"github.com/google/uuid"
)

type TypeId int

const (
	TpNodeId TypeId = iota
	TpUUId
	TpULId
	TpXId
)

func (s TypeId) Str() string {
	switch s {
	case TpUUId:
		return "uuid"
	case TpULId:
		return "ulid"
	case TpXId:
		return "xid"
	default:
		return "id"
	}
}

var (
	ErrNotInserted = fmt.Errorf("record not inserted")
	ErrNotUpdated  = fmt.Errorf("record not updated")
	ErrNotFound    = fmt.Errorf("record not found")
	ErrNotUpserted = fmt.Errorf("record not inserted or updated")
	ErrDuplicate   = fmt.Errorf("record duplicate")
)

type Model struct {
	Db                  *DB                       `json:"-"`
	schema              *Schema                   `json:"-"`
	Schema              string                    `json:"schema"`
	Table               string                    `json:"table"`
	CreatedAt           time.Time                 `json:"created_at"`
	UpdateAt            time.Time                 `json:"updated_at"`
	Id                  string                    `json:"id"`
	Name                string                    `json:"name"`
	Description         string                    `json:"description"`
	UseCore             bool                      `json:"use_core"`
	Integrity           bool                      `json:"integrity"`
	Columns             []*Column                 `json:"columns"`
	PrimaryKeys         map[string]*Column        `json:"primary_keys"`
	ForeignKeys         map[string]*Relation      `json:"foreign_keys"`
	Indices             map[string]*Index         `json:"indeces"`
	Uniques             map[string]*Column        `json:"uniques"`
	Required            map[string]bool           `json:"required"`
	Detail              map[string]*Relation      `json:"detail"`
	Rollup              map[string]*Rollup        `json:"rollup"`
	SearchFields        []string                  `json:"search_fields"`
	CalcFunction        map[string]DataFunction   `json:"-"`
	CalcFunctionTx      map[string]DataFunctionTx `json:"-"`
	RelationsTo         map[string]*Relation      `json:"-"`
	CreatedAtField      *Column                   `json:"-"`
	UpdatedAtField      *Column                   `json:"-"`
	SystemKeyField      *Column                   `json:"-"`
	StatusField         *Column                   `json:"-"`
	IndexField          *Column                   `json:"-"`
	SourceField         *Column                   `json:"-"`
	ProjectField        *Column                   `json:"-"`
	Version             int                       `json:"version"`
	beforeInsert        []DataFunctionTx          `json:"-"`
	beforeUpdate        []DataFunctionTx          `json:"-"`
	beforeDelete        []DataFunctionTx          `json:"-"`
	afterInsert         []DataFunctionTx          `json:"-"`
	afterUpdate         []DataFunctionTx          `json:"-"`
	afterDelete         []DataFunctionTx          `json:"-"`
	beforeInsertTrigger []TriggerFunctionTx       `json:"-"`
	beforeUpdateTrigger []TriggerFunctionTx       `json:"-"`
	beforeDeleteTrigger []TriggerFunctionTx       `json:"-"`
	afterInsertTrigger  []TriggerFunctionTx       `json:"-"`
	afterUpdateTrigger  []TriggerFunctionTx       `json:"-"`
	afterDeleteTrigger  []TriggerFunctionTx       `json:"-"`
	eventEmiterChannel  chan event.EvenMessage    `json:"-"`
	eventsEmiter        map[string]event.Handler  `json:"-"`
	IsDebug             bool                      `json:"-"`
	isLocked            bool                      `json:"-"`
	isInit              bool                      `json:"-"`
	needMutate          bool                      `json:"-"`
	mu                  sync.RWMutex              `json:"-"` // Columns y Rollup se cambian en caliente (AddRollup, RemoveColumn)
}

/**
* NewTable
* @param db *DB, table string
* @return *Model
**/
func NewTable(db *DB, table string) *Model {
	idx := slices.IndexFunc(db.tables, func(e *Model) bool { return e.Name == table })
	if idx != -1 {
		return db.tables[idx]
	}

	list := strs.Split(table, ".")
	if len(list) < 2 {
		return nil
	}
	name := list[1]
	schemaName := list[0]
	warnName("model", name)

	schema := NewSchema(db, schemaName)
	now := timezone.NowTime()
	result := &Model{
		Db:                  db,
		schema:              schema,
		Schema:              schema.Name,
		Table:               name,
		CreatedAt:           now,
		UpdateAt:            now,
		Id:                  fmt.Sprintf("%s.%s.%s", schema.Db.Name, schema.Name, name),
		Name:                table,
		UseCore:             false,
		Columns:             make([]*Column, 0),
		PrimaryKeys:         make(map[string]*Column),
		ForeignKeys:         make(map[string]*Relation),
		Indices:             make(map[string]*Index),
		Uniques:             make(map[string]*Column),
		Required:            make(map[string]bool),
		Detail:              make(map[string]*Relation),
		Rollup:              make(map[string]*Rollup),
		CalcFunction:        make(map[string]DataFunction),
		CalcFunctionTx:      make(map[string]DataFunctionTx),
		RelationsTo:         make(map[string]*Relation),
		beforeInsert:        []DataFunctionTx{},
		beforeUpdate:        []DataFunctionTx{},
		beforeDelete:        []DataFunctionTx{},
		afterInsert:         []DataFunctionTx{},
		afterUpdate:         []DataFunctionTx{},
		afterDelete:         []DataFunctionTx{},
		beforeInsertTrigger: []TriggerFunctionTx{},
		beforeUpdateTrigger: []TriggerFunctionTx{},
		beforeDeleteTrigger: []TriggerFunctionTx{},
		afterInsertTrigger:  []TriggerFunctionTx{},
		afterUpdateTrigger:  []TriggerFunctionTx{},
		afterDeleteTrigger:  []TriggerFunctionTx{},
		eventEmiterChannel:  make(chan event.EvenMessage),
		eventsEmiter:        make(map[string]event.Handler),
		Version:             1,
		IsDebug:             db.IsDebug,
	}

	db.tables = append(db.tables, result)
	return result
}

/**
* NewModel
* @param schema *Schema, name string, version int
* @return *Model
**/
func NewModel(schema *Schema, name string, version int) *Model {
	idx := slices.IndexFunc(schema.Db.models, func(e *Model) bool { return e.Name == name })
	if idx != -1 {
		return schema.Db.models[idx]
	}

	warnName("model", name)
	now := timezone.NowTime()
	result := &Model{
		Db:                  schema.Db,
		schema:              schema,
		Schema:              schema.Name,
		Table:               name,
		CreatedAt:           now,
		UpdateAt:            now,
		Id:                  fmt.Sprintf("%s.%s.%s", schema.Db.Name, schema.Name, name),
		Name:                name,
		UseCore:             schema.UseCore,
		Columns:             make([]*Column, 0),
		PrimaryKeys:         make(map[string]*Column),
		ForeignKeys:         make(map[string]*Relation),
		Indices:             make(map[string]*Index),
		Uniques:             make(map[string]*Column),
		Required:            make(map[string]bool),
		Detail:              make(map[string]*Relation),
		Rollup:              make(map[string]*Rollup),
		CalcFunction:        make(map[string]DataFunction),
		CalcFunctionTx:      make(map[string]DataFunctionTx),
		RelationsTo:         make(map[string]*Relation),
		beforeInsert:        []DataFunctionTx{},
		beforeUpdate:        []DataFunctionTx{},
		beforeDelete:        []DataFunctionTx{},
		afterInsert:         []DataFunctionTx{},
		afterUpdate:         []DataFunctionTx{},
		afterDelete:         []DataFunctionTx{},
		beforeInsertTrigger: []TriggerFunctionTx{},
		beforeUpdateTrigger: []TriggerFunctionTx{},
		beforeDeleteTrigger: []TriggerFunctionTx{},
		afterInsertTrigger:  []TriggerFunctionTx{},
		afterUpdateTrigger:  []TriggerFunctionTx{},
		afterDeleteTrigger:  []TriggerFunctionTx{},
		eventEmiterChannel:  make(chan event.EvenMessage),
		eventsEmiter:        make(map[string]event.Handler),
		Version:             version,
		IsDebug:             schema.Db.IsDebug,
	}

	schema.addModel(result)
	return result
}

/**
* GetModel
* @param name string
* @return *Model
**/
func (s *Model) GetModel(name string) *Model {
	idx := slices.IndexFunc(s.Db.models, func(e *Model) bool { return e.Name == name })
	if idx != -1 {
		return s.Db.models[idx]
	}

	return nil
}

/**
* Serialize
* @return []byte, error
**/
func (s *Model) serialize() ([]byte, error) {
	result, err := json.Marshal(s)
	if err != nil {
		return []byte{}, err
	}

	return result, nil
}

/**
* Describe
* @return et.Json
**/
func (s *Model) Describe() et.Json {
	definition, err := s.serialize()
	if err != nil {
		return et.Json{}
	}

	result := et.Json{}
	err = json.Unmarshal(definition, &result)
	if err != nil {
		return et.Json{}
	}

	columns := make([]et.Json, 0)
	for _, column := range s.GetColumns() {
		columns = append(columns, column.Describe())
	}

	rollups := map[string]*Rollup{}
	for _, rollup := range s.GetRollups() {
		rollups[rollup.Name] = rollup
	}

	delete(result, "definitions")
	result["kind"] = "model"
	result["columns"] = columns
	result["rollup"] = rollups
	result["primary_keys"] = s.PrimaryKeys
	result["foreign_keys"] = s.ForeignKeys
	result["indices"] = s.Indices
	result["uniques"] = s.Uniques
	result["relations_to"] = s.RelationsTo
	result["required"] = s.Required
	result["system_key_field"] = s.SystemKeyField
	result["status_field"] = s.StatusField
	result["index_field"] = s.IndexField
	result["source_field"] = s.SourceField
	result["project_field"] = s.ProjectField
	result["search_fields"] = s.SearchFields

	return result
}

/**
* Init
* @return error
**/
func (s *Model) Init() error {
	if s.isInit {
		return nil
	}

	if s.SourceField != nil {
		idx := s.SourceField.idx()
		if idx != len(s.GetColumns())-1 && idx != -1 {
			s.moveColumnToEnd(s.SourceField, idx)
		}
	}

	if s.SystemKeyField != nil {
		idx := s.SystemKeyField.idx()
		if idx != len(s.GetColumns())-1 && idx != -1 {
			s.moveColumnToEnd(s.SystemKeyField, idx)
		}
	}

	if s.IndexField != nil {
		idx := s.IndexField.idx()
		if idx != len(s.GetColumns())-1 && idx != -1 {
			s.moveColumnToEnd(s.IndexField, idx)
		}
	}

	go func() {
		for message := range s.eventEmiterChannel {
			s.eventEmiter(message)
		}
	}()

	// Los errores de la carga dicen el modelo (schema.tabla): un panic al arrancar no lo traia
	_, err := s.Db.LoadModel(s)
	if err != nil {
		return withModel(modelLabel(s), err)
	}

	current, err := s.Db.getModel("model", s.Name)
	if err != nil {
		return withModel(modelLabel(s), err)
	}

	if !current.Ok {
		err = s.Save()
	} else {
		err = s.load(current)
	}

	if err != nil {
		return withModel(modelLabel(s), err)
	}

	s.isInit = true
	return nil
}

func (s *Model) load(current et.Item) error {
	var ref Model
	define, err := current.Byte("definition")
	if err != nil {
		return err
	}

	err = json.Unmarshal(define, &ref)
	if err != nil {
		return err
	}

	// SearchFields no se restaura: mandan los de DefineSearch (codigo o config), los mismos con que LoadModel
	// armo el indice de busqueda; los guardados son los del primer arranque.

	// Columnas guardadas que el codigo ya no define: se agregan al modelo para no perderlas.
	for _, col := range ref.Columns {
		if s.getColumn(col.Name) != nil {
			continue
		}

		col.model = s
		s.addColumn(col)
	}

	// Rollups guardados que el codigo no define; With se resuelve al consultar por WithName (getWith).
	for name, rollup := range ref.Rollup {
		_, exists := s.Rollup[name]
		if exists {
			continue
		}

		s.Rollup[name] = rollup
	}

	return nil
}

/**
* Save
* @return error
**/
func (s *Model) Save() error {
	if s == nil {
		return nil
	}

	definition, err := s.serialize()
	if err != nil {
		return err
	}

	err = s.Db.upsertModel("model", s.Name, s.Version, definition)
	if err != nil {
		return err
	}

	return nil
}

/**
* Drop
**/
func (s *Model) Drop() {
	if s.Db == nil {
		return
	}

	for _, detail := range s.RelationsTo {
		model := detail.With
		if model != nil && model.Name != s.Name {
			model.Drop()
		}
	}

	s.Db.DropModel(s)
}

/**
* Empty
**/
func (s *Model) Empty() {
	if s.Db == nil {
		return
	}

	for _, detail := range s.RelationsTo {
		model := detail.With
		if model != nil && model.Name != s.Name {
			model.Empty()
		}
	}

	s.Db.EmptyModel(s)
}

/**
* CheckRequired
* @param data et.Json
* @return error
**/
func (s *Model) CheckRequired(data et.Json) error {
	for name, required := range s.Required {
		if required {
			if data[name] == nil {
				return fmt.Errorf(MSG_REQUIRED_FIELD_REQUIRED, name)
			}
		}
	}

	return nil
}

/**
* GetId
* @param id string
* @return string
**/
func (s *Model) GetId(id string) string {
	if !map[string]bool{"": true, "*": true, "new": true}[id] {
		return id
	}
	return strs.Format(`%s`, uuid.NewString())
}

/**
* GenId
* @return string
**/
func (s *Model) GenId() string {
	return s.GetId("new")
}

/**
* sourceIdx
* @return int
**/
func (s *Model) sourceIdx() int {
	if s.SourceField == nil {
		return -1
	}

	return s.SourceField.idx()
}

/**
* primaryKeyIndex
* @return int
**/
func (s *Model) primaryKeyIndex() int {
	result := -1
	for _, pk := range s.PrimaryKeys {
		if pk.idx() > result {
			result = pk.idx()
		}
	}

	return result
}

/**
* statusIndex
* @return int
**/
func (s *Model) statusIndex() int {
	if s.StatusField == nil {
		return -1
	}

	return s.StatusField.idx()
}

/**
* projectIndex
* @return int
**/
func (s *Model) projectIndex() int {
	if s.ProjectField == nil {
		return -1
	}

	return s.ProjectField.idx()
}

/**
* Debug
* @return *Model
**/
func (s *Model) Debug() *Model {
	s.IsDebug = true

	return s
}

/**
* GetColumns: Copia de las columnas del modelo; se puede recorrer aunque otra rutina agregue o quite columnas.
* @return []*Column
**/
func (s *Model) GetColumns() []*Column {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Clone(s.Columns)
}

/**
* setColumns: Reemplaza las columnas por una lista nueva (nunca cambia la anterior, que pueden estar recorriendo).
* @param change func(columns []*Column) []*Column
**/
func (s *Model) setColumns(change func(columns []*Column) []*Column) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Columns = change(slices.Clone(s.Columns))
}

/**
* addColumn
* @param column *Column
**/
func (s *Model) addColumn(column *Column) {
	s.setColumns(func(columns []*Column) []*Column {
		idx := slices.IndexFunc(columns, func(e *Column) bool { return strings.ToLower(e.Name) == strings.ToLower(column.Name) })
		if idx == -1 {
			columns = append(columns, column)
		}

		return columns
	})
}

/**
* addColumnIdx
* @param column *Column, idx int
**/
func (s *Model) addColumnToIdx(column *Column, idx int) {
	if idx == -1 {
		return
	}

	s.setColumns(func(columns []*Column) []*Column {
		return slices.Insert(columns, idx, column)
	})
}

/**
* moveColumnToEnd
* @param column *Column, idx int
**/
func (s *Model) moveColumnToEnd(column *Column, idx int) {
	s.setColumns(func(columns []*Column) []*Column {
		return slices.Delete(columns, idx, idx+1)
	})
	s.addColumn(column)
}

/**
* RemoveColumn: Quita una columna virtual (atributo, rollup o calculada) y su rollup; las columnas fisicas no se quitan.
* Sirve para las definiciones que se cargan de datos y se borran o renombran con el servicio arriba.
* @param name string
* @return bool, si la quito
**/
func (s *Model) RemoveColumn(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := slices.IndexFunc(s.Columns, func(e *Column) bool { return e.Name == name })
	if idx == -1 || s.Columns[idx].TypeColumn == TpColumn {
		return false
	}

	s.Columns = slices.Delete(slices.Clone(s.Columns), idx, idx+1)
	if _, exists := s.Rollup[name]; exists {
		rollups := maps.Clone(s.Rollup)
		delete(rollups, name)
		s.Rollup = rollups
	}

	return true
}

/**
* GetRollups: Los rollups del modelo (copia), para pasarlos a una consulta con AddRollups o RunQuery.
* @return []*Rollup
**/
func (s *Model) GetRollups() []*Rollup {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Rollup, 0, len(s.Rollup))
	for _, rollup := range s.Rollup {
		result = append(result, rollup)
	}
	slices.SortFunc(result, func(a, b *Rollup) int { return strings.Compare(a.Name, b.Name) })

	return result
}

/**
* getRollup
* @param name string
* @return *Rollup, bool
**/
func (s *Model) getRollup(name string) (*Rollup, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result, exists := s.Rollup[name]
	return result, exists
}

/**
* getColumn
* @param name string
* @return *Column
**/
func (s *Model) getColumn(name string) *Column {
	for _, col := range s.GetColumns() {
		if col.Name == name {
			return col
		}
	}

	return nil
}

/**
* GetField
* @param name string, isCreate bool
* @return *Field
**/
func (s *Model) getField(name string, isCreate bool) *Field {
	getField := func(name string) *Field {
		col := s.getColumn(name)
		if col != nil {
			return GetField(col)
		}

		if !isCreate {
			return nil
		}

		if s.Integrity {
			return nil
		}

		if s.SourceField == nil {
			return nil
		}

		result := newAtribute(s, name, TypeDataText)
		return GetField(result)
	}

	// «campo:alias»: el alias llega del cliente (selects de RunQuery, select/group_by de Ql.Query) y el driver
	// lo escribe en el SQL; si no es un identificador simple, el campo no se resuelve y el select se descarta.
	as := name
	if field, alias, ok := strings.Cut(name, ":"); ok {
		if !ValidAlias(alias) {
			return nil
		}
		name = field
		as = alias
	}

	result := getField(name)
	if result != nil {
		result.As = as
		return result
	}

	return nil
}

/**
* GetField
* @param name string
* @return *Field
**/
func (s *Model) GetField(name string) *Field {
	return s.getField(name, false)
}

/**
* GetFieldOrAtribute: Devuelve el campo; si no existe y el modelo tiene source y no es Integrity, lo resuelve como atributo dinámico.
* @param name string
* @return *Field
**/
func (s *Model) GetFieldOrAtribute(name string) *Field {
	return s.getField(name, true)
}

/**
* Counted
* @return int, error
**/
func (s *Model) CountedTx(tx *Tx) (int, error) {
	all, err := From(s).
		CountedTx(tx)
	if err != nil {
		return 0, err
	}

	return all, nil
}

/**
* Counted
* @return int, error
**/
func (s *Model) Counted() (int, error) {
	return s.CountedTx(nil)
}

/**
* QueryTx
* @param tx *Tx, params et.Json
* @return et.Json, error
**/
func (s *Model) QueryTx(tx *Tx, query et.Json) (et.Json, error) {
	return From(s).
		queryTx(tx, query)
}

/**
* Query
* @param params et.Json
* @return et.Json, error
**/
func (s *Model) Query(params et.Json) (et.Json, error) {
	return s.QueryTx(nil, params)
}
