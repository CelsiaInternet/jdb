package jdb

import (
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/reg"
	"github.com/celsiainternet/elvis/strs"
	"maps"
)

/**
* defineColumnIdx: Columna fisica name en la posicion idx (-1 al final); si ya existe la devuelve. Avisa si el nombre no es un
* identificador simple.
* @param name string, typeData TypeData, idx int
* @return *Column
**/
func (s *Model) defineColumnIdx(name string, typeData TypeData, idx int) *Column {
	result := s.getColumn(name)
	if result != nil {
		return result
	}

	warnName("column", name)
	result = newColumn(s, name, "", TpColumn, typeData, typeData.DefaultValue())
	if idx == -1 {
		s.addColumn(result)
	} else {
		s.addColumnToIdx(result, idx)
	}

	return result
}

/**
* defineColumn: Columna fisica name antes de las columnas de sistema (source, llave primaria, estado o proyecto); si existe la devuelve.
* @param name string, typeData TypeData
* @return *Column
**/
func (s *Model) defineColumn(name string, typeData TypeData) *Column {
	idx := s.sourceIdx()
	if idx == -1 {
		idx = s.primaryKeyIndex()
	}
	if idx == -1 {
		idx = s.statusIndex()
	}
	if idx == -1 {
		idx = s.projectIndex()
	}
	return s.defineColumnIdx(name, typeData, idx)
}

/**
* defineIndex: Agrega un indice "<modelo>_<columna>_idx" por cada columna o atributo existente; los nombres desconocidos se ignoran.
* sort se guarda en el indice pero el DDL no lo usa.
* @param sort bool, colums []string
* @return *Model
**/
func (s *Model) defineIndex(sort bool, colums []string) *Model {
	for _, name := range colums {
		col := s.getColumn(name)
		if col == nil {
			continue
		}

		if col.TypeColumn == TpColumn || col.TypeColumn == TpAtribute {
			idx := newIndex(col, sort)
			name := strs.Format("%s_%s_idx", s.Name, col.Name)
			s.Indices[name] = idx
		}
	}

	return s
}

/**
* defineUnique: Marca como unicas las columnas existentes (nombre "<modelo>_<columna>_idx"); los nombres desconocidos se ignoran.
* @param colums []string
* @return *Model
**/
func (s *Model) defineUnique(colums []string) *Model {
	for _, name := range colums {
		col := s.getColumn(name)
		if col == nil {
			continue
		}

		name := strs.Format("%s_%s_idx", s.Name, col.Name)
		s.Uniques[name] = col
	}

	return s
}

/**
* definePrimaryKey: Agrega las columnas existentes a la llave primaria y las marca requeridas; los nombres desconocidos se ignoran.
* @param primaryKeys []string
* @return *Model
**/
func (s *Model) definePrimaryKey(primaryKeys []string) *Model {
	for _, pkn := range primaryKeys {
		col := s.getColumn(pkn)
		if col != nil {
			s.Required[col.Name] = true
			s.PrimaryKeys[col.Name] = col
		}
	}

	return s
}

/**
* defineForeignKey: Llave foranea "<modelo>_<with>_fk" hacia el modelo withName con fks (local -> destino); nil si withName no esta registrado.
* @param fks map[string]string, withName string, onDeleteCascade bool, onUpdateCascade bool
* @return *Relation
**/
func (s *Model) defineForeignKey(fks map[string]string, withName string, onDeleteCascade, onUpdateCascade bool) *Relation {
	with := s.GetModel(withName)
	if with == nil {
		return nil
	}

	result := &Relation{
		With:            with,
		Fk:              fks,
		Limit:           0,
		OnDeleteCascade: onDeleteCascade,
		OnUpdateCascade: onUpdateCascade,
	}
	name := strs.Format("%s_%s_fk", s.Name, with.Name)
	s.ForeignKeys[name] = result
	s.RelationsTo[withName] = result

	return result
}

/**
* defineIndexField: Columna oculta de indice (cf.Index); un BeforeDelete del modelo le asigna un ULID nuevo. Si ya existe la devuelve.
* @return *Column
**/
func (s *Model) defineIndexField() *Column {
	if s.IndexField != nil {
		return s.IndexField
	}

	result := s.defineColumnIdx(cf.Index, TypeDataText, -1)
	result.Hidden = true
	s.BeforeDelete(func(tx *Tx, data et.Json) error {
		data.Set(cf.Index, reg.ULID())
		return nil
	})
	s.IndexField = result

	return result
}

/**
* defineSource: Columna JSON source con el nombre dado, al final y con indice; si el modelo ya tiene source la devuelve.
* @param name string
* @return *Column
**/
func (s *Model) defineSource(name string) *Column {
	if s.SourceField != nil {
		return s.SourceField
	}

	result := s.defineColumnIdx(name, TypeDataObject, -1)
	s.defineIndex(true, []string{name})
	s.SourceField = result

	return result
}

/**
* defineSourceField: Columna JSON source con el nombre por defecto (cf.Source); si ya existe la devuelve.
* @return *Column
**/
func (s *Model) defineSourceField() *Column {
	if s.SourceField != nil {
		return s.SourceField
	}

	return s.defineSource(cf.Source)
}

/**
* defineAtribute: Atributo name (llave dentro de la columna source, que crea si falta) con su tipo de dato.
* @param name string, typeData TypeData
* @return *Column
**/
func (s *Model) defineAtribute(name string, typeData TypeData) *Column {
	s.defineSourceField()
	result := newAtribute(s, name, typeData)
	s.addColumn(result)

	return result
}

/**
* defineCreatedAtField: Columna de fecha de creacion (cf.CreatedAt) con indice.
* @return *Column
**/
func (s *Model) defineCreatedAtField() *Column {
	result := s.defineColumnIdx(cf.CreatedAt, TypeDataDateTime, -1)
	s.defineIndex(true, []string{cf.CreatedAt})
	s.CreatedAtField = result

	return result
}

/**
* defineUpdatedAtField: Columna de fecha de actualizacion (cf.UpdatedAt) con indice.
* @return *Column
**/
func (s *Model) defineUpdatedAtField() *Column {
	result := s.defineColumnIdx(cf.UpdatedAt, TypeDataDateTime, -1)
	s.defineIndex(true, []string{cf.UpdatedAt})
	s.UpdatedAtField = result

	return result
}

/**
* defineProjectField: Columna de proyecto (cf.ProjectId) con indice.
* @return *Column
**/
func (s *Model) defineProjectField() *Column {
	result := s.defineColumnIdx(cf.ProjectId, TypeDataKey, -1)
	s.defineIndex(true, []string{cf.ProjectId})
	s.ProjectField = result

	return result
}

/**
* defineStatusField: Columna de estado (cf.StatusId) con indice.
* @return *Column
**/
func (s *Model) defineStatusField() *Column {
	result := s.defineColumnIdx(cf.StatusId, TypeDataState, -1)
	s.defineIndex(true, []string{cf.StatusId})
	s.StatusField = result

	return result
}

/**
* definePrimaryKeyField: Columna de llave (cf.Key) como llave primaria.
* @return *Column
**/
func (s *Model) definePrimaryKeyField() *Column {
	result := s.defineColumnIdx(cf.Key, TypeDataKey, -1)
	s.definePrimaryKey([]string{cf.Key})

	return result
}

/**
* defineSystemKeyField: Columna oculta de llave de sistema (cf.SystemId) con indice.
* @return *Column
**/
func (s *Model) defineSystemKeyField() *Column {
	result := s.defineColumnIdx(cf.SystemId, TypeDataKey, -1)
	result.Hidden = true
	s.defineIndex(true, []string{cf.SystemId})
	s.SystemKeyField = result

	return result
}

/**
* defineHidden: Marca como ocultas las columnas existentes; los nombres desconocidos se ignoran.
* @param colums []string
* @return *Model
**/
func (s *Model) defineHidden(colums []string) *Model {
	for _, name := range colums {
		col := s.getColumn(name)
		if col != nil {
			col.Hidden = true
		}
	}

	return s
}

/**
* defineRequired: Marca como requeridas las columnas existentes; los nombres desconocidos se ignoran.
* @param colums []string
* @return *Model
**/
func (s *Model) defineRequired(colums []string) *Model {
	for _, name := range colums {
		col := s.getColumn(name)
		if col != nil {
			s.Required[name] = true
		}
	}

	return s
}

/**
* defineRelation: Columna virtual name (TpRelatedTo) y llave foranea en cascada hacia withName; nil si withName no esta registrado.
* limit no se usa.
* @param name string, withName string, fks map[string]string, limit int
* @return *Relation
**/
func (s *Model) defineRelation(name, withName string, fks map[string]string, limit int) *Relation {
	with := s.GetModel(withName)
	if with == nil {
		return nil
	}

	col := newColumn(s, name, "", TpRelatedTo, TypeDataNone, TypeDataNone.DefaultValue())
	s.addColumn(col)
	result := s.defineForeignKey(fks, withName, true, true)
	s.RelationsTo[name] = result
	return result
}

/**
* defineRollup: Rollup name hacia el modelo withName (NewRollup + AddRollup); nil si withName no esta registrado.
* @param name string, withName string, fks map[string]string, fields []string, showRollup ShowRollup
* @return *Rollup
**/
func (s *Model) defineRollup(name, withName string, fks map[string]string, fields []string, showRollup ShowRollup) *Rollup {
	with := s.GetModel(withName)
	if with == nil {
		return nil
	}

	result := NewRollup(name, with, fks, fields, showRollup)
	s.AddRollup(result)
	return result
}

/**
* AddRollup: Agrega al modelo un rollup ya armado (NewRollup, con sus Wheres) como columna virtual; reemplaza el de igual nombre.
* Se puede llamar con el modelo en uso (rollups definidos en datos); nil no hace nada.
* @param rollup *Rollup
**/
func (s *Model) AddRollup(rollup *Rollup) {
	if rollup == nil {
		return
	}

	col := newColumn(s, rollup.Name, "", TpRollup, TypeDataNone, TypeDataNone.DefaultValue())
	s.addColumn(col)

	s.mu.Lock()
	defer s.mu.Unlock()
	rollups := maps.Clone(s.Rollup)
	rollups[rollup.Name] = rollup
	s.Rollup = rollups
}

/**
* defineDetail: Columna virtual de detalle name y modelo "<modelo>_<name>" (lo crea con llave y fks como llave primaria si no
* existe) con llave foranea en cascada hacia este; devuelve el modelo de detalle.
* @param name string, fks map[string]string, limit int
* @return *Model
**/
func (s *Model) defineDetail(name string, fks map[string]string, limit int) *Model {
	withName := s.Name + "_" + name
	with := s.GetModel(withName)
	if with == nil {
		with = NewModel(s.schema, withName, 1)
		with.definePrimaryKeyField()
		for fkn := range fks {
			col := with.defineColumn(fkn, TypeDataKey)
			with.definePrimaryKey([]string{col.Name})
		}
	}

	col := newColumn(s, name, "", TpDetail, TypeDataNone, TypeDataNone.DefaultValue())
	s.addColumn(col)
	result := with.defineForeignKey(fks, s.Name, true, true)
	result.Limit = limit
	s.Detail[name] = result
	return with
}

/**
* defineModel: Define las columnas estandar: creado, actualizado, estado, llave primaria, source, llave de sistema e indice.
* @return *Model
**/
func (s *Model) defineModel() *Model {
	s.defineCreatedAtField()
	s.defineUpdatedAtField()
	s.defineStatusField()
	s.definePrimaryKeyField()
	s.defineSourceField()
	s.defineSystemKeyField()
	s.defineIndexField()

	return s
}

/**
* defineProjectModel: Como defineModel, mas la columna de proyecto.
* @return *Model
**/
func (s *Model) defineProjectModel() *Model {
	s.defineCreatedAtField()
	s.defineUpdatedAtField()
	s.defineProjectField()
	s.defineStatusField()
	s.definePrimaryKeyField()
	s.defineSourceField()
	s.defineSystemKeyField()
	s.defineIndexField()

	return s
}

/**
* DefineIntegrity: Marca el modelo como Integrity: no acepta atributos que no esten declarados.
* @return *Model
**/
func (s *Model) DefineIntegrity() *Model {
	s.Integrity = true
	return s
}

/**
* DefineColumn: Columna fisica name antes de las columnas de sistema; si existe la devuelve.
* @param name string, typeData TypeData
* @return *Column
**/
func (s *Model) DefineColumn(name string, typeData TypeData) *Column {
	return s.defineColumn(name, typeData)
}

/**
* DefineIndex: Agrega un indice por cada columna o atributo existente; sort no lo usa el DDL.
* @param sort bool, colums ...string
* @return *Model
**/
func (s *Model) DefineIndex(sort bool, colums ...string) *Model {
	return s.defineIndex(sort, colums)
}

/**
* DefineUnique: Marca como unicas las columnas existentes; los nombres desconocidos se ignoran.
* @param colums ...string
* @return *Model
**/
func (s *Model) DefineUnique(colums ...string) *Model {
	return s.defineUnique(colums)
}

/**
* DefinePrimaryKey: Agrega las columnas existentes a la llave primaria y las marca requeridas.
* @param colums ...string
* @return *Model
**/
func (s *Model) DefinePrimaryKey(colums ...string) *Model {
	return s.definePrimaryKey(colums)
}

/**
* DefinePrimaryKeyField: Columna de llave (cf.Key) como llave primaria.
* @return *Model
**/
func (s *Model) DefinePrimaryKeyField() *Model {
	s.definePrimaryKeyField()
	return s
}

/**
* DefineForeignKey: Llave foranea hacia el modelo withName con fks (local -> destino); no hace nada si withName no esta registrado.
* @param fks map[string]string, withName string, onDeleteCascade bool, onUpdateCascade bool
* @return *Model
**/
func (s *Model) DefineForeignKey(fks map[string]string, withName string, onDeleteCascade, onUpdateCascade bool) *Model {
	s.defineForeignKey(fks, withName, onDeleteCascade, onUpdateCascade)
	return s
}

/**
* DefineSource: Columna JSON source con el nombre dado; si el modelo ya tiene source la devuelve.
* @param name string
* @return *Column
**/
func (s *Model) DefineSource(name string) *Column {
	return s.defineSource(name)
}

/**
* DefineSourceField: Columna JSON source con el nombre por defecto (cf.Source).
* @return *Column
**/
func (s *Model) DefineSourceField() *Column {
	return s.defineSourceField()
}

/**
* DefineIndexField: Columna oculta de indice (cf.Index).
* @return *Column
**/
func (s *Model) DefineIndexField() *Column {
	return s.defineIndexField()
}

/**
* DefineAtribute: Atributo name dentro de la columna source (la crea si falta).
* @param name string, typeData TypeData
* @return *Column
**/
func (s *Model) DefineAtribute(name string, typeData TypeData) *Column {
	return s.defineAtribute(name, typeData)
}

/**
* DefineCreatedAtField: Columna de fecha de creacion con indice.
* @return *Column
**/
func (s *Model) DefineCreatedAtField() *Column {
	return s.defineCreatedAtField()
}

/**
* DefineUpdatedAtField: Columna de fecha de actualizacion con indice.
* @return *Column
**/
func (s *Model) DefineUpdatedAtField() *Column {
	return s.defineUpdatedAtField()
}

/**
* DefineStatusField: Columna de estado con indice.
* @return *Column
**/
func (s *Model) DefineStatusField() *Column {
	return s.defineStatusField()
}

/**
* DefineSystemKeyField: Columna oculta de llave de sistema con indice.
* @return *Column
**/
func (s *Model) DefineSystemKeyField() *Column {
	return s.defineSystemKeyField()
}

/**
* DefineProjectField: Columna de proyecto con indice.
* @return *Column
**/
func (s *Model) DefineProjectField() *Column {
	return s.defineProjectField()
}

/**
* DefineHidden: Marca columnas como ocultas: no salen en consultas sin select ni en las JSON (un atributo oculto si
* sale dentro de source sin select); el API fluido las devuelve si se piden por nombre.
* @param colums ...string
* @return *Model
**/
func (s *Model) DefineHidden(colums ...string) *Model {
	s.defineHidden(colums)
	return s
}

/**
* DefineRequired: Marca como requeridas las columnas existentes (CheckRequired).
* @param colums ...string
* @return *Model
**/
func (s *Model) DefineRequired(colums ...string) *Model {
	s.defineRequired(colums)
	return s
}

/**
* DefineRelation: Columna virtual name y llave foranea en cascada hacia withName; nil si withName no esta registrado. limit no se usa.
* @param name string, withName string, fks map[string]string, limit int
* @return *Relation
**/
func (s *Model) DefineRelation(name, withName string, fks map[string]string, limit int) *Relation {
	return s.defineRelation(name, withName, fks, limit)
}

/**
* DefineRollup: Rollup name que trae fields de withName por fks y los muestra como atributos; nil si withName no esta registrado.
* @param name string, withName string, fks map[string]string, fields []string
* @return *Rollup
**/
func (s *Model) DefineRollup(name, withName string, fks map[string]string, fields []string) *Rollup {
	return s.defineRollup(name, withName, fks, fields, ShowAtrib)
}

/**
* DefineObject: Rollup name que trae fields de withName por fks y los muestra como objeto; no hace nada si withName no esta registrado.
* @param name string, withName string, fks map[string]string, fields []string
* @return *Model
**/
func (s *Model) DefineObject(name, withName string, fks map[string]string, fields []string) *Model {
	s.defineRollup(name, withName, fks, fields, ShowObject)
	return s
}

/**
* DefineDetail: Columna de detalle name y su modelo "<modelo>_<name>" (lo crea si falta); devuelve el modelo de detalle.
* @param name string, fks map[string]string, limit int
* @return *Model
**/
func (s *Model) DefineDetail(name string, fks map[string]string, limit int) *Model {
	return s.defineDetail(name, fks, limit)
}

/**
* DefineModel: Define las columnas estandar: creado, actualizado, estado, llave primaria, source, llave de sistema e indice.
* @return *Model
**/
func (s *Model) DefineModel() *Model {
	return s.defineModel()
}

/**
* DefineProjectModel: Como DefineModel, mas la columna de proyecto.
* @return *Model
**/
func (s *Model) DefineProjectModel() *Model {
	return s.defineProjectModel()
}

/**
* DefineCalc: Columna calculada name con su funcion (CalcFunction); si la columna ya existe no hace nada. Defecto: la funcion
* nunca se ejecuta en las consultas.
* @param name string, fn DataFunction
* @return *Model
**/
func (s *Model) DefineCalc(name string, fn DataFunction) *Model {
	result := s.getColumn(name)
	if result != nil {
		return s
	}

	result = newColumn(s, name, "", TpCalc, TypeDataNone, TypeDataNone.DefaultValue())
	s.addColumn(result)
	s.CalcFunction[name] = fn
	return s
}

/**
* DefineCalcTx: Columna calculada name con su funcion transaccional (CalcFunctionTx); si existe no hace nada. Defecto: nunca se ejecuta.
* @param name string, fn DataFunctionTx
* @return *Model
**/
func (s *Model) DefineCalcTx(name string, fn DataFunctionTx) *Model {
	result := s.getColumn(name)
	if result != nil {
		return s
	}

	result = newColumn(s, name, "", TpCalc, TypeDataNone, TypeDataNone.DefaultValue())
	s.addColumn(result)
	s.CalcFunctionTx[name] = fn
	return s
}
