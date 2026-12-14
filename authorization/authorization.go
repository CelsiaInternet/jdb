package authorization

import (
	"errors"
	"fmt"

	"github.com/celsiainternet/elvis/cache"
	"github.com/celsiainternet/elvis/dt"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/event"
	"github.com/celsiainternet/elvis/middleware"
	"github.com/celsiainternet/elvis/msg"
	"github.com/celsiainternet/elvis/timezone"
	"github.com/celsiainternet/elvis/utility"
	"github.com/celsiainternet/jdb/jdb"
)

type Authorization struct {
	schema           *jdb.Schema
	model            *jdb.Model
	defaultProjectId string
	defaultProfiles  []string
}

var (
	auth        *Authorization
	ErrorInsert = fmt.Errorf(msg.RECORD_FOUND)
)

/**
* Load: Crea el singleton de autorización con Define si aún no existe y lo registra como store de elvis/middleware.
* @param db *jdb.DB, schema string
* @return error
**/
func Load(db *jdb.DB, schema string) error {
	if auth != nil {
		return nil
	}

	var err error
	auth, err = Define(db, schema)
	if err != nil {
		return err
	}

	middleware.SetAuthorizationStore(auth)
	return nil
}

/**
* Define: Carga la caché y define e inicializa el modelo authorizations (project_id, profile_id, method, path); rechaza insertar uno repetido.
* @param db *jdb.DB, schema string
* @return *Authorization, error
**/
func Define(db *jdb.DB, schema string) (*Authorization, error) {
	_, err := cache.Load()
	if err != nil {
		return nil, err
	}

	schemaObj, err := defineSchema(db, schema)
	if err != nil {
		return nil, err
	}

	name := "authorizations"
	model := jdb.NewModel(schemaObj, name, 1)
	model.DefineCreatedAtField()
	model.DefineSystemKeyField()
	model.DefineIndexField()
	model.DefineColumn("project_id", jdb.TypeDataKey)
	model.DefineColumn("profile_id", jdb.TypeDataKey)
	model.DefineColumn("method", jdb.TypeDataText)
	model.DefineColumn("path", jdb.TypeDataText)
	model.DefinePrimaryKey("project_id", "profile_id", "method", "path")
	model.BeforeInsert(func(tx *jdb.Tx, data et.Json) error {
		projectId := data.Str("project_id")
		profileId := data.Str("profile_id")
		method := data.Str("method")
		path := data.Str("path")
		exist, err := model.
			Where("project_id").Eq(projectId).
			And("profile_id").Eq(profileId).
			And("method").Eq(method).
			And("path").Eq(path).
			ItExistsTx(tx)
		if err != nil {
			return err
		}

		if exist {
			return ErrorInsert
		}

		return nil
	})

	if err := model.Init(); err != nil {
		return nil, err
	}

	return &Authorization{
		schema: schemaObj,
		model:  model,
	}, nil
}

/**
* Author: Indica si existe el permiso del perfil sobre method y path en el proyecto; guarda el resultado en la caché dt.
* @param projectId string, profileId string, method string, path string
* @return bool, error
**/
func (s *Authorization) Author(projectId, profileId, method, path string) (bool, error) {
	key := fmt.Sprintf("%s:%s:%s:%s", projectId, profileId, method, path)
	result := dt.Get(key)
	if result.Ok {
		return result.Bool("ok"), nil
	}

	ok, err := s.model.
		Where("project_id").Eq(projectId).
		And("profile_id").Eq(profileId).
		And("method").Eq(method).
		And("path").Eq(path).
		ItExists()
	if err != nil {
		return false, err
	}

	dt.Up(key, et.Item{Ok: ok, Result: et.Json{"ok": ok}})
	return ok, nil
}

/**
* RemoveAuthor: Borra el permiso del perfil sobre method y path, lo quita de la caché dt y publica EVENT_DEL_AUTHORIZATION.
* @param projectId string, profileId string, method string, path string
* @return error
**/
func (s *Authorization) RemoveAuthor(projectId, profileId, method, path string) error {
	key := fmt.Sprintf("%s:%s:%s:%s", projectId, profileId, method, path)
	dt.Drop(key)

	_, err := s.model.
		Delete("project_id").Eq(projectId).
		And("profile_id").Eq(profileId).
		And("method").Eq(method).
		And("path").Eq(path).
		Exec()
	if err != nil {
		return err
	}

	event.Publish(EVENT_DEL_AUTHORIZATION, et.Json{key: key})
	return nil
}

/**
* SetAuthor: Inserta el permiso del perfil sobre method y path (ErrorInsert si ya existe) y lo quita de la caché dt.
* @param projectId string, profileId string, method string, path string
* @return error
**/
func (s *Authorization) SetAuthor(projectId, profileId, method, path string) error {
	if !utility.ValidStr(method, 0, []string{""}) {
		return fmt.Errorf(msg.MSG_ATRIB_REQUIRED, "method")
	}
	if !utility.ValidStr(path, 0, []string{""}) {
		return fmt.Errorf(msg.MSG_ATRIB_REQUIRED, "path")
	}

	key := fmt.Sprintf("%s:%s:%s:%s", projectId, profileId, method, path)
	now := timezone.Now()
	_, err := s.model.
		Insert(et.Json{
			"project_id": projectId,
			"profile_id": profileId,
			"method":     method,
			"path":       path,
		}).
		BeforeInsert(func(tx *jdb.Tx, data et.Json) error {
			data.Set(jdb.CREATED_AT, now)
			return nil
		}).
		One()
	if err != nil {
		return err
	}

	dt.Drop(key)

	return nil
}

/**
* SetPath: Registra method y path con proyecto y perfil vacíos; ignora ErrorInsert si ya existían.
* @param method string, path string
* @return error
**/
func (s *Authorization) SetPath(method, path string) error {
	err := s.SetAuthor("", "", method, path)
	if err != nil && !errors.Is(err, ErrorInsert) {
		return err
	}

	return nil
}

/**
* RemovePath: Borra todos los permisos de method y path, de cualquier proyecto y perfil.
* @param method string, path string
* @return error
**/
func (s *Authorization) RemovePath(method, path string) error {
	_, err := s.model.
		Delete("method").Eq(method).
		And("path").Eq(path).
		Exec()
	if err != nil {
		return err
	}

	return nil
}

/**
* Query: Ejecuta una consulta JSON (Ql.Query) sobre el modelo de autorizaciones.
* @param query et.Json
* @return et.Json, error
**/
func (s *Authorization) Query(query et.Json) (et.Json, error) {
	result, err := jdb.From(s.model).
		Query(query)
	if err != nil {
		return nil, err
	}

	return result, nil
}
