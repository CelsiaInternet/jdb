package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
)

/**
* List: Cuenta el total, ejecuta la pagina page con rows filas y devuelve un et.List; MSG_DATABASE_IS_REQUIRED sin BD.
* @param page int, rows int
* @return et.List, error
**/
func (s *Ql) List(page, rows int) (et.List, error) {
	if s.Db == nil {
		return et.List{}, fmt.Errorf(MSG_DATABASE_IS_REQUIRED)
	}

	all, err := s.Db.Count(s)
	if err != nil {
		return et.List{}, err
	}

	s.Page(page)
	result, err := s.RowsTx(s.tx, rows)
	if err != nil {
		return et.List{}, err
	}

	return result.ToList(all, s.Sheet, s.Limit), nil
}

/**
* Page: Fija la pagina y recalcula Offset con el Limit actual (minimo 0).
* @param val int
* @return *Ql
**/
func (s *Ql) Page(val int) *Ql {
	s.Sheet = val
	s.Offset = (s.Sheet - 1) * s.Limit
	if s.Offset < 0 {
		s.Offset = 0
	}

	return s
}

/**
* getLimit: Devuelve el limit, o {limit, page} si hay pagina, para Describe.
* @return interface{}
**/
func (s *Ql) getLimit() interface{} {
	if s.Sheet > 0 {
		return et.Json{
			"limit": s.Limit,
			"page":  s.Sheet,
		}
	}

	return s.Limit
}
