# TiDB DDL behavior across releases

Status: 2026-12-25. Design agreed, and the pilot (§11, step 1) done: `ALTER TABLE` on columns, on 6.5.12 and 8.5.8. §11.1 says what it showed, and the sections below hold its corrections. The user gave the go-ahead for the rest the same day: the other families, all five releases and the sweep, in batches of a pull request each, the pilot's first. The cases of every family are recorded on all five releases since (§11.2), and the batches bring them in by family.

This is the TiDB counterpart of [the MySQL corpus](2026-12-21-mysql-ddl-behavior-across-releases-design.md) and [the PostgreSQL corpus](2026-12-17-pg-ddl-behavior-across-releases-design.md), and it is written as a difference from them. A fact here is one of three: *measured* on a server (§12 says how), *read* in TiDB's source or documentation, or *assumed*. A number with no such word is measured.

## Decisions

All settled by the user, 2026-12-25:

- **Releases.** The floor is 6.5. The last patch of each long-term line is recorded: 6.5.12, 7.1.6, 7.5.8, 8.1.2 and 8.5.8 (§3).
- **End point.** The work ends with the recording and a table of omni against the answers (§9). Fixing omni is separate work.
- **What that table compares.** Refusals and successes: where both take a statement, what omni's catalog changed is compared with what the server's schema changed (§9.2).
- **Cases** are TiDB's own files, not shared with MySQL's.
- **Shared code.** The engine-neutral recording code moves to `enginetest/ddlcorpus` in a PR of its own, which this design assumes (§10).
- **Machine.** The recording runs on the shared devbox, never while another engine records, and must not take the machine down (§6.6).

And seven more, which the sections below name by their labels:

| | Question | Decision, and what it rests on |
| --- | --- | --- |
| C1 | How a case gets a clean fixture (§6.2) | Repair the objects the case changed and compare with the baseline after every case. A repair took 0.07 to 0.19 s, a rebuild about 1.2 s |
| C2 | How far the source is covered (§8.2) | On all five releases, every error site in scope is reached or waived. 648 of 6.5.12's 713 (function, error) pairs are in 8.5.5 too, so most triage is done once |
| C3 | Where the cases come from (§5) | Start from MySQL's written cases, in files of TiDB's own, then add TiDB's. The probe ran 1,239 of the 1,439 in the families TiDB has: 763 give the same result, 380 another, and 96 do not exist in TiDB |
| C4 | A real cluster (§4) | None, a standalone server only. Of 1,231 statements run on PD, TiKV and TiDB, 4 answered otherwise, all `RECOVER`, `FLASHBACK` or `DISTRIBUTE` |
| C5 | Object kinds (§2.1) | Databases, tables, indexes, views, sequences, temporary tables, placement policies. Not `RECOVER`, `FLASHBACK` or resource groups |
| C6 | A second profile of server settings (§4) | None. The one setting fixed when a cluster is created changed 4 of 1,612 statements |
| C7 | Reading back after a refusal (§6.3) | Yes. A refused statement can leave a change |

## 1. Summary

**For every statement that creates, changes or drops a database, an object inside one, or a placement policy, record on the last patch of each supported TiDB line what the statement does to the schema, or how the release refuses it and which function of the server's source raised the refusal.**

```text
Go source, per release ──────▶ error sites (file, function, errno) ─────┐
tests/integrationtest ───────▶ refusals each needing a case ───────────┤
parser.y, per release ───────▶ grammar forms each needing a case ──────┤
                                                                       ▼
fixture + cases ──▶ generator ──▶ cases ──▶ release image × 2 ──▶ answers + sites ──▶ checks
                                        └─▶ the release's parser, no server ──▶ forms
```

One build answers everything. MySQL needs a debug build to name a refusal's site and a statement's grammar forms. TiDB's release image logs the Go stack of an error, and its parser is a Go package that a small program can link.

| Term | Meaning |
| --- | --- |
| Target | A release: `8.5.8`. There is no profile |
| Site | A call in the Go source that raises an error, with its file, function and error number |
| DDL job | How TiDB runs most DDL. The session checks the statement and queues a job, a worker runs the job through several schema states, and the session returns the job's error |
| Repair | Dropping and building again only the fixture objects a case changed |

The other terms are MySQL's (§1 there).

## 2. Scope

### 2.1 Statements

In scope: `CREATE`, `ALTER` and `DROP` of databases, tables, indexes, views, sequences and placement policies, `RENAME TABLE`, `TRUNCATE TABLE`, and temporary tables (global and local). `ALTER TABLE` includes what TiDB alone has: `AUTO_RANDOM`, `SHARD_ROW_ID_BITS`, `PRE_SPLIT_REGIONS`, TTL, `CACHE` and `NOCACHE`, clustered and nonclustered primary keys, global indexes, `PLACEMENT POLICY`, `ATTRIBUTES`, `AFFINITY`, interval partitioning, and several changes in one statement.

A placement policy belongs to the cluster, not to a database. It is in because tables, partitions and databases name it, `DROP` refuses one in use (8241), and `tidb/catalog` holds policies.

Out of scope:

- **`RECOVER` and `FLASHBACK`.** They bring back an object already dropped. The catalog keeps no dropped object, and `Exec` applies nothing for them.
- **Resource groups, bindings, statistics, accounts, `SPLIT`, `DISTRIBUTE`, `ADMIN`.** None changes a schema Bytebase syncs.
- **Triggers, events, routines, spatial and `FULLTEXT` types.** TiDB has none (8.5.5 takes `FULLTEXT` in `CREATE TABLE` and `ALTER TABLE … ADD`, warns 1214 and adds no index; `CREATE FULLTEXT INDEX` gets 8200). About ten cases stay, one a kind, to hold that TiDB refuses them. `CREATE PROCEDURE` is 1064 on 6.5.12 and 8108 from 7.1.6.

### 2.2 What this does not claim

As MySQL's (permissions, accounts, sites complete only as far as they are read), and:

- **What needs TiFlash.** A standalone server has no TiFlash node, so `SET TIFLASH REPLICA 1` answers 1105 on every release, and a vector index 8200 on 8.5.
- **A partial index added to an existing table.** 8.5.8 on a standalone server refuses `CREATE INDEX … WHERE` with 8200, `add partial index without fast reorg is not supported`. Fast reorg needs TiKV (read). Such an index in `CREATE TABLE` should work there (assumed), and is recorded if it does.
- **Clusters created on an older release.** One from before 6.0 keeps the old collation framework (§4). A foreign key made before 6.6 stays ineffective after an upgrade (read), and no case can make one.
- **Patch releases other than the last of each line** (§3).
- **TiDB Cloud's Starter, Essential and Premium tiers**, which run a variant with no image.

## 3. Releases

| Line | Pin | Digest Docker Hub lists, 2026-12-25 | End of life (PingCAP) |
| --- | --- | --- | --- |
| 6.5 | v6.5.12 | `sha256:41b805be324b…` | 2026-12-29 |
| 7.1 | v7.1.6 | `sha256:98305fb17dbe…` | 2027-05-31 |
| 7.5 | v7.5.8 | `sha256:e0e06d0ba946…` | 2027-12-01 |
| 8.1 | v8.1.2 | `sha256:2988a1652926…` | 2028-05-24 |
| 8.5 | v8.5.8 | `sha256:df168c764bf2…` | 2028-12-19 |

Each gets a row in `tidb/testdata/pins.tsv`. The digest matters: Docker Hub shows several tags pushed again long after their release (8.1.2 on 2026-07-24). The default pin, v8.5.5, stays for the existing suites.

**Why 6.5 is the floor.** Foreign keys were enforced from 6.6 (read), so 7.1 cannot stand for 6.5. Bytebase documents 5.0, which PingCAP stopped supporting in 2024-04. It would be cheap to record but would ask the catalog for one more behavior: 175 of 1,612 statements answer otherwise on 5.0.0 than on 6.5.12. **Bytebase's documentation should say 6.5; that change is not part of this work.**

What the probe showed between neighbors, of 1,612 statements, integer display widths aside:

| From → to | Another result | Same result, another definition | What changed, among others |
| --- | --- | --- | --- |
| 6.5.12 → 7.1.6 | 107 | 47 | Foreign keys are checked: 1452, 1553, 1701, 1822, 1824, 3730, 3734, 3780 where 6.5 accepts. Their `SHOW CREATE` loses `/* FOREIGN KEY INVALID */`, and an index is made for them. `REORGANIZE`, `COALESCE` and `ADD PARTITION` on more kinds of partitioning. Multi-valued indexes. 36 are routines (1064 → 8108) |
| 7.1.6 → 7.5.8 | 72 | 8 | `ALTER TABLE … PARTITION BY` and `REMOVE PARTITIONING` |
| 7.5.8 → 8.1.2 | 19 | 32 | `ROW_FORMAT` in `ALTER TABLE`; `COALESCE` and `ADD PARTITION` on KEY. A foreign key's parent in the same database is written without its database |
| 8.1.2 → 8.5.8 | 21 | 1 | Global indexes (8264 where 1503 was), `VECTOR`, `AFFINITY`. Every table's `SHOW CREATE` writes `int` where 8.1.2 writes `int(11)` (`deprecate-integer-display-length`, on from 8.5.0) |

**Patches change DDL too.** 6.5.0 and 6.5.12 differ on 15 statements, 7.5.0 and 7.5.8 on 8, 8.5.0 and 8.5.8 on 5. PingCAP adds features to 8.5 in patches (its support policy says so): non-unique global indexes in 8.5.4, `AFFINITY` in 8.5.5, partial indexes in 8.5.7. So a sweep ran the written cases on every patch from 6.5.0 on, but for 8.5.0 and 8.5.1, and recorded nothing. The README lists from which patch a line does what its target does ("The patches before a target"), so that a reader knows which patches a target speaks for. Development releases (6.6, 7.0, 7.2 to 7.4, 7.6, 8.0, 8.2 to 8.4) are neither recorded nor swept: they get no patches and no support.

## 4. Settings and the server

Each server is the pinned image with its built-in single-process store (`--store=unistore`) on a tmpfs, and these departures from its defaults:

| Setting | Value | Why |
| --- | --- | --- |
| `[log] enable-error-stack` | `true` | Puts the Go stack in the log (§6.4) |
| `tidb_ddl_error_count_limit` | 1 | A job that fails is tried again up to 512 times, a second apart. On 5.0.0 one refused `TRUNCATE PARTITION` blocked every later DDL. 1,612 statements answered alike on 8.5.5 at 512 and at 1 |
| `tidb_enable_gogc_tuner` | `OFF` | TiDB puts off collecting garbage until its heap nears 60% of its memory limit, itself 80% of the container's (read, `util/gctuner`). With it on, a server of 6.5.12 peaked at 1.74 GB of its 2 GB, more than half of it garbage. With it off the peak is 0.8 GB, and all 1,227 results of the pilot's cases stayed the same |

**No profile.** `lower_case_table_names` is 2 on TiDB, and its configuration item is gone (read). What else changes DDL:

| Setting | Changed, of 1,612 on 8.5.5 | How the corpus handles it |
| --- | --- | --- |
| `new_collations_enabled_on_first_bootstrap = false` | 4: 3 results, 1 definition | Not recorded. It is fixed when a cluster is created. It is off in clusters created before 6.0, which keep it when they are upgraded (read) |
| `tidb_enable_check_constraint = ON`, a global variable, off by default | 55: 30 results, 25 definitions, all about CHECK | The cases about CHECK turn it on in their setup |
| `tidb_enable_clustered_index = INT_ONLY`, a session variable | 3 definitions | Cases with it in their setup |
| `sql_mode`, `foreign_key_checks`, `tidb_allow_remove_auto_inc`, `tidb_enable_auto_increment_in_generated` | not measured | Cases with it in their setup |

A setup that sets a global variable would change every later case. The recorder keeps the default of each global variable a setup names and sets it back after the case. A session variable ends with the case's session.

**No cluster.** With one container holding PD, one TiKV and TiDB 8.5.5, 1,231 statements ran about five times slower than on the standalone server. Four answered otherwise: `RECOVER TABLE`, `FLASHBACK TABLE`, `FLASHBACK DATABASE` and `DISTRIBUTE TABLE`, all out of scope. Placement policies, resource groups, `ATTRIBUTES` and `AFFINITY` answered alike, since a standalone TiDB keeps its own stand-in for PD.

The account is `root`. A session starts with no default database and the server's default `sql_mode`.

## 5. Fixture and cases

**Fixture.** MySQL's, with TiDB's changes:

- `rel.t_geo`, the routines, triggers, events and the view over a function go. `t_types` loses its `POINT` column, and `db_latin1` takes `latin1_bin`, the one latin1 collation TiDB has under the new framework.
- Added: a table with a nonclustered primary key and one with a clustered key of two columns, a cached table, a global temporary table, an `AUTO_RANDOM` table, a TTL table, a sequence and a table whose default reads it, a partitioned table with a global index (8.5), and a placement policy with a table that uses it.
- `t_check` is built while CHECK is off, as on a default server, so it holds no constraint. The cases about CHECK build their own table after turning the switch on.

A file named `name@<range>.sql` runs on the releases of its range, as MySQL's do.

**Cases from MySQL.** Its 1,704 written cases that 8.0.46 runs under `lctn2` ran once on 8.5.5:

| Family | Cases | Run | Same result | Another | Not in TiDB |
| --- | --- | --- | --- | --- | --- |
| create_table | 404 | 368 | 198 | 130 | 40 |
| alter_table_options | 179 | 155 | 64 | 81 | 10 |
| alter_partition | 151 | 137 | 94 | 40 | 3 |
| alter_column | 136 | 119 | 73 | 33 | 13 |
| alter_index | 127 | 113 | 80 | 28 | 5 |
| view | 108 | 97 | 68 | 11 | 18 |
| drop_rename_truncate | 96 | 60 | 50 | 9 | 1 |
| alter_constraint | 87 | 73 | 56 | 17 | 0 |
| create_index | 81 | 63 | 39 | 22 | 2 |
| database | 70 | 54 | 41 | 9 | 4 |
| **Total** | **1,439** | **1,239** | **763** | **380** | **96** |

**The 200 cases not run are those with a setup.** The probe wrote the setup into the statement's own text, so TiDB answered 1064 to all of them. An earlier version of this table counted them as not in TiDB, and the counts in §3, §4 and §9 included them. They are out of every count now. No decision changed.

"Not in TiDB" is a statement TiDB cannot parse where MySQL answers something else. The other 265 cases are routines, triggers, events, libraries and masking policies. 45 of the 763 are syntax errors on both, which `tidb/parser`'s `compat.tsv` holds, so they are left out. About 1,100 cases are carried over, and most of the 200 with a setup (assumed), each with an intent of its own for TiDB, and with a release range where a line changed the answer.

"Same result" means the same success or the same error number. TiDB often accepts what it then ignores (an engine, a `CHECK`, a tablespace), with or without a warning, so a case that succeeds on both may still leave another table.

**TiDB's own cases**, about 350 (assumed):

- **One success case for each form** of a statement in §2.1 that MySQL lacks, and a case for each precondition the source checks on it.
- **TiDB's integration tests.** The 239 files of `tests/integrationtest` expect an error of 1,753 DDL statements. In the kinds in scope these are 285 pairs of statement kind and error, and the probe already raised 160. Every pair gets a case or a verdict, as MySQL's `mtr.tsv` does. The license is Apache 2.0, so a statement can be copied.
- **Forms and sites no case reached** (§8).

**Mutations.** MySQL's, with these differences:

- **Kinds.** The tables swapped in for a case's table are a view, a partitioned table, a foreign key's parent and child, a mixed-case name, another database, a nonclustered key, a cached table, a global temporary table and a sequence.
- **`ALGORITHM`** varies as in MySQL: TiDB compares the clause with the algorithm it would use (`ALGORITHM = INSTANT` on `ADD INDEX` gets 1846).
- **`LOCK`** does not vary. TiDB parses it and ignores it (read), so three cases hold that instead of the 1,092 mutations MySQL's generator writes for these families.

The 2,250 cases written make 4,624 (6.5.12) to 5,234 (8.5.8) a release with their mutations. An earlier version of this section expected about 9,400, from MySQL's ratio. Only what a success case marks is mutated, and most of the cases written here test one refusal or mark nothing.

## 6. Recording

### 6.1 A case

Each worker owns a server and runs one session at a time on it:

```text
reset: repair what the last case changed, restore global variables, compare with the baseline
new session: setup, then the statement, then SHOW WARNINGS
read the server's log for the statement's lines          (after a refusal)
read what differs from the baseline                      (after a success and after a refusal)
```

Two runs per target, on separate servers: in case order, and in reverse. An answer is written only if both runs agree on all of it, the site included. The two orders agreed on every answer of all five releases. The reversed order varies what a server generates: table, index and job ids, schema versions, and how many jobs came before.

**A server is replaced after every 500 cases, when it dies, or when a repair does not give the baseline back.** With the garbage collector at its usual pace (§4) a server levels off: after 500 cases it holds 0.4 to 0.5 GB of its own and 256 MB of store.

### 6.2 Repair (C1)

TiDB has no template database, and DDL commits by itself. Rebuilding the fixture took about 1.2 s on 8.5.5 at a load near 75. Repairing takes these steps, with `foreign_key_checks = 0`:

1. Drop each object that differs from the baseline, and each database or policy the baseline lacks. A cached table refuses `DROP`, so it gets `NOCACHE` first.
2. Run the fixture's statements for those objects again, in the fixture's order. A changed or dropped database builds the whole fixture again.
3. Read everything back and compare it with the baseline, ids aside. On a difference the recording counts it and goes on with a new server.

Some changes show in no definition:

- **Rows.** A setup's `INSERT`, or a `TRUNCATE`, changes rows only. So a repair also takes every object the setup or the statement names, and the reversed run catches the rest.
- **Global variables**, which are set back by name (§4).

In the probe, each run made about 760 repairs on 8.5.5, and all read back equal to the baseline but the two after `ALTER TABLE … CACHE`, where step 1 did not yet know `NOCACHE`. The probe skipped the read after a refusal, which let a few changes into a later case.

### 6.3 What is read (C7)

| Source | Read | What it is for |
| --- | --- | --- |
| `SHOW CREATE` of every database, table, view, sequence and policy | After every case | The definition. It does not say everything: `ALTER COLUMN … SET DEFAULT` on a generated or an `AUTO_INCREMENT` column changes `COLUMNS.COLUMN_DEFAULT` and no text |
| `INFORMATION_SCHEMA`: `SCHEMATA`, `TABLES`, `COLUMNS`, `STATISTICS`, `TIDB_INDEXES`, `TABLE_CONSTRAINTS`, `KEY_COLUMN_USAGE`, `REFERENTIAL_CONSTRAINTS`, `CHECK_CONSTRAINTS` and `TIDB_CHECK_CONSTRAINTS` (where a release has them), `VIEWS`, `PARTITIONS`, `SEQUENCES`, `PLACEMENT_POLICIES` | For the objects whose definition or JSON changed | What Bytebase's sync reads. Reading all of it takes about 0.4 s |
| `GET /schema/<database>` on the status port | After every case | The table as TiDB stores it, as JSON, in 0.03 to 0.1 s. It finds the objects that changed |

What the JSON alone showed was counters (`revision`, `max_idx_id`) and how a job partitions a table (`ddl_type`, `ddl_expr`), and no answer keeps them. An earlier version of this section said the JSON alone shows the default of a generated column. `COLUMNS.COLUMN_DEFAULT` shows it too, on both releases of the pilot.

The rows of `COLUMNS` that are a view's are a relation of their own, `view columns`. TiDB works them out from the tables each time they are read, so they follow a table's change, and a view that no longer resolves has none.

A local temporary table is in no list, and only its own session sees it. So the case's session also runs `SHOW CREATE TABLE` on each table the statement names.

Left out as noise: ids, times, row counts, sizes and cardinalities, and `update_timestamp`. A table id that changed is written as a fact, as MySQL's is: `TRUNCATE` gives a new one.

**After a refusal the schema is read too.** On 8.5.5:

- `ALTER TABLE t COMMENT = 'two' KEY_BLOCK_SIZE = 8` answers 8200 and leaves the comment changed. Options separated by spaces are applied one at a time. With a comma between them nothing changes.
- `DROP TABLE t, missing` answers 1051 and drops `t`.
- `RENAME TABLE r1 TO r2, missing TO r3` answers 1146 and renames nothing.

An answer holds one error. `SHOW WARNINGS` lists it and what else TiDB noted. TiDB leaves no object invalid: a view whose table is gone keeps its text.

### 6.4 Where a refusal was raised

With `enable-error-stack`, two kinds of log line hold a stack with function, file and line:

- `command dispatched failed`: the statement's error, written before the client gets it (read), so the line is there when the recorder looks.
- `run DDL job error`, and `DDL job is cancelled normally` for a job cancelled at once: the job's error. Where a job failed, the statement's own stack names only the code that waited for the job (`DoDDLJobWrapper`), so the job's line is read first.

From 7.5.8 the job's line carries the connection id. On 6.5.12 and 7.1.6 it does not, and the recorder takes the job lines written since the statement began, which is safe with one session a server.

A site is the innermost frame outside `pingcap/errors`. The answer names it by function and file. The line moves with every release, so it stays out of the answer. A report (`OMNI_DDL_REPORT`) gives it.

**Not every error has a stack.** TiDB raises some with calls that record none. Of nine refusals a job can raise, run on each release:

| Release | Reached the job | Named |
| --- | --- | --- |
| 6.5.12 | 6 | 4 |
| 7.1.6 | 7 | 5 |
| 7.5.8 | 9 | 8 |
| 8.1.2 | 9 | 8 |
| 8.5.8 | 9 | 9 |

In the pilot every refusal but two kinds is named: 319 of 437 on 8.5.8 and 310 of 426 on 6.5.12. The rest are 1146, a missing table, which `infoschema` raises with a call that records no stack (`FastGenByArgs`), and `YEAR(2)`, 1818, which the parser raises. Most of the 1146 are the mutations that name a missing table or database: of the written cases only `YEAR(2)` is unnamed.

Over the probe on 8.5.5, 572 of 617 refusals other than syntax errors had a named frame. 29 of the 45 without were 1146 and 7 were 1051. Such an answer says `site: none`, and §8.2 says how it counts. A syntax error comes from the grammar and has no site.

### 6.5 Speed

Measured in the pilot, for each server at a load of 30 to 40. The second recording, at 45 to 66, took 0.49 s and 0.22 s a case:

| | Run the case | Read | Repair, for each case | All |
| --- | --- | --- | --- | --- |
| 6.5.12 | 0.10 s | 0.12 s | 0.21 s | 0.43 s |
| 8.5.8 | 0.02 s | 0.09 s | 0.05 s | 0.16 s |

8.5.8 runs DDL several times faster than 6.5.12, and a repair is DDL. The whole corpus took 8 to 12 minutes a release with 8 servers at once (§11.2).

### 6.6 Keeping the machine up

The devbox also runs CI and other threads, and has gone down under recordings before. Every pilot, trial, sweep, recording and `OMNI_RECORD=verify` run goes through a guard (`~/ddlwork/engines/guard.sh <GB> <name> -- <command>`), which lets one run at a time through across engines, does not start unless the budget plus 8 GB is available, and stops the run when memory, swap or disk gets short.

| | Pilot and first recording | Most, once a log shows what a server takes |
| --- | --- | --- |
| Servers at once | 4 (2 a run) | 8 (4 a run), as the whole corpus was recorded: none took more than 0.9 GB |
| Limit of each container | 2 GB, of which 1 GB for its tmpfs at most, and no swap (`--memory-swap` equal to `--memory`) | The same |
| Budget given to the guard | 8 GB | 8 GB |

- **Why 2 GB.** The pilot's servers peaked at 0.8 GB on 6.5.12 and 0.94 GB on 8.5.8, page cache included, once the garbage collector was set (§4). Families that make tables of thousands of partitions may take more. A server is replaced after 500 cases (§6.1). A container that grows past its limit dies alone. With `--memory` alone it could take as much swap again.
- **One target, or one patch of the sweep, per command.** A stop loses that one only.
- **A server killed for memory is not an answer.** `result: crash` is only for a TiDB that died by itself. The exit code does not tell the two apart, so the recorder reads two things: docker's `OOMKilled`, and what TiDB wrote last. The Go runtime writes `panic:` or `fatal error:` to standard error, not to TiDB's log file, so the recorder keeps the container's output too. With `OOMKilled`, with a fatal error about memory, or with neither line, the case fails, the target writes nothing and records again. Each container holds one TiDB and nothing else, so `OOMKilled` is about that server.
- **TiDB's own limit is not an answer either.** At 80% of the container's memory TiDB cancels the statement that uses the most (`tidb_server_memory_limit`, read), with 8175 or 8176. Either error fails the target in the same way.
- **When the guard refuses or stops a run** (exit 74 or 75): read its log, remove this recording's containers and no others, use fewer servers or wait, then run the target again. Its limits are not raised. After two stops on one target the work stops, and the coordinating thread is told.
- **After a run** no container of it is left, and a swept patch's image is removed.

## 7. Files

As MySQL's, in `tidb/catalog/testdata/exec/` behind a `go.mod` fence. The recorder is `tidb/internal/ddlcorpus`, the source reader `tidb/internal/tidbsource`, and the tests `TestDDLCorpus`, `TestDDLSites` and `TestDDLCorpusExec` in `tidb/catalog`. The differences:

- `answers/` names a target by its release alone.
- `itests.tsv` replaces `mtr.tsv`.
- `aliases.tsv`, as PostgreSQL's, pairs the functions that raise one check on two releases. 8.5 moved the statements' side of DDL from `(*ddl)` to `(*executor)`, which renamed the site of 142 refusals.
- `sites/` and `forms/` hold one file per release for all five, not for representative ones only.
- `omni_changes.tsv` stands beside `omni.tsv` (§9.2), as in PostgreSQL's corpus.
- `differences.txt` compares each release with the next (6.5.12, 7.1.6, 7.5.8, 8.1.2, 8.5.8), through the shared classifier. Known rows for its tables: integer display widths, `/* FOREIGN KEY INVALID */`, a foreign key parent written with its database, and 1064 against 8108 for routines.
- `tidb/testdata/sources.tsv` pins each release's source tarball.

An answer would read:

```text
== con.fk.add.types
-- 6.5.12
   ALTER TABLE rel.t_empty ADD FOREIGN KEY (c) REFERENCES rel.t_parent (a)
result: ok
…
-- 7.1.6 7.5.8 8.1.2 8.5.8
   ALTER TABLE rel.t_empty ADD FOREIGN KEY (c) REFERENCES rel.t_parent (a)
result: ERROR 3780
site: <function> (<file>)
…
changes: none
```

A function that a release moved to another file, or renamed, splits the group. `differences.txt` classes that as `wording`.

## 8. Coverage

### 8.1 Grammar forms

A form is one alternative of a rule in `pkg/parser/parser.y` (`parser/parser.y` on 6.5 and 7.1). The generated parser prints each reduction when its package variable `yyDebug` is 2. A recording builds a small program against the release's own parser module, from the pinned source, reaches the variable with `go:linkname`, and parses every generated statement under its session's `sql_mode`. No server is involved. Tried on the parsers of 5.0.0 and 8.5.5.

The reduction names a rule and a number, and the reader maps the number to an alternative by its order in the file. The pilot checked that: every rule of `parser.y` has as many alternatives as the generated parser has numbers, each with as many symbols (2,584 on 6.5.12, 2,958 on 8.5.8), and 31 statements chosen where neighbors are equally long take the alternative a reader expects (`TestFormReader`). From the statements of §2.1, short of expressions, queries, names and literals, 8.5.5 has 763 forms in 231 rules. The probe's statements reached 587, counted per rule. As in MySQL, a form is reached or exempt.

### 8.2 Error sites (C2)

The source is Go, so `go/parser` reads it exactly, where MySQL's reader searches text. A site is a call that makes an error (`GenWithStack`, `GenWithStackByArgs`, `FastGen`, `FastGenByArgs`, `errors.New`, `errors.Errorf`), an `Err…` value returned as it is, assigned or passed to `errors.Trace`, or an error an action of `parser.y` appends. The files list a function and an error number, with how many places raise it. They do not list lines: a patch moves them, and an answer names the function alone (§6.4).

In scope are the functions `inventory.tsv` names, the actions of the grammar rules that §8.1 has in scope, and any function whose site an answer names, as in MySQL's corpus. `inventory.tsv` leaves out the files of statements out of scope, such as `cluster.go` and `resource_group.go`.

| Release | Places | (Function, error) pairs | A case reaches | Waived |
| --- | --- | --- | --- | --- |
| 6.5.12 | 1,140 | 821 | 573 | 248 |
| 7.1.6 | 1,221 | 867 | 598 | 269 |
| 7.5.8 | 1,302 | 937 | 639 | 298 |
| 8.1.2 | 1,326 | 947 | 642 | 305 |
| 8.5.8 | 1,443 | 1,009 | 682 | 327 |

An answer reaches a pair when it has the pair's error number and names a frame the pair can come up at:

1. An error made with a stack comes up at its own function.
2. One made with none comes up at the first function above it that calls `errors.Trace`. The reader finds those functions through the callers, by name and without types, and lists each one. If there are more than sixteen, any frame will do.
3. On 6.5 and 7.1, `errors.Trace` adds no stack to an error `FastGenByArgs` made ([pingcap/errors#69](https://github.com/pingcap/errors/pull/69)), so such an error comes up with no frame.
4. An answer that names no frame reaches every pair of its number that can come up with none.

Rules 2 and 4 can count a pair that no case reached, and nothing shows it when they do. An answer whose site no pair explains fails the check.

Every other pair has a waiver, which names its class and the lines that show why. The 482 rows, by class:

| Class | Rows | Why no case reaches it |
| --- | --- | --- |
| `internal` | 246 | An invariant the server's own callers keep: an earlier check refuses first, or a switch has no other case |
| `scope` | 106 | Raised for an object or a statement outside the corpus |
| `concurrency` | 73 | Needs another session: a lock, a wait, or a change between the check and the job |
| `cluster` | 25 | Needs TiKV, PD or TiFlash, or a second TiDB server |
| `fault` | 22 | Needs a failure: memory, a write, a damaged definition |
| `privilege` | 4 | Refuses a user without a privilege. The corpus runs as root |
| `unlogged` | 4 | A case does reach it, which the row names. The server logs no stack for this error (README, "Error sites") |
| `setting` | 2 | Needs a server setting no recording starts with |

The waivers were written from the source. 34 of them were then checked against the lines they cite, and all hold.

### 8.3 Checks

MySQL's table (§8 there) holds, less the row on the debug build, plus:

| Risk | Check |
| --- | --- |
| A repair leaves something behind | The fixture is compared with the baseline after every case, not every twentieth |
| A repair cannot see it (rows, a session's effect) | The reversed run |
| A setup changes a global variable | It is set back by name; at the end of a run every global variable is compared with its value at the start |
| A job retries and hides its first error | `tidb_ddl_error_count_limit = 1`; the job's first logged error must have the number the client got |

## 9. Omni against the answers

`TestDDLCorpusExec` loads the fixture a target builds into a new `tidb/catalog`, runs the case's setup and statement on it, and compares two things with the answer. It needs no server. Its files work as PostgreSQL's do: a case that agreed and no longer does fails and is never written, and a difference that closed or changed is committed with `-update-compat`.

`tidb/catalog` models one release, 8.5.5, and all five targets run on it.

### 9.1 The result

`omni.tsv` holds, for every case, the server's result and omni's: taken, or the error number. What the probe shows, on the written cases of the families in scope:

| | 6.5.12 | 7.1.6 | 7.5.8 | 8.1.2 | 8.5.8 |
| --- | --- | --- | --- | --- | --- |
| Same result | 77.0% | 79.9% | 83.9% | 84.5% | 85.5% |

On 8.5.8, of 200 disagreements in 1,377 cases, 138 are statements omni takes and TiDB refuses, 60 are another error number, and 2 are refusals of what TiDB takes.

### 9.2 What a statement changed

For a case both take, the test compares what the statement changed. For a case both refuse it does the same, since a refused statement can leave a change (§6.3). `omni_changes.tsv` lists every difference.

**What is compared.** Each side gives, for each object, the lines the statement added to and removed from its definition. The test compares those lines, not whole definitions, so that a difference already in the fixture shows once, under the fixture, and not in every case on that table.

| Relation of the readout | What omni's catalog states, and how the test writes it |
| --- | --- |
| `SHOW CREATE` of a table, a global temporary table or a cached table | `Catalog.ShowCreateTable` writes TiDB's text: columns, defaults, generated columns, collations, keys and their clustering, foreign keys, CHECK, partitions, TTL, `AUTO_RANDOM`, placement, comments |
| … of a local temporary table | `ShowCreateTable` under the shadowed name, as the case's session reads it |
| … of a view | `Catalog.ShowCreateView` |
| … of a sequence | `Catalog.ShowCreateSequence` |
| … of a database | The catalog holds its character set, collation and placement policy but no method writes the text. The test writes it |
| … of a placement policy | The catalog holds its options in the order the statement gave them. The test writes them in TiDB's order |
| `COLUMNS`, for views | `DatabaseMetadata` gives each view column's name, order and type, which `SHOW CREATE VIEW` does not. Of a view that no longer resolves TiDB lists no column, and omni lists every column, those it cannot derive with no type, so each such case shows as a difference |
| `PARTITIONS`, for HASH and KEY | The catalog holds each partition's name. `SHOW CREATE` writes only `PARTITIONS 4` |

This goes further than PostgreSQL's comparison. That one compares the rows a statement added and removed, and leaves out a row changed in place. Here nearly every `ALTER TABLE` changes one object's text in place, and omni already writes that text: `TestSimulation` holds it to TiDB's.

**Older releases.** Omni writes 8.5's text. The rows of `rewrites.tsv`, which `differences.txt` needs anyway, turn an older release's text into 8.5's first. One rule is code beside its row: the database 6.5 to 7.5 write before a foreign key's parent goes only where it is the table's own.

**What is left out, and why:**

| Left out | Why |
| --- | --- |
| The other `INFORMATION_SCHEMA` relations | They follow from the text, but for `COLUMNS.COLUMN_DEFAULT` after a `SET DEFAULT` on a generated or an `AUTO_INCREMENT` column (8 cases a release in the pilot). Omni's text does not show such a default either, so the comparison counts those cases as equal |
| `AUTO_INCREMENT` and `AUTO_RANDOM_BASE` of a table that holds rows | The server hands out ids in batches (30,001 after two rows), and the catalog has no rows |
| New table ids | The catalog holds none |
| Warnings, rows affected, the error's text and site | `Exec` returns none of the first two, and omni's wording is its own |
| A case whose setup omni refuses | Omni never reaches the statement. `omni.tsv` says `setup:` |

**What to expect.** The probe's written cases, with whole definitions compared, integer widths on 8.1.2 and before rewritten to 8.5's form, and neither databases nor policies nor view columns:

| | 6.5.12 | 7.1.6 | 7.5.8 | 8.1.2 | 8.5.5 |
| --- | --- | --- | --- | --- | --- |
| Both take the statement | 574 | 591 | 633 | 642 | 649 |
| Same change | 502 | 528 | 576 | 614 | 622 |
| Of those, no change on either side | 116 | 119 | 120 | 126 | 126 |

Of the 27 that differ on 8.5.5, 6 are `AUTO_INCREMENT` alone, 4 come from the probe's flaw (§12) and 1 from its reading a local temporary table in another session. The other 16 are what this table is for. For example:

- `RENAME TABLE rel.t_parent TO rel.t_new`: TiDB rewrites the foreign key of `other.t_ref`, a child in another database. Omni leaves it.
- `ALTER TABLE rel.t_plain RENAME TO rel.T_PLAIN`: TiDB keeps the old name. Omni renames.
- `CREATE TABLE rel.t_new (b BLOB(10000000000000000000))`: TiDB stores `tinyblob`, omni `longblob`.
- `MODIFY a BIGINT AUTO_RANDOM(6)`: omni loses `AUTO_RANDOM`.

### 9.3 Not part of this work

Listed so that it is not lost: a release model in the catalog, for which Bytebase already passes `8.0.11-TiDB-v8.5.5` in `review.Target.EngineVersion`; whether sync should read `tidb_enable_check_constraint`; and the differences the two tables list.

## 10. What it needs from the shared layer

Checked against the interface sketched on 2026-12-25 (`Dialect`, `Engine`, `Server`, `Tracer`). It fits, with TiDB's part being:

- **`Reset`** repairs, restores global variables and compares (`CheckEvery` is 1). It answers that the server is ruined after 500 cases or a bad repair, and the loop starts another.
- **`Execute`** fills the site from the log, on every target, so the two runs compare it. The recorder keeps the lines itself for `sites/`.
- **`Read`** is called after a refusal too, and before the case's session ends, which the local temporary tables need.
- **`Dialect`**: containers are databases, `Algorithms` has no `LOCK`, and a placement policy is a kind that no container holds, which the sketch has yet to say.

The forms need no server and no third run: an `Engine` that implements the shared layer's `FormReader` is asked for each statement's.

`omni.tsv` and `omni_changes.tsv` (§9) follow the same rules in every engine. `enginetest/ddlcorpus`'s `Judge` holds them, and TiDB says what is compared.

Not needed: several errors in an answer, a range of several spans, an intent that names a warning, a target that answers part of the cases.

## 11. Steps and cost

1. **Pilot**, done 2026-12-25 (§11.1): the `alter_column` family, 173 written cases with their mutations, on 6.5.12 and 8.5.8, one command each, with two servers a run.
2. **Cases**: MySQL's carried over, then TiDB's own, run as trials that write nothing.
3. **Recording** of all five releases, then sites, waivers and forms.
4. **The sweep** of every patch from 6.5.0 on, and **the table** of omni against the answers.

All four are done.

What they cost is in §11.2.

### 11.1 What the pilot showed

| Asked | Result |
| --- | --- |
| The forward and the reversed run agree | Yes, on 1,227 cases of 6.5.12 and 1,252 of 8.5.8. A second recording gave the same answers again |
| Every repair reads back equal to the baseline | Yes, all 3,252 of the first recording and 3,257 of the second. None rebuilt the whole fixture |
| Refusals name their sites | 310 of 426 on 6.5.12 and 319 of 437 on 8.5.8, all but 1146 and one 1818 (§6.4) |
| A reduction maps to the right alternative | Yes (§8.1) |
| A case costs about 0.3 s | 0.43 s on 6.5.12, 0.16 s on 8.5.8 (§6.5) |
| After 500 cases a server stays well under 2 GB | Peaks of 0.8 and 0.94 GB, after a setting (§4). 1.74 GB on 6.5.12 before it |

Omni against the two releases:

| | 6.5.12 | 8.5.8 |
| --- | --- | --- |
| Same result | 90.4% | 91.1% |
| Same change, where both take or both refuse | 88.9% | 90.6% |

On 8.5.8, 83 of the 113 cases with another change are views that no longer resolve (§9.2).

### 11.2 The five releases

Every family, with its mutations, was recorded on 2026-12-25 in one guarded run a release, with 8 servers at once on the shared devbox at a load of 65 to 90. The times are that run's. 14 cases came later, for error sites that no case reached (§8.2), and their five families were recorded again.

| | 6.5.12 | 7.1.6 | 7.5.8 | 8.1.2 | 8.5.8 |
| --- | --- | --- | --- | --- | --- |
| Cases | 4,637 | 4,728 | 5,012 | 5,022 | 5,246 |
| Machine time, both runs | 8 min | 11 min | 9 min | 12 min | 9 min |
| Most memory of a server | 0.77 GB | 0.86 GB | 0.87 GB | 0.87 GB | 0.87 GB |
| Cases on which the two runs disagree | 0 | 0 | 0 | 0 | 0 |

The files of all five take 17 MB, and 0.6 MB compressed. An earlier version of this section expected 10,000 to 11,500 cases a release, 1.5 to 4 hours and 40 to 60 MB.

Omni against every family:

| | 6.5.12 | 7.1.6 | 7.5.8 | 8.1.2 | 8.5.8 |
| --- | --- | --- | --- | --- | --- |
| Same result | 78.8% | 80.1% | 81.8% | 82.0% | 81.1% |
| Same change, where both take or both refuse | 90.3% | 92.0% | 91.6% | 91.8% | 92.3% |

An older release refuses statements a later one takes (`REORGANIZE PARTITION` before 7.1, `ALTER TABLE ... PARTITION BY` before 7.5), which omni takes for every release.

## 12. The probes behind the numbers

2026-12-24 and 25, on the shared 20-core devbox at a load of 65 to 105, one container at a time with at most 6 GB. Four TiDB processes ran in one container, except on the cluster.

- **Statements.** 1,842: MySQL's 1,704 written cases, and 138 for what TiDB alone has. They ran once each on 5.0.0, 5.4.3, 6.1.7, 6.5.0, 6.5.12, 7.1.6, 7.5.0, 7.5.8, 8.1.2, 8.5.0, 8.5.5 and 8.5.8, and on 8.5.5 again with every readout, with CHECK on, with the old collation framework, with `INT_ONLY` keys, and on a cluster (1,231 of them).
- **Two known flaws.** The 200 MySQL cases with a setup in the families TiDB has, and 30 in the others, were run with the setup's text inside the statement, and are left out of every count (§5). And the probe did not read back after a refusal, so a refused statement that changed something reached the next case of its server. Counts may be off by one or two.
- **Omni.** `tidb/catalog` at `ff1a17432` ran the same statements on the same fixture.
- **Not tried:** TiFlash, a partial index on a cluster.
- **Files.** `~/ddlwork/tidb` on the devbox: the statements, the fixture, the probe programs and `results/res.tgz`. They are scratch, not part of the corpus.
