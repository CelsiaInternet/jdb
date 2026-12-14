package jdb

/**
* Select: Inicia una consulta del modelo con los campos dados en el select.
* @param fields ...interface{}
* @return *Ql
**/
func (s *Model) Select(fields ...interface{}) *Ql {
	result := From(s)
	result.Select(fields...)

	return result
}

/**
* Data: Inicia una consulta del modelo que devuelve los campos dados dentro del objeto de datos (source).
* @param fields ...interface{}
* @return *Ql
**/
func (s *Model) Data(fields ...interface{}) *Ql {
	result := From(s)
	result.Data(fields...)

	return result
}

/**
* Where: Inicia una consulta del modelo con una condicion sobre el campo val (modo source si el modelo tiene SourceField).
* @param val string
* @return *Ql
**/
func (s *Model) Where(val string) *Ql {
	result := From(s)
	if s.SourceField != nil {
		result.TypeSelect = Source
	}

	return result.Where(val)
}

/**
* Join: Inicia una consulta del modelo con un join a withName; un nombre que no esta en el from se ignora (defecto conocido).
* @param withName string, fieldFrom string, operator Operator, value interface{}
* @return *Ql
**/
func (s *Model) Join(withName string, fieldFrom string, operator Operator, value interface{}) *Ql {
	result := From(s)
	return result.Join(withName, fieldFrom, operator, value)
}
