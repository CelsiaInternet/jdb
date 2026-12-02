package postgres

import (
	"net/url"
	"testing"
)

// S6 (F-109): el DSN se arma con net/url, igual al formato anterior para valores simples, con sslmode configurable.
func TestChainDSN(t *testing.T) {
	conn := &Connection{Database: "mydb", Host: "localhost", Port: 5432, Username: "admin", Password: "admin", App: "jdb"}
	chain, err := conn.Chain()
	if err != nil {
		t.Fatal(err)
	}
	want := "postgres://admin:admin@localhost:5432/mydb?sslmode=disable&application_name=jdb"
	if chain != want {
		t.Errorf("valores simples:\n got %s\nwant %s", chain, want)
	}

	def, err := conn.defaultChain()
	if err != nil {
		t.Fatal(err)
	}
	if def != "postgres://admin:admin@localhost:5432/postgres?sslmode=disable&application_name=jdb" {
		t.Errorf("defaultChain: %s", def)
	}

	conn.SSLMode = "verify-full"
	conn.Password = "p@ss:w/rd?#%&"
	conn.Username = "us er"
	conn.App = "my app&x=1"
	chain, err = conn.Chain()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(chain)
	if err != nil {
		t.Fatalf("DSN no parsea: %s: %v", chain, err)
	}
	password, _ := parsed.User.Password()
	if parsed.User.Username() != "us er" || password != "p@ss:w/rd?#%&" {
		t.Errorf("usuario/clave: %q %q (%s)", parsed.User.Username(), password, chain)
	}
	query := parsed.Query()
	if query.Get("sslmode") != "verify-full" || query.Get("application_name") != "my app&x=1" || len(query) != 2 {
		t.Errorf("query: %v (%s)", query, chain)
	}
	if parsed.Host != "localhost:5432" || parsed.Path != "/mydb" {
		t.Errorf("host/path: %s %s", parsed.Host, parsed.Path)
	}

	conn.SSLMode = "bogus"
	if _, err := conn.Chain(); err == nil {
		t.Errorf("sslmode invalido sin error")
	}
	if _, err := conn.defaultChain(); err == nil {
		t.Errorf("sslmode invalido sin error en defaultChain")
	}

	for _, mode := range []string{"", "disable", "allow", "prefer", "require", "verify-ca", "verify-full"} {
		conn.SSLMode = mode
		if err := conn.Validate(); err != nil {
			t.Errorf("sslmode %q: %v", mode, err)
		}
	}

	// Load (connected.go) no se prueba: sus validaciones con utility.ValidStr estan invertidas y rechazan cualquier
	// valor no vacio (defecto previo, fuera de F-109). ToJson lleva el modo.
	if (&Connection{SSLMode: "require"}).ToJson().Str("ssl_mode") != "require" {
		t.Errorf("ToJson sin ssl_mode")
	}
}
