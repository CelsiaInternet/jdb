package postgres

import (
	"fmt"
	"hash/fnv"
	"strings"
	"testing"

	"github.com/celsiainternet/elvis/et"
	jdb "github.com/celsiainternet/jdb/jdb"
)

// oddKey: llave de atributo con comilla simple, comilla doble, llave de cierre, coma, punto y coma y backslash.
const oddKey = `a'b"c}d,e;f\g`

// oddKeyPath: la ruta que debe salir para oddKey (" y \ escapados para el arreglo, ' duplicada para el literal).
const oddKeyPath = `'{"a''b\"c}d,e;f\\g"}'`

/**
* identModel: Modelo en memoria con tabla y columna con mayusculas, un atributo normal, uno con oddKey, indices y
* busqueda sobre ambos.
* @return *jdb.Model
**/
func identModel() *jdb.Model {
	db := &jdb.DB{Name: "test"}
	schema := jdb.NewSchema(db, "Crm")
	model := jdb.NewModel(schema, "People", 1)
	model.DefineProjectModel()
	model.DefineColumn("fullName", jdb.TypeDataText)
	model.DefineAtribute("email", jdb.TypeDataText)
	model.DefineAtribute(oddKey, jdb.TypeDataText)
	model.DefineIndex(true, "fullName", "email", oddKey)
	model.DefineSearch("fullName", "email")

	return model
}

/**
* aliasField: Campo del modelo con el alias de tabla A, como lo resuelve una consulta.
* @param model *jdb.Model, name string
* @return *jdb.Field
**/
func aliasField(model *jdb.Model, name string) *jdb.Field {
	field := model.GetField(name)
	if field == nil {
		return nil
	}
	field.Model = &jdb.QlFrom{As: "A", Model: model}
	return field
}

/**
* modelColumn: Columna del modelo por nombre.
* @param model *jdb.Model, name string
* @return *jdb.Column
**/
func modelColumn(model *jdb.Model, name string) *jdb.Column {
	for _, col := range model.GetColumns() {
		if col.Name == name {
			return col
		}
	}
	return nil
}

func TestJsonPathEscapes(t *testing.T) {
	cases := map[string][]string{
		`'{"email"}'`:                     {"email"},
		`'{"sync_external","attempts"}'`:  {"sync_external", "attempts"},
		oddKeyPath:                        {oddKey},
		`'{"x''}'' ; DROP TABLE t; --"}'`: {`x'}' ; DROP TABLE t; --`},
	}
	for want, keys := range cases {
		if got := jsonPath(keys...); got != want {
			t.Errorf("jsonPath(%q) = %s, want %s", keys, got, want)
		}
	}
}

func TestQuoteNameFoldsAsciiOnly(t *testing.T) {
	cases := map[string]string{
		"fullName":     `"fullname"`,
		`my"Table`:     `"my""table"`,
		"Ñandú":        `"Ñandú"`,
		"x; DROP t --": `"x; drop t --"`,
	}
	for name, want := range cases {
		if got := quoteName(name); got != want {
			t.Errorf("quoteName(%q) = %s, want %s", name, got, want)
		}
	}

	if got := quoteTable("Crm", "People"); got != `"crm"."people"` {
		t.Errorf("quoteTable = %s", got)
	}
}

func TestAtributeFieldIsEscaped(t *testing.T) {
	model := identModel()
	field := aliasField(model, oddKey)
	if field == nil {
		t.Fatal("el atributo no se resolvio")
	}

	got := asField(*field)
	want := `COALESCE(A."_data"#>>` + oddKeyPath + `, '')`
	if got != want {
		t.Fatalf("asField = %s, want %s", got, want)
	}

	got = (&Params{}).sqlAtributes([]interface{}{field})
	if !strings.Contains(got, `'a''b"c}d,e;f\g', `+want) {
		t.Fatalf("sqlAtributes = %s", got)
	}
}

func TestDdlQuotesIdentifiers(t *testing.T) {
	model := identModel()
	s := &Params{version: 13}

	table := s.ddlTable(model)
	for _, want := range []string{`CREATE TABLE IF NOT EXISTS "crm"."people"`, `"fullname" VARCHAR(250)`, `"_data" JSONB`} {
		if !strings.Contains(table, want) {
			t.Errorf("falta %q en %s", want, table)
		}
	}

	index := s.ddlTableIndex(model)
	wants := []string{
		`CREATE INDEX IF NOT EXISTS "people_fullname_idx" ON "crm"."people"("fullname");`,
		`CREATE INDEX IF NOT EXISTS "people_email_idx" ON "crm"."people" (("_data"#>>'{"email"}'));`,
		`(("_data"#>>` + oddKeyPath + `));`,
		`CREATE INDEX IF NOT EXISTS "people__data_idx" ON "crm"."people" USING GIN("_data" jsonb_path_ops);`,
		`ADD CONSTRAINT "people_pk" PRIMARY KEY ("_id");`,
	}
	for _, want := range wants {
		if !strings.Contains(index, want) {
			t.Errorf("falta %q en %s", want, index)
		}
	}
}

func TestAtributeIndexMatchesQuery(t *testing.T) {
	// El indice de expresion de un atributo y la consulta deben dar la misma expresion (sin el alias de tabla)
	// para que el planner use el indice.
	model := identModel()
	field := aliasField(model, "email")
	query := asField(*field)
	index := ddlIndex(model, "people_email_idx", modelColumn(model, "email"))

	expr := strings.TrimSuffix(strings.TrimPrefix(query, "COALESCE(A."), ", '')")
	if !strings.Contains(index, "(("+expr+"))") {
		t.Fatalf("consulta %s, indice %s", query, index)
	}
}

func TestSearchIndexNameIsStable(t *testing.T) {
	// El nombre del indice de busqueda se calcula sobre el texto de antes de escapar: las tablas ya creadas
	// conservan su indice.
	model := identModel()
	legacy := `public.jdb_unaccent(lower(COALESCE(fullName::text, '') || ' ' || COALESCE(_data#>>'{email}', '')))`
	hash := fnv.New32a()
	hash.Write([]byte(legacy))
	want := fmt.Sprintf("People_search_%08x", hash.Sum32())

	sql := ddlSearch(model)
	// El CREATE INDEX va dentro de un DO (gin_trgm_ops calificado): nombre, tabla y expresion como literales.
	if !strings.Contains(sql, `'"`+strings.ToLower(want)+`"', '"crm"."people"', `) {
		t.Fatalf("falta el indice %s en %s", want, sql)
	}
	if !strings.Contains(sql, `COALESCE("fullname"::text, '''') || '' '' || COALESCE("_data"#>>''{"email"}'', '''')`) {
		t.Fatalf("expresion sin escapar: %s", sql)
	}
}

func TestSearchDropDollarTag(t *testing.T) {
	model := &jdb.Model{Schema: "crm", Table: "x$jdb$y"}
	drop := ddlSearchDrop(model, "")
	if !strings.Contains(drop, "DO $jdbx$") || !strings.HasSuffix(drop, "$jdbx$;") {
		t.Fatalf("etiqueta: %s", drop)
	}
	if !strings.Contains(drop, "lower(tablename) = lower('x$jdb$y')") {
		t.Fatalf("tabla como literal: %s", drop)
	}
}

func TestSqlDDLSinglePass(t *testing.T) {
	got := sqlDDL(`CREATE INDEX IF NOT EXISTS $1 ON $2($3);`, `"a$2$3"`, `"s"."t"`, `"c"`)
	want := `CREATE INDEX IF NOT EXISTS "a$2$3" ON "s"."t"("c");`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestTableRenameAndCopy(t *testing.T) {
	model := identModel()
	s := &Params{}
	if got := s.ddlTableRename(model, "People_backup"); got != `ALTER TABLE "crm"."people" RENAME TO "people_backup";` {
		t.Errorf("rename = %s", got)
	}

	copySql := s.ddlTableInsertTo(model, quoteTable(model.Schema, "People_backup"))
	if !strings.Contains(copySql, `INSERT INTO "crm"."people" (`) || !strings.Contains(copySql, `"fullname"`) || !strings.Contains(copySql, `FROM "crm"."people_backup";`) {
		t.Errorf("copy = %s", copySql)
	}
}

func TestCommandQuotesIdentifiers(t *testing.T) {
	model := identModel()
	data := et.Json{"fullName": "Ana", oddKey: "x"}
	command := jdb.NewCommand(model, []et.Json{data}, jdb.Insert)
	command.New = data

	sql, args := (&Params{}).sqlInsert(command)
	for _, want := range []string{`INSERT INTO "crm"."people"(`, `"fullname"`, `"_data" || jsonb_build_object(`, `'fullName', "fullname"`} {
		if !strings.Contains(sql, want) {
			t.Errorf("falta %q en %s", want, sql)
		}
	}
	if source := sourceArg(t, args); source.Str(oddKey) != "x" {
		t.Errorf("el atributo debe ir en el argumento enlazado: %v", source)
	}
}
