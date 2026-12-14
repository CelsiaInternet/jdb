package config

import (
	"errors"

	"github.com/celsiainternet/elvis/et"
)

/**
* Get: Devuelve la configuración de tag y stage desde el singleton; error si config no se cargó.
* @param tag string, stage string
* @return et.Item, error
**/
func Get(tag, stage string) (et.Item, error) {
	if cfg == nil {
		return et.Item{}, errors.New(MSG_CONFIG_NOT_DEFINED)
	}

	return cfg.Get(tag, stage)
}

/**
* Set: Inserta o actualiza la configuración de tag y stage en el singleton; error si config no se cargó.
* @param tag string, stage string, config et.Json
* @return error
**/
func Set(tag, stage string, config et.Json) error {
	if cfg == nil {
		return errors.New(MSG_CONFIG_NOT_DEFINED)
	}

	return cfg.Set(tag, stage, config)
}

/**
* Delete: Borra la configuración de tag y stage en el singleton; error si config no se cargó.
* @param tag string, stage string
* @return error
**/
func Delete(tag, stage string) error {
	if cfg == nil {
		return errors.New(MSG_CONFIG_NOT_DEFINED)
	}

	return cfg.Delete(tag, stage)
}

/**
* Query: Ejecuta una consulta JSON (Ql.Query) sobre el modelo de configuración; error si config no se cargó.
* @param query et.Json
* @return et.Json, error
**/
func Query(query et.Json) (et.Json, error) {
	if cfg == nil {
		return et.Json{}, errors.New(MSG_CONFIG_NOT_DEFINED)
	}

	return cfg.Query(query)
}
