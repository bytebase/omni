# WALK_THROUGH for MySQL: v1 scope

Status: decided 2026-10-23; §9 records the decisions. Step 2 of [the engines design](2026-10-22-walk-through-engines-design.md) §7, which its §5.1 sketches. Every fact here was verified on MySQL 5.7.44, 8.0.46 (with `lower_case_table_names` 0 and 1), and 8.4.13 (Appendix). Where the versions differ, the walk claims only what holds on all of them.

The walk judges names alone. What MySQL refuses of a statement's form, `mysql/review/walk_catalog.go` finds by replaying the change in `mysql/catalog`, so a rule of that kind has one home, the catalog. The facts below on types, keys, partitions and queries hold there. MySQL 8.0 is the oldest release it judges: what is said of 5.7 no longer applies.

## 1. Environment

- A Bytebase database is one MySQL database. Its metadata holds one schema named `""`. The connection selects the database, and the change runs on one connection, so `USE` and temporary tables carry over between its statements.
- **Current database:** the target at the start. After `USE x`, unqualified names resolve in `x`, which the walk does not know unless the change made it, so they are Unknown until a `USE` returns to the target.
- **Other databases:** only their existence can be known, and only from the change itself. `CREATE DATABASE q` makes q Present; nothing makes another database Absent. The target is Present. After `DROP DATABASE` of the current database, an unqualified creation fails with 1046 "No database selected".
- **Temporary tables:**
  - The session starts with none.
  - A temporary table shadows a base table of its name for every statement but `CREATE TABLE`.
  - `DROP TEMPORARY TABLE` never drops a base table.
  - `DROP TABLE` drops the temporary table first.
  - A temporary table outlives `DROP DATABASE` of its database; one cannot be created in a missing database (1049).
- **Server settings the walk reads:** `Target.LowerCaseTableNames`, and `Target.ForeignKeyChecks` (§9 M1). It reads no other.

## 2. Spaces

| Space | Parent | Names compare | Claims |
| --- | --- | --- | --- |
| database | root | as tables do | exists (1007), missing (1049, 1008) |
| relation: tables and views, one space | database | `lower_case_table_names`: 0 exact; 1 and 2 ASCII-lowercase | exists (1050), missing (1146, 1051), wrong kind (1347) |
| temporary | database | as tables | shadows relation for resolution |
| column | table | ASCII case-insensitive | exists (1060), missing (1054, 1091) |
| index | table | ASCII case-insensitive; `PRIMARY` reserved (1280) | exists (1061), missing (1091) |
| foreign key | database | ASCII case-insensitive | exists (1826 on 8.0+, 1022 on 5.7) |
| table foreign key: the same names, by owner | table | ASCII case-insensitive | missing (1091): `DROP FOREIGN KEY` finds only its own table's |
| trigger | database | case-sensitive on 5.7, insensitive on 8.0 | exists only on the exact spelling (1359), missing only when no ASCII case variant exists (1360); a key two spellings may share is Unknown after a create or drop of either |
| procedure, function: two spaces | database | ASCII case-insensitive | exists (1304), missing (1305) |
| event | database | ASCII case-insensitive | exists (1537), missing (1539) |

- **Names outside ASCII:** MySQL compares them by rules of its own for each space, and takes some for ASCII names (Appendix, "Names outside ASCII"):
  - a column, an index, a foreign key, a trigger, a routine, and an event fold their case (`CAFé` is `café`), and so do a table and a database under `lower_case_table_names` 1, but not 0;
  - the Kelvin sign is `k` and `İ` is `i` as a column and an index, and as a table and a database under `lower_case_table_names` 1;
  - `é` is `e` as a routine, an event, a trigger, and a foreign key's name in its database, but not as a column, an index, or a table;
  - `ſ` is not `s`, and a decomposed `é` is not a precomposed one.

  The walk follows no such name. A statement with a name outside ASCII ends the walk; a string literal does not count. A synced space that lists one has no name known to be absent, since an ASCII name may be it. The first rule, that two spellings are one name only when identical, gave false findings, which Codex found on the TiDB copy (bytebase/omni#512): `CREATE TABLE x (id INT, café INT); ALTER TABLE x DROP COLUMN CAFé` was claimed to drop a missing column, and `DROP PROCEDURE pe` a missing procedure where the sync lists `pé`.
- **Length:** an identifier longer than 64 characters fails with 1059 before anything is looked up. The walk claims this for ASCII names, from the text alone. The name after `FOREIGN KEY` counts only without a `CONSTRAINT` symbol, which names the index in its place (§4).
- **Not modeled:**
  - CHECK constraint names: 5.7 parses CHECK and ignores it;
  - the primary key's absence (§3);
  - partitions.

## 3. Authority

Present is trusted from the sync. Absent is trusted for:
- **relations** of the target database: the sync lists every `BASE TABLE` and view;
- **columns and index names** of synced tables, apart from `PRIMARY`;
- **foreign key names,** triggers, routines, and events of the target database.

Never trusted Absent:
- **the primary key and its column `my_row_id`, of a table the sync lists without one:** a server with `sql_generate_invisible_primary_key=ON` gives a table created without one a hidden key. With `show_gipk_in_create_table_and_information_schema=OFF`, the sync does not see it (verified: the hidden key then fails `ADD PRIMARY KEY` with 1068 and `DROP PRIMARY KEY` with 1235);
- **another database's objects;**
- **CHECK constraints;**
- **a function an unqualified `DROP FUNCTION` names:** it drops a loadable function of the name first, which the sync does not list (§4).

**Accepted assumption (engines design D6):** the admin user sees every object of its database, since `information_schema` lists only what it may see.

**Foreign keys need an engine that keeps them.** InnoDB and NDB do. MyISAM and the other engines parse a foreign key and ignore it. They accept one to a missing table, a name another table's foreign key has, and `DROP FOREIGN KEY` of any name. So the walk claims nothing of a table's foreign keys, and leaves the names it writes Unknown:
- when the sync lists the table with another engine;
- when the change creates the table with another `ENGINE`, or `LIKE` a table the walk does not know to keep them;
- after `ALTER TABLE ... ENGINE=` another engine;
- within an `ALTER TABLE` that sets any engine.

**Accepted assumption (2026-10-26):** a table created with no `ENGINE` gets InnoDB, MySQL's `default_storage_engine` since 5.5. Should it ever need checking, Bytebase could pass the server's setting in `Target`, as it will `foreign_key_checks` (M1).

**OceanBase** (`ReviewOceanBase`) will use the same lowering, with less authority: its sync lists no CHECK constraints or partitions. Its oracle is DSN-gated (D4). Until it lands (§9 M3), WALK_THROUGH reports nothing for OceanBase.

## 4. Statement semantics the lowering follows

**`ALTER TABLE` runs drops first.**
- DROP, RENAME, CHANGE, and MODIFY of a column or index are judged against the table as it was. `ADD z, DROP z` fails with 1091, and `ADD a, DROP a` succeeds where a exists and leaves a new a.
- ADD COLUMN sees the table after them. Index columns resolve against the final columns, so `ADD INDEX k (q), ADD q` succeeds.
- This is `walk.Passes`, with the drops and renames lowered first.
- The drops and renames take effect together. A swap of two columns or indexes keeps both, `RENAME COLUMN a TO b, RENAME COLUMN b TO y` leaves b and y, and `RENAME INDEX i TO j, DROP INDEX j` leaves j. A name one of them brings in stays Present, whatever their order.
- Two subcommands that rename or change columns to one name fail (1060), as does an ADD of that name. So do two inline `PRIMARY KEY`s across `ADD COLUMN`, `MODIFY`, `CHANGE`, and `ADD PRIMARY KEY` (1068), and a second `DROP FOREIGN KEY` of one name (1091).
- A second DROP of one column or index fails with 1091, and a second ADD with 1060 or 1061.

**`DROP TABLE a, b` looks every name up first** (`walk.Lookups`).
- 8.0 and 8.4 are atomic; 5.7 drops `a` before failing on a missing `b`. The claim that the statement fails holds on both.
- `DROP TABLE` on a view fails with 1051, and `DROP VIEW` on a table with 1347.

**`RENAME TABLE a TO b, c TO d` runs its pairs in order,** so a swap through a temporary name succeeds.
- Each pair is a part, its effects applied in order (`walk.Passes`). A pair's check on a name another pair changes is left out.
- A missing source fails, and the rename is undone on every version.
- A view cannot move to another database (1450).
- Foreign keys named `<a>_ibfk_...` become `<b>_ibfk_...`, generated or not; other names stay.

**`CREATE TABLE IF NOT EXISTS t`** is a notice when t exists, as a table or a view. Its `LIKE` source is checked first, so a missing source fails even then (1146).

**Kinds:**
- `ALTER TABLE`, `CREATE INDEX`, and `CREATE OR REPLACE VIEW` on the wrong kind fail with 1347.
- `TRUNCATE` of a view fails with 1146.

**Foreign keys:**
- **Names (corrected 2026-10-28):** the `CONSTRAINT` symbol names a foreign key. The name after `FOREIGN KEY` never does: it names only the index the foreign key adds when none serves it, and only without a symbol. So `CONSTRAINT c FOREIGN KEY f` is foreign key c with index c, and `FOREIGN KEY f` is foreign key `<table>_ibfk_<n>` with index f. omni's parser kept the name after `FOREIGN KEY` in place of the symbol, which gave false findings on `DROP FOREIGN KEY c` and on a later foreign key named f; it now keeps it apart (`Constraint.IndexName`).
- A foreign key to a missing table or column fails only while `foreign_key_checks` is on (1824, 3734; 1215 on 5.7). So does one to a view or to a temporary table, which shadows no base table there (1824).
- An unqualified parent table is in the child's database, not the current one.
- An `ALTER TABLE` that also renames its table resolves the parent by rules of its own: an unqualified one in the database the table moves to, the table's old name as the table itself, and its new name as a missing table (1824). The walk checks no parent in such a statement. It checked the old database's, and so claimed a parent missing that the new database holds.
- `DROP FOREIGN KEY f` fails when f is another table's (1091). Two foreign keys of one name in a statement fail (1826, or 1061 for the index each would add).
- The walk tracks `SET foreign_key_checks` in the change; see decision M1 for the session's start. Each assignment of a `SET` has a scope of its own (verified):
  - `@@session.`, `@@local.`, and a bare `@@` set the session's value, after `SET GLOBAL` or `SET PERSIST` too;
  - `@@global.`, `@@persist.`, and `@@persist_only.` do not;
  - an unprefixed name takes the statement's `GLOBAL`, `PERSIST`, or `PERSIST_ONLY`, past any prefixed assignment between, and is the session's without one.

  A global assignment leaves the session's checks as they are. The walk skipped a whole `SET GLOBAL` or `SET PERSIST` statement, and so kept checking a foreign key's target after `SET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 0`; Codex found it on the TiDB copy (#512). MySQL also takes a scope keyword before a later assignment (`SET a = 1, GLOBAL b = 2`), which omni's parser rejects (Syntax).

**Generated names:**
- an unnamed index takes its first column's name, then `_2`, `_3`, ...;
- a foreign key with no `CONSTRAINT` symbol is `<table>_ibfk_<n>`, and a foreign key adds an index when none serves it, named after its symbol, else the name after `FOREIGN KEY`, else its first column;
- an unnamed CHECK is `<table>_chk_<n>`.

These are May-effects on the table's index space and on the database's foreign key prefix.

**Event names:** the parser takes no qualified event name, so a name with a period is one quoted identifier: `` `shop.e` `` is an event of the current database.

**Loadable functions:** an unqualified `DROP FUNCTION f` drops a loadable function named f when one exists, and the stored function only when none does. It succeeds with no stored f, and with both it leaves the stored one. `DROP FUNCTION db.f` names the stored function alone. With no database selected, an unqualified `DROP FUNCTION` looks for a loadable function alone: `IF EXISTS` makes a missing one a note, and without it the statement fails with 1305, not 1046, where none is loaded. The walk claims nothing of it (corrected 2026-10-28: it claimed 1046).

**Dependency failures happen, but the walk makes no claim about them:**
- `DROP TABLE` of a table a foreign key references (3730);
- `DROP INDEX` of an index a foreign key needs (1553).

Views are not dependencies: dropping a table a view reads succeeds.

## 5. Statements in v1

| Statement | Checks | Effects |
| --- | --- | --- |
| `CREATE DATABASE [IF NOT EXISTS] d` | d Absent (1007) | d Present, everything under it Absent but temporary tables |
| `DROP DATABASE [IF EXISTS] d` | d Present (1008) | d Absent, everything under it Absent but temporary tables; dropping the current database leaves none selected |
| `ALTER DATABASE [d]` | d Present (1049); with no name, a database selected (1046) | none |
| `USE d` | d Present (1049) | current database |
| `CREATE [TEMPORARY] TABLE [IF NOT EXISTS] t (...)` | database Present (1049) or selected (1046); t Absent (1050), the temporary one for a temporary table; within the statement: duplicate column (1060), duplicate index name (1061), duplicate foreign key name (1826, 1061), two primary keys (1068), index named `PRIMARY` (1280), identifier too long (1059); a foreign key's target a base table while `foreign_key_checks` is on (1824) | t Present (table) with exact columns, its named indexes and foreign keys Present; generated names as May-effects |
| `CREATE TABLE t LIKE s`, `CREATE TABLE t AS SELECT` | s Present (1146), even with IF NOT EXISTS; t Absent (1050) | t Present with unknown columns and indexes |
| `ALTER TABLE t ...` | t Present (1146) and a table (1347); per subcommand: | per subcommand, drops first: |
| — `ADD COLUMN c [FIRST, AFTER x]` | c Absent (1060); x Present (1054) | c Present; inline keys as in CREATE TABLE |
| — `DROP COLUMN c` | c Present (1091) | c Absent; indexes on it May-removed |
| — `CHANGE a b`, `MODIFY a`, `RENAME COLUMN a TO b` | a Present (1054); b Absent unless b is a (1060) | a moves to b |
| — `ADD INDEX/KEY/UNIQUE/FULLTEXT/SPATIAL [i]`, `ADD PRIMARY KEY`, `ADD FOREIGN KEY [f]` | i Absent (1061); a primary key the table certainly has (1068); f Absent in the database (1826); the target Present while `foreign_key_checks` is on | i, f Present; generated names May-added |
| — `DROP INDEX i`, `DROP KEY i`, `DROP PRIMARY KEY`, `DROP FOREIGN KEY f` | i Present (1091), and not dropped twice, `DROP PRIMARY KEY` and `DROP INDEX PRIMARY` alike (1091); f Present on t (1091) | i, f Absent |
| — `RENAME INDEX a TO b` | a Present (1091); b Absent (1061) | a moves to b |
| — `RENAME [TO] t2` | t2 Absent (1050); its database Present (1049; 1025 on 5.7) | t moves to t2 |
| — table options, `ALGORITHM`, `LOCK`, `ENGINE`, `COMMENT`, `ALTER COLUMN SET/DROP DEFAULT`, `ALTER INDEX VISIBLE`, `CONVERT TO`, `FORCE` | none beyond t | none |
| — partitions, `DISCARD/IMPORT TABLESPACE`, `ADD/DROP/ALTER CHECK`, `ORDER BY`, `ENABLE/DISABLE KEYS` | none beyond t | none: they change no name the walk keeps (§7) |
| — `DROP CONSTRAINT c` | none | c's foreign key and index Unknown: c may name either, or a CHECK |
| — anything else | | ends the walk |
| `RENAME TABLE a TO b, ...` | per pair: a Present (1146), b Absent (1050), b's database Present (1049); a view stays in its database (1450) | each pair moves in order, with its `<a>_ibfk_` foreign keys renamed |
| `DROP [TEMPORARY] TABLE [IF EXISTS] a, ...` | each a Present unless IF EXISTS, and a table (1051) | a and what it holds Absent; Unknown for IF EXISTS on a relation that may be a view, which it leaves |
| `TRUNCATE [TABLE] t` | t Present and a table (1146) | none |
| `CREATE [UNIQUE] INDEX i ON t`, `DROP INDEX i ON t` | t Present (1146) and a table (1347); i Absent (1061) / Present (1091) | i Present / Absent |
| `CREATE [OR REPLACE] VIEW v`, `ALTER VIEW v` | v Absent (1050), or a view for OR REPLACE (1347); ALTER: v Present (1146) | v Present (view) |
| `DROP VIEW [IF EXISTS] v, ...` | each v Present (1051) and a view (1347) | v Absent |
| `CREATE/DROP TRIGGER`, `PROCEDURE`, `FUNCTION`, `EVENT [IF [NOT] EXISTS]` | name Absent / Present per §2 (1359/1360, 1304/1305, 1537/1539), but not for an unqualified `DROP FUNCTION` (§4); a trigger's table Present (1146); a routine's or event's database Present (1049), or one selected for an unqualified name, IF EXISTS or not (1046), but for an unqualified `DROP FUNCTION` (§4) | name Present / Absent, Unknown for an unqualified `DROP FUNCTION`; a trigger marks its table (§6) |
| `INSERT`, `REPLACE`, `UPDATE`, `DELETE`, `LOAD DATA` | each target relation Present (1146) | none; see §6 |
| `SELECT`, `DO`, `VALUES`, `TABLE`, `EXPLAIN`, `SET` (other than `foreign_key_checks`), `SHOW`, `ANALYZE/OPTIMIZE/CHECK/CHECKSUM/REPAIR TABLE`, `FLUSH`, `GRANT/REVOKE` and the user and role statements, `BEGIN/COMMIT/SAVEPOINT/RELEASE`, `UNLOCK TABLES` | none | none, unless it may call a stored function (§6) |
| `SET foreign_key_checks = 0/1`, each assignment in its scope (§4) | none | session state |

## 6. Where the walk stops

- `CALL`, `PREPARE`, `EXECUTE`, `DEALLOCATE`, `HANDLER`, `XA`, `ROLLBACK [TO SAVEPOINT]`, `LOCK TABLES`, and anything not in §5.
- **Temporary tables are forgotten, and the walk goes on,** after a statement that may run code which creates or drops one:
  - DML, after its checks, on a table that has a trigger (synced or created by the change), on any table while triggers are unknown (`OtherSpecs`), and on a view, a join, or a table the walk does not know, which may be another database's, with triggers the walk does not know. Cascaded foreign key actions fire no triggers (verified), so only the statement's own target tables count.
  - A statement that may call a stored function, `CREATE TABLE ... AS SELECT` included: a qualified call; an unqualified call to a function the current database may hold, which after a `USE` of a database the change did not create is any; a read of a relation that may be a view, whose query may call one; or any call while functions are unknown (`OtherSpecs`). The walk missed the view and the `USE` (corrected 2026-10-28): `SELECT * FROM v` with v calling `q.mk()`, and `USE q; SELECT mk()`, each ran a function that created a temporary table the walk then claimed missing.
  - Neither a trigger nor a stored function may run a statement that commits: `CREATE FUNCTION` with `CREATE TABLE` in its body fails with 1422, while one that creates or drops a temporary table runs (verified on 8.0). So nothing else is forgotten.
- A routine or event body is not walked; its `CREATE` is lowered for the name alone.
- **Accepted assumption (D6):** events do not change the schema while the change runs.

## 7. Not covered (declined by scope)

Review asks for these are declined with this list:

- CHECK constraints: names, existence, and violations;
- dependency failures: dropping a referenced table (3730), an index a foreign key needs (1553), a column a foreign key uses;
- renames a table's own objects refuse, which the walk cannot list: a table with a trigger moved to another database (1435), and a rename whose `<b>_ibfk_` names another foreign key already has;
- `ALTER TABLE ... ENGINE=` of a table in a foreign key (3776);
- columns named in index or foreign key definitions (1072, 3734), and in views, defaults, generated columns, and queries;
- relation references inside queries and view bodies;
- data-dependent failures: duplicate keys, NULL into NOT NULL, conversions under the SQL mode;
- privileges, `DEFINER`, and `sql_mode`;
- partitions and tablespaces;
- MySQL 5.7's partial effects of a failed multi-table DROP;
- non-ASCII identifiers longer than 64 characters.

## 8. Budget and tests

- **Code:** about 1.2k lines of lowering, 400 of names and snapshot, and 250 of walker and plumbing (`targets.go` gains `walks` and `OtherSpecs` in its key). As built: 1330 lines of lowering (`walk_lower*.go`), 225 of snapshot, 280 of walker.
- **Oracle:** `walktest.Judge` against `mysql:8.0` with `lower_case_table_names` 0 and 1, and `mysql:8.4`. MySQL commits DDL as it runs, so the engine implements `walktest.Digester`.
- **Curated cases:** one per row of §5 and per fact in the Appendix, the 5.7/8.0 differences included as text-only claims.
- **Sweep:** templates over a colliding name pool with mixed case, temporary tables, `USE`, and `SET foreign_key_checks`, in the session's scope and the global one. CI runs it at `WALK_SWEEP_N` per `lower_case_table_names` setting, the two at once. At 500 each (seed 20261023, 8.0) it found 5247 of 7787 rejections with lctn 0 and 5119 of 7747 with lctn 1, with no false finding. With the global assignments added and the two fixes of 2026-10-27 (§2, §4), it found 5233 of 7785 and 5115 of 7749, with no false finding, in 3 to 5 minutes each. With the fixes of 2026-10-28 and templates that also give a foreign key a symbol, an index name, or both, and a UNIQUE key a symbol, it found 5297 of 7849 and 5147 of 7787, with no false finding. The oracle starts each judged session with `foreign_key_checks` on, as the target says: a pooled connection opened while a change had the global off starts with it off. Most misses are by design: statements on a database other than the target, and statements after a walk ends at a `RENAME` through a temporary or Unknown table.
- **Coverage:** `walktest.Coverage` over every row of §5.

## 9. Decisions

Decided 2026-10-23, each as recommended:

- **M1:** Bytebase's MySQL sync reads `foreign_key_checks` over the admin connection and passes it as `Target.ForeignKeyChecks` (`review.Switch`: unknown, on, off). Until Bytebase fills it, the field is unknown, and the walk checks a foreign key's target only after the change itself sets `foreign_key_checks = 1`.
- **M2:** the CI oracle runs on `mysql:8.0` with `lower_case_table_names` 0 and 1, and on `mysql:8.4`. 5.7 stays in the Appendix.
- **M3:** OceanBase comes in a follow-up PR.

The options as they were weighed:


- **M1. `foreign_key_checks` at the session's start.** What Bytebase does (origin/main b555065095):
  - **Execution** sets no session variable itself, so the session starts with the server's global default.
  - **The plain MySQL connection** (not RDS IAM or Cloud SQL) appends a data source's extra connection parameters to the DSN (`plugin/db/mysql/mysql.go`). go-sql-driver/mysql sends a parameter it does not know as `SET <name>=<value>` on connect. A data source configured with `foreign_key_checks=0` therefore runs every migration with the checks off, and so does a global default a DBA turned off.
  - **The schema dump** (`GetDatabaseDefinition`) wraps its DDL in `SET FOREIGN_KEY_CHECKS=0` and restores it at the end. That is in the change's text, which the walk follows.
  - **v1's walk-through** runs its catalog with `foreign_key_checks = 0` (`plugin/schema/mysql/walk_through.go`), so v1 never reports a missing foreign key target.
  - **Options:**
    - (a) Assume on: this would report a false failure on a data source configured with the checks off.
    - (b) Check foreign key targets only after the change sets `foreign_key_checks = 1`.
    - (c) Bytebase's MySQL sync reads `foreign_key_checks` over the admin connection, as it reads `lower_case_table_names` (`getServerVariable`, `SHOW VARIABLES`, which gives the session value, the extra parameters included). It is stored beside `MysqlLowerCaseTableNames` and passed as a new `Target.ForeignKeyChecks`.

  Recommended: (c), with (b) until the field lands. This is the pattern of D2: a session setting the target cannot know is read where Bytebase connects, not assumed.
- **M2. MySQL 5.7 in the CI oracle.**
  - (a) No: 5.7 facts stay in the Appendix as probes, with the claims that differ kept text-only.
  - (b) Yes: a third container, without `Digester`, because 5.7 is not atomic.

  Recommended: (a).
- **M3. OceanBase in this PR or the next.**
  - (a) This PR, with its authority deltas, and the DSN-gated oracle skipped until a DSN exists.
  - (b) A follow-up PR.

  Recommended: (a) if an OceanBase instance is available, else (b).

## Appendix: verified facts

MySQL 5.7.44, 8.0.46 (`lower_case_table_names` 0 and 1), and 8.4.13. "All" means every one of them.

- **`ALTER TABLE`:**
  - `ADD a, DROP a` and `DROP a, ADD a` succeed where a exists; `ADD z, DROP z` and `DROP z, ADD z` fail with 1091 where it does not (all). The same holds for indexes.
  - `RENAME COLUMN a TO c, ADD a` and `CHANGE b d, ADD b` succeed. `ADD x, RENAME COLUMN x TO y` fails with 1054. RENAME COLUMN is 8.0+.
  - `ADD INDEX k (q), ADD q` succeeds; `DROP a, ADD INDEX (a)` fails with 1072 (all).
  - Dropping the only column of an index drops the index (all).
- **Kinds and namespaces:**
  - Tables and views share a namespace (1050); the wrong kind gives 1051, 1347, and 1146 (TRUNCATE) (all).
  - Foreign key names are unique per database: 1826 on 8.0/8.4, 1022 on 5.7.
  - CHECK names are unique per database on 8.0/8.4 (3822); 5.7 accepts duplicates.
  - An index named like a foreign key's own index fails (1061). A CHECK may share an index's name.
  - Trigger names are unique per database (1359). `TR` beside `tr` is accepted on 5.7 and refused on 8.0/8.4.
  - A procedure and a function may share a name. Routine and event names ignore case (1304, 1537).
  - `PRIMARY` as an index name gives 1280. Two primary keys give 1068. `DROP PRIMARY KEY` without one gives 1091 (all).
- **Case:**
  - With `lower_case_table_names=0`, `T` and `t` are two tables and two databases. With 1, `CREATE TABLE T` fails with 1050 when t exists, `DROP TABLE T` drops t, and the same holds for views and databases.
  - Column, index, and foreign key names ignore case everywhere.
  - Names outside ASCII: see the 2026-10-27 list below. `é` and `É` are distinct table and database names only under `lower_case_table_names` 0; as column and index names they are one.
- **Names:**
  - Identifiers over 64 characters give 1059, even for `DROP TABLE` of a missing one. A table name with a trailing space gives 1103.
  - Two indexes of one name in `CREATE TABLE` give 1061, and an index named `PRIMARY` gives 1280.
  - `ADD FOREIGN KEY` with a name another table's foreign key has fails (1826; 1022 on 5.7).
- **Atomicity:**
  - `DROP TABLE t1, missing` fails with 1051. 8.0/8.4 keep t1; 5.7 drops it.
  - `RENAME TABLE a TO b, missing TO c` fails (1146; 1017 on 5.7) and keeps a, everywhere.
  - A swap through a temporary name succeeds.
- **`CREATE TABLE`:**
  - A failed `CREATE TABLE ... AS SELECT` leaves no table.
  - `CREATE TABLE IF NOT EXISTS v` on a view is a notice.
  - `CREATE TABLE IF NOT EXISTS v LIKE missing` fails with 1146.
- **Foreign keys:** to a missing table they fail with `foreign_key_checks=1` (1824; 1215 on 5.7) and are accepted with 0. A missing referenced column fails (3734; 1215).
- **Temporary tables and `USE`:**
  - A temporary table shadows a base table. `DROP TEMPORARY TABLE` of a name with only a base table fails with 1051.
  - After `USE q`, unqualified names resolve in q.
- **Databases:**
  - `CREATE TABLE`/`CREATE VIEW` in a missing database fail with 1049; `DROP TABLE` there fails with 1051, and IF EXISTS makes it a note.
  - After `DROP DATABASE` of the current database, `CREATE TABLE t` fails with 1046.
  - `RENAME TABLE`, and `ALTER TABLE ... RENAME TO`, into a missing database fail (1049; 1025 on 5.7).
  - `USE` of a missing database fails with 1049; `DROP VIEW` of a missing view with 1051.
- **Generated names:** `INDEX (a)` twice gives `a` and `a_2`. An unnamed foreign key is `t_ibfk_1` and adds an index named `a` when none serves it. An unnamed CHECK is `t_chk_1`.
- **Missing objects:**
  - `DROP TRIGGER`/`PROCEDURE`/`FUNCTION`/`EVENT` of a missing one fail with 1360, 1305, 1305, and 1539.
  - `CREATE TRIGGER` on a missing table fails with 1146.
  - `CREATE TRIGGER/PROCEDURE IF NOT EXISTS` are 8.0+.
- **Invisible primary key:** with it on, a table created without a key gets one, and `show_gipk_in_create_table_and_information_schema` (on by default) decides whether `information_schema` lists it. On the hidden key, `DROP PRIMARY KEY` fails with 1235, `ADD PRIMARY KEY` with 1068, and `ADD COLUMN my_row_id` with 1060.
- **Triggers:** a cascaded `ON DELETE CASCADE` delete does not fire the child table's trigger.
- **Verified on 8.0.46 and 8.4.13 in PR review (2026-10-23):**
  - `ALTER TABLE u DROP FOREIGN KEY f` with f on another table fails with 1091.
  - `RENAME TABLE g TO h` and `ALTER TABLE h RENAME TO k` rename `g_ibfk_1` and a user-named `g_ibfk_9` to `h_...` and then `k_...`, within a database and across; other names stay.
  - Two foreign keys named f in one `CREATE TABLE` or `ALTER TABLE` fail with 1826, or with 1061 when each needs an index of its own.
  - `REFERENCES v (...)` to a view fails with 1824. `RENAME TABLE v TO q.v` of a view fails with 1450.
  - A temporary table survives `DROP DATABASE` of its database, and `DROP TEMPORARY TABLE` finds it after the database is created again. `CREATE TEMPORARY TABLE` in a missing database fails with 1049. Its definition is checked like a base table's (1060, 1061, 1068); `IF NOT EXISTS` on an existing one is a note even then.
  - `CREATE PROCEDURE`, `CREATE FUNCTION`, `CREATE EVENT`, `CREATE VIEW`, and `ALTER EVENT ... RENAME TO` into a missing database fail with 1049. `ALTER DATABASE` naming none fails with 1046 after `DROP DATABASE` of the current one.
  - `DROP VIEW IF EXISTS t` of a table is a note (1347), not an error.
  - With `show_gipk_in_create_table_and_information_schema=OFF`, `information_schema` lists neither the hidden key nor `my_row_id`, and `ADD x AFTER my_row_id` succeeds.
  - A stored function cannot run a statement that commits (1422), but may create or drop a temporary table, and so may one called from `CREATE TABLE ... AS SELECT`; so may a trigger of another database.
  - Unqualified `DROP FUNCTION f` drops a loadable function of the name (`locking_service.so`) before a stored one; `DROP FUNCTION shop.f` drops only the stored one (1305 without it).
  - Codex round 2, also on 5.7.44:
    - On 5.7, `CREATE TRIGGER TR` beside `tr` succeeds, and `DROP TRIGGER TR` then `DROP TRIGGER tr` both succeed. 8.0 and 8.4 refuse TR (1359), drop tr for `DROP TRIGGER TR`, and then fail `DROP TRIGGER tr` (1360).
    - `CREATE EVENT `` `shop.e` ``` makes an event named `shop.e` beside `e`.
    - A foreign key to a temporary table fails (1824; 1215 on 5.7). One to a base table a temporary table shadows succeeds.
    - `DROP TABLE IF EXISTS q.v` of a view is a note, and `DROP VIEW q.v` then succeeds.
    - With no database selected, `CREATE`/`DROP`/`ALTER` of an unqualified procedure, function, trigger, or event fail with 1046, `IF EXISTS` too, but `DROP FUNCTION` (corrected 2026-10-28, on 8.0.46): `DROP FUNCTION IF EXISTS f` is a note (1305), and `DROP FUNCTION f` fails with 1305 where no loadable function f exists.
    - `DROP PRIMARY KEY, DROP PRIMARY KEY` and `DROP PRIMARY KEY, DROP INDEX `` `PRIMARY` ``` fail with 1091.
  - Codex round 3, on 8.0.46 and 8.4.13:
    - `DROP FOREIGN KEY fk1, DROP FOREIGN KEY fk1` fails with 1091.
    - `RENAME COLUMN a TO z, RENAME COLUMN b TO z`, `CHANGE a z, CHANGE b z`, `ADD z, RENAME COLUMN a TO z`, and `CHANGE a z, ADD Z` fail with 1060. A swap of two columns succeeds and keeps both, as does a swap of two indexes. `CHANGE a a ..., CHANGE a a ...` and `MODIFY a, MODIFY a` fail with 1054.
    - `MODIFY a ... PRIMARY KEY, MODIFY b ... PRIMARY KEY` on a keyless table, `CHANGE a a ... PRIMARY KEY, ADD PRIMARY KEY (b)`, and `MODIFY ... PRIMARY KEY, ADD COLUMN ... PRIMARY KEY` fail with 1068.
    - `CREATE TABLE q.child (... REFERENCES parent ...)` with shop current resolves q.parent.
    - `CREATE TABLE x (..., CONSTRAINT fk1 FOREIGN KEY ...)` with fk1 on another table fails with 1826.
    - MyISAM accepts a foreign key to a missing table, two of one name, one whose name an InnoDB table's has, and `DROP FOREIGN KEY` of any name. It keeps no constraint, only the index named after it; `CREATE TABLE ... LIKE` copies the engine.
    - `ALTER TABLE ... ENGINE=MyISAM` fails with 3776 for a table that has or is the parent of a foreign key. A foreign key to a MyISAM parent fails with 1824.
    - `RENAME TABLE tg TO q.tg` of a table with a trigger fails with 1435.
- **No failure:**
  - `ANALYZE`, `OPTIMIZE`, and `CHECK TABLE` of a missing table return a row rather than fail.
  - After `LOCK TABLES t WRITE`, DML on another table fails with 1100.
- **Verified on 8.0.46 (`lower_case_table_names` 0 and 1) and 8.4.13 in review of the TiDB copy (2026-10-27):**
  - Names outside ASCII, as columns:
    - `DROP COLUMN CAFé` drops `café`, and `ADD COLUMN café` beside `CAFÉ` gives 1060;
    - so does a column `Ä` beside `ä`, the Kelvin sign beside `k`, `İ` beside `i`, the ohm sign beside `ω`, and the angstrom sign beside `å`, and `DROP COLUMN k` and `DROP COLUMN i` drop the Kelvin-sign and `İ` columns;
    - `é` beside `e`, `ſ` beside `s`, `ı` beside `i` or `I`, `ß` beside `ss`, `ａ` beside `a`, and a decomposed `é` beside a precomposed one succeed.
  - As indexes: `KÉ` beside `ké`, the Kelvin sign beside `k`, and `İ` beside `i` give 1061, and `DROP INDEX KÉ` drops `ké`; `ſ` beside `s` and a decomposed `é` beside a precomposed one succeed.
  - As tables, views, temporary tables, and databases:
    - with `lower_case_table_names` 0, `CAFé` and `CAFÉ` beside `café`, a Kelvin-sign `tK` beside `tk`, `tİ` beside `ti`, `VÉ` beside `vé`, a temporary `XÄ` beside `xä`, and databases `DÄ` beside `dä` and `dK` beside `dk` all succeed, and `DROP TABLE TÄ` of `tä` gives 1051;
    - with 1, each of them fails (1050, 1007), and `DROP TABLE TÄ` and `DROP TABLE CAFé` drop `tä` and `café`;
    - under both, `tſ` beside `ts`, `té` beside `te`, and a decomposed `té` beside a precomposed one succeed.
  - As foreign keys: `FÉ` and `fe` beside `fé` on another table give 1826. `DROP FOREIGN KEY FÉ` drops `fé`, and `DROP FOREIGN KEY hk` drops a Kelvin-sign `hK`, while `DROP FOREIGN KEY ga` does not find `gä` (1091). A Kelvin-sign `fK` beside `fk` succeeds.
  - As triggers, routines, and events:
    - `DROP TRIGGER TRÄ`, `DROP FUNCTION FÄ`, and `DROP EVENT EÄ` drop `trä`, `fä`, and `eä`, and `CREATE PROCEDURE PÄ` beside `pä` gives 1304;
    - `tre` beside `tré` gives 1359, `pe` beside `pé` and `fne` beside `fné` 1304, and `ee` beside `eé` 1537;
    - a Kelvin-sign name beside its `k` spelling succeeds, and `DROP` of the `k` spelling fails (1360, 1305, 1539); a decomposed `é` beside a precomposed one succeeds.
  - A name ending in a space fails as a table or view (1103), a column (1166), an index or foreign key (1280), a trigger, routine, or event (1458), and a database (1102).
  - `SET`, starting from `foreign_key_checks` 1 in both scopes unless said:
    - `SET GLOBAL foreign_key_checks = 0` and `SET PERSIST foreign_key_checks = 0` leave `@@session.foreign_key_checks` 1, and a foreign key to a missing table fails (1824). After `SET foreign_key_checks = 0`, `SET @@global.foreign_key_checks = 1` leaves the session's 0, and one succeeds.
    - `SET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 0` and `SET GLOBAL sql_mode = DEFAULT, @@foreign_key_checks = 0` set the session's to 0, and the global stays 1. So do `SET PERSIST foreign_key_checks = 1, @@session.foreign_key_checks = 0` and `SET PERSIST_ONLY foreign_key_checks = 0, @@local.foreign_key_checks = 0`.
    - `SET GLOBAL sql_mode = DEFAULT, foreign_key_checks = 0` sets only the global, and so does `SET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 1, foreign_key_checks = 0`, which leaves the session's 1.
    - `SET @@global.foreign_key_checks = 1, foreign_key_checks = 0` sets the session's to 0, and `SET SESSION foreign_key_checks = 0, @@global.sql_mode = DEFAULT, foreign_key_checks = 1` sets it to 1.
    - `SET GLOBAL sql_mode = DEFAULT, SESSION foreign_key_checks = 0` sets the session's to 0, and `SET SESSION sql_mode = DEFAULT, GLOBAL foreign_key_checks = 0, foreign_key_checks = 0` only the global: the latest keyword counts.
- **Verified on 8.0.46 in the review of 2026-10-28:**
  - `CONSTRAINT c FOREIGN KEY f (a)` makes foreign key c with index c; `FOREIGN KEY f (a)` and `CONSTRAINT FOREIGN KEY f (a)` make `<table>_ibfk_1` with index f; `CONSTRAINT c FOREIGN KEY f (a)` beside `KEY k (a)` makes c and adds no index. `ALTER TABLE ... ADD` names them the same way. `CONSTRAINT c UNIQUE KEY u (a)` makes index u.
  - `FOREIGN KEY f (a)` and `UNIQUE KEY u (a)` with a 65-character f or u fail with 1059, with a `CONSTRAINT` symbol too for u; `CONSTRAINT c FOREIGN KEY f (a)` with a 65-character f succeeds, in `CREATE TABLE` and `ALTER TABLE ... ADD`.
  - After `DROP DATABASE` of the current database: `DROP FUNCTION IF EXISTS f` is a note (1305), `DROP FUNCTION f` fails with 1305, and `DROP PROCEDURE`, `DROP TRIGGER`, `DROP VIEW`, `DROP EVENT`, `DROP TABLE` (IF EXISTS or not), `DROP INDEX`, `CREATE FUNCTION`/`PROCEDURE`/`EVENT`/`VIEW`, and `ALTER EVENT`/`PROCEDURE`/`FUNCTION` fail with 1046.
  - `ALTER TABLE t RENAME TO q.t2, ADD FOREIGN KEY (a) REFERENCES p (id)` fails with 1824 when only the current database has p, and succeeds when only q has it. `ALTER TABLE t RENAME TO q.t2, ADD CONSTRAINT fk1 ...` succeeds when only the current database has a foreign key fk1, and fails with 1826 when q has one. `ALTER TABLE s1 RENAME TO s1b, ADD FOREIGN KEY (a) REFERENCES s1b (id)` fails with 1824, while `REFERENCES s2` beside `RENAME TO s2b` makes a foreign key of s2b to itself.
  - A function `q.mk()` that runs `CREATE TEMPORARY TABLE IF NOT EXISTS shop.made` creates made when a view of shop that selects `q.mk()` is read, and so does an `INSERT ... SELECT` from a view of q that calls one; after `USE q`, `SELECT mk()` runs `q.mk`. A function's `CREATE TABLE` still fails (1422).
