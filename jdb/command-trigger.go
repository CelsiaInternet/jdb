package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/reg"
	"github.com/celsiainternet/elvis/utility"
)

/**
* beforeInsertDefault: Trigger por defecto de insert: completa en new el indice, la llave de sistema y las fechas de creacion y
* actualizacion si vienen vacios. MSG_MODEL_REQUIRED sin modelo.
* @param tx *Tx, old et.Json, new et.Json
* @return error
**/
func (s *Command) beforeInsertDefault(tx *Tx, old, new et.Json) error {
	model := s.getModel()
	if model == nil {
		return fmt.Errorf(MSG_MODEL_REQUIRED)
	}

	if model.IndexField != nil && new.Int(model.IndexField.Name) == 0 {
		new[model.IndexField.Name] = reg.GenIndex()
	}

	if model.SystemKeyField != nil && new.Str(model.SystemKeyField.Name) == "" {
		new[model.SystemKeyField.Name] = model.GenId()
	}

	now := utility.Now()
	if model.CreatedAtField != nil && new.Str(model.CreatedAtField.Name) == "" {
		new[model.CreatedAtField.Name] = now
	}

	if model.UpdatedAtField != nil && new.Str(model.UpdatedAtField.Name) == "" {
		new[model.UpdatedAtField.Name] = now
	}

	return nil
}

/**
* beforeUpdateDefault: Trigger por defecto de update: quita de new la fecha de creacion y completa la de actualizacion si viene vacia.
* @param tx *Tx, old et.Json, new et.Json
* @return error
**/
func (s *Command) beforeUpdateDefault(tx *Tx, old, new et.Json) error {
	model := s.getModel()
	if model == nil {
		return fmt.Errorf(MSG_MODEL_REQUIRED)
	}

	now := utility.Now()
	if model.CreatedAtField != nil {
		delete(new, model.CreatedAtField.Name)
	}

	if model.UpdatedAtField != nil && new.Str(model.UpdatedAtField.Name) == "" {
		new[model.UpdatedAtField.Name] = now
	}

	return nil
}

/**
* beforeDeleteDefault: Trigger por defecto de delete: solo valida que el comando tenga from (MSG_MODEL_REQUIRED).
* @param tx *Tx, old et.Json, new et.Json
* @return error
**/
func (s *Command) beforeDeleteDefault(tx *Tx, old, new et.Json) error {
	if s.From == nil {
		return fmt.Errorf(MSG_MODEL_REQUIRED)
	}

	return nil
}

/**
* BeforeInsert: Agrega una funcion que se ejecuta antes de insertar cada fila de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) BeforeInsert(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeInsert == nil {
		s.beforeInsert = make([]DataFunctionTx, 0)
	}
	s.beforeInsert = append(s.beforeInsert, fn)

	return s
}

/**
* BeforeUpdate: Agrega una funcion que se ejecuta antes de actualizar cada fila de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) BeforeUpdate(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeUpdate == nil {
		s.beforeUpdate = make([]DataFunctionTx, 0)
	}
	s.beforeUpdate = append(s.beforeUpdate, fn)

	return s
}

/**
* BeforeDelete: Agrega una funcion que se ejecuta antes de eliminar cada fila de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) BeforeDelete(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeDelete == nil {
		s.beforeDelete = make([]DataFunctionTx, 0)
	}
	s.beforeDelete = append(s.beforeDelete, fn)

	return s
}

/**
* BeforeInsertOrUpdate: Agrega la funcion a los before de insert y de update de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) BeforeInsertOrUpdate(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeInsert == nil {
		s.beforeInsert = make([]DataFunctionTx, 0)
	}
	if s.beforeUpdate == nil {
		s.beforeUpdate = make([]DataFunctionTx, 0)
	}
	s.beforeInsert = append(s.beforeInsert, fn)
	s.beforeUpdate = append(s.beforeUpdate, fn)

	return s
}

/**
* BeforeInsertTrigger: Agrega un trigger (old, new) que se ejecuta antes de insertar cada fila de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) BeforeInsertTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeInsertTrigger == nil {
		s.beforeInsertTrigger = make([]TriggerFunctionTx, 0)
	}
	s.beforeInsertTrigger = append(s.beforeInsertTrigger, fn)

	return s
}

/**
* BeforeUpdateTrigger: Agrega un trigger (old, new) que se ejecuta antes de actualizar cada fila de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) BeforeUpdateTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeUpdateTrigger == nil {
		s.beforeUpdateTrigger = make([]TriggerFunctionTx, 0)
	}
	s.beforeUpdateTrigger = append(s.beforeUpdateTrigger, fn)

	return s
}

/**
* BeforeDeleteTrigger: Agrega un trigger (old, new) que se ejecuta antes de eliminar cada fila de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) BeforeDeleteTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeDeleteTrigger == nil {
		s.beforeDeleteTrigger = make([]TriggerFunctionTx, 0)
	}
	s.beforeDeleteTrigger = append(s.beforeDeleteTrigger, fn)

	return s
}

/**
* BeforeInsertOrUpdateTrigger: Agrega el trigger (old, new) a los before de insert y de update de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) BeforeInsertOrUpdateTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.beforeInsertTrigger == nil {
		s.beforeInsertTrigger = make([]TriggerFunctionTx, 0)
	}
	if s.beforeUpdateTrigger == nil {
		s.beforeUpdateTrigger = make([]TriggerFunctionTx, 0)
	}
	s.beforeInsertTrigger = append(s.beforeInsertTrigger, fn)
	s.beforeUpdateTrigger = append(s.beforeUpdateTrigger, fn)

	return s
}

/**
* AfterInsert: Agrega una funcion que se ejecuta despues de insertar cada fila de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) AfterInsert(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterInsert == nil {
		s.afterInsert = make([]DataFunctionTx, 0)
	}
	s.afterInsert = append(s.afterInsert, fn)

	return s
}

/**
* AfterUpdate: Agrega una funcion que se ejecuta despues de actualizar cada fila de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) AfterUpdate(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterUpdate == nil {
		s.afterUpdate = make([]DataFunctionTx, 0)
	}
	s.afterUpdate = append(s.afterUpdate, fn)

	return s
}

/**
* AfterDelete: Agrega una funcion que se ejecuta despues de eliminar cada fila de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) AfterDelete(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterDelete == nil {
		s.afterDelete = make([]DataFunctionTx, 0)
	}
	s.afterDelete = append(s.afterDelete, fn)

	return s
}

/**
* AfterInsertOrUpdate: Agrega la funcion a los after de insert y de update de este comando; nil se ignora.
* @param fn DataFunctionTx
* @return *Command
**/
func (s *Command) AfterInsertOrUpdate(fn DataFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterInsert == nil {
		s.afterInsert = make([]DataFunctionTx, 0)
	}
	if s.afterUpdate == nil {
		s.afterUpdate = make([]DataFunctionTx, 0)
	}
	s.afterInsert = append(s.afterInsert, fn)
	s.afterUpdate = append(s.afterUpdate, fn)

	return s
}

/**
* AfterInsertTrigger: Agrega un trigger (old, new) que se ejecuta despues de insertar cada fila de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) AfterInsertTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterInsertTrigger == nil {
		s.afterInsertTrigger = make([]TriggerFunctionTx, 0)
	}
	s.afterInsertTrigger = append(s.afterInsertTrigger, fn)

	return s
}

/**
* AfterUpdateTrigger: Agrega un trigger (old, new) que se ejecuta despues de actualizar cada fila de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) AfterUpdateTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterUpdateTrigger == nil {
		s.afterUpdateTrigger = make([]TriggerFunctionTx, 0)
	}
	s.afterUpdateTrigger = append(s.afterUpdateTrigger, fn)

	return s
}

/**
* AfterDeleteTrigger: Agrega un trigger (old, new) que se ejecuta despues de eliminar cada fila de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) AfterDeleteTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterDeleteTrigger == nil {
		s.afterDeleteTrigger = make([]TriggerFunctionTx, 0)
	}
	s.afterDeleteTrigger = append(s.afterDeleteTrigger, fn)

	return s
}

/**
* AfterInsertOrUpdateTrigger: Agrega el trigger (old, new) a los after de insert y de update de este comando; nil se ignora.
* @param fn TriggerFunctionTx
* @return *Command
**/
func (s *Command) AfterInsertOrUpdateTrigger(fn TriggerFunctionTx) *Command {
	if fn == nil {
		return s
	}
	if s.afterInsertTrigger == nil {
		s.afterInsertTrigger = make([]TriggerFunctionTx, 0)
	}
	if s.afterUpdateTrigger == nil {
		s.afterUpdateTrigger = make([]TriggerFunctionTx, 0)
	}
	s.afterInsertTrigger = append(s.afterInsertTrigger, fn)
	s.afterUpdateTrigger = append(s.afterUpdateTrigger, fn)

	return s
}
