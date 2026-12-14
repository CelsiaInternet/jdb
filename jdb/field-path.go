package jdb

import (
	"regexp"
	"strings"
)

var (
	// Postgres: columna seguida de ->'llave' o ->>'llave' (ej. _data->'sync_external'->>'oss_order_id').
	jsonArrowPath    = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)((?:\s*->>?\s*'[^']*')+)\s*$`)
	jsonArrowSegment = regexp.MustCompile(`->>?\s*'([^']*)'`)
	// Cada llave de la ruta: letras, numeros, _ y -. Evita inyectar SQL en la ruta.
	jsonPathKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

/**
* splitJsonPath: Separa un nombre con ruta JSON (_data->'a'->>'b' o _data.a.b) en su primer segmento y las llaves de la ruta;
* ok = false si no es una ruta o alguna llave no cumple [A-Za-z0-9_-]+ (evita inyectar SQL en la ruta).
* @param name string
* @return string, []string, bool
**/
func splitJsonPath(name string) (string, []string, bool) {
	var segments []string
	if match := jsonArrowPath.FindStringSubmatch(name); match != nil {
		segments = append(segments, match[1])
		for _, key := range jsonArrowSegment.FindAllStringSubmatch(match[2], -1) {
			segments = append(segments, key[1])
		}
	} else if strings.Contains(name, ".") {
		segments = strings.Split(strings.TrimSpace(name), ".")
	}

	if len(segments) < 2 {
		return "", nil, false
	}

	for _, key := range segments {
		if !jsonPathKey.MatchString(key) {
			return "", nil, false
		}
	}

	return segments[0], segments[1:], true
}

/**
* getPathField: Resuelve un nombre con ruta JSON a un campo con Path: dentro de la columna JSON (TypeDataObject) del primer segmento
* o, si no es columna y el modelo tiene source, dentro del source; nil si no es una ruta o no aplica.
* @param name string
* @return *Field
**/
func (s *Model) getPathField(name string) *Field {
	first, path, ok := splitJsonPath(name)
	if !ok {
		return nil
	}

	column := s.getColumn(first)
	if column != nil {
		if column.TypeColumn != TpColumn || column.TypeData != TypeDataObject {
			return nil
		}

		result := GetField(column)
		result.Path = path
		result.As = path[len(path)-1]
		return result
	}

	if s.SourceField == nil {
		return nil
	}

	result := GetField(s.SourceField)
	result.Path = append([]string{first}, path...)
	result.As = path[len(path)-1]
	return result
}
