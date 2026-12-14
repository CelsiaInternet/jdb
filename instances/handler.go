package instances

import (
	"errors"

	"github.com/celsiainternet/elvis/et"
)

/**
* Get: Lee la definición guardada con ese id en dest desde el singleton; error si instances no se cargó.
* @param id string, dest any
* @return bool, error
**/
func Get(id string, dest any) (bool, error) {
	if inst == nil {
		return false, errors.New("instance not found")
	}

	return inst.Get(id, dest)
}

/**
* Set: Guarda obj con ese id y tag desde el singleton; error si instances no se cargó.
* @param id string, tag string, obj any
* @return error
**/
func Set(id, tag string, obj any) error {
	if inst == nil {
		return errors.New("instance not found")
	}

	return inst.Set(id, tag, obj)
}

/**
* Delete: Borra la instancia con ese id desde el singleton; error si instances no se cargó.
* @param id string
* @return error
**/
func Delete(id string) error {
	if inst == nil {
		return errors.New("instance not found")
	}

	return inst.Delete(id)
}

/**
* Query: Ejecuta una consulta JSON (Ql.Query) sobre las instancias; error si instances no se cargó.
* @param query et.Json
* @return et.Json, error
**/
func Query(query et.Json) (et.Json, error) {
	if inst == nil {
		return et.Json{}, errors.New("instance not found")
	}

	return inst.Query(query)
}
