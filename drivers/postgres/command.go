package postgres

import (
	"fmt"
	"slices"
	"strings"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/strs"
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* jsonColumnTypes are the TypeData variants that ddl-table.go maps to a JSONB
* postgres column (see (*Params).typeData) and therefore need an explicit
* ::jsonb cast when their value is inlined as a text literal.
**/
var jsonColumnTypes = []jdb.TypeData{jdb.TypeDataObject, jdb.TypeDataMultiSelect, jdb.TypeDataGeometry}

/**
* returningColumns: Pares "'nombre', columna" de jsonb_build_object para el RETURNING de un comando: los campos de
* Returning(...) si se pidieron, si no todas las columnas reales del modelo; nunca la columna fuente (jsonb), que cada
* comando une aparte con "||".
* @param from *jdb.QlFrom, requested []*jdb.Field
* @return []string
**/
func returningColumns(from *jdb.QlFrom, requested []*jdb.Field) []string {
	isReturnable := func(name string, typeColumn jdb.TypeColumn) bool {
		if from.SourceField != nil && name == from.SourceField.Name {
			return false
		}
		return typeColumn == jdb.TpColumn
	}

	result := []string{}
	if len(requested) > 0 {
		for _, field := range requested {
			if !isReturnable(field.Name, field.TypeColumn) {
				continue
			}
			result = append(result, returningPair(field.Name))
		}
		return result
	}

	for _, column := range from.Model.GetColumns() {
		if !isReturnable(column.Name, column.TypeColumn) {
			continue
		}
		result = append(result, returningPair(column.Name))
	}

	return result
}

/**
* returningPair: Par llave/valor de jsonb_build_object para una columna: la llave como literal (quote) y la columna
* con quoteName.
* @param name string
* @return string
**/
func returningPair(name string) string {
	return strs.Format(`%v, %s`, quote(name), quoteName(name))
}

/**
* sqlInsert: INSERT … RETURNING del comando. Las columnas van como literales (quote, ::jsonb en las JSON); los
* atributos se unen en la columna fuente, que es el unico argumento enlazado ($1::jsonb). "" si no hay from.
* @param command *jdb.Command
* @return string, []any
**/
func (s *Params) sqlInsert(command *jdb.Command) (string, []any) {
	from := command.GetFrom()
	if from == nil {
		return "", []any{}
	}

	table := tableName(from.Model)
	columns := []string{}
	values := []string{}
	args := []any{}
	data := et.Json{}
	for key, val := range command.New {
		field := from.GetFieldOrAtribute(key)
		if field == nil {
			continue
		}

		switch field.TypeColumn {
		case jdb.TpColumn:
			if from.SourceField != nil && field.Name == from.SourceField.Name {
				continue
			}

			columns = append(columns, quoteName(field.Name))
			val := quote(val)
			if slices.Contains(jsonColumnTypes, field.TypeData) {
				val = fmt.Sprintf(`%v::jsonb`, val)
			}
			values = append(values, strs.Format(`%v`, val))
		case jdb.TpAtribute:
			data.Set(key, val)
		}
	}

	returns := returningColumns(from, command.Returning)
	returnsStr := strings.Join(returns, ",")

	result := "INSERT INTO %s(\n%s)\nVALUES (%s)\nRETURNING\n%s AS result;"
	if from.SourceField != nil {
		source := quoteName(from.SourceField.Name)
		columns = append(columns, source)
		arg := strs.Format(`%v`, data.ToString())
		args = append(args, arg)
		values = append(values, fmt.Sprintf(`$%d::jsonb`, len(args)))
		columnsStr := strings.Join(columns, ",\n")
		valuesStr := strings.Join(values, ",")
		returnsStr = fmt.Sprintf(`%s || jsonb_build_object(%s)`, source, returnsStr)
		result = strs.Format(result, table, columnsStr, valuesStr, returnsStr)
	} else {
		columnsStr := strings.Join(columns, ",\n")
		valuesStr := strings.Join(values, ",")
		returnsStr = fmt.Sprintf(`jsonb_build_object(%s)`, returnsStr)
		result = strs.Format(result, table, columnsStr, valuesStr, returnsStr)
	}

	return result, args
}

/**
* sqlUpdate: UPDATE … WHERE … RETURNING del comando. Las columnas van como literales (quote, ::jsonb en las JSON); los
* atributos se unen a la columna fuente con COALESCE(fuente,'{}') || $n::jsonb (reemplazo de primer nivel). Los
* valores del WHERE van en linea. "" si no hay nada que cambiar o no hay from.
* @param command *jdb.Command
* @return string, []any
**/
func (s *Params) sqlUpdate(command *jdb.Command) (string, []any) {
	args := []any{}
	from := command.GetFrom()
	if from == nil {
		return "", args
	}

	set := []string{}
	data := et.Json{}
	for key, val := range command.New {
		field := from.GetFieldOrAtribute(key)
		if field == nil {
			continue
		}

		switch field.TypeColumn {
		case jdb.TpColumn:
			if from.SourceField != nil && field.Name == from.SourceField.Name {
				continue
			}

			val := quote(val)
			if slices.Contains(jsonColumnTypes, field.TypeData) {
				val = fmt.Sprintf(`%v::jsonb`, val)
			}
			set = append(set, strs.Format(`%s = %v`, quoteName(field.Name), val))
		case jdb.TpAtribute:
			data.Set(key, val)
		}
	}

	if len(set) == 0 && len(data) == 0 {
		return "", args
	}

	returns := returningColumns(from, command.Returning)

	where := whereConditions(command.QlWhere)
	table := tableName(from.Model)
	result := "UPDATE %s\nSET\n%s\nWHERE %s\nRETURNING\njsonb_build_object(%s) AS result;"
	if from.SourceField != nil {
		column := quoteName(from.SourceField.Name)
		if len(data) > 0 {
			arg := data.ToString()
			args = append(args, arg)
			set = append(set, fmt.Sprintf(`%s = COALESCE(%s, '{}'::jsonb) || $%d::jsonb`, column, column, len(args)))
		}
		result = "UPDATE %s\nSET\n%s\nWHERE %s\nRETURNING\n%s || jsonb_build_object(%s) AS result;"
		result = strs.Format(result, table, strings.Join(set, ",\n"), where, column, strings.Join(returns, ","))
	} else {
		result = strs.Format(result, table, strings.Join(set, ",\n"), where, strings.Join(returns, ","))
	}

	return result, args
}

/**
* sqlDelete: DELETE FROM … WHERE … RETURNING del comando, con los valores del WHERE en linea. "" si no hay from.
* @param command *jdb.Command
* @return string, []any
**/
func (s *Params) sqlDelete(command *jdb.Command) (string, []any) {
	args := []any{}
	from := command.GetFrom()
	if from == nil {
		return "", args
	}

	returns := returningColumns(from, command.Returning)

	where := whereConditions(command.QlWhere)
	table := tableName(from.Model)
	result := "DELETE FROM %s\nWHERE %s\nRETURNING\njsonb_build_object(%s) AS result;"
	if from.SourceField != nil {
		result = "DELETE FROM %s\nWHERE %s\nRETURNING\n%s || jsonb_build_object(%s) AS result;"
		source := quoteName(from.SourceField.Name)
		result = strs.Format(result, table, where, source, strings.Join(returns, ","))
	} else {
		result = strs.Format(result, table, where, strings.Join(returns, ","))
	}
	return result, args
}

/**
* Command: Arma el SQL del insert, update o delete, lo guarda en command.Sql/Args y lo ejecuta en la transaccion del
* comando; devuelve las filas del RETURNING.
* @param command *jdb.Command
* @return et.Items, error
**/
func (s *Params) Command(command *jdb.Command) (et.Items, error) {
	command.Sql = ""
	command.Args = []any{}
	switch command.Command {
	case jdb.Insert:
		sql, args := s.sqlInsert(command)
		command.Sql = strs.Append(command.Sql, sql, "\n")
		command.Args = append(command.Args, args...)
	case jdb.Update:
		sql, args := s.sqlUpdate(command)
		command.Sql = strs.Append(command.Sql, sql, "\n")
		command.Args = append(command.Args, args...)
	case jdb.Delete:
		sql, args := s.sqlDelete(command)
		command.Sql = strs.Append(command.Sql, sql, "\n")
		command.Args = append(command.Args, args...)
	}

	if command.IsDebug {
		console.Debug(et.Json{"sql": command.Sql, "args": command.Args}.ToString())
	}

	result, err := jdb.QueryTx(s.jdb, command.Tx(), command.Sql, command.Args...)
	if err != nil {
		console.Error(err)
		console.Debug(command.Sql)
		console.Debug(command.Args)
		return et.Items{}, err
	}

	return result, nil
}
