package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
)

/**
* Where: Abre una condicion del comando; el nombre se resuelve a campo y, si no resuelve, queda como literal de texto.
* @param val string
* @return *Command
**/
func (s *Command) Where(val string) *Command {
	s.QlWhere.Where(resolveWhereField(val, s.getField))

	return s
}

/**
* And: Abre una condicion unida con AND; el nombre se resuelve a campo y, si no resuelve, queda como literal de texto.
* @param val string
* @return *Command
**/
func (s *Command) And(val string) *Command {
	s.QlWhere.And(resolveWhereField(val, s.getField))

	return s
}

/**
* Or: Abre una condicion unida con OR; el nombre se resuelve a campo y, si no resuelve, queda como literal de texto.
* @param val string
* @return *Command
**/
func (s *Command) Or(val string) *Command {
	s.QlWhere.Or(resolveWhereField(val, s.getField))

	return s
}

/**
* Eq: Completa la ultima condicion con el operador igual.
* @param val interface{}
* @return *Command
**/
func (s *Command) Eq(val interface{}) *Command {
	s.QlWhere.Eq(val)

	return s
}

/**
* Neg: Completa la ultima condicion con el operador distinto.
* @param val interface{}
* @return *Command
**/
func (s *Command) Neg(val interface{}) *Command {
	s.QlWhere.Neg(val)

	return s
}

/**
* In: Completa la ultima condicion con IN sobre los valores dados.
* @param val ...any
* @return *Command
**/
func (s *Command) In(val ...any) *Command {
	s.QlWhere.In(val...)

	return s
}

/**
* NotIn: Completa la ultima condicion con NOT IN sobre los valores dados.
* @param val ...any
* @return *Command
**/
func (s *Command) NotIn(val ...any) *Command {
	s.QlWhere.NotIn(val...)

	return s
}

/**
* Like: Completa la ultima condicion con el operador LIKE.
* @param val interface{}
* @return *Command
**/
func (s *Command) Like(val interface{}) *Command {
	s.QlWhere.Like(val)

	return s
}

/**
* More: Completa la ultima condicion con el operador mayor que.
* @param val interface{}
* @return *Command
**/
func (s *Command) More(val interface{}) *Command {
	s.QlWhere.More(val)

	return s
}

/**
* Less: Completa la ultima condicion con el operador menor que.
* @param val interface{}
* @return *Command
**/
func (s *Command) Less(val interface{}) *Command {
	s.QlWhere.Less(val)

	return s
}

/**
* MoreEq: Completa la ultima condicion con el operador mayor o igual.
* @param val interface{}
* @return *Command
**/
func (s *Command) MoreEq(val interface{}) *Command {
	s.QlWhere.MoreEq(val)

	return s
}

/**
* LessEq: Completa la ultima condicion con el operador menor o igual.
* @param val interface{}
* @return *Command
**/
func (s *Command) LessEq(val interface{}) *Command {
	s.QlWhere.LessEq(val)

	return s
}

/**
* Between: Completa la ultima condicion con BETWEEN sobre los valores dados.
* @param vals interface{}
* @return *Command
**/
func (s *Command) Between(vals interface{}) *Command {
	s.QlWhere.Between(vals)

	return s
}

/**
* IsNull: Completa la ultima condicion con IS NULL.
* @return *Command
**/
func (s *Command) IsNull() *Command {
	s.QlWhere.IsNull()

	return s
}

/**
* NotNull: Completa la ultima condicion con IS NOT NULL.
* @return *Command
**/
func (s *Command) NotNull() *Command {
	s.QlWhere.NotNull()

	return s
}

/**
* setWheres: Agrega un where JSON ({campo: {operador: valor}}, grupos and/or) resolviendo cada llave a campo del modelo.
* Una llave que no resuelve da MSG_WHERE_FIELD_NOT_FOUND y una oculta MSG_QUERY_HIDDEN_FIELD; solo lo usa commandsTx.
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
