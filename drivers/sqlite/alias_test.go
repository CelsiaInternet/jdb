package sqlite

import (
	"strings"
	"testing"

	"github.com/celsiainternet/elvis/et"
	jdb "github.com/celsiainternet/jdb/jdb"
)

func TestRunQueryMaliciousAliasDoesNotLeakHidden(t *testing.T) {
	db := connect(t)
	accounts := newAccounts(t, db)

	// Alias que cierran comillas, encadenan una sentencia o abren una subconsulta sobre la columna oculta
	aliases := []string{
		`x', secret, 'y`,
		`x; DROP TABLE test_accounts; --`,
		`x, (SELECT secret FROM test_accounts LIMIT 1) AS y`,
		`x" , secret AS "y`,
	}
	for _, alias := range aliases {
		for _, selects := range [][]interface{}{{"name:" + alias}, {jdb.KEY, "name:" + alias}} {
			list, err := jdb.RunQuery(accounts, et.Json{"selects": selects})
			if err != nil {
				t.Fatalf("%q: %v", alias, err)
			}
			if len(list.Result) != 1 {
				t.Fatalf("%q: %v", alias, list.Result)
			}
			row := list.Result[0]
			if strings.Contains(row.ToString(), "s3cr3t") {
				t.Errorf("%q filtra la oculta: %v", alias, row)
			}
			if _, ok := row[alias]; ok {
				t.Errorf("%q aparece como columna: %v", alias, row)
			}
		}
	}

	// Un alias valido sigue funcionando
	list, err := jdb.RunQuery(accounts, et.Json{"selects": []interface{}{"name:full_name"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Result) != 1 || list.Result[0].Str("full_name") != "Ana" {
		t.Errorf("alias valido: %v", list.Result)
	}

	// La tabla sigue ahi
	if _, err := accounts.Where(jdb.KEY).Eq("a1").One(); err != nil {
		t.Fatal(err)
	}
}
