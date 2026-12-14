package jdb

import (
	"github.com/celsiainternet/elvis/et"
)

type TypeJoin int

const (
	InnerJoin TypeJoin = iota
	LeftJoin
	RightJoin
	FullJoin
)

type QlJoin struct {
	TypeJoin  TypeJoin       `json:"type_join"`
	From      *QlFrom        `json:"from"`
	With      *QlFrom        `json:"with"`
	Condition []*QlCondition `json:"condition"`
}

/**
* join: Agrega a la consulta un join del tipo dado entre from y with con las condiciones dadas.
* @param tp TypeJoin, from *QlFrom, with *QlFrom, conditions []*QlCondition
* @return *Ql
**/
func (s *Ql) join(tp TypeJoin, from, with *QlFrom, conditions []*QlCondition) *Ql {
	result := &QlJoin{
		TypeJoin:  tp,
		From:      from,
		With:      with,
		Condition: conditions,
	}
	s.Joins = append(s.Joins, result)
	return s
}

/**
* Join: Agrega un INNER JOIN con withName (*Model, *QlFrom o el nombre/alias de un from ya presente) y la condicion
* fieldFrom operator value. Un string en value queda como literal, no como campo; lo que no resuelve se ignora.
* @param withName interface{}, fieldFrom string, operator interface{}, value interface{}
* @return *Ql
**/
func (s *Ql) Join(withName interface{}, fieldFrom string, operator interface{}, value interface{}) *Ql {
	var with *QlFrom
	switch v := withName.(type) {
	case string:
		with = s.Froms.getFrom(v)
	case *QlFrom:
		with = v
	case *Model:
		with = s.Froms.add(v)
	default:
		return s
	}

	if with == nil {
		return s
	}

	field := s.getField(fieldFrom)
	if field == nil {
		return s
	}

	from := field.Model
	if from == nil {
		return s
	}

	var opt Operator
	switch v := operator.(type) {
	case Operator:
		opt = v
	case string:
		opt = StrToOperator(v)
	default:
		return s
	}

	condition := &QlCondition{
		Field:    field,
		Operator: opt,
	}
	condition.setValue(value)
	return s.join(InnerJoin, from, with, []*QlCondition{condition})
}

/**
* LeftJoin: Como Join, pero LEFT JOIN.
* @param withName interface{}, fieldFrom string, operator interface{}, value interface{}
* @return *Ql
**/
func (s *Ql) LeftJoin(withName interface{}, fieldFrom string, operator interface{}, value interface{}) *Ql {
	var with *QlFrom
	switch v := withName.(type) {
	case string:
		with = s.Froms.getFrom(v)
	case *QlFrom:
		with = v
	case *Model:
		with = s.Froms.add(v)
	default:
		return s
	}

	if with == nil {
		return s
	}

	field := s.getField(fieldFrom)
	if field == nil {
		return s
	}

	from := field.Model
	if from == nil {
		return s
	}

	var opt Operator
	switch v := operator.(type) {
	case Operator:
		opt = v
	case string:
		opt = StrToOperator(v)
	default:
		return s
	}

	condition := &QlCondition{
		Field:    field,
		Operator: opt,
	}
	condition.setValue(value)
	return s.join(LeftJoin, from, with, []*QlCondition{condition})
}

/**
* RightJoin: Como Join, pero RIGHT JOIN.
* @param withName interface{}, fieldFrom string, operator interface{}, value interface{}
* @return *Ql
**/
func (s *Ql) RightJoin(withName interface{}, fieldFrom string, operator interface{}, value interface{}) *Ql {
	var with *QlFrom
	switch v := withName.(type) {
	case string:
		with = s.Froms.getFrom(v)
	case *QlFrom:
		with = v
	case *Model:
		with = s.Froms.add(v)
	default:
		return s
	}

	if with == nil {
		return s
	}

	field := s.getField(fieldFrom)
	if field == nil {
		return s
	}

	from := field.Model
	if from == nil {
		return s
	}

	var opt Operator
	switch v := operator.(type) {
	case Operator:
		opt = v
	case string:
		opt = StrToOperator(v)
	default:
		return s
	}

	condition := &QlCondition{
		Field:    field,
		Operator: opt,
	}
	condition.setValue(value)
	return s.join(RightJoin, from, with, []*QlCondition{condition})
}

/**
* FullJoin: Como Join, pero FULL JOIN.
* @param withName interface{}, fieldFrom string, operator interface{}, value interface{}
* @return *Ql
**/
func (s *Ql) FullJoin(withName interface{}, fieldFrom string, operator interface{}, value interface{}) *Ql {
	var with *QlFrom
	switch v := withName.(type) {
	case string:
		with = s.Froms.getFrom(v)
	case *QlFrom:
		with = v
	case *Model:
		with = s.Froms.add(v)
	default:
		return s
	}

	if with == nil {
		return s
	}

	field := s.getField(fieldFrom)
	if field == nil {
		return s
	}

	from := field.Model
	if from == nil {
		return s
	}

	var opt Operator
	switch v := operator.(type) {
	case Operator:
		opt = v
	case string:
		opt = StrToOperator(v)
	default:
		return s
	}

	condition := &QlCondition{
		Field:    field,
		Operator: opt,
	}
	condition.setValue(value)
	return s.join(FullJoin, from, with, []*QlCondition{condition})
}

/**
* ToJson: Describe el join en JSON: tipo, from, with y condiciones.
* @return et.Json
**/
func (s *QlJoin) ToJson() et.Json {
	conditions := []et.Json{}
	for _, condition := range s.Condition {
		conditions = append(conditions, condition.ToJson())
	}
	result := et.Json{
		"type_join": s.TypeJoin,
		"from":      s.From.ToJson(),
		"with":      s.With.ToJson(),
		"condition": conditions,
	}
	return result
}
