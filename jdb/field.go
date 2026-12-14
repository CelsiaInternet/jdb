package jdb

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/et"
)

// aliasPattern: un alias de select o de agregacion es un identificador simple; el driver lo escribe en el SQL.
var aliasPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

/**
* ValidAlias: Indica si el texto es un identificador simple valido como alias (^[A-Za-z_][A-Za-z0-9_]*$).
* @param as string
* @return bool
**/
func ValidAlias(as string) bool {
	return aliasPattern.MatchString(as)
}

/**
* warnName: Avisa con console.AlertF(MSG_NAME_NOT_IDENTIFIER) si el nombre de un schema, modelo, columna o atributo no es un
* identificador simple; no lo rechaza ni devuelve error (el driver lo escribe escapado).
* @param kind string, name string
**/
func warnName(kind, name string) {
	if ValidAlias(name) {
		return
	}

	console.AlertF(MSG_NAME_NOT_IDENTIFIER, kind, name)
}

type Field struct {
	Model      *QlFrom     `json:"model"`
	Name       string      `json:"name"`
	As         string      `json:"as"`
	TypeColumn TypeColumn  `json:"type_column"`
	TypeData   TypeData    `json:"type_data"`
	Default    interface{} `json:"default"`
	Hidden     bool        `json:"hidden"`
	// Path: llaves de una ruta JSON dentro de la columna (ej. _data.sync_external.oss_order_id); el driver la lee como texto.
	Path []string `json:"path,omitempty"`
}

/**
* Serialize: Serializa el campo a JSON.
* @return []byte, error
**/
func (s *Field) Serialize() ([]byte, error) {
	result, err := json.Marshal(s)
	if err != nil {
		return []byte{}, err
	}

	return result, nil
}

/**
* Describe: Devuelve la definicion del campo como et.Json; vacio si falla la serializacion.
* @return et.Json
**/
func (s *Field) Describe() et.Json {
	definition, err := s.Serialize()
	if err != nil {
		return et.Json{}
	}

	result := et.Json{}
	err = json.Unmarshal(definition, &result)
	if err != nil {
		return et.Json{}
	}

	return result
}

/**
* asName: Devuelve el nombre de salida del campo: alias (con el alias de tabla si lo hay) o el nombre.
* @return string
**/
func (s *Field) asName() string {
	if s.As != "" {
		if s.Model.As != "" {
			return fmt.Sprintf(`%s.%s`, s.Model.As, s.As)
		}
		return s.As
	}

	return s.Name
}

/**
* SetFromAs: Fija el alias de tabla del from del campo y devuelve el mismo campo.
* @param as string
* @return *Field
**/
func (s *Field) SetFromAs(as string) *Field {
	s.Model.As = as
	return s
}

/**
* GetField: Crea un campo desde una columna (nombre, tipos, default, oculto) con un from sin alias.
* @param column *Column
* @return *Field
**/
func GetField(column *Column) *Field {
	return &Field{
		Model: &QlFrom{
			Model: column.model,
			As:    "",
		},
		Name:       column.Name,
		As:         "",
		TypeColumn: column.TypeColumn,
		TypeData:   column.TypeData,
		Default:    column.Default,
		Hidden:     column.Hidden,
	}
}
