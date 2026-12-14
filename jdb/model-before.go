package jdb

/**
* BeforeInsert: Agrega un hook del modelo que corre antes de insertar cada fila (recibe los datos nuevos).
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) BeforeInsert(fn DataFunctionTx) *Model {
	s.beforeInsert = append(s.beforeInsert, fn)

	return s
}

/**
* BeforeUpdate: Agrega un hook del modelo que corre antes de actualizar cada fila (recibe los datos nuevos).
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) BeforeUpdate(fn DataFunctionTx) *Model {
	s.beforeUpdate = append(s.beforeUpdate, fn)

	return s
}

/**
* BeforeDelete: Agrega un hook del modelo que corre antes de borrar cada fila (recibe la fila actual).
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) BeforeDelete(fn DataFunctionTx) *Model {
	s.beforeDelete = append(s.beforeDelete, fn)

	return s
}

/**
* BeforeInsertOrUpdate: Agrega el mismo hook del modelo antes de insertar y antes de actualizar.
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) BeforeInsertOrUpdate(fn DataFunctionTx) *Model {
	s.beforeInsert = append(s.beforeInsert, fn)
	s.beforeUpdate = append(s.beforeUpdate, fn)

	return s
}

/**
* BeforeInsertTrigger: Agrega un trigger del modelo (old, new) que corre antes de insertar cada fila; old llega vacio.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) BeforeInsertTrigger(fn TriggerFunctionTx) *Model {
	s.beforeInsertTrigger = append(s.beforeInsertTrigger, fn)

	return s
}

/**
* BeforeUpdateTrigger: Agrega un trigger del modelo (old, new) que corre antes de actualizar cada fila.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) BeforeUpdateTrigger(fn TriggerFunctionTx) *Model {
	s.beforeUpdateTrigger = append(s.beforeUpdateTrigger, fn)

	return s
}

/**
* BeforeDeleteTrigger: Agrega un trigger del modelo (old, new) que corre antes de borrar cada fila; new llega vacio.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) BeforeDeleteTrigger(fn TriggerFunctionTx) *Model {
	s.beforeDeleteTrigger = append(s.beforeDeleteTrigger, fn)

	return s
}

/**
* BeforeInsertOrUpdateTrigger: Agrega el mismo trigger del modelo (old, new) antes de insertar y antes de actualizar.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) BeforeInsertOrUpdateTrigger(fn TriggerFunctionTx) *Model {
	s.beforeInsertTrigger = append(s.beforeInsertTrigger, fn)
	s.beforeUpdateTrigger = append(s.beforeUpdateTrigger, fn)

	return s
}
