package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/timezone"
)

var coreModel *Model

/**
* defineModel: Define e inicia una sola vez el modelo core.models (kind, name, version, definition), donde se guardan las definiciones.
* @return error
**/
func (s *DB) defineModel() error {
	if err := s.defineSchema(); err != nil {
		return err
	}

	if coreModel != nil {
		return nil
	}

	coreModel = NewModel(coreSchema, "models", 1)
	coreModel.DefineColumn(cf.CreatedAt, TypeDataDateTime)
	coreModel.DefineColumn(cf.UpdatedAt, TypeDataDateTime)
	coreModel.DefineColumn("kind", TypeDataText)
	coreModel.DefineColumn("name", TypeDataText)
	coreModel.DefineColumn("version", TypeDataInt)
	coreModel.DefineColumn("definition", TypeDataBytes)
	coreModel.DefineSystemKeyField()
	coreModel.DefinePrimaryKey("kind", "name")
	coreModel.DefineIndex(true,
		"version",
		cf.SystemId,
	)
	if err := coreModel.Init(); err != nil {
		return err
	}

	return nil
}

/**
* getModel: Lee de core.models la definicion guardada de kind y name; item vacio sin error si core.models no esta iniciado.
* @param kind string, name string
* @return et.Item, error
**/
func (s *DB) getModel(kind, name string) (et.Item, error) {
	if coreModel == nil || !coreModel.isInit {
		return et.Item{}, nil
	}

	return coreModel.
		Where("kind").Eq(kind).
		And("name").Eq(name).
		One()
}

/**
* upsertModel: Inserta o actualiza en core.models la definicion de kind y name con sus fechas; no hace nada si core.models no esta iniciado.
* @param kind string, name string, version int, definition []byte
* @return error
**/
func (s *DB) upsertModel(kind, name string, version int, definition []byte) error {
	if coreModel == nil || !coreModel.isInit {
		return nil
	}

	current, err := s.getModel(kind, name)
	if err != nil {
		return err
	}

	now := timezone.Now()
	data := et.Json{
		"kind":       kind,
		"name":       name,
		"version":    version,
		"definition": definition,
	}
	if !current.Ok {
		_, err = coreModel.
			Insert(data).
			BeforeInsert(func(tx *Tx, data et.Json) error {
				data.Set(cf.CreatedAt, now)
				data.Set(cf.UpdatedAt, now)
				return nil
			}).
			Exec()
		if err != nil {
			return err
		}
		return nil
	}

	_, err = coreModel.
		Update(data).
		BeforeUpdate(func(tx *Tx, data et.Json) error {
			data.Set(cf.UpdatedAt, now)
			return nil
		}).
		Where("kind").Eq(kind).
		And("name").Eq(name).
		Exec()
	if err != nil {
		return err
	}
	return nil
}

/**
* deleteModel: Borra de core.models la definicion de kind y name; no hace nada si core.models no esta iniciado.
* @param kind string, name string
* @return error
**/
func (s *DB) deleteModel(kind, name string) error {
	if coreModel == nil || !coreModel.isInit {
		return nil
	}

	_, err := coreModel.
		Delete("kind").Eq(kind).
		And("name").Eq(name).
		Exec()
	if err != nil {
		return err
	}

	return nil
}

/**
* QueryModel: Consulta core.models con el formato JSON de Ql.Query; MSG_DATABASE_NOT_CONCURRENT si core.models no esta iniciado.
* @param search et.Json
* @return interface{}, error
**/
func (s *DB) QueryModel(search et.Json) (interface{}, error) {
	if coreModel == nil || !coreModel.isInit {
		return nil, fmt.Errorf(MSG_DATABASE_NOT_CONCURRENT)
	}

	result, err := coreModel.
		Query(search)
	if err != nil {
		return nil, err
	}

	return result, nil
}
