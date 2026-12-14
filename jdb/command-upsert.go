package jdb

import (
	"fmt"
)

/**
* upsert: Busca el registro por las llaves de la unica fila (getCurrent) y ejecuta el insert o el update con sus hooks.
* Devuelve MSG_MANY_INSERT_DATA si hay mas de una fila.
* @return error
**/
func (s *Command) upsert() error {
	if len(s.Data) != 1 {
		return fmt.Errorf(MSG_MANY_INSERT_DATA)
	}

	data := s.Data[0]
	current, qlWhere, err := s.getCurrent(data)
	if err != nil {
		return err
	}

	if !current.Ok {
		s.Command = Insert
		return s.inserted()
	}

	s.Command = Update
	s.QlWhere = qlWhere
	return s.updated(current)
}
