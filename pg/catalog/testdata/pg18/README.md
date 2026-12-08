# PostgreSQL 18 catalog simulation

`simulate.tsv` holds `pg/catalog`'s DDL simulation suite recorded against the
pinned PostgreSQL 18 server (`../../../testdata/pins.tsv`, role `simulate18`:
`postgres:18.7-alpine`, tag `REL_18_7`) and replayed offline from
`../tapes/TestSimulationPG18.tape`.

## Coverage

9,291 rows total (9,225 generated from `pg/parser/testdata/compat.tsv`, 1,025
statements on each of 9 core fixtures in `../fixtures/`, + 66 curated `pg18/`
feature rows):

- `one_table@missing` (1,048 rows) — object creation, missing targets, PG 18 built-ins (`uuidv7()`, `casefold()`, `array_sort()`), SQL/JSON views, `UNIQUE NULLS NOT DISTINCT`, unlogged sequences, SQL-body functions, named `NOT NULL` constraints, `NOT ENFORCED` checks under inheritance and on a domain, and the keys, exclusion constraint and foreign key PG 18 refuses on a virtual generated column
- `one_table@table` (1,025 rows) — table DDL and PG 18 `ATTACH`/`DETACH PARTITION` `42809` checks on non-partitioned tables
- `one_table@column` (1,047 rows) — column, constraint, generated expression, identity, `LIKE INCLUDING ALL`, inheritance, PG 18 cataloged `NOT NULL` constraints (`DROP`/`RENAME`/`COMMENT ON CONSTRAINT`), and a column's and a table's `[NOT] ENFORCED`
- `objects@view` (1,025 rows) — view DDL
- `objects@matview` (1,025 rows) — materialized view DDL
- `objects@sequence` (1,025 rows) — sequence DDL
- `objects@partitioned` (1,032 rows) — partitioned table DDL, PG 18 `SET LOGGED`/`SET UNLOGGED` `42809` rejection, partition detach PK naming, identity and `NOT NULL` propagation, `NOT ENFORCED` checks and keys on a partition tree
- `objects@fk` (1,033 rows) — foreign key and check constraints, `ALTER CONSTRAINT ... [NOT] ENFORCED`, and `VALIDATE CONSTRAINT` on a `NOT ENFORCED` one
- `objects@domain` (1,029 rows) — domain DDL, PG 18 `ALTER DOMAIN ... ADD [CONSTRAINT ...] NOT NULL NO INHERIT` `0A000` rejection, and a virtual generated column of a domain type
- `objects@enum`, `objects@composite` (1 row each) — a virtual generated column of a user-defined type, and one whose expression reads a user-defined type

**9,291 rows: 9,174 agree, 117 disagree (98.74%).** 1 row predates the
parser pin's move to 18.7 (one code on `one_table@table`). The other 116 are
the 13 statements PostgreSQL 18's grammar added that the compat judge now
accepts and omni's parser still refuses (`NOT NULL` table constraints,
`ALTER CONSTRAINT ... [NO] INHERIT`, `WITHOUT OVERLAPS`, `PERIOD`, `CREATE
DOMAIN ... NOT NULL NO INHERIT`): PostgreSQL 18 takes 15 of those rows and
refuses 101 with an error past the parser, where omni refuses with 42601 or,
for `ALTER CONSTRAINT ... NO INHERIT`, 0A000. They close as the parser
learns each form.

The readout writes a STORED column's expression and reads a virtual
generated column (`attgenerated = 'v'`) as a column default, so the curated
virtual-column rows are the ones PostgreSQL 18 refuses; what the catalog
stores for one is held to the server by `TestVirtualGeneratedColumnsMatchPostgres`.

## PG 17 vs PG 18 catalog differences verified

1. **`ALTER DOMAIN ... ADD [CONSTRAINT name] NOT NULL NO INHERIT`**: rejected with `0A000` before domain lookup in PG 18 (PG 17 accepted it on domains).
2. **`ALTER TABLE <non-partitioned> ATTACH/DETACH PARTITION [FINALIZE]`**: rejected with `42809` (`ERRCODE_WRONG_OBJECT_TYPE`) in PG 18 (PG 17 returned `42P17` / `42P01`).
3. **`ALTER TABLE <partitioned> SET LOGGED / SET UNLOGGED`**: rejected with `42809` in PG 18 (PG 17 silently accepted as a no-op).
4. **Cataloged table `NOT NULL` constraints (`pg_constraint.contype = 'n'`)**: PG 18 tracks `<rel>_<col>_not_null` (or explicit `CONSTRAINT name NOT NULL`) in `pg_constraint`, supporting `RENAME CONSTRAINT`, `COMMENT ON CONSTRAINT`, and `DROP CONSTRAINT` (refusing PK columns with `42P16` and identity columns with `42P17`).
5. **Partition cloned PK constraint naming & SQL/JSON expressions**: cloned partition primary key constraints use `<part>_pkey` (matching both PG 17 and PG 18 on `DETACH PARTITION`), and `JSON_VALUE` / `JSON_QUERY` preserve `RETURNING` type, wrapper, and quotes clauses.
6. **Virtual generated columns**: `GENERATED ALWAYS AS (expr)` with `VIRTUAL` or no kind stores a virtual column in PG 18 (a syntax error, `42601`, in PG 17). PG 18 refuses one of a domain or other user-defined type, whose expression uses a user-defined function or type, or that a key, index, exclusion constraint or foreign key would cover (`0A000`), and `DROP EXPRESSION`, `SET STATISTICS`, and `SET EXPRESSION` in a table with a check constraint on one.
7. **`[NOT] ENFORCED`**: PG 18 stores a `NOT ENFORCED` check or foreign key with `conenforced` off and not valid, and `pg_get_constraintdef` writes `NOT ENFORCED` in place of `NOT VALID`. `ALTER CONSTRAINT ... [NOT] ENFORCED` changes a foreign key's, validating it again when it becomes enforced, and refuses any other kind with `42809`; `VALIDATE CONSTRAINT` refuses a `NOT ENFORCED` constraint with `55000`; `CREATE DOMAIN` refuses the clause with `42P17`, and so does an enforced inherited check over a `NOT ENFORCED` one. PG 17 refuses the clause with `42601`. `ALTER CONSTRAINT` with no attribute resets a foreign key's deferrability in PG 17 and leaves it in PG 18.

## Commands

From `<repo root>`. Commit rows a catalog fix moved to PostgreSQL 18's outcome:

```bash
go test ./pg/catalog/ -run '^TestSimulationPG18$' -update-compat
```

Record all rows against pinned `postgres:18.7-alpine`:

```bash
OMNI_RECORD=1 go test -v -timeout 20m ./pg/catalog/ -run '^TestSimulationPG18$'
```

Verify recorded answers against pinned `postgres:18.7-alpine` without writing:

```bash
OMNI_RECORD=verify go test -v -timeout 20m ./pg/catalog/ -run '^TestSimulationPG18$'
```

Show both schemas for matching rows:

```bash
go test -v ./pg/catalog/ -run '^TestSimulationPG18$' -args -simulate-show='pg18/'
```
