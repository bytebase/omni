# MariaDB DDL behavior across releases

Status: 2026-12-25. The design is agreed: the user has settled every item put to them (§11). The pilot ran on 10.7.8 and 11.8.10 (§10), and what it measured has replaced what was guessed here. The user gave the go-ahead for the whole corpus on the same day. The recorder and the pilot's families are in; the other families and targets follow, a pull request for each batch (§10).

This is the MariaDB counterpart of the [PostgreSQL](2026-12-17-pg-ddl-behavior-across-releases-design.md) and [MySQL](2026-12-21-mysql-ddl-behavior-across-releases-design.md) corpora. It is written as a difference from MySQL's: what it does not mention works as there.

Numbers marked *measured* come from probes on 2026-12-24 and 2026-12-25, on 11.8.8 unless another release is named. *Pilot* means measured by the pilot. *Read* means read in a source or a file listing, and not run. *Assumed* means neither. The probes are not recordings (Appendix A).

## 1. Summary

**For every statement that creates, changes or drops a database or an object inside one, record on each MariaDB release Bytebase meets what the statement does to `INFORMATION_SCHEMA`, to the objects' `SHOW CREATE` text and to a sequence's row, or how the release refuses it and which function raised the refusal. Then hold omni's `mariadb/catalog` to both: the refusals by error number, the successes by the rows they change.**

```text
MariaDB source, per release ──▶ error sites (file, function, errno) ───┐
mysql-test --error examples ─▶ refusals each needing a case ──────────┤
sql_yacc.yy, per release ────▶ grammar forms each needing a case ─────┤
MySQL's written cases ───────▶ starting point, answers not reused ────┤
                                                                      ▼
fixture + cases ──▶ generator ──▶ cases ──▶ release build × 2 ───────▶ answers ──▶ checks
                                            release build + gdb ─────▶ sites, forms
written cases ──▶ 51 other releases × 1 ─────────────────────────────▶ sweep.tsv
                                                       omni Exec ────▶ omni.tsv, omni_changes.tsv
```

| Term | Meaning |
| --- | --- |
| Long-term line | A release series MariaDB maintains for years: 10.11, 11.4, 11.8, 12.3. Short-term series come between them |
| Full target | A release that answers every case under every profile, with sites and forms |
| Sweep | One run of the written cases on the releases that are no target. It keeps a list of the cases that answer otherwise there, and no answers |
| Profile | `lower_case_table_names` 0, 1 or 2 (`lctn0` to `lctn2`) |

**What this does not claim:**
- **Permissions.** Every case runs as `root`.
- **Settings other than the profile.** Each release runs on its compiled defaults (§4.1). A case that asks about a session setting sets it.
- **Older patches and short-term releases.** The answers, and omni's two tables, speak for the five full targets alone. For the others there is a list of the written cases that answer otherwise (§3.2), and omni is held to none of them (§7.4).
- **Releases nothing ran.** The patches of 10.7 before 10.7.8, those of a short-term series before its last, and patches Docker Hub does not serve.
- **MariaDB Enterprise Server,** and engines the server does not load by default. `ARCHIVE` and `BLACKHOLE` answer 1286 (measured).

## 2. What carries over from MySQL, and what does not

| | MySQL | MariaDB |
| --- | --- | --- |
| Case file, intents, templates, mutations, answer files, difference classifier | | Same code, `enginetest/ddlcorpus` |
| Case content | 1,734 written cases | A corpus of its own that starts from MySQL's (§5.1). On 11.8.8, 71% answered with the same result (measured) |
| Reset | Rebuild before every case | The same, 68 ms at the median (measured). Some cases ruin a server, which is then replaced (§4.2) |
| Readout | `INFORMATION_SCHEMA` and `SHOW CREATE` | The same, plus each sequence's row (§4.3) |
| Where a refusal came from | The debug build's DBUG trace | A gdb breakpoint on the release build (§4.4) |
| Grammar forms | The debug build's parser trace | A gdb breakpoint in the parser (§4.4) |
| Releases | A pin per series, plus every 8.0 minor that changes an answer | A pin per long-term line and 10.7.8. Between them, a list of what changes, and no recording (§3) |
| "Since version X" | One first version | None: a fix lands in each line on the same date, under different numbers. The list names the releases (§3.2) |
| Why a foreign key is refused | Its error number | Almost always 1005, with the reason in a warning (§5.3) |
| omni's table | Results only | Results, and the rows a success changes (§7) |

## 3. Releases and profiles

### 3.1 Full targets

10.7.8, 10.11.20, 11.4.14, 11.8.10 and 12.3.4, each under `lctn0`, `lctn1` and `lctn2`: 15 targets. 10.7.8 is the oldest release Bytebase documents. The other four are the latest patches of their lines, all released on 2026-11-13. A recording takes the latest patch at that time.

They are new roles in `mariadb/testdata/pins.tsv`. The pins that tapes, `compat.tsv` and `simulate.tsv` use (11.8.8, 11.4.13, 10.11.19) stay as they are. On 2026-12-25 the five images, their source tags and their symbol packages were all there to download.

Few answers change over this span. Of 1,832 cases, 65 have another result on 12.3.4 than on 10.7.8 (measured); between MySQL 5.7 and 9.7, 18.7% do. More cases differ in the rows they change.

Results that change from each release to the next (measured). The last column is a selection:

| From → to | Results that change | Among them |
| --- | --- | --- |
| 10.7.8 → 10.8.8 → 10.9.8 → 10.10.7 → 10.11.2 | 1, 6, 2, 4 | `OUT` parameters of a function; `PARTITION BY SYSTEM_TIME … AUTO`; `INET4`; `uca1400` collations |
| 10.11.19 → 11.0.6 → 11.1.6 → 11.2.6 → 11.3.2 → 11.4.2 | 4, 1, 2, 3, 6 | `LOCK=NONE` on a copying ALTER (1846 before 11.2); `CREATE PACKAGE` outside `sql_mode=ORACLE`; `EXCHANGE PARTITION … WITHOUT VALIDATION` |
| 11.4.13 → 11.5.2 → 11.6.2 → 11.7.2 → 11.8.2 | 7, 4, 14, 3 | `CREATE SEQUENCE … AS <type>`; `VECTOR`; a parameter's `DEFAULT` |
| 11.8.8 → 12.0.2 → 12.1.2 → 12.2.2 → 12.3.4 | 13, 5, 0, 3 | Triggers on several events; foreign key names unique per table, not per database; `XMLTYPE`; `AUTOEXTEND_SIZE` refused with 1911, not 1064 |

The short-term releases ran only the 217 cases that either move between the other releases or use syntax only MariaDB has. The sweep runs every written case on them.

13.1.2, the newest short-term release, answers those 217 as 12.3.4 does. It is not a target.

### 3.2 Older patches and short-term releases

A patch release changes DDL. From 10.11.2 to 10.11.19, 10 results changed, from 11.4.2 to 11.4.13 6, and from 11.8.2 to 11.8.8 3: 12 cases in all (measured). Bytebase's users run any of these.

**A later number does not mean later behavior.** A fix lands in each maintained line on the same date. Changing a column that a foreign key uses (`col.change.fkchild.copy`):

| 10.7.8, 10.8.8 | 10.9.8, 10.10.7 | 10.11.2 | 10.11.19 | 11.0.6 and later |
| --- | --- | --- | --- | --- |
| ok | 1832 | ok | 1832 | 1832 |

So "from 10.9.8" is wrong for 10.11.2, and the five full targets say nothing of either.

**These releases are swept, and not recorded.** After the full targets are recorded, the written cases run once, under `lctn0`, on 51 releases:
- the 38 older patches of the four lines that Docker Hub serves: 17 of 10.11, 11 of 11.4, 8 of 11.8 and 2 of 12.3;
- the last patch of each of the 13 short-term series from 10.8 to 12.2.

An older patch is compared with its line's full target, and a short-term release with the full target before it. The corpus's classifier decides what differs, as between two full targets, so a wording, or a column a release's readout lacks, does not count. A change to every object of a kind, which `changes.tsv` accounts for, is listed once under its row there. A case that differs is run once more on that release, and is listed only if it answers the same way again.

Each release is a command of its own (§9.2). It keeps its answers in a directory outside the repository, and a last command, with no server, writes the list from them.

**`sweep.tsv` is the list, and is committed.** A row is a case, the releases that answer it otherwise, the target they were compared with, the two results, and, where the results are equal, the rows or warnings that differ:

```text
case                      releases            compared with   there        at the target
col.change.fkchild.copy   10.9.8-10.10.7      10.7.8          error 1832   ok
col.change.fkchild.copy   10.11.2-10.11.11    10.11.20        ok           error 1832
```

`10.11.11` is an example; which patch was the last to accept the change is not known yet. By result, the survey saw 97 changes from one release to the next (§3.1 and the patches above), so the list is likely of that order (assumed). Cases that differ only in the rows they change come on top, and were not counted.

**What becomes of the list.** The user decides from it whether a release becomes a *partial target*: one that runs the written cases twice, as a full target does, and keeps the answers that differ from the full target it is compared with. The shared layer already has them (`Corpus.Against`). One would cost 4,000 cases, 1 to 4 minutes on 16 servers (computed as in §9), and have no sites or forms: symbol packages for 10.9.8 and 10.10.7 were not found.

**Until then an intent speaks for the full targets alone.** `10.11+ error 1832 | success` is checked on 10.11.20 and the three after it, and does not claim that 10.11.2 refuses.

Docker Hub lacks some patches, 10.11.12 and 11.4.6 among them. A change first seen on 10.11.13 may have come with 10.11.12. Where that matters, MariaDB's release notes settle it.

### 3.3 Profiles

`lower_case_table_names` works as on MySQL. Under 2 a server needs a file system that ignores case, and one on a case-sensitive file system falls back to 0. MySQL's casefold tmpfs in a privileged container works for MariaDB (measured). Names behave differently under 1 and 2 in more than how they are stored: a trigger whose name differs from an existing one only in letter case is created under 1 and refused under 2 with 1359 (measured).

`sql_mode=ORACLE` is not a profile. With it, 120 of 1,511 cases answered with another result (measured). Mostly, the mode turns strict mode off, or the case has a stored program's body, which has another syntax there. The cases about that syntax and about packages set the mode in their setup.

## 4. Recording

### 4.1 The server

`mariadbd --no-defaults`, the pinned image by digest, data on a tmpfs, a small buffer pool and no binary log. Each server has a container of its own, with a memory limit and no swap (§9.2).

**The server keeps no threads** (`--thread-cache-size=0`). MariaDB otherwise gives a finished connection's thread to the next, with what its last statement left in memory. `ALTER SEQUENCE … AS` reads there the keys an `ALTER TABLE` before it added, and answered 1264 in two runs and 4086 in the third (pilot). A case whose setup adds the key in the same session keeps the 4086, which a migration can meet.

The images' option files differ: those of 10.7, 10.11 and 11.4 set `character-set-server = utf8mb4`, those of 11.8.8 and 12.3.4 do not (read). The compiled default is `latin1` on 10.11 and 11.4 and `utf8mb4` on 11.8 (measured). With either, a fixture that names no character set reads out differently on nearly every table.

So the fixture's `rel` and `other` are created with `CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci`. That cut the cases whose changed rows differ between 11.4.13 and 11.8.8 from 616 to 145 (measured). Of the 145, 117 show `COLLATION_CONNECTION`, which a release's default decides for every stored program; `changes.tsv` is where such a change is accounted for once.

A database a case creates without a character set takes the release's compiled default, `latin1` on the older releases. A packaged install would give `utf8mb4` there. The corpus states the compiled default, and a case that asks about the setting sets `character_set_server` itself.

### 4.2 A case

As on MySQL: rebuild, setup, statement, `SHOW WARNINGS`, read. Two runs on separate servers, the second in reverse order, must agree.

**Read after a refusal too.** 7 of 864 refused statements had changed something (measured), such as a `DROP TABLE` of several tables of which one does not exist.

**Some cases ruin the server.** Its `Reset` reports that, and the recorder starts another. They are:
- cases that name a system schema. MariaDB executes `DROP DATABASE mysql`, which MySQL refuses from 8.0 (3552). 35 of MySQL's written cases name one;
- cases with an over-long path. They leave a directory `DROP DATABASE` cannot remove;
- cases that kill the server. 10.7.8, 11.4.2 and others die on an over-long `DATA DIRECTORY`. The answer is `crash`.

**A server killed for memory is never a `crash`, nor a ruined server.** The two deaths look different (measured on 11.8.10, with a signal sent by hand and a memory limit lowered under a running server):

| | The server's log | The container |
| --- | --- | --- |
| It crashed | `mariadbd got signal 11` | Exit 0, so the exit code does not tell |
| The kernel killed it | Nothing | `OOMKilled`, exit 137 |

So `Crashed` names a death only from a signal or an assertion in the server's own log. Any other death fails the target, which writes nothing and is recorded again. In the trace run the kernel may kill gdb and leave the server up, so the recorder also reads each container's `oom_kill` count when it closes the server, and one above 0 fails the target.

**Generated names.** MariaDB names its temporary tables `#sql-alter-…` and `#sql-backup-…` with process and thread numbers; both are written `#sql-*`. Times and ids are left out as on MySQL.

**Determinism.** The forward and the reversed run agree on all 1,649 cases of both releases, and a second recording of 10.7.8 answers the same (pilot). They agree on the 1,728 cases of the first recording too.

### 4.3 What is read

- **The relations MySQL's readout has,** under MariaDB's names (`INNODB_SYS_*`).
- **MariaDB's own:** `PERIODS`, `KEY_PERIOD_USAGE` and `SEQUENCES`, on the releases that have them. 11.4.13 has no `SEQUENCES`.
- **`SHOW CREATE`** of every object, `SEQUENCE`, `PACKAGE` and `PACKAGE BODY` included. A package and its body are one object to the generator, since they share a name.
- **Each sequence's row,** `SELECT * FROM <sequence>`. `ALTER SEQUENCE s RESTART 50` changes nothing in `INFORMATION_SCHEMA` or `SHOW CREATE SEQUENCE`, and `next_not_cached_value` in that row from 5 to 50 (measured on 11.8.10).

**The session selects an object's database before its `SHOW CREATE`.** Without that, MariaDB writes a view of `rel` as `` `rel`.`t_plain`.`a` ``. With it, it writes `` `t_plain`.`a` ``, which is how omni writes it, so §7 compares the texts with no rewriting.

**Is anything missed?** For 1,699 of MySQL's cases, a comparison of each table's `.frm` file, where MariaDB stores a table's definition, found no change that the readout did not show (measured). Those cases have no sequences, which is why the sequence row was found separately. The pilot repeated the comparison for 505 cases of sequences and constraints on each of its two releases: 148 files changed on 11.8.10 and 142 on 10.7.8, and the readout showed a change of every one.

### 4.4 Sites and forms

MariaDB's images hold a stripped release build, and no debug server package was found. `archive.mariadb.org` has the symbol package of each full target's server (read), so gdb can name what the release build does. The third run's servers are the same build with gdb attached. They need `SYS_PTRACE`, and an image with gdb and the symbols installed, built once per machine as MySQL's debug image is. `mariadb/testdata/sources.tsv` lists the packages with their hashes.

**One gdb reads the symbols, for all servers.** 11.8.10's take 2.7 GB once read, and 10.7.8's 0.7 to 1.1 GB (pilot). So the gdb on each server reads none and writes raw addresses, and one process per target, in a container of its own, names them.

**Sites.** gdb stops at `Diagnostics_area::set_error_status`, which every error passes, and writes the stack. The site is the innermost function that is not error handling (`my_error`, `THD::parse_error`, `THD::raise_condition`). Where the error was copied from another diagnostics area, the site is that of the last raise with the same number, as on MySQL. The line is kept for a trial's report and never written.

11.8.10 is built with link-time optimization, which costs two things, both recovered:
- a function has no file of its own in the symbols. It is that of most of the function's lines near the address.
- a function whose last act is a call jumps there and is gone from the stack, as `open_table_error` is. The call instruction before it still names it.

Every refusal of the pilot has a function and a `.cc`, `.h` or `.yy` file: 937 on 10.7.8, 892 on 11.8.10.

**An error can be kept back.** On 11.8.10 `RENAME TABLE` holds its errors until it has undone its renames, and then raises them again (`Postponed_error_handler`). gdb stops where the handler takes one too, and the site is the function that raised it first.

**A site moves between releases more than an answer does.** Of the 877 cases both releases refuse with one number, 387 name another function, 254 of them `ha_create_table` on 10.7.8 and `ha_create_table_from_share`, which was split from it, on 11.8.10 (pilot). For 372 nothing else differs, and the case is stored twice for one line: 8% of the two releases' answers. The function stays the true one, since coverage (§6) compares it with the source.

**Forms.** gdb stops where the parser looks up the length of the rule it is about to reduce, and reads the rule's number from a register. Each of the two parsers has one such place, `MYSQLparse` and `ORAparse` (for `sql_mode=ORACLE`), found by disassembling the function. The number maps to a rule of that release's `sql_yacc.yy`, once its `%ifdef MARIADB` and `%ifdef ORACLE` lines are resolved. The first statement of each server holds every rule's length to the server's own table, so a grammar of another release, or a wrong numbering, fails the target. Both parsers were run on both releases (pilot).

10.11, 11.4 and 12.3 were not run.

The profile does not change which forms a statement takes, so forms are read under `lctn0` alone.

**If gdb does not work on a release,** the fallback is a debug build of that release from its source tag, for sites and forms only.

## 5. Cases

### 5.1 From MySQL's

MySQL's 1,734 written cases ran on 11.8.8 (measured). 35 name a system schema and were set apart. The other 1,699:

| On 11.8.8 | Cases | What happens to them |
| --- | --- | --- |
| Same result as MySQL | 1,214 | Copied |
| Another answer: 133 accepted where MySQL refuses, 17 the reverse, 153 refused with another number | 303 | Copied, with an intent from MariaDB's source or documentation |
| 1064, and MySQL accepts it | 64 | Copied as `error 1064` |
| 1064, and MySQL refuses it too | 82 | Dropped |
| The setup is refused | 36 | The setup is rewritten for MariaDB, or the case dropped |

"Same result" compares ok or the error number, not the rows changed.

The 64 are kept because omni's MariaDB parser began as a copy of MySQL's and may still take what MariaDB does not.

The copy is made once. The two corpora then change independently, and a case keeps its MySQL id where it asks the same question.

### 5.2 MariaDB's own

- **What only MariaDB has:** sequences; packages; system-versioned tables and `PARTITION BY SYSTEM_TIME`; application-time periods and `WITHOUT OVERLAPS`; aggregate stored functions; `CREATE OR REPLACE` of every object; `IF [NOT] EXISTS` inside `ALTER TABLE`; `CONVERT PARTITION` and `CONVERT TABLE`; `WAIT` and `NOWAIT`; `INVISIBLE` and `IGNORED`; engine-defined options; `UUID`, `INET4`, `INET6`, `VECTOR` and `XMLTYPE`. The survey's 144 statements are the start.
- **Grammar forms no case reaches,** per release.
- **mysql-test.** MariaDB's suite expects 855 distinct pairs of a statement kind and an error number. The survey's MySQL cases raise 380 of them on 11.8.8 (measured). The other 475 are triaged into cases or verdicts, as on MySQL.
- **Error sites no case reaches** (§6).

Out of scope, as on MySQL: accounts and roles, servers, loadable functions, plugins, the instance.

About 2,000 written cases (assumed: 1,650 from MySQL, 144 from the survey, about 200 from the other three sources). The pilot's 237 gave 1,649 generated ones, 7.0 each.

**Mutations** are MySQL's, with these differences:
- the clause markers `[IF EXISTS]`, `[IF NOT EXISTS]` and `[OR REPLACE]` stand at each sub-item of an `ALTER`, and a missing or taken name turns on the nearest one before it;
- `ALGORITHM` has a fifth value, `NOCOPY`;
- `kinds.tsv` adds a system-versioned table. A sequence takes a table's place in many statements (`DROP TABLE`, `RENAME TABLE`) but has none of the fixture's columns, so those cases are written by hand.

### 5.3 Intents that name a warning

21 cases answered 1005, `Can't create table … (errno: 150 "Foreign key constraint is incorrectly formed")` and the like, with 18 distinct sets of warnings (measured). An intent that says only `error 1005` would pass for the wrong reason. The warning's number is not enough either: 13 of the 21 carry a warning 150. So an intent holds words of its text:

```text
error 1005 warning 150 There is no index in the referenced table
```

### 5.4 Bugs of MariaDB

The corpus records what a release does, its bugs included. Where MariaDB's Jira has a ticket, a comment above the case names it. The pilot met three:

- `ALTER TABLE … DROP CONSTRAINT <foreign key>, ALGORITHM=COPY` answers ok, and the key stays: MDEV-28904, unresolved since 2022.
- `ON DELETE SET DEFAULT` is taken and not kept: MDEV-10393, open since 2016.
- `ALTER SEQUENCE IF EXISTS` of a missing sequence answers 4091 on 10.7.8: MDEV-32795, fixed in 10.11.7, 11.0.5, 11.1.4 and 11.2.3.

An answer that looks wrong is called a bug only after a search there and in the documentation.

## 6. Coverage

As MySQL's §7, per full release: every grammar form in scope is reached or exempt, every error site in scope is reached or waived with a class, and every mysql-test pair names a case or a verdict.

- **Grammar.** `sql_yacc.yy` is fetched at each release's tag and not committed (GPL). Both parsers' forms are in scope. Of `ORAparse`'s, only those `MYSQLparse` does not share need a case of their own.
- **Sites.** MySQL's source reader, run on MariaDB 11.8.8's tree, lists 2,929 sites, 596 of them in files that are DDL throughout (measured). Its search for a site's callers is not needed: gdb names the function that raised the error, traced or not.
- **`inventory.tsv`** is written anew. MariaDB has files MySQL lacks (`sql_sequence.cc`), and lacks the `dd/` directory.

## 7. Holding omni to the answers

The work goes as far as the table. Fixing omni is separate.

`TestDDLCorpusExec` runs every case on omni's catalog for each of the 15 targets, with no server.

### 7.1 Results

`omni.tsv` is as MySQL's: for each case, what MariaDB answered and what omni does.

The survey's measure on 11.8.8: omni agrees on 1,206 of 1,663 cases (72.5%). It accepts 307 that MariaDB refuses, refuses 8 that MariaDB accepts, and gives another number for 142. `simulate.tsv` shows 100% on 9,096 rows. Its statements are mostly one per grammar form, on small fixtures, and it reads the server's schema back through omni's own loader, so an error the loader shares does not show.

### 7.2 What a success changes

For a case both accept, the rows omni's catalog changed are compared with the rows the server's readout changed. PostgreSQL's corpus does this since #2319. There, rows changed in place are left out. Here they are compared, because an `ALTER TABLE` mostly changes rows in place: 402 of the 705 successes that change a compared row change one in place, and 111 do nothing else (measured).

**One implementation for every engine.** Reading an answer's changed rows back, dropping from both sides what a catalog cannot state, and `omni_changes.tsv`'s format and update rules come with the shared layer's second change (§10). MariaDB supplies what only it knows: the two tables below, and its catalog written as rows.

**How.** omni's catalog is written as a `ddlcorpus.Snapshot`, with the relations, row names and columns of the server's readout, before and after the statement. The code that renders the server's changes (`ddlcorpus.Delta`) renders omni's. The recorded answer is read back into rows, and what the catalog cannot state is dropped from both sides. A row changed in place is compared by its new value.

**What is compared, and how omni writes it:**

| Relation | Compared | From omni's |
| --- | --- | --- |
| `SHOW CREATE` of tables, views, procedures, functions, triggers, events, sequences | The text | `ShowCreateTable` and its siblings, which already follow the catalog's release |
| `SCHEMATA` | Default character set and collation | `Database` |
| `TABLES` | Type, engine, collation, comment | `Table`, `View`, `Sequence` |
| `COLUMNS` | Position, nullability, data type, column type, character set, collation, comment, whether generated | `Table.Columns`; a view's columns from `DatabaseMetadata`, which Bytebase reads |
| `STATISTICS` | Uniqueness, column, order, prefix length, index type, comment, `IGNORED` | `Table.Indexes` |
| `TABLE_CONSTRAINTS`, `KEY_COLUMN_USAGE`, `REFERENTIAL_CONSTRAINTS`, `CHECK_CONSTRAINTS` | The rows, the columns they name, the rules, the check's expression | `Table.Constraints` and the unique indexes |
| `PARTITIONS` | The rows | `Table.Partitioning` |
| `PERIODS`, `KEY_PERIOD_USAGE` | The rows, the start and end columns | The table's period fields, the index's `WITHOUT OVERLAPS` |
| `SEQUENCES` | Type, start, bounds, increment, cycle | `Sequence` |
| `VIEWS` | Check option, security, algorithm | `View` |
| `TRIGGERS` | The rows, table, timing, order | `Trigger` |
| `ROUTINES`, `PARAMETERS` | The rows, a parameter's mode and name | `Routine`, `Package` |
| `EVENTS` | The rows | `Event` |

A column's default, `EXTRA`, a generated expression, a table's options, a partition's bounds, a routine's body and an event's schedule are in the `SHOW CREATE` text, and are compared there alone. Writing them a second time in `INFORMATION_SCHEMA`'s spelling would test the test.

**What is left out, and why:**

| Left out | Why |
| --- | --- |
| `INNODB_SYS_*`, and that a table was rebuilt | Physical storage, which omni does not model. The foreign keys among them repeat `REFERENTIAL_CONSTRAINTS` |
| `AUTO_INCREMENT`'s value, and a sequence's row | They depend on the rows stored. omni skips `INSERT`, and its `Sequence` holds no next value |
| Rows affected, warnings | `ExecResult` holds neither |
| A database's comment | omni's `Database` does not hold it |
| A package's text | `Exec` takes `CREATE PACKAGE` and keeps nothing of it: a package comes from synced metadata alone. `ROUTINES` shows each one as MariaDB's |
| The session's `sql_mode`, character set and collation of a view, trigger, routine or event | `Exec` keeps them for some of these alone; for the rest they come from synced metadata |
| A parameter's type in `PARAMETERS` | omni keeps it as written (`INT`), and MariaDB normalizes it there (`int(11)`). The routine's text shows it as written on both sides |
| Lengths and precisions in `COLUMNS` | They follow from the column type |

**The fixture first.** The catalog holding the fixture is compared with the target's `baseline/` file, and each setup's changes with `setups/`. Their differences are listed once, under `baseline` and under the setup.

**`omni_changes.tsv`** has PostgreSQL's columns: case, targets, side (`mariadb` or `omni`), change. A change is the row's header with its mark and, for a value that differs, the column and value. For a text, only the lines that differ are written. A case that changed the same rows and no longer does is a regression and is never written. A difference that closed or became another is committed with `-update-compat`.

**A prototype ran it on 11.8.8** (measured), over 1,682 of MySQL's written cases and the survey's 144 MariaDB-only ones, without `KEY_PERIOD_USAGE`, a trigger's order and session, or a package's text:

| | MySQL's cases | MariaDB-only |
| --- | --- | --- |
| MariaDB accepts | 782 | 107 |
| omni accepts too, so compared | 774 | 102 |
| Same rows changed | 588 (76%) | 73 (72%) |

Of the fixture's compared values, 5 differ. The 186 written cases that differ divide so:

- **44: the statement breaks a view.** After `DROP COLUMN`, MariaDB marks a view that reads the column as invalid in `TABLES` and lists none of its columns in `COLUMNS`. omni keeps the view as it was. These stay compared: a migration that breaks a view is worth knowing.
- **39: a foreign key's own database, and nothing else.** omni writes `` REFERENCES `rel`.`t_parent` `` where MariaDB leaves out the table's own database.
- **103: something else.** Among them: `ALTER VIEW` loses the algorithm and security that MariaDB keeps. `PARTITION BY KEY ()` becomes `` KEY (`a`) ``. An index prefix longer than 768 is not cut to 768. A unique key on a long column is not marked `USING HASH`.

None of these shows when only results are compared.

**On the pilot's generated cases** omni gives MariaDB's result for 74.6% on 10.7.8 and 77.3% on 11.8.10. Of the statements both accept, 669 and 714, it changes the same rows for 70.3% and 69.7% (pilot). The foreign key's own database is behind most of the rest: 155 of 199 and 172 of 216.

**On the first recording's 1,728 cases** it gives MariaDB's result for 73.8% and 76.4%. Of the 688 and 736 statements both accept, 5 change only a sequence's row, which is not compared. Of the others omni changes the same rows for 70.4% and 70.0%. The foreign key's own database alone is behind 139 of the 202 that differ, and 156 of the 219.

### 7.3 What omni lacks for some targets

- `mariadb/catalog` knows four releases, and reads 12.x as 11.8.
- It has no `lower_case_table_names`, which `mysql/catalog` has since #2299. Under `lctn1` and `lctn2` the case mutations will show it.
- `mariadb/review` does not pass the target's release to the catalog. Bytebase already sends both the release and the setting.

The table lists these as differences from the first day.

### 7.4 What the tables do not cover

**omni is not held to 10.11.2, nor to any release that is no full target.** `mariadb/catalog` follows a line, not a patch, and the tables hold it to the line's latest patch. For `col.change.fkchild.copy` they ask for 1832 on 10.11. An omni that does so is right for 10.11.20 and wrong for a 10.11.2 server, which takes the statement, and no test says so. The same goes for the short-term releases: 10.9.8 refuses what 10.7.8, the target before it, takes.

`sweep.tsv` names the written cases where that can happen. Generated cases are not swept, so one that changes inside a line, while no written case does, is in no file.

## 8. Files and code

- **Corpus:** `mariadb/catalog/testdata/exec/`, laid out as MySQL's, behind a `go.mod` fence, plus `sweep.tsv` and `omni_changes.tsv`.
- **Recorder:** `mariadb/internal/ddlcorpus`, which implements the shared layer's `Engine`, `Server`, `FormReader`, `SiteReader` and `Dialect`. The interface was checked against this design and nothing is missing. In particular `Reset` can report a ruined server, the dialect is per target, and `Options.Sweep` runs a release's cases once and writes nothing. Writing `sweep.tsv` from that is MariaDB's test's.
- **Tests:** `TestDDLCorpus`, `TestDDLSites` and `TestDDLCorpusExec` in `mariadb/catalog`.
- **Source reader:** `enginetest/mysqlsource`, which reads MySQL's tree and MariaDB's. The tree is the release's source tarball, named in `mariadb/testdata/sources.tsv`.
- **Comparing successes** (§7.2): in `enginetest/ddlcorpus`, shared. MariaDB writes none of its own.

## 9. Cost

### 9.1 Time and size

Computed from the pilot, which ran 1,649 cases a target:

| | Computed from | Estimate |
| --- | --- | --- |
| Generated cases per full target | 2,000 written cases (assumed) × the pilot's 7.0 | 14,000 |
| One case on one server | The pilot, over five runs and with the machine more or less busy. Nearly all of it is the reset and the readouts | 0.17 to 0.42 s |
| A full target, 2 servers a run | The pilot's 3 min 37 s to 6 min 56 s, sites and forms included. The upper end is half of a run with 1 server | 31 to 59 min |
| The same, 4 servers a run | Half of it, if 4 servers do twice the work of 2 (assumed) | 15 to 29 min |
| 15 full targets, one after another | 2 servers a run; 4 servers a run | 7.7 to 15 h; 3.8 to 7.4 h |
| Sweep of 51 releases | 102,000 cases on 16 servers | 18 to 45 min |
| Repository | 850 bytes a case for the first release and 414 for each further one (pilot): 35 MB for five releases under one profile. What the other two profiles add is assumed | 35 to 50 MB |

Pulling images, starting servers and waiting for the lock come on top.

**A run may hold the machine's lock for about 20 minutes,** so a full target is recorded in parts, each a command for some of its families: two parts at 4 servers a run, three at 2. `OMNI_DDL_FAMILIES` names a part's families. The shared layer merges the part into the target's answers and leaves the rest as they were (`Answers.MergeSome`), except that a changed fixture or readout drops all the target answered before.

### 9.2 Memory, and not taking the machine down

The machine has 20 cores and 31 GB, is shared with CI, and has gone down under recordings. Every pilot, trial, sweep, recording and `OMNI_RECORD=verify` run follows `~/ddlwork/engines/recording-safety.md` there, and runs under its `guard.sh <GB> <name> -- <command>`. The guard lets one run through at a time across engines, does not start one unless its budget and 8 GB more are available, and stops it when memory, swap or disk runs short.

| Container | At its peak (the pilot and the first recording) | Limit |
| --- | --- | --- |
| A server of the first or second run, its tmpfs included | 313 to 412 MB | 0.5 GB |
| A server of the trace run, with gdb | 319 to 382 MB | 0.625 GB |
| The process that names addresses, one for each target | 0.7 to 1.1 GB on 10.7.8, 2.4 to 2.7 GB on 11.8.10 | 3 GB |

**A server's memory grows with the cases it runs,** fast at first and then little: on 11.8.10 from 257 MB with the fixture alone to 355 after a minute of cases and 384 after 1,649. A full target has 14,000 cases, so a server would run 3,500 to 7,000 of them, which nothing measured. So a server gives its place to a new one after 1,500 cases. A trial that did so after 40 gave the same answers.

The limit is on memory and swap together (`--memory-swap` equal to `--memory`). Docker otherwise gives a container as much swap again, which is the machine's.

A target's three runs start together, with the same number of servers each:

| | Servers | Budget | Starts when this is available |
| --- | --- | --- | --- |
| A trial or a full target | 2 + 2 + 2 with gdb, and the names | 7 GB | 15 GB |
| The same, once memory allows | 4 + 4 + 4 with gdb, and the names | 10 GB | 18 GB |
| A release of the sweep | 16 | 8 GB | 16 GB |

While the pilot ran, 16 to 23 GB was available.

- **One target per command,** or one part of it (§9.1), and 51 commands for the sweep. A stop loses that part. Nothing is written until its runs agree.
- **After a stop** (exit 74 or 75): read the log, remove this recording's own containers, wait or lower the servers, and run that target again. A target stopped twice goes to the coordinating thread.
- **After each run** no container is left. Each sweep image is removed after its release. Images come from `mirror.gcr.io/library/mariadb`, which serves Docker Hub's digests without its limit of 100 pulls an hour.

## 10. Order of work

Steps 0 and 1 are done. The user gave the go-ahead for the others on 2026-12-25.

Steps 2, 3 and 5 are taken a batch of families at a time, and each batch is a pull request of its own: its cases, their answers on the targets recorded so far, and omni's rows. The first holds the recorder and the pilot's families on 10.7.8 and 11.8.10 under `lctn0`. A target or profile not yet recorded answers every family in one go when its turn comes.

0. **The shared layer:** #2343, and #2349 with the comparison of successes (§7.2).
1. **Pilot.** `alter_constraint`, `sequence` and a case the server dies on, 237 written cases and 1,649 generated ones, on 10.7.8 and 11.8.10 under `lctn0`, as trials that wrote no answers. It showed that:
   - the forward and the reversed run agree on every case;
   - gdb names a function for every refusal: 937 on 10.7.8, 892 on 11.8.10;
   - the forms read are the statement's, under both parsers, on both releases;
   - the `.frm` comparison finds nothing the readout misses for the MariaDB-only cases;
   - a ruined server is replaced and the run goes on;
   - a crash is recorded as one, and a server killed for memory fails the target;
   - each kind of server stays under its limit (§9.2);
   - the comparison of §7.2 runs on its answers.

   The first recording has the same three families, with 265 written cases and 1,728 generated ones. Each refusal names its function, 993 on 10.7.8 and 948 on 11.8.10.
2. **Cases,** written with trials on 10.7.8 and 12.3.4, the two ends.
3. **Full targets,** one per command.
4. **Sweep,** and `sweep.tsv`. The user then decides on partial targets.
5. **Difference tables, and omni's two tables.**

## 11. Decisions

The user settled D1 to D10 on 2026-12-25, D2 to D7 after seeing each option with its cost.

- **D1. Releases.** 10.7.8 and the latest patches of 10.11, 11.4, 11.8 and 12.3 in full.
- **D2. Older patches and short-term releases.** Swept once and listed, not recorded. Whether any becomes a partial target is decided from the list (§3.2). This document had recommended recording them at once. The sweep comes first either way, so nothing is lost by looking at its list before deciding. TiDB's corpus does the same.
- **D3. Sites and forms.** gdb on the release build, and a debug build only for a release where gdb fails (§4.4). Five debug builds of our own would mean building five old source trees, and a second binary whose answers must be shown to agree.
- **D4. MySQL-only syntax.** The 64 cases MySQL accepts are kept, the 82 it refuses too are dropped (§5.1).
- **D5. Configuration.** Compiled defaults, with the fixture's character set written out (§4.1).
- **D6. `sql_mode=ORACLE`.** In a case's setup (§3.3). A profile would add at least 5 targets for the 8% of cases that differ.
- **D7. Scope.** MySQL's objects, plus sequences, packages, system-versioned and application-time tables, and aggregate stored functions (§5.2).
- **D8. Warnings in intents.** Settled with the shared layer (§5.3).
- **D9. How far.** Recording, and a table of omni against the answers, which compares successes as well as refusals (§7). Fixing omni is separate.
- **D10. Case files.** Per engine, not shared with MySQL.
- **D11. In-place changes and broken views are compared.** Chosen here (§7.2).
- **D12. Forms under `lctn0` alone.** Chosen here (§4.4).

## Appendix A. The probes

They are in `~/ddlwork/mariadb/` on the shared machine (`README.txt` there lists them), and are not part of the repository. The survey of 2026-12-24 ran under a load of 65 to 90. Its raw outputs were lost in a machine reset; the numbers here are from its notes. The runs of 2026-12-25 are the prototype of §7.2, the medians of §2, the refused statements of §4.2 and the sequence row of §4.3. Later that day two runs of under a minute, on one container under the guard, gave the memory of §9.2 and the two deaths of §4.2.
