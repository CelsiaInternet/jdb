package jdb

/**
* AfterInsert: Agrega un hook del modelo que corre despues de insertar cada fila (recibe la fila devuelta).
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) AfterInsert(fn DataFunctionTx) *Model {
	s.afterInsert = append(s.afterInsert, fn)

	return s
}

/**
* AfterUpdate: Agrega un hook del modelo que corre despues de actualizar cada fila (recibe la fila devuelta).
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) AfterUpdate(fn DataFunctionTx) *Model {
	s.afterUpdate = append(s.afterUpdate, fn)

	return s
}

/**
* AfterDelete: Agrega un hook del modelo que corre despues de borrar cada fila (hoy recibe un et.Json vacio).
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) AfterDelete(fn DataFunctionTx) *Model {
	s.afterDelete = append(s.afterDelete, fn)

	return s
}

/**
* AfterInsertOrUpdate: Agrega el mismo hook del modelo despues de insertar y despues de actualizar.
* @param fn DataFunctionTx
* @return *Model
**/
func (s *Model) AfterInsertOrUpdate(fn DataFunctionTx) *Model {
	s.afterInsert = append(s.afterInsert, fn)
	s.afterUpdate = append(s.afterUpdate, fn)

	return s
}

/**
* AfterInsertTrigger: Agrega un trigger del modelo (old, new) que corre despues de insertar cada fila; old llega vacio.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) AfterInsertTrigger(fn TriggerFunctionTx) *Model {
	s.afterInsertTrigger = append(s.afterInsertTrigger, fn)

	return s
}

/**
* AfterUpdateTrigger: Agrega un trigger del modelo (old, new) que corre despues de actualizar cada fila.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) AfterUpdateTrigger(fn TriggerFunctionTx) *Model {
	s.afterUpdateTrigger = append(s.afterUpdateTrigger, fn)

	return s
}

/**
* AfterDeleteTrigger: Agrega un trigger del modelo (old, new) que corre despues de borrar cada fila; new llega vacio.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) AfterDeleteTrigger(fn TriggerFunctionTx) *Model {
	s.afterDeleteTrigger = append(s.afterDeleteTrigger, fn)

	return s
}

/**
* AfterInsertOrUpdateTrigger: Agrega el mismo trigger del modelo (old, new) despues de insertar y despues de actualizar.
* @param fn TriggerFunctionTx
* @return *Model
**/
func (s *Model) AfterInsertOrUpdateTrigger(fn TriggerFunctionTx) *Model {
	s.afterInsertTrigger = append(s.afterInsertTrigger, fn)
	s.afterUpdateTrigger = append(s.afterUpdateTrigger, fn)

	return s
}
