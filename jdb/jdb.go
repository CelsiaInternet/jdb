package jdb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"slices"

	"github.com/celsiainternet/elvis/envar"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/response"
	"github.com/celsiainternet/elvis/strs"
)

type JDB struct {
	Os       string                         `json:"os"`
	HostName string                         `json:"host_name"`
	Drivers  map[string]func(db *DB) Driver `json:"-"`
	Params   map[string]ConnectParams       `json:"-"`
	DBS      []*DB                          `json:"-"`
}

var conn *JDB

/**
* init: Crea el singleton conn con el sistema operativo, el nombre del host y los registros vacios de drivers, parametros y BDs.
**/
func init() {
	hostName, err := os.Hostname()
	if err != nil {
		hostName = "unknown"
	}

	conn = &JDB{
		Os:       runtime.GOOS,
		HostName: hostName,
		Drivers:  map[string]func(db *DB) Driver{},
		Params:   map[string]ConnectParams{},
		DBS:      make([]*DB, 0),
	}
}

/**
* Serialize: Serializa el singleton a JSON (os y host_name; drivers, parametros y BDs no se serializan).
* @return []byte, error
**/
func (s *JDB) Serialize() ([]byte, error) {
	result, err := json.Marshal(s)
	if err != nil {
		return []byte{}, err
	}

	return result, nil
}

/**
* Describe: Descripcion del singleton: os, host_name, nombres de los drivers registrados y la descripcion de cada BD.
* @return et.Json
**/
func (s *JDB) Describe() et.Json {
	definition, err := s.Serialize()
	if err != nil {
		return et.Json{}
	}

	result := et.Json{}
	err = json.Unmarshal(definition, &result)
	if err != nil {
		return et.Json{}
	}

	drivers := []string{}
	for key := range s.Drivers {
		drivers = append(drivers, key)
	}

	dbs := []et.Json{}
	for _, db := range s.DBS {
		dbs = append(dbs, db.Describe())
	}

	result["drivers"] = drivers
	result["dbs"] = dbs

	return result
}

/**
* ConnectTo: Valida los parametros, registra (o reutiliza por nombre) la BD y conecta; con UseCore crea los modelos del schema core.
* Ojo: NewDatabase devuelve la BD existente con ese nombre y Conected no reconecta si ya tiene conexion.
* @param connection ConnectParams
* @return *DB, error
**/
func ConnectTo(connection ConnectParams) (*DB, error) {
	err := connection.Params.Validate()
	if err != nil {
		return nil, err
	}

	result, err := NewDatabase(connection.Name, connection.Driver)
	if err != nil {
		return nil, err
	}

	result.Host = connection.HostName
	result.IsDebug = connection.IsDebug
	result.connectParams = connection
	err = result.Conected(connection)
	if err != nil {
		return nil, err
	}

	if !connection.UseCore {
		result.isInit = true
		return result, nil
	}

	err = result.createCore()
	if err != nil {
		return nil, err
	}

	result.isInit = true
	return result, nil
}

/**
* Load: Conecta con el driver de DB_DRIVER (postgres por defecto) y los parametros de su registro (variables de entorno).
* @return *DB, error
**/
func Load() (*DB, error) {
	driverName := envar.GetStr(PostgresDriver, "DB_DRIVER")
	params, err := load(driverName)
	if err != nil {
		return nil, err
	}

	return ConnectTo(*params)
}

/**
* LoadTo: Como Load pero con otro nombre de BD; el host es el primer hostname dado o DB_HOST (se guarda en DB.Host).
* @param database string, hostname ...string
* @return *DB, error
**/
func LoadTo(database string, hostname ...string) (*DB, error) {
	driverName := envar.GetStr(PostgresDriver, "DB_DRIVER")
	params, err := load(driverName)
	if err != nil {
		return nil, err
	}

	if len(hostname) > 0 {
		params.HostName = hostname[0]
	} else {
		params.HostName = envar.GetStr("", "DB_HOST")
	}

	params.Name = database

	return ConnectTo(*params)
}

/**
* Jdb: Devuelve el singleton con los drivers registrados y las BDs abiertas.
* @return *JDB
**/
func Jdb() *JDB {
	return conn
}

/**
* GetDB: BD registrada por nombre; nil si no existe.
* @param name string
* @return *DB
**/
func GetDB(name string) *DB {
	idx := slices.IndexFunc(conn.DBS, func(e *DB) bool { return e.Name == name })
	if idx != -1 {
		return conn.DBS[idx]
	}

	return nil
}

/**
* GetSchema: Busca un schema por nombre: «schema» en la primera BD registrada y «db.schema» en la BD db; nil sin BD.
* Ojo: DB.GetSchema crea en memoria un schema para cualquier nombre desconocido, asi que casi nunca devuelve nil.
* @param name string
* @return *Schema
**/
func GetSchema(name string) *Schema {
	if len(conn.DBS) == 0 {
		return nil
	}

	db := conn.DBS[0]
	schemaName := name
	list := strs.Split(name, ".")
	if len(list) > 1 {
		db = GetDB(list[0])
		schemaName = list[1]
	}

	if db == nil {
		return nil
	}

	return db.GetSchema(schemaName)
}

/**
* GetModel: Busca un modelo por «model» o «schema.model» en la primera BD registrada, o por «db.schema.model»; nil si no existe.
* @param name string
* @return *Model
**/
func GetModel(name string) *Model {
	if len(conn.DBS) == 0 {
		return nil
	}

	db := conn.DBS[0]
	list := strs.Split(name, ".")
	if len(list) == 1 {
		result := db.GetModel(name)
		if result == nil {
			return nil
		}

		return result
	}

	if len(list) == 2 {
		schema := db.GetSchema(list[0])
		if schema == nil {
			return nil
		}

		return schema.GetModel(list[1])
	}

	if len(list) == 3 {
		db = GetDB(list[0])
		if db == nil {
			return nil
		}

		schema := db.GetSchema(list[1])
		if schema == nil {
			return nil
		}

		return schema.GetModel(list[2])
	}

	return nil
}

/**
* define: Responde ModelDefine: describe el model, schema o db indicado en params {type, name}; sin ellos devuelve una ayuda.
* MSG_MODEL_NOT_FOUND, MSG_SCHEMA_NOT_FOUND o MSG_DATABASE_NOT_FOUND si no existe; un type desconocido devuelve {}.
* @param params et.Json
* @return et.Json, error
**/
func define(params et.Json) (et.Json, error) {
	result := et.Json{}
	help := et.Json{
		"help": "It is required this params in the body of the request.",
		"body": et.Json{
			"type": "model",
			"name": "model_name",
		},
	}

	if params.IsEmpty() {
		return help, nil
	}

	kind := params.Str("type")
	if kind == "" {
		return help, nil
	}

	name := params.Str("name")
	if name == "" {
		return help, nil
	}

	switch kind {
	case "model":
		model := GetModel(name)
		if model == nil {
			return et.Json{}, fmt.Errorf(MSG_MODEL_NOT_FOUND, name)
		}

		return model.Describe(), nil
	case "schema":
		schema := GetSchema(name)
		if schema == nil {
			return et.Json{}, fmt.Errorf(MSG_SCHEMA_NOT_FOUND, name)
		}

		return schema.Describe(), nil
	case "db":
		db := GetDB(name)
		if db == nil {
			return et.Json{}, fmt.Errorf(MSG_DATABASE_NOT_FOUND, name)
		}

		return db.Describe(), nil
	}

	return result, nil
}

/**
* describe: Responde ModelDescribe: describe un db, schema, model o field («model.field»); sin kind devuelve ayuda y MSG_KIND_NOT_DEFINED.
* @param kind string, name string
* @return et.Json, error
**/
func describe(kind, name string) (et.Json, error) {
	help := et.Json{
		"message": MSG_KIND_NOT_DEFINED,
		"help":    "Exist four types of objects: db, schema, model and field. It is required at least two params, kind and name.",
		"params": et.Json{
			"kind": "db",
			"name": "name",
		},
	}

	if kind == "" {
		return help, fmt.Errorf(MSG_KIND_NOT_DEFINED)
	}

	switch kind {
	case "db":
		result := GetDB(name)
		if result == nil {
			return et.Json{}, fmt.Errorf(MSG_DATABASE_NOT_FOUND, name)
		}

		return result.Describe(), nil
	case "schema":
		result := GetSchema(name)
		if result == nil {
			return et.Json{}, fmt.Errorf(MSG_SCHEMA_NOT_FOUND, name)
		}

		return result.Describe(), nil
	case "model":
		result := GetModel(name)
		if result == nil {
			return et.Json{}, fmt.Errorf(MSG_MODEL_NOT_FOUND, name)
		}

		return result.Describe(), nil
	case "field":
		list := strs.Split(name, ".")
		if len(list) != 2 {
			return et.Json{
				"message": fmt.Sprintf(MSG_INVALID_NAME, name),
				"help":    "It is required at least two parts in the name of the field, first part is the name of model and second is field name.",
				"example": "model.field",
			}, fmt.Errorf(MSG_INVALID_NAME, name)
		}

		model := GetModel(list[0])
		if model == nil {
			return et.Json{}, fmt.Errorf(MSG_MODEL_NOT_FOUND, list[0])
		}

		field := model.getField(list[1], false)
		if field == nil {
			return et.Json{}, fmt.Errorf(MSG_FIELD_NOT_FOUND, list[1])
		}

		return field.Describe(), nil
	}

	return help, nil
}

/**
* commandsTx: Ejecuta los comandos de ModelCommand por modelo ({"schema.model": {insert|bulk|update|delete|upsert, where}}).
* Valida antes los where de todos (MSG_WHERE_FIELD_NOT_FOUND, MSG_QUERY_HIDDEN_FIELD) y no escribe nada si falla; sin tx no es atomico entre comandos. Devuelve las filas sin campos ocultos.
* @param tx *Tx, params et.Json
* @return et.Items, error
**/
func commandsTx(tx *Tx, params et.Json) (et.Items, error) {
	help := et.Json{
		"message": MSG_INVALID_MODEL_PARAM,
		"help":    "It is required this params.",
		"params": et.Json{
			"name_model": et.Json{
				"insert": et.Json{},
				"update": et.Json{},
				"delete": et.Json{},
				"where":  et.Json{},
			},
		},
	}

	// Validacion previa: un where con una llave desconocida o un campo oculto corta antes de escribir nada (con
	// varios modelos o con insert y update en el mismo, ningun comando llega a ejecutarse).
	for name := range params {
		model := GetModel(name)
		if model == nil {
			return et.Items{}, fmt.Errorf(MSG_MODEL_NOT_FOUND, name)
		}

		param := params.Json(name)
		if param["update"] == nil && param["delete"] == nil && param["upsert"] == nil {
			continue
		}

		where := param.Json("where")
		err := model.delete().setWheres(where)
		if err != nil {
			return et.Items{}, err
		}
	}

	result := et.Items{}
	for name := range params {
		model := GetModel(name)
		if model == nil {
			return et.Items{}, fmt.Errorf(MSG_MODEL_NOT_FOUND, name)
		}

		param := params.Json(name)
		if param.IsEmpty() {
			return et.Items{}, fmt.Errorf(help.ToString())
		}

		debug := param.ValBool(false, "debug")

		if param["insert"] != nil {
			data := param.Json("insert")
			item, err := model.
				Insert(data).
				setDebug(debug).
				ExecTx(tx)
			if err != nil {
				return et.Items{}, err
			}

			result.AddMany(hideRows(model, item.Result))
		}

		if param["update"] != nil {
			data := param.Json("update")
			where := param.Json("where")
			command := model.Update(data)
			err := command.setWheres(where)
			if err != nil {
				return et.Items{}, err
			}

			items, err := command.
				setDebug(debug).
				ExecTx(tx)
			if err != nil {
				return et.Items{}, err
			}

			result.AddMany(hideRows(model, items.Result))
		}

		if param["delete"] != nil {
			where := param.Json("where")
			command := model.delete()
			err := command.setWheres(where)
			if err != nil {
				return et.Items{}, err
			}

			items, err := command.
				setDebug(debug).
				ExecTx(tx)
			if err != nil {
				return et.Items{}, err
			}

			result.AddMany(hideRows(model, items.Result))
		}

		if param["bulk"] != nil {
			data := param.ArrayJson("bulk")
			items, err := model.
				Bulk(data).
				setDebug(debug).
				ExecTx(tx)
			if err != nil {
				return et.Items{}, err
			}

			result.AddMany(hideRows(model, items.Result))
		}

		if param["upsert"] != nil {
			where := param.Json("where")
			data := param.Json("upsert")
			command := model.Upsert(data)
			err := command.setWheres(where)
			if err != nil {
				return et.Items{}, err
			}

			items, err := command.
				setDebug(debug).
				ExecTx(tx)
			if err != nil {
				return et.Items{}, err
			}

			result.AddMany(hideRows(model, items.Result))
		}
	}

	return result, nil
}

/**
* hideRows: Quita de las filas los campos ocultos del modelo (DefineHidden, idx, jdbid), en la raiz y dentro de _data; modifica las filas recibidas.
* @param model *Model, rows []et.Json
* @return []et.Json
**/
func hideRows(model *Model, rows []et.Json) []et.Json {
	hidden := []string{}
	for _, column := range model.GetColumns() {
		if column.Hidden {
			hidden = append(hidden, column.Name)
		}
	}

	if len(hidden) == 0 {
		return rows
	}

	for _, row := range rows {
		var source map[string]interface{}
		switch data := row[SOURCE].(type) {
		case et.Json:
			source = data
		case map[string]interface{}:
			source = data
		}

		for _, name := range hidden {
			delete(row, name)
			if source != nil {
				delete(source, name)
			}
		}
	}

	return rows
}

/**
* ModelDefine: Handler HTTP: devuelve la definicion del model, schema o db pedido en el body {params: {type, name}}.
* @param w http.ResponseWriter, r *http.Request
**/
//
// Deprecated: ModelDefine expone cualquier modelo registrado en la BD (incluidos los de core) sin lista blanca ni control
// de acceso: quien lo monte en un router da a sus clientes la definicion de toda la base. Monta handlers propios por modelo.
// Se conserva por compatibilidad y se quitara en una version mayor.
func ModelDefine(w http.ResponseWriter, r *http.Request) {
	body, err := response.GetBody(r)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	params := body.Json("params")
	result, err := define(params)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, r, http.StatusOK, result)
}

/**
* ModelQuery: Handler HTTP: ejecuta Ql.Query sobre el modelo del campo from del body y responde el resultado.
* @param w http.ResponseWriter, r *http.Request
**/
//
// Deprecated: ModelQuery expone cualquier modelo registrado en la BD (incluidos los de core) sin lista blanca ni control
// de acceso: quien lo monte en un router da a sus clientes lectura de toda la base. Monta handlers propios por modelo.
// Se conserva por compatibilidad y se quitara en una version mayor.
func ModelQuery(w http.ResponseWriter, r *http.Request) {
	body, err := response.GetBody(r)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	from := body.Str("from")
	model := GetModel(from)
	if model == nil {
		response.HTTPError(w, r, http.StatusBadRequest, fmt.Errorf(MSG_MODEL_NOT_FOUND, from).Error())
		return
	}

	result, err := From(model).
		queryTx(nil, body)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	response.ANY(w, r, http.StatusOK, result)
}

/**
* ModelCommand: Handler HTTP: ejecuta los comandos del body con commandsTx y responde las filas afectadas (sin campos ocultos).
* @param w http.ResponseWriter, r *http.Request
**/
//
// Deprecated: ModelCommand expone cualquier modelo registrado en la BD (incluidos los de core) sin lista blanca ni control
// de acceso: quien lo monte en un router da a sus clientes escritura (insert, update, delete, upsert) de toda la base. Monta handlers propios por modelo.
// Se conserva por compatibilidad y se quitara en una version mayor.
func ModelCommand(w http.ResponseWriter, r *http.Request) {
	body, err := response.GetBody(r)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	result, err := commandsTx(nil, body)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	response.ANY(w, r, http.StatusOK, result)
}

/**
* ModelDescribe: Handler HTTP: describe el db, schema, model o field pedido en el body {kind, name}.
* @param w http.ResponseWriter, r *http.Request
**/
//
// Deprecated: ModelDescribe expone cualquier modelo registrado en la BD (incluidos los de core) sin lista blanca ni control
// de acceso: quien lo monte en un router da a sus clientes la descripcion de toda la base. Monta handlers propios por modelo.
// Se conserva por compatibilidad y se quitara en una version mayor.
func ModelDescribe(w http.ResponseWriter, r *http.Request) {
	body, err := response.GetBody(r)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	kind := body.Str("kind")
	name := body.Str("name")
	result, err := describe(kind, name)
	if err != nil {
		response.JSON(w, r, http.StatusBadRequest, result)
		return
	}

	response.JSON(w, r, http.StatusOK, result)
}

/**
* JSQL: Handler HTTP stub: responde el mismo body que recibe.
* @param w http.ResponseWriter, r *http.Request
**/
//
// Deprecated: JSQL es un stub que devuelve el body recibido; no ejecuta nada. Como los demas handlers genericos
// de este paquete (ModelQuery, ModelCommand, ...), no tiene lista blanca ni control de acceso. Se quitara en una
// version mayor.
func JSQL(w http.ResponseWriter, r *http.Request) {
	body, err := response.GetBody(r)
	if err != nil {
		response.HTTPError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	result := body

	response.JSON(w, r, http.StatusOK, result)
}
