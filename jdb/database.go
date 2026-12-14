package jdb

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/logs"
	"github.com/celsiainternet/elvis/timezone"
	"github.com/celsiainternet/elvis/utility"
)

type DB struct {
	CreatedAt     time.Time     `json:"created_at"`
	UpdateAt      time.Time     `json:"update_at"`
	Id            string        `json:"id"`
	Host          string        `json:"host"`
	Name          string        `json:"name"`
	Description   string        `json:"description"`
	UseCore       bool          `json:"use_core"`
	NodeId        int           `json:"node_id"`
	Db            *sql.DB       `json:"-"`
	connectParams ConnectParams `json:"-"`
	driver        Driver        `json:"-"`
	schemas       []*Schema     `json:"-"`
	models        []*Model      `json:"-"`
	tables        []*Model      `json:"-"`
	isInit        bool          `json:"-"`
	IsDebug       bool          `json:"-"`
}

/**
* NewDatabase: Registra una BD con el driver dado, o devuelve la ya registrada con ese nombre (sin revisar el driver); no conecta.
* MSG_DRIVER_NOT_DEFINED o MSG_DRIVER_NOT_FOUND si el driver falta o no esta registrado.
* @param name string, driver string
* @return *DB, error
**/
func NewDatabase(name, driver string) (*DB, error) {
	idx := slices.IndexFunc(conn.DBS, func(e *DB) bool { return e.Name == name })
	if idx != -1 {
		return conn.DBS[idx], nil
	}

	if driver == "" {
		return nil, fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	if _, ok := conn.Drivers[driver]; !ok {
		return nil, fmt.Errorf(MSG_DRIVER_NOT_FOUND, driver)
	}

	now := timezone.NowTime()
	result := &DB{
		CreatedAt: now,
		UpdateAt:  now,
		Id:        utility.UUID(),
		Name:      name,
		schemas:   make([]*Schema, 0),
		models:    make([]*Model, 0),
	}
	result.driver = conn.Drivers[driver](result)
	conn.DBS = append(conn.DBS, result)

	return result, nil
}

/**
* HealthCheck: Indica si hay conexion y responde al ping.
* @return bool
**/
func (s *DB) HealthCheck() bool {
	if s.Db == nil {
		return false
	}

	err := s.Db.Ping()
	if err != nil {
		return false
	}

	return true
}

/**
* serialize: Serializa la BD a JSON (los campos exportados con tag).
* @return []byte, error
**/
func (s *DB) serialize() ([]byte, error) {
	result, err := json.Marshal(s)
	if err != nil {
		return []byte{}, err
	}

	return result, nil
}

/**
* Ping: Hace ping a la conexion; MSG_DB_NOT_CONNECTED si no hay conexion.
* @return error
**/
func (s *DB) Ping() error {
	if s.Db == nil {
		return fmt.Errorf(MSG_DB_NOT_CONNECTED)
	}

	return s.Db.Ping()
}

/**
* Restore: Cierra la conexion y vuelve a conectar con los parametros guardados; MSG_DB_NOT_CONNECTED si no hay conexion.
* Ojo: Conected no reconecta porque Db sigue asignado tras cerrarla.
* @return error
**/
func (s *DB) Restore() error {
	if s.Db == nil {
		return fmt.Errorf(MSG_DB_NOT_CONNECTED)
	}

	err := s.Db.Close()
	if err != nil {
		return err
	}

	err = s.Conected(s.connectParams)
	if err != nil {
		return err
	}

	return nil
}

/**
* Describe: Descripcion de la BD: sus campos, kind "db", el nombre del driver y la descripcion de cada schema.
* @return et.Json
**/
func (s *DB) Describe() et.Json {
	definition, err := s.serialize()
	if err != nil {
		return et.Json{}
	}

	result := et.Json{}
	err = json.Unmarshal(definition, &result)
	if err != nil {
		return et.Json{}
	}

	var schemas = make([]et.Json, 0)
	for _, schema := range s.schemas {
		schemas = append(schemas, schema.Describe())
	}

	result["kind"] = "db"
	result["schemas"] = schemas
	result["driver"] = s.driver.Name()

	return result
}

/**
* Load: Lee del core la definicion guardada (kind, name) y la decodifica en out; MSG_MODEL_NOT_FOUND si no existe.
* Hoy es no-op: DB.UseCore nunca se asigna.
* @param kind string, name string, out interface{}
* @return error
**/
func (s *DB) Load(kind, name string, out interface{}) error {
	if !s.UseCore || !s.isInit {
		return nil
	}

	item, err := s.getModel(kind, name)
	if err != nil {
		return err
	}

	if !item.Ok {
		return fmt.Errorf(MSG_MODEL_NOT_FOUND, name)
	}

	definition, err := item.Byte("definition")
	if err != nil {
		return err
	}

	if s.IsDebug {
		console.Debug(kind, ":", string(definition))
	}

	err = json.Unmarshal(definition, &out)
	if err != nil {
		return err
	}

	return nil
}

/**
* Save: Guarda la definicion de la BD en el core. Hoy es no-op: DB.UseCore nunca se asigna.
* @return error
**/
func (s *DB) Save() error {
	if !s.UseCore || !s.isInit {
		return nil
	}

	definition, err := s.serialize()
	if err != nil {
		return err
	}

	err = s.upsertModel("db", s.Name, 1, definition)
	if err != nil {
		return err
	}

	return nil
}

/**
* SetDebug: Activa o desactiva el modo debug de la BD.
* @param debug bool
**/
func (s *DB) SetDebug(debug bool) {
	s.IsDebug = debug
}

/**
* Debug: Activa el modo debug de la BD.
**/
func (s *DB) Debug() {
	s.SetDebug(true)
}

/**
* Conected: Abre la conexion con el driver si aun no hay una; MSG_DRIVER_NOT_DEFINED sin driver.
* @param connection ConnectParams
* @return error
**/
func (s *DB) Conected(connection ConnectParams) error {
	if s.driver == nil {
		return fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	if s.Db != nil {
		return nil
	}

	db, err := s.driver.Connect(connection)
	if err != nil {
		return err
	}

	s.Db = db

	return nil
}

/**
* Disconected: Cierra la conexion; MSG_DRIVER_NOT_DEFINED si no hay conexion.
* @return error
**/
func (s *DB) Disconected() error {
	if s.Db == nil {
		return fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	return s.Db.Close()
}

/**
* addSchema: Agrega el schema a la BD si no hay otro con el mismo nombre.
* @param schema *Schema
**/
func (s *DB) addSchema(schema *Schema) {
	idx := slices.IndexFunc(s.schemas, func(e *Schema) bool { return e.Name == schema.Name })
	if idx != -1 {
		return
	}

	s.schemas = append(s.schemas, schema)
}

/**
* GetSchema: Schema por nombre; si no existe crea uno en memoria con NewSchema (nunca devuelve nil para un nombre desconocido).
* @param name string
* @return *Schema
**/
func (s *DB) GetSchema(name string) *Schema {
	idx := slices.IndexFunc(s.schemas, func(e *Schema) bool { return e.Name == name })
	if idx != -1 {
		return s.schemas[idx]
	}

	return NewSchema(s, name)
}

/**
* GetModel: Modelo por «schema.model» o por nombre en los modelos de la BD; nil si no existe.
* @param name string
* @return *Model
**/
func (s *DB) GetModel(name string) *Model {
	split := strings.Split(name, ".")
	if len(split) == 2 {
		schema := s.GetSchema(split[0])
		if schema != nil {
			return schema.GetModel(split[1])
		}
	} else if len(split) == 1 {
		idx := slices.IndexFunc(s.models, func(e *Model) bool { return e.Name == name })
		if idx != -1 {
			return s.models[idx]
		}
	}

	return nil
}

/**
* DropSchema: Elimina las tablas de los modelos del schema y su definicion en el core; MSG_DRIVER_NOT_DEFINED sin driver.
* @param name string
* @return error
**/
func (s *DB) DropSchema(name string) error {
	if s.driver == nil {
		return fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	schema := s.GetSchema(name)
	if schema == nil {
		return fmt.Errorf(MSG_SCHEMA_NOT_FOUND, name)
	}

	for _, model := range schema.models {
		err := s.DropModel(model)
		if err != nil {
			return err
		}
	}

	err := s.deleteModel("schema", name)
	if err != nil {
		return err
	}

	return nil
}

/**
* LoadModel: Crea o carga la tabla del modelo con el driver; devuelve si la tabla ya existia (segun el driver).
* @param model *Model
* @return bool, error
**/
func (s *DB) LoadModel(model *Model) (bool, error) {
	if s.driver == nil {
		return false, fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	return s.driver.LoadModel(model)
}

/**
* MutateModel: Recrea la tabla del modelo con el driver para aplicar cambios de estructura (copia los datos por una tabla backup).
* @param model *Model
* @return error
**/
func (s *DB) MutateModel(model *Model) error {
	if s.driver == nil {
		return fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	return s.driver.MutateModel(model)
}

/**
* DropModel: Elimina la tabla del modelo, lo quita de su schema y borra su definicion del core.
* @param model *Model
* @return error
**/
func (s *DB) DropModel(model *Model) error {
	if s.driver == nil {
		return fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	err := s.driver.DropModel(model)
	if err != nil {
		return err
	}

	schema := s.GetSchema(model.Schema)
	if schema != nil {
		schema.dropModel(model)
	}

	err = s.deleteModel("model", model.Name)
	if err != nil {
		return err
	}

	return nil
}

/**
* EmptyModel: Vacia la tabla del modelo con el driver.
* @param model *Model
* @return error
**/
func (s *DB) EmptyModel(model *Model) error {
	if s.driver == nil {
		return fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	return s.driver.EmptyModel(model)
}

/**
* From: Inicia una consulta sobre la tabla «schema.table» (NewTable crea o reutiliza su modelo); sin punto el Ql queda sin Db.
* @param table string
* @return *Ql
**/
func (s *DB) From(table string) *Ql {
	model := NewTable(s, table)
	return From(model)
}

/**
* Select: Ejecuta la consulta con el driver; los errores llevan el nombre del modelo.
* @param ql *Ql
* @return et.Items, error
**/
func (s *DB) Select(ql *Ql) (et.Items, error) {
	if s.driver == nil {
		return et.Items{}, fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	result, err := s.driver.Select(ql)
	if err != nil {
		return et.Items{}, withModel(ql.Froms.describe(), err)
	}

	return result, nil
}

/**
* Count: Cuenta las filas de la consulta con el driver; los errores llevan el nombre del modelo.
* @param ql *Ql
* @return int, error
**/
func (s *DB) Count(ql *Ql) (int, error) {
	if s.driver == nil {
		return 0, fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	result, err := s.driver.Count(ql)
	if err != nil {
		return 0, withModel(ql.Froms.describe(), err)
	}

	return result, nil
}

/**
* Exists: Indica si la consulta tiene filas; los errores llevan el nombre del modelo.
* @param ql *Ql
* @return bool, error
**/
func (s *DB) Exists(ql *Ql) (bool, error) {
	if s.driver == nil {
		return false, fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	result, err := s.driver.Exists(ql)
	if err != nil {
		return false, withModel(ql.Froms.describe(), err)
	}

	return result, nil
}

/**
* Command: Ejecuta el comando con el driver; ante error lo registra en el log con modelo y SQL y lo devuelve con el nombre del modelo.
* @param command *Command
* @return et.Items, error
**/
func (s *DB) Command(command *Command) (et.Items, error) {
	if s.driver == nil {
		return et.Items{}, fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}

	result, err := s.driver.Command(command)
	if err != nil {
		model := command.From.describe()
		logs.Error("command", errors.New(et.Json{
			"model": model,
			"sql":   command.Sql,
			"error": err.Error(),
		}.ToString()))
		return et.Items{}, withModel(model, err)
	}

	return result, nil
}

/**
* Query: Ejecuta SQL crudo con argumentos enlazados; nunca concatenes entrada del usuario. MSG_DATABASE_NOT_CONNECTED sin conexion.
* @param sql string, arg ...any
* @return et.Items, error
**/
func (s *DB) Query(sql string, arg ...any) (et.Items, error) {
	if s.Db == nil {
		return et.Items{}, fmt.Errorf(MSG_DATABASE_NOT_CONNECTED)
	}

	return Query(s, sql, arg...)
}

/**
* One: Ejecuta SQL crudo y devuelve la primera fila; nunca concatenes entrada del usuario.
* @param sql string, arg ...any
* @return et.Item, error
**/
func (s *DB) One(sql string, arg ...any) (et.Item, error) {
	result, err := s.Query(sql, arg...)
	if err != nil {
		return et.Item{}, err
	}

	return result.First(), nil
}

/**
* JQuery: Ejecuta una consulta JSON (Ql.Query) sobre el modelo del campo from; MSG_MODEL_NOT_FOUND si no existe.
* @param query et.Json
* @return et.Json, error
**/
func (s *DB) JQuery(query et.Json) (et.Json, error) {
	from := query.Str("from")
	model := s.GetModel(from)
	if model == nil {
		return et.Json{}, fmt.Errorf(MSG_MODEL_NOT_FOUND, from)
	}

	result, err := From(model).
		Query(query)
	if err != nil {
		return et.Json{}, err
	}

	return result, nil

}
