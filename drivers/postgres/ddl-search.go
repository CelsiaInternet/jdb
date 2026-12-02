package postgres

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"

	"github.com/celsiainternet/elvis/strs"
	"github.com/celsiainternet/jdb/jdb"
)

/* searchFunction: unaccent marcada IMMUTABLE (la de la extension no lo es) para poder indexarla. */
const searchFunction = "public.jdb_unaccent"

/* ddlSearchSetup: extensiones y funcion de la busqueda; idempotente. La funcion llama a unaccent con su esquema y
 * su diccionario calificados, para que el indice no dependa del search_path. Si la funcion ya existe pero apunta a
 * otro esquema (la extension se movio con ALTER EXTENSION ... SET SCHEMA), se reemplaza con la misma firma: los
 * indices que la usan se conservan. Sin permiso para reemplazarla (otro dueño) el bloque solo avisa (WARNING), pero
 * la funcion sigue apuntando al esquema anterior y la busqueda falla hasta que su dueño la actualice. */
const ddlSearchSetup = `
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS unaccent;
DO $jdb$
DECLARE
	ext_schema text;
	body text;
	current_body text;
BEGIN
	SELECT n.nspname INTO ext_schema FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace WHERE e.extname = 'unaccent';
	body := format('SELECT %I.unaccent(%L::regdictionary, $1)', ext_schema, quote_ident(ext_schema) || '.unaccent');
	SELECT p.prosrc INTO current_body FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'public' AND p.proname = 'jdb_unaccent' AND p.pronargs = 1;
	IF current_body IS NULL THEN
		EXECUTE format('CREATE FUNCTION public.jdb_unaccent(text) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS %L', body);
	ELSIF current_body <> body THEN
		BEGIN
			EXECUTE format('CREATE OR REPLACE FUNCTION public.jdb_unaccent(text) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS %L', body);
		EXCEPTION WHEN insufficient_privilege THEN
			RAISE WARNING 'jdb: public.jdb_unaccent no apunta al esquema de unaccent (%) y no hay permiso para actualizarla', ext_schema;
		END;
	END IF;
END
$jdb$;`

/**
* ddlSearchIndex: CREATE INDEX del indice de trigramas dentro de un bloque DO que califica gin_trgm_ops con el esquema
* donde esta instalada pg_trgm: si la extension quedo en un esquema fuera del search_path (otro servicio la creo
* primero) el nombre sin esquema no existe para esta conexion. El nombre, la tabla y la expresion van como literales
* y se escriben tal cual (ya vienen escapados).
* @param name, table, expr string
* @return string
**/
func ddlSearchIndex(name, table, expr string) string {
	index := quoteName(name)
	tag := dollarTag(index, table, expr)
	return fmt.Sprintf(`
DO %s
DECLARE
	trgm_schema text;
BEGIN
	SELECT n.nspname INTO trgm_schema FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace WHERE e.extname = 'pg_trgm';
	IF trgm_schema IS NULL THEN
		RAISE EXCEPTION 'jdb: la extension pg_trgm no esta instalada';
	END IF;
	EXECUTE format('CREATE INDEX IF NOT EXISTS %%s ON %%s USING GIN ((%%s) %%I.gin_trgm_ops)', %v, %v, %v, trgm_schema);
END
%s;`, tag, quote(index), quote(table), quote(expr), tag)
}

/**
* searchPart: Un campo de la busqueda como texto, sin nulos. Igual en la consulta (con el alias de la tabla) y
* en el indice (sin alias): Postgres compara la expresion, no el texto. Con legacy da el texto de antes de escapar
* nombres y rutas, que solo se usa para el hash del nombre del indice (searchIndexName).
* @param field jdb.Field, legacy bool
* @return string
**/
func searchPart(field jdb.Field, legacy bool) string {
	tableAlias := ""
	if field.Model != nil {
		tableAlias = field.Model.As
	}

	name := func(value string) string {
		if legacy {
			return value
		}
		return quoteName(value)
	}
	path := func(keys ...string) string {
		if legacy {
			return fmt.Sprintf(`'{%s}'`, strings.Join(keys, ","))
		}
		return jsonPath(keys...)
	}

	if len(field.Path) > 0 {
		column := strs.Append(tableAlias, name(field.Name), ".")
		return fmt.Sprintf(`COALESCE(%s#>>%s, '')`, column, path(field.Path...))
	}

	if field.TypeColumn == jdb.TpColumn {
		column := strs.Append(tableAlias, name(field.Name), ".")
		return fmt.Sprintf(`COALESCE(%s::text, '')`, column)
	}

	if field.TypeColumn == jdb.TpAtribute && field.Model != nil && field.Model.Model != nil && field.Model.SourceField != nil {
		source := strs.Append(tableAlias, name(field.Model.SourceField.Name), ".")
		return fmt.Sprintf(`COALESCE(%s#>>%s, '')`, source, path(field.Name))
	}

	return ""
}

/**
* searchText: Los campos de la busqueda unidos con un espacio, en minusculas y sin tildes; "" si no hay campos.
* @param fields []*jdb.Field, legacy bool
* @return string
**/
func searchText(fields []*jdb.Field, legacy bool) string {
	parts := []string{}
	for _, field := range fields {
		if field == nil {
			continue
		}

		part := searchPart(*field, legacy)
		if part != "" {
			parts = append(parts, part)
		}
	}

	if len(parts) == 0 {
		return ""
	}

	text := strings.Join(parts, " || ' ' || ")
	return fmt.Sprintf(`%s(lower(%s))`, searchFunction, text)
}

/**
* searchExpr: Expresion de la busqueda con nombres y rutas escapados; "" si no hay campos. Es la expresion del
* indice de trigramas (ddlSearch) y la de la consulta (searchCondition).
* @param fields []*jdb.Field
* @return string
**/
func searchExpr(fields []*jdb.Field) string {
	return searchText(fields, false)
}

/**
* searchCondition: Condicion Search sobre un TextSearch: la expresion contiene la palabra, sin tildes ni
* mayusculas. Sin campos no encuentra nada.
* @param search jdb.TextSearch, val interface{}
* @return string
**/
func searchCondition(search jdb.TextSearch, val interface{}) string {
	expr := searchExpr(search.Fields)
	if expr == "" {
		return "FALSE"
	}

	return fmt.Sprintf(`%s LIKE '%%' || %s(lower(%v)) || '%%'`, expr, searchFunction, val)
}

/**
* searchIndexPrefix: Inicio del nombre de los indices de busqueda de la tabla (<tabla>_search_), con la tabla
* recortada a 40 letras para no pasar el limite de nombres de postgres.
* @param model *jdb.Model
* @return string
**/
func searchIndexPrefix(model *jdb.Model) string {
	table := model.Table
	if len(table) > 40 {
		table = table[:40]
	}

	return fmt.Sprintf("%s_search_", table)
}

/**
* searchIndexName: Nombre del indice de busqueda de la tabla, con un hash de la expresion: si cambian los campos
* cambia el nombre, se crea otro indice y ddlSearchDrop borra el anterior. El hash se calcula sobre el texto de antes
* de escapar nombres y rutas (searchText legacy) para que las tablas ya creadas conserven su indice.
* @param model *jdb.Model, key string
* @return string
**/
func searchIndexName(model *jdb.Model, key string) string {
	hash := fnv.New32a()
	hash.Write([]byte(key))
	sum := hash.Sum32()
	prefix := searchIndexPrefix(model)
	return fmt.Sprintf("%s%08x", prefix, sum)
}

/**
* dollarTag: Etiqueta de dollar quoting ($jdb$, $jdbx$…) que no aparece en ningun texto: un nombre con $jdb$ cerraria
* el bloque DO antes de tiempo.
* @param texts ...string
* @return string
**/
func dollarTag(texts ...string) string {
	tag := "$jdb$"
	for slices.ContainsFunc(texts, func(text string) bool { return strings.Contains(text, tag) }) {
		tag = tag[:len(tag)-1] + "x$"
	}

	return tag
}

/**
* ddlSearchDrop: Borra los indices de busqueda de la tabla (<tabla>_search_<8 hex>, los que crea ddlSearch) que no
* son keep: quedan de campos anteriores. Con keep "" los borra todos (el modelo ya no declara campos). No toca otros
* indices de la tabla.
* @param model *jdb.Model, keep string
* @return string
**/
func ddlSearchDrop(model *jdb.Model, keep string) string {
	// Nombres comparados como texto en el catalogo: van como literales (quote), no como identificadores.
	prefix := searchIndexPrefix(model)
	size := len(prefix)
	hashStart := size + 1
	schema := quote(model.Schema)
	table := quote(model.Table)
	prefixLit := quote(prefix)
	keepLit := quote(keep)
	tag := dollarTag(model.Schema, model.Table, keep)
	return fmt.Sprintf(`
DO %s
DECLARE
	idx record;
BEGIN
	FOR idx IN SELECT schemaname, indexname FROM pg_indexes
		WHERE lower(schemaname) = lower(%v) AND lower(tablename) = lower(%v)
		AND left(lower(indexname), %d) = lower(%v) AND substr(indexname, %d) ~ '^[0-9a-f]{8}$'
		AND lower(indexname) <> lower(%v)
	LOOP
		EXECUTE format('DROP INDEX IF EXISTS %%I.%%I', idx.schemaname, idx.indexname);
	END LOOP;
END
%s;`, tag, schema, table, size, prefixLit, hashStart, keepLit, tag)
}

/**
* ddlSearch: Extensiones, funcion e indice GIN de trigramas de los campos de busqueda del modelo (DefineSearch) y
* borrado de los indices de busqueda de campos anteriores; sin campos, solo ese borrado. Todo es idempotente: se
* ejecuta en cada inicio, tambien con la tabla ya creada.
* @param model *jdb.Model
* @return string
**/
func ddlSearch(model *jdb.Model) string {
	fields := []*jdb.Field{}
	for _, name := range model.SearchFields {
		field := model.GetField(name)
		if field != nil {
			fields = append(fields, field)
		}
	}

	expr := searchExpr(fields)
	if expr == "" {
		return ddlSearchDrop(model, "")
	}

	key := searchText(fields, true)
	name := searchIndexName(model, key)
	table := tableName(model)
	index := ddlSearchIndex(name, table, expr)
	drop := ddlSearchDrop(model, name)
	result := strs.Append(ddlSearchSetup, index, "\n")
	return strs.Append(result, drop, "\n")
}
