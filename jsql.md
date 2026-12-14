# JSQL: consultas y comandos en JSON con jdb

jdb interpreta definiciones en JSON y las convierte en SQL. Esta guía muestra cada formato con un ejemplo completo, el SQL que genera y lo que devuelve.

Todos los ejemplos se ejecutaron el 2026-11-04 contra SQLite en memoria, y el SQL de Postgres se generó con el driver `postgres` sin base de datos. Las limitaciones de cada formato están marcadas con ⚠️ y resumidas al final.

## Los tres formatos

| Formato | Entrada en Go | Para qué |
| --- | --- | --- |
| **Query paginado** (recomendado) | `jdb.RunQuery(model, query, rollups...)` | Listados con filtros, orden y paginación. Devuelve `et.List` con el total. Es el que usa vcore (`octopus/api/internal/models/vcore/query.go`). |
| **Query libre** | `model.Query(query)`, `ql.Query(query)`, `db.JQuery(query)` y el handler HTTP `jdb.ModelQuery` | Consultas con `select`, `group_by` y un `where` en forma de objeto. Tiene varias limitaciones (ver abajo). |
| **Comandos** | handler HTTP `jdb.ModelCommand` (deprecado) | Insertar, actualizar o borrar desde JSON. Las llaves del `where` deben ser campos del modelo; una desconocida da error. Sin lista blanca de modelos y no atómico con varios modelos. |

Además, `jdb.ModelDefine` y `jdb.ModelDescribe` describen modelos en JSON. El handler `jdb.JSQL` solo devuelve el mismo body que recibe.

## Modelo de ejemplo

Todos los ejemplos usan este modelo:

```go
schema := jdb.NewSchema(db, "crm")

customers := jdb.NewModel(schema, "customers", 1)
customers.DefineModel()                            // _id, _data, created_at, updated_at, _status, idx, jdbid
customers.DefineColumn("name", jdb.TypeDataText)
customers.DefineColumn("kind", jdb.TypeDataText)
customers.DefineColumn("age", jdb.TypeDataInt)
customers.DefineColumn("email", jdb.TypeDataText)
customers.DefineAtribute("city", jdb.TypeDataText) // atributo: vive dentro de _data
if err := customers.Init(); err != nil {
	return err
}
```

Datos:

| `_id` | `name` | `kind` | `age` | `city` | `email` |
| --- | --- | --- | --- | --- | --- |
| c1 | Ana | lead | 30 | Cali | ana@x.co |
| c2 | Beto | client | 17 | Palmira | |
| c3 | Carla | lead | 45 | Cali | |
| c4 | Dario | client | 52 | Buga | d@x.co |
| c5 | Elena | prospect | 22 | Cali | |

## Condiciones

Una condición tiene siempre la forma `{ "campo": { "operador": valor } }`.

```json
{ "kind": { "eq": "lead" } }
{ "age":  { "moreEq": 18 } }
{ "kind": { "in": ["lead", "prospect"] } }
{ "city": { "eq": "Cali" } }
```

### Operadores

| Operador | SQL | Valor | `RunQuery` | `Query` |
| --- | --- | --- | --- | --- |
| `eq` | `=` | valor | ✅ | ✅ |
| `neg` | `!=` | valor | ✅ | ✅ |
| `more` | `>` | valor | ✅ | ✅ |
| `less` | `<` | valor | ✅ | ✅ |
| `moreEq` | `>=` | valor | ✅ | ✅ |
| `lessEq` | `<=` | valor | ✅ | ✅ |
| `like` | `LIKE` (Postgres: `ILIKE`, sin distinguir mayúsculas) | patrón con `%` | ✅ | ✅ |
| `in` | `IN (...)` | lista | ✅ | ✅ |
| `notIn` | `NOT IN (...)` | lista | ⚠️ devuelve 0 filas | ✅ |
| `between` | `BETWEEN a AND b` | lista de 2 | ⚠️ se ignora y devuelve todo | ✅ |
| `isNull` | `IS NULL` | cualquiera (`true`) | ✅ | ✅ |
| `notNull` | `IS NOT NULL` | cualquiera (`true`) | ✅ | ✅ |
| `search` | contiene el valor: Postgres `ILIKE '%' \|\| v \|\| '%'`, SQLite `LIKE`, Oracle `UPPER` + `LIKE` | texto | ✅ | ✅ |

Los nombres distinguen mayúsculas: `moreEq`, no `moreeq`.

### Qué se puede usar como campo

- **Una columna:** `"kind"`.
- **Un atributo** declarado con `DefineAtribute`: `"city"`. jdb lo busca dentro de `_data` y genera `COALESCE(A._data#>>'{city}', '')` en Postgres.
- **Una ruta JSON** dentro de una columna objeto o de `_data`: `"_data.city"`, `"_data.sync.order_id"` o la forma Postgres `"_data->'sync'->>'order_id'"`. Solo se aceptan claves con `[A-Za-z0-9_-]`. Solo funciona en el **query libre** (`Query`): `RunQuery` ignora el campo porque no es una columna del modelo.

> ⚠️ **`isNull` y los textos vacíos.** Las columnas de texto se guardan con `''` por defecto, no con `NULL`. `{ "email": { "isNull": true } }` no encuentra a Beto. Para "sin email" usa `{ "email": { "eq": "" } }`.

> ⚠️ **Un operador por condición.** `{ "age": { "moreEq": 18, "lessEq": 40 } }` no genera un rango: los dos operadores escriben sobre la misma condición y queda uno al azar. Usa dos condiciones o `between` en el query libre.

---

## 1. Query paginado: `RunQuery` (recomendado)

### Ejemplo completo

```json
{
  "wheres": [
    { "kind": { "in": ["lead", "prospect"] } },
    { "and":  { "age": { "moreEq": 18 } } },
    { "and":  { "name": { "like": "%a%" } } },
    { "or":   { "city": { "eq": "Buga" } } }
  ],
  "selects": ["_id", "name", "age", "city"],
  "order_by": { "desc": ["age"], "asc": ["name"] },
  "page": 1,
  "rows": 20
}
```

```go
list, err := jdb.RunQuery(customers, query)
```

### Llaves

| Llave | Tipo | Comportamiento |
| --- | --- | --- |
| `wheres` | lista de condiciones | Se aplican **en orden**. El primer elemento abre el `WHERE` y los siguientes sin conector se unen con `AND`. |
| `{ "and": {...} }` / `{ "or": {...} }` | elemento de `wheres` | Une la condición con `AND` u `OR`. Va **un objeto** con una condición, no una lista. |
| `search` | texto (no objeto) | Búsqueda en los campos de `DefineSearch` del modelo: una condición `AND` por palabra (hasta 10; vacío no filtra). En Postgres sin tildes ni mayúsculas y con índice de trigramas. Si el modelo no declaró campos, no devuelve nada. Ver DOCUMENTACION.md › Búsqueda. |
| `selects` | lista de nombres | Columnas a devolver. Si se omite, devuelve el registro completo con los atributos de `_data`, sin las columnas ocultas (`DefineHidden`). Un nombre que no existe o una columna oculta se ignoran (F-109); una oculta en `wheres` da error. |
| `order_by` | `{ "asc": [...], "desc": [...] }` | Cada columna se valida: un nombre que no existe o un campo oculto (`DefineHidden`, `idx`, `jdbid`, ruta JSON dentro de una columna oculta) devuelve el error `Columna no válida en el query (x)` (ocultas: desde F-109, 2026-12-02). Aplica primero `asc` y luego `desc`. |
| `page` | entero | Página, desde 1. Por defecto 1. |
| `rows` | entero | Filas por página. Si falta, es menor que 1 o supera el tope, vale `QUERY_MAX_LIMIT`: **100** por defecto, se cambia para todo el proceso con `jdb.SetQueryLimit(n)`. `limit` **ya no** se acepta como alias (se ignora). |
| `join`, `left_join`, `right_join`, `full_join` | lista | ⚠️ Se leen pero hoy no generan el `JOIN` (ver limitaciones). |

### Precedencia

No hay paréntesis: aplica la precedencia de SQL, donde `AND` va antes que `OR`. El ejemplo anterior genera:

```sql
WHERE A.kind IN ('lead', 'prospect')
  AND A.age >= 18
  AND A.name ILIKE '%a%'
   OR COALESCE(A._data#>>'{city}', '') = 'Buga'
```

y se lee como `(kind IN (...) AND age >= 18 AND name LIKE '%a%') OR city = 'Buga'`.

### Respuesta (`et.List`)

Con `{ "order_by": { "asc": ["name"] }, "page": 2, "rows": 2 }`:

```json
{
  "rows": 2,
  "all": 5,
  "count": 2,
  "page": 2,
  "start": 3,
  "end": 4,
  "result": [
    { "_id": "c3", "name": "Carla", "kind": "lead",   "age": 45, "city": "Cali", "email": "",       "...": "..." },
    { "_id": "c4", "name": "Dario", "kind": "client", "age": 52, "city": "Buga", "email": "d@x.co", "...": "..." }
  ]
}
```

- `all` es el total que cumple los filtros, sin paginar.
- `count` es lo que trae esta página.
- `start` y `end` son las posiciones de la página, contando desde 1.

### Rollups por consulta

Los rollups definidos en datos se pasan como argumento extra y se resuelven en cada fila:

```go
rollup := jdb.NewRollup("team_name", teams, map[string]string{"team_id": jdb.KEY}, []string{"name"}, jdb.StrToShowRollup("attribs")) // teams es *jdb.Model; "objects" devuelve un objeto
list, err := jdb.RunQuery(roles, query, rollup)
```

> ⚠️ **`search` es texto.** `{ "search": { "value": "ana", "fields": ["name"] } }` (el formato de los `/query` de catalog, que catalog traduce a condiciones `concat` antes de llamar a jdb) llega a `RunQuery` convertido en el texto `map[...]` y la consulta devuelve 0 filas sin error (verificado 2026-11-17 en SQLite).

> ⚠️ **Un campo que no existe se ignora sin error.** `{ "wheres": [{ "nope": { "eq": "x" } }] }` devuelve **todos** los registros. Valida los nombres de campo antes de llamar a `RunQuery` si vienen del usuario.

### `linq.RunQuery` de elvis

`elvis/linq/jsql.go` replica este contrato para los modelos `linq` de elvis, sin `search`, `isNull`, `notNull`, `notIn`, `between` ni `join`, con paréntesis alrededor de las condiciones cuando hay un `or` y con error ante un campo desconocido u oculto en `selects`. La comparación completa está en DOCUMENTACION.md › Consultas en JSON (`RunQuery`).

---

## 2. Query libre: `Query`, `JQuery` y `ModelQuery`

### Ejemplo completo

```json
{
  "from": "crm.customers",
  "select": ["name", "age"],
  "where": {
    "kind": { "eq": "lead" },
    "and": [
      { "age":  { "moreEq": 18 } },
      { "city": { "like": "%Cal%" } }
    ]
  },
  "order_by": { "desc": ["age"] },
  "limit": 0,
  "debug": false
}
```

```go
result, err := customers.Query(query) // o jdb.From(customers).Query(query)
result, err := db.JQuery(query)       // usa "from" para buscar el modelo
// HTTP: r.Post("/query", jdb.ModelQuery)  (body = el JSON de arriba)
```

SQL generado en Postgres:

```sql
SELECT
jsonb_build_object(
'name', A.name,
'age', A.age) AS result
FROM crm.customers AS A
WHERE A.kind='lead'
AND A.age>=18
AND COALESCE(A._data#>>'{city}', '') ILIKE '%Cal%'
ORDER BY
A.age DESC;
```

Respuesta:

```json
{ "ok": true, "count": 2, "result": [ { "age": 45, "name": "Carla" }, { "age": 30, "name": "Ana" } ] }
```

### Llaves

| Llave | Tipo | Comportamiento |
| --- | --- | --- |
| `from` | `"schema.modelo"` o `"modelo"` | Solo lo leen `db.JQuery` y `ModelQuery`. `model.Query` usa su propio modelo. |
| `select` | lista de nombres | Columnas a devolver. Si se omite, devuelve el registro completo con los atributos de `_data`. Las columnas ocultas se ignoran. |
| `where` | **objeto** | Llaves sueltas `{ "campo": {...} }` y grupos `"and": [...]` / `"or": [...]` (listas de condiciones, sin importar mayúsculas). Las llaves se resuelven a columnas, atributos o rutas JSON. Una columna oculta da error (`Campo oculto no permitido en el where del query (x)`). |
| `group_by` | lista de nombres | `GROUP BY`. Úsalo con `select` de las mismas columnas. Un nombre desconocido o un campo oculto se ignora. |
| `order_by` | `{ "asc": [...], "desc": [...] }` | Como en `RunQuery`, pero sin error: un nombre desconocido o un campo oculto se ignora. |
| `limit` | entero | `0` (o negativo): todas las filas, sin tope, con respuesta `{ ok, count, result: [...] }`. `1`: una fila, con respuesta `{ ok, result: {...} }`. Mayor que 1: las primeras `limit` filas (como `Rows(n)`), respetando `page` y con tope `QUERY_MAX_LIMIT` (100 por defecto, `jdb.SetQueryLimit(n)`), con respuesta `{ ok, count, result: [...] }` (`count` son las filas devueltas, no el total). Si se omite vale **1000**, que el tope deja en las primeras `QUERY_MAX_LIMIT` filas (100 por defecto). |
| `debug` | bool | Imprime el JSON recibido y el SQL en el log. El `sql` va en la respuesta solo si el modelo o la base están en debug (`model.Debug()`, `DEBUG=true`), no por este flag. |
| `page` | entero | Página de `limit` filas cuando `limit > 1` (`{ "limit": 20, "page": 3 }` trae las filas 41 a 60). Con `limit` 0 o 1 no sirve (ver abajo). |
| `having`, `join` | — | ⚠️ No funcionan (ver abajo). |

### `group_by`

```json
{ "select": ["kind"], "group_by": ["kind"], "limit": 0 }
```

```sql
SELECT jsonb_build_object('kind', A.kind) AS result
FROM crm.customers AS A
GROUP BY A.kind;
```

Devuelve `[{ "kind": "client" }, { "kind": "lead" }, { "kind": "prospect" }]`. El JSON no admite agregaciones (`COUNT`, `SUM`, …): para eso usa la API fluida con `jdb.COUNT(...)`.

### Limitaciones del query libre

> **`limit` mayor que 1 (cambio del 2026-12-02, F-109).** Antes, con `"limit": N` (o sin `limit`, que vale 1000), jdb consultaba con `LIMIT N` y devolvía solo la fila en la posición `N`, que nunca existía: la respuesta llegaba vacía (y antes de F-109 el proceso caía con `index out of range` cuando había `N` filas). Ahora devuelve las primeras `N` filas (máximo `QUERY_MAX_LIMIT`, 100 por defecto) como lista y respeta `page`. Quien omitía `limit` recibía vacío y ahora recibe hasta `QUERY_MAX_LIMIT` filas. La respuesta no trae el total: para paginar con total usa `RunQuery`.

> ⚠️ **`page` sin `limit` devuelve vacío.** `{ "page": 2, "limit": 0 }` genera `LIMIT 0 OFFSET 0` y no trae filas. `limit: 0` tampoco tiene tope (pregunta abierta en F-109).

> ⚠️ **No mezcles `or` con otras llaves en el mismo `where`.** El `where` es un objeto y Go lo recorre en orden aleatorio. `{ "kind": {...}, "and": [...], "or": [...] }` generó en ejecuciones distintas `… AND … OR …` y `… AND … AND …`: el `OR` se pierde cuando queda de primero. `and` con llaves sueltas es seguro, porque `AND` es conmutativo. Si necesitas `OR`, usa `RunQuery`, que recibe una lista ordenada.

> ⚠️ **`having` genera SQL inválido** (`HAVING '{"kind":{"eq":"lead"}}'`) y no trae filas.

> ⚠️ **`join` se ignora.** `[{ "with": "crm.contacts", "field": "customer_id", "operator": "eq", "value": "_id" }]` produce un `SELECT` sin `JOIN`.

---

## 3. Comandos: `ModelCommand`

El body es un objeto cuyas llaves son nombres de modelo (`"schema.modelo"`); cada una lleva una acción. Responde `{ ok, count, result }` con los registros afectados.

### Insertar

```json
{
  "crm.customers": {
    "insert": { "_id": "c9", "name": "Zoe", "kind": "lead", "age": 28, "city": "Tulua" }
  }
}
```

```json
{ "ok": true, "count": 1, "result": [ { "_id": "c9", "name": "Zoe", "kind": "lead", "age": 28, "city": "Tulua", "email": "", "...": "..." } ] }
```

`city` no es columna, así que se guarda en `_data`. Si el modelo no es `Integrity`, cualquier llave no declarada también va a `_data`.

### Insertar varios

```json
{
  "crm.customers": {
    "bulk": [
      { "_id": "b1", "name": "B1" },
      { "_id": "b2", "name": "B2" }
    ]
  }
}
```

Inserta todos los registros, pero `result` solo trae el último.

### `update`, `delete` y `upsert`

```json
{ "crm.customers": { "update": { "age": 29 }, "where": { "_id": { "eq": "c9" } } } }
{ "crm.customers": { "delete": true,          "where": { "_id": { "eq": "b1" } } } }
{ "crm.customers": { "upsert": { "_id": "c9", "name": "Zoe2" }, "where": { "_id": { "eq": "c9" } } } }
```

Desde F-109 (2026-12-02) las llaves del `where` (también dentro de `and`/`or`) se resuelven a columnas, atributos o rutas JSON del modelo, como en la API fluida. Verificado en SQLite en memoria y en Postgres 16:

| Acción | Resultado |
| --- | --- |
| `update` / `delete` con una columna real | Afectan solo las filas que cumplen el `where`. |
| `upsert` | Actualiza si el registro existe (por la llave primaria del dato) y si no lo inserta. |
| Llave que no es campo (`{ "zz": { "eq": "zz" } }`) | HTTP 400 con `Campo no válido en el where (zz), …` y el comando no se ejecuta. Antes se comparaba como texto (`'zz' = 'zz'`) y un `delete` o `update` tocaba **toda la tabla**. |
| Campo oculto en el `where` (`secret`, `idx`, `jdbid`, un atributo oculto) | HTTP 400 con `Campo oculto no permitido en el where del query (secret)`. |
| `update` / `delete` sin `where` | Error `where is required`. |

Los `where` de todos los modelos del body se validan antes de ejecutar: si uno falla no se escribe nada (tampoco el `insert` del mismo modelo ni los comandos de otros modelos). Las filas de la respuesta van sin campos ocultos (columnas `DefineHidden`, `idx`, `jdbid` y atributos ocultos); el valor sí se guarda. Ambas cosas desde el 2026-12-02 (F-109); la API fluida (`Insert/Update/Delete…Exec`) no cambió y sigue devolviendo las filas completas.

El handler está deprecado: expone cualquier modelo sin lista blanca y, con varios modelos en el mismo body, no es atómico (cada comando abre su transacción: un error de ejecución, no de validación, deja confirmados los anteriores). Monta handlers propios o usa la API fluida:

```go
customers.Update(et.Json{"age": 29}).Where("_id").Eq("c9").Exec()
customers.Delete("_id").Eq("b1").Exec()
```

---

## 4. Describir modelos

```json
// jdb.ModelDefine
{ "params": { "type": "model", "name": "crm.customers" } }   // type: model | schema | db

// jdb.ModelDescribe
{ "kind": "field", "name": "customers.city" }                  // kind: db | schema | model | field
```

Devuelven el `Describe()` del objeto: columnas con `name`, `type_column`, `type_data`, `hidden`, etc.

---

## Resumen de limitaciones (verificado 2026-11-04)

| Formato | Limitación |
| --- | --- |
| `RunQuery` | Un campo inexistente en `wheres` se ignora y la consulta devuelve todo. |
| `RunQuery` | `between` se ignora (devuelve todo) y `notIn` devuelve 0 filas. |
| `RunQuery` | Las rutas JSON (`_data.x`) no se aceptan como campo. |
| `RunQuery` | Un nombre desconocido u oculto en `selects` se ignora; una columna oculta en `wheres` da error. |
| `RunQuery` | `search` como objeto (`{ value, fields }`) devuelve 0 filas. |
| `RunQuery` / `Query` | `join` no genera el `JOIN`. |
| `Query` | `page` con `limit: 0` devuelve vacío; `limit: 0` no tiene tope. |
| `Query` | `or` mezclado con otras llaves genera SQL distinto en cada ejecución. |
| `Query` | `having` genera SQL inválido. |
| `ModelCommand` | Deprecado. No es atómico con varios modelos. `bulk` solo devuelve el último registro. |
| Todos | `isNull` no encuentra textos vacíos (`''`). |
| Todos | Los valores del `WHERE` se escriben dentro del SQL, no como parámetros. No uses nombres de campo que vengan del usuario sin validarlos. |
