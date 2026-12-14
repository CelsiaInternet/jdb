package jdb

import (
	"github.com/celsiainternet/elvis/et"
)

type QlOrder struct {
	Asc  []*Field
	Desc []*Field
}

/**
* orderBy: Agrega los campos dados al ORDER BY ascendente o descendente; los nombres que no resuelven se ignoran.
* @param asc bool, fields ...string
* @return *Ql
**/
func (s *Ql) orderBy(asc bool, fields ...string) *Ql {
	for _, name := range fields {
		field := s.getField(name)
		if field != nil {
			if asc {
				s.Orders.Asc = append(s.Orders.Asc, field)
			} else {
				s.Orders.Desc = append(s.Orders.Desc, field)
			}
		}
	}

	return s
}

/**
* OrderByAsc: Agrega los campos dados al ORDER BY ascendente.
* @param fields ...string
* @return *Ql
**/
func (s *Ql) OrderByAsc(fields ...string) *Ql {
	return s.orderBy(true, fields...)
}

/**
* OrderByDesc: Agrega los campos dados al ORDER BY descendente.
* @param fields ...string
* @return *Ql
**/
func (s *Ql) OrderByDesc(fields ...string) *Ql {
	return s.orderBy(false, fields...)
}

/**
* OrderBy: Agrega los campos dados al ORDER BY ascendente (igual que OrderByAsc).
* @param fields ...string
* @return *Ql
**/
func (s *Ql) OrderBy(fields ...string) *Ql {
	return s.OrderByAsc(fields...)
}

/**
* setOrderBy: Aplica el order_by de Ql.Query (JSON, llaves asc/desc); los campos ocultos (DefineHidden, idx, jdbid, ruta en columna
* oculta) se ignoran como desconocidos. El OrderBy fluido no cambia.
* @param orders et.Json
* @return *Ql
**/
func (s *Ql) setOrderBy(orders et.Json) *Ql {
	if len(orders) == 0 {
		return s
	}

	for key := range orders {
		switch key {
		case "asc", "ASC":
			val := s.visibleNames(orders.ArrayStr(key))
			s.OrderByAsc(val...)
		case "desc", "DESC":
			val := s.visibleNames(orders.ArrayStr(key))
			s.OrderByDesc(val...)
		}
	}

	return s
}

/**
* getOrders: Devuelve los nombres del ORDER BY como {asc, desc} (para Describe).
* @return et.Json
**/
func (s *Ql) getOrders() et.Json {
	asc := []string{}
	desc := []string{}
	for _, sel := range s.Orders.Asc {
		asc = append(asc, sel.asName())
	}
	for _, sel := range s.Orders.Desc {
		desc = append(desc, sel.asName())
	}

	return et.Json{
		"asc":  asc,
		"desc": desc,
	}
}
