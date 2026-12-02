package postgres

import (
	"strings"
	"testing"
)

func TestUsersSqlIsQuoted(t *testing.T) {
	user := `o'brien"; DROP ROLE admin; --`
	password := `p'a"ss\x`
	quotedUser := `"o'brien""; DROP ROLE admin; --"`

	create := createUserSql(user, password, `my"db`)
	if create[0] != `CREATE ROLE `+quotedUser+` WITH LOGIN PASSWORD  E'p''a"ss\\x';` {
		t.Errorf("create role: %s", create[0])
	}
	if create[1] != `GRANT ALL PRIVILEGES ON DATABASE "my""db" TO `+quotedUser+`;` {
		t.Errorf("grant all: %s", create[1])
	}

	if got := changePasswordSql(user, password); got != `ALTER ROLE `+quotedUser+` WITH PASSWORD  E'p''a"ss\\x';` {
		t.Errorf("change password: %s", got)
	}

	if got := deleteUserSql(user); got != `DROP ROLE IF EXISTS `+quotedUser+`;` {
		t.Errorf("drop role: %s", got)
	}

	for _, query := range grantPrivilegesSql(user, `my"db`) {
		if !strings.Contains(query, quotedUser) {
			t.Errorf("grant: %s", query)
		}
	}
	if got := grantPrivilegesSql(user, `my"db`)[0]; got != `GRANT CONNECT ON DATABASE "my""db" TO `+quotedUser+`;` {
		t.Errorf("grant connect: %s", got)
	}

	if got := createDatabaseSql(`My"Db`); got != `CREATE DATABASE "My""Db";` {
		t.Errorf("create database: %s", got)
	}
	if got := dropDatabaseSql(`My"Db`); got != `DROP DATABASE "My""Db";` {
		t.Errorf("drop database: %s", got)
	}
}
