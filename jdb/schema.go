package jdb

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/timezone"
)

type Schema struct {
	Db          *DB       `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdateAt    time.Time `json:"update_at"`
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UseCore     bool      `json:"use_core"`
	models      []*Model  `json:"-"`
}

/**
* NewSchema: Devuelve el schema con ese nombre si ya existe en la BD; si no, lo crea, lo registra y avisa si el nombre no es simple.
* @param db *DB, name string
* @return *Schema
**/
func NewSchema(db *DB, name string) *Schema {
	idx := slices.IndexFunc(db.schemas, func(e *Schema) bool { return e.Name == name })
	if idx != -1 {
		return db.schemas[idx]
	}

	warnName("schema", name)
	now := timezone.NowTime()
	result := &Schema{
		Db:        db,
		CreatedAt: now,
		UpdateAt:  now,
		Id:        fmt.Sprintf("%s.%s", db.Name, name),
		Name:      name,
		UseCore:   db.UseCore,
		models:    make([]*Model, 0),
	}
	db.addSchema(result)

	return result
}

/**
* addModel: Registra el modelo en la BD y en el schema si aun no esta (por nombre).
* @param model *Model
**/
func (s *Schema) addModel(model *Model) {
	idx := slices.IndexFunc(s.Db.models, func(e *Model) bool { return e.Name == model.Name })
	if idx == -1 {
		s.Db.models = append(s.Db.models, model)
	}

	idx = slices.IndexFunc(s.models, func(e *Model) bool { return e.Name == model.Name })
	if idx == -1 {
		s.models = append(s.models, model)
	}
}

/**
* dropModel: Quita el modelo (por nombre) de la BD y del schema; no toca la tabla.
* @param model *Model
**/
func (s *Schema) dropModel(model *Model) {
	idx := slices.IndexFunc(s.Db.models, func(e *Model) bool { return e.Name == model.Name })
	if idx != -1 {
		s.Db.models = append(s.Db.models[:idx], s.Db.models[idx+1:]...)
	}

	idx = slices.IndexFunc(s.models, func(e *Model) bool { return e.Name == model.Name })
	if idx != -1 {
		s.models = append(s.models[:idx], s.models[idx+1:]...)
	}
}

/**
* serialize: Serializa el schema a JSON.
* @return []byte, error
**/
func (s *Schema) serialize() ([]byte, error) {
	result, err := json.Marshal(s)
	if err != nil {
		return []byte{}, err
	}

	return result, nil
}

/**
* Describe: Devuelve la definicion del schema con kind "schema" y la descripcion de sus modelos.
* @return et.Json
**/
func (s *Schema) Describe() et.Json {
	definition, err := s.serialize()
	if err != nil {
		return et.Json{}
	}

	result := et.Json{}
	err = json.Unmarshal(definition, &result)
	if err != nil {
		return et.Json{}
	}

	var models = make([]et.Json, 0)
	for _, model := range s.models {
		models = append(models, model.Describe())
	}

	result["kind"] = "schema"
	result["models"] = models

	return result
}

/**
* GetModel: Devuelve el modelo del schema con ese nombre, o nil.
* @param name string
* @return *Model
**/
func (s *Schema) GetModel(name string) *Model {
	idx := slices.IndexFunc(s.models, func(e *Model) bool { return e.Name == name })
	if idx != -1 {
		return s.models[idx]
	}

	return nil
}
