# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this project is

`jdb` (`github.com/celsiainternet/jdb`) is a Go database library: a declarative model layer plus a fluent query/command builder that a driver translates to SQL. It is a library, not an application. `cmd/` has no top-level `main.go`; it holds three independent tool binaries (see below), none of which is "the product."

**Drivers: PostgreSQL, SQLite and Oracle (19c+) are implemented; there is no `drivers/mysql`** (`MysqlDriver` is only a name constant in `jdb/drivers.go`). SQLite (`modernc.org/sqlite`, pure Go, no CGO) and Oracle (`sijms/go-ora`) mirror the postgres driver's behavior, including dynamic attributes (undeclared `New` keys stored in the source JSON unless the model is `Integrity`). Dialect differences that change behavior:
- **No schemas**: both flatten `schema.table` to a table named `schema_table` (Oracle: inside the connected user); index/constraint names are prefixed with the schema. All identifiers are double-quoted (Oracle rejects unquoted `_id`/`_data`).
- **Source JSON**: SQLite stores TEXT and updates attributes with `json_set` (top-level replace, same as postgres `||`). Oracle stores `CLOB CHECK (IS JSON)` and updates with `JSON_MERGEPATCH` (19c has no `JSON_TRANSFORM`): a `null` value **deletes** the key and nested objects are **merged**, not replaced.
- **Results**: both normalize the `result` column (returned as text) into objects and booleans (`0/1`) into `bool`. Oracle has no multi-row `RETURNING`: INSERT uses `RETURNING ROWID INTO`, UPDATE/DELETE first lock the target rows (`SELECT ROWID … FOR UPDATE`), then write and read by ROWID.
- **Safety**: both refuse UPDATE/DELETE with an empty WHERE (`MSG_WHERE_REQUIRED`) and alias the target table. Values in INSERT/UPDATE are bound args (`?N` / `:N`); WHERE values are still inlined like postgres.
- **Oracle specifics**: `''` is `NULL` (text columns get no DEFAULT); `LIKE` compares `UPPER()`; `Search`/`WhereSearch` are `LIKE '%v%'` (no Oracle Text, no index), same in SQLite; no `ON UPDATE CASCADE`; CLOB columns get no B-tree index; DDL auto-commits, so `MutateModel` is not atomic and `DROP … CASCADE CONSTRAINTS` drops foreign keys from other tables (as postgres `DROP … CASCADE` does).

Go version: **1.23.0** (see `.go-version`). Primary dependency: `github.com/celsiainternet/elvis` (utility, logging, JSON types `et.Json`, events, cache, middleware).

## Workspace (which `elvis` and which consumers)

`go env GOWORK` resolves to **`/Users/cgalvisleon/Projects/internet/go.work`** (`/Users/cesargalvisleon/...` on the old Mac) (two levels above this repo, not `library/`). It `use`s `./library/elvis`, `./library/jdb` and ~15 services, so:
- `elvis` is built from the **local `library/elvis` checkout**, not the `v1.1.321` pinned in `go.mod`. Edits in either repo are live for the other with no tag/replace.
- Workspace modules that import `jdb`: `catalog/api` (pins v1.0.114), `octopus/api` (v1.0.115), `services/publisher` (v1.0.76), `services/cleandb` (v1.0.15). In workspace mode they compile against *this* checkout regardless of the pinned version, so a public signature change here can break them — grep those directories before changing an exported API. (`services/maia`, `services/bulkfailures` also pin jdb but are not in `go.work`.)
- The outer `library/` directory is not a Git repo; run `git` from inside `jdb/`.

## Build and run commands

```bash
# Format and build everything (there is no package at ./cmd itself — use ./cmd/...)
gofmt -w . && go build ./...
go vet ./...        # clean at HEAD

# Run the dev sandbox (needs a live Postgres via env vars, see below)
gofmt -w . && go run --race ./cmd/test

# Release a patch version (increments X.Y.Z+1, rewrites the README badge, tags, pushes tags)
git add . && git commit -m 'Update version' && ./version.sh --r
./version.sh --n    # minor bump (X.Y+1.0)
./version.sh --m    # major bump (X+1.0.0)
```

`cmd/` contains three separate `main` packages:
- `cmd/test` — a hand-edited scratch program (currently just `jdb.Load()` + `jdb.GetSeries`). Treat it as a sandbox.
- `cmd/install` — run **from a consuming project** (mirrors `elvis/cmd/install`): stops if there is no `go.mod`; runs `go mod tidy` only when the module already has Go packages (in an empty project tidy would drop the unused jdb requirement); calls `agentsguide.Install()` even if tidy failed; prints a hint to run `elvis/cmd/install` when `.claude/guides/elvis/` is missing. Exit code 1 if tidy or the guide failed. It no longer `go get`s a fixed dependency list (that pinned old versions and could downgrade).
- `cmd/create` — a Cobra CLI (`cmd/create/v2`, a fork of `elvis/create/v1` adapted to jdb) with four options: **Project** (`MkProject`: microservice + README/.env/.gitignore + `CLAUDE.md`/`AGENTS.md` rules from `template/agents.md` (marker `<!-- jdb:project-rules -->`) + `.claude/settings.json` denying `git commit`/`git push` + the jdb **and** elvis agent guides, then `go mod tidy` last), **Microservice**, **Modelo** (`MakeModel`: refuses if `pkg/<pkg>` is missing, or if it was created without schema; otherwise writes `internal/models/<pkg>/<model>.go` + `schema_<schema>.go`, appends `models.Define<Model>(db)` to `initModels` and inserts the routes before the `ctx := context.Background()` anchor in `router.go`) and **Rpc**. Generated layout: `cmd/<name>`, `internal/services/<name>` (HTTP server, `v1/api.go` loads config → cache → event → `StartRpcServer` → `jdb.Load()` with the postgres driver), `internal/models/<name>` (jdb models on `DefineProjectModel`: Get/Insert/Upsert/State/Delete/Query via `RunQuery`; no `All<Model>` since 2026-12-01: listing goes through `POST /<model>/query`), `pkg/<name>` (router, `router-<model>.go` handlers + RPC method, controller, events, config). Templates are Go string constants in `cmd/create/v2/model.go` with `$1`/`$2` positional substitution (`file.MakeFile`, which never overwrites). Every project needs a `go.mod` first (module path comes from it). `go test ./cmd/create/...` checks every Go template is valid gofmt-clean Go, routes match handlers, and no template carries a JWT. Verified 2026-11-04 by generating projects (with/without schema, extra models in two schemas, schemaless model, rpc): build + vet clean in workspace mode and against published elvis v1.1.321 / jdb v1.0.112; the generated models ran end-to-end on SQLite. On postgres the generated update/state/delete work (the `Update … Where` alias defect was not reproduced on 2026-11-04).
- **Release blocker:** `agentsguide/guide.go` calls `elvisguide.InstallGuide`, which only exists in the local `elvis` checkout (not in the pinned/published `v1.1.321`), so `GOWORK=off go build ./...` fails and `go run github.com/celsiainternet/jdb/cmd/install|create` cannot work for consumers until elvis is tagged and `go.mod` bumped.

Tests: `go test ./drivers/...` (all pass at `ac5d257`; single test: `go test ./drivers/sqlite -run TestName -v`). `drivers/postgres/command_test.go` only checks generated SQL; `drivers/sqlite` runs end-to-end against an in-memory database; `drivers/oracle` runs end-to-end only when `ORA_TEST_HOST` (+ `ORA_TEST_PORT`, `ORA_TEST_USER`, `ORA_TEST_PASSWORD`, `ORA_TEST_SERVICE`) points at a server, otherwise it skips — e.g. `docker run -d -p 15210:1521 -e ORACLE_PASSWORD=x -e APP_USER=jdb -e APP_USER_PASSWORD=jdbtest gvenzl/oracle-free:slim`, service `FREEPDB1`. There are no tests for the `jdb` package itself. Commits on `main` are auto-generated "Backup:" snapshots, so `git log` says little; use `git log -L` / `git show` on the file to find when behavior changed.

### Checking generated SQL without a database

No DB is needed to see what SQL the driver builds: the driver stores it in `Ql.Sql` / `Command.Sql` *before* it executes, and with no connection `db.Db` is nil, so execution panics afterwards. Recipe used to verify this file:
1. Make a throwaway module in the scratchpad (not the repo) with a `go.work` that `use`s `.`, `library/elvis` and `library/jdb`; run with `GOWORK=<that file> go run .` (`-mod=mod` is not allowed in workspace mode).
2. `db, _ := jdb.NewDatabase("x", "postgres")` (blank-import `drivers/postgres`), `jdb.NewSchema`, `jdb.NewModel`, `DefineColumn`… — **skip `model.Init()`** (it hits the DB).
3. Wrap execution in `defer func(){ recover() }()` and print `q.Sql`. For commands, set `c.New = <data>` and call `db.Command(c)` directly — `c.Exec()` first runs a SELECT (`getCurrent`) and panics before reaching the write.

## Architecture

### Package layout

```
jdb/            Core library package (declarative intent: Model/Ql/Command/Field/Where)
drivers/        postgres, sqlite (modernc), oracle (go-ora, 19c+)
instances/      Feature singleton: generic keyed blob store
authorization/  Feature singleton: auth/session model (wires into elvis/middleware)
config/         Feature singleton: runtime config model
inbox/          Feature singleton: message inbox model
cmd/            Standalone tool binaries (test/install/create) — not the library
agentsguide/    JDB.md (agent guide: patterns + known defects) installed into consumers via elvis agentsguide.InstallGuide
```

### Two layers

1. **`jdb` package** records *intent* only: `Model`/`Column`/`Field`, `Ql` (read), `Command` (write), `QlWhere`/`QlCondition`/`Value`, `Agregation`. It emits no SQL.
2. **A driver** (`jdb.Driver` interface in `jdb/drivers.go`: `Name`, `Connect`, `LoadModel`, `DropModel`, `EmptyModel`, `MutateModel`, `Select`, `Count`, `Exists`, `Command`) turns that intent into SQL text, stores it on `ql.Sql`/`command.Sql`, and runs it through `jdb.QueryTx`. In `drivers/postgres`: `query.go` (SELECT/WHERE/JOIN/GROUP/ORDER/LIMIT), `command.go` (INSERT/UPDATE/DELETE), `quote.go` (value → SQL literal), `ddl-*.go`, `database.go`/`driver.go` (connection, `Params` type).

**Values are inlined, not parameterized.** `quote()` renders literals (strings only get `'` doubled); the only bound argument is the jsonb source blob (`$1`) on INSERT. `CALC(...)` and string operands of aggregations are embedded as raw SQL (`agregationValue`). Never pass untrusted input as a `CALC`/aggregation string or as an unresolved field name. Because Postgres runs queries without args over the simple protocol (which accepts stacked statements), any escaping gap is a full SQL injection; binding values as `$n` is the separate feature `jdb-postgres-parametros` (F-101 finding B, open).

**SQL-injection hardening (F-101, 2026-12-01, uncommitted).** Aliases: `jdb.ValidAlias` (`^[A-Za-z_][A-Za-z0-9_]*$`, `jdb/field.go`). `Model.getField` splits `campo:alias` with `strings.Cut` and returns **nil** when the alias is invalid (the select/group_by is dropped, like any unknown name); the `SUM/COUNT/…/CALC/EXTRACT_*` constructors fall back to the aggregation name. Postgres: `quoteIdent`/`quoteAlias` (`quote.go`; the alias is lower-cased before quoting so result keys stay what unquoted Postgres returned) in `aliasAsField`, `aliasAsAgregation`, `quoteAgregation`; `sqlAtributes` writes `jsonb_build_object` keys with `quote()`; `sqlGroupBy` uses `asField` (no alias). Before this, a `selects` alias (`RunQuery`, used by `catalog/api` and `octopus/api` with the client body) or a `select`/`group_by` alias (`Ql.Query`) reached Postgres raw: hidden columns could be read and statements stacked (confirmed on Postgres 16, now closed — re-run 2026-12-01). SQLite/Oracle already quoted aliases and keys. `users.go`/`CreateDatabase`/`DropDatabase` use `pq.QuoteIdentifier` (case is now preserved) and `pq.QuoteLiteral`; SQL built by unexported `*Sql` helpers. `quote` (all three drivers) sends unknown types to `quoteOther` (base kind, pointer deref, else JSON + escape) instead of returning them raw; `JsonQuote` escapes every branch. Tests: `drivers/postgres/alias_test.go`, `users_test.go`, `drivers/sqlite/alias_test.go`. **Names (E, closed 2026-12-01, uncommitted; decision «escapar en el driver y avisar»).** Postgres (`quote.go`): `quoteName` = double quotes + **ASCII A-Z lower-cased only** (exactly what Postgres folded unquoted names to, so existing tables/columns/indexes/constraints keep their names; non-ASCII upper case like `Ñ` stays as is, as before), `quoteTable` = `"schema"."table"` (`tableName`), `jsonPath(keys...)` = `'{"k1","k2"}'` (each key in `"` with `"` and `\` escaped, whole literal through `quote`; Postgres parses it to the same `text[]` constant as `'{k1,k2}'`, so existing expression indexes still match). Used in `asField` (columns, attributes, JSON paths), `returningColumns` (`returningPair`), INSERT/UPDATE/DELETE columns and the source column, `ddl-table.go` (CREATE/INSERT…SELECT), `ddl-index.go` (index/constraint names, FK columns, attribute index `(("_data"#>>'{"k"}'))`), `schemas.go`, `ddl-search.go` (expression, index name), `whereValue` of a `jdb.Column`. `sqlDDL` (`parce.go`) now substitutes `$n` in one regexp pass (sequential `ReplaceAll` re-substituted a `$n` inside an already inserted name). `ddlSearchDrop` passes schema/table/prefix/keep as `quote()` literals (catalog compares text) and picks a dollar tag (`dollarTag`: `$jdb$`, `$jdbx$`…) not present in them. **Search index name**: `searchIndexName` hashes `searchText(fields, true)` — the *legacy* unescaped text — so existing `<table>_search_<hash>` indexes keep their name and are neither rebuilt nor dropped. `MutateModel` renames to an unqualified `"<table>_backup"` (before, `RENAME TO schema.x` was a syntax error); it still fails afterwards with `<model>_pk already exists` (PK constraint and indexes keep their names on the backup table; pre-existing, not fixed; the multi-statement exec rolls back). jdb: `warnName` (`field.go`, reuses `ValidAlias`) alerts with `console.AlertF(MSG_NAME_NOT_IDENTIFIER, kind, name)` in `NewSchema`, `NewModel`/`NewTable`, `defineColumnIdx` (all column definers) and `newAtribute`; no error, no signature change. SQLite/Oracle reviewed: already `quoteIdent` + `jsonPath`/`jsonPathKeys` everywhere; untouched. Tests: `drivers/postgres/identifier_test.go`; exact-SQL tests adjusted for the quotes. Verified on Postgres 16 (2026-12-01): a table created by HEAD (schema/table/column with upper case, attributes, indexes, `DefineSearch`) re-`Init`ed by the new code keeps the same 9 indexes, one table, one schema; insert/update/where/search/RunQuery return the same as HEAD; `EXPLAIN` uses the search index and the column index, and the bare path expression uses the attribute index created by HEAD's DDL. Attribute names with quote, double quote, `}`, `,`, `;`, backslash or an embedded statement are stored and read back as literal keys and indexes on them work. **Found, not fixed**: `Params.version` is never assigned, so `ddlIndex` never creates attribute indexes (`s.version >= 13`), and fluent `Where` on an attribute renders `COALESCE(...)`, which no attribute expression index matches (same at HEAD). Still open: B (`$n`), H (`%`/`_` not escaped in like/search), I (`DEBUG=true` logs full SQL with values).

### Core types (`jdb/`)

- Global singleton `conn *JDB` (`jdb.go:init`) holds registered drivers/params and live `*DB`s.
- `DB` (`database.go`) — connection + `Driver` + schemas/models. `Schema` (`schema.go`) — namespace. `Model` (`model.go`, `model-define.go`) — table definition; `NewModel(schema, name, version)` dedupes by name, `Define*` methods add columns/keys/indices/relations/rollups, `Init()` creates the table via the driver. `Column` (`column.go`) has a `TypeColumn`: `TpColumn` (real column), `TpAtribute` (key inside the jsonb source column), `TpRollup`, `TpRelatedTo`, `TpDetail`, `TpCalc`.
- `Field` (`field.go`) is the resolved reference to a column/attribute: `{Model *QlFrom, Name, As, TypeColumn, ...}`. `QlFrom` = model + table alias.
- **Aliases:** `QlFroms.add` hands out table aliases `A`, `B`, … (starting at ASCII 65); `QlFroms.getField(name)` sets `Field.Model.As`; the driver's `asField` then renders `alias.column`. Every `Ql` *and* `Command` has an alias-`A` from.
- **Source models** (`DefineSourceField()`, jsonb column named `jdb.SOURCE`): attributes declared with `DefineAtribute` live inside the jsonb and render (postgres) as `COALESCE(A."_data"#>>'{"name"}', default)`; SELECTs render `A._data || jsonb_build_object(...) AS result`. Undeclared attribute names are **not** auto-created when resolving a where/select (`getField(name, false)`).
- **`Ql` and `Command` are mutable builders**, not immutable: `Where/And/Or/Select/Join/...` mutate the receiver and return the same pointer, and execution state (`Sql`, `Limit`, `tx`) is stored on it. `Model.Where`/`Model.Select`/`Model.Join` create a fresh `Ql` each call; do not reuse a `Ql`/`Command` after executing it.

### Rollups

`DefineRollup(name, with, fks, fields)` (`Show` attribs) / `DefineObject(...)` (`Show` objects) add a virtual `TpRollup` column. A query resolves it only when requested (`Select`/`Detail` with its name): `Ql.getDetailsTx` → `rollupValueTx` (`ql-query.go`) queries `With` per row by `Fk` (local field -> field in `With`, sorted, AND), plus the fixed `Rollup.Wheres` (`SetWheres(et.Json{"key": et.Json{"eq": "CC"}})`, validated operators), takes `Fields` from the row (explicit selects are ignored by the driver) and sets `item[Name]`: the value with attribs and one field, otherwise an object; missing key or no match -> nil fields. Rows with the same keys share one query (cache on the `Ql`, cloned per row). Serialized as `{ name, with, fk, fields, show: "attribs"|"objects", wheres }` (`ShowRollup` reads old numeric values); `getWith` rebuilds `With` from `WithName`. Rollups defined in data (not on the shared model, to avoid concurrent map writes while serving queries): `NewRollup(name, with, fks, fields, show)` + `StrToShowRollup`, passed per query with `Ql.AddRollups(...)` or `RunQuery(model, query, rollups...)`. Tests: `drivers/sqlite/rollup_test.go`.

### Full-text search (removed 2026-11-12)

`Model.FullText`, `Model.FullTextField`, the `FullText` struct, `ColumnFields.Fulltext`/`FULLTEXT` and postgres `searchLanguage` no longer exist (`DefineFullText` and the `to_tsvector` on insert had already been dropped in 2026-09, leaving a `TSVECTOR` column filled with raw text and `to_tsquery` failing on any value with spaces). `TypeDataFullText` stays only for compatibility (`catalog/api` references it) and is plain text: postgres `TEXT` (was `TSVECTOR`, no GIN index), SQLite `TEXT`, Oracle `CLOB`. There is no column-type migration: tables created earlier keep their `TSVECTOR` column, and `Search` on it fails in postgres (`operator does not exist: tsvector ~~* text`) until it is altered to `TEXT` by hand. Text search is now `DefineSearch` (next section).

### Search (`DefineSearch`, v1.0.114)

Trigram substring search, not postgres full-text (`tsvector`): it matches part of a word and numbers inside longer values (documents, account numbers), which is what consumers search. `jdb/search.go`: `Model.DefineSearch(fields...)` stores existing text columns/attributes in `Model.SearchFields` (`search_fields` in `Describe` and the saved definition; unknown names and `TypeDataDateTime` are skipped: a timestamp-to-text cast is not immutable). `Ql.WhereSearch(text)` / `Model.WhereSearch(text)` splits `text` with `SearchWords` (unique case-insensitive, max `SEARCH_MAX_WORDS` 10; empty adds nothing) and adds one `AND` condition per word: field `*TextSearch{Fields}` (the `SearchFields` of `Froms[0]` resolved with alias), operator `Search`. No fields -> the condition still matches nothing. `Ql.Search(v)` / `QlWhere.Search(v)` are the fluent operator; `RunQuery` takes root `"search": "text"` (applied after `wheres`) and the per-field `search` operator.
- **Postgres** (`drivers/postgres/ddl-search.go`): a `TextSearch` + `Search` renders `public.jdb_unaccent(lower(COALESCE(A.col::text,'') || ' ' || COALESCE(A._data#>>'{attr}','') ...)) LIKE '%' || public.jdb_unaccent(lower(v)) || '%'` (`searchCondition`; `FALSE` with no fields). `LoadModel` runs `ddlSearch` on every init, also when the table already exists: `CREATE EXTENSION IF NOT EXISTS pg_trgm/unaccent`, a `DO` block that creates `public.jdb_unaccent(text)` (IMMUTABLE, calls `unaccent` with its schema and dictionary qualified) if missing, and `CREATE INDEX IF NOT EXISTS <table>_search_<fnv32 of the expression> ... USING GIN ((expr) gin_trgm_ops)` (since F-101 E the expression carries quoted names and escaped paths, but the hash is still taken over the legacy unescaped text, `searchText(fields, true)`, so index names did not change). Query and index share `searchExpr` (the alias does not matter to the planner). Verified 2026-11-12 on Postgres 18 (temporary DB): Bitmap Index Scan on the search index, `gomez`/`ANA` match `Ana Gómez`, DDL re-runnable. Changing the fields creates a new index and `ddlSearchDrop` (a `DO` block over `pg_indexes`, run in the same `ddlSearch`) drops the table's other `<table>_search_<8 hex>` indexes; with no fields it drops them all; other indexes are untouched. `Model.load()` does not restore the saved `search_fields`: the fields of `DefineSearch` in the current run win (they are what `LoadModel` indexed), since 2026-11-17. Needs `CREATE` on the database (both extensions are trusted since Postgres 13). A plain field with `Search` is still `ILIKE '%' || v || '%'` (no index). `%`/`_` in the text act as wildcards; no ranking (`similarity`) or typo tolerance yet.
- **SQLite / Oracle**: `TextSearch` renders as `concatField` (Oracle in `UPPER`) and `Search` as `LIKE '%v%'`; no index, no accent folding.
- Tests: `drivers/sqlite/search_test.go` (DefineSearch, SearchWords, WhereSearch, RunQuery), `drivers/postgres/search_test.go` (SQL and index expression). Consumer: `octopus/api/internal/models/vcore/search.go` (customers, keys, channels).

### Fluent API

```go
items, err := jdb.From("schema.table").Where("active").Eq(true).Rows(10)   // From accepts *Model or a name
items, err := userModel.Where("active").Eq(true).All()
item, err  := userModel.Insert(data).Exec()          // Bulk(dataSlice) = Insert with N rows
items, err := userModel.Update(data).Where("id").Eq(id).Exec()
items, err := userModel.Delete("id").Eq(id).Exec()
items, err := userModel.Upsert(data).Exec()
```

`Where(field)` opens a condition; the next operator call (`Eq/Neg/In/NotIn/Like/More/Less/MoreEq/LessEq/Between/IsNull/NotNull`) fills the *last* condition. `Where`/`And`/`Or` resolve a plain string to a `*Field` via `resolveWhereField`; a string that doesn't resolve is passed through and the driver renders it as a **string literal** (`'age'`), not a column. JSON paths: when the name is not a declared field, `QlFroms.getField` tries `Model.getPathField` (`field-path.go`), which accepts Postgres arrows (`_data->'sync_external'->>'oss_order_id'`) or dots (`_data.sync_external.oss_order_id`, or `sync_external.oss_order_id` inside the source). The first segment must be a `TpColumn` with `TypeDataObject`; otherwise the whole path goes into `SourceField`. Keys must match `[A-Za-z0-9_-]+`, or the name is left unresolved (literal). The result is a `Field` with `Path`, used by where, order by, select and returning (not insert/update data), and rendered by `asField`: Postgres `A."_data"#>>'{"a","b"}'` (text, `jsonPath`, with `pathCast` adding `::numeric`/`::boolean` when the compared value, or the first item of In/Between, is a number or bool), SQLite `->> '$."a"."b"'` (typed) and Oracle `JSON_VALUE(...)`. Tests: `drivers/sqlite/json_path_test.go` and `drivers/postgres/json_path_test.go`. There is no `Limit(n)`/`Offset(n)` method (`Limit`/`Offset`/`Sheet` are struct fields): use `Rows(n)` (limit n, honoring `Page(p)`), `List(page, rows)` (adds a count, returns `et.List`), `All()`, `One()`. **`First(n)` returns the single item at index `n`, not "the first n rows"** (`Last(n)` counts from the end). Transactional variants: `AllTx/OneTx/...`, `ExecTx(tx)`. `Ql.Join(with, field, operator, value)` accepts `*Model` or `string` for `with` and `Operator` or a string (`"="`, `"eq"`, …) for `operator`; `LeftJoin/RightJoin/FullJoin` and `Model.Join` still take `string` + `Operator` only.

### Command execution and hooks

`Command.ExecTx` → `inserted()` / `updated(current)` / `deleted(current)` / `upsert()` (in `command-*.go`). Update/Delete first run a SELECT (`getCurrent`) to load `old` rows. `NewCommand` registers default trigger functions (`command-trigger.go`) that fill `IndexField`, `SystemKeyField`, `CreatedAt`/`UpdatedAt`. Hooks exist at two levels — `Model.BeforeInsert…/AfterInsert…` (`model-before.go`, `model-after.go`) and per-command `Command.BeforeInsert…` — each as plain (`DataFunctionTx`) and `*Trigger` (`old, new`) variants. Insert, update and delete all run, per row: model `Before*` → model `Before*Trigger` → command `Before*` → command `Before*Trigger` → write → the `After*` in the same order (fixed in `e310a29`, 2026-09-22, released in v1.0.100; re-verified 2026-11-17 on SQLite: one before and one after per inserted row). `Upsert` (`command-upsert.go`) reads by the primary keys of the data and switches to the insert or update path, with its hooks. With no rows to write, `Exec` returns `Ok == false` and **no error**. `Tx` (`tx.go`): `DB.Begin()` opens one; `Tx.End(err)` rolls back on error or commits (returning the commit error); `Commit`/`Rollback` are public. Without a tx, `ExecTx(nil)`/`AllTx(nil)` open their own and close it with `tx.finish(&err)` (named return, so a hook error rolls back; v1.0.113). Hooks receive the tx as `tx *jdb.Tx`; propagate it with `ExecTx(tx)`/`AllTx(tx)`/`OneTx(tx)`/`ItExistsTx(tx)`.

**Driver errors name the model** (`error-model.go`, 2026-11-20): `DB.Select`/`Count`/`Exists`/`Command` wrap the driver's error with `withModel(froms.describe(), err)` (`projects.users (a): pq: …`, `%w`, so `errors.Is`/`As` still reach `*pq.Error`; the prefix is not repeated if already present), the `command` log line carries `model`, and `Model.Init` wraps `LoadModel`/`getModel`/`Save`/`load` errors with `schema.table`. Hook errors are untouched because hooks run before `DB.Command`. Raw `DB.Query` has no model. Tests: `drivers/sqlite/error_model_test.go`.

**Sentinel errors** (`model.go`): `ErrNotInserted`, `ErrNotUpdated`, `ErrNotFound`, `ErrNotUpserted` are exported but **never returned by jdb** (grep: only declared). Consumers return them from hooks and compare (`catalog/api` does `err != jdb.ErrNotInserted` and returns `jdb.ErrNotFound` from a `BeforeUpdate`).

**Hidden and calc columns.** `DefineHidden` sets `Column.Hidden`; since `3f7dd1f` (2026-11-09, v1.0.113) `Ql.DefaultFields` drops hidden **columns** when there is no explicit select (all three drivers), but a hidden **attribute** still comes out inside `_data`, and `RunQuery` accepts hidden names in `selects` and `wheres`. `DefineCalc`/`DefineCalcTx` add a `TpCalc` column and store the func in `Model.CalcFunction(Tx)`; `Ql.setSelectField` copies `CalcFunction` (not `CalcFunctionTx`) to the `Ql`, but **nothing ever calls it**: `getDetailsTx` only resolves rollups (verified 2026-11-17 on SQLite: `Detail("calc")` returns the row without the field and the func is never called). `catalog/api` loads those values by hand for that reason.

**Indices / DDL.** `DefineIndex(sort, cols...)` -> `<model>_<col>_idx` (postgres: B-tree, GIN `jsonb_path_ops` for `TypeDataObject`, expression `(_data#>>'{attr}')` for attributes when `DB_VERSION` >= 13; `sort` is not used by the DDL). `DefineUnique` only on real columns. Postgres `LoadModel` runs `ddlTable` + `ddlTableIndex` only when the table does not exist; for an existing table it runs only `ddlSearch`, so new columns, indices, uniques and FKs are not applied by `Init()` (use `DB.MutateModel`, which renames to `<table>_backup`, recreates, copies and drops the backup).

### Driver registration and connecting

Each driver registers in its `init()` via `jdb.Register(name, factory, defaultParams)`; activate with a blank import (`_ "github.com/celsiainternet/jdb/drivers/postgres"`). Defaults come from env vars.

```go
db, err := jdb.Load()        // driver from DB_DRIVER (default "postgres"), params from env
db, err := jdb.ConnectTo(jdb.ConnectParams{Driver: "postgres", Name: "myapp", Params: &postgres.Connection{...}})
```

`ConnectParams` is `{Id, Driver, HostName, Name, UseCore, IsDebug, Params}` (`NodeId` is gone; only `DB.NodeId` exists, and nothing sets it). **Core schema** (re-verified 2026-11-04 on `ac5d257`): all three drivers' `init()` now set the top-level `ConnectParams.UseCore` from `USE_CORE` (default `true`), `load()` (`jdb/connected.go`) copies it, and `ConnectTo` checks `connection.UseCore`. So **`jdb.Load()`/`LoadTo()` call `createCore()` by default**, which defines the `core` schema models (`coreSchema`/`coreModel`/`coreSeries`, `jdb/core.go`) and so touches the DB. Set `USE_CORE=false` to skip it. `GetSeries`/`SetSeries` therefore get past `"Database not concurrent"` but still hit the Upsert-emits-no-SQL defect below. **`DB.UseCore`**, the field that `Model.Save`/`DB.Save`/`DB.Load` gate on, is still **never assigned**. Schemas and models copy it from the DB, so it stays `false` and those three remain no-ops.

### JSON queries and commands (JSQL)

[jsql.md](jsql.md) documents every JSON format with full examples, generated SQL and responses (verified 2026-11-04 on SQLite in memory + postgres SQL generation). Read it before touching these paths. There are two query dialects with different shapes:

- **`RunQuery(model, query, rollups...)`** (`jdb/jsql.go`) — the one consumers use (`octopus/api/internal/models/vcore/query.go`). `wheres` is an **ordered list** (`{campo:{op:v}}`, `{"and":{...}}`, `{"or":{...}}`, one condition per element), plus `selects`, `order_by {asc,desc}` (validated: unknown column → `MSG_QUERY_COLUMN_NOT_VALID`), `page`, `rows` (alias `limit`, default `QUERY_DEFAULT_LIMIT` 100, max `QUERY_MAX_LIMIT` 1000), and `join`/`left_join`/… Returns `et.List` (`all`, `count`, `page`, `start`, `end`, `result`).
- **`Ql.Query` / `Model.Query` / `DB.JQuery` / `ModelQuery`** (`ql-query.go` `queryTx`) — `where` is an **object** (plain keys + `and`/`or` arrays), plus `select`, `join`, `group_by`, `having`, `order_by`, `page`, `limit`, `debug`. Returns `{ok,count,result}` (or one object with `limit: 1`).

Operator names (both dialects, case-sensitive): `eq`, `neg`, `more`, `less`, `moreEq`, `lessEq`, `like`, `in`, `notIn`, `between`, `isNull`, `notNull`, `search` (`RunQuery` since 2026-11-12); `StrToOperator` also maps `=`, `!=`, `>`, `<`, `>=`, `<=`. `RunQuery` also takes a root `search` text (see Search (`DefineSearch`) above).

### HTTP handlers

`jdb/jdb.go` exposes `http.HandlerFunc`s for any Chi/std router: `ModelDefine` (body `{params:{type,name}}`), `ModelQuery` (runs a `Ql` from a JSON body via `Ql.Query`, model from `from`), `ModelCommand` (body `{"schema.model": {insert|bulk|update|delete|upsert, where}}`), `ModelDescribe` (body `{kind,name}`). `JSQL` is a stub that echoes the body.

### Package-level singleton pattern (`instances`, `authorization`, `config`, `inbox`)

Each holds an unexported package-level singleton (`inst`, `auth`, `cfg`, `inb`) with a `*jdb.Schema` + `*jdb.Model`, populated once by a `Load(db, schema, ...)` that no-ops if already loaded, built by an idempotent `Define(...)`. Each owns exactly one table and adds CRUD/HTTP/event helpers plus package-level wrapper funcs in `handler.go`. Signatures differ: `instances.Load(db, schema, name) (*Instance, error)`; the others are `Load(db, schema) error`. `authorization.Load` also calls `elvis/middleware.SetAuthorizationStore`. When adding a similar package, follow this shape.

## Known defects at HEAD

Verified 2026-09-22 (core items re-verified 2026-11-04 on `ac5d257`, now committed), by reading code and, where marked (SQL), by generating SQL as described above. **Re-verify before relying on or "fixing" any of these** — the repo changes daily. Full write-up and fix order: the `jdb-querybuilder-core-analysis` memory.

- ~~`Select("a","b")` renders `SELECT *`~~ — **no longer true** (re-verified 2026-11-04, SQL): postgres renders `jsonb_build_object('name', A.name, 'age', A.age) AS result`, also with `GROUP BY`; SQLite uses `json_object(...)`.
- ~~postgres `quote` did not escape JSON/array literals~~ — **fixed 2026-11-05** (`drivers/postgres/quote.go`): `et.Json`, `map[string]interface{}` and slices were inlined as `'<json>'` without doubling `'`, so a value with an apostrophe (e.g. a script `Et library's`) broke the INSERT/UPDATE (`syntax error at or near "s"`) and was an SQL-injection path. They now go through `quote(string)` like sqlite/oracle; `quote_test.go` covers it. `JsonQuote` was fixed on 2026-12-01 (F-101): every branch now goes through `quote`.
- ~~`Update`/`Delete` with `Where` are invalid SQL~~ — **not reproduced 2026-11-04** against a real postgres: fluent `Model.Update(data).Where(k).Eq(v).And(...)` and `Model.Delete(k).Eq(v)` emit `UPDATE schema.table SET … WHERE _id='a' AND …` / `DELETE FROM … WHERE …` without alias and change the row. WHERE values are still inlined (quoted), not bound.
- ~~`Upsert` produces no SQL~~ — **fixed** (since `e310a29`, 2026-09-22): `Command.upsert()` now switches to `Insert` or `Update` (with the PK conditions from `getCurrent`) before executing. 
- **`Ql.Join("name", …)` is silently ignored** (SQL) when `name` is a string not already in `Froms` — the `s.GetModel(withName)` fallback was dropped. With a `*Model` it works.
- **Join RHS value is a string literal** (SQL): `ON A.id='user_id'`, never resolved to a field. `Ql.Having(x)` likewise doesn't resolve fields (`HAVING 'age'>3`).
- **JSON query path is partly broken** (SQL; affects `Ql.Query`, `Model.Query`, `ModelQuery`, `DB.JQuery`): `setHavings` calls `setWhere` instead of `setWheres`, so a non-empty `having` emits `HAVING '{}'`. The `and`/`or` groups of `QlWhere.setWheres` were fixed (2026-10-23: case-insensitive key, values read from each condition, and `in`/`notIn` expand JSON lists); an `or` group is not parenthesized, so mixing it with other conditions follows SQL precedence. Also `setLimitTx` with `limit > 1` calls `FirstTx(tx, limit)` and returns the row at that index: pass `limit: 0` for all rows.
  Re-verified 2026-11-04 by running it (SQLite in memory, see [jsql.md](jsql.md)): `limit > 1` — including the default 1000 when `limit` is omitted — **panics** (`index out of range [N] with length N`, `FirstTx` only guards `n > Count`) when at least N rows match, and returns empty otherwise. `page` with `limit: 0` emits `LIMIT 0 OFFSET 0` (no rows). Because `where` is a Go map, mixing an `or` group with other keys yields a **different SQL per run** (when the `or` condition lands first its connector is dropped and the `OR` becomes `AND`). `having` renders `HAVING '{"kind":{"eq":"lead"}}'`. `join` (`setJoins`) is ignored per the `Ql.Join` string defect above.
- **`RunQuery` (`jsql.go` `queryWhere`) silently drops conditions** (verified by running): a `wheres` key that is not a model field (`model.GetField` nil) is skipped, so a typo returns **all rows**; JSON paths (`_data.x`) are skipped the same way. Its operator switch has no `between`/`notIn`, but `ql.Where(column)` was already opened: `between` returns all rows and `notIn` returns none. `join` keys are ignored (same `Ql.Join` string defect). Fixed 2026-11-05 (`drivers/sqlite/concat_test.go` `TestRunQueryGroupedConditions`): an unknown key inside `{and}`/`{or}` no longer applies its operators to the previous condition (it turned `team = 't2'` into `team LIKE …`), and `{concat: {fields, <op>}}` (`Ql.WhereConcat`, one condition over several fields joined by a space) works at the top level and inside `and`/`or`.
- **`ModelCommand` `update`/`delete` are no-ops** (verified by running): `Command.setWheres` (`command-where.go`) does not call `resolveWhereField` (unlike `Ql.setWheres`), so the keys reach the SQL as string literals (`'_id'='c9'`): HTTP 200 with `{ok:false,count:0}` and nothing changes. `upsert` with an existing key goes to INSERT and fails with a UNIQUE violation. Only `insert` and `bulk` work. Fluent `Command.Where/And/Or` do resolve fields.
- ~~Hook wiring typos~~ — **fixed** in `e310a29` (v1.0.100); re-verified 2026-11-17.
- ~~`ExecTx(nil)` commits on hook failure~~ — **fixed** (`tx.finish(&err)` with a named return, v1.0.113). `Bulk` still keeps only the last row in `Result`.
- **`DefineCalc`/`DefineCalcTx` are never executed** (see "Command execution and hooks").
- **`RunQuery` `search` must be a string**: an object (`{value, fields}`, catalog's `/query` format) goes through `et.Json.Str` as `map[...]` and returns 0 rows with no error (verified 2026-11-17). Unknown `selects` names are silently ignored.
- **SQLite: `GetSeries` does not increment** (verified 2026-11-04 by running): on the SQLite driver the update branch of `GetSeries` (`value = CALC("value + 1")`) leaves `value` as is, so every call returns the same code (a series created by `SetSeries(…, 0)` keeps returning `…00000000`, and a new one returns 1 and then 0). On postgres it increments (1, 2, 3). Tests on SQLite must not expect consecutive codes.
- **`DB_RECORD_LIMIT` cap is dead code** (`From()` checks `Limit` before it is set); fluent queries default to `Limit == 0` (no `LIMIT`).
- **Core is only half-enabled.** `createCore()` runs by default (`USE_CORE=true`, see "Driver registration and connecting"), but `DB.UseCore` is never set, so `DB.Save`/`DB.Load` are no-ops. In the uncommitted tree (after v1.0.115) `Model.Save` no longer checks `Model.UseCore` (`upsertModel` only needs the `core` model initialized) and `Model.Init` reads the saved definition with `getModel`; at v1.0.115 `Model.Save` was still a no-op.
- Panics: `jdb.GetSchema("noDot")` indexes `list[1]`; `From(<unknown name>)` dereferences a nil model; `Ql.Detail(<unknown field>)` dereferences a nil field.

## Doc drift

`README.md` (Spanish, user-facing; no English README exists) and `jsql.md` were re-checked against the code on 2026-11-17 (RunQuery contract, hidden/calc columns, indices, hooks, transactions, sentinel errors, comparison with elvis `linq.RunQuery`). `agentsguide/JDB.md` (embedded with `go:embed` and installed into consumers) was updated the same day. `version.sh` replaces **every** occurrence of the current version string in `README.md` (badge, `go get` snippet), so do not write the current version in README prose. Still re-verify an example before copying it: the repo changes daily.

## Uncommitted changes (after v1.0.115, as of 2026-11-17)

- F-101 SQL-injection hardening (2026-12-01): `jdb/field.go` (`ValidAlias`, `warnName`), `jdb/model.go` (`getField`, name warning), `jdb/where.go` (aggregation aliases, docs), `jdb/{schema,column,model-define,msg}.go` (name warnings, `MSG_NAME_NOT_IDENTIFIER`), `drivers/postgres/{query,quote,users,database,command,ddl-table,ddl-index,ddl-search,schemas,driver,parce}.go`, `drivers/sqlite/quote.go`, `drivers/oracle/quote.go` (`quoteOther`), new tests `drivers/postgres/alias_test.go`, `drivers/postgres/users_test.go`, `drivers/postgres/identifier_test.go`, `drivers/sqlite/alias_test.go`; exact-SQL expectations in `command_test.go`, `json_path_test.go`, `search_test.go` now carry quotes. See "SQL-injection hardening" above.

- `jdb/model.go`: public `Model.Load()` became private `load()` (called by `Init`, which moved up and now uses `Db.getModel`); `Model.Save()` lost its `UseCore`/`isInit` gate; `load()` no longer restores saved `SearchFields` and now merges saved rollups the code does not define; `Columns`, `PrimaryKeys`, `ForeignKeys`, `Indices` (json key spelled `indeces`), `Uniques`, `Required` are now serialized. `jdb/model-index.go`: `Index` has json tags.
- `drivers/postgres/ddl-search.go`: `ddlSearchDrop` (drops stale `<table>_search_<hash>` indices); tests in `drivers/postgres/search_test.go`.
- Elvis-style single-line `@param` comments in `jdb/jdb.go`, `jdb/jsql.go`, `drivers/postgres/*`, `cmd/create/v2/model.go`.
- Docs: `README.md`, `CLAUDE.md`, `jsql.md`, `agentsguide/JDB.md`.

### `jdb.RunQuery` vs elvis `linq.RunQuery`

`library/elvis/linq/jsql.go` (untracked in elvis as of 2026-11-17) mirrors this contract for elvis `linq` models. Same: `wheres` list with `eq/neg/more/less/moreEq/lessEq/like/in`, `and`/`or`/`concat`, `selects`, `order_by` (validated), `page`, `rows`/`limit` (100/1000), `et.List`. Elvis takes root `search` only as catalog's object `{value, fields}` (each word an ILIKE over the concatenated fields, ANDed after the wheres; added 2026-11-17, F-15), not as jdb's plain string nor as an operator; it lacks `isNull`, `notNull` (and, like jdb, `notIn`/`between`); it wraps the `wheres` in parentheses when any is `or`, turns several operators on one column into separate `AND` conditions, ignores unknown or hidden columns in `wheres`, errors on unknown/hidden `selects`, and its variadic argument is fixed `wheres ...*Where` (jdb: `rollups ...*Rollup`). README › Consultas en JSON has the table.

## Environment variables

| Variable | Default | Purpose |
|---|---|---|
| `DB_NAME` | `jdb` | Database name |
| `DB_DRIVER` | `postgres` (in `jdb.Load`/`LoadTo`) | Driver to load: `postgres`, `sqlite` or `oracle` (blank-import the driver package) |
| `DB_HOST` | `localhost` | DB host |
| `DB_PORT` | `5432` | DB port |
| `DB_USER` | `admin` | DB username |
| `DB_PASSWORD` | `admin` | DB password |
| `APP_NAME` | `jdb` | Application name (used in PG connection string) |
| `DEBUG` | `false` | Enable debug logging (prints generated SQL) |
| `DB_VERSION` | `13` | PostgreSQL server version |
| `DB_RECORD_LIMIT` | `1000` | Intended max rows for `From()` (currently ineffective, see defects) |
| `USE_CORE` | `true` | Sets `ConnectParams.UseCore` in every driver's `init()`: `jdb.Load()` creates the `core` schema models. `false` skips it (`Save`/`Load` stay no-ops either way, see defects) |
| `SQLITE_PATH` | `<DB_NAME>.db` | SQLite file path (`:memory:` for an in-memory database) |
| `ORA_DB_HOST`, `ORA_DB_PORT` (`1521`), `ORA_DB_USER`, `ORA_DB_PASSWORD`, `ORA_DB_SERVICE_NAME_ORACLE`, `ORA_DB_SSL_ORACLE`, `ORA_DB_SSL_VERIFY_ORACLE`, `ORA_VERSION` (`19`) | — | Oracle connection |

(`NODE_ID` was listed previously; nothing in the code reads it any more.)

<!-- elvis:agents-guide:start devel -->
## Marco de trabajo para agentes: elvis devel

Bloque generado por `go run github.com/celsiainternet/elvis/cmd/install`. No lo edites: se reemplaza al volver a ejecutarlo. Las guías están en `.claude/guides/elvis/` y tienen prioridad sobre lo que recuerdes de la librería; las reglas propias de este proyecto, fuera de este bloque, tienen prioridad sobre las guías.

@.claude/guides/elvis/MARCO.md
@.claude/guides/elvis/ELVIS.md
@.claude/guides/elvis/REVISION.md
<!-- elvis:agents-guide:end -->
