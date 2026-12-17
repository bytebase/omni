# WALK_THROUGH for MariaDB and TiDB: v1 scope

Status: decided and built: §6 records the decisions (2026-10-26 and 2026-10-27); MariaDB landed in #511 and TiDB in #512. Amended 2026-10-28 with the false findings a review found (§2.6, §3.6). This is step 3 of [the engines design](2026-10-22-walk-through-engines-design.md) §7, which its §5.2 and §5.3 sketch. It is written as deltas from [the MySQL v1 scope](2026-10-22-walk-through-mysql.md): what that spec says holds here unless this one says otherwise. Every fact here was verified on `mariadb:11.8.8` and `pingcap/tidb:v8.5.5`, the images the packages' oracle tests already use (Appendix).

## 1. Shape

- **One copy per engine.** Each engine gets the MySQL walk as a copy in its own review package (`mariadb/review`, `tidb/review`), since an engine never imports another. The copies keep MySQL's file layout (`walk_through.go`, `walk_snapshot.go`, `walk_lower*.go`, and the three test files), so a fix in one ports to the others by diff.
- **Deltas only where the engine differs.** Each copy changes only what §2 or §3 lists, and every delta names its verified fact in a comment.
- **The compile delta is small:** MariaDB's DROP-form classifier has no `dropCheck`, and TiDB's `AlterTableCmd` has no `NewTable`.
- **MariaDB's walk judges names alone.** What MariaDB refuses of a statement's form, `mariadb/review/walk_catalog.go` finds by replaying the change in `mariadb/catalog`, so a rule of that kind has one home, the catalog, whose `TestScriptsMatchMariaDB` holds its codes and texts to `mariadb:11.8.8`. An older release refuses the same statements and words some of them differently.
- **TiDB's walk judges names alone too.** `tidb/review/walk_catalog.go` replays the change in `tidb/catalog`, whose `TestScriptsMatchTiDB` holds its codes and texts to `pingcap/tidb:v8.5.5`. An older release takes some of what it refuses, such as a foreign key with no index to reference, which v5.0 does not check.
- **Bytebase is not changed** (decided 2026-10-26). The walk runs on what `review.Target` carries today. `ForeignKeyChecks` and `OtherSpecs` stay unset until Bytebase fills them, and the walk behaves as it does on MySQL in that case.

## 2. MariaDB (11.8)

Built in `mariadb/review` (2026-10-26). The facts this section adds to the draft, and the two it corrects, were verified on `mariadb:11.8.8` while building it; §2.5 lists them.

### 2.1 Authority

- **Relation absence is trusted** (decision N2, revisited 2026-10-30). Since Bytebase #21665 the sync lists every `TABLE_TYPE` of the namespace: `BASE TABLE`, `SYSTEM VERSIONED`, `VIEW`, and `SEQUENCE`. Bytebase's metadata is taken to be what its current sync produces, as for Oracle (O1), so a synced database lacks a relation it does not list, as on MySQL. The other `TABLE_TYPE`s are `SYSTEM VIEW`, of `information_schema` and `performance_schema` alone, and `TEMPORARY`, a session's own.
- **SEQUENCE engine tables are Unknown.** MariaDB's SEQUENCE engine, built in and enabled by default, answers for `seq_<from>_to_<to>` and `seq_<from>_to_<to>_step_<step>` in every database, and `information_schema` lists none. On 11.8.8 `SELECT` reads `seq_1_to_3` and `mysql.seq_1_to_3`, `DROP TABLE seq_1_to_4` and `CREATE TRIGGER ... ON seq_1_to_3` succeed, `CREATE TABLE seq_1_to_6` fails with 1050, and DML on one fails with 1031, not 1146. A statement's relation of such a name is one the walk cannot read (`sequenceEngineTable`), even after a `DROP TABLE` of it, after which the engine answers for the name again. A table of the name the sync lists keeps its triggers and foreign keys.
- **Trigger absence is trusted too.** The sync lists every trigger of the tables it lists, system-versioned ones included, and a trigger can be on no other relation: on a sequence it fails with 1361, and on a view with 1347 (verified on 11.8.8). The exception is a SEQUENCE engine table. A trigger on one exists (a second `CREATE TRIGGER` fails with 1359) and fires, though the statement then fails (1031), but neither `information_schema.TRIGGERS` nor `SHOW TRIGGERS` lists it, so `DROP TRIGGER` of it is a false finding the walk accepts. Foreign key names stay trusted: the walk claims a missing one only with the table's own foreign keys, which the sync lists with the table.
- **Primary key absence is trusted.** MariaDB has no invisible primary key, so `DROP PRIMARY KEY` on a table the sync lists without one fails (1091).
- **System-versioned tables:** the sync since #21665 lists one as a table, with `WITH SYSTEM VERSIONING` in its create options. Its columns are Unknown: `information_schema` does not list the hidden `row_start` and `row_end`.

### 2.2 Semantics that differ from MySQL

- **Multi-object drops are not atomic.**
  - `DROP TABLE a, missing`, `DROP VIEW v, missing`, `DROP SEQUENCE s, missing`, and `DROP TEMPORARY TABLE a, missing` drop every object that exists, then fail on the missing one (1051, 4092, 4091). `DROP TABLE t, v` drops t and fails on the view (1965).
  - A failed `CREATE OR REPLACE TABLE t` may have dropped the old t: it has after a duplicate column (1060) and a foreign key name taken (1005, errno 121), and has not after a missing `LIKE` source (1146).
  - The claim that the statement fails still holds. The oracle stops judging the change there (decision N1).
- **`CREATE TEMPORARY TABLE db.t` and `CREATE TEMPORARY SEQUENCE db.s` succeed in a missing database.** The walk checks no database for a temporary relation. With no database selected, they fail (1046).
- **`CREATE TABLE IF NOT EXISTS t LIKE missing` is a note when t exists.** MySQL checks the source first. Here the source is checked only when the table is created. A temporary table's source is checked first, as on MySQL (1146 even when the temporary table exists).
- **Trigger names compare with case.** `TR` can exist beside `tr`, as on 5.7. MySQL's spelling rule already covers this.
- **Names outside ASCII fold by other rules than MySQL's** (§2.5):
  - a column, an index, a routine, and an event fold their case (`CAFé` is `café`), and so does `DROP FOREIGN KEY`; a table under `lower_case_table_names` 0, a trigger, and a foreign key's name in its database do not;
  - `ſ` is `s` as a column and an index, and `ı` is `i` as a column, where MySQL keeps them apart, while the Kelvin sign is not `k` and `İ` is not `i`;
  - `é` is `e` as a routine and an event.

  The walk follows no such name, as on MySQL (MySQL spec §2): a statement with one ends the walk, and a synced space that lists one has no name known to be absent. Codex found the false findings of the old rule on the TiDB copy (#512).
- **`SET` scopes each assignment as MySQL does** (§2.5): `@@session.`, `@@local.`, and a bare `@@` set the session's value, after `SET GLOBAL` too, and an unprefixed name takes the statement's `GLOBAL`. A global assignment leaves the session's checks as they are. The walk follows each assignment, as on MySQL (MySQL spec §4). `SET PERSIST` is a syntax error (1064), which omni's MariaDB parser takes.
- **`DROP FOREIGN KEY` of a missing name on MyISAM fails** (1091), where MySQL accepts it. The walk still claims nothing of a non-InnoDB table's foreign keys, so this costs recall only.
- **`CREATE OR REPLACE DATABASE d` can fail when d holds a parent another of its tables references** (1451): it fails at such a parent while its child is still there, having dropped some of d's tables. `DROP DATABASE` drops them all. The walk does not claim it.
- **MySQL's `ALTER TABLE` forms that MariaDB lacks fail with 1064:** `ALTER INDEX ... [IN]VISIBLE`, `ALTER COLUMN ... SET [IN]VISIBLE` and `SET/DROP NOT NULL`, `ALTER CHECK ... ENFORCED`, and `SECONDARY_LOAD`. omni's MariaDB parser takes them, so the walk ends at them rather than claim a failure for another reason.
- **Error codes differ.** This changes only the oracle's code map:

  | Case | MariaDB code |
  | --- | --- |
  | FK name taken | 1005 (errno 121) |
  | FK to a missing table, a view, a temporary table, or a sequence | 1005 (errno 150) |
  | two FKs of one name in one statement | 1061 |
  | `DROP TABLE` of a view | 1965 |
  | `DROP VIEW` of a table, a sequence, or a missing view | 4092 |
  | database name too long | 1102 |
  | table, view, or sequence name too long | 1103 |
  | rename into a missing database | 1025 |

### 2.3 Statements added

| Statement | Checks | Effects |
| --- | --- | --- |
| `CREATE OR REPLACE TABLE t ...` | t not a view (1965); a sequence is replaced | t Present (table) with what it declares; what the old t held Absent, its foreign keys and triggers too, so a foreign key name only the old t had is free; a temporary table of the name stays |
| `CREATE OR REPLACE INDEX`, `TRIGGER`, `PROCEDURE`, `FUNCTION`, `EVENT` | none of the "already exists" checks | name Present |
| `CREATE OR REPLACE DATABASE d` | none | d Present, everything under it Absent but temporary tables; when d is the current database, none is selected after it (1046), as after `DROP DATABASE` |
| `ALTER TABLE t DROP {COLUMN, INDEX, FOREIGN KEY, CONSTRAINT} IF EXISTS x` | no presence check; a second such drop of x is a note, so the repeated-subcommand checks leave it out | x Absent; `DROP FOREIGN KEY IF EXISTS` of a name only another table has leaves that one |
| `CREATE [OR REPLACE] [TEMPORARY] SEQUENCE [IF NOT EXISTS] s` | s Absent (1050), skipped for OR REPLACE and IF NOT EXISTS; for OR REPLACE, s not a view (1965); s's database Present (1049), unless temporary | s Present, of kind sequence; OR REPLACE replaces a table or a temporary table |
| `DROP [TEMPORARY] SEQUENCE [IF EXISTS] s, ...` | each s Present (4091) and a sequence (4090; 1965 for a view). Without TEMPORARY, a temporary sequence of the name is found first and a temporary table of it passed over; with it, only a temporary sequence is found (4091) | s Absent |
| `DROP TABLE` | as on MySQL, with sequences taken as tables, temporary ones too | a sequence goes too |
| `CREATE TABLE t LIKE s` | s a table or a sequence (1347 for a view) | t is what s is: a sequence of a sequence, a system-versioned table of one, but never a temporary system-versioned table (4137) |

OR REPLACE with IF NOT EXISTS fails on the server (1221), and omni's parser rejects it too, so it is a Syntax finding.

Other kinds:
- `DROP VIEW` of a sequence fails (4092), and `CREATE OR REPLACE VIEW` of one (1347).
- A foreign key to a sequence fails (1005, errno 150).
- A known sequence in `ALTER TABLE`, `TRUNCATE`, `CREATE INDEX`, `DROP INDEX`, or `CREATE TRIGGER` ends the walk without a claim. Some `ALTER TABLE`s on a sequence succeed, so no claim is safe there.
- `ALTER SEQUENCE` is not in the table, so it ends the walk.

**System-versioned tables:** `WITH SYSTEM VERSIONING`, of the table or of a column, or `ADD SYSTEM VERSIONING`, gives a table hidden `row_start`/`row_end` columns that `information_schema` does not list. By default it also refuses most ALTERs (4119). The hidden columns act as absent to every check the walk makes: only `ADD COLUMN` of their names fails (1060), which the walk never claims, and `CHANGE`/`MODIFY` of them fails with 4130. So the MySQL lowering would hold here, but would name a column where the server refuses the versioned table. As a precaution, the walk follows neither:
- such a table's columns are Unknown;
- `ALTER TABLE` on it ends the walk, and so do `ADD`/`DROP SYSTEM VERSIONING` and the `PERIOD` subcommands on any table;
- its index names are followed: `CREATE` and `DROP INDEX` on it check them as on any table (1061, 1091);
- `LIKE` copies the versioning, `RENAME` keeps it, and `CREATE OR REPLACE TABLE` without it ends it.

### 2.4 Parser gaps (Syntax findings today; out of scope)

The server accepts these, and omni's MariaDB parser rejects them:
- `ALTER TABLE IF EXISTS`;
- `ADD COLUMN`/`ADD INDEX`/`ADD FOREIGN KEY ... IF NOT EXISTS`;
- `DROP INDEX IF EXISTS ... ON t`;
- `RENAME`/`CHANGE`/`MODIFY COLUMN IF EXISTS`;
- `RENAME TABLE IF EXISTS`;
- `ALTER ONLINE TABLE`;
- `WAIT n`;
- `CREATE VIEW IF NOT EXISTS`;
- `SET STATEMENT ... FOR`;
- `ALTER INDEX ... [NOT] IGNORED`;
- `CREATE TABLE ... SEQUENCE=1`;
- `BEGIN NOT ATOMIC` and `EXECUTE IMMEDIATE`;
- qualified event and trigger names, as in omni's MySQL parser.

The walk lowers each of them once the parser takes it. The parser also takes the MySQL forms of §2.2 that MariaDB rejects.

### 2.5 Verified while building

On `mariadb:11.8.8`, 2026-10-26:
- **Corrections to the draft:**
  - `CREATE OR REPLACE TABLE` of a sequence replaces it with a table;
  - `CREATE OR REPLACE DATABASE` of the current database leaves none selected.
- **OR REPLACE:**
  - `CREATE OR REPLACE TABLE t` with a temporary t replaces the base t and leaves the temporary one;
  - the old t's foreign key names are free for the new t, and another table's still fail (1005, errno 121);
  - its triggers go with it;
  - `CREATE OR REPLACE TRIGGER tr` of tr on another table fails with 1360, and `TR` beside `tr` is a second trigger;
  - `CREATE OR REPLACE EVENT E` replaces e;
  - `CREATE OR REPLACE DATABASE` keeps the session's temporary tables of the database;
  - OR REPLACE of a temporary table and a temporary sequence replaces either kind.
- **IF EXISTS drops:**
  - two of one name are a note; one with and one without fail (1091);
  - `DROP INDEX IF EXISTS `` `PRIMARY` ``` drops the primary key;
  - `DROP PRIMARY KEY IF EXISTS` is a syntax error.
- **Sequences:**
  - `CREATE SEQUENCE db.s` in a missing database gives 1049;
  - `RENAME TABLE` and `ALTER TABLE ... RENAME` move a sequence, to another database too;
  - `CREATE TABLE ... AS SELECT` from a sequence makes a table;
  - a temporary sequence and a temporary table share their names (1050);
  - `DROP TEMPORARY TABLE` and `DROP TABLE` drop a temporary sequence;
  - `CREATE INDEX` on a sequence gives 4086, `DROP INDEX` 1091, `CREATE TRIGGER` 1361, `TRUNCATE` 1031, and `ALTER TABLE ... COMMENT` succeeds;
  - `INSERT` into a sequence succeeds.
- **System-versioned tables:**
  - `CREATE INDEX` and `ADD INDEX` on one succeed, `DROP INDEX` of a missing index gives 1091, and `TRUNCATE` 4137;
  - with `system_versioning_alter_history=KEEP`, `AFTER row_start`, `RENAME COLUMN row_start`, and `ALTER COLUMN row_start SET DEFAULT` give 1054, `DROP COLUMN row_end` 1091, `ADD INDEX (row_start)` 1072, `ADD COLUMN row_start` 1060, and `CHANGE` or `MODIFY row_start` 4130;
  - a column's `WITH SYSTEM VERSIONING` makes the table system-versioned, and on a table that is not, in `ALTER TABLE`, fails (4124);
  - `PERIOD FOR SYSTEM_TIME` without `WITH SYSTEM VERSIONING` gives 4125, and `PARTITION BY SYSTEM_TIME` 4124;
  - `CREATE TEMPORARY TABLE ... WITH SYSTEM VERSIONING` gives 4137, and `LIKE` one strips the versioning.
- **Other:**
  - names over 64: databases 1102, tables, views, and sequences 1103, the rest 1059;
  - `CREATE TABLE x LIKE v` of a view gives 1347;
  - with no database selected, `CREATE TEMPORARY TABLE`, `CREATE SEQUENCE`, and `DROP SEQUENCE IF EXISTS` give 1046;
  - `DELETE HISTORY` of a missing table gives 1146, and of a table that is not system-versioned 4124.

In review of the TiDB copy, 2026-10-27, on `mariadb:11.8.8`:
- **Names outside ASCII, as columns:**
  - `DROP COLUMN CAFé` drops `café`, and `ADD COLUMN café` beside `CAFÉ` gives 1060;
  - so does a column `Ä` beside `ä`, `ſ` beside `s`, `ı` beside `i` or `I`, the ohm sign beside `ω`, and the angstrom sign beside `å`, and `DROP COLUMN S` drops `ſ`;
  - the Kelvin sign beside `k`, `İ` beside `i`, `é` beside `e`, `ß` beside `ss`, `ａ` beside `a`, and a decomposed `é` beside a precomposed one succeed, and `DROP COLUMN k` and `DROP COLUMN i` do not find the Kelvin-sign and `İ` columns (1091).
- **As indexes:** `KÉ` beside `ké` and `ſ` beside `s` give 1061, and `DROP INDEX KÉ` drops `ké`; the Kelvin sign beside `k` and `İ` beside `i` succeed.
- **As tables, views, temporary tables, and databases** (`lower_case_table_names` 0): `CAFé` and `CAFÉ` beside `café`, `VÉ` beside `vé`, a temporary `XÄ` beside `xä`, and databases `DÄ` beside `dä` succeed, and `DROP TABLE TÄ` of `tä` gives 1051.
- **As foreign keys:** `FÉ` and `fe` beside `fé` on another table succeed. `DROP FOREIGN KEY FÉ` drops `fé`, while `DROP FOREIGN KEY ga` does not find `gä`, nor `DROP FOREIGN KEY hk` a Kelvin-sign one (1091).
- **As triggers, routines, and events:**
  - `DROP TRIGGER TRÄ` does not find `trä` (1360), and `tre` beside `tré` succeeds;
  - `DROP FUNCTION FÄ` and `DROP EVENT EÄ` drop `fä` and `eä`, `CREATE PROCEDURE PÄ` beside `pä` gives 1304, `pe` beside `pé` and `fne` beside `fné` 1304, and `ee` beside `eé` 1537;
  - a Kelvin-sign name beside its `k` spelling succeeds, and `DROP` of the `k` spelling fails (1360, 1305, 1539).
- **SET**, starting from `foreign_key_checks` on in both scopes unless said:
  - `SET GLOBAL foreign_key_checks = 0` leaves `@@session.foreign_key_checks` on, and a foreign key to a missing table fails (1005, errno 150). After `SET foreign_key_checks = 0`, `SET @@global.foreign_key_checks = 1` leaves the session's off, and one succeeds.
  - `SET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 0` and `SET GLOBAL sql_mode = DEFAULT, @@foreign_key_checks = 0` turn the session's off, and the global stays on.
  - `SET GLOBAL sql_mode = DEFAULT, foreign_key_checks = 0` turns only the global off, and so does `SET GLOBAL sql_mode = DEFAULT, @@session.foreign_key_checks = 1, foreign_key_checks = 0`, which leaves the session's on.
  - `SET @@global.foreign_key_checks = 1, foreign_key_checks = 0` turns the session's off, and `SET SESSION foreign_key_checks = 0, @@global.sql_mode = DEFAULT, foreign_key_checks = 1` turns it on.
  - `SET GLOBAL sql_mode = DEFAULT, SESSION foreign_key_checks = 0` turns the session's off, and `SET SESSION sql_mode = DEFAULT, GLOBAL foreign_key_checks = 0, foreign_key_checks = 0` only the global.
  - `SET PERSIST` and `SET PERSIST_ONLY` give 1064.

### 2.6 Corrected 2026-10-28

On `mariadb:11.8.9`. Each item was a false finding the walk reported, now fixed and pinned by an oracle case:
- **Foreign key names.** The `CONSTRAINT` symbol names a foreign key and the index it adds; the name after `FOREIGN KEY` names both only without a symbol, and only then does a 65-character one fail (1059). omni's parser kept that name in place of the symbol; it now keeps it apart (`Constraint.IndexName`), and the walk takes the symbol, else that name. So `CONSTRAINT c FOREIGN KEY f` is c, where the walk took f.
- **A sequence renamed by `ALTER TABLE`** stays a sequence: `CREATE TABLE t2 LIKE q.s` of a sequence q.s makes one, and `ALTER TABLE t2 RENAME TO t3` keeps it one, with other subcommands and to another database too. The walk recorded t3 as a table and claimed `DROP SEQUENCE t3` fails (4090). A relation now keeps the kind the walk knows, none when it knows none, through every rename.
- **`DROP FUNCTION` with no database selected** looks for a loadable function alone, as on MySQL (MySQL spec §4): `DROP FUNCTION IF EXISTS f` is a note (1305), and `DROP FUNCTION f` fails with 1305. The walk claimed 1046 for both. The other unqualified routine, trigger, view, event, and sequence statements do fail with 1046, `IF EXISTS` too.
- **An `ALTER TABLE` that also renames its table** resolves a foreign key's unqualified parent in the database the table moves to, and its new name as a missing table (1005, errno 150). The walk checks no parent there, as on MySQL.
- **A stored function a view's query calls, or an unqualified one after `USE`,** may create a temporary table, as on MySQL (MySQL spec §6).

## 3. TiDB (8.5)

### 3.1 Names

`lower_case_table_names` is 2 and fixed. Databases, relations, and temporary tables fold, whatever `Target.LowerCaseTableNames` says. The other spaces fold as on MySQL.

**Names outside ASCII.** TiDB compares them by rules of its own for each space, and the MySQL walk's rule (two spellings are one name only when identical) does not hold. Verified:
- `CAFé` is `café` as a column, an index, a table, a view, and a sequence. `CAFÉ` is `café` too, while `é` is not `e`, `ä` is not `a`, and `ß` is not `ss`.
- `ſ` is `s` as a column but not as a table.
- `İ` is `i`, and the Kelvin sign is `k`, as a column, a table, and a database.
- A precomposed `é` and `e` with a combining accent are one table name but two column names.

The walk follows no such name:
- a statement with a name outside ASCII ends the walk (a string literal does not count);
- a synced space that lists one has no name known to be absent there, since an ASCII name may be it.

Codex found the first false finding of the old rule on #512: `CREATE TABLE x (id INT, café INT); ALTER TABLE x DROP COLUMN CAFé`.

### 3.2 Objects TiDB does not have

- Triggers, functions, and events are syntax errors.
- `CREATE PROCEDURE` and `DROP PROCEDURE [IF EXISTS]` parse and fail (8108).
- None is lowered: such a statement ends the walk, and the snapshot lists none.
- With no trigger and no stored function, no statement runs code that creates or drops a temporary table. DML never makes the walk forget them, which MySQL's walk does.
- `ALTER VIEW` parses in omni's TiDB parser, and TiDB rejects it (1064). It is not lowered, so it ends the walk (parser gap).

### 3.3 ALTER TABLE

- **Every subcommand is judged against the table as it was,** and nothing runs first. So TiDB's ALTER uses `walk.Lookups`, with no touched rule. Verified:
  - `ADD a, DROP a` fails with 1060 where a exists;
  - a swap of two columns fails with 1060;
  - `RENAME INDEX k1 TO k2, DROP INDEX k2` fails with 1061;
  - `AFTER` a column the statement adds fails with 1054, and so does `MODIFY` of one;
  - an index on a column the statement adds or drops fails with 1072 or 8200.
- **The effects apply drops and renames first,** as on MySQL. Since two subcommands on one name fail, the order matters only for the indexes a dropped column may take with it.
- **Two subcommands on one column or index fail** with 8200 ("Unsupported operate same column"). The catalog claims it. Two exceptions:
  - `DROP COLUMN IF EXISTS` of a missing column is a note, and the statement goes on without it. Two of them are two notes, and `ADD COLUMN q, DROP COLUMN IF EXISTS q` adds q. The drop takes effect only on a column that may exist.
  - `DROP FOREIGN KEY f, DROP FOREIGN KEY f` fails (1091) after it drops f. The walk claims the failure, and the oracle judges it by its code (N1).
- **Two `ADD FOREIGN KEY` of one name in one ALTER** make TiDB retry the job's rollback without end. The catalog claims it (1826), and the oracle cannot run it.
- **`RENAME TO` with any other subcommand fails** (8200), which the catalog claims. `ALGORITHM` and `LOCK` do not count: TiDB sets them aside first. Nor does a `RENAME TO` of the table's own name in any case, which TiDB drops (the sweep found `COMMENT 'x', RENAME TO a` on a succeeding, and `ADD COLUMN zz, RENAME TO U` on u succeeds).
- **Length:** TiDB checks no length in `CHANGE` or `RENAME COLUMN`, and a 65-character name succeeds there. The walk claims 1059 only for the names TiDB checks: `ADD COLUMN`, `ADD INDEX`, `ADD CONSTRAINT`, and `RENAME TO`.
- **ALTER, CREATE INDEX, DROP INDEX, or RENAME of a local temporary table fails** (8200). The catalog claims it, and the walk ends there.
- **`ALTER TABLE t RENAME TO db.t`** is a syntax error in omni's TiDB parser (gap). A quoted `` `db.t` `` is one name.

### 3.4 Foreign keys

- **Names are unique per table, not per database.** Two foreign keys of one name on one table fail (1826, either case), and a name another table has is accepted. TiDB keeps only the table's foreign key key, not the database-wide one.
- **Generated names are `fk_<n>`,** a May-effect on the table. RENAME TABLE does not rename them.
- **TiDB ignores `ENGINE`,** so every table keeps its foreign keys.
- **A foreign key to a view fails** with 3780, and one to a sequence with 3734, since a sequence has no columns. A temporary table takes no foreign key (1215, not claimed).

### 3.5 Other

- **Atomicity.** Multi-object drops are not atomic, as on MariaDB. The claim that the statement fails holds either way:
  - `DROP TABLE d1, nosuch` and `DROP TABLE nosuch, d1` drop d1 and fail (1051). So does a view or a sequence in the list.
  - `DROP VIEW` and `DROP SEQUENCE` drop every object of the list they find, and fail on one missing or of another kind (`DROP VIEW v, v` too).
  - `DROP TEMPORARY TABLE tt, nosuch` keeps tt, and `RENAME TABLE` is atomic.
  - For the oracle, this is N1 as built for MariaDB: the engine is a `walktest.PartialRejecter`. Each such form ends a curated case of its own, where Judge holds the finding to the server's error code, and the sweep generates them too. Run without the opt-in, all nine curated forms fail Judge's digest check, which shows that each changes the database.
- **`DROP VIEW IF EXISTS` of a table or a sequence fails** (1347): IF EXISTS does not cover the wrong kind. The walk claims it.
- **Sequences are synced** (Bytebase reads `information_schema.SEQUENCES`), so they are relations of kind sequence that the walk trusts.
  - `CREATE SEQUENCE [IF NOT EXISTS]`: the database must exist (1049) or be selected (1046), the name must be free (1050), and a name over 64 characters fails (1059). A temporary table of the name does not block it.
  - `DROP SEQUENCE [IF EXISTS]`: each name must be a sequence, else 4139 when missing and 1347 for another kind. IF EXISTS makes either a note. Temporary tables are not sequences.
  - `DROP TABLE` of a sequence fails (1051); `DROP TABLE IF EXISTS` leaves it with a note.
  - `ALTER TABLE` of a sequence fails with 1347 whatever the subcommand, `TRUNCATE` with 1146, `CREATE TABLE ... LIKE` with 1347, and `CREATE OR REPLACE VIEW` with 1347.
  - `RENAME TABLE` moves a sequence, to another database too.
- **`CREATE INDEX` of an expression succeeds on a view or a sequence.** So CREATE and DROP INDEX on a known view or sequence end the walk, with no kind claim.
- **No invisible primary key.** `sql_generate_invisible_primary_key` is unknown to TiDB (1193), so the absence of a primary key is trusted. `DROP PRIMARY KEY` of a table the sync lists without one fails (1091).
- **`SET foreign_key_checks` reaches the session in any scope.** `SET GLOBAL foreign_key_checks = v` and `SET @@global.foreign_key_checks = v` change the session's checks too, though `@@session.foreign_key_checks` still reads as before. A statement's assignments apply in order, and each has a scope of its own. So the walk follows every assignment of it. MySQL's walk skips a GLOBAL one. Codex found the false finding on #512: `SET GLOBAL foreign_key_checks = 1, @@session.foreign_key_checks = 0` then a foreign key to a missing table.
- **`DROP TABLE` checks no length:** `DROP TABLE IF EXISTS` of a 65-character name is a note. The walk claims only that such a table does not exist (1051).
- **`CREATE TABLE ... SELECT` fails on 8.5** (1105, not implemented). It is lowered as on MySQL, so a server that takes it is followed, and 8.5's rejection is missed.
- **`_tidb_rowid`,** the hidden row id, is Unknown on every table, as MySQL's `my_row_id` is. `ADD COLUMN` of the name fails (1166) on every table.
- **DML on a view fails** (1105, views are not updatable): not claimed.
- **`CREATE GLOBAL TEMPORARY TABLE`** is a syntax error in omni's TiDB parser (gap). The server lists such tables as `BASE TABLE`, so they sync as tables.

### 3.6 Corrected 2026-10-28

On `pingcap/tidb:v8.5.5`. Each item was a false finding the walk reported, now fixed and pinned by an oracle case:
- **Constraint names.** The `CONSTRAINT` symbol names a foreign key and its index, and a `UNIQUE` key too, as TiDB's own parser binds it (`pkg/parser/parser.y`, rule `Constraint`); the name after `FOREIGN KEY` or `UNIQUE` names them only without a symbol, and only then does a 65-character one fail (1059). So `CONSTRAINT c UNIQUE KEY u` is index c, where MySQL and MariaDB name it u. omni's TiDB parser now keeps the symbol as the name, and the name after `FOREIGN KEY` apart (`Constraint.IndexName`).
- **CHECK constraint names.** With `tidb_enable_check_constraint` off, TiDB's default, a CHECK constraint of a 65-character name is taken with a warning, in `CREATE TABLE` and `ALTER TABLE ... ADD`; with it on, the name fails (1059). The walk cannot know the setting, so it claims no length for a CHECK constraint's name. The oracle's server enforces CHECK constraints for the other rules' tests; a case with `checksOff` runs at the default.
- **The oracle's sync** now reads shop query for query as Bytebase's does (`TIDB_INDEXES`, foreign keys from `REFERENTIAL_CONSTRAINTS` joined to `KEY_COLUMN_USAGE`, `CHECK_CONSTRAINTS`, and `TABLES` kept by type), so a gap in Bytebase's sync shows as a false finding.

## 4. Not covered (beyond the MySQL spec's §7)

- **MariaDB:**
  - system-versioned history and its ALTER rules (4119), `TRUNCATE` of a system-versioned table (4137), `DELETE HISTORY` of a table that is not (4124), and application-time periods;
  - the rejections of `ALTER TABLE` and `TRUNCATE` on a sequence, and `ALTER SEQUENCE`;
  - `CREATE OR REPLACE TRIGGER` of a name on another table (1360);
  - `CREATE OR REPLACE TABLE` of a referenced parent (1451), and `CREATE OR REPLACE DATABASE` of a database holding one (1451);
  - `DROP TRIGGER` of a case variant of a trigger's name (1360), and of a trigger the sync does not list;
  - the MySQL `ALTER TABLE` forms MariaDB rejects (1064), at which the walk ends.
- **TiDB:**
  - clustered-index rules (`DROP PRIMARY KEY` of a clustered key, 8200; `MODIFY ... PRIMARY KEY`, 8200);
  - index columns added or dropped in the same ALTER (1072, 8200);
  - two subcommands on one column the text does not show, such as `ALTER COLUMN a SET DEFAULT 1, MODIFY a` or `DROP COLUMN IF EXISTS a, DROP COLUMN a` (8200);
  - check constraints, including `DROP CONSTRAINT` of a missing one (3940 while checks are on) and a name over 64 characters (1059 while checks are on);
  - `ALTER SEQUENCE`, which ends the walk;
  - DML on a view or a sequence (1105, 1054);
  - a generated foreign key name a later named one takes (1215);
  - placement policies, TiFlash replicas, cached tables, and `BATCH` DML, which end the walk;
  - stored procedures (8108).

## 5. Budget and tests

- **Code:** per engine, the MySQL walk copied (about 1.9k lines) plus its deltas: about 250 lines for MariaDB, about 150 for TiDB.
- **Oracle:** `walktest.Judge` against `mariadb:11.8.8` and `pingcap/tidb:v8.5.5`, with curated cases for every delta row and every Appendix fact.
- **Sweep:** one per engine at `WALK_SWEEP_N`. The MySQL sweep takes about 3 minutes at 500, so each engine adds about 1.5 minutes.
- **Unit and coverage tests:** as on MySQL.
- **MariaDB as built:**
  - the walk is 2462 lines against MySQL's 2172, so the deltas are about 290 lines, over the 250 budgeted: sequences took 140;
  - the oracle runs every curated case on the sync since Bytebase #21665 and on the one before it; the second holds precision alone, since it hides the base's sequence and system-versioned table. It found 194 of 230 rejections on the first and 181 of 228 on the second, with no false finding. On the plain MySQL copy, wired the same way, the delta cases report false findings or miss what they pin;
  - the sweep runs the two syncs by turns. At 500 (seed 20261026) it found 1238 of 6811 rejections, with no false finding, in under 3 minutes. With the global assignments added and the two fixes of 2026-10-27 (§2.2), it found 1233 of 6784, with no false finding, in under 5 minutes. With the fixes of 2026-10-28 (§2.6) and the constraint-name templates, it found 1287 of 6965, with no false finding. Recall is low by design: most misses are names the walk does not know, since relation and trigger absence is untrusted, and databases other than the target;
  - `walktest` gained `PartialRejecter` (decision N1).
- **TiDB as built:**
  - 1320 lines of lowering, 204 of snapshot, 278 of walker. Against the MySQL copy, 655 lines went (triggers, routines, events, engines, generated `<table>_ibfk_` names, the database-wide foreign key space) and 285 came (sequences, the ALTER TABLE deltas, the comments naming each verified fact).
  - the oracle found 196 of 219 rejections in the curated cases, with no false finding. On the plain MySQL copy, wired the same way, 22 of the first 36 cases fail with false findings or misses; the 14 that pass cover what TiDB shares with MySQL;
  - the sweep at 500 (seed 20261026) found 5346 of 8009 rejections, with no false finding, in 3 to 6 minutes depending on the devbox's load. It found one false finding while the walk was built, `COMMENT 'x', RENAME TO a` on a, now fixed and pinned. Codex found two more in review, names outside ASCII (§3.1) and GLOBAL `foreign_key_checks` (§3.5). With the fixes of 2026-10-28 (§3.6), the sync mirrored from Bytebase's, and the constraint-name templates, it found 5409 of 8161, with no false finding.

## 6. Decisions

Decided 2026-10-26 for MariaDB: N1, N2, and N3 as recommended, and N4 as one PR per engine, since the two are built in parallel. Decided 2026-10-26 and 2026-10-27 for TiDB: N1 as built for MariaDB, and N3 and N4 as recorded below. The options as they were weighed:

- **N1. MariaDB's non-atomic drops in the oracle.**
  - Recommended: `walktest` gains an opt-in for an engine whose rejected statement can change the database. `Judge` then stops judging a change at such a statement, after counting it, instead of failing.
  - Alternative: keep `Judge` strict, and keep multi-object drops of a missing name out of MariaDB's cases and sweep.
  - As built: `walktest.PartialRejecter`. A finding on such a statement must name the server's error code, since the catalog no longer shows the facts before it. A failed `CREATE OR REPLACE TABLE` that dropped the old table is judged the same way.
  - TiDB (decided 2026-10-27): TiDB's multi-object drops and a repeated `DROP FOREIGN KEY` are not atomic either (§3.5). Its oracle first kept them out of its cases and sweep. Once `PartialRejecter` landed with MariaDB, it became one too, and judges them on the server.
- **N2. MariaDB relation absence stays untrusted (D5)** while Bytebase is not changed.
  - Recommended: so, at the cost of every "table does not exist" claim about a synced MariaDB database.
  - The alternative, trusting it, has a false finding for every sequence or system-versioned table the sync drops.
  - As decided: Bytebase #21665 now syncs both, but the target does not say which sync it comes from. A `review.Target` switch, off by default, may later let Bytebase say so. Trigger absence waits for the same switch (§2.1).
  - Revisited 2026-10-30: Bytebase's metadata is taken to be what its current sync produces, the rule decided for Oracle (O1) on 2026-10-28, so relation and trigger absence are trusted (§2.1). The oracle mirrors the current sync alone. The sweep at 500 (seed 20261026) found 4339 of 6941 rejections, where main, running both syncs by turns, found 1282 of 6956; neither had a false finding.
- **N3. Oracle settings.**
  - Recommended: MariaDB with `lower_case_table_names` 0 only, since the folding is MySQL's code, which runs on mysql 8.0 with 1.
  - TiDB as it ships (2).
  - TiDB: decided 2026-10-26 as recommended. The oracle runs `pingcap/tidb:v8.5.5` with `lower_case_table_names` 2, the only setting TiDB has.
- **N4. Delivery.**
  - Recommended: one PR for both engines, as D7's step 3, with a commit each.
  - The parser gaps of §2.4 and §3.3/§3.5 go to their own PRs afterwards.
  - TiDB: decided 2026-10-26. TiDB is one PR of its own, since MariaDB is built in parallel and lands in its own PR. The TiDB parser gaps (`RENAME TO db.t`, `CREATE GLOBAL TEMPORARY TABLE`, `SET @@session.x = ON`, and `ALTER VIEW`, which the parser takes and TiDB rejects) go to later PRs.

## Appendix: verified facts

MariaDB 11.8.8 and TiDB v8.5.5, 2026-10-26.

- **MariaDB, ALTER TABLE.** It runs drops first, as MySQL does:
  - `ADD z, DROP z` fails with 1091;
  - `ADD a, DROP a` succeeds where a exists;
  - a column swap keeps both;
  - `RENAME INDEX k1 TO k2, DROP INDEX k2` leaves k2;
  - `ADD INDEX kq (q), ADD q` succeeds.

  Repeated forms fail:
  - a second DROP COLUMN, DROP FOREIGN KEY, or DROP PRIMARY KEY with 1091;
  - a second ADD COLUMN with 1060;
  - two renames to one name with 1060;
  - `PRIMARY` as an index name with 1280;
  - a second primary key with 1068.
- **MariaDB, foreign keys.**
  - A name another table's FK has fails with 1005 (errno 121), either case.
  - Two of one name in a CREATE fail with 1061.
  - An FK to a missing table, a view, or a temporary table fails with 1005 (errno 150), and `foreign_key_checks=0` accepts the missing one.
  - `DROP FOREIGN KEY` of another table's name fails with 1091.
  - `RENAME TABLE child TO kid` renames `child_ibfk_1` to `kid_ibfk_1`.
  - MyISAM and Aria accept an FK to a missing table and keep none. MyISAM fails `DROP FOREIGN KEY` of a missing name with 1091.
- **MariaDB, drops and kinds.**
  - `DROP TABLE d1, nosuch` fails with 1051 and drops d1. `DROP TABLE d5, nosuch, d6` drops d5 and d6.
  - `DROP VIEW v, nosuch` fails with 4092 and drops v.
  - `DROP TEMPORARY TABLE tt1, nosuch` drops tt1.
  - `RENAME TABLE d2 TO d3, nosuch TO d4` fails with 1146 and keeps d2.
  - `DROP TABLE` of a view gives 1965, `DROP VIEW` of a table 4092, and `TRUNCATE` of a view 1146. `ALTER TABLE` and `CREATE INDEX` on a view give 1347.
  - `DROP VIEW IF EXISTS t` of a table and `DROP TABLE IF EXISTS v` of a view are notes.
- **MariaDB, other behavior.**
  - Case: `CREATE TRIGGER TR` beside `tr` succeeds. `P` beside `p` fails with 1304, and `E` beside `e` with 1537.
  - Temporary tables: one survives `DROP DATABASE` of its database. `CREATE TEMPORARY TABLE gone.tmp` in a missing database succeeds. One shadows a base table as on MySQL.
  - `OR REPLACE`:
    - `CREATE OR REPLACE TABLE` replaces a table; on a view it fails with 1965, on a referenced parent with 1451;
    - with IF NOT EXISTS it fails with 1221, and with `LIKE` a missing table with 1146;
    - `OR REPLACE` of an index, trigger, procedure, function, event, database, or sequence succeeds, except a trigger of a name on another table (1360).
  - Sequences:
    - a table, sequence, or view of a sequence's name fails with 1050, and `CREATE SEQUENCE IF NOT EXISTS` is a note;
    - `DROP SEQUENCE` of a table gives 4090, and of a missing one 4091;
    - `DROP TABLE` drops a sequence;
    - `DROP VIEW` of one gives 4092, `TRUNCATE` 1031, and `ALTER TABLE ... ADD COLUMN` 4086;
    - information_schema lists `TABLE_TYPE = 'SEQUENCE'`.
  - System versioning: information_schema lists `SYSTEM VERSIONED` and no `row_start`/`row_end`. ADD or DROP COLUMN fails with 4119.
  - IF EXISTS forms: `DROP COLUMN`/`DROP INDEX`/`DROP FOREIGN KEY ... IF EXISTS` of a missing one, and `ALTER TABLE IF EXISTS` of a missing table, are notes.
  - Names and databases:
    - a column or index name over 64 gives 1059, a table name 1103;
    - moving a view to another database gives 1450, and a table with a trigger 1435;
    - a rename into a missing database gives 1025;
    - with no database selected, CREATE TABLE, ALTER DATABASE, and CREATE PROCEDURE give 1046.
- **TiDB, settings and objects.**
  - `foreign_key_checks` is 1 by default, `lower_case_table_names` 2, and clustered indexes on.
  - `CREATE TABLE T` beside t, `CREATE DATABASE SHOP` beside shop, `ADD COLUMN A` beside a, and `CREATE VIEW V` beside v all fail.
  - Triggers, functions, and events are 1064; procedures 8108.
- **TiDB, ALTER TABLE.**
  - What fails:
    - `ADD z, DROP z` gives 1091 and `ADD a, DROP a` 1060;
    - a column swap and `CHANGE b b2, ADD b` give 1060;
    - `DROP c, ADD c` gives 1060, and `DROP INDEX i, ADD INDEX i` 1061;
    - two renames to one name, a second DROP, a second ADD, and `MODIFY a, MODIFY a` give 8200;
    - `RENAME INDEX k1 TO k2, DROP INDEX k2` gives 1061;
    - `ADD y1, ADD y2 AFTER y1` and `CHANGE a a2, ADD y4 AFTER a2` give 1054;
    - `ADD INDEX kq (q), ADD q` and `ADD e, ADD INDEX ke (e)` give 1072;
    - `RENAME TO` with another subcommand gives 8200;
    - `DROP PRIMARY KEY` of a clustered key gives 8200;
    - a second primary key gives 1068;
    - ALTER or RENAME of a local temporary table gives 8200.
  - What succeeds: `DROP INDEX j, ADD INDEX jj (b)`; `ADD y1, CHANGE a a2`; `ADD PRIMARY KEY` on a keyless table.
- **TiDB, foreign keys.**
  - `ADD CONSTRAINT fk1` on a table whose fk1 another table has succeeds, as does `CREATE TABLE x (CONSTRAINT fk1 ...)`.
  - These fail with 1826: `FK1` on the table that has fk1; two of one name in one statement; `DROP FOREIGN KEY fk_1, ADD CONSTRAINT fk_1`.
  - Generated names are `fk_1`, and `RENAME TABLE child TO kid` keeps them.
  - An FK to a missing table or a temporary table gives 1824, and `foreign_key_checks=0` accepts the missing one.
  - `ENGINE=MyISAM` is ignored, so the FK is enforced (1824).
- **TiDB, drops, temporary tables, and the rest.**
  - Atomicity: `RENAME TABLE d2 TO d3, nosuch TO d4` fails and keeps everything. A swap through a temporary name succeeds. (Corrected while building the walk: `DROP TABLE d1, nosuch` drops d1; see §3.5.)
  - Views: `DROP TABLE` of a view gives 1051, `DROP VIEW` of a table 1347, and `DROP VIEW IF EXISTS` of a table 1347. `ALTER TABLE` and `CREATE OR REPLACE VIEW` of the wrong kind give 1347.
  - Temporary tables: one shadows a base table and survives `DROP DATABASE`. `CREATE TEMPORARY TABLE gone.tmp` gives 1049. A `GLOBAL TEMPORARY` table is a `BASE TABLE`, and `CREATE TABLE` of its name gives 1050.
  - Sequences: a table or sequence of a sequence's name gives 1050. `DROP SEQUENCE` of a table gives 1347, and `DROP TABLE` of a sequence 1051.
  - Other statements:
    - `CREATE TABLE ... SELECT` gives 1105;
    - `CREATE TABLE IF NOT EXISTS t LIKE missing` gives 1146, as on MySQL;
    - names over 64 give 1059;
    - a rename into a missing database gives 1025, and moving a view to another database 1450;
    - with no database selected, CREATE TABLE and ALTER DATABASE give 1046.
- **TiDB, verified while building the walk** (v8.5.5, 2026-10-26):
  - Drops: `DROP TABLE d1, nosuch`, `DROP TABLE nosuch, d1`, `DROP TABLE t, v`, and `DROP TABLE t, s` drop the base tables and fail with 1051. `DROP VIEW v, nosuch`, `DROP VIEW IF EXISTS v, t`, and `DROP VIEW v, v` drop v. `DROP SEQUENCE s1, nosuch` drops s1 (4139). `DROP TEMPORARY TABLE tt, nosuch` keeps tt.
  - ALTER TABLE:
    - `DROP COLUMN IF EXISTS zz` of a missing column is a note (1091). `DROP COLUMN IF EXISTS zz, DROP COLUMN IF EXISTS zz` is two notes, and `ADD COLUMN q, DROP COLUMN IF EXISTS q` adds q. `DROP COLUMN IF EXISTS a, DROP COLUMN a` gives 8200.
    - `DROP FOREIGN KEY fk1, DROP FOREIGN KEY fk1` gives 1091 and drops fk1. `ADD CONSTRAINT f2 FOREIGN KEY ..., ADD CONSTRAINT F2 FOREIGN KEY ...` leaves the DDL job retrying its rollback (1553) without end.
    - `ALGORITHM` and `LOCK` beside `RENAME TO` succeed; `COMMENT`, `ENGINE`, `FORCE`, `ADD COLUMN`, `RENAME INDEX`, and a second `RENAME TO` give 8200. Beside a `RENAME TO` of the table's own name, in any case, any subcommand succeeds.
    - `DROP PRIMARY KEY, ADD PRIMARY KEY (a)` and `DROP INDEX PRIMARY, ADD PRIMARY KEY (b)` give 1068. `RENAME TABLE u TO U` gives 1050, and `RENAME TABLE u TO u` too.
    - `CHANGE a` and `RENAME COLUMN b TO` a 65-character name succeed, as does `RENAME INDEX`. `ADD COLUMN`, `ADD INDEX`, `ADD CONSTRAINT`, `CREATE INDEX`, `RENAME TABLE`, and `RENAME TO` of one give 1059.
    - `ADD INDEX k (c), DROP COLUMN c` and `DROP COLUMN b, ADD INDEX k2 (b)` give 8200, as do `ALTER COLUMN d SET DEFAULT 1, MODIFY d` and `MODIFY a ... PRIMARY KEY`.
    - `ALTER TABLE` of a local temporary table, `CREATE INDEX` and `DROP INDEX` on one, and `RENAME TABLE` of one give 8200.
    - `RENAME INDEX nosuch TO x` and `ALTER INDEX nosuch INVISIBLE` give 1176. `RENAME INDEX i TO PRIMARY` succeeds.
  - Primary keys: `sql_generate_invisible_primary_key` gives 1193. `DROP PRIMARY KEY` and `DROP INDEX PRIMARY` of a keyless table give 1091, also when it has a NOT NULL UNIQUE key, which `TIDB_INDEXES` lists under its own name.
  - `_tidb_rowid`: `ADD COLUMN` of it gives 1166 on every table; `AFTER` it gives 1054, and `DROP COLUMN` of it 1091.
  - Sequences:
    - `CREATE SEQUENCE` of a table's, view's, or sequence's name gives 1050, either case. IF NOT EXISTS makes it a note. In a missing database it gives 1049, with no database selected 1046, and a 65-character name gives 1059.
    - `DROP SEQUENCE nosuch` gives 4139 (a 65-character name too), of a table or view 1347, and with no database 1046. IF EXISTS makes 4139 and 1347 notes.
    - A temporary table neither blocks `CREATE SEQUENCE` of its name nor is found by `DROP SEQUENCE`.
    - `DROP TABLE IF EXISTS` of a sequence is a note that keeps it. `DROP VIEW` and `DROP VIEW IF EXISTS` of one give 1347.
    - `ALTER TABLE` of a sequence gives 1347 for every subcommand tried, `RENAME TO` included; `TRUNCATE` 1146; `CREATE TABLE ... LIKE` 1347; a foreign key to it 3734 (a missing column).
    - `CREATE INDEX k ON s ((1 + 1))` succeeds, as does `DROP INDEX k ON s` then. `RENAME TABLE s TO q.s` moves it.
    - `information_schema.TABLES` lists it as `SEQUENCE`, and `COLUMNS` lists no column of it.
  - Views: `CREATE INDEX k ON v ((1 + 1))` succeeds. A foreign key to a view gives 3780, its column types matching or not. `ALTER VIEW` gives 1064. `INSERT INTO v` gives 1105.
  - Other:
    - `DROP TABLE` of a 65-character name gives 1051, and IF EXISTS makes it a note.
    - `CREATE PROCEDURE`, `DROP PROCEDURE`, and `DROP PROCEDURE IF EXISTS` give 8108, with no database selected too.
    - `CREATE INDEX IF NOT EXISTS i` of an existing i is a note.
    - Generated foreign key names count per table: two unnamed ones are fk_1 and fk_2, and an ALTER adds fk_3. A user-named fk_1 followed by an unnamed one gives fk_2, and the other order fails with 1215. A foreign key adds an index of its own name.
    - With checks off, `DROP CONSTRAINT` of a foreign key, a unique key, or a missing name is a warning that drops nothing. With checks on, a missing name gives 3940.
    - A local temporary table is not in `information_schema.TABLES`, and `SHOW CREATE TABLE` reads it as `CREATE TEMPORARY TABLE`. `CREATE TEMPORARY TABLE TT` beside tt gives 1050.
- **TiDB, verified in PR review** (v8.5.5, 2026-10-27):
  - Names outside ASCII, as columns:
    - `DROP COLUMN CAFé` drops `café`, and `ADD COLUMN café` after `ADD COLUMN CAFÉ` gives 1060;
    - `ADD COLUMN` of `ſ` beside `s`, of `İ` beside `i`, and of the Kelvin sign beside `k` give 1060;
    - `é` beside `e`, `ä` beside `a`, `ß` beside `ss`, `ａ` beside `a`, and a decomposed `é` beside a precomposed one succeed.
  - As tables:
    - `DROP TABLE CAFé` drops `café`, `DROP TABLE Ü` drops `ü`, `DROP TABLE q.STRAßE` drops `q.straße`, and `DROP VIEW VÉ` and `DROP SEQUENCE SÉ` drop `vé` and `sé`;
    - `CREATE TABLE` of `tİ`, of a Kelvin `tK`, and of a decomposed `té` beside the folded or precomposed name gives 1050, while `tſ` beside `ts` succeeds.
  - Other spaces: a database `Ä` beside `ä`, or `k` beside a Kelvin one, gives 1007. A temporary `TÄ` beside `tä` gives 1050. A foreign key `FÉ` beside `fé` gives 1826, and `DROP FOREIGN KEY FÉ` drops `fé`. `DROP INDEX KÉ` drops `ké`.
  - SET:
    - After `SET foreign_key_checks = 0`, `SET GLOBAL foreign_key_checks = 1` makes `CREATE TABLE` and `ALTER TABLE ... ADD FOREIGN KEY` to a missing table fail (1824), with `@@session.foreign_key_checks` still 0.
    - After `SET foreign_key_checks = 1`, `SET @@global.foreign_key_checks = 0` lets both succeed, with `@@session` still 1.
    - `SET GLOBAL foreign_key_checks = 0, @@session.foreign_key_checks = 1` leaves the checks on, and `SET @@session.foreign_key_checks = 1, @@global.foreign_key_checks = 0` leaves them off.
    - `SET GLOBAL foreign_key_checks = 1, foreign_key_checks = 0` sets `@@session` to 0.
    - `SET PERSIST` is a syntax error (1064).
