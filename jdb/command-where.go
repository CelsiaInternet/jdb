package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
)

/**
* Where
* @param field string
* @return *Command
**/
func (s *Command) Where(val string) *Command {
	s.QlWhere.Where(resolveWhereField(val, s.getField))

	return s
}

/**
* And
* @param val string
* @return *Command
**/
func (s *Command) And(val string) *Command {
	s.QlWhere.And(resolveWhereField(val, s.getField))

	return s
}

/**
* And
* @param fval string
* @return *Command
**/
func (s *Command) Or(val string) *Command {
	s.QlWhere.Or(resolveWhereField(val, s.getField))

	return s
}

/**
* Eq
* @param val interface{}
* @return *Command
**/
func (s *Command) Eq(val interface{}) *Command {
	s.QlWhere.Eq(val)

	return s
}

/**
* Neg
* @param val interface{}
* @return *Command
**/
func (s *Command) Neg(val interface{}) *Command {
	s.QlWhere.Neg(val)

	return s
}

/**
* In
* @param val ...any
* @return *Command
**/
func (s *Command) In(val ...any) *Command {
	s.QlWhere.In(val...)

	return s
}

/**
* NotIn
* @param val ...any
* @return *Command
**/
func (s *Command) NotIn(val ...any) *Command {
	s.QlWhere.NotIn(val...)

	return s
}

/**
* Like
* @param val interface{}
* @return *Command
**/
func (s *Command) Like(val interface{}) *Command {
	s.QlWhere.Like(val)

	return s
}

/**
* More
* @param val interface{}
* @return *Command
**/
func (s *Command) More(val interface{}) *Command {
	s.QlWhere.More(val)

	return s
}

/**
* Less
* @param val interface{}
* @return *Command
**/
func (s *Command) Less(val interface{}) *Command {
	s.QlWhere.Less(val)

	return s
}

/**
* MoreEq
* @param val interface{}
* @return *Command
**/
func (s *Command) MoreEq(val interface{}) *Command {
	s.QlWhere.MoreEq(val)

	return s
}

/**
* LessEq
* @param val interface{}
* @return *Command
**/
func (s *Command) LessEq(val interface{}) *Command {
	s.QlWhere.LessEq(val)

	return s
}

/*
*
* Between
* @param vals interface{}
* @return *Command
**/
func (s *Command) Between(vals interface{}) *Command {
	s.QlWhere.Between(vals)

	return s
}

/**
* IsNull
* @return *Command
**/
func (s *Command) IsNull() *Command {
	s.QlWhere.IsNull()

	return s
}

/**
* NotNull
* @return *Command
**/
func (s *Command) NotNull() *Command {
	s.QlWhere.NotNull()

	return s
}

/**
* setWheres: Agrega las condiciones de un where en JSON ({campo: {operador: valor}}, con grupos and/or), como el
* de ModelCommand. Cada llave se resuelve a un campo del modelo (columna, atributo o ruta JSON), igual que el Where
* fluido; si una no resuelve devuelve MSG_WHERE_FIELD_NOT_FOUND y el comando no debe ejecutarse. Antes la llave
* quedaba como literal ('x'='x') y un update o delete podia tocar la tabla entera. Un campo oculto (DefineHidden,
* idx, jdbid o una ruta JSON dentro de una columna oculta) devuelve MSG_QUERY_HIDDEN_FIELD. Solo lo usa
* commandsTx (ModelCommand); el Where fluido de Command no cambia.
* @param wheres et.Json
* @return error
**/
func (s *Command) setWheres(wheres et.Json) error {
	if s.QlWhere == nil {
		s.QlWhere = newQlWhere()
	}
	n := len(s.QlWhere.Wheres)
	s.QlWhere.setWheres(wheres)
	for _, w := range s.QlWhere.Wheres[n:] {
		name, ok := w.Field.(string)
		if !ok {
			continue
		}

		field := s.getField(name)
		if field == nil {
			modelName := ""
			if model := s.getModel(); model != nil {
				modelName = model.Name
			}
			return fmt.Errorf(MSG_WHERE_FIELD_NOT_FOUND, name, modelName)
		}

		if field.Hidden {
			return fmt.Errorf(MSG_QUERY_HIDDEN_FIELD, name)
		}

		w.Field = field
	}

	return nil
}
