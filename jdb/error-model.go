package jdb

import (
	"fmt"
	"strings"
)

/**
* modelLabel: Devuelve el nombre del modelo para los errores: schema.tabla, o solo la tabla si no tiene schema.
* @param model *Model
* @return string
**/
func modelLabel(model *Model) string {
	if model == nil {
		return ""
	}

	if model.Schema == "" {
		return model.Table
	}

	return fmt.Sprintf("%s.%s", model.Schema, model.Table)
}

/**
* describe: Devuelve los modelos del from con su alias para los errores, p. ej. "projects.users (a), projects.teams (b)".
* @return string
**/
func (s *QlFroms) describe() string {
	if s == nil {
		return ""
	}

	result := []string{}
	for _, from := range s.Froms {
		if from == nil || from.Model == nil {
			continue
		}

		label := modelLabel(from.Model)
		if from.As != "" {
			label = fmt.Sprintf("%s (%s)", label, from.As)
		}
		result = append(result, label)
	}

	return strings.Join(result, ", ")
}

/**
* withModel: Antepone al error el modelo donde ocurrio ("projects.users (a): ...") con %w, asi errors.Is/As siguen viendo el
* original; no repite el prefijo si el error ya lo trae.
* @param label string, err error
* @return error
**/
func withModel(label string, err error) error {
	if err == nil || label == "" {
		return err
	}

	prefix := label + ": "
	if strings.HasPrefix(err.Error(), prefix) {
		return err
	}

	return fmt.Errorf("%s%w", prefix, err)
}
