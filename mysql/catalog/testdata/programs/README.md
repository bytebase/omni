# MySQL stored-program catalog simulation

`simulate.tsv` holds every stored-program DDL statement (`CREATE`/`ALTER`/`DROP`
for `PROCEDURE`, `FUNCTION`, `TRIGGER`, and `EVENT`, including `CREATE DEFINER`)
that the pinned MySQL (`../../../testdata/pins.tsv`, `mysql:8.0.46`) accepts in
`mysql/parser/testdata/compat.tsv`, run across five fixtures in `../fixtures/`:

- `one_table@missing` — base table `t` (no object named `utf8mb4`)
- `one_table@table` — base table `utf8mb4`
- `objects@routine` — stored procedure `utf8mb4` and stored function `utf8mb4`
- `objects@trigger` — base table `t` with trigger `utf8mb4`
- `objects@event` — recurring scheduled event `utf8mb4`

Loadable UDFs (`CREATE [AGGREGATE] FUNCTION ... SONAME '...'`) are excluded
because they load server-level shared libraries into `mysql.func` outside the
database schema (like `INSTALL PLUGIN`).

Unlike `../simulate.tsv` (which reads only `SHOW FULL TABLES` so committed
table/view hashes stay stable), `TestProgramSimulation`
(`../../simulate_program_test.go`) reads tables, views, stored functions, stored
procedures, triggers, and events from MySQL (`SHOW FULL TABLES` +
`information_schema.{ROUTINES,TRIGGERS,EVENTS}` + `SHOW CREATE ...`), replays
from `../tapes/TestProgramSimulation.tape` without starting a server, and diffs
every object kind against `mysql/catalog`. `mysql/review`'s `TestWalkSimulation`
also verifies all rows offline (`programs` subtest).

**558 rows (472 from compat.tsv's statements on the 5 fixtures, 25 `event:*`
rows on `objects@event` and `one_table@missing`, 10 `trigger:order` rows on
`objects@trigger`, and 51 `program:set` rows on `objects@trigger`,
`objects@routine` and `objects@event`, from
`../../simulate_families_test.go`): 555 agree, 3 disagree.** The 3 set a
variable `mysql:8.0.46` lacks (1193) and another server has, so the catalog
accepts them on purpose: a component's (`validate_password.policy`), 5.7's
`tx_isolation`, and 8.4's `restrict_fk_on_non_standard_key`. See
`validate.UnknownSystemVariable`.

## Commands

From `<repo root>`. Commit rows a catalog fix moved to MySQL's outcome:

```bash
go test ./mysql/catalog/ -run '^TestProgramSimulation$' -update-compat
```

Record all rows against pinned `mysql:8.0.46`:

```bash
OMNI_RECORD=1 go test -v -timeout 20m ./mysql/catalog/ -run '^TestProgramSimulation$'
```

Verify recorded answers against pinned `mysql:8.0.46` without writing:

```bash
OMNI_RECORD=verify go test -v -timeout 20m ./mysql/catalog/ -run '^TestProgramSimulation$'
```

Show both schemas for matching rows:

```bash
go test -v ./mysql/catalog/ -run '^TestProgramSimulation$' -args -simulate-show='ALTER EVENT'
```
