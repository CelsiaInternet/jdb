package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/envar"
	jdb "github.com/celsiainternet/jdb/jdb"
	"github.com/lib/pq"
)

/**
* connectTo: Abre la conexion con el DSN y comprueba que responde (Ping).
* @param chain string
* @return *sql.DB, error
**/
func (s *Params) connectTo(chain string) (*sql.DB, error) {
	db, err := sql.Open(s.name, chain)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

/**
* ExistDatabase: Indica si la base existe en pg_database (comparacion sin mayusculas).
* @param db *sql.DB, name string
* @return bool, error
**/
func (s *Params) ExistDatabase(db *sql.DB, name string) (bool, error) {
	sql := `
	SELECT EXISTS(
	SELECT 1
	FROM pg_database
	WHERE UPPER(datname) = UPPER($1));`
	rows, err := db.Query(sql, name)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	items := jdb.RowsToItems(rows)

	if items.Count == 0 {
		return false, nil
	}

	return items.Bool(0, "exists"), nil
}

/**
* createDatabaseSql: Sentencia CREATE DATABASE con el nombre como identificador entre comillas (conserva mayusculas).
* @param name string
* @return string
**/
func createDatabaseSql(name string) string {
	return fmt.Sprintf(`CREATE DATABASE %s;`, pq.QuoteIdentifier(name))
}

/**
* dropDatabaseSql: Sentencia DROP DATABASE con el nombre como identificador entre comillas.
* @param name string
* @return string
**/
func dropDatabaseSql(name string) string {
	return fmt.Sprintf(`DROP DATABASE %s;`, pq.QuoteIdentifier(name))
}

/**
* CreateDatabase: Crea la base si no existe.
* @param db *sql.DB, name string
* @return error
**/
func (s *Params) CreateDatabase(db *sql.DB, name string) error {
	exist, err := s.ExistDatabase(db, name)
	if err != nil {
		return err
	}

	if exist {
		return nil
	}

	sql := createDatabaseSql(name)
	_, err = db.Exec(sql)
	if err != nil {
		return err
	}

	console.LogKF(s.name, `Database %s created`, name)

	return nil
}

/**
* DropDatabase: Borra la base si existe.
* @param db *sql.DB, name string
* @return error
**/
func (s *Params) DropDatabase(db *sql.DB, name string) error {
	exist, err := s.ExistDatabase(db, name)
	if err != nil {
		return err
	}

	if !exist {
		return nil
	}

	sql := dropDatabaseSql(name)
	_, err = db.Exec(sql)
	if err != nil {
		return err
	}

	console.LogKF(s.name, `Database %s droped`, name)

	return nil
}

/**
* Connect: Se conecta a la base "postgres" para crear la base de la conexion si no existe, luego abre la conexion a
* esa base y configura el pool (DB_MAX_OPEN_CONNS, DB_MAX_IDLE_CONNS, DB_CONN_MAX_LIFETIME, DB_CONN_MAX_IDLE_TIME).
* @param connection jdb.ConnectParams
* @return *sql.DB, error
**/
func (s *Params) Connect(connection jdb.ConnectParams) (*sql.DB, error) {
	if s.jdb == nil {
		return nil, fmt.Errorf(MSG_JDB_NOT_DEFINED)
	}

	params := connection.Params.(*Connection)
	if connection.HostName != "" {
		params.Host = connection.HostName
	}
	params.Database = connection.Name

	defaultChain, err := params.defaultChain()
	if err != nil {
		return nil, err
	}

	db, err := s.connectTo(defaultChain)
	if err != nil {
		return nil, err
	}

	err = s.CreateDatabase(db, params.Database)
	if err != nil {
		return nil, err
	}

	if db != nil {
		err := db.Close()
		if err != nil {
			return nil, err
		}
	}

	chain, err := params.Chain()
	if err != nil {
		return nil, err
	}

	db, err = s.connectTo(chain)
	if err != nil {
		return nil, err
	}

	maxOpenConns := envar.GetInt(3, "DB_MAX_OPEN_CONNS")
	maxIdleConns := envar.GetInt(1, "DB_MAX_IDLE_CONNS")
	connMaxLifetime := time.Duration(envar.GetInt(30, "DB_CONN_MAX_LIFETIME")) * time.Minute
	connMaxIdleTime := time.Duration(envar.GetInt(5, "DB_CONN_MAX_IDLE_TIME")) * time.Minute
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetConnMaxIdleTime(connMaxIdleTime)

	s.connected = db != nil
	console.LogKF(s.name, `Connected to %s:%s`, params.Host, params.Database)

	return db, nil
}
