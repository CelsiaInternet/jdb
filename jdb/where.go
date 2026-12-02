package jdb

import (
	"fmt"
	"strings"
	"time"

	"github.com/celsiainternet/elvis/et"
)

type Connector int

const (
	NoC Connector = iota
	And
	Or
)

func (s Connector) Str() string {
	switch s {
	case And:
		return "and"
	case Or:
		return "or"
	default:
		return ""
	}
}

type Operator int

const (
	NoP Operator = iota
	Equal
	Neg
	In
	NotIn
	Like
	More
	Less
	MoreEq
	LessEq
	Between
	IsNull
	NotNull
	Search
)

/**
* Command
* @return string
**/
func (s *Operator) str() string {
	switch *s {
	case Equal:
		return "eq"
	case Neg:
		return "neg"
	case In:
		return "in"
	case Like:
		return "like"
	case More:
		return "more"
	case Less:
		return "less"
	case MoreEq:
		return "moreEq"
	case LessEq:
		return "lessEq"
	case Between:
		return "between"
	case IsNull:
		return "isNull"
	case NotNull:
		return "notNull"
	case Search:
		return "search"
	default:
		return "any"
	}
}

/**
* StrToOperator
* @param str string
* @return Operator
**/
func StrToOperator(str string) Operator {
	switch str {
	case "eq":
		return Equal
	case "neg":
		return Neg
	case "in":
		return In
	case "like":
		return Like
	case "more":
		return More
	case "less":
		return Less
	case "moreEq":
		return MoreEq
	case "lessEq":
		return LessEq
	case "between":
		return Between
	case "isNull":
		return IsNull
	case "notNull":
		return NotNull
	case "search":
		return Search
	case "=":
		return Equal
	case "!=":
		return Neg
	case ">":
		return More
	case "<":
		return Less
	case ">=":
		return MoreEq
	case "<=":
		return LessEq
	default:
		return NoP
	}
}

type TypeAgregation int

const (
	Nag TypeAgregation = iota
	AgregationSum
	AgregationCount
	AgregationAvg
	AgregationMin
	AgregationMax
	CommandValue
	CommandCalc
	CommandExtractYear
	CommandExtractMonth
	CommandExtractDay
	CommandExtractHour
	CommandExtractMinute
	CommandExtractSecond
)

func (s TypeAgregation) Str() string {
	switch s {
	case AgregationSum:
		return "SUM"
	case AgregationCount:
		return "COUNT"
	case AgregationAvg:
		return "AVG"
	case AgregationMin:
		return "MIN"
	case AgregationMax:
		return "MAX"
	case CommandValue:
		return "VALUE"
	case CommandCalc:
		return "CALC"
	case CommandExtractYear:
		return "EXTRACT_YEAR"
	case CommandExtractMonth:
		return "EXTRACT_MONTH"
	case CommandExtractDay:
		return "EXTRACT_DAY"
	case CommandExtractHour:
		return "EXTRACT_HOUR"
	case CommandExtractMinute:
		return "EXTRACT_MINUTE"
	case CommandExtractSecond:
		return "EXTRACT_SECOND"
	default:
		return ""
	}
}

/**
* Agregation: Agregacion o calculo de un select (SUM, COUNT, AVG, MIN, MAX, VALUE, CALC, EXTRACT_*).
* Value string es SQL crudo: el driver lo escribe tal cual (CALC lo usa para su expresion). Nunca pases ahi
* entrada del usuario; usa un *Field para una columna. As es el alias: los constructores solo aceptan un
* identificador simple (ValidAlias) y, si no lo es, usan el nombre de la agregacion; el driver lo escribe entre comillas.
**/
type Agregation struct {
	Agregation TypeAgregation
	Value      interface{}
	As         string
}

func (s *Agregation) asName() string {
	if s.As != "" {
		return fmt.Sprintf("%s(%v):%s", s.Agregation.Str(), s.Value, s.As)
	}
	return fmt.Sprintf("%s(%v):%s", s.Agregation.Str(), s.Value, s.Agregation.Str())
}

func SUM(value interface{}, as ...string) *Agregation {
	aS := AgregationSum.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: AgregationSum,
		Value:      value,
		As:         aS,
	}
}

func COUNT(value interface{}, as ...string) *Agregation {
	aS := AgregationCount.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: AgregationCount,
		Value:      value,
		As:         aS,
	}
}

func AVG(value interface{}, as ...string) *Agregation {
	aS := AgregationAvg.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: AgregationAvg,
		Value:      value,
		As:         aS,
	}
}

func MIN(value interface{}, as ...string) *Agregation {
	aS := AgregationMin.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: AgregationMin,
		Value:      value,
		As:         aS,
	}
}

func MAX(value interface{}, as ...string) *Agregation {
	aS := AgregationMax.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: AgregationMax,
		Value:      value,
		As:         aS,
	}
}

func VALUE(value interface{}, as ...string) *Agregation {
	aS := CommandValue.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandValue,
		Value:      value,
		As:         aS,
	}
}

/**
* CALC: Expresion SQL cruda en un select o en el valor de un comando (p. ej. CALC("value + 1")).
* La expresion se escribe tal cual en el SQL: nunca construyas value con entrada del usuario.
* @param value string, as ...string
* @return *Agregation
**/
func CALC(value string, as ...string) *Agregation {
	aS := CommandCalc.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandCalc,
		Value:      value,
		As:         aS,
	}
}

func EXTRACT_YEAR(value interface{}, as ...string) *Agregation {
	aS := CommandExtractYear.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandExtractYear,
		Value:      value,
		As:         aS,
	}
}

func EXTRACT_MONTH(value interface{}, as ...string) *Agregation {
	aS := CommandExtractMonth.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandExtractMonth,
		Value:      value,
		As:         aS,
	}
}

func EXTRACT_DAY(value interface{}, as ...string) *Agregation {
	aS := CommandExtractDay.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandExtractDay,
		Value:      value,
		As:         aS,
	}
}

func EXTRACT_HOUR(value interface{}, as ...string) *Agregation {
	aS := CommandExtractHour.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandExtractHour,
		Value:      value,
		As:         aS,
	}
}

func EXTRACT_MINUTE(value interface{}, as ...string) *Agregation {
	aS := CommandExtractMinute.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandExtractMinute,
		Value:      value,
		As:         aS,
	}
}

func EXTRACT_SECOND(value interface{}, as ...string) *Agregation {
	aS := CommandExtractSecond.Str()
	if len(as) > 0 && ValidAlias(as[0]) {
		aS = as[0]
	}
	return &Agregation{
		Agregation: CommandExtractSecond,
		Value:      value,
		As:         aS,
	}
}

type ValueType int

const (
	ValueTypeString ValueType = iota
	ValueTypeNumber
	ValueTypeDateTime
	ValueTypeBoolean
	ValueTypeJson
	ValueTypeJsonArray
	ValueTypeArray
	ValueTypeBinary
	ValueTypeNull
	// Calc
	ValueTypeAgregation
	ValueTypeField
	ValueTypeCalc
)

type Value struct {
	Type  ValueType `json:"type"`
	Value any       `json:"value"`
}

type QlCondition struct {
	Connector Connector   `json:"connector"`
	Field     interface{} `json:"field"`
	Operator  Operator    `json:"operator"`
	Value     Value       `json:"value"`
}

/**
* newQlCondition
* @params field interface{}
* @return QlWhere
**/
func newQlCondition(field interface{}) *QlCondition {
	result := &QlCondition{
		Connector: NoC,
		Field:     field,
		Operator:  NoP,
	}
	result.setValue("")
	return result
}

func ConditionByJson(conditions et.Json) []*QlCondition {
	result := make([]*QlCondition, 0)

	addCondition := func(condition *QlCondition) {
		if len(result) > 0 && condition.Connector == NoC {
			condition.Connector = And
		}
		result = append(result, condition)
	}

	for key := range conditions {
		if strings.ToLower(key) == "AND" {
			value := conditions.ArrayJson(key)
			for _, condition := range value {
				cond := conditionByJson(condition)
				cond.Connector = And
				addCondition(cond)
			}
		} else if strings.ToLower(key) == "OR" {
			value := conditions.ArrayJson(key)
			for _, condition := range value {
				cond := conditionByJson(condition)
				cond.Connector = Or
				addCondition(cond)
			}
		} else {
			value := conditions.Json(key)
			cond := conditionByJson(value)
			addCondition(cond)
		}
	}

	return result
}

func conditionByJson(condition et.Json) *QlCondition {
	result := &QlCondition{}
	for key := range condition {
		result.Field = key
		cond := condition.Json(key)
		for k, v := range cond {
			result.Operator = StrToOperator(k)
			result.setValue(v)
		}
	}
	return result
}

func (s *QlCondition) fieldToString() string {
	switch v := s.Field.(type) {
	case *Field:
		return v.asName()
	case Field:
		return v.asName()
	case *Agregation:
		return v.asName()
	case string:
		return fmt.Sprintf(`%v`, v)
	default:
		return fmt.Sprintf(`%v`, v)
	}
}

func (s *QlCondition) ToJson() et.Json {
	return et.Json{
		s.fieldToString(): et.Json{
			s.Operator.str(): s.Value,
		},
	}
}

func (s *QlCondition) setValue(value interface{}) {
	switch v := value.(type) {
	case *Field:
		s.Value = Value{
			Type:  ValueTypeField,
			Value: v,
		}
	case Field:
		s.Value = Value{
			Type:  ValueTypeField,
			Value: v,
		}
	case *Agregation:
		s.Value = Value{
			Type:  ValueTypeAgregation,
			Value: v,
		}
	case Agregation:
		s.Value = Value{
			Type:  ValueTypeAgregation,
			Value: v,
		}
	case string:
		s.Value = Value{
			Type:  ValueTypeString,
			Value: v,
		}
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		s.Value = Value{
			Type:  ValueTypeNumber,
			Value: v,
		}
	case float32, float64:
		s.Value = Value{
			Type:  ValueTypeNumber,
			Value: v,
		}
	case bool:
		s.Value = Value{
			Type:  ValueTypeBoolean,
			Value: v,
		}
	case time.Time:
		s.Value = Value{
			Type:  ValueTypeDateTime,
			Value: v,
		}
	case et.Json, map[string]interface{}:
		s.Value = Value{
			Type:  ValueTypeJson,
			Value: v,
		}
	case []et.Json, []map[string]interface{}:
		s.Value = Value{
			Type:  ValueTypeJsonArray,
			Value: v,
		}
	case []interface{}, []string, []int, []int8, []int16, []int32, []int64, []uint, []uint16, []uint32, []uint64, []float32, []float64:
		s.Value = Value{
			Type:  ValueTypeArray,
			Value: v,
		}
	case []byte:
		s.Value = Value{
			Type:  ValueTypeBinary,
			Value: v,
		}
	case nil:
		s.Value = Value{
			Type:  ValueTypeNull,
			Value: nil,
		}
	default:
		s.Value = Value{
			Type:  ValueTypeString,
			Value: fmt.Sprintf(`%v`, v),
		}
	}
}

/**
* resolveWhereField turns a plain column-name string into the *Field that
* getField resolves it to, so Where/And/Or store a real field reference
* instead of a bare name - a driver has no way to tell a raw string field
* reference apart from a string literal value, and would render it as one.
* Non-string values, and names that don't resolve to a declared field, are
* passed through unchanged.
* @param fld interface{}, getField func(string) *Field
* @return interface{}
**/
func resolveWhereField(fld interface{}, getField func(string) *Field) interface{} {
	name, ok := fld.(string)
	if !ok {
		return fld
	}

	field := getField(name)
	if field == nil {
		return fld
	}

	return field
}

type QlWhere struct {
	Wheres  []*QlCondition `json:"wheres"`
	IsDebug bool           `json:"-"`
}

/**
* newQlWhere
* @return *QlWhere
**/
func newQlWhere() *QlWhere {
	return &QlWhere{
		Wheres:  []*QlCondition{},
		IsDebug: false,
	}
}

/**
* Debug
* @return *QlWhere
**/
func (s *QlWhere) Debug() *QlWhere {
	s.IsDebug = true

	return s
}

/**
* addCondition
* @param condition *QlCondition
* @return *QlWhere
**/
func (s *QlWhere) AddCondition(condition *QlCondition) *QlWhere {
	if s.Wheres == nil {
		s.Wheres = []*QlCondition{}
	}

	if len(s.Wheres) > 0 && condition.Connector == NoC {
		condition.Connector = And
	}

	s.Wheres = append(s.Wheres, condition)
	return s
}

/**
* setWhere
* @param val field interface{}
* @return *QlWhere
**/
func (s *QlWhere) setWhere(field interface{}) *QlWhere {
	where := newQlCondition(field)
	if len(s.Wheres) > 0 {
		where.Connector = And
	}

	return s.AddCondition(where)
}

/**
* setOr
* @param val field interface{}
* @return *QlWhere
**/
func (s *QlWhere) setOr(field interface{}) *QlWhere {
	where := newQlCondition(field)
	where.Connector = Or
	return s.AddCondition(where)
}

/**
* condition
* @return *QlCondition
**/
func (s *QlWhere) condition() *QlCondition {
	idx := len(s.Wheres)
	if idx <= 0 {
		return nil
	}

	return s.Wheres[idx-1]
}

/**
* Where
* @param fld interface{}
* @return *QlWhere
**/
func (s *QlWhere) Where(fld interface{}) *QlWhere {
	return s.setWhere(fld)
}

/**
* And
* @param fld interface{}
* @return *QlWhere
**/
func (s *QlWhere) And(fld interface{}) *QlWhere {
	return s.Where(fld)
}

/**
* Or
* @param val interface{}
* @return *QlWhere
**/
func (s *QlWhere) Or(fld interface{}) *QlWhere {
	return s.setOr(fld)
}

/**
* Eq
* @param val interface{}
* @return QlWhere
**/
func (s *QlWhere) Eq(val interface{}) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = Equal
	condition.setValue(val)
	return s
}

/**
* Neg
* @param val interface{}
* @return QlWhere
**/
func (s *QlWhere) Neg(val interface{}) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = Neg
	condition.setValue(val)
	return s
}

/**
* In
* @param val ...any
* @return QlWhere
**/
func (s *QlWhere) In(val ...any) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = In
	condition.setValue(val)
	return s
}

/**
* NotIn
* @param val ...any
* @return QlWhere
**/
func (s *QlWhere) NotIn(val ...any) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = NotIn
	condition.setValue(val)
	return s
}

/**
* Like
* @param val interface{}
* @return QlWhere
**/
func (s *QlWhere) Like(val interface{}) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = Like
	condition.setValue(val)
	return s
}

/**
* More
* @param val interface{}
* @return QlWhere
**/
func (s *QlWhere) More(val interface{}) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = More
	condition.setValue(val)
	return s
}

/**
* Less
* @param val interface{}
* @return QlWhere
**/
func (s *QlWhere) Less(val interface{}) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = Less
	condition.setValue(val)
	return s
}

/**
* MoreEq
* @param val interface{}
* @return QlWhere
**/
func (s *QlWhere) MoreEq(val interface{}) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = MoreEq
	condition.setValue(val)
	return s
}

/**
* LessEq
* @param val interface{}
* @return QlWhere
**/
func (s *QlWhere) LessEq(val interface{}) *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = LessEq
	condition.setValue(val)
	return s
}

/**
* Between
* @param val1, val2 interface{}
* @return QlWhere
**/
func (s *QlWhere) Between(vals interface{}) *QlWhere {
	val, ok := vals.([]interface{})
	if !ok {
		return s
	}

	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = Between
	condition.setValue(val)
	return s
}

/**
* IsNull
* @return *QlWhere
**/
func (s *QlWhere) IsNull() *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = IsNull
	return s
}

/**
* NotNull
* @return *QlWhere
**/
func (s *QlWhere) NotNull() *QlWhere {
	condition := s.condition()
	if condition == nil {
		return s
	}

	condition.Operator = NotNull
	return s
}

/**
* getWheres
* @return et.Json
**/
func (s *QlWhere) getWheres() et.Json {
	result := et.Json{}
	and := []et.Json{}
	or := []et.Json{}
	for i, condition := range s.Wheres {
		if condition.Field == nil {
			continue
		}

		if condition.Connector == And {
			and = append(and, condition.ToJson())
		} else if condition.Connector == Or {
			or = append(or, condition.ToJson())
		} else if i == 0 {
			result = condition.ToJson()
		}
	}

	if len(and) > 0 {
		result.Set("AND", and)
	}
	if len(or) > 0 {
		result.Set("OR", or)
	}

	return result
}

/**
* setWheres
* @param wheres et.Json
* @return *QlWhere
**/
func (s *QlWhere) setWheres(wheres et.Json) *QlWhere {
	setOperatorValue := func(value et.Json) {
		for key, val := range value {
			switch key {
			case "eq":
				s.Eq(val)
			case "neg":
				s.Neg(val)
			case "in":
				// La lista del JSON llega como un solo valor: se expande para que In reciba cada elemento.
				if list, ok := val.([]interface{}); ok {
					s.In(list...)
				} else {
					s.In(val)
				}
			case "notIn":
				if list, ok := val.([]interface{}); ok {
					s.NotIn(list...)
				} else {
					s.NotIn(val)
				}
			case "like":
				s.Like(val)
			case "more":
				s.More(val)
			case "less":
				s.Less(val)
			case "moreEq":
				s.MoreEq(val)
			case "lessEq":
				s.LessEq(val)
			case "between":
				s.Between(val)
			case "isNull":
				s.IsNull()
			case "notNull":
				s.NotNull()
			}
		}
	}

	// Grupos "and"/"or" (sin importar mayusculas): lista de condiciones { campo: { operador: valor } }.
	for key := range wheres {
		if strings.ToLower(key) == "and" {
			value := wheres.ArrayJson(key)
			for _, where := range value {
				for field := range where {
					val := where.Json(field)
					s.setWhere(field)
					setOperatorValue(val)
				}
			}
		} else if strings.ToLower(key) == "or" {
			value := wheres.ArrayJson(key)
			for _, where := range value {
				for field := range where {
					val := where.Json(field)
					s.setOr(field)
					setOperatorValue(val)
				}
			}
		} else {
			val := wheres.Json(key)
			s.setWhere(key)
			setOperatorValue(val)
		}
	}

	return s
}
