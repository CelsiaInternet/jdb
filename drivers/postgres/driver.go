package postgres

import (
	"fmt"
	"net"
	"net/url"
	"slices"
	"strconv"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/envar"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/strs"
	"github.com/celsiainternet/elvis/utility"
	jdb "github.com/celsiainternet/jdb/jdb"
	_ "github.com/lib/pq"
)

type Connection struct {
	Database string `json:"database"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	App      string `json:"app"`
	UseCore  bool   `json:"use_core"`
	Version  int    `json:"version"`
	IsDebug  bool   `json:"is_debug"`
	// SSLMode: sslmode de lib/pq (disable, allow, prefer, require, verify-ca, verify-full). Vacio = disable.
	SSLMode string `json:"ssl_mode"`
}

// sslModes: modos de sslmode que acepta lib/pq.
var sslModes = []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}

// DEFAULT_SSLMODE: sslmode cuando no se configura (DB_SSLMODE); se conserva el de antes para no romper bases sin TLS.
const DEFAULT_SSLMODE = "disable"

/**
* init: Registra el driver postgres en jdb con los parametros por defecto leidos de las variables de entorno
* (DB_NAME, DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, APP_NAME, USE_CORE, DB_VERSION, DEBUG, DB_SSLMODE).
**/
func init() {
	jdb.Register(jdb.PostgresDriver, newDriver, jdb.ConnectParams{
		Id:      envar.GetStr("jdb", "DB_ID"),
		Driver:  jdb.PostgresDriver,
		Name:    envar.GetStr("jdb", "DB_NAME"),
		UseCore: envar.GetBool(true, "USE_CORE"),
		IsDebug: envar.GetBool(false, "DEBUG"),
		Params: &Connection{
			Database: envar.GetStr("jdb", "DB_NAME"),
			Host:     envar.GetStr("localhost", "DB_HOST"),
			Port:     envar.GetInt(5432, "DB_PORT"),
			Username: envar.GetStr("admin", "DB_USER"),
			Password: envar.GetStr("admin", "DB_PASSWORD"),
			App:      envar.GetStr("jdb", "APP_NAME"),
			UseCore:  envar.GetBool(true, "USE_CORE"),
			Version:  envar.GetInt(13, "DB_VERSION"),
			IsDebug:  envar.GetBool(false, "DEBUG"),
			SSLMode:  envar.GetStr(DEFAULT_SSLMODE, "DB_SSLMODE"),
		},
	})
}

/**
* sslMode: Modo SSL efectivo de la conexion (DEFAULT_SSLMODE si esta vacio).
* @return string
**/
func (s *Connection) sslMode() string {
	if s.SSLMode == "" {
		return DEFAULT_SSLMODE
	}

	return s.SSLMode
}

/**
* chainTo: Arma el DSN postgres://usuario:clave@host:puerto/base?sslmode=...&application_name=... con net/url:
* usuario, clave, base y parametros quedan escapados; con valores simples da el mismo texto que el formato anterior.
* @param database string
* @return string
**/
func (s *Connection) chainTo(database string) string {
	query := "sslmode=" + url.QueryEscape(s.sslMode()) + "&application_name=" + url.QueryEscape(s.App)
	result := url.URL{
		Scheme:   jdb.PostgresDriver,
		User:     url.UserPassword(s.Username, s.Password),
		Host:     net.JoinHostPort(s.Host, strconv.Itoa(s.Port)),
		Path:     "/" + database,
		RawQuery: query,
	}

	return result.String()
}

/**
* Chain: Valida la conexion (Validate) y devuelve el DSN hacia su base (Database).
* @return string, error
**/
func (s *Connection) Chain() (string, error) {
	err := s.Validate()
	if err != nil {
		return "", err
	}

	result := s.chainTo(s.Database)

	return result, nil
}

/**
* defaultChain: DSN hacia la base "postgres", que se usa para crear la base de la conexion; solo valida el sslmode.
* @return string, error
**/
func (s *Connection) defaultChain() (string, error) {
	err := s.validateSSLMode()
	if err != nil {
		return "", err
	}

	return s.chainTo("postgres"), nil
}

/**
* ToJson: Parametros de la conexion como et.Json (incluye la contraseña en claro).
* @return et.Json
**/
func (s *Connection) ToJson() et.Json {
	return et.Json{
		"database": s.Database,
		"host":     s.Host,
		"port":     s.Port,
		"username": s.Username,
		"password": s.Password,
		"app":      s.App,
		"version":  s.Version,
		"use_core": s.UseCore,
		"is_debug": s.IsDebug,
		"ssl_mode": s.SSLMode,
	}
}

/**
* Load: Carga los parametros de la conexion desde un et.Json y valida el sslmode. Advertencia: hoy siempre devuelve
* error, porque las comprobaciones con utility.ValidStr estan invertidas (un valor valido se reporta como requerido).
* @param params et.Json
* @return error
**/
func (s *Connection) Load(params et.Json) error {
	database := params.Str("database")
	if utility.ValidStr(database, 0, []string{}) {
		return fmt.Errorf("database is required")
	}

	host := params.Str("host")
	if utility.ValidStr(host, 0, []string{}) {
		return fmt.Errorf("host is required")
	}

	port := params.Int("port")
	if port == 0 {
		return fmt.Errorf("port is required")
	}

	username := params.Str("username")
	if utility.ValidStr(username, 0, []string{}) {
		return fmt.Errorf("username is required")
	}

	password := params.Str("password")
	if utility.ValidStr(password, 0, []string{}) {
		return fmt.Errorf("password is required")
	}

	app := params.Str("app")
	if utility.ValidStr(app, 0, []string{}) {
		return fmt.Errorf("app is required")
	}

	useCore := params.Bool("use_core")
	if useCore == false {
		return fmt.Errorf("use_core is required")
	}

	version := params.Int("version")
	if version == 0 {
		return fmt.Errorf("version is required")
	}

	s.Database = database
	s.Host = host
	s.Port = port
	s.Username = username
	s.Password = password
	s.App = app
	s.UseCore = useCore
	s.Version = version
	s.IsDebug = params.Bool("is_debug")
	s.SSLMode = params.Str("ssl_mode")

	return s.validateSSLMode()
}

/**
* Validate: Error si falta la base, el host, el puerto, el usuario, la contraseña o la app, o si el sslmode no es valido.
* @return error
**/
func (s *Connection) Validate() error {
	if s.Database == "" {
		return fmt.Errorf("database is required")
	}
	if s.Host == "" {
		return fmt.Errorf("host is required")
	}
	if s.Port == 0 {
		return fmt.Errorf("port is required")
	}
	if s.Username == "" {
		return fmt.Errorf("username is required")
	}

	if s.Password == "" {
		return fmt.Errorf("password is required")
	}

	if s.App == "" {
		return fmt.Errorf("app is required")
	}

	return s.validateSSLMode()
}

/**
* validateSSLMode: Error si SSLMode no es uno de los modos de lib/pq (sslModes); vacio es valido (disable).
* @return error
**/
func (s *Connection) validateSSLMode() error {
	if s.SSLMode == "" || slices.Contains(sslModes, s.SSLMode) {
		return nil
	}

	return fmt.Errorf(MSG_SSLMODE_INVALID, s.SSLMode)
}

type Params struct {
	jdb        *jdb.DB
	name       string
	version    int
	connected  bool
	connection Connection
}

/**
* newDriver: Crea el driver postgres para la base, con una conexion por defecto leida de las variables de entorno.
* @param db *jdb.DB
* @return jdb.Driver
**/
func newDriver(db *jdb.DB) jdb.Driver {
	return &Params{
		jdb:  db,
		name: jdb.PostgresDriver,
		connection: Connection{
			Database: envar.GetStr("test", "DB_NAME"),
			Host:     envar.GetStr("localhost", "DB_HOST"),
			Port:     envar.GetInt(5432, "DB_PORT"),
			Username: envar.GetStr("admin", "DB_USER"),
			Password: envar.GetStr("admin", "DB_PASSWORD"),
			App:      envar.GetStr("jdb", "APP_NAME"),
			Version:  envar.GetInt(13, "DB_VERSION"),
			IsDebug:  envar.GetBool(false, "DEBUG"),
			SSLMode:  envar.GetStr(DEFAULT_SSLMODE, "DB_SSLMODE"),
		},
	}
}

/**
* Name: Nombre del driver (jdb.PostgresDriver).
* @return string
**/
func (s *Params) Name() string {
	return s.name
}

/**
* LoadModel: Asegura el schema y la tabla del modelo. Si la tabla no existe crea tabla, indices, llaves y busqueda y
* devuelve false; si ya existe solo aplica el DDL de busqueda (ddlSearch) y devuelve true: columnas, indices y llaves
* nuevos no se aplican (usar MutateModel).
* @param model *jdb.Model
* @return bool, error
**/
func (s *Params) LoadModel(model *jdb.Model) (bool, error) {
	err := s.loadSchema(model.Schema)
	if err != nil {
		return false, err
	}

	exist, err := s.existTable(model.Schema, model.Table)
	if err != nil {
		return false, err
	}

	sqlSearch := ddlSearch(model)
	if exist {
		// La busqueda (DefineSearch) se asegura tambien en tablas ya creadas (indice de los campos actuales y borrado
		// de los de campos anteriores): su DDL es idempotente.
		if sqlSearch == "" {
			return true, nil
		}

		if model.IsDebug {
			console.Debug(sqlSearch)
		}

		_, err = jdb.Query(s.jdb, sqlSearch)
		if err != nil {
			return true, err
		}

		return true, nil
	}

	sql := s.ddlTable(model)
	sqlIndex := s.ddlTableIndex(model)
	sql = strs.Append(sql, sqlIndex, "\n")
	sql = strs.Append(sql, sqlSearch, "\n")
	if model.IsDebug {
		console.Debug(sql)
	}

	_, err = jdb.Query(s.jdb, sql)
	if err != nil {
		return false, err
	}

	console.LogKF("Model", "Create %s", tableName(model))

	return false, nil
}

/**
* DropModel: Borra la tabla del modelo con DROP TABLE IF EXISTS … CASCADE.
* @param model *jdb.Model
* @return error
**/
func (s *Params) DropModel(model *jdb.Model) error {
	sql := s.ddlTableDrop(tableName(model))
	if model.IsDebug {
		console.Debug(sql)
	}

	_, err := jdb.Query(s.jdb, sql)
	if err != nil {
		return err
	}

	return nil
}

/**
* EmptyModel: Vacia la tabla del modelo con TRUNCATE TABLE … CASCADE.
* @param model *jdb.Model
* @return error
**/
func (s *Params) EmptyModel(model *jdb.Model) error {
	sql := s.ddlTableEmpty(tableName(model))
	if model.IsDebug {
		console.Debug(sql)
	}

	_, err := jdb.Query(s.jdb, sql)
	if err != nil {
		return err
	}

	return nil
}

/**
* MutateModel: Recrea la tabla con la definicion actual: la renombra a <tabla>_backup, crea la nueva, copia las
* columnas, crea indices y llaves y borra la copia, en una sola ejecucion. Hoy falla con "<modelo>_pk already exists"
* porque la tabla copia conserva el nombre de la restriccion.
* @param model *jdb.Model
* @return error
**/
func (s *Params) MutateModel(model *jdb.Model) error {
	backupName := strs.Format(`%s_backup`, model.Table)
	backupTable := quoteTable(model.Schema, backupName)
	sql := "\n"
	sql = strs.Append(sql, s.ddlTableRename(model, backupName), "\n")
	sql = strs.Append(sql, s.ddlTable(model), "\n")
	sql = strs.Append(sql, s.ddlTableInsertTo(model, backupTable), "\n\n")
	sql = strs.Append(sql, s.ddlTableIndex(model), "\n\n")
	sql = strs.Append(sql, s.ddlTableDrop(backupTable), "\n\n")
	if model.IsDebug {
		console.Debug(sql)
	}

	_, err := jdb.Query(s.jdb, sql)
	if err != nil {
		return err
	}

	return nil
}
