# Verifying databricks/driver

`databricks/driver` was verified against a scratch Databricks workspace on
2026-11-17. This file records how: the account and warehouse pinned, the tests
recorded in order, the tape harness at the SDK's HTTP seam, and the parity
harness that holds this package to Bytebase's driver.

The recordings and the parity run are real. The live tests passed on the
workspace, the tapes replay with no credentials, two consecutive recordings
wrote byte-identical tapes, and the parity harness agreed with Bytebase's driver
on the sync, the instance, queries and Execute. One difference is deliberate:
the workspace states a materialized view's own `SHOW CREATE TABLE`, and
Bytebase's rendered `DESC FORMATTED` shape is not a statement the workspace
accepts. Nothing in this record runs in CI. Databricks is an account service:
omni cannot start a workspace, SQL warehouse or Unity Catalog in a container,
and no PostgreSQL or Hive stand-in answers the Unity Catalog or Statement
Execution APIs.

## What is here, and what is missing

| capability | state |
| --- | --- |
| `SyncInstance` (SQL version, catalog names) | verified on the pinned workspace |
| `SyncDatabase` (schemas; managed and Iceberg tables, shallow clones, external tables; views and metric views; materialized views and streaming tables; functions in SQL and Python, and procedures) | verified on the pinned workspace on 2026-12-30, but for external tables, which need a storage location, and a Python function's `ENVIRONMENT`, whose packages the workspace cannot download; a foreign table is skipped |
| a table's row count and size | verified on the pinned workspace on 2026-12-30: the listing states them, some seconds after a write, so a sync asks nothing more. External tables and materialized views have no field for them |
| `Session.Query` (types, NULL, limit, explain, `MaxResultBytes`) | verified on the pinned workspace |
| a result over 25 MiB (`EXTERNAL_LINKS`) | verified on the pinned workspace on 2026-12-17: 40,000 rows in two chunks of 25 MB and 15 MB, with 30 MiB of live heap added |
| `Execute` (statement by statement; in one session where a statement sets something for the next) | verified on the pinned workspace on 2026-12-30 |
| `Dump` (`databricks/deparse`, from the synced metadata) | verified on the pinned workspace on 2026-12-30: `TestDumpRestores` drops what it dumped and restores it |
| tapes (`testdata/tapes`) | twelve, recorded from the pinned workspace (`TestCountAffectedRows`, `TestDefinitionsMatchTheServer`, `TestDumpRestores`, `TestExecuteInOneSession`, `TestQuery`, `TestSyncRowCount` and `TestQueryStreamOverInlineLimit` on 2026-12-30); replay without credentials |
| sync goldens (`testdata/sync`) | `workspace.json`, compared with `proto.Equal` |
| `driver` row in `databricks/testdata/pins.tsv` | workspace host, SQL release, warehouse ID and catalog |
| live tests (`live_test.go`) | run against the workspace; skip without `DATABRICKS_DSN` |
| recorded tests (`tape_test.go`) | `TestSyncInstance`, `TestQuery`, `TestExecute`, `TestExecuteInOneSession`, `TestDefinitionsMatchTheServer`, `TestDumpRestores`, `TestSyncRowCount`, `TestPing` |
| `databricks/catalog` | **does not exist**: the sync stores the fields that define each object, and `databricks/deparse` writes and orders their statements |

The unit tests that do run cover the SDK configuration, the splitter, statement
classification, the value conversions, the sync conversions and order, and the
dump's pure helpers.

## Step 1 — the account and warehouse

Pin one dedicated, scratch-only workspace. The tests create a schema and a
table, `Execute` writes, and `TestDumpRestores` drops schemas, so it
must be a workspace whose contents nobody else depends on.

The account must provide:

- a workspace URL, such as `https://dbc-00000000-0000.cloud.databricks.com`;
- a personal access token for a user or service principal that may read Unity
  Catalog (`USE CATALOG`, `USE SCHEMA`, `SELECT`), list catalogs, schemas and
  tables, and create and drop a scratch schema and managed table in the
  configured catalog;
- one SQL warehouse the token may run statements on, and its ID;
- one catalog to sync and dump. A catalog with a managed table, a view and
  (where the workspace supports it) a materialized view is enough. An external
  table needs a cloud storage location the token can read and is optional.

Do not use a production workspace: the tests create and drop objects.

The DSN is one variable because every live test needs all four values. The token
is in the query string, so keep it out of shell history:

```bash
export DATABRICKS_DSN='databricks://dbc-00000000-0000.cloud.databricks.com?token=<personal-access-token>&warehouse_id=<warehouse-id>&catalog=<catalog>'
```

`databricks/driver.live_test.go` parses `databricks://` and `https://` hosts,
`warehouse_id` (or `warehouseId`) and `catalog`. `Open` reads the token from
`driver.Config.Password`, the warehouse from `Options.WarehouseID` and the
catalog from `Config.Database`; nothing reads the environment in production.

Record what the workspace answers, because that is the pin:

```bash
# Ask the SQL Editor, a SQL client or the SDK; the driver records the same
# answer through TestLiveSyncInstance.
SELECT VERSION();
```

Write the two words the server answers into the pin row in Step 3. The SQL
release is the first word, which is the version `SyncInstance` keeps. The
workspace answered `4.2.0 0000000000000000000000000000000000000000`.

## Step 2 — the fixtures

Nothing is loaded beforehand and nothing is left behind. `TestDumpRestores`
creates the schemas of `testdata/dump/corpus.sql`, `omni_dump` and
`omni_dump_z`, and drops them; `TestExecute` does the same with
`omni_driver_probe`, `TestExecuteInOneSession` with `omni_session` and
`TestDefinitionsMatchTheServer` with `omni_definitions`, and
`TestCountAffectedRows` with `omni_changes`. The workspace must support materialized views.

The corpora reach every kind the sync keeps but an external table, which needs
a `LOCATION` under cloud storage: `sync_test.go` covers it, and the skipped
foreign table, on a fake workspace.

A warehouse is charged while it runs. Stop it when the recording is done, and
check that no `omni_*` schema is left:

```bash
curl -X POST -H "Authorization: Bearer $DATABRICKS_TOKEN" "$DATABRICKS_HOST/api/2.0/sql/warehouses/<warehouse-id>/stop" -d '{}'
```

A workspace that has been idle can refuse to start compute with
`DENY_NEW_AND_EXISTING_RESOURCES`, reason `INACTIVE`. Signing in to its web
console and starting the warehouse there wakes it.

## Step 3 — the pin row

`databricks/testdata/pins.tsv` holds:

```
# columns: role, image, digest, source tag
driver	dbc-3c689f3f-f754.cloud.databricks.com	sha256:21c3596967a931ba19b528877357d45cb7c2ea34abc68315d0c4ca7907d9f408	4.2.0 warehouse_id=45847ad2fbd0b316 catalog=workspace
```

There is no image to pin, so `image` holds the workspace host, `digest` the
SHA-256 of the whole `SELECT VERSION()` answer, and the source tag names the
SQL release, warehouse and catalog. The token is never part of a pin.

## Step 4 — the tape harness

The driver talks HTTP through the Databricks SDK, so the tape sits at the SDK's
HTTP transport, not at a database/sql connection.
`databricks/internal/testcontainer` holds it:

- a `RoundTripper` records one request (method, route and body) and one answer
  (status, content type, body). `tape.OpenRaw` is the shape other SDK-backed
  engines use; the encoding is HTTP request/answer, not database/sql.
- `Open(t)` returns a `*databricks.WorkspaceClient` whose
  `Config.HTTPTransport` is the tape. The driver tests construct
  `&Driver{client: testcontainer.Open(t), warehouseID: testcontainer.WarehouseID,
  catalog: testcontainer.Catalog}` directly, so a replay needs no environment.
- a recording reads `DATABRICKS_HOST` and `DATABRICKS_TOKEN`, refuses a host
  other than the pin's, and never records the Authorization header.
- `main_test.go` runs `tape.Main`.
- `container_test.go` covers the encoding, the narrowing, the statement-ID
  stand-in and the pin constants.

The request/answer tape must narrow what the service makes up:

- `statement_id` is random and names a later poll; replace it with a numbered
  stand-in and keep the poll's path consistent with the stand-in.
- How often a running statement is asked about varies; the recording side waits,
  and the tape holds the statement's end only.
- `created_at`, timings and `warehouse` state move between runs; keep only what
  the driver reads, or replace them with stable values.
- `result.data_array` chunk indexes, `next_chunk_index`,
  `next_chunk_internal_link` and `total_*_count` move with the chunking; keep
  every chunk and its next index, because the driver follows the continuation
  until the result ends or `MaxResultBytes` stops it.
- A table's properties hold what the service writes for itself (IDs, when it last
  changed, every setting of the session that wrote a view); `madeUpProperties`
  drops them. `SHOW TABLE EXTENDED` states a table's owner and storage; keep its
  constraints only. A recording fails on an answer that holds a storage path.
- `session_id` is random, like `statement_id`.
- A plan's expression IDs (`n#20318`) move between runs; the harness replaces
  them with `#0`.
- A presigned URL is a credential. The harness replaces each `external_link`
  with a numbered stand-in under `storage.invalid` before the driver or the tape
  sees it, drops `http_headers`, and sends the real ones from the live side
  only. The download's body is held compressed.
- Listing order is not stable. The driver sorts catalogs, schemas, tables,
  columns and dependencies; a replay must not depend on the service's order.

## Step 5 — record, in this order

The reads first, then the writes, then the sync and its dump.

| order | test | what it records |
| --- | --- | --- |
| 1 | `TestSyncInstance` | `SELECT VERSION()` and the catalog names |
| 2 | `TestQuery` | statement classification, every value kind, NULL versus empty STRING, the row limit, the EXPLAIN text, `MaxResultBytes`, a zero-row query, a result across two chunks, a failing statement |
| 3 | `TestExecute` | `CREATE SCHEMA`, `CREATE TABLE`, `INSERT`, each committing itself, and the drop in cleanup |
| 4 | `TestExecuteInOneSession` | a script whose statements use the schema, the variable and the temporary view set before them |
| 5 | `TestDefinitionsMatchTheServer` | `testdata/definitions/corpus.sql`, its listing, and `SHOW CREATE TABLE` of each object |
| 6 | `TestDumpRestores` | the listings, the constraints, the metadata they build, the dump, and the same after a restore. It lists the whole catalog, so record it while no other test runs |
| 7 | `TestPing` | `Workspace.ListAll` as the connectivity check |
| 8 | `TestCountAffectedRows` | the estimate of each kind of DML, then the rows each changes; a plan keeps its logical steps |
| 9 | `TestSyncRowCount` | the listing of a table that `ANALYZE TABLE` counted |

The live tests `TestLive*` remain for
a direct run against `DATABRICKS_DSN`. The recordings were made one test at a
time so a failure was attributable, then the compiled test binary ran twice
from the package directory and the tapes hashed identically.

```bash
export DATABRICKS_DSN='databricks://...'
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestSyncInstance$' -count=1 -v
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestQuery$' -count=1 -v
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestExecute$' -count=1 -v
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestExecuteInOneSession$' -count=1 -v
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestDefinitionsMatchTheServer$' -count=1 -v
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestDumpRestores$' -count=1 -v -update
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestPing$' -count=1 -v
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/driver/ -run '^TestCountAffectedRows$' -count=1 -v
```

Then record everything twice and require byte-identical tapes, but for the two
named below. Two runs of one
compiled test binary are deterministic; two `go test` runs are byte-identical in
the tapes but not in a protojson golden, so compare the sync goldens as protos:

```bash
go test -c -o /tmp/databricks-driver.test ./databricks/driver/
(cd databricks/driver && OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" /tmp/databricks-driver.test -test.count=1)
sha256sum databricks/driver/testdata/tapes/*.tape > /tmp/databricks-tapes.a
(cd databricks/driver && OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" /tmp/databricks-driver.test -test.count=1)
sha256sum databricks/driver/testdata/tapes/*.tape | diff /tmp/databricks-tapes.a -
```

Two tapes can differ through the service: it turns table features on for some of
the tables it creates (`databricks.internal.autoUpgrades`), so
`TestDefinitionsMatchTheServer` and `TestDumpRestores` may state other
`delta.*` properties or `CLUSTER BY AUTO` the second time. Compare their
requests, and record `TestDumpRestores` with `-update`.

Any other tape that is not reproducible is a nondeterminism in what the test sends or
reads. The usual causes: a listing without a sort (the service's order becomes
the tape's order), a map iterated into a statement, a made-up statement ID or
timestamp, and a result chunk boundary. Fix the driver, never the tape.

## Step 6 — the sync goldens

`TestDumpRestores -update` writes `databricks/driver/testdata/sync/<catalog>.json`,
the protojson of `SyncDatabase`'s output, compared as a proto rather than
byte-for-byte because protojson spacing moves between builds, and
`databricks/driver/testdata/dump/<catalog>.sql`, its dump. `SyncInstance`'s
database list is catalog names only, so it needs no golden.

## Step 7 — the dump

`SyncDatabase` stores what defines each object in fields
(`DatabricksTableMetadata`, `DatabricksColumnMetadata`), and a view's query as its
definition. `databricks/deparse` writes the statements from those, in an order that
restores. The dump itself asks the server nothing. A routine alone is stored as its
whole statement.

`SHOW CREATE TABLE` takes one statement for one object, so a sync that ran it for
each would take some 12 minutes for 10,000 tables, eight at a time. A listing
states nearly all of it for a whole page of a schema, so
`databricks/driver/definition.go` reads the fields from that. What a listing does
not state, `databricks/driver/layout.go` reads out of `SHOW CREATE TABLE`, whose
text the sync then drops. A clause it does not know is a warning in the sync's log,
an object without `databricks`, and an error of the dump that names the object. What
a sync sends:

| what | requests |
| --- | --- |
| catalogs, schemas | one for each page |
| tables, their row counts and sizes, views, and their columns | one for each page of a schema |
| which tables have a primary or foreign key | one statement (`information_schema.table_constraints`) |
| those keys, with RELY and TIMESERIES | one `SHOW TABLE EXTENDED` for 200 such tables of a schema |
| a materialized view or a streaming table | one `SHOW CREATE TABLE` each: no listing states its `CLUSTER BY` |
| an external table that is not Delta | one `SHOW CREATE TABLE` each: the pinned workspace has no storage location to compare a rendering on |
| functions and procedures | one for each page of a schema |
| their parameters, and the names of the system's functions | two statements, in a catalog that has any function |
| a function with a `STRUCT` parameter or column | one request each, which starts no warehouse: `information_schema` does not quote a field's name |

97 objects in seven schemas, seven of them materialized views and streaming
tables, took 20 requests and 3.4 seconds.
`TestSyncDatabaseAsksNothingForEachTable` holds the count, and
`TestDefinitionsMatchTheServer` the statements.

What the recordings settled:

- The dump is one catalog: `CREATE CATALOG`, `CREATE SCHEMA` for every schema but
  `default`, then tables, functions, procedures and views, each after
  what it needs, and the foreign keys after the last table. The `system` catalog and each `information_schema` have no
  statements.
- A foreign key is stated inside its table's `CREATE TABLE`, which can name a
  table not created yet, so the dump adds it with an `ALTER TABLE`.
- A CHECK constraint is stated as a `delta.constraints` table property, and a
  `CREATE TABLE` with it restores the constraint.
- A view's query is stated as it was written. Its listing names the catalog and
  schema the query resolves in, so the sync completes the names in it, and reads
  from them what the view depends on.
- The server has no statement that states a function's `CREATE`, so
  `databricks/driver/routine.go` writes it, and `TestDumpRestores` holds a
  restored function to its source.
- The body of a function, and of a procedure that runs as its definer, resolves
  in the session that created it, so the sync completes its names as it does a
  view's. A procedure that runs as its invoker resolves them in the caller's
  session, so its body stays as written.
- A function's name alone reaches one of the system's functions first, so it is
  completed only where `SHOW SYSTEM FUNCTIONS` does not have it. `CALL` runs none
  of those, so it takes no such check.
- A scalar function's body that is a query is stated inside parentheses of the
  service's own. The sync takes them off, or each restore would add a pair.
- A dollar quote's tag takes letters only: `$a1$` is a syntax error.
- The service has no `SHOW CREATE TABLE` for a managed Iceberg table, and states
  a shallow clone's with the storage path of the service's own copy, which no
  other table can take. The sync keeps neither.
- `SHOW CREATE TABLE` leaves out a materialized view's `REFRESH POLICY` and
  `DEFAULT COLLATION`, which its listing states, so the sync reads them there.
- It states no query of a streaming table that `FLOW` fills, nor does the listing:
  a dump refuses one.
- The service chooses table features and `CLUSTER BY AUTO` itself, differently
  for two tables of one statement, so `TestDumpRestores` leaves them out when it
  compares the restored tables. It compares the `SHOW CREATE TABLE` of each table
  and view before and after the restore too.

What a restore still loses:

- A materialized view's or a streaming table's record states the schema `default`
  whichever schema it was created from. A name alone in its query is completed
  where one schema of the catalog has an object of that name, and stays as
  written where several do.
- A name alone in a metric view's `source` stays as written.
- A shallow clone restores as a table of its own.
- A function's name alone in a metric view, or in a materialized view or
  streaming table where several schemas have it, stays as written. So does one
  written in a session on another catalog, whose functions the sync does not list.
- A function in Java or Scala, or one with credentials or secrets, has no
  statement: the pinned workspace can create none to read. Nor has one the
  account may only browse. The dump names each in a comment.
- Tags and grants are not in `SHOW CREATE TABLE`.

## Step 8 — the parity harness

The gate that a tape cannot be: Bytebase's driver and this one, on the same
workspace, compared cell by cell. It lives in a throwaway Bytebase worktree and
is never committed.

Start a worktree of the omni branch this file landed on, and a scratch Bytebase
worktree beside it (never the shared checkout):

```bash
git -C <omni repo root> worktree add ~/omni-worktrees/databricks-verify -b databricks-verify origin/databricks-prep
git -C <bytebase repo root> worktree add ~/bb-worktrees/databricks-parity -b databricks-parity origin/main
cd ~/bb-worktrees/databricks-parity
go mod edit -replace github.com/bytebase/omni=$HOME/omni-worktrees/databricks-verify
go mod tidy
```

Records happen in `~/omni-worktrees/databricks-verify`; the parity harness is
`backend/plugin/db/databricks/parity_omni_test.go` in
`~/bb-worktrees/databricks-parity`, and neither worktree is committed. Remove
both when the recording lands.

Add `backend/plugin/db/databricks/parity_omni_test.go` (package `databricks_test`,
skipping without `DATABRICKS_DSN`) and compare:

| Bytebase | omni | comparison |
| --- | --- | --- |
| `(&Driver{}).Open(ctx, storepb.Engine_DATABRICKS, db.ConnectionConfig{DataSource: &storepb.DataSource{Host: ..., AuthenticationPrivateKey: token, WarehouseId: ...}, ConnectionContext: db.ConnectionContext{DatabaseName: catalog}})` | `databricksdriver.Open(ctx, driver.Config{Host: ..., Password: token, Database: catalog, Params: map[string]string{"warehouseId": warehouseID}})` | both open, neither reaches the service |
| `SyncDBSchema(ctx)` | `SyncDatabase(ctx)` | same `*metadatapb.DatabaseSchemaMetadata`, `proto.Equal` |
| `SyncInstance(ctx)` | `SyncInstance(ctx)` | version text; catalog names and order. Bytebase's `Databases` carry schemas and tables, omni's carry names only: compare names, and record the difference rather than "fixing" it |
| `QueryConn(ctx, conn, sql, queryContext)` | `Session.Query(ctx, sql, queryOptions)` | one result per statement; column names and `TypeName`s; each cell's kind and value; `AffectedRows`; the statement text; the error's text. Bytebase drops a zero-row query's result, omni keeps its columns |
| `Execute(ctx, script, executeOptions)` | `Execute(ctx, script, executeOptions)` | total affected rows (both 0), and Bytebase's `TaskRunLog` sequence against a recording `driver.ExecuteLogger` |
| `Dump(ctx, writer)` | `Dump(ctx, writer, metadata)` | the statements of the one catalog, as a set: Bytebase wrote every catalog and iterates maps |

Then mutation-check the harness, which is the only proof it can fail. Apply each
mutation in the omni worktree, run the parity test, and require a failure; then
`git checkout -- databricks/`:

1. read a null cell as an empty string in `toValue`;
2. read a `LONG` as `Int32` in `toValue`;
3. classify `INSERT` as returning rows in `classifyStatement`;
4. prepend `EXPLAIN FORMATTED` to a statement that already starts with
   `EXPLAIN`;
5. drop the `MaxResultBytes` truncation in `resultFromResponse`;
6. return the whole `SELECT VERSION()` answer from `versionFromResult`.

## Step 9 — what a failure means

- **The service rejects a request this package sends.** The SDK request is
  wrong (catalog, schema, warehouse, statement). Ask the workspace with a SQL
  client and fix `query.go`, `sync.go` or `dump.go`; do not add a retry.
- **The service accepts, the metadata differs from Bytebase's.** Bytebase's
  mapping is what customers see today; record the difference, decide which is
  right against the workspace, and note it in the PR. A change in what a synced
  column, view or materialized view says is a behavior change for every
  Databricks instance.
- **The parity harness and the tape disagree.** The tape holds an answer
  recorded from a corpus that has moved. Re-record; never edit a tape.
- **The live test fails before it sends anything** (a host, a token, a
  warehouse, a catalog). That is the account or the DSN, not the driver.
## Step 10 — after the recording landed

- `docs/engine-test-matrix.md` names the pinned workspace, SQL release, tapes,
  sync golden and parity result.
- The package doc and this file no longer call the driver unverified.
- `AGENTS.md` lists `databricks` among the engines whose tests replay a tape and
  records that its client is HTTP.
- `databricks/testdata/pins.tsv` and `databricks/internal/testcontainer` are in
  the tree.

## Differences from Bytebase's driver, each to confirm on a workspace

The port is close to `backend/plugin/db/databricks` and diverges where the
contract or determinism requires it. Every one is a decision the recording
settles.

| difference | why |
| --- | --- |
| `SyncInstance` returns catalog names only | the contract says databases without schemas; Bytebase walked every schema and table of every catalog to produce a list the caller only uses for names |
| listings are sorted | Bytebase iterated maps, so its metadata and dump order changed between runs; a tape and a golden need one order |
| `QueryOptions.Schema` is sent with each statement | the SQL Statement Execution API takes a schema per request; Bytebase sent only the catalog |
| a NULL STRING is NULL, an empty BINARY is not, and a BINARY is its bytes | the SDK reads a null cell as an empty string and Bytebase kept the base64 the API states |
| a column's type is its SQL text, `DECIMAL(12,2)` or `BIGINT` | Bytebase kept the API's name, `DECIMAL` or `LONG` |
| Iceberg tables, shallow clones, metric views and streaming tables are synced | an Iceberg table failed Bytebase's sync, and the others were left out |
| a script that sets a schema, a setting, a variable or a transaction runs in one session | the API runs each statement in a session of its own, so `USE` changed nothing for the next one |
| a statement is waited for as long as the caller does, and canceled when the caller leaves | the SDK stops waiting after 20 minutes and leaves the statement running |
| a zero-row query keeps its columns | Bytebase dropped the result when `DataArray` was empty, losing the column list; the contract keeps the result set |
| `QueryOptions.MaxResultBytes` stops reading | Bytebase had no cap; the contract asks for one, counted while the rows are read |
| `QueryOptions.Explain` is `EXPLAIN FORMATTED` and leaves an existing plan alone | Databricks' plan is Spark's FORMATTED tree; Bytebase's standard rewrite also avoided planning a plan |
| a result over 25 MiB runs the statement again with `EXTERNAL_LINKS`, if it only reads | Bytebase asked `INLINE` only, so the statement failed |
| `Execute` returns the server's affected rows and logs each command | the API states a write's count in a `num_affected_rows` result column; Bytebase read no count and returned 0 |
| `Dump` sorts and quotes identifiers | Bytebase's map iteration and raw interpolation were not stable; the workspace accepted the quoted form |
| a materialized view is what the server's `SHOW CREATE TABLE` states, in fields, the names in its query completed | the workspace states the query and columns; Bytebase's `DESC FORMATTED` rendering had no `AS SELECT` and was not restorable |
| a 404 joins `driver.ErrNotFound` | Bytebase returned a plain error; the contract gives callers a not-found marker |
| `Config.Dial` and `Config.TLS` reach the SDK's HTTP transport | Bytebase had no caller dialer or per-host TLS; the contract does |

## What the service itself limits

- `JSON_ARRAY`, the format of every answer, states a `TIMESTAMP` to the
  millisecond.
- The session endpoint, `/api/2.0/sql/sessions`, is not in the API's reference.
  Databricks' own connectors use it, and `Execute` only where a script needs it:
  it fails, having run nothing, where no session opens.
- On 2026-12-30 the pinned workspace accepted `BEGIN TRANSACTION` in a session and
  refused every statement after it, `SELECT 1` too, with
  `TRANSACTION_ROLLBACK_REQUIRED_AFTER_ABORT`. A script with one fails there and
  writes nothing. `BEGIN ATOMIC ... END` works.

## Result

This records 2026-11-17, when the dump asked the server and the tapes were six.
`TestDumpRestores` has since replaced `TestDump` and `TestSyncDatabase`.

The six live tests passed against the scratch workspace (`SELECT VERSION()`
answered `4.2.0`), the six tapes replay without credentials, two consecutive
recordings wrote the same bytes, and `TestSyncDatabase` compares the synced
catalog with `testdata/sync/workspace.json`. The recordings cover a result the
service splits into two chunks. The parity harness passed on the sync, the
instance, queries, `Execute` and the dump statements; it records Bytebase's
materialized-view and unqualified-view differences above. Five mutations of the
driver made the parity harness fail (`toValue`'s NULLs, a `LONG` read as
`Int32`, explaining a plan twice, dropping the result cap, and returning the
whole version text). The sixth, classifying `INSERT` as returning rows, is not
observable on this workspace because the service states `num_affected_rows`
columns for an `INSERT`; the package's `TestClassifyStatement` is what fails
under it.

Re-verified against the same workspace on 2026-11-17, after the fixes merged:
the six tapes replay with no credentials, all six live tests pass,
`SELECT VERSION()` still answers `4.2.0 0000000000000000000000000000000000000000`,
and a materialized view's `SHOW CREATE TABLE` still states the stored query and
replays. That run corrected one claim above: every write states
`num_affected_rows`, and `testdata/tapes/TestExecute.tape` already held a `2`
for its `INSERT`, so `Execute` now sums the count instead of returning 0. No
tape was re-recorded.
