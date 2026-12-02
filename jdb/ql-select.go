package jdb

import (
	"slices"

	"github.com/celsiainternet/elvis/et"
)

/**
* getField
* @param name string
* @return *Field
**/
func (s *Ql) getField(name string) *Field {
	return s.Froms.getField(name)
}

/**
* setSelect
* @param field *Field
* @return *Ql
**/
func (s *Ql) setSelectField(field *Field) *Ql {
	if field == nil {
		return s
	}

	if slices.Contains([]TypeColumn{TpColumn, TpAtribute}, field.TypeColumn) {
		s.Selects = append(s.Selects, field)
	} else if field.TypeColumn == TpRollup {
		if field.Model == nil || field.Model.Model == nil {
			return s
		}

		rollup, exist := field.Model.Model.getRollup(field.Name)
		if !exist {
			return s
		}

		s.Rollups = append(s.Rollups, rollup)
	} else if field.TypeColumn == TpRelatedTo {
		if field.Model == nil || field.Model.Model == nil {
			return s
		}

		relation, exist := field.Model.Model.RelationsTo[field.Name]
		if !exist {
			return s
		}

		s.Details[field.Name] = relation
	} else if field.TypeColumn == TpDetail {
		if field.Model == nil || field.Model.Model == nil {
			return s
		}

		detail, exist := field.Model.Model.Detail[field.Name]
		if !exist {
			return s
		}

		s.Details[field.Name] = detail
	} else if field.TypeColumn == TpCalc {
		if field.Model == nil || field.Model.Model == nil {
			return s
		}

		calc, exist := field.Model.Model.CalcFunction[field.Name]
		if !exist {
			return s
		}

		s.CalcFunction[field.Name] = calc
	}

	return s
}

/**
* AddRollups: Agrega rollups que no son columnas del modelo (NewRollup); se resuelven por fila como los definidos.
* Omite los nil y los que ya estan en la consulta (por nombre).
* @param rollups ...*Rollup
* @return *Ql
**/
func (s *Ql) AddRollups(rollups ...*Rollup) *Ql {
	for _, rollup := range rollups {
		if rollup == nil || slices.ContainsFunc(s.Rollups, func(item *Rollup) bool { return item.Name == rollup.Name }) {
			continue
		}

		s.Rollups = append(s.Rollups, rollup)
	}

	return s
}

/**
* Select
* @param fields ...interface{}
* @return *Ql
**/
func (s *Ql) Select(fields ...interface{}) *Ql {
	setRelationTo := func(v map[string]interface{}) {
		for key := range v {
			field := s.getField(key)
			if field != nil {
				s.setSelectField(field)
			}
		}
	}

	for _, name := range fields {
		switch v := name.(type) {
		case string:
			field := s.getField(v)
			s.setSelectField(field)
		case *Column:
			field := s.getField(v.Name)
			s.setSelectField(field)
		case Column:
			field := s.getField(v.Name)
			s.setSelectField(field)
		case *Field:
			s.setSelectField(v)
		case Field:
			s.setSelectField(&v)
		case *Agregation:
			s.Selects = append(s.Selects, v)
		case Agregation:
			s.Selects = append(s.Selects, v)
		case et.Json:
			setRelationTo(v)
		case map[string]interface{}:
			setRelationTo(v)
		}
	}

	s.TypeSelect = Select
	return s
}

/**
* Data
* @param fields ...interface{}
* @return *Ql
**/
func (s *Ql) Data(fields ...interface{}) *Ql {
	result := s.Select(fields...)
	result.TypeSelect = Source
	return result
}

/**
* Detail
* @param fields ...interface{}
* @return *Ql
**/
func (s *Ql) Detail(fields ...interface{}) *Ql {
	// Un nombre que no es campo del modelo se ignora (antes hacia panic con un *Field nil).
	setDetail := func(name string) {
		field := s.getField(name)
		if field == nil {
			return
		}
		if map[TypeColumn]bool{TpRelatedTo: true, TpCalc: true, TpRollup: true}[field.TypeColumn] {
			s.setSelectField(field)
		}
	}

	for _, name := range fields {
		switch v := name.(type) {
		case string:
			setDetail(v)
		case *Column:
			setDetail(v.Name)
		}
	}

	return s
}

/**
* Hidden
* @param fields ...string
* @return *Ql
**/
func (s *Ql) Hidden(fields ...string) *Ql {
	return s.setHidden(fields...)
}

/**
* isHiddenName: Indica si name resuelve a un campo oculto (DefineHidden, idx, jdbid o una ruta JSON dentro de
* una columna oculta).
* @param name string
* @return bool
**/
func (s *Ql) isHiddenName(name string) bool {
	field := s.getField(name)
	return field != nil && field.Hidden
}

/**
* visibleNames: Copia de names sin los que resuelven a un campo oculto (isHiddenName).
* @param names []string
* @return []string
**/
func (s *Ql) visibleNames(names []string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		if s.isHiddenName(name) {
			continue
		}
		result = append(result, name)
	}

	return result
}

/**
* visibleSelects: Quita de los selects que llegan en JSON los nombres de campos ocultos, como si no existieran
* (un nombre desconocido ya se ignora). El Select/Data fluido no pasa por aqui y si los devuelve.
* @param fields []interface{}
* @return []interface{}
**/
func (s *Ql) visibleSelects(fields []interface{}) []interface{} {
	result := make([]interface{}, 0, len(fields))
	for _, item := range fields {
		switch v := item.(type) {
		case string:
			if s.isHiddenName(v) {
				continue
			}
			result = append(result, v)
		case et.Json:
			result = append(result, s.visibleSelectKeys(v))
		case map[string]interface{}:
			result = append(result, s.visibleSelectKeys(v))
		default:
			result = append(result, v)
		}
	}

	return result
}

/**
* visibleSelectKeys: Copia de un select en objeto ({campo: ...}) sin las llaves de campos ocultos.
* @param fields map[string]interface{}
* @return et.Json
**/
func (s *Ql) visibleSelectKeys(fields map[string]interface{}) et.Json {
	result := et.Json{}
	for key, value := range fields {
		if s.isHiddenName(key) {
			continue
		}
		result[key] = value
	}

	return result
}

/**
* setSelects: Aplica el select de Ql.Query (JSON); las columnas ocultas se ignoran (visibleSelects).
* @param fields ...interface{}
* @return *Ql
**/
func (s *Ql) setSelects(fields ...interface{}) *Ql {
	froms := s.Froms.Froms
	if len(froms) == 0 {
		return s
	}

	model := froms[0].Model
	if model == nil {
		return s
	}

	fields = s.visibleSelects(fields)

	if model.SourceField != nil {
		s.Data(fields...)
	} else {
		s.Select(fields...)
	}

	return s
}

/**
* setHidden
* @param columns ...*Column
* @return *Ql
**/
func (s *Ql) setHidden(columns ...string) *Ql {
	s.Hiddens = append(s.Hiddens, columns...)

	return s
}

/**
* getSelects
* @return []string
**/
func (s *Ql) getSelects() []string {
	result := []string{}
	for _, sel := range s.Selects {
		switch v := sel.(type) {
		case *Field:
			result = append(result, v.asName())
		case *Agregation:
			result = append(result, v.asName())
		}
	}

	return result
}
