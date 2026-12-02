package sqlite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/celsiainternet/elvis/et"
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* callHandler: Ejecuta un handler HTTP de jdb con body y devuelve el codigo y la respuesta.
* @param t *testing.T, handler http.HandlerFunc, body et.Json
* @return int, string
**/
func callHandler(t *testing.T, handler http.HandlerFunc, body et.Json) (int, string) {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec.Code, rec.Body.String()
}

/**
* newAccountsTwo: accounts (newAccounts) con una segunda fila.
* @param t *testing.T, db *jdb.DB
* @return *jdb.Model
**/
func newAccountsTwo(t *testing.T, db *jdb.DB) *jdb.Model {
	accounts := newAccounts(t, db)
	if _, err := accounts.Insert(et.Json{jdb.KEY: "a2", "name": "Beto", "secret": "otro"}).Exec(); err != nil {
		t.Fatal(err)
	}
	return accounts
}

// S1: el where de ModelCommand se resuelve a campos; una llave desconocida da error y no toca la tabla.
func TestModelCommandWhere(t *testing.T) {
	db := connect(t)
	accounts := newAccountsTwo(t, db)
	name := db.Name + ".test.accounts"

	cases := []et.Json{
		{"delete": true, "where": et.Json{"zz": et.Json{"eq": "zz"}}},
		{"delete": true, "where": et.Json{"and": []et.Json{{"zz": et.Json{"eq": "zz"}}}}},
		{"delete": true, "where": et.Json{"or": []et.Json{{"zz": et.Json{"eq": "zz"}}}}},
		{"update": et.Json{"name": "X"}, "where": et.Json{"zz": et.Json{"eq": "zz"}}},
		{"upsert": et.Json{jdb.KEY: "a1", "name": "X"}, "where": et.Json{"zz": et.Json{"eq": "zz"}}},
	}
	for _, command := range cases {
		code, body := callHandler(t, jdb.ModelCommand, et.Json{name: command})
		if code != http.StatusBadRequest || !strings.Contains(body, "zz") {
			t.Errorf("llave desconocida %v: %d %s", command, code, body)
		}
	}

	all, err := accounts.Where("name").In("Ana", "Beto").All()
	if err != nil {
		t.Fatal(err)
	}
	if all.Count != 2 {
		t.Fatalf("la tabla cambio con una llave desconocida: %v", all.Result)
	}

	// Columna real: filtra (antes era un no-op con 200 ok:false)
	code, body := callHandler(t, jdb.ModelCommand, et.Json{name: et.Json{
		"update": et.Json{"name": "Ana2"},
		"where":  et.Json{jdb.KEY: et.Json{"eq": "a1"}},
	}})
	if code != http.StatusOK {
		t.Fatalf("update con columna: %d %s", code, body)
	}
	item, err := accounts.Where(jdb.KEY).Eq("a1").One()
	if err != nil || item.Result.Str("name") != "Ana2" {
		t.Errorf("update con columna: %v %v", item.Result, err)
	}
	item, err = accounts.Where(jdb.KEY).Eq("a2").One()
	if err != nil || item.Result.Str("name") != "Beto" {
		t.Errorf("update toco otra fila: %v %v", item.Result, err)
	}

	code, body = callHandler(t, jdb.ModelCommand, et.Json{name: et.Json{
		"delete": true,
		"where":  et.Json{"name": et.Json{"eq": "Beto"}},
	}})
	if code != http.StatusOK {
		t.Fatalf("delete con columna: %d %s", code, body)
	}
	all, err = accounts.Where(jdb.KEY).In("a1", "a2").All()
	if err != nil || all.Count != 1 || all.Result[0].Str(jdb.KEY) != "a1" {
		t.Errorf("delete con columna: %v %v", all.Result, err)
	}
}

// S3: Ql.Query sin panic con limit > 1 (ahora devuelve las primeras filas), y el sql solo con debug del servidor.
func TestQueryLimitAndDebug(t *testing.T) {
	db := connect(t)
	accounts := newAccountsTwo(t, db)

	for _, limit := range []int{2, 3, 1000} {
		result, err := accounts.Query(et.Json{"limit": limit})
		if err != nil {
			t.Fatalf("limit %d: %v", limit, err)
		}
		if !result.Bool("ok") || result.Int("count") != 2 || len(result.ArrayJson("result")) != 2 {
			t.Errorf("limit %d: se esperaban las 2 filas: %v", limit, result)
		}
	}

	result, err := accounts.Query(et.Json{"limit": 0})
	if err != nil || result.Int("count") != 2 {
		t.Errorf("limit 0: %v %v", result, err)
	}

	result, err = accounts.Query(et.Json{"limit": 0, "debug": true})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := result["sql"]; ok {
		t.Errorf("debug del cliente devolvio el sql: %v", result)
	}

	accounts.Debug()
	result, err = accounts.Query(et.Json{"limit": 0})
	if err != nil {
		t.Fatal(err)
	}
	if result.Str("sql") == "" {
		t.Errorf("debug del modelo sin sql: %v", result)
	}

	// FirstTx/Last fuera de rango: vacio sin panic
	for _, n := range []int{2, 5, -3} {
		item, err := jdb.From(accounts).First(n)
		if err != nil || item.Ok {
			t.Errorf("First(%d): %v %v", n, item, err)
		}
	}
	item, err := jdb.From(accounts).Last(3)
	if err != nil || item.Ok {
		t.Errorf("Last(3): %v %v", item, err)
	}
	item, err = jdb.From(accounts).Last(1)
	if err != nil || !item.Ok {
		t.Errorf("Last(1): %v %v", item, err)
	}
}

// S4: en las consultas JSON las ocultas se ignoran en selects y dan error en wheres; el fluido no cambia.
func TestHiddenInJsonQueries(t *testing.T) {
	db := connect(t)
	accounts := newAccounts(t, db)

	list, err := jdb.RunQuery(accounts, et.Json{"selects": []string{"name", "secret", "secret:s"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Result) != 1 || list.Result[0]["secret"] != nil || list.Result[0]["s"] != nil || list.Result[0].Str("name") != "Ana" {
		t.Errorf("RunQuery selects con oculta: %v", list.Result)
	}

	wheres := [][]et.Json{
		{{"secret": et.Json{"like": "s3%"}}},
		{{"name": et.Json{"eq": "Ana"}}, {"and": et.Json{"secret": et.Json{"eq": "s3cr3t"}}}},
		{{"name": et.Json{"eq": "Ana"}}, {"or": et.Json{"secret": et.Json{"eq": "s3cr3t"}}}},
		{{"concat": et.Json{"fields": []string{"name", "secret"}, "like": "%s3%"}}},
		{{jdb.SYSID: et.Json{"notNull": true}}},
	}
	for _, where := range wheres {
		_, err := jdb.RunQuery(accounts, et.Json{"wheres": where})
		if err == nil {
			t.Errorf("RunQuery wheres con oculta sin error: %v", where)
		}
	}

	result, err := accounts.Query(et.Json{"select": []string{"name", "secret"}, "limit": 0})
	if err != nil {
		t.Fatal(err)
	}
	rows := result.ArrayJson("result")
	if len(rows) != 1 || rows[0]["secret"] != nil || rows[0].Str("name") != "Ana" {
		t.Errorf("Query select con oculta: %v", result)
	}

	for _, where := range []et.Json{
		{"secret": et.Json{"eq": "s3cr3t"}},
		{"name": et.Json{"eq": "Ana"}, "and": []et.Json{{"secret": et.Json{"like": "s%"}}}},
		{"or": []et.Json{{"secret": et.Json{"like": "s%"}}}},
	} {
		_, err := accounts.Query(et.Json{"where": where, "limit": 0})
		if err == nil {
			t.Errorf("Query where con oculta sin error: %v", where)
		}
	}

	// Fluido: sin cambios
	item, err := jdb.From(accounts).Data("secret").Where("secret").Eq("s3cr3t").One()
	if err != nil || item.Result.Str("secret") != "s3cr3t" {
		t.Errorf("fluido con oculta: %v %v", item.Result, err)
	}
}

// S7: sin panics en ModelDescribe (schema sin punto), From desconocido y Detail desconocido.
func TestNoPanics(t *testing.T) {
	db := connect(t)
	accounts := newAccounts(t, db)

	for _, name := range []string{"test", db.Name + ".test"} {
		code, body := callHandler(t, jdb.ModelDescribe, et.Json{"kind": "schema", "name": name})
		if code != http.StatusOK {
			t.Errorf("ModelDescribe schema %s: %d %s", name, code, body)
		}
	}
	if jdb.GetSchema(db.Name+".test") == nil {
		t.Errorf("GetSchema db.schema nil")
	}

	ql := jdb.From("no.existe").Select("a").Where("b").Eq(1).And("c").Like("x").OrderBy("d").GroupBy("e").Detail("f")
	if _, err := ql.All(); err == nil {
		t.Errorf("From desconocido sin error en All")
	}
	if _, err := ql.One(); err == nil {
		t.Errorf("From desconocido sin error en One")
	}
	if _, err := ql.List(1, 10); err == nil {
		t.Errorf("From desconocido sin error en List")
	}
	if _, err := ql.Query(et.Json{"where": et.Json{"a": et.Json{"eq": 1}}}); err == nil {
		t.Errorf("From desconocido sin error en Query")
	}
	if _, err := jdb.RunQuery(nil, et.Json{}); err == nil {
		t.Errorf("RunQuery sin modelo sin error")
	}

	item, err := jdb.From(accounts).Detail("no_existe").Where(jdb.KEY).Eq("a1").One()
	if err != nil || item.Result.Str("name") != "Ana" {
		t.Errorf("Detail desconocido: %v %v", item.Result, err)
	}
}

/**
* newAccountsMany: accounts (newAccounts) con n filas en total: a1 (Ana) y a2..an con nombre nNN.
* @param t *testing.T, db *jdb.DB, n int
* @return *jdb.Model
**/
func newAccountsMany(t *testing.T, db *jdb.DB, n int) *jdb.Model {
	accounts := newAccounts(t, db)
	for i := 2; i <= n; i++ {
		data := et.Json{jdb.KEY: fmt.Sprintf("a%d", i), "name": fmt.Sprintf("n%02d", i), "secret": fmt.Sprintf("s%d", i)}
		if _, err := accounts.Insert(data).Exec(); err != nil {
			t.Fatal(err)
		}
	}
	return accounts
}

/**
* resultNames: nombres de las filas de una respuesta {ok, count, result} de Ql.Query.
* @param result et.Json
* @return []string
**/
func resultNames(result et.Json) []string {
	names := []string{}
	for _, row := range result.ArrayJson("result") {
		names = append(names, row.Str("name"))
	}
	return names
}

// limit-mayor-1: Ql.Query con limit > 1 devuelve las primeras limit filas (lista), respeta page y tiene tope;
// limit 1 sigue siendo un objeto y limit 0 todas las filas.
func TestQueryLimitRows(t *testing.T) {
	db := connect(t)
	accounts := newAccountsMany(t, db, 7)
	order := et.Json{"asc": []string{"name"}}

	cases := []struct {
		query et.Json
		names string
	}{
		{et.Json{"limit": 2, "order_by": order}, "Ana,n02"},
		{et.Json{"limit": 5, "order_by": order}, "Ana,n02,n03,n04,n05"},
		{et.Json{"limit": 2, "page": 2, "order_by": order}, "n03,n04"},
		{et.Json{"limit": 5, "page": 2, "order_by": order}, "n06,n07"},
		{et.Json{"limit": 5, "page": 3, "order_by": order}, ""},
		{et.Json{"order_by": order}, "Ana,n02,n03,n04,n05,n06,n07"},
		{et.Json{"limit": 0, "order_by": order}, "Ana,n02,n03,n04,n05,n06,n07"},
	}
	for _, c := range cases {
		result, err := accounts.Query(c.query)
		if err != nil {
			t.Fatalf("%v: %v", c.query, err)
		}
		got := strings.Join(resultNames(result), ",")
		if got != c.names || result.Int("count") != len(result.ArrayJson("result")) {
			t.Errorf("%v: se esperaba %q, llego %q (%v)", c.query, c.names, got, result)
		}
	}

	// limit 1: un solo objeto, no una lista
	result, err := accounts.Query(et.Json{"limit": 1, "order_by": et.Json{"desc": []string{"name"}}})
	if err != nil || !result.Bool("ok") || result.Json("result").Str("name") != "n07" {
		t.Errorf("limit 1: %v %v", result, err)
	}

	// Tope QUERY_MAX_LIMIT: el sql (debug del modelo) lleva LIMIT 1000
	accounts.Debug()
	result, err = accounts.Query(et.Json{"limit": 5000})
	if err != nil || result.Int("count") != 7 {
		t.Fatalf("limit 5000: %v %v", result, err)
	}
	if sql := result.Str("sql"); !strings.Contains(sql, fmt.Sprintf("LIMIT %d", jdb.QUERY_MAX_LIMIT)) {
		t.Errorf("limit 5000 sin tope: %s", sql)
	}
}

// ocultas-orden: RunQuery rechaza una oculta en order_by; Ql.Query la ignora en order_by y group_by.
func TestHiddenInOrderAndGroup(t *testing.T) {
	db := connect(t)
	accounts := newAccountsTwo(t, db)

	for _, column := range []string{"secret", "jdbid", "idx", "no_existe"} {
		for _, direction := range []string{"asc", "desc"} {
			_, err := jdb.RunQuery(accounts, et.Json{"order_by": et.Json{direction: []string{"name", column}}})
			if err == nil || !strings.Contains(err.Error(), column) {
				t.Errorf("RunQuery order_by %s %s: %v", direction, column, err)
			}
		}
	}
	list, err := jdb.RunQuery(accounts, et.Json{"order_by": et.Json{"desc": []string{"name"}}})
	if err != nil || len(list.Result) != 2 || list.Result[0].Str("name") != "Beto" {
		t.Errorf("RunQuery order_by visible: %v %v", list.Result, err)
	}

	accounts.Debug()
	result, err := accounts.Query(et.Json{"order_by": et.Json{"asc": []string{"secret"}, "desc": []string{"name"}}})
	if err != nil {
		t.Fatal(err)
	}
	if names := strings.Join(resultNames(result), ","); names != "Beto,Ana" {
		t.Errorf("Query order_by: %s", names)
	}
	if sql := result.Str("sql"); strings.Contains(sql, "secret") {
		t.Errorf("Query order_by con oculta en el sql: %s", sql)
	}

	result, err = accounts.Query(et.Json{"select": []string{"name"}, "group_by": []string{"name", "secret", "jdbid"}})
	if err != nil {
		t.Fatal(err)
	}
	if sql := result.Str("sql"); strings.Contains(sql, "secret") || strings.Contains(sql, "jdbid") || !strings.Contains(sql, "GROUP BY") {
		t.Errorf("Query group_by con oculta: %s", sql)
	}

	// Fluido: sin cambios
	items, err := jdb.From(accounts).OrderByDesc("secret").All()
	if err != nil || len(items.Result) != 2 || items.Result[0].Str("name") != "Ana" {
		t.Errorf("OrderBy fluido con oculta: %v %v", items.Result, err)
	}
}

/**
* commandRows: filas de la respuesta de ModelCommand.
* @param t *testing.T, body string
* @return []map[string]interface{}
**/
func commandRows(t *testing.T, body string) []map[string]interface{} {
	t.Helper()
	var response struct {
		Result []map[string]interface{} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return response.Result
}

// model-command-ocultas: ModelCommand rechaza ocultas en el where (sin escribir nada) y no las devuelve.
func TestModelCommandHidden(t *testing.T) {
	db := connect(t)
	accounts := newAccountsTwo(t, db)
	name := db.Name + ".test.accounts"

	schema := jdb.NewSchema(db, "test")
	vault := jdb.NewModel(schema, "vault", 1)
	vault.DefineModel()
	vault.DefineColumn("name", jdb.TypeDataText)
	vault.DefineAtribute("pin", jdb.TypeDataText)
	vault.DefineHidden("pin")
	if err := vault.Init(); err != nil {
		t.Fatal(err)
	}
	vaultName := db.Name + ".test.vault"

	cases := []et.Json{
		{name: et.Json{"delete": true, "where": et.Json{"secret": et.Json{"eq": "s3cr3t"}}}},
		{name: et.Json{"delete": true, "where": et.Json{"name": et.Json{"eq": "Ana"}, "and": []et.Json{{"secret": et.Json{"like": "s%"}}}}}},
		{name: et.Json{"update": et.Json{"name": "X"}, "where": et.Json{"jdbid": et.Json{"notNull": true}}}},
		{name: et.Json{"update": et.Json{"name": "X"}, "where": et.Json{"or": []et.Json{{"idx": et.Json{"notNull": true}}}}}},
		{name: et.Json{"upsert": et.Json{jdb.KEY: "a1", "name": "X"}, "where": et.Json{"secret": et.Json{"eq": "s3cr3t"}}}},
		// insert y update en el mismo modelo: el where invalido corta antes del insert
		{name: et.Json{"insert": et.Json{jdb.KEY: "a9", "name": "Nuevo"}, "update": et.Json{"name": "X"}, "where": et.Json{"secret": et.Json{"eq": "s3cr3t"}}}},
		// dos modelos: el where invalido de uno corta tambien el del otro
		{vaultName: et.Json{"insert": et.Json{jdb.KEY: "v9", "name": "Caja"}}, name: et.Json{"delete": true, "where": et.Json{"secret": et.Json{"eq": "x"}}}},
		{vaultName: et.Json{"delete": true, "where": et.Json{"pin": et.Json{"eq": "1234"}}}},
	}
	for _, command := range cases {
		code, body := callHandler(t, jdb.ModelCommand, command)
		if code != http.StatusBadRequest || !strings.Contains(body, "oculto") {
			t.Errorf("oculta en el where %v: %d %s", command, code, body)
		}
	}

	all, err := accounts.Where(jdb.KEY).In("a1", "a2", "a9").All()
	if err != nil || all.Count != 2 {
		t.Fatalf("la tabla cambio con una oculta en el where: %v %v", all.Result, err)
	}
	for _, row := range all.Result {
		if row.Str("name") == "X" {
			t.Errorf("update con oculta en el where se aplico: %v", row)
		}
	}
	if exists, err := vault.Where(jdb.KEY).Eq("v9").ItExists(); err != nil || exists {
		t.Errorf("insert de otro modelo se ejecuto con un where invalido: %v %v", exists, err)
	}

	hiddenKeys := []string{"secret", "idx", "jdbid", "pin"}
	checkRows := func(label, body string, want int) {
		t.Helper()
		rows := commandRows(t, body)
		if len(rows) != want {
			t.Errorf("%s: se esperaban %d filas: %s", label, want, body)
		}
		for _, row := range rows {
			for _, key := range hiddenKeys {
				if _, ok := row[key]; ok {
					t.Errorf("%s devolvio la oculta %s: %v", label, key, row)
				}
			}
			if source, ok := row[jdb.SOURCE].(map[string]interface{}); ok {
				for _, key := range hiddenKeys {
					if _, ok := source[key]; ok {
						t.Errorf("%s devolvio la oculta %s en el source: %v", label, key, row)
					}
				}
			}
		}
	}

	code, body := callHandler(t, jdb.ModelCommand, et.Json{name: et.Json{"insert": et.Json{jdb.KEY: "a3", "name": "Cata", "secret": "zz9"}}})
	if code != http.StatusOK {
		t.Fatalf("insert: %d %s", code, body)
	}
	checkRows("insert", body, 1)
	if strings.Contains(body, "zz9") {
		t.Errorf("insert devolvio el valor oculto: %s", body)
	}

	code, body = callHandler(t, jdb.ModelCommand, et.Json{name: et.Json{"update": et.Json{"name": "Cata2"}, "where": et.Json{jdb.KEY: et.Json{"eq": "a3"}}}})
	if code != http.StatusOK {
		t.Fatalf("update: %d %s", code, body)
	}
	checkRows("update", body, 1)
	if strings.Contains(body, "zz9") {
		t.Errorf("update devolvio el valor oculto: %s", body)
	}

	code, body = callHandler(t, jdb.ModelCommand, et.Json{vaultName: et.Json{"bulk": []et.Json{{jdb.KEY: "v1", "name": "Caja", "pin": "4321"}}}})
	if code != http.StatusOK {
		t.Fatalf("bulk vault: %d %s", code, body)
	}
	checkRows("bulk vault", body, 1)
	if strings.Contains(body, "4321") {
		t.Errorf("bulk devolvio el atributo oculto: %s", body)
	}

	// El valor oculto se guardo; el fluido lo devuelve como antes
	item, err := jdb.From(accounts).Data("secret", "name").Where(jdb.KEY).Eq("a3").One()
	if err != nil || item.Result.Str("secret") != "zz9" || item.Result.Str("name") != "Cata2" {
		t.Errorf("fluido tras ModelCommand: %v %v", item.Result, err)
	}
	result, err := accounts.Insert(et.Json{jdb.KEY: "a4", "name": "Dani", "secret": "q1"}).Exec()
	if err != nil || len(result.Result) != 1 || result.Result[0].Str("secret") != "q1" {
		t.Errorf("Insert fluido sin la oculta: %v %v", result.Result, err)
	}
}
