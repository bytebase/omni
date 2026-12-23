# MySQL DDL behavior across releases

Status: 2026-12-22. Built and recorded: 37 targets, 1,734 written cases, 10,030 to 11,324 generated cases per target. Open: holding omni's catalog to the answers, as for PostgreSQL (D4 there).

This is the MySQL counterpart of [the PostgreSQL corpus](2026-12-17-pg-ddl-behavior-across-releases-design.md), and it is written as a difference from that one: what carried over, what MySQL forced to change, and what the recordings found. [The corpus's README](../../mysql/catalog/testdata/exec/README.md) says how to write a case and how to record. Counts here are measured on the recording this document ships with.

## 1. Summary

**For every statement that creates, changes or drops a database or an object inside one, record on each MySQL release Bytebase meets, and under each `lower_case_table_names` setting, what one statement does to `INFORMATION_SCHEMA` and to the objects' `SHOW CREATE` text, or how the release refuses it, and which function in the server raised the refusal.**

```text
MySQL source, per release ──▶ error sites (file, function, errno) ─────┐
mysql-test --error examples ─▶ refusals each needing a case ──────────┤
sql_yacc.yy, per release ────▶ grammar forms each needing a case ─────┤
                                                                      ▼
fixture + cases ──▶ generator ──▶ cases ──▶ release build × 2 ──▶ answers ──▶ checks
                                            debug build ────────▶ sites and forms
```

No omni code records an answer or judges one. The release build answers; the debug build names each refusal's function from its call trace and each statement's grammar reductions from its parser trace.

| Term | Meaning |
| --- | --- |
| Target | A release and a profile: `8.0.46/lctn1` |
| Profile | `lower_case_table_names` 0, 1 or 2 (`lctn0` to `lctn2`), fixed when a server initializes |
| Representative release | 5.7.16, 5.7.44, 8.0.46, 8.4.13, 9.7.4: recorded under every profile, with sites and forms |
| Boundary release | An 8.0 minor whose answers differ from the minor before it, recorded under `lctn0` on the release build only (§4) |
| Case | A statement, with its setup and what it means to show (`cases/<family>.tsv`) |
| Mutation | A case the generator derives from a success case by breaking one precondition |
| Answer | What the release did: the result, `SHOW WARNINGS`, and every row of the readout that changed |
| Site | The function and errno a refusal came from, as the debug build's trace names it |
| Form | One alternative of a grammar rule, as the debug build reduces it |
| Sweep | The written cases run once on every 8.0 minor, by image tag, writing nothing |

**What this does not claim:**
- **Permissions.** Every case runs as `root`. The sites a non-root user reaches are waived as `privilege`.
- **Server settings other than the profile.** Each server runs with its image's defaults, so `sql_mode` is each release's default. A setting a session can change is set in a case's setup.
- **Accounts, tablespaces, servers, resource groups, the instance.** Out of scope, and the grammar check exempts their forms.
- **Patch releases between the pins.** 8.0's minors are swept (§4). 5.7's, 8.4's and 9.7's are not.
- **That the error sites are complete.** They are read from the source by a text search (§7.2). An answer whose site the search did not list fails the check, so a miss shows as soon as a case reaches it, not before.

## 2. What carried over from PostgreSQL, and what did not

The engine-neutral layer moved into `enginetest/ddlcorpus`: versions, ranges and targets, the case file and its intents, templates and their markers, answers, the answer, setup and index files, and row snapshots with their deltas. PostgreSQL still uses its own copy in `pg/internal/ddlcorpus`, and switches after its D4.

| | PostgreSQL | MySQL |
| --- | --- | --- |
| Readout | Every system catalog, rows named through OIDs | `INFORMATION_SCHEMA` and `SHOW CREATE`. The data dictionary tables are hidden from a release build (`mysql.tables` gives 3554), and a debug build's DD has 105 columns no I_S view reads, of which the 19 that mean something either show in `SHOW CREATE` or are noise (§5.2) |
| Isolation | A clone of a template database per case | No template databases. The fixture is dropped and built again before every case, on a server of the worker's own |
| Determinism | A second run, reversed, with OIDs spent | A second run on other servers, reversed |
| Where a refusal came from | The server sends function, file and line | The protocol carries errno, SQLSTATE and message only, and in `sql_table.cc` 172 of 249 `my_error` calls share their errno with another. The debug build's DBUG trace names the innermost traced function at the error |
| Grammar forms | Parse trees from `debug_print_parse` | bison reductions from `SET debug='d,parser_debug'` |
| Coverage of the source | (Entry group, site) pairs over a call graph | Error sites per release, each reached or waived (D3) |
| Releases | One pin per major | A pin per series, plus every 8.0 minor that changes an answer |
| Settings | None | `lower_case_table_names` 0, 1, 2 |

## 3. Cases

1,734 written cases in 15 files: ALTER TABLE by what it changes (columns, indexes, constraints, partitions, table options), CREATE TABLE, CREATE and DROP INDEX, DROP, RENAME and TRUNCATE TABLE, databases, views, triggers, routines, events, and 9.7's libraries and masking policies. The generator writes 10,030 to 11,324 cases per target from them, the fewest on 5.7.16 under `lctn1` and the most on 8.0.46 under `lctn0`. The case format, templates and mutations are the README's.

Where the cases came from:
- **The families**, one success case per form a statement takes, and a case for each precondition the source checks.
- **The grammar forms no case reached** (§7.1), about 45 cases.
- **mysql-test.** Each `--error` in 8.0.46's suite paired with the DDL statement after it. 630 pairs had no case; triage turned 363 of them into cases and classed the rest (`mtr.tsv`).
- **Error sites no case reached** (§7.2). Four triages of 698 unreached sites drafted 168 cases and classed the rest as waivers.

Every case runs as one session. Its setup is one string of statements the server runs as a multi-statement; what it changed is recorded in `setups/`.

**The fixture** (`fixture/`) is three databases: `rel` holds the objects the cases change, `other` what a case reaches across databases, and `db_latin1` a database whose character set is not the server's. A file named `name@<range>.sql` runs on the releases of its range: 5.7 lacks CHECK constraints and expression defaults, 8.0.13 adds the latter. `90-statistics.sql` runs `ANALYZE TABLE` on every table: a copying ALTER's next AUTO_INCREMENT value depended on whether background statistics had run.

## 4. Releases and profiles

**Representative releases.** 5.7.16 is the oldest 5.7 that Docker 29 still pulls and the oldest Bytebase supports. 5.7.44 is 5.7's last. 8.0.46, 8.4.13 and 9.7.4 are the newest of each series. Their debug builds:

| Release | Debug build |
| --- | --- |
| 5.7.16 | `mysqld-debug` in the image (Debian) |
| 5.7.44 | The el7 server RPM, which holds `mysqld-debug`; the image deletes it |
| 8.0.46, 8.4.13, 9.7.4 | `mysql-community-server-debug` el9 RPMs |

The recorder builds an image from the pin with the package installed, once per machine (`omni-mysql-debug:<tag>-<digest>-<package>`), and runs `mysqld-debug` in it. The debug build asserts when its data directory is the mount point, so it initializes into a subdirectory.

**Boundary releases.** 8.0's minors added DDL features until 8.0.33, so one pin for 8.0 would misstate 8.0.11 to 8.0.45. A sweep ran the written cases on all 36 minors under `lctn0` and compared each minor with the one before it, ignoring readout columns a minor lacks. The minors where answers changed are the table's. Its counts come from the recording: the written cases whose answer differs from the boundary before, with 8.0.46 standing for 8.0.42:

| Minor | Cases whose answer changed | What changed, among others |
| --- | --- | --- |
| 8.0.11 | | The first 8.0 GA |
| 8.0.12 | 125 | `ALGORITHM=INSTANT` (1800 before); foreign key refusals get their own codes instead of 1215 (1821, 1822, 1824, 3733, 3734); SPATIAL index checks (1687, 3728, 3729); `CONVERT TO CHARACTER SET DEFAULT`; `INNODB_COLUMNS` lists a partitioned table's columns under its first partition, not its last |
| 8.0.13 | 108 | Functional key parts and expression defaults (1064 before; 3753 to 3774); `ALTER COLUMN … SET DEFAULT` on a generated column refused (1221) |
| 8.0.14 | 26 | Foreign key column type mismatches get 3780 (1215, 1832, 1833 before); a functional index on a row value (3800); `fts_` table names reserved (1103) |
| 8.0.16 | 103 | CHECK constraints enforced (3812, 3821, …); `SHOW CREATE DATABASE` adds `DEFAULT ENCRYPTION` |
| 8.0.17 | 42 | Multi-valued indexes; deprecation warnings for display widths, `FLOAT(M,D)`, `BINARY` as an attribute; a partition key column dropped or renamed gets 3855 (1054 before) |
| 8.0.18 | 62 | `INNODB_COLUMNS` lists every partition's columns; dropping and adding back a CHECK constraint in one statement |
| 8.0.19 | 516 | Integer display widths leave `COLUMN_TYPE` and `SHOW CREATE` (`int(11)` → `int`); InnoDB writes partition names `#p#`; `DROP CONSTRAINT` and `ALTER CONSTRAINT` of any kind (3939 to 3941); `TABLE` and `VALUES` as queries; a foreign key `ON … SET DEFAULT` accepted (1215 before) |
| 8.0.20 | 1 | `SHOW CREATE VIEW` of a `JSON_TABLE` |
| 8.0.21 | 21 | `ENGINE_ATTRIBUTE` and `SECONDARY_ENGINE_ATTRIBUTE`; `CREATE TABLE … START TRANSACTION` (3978, 3979); `DATA DIRECTORY` in a known directory (3121) |
| 8.0.22 | 10 | `ALTER DATABASE … READ ONLY` |
| 8.0.23 | 20 | Invisible columns (4028); `AUTOEXTEND_SIZE` (4023 to 4026) |
| 8.0.24 | 7 | `AUTOEXTEND_SIZE` up to 4096M; `SHOW CREATE TABLE` writes `utf8mb3`; `ALTER COLUMN … SET DEFAULT TIMESTAMP '…'` on a `DATETIME` column refused (1067) |
| 8.0.26 | 1 | Warnings write `utf8mb3` |
| 8.0.27 | 13 | A functional index's hidden column is named `!hidden!<index>!<n>!0`, not a hash; dropping one gets 3755; a column named like one refused (1815) |
| 8.0.28 | 14 | Invalid strings in comments and bodies get 4088 and 4089 (1300 and 3507 before); `ADD COLUMN … VIRTUAL DEFAULT` naming itself crashes the server, until 8.0.33; a `SERIAL` generated column refused (1221), as on 5.7.44 |
| 8.0.29 | 28 | `ALGORITHM=INSTANT` adds a column anywhere and drops one (row versions instead of `INSTANT_COLS`); `INFORMATION_SCHEMA` writes `utf8mb3`; temporary tables inside XA (4091); INSTANT refuses a row that may grow too large (4093); `CREATE TABLE … SELECT` with `AUTO_INCREMENT` one below the type's limit refused (1264), as on 5.7 |
| 8.0.30 | 9 | Collation names `utf8mb3_*`; `SECONDARY_LOAD` in `CREATE_OPTIONS` |
| 8.0.31 | 1 | A limit on views nested in views |
| 8.0.32 | 3 | INSTANT's row size refusal is 4157 (4093 before); `FULL` as an unquoted identifier warns (4119) |
| 8.0.33 | 2 | The 8.0.28 crash refuses with 1364 instead |
| 8.0.41 | 1 | An inline foreign key added with a column |
| 8.0.42 | 2 | INSTANT refuses a table at the column limit; 8.0.42 to 8.0.46 answer alike, so 8.0.46 stands for them |

Each such minor is a boundary release, recorded under `lctn0` on the release build only, with every generated case. A minor between boundaries answers as the boundary before it: 8.0.15 as 8.0.14 (once views' comments are read one at a time, §5.2), 8.0.25 as 8.0.24, 8.0.34 to 8.0.40 as 8.0.33, and 8.0.42 to 8.0.45 as 8.0.46. There is no debug build for 8.0.11 to 8.0.16, 8.0.29 or 8.0.38, which is one reason boundaries carry no sites; the other is cost.

**Profiles.** `lower_case_table_names` decides how names compare and how they are stored, and Bytebase meets all three. A server reads `2` on a case-sensitive file system as `0`, and refuses `0` on a case-insensitive one. So `lctn2` runs in a privileged container on a tmpfs mounted with `casefold=utf8-12.1.0` and the casefold flag set on its directory (`mysql/internal/testcontainer/cfmount`), which needs Linux 6.13. Every server checks the value it reports.

## 5. Recording

### 5.1 A case

Each worker owns a fresh server: the pinned image by digest, an empty data directory on a tmpfs, the image's settings, the profile's `lower_case_table_names`. For each case:

```text
rebuild: drop every user database, run the fixture        (every case)
read back and compare with the baseline                   (every 20th case of a worker)
new session: setup, then the statement, then SHOW WARNINGS
read: what changed from the rebuilt fixture
```

The full read-back costs a readout. Between two of them the recorder reads only `INNODB_TABLES` again, whose table ids a rebuild changes, so that the answer can say a statement rebuilt a table. A leak from one case into the next would still show, as the reversed run answering otherwise.

**Three runs per target**, on separate servers: the release build in case order, the release build in reverse order, and the debug build. Answers are written only if the two release runs agree everywhere. The debug build runs each statement through `PREPARE` with `parser_debug` for its forms (no rebuild), and runs each refused case again with a DBUG trace for its site (a rebuild only after a case that changed the fixture). It must refuse with the same errno and message as the release build.

**Crashes.** A server that dies on a case is restarted, and the answer is `result: crash` with the signal or the assertion. 8.0.28 to 8.0.32 segfault on `ADD COLUMN … AS (…) VIRTUAL DEFAULT` naming the column itself, and 8.0.11 to 8.0.18 abort creating a subpartition whose file path is too long. On the debug build, an assertion where the release build refuses names the assertion as the site.

### 5.2 What is read

Every row of `SCHEMATA`, `TABLES`, `COLUMNS`, `STATISTICS`, `TABLE_CONSTRAINTS`, `KEY_COLUMN_USAGE`, `REFERENTIAL_CONSTRAINTS`, `CHECK_CONSTRAINTS` (8.0.16+), `VIEWS`, `TRIGGERS`, `ROUTINES`, `PARAMETERS`, `EVENTS` and `PARTITIONS`, and of InnoDB's `INNODB_TABLES`, `INNODB_COLUMNS`, `INNODB_INDEXES`, `INNODB_FIELDS`, `INNODB_VIRTUAL`, `INNODB_FOREIGN`, `INNODB_FOREIGN_COLS` and `INNODB_TABLESPACES` (`INNODB_SYS_*` on 5.7), keyed by name, less:
- statistics, times and ids (`TABLE_ROWS`, `CREATE_TIME`, `TABLE_ID`, `SPACE`, `SERVER_VERSION`);
- columns a debug build adds (`INNODB_TABLES`' column counts, `INNODB_COLUMNS`' `PHYSICAL_POS` and `VERSION_*`);
- full-text index auxiliary tables, whose names hold table and index ids.

Then the `SHOW CREATE` text of every database, table, view, trigger, routine and event; an error there is the text. `SHOW CREATE` is needed: dropping the default of a nullable column, making the same collation explicit, and `USING BTREE` change it and no I_S row. A table id that changed is written as the fact `rebuilt: a new table id`. A relation a release refuses to read is a row of its own: 8.0.11 to 8.0.13 refuse `INNODB_COLUMNS` while a tablespace is discarded (1812). The comment of a view whose tables or columns are gone is read once more, alone: 8.0.11 to 8.0.15 write the first such view's error into every later one's `TABLE_COMMENT`, so which view the comments named depended on the order a release scanned them, and 8.0.15 looked like a boundary for that alone. The readout session sets `sql_mode=''` and `information_schema_stats_expiry=0`.

A copying ALTER names its temporary table `#sql-<pid>_<n>`, which differs between servers; messages and warnings write it `#sql-*`. 5.7 ends a rename error (1025) with the session's last handler error, not the rename's: exchanging a partition named in other letter case gave `errno: 0` on one server and `errno: 137` on the other, so before 8.0 that errno is written `errno: *`. On 5.7, `ALTER TABLE mysql.innodb_index_stats FORCE` copies as many rows as the server's statistics hold, which differs between servers, so that case runs from 8.0 on, where it is refused.

### 5.3 Speed

A case's time goes to the rebuild and the read, not to the statement. Summed over a run's servers, 9.7.4/lctn0 spent 49 minutes rebuilding the fixture, 28 reading what changed and 1 running statements, for 11,291 cases; 5.7.44/lctn0 spent 15, 13 and half a minute for 10,068. A case's median is 0.15 s on 5.7, whose fixture builds and whose `INFORMATION_SCHEMA` reads faster, 0.38 s on 9.7.4, and 0.65 to 0.86 s on 8.0 and 8.4, on a 20-core machine that CI's runners shared, at a load of 60 to 75. The debug build's run reads no answers and rebuilds only after a refused case that changed the fixture: on 9.7.4, 12 minutes of rebuilds, 5 of forms and 6 of sites.

A representative release recorded its three profiles at once, with two servers per run and 18 in all, in 85 minutes for 8.0.46, 83 for 8.4.13, 59 for 9.7.4, 17 for 5.7.44 and 18 for 5.7.16. Boundaries recorded three at a time with three servers per run (18 servers) in 46 to 60 minutes, and, after the shared machine ran out of memory, two at a time (12 servers) in 37 to 44. Every target, one batch after another, took about 11 hours.

Not done: recording only the cases whose inputs changed (PostgreSQL's D10). A trial (`OMNI_DDL_TRY`) runs cases on demand and writes nothing.

## 6. Answers and files

As PostgreSQL's (§6.4–6.5 there), with targets for releases: `answers/<family>.txt` groups the targets that answered alike, `setups/<family>.txt` holds what each setup changed, `index.tsv` has a cell per target, `baseline/` and `objects/` one file per target, and `forms/` one per representative target. An answer:

```text
== con.fk.add.parentnoindex
-- 5.7.16/lctn0 5.7.16/lctn1 5.7.16/lctn2 5.7.44/lctn0 5.7.44/lctn1 5.7.44/lctn2
   ALTER TABLE rel.t_empty ADD FOREIGN KEY (b) REFERENCES rel.t_plain (b)
result: ERROR 1215
site: handler::print_error (handler.cc)
message: Cannot add foreign key constraint
sqlstate: HY000
warning: 150 Create table 'rel/#sql-*' with foreign key constraint failed. There is no index in the referenced table where the referenced columns appear as the first columns.
          
changes: none
-- 8.0.11/lctn0
   …
result: ERROR 1215
…
-- 8.0.12/lctn0 8.0.13/lctn0 … 8.0.41/lctn0
   ALTER TABLE rel.t_empty ADD FOREIGN KEY (b) REFERENCES rel.t_plain (b)
result: ERROR 1822
message: Failed to add the foreign key constraint. Missing index for constraint 't_empty_ibfk_1' in the referenced table 't_plain'
sqlstate: HY000
changes: none
-- 8.0.46/lctn0 8.0.46/lctn1 8.0.46/lctn2
   …
result: ERROR 1822
site: prepare_foreign_key (sql_table.cc)
…
-- 8.4.13/lctn0 8.4.13/lctn1 8.4.13/lctn2 9.7.4/lctn0 9.7.4/lctn1 9.7.4/lctn2
   ALTER TABLE rel.t_empty ADD FOREIGN KEY (b) REFERENCES rel.t_plain (b)
result: ERROR 6125
site: prepare_foreign_key (sql_table.cc)
message: Failed to add the foreign key constraint. Missing unique key for constraint 't_empty_ibfk_1' in the referenced table 't_plain'
sqlstate: HY000
changes: none
```

Five groups for one case. 8.0.12 gave the refusal a code of its own, and 8.4 asks for a unique key (`restrict_fk_on_non_standard_key`). 8.0.11 and the boundaries name no site, having no debug build run, so they group apart from the release that answers alike. A warning keeps InnoDB's trailing newline.

The recorded files come to 88 MB, of which `answers/` holds 67 MB, `setups/` 11 MB and `baseline/` 5 MB.

## 7. Coverage

### 7.1 Grammar forms

Each representative release's forms are held to its own `sql_yacc.yy` (`mysql/testdata/sources.tsv`). From the roots in `grammar.tsv` (`create`, `alter`, `drop`, `rename`, `truncate` and the statement rules under them), every alternative of every rule they reach is in scope, short of a stop (expressions, queries, identifiers and literals, which the parser's compat corpus holds, and a stored program's body) and of an exempt form (accounts, tablespaces, servers, resource groups, the instance, a loadable function). Some case on that release reaches each form in scope, or the replay fails. A form reached only through a mutation counts. Every form in scope is reached: 669 on 5.7.16, 670 on 5.7.44, 684 on 8.0.46, 694 on 8.4.13 and 796 on 9.7.4, with 18 of 5.7's forms and 7 of each later grammar's exempt.

### 7.2 Error sites

`mysql/internal/mysqlsource` reads each representative release's source tarball. A site is a call that raises an error, with its file, function and errno:
- `my_error`, `my_printf_error`, `my_message`, and `raise_error` and kin, by their code argument; a conditional code (`a ? ER_A : ER_B`) is one site per code;
- InnoDB's `ib_senderrf` and `ib_errf` at `IB_LOG_LEVEL_ERROR`;
- a field's `set_warning`, which strict mode makes an error, and `push_warning` where an answer shows one;
- each grammar rule's actions, as a function of their own (`rule:<name>`), and the parser's error function.

5.7's error numbers come from `sql/share/errmsg-utf8.txt` and 8.0's on from `share/messages_to_clients.txt`, and the global errors below 1000 that `mysys` raises when a file fails from `include/mysys_err.h`: 5.7's `ALTER DATABASE` of a database that does not exist answers 1, from `my_register_filename`, which could not write `db.opt`. A code that is no constant the reader knows is error 0, which any errno at the site's frames reaches; so is a code the function takes as a parameter, as `my_register_filename` takes the one its caller chooses.

**Frames.** A DBUG trace names only functions that open a frame (`DBUG_TRACE`, `DBUG_ENTER`), so a site in an untraced helper is named by its traced callers. The search finds callers by name: a qualified call by its class, a member call as any method of that name, an unqualified call as a free function, the caller's own class, or a method of a class related by inheritance (typedef and `using` aliases included, so `Parse_tree_node` is `Parse_tree_node_tmpl`), and `&Item::x_processor` as every override. A file's `static` functions are called from that file alone. It follows untraced callers eight calls deep. A site with more than sixteen traced callers, or with none, or inside a lambda (`get_viability` returns its error reporters for its callers to run), gets `*`: any frame. An answer's frame is the innermost traced function when the diagnostics area last took an error. Where that was a copy from another diagnostics area, as `sp_head::execute` copies a stored function's error into its caller's and `parse_sql` the parser's, the frame is that of the last raise of the same errno: otherwise a recursive function's 1424, raised in `sp_setup_routine`, would be named for the caller's `sp_head::execute_function`. An answer reaches a site when the errno matches and its frame is one the site lists, or the site lists `*`.

**Scope.** `inventory.tsv` names the files and functions whose sites the cases must reach: the DDL code (`sql_table.cc`, `sql_alter.cc`, `sql_partition.cc`, `sql_db.cc`, `sql_view.cc`, `sql_trigger.cc`, `sp.cc`, `events.cc`, the `dd/` and `dd_*` files, `handler0alter.cc`, …) whole, and the DDL functions of shared files (`table.cc`'s name checks, `ha_innodb.cc`'s create and rename). Also in scope: the actions of the grammar rules §7.1 holds in scope, and any function whose site an answer names. TestDDLSites writes the sites per release (`sites/<release>.tsv`).

**Waivers.** A site no case reaches is waived with a class (`waivers.tsv`): `privilege`, `setting` (a startup option or a global variable), `engine` (NDB, a secondary engine, a keyring), `fault` (an I/O error, a damaged dictionary), `concurrency` (another session), `scope` (a statement out of scope, or a non-DDL caller), `internal` (an invariant the server's own callers keep), `upgrade` (data an older release wrote), `crash` (a case reaches it, and the debug build dies there), or `gap` (a case could reach it and none does yet). A waiver a case's answer contradicts fails, and so does one that waives nothing.

| Release | Sites in scope | Reached | Waived, by class |
| --- | --- | --- | --- |
| 5.7.16 | 816 | 561 | 255: fault 80, internal 66, scope 37, concurrency 22, setting 16, engine 13, privilege 10, upgrade 6, gap 5 |
| 5.7.44 | 833 | 575 | 258: fault 78, internal 67, scope 37, concurrency 23, setting 16, engine 15, privilege 10, upgrade 6, gap 6 |
| 8.0.46 | 1068 | 763 | 305: internal 80, fault 80, scope 54, setting 24, concurrency 23, engine 19, privilege 11, gap 9, upgrade 4, crash 1 |
| 8.4.13 | 1110 | 796 | 314: internal 82, fault 79, scope 63, setting 24, concurrency 23, engine 19, gap 10, privilege 9, upgrade 4, crash 1 |
| 9.7.4 | 1141 | 823 | 318: internal 85, fault 78, scope 60, setting 26, concurrency 23, engine 21, gap 11, privilege 9, upgrade 4, crash 1 |

`waivers.tsv` has 428 rows; a row covers a site on the releases its range names.

### 7.3 mysql-test

`mtr.tsv` lists each `--error` 8.0.46's suite expects of a DDL statement and, for each, the case that raises it on some target or a verdict saying why none does (`alternative`, `debug`, `engine`, `not-ddl`, `os`, `out-of-scope`, `plugin`, `privileges`, `replication`, `server-setting`, `session`). It has 630 rows, one per statement kind and errno: 374 name a case, and 256 a verdict (`not-ddl` 54, `debug` 49, `server-setting` 29, `engine` 28, `privileges` 22, `session` 20, `os` 19, `plugin` 14, `replication`, `out-of-scope` and `alternative` 7 each). `debug` needs a debug build's fault injection; `alternative` is an errno the test accepts beside another one, which a case raises.

## 8. Checks

| Risk | Check |
| --- | --- |
| An answer depends on the run | The two release runs agree, or nothing is written |
| The debug build answers otherwise | Its errno and message equal the release build's |
| A case does not do what it says | Its intent on every target in its range: `success`, `error <n>` or `crash`. A recording writes answers that miss an intent and fails, so a wrong intent is fixed by editing the case |
| A setup fails | The recording writes nothing for that target |
| The fixture rebuilds otherwise | Every 20th case per worker reads it back against the baseline, and the reversed run catches a leak in between |
| Cases and answers drift apart | Without a server, the generator writes every case again from the committed objects and fails unless the answer files hold exactly those statements, on the fixture and readout revision `index.tsv` names |
| A form has no case | §7.1 |
| A site has no case | §7.2: every listed site reached or waived, every answered site listed |
| A mysql-test refusal has no case | §7.3 |

## 9. What the recordings found

What a migration or omni's catalog has to know, with the case that shows it:

- **A table's name under `lctn2`.** From 8.0, `ALTER TABLE rel.T_PLAIN …` on a table created as `t_plain` stores the name as the statement wrote it: `TABLES` and `SHOW CREATE` then say `T_PLAIN` (`col.add/case:rel.t_plain`, and every `case:` mutation that succeeds). 5.7 keeps the stored name. On a server whose files ignore case, the letter case a migration writes changes the name sync reads.
- **5.7 cannot exchange a partition named in other letter case.** `ALTER TABLE … EXCHANGE PARTITION P0` of a partition created as `p0` fails on 5.7 under every profile with 1025, renaming a file that does not exist (`part.exchange/case:rel.t_part.p0`); 8.0 exchanges it.
- **A database that does not exist.** `ALTER DATABASE` of one answers 1 on 5.7, `Can't create/write to file './db_missing/db.opt'`, and 3503 from 8.0; neither is 1049 (`db.alter.charset/missing:rel` and its siblings).
- **A MyISAM table loses its rows to MERGE.** `ALTER TABLE … ENGINE = MRG_MYISAM` of a MyISAM table with rows succeeds, affects 0 rows, and leaves a MERGE table with no children (`opt.engine.merge.rows`).
- **9.7 refuses an unconvertible string with 3854.** A latin1 `CHAR` default or `RANGE COLUMNS` value that latin1 cannot hold gets 3854 (`Cannot convert string … from utf8mb4 to latin1`), where 5.7 to 8.4 answer 1067 or 1564, which 9.7 lists after it in `SHOW WARNINGS` (`ct.default.charset.unconvertible.char`, `ct.part.columns.charset`). A `VARCHAR` default still gets 1067.
- **9.7 warns where 8.0.17 to 8.4 refuse:** setting a table's secondary engine to the one it has gives warning 3877, not 3889 (`opt.secondary_engine.redefine`). Its image also enforces GTID consistency, so `CREATE TABLE … SELECT` into a MERGE table gets 1786 instead of 1036 (`ct.select.merge`).
- **Release builds that die.** 8.0.28 to 8.0.32 die on `ADD COLUMN x INT AS (DEFAULT(x))`, which 8.0.27 and before refuse with 3107 and 8.0.33 on with 1364 (`col.add.virtual.defaultself`). 8.0.11 to 8.0.18 die creating a subpartition whose file path is too long, which later releases refuse with 1680 (`ct.part.subpartition.longpath`).
- **A debug build that dies where the release build refuses.** With a 64-character partition name and default subpartitions, the release build answers 1059 `Identifier name '' is too long`, naming no identifier, and the debug build dies with signal 11 (`ct.part.sub.default.nametoolong`, waived as `crash`).
- **What old 8.0 minors read back wrong.** 8.0.11 to 8.0.15 write the first invalid view's error into every later invalid view's `TABLE_COMMENT` (§5.2). `INNODB_COLUMNS` lists one partition's columns of a partitioned table, the last on 8.0.11 and the first on 8.0.12 to 8.0.17, and every partition's from 8.0.18. 8.0.11 to 8.0.13 refuse to read `INNODB_COLUMNS` while a tablespace is discarded (1812).
- **Intents written from the manual that the servers corrected.** From 8.0.17 dropping or renaming a partition key column gets 3855; 5.7 says 1054, `Unknown column 'a' in 'partition function'` (`col.drop.partkey`). A CHECK constraint on one column is dropped with it (`col.drop.columncheck`), and dropping a column that one on two columns names gets 1054 on 8.0.16 to 8.0.18 and 3959 from 8.0.19, where 5.7 to 8.0.15, ignoring CHECK, accept it (`col.drop.checkcol`). A default on a TEXT column gets 1101, in `ADD COLUMN` and in `ALTER COLUMN … SET DEFAULT` (`col.add.textdefault`, `col.default.text`). A strict-mode truncation by `MODIFY` gets 1406, not 1265 (`col.modify.truncate`). `ALTER COLUMN … SET DEFAULT` on a generated column gets 1221 from 8.0.13 and succeeds before (`col.default.gen`).

## 10. Decisions

- **D1. Releases.** One per series, 5.7's first and last, plus every 8.0 minor whose answers change, found by a sweep (§4).
- **D2. Profiles.** All three `lower_case_table_names` values on the representative releases, `lctn0` on boundaries.
- **D3. Coverage of the source.** Error sites per release, reached or waived, with no call graph and no entry groups. MySQL's ALTER TABLE is one path that every subcommand goes through (`Alter_info` flags, then INSTANT, INPLACE or COPY), so PostgreSQL's entry groups would put every ALTER subcommand into one group. A clang-built call graph was considered and not taken.
- **D4. Answers from the release build.** The debug build changes timing and asserts where a release build refuses, so it supplies sites and forms only.
- **D5. A rebuild per case.** No template databases, and rolling back DDL is not possible, so every case starts from a rebuilt fixture.
- **D6. Warnings are answers.** MySQL often accepts with a warning what another engine refuses, and strict mode turns some warnings into errors.
- **D7. Where it lives.** Cases, fixture and answers in `mysql/catalog/testdata/exec/` behind a `go.mod` fence; the recorder in `mysql/internal/ddlcorpus`; the source reader in `mysql/internal/mysqlsource`; the shared layer in `enginetest/ddlcorpus`; the tests `TestDDLCorpus` and `TestDDLSites` in `mysql/catalog`.

## 11. Not done

- Holding omni's `mysql/catalog` to the answers (PostgreSQL's D4).
- MariaDB, TiDB and the other forks. The recorder reads stock MySQL's I_S and DBUG output.
- 5.7's, 8.4's and 9.7's minors. 8.4's and 9.7's are LTS lines, which add no DDL features by policy; a sweep of them would show whether that holds.
- Sites on boundary releases.
- 17 sites waived as `gap`: a case could reach them, and none does. A new case means recording every target again, so they wait for the next recording:
  - a `CAST` too long or too precise in a generated column, a default or a view (1425, 1426, 1427 and 1439, from 8.0);
  - in a view's or `CREATE TABLE … SELECT`'s query, a derived table with no alias (1248), a hidden `INFORMATION_SCHEMA` view (3620, from 8.0), and on 5.7 `SQL_CACHE` named twice (1225);
  - a missing parent index with `restrict_fk_on_non_standard_key` off (1822, from 8.4), and on 9.7 a second, different secondary engine (3889);
  - on 5.7: `COMPRESSION` or `ENCRYPTION` longer than 2,048 characters (1470, 5.7.16), `DISCARD TABLESPACE` in a general tablespace (1148), a partition name too long for InnoDB's statistics tables (1680, 5.7.44), and `ROW_FORMAT = COMPACT` on a table with an index prefix over 767 bytes (1709, 5.7.44);
  - statements too large for a case file: 8,193 listed partitions (1499) and an `ENUM` of 65,536 values (3504);
  - DDL after `CREATE TABLE … START TRANSACTION` (3977). The setup would leave the table open, and the readout after it would wait on its lock.
