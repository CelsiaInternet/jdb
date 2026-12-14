## Catálogo de patrones de jdb

Aplica a proyectos cuyo `go.mod` requiere `github.com/celsiainternet/jdb`: en ellos, jdb es el ORM estándar para modelos nuevos (ver `MARCO.md` de Elvis). Firmas verificadas contra jdb v1.0.115 (revisado el 2026-11-17). Para otra versión, comprueba el símbolo:

```bash
grep -rn "func (s \*Ql) <Nombre>" "$(go env GOMODCACHE)/github.com/celsiainternet/jdb@$(go list -m -f '{{.Version}}' github.com/celsiainternet/jdb)/jdb"
```

No confundas este paquete (`github.com/celsiainternet/jdb/jdb`) con `github.com/celsiainternet/elvis/jdb`, que es otro paquete con otra API.

### 1. Conexión

- `jdb.Load()`: driver de `DB_DRIVER` (default `postgres`) y parámetros de las variables de entorno.
- Importa el driver en blanco: `_ "github.com/celsiainternet/jdb/drivers/postgres"` (o `sqlite`, `oracle`). No hay driver MySQL.
- `jdb.Load()` crea las tablas del core (series, modelos) por defecto; `USE_CORE=false` lo evita. Con `jdb.ConnectTo` se activan con `ConnectParams{UseCore: true, …}`.

### 2. Modelos

```go
var Blacklist *jdb.Model

/**
* DefineBlacklist: define la tabla de direcciones bloqueadas.
* @param db *jdb.DB
* @return error
**/
func DefineBlacklist(db *jdb.DB) error {
	if Blacklist != nil {
		return nil
	}

	schema := jdb.NewSchema(db, "octopus")
	Blacklist = jdb.NewModel(schema, "blacklist_address", 1)
	Blacklist.DefineModel()
	Blacklist.DefineColumn("address", jdb.TypeDataText)
	Blacklist.DefineColumn("date_unlocked", jdb.TypeDataDateTime)
	Blacklist.DefineIndex(true, "address")

	return Blacklist.Init()
}
```

- `DefineModel()` agrega los campos estándar: fechas de creación y actualización, estado, llave primaria, fuente JSON, llave de sistema e índice. `DefineProjectModel()` agrega además el proyecto. Úsalos en lugar de declarar esos campos a mano.
- Otros: `DefineAtribute` (clave dentro de la fuente JSON), `DefineRequired`, `DefineUnique`, `DefineForeignKey`, `DefineRelation`, `DefineRollup`, `DefineObject`, `DefineDetail`, `DefineSearch`, `DefineHidden`, `DefineIntegrity` (rechaza claves no declaradas).
- `DefineHidden` oculta **columnas** en las consultas sin select explícito; un atributo oculto sigue saliendo dentro de `_data`. El API fluido (`Select`/`Data`/`Where`) las devuelve y filtra si se piden por nombre; las consultas JSON (`RunQuery`, `Query`) las ignoran en selects y dan error en wheres; en `order_by`, `RunQuery` da error y `Query` las ignora (también en `group_by`).
- `DefineCalc` / `DefineCalcTx` **no se ejecutan**: ninguna consulta llama a la función. Calcula el valor en tu código después de leer, o usa un rollup.
- `Init()` crea tabla, índices y llaves solo si la tabla no existe: en una tabla existente no agrega columnas ni índices nuevos.
- Hooks del modelo y del comando: `BeforeInsert…` / `AfterInsert…` y equivalentes de update y delete. Corren por fila: los del modelo, luego los del comando, la escritura y los `After*`. Un error en un hook detiene el comando.

### 3. Consultas y comandos

```go
items, err := Blacklist.Where("address").Eq(address).And("date_unlocked").IsNull().All()
list, err  := Blacklist.Where(jdb.STATUS_ID).Eq(utility.ACTIVE).List(page, rows)
item, err  := Blacklist.Where(jdb.KEY).Eq(id).One()
items, err := Blacklist.Insert(data).Exec()
items, err := Blacklist.Update(data).Where(jdb.KEY).Eq(id).Exec()
items, err := Blacklist.Delete(jdb.KEY).Eq(id).Exec()
```

- `Where(campo)` abre una condición y el siguiente operador (`Eq`, `Neg`, `In`, `NotIn`, `Like`, `More`, `Less`, `MoreEq`, `LessEq`, `Between`, `IsNull`, `NotNull`) la completa.
- Terminales de lectura: `All()`, `One()`, `Rows(n)` (primeras n, respeta `Page(p)`), `List(page, rows)` (con total, `et.List`). Usa `List` para todo lo que devuelva listas a un cliente.
- **`First(n)` devuelve el elemento en la posición n**, no las primeras n filas (fuera de rango, un `et.Item` vacío). No existen `Limit(n)` ni `Offset(n)`.
- Transacciones: `tx, err := db.Begin()`, las variantes `ExecTx(tx)`, `AllTx(tx)`, `OneTx(tx)`, `ItExistsTx(tx)` y al final `return tx.End(err)` (revierte con error, confirma sin él). El `*jdb.Tx` también llega a los hooks: dentro de un hook, usa siempre el `tx` recibido para que la escritura quede en la misma transacción.
- Sin filas, `One()` y los comandos devuelven `Ok == false` **sin error**. `jdb.ErrNotFound`, `jdb.ErrNotInserted` y los demás `ErrNot*` no los devuelve jdb: devuélvelos tú desde un hook y compáralos después.
- Listados desde JSON: `jdb.RunQuery(model, query)` con `wheres`, `search` (texto), `selects`, `order_by`, `page` y `rows` (por defecto y máximo `QUERY_MAX_LIMIT`, 100; ajustable con `jdb.SetQueryLimit(n)`; `limit` ya no es alias). Ver `jsql.md` del repo jdb.
- Un nombre de campo que no resuelve se convierte en **literal de texto** (`'age'`), no en columna: escribe los nombres exactos. Rutas JSON: `_data.a.b` o `_data->'a'->>'b'`.
- `Ql` y `Command` son builders mutables: crea uno nuevo por consulta y no lo reutilices después de ejecutarlo.
- Los valores de WHERE se incrustan en el SQL como literales escapados (no son argumentos enlazados): nunca pases datos del usuario a `CALC(…)`, al valor string de una agregación (es SQL crudo) ni como nombre de campo, schema, modelo o atributo.
- Un insert acepta del cliente los campos de sistema (`created_at`, `idx`, `jdbid`, `_status`…; jdb solo los rellena si vienen vacíos): si el dato viene de una petición, quítalos antes de `Insert`/`Bulk`/`Upsert`.
- Los handlers HTTP genéricos (`ModelQuery`, `ModelCommand`, `ModelDescribe`, `ModelDefine`, `JSQL`) están deprecados: exponen cualquier modelo sin lista blanca. No los montes; escribe handlers por modelo. `ModelCommand` con varios modelos no es atómico; rechaza campos ocultos en su `where` y no los devuelve.
- Alias (`campo:alias` en `selects`, alias de `SUM(…, "alias")`): solo identificadores simples (`jdb.ValidAlias`). Un `campo:alias` inválido no se resuelve (el select se descarta) y una agregación con alias inválido usa su nombre. En Postgres el alias sale en minúsculas.

### 4. Defectos conocidos que debes esquivar

Verificados en jdb v1.0.115 (2026-11-17); panics, `ModelCommand`, `limit` de `Ql.Query` y ocultas en JSON (también en `order_by`/`group_by`) revisados el 2026-12-02 (F-109). Antes de depender de uno, o de corregirlo, revisa la sección "Known defects" del `CLAUDE.md` del repo jdb: cambia con frecuencia.

| Defecto | Cómo esquivarlo |
|---|---|
| `Ql.Join("nombre", …)` con un string se ignora | Pasa el `*Model`, no el nombre. |
| El lado derecho de un `Join` y `Having` son literales, no campos | No dependas de ellos para comparar columnas. |
| `DefineCalc` no se ejecuta | Completa el valor en el código después de la consulta. |
| `RunQuery` ignora en silencio un campo desconocido en `wheres` o `selects`; `notIn` devuelve 0 filas y `between` todas; `search` como objeto devuelve 0 filas | Valida los nombres antes de llamar; usa `search` como texto; para rangos, dos condiciones (`moreEq` y `lessEq`). |
| `Bulk` devuelve solo la última fila | Si necesitas todas, inserta una por una dentro de una transacción. |
| `DB_RECORD_LIMIT` no limita nada | Pagina siempre con `List` o `Rows`. |
| `From(<nombre desconocido>)` no falla al crearse: la consulta da `Database is required` al ejecutarse | Valida el nombre o pasa el `*Model`. |
| En la consulta JSON (`Ql.Query`), `limit: 0` no tiene tope y `page` con `limit: 0` no trae filas; `count` de la respuesta son las filas devueltas, no el total | Usa `limit > 1` (primeras n filas, respeta `page`, máximo `QUERY_MAX_LIMIT`) o `RunQuery` si necesitas el total. |
| Postgres no enlaza los valores (`$n`) | No pases entrada de un cliente a `CALC`, a una agregación ni como nombre de campo. Los nombres de schema, tabla, columna y atributo ya van escapados (un nombre fuera de `^[A-Za-z_][A-Za-z0-9_]*$` solo genera un aviso), pero valida igual los que vengan de un cliente. |
| Postgres: `Where` sobre un atributo usa `COALESCE(...)` y no aprovecha su índice; `DefineIndex` sobre un atributo no crea índice | Para buscar por atributo con índice, usa `DefineSearch` o una columna real. |
| `like`/`search` no escapan `%` ni `_` | Si el valor viene de un cliente y debe ser literal, escápalos tú. |

### 5. Paquetes de funcionalidad

`instances`, `authorization`, `config` e `inbox` siguen la misma forma: un singleton por paquete cargado con `Load(db, schema, …)` idempotente, un modelo por tabla y helpers en `handler.go`. Si creas un paquete parecido, sigue esa forma.

### 6. Variables de entorno

| Variable | Default |
|---|---|
| `DB_DRIVER` | `postgres` (`postgres`, `sqlite` u `oracle`) |
| `DB_NAME`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD` | `jdb`, `localhost`, `5432`, `admin`, `admin` |
| `DB_SSLMODE` (Postgres) | `disable`; `require` o `verify-full` si la base tiene TLS |
| `APP_NAME` | `jdb` |
| `DEBUG` | `false` (imprime el SQL generado) |
| `SQLITE_PATH` | `<DB_NAME>.db` (`:memory:` en memoria) |
| `ORA_DB_HOST`, `ORA_DB_PORT`, `ORA_DB_USER`, `ORA_DB_PASSWORD`, `ORA_DB_SERVICE_NAME_ORACLE` | Oracle |
