package postgres

import (
	"slices"
	"strings"

	"github.com/celsiainternet/elvis/strs"
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* ddlIndex: CREATE INDEX IF NOT EXISTS de una columna: GIN jsonb_path_ops en las de tipo objeto, indice de expresion
* (fuente#>>'{"llave"}', la misma que genera asField) en los atributos, B-tree en el resto.
* @param model *jdb.Model, name string, col *jdb.Column
* @return string
**/
func ddlIndex(model *jdb.Model, name string, col *jdb.Column) string {
	result := ""
	table := tableName(model)
	if slices.Contains([]jdb.TypeData{jdb.TypeDataObject}, col.TypeData) {
		result = sqlDDL(`CREATE INDEX IF NOT EXISTS $1 ON $2 USING GIN($3 jsonb_path_ops);`, quoteName(name), table, quoteName(col.Name))
	} else if col.TypeColumn == jdb.TpAtribute && model.SourceField != nil {
		// Match the #>>'{...}' path-extraction expression asField (query.go)
		// actually generates at query time - ->>'key' is semantically
		// equivalent but a syntactically different expression, so Postgres
		// would never match this index to those queries.
		// La llave va como ruta escapada (jsonPath), igual que en asField.
		result = sqlDDL(`CREATE INDEX IF NOT EXISTS $1 ON $2 (($3#>>$4));`, quoteName(name), table, quoteName(model.SourceField.Name), jsonPath(col.Name))
	} else {
		result = sqlDDL(`CREATE INDEX IF NOT EXISTS $1 ON $2($3);`, quoteName(name), table, quoteName(col.Name))
	}

	return result
}

/**
* ddlUniqueIndex: CREATE UNIQUE INDEX IF NOT EXISTS de una columna real; "" si la columna es un atributo.
* @param model *jdb.Model, name string, col *jdb.Column
* @return string
**/
func ddlUniqueIndex(model *jdb.Model, name string, col *jdb.Column) string {
	result := ""
	if col.TypeColumn == jdb.TpColumn {
		result = sqlDDL(`CREATE UNIQUE INDEX IF NOT EXISTS $1 ON $2($3);`, quoteName(name), tableName(model), quoteName(col.Name))
	}

	return result
}

/**
* ddlPrimaryKey: ALTER TABLE … ADD CONSTRAINT <modelo>_pk PRIMARY KEY con las llaves primarias; "" si no hay.
* @param model *jdb.Model
* @return string
**/
func (s *Params) ddlPrimaryKey(model *jdb.Model) string {
	var result string
	primaryKeys := func() []string {
		var result []string
		for _, v := range model.PrimaryKeys {
			result = append(result, quoteName(v.Name))
		}

		return result
	}

	if len(primaryKeys()) > 0 {
		constraint := quoteName(model.Name + "_pk")
		result = strs.Format("ALTER TABLE %s ADD CONSTRAINT %s PRIMARY KEY (%s);", tableName(model), constraint, strings.Join(primaryKeys(), ", "))
	}

	return result
}

/**
* ddlForeignKeys: ALTER TABLE … ADD CONSTRAINT … FOREIGN KEY … REFERENCES de cada llave foranea del modelo, con
* ON DELETE CASCADE / ON UPDATE CASCADE si se pidieron.
* @param model *jdb.Model
* @return string
**/
func (s *Params) ddlForeignKeys(model *jdb.Model) string {
	var result string
	table := tableName(model)
	for name, relation := range model.ForeignKeys {
		reference := relation.With
		if reference == nil {
			continue
		}

		referenceKey := ""
		key := ""
		for fkn, pkn := range relation.Fk {
			key = strs.Append(key, quoteName(fkn), ", ")
			referenceKey = strs.Append(referenceKey, quoteName(pkn), ", ")
		}
		def := strs.Format(`ALTER TABLE IF EXISTS %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s(%s)`, table, quoteName(name), key, tableName(reference), referenceKey)
		if relation.OnDeleteCascade {
			def = def + " ON DELETE CASCADE"
		}
		if relation.OnUpdateCascade {
			def = def + " ON UPDATE CASCADE"
		}
		def = def + ";"
		result = strs.Append(result, def, "\n")
	}

	return result
}

/**
* ddlIndex: Indices del modelo (ddlIndex por columna). Los de atributos solo se crean si s.version >= 13, y hoy
* s.version nunca se asigna, asi que no se crean.
* @param model *jdb.Model
* @return string
**/
func (s *Params) ddlIndex(model *jdb.Model) string {
	var result string
	for name, index := range model.Indices {
		def := ""
		if index.Column.TypeColumn == jdb.TpAtribute && s.version >= 13 {
			def = ddlIndex(model, name, index.Column)
		} else if index.Column.TypeColumn == jdb.TpColumn {
			def = ddlIndex(model, name, index.Column)
		}

		result = strs.Append(result, def, "\n")
	}

	return result
}

/**
* ddlUniqueIndex: Indices unicos del modelo, solo sobre columnas reales.
* @param model *jdb.Model
* @return string
**/
func (s *Params) ddlUniqueIndex(model *jdb.Model) string {
	var result string
	for name, column := range model.Uniques {
		def := ""
		if column.TypeColumn == jdb.TpColumn {
			def = ddlUniqueIndex(model, name, column)
		}

		result = strs.Append(result, def, "\n")
	}

	return result
}

/**
* ddlTableIndex: DDL de indices, llave primaria, llaves foraneas e indices unicos del modelo, en ese orden.
* @param model *jdb.Model
* @return string
**/
func (s *Params) ddlTableIndex(model *jdb.Model) string {
	result := ""
	result = strs.Append(result, s.ddlIndex(model), "\n")
	result = strs.Append(result, s.ddlPrimaryKey(model), "\n")
	result = strs.Append(result, s.ddlForeignKeys(model), "\n")
	result = strs.Append(result, s.ddlUniqueIndex(model), "\n")

	return strs.Format("\n%s", result)
}
