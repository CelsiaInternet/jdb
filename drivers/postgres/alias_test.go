package postgres

import (
	"strings"
	"testing"

	"github.com/celsiainternet/elvis/et"
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* aliasModels: modelo sin source (TypeSelect Select) y con source (TypeSelect Source), cada uno con una
* columna visible (name) y una oculta (secret). Sin Init: no se conecta a una base.
* @param t *testing.T
* @return *jdb.Model, *jdb.Model
**/
func aliasModels(t *testing.T) (*jdb.Model, *jdb.Model) {
	db, err := jdb.NewDatabase("f101_alias", "postgres")
	if err != nil {
		t.Fatal(err)
	}
	schema := jdb.NewSchema(db, "test")
	plain := jdb.NewModel(schema, "alias_plain", 1)
	plain.DefineColumn(jdb.KEY, jdb.TypeDataKey)
	plain.DefineColumn("name", jdb.TypeDataText)
	plain.DefineColumn("secret", jdb.TypeDataText)
	plain.DefineHidden("secret")

	source := jdb.NewModel(schema, "alias_source", 1)
	source.DefineModel()
	source.DefineColumn("name", jdb.TypeDataText)
	source.DefineColumn("secret", jdb.TypeDataText)
	source.DefineHidden("secret")

	return plain, source
}

/**
* selectSql: SELECT, FROM y GROUP BY que arma el driver para la consulta, sin ejecutarla.
* @param ql *jdb.Ql
* @return string
**/
func selectSql(ql *jdb.Ql) string {
	s := &Params{}
	result := s.sqlSelect(ql)
	result = joinSql(result, s.sqlFrom(ql.Froms))
	result = joinSql(result, s.sqlGroupBy(ql))
	return result
}

// joinSql une dos partes del SQL con un salto de linea.
var joinSql = func(a, b string) string { return a + "\n" + b }

// maliciousAliases: alias que cierran la comilla simple, encadenan una sentencia, abren una subconsulta o cierran la comilla doble.
var maliciousAliases = map[string]string{
	"comilla simple": `x', secret, 'y`,
	"punto y coma":   `x; DROP TABLE t; --`,
	"subconsulta":    `x, (SELECT secret FROM test.alias_plain LIMIT 1) AS y`,
	"comilla doble":  `x" , secret AS "y`,
}

func TestSelectMaliciousAliasIsDiscarded(t *testing.T) {
	plain, source := aliasModels(t)
	for _, model := range []*jdb.Model{plain, source} {
		for name, alias := range maliciousAliases {
			t.Run(model.Name+"/"+name, func(t *testing.T) {
				if field := model.GetField("name:" + alias); field != nil {
					t.Fatalf("GetField acepto el alias %q", alias)
				}

				for _, ql := range []*jdb.Ql{
					jdb.From(model).Select("name:" + alias).GroupBy("name:" + alias),
					jdb.From(model).Data("name:" + alias),
				} {
					got := selectSql(ql)
					if strings.Contains(got, alias) || strings.Contains(got, "secret") {
						t.Fatalf("el alias o la oculta llegan al SQL:\n%s", got)
					}
				}
			})
		}
	}
}

func TestSelectValidAliasIsQuoted(t *testing.T) {
	plain, source := aliasModels(t)

	got := normalize(selectSql(jdb.From(plain).Select("name:fullName")))
	if !strings.Contains(got, `A."name"AS"fullname"`) {
		t.Fatalf("select con alias: %s", got)
	}

	got = normalize(selectSql(jdb.From(source).Data("name:fullName")))
	if !strings.Contains(got, `jsonb_build_object('fullName',A."name")`) {
		t.Fatalf("source con alias: %s", got)
	}

	got = normalize(selectSql(jdb.From(plain).Select("name:fullName").GroupBy("name:fullName")))
	if !strings.Contains(got, `GROUPBYA."name"`) || strings.Contains(got, `GROUPBYA."name"AS`) {
		t.Fatalf("group by con alias: %s", got)
	}
}

func TestDriverEscapesAliasAndKeys(t *testing.T) {
	cases := map[string]string{
		`x', secret, 'y`:      `'x'', secret, ''y'`,
		`x" , secret AS "y`:   `"x"" , secret as ""y"`,
		`x; DROP TABLE t; --`: `"x; drop table t; --"`,
	}
	for alias, want := range cases {
		field := jdb.Field{Model: &jdb.QlFrom{As: "A"}, Name: "name", As: alias, TypeColumn: jdb.TpColumn}

		got := aliasAsField(field)
		if strings.HasPrefix(want, `"`) && got != `A."name" AS `+want {
			t.Errorf("aliasAsField(%q) = %s", alias, got)
		}
		if strings.HasPrefix(want, `"`) {
			continue
		}

		got = (&Params{}).sqlAtributes([]interface{}{&field})
		if !strings.Contains(got, want+`, A."name"`) {
			t.Errorf("sqlAtributes(%q) = %s", alias, got)
		}
	}

	agg := &jdb.Agregation{Agregation: jdb.AgregationSum, Value: "A.total", As: `t" , secret AS "y`}
	got := aliasAsAgregation(agg)
	if got != `SUM(A.total) AS "t"" , secret as ""y"` {
		t.Errorf("aliasAsAgregation = %s", got)
	}

	got = quoteAgregation(*agg).(string)
	if got != `SUM(A.total) AS "t"" , secret as ""y"` {
		t.Errorf("quoteAgregation = %s", got)
	}
}

func TestAgregationAliasIsValidated(t *testing.T) {
	if got := jdb.SUM("A.total", "total").As; got != "total" {
		t.Errorf("alias valido: %s", got)
	}
	if got := jdb.SUM("A.total", "x; DROP TABLE t").As; got != "SUM" {
		t.Errorf("alias invalido: %s", got)
	}
	if got := jdb.COUNT("A._id", `x"y`).As; got != "COUNT" {
		t.Errorf("alias invalido: %s", got)
	}
}

type customStatus string

type customPayload struct {
	Name string `json:"name"`
}

func TestQuoteDefaultIsEscaped(t *testing.T) {
	status := customStatus("it's")
	cases := []struct {
		name string
		val  interface{}
		want interface{}
	}{
		{"string propio", customStatus("it's"), `'it''s'`},
		{"puntero", &status, `'it''s'`},
		{"puntero nil", (*customStatus)(nil), "NULL"},
		{"struct", customPayload{Name: "it's"}, `'{"name":"it''s"}'`},
		{"int propio", jdb.TypeData(3), int64(3)},
	}
	for _, c := range cases {
		if got := quote(c.val); got != c.want {
			t.Errorf("%s: got %v (%T), want %v", c.name, got, got, c.want)
		}
	}
}

func TestJsonQuoteIsEscaped(t *testing.T) {
	cases := []struct {
		name string
		val  interface{}
		want interface{}
	}{
		{"string", "it's", `'"it''s"'`},
		{"numero", 5, `'5'`},
		{"bool", true, `'true'`},
		{"json", et.Json{"a": "it's"}, `'{"a":"it''s"}'`},
		{"mapa", map[string]interface{}{"a": "it's"}, `'{"a":"it''s"}'`},
		{"lista de strings", []string{"it's", "b"}, `'["it''s","b"]'`},
		{"lista", []interface{}{"it's"}, `'["it''s"]'`},
		{"bytes", []uint8("it's"), `'it''s'`},
		{"nil", nil, "NULL"},
	}
	for _, c := range cases {
		if got := JsonQuote(c.val); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
