# PostgreSQL 18 catalog simulation

`simulate.tsv` holds `pg/catalog`'s DDL simulation suite recorded against the
pinned PostgreSQL 18 server (`../../../testdata/pins.tsv`, role `simulate18`,
judge revision 3: `postgres:18.7-alpine`, tag `REL_18_7`) and replayed offline from
`../tapes/TestSimulationPG18.tape`.

## Coverage

9,353 rows total (9,225 generated from `pg/parser/testdata/compat.tsv`, 1,025
statements on each of 9 core fixtures in `../fixtures/`, + 128 curated `pg18/`
feature rows):

- `one_table@missing` (1,074 rows) — object creation, missing targets, PG 18 built-ins (`uuidv7()`, `casefold()`, `array_sort()`), SQL/JSON views, `UNIQUE NULLS NOT DISTINCT`, unlogged sequences, SQL-body functions, named `NOT NULL` constraints, `NOT ENFORCED` checks under inheritance and on a domain, virtual generated columns with `VIRTUAL` written or left out, beside a `STORED` one and a default, and with `NOT NULL` and a check, the keys, exclusion constraint and foreign key PG 18 refuses on a virtual generated column, a table's `NOT NULL` constraints with `NO INHERIT` and `NOT VALID` under inheritance, `ALTER CONSTRAINT ... [NO] INHERIT`, `VALIDATE CONSTRAINT`, `INHERIT`, and a domain's `NOT NULL NO INHERIT` and second `NOT NULL`
- `one_table@table` (1,025 rows) — table DDL and PG 18 `ATTACH`/`DETACH PARTITION` `42809` checks on non-partitioned tables
- `one_table@column` (1,070 rows) — column, constraint, generated expression, a virtual generated column added, given a new expression, retyped, copied by `LIKE` with and without `INCLUDING GENERATED`, inherited and read by a view, identity, `LIKE INCLUDING ALL`, inheritance, PG 18 cataloged `NOT NULL` constraints (`DROP`/`RENAME`/`COMMENT ON CONSTRAINT`), a column's and a table's `[NOT] ENFORCED`, `ADD [CONSTRAINT] NOT NULL`, `ALTER CONSTRAINT ... [NO] INHERIT` and `VALIDATE CONSTRAINT` on a key's `NOT NULL` constraint, and a view with an `OFFSET` outside a parenthesized `FETCH ... WITH TIES`
- `objects@view` (1,025 rows) — view DDL
- `objects@matview` (1,025 rows) — materialized view DDL
- `objects@sequence` (1,025 rows) — sequence DDL
- `objects@partitioned` (1,044 rows) — partitioned table DDL, a virtual generated column added to a partition tree, PG 18 `SET LOGGED`/`SET UNLOGGED` `42809` rejection, partition detach PK naming, identity and `NOT NULL` propagation, `NOT ENFORCED` checks and keys on a partition tree, and `NOT NULL` constraints on a partition tree (`NO INHERIT` refused, `ONLY`, `ATTACH PARTITION` of a table with a `NO INHERIT` or `NOT VALID` one)
- `objects@fk` (1,033 rows) — foreign key and check constraints, `ALTER CONSTRAINT ... [NOT] ENFORCED`, and `VALIDATE CONSTRAINT` on a `NOT ENFORCED` one
- `objects@domain` (1,030 rows) — domain DDL, PG 18 `ALTER DOMAIN ... ADD [CONSTRAINT ...] NOT NULL NO INHERIT` `0A000` rejection, a virtual generated column of a domain type, and a table's `NOT NULL` constraint on a domain column
- `objects@enum`, `objects@composite` (1 row each) — a virtual generated column of a user-defined type, and one whose expression reads a user-defined type

**9,353 rows: 9,335 agree, 18 disagree (99.81%).** 1 row predates the
parser pin's move to 18.7 (one code on `one_table@table`). The other 17 are
the 2 statements PostgreSQL 18's grammar added that the compat judge now
accepts and omni's parser still refuses (`WITHOUT OVERLAPS`, `PERIOD`):
PostgreSQL 18 refuses each with an error past the parser, where omni refuses
with 42601. They close as the parser learns each form.

The forms write a column `NOT NULL` from `attnotnull`, not its constraint's
`NO INHERIT` or validity, so the comparison leaves those out, and a statement
that leaves a `NO INHERIT` parent above a nullable child is not a row here:
loading the forms would give the child the parent's constraint.
`TestNotNullConstraintTree` holds those, as pg_constraint states them.

At judge revision 3 the readout writes every generated column with its kind:
`GENERATED ALWAYS AS (expr) VIRTUAL` (`attgenerated = 'v'`) as well as
`STORED`, where pg_dump leaves `VIRTUAL` out as 18's default kind. Revision 2
wrote a virtual column as a column `DEFAULT`, which the catalog refuses when
the expression reads a column and tells apart from a generated column when it
does not, so no row that leaves a virtual column could agree. The curated
virtual-column rows now hold the columns PostgreSQL 18 stores as well as the
ones it refuses; `TestVirtualGeneratedColumnsMatchPostgres` holds the catalog
to more of both, by kind and expression.

## PG 17 vs PG 18 catalog differences verified

1. **`ALTER DOMAIN ... ADD [CONSTRAINT name] NOT NULL NO INHERIT`**: rejected with `0A000` before domain lookup in PG 18 (PG 17 accepted it on domains).
2. **`ALTER TABLE <non-partitioned> ATTACH/DETACH PARTITION [FINALIZE]`**: rejected with `42809` (`ERRCODE_WRONG_OBJECT_TYPE`) in PG 18 (PG 17 returned `42P17` / `42P01`).
3. **`ALTER TABLE <partitioned> SET LOGGED / SET UNLOGGED`**: rejected with `42809` in PG 18 (PG 17 silently accepted as a no-op).
4. **Cataloged table `NOT NULL` constraints (`pg_constraint.contype = 'n'`)**: PG 18 tracks `<rel>_<col>_not_null` (or explicit `CONSTRAINT name NOT NULL`) in `pg_constraint`, supporting `RENAME CONSTRAINT`, `COMMENT ON CONSTRAINT`, and `DROP CONSTRAINT` (refusing PK columns with `42P16` and identity columns with `42P17`).
5. **Partition cloned PK constraint naming & SQL/JSON expressions**: cloned partition primary key constraints use `<part>_pkey` (matching both PG 17 and PG 18 on `DETACH PARTITION`), and `JSON_VALUE` / `JSON_QUERY` preserve `RETURNING` type, wrapper, and quotes clauses.
6. **Virtual generated columns**: `GENERATED ALWAYS AS (expr)` with `VIRTUAL` or no kind stores a virtual column in PG 18 (a syntax error, `42601`, in PG 17). PG 18 refuses one of a domain or other user-defined type, whose expression uses a user-defined function or type, or that a key, index, exclusion constraint or foreign key would cover (`0A000`), and `DROP EXPRESSION`, `SET STATISTICS`, and `SET EXPRESSION` in a table with a check constraint on one.
7. **`[NOT] ENFORCED`**: PG 18 stores a `NOT ENFORCED` check or foreign key with `conenforced` off and not valid, and `pg_get_constraintdef` writes `NOT ENFORCED` in place of `NOT VALID`. `ALTER CONSTRAINT ... [NOT] ENFORCED` changes a foreign key's, validating it again when it becomes enforced, and refuses any other kind with `42809`; `VALIDATE CONSTRAINT` refuses a `NOT ENFORCED` constraint with `55000`; `CREATE DOMAIN` refuses the clause with `42P17`, and so does an enforced inherited check over a `NOT ENFORCED` one. PG 17 refuses the clause with `42601`. `ALTER CONSTRAINT` with no attribute resets a foreign key's deferrability in PG 17 and leaves it in PG 18.

8. **`NOT NULL` constraints and `[NO] INHERIT`**: PG 18 takes a table's `[CONSTRAINT name] NOT NULL col [NO INHERIT] [NOT VALID]` and a column's `NOT NULL NO INHERIT`, which PG 17 refuses with `42601`. `CREATE TABLE` merges a column's, a table's, a key's and a `LIKE`'s constraints into one per column, refusing two names or two `NO INHERIT` markings (`42601`), a `NO INHERIT` one over a parent's (`42804`) or on a partitioned table (`0A000`), and stores `NOT VALID` as valid. `ALTER TABLE ... ADD NOT NULL` merges with the column's constraint, refusing another `NO INHERIT` marking, a valid one over a `NOT VALID` one, or another name (`55000`), or adds one every child takes, which `ONLY` refuses when there are children (`42P16`). `ALTER CONSTRAINT ... [NO] INHERIT` changes a not-null constraint's (`42809` for any other kind; `0A000` on a partitioned table, `55000` on an inherited one) and reaches the direct children; PG 17's processCASbits refuses `NO INHERIT` (`0A000`) and its grammar `INHERIT` (`42601`). `VALIDATE CONSTRAINT` and `SET NOT NULL` validate a `NOT VALID` one, which a primary key refuses (`55000`). `INHERIT` and `ATTACH PARTITION` refuse a child whose constraint is `NO INHERIT`, or `NOT VALID` under a valid parent's (`42P17`). `CREATE DOMAIN` refuses `NOT NULL NO INHERIT` and a second `NOT NULL` (`42P17`); PG 17 took the second.
9. **An `OFFSET` outside a parenthesized `FETCH ... WITH TIES`**: PG 17 refuses `(SELECT ... FETCH FIRST n ROWS WITH TIES) OFFSET m` with `42601` ("multiple limit options not allowed"); PG 18 takes it and keeps the outer clause's limit option, a count, so a view of it reads back as `OFFSET m LIMIT n`, with no ties.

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
