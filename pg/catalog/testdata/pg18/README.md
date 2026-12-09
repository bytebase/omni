# PostgreSQL 18 catalog simulation

`simulate.tsv` holds `pg/catalog`'s DDL simulation suite recorded against the
pinned PostgreSQL 18 server (`../../../testdata/pins.tsv`, role `simulate18`,
judge revision 3: `postgres:18.7-alpine`, tag `REL_18_7`) and replayed offline from
`../tapes/TestSimulationPG18.tape`.

## Coverage

9,572 rows total (9,252 generated from `pg/parser/testdata/compat.tsv`, 1,028
statements on each of 9 core fixtures in `../fixtures/`, + 167 curated `pg18/`
feature rows, + 153 curated `catalog/` rows that `../simulate.tsv` runs too,
`simulationFeatureRows` in `../../simulate_test.go`):

- `one_table@missing` (1,243 rows) — object creation, missing targets, PG 18 built-ins (`uuidv7()`, `casefold()`, `array_sort()`), SQL/JSON views, `UNIQUE NULLS NOT DISTINCT`, unlogged sequences, SQL-body functions, named `NOT NULL` constraints, `NOT ENFORCED` checks under inheritance and on a domain, virtual generated columns with `VIRTUAL` written or left out, beside a `STORED` one and a default, and with `NOT NULL` and a check, the keys, exclusion constraint and foreign key PG 18 refuses on a virtual generated column, a table's `NOT NULL` constraints with `NO INHERIT` and `NOT VALID` under inheritance, `ALTER CONSTRAINT ... [NO] INHERIT`, `VALIDATE CONSTRAINT`, `INHERIT`, a domain's `NOT NULL NO INHERIT` and second `NOT NULL`, temporal keys (`PRIMARY KEY` and `UNIQUE ... WITHOUT OVERLAPS`) stored, refused, copied by `LIKE`, cloned to a partition, and rebuilt by `ALTER COLUMN TYPE`, foreign keys that use `PERIOD` stored and refused, and foreign keys on enum, array and range columns, `lower()`/`upper()` of a range and `range_merge()` of a multirange typed by the range's subtype and range (in a view and a retype's `USING`), what a rule's `WHERE` and actions may read of its `OLD` and `NEW` (and an `INSERT` action's `ON CONFLICT`, `RETURNING` and `WITH`) and a `FROM` item an action may not name `old` or `new`, the privileges, columns and `IN SCHEMA` `ALTER DEFAULT PRIVILEGES` refuses for an object type, `LARGE OBJECTS` among them, and what PostgreSQL checks of a generated column, `STORED` and `VIRTUAL`: its expression's analysis (names that must exist, `tableoid` but no other system column, no aggregate, window or set-returning function, an assignment coercion to the column's type), that it reads no generated column or whole row and is immutable once planned (a SQL function the planner inlines and a branch it folds away taken), that it is no partition key, the generated and identity columns a typed table and a partition refuse, `ADD COLUMN` on a typed table, `CREATE STATISTICS` (its table, columns, expressions and kinds, a virtual generated column refused), and an inheritance child's columns against its parents' (made generated, of the parent's kind, with no default or identity, and parents that conflict)
- `one_table@table` (1,028 rows) — table DDL and PG 18 `ATTACH`/`DETACH PARTITION` `42809` checks on non-partitioned tables
- `one_table@column` (1,095 rows) — column, constraint, generated expression, a virtual generated column added, given a new expression, retyped, copied by `LIKE` with and without `INCLUDING GENERATED`, inherited and read by a view, identity, `LIKE INCLUDING ALL`, inheritance, PG 18 cataloged `NOT NULL` constraints (`DROP`/`RENAME`/`COMMENT ON CONSTRAINT`), a column's and a table's `[NOT] ENFORCED`, `ADD [CONSTRAINT] NOT NULL`, `ALTER CONSTRAINT ... [NO] INHERIT` and `VALIDATE CONSTRAINT` on a key's `NOT NULL` constraint, a view with an `OFFSET` outside a parenthesized `FETCH ... WITH TIES`, and temporal keys `ALTER TABLE ... ADD` stores and refuses, and `VACUUM`'s and `ANALYZE`'s options, the relations they name (`ONLY` among them) and `ANALYZE`'s column list
- `objects@view` (1,030 rows) — view DDL, an `ON SELECT` rule reading `NEW`, and `ANALYZE` of a view, which checks no column list
- `objects@matview` (1,028 rows) — materialized view DDL
- `objects@sequence` (1,028 rows) — sequence DDL
- `objects@partitioned` (1,048 rows) — partitioned table DDL, a virtual generated column added to a partition tree, PG 18 `SET LOGGED`/`SET UNLOGGED` `42809` rejection, partition detach PK naming, identity and `NOT NULL` propagation, `NOT ENFORCED` checks and keys on a partition tree, and `NOT NULL` constraints on a partition tree (`NO INHERIT` refused, `ONLY`, `ATTACH PARTITION` of a table with a `NO INHERIT` or `NOT VALID` one), and `ANALYZE`'s column list on a partition tree
- `objects@fk` (1,037 rows) — foreign key and check constraints, `ALTER CONSTRAINT ... [NOT] ENFORCED`, `VALIDATE CONSTRAINT` on a `NOT ENFORCED` one, and a foreign key using `PERIOD` with no temporal key to reference
- `objects@domain` (1,033 rows) — domain DDL, PG 18 `ALTER DOMAIN ... ADD [CONSTRAINT ...] NOT NULL NO INHERIT` `0A000` rejection, a virtual generated column of a domain type, and a table's `NOT NULL` constraint on a domain column
- `objects@enum`, `objects@composite` (1 row each) — a virtual generated column of a user-defined type, and one whose expression reads a user-defined type

**9,572 rows: 9,571 agree, 1 disagrees (99.99%).** The row predates the
parser pin's move to 18.7 (one code on `one_table@table`).

A rule or a range type a statement creates and PostgreSQL takes is not a row
here: the forms state no rule, and write a range type's constructor functions,
which the catalog does not make. `TestSimulationCausesOracle` holds those by
their SQLSTATE; a rule PostgreSQL refuses is a row.

A temporal key over btree_gist's operator classes is not a row here: the
forms write no `CREATE EXTENSION`, so a catalog loaded from them has no GiST
class for a scalar column. `TestTemporalConstraints` holds those, as
pg_constraint states them.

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

The forms write only a table's own constraints and its indexes that are not
attached to a parent's, so a partition's copies of its parent's keys, indexes
and foreign keys, and their names, are not read here.
`TestPartitionedTablesMatchPostgres` (this pin) and
`TestPartitionedTablesMatchPostgres17` (the default pin) hold them, each
statement's answer and then pg_constraint, pg_index and pg_attribute as they
state them: keys that must hold the partition key, the indexes and foreign keys
`ATTACH PARTITION` reuses and copies, what `TRUNCATE` empties, and a
partition's column options. They leave out the rows PostgreSQL keeps for a
foreign key's referenced partitions, which the catalog does not model.

The forms leave out a table's not-null and CHECK constraint names, its
children and its indexes' columns too. `TestTableConstraintsMatchPostgres`
(this pin) and `TestTableConstraintsMatchPostgres17` (the default pin) hold
them the same way, with every constraint's name: `RENAME COLUMN` and `ALTER
COLUMN TYPE` down an inheritance tree, what `INHERIT` refuses, which
constraints a parent passes on, the names constraints take and refuse in
`CREATE TABLE` and `ALTER TABLE`, what `USING INDEX` takes, a parenthesized
column in `EXCLUDE`, and the order of `ALTER TABLE`'s passes.

The rows are statements, not the migrations `GenerateMigration` writes
between two schemas. `TestMigrationPlannerMatchesPostgres` (this pin) and
`TestMigrationPlannerMatchesPostgres17` (the default pin) run such a
migration on the server after its source schema and hold what it leaves to
what the target schema makes there, by every column's attributes and every
constraint's inheritance and validity: a generated column around the columns
it reads, a column rebuilt for its generation under descendants that set
their own copy, and PostgreSQL 18's not-null constraints across inheritance
and foreign tables. `migrationPlannerGaps` records the migrations the planner
cannot make PostgreSQL's yet.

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
10. **Temporal keys and foreign keys**: PG 18 takes `PRIMARY KEY` and `UNIQUE (..., col WITHOUT OVERLAPS)` and `FOREIGN KEY (..., PERIOD col) REFERENCES t [(..., PERIOD col)]`, which PG 17 refuses with `42601`. A temporal key needs a range or multirange last column, or a domain over one (`42804`), and another column (`42601`); it is a unique GiST index (`conperiod`, `indisexclusion`), so every column takes its type's default GiST class (`42704`; a scalar one needs btree_gist) that compares for equality (`42704` for point, box, tsvector and the like), and a partition key may not use its last column (`0A000`). `ALTER COLUMN TYPE` builds it again over the new type. A foreign key uses `PERIOD` on both sides or neither, and must when it references a temporal key (`42830`); it references a temporal key whose last column is its period's (`42830`), not a deferrable one (`55000`), takes no action but `NO ACTION` (`0A000`), and its columns' types must match the key's classes (`42804`; a B-tree key gives no overlaps operator, `42704`).

11. **A partition's copy of a foreign key**: a partition takes its parent's foreign key under the parent's name. When the partition has a constraint of that name, PG 18 appends `_1`, `_2`, ... to it, and PG 17 names it from the partition and its columns (`<partition>_<cols>_fkey`). `ATTACH PARTITION` makes an equivalent foreign key of the partition the copy: PG 17 only a valid one, where PG 18 also takes a `NOT VALID` one and validates it, and refuses one whose enforceability differs (`42P17`).

12. **A primary key's not-null constraints and constraint names**: PG 18 gives a new primary key's columns their not-null constraints before it builds the key's index, after the not-null constraints the statement names (`ATPrepAddPrimaryKey`); under `ONLY` each child must have one already (`XX000`, "is not marked NOT NULL"), and a key named like the constraint a column takes is refused (`42710`). PG 17 sets the columns `NOT NULL` in the same pass, and under `ONLY` takes an inheritance parent's key and refuses a partitioned table's when a partition's column is nullable (`42P16`). `CREATE TABLE` stores the CHECK constraints before the not-null ones, so PG 18 refuses a not-null constraint named like a CHECK, or like one an earlier column's took, as `pg_constraint` stores it (`23505`). PG 17 refuses a `NOT VALID` foreign key on a partitioned table (`42809`); PG 18 takes it.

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
