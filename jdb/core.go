package jdb

import "fmt"

var coreSchema *Schema

/**
* createCore: Define los modelos del schema core (modelos y series) en la BD; MSG_DRIVER_NOT_DEFINED si no hay driver.
* @return error
**/
func (s *DB) createCore() error {
	if s.driver == nil {
		return fmt.Errorf(MSG_DRIVER_NOT_DEFINED)
	}
	if err := s.defineModel(); err != nil {
		return err
	}
	if err := s.defineSeries(); err != nil {
		return err
	}

	return nil
}

/**
* defineSchema: Crea una sola vez el schema global core (coreSchema); MSG_SCHEMA_IS_REQUIRED si no se pudo crear.
* @return error
**/
func (s *DB) defineSchema() error {
	if coreSchema != nil {
		return nil
	}

	coreSchema = NewSchema(s, "core")
	if coreSchema == nil {
		return fmt.Errorf(MSG_SCHEMA_IS_REQUIRED)
	}

	return nil
}
