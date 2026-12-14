package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
)

/**
* setWheres: Agrega un where JSON (Ql.Query) y resuelve sus llaves a campos del modelo; una llave que no resuelve queda
* como literal de texto y la condicion no se cumple.
* @param wheres et.Json
* @return *Ql
**/
func (s *Ql) setWheres(wheres et.Json) *Ql {
	if s.QlWhere == nil {
		s.QlWhere = newQlWhere()
	}
	n := len(s.QlWhere.Wheres)
	s.QlWhere.setWheres(wheres)
	// Las claves del where llegan como texto: se resuelven a columnas del modelo, igual que en Ql.Where;
	// si no, el driver las renderiza como literales ('kind' = ...) y la condición nunca se cumple.
	for _, w := range s.QlWhere.Wheres[n:] {
		w.Field = resolveWhereField(w.Field, s.getField)
	}
	return s
}

/**
* setHavings: Agrega el having JSON de Ql.Query. Defecto: usa setWhere en lugar de setWheres y emite HAVING '<json>'.
* @param havings et.Json
* @return *Ql
**/
func (s *Ql) setHavings(havings et.Json) *Ql {
	if len(havings) == 0 {
		return s
	}

	if s.Havings == nil {
		s.Havings = newQlWhere()
	}
	s.Havings.setWhere(havings)
	return s
}

/**
* getWhereByPrimaryKeys: Agrega una condicion de igualdad por cada llave primaria del primer from con su valor en data;
* error si data no trae alguna.
* @param data et.Json
* @return error
**/
func (s *Ql) getWhereByPrimaryKeys(data et.Json) error {
	from := s.Froms.Froms[0]
	for name, col := range from.PrimaryKeys {
		val, exists := data[name]
		if !exists {
			return fmt.Errorf("primary key %s is required in model:%s", name, from.Name)
		}
		s.Where(col.Name).Eq(val)
	}

	return nil
}

/**
* Where: Abre una condicion unida con AND; el nombre se resuelve a campo y, si no resuelve, queda como literal de texto.
* @param fld interface{}
* @return *Ql
**/
func (s *Ql) Where(fld interface{}) *Ql {
	if s.QlWhere == nil {
		s.QlWhere = newQlWhere()
	}
	s.QlWhere.Where(resolveWhereField(fld, s.getField))
	return s
}

/**
* And: Igual que Where: abre una condicion unida con AND.
* @param fld interface{}
* @return *Ql
**/
func (s *Ql) And(fld interface{}) *Ql {
	s.Where(fld)
	return s
}

/**
* Or: Abre una condicion unida con OR; el nombre se resuelve a campo y, si no resuelve, queda como literal de texto.
* @param fld interface{}
* @return *Ql
**/
func (s *Ql) Or(fld interface{}) *Ql {
	if s.QlWhere == nil {
		s.QlWhere = newQlWhere()
	}
	s.QlWhere.Or(resolveWhereField(fld, s.getField))
	return s
}

/**
* Eq: Completa la ultima condicion con el operador igual.
* @param val interface{}
* @return *Ql
**/
func (s *Ql) Eq(val interface{}) *Ql {
	s.QlWhere.Eq(val)
	return s
}

/**
* Neg: Completa la ultima condicion con el operador distinto.
* @param val interface{}
* @return *Ql
**/
func (s *Ql) Neg(val interface{}) *Ql {
	s.QlWhere.Neg(val)
	return s
}

/**
* In: Completa la ultima condicion con IN sobre los valores dados.
* @param val ...any
* @return *Ql
**/
func (s *Ql) In(val ...any) *Ql {
	s.QlWhere.In(val...)
	return s
}

/**
* NotIn: Completa la ultima condicion con NOT IN sobre los valores dados.
* @param val ...any
* @return *Ql
**/
func (s *Ql) NotIn(val ...any) *Ql {
	s.QlWhere.NotIn(val...)
	return s
}

/**
* Like: Completa la ultima condicion con el operador LIKE.
* @param val interface{}
* @return *Ql
**/
func (s *Ql) Like(val interface{}) *Ql {
	s.QlWhere.Like(val)
	return s
}

/**
* More: Completa la ultima condicion con el operador mayor que.
* @param val interface{}
* @return *Ql
**/
func (s *Ql) More(val interface{}) *Ql {
	s.QlWhere.More(val)
	return s
}

/**
* Less: Completa la ultima condicion con el operador menor que.
* @param val interface{}
* @return *Ql
**/
func (s *Ql) Less(val interface{}) *Ql {
	s.QlWhere.Less(val)
	return s
}

/**
* MoreEq: Completa la ultima condicion con el operador mayor o igual.
* @param val interface{}
* @return *Ql
**/
func (s *Ql) MoreEq(val interface{}) *Ql {
	s.QlWhere.MoreEq(val)
	return s
}

/**
* LessEq: Completa la ultima condicion con el operador menor o igual.
* @param val interface{}
* @return *Ql
**/
func (s *Ql) LessEq(val interface{}) *Ql {
	s.QlWhere.LessEq(val)
	return s
}

/**
* Between: Completa la ultima condicion con BETWEEN sobre los valores dados.
* @param vals interface{}
* @return *Ql
**/
func (s *Ql) Between(vals interface{}) *Ql {
	s.QlWhere.Between(vals)
	return s
}

/**
* IsNull: Completa la ultima condicion con IS NULL.
* @return *Ql
**/
func (s *Ql) IsNull() *Ql {
	s.QlWhere.IsNull()
	return s
}

/**
* NotNull: Completa la ultima condicion con IS NOT NULL.
* @return *Ql
**/
func (s *Ql) NotNull() *Ql {
	s.QlWhere.NotNull()
	return s
}

/**
* Having: Abre una condicion del HAVING y devuelve ese QlWhere (no el Ql). El nombre no se resuelve a campo: queda como literal.
* @param val interface{}
* @return *QlWhere
**/
func (s *Ql) Having(val interface{}) *QlWhere {
	if s.Havings == nil {
		s.Havings = newQlWhere()
	}

	s.Havings.Where(val)
	return s.Havings
}
