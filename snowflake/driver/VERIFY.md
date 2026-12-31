# Verifying snowflake/driver

`snowflake/driver` was recorded from a scratch account on 2026-12-17 and again on
2026-12-29. This file says what that found, what is still unverified, and how to
record again.

Snowflake has no image omni can start, so CI replays tapes and reaches no account.

## What the recording found (2026-12-17)

Recorded on `Snowflake 10.44.101` through a key-pair login, the first time the
package asked an account.

- **A streamed result's memory grew with its rows.** gosnowflake decodes ten
  result chunks ahead of the reader, and Snowflake makes later chunks larger: 6
  million short rows held 1 GiB. The driver now asks for one chunk ahead
  (`CLIENT_PREFETCH_THREADS`) of at most 48 MB (`CLIENT_RESULT_CHUNK_SIZE`), which
  held 98 MiB for 6 million rows and 112 MiB for 20 million, at the same speed.
- **A query that returns a `VECTOR` column fails** with `decoding arrow chunk:
  unsupported data type`. The client cannot decode one, in v2.3.0 or v2.4.1.
- **`Execute` has no current schema.** A login that names a database and no schema
  leaves `CURRENT_SCHEMA()` NULL, so `CREATE TABLE t` fails with `090106`.
  Bytebase's driver behaved the same; `Session.Query` runs `USE SCHEMA` first.
- An interval reads as its count of months (`INTERVAL '1-2' YEAR TO MONTH` is
  `14`), and a `GEOGRAPHY` as GeoJSON under the type name `OBJECT`.

## What the recording found (2026-12-29)

Recorded on `Snowflake 10.44.109`, Standard Edition, when the dump began to render
the synced metadata.

- **`GET_DDL` is no source for a dump.** It states no stage. It leaves out a table's
  `DATA_RETENTION_TIME_IN_DAYS`, `CHANGE_TRACKING` and `ENABLE_SCHEMA_EVOLUTION`, a
  schema's `DEFAULT_DDL_COLLATION`, the comment of a sequence and a stream, the
  schema of a stream's source, and the tags of a function, a procedure and an
  external table. It writes an index and a structured type's keys without the quotes
  they need. One packages policy makes `GET_DDL('DATABASE')` fail for the whole
  database (`000003`). So the sync reads each object's parts, and `GET_DDL` only
  where nothing else states them.
- **`SHOW COLUMNS` is the one exact statement of a type.** `DATA_TYPE_ALIAS` is in
  upper case, names included, and NULL for a table created from a query; `DESCRIBE`
  does not quote a structured type's keys. `INFORMATION_SCHEMA.COLUMNS` has no column
  for the length of a `BINARY`.
- **`DESCRIBE STAGE` writes the lists `('a, b')` and `('a', 'b')` alike**, and `('')`
  as `()`. `DESCRIBE AS RESOURCE STAGE` states them as JSON.
- **A CTE hides a table of its name from its own query too**: `WITH Z AS (SELECT *
  FROM Z)` is refused as an invalid recursion (`001100`).
- **The server checks a SQL function's body when it creates the function**, so each
  overload must follow the ones it calls. It picks the overload whose types the call
  passes exactly, a parameter hides a column of its name, and every number literal is
  a `NUMBER`.
- **`CHECK_CONSTRAINTS` lists the checks of a dropped database** of the same name
  beside the live ones, so the sync takes a table's checks from `GET_DDL`.
- **`COLUMN_DEFAULT` names a sequence without quotes**, so the dump finds it among the
  synced sequences.
- **Tags are read one object at a time**: `TAG_REFERENCES` takes a constant name and
  costs 0.4 s for each, in one query or in many. The sync skips it in an account
  without tags.
- **`ALTER DATABASE SET TAG` needs the database's name**, where `SET COMMENT` does
  not, so the dump runs it in a block that reads `CURRENT_DATABASE()`.
- **Snowflake itself drops a foreign key written `ON DELETE CASCADE`**: neither
  `SHOW IMPORTED KEYS` nor `GET_DDL` states it.
- **A streamlit's own statement does not run** until the app's files are in the
  stage it names (`092825 Missing MAIN_FILE`), nor when its `main_file` starts with
  a slash (`092843`). The dump keeps the statement; the corpus holds no streamlit.
- **A secure view the role does not own** has a NULL `VIEW_DEFINITION`, though the
  role can select from it. The dump holds a comment in its place.
- `SHOW MATERIALIZED VIEWS` fails on Standard Edition (`0A000`), and
  `SHOW JOIN POLICIES` and `SHOW PRIVACY POLICIES` do not parse there (`42000`). The
  sync reads both as none.

As an oracle, `GET_DDL('DATABASE')` was compared for the source and the restored
database, without the packages policy. They differed only in the length of a
`BINARY`, since fixed, and in the order of unnamed unique keys.

Not verified, because the account refuses them or they bill: masking, row access,
aggregation, projection, join and privacy policies and where they are set,
tag propagation, an SNS topic of a pipe or a stage, materialized views, data metric
functions, notebooks and Cortex search services.
Not verified since the sync reads each object's parts, because only ACCOUNTADMIN can
create it: a database another role owns.

## What the recording found (2026-12-30)

Recorded on `Snowflake 10.44.109`, Standard Edition, when the sync stopped keeping the
statement of a table and a view.

- **Only `GET_DDL` states some clauses**: the location, format and partitions of an
  external table, the partitions, volume and catalog of an Iceberg table, and the
  refresh settings and query of a dynamic or interactive table. The sync parses the
  statement, keeps each clause in the table's `clauses`, `partition_by` and `query`,
  and drops the text. A table with a clause that no field holds is stored without
  clauses, and a dump writes a comment in its place.
- **`GET_DDL` does not always run**, in an external, Iceberg or interactive table: it
  leaves the columns a foreign key references and the keys of an `OBJECT` without
  quotes, and leaves out a `NOT NULL` within a type. The sync writes them from `SHOW`
  before it parses.
- **Only `GET_DDL` states an Iceberg column's type**: the catalog calls an `INT`
  `NUMBER(10,0)`, which creates a decimal that no `INT` key can reference.
- **`GET_DDL` leaves out what a dynamic table declares**: the types of its columns,
  `NOT NULL`, its primary key and `REQUIRE USER`. `SHOW DYNAMIC TABLES` and `SHOW
  INTERACTIVE TABLES` state the author's own statement as `text`, so the sync takes
  the typed columns and `REQUIRE USER` from there. A `CREATE` with a query refuses a
  key (`001191`), so the dump adds one with `ALTER TABLE`.
- **`ALTER TABLE` does not alter an Iceberg table** (`091367`) unless it is a dynamic
  one, and adds no key to an interactive table (`010406`).
- **Neither `GET_DDL` nor `SHOW TABLES` states an Iceberg table's
  `STORAGE_SERIALIZATION_POLICY`** or its other parameters. `SHOW PARAMETERS` does, one
  table at a time, and the sync does not read it.
- **`SHOW TASKS` leaves out a task's parameters**, its tags and what it finalizes, so
  the sync takes those clauses and the body from `GET_DDL` and drops the text.
  `SHOW STREAMS` states all that `GET_DDL` does of a stream, whose
  `SHOW_INITIAL_ROWS` and `AT` nothing states.
- **Snowflake derives a key for a dynamic table** from its `GROUP BY`. `SHOW UNIQUE KEYS`
  lists it as `SYS_CONSTRAINT_DERIVED_PK`, and the statement that adds it is refused
  (`001455`), so the sync leaves it out.
- **`SHOW USER PROCEDURES` marks an `OUT` argument**, `P(NUMBER, OUT VARCHAR)`, but
  `GET_DDL` finds the procedure by the types alone.

Not verified: an Iceberg table of an external catalog, which the sync takes to be one
whose `GET_DDL` states no columns; `EXECUTE AS USER`, which the account refused
(`003001`); and an external table that an SNS topic refreshes.

### A database of 10,300 tables

Measured on the same account, each table with a primary and a unique key.

- **`SHOW` caps an answer in its own way for each kind.** `SHOW TABLES` answered all
  10,300 rows, `SHOW COLUMNS` the columns of 10,000 tables, and `SHOW PRIMARY KEYS`
  10,000 key columns, without a word on what was left out. `LIMIT` above 10,000 is an
  error (`090154`).
- **`LIMIT n FROM 'name'` pages some kinds only.** `FROM` starts after the name for
  tables, views and contacts and at the name for streams. Tags, functions, stages, file
  formats and types ignore it, and the keys refuse it.
- **The keys are the slowest part**: `SHOW PRIMARY KEYS` takes 6 ms for each table in
  the schema or database, with a key or without, and 0.1 s for one table alone.
- **`GET_DDL` of a schema is no faster than of each table**: 23 to 39 ms a table.
- **`TAG_REFERENCES_ALL_COLUMNS` costs 0.13 s a table**, so tags alone passed the 15
  minutes Bytebase gives a sync at 7,000 tables.
- **`ACCOUNT_USAGE.TAG_REFERENCES` listed no tag of a column** three hours after it was
  set, though its page documents them. Those of tables and views came within two hours,
  all with the domain `TABLE`.
- Eight requests at a time answered about 60 tables in a second.

## What is here, and what is missing

| capability | state |
| --- | --- |
| `SyncDatabase` (every kind a dump holds) | recorded, with a golden in `testdata/sync` |
| `Session.Query` (value kinds, limit, explain, streaming) | recorded |
| `Execute` (one transaction, its rollback) | recorded |
| `Dump` (the synced metadata) | restored into a database of another name, with a golden in `testdata/dump` |
| `SyncInstance` (version, databases, users) | passes live (`TestLiveSyncInstance`); **no tape**, because the answer names the account's users |
| an inbound share left out of the database list | **unverified**: it needs a second account |
| `CountAffectedRows` | **not implemented**: Snowflake's `EXPLAIN` states operations and no cardinality, and Bytebase's driver never answered one |

The unit tests that do run cover the client configuration built from a
`driver.Config`, the private key decoder, statement classification,
the value conversions, the clauses a sync writes, and the pure helpers
(the system-schema predicate, `YES`/`NO`, the stream/task vocabularies,
`SHOW TASKS`'s predecessor array).

## Step 1 — the account

Pin one dedicated, scratch-only account. The tests create and drop databases and
`Execute` writes, so it must be an account nobody else uses. Either form works:

- a Snowflake trial (30 days, a credit allowance, Enterprise-equivalent, so
  `ACCOUNT_USAGE`, streams, tasks and shares are all present);
- a dedicated account in an existing organization, with a database of its own.

Record what it answers, because that is what the pin is:

```bash
snowsql -a <account> -u OMNI_RECORD -d OMNI_RECORD -q 'SELECT CURRENT_VERSION(), CURRENT_REGION();'
```

`CURRENT_VERSION()` is what `SyncInstance` reports, and it is the pin's identity:
write the release into the pin row in Step 3.

The account must provide, and a recording fails without them:

**A login.** `OMNI_RECORD`, created with `TYPE = SERVICE` and an
`RSA_PUBLIC_KEY`, and a default warehouse and role. A password login fails where
the account requires MFA, and a programmatic access token fails until the account
has a network policy; a key pair needs neither. A token works as the password of
the DSN. `SHOW TASKS` names the user who created a task, so a recording writes
`OMNI_LOGIN` in place of any login but `OMNI_RECORD`.

`390144 JWT token is invalid` hides its cause. As ACCOUNTADMIN,
`SELECT SYSTEM$GET_LOGIN_FAILURE_DETAILS('<the ID in the error>')` states it.

**Privileges.** A role `OMNI_ROLE` with:

```sql
CREATE WAREHOUSE OMNI_WH WAREHOUSE_SIZE = XSMALL AUTO_SUSPEND = 60;
CREATE DATABASE OMNI_RECORD;
CREATE ROLE OMNI_ROLE;
GRANT USAGE ON WAREHOUSE OMNI_WH TO ROLE OMNI_ROLE;
GRANT OWNERSHIP ON DATABASE OMNI_RECORD TO ROLE OMNI_ROLE;
-- the instance sync reads both these views, and a role without this grant
-- fails SyncInstance the way it failed Bytebase's
GRANT IMPORTED PRIVILEGES ON DATABASE SNOWFLAKE TO ROLE OMNI_ROLE;
-- TestDumpRestores creates its two databases and tags one
GRANT CREATE DATABASE ON ACCOUNT TO ROLE OMNI_ROLE;
GRANT APPLY TAG ON ACCOUNT TO ROLE OMNI_ROLE;
GRANT ROLE OMNI_ROLE TO USER OMNI_RECORD;
ALTER USER OMNI_RECORD SET DEFAULT_ROLE = OMNI_ROLE DEFAULT_WAREHOUSE = OMNI_WH;
```

`GRANT IMPORTED PRIVILEGES ON DATABASE SNOWFLAKE` is what makes
`SNOWFLAKE.ACCOUNT_USAGE.USERS` and `GRANTS_TO_USERS` readable. That view lags
the account by up to an hour, so a user created just now may not be listed, and
a recording taken minutes after provisioning pins a shorter list than the account
holds. Wait an hour after creating the login, or expect the difference and say so
in the PR. `SHOW SHARES` needs no grant on a trial with no shares; an account
with a share that the role cannot see fails `getDatabaseNames`.

**Session parameters left alone.** `TIMEZONE` decides how a `TIMESTAMP_LTZ` cell
renders, and the driver records that rendering. Leave the account's parameter at
its default for the whole recording, and write the release's default into the PR
so a replay reads as the same instant.

One environment variable reaches the account, for these tests and for the judge of
`snowflake/parser`'s `compat.tsv`, which runs no statement and logs in as `PUBLIC`:

```bash
export SNOWFLAKE_DSN='OMNI_RECORD@<account>/OMNI_RECORD?warehouse=OMNI_WH&role=OMNI_ROLE&authenticator=SNOWFLAKE_JWT&privateKey=<PKCS#8 DER in URL-safe base64>'
```

Run the live tests first. They are the cheapest way to learn that the account is
not what Step 1 promised:

```bash
go test ./snowflake/driver/ -run '^TestLive' -count=1 -v
```

They must pass before anything is recorded. A failure here is the
account, not the driver: `SyncInstance` failing names the `ACCOUNT_USAGE` grant,
`Dump` failing names the database, and `Ping` failing is the login, the network
policy or MFA. `TestLiveSyncDatabaseShare` is the sixth: it passes where the
account consumes a share, and skips naming the second account it needs when
`SHOW SHARES` reports none.

## Step 2 — the fixtures

`OMNI_RECORD` can be empty: the query and execute tests create what they need.
`TestDumpRestores` creates two databases of its own, `OMNI_DUMP` and
`Omni restored`, and drops both when it ends. Drop them by hand after a run that
was killed. It fills the first from `testdata/dump/corpus.sql` and the second from
the dump. The tasks and the alert stay
suspended, and the dynamic table has a lag of seven days, so nothing in them bills
on its own.

The inbound-share branch of `getDatabaseNames` is the one path this corpus cannot
reach: it needs a second account that shares a database in, which `SHOW SHARES`
then reports and the sync leaves out. Record it last, on its own, and skip it if
provisioning one is unattractive — say so in the PR that records, rather than
leaving a tape that pretends. `TestLiveSyncDatabaseShare` reads `SHOW SHARES`
itself and skips, naming this provisioning step, when the account consumes no
share.

## Step 3 — the pin row

The `driver` row of `snowflake/testdata/pins.tsv` names the release and the
SHA-256 of `SELECT CURRENT_VERSION()`'s answer. An account of another release is
refused, so move the row and record every tape. The account's name, region and
login are never part of a pin.

## Step 4 — the tape harness

`snowflake/internal/testcontainer` records the `database/sql` calls through
`SNOWFLAKE_DSN`, and fails without it. The login happens below what it records, so
no credential enters a tape; a `*gosnowflake.SnowflakeError` keeps its number, SQL
state and message and leaves out the query ID, which is the account's own for each
run.

## Step 5 — record

| test | what it records |
| --- | --- |
| `TestQuery` | a query, the limit rewrite, a command, a plan and a refused statement |
| `TestQueryValueKinds` | the answer for a value of each type |
| `TestQueryStreamOverBatchSize`, `TestQueryStreamCallbackAbort` | a result of three batches, and a call that stops in the first |
| `TestExecute` | one transaction, and the rollback of a failing script |
| `TestDumpRestores` | the corpus, a sync and a dump of it, the dump's restore, and a sync and a dump of that |

The times and task IDs in what the dump test lists are new in every recording,
which a recording over the committed tape refuses, so remove its tape first. `-update` writes its goldens.

```bash
rm snowflake/driver/testdata/tapes/TestDumpRestores.tape
OMNI_RECORD=1 go test ./snowflake/driver/ -run '^TestDumpRestores$' -count=1 -update
OMNI_RECORD=1 go test ./snowflake/driver/ -run '^Test(Query|Execute)' -count=1 -v
SNOWFLAKE_DSN="$SNOWFLAKE_DSN" go test ./snowflake/driver/ -run '^TestLive' -count=1 -v
```

Then record the query and execute tests twice and require byte-identical tapes:

```bash
go test -c -o /tmp/snowflake-driver.test ./snowflake/driver/
(cd snowflake/driver && OMNI_RECORD=1 SNOWFLAKE_DSN="$SNOWFLAKE_DSN" /tmp/snowflake-driver.test -test.run '^Test(Query|Execute)' -test.count=1)
sha256sum snowflake/driver/testdata/tapes/*.tape > /tmp/snowflake-tapes.a
(cd snowflake/driver && OMNI_RECORD=1 SNOWFLAKE_DSN="$SNOWFLAKE_DSN" /tmp/snowflake-driver.test -test.run '^Test(Query|Execute)' -test.count=1)
sha256sum snowflake/driver/testdata/tapes/*.tape | diff /tmp/snowflake-tapes.a -
```

A tape that is not reproducible is a nondeterminism in what the test sends. The
usual causes, all met before on other engines: a query without `ORDER BY` (the
views answer in whatever order they like), a map iterated into a query, and a
value the account makes up (a query ID, a created-on timestamp, a task ID, a
version string). Two of those are already handled in the driver — the database
list and the grants are ordered — and the stream/task lists are sorted before
they are returned. Fix the driver, never the tape.

Snowflake-specific hazards:

- `SHOW SHARES`, `SHOW STREAMS` and `SHOW TASKS` answer a fixed column order that
  the client does not order; the driver reads them by name, so a tape holds the
  order the account answered and a replay reads the same columns.
- A `TIMESTAMP_LTZ` cell is rendered in the session's `TIMEZONE`, so the tape
  holds that rendering. Do not change the account's parameter between the two
  recordings.

## Step 6 — the goldens

`-update` writes `testdata/sync/OMNI_DUMP.json`, the protojson of the first sync,
compared with `proto.Equal` because protojson's spacing moves between builds, and
`testdata/dump/OMNI_DUMP.sql`, its dump. Read both diffs: a change there is a
change in what a customer sees.

## Step 8 — the parity harness

The gate that a tape cannot be: Bytebase's driver and this one, on the same
account, compared cell by cell. It lives in a throwaway Bytebase worktree and is
never committed.

Start a worktree of the omni branch this file landed on, and a scratch Bytebase
worktree beside it (never the shared checkout):

```bash
git -C <omni repo root> worktree add ~/omni-worktrees/snowflake-verify -b snowflake-verify origin/snowflake-prep
git -C <bytebase repo root> worktree add ~/bb-worktrees/snowflake-parity -b snowflake-parity origin/main
cd ~/bb-worktrees/snowflake-parity
go mod edit -replace github.com/bytebase/omni=$HOME/omni-worktrees/snowflake-verify
go mod tidy
```

Records happen in `~/omni-worktrees/snowflake-verify`; the parity harness is
`backend/plugin/db/snowflake/parity_omni_test.go` in
`~/bb-worktrees/snowflake-parity`, and neither worktree is committed. Remove both
when the recording lands.

Add `backend/plugin/db/snowflake/parity_omni_test.go` (package `snowflake_test`,
skipping without `SNOWFLAKE_DSN`) and compare, for a corpus that repeats the unit
tests' statements plus the sync's objects:

| Bytebase | omni | comparison |
| --- | --- | --- |
| `(&Driver{}).Open(ctx, storepb.Engine_SNOWFLAKE, db.ConnectionConfig{...})` | `snowflakedriver.Open(ctx, driver.Config{...})` | both open, neither reaches the account |
| `SyncDBSchema(ctx)` | `SyncDatabase(ctx)` | same `*metadatapb.DatabaseSchemaMetadata`, `proto.Equal` |
| `SyncInstance(ctx)` | `SyncInstance(ctx)` | version text, the database names **as a set**, role names, and each role's attribute text |
| `QueryConn(ctx, conn, sql, queryContext)` | `Session.Query(ctx, sql, queryOptions)` | one result per statement; column names and `TypeName`s; each cell's **text**; `AffectedRows`; the rewritten `Statement` text; the error's text and number |
| `Execute(ctx, script, executeOptions)` | `Execute(ctx, script, executeOptions)` | total affected rows, and Bytebase's `TaskRunLog` against a recording `driver.ExecuteLogger` |

What is expected to differ, and must not be "fixed" away:

- **Cell kinds.** Bytebase's Snowflake path scans every column into a string
  because its scan table names MySQL's and PostgreSQL's type names (`INT`,
  `BOOL`, `TIMESTAMP`), which gosnowflake never reports (`FIXED`, `BOOLEAN`,
  `TIMESTAMP_NTZ`). This driver reads the names the client reports, so an integer
  is an `Int64`, a boolean a `Bool`, a date a calendar day, a timestamp a
  `Timestamp`/`TimestampTZ` and a `BINARY` bytes. The harness compares each cell's
  *text* — `strconv.FormatInt`, `strconv.FormatBool`, `RFC3339Nano`, the day — and
  a difference in kind is expected. A difference in text is a defect.
- **Execute's log.** Bytebase logs the whole script as one command
  (`TaskRunLog_CommandExecute` with `Range{0, len}`); this driver logs one command
  per statement with its byte offsets. The harness compares the transaction
  control steps and the total affected rows, and compares the command list after
  collapsing Bytebase's single entry.
- **The database order.** This driver sorts the database list; Bytebase reported
  the order the view answered in. Compare as a set, and note that this is the
  difference a tape needs.
- **`CreateDatabase`.** Bytebase's create-database step runs `CREATE DATABASE`
  under the default transaction mode, which is what this driver does. Confirm on
  the day that the `COMMIT` after a `CREATE DATABASE` is accepted (Snowflake
  commits DDL implicitly); if the account refuses it, `Execute` needs the
  creation step outside a transaction, and that is a fix with a recording behind
  it.

Then mutation-check the harness, which is the only proof it can fail. Apply each
mutation in the omni worktree, run the parity test, and require a failure; then
`git checkout -- snowflake/`:

1. read a `FIXED` cell as a `String` even when it declares no scale, so every
   integer becomes text;
2. return `false` from `returnsData` for a `SELECT`, so the statement runs as a
   command and reports no rows;
3. map a `DELTA` stream to `TYPE_UNSPECIFIED`;
4. invert `convertYesNo`, so every column's nullability flips.

Each must fail both the replay and the harness. A mutation that fails only one
means the harness is comparing something narrower than the driver does.

## Step 9 — what a failure means

- **The account rejects a statement this package sends.** A sync or dump query is
  wrong. Ask the account with `snowsql` and fix `sync.go` or `dump.go`; do not add
  a retry.
- **The account accepts, the metadata differs from Bytebase's.** Bytebase's
  mapping is what customers see today; record the difference, decide which is
  right against the account, and note it in the PR. A change in what a synced
  column, stream or task says is a behavior change for every Snowflake instance.
- **The parity harness and the tape disagree.** The tape holds an answer recorded
  from a corpus that has moved. Re-record; never edit a tape.
- **The live test fails before it sends anything** (a login, a network policy, an
  MFA challenge). That is the account, not the driver.
- **`ACCOUNT_USAGE` answers nothing.** The lag, not the driver: wait an hour and
  re-record. A tape recorded inside the lag pins a shorter user list, and the next
  recording will disagree with it.

## Differences from Bytebase's driver, each to confirm on an account

| difference | why |
| --- | --- |
| `Execute` ships one statement per request; Bytebase sent the whole script as one multi-statement request (`MULTI_STATEMENT_COUNT=0`) | the execution log a caller reads is per statement, and the splitter is lexical and never fails; what a multi-statement request does differently with a failing statement is what the recording shows |
| autocommit `Execute` runs the whole script on one connection | a request of its own per statement would borrow a pooled connection each time, so a `USE SCHEMA` or a temporary table would not hold for the statements after it |
| a string literal doubles a backslash | Snowflake reads a backslash as an escape inside a literal, so a name holding one reached `GET_DDL` as another name or did not resolve |
| the sync's `INFORMATION_SCHEMA` path quotes the database once | the template quoted it too, so the query named `""DEMO_DB""` and the first schema read failed |
| a dump renders the synced metadata, and takes the database off each name by its tokens | Bytebase's asked the server and rewrote the text line by line, so it did not restore, and a literal that spelled the database's name came back changed |
| a procedure call is read as a query, and its rows are withheld when the caller masks columns | `CALL` answers a value or a table, which the analysis counts as a statement that returns nothing; a masked caller traces columns, so it must not receive rows it cannot trace |
| a statement omni cannot parse is refused when the caller masks columns | the driver runs such a statement as a query, which is a hint about how to send it; a caller that masks has to know the answer's columns, and an unparsed statement has none it can withhold |
| a revoked role grant is not one of a user's roles | `GRANTS_TO_USERS` keeps a revoked grant with `DELETED_ON` set, so the instance sync reports what the user holds now |
| the LIMIT wrapper starts a new line before its closing parenthesis | a trailing line comment in the statement would otherwise swallow the parenthesis and the outer limit |
| a synced column carries its number's precision and scale, and a character type's length | `DATA_TYPE` states `NUMBER` or `TEXT` alone, so `NUMBER(12,2)` and `NUMBER(38,0)` synced alike |
| a session's and a script's physical connection is discarded when it ends | a Snowflake connection keeps the database, schema, role, warehouse and transaction state its statements set, so the next borrower of that connection would inherit them |
| a cell carries the contract's kind; Bytebase wrote every cell as text | its scan table names MySQL's and PostgreSQL's type names, which the client never reports, so the text fallback caught every column; a decimal still stays exact text |
| an empty `BINARY` value is `Bytes` with no bytes, not NULL | Bytebase's shared converter turned an empty `[]byte` into NULL, which drops a value that is there |
| `Config.Port` is honored; Bytebase read the data source's port nowhere and always dialed 443 | the contract has a port field, and a proxy endpoint may answer on another one |
| a database name is escaped when it is quoted as an identifier; Bytebase interpolated it as written | a name holding `"` is still one identifier |
| the database list is sorted by name, and a user's roles are read in order | the views answer in no order a tape can hold |
| `SHOW SHARES`, `SHOW STREAMS` and `SHOW TASKS` are read by column name, and a column the answer does not state leaves its field empty | Bytebase read fixed positions, so a server that states fewer columns filled the first field with the wrong one |
| a NULL in a sync answer is its zero value: `TABLES.ROW_COUNT`, a stream's comment, a task's schedule and its predecessor array | Bytebase scanned those columns into plain values, so the whole sync failed on `converting NULL to int64 is unsupported` for a table no scan had measured |
| a rewritten `EXPLAIN` result is marked as a plan; Bytebase marked only a statement the user wrote as `EXPLAIN` | the rows are a plan either way |
| a private key is `Options.PrivateKey` with its passphrase beside it, not a data source field | the contract carries engine-specific settings in the engine's `Options`, as `cosmosdb/driver` does for credentials |
| a caller's `Dial` or `TLS` is installed as the client's HTTP transport | gosnowflake takes a transport rather than a dialer; through one, it checks no certificate revocation, so OCSP fail-open applies only when this driver builds the transport |
| a missing database is `driver.ErrNotFound`; Bytebase wrapped its own `NotFound` error | the contract's error, which `errors.Is` reads |
