# databricks

Databricks SQL support in `omni`:

- `databricks/parser`: hand-written recursive-descent parser for Databricks SQL:
  Apache Spark's grammar and what Databricks adds to it. The verdicts come from
  a real workspace (SQL release 4.2.0) and are replayed from
  [`parser/testdata/compat.tsv`](parser/testdata/README.md), which also lists
  the few remaining differences and why each stays. A statement returns a
  `ParsedStmt` (`Kind`, `Target`, `Loc`), and a query its tree too
  (`databricks/ast`); no other statement has one. What Databricks adds:
  - **Unity Catalog:** `CREATE`, `ALTER`, `DROP`, `DESCRIBE`, `SHOW`, `COMMENT
    ON`, `UNDROP`, `USE` and tags for catalogs, schemas with a managed location,
    volumes, connections, credentials, external locations, shares, recipients
    and providers; `GRANT`, `REVOKE`, `DENY`, `SHOW GRANTS`; row filters, column
    masks and policies.
  - **Tables:** `PRIMARY KEY`, `FOREIGN KEY` and `CHECK` constraints, `CLUSTER
    BY`, clones, `OWNER TO`, `OPTIMIZE ... ZORDER BY`, `VACUUM`, `RESTORE`,
    `REORG`, `COPY INTO`, `CONVERT TO DELTA`, `ANALYZE`.
  - **Views and pipelines:** materialized and metric views, streaming tables,
    flows, expectations, `AUTO CDC`, `REFRESH`.
  - **Queries:** `QUALIFY`, JSON paths (`a:b.c`), `STREAM`, time travel by
    suffix, `MATCH_RECOGNIZE`, nearest-neighbour joins, `IDENTIFIER` in names,
    pipe syntax.
  - **Routines and scripts:** Python, Java and Scala functions, procedures,
    cursors, handlers, transactions.
- `databricks/ast`: the tree of a query: its clauses, relations and expressions.
  It leaves out what names no column of the result, such as hints, samples and
  table versions.
- `databricks/analysis`: statement splitter (scripts, procedure bodies and `$$`
  bodies stay whole), row-returning statement classifier, read-only check,
  `EXPLAIN FORMATTED` rewrite, and the editor's syntax errors and statement
  ranges. An error is at the token furthest into the statement that any reading
  of it stopped at, which is mostly the one the workspace names. `LIST` and
  every `SHOW` and `DESCRIBE` form are reads; maintenance, grants and file
  commands are not. The result limit is a field of the driver's request, so no
  statement is rewritten for it. `StatementTypes` names what a change does, and
  a script does what the statements in it do. `ExtractChanges` lists the tables a
  script changes and the DML to estimate, and `AffectedRowsQuery` writes the query
  the driver estimates it by. `CreateDatabase` writes a CREATE CATALOG.
  `Accesses` names the tables a statement reads, and `QuerySpans` the columns
  each result column is made of, through views, SQL functions and CTEs. Both are
  held to the workspace's plans ([`analysis/testdata`](analysis/testdata/README.md)).
- `databricks/completion`: SQL completion. Keywords come from the parser
  (`parser.ExpectedAt`), names from the synced metadata and the statement, and
  built-in functions from `internal/builtins/functions.tsv`, recorded from the workspace. What each
  clause sees is held to the workspace by `TestScopeMatchesTheServer`.
- `databricks/driver`: Databricks SDK driver syncing Unity Catalog into
  `omni/metadata`, running statements on a SQL warehouse, estimating the rows a
  change affects (`EXPLAIN COST`, which runs nothing), and dumping the synced
  catalog.
- `databricks/deparse`: renders synced metadata as the DDL that creates it.

The driver was verified against a scratch workspace on 2026-11-17. Its live
tests passed, `driver/testdata/tapes` holds the recordings, `driver/testdata/sync`
holds the synced catalog, and `databricks/testdata/pins.tsv` pins the workspace
for the parser's rows (`default`) and for the driver's tapes (`driver`).
The live driver tests still skip without `DATABRICKS_DSN`.
See [`driver/VERIFY.md`](driver/VERIFY.md) for the recording and parity record.

`databricks/completion` records its two tapes with the same credentials
(`driver/VERIFY.md`); the second creates and drops the schema `omni_completion`:

```bash
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/completion/ -run '^TestFunctionsMatchTheServer$' -count=1
OMNI_RECORD=1 DATABRICKS_HOST="$DATABRICKS_HOST" DATABRICKS_TOKEN="$DATABRICKS_TOKEN" go test ./databricks/completion/ -run '^TestScopeMatchesTheServer$' -count=1
```
