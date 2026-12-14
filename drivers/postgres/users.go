package postgres

import (
	"fmt"

	jdb "github.com/celsiainternet/jdb/jdb"
	"github.com/lib/pq"
)

/**
* grantPrivilegesSql: Sentencias de GrantPrivileges con la base y el usuario como identificadores entre comillas.
* @param username, database string
* @return []string
**/
func grantPrivilegesSql(username, database string) []string {
	user := pq.QuoteIdentifier(username)
	db := pq.QuoteIdentifier(database)
	return []string{
		fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s;", db, user),
		fmt.Sprintf("GRANT USAGE ON SCHEMA public TO %s;", user),
		fmt.Sprintf("GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %s;", user),
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE ALL ON TABLES FROM %s;", user),
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %s;", user),
	}
}

/**
* GrantPrivileges: Da al usuario CONNECT sobre la base y SELECT/INSERT/UPDATE/DELETE sobre las tablas del schema public
* (tambien las futuras); se detiene en la primera sentencia que falle.
* @param username, database string
* @return error
**/
func (s *Params) GrantPrivileges(username, database string) error {
	for _, query := range grantPrivilegesSql(username, database) {
		_, err := jdb.Query(s.jdb, query)
		if err != nil {
			return err
		}
	}

	return nil
}

/**
* createUserSql: Sentencias de CreateUser: el usuario y la base como identificadores, la contraseña como literal.
* @param username, password, database string
* @return []string
**/
func createUserSql(username, password, database string) []string {
	user := pq.QuoteIdentifier(username)
	return []string{
		fmt.Sprintf("CREATE ROLE %s WITH LOGIN PASSWORD %s;", user, pq.QuoteLiteral(password)),
		fmt.Sprintf(`GRANT ALL PRIVILEGES ON DATABASE %s TO %s;`, pq.QuoteIdentifier(database), user),
	}
}

/**
* CreateUser: Crea el rol con LOGIN y la contraseña y le da todos los privilegios sobre la base de la conexion;
* error si la contraseña y la confirmacion no coinciden.
* @param username, password, confirmation string
* @return error
**/
func (s *Params) CreateUser(username, password, confirmation string) error {
	if password != confirmation {
		return fmt.Errorf("password do not match!")
	}

	for _, query := range createUserSql(username, password, s.connection.Database) {
		_, err := jdb.Query(s.jdb, query)
		if err != nil {
			return err
		}
	}

	return nil
}

/**
* changePasswordSql: Sentencia de ChangePassword: el usuario como identificador, la contraseña como literal.
* @param username, password string
* @return string
**/
func changePasswordSql(username, password string) string {
	return fmt.Sprintf("ALTER ROLE %s WITH PASSWORD %s;", pq.QuoteIdentifier(username), pq.QuoteLiteral(password))
}

/**
* ChangePassword: Cambia la contraseña del rol con ALTER ROLE; error si la contraseña y la confirmacion no coinciden.
* @param username, password, confirmation string
* @return error
**/
func (s *Params) ChangePassword(username, password, confirmation string) error {
	if password != confirmation {
		return fmt.Errorf("password do not match!")
	}

	query := changePasswordSql(username, password)
	_, err := jdb.Query(s.jdb, query)
	if err != nil {
		return err
	}

	return nil
}

/**
* deleteUserSql: Sentencia de DeleteUser con el usuario como identificador.
* @param username string
* @return string
**/
func deleteUserSql(username string) string {
	return fmt.Sprintf("DROP ROLE IF EXISTS %s;", pq.QuoteIdentifier(username))
}

/**
* DeleteUser: Borra el rol con DROP ROLE IF EXISTS.
* @param username string
* @return error
**/
func (s *Params) DeleteUser(username string) error {
	query := deleteUserSql(username)
	_, err := jdb.Query(s.jdb, query)
	if err != nil {
		return err
	}

	return nil
}
