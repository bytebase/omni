# databricks

Databricks SQL support in `omni`:

- `databricks/parser`: hand-written recursive-descent parser for Databricks SQL:
  Apache Spark's grammar and what Databricks adds to it. The verdicts come from
  a real workspace (SQL release 4.2.0) and are replayed from
  [`parser/testdata/compat.tsv`](parser/testdata/README.md), which also lists
  the few remaining differences and why each stays. Statements return
  statement-level `ParsedStmt` spans (`Kind`, `Target`, `Loc`), not full
  clause and expression trees. What Databricks adds:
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
- `databricks/analysis`: statement splitter (scripts, procedure bodies and
  `$$` bodies stay whole), row-returning statement classifier, read-only check
  and `EXPLAIN FORMATTED` rewrite. `LIST` and every `SHOW` and `DESCRIBE` form
  are reads; maintenance, grants and file commands are not. The result limit
  is a field of the driver's request, so no statement is rewritten for it.
- `databricks/driver`: Databricks SDK driver syncing Unity Catalog into
  `omni/metadata`, running statements on a SQL warehouse, and dumping the synced
  catalog.
- `databricks/deparse`: renders synced metadata as the DDL that creates it.

The driver was verified against a scratch workspace on 2026-11-17. Its live
tests passed, `driver/testdata/tapes` holds the recordings, `driver/testdata/sync`
holds the synced catalog, and `databricks/testdata/pins.tsv` pins the workspace
for the parser's rows (`default`) and for the driver's tapes (`driver`).
The live driver tests still skip without `DATABRICKS_DSN`.
See [`driver/VERIFY.md`](driver/VERIFY.md) for the recording and parity record.
