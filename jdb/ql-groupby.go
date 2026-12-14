package jdb

/**
* GroupBy: Agrega los campos dados al GROUP BY; los nombres que no resuelven a un campo se ignoran.
* @param fields ...string
* @return *Ql
**/
func (s *Ql) GroupBy(fields ...string) *Ql {
	if s.Groups == nil {
		s.Groups = []*Field{}
	}

	for _, field := range fields {
		field := s.getField(field)
		if field != nil {
			s.Groups = append(s.Groups, field)
		}
	}

	return s
}

/**
* setGroupBy: Aplica el group_by de Ql.Query (JSON); los campos ocultos se ignoran como un nombre desconocido. El GroupBy fluido no cambia.
* @param fields ...string
* @return *Ql
**/
func (s *Ql) setGroupBy(fields ...string) *Ql {
	fields = s.visibleNames(fields)
	if len(fields) == 0 {
		return s
	}

	return s.GroupBy(fields...)
}

/**
* getGroupsBy: Devuelve los nombres de los campos del GROUP BY (para Describe).
* @return []string
**/
func (s *Ql) getGroupsBy() []string {
	result := []string{}
	for _, field := range s.Groups {
		def := field.asName()
		result = append(result, def)
	}

	return result
}
