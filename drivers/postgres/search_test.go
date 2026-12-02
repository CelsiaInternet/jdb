package postgres

import (
	"fmt"
	"strings"
	"testing"

	"github.com/celsiainternet/jdb/jdb"
)

/**
* searchFields: nombre (columna) y correo (atributo en _data) con el alias de tabla dado.
* @param as string
* @return []*jdb.Field
**/
func searchFields(as string) []*jdb.Field {
	source := &jdb.Model{SourceField: &jdb.Column{Name: "_data"}}
	name := &jdb.Field{Model: &jdb.QlFrom{As: as, Model: source}, Name: "name", TypeColumn: jdb.TpColumn, TypeData: jdb.TypeDataText}
	email := &jdb.Field{Model: &jdb.QlFrom{As: as, Model: source}, Name: "email", TypeColumn: jdb.TpAtribute, TypeData: jdb.TypeDataText}
	return []*jdb.Field{name, email}
}

func TestWhereTextSearchSql(t *testing.T) {
	cases := []struct {
		name  string
		where func(where *jdb.QlWhere)
		want  string
	}{
		{"texto sin tildes ni mayusculas", func(where *jdb.QlWhere) {
			where.Where(&jdb.TextSearch{Fields: searchFields("A")}).Search("Gómez")
		}, `public.jdb_unaccent(lower(COALESCE(A."name"::text, '') || ' ' || COALESCE(A."_data"#>>'{"email"}', ''))) LIKE '%' || public.jdb_unaccent(lower('Gómez')) || '%'`},
		{"sin campos no encuentra nada", func(where *jdb.QlWhere) {
			where.Where(&jdb.TextSearch{}).Search("ana")
		}, `FALSE`},
		{"search en un campo sigue siendo ILIKE", func(where *jdb.QlWhere) {
			where.Where(searchFields("A")[0]).Search("ana")
		}, `A."name" ILIKE '%' || 'ana' || '%'`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			where := &jdb.QlWhere{}
			c.where(where)
			got := whereConditions(where)
			if normalize(got) != normalize(c.want) {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestSearchIndexExpr(t *testing.T) {
	// El indice usa la misma expresion que la consulta, sin alias de tabla.
	query := searchExpr(searchFields("A"))
	index := searchExpr(searchFields(""))
	if strings.ReplaceAll(query, "A.", "") != index {
		t.Fatalf("query %s, index %s", query, index)
	}

	model := &jdb.Model{Table: "people"}
	name := searchIndexName(model, index)
	if !strings.HasPrefix(name, "people_search_") || len(name) != len("people_search_")+8 {
		t.Fatalf("got %s", name)
	}
	if other := searchIndexName(model, index+" "); other == name {
		t.Fatalf("misma expresion para campos distintos: %s", other)
	}
}

func TestSearchIndexDrop(t *testing.T) {
	// Con campos: crea el indice actual y borra los demas <tabla>_search_<hash>; sin campos: los borra todos.
	model := &jdb.Model{Schema: "crm", Table: "people"}
	keep := searchIndexName(model, "expr")
	drop := ddlSearchDrop(model, keep)
	wants := []string{
		"lower(schemaname) = lower('crm')",
		"lower(tablename) = lower('people')",
		"left(lower(indexname), 14) = lower('people_search_')",
		"substr(indexname, 15) ~ '^[0-9a-f]{8}$'",
		"lower(indexname) <> lower('" + keep + "')",
		"DROP INDEX IF EXISTS %I.%I",
	}
	for _, want := range wants {
		if !strings.Contains(drop, want) {
			t.Fatalf("falta %q en %s", want, drop)
		}
	}

	empty := ddlSearch(model)
	if strings.Contains(empty, "CREATE INDEX") || !strings.Contains(empty, "lower(indexname) <> lower('')") {
		t.Fatalf("sin campos: %s", empty)
	}
}

func TestSearchIndexQualifiesTrgmSchema(t *testing.T) {
	// gin_trgm_ops se califica con el esquema de pg_trgm en tiempo de ejecucion: no depende del search_path.
	model := &jdb.Model{Schema: "vcore", Table: "customers", SourceField: &jdb.Column{Name: "_data"}}
	expr := searchExpr(searchFields(""))
	name := searchIndexName(model, searchText(searchFields(""), true))
	sql := ddlSearchIndex(name, tableName(model), expr)
	wants := []string{
		"e.extname = 'pg_trgm'",
		"RAISE EXCEPTION",
		"EXECUTE format('CREATE INDEX IF NOT EXISTS %s ON %s USING GIN ((%s) %I.gin_trgm_ops)'",
		fmt.Sprint(quote(`"` + name + `"`)),
		fmt.Sprint(quote(`"vcore"."customers"`)),
		fmt.Sprint(quote(expr)),
		", trgm_schema);",
	}
	for _, want := range wants {
		if !strings.Contains(sql, want) {
			t.Fatalf("falta %q en %s", want, sql)
		}
	}
	if strings.Contains(sql, ") gin_trgm_ops") {
		t.Fatalf("gin_trgm_ops sin esquema: %s", sql)
	}

	// La funcion se actualiza si apunta a otro esquema de unaccent.
	for _, want := range []string{"CREATE OR REPLACE FUNCTION public.jdb_unaccent(text)", "current_body <> body", "insufficient_privilege"} {
		if !strings.Contains(ddlSearchSetup, want) {
			t.Fatalf("falta %q en ddlSearchSetup", want)
		}
	}
}
