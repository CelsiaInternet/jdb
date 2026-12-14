package sqlite

import (
	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/envar"
	"github.com/celsiainternet/elvis/et"
	jdb "github.com/celsiainternet/jdb/jdb"
	_ "modernc.org/sqlite"
)

/**
* Connection: Database es la ruta del archivo (o ":memory:"); si está vacía se usa "<ConnectParams.Name>.db".
**/
type Connection struct {
	Database string `json:"database"`
	UseCore  bool   `json:"use_core"`
	IsDebug  bool   `json:"is_debug"`
}

/**
* init: Registra el driver sqlite con los parámetros por defecto tomados de las variables de entorno.
**/
func init() {
	jdb.Register(jdb.SqliteDriver, newDriver, jdb.ConnectParams{
		Id:      envar.GetStr("jdb", "DB_ID"),
		Driver:  jdb.SqliteDriver,
		Name:    envar.GetStr("jdb", "DB_NAME"),
		UseCore: envar.GetBool(true, "USE_CORE"),
		IsDebug: envar.GetBool(false, "DEBUG"),
		Params: &Connection{
			Database: envar.GetStr("", "SQLITE_PATH"),
			UseCore:  envar.GetBool(true, "USE_CORE"),
			IsDebug:  envar.GetBool(false, "DEBUG"),
		},
	})
}

/**
* Chain: Devuelve el DSN de modernc.org/sqlite con foreign_keys; para un archivo agrega busy_timeout y WAL.
* @return string, error
**/
func (s *Connection) Chain() (string, error) {
	err := s.Validate()
	if err != nil {
		return "", err
	}

	if s.Database == ":memory:" {
		return "file::memory:?_pragma=foreign_keys(1)", nil
	}

	return "file:" + s.Database + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", nil
}

/**
* ToJson: Devuelve los parámetros de conexión como et.Json (database, use_core, is_debug).
* @return et.Json
**/
func (s *Connection) ToJson() et.Json {
	return et.Json{
		"database": s.Database,
		"use_core": s.UseCore,
		"is_debug": s.IsDebug,
	}
}

/**
* Load: Carga los parámetros de conexión desde un et.Json (database, use_core, is_debug); nunca falla.
* @param params et.Json
* @return error
**/
func (s *Connection) Load(params et.Json) error {
	s.Database = params.Str("database")
	s.UseCore = params.Bool("use_core")
	s.IsDebug = params.Bool("is_debug")

	return nil
}

/**
* Validate: No valida nada: la ruta puede venir vacía y Connect la completa con el nombre de la base.
* @return error
**/
func (s *Connection) Validate() error {
	return nil
}

type Params struct {
	jdb        *jdb.DB
	name       string
	connected  bool
	connection Connection
}

/**
* newDriver: Crea el driver sqlite para la base, con la ruta de SQLITE_PATH y el debug de DEBUG.
* @param db *jdb.DB
* @return jdb.Driver
**/
func newDriver(db *jdb.DB) jdb.Driver {
	return &Params{
		jdb:  db,
		name: jdb.SqliteDriver,
		connection: Connection{
			Database: envar.GetStr("", "SQLITE_PATH"),
			IsDebug:  envar.GetBool(false, "DEBUG"),
		},
	}
}

/**
* Name: Devuelve el nombre del driver.
* @return string
**/
func (s *Params) Name() string {
	return s.name
}

/**
* LoadModel: Crea la tabla y sus índices si no existen; devuelve true si la tabla ya existía (entonces no
* aplica cambios de definición).
* @param model *jdb.Model
* @return bool, error
**/
func (s *Params) LoadModel(model *jdb.Model) (bool, error) {
	exist, err := s.existTable(model)
	if err != nil {
		return false, err
	}

	if exist {
		return true, nil
	}

	statements := []string{s.ddlTable(model, tableName(model))}
	statements = append(statements, s.ddlTableIndex(model)...)
	err = s.exec(model.IsDebug, statements...)
	if err != nil {
		return false, err
	}

	console.LogKF("Model", "Create %s", tableName(model))

	return false, nil
}

/**
* DropModel: Borra la tabla del modelo (DROP TABLE IF EXISTS).
* @param model *jdb.Model
* @return error
**/
func (s *Params) DropModel(model *jdb.Model) error {
	return s.exec(model.IsDebug, s.ddlTableDrop(tableName(model)))
}

/**
* EmptyModel: Borra todas las filas de la tabla del modelo.
* @param model *jdb.Model
* @return error
**/
func (s *Params) EmptyModel(model *jdb.Model) error {
	return s.exec(model.IsDebug, s.ddlTableEmpty(tableName(model)))
}

/**
* MutateModel: Recrea la tabla con la definición actual (tabla _new, copia de las columnas que ya existían, borra la
* vieja y renombra) en una transacción con foreign_keys desactivado, y vuelve a crear los índices.
* @param model *jdb.Model
* @return error
**/
func (s *Params) MutateModel(model *jdb.Model) error {
	table := tableName(model)
	newTable := quoteIdent(tableBase(model) + "_new")
	current, err := s.tableColumns(model)
	if err != nil {
		return err
	}

	statements := []string{
		s.ddlTableDrop(newTable),
		s.ddlTable(model, newTable),
		s.ddlTableInsertTo(model, newTable, table, current),
		s.ddlTableDrop(table),
		s.ddlTableRename(newTable, tableBase(model)),
	}
	statements = append(statements, s.ddlTableIndex(model)...)

	return s.execIsolated(model.IsDebug, statements...)
}
