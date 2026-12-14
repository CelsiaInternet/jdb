package jdb

import (
	"github.com/celsiainternet/elvis/et"
)

/**
* Insert: Crea un comando insert del modelo con una fila; se ejecuta con Exec/ExecTx.
* @param data et.Json
* @return *Command
**/
func (s *Model) Insert(data et.Json) *Command {
	return NewCommand(s, []et.Json{data}, Insert)
}

/**
* Update: Crea un comando update del modelo con los datos dados; las filas se eligen con Where.
* @param data et.Json
* @return *Command
**/
func (s *Model) Update(data et.Json) *Command {
	return NewCommand(s, []et.Json{data}, Update)
}

/**
* delete: Crea un comando delete del modelo sin condiciones (lo usan Delete y la validacion de ModelCommand).
* @return *Command
**/
func (s *Model) delete() *Command {
	return NewCommand(s, []et.Json{}, Delete)
}

/**
* Delete: Crea un comando delete del modelo y abre una condicion sobre el campo val.
* @param val string
* @return *Command
**/
func (s *Model) Delete(val string) *Command {
	result := s.delete()
	result.Where(val)

	return result
}

/**
* Upsert: Crea un comando upsert del modelo: inserta o actualiza segun exista el registro por sus llaves primarias.
* @param data et.Json
* @return *Command
**/
func (s *Model) Upsert(data et.Json) *Command {
	result := NewCommand(s, []et.Json{data}, Upsert)
	return result
}

/**
* Bulk: Crea un comando insert del modelo con varias filas (Result conserva solo la ultima fila).
* @param data []et.Json
* @return *Command
**/
func (s *Model) Bulk(data []et.Json) *Command {
	return NewCommand(s, data, Insert)
}
