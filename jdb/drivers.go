package jdb

import (
	"database/sql"

	"github.com/celsiainternet/elvis/et"
)

const (
	PostgresDriver = "postgres"
	SqliteDriver   = "sqlite"
	MysqlDriver    = "mysql"
	OracleDriver   = "oracle"
)

type Driver interface {
	Name() string
	Connect(connection ConnectParams) (*sql.DB, error)
	/* Model */
	LoadModel(model *Model) (bool, error)
	DropModel(model *Model) error
	EmptyModel(model *Model) error
	MutateModel(model *Model) error
	/* Ql */
	Select(ql *Ql) (et.Items, error)
	Count(ql *Ql) (int, error)
	Exists(ql *Ql) (bool, error)
	/* Command */
	Command(command *Command) (et.Items, error)
}

/**
* Register: Registra la fabrica de un driver y sus parametros por defecto bajo name; lo llama el init() de cada driver.
* @param name string, driver func(db *DB) Driver, params ConnectParams
**/
func Register(name string, driver func(db *DB) Driver, params ConnectParams) {
	conn.Drivers[name] = driver
	conn.Params[name] = params
}
