# The TiDB DDL corpus

What TiDB does with each DDL statement, on each release it answers for, recorded and replayed without a server. `TestDDLCorpus` in `tidb/catalog` runs it; `tidb/internal/ddlcorpus` records it, and `enginetest/ddlcorpus` holds what every engine's corpus shares. It follows the MySQL corpus, whose [README](../../../../mysql/catalog/testdata/exec/README.md) says what the two have in common; this file says what is TiDB's own. The design is `docs/specs/2026-12-24-tidb-ddl-behavior-across-releases-design.md`.

It answers for the last patch of each long-term line from 6.5: 6.5.12, 7.1.6, 7.5.8, 8.1.2 and 8.5.8. Its cases are every statement that creates, changes or drops a database, a table, an index, a view, a sequence or a placement policy (design, §2.1).

## Files

| File | Holds | Written by |
| --- | --- | --- |
| `cases/<family>.tsv` | The cases, one a row: `id`, `op`, `intent`, `releases`, `setup`, `statement` | Hand |
| `fixture/NN-<name>.sql` | The databases every case runs on. `name@<range>.sql` runs on the releases of its range, after `name.sql` | Hand |
| `kinds.tsv` | The tables the kind mutation swaps a case's table for | Hand |
| `answers/<family>.txt`, `setups/<family>.txt`, `index.tsv`, `objects/`, `baseline/`, `forms/` | The recorded answers, a target being a release (`8.5.8`) | A recording |
| `grammar.tsv`, `itests.tsv` | What the cases must reach: the forms of `parser.y`, and the errors TiDB's own tests expect ("Recording") | Hand |
| `inventory.tsv`, `waivers.tsv` | The source whose error sites the cases must reach, and the sites none need reach, each with its class ("Error sites") | Hand |
| `sites/<release>.tsv` | The error sites in scope of each release's source | `TestDDLSites`, a recording |
| `rewrites.tsv`, `changes.tsv`, `aliases.tsv` | What a release writes, answers or names otherwise for every object or statement of a kind ("Differences") | Hand |
| `differences.txt` | The differences between neighboring releases | `-update-differences`, a recording |
| `omni.tsv`, `omni_changes.tsv` | What omni's `catalog.Exec` does with each case on each release, and what it changes, where that is not what TiDB did ("Holding omni to the answers") | `TestDDLCorpusExec` |

Never edit a recorded file by hand. The `go.mod` here holds no code: it keeps the corpus out of the module zip.

## Writing cases

As MySQL's, with these differences:

- `op` is the `ast.AlterTableType` of an `ALTER TABLE`'s first item (`pkg/parser/ast/ddl.go`), and any other statement's node (`CreateTableStmt`).
- `intent` is `success`, `error <number>` or `crash`, and may name a warning: `success warning 1105`. One that differs by release is written `6.5 error 1054 | error 3855`.
- `{rel.t_plain}` marks an object, `{rel.t_plain.b}` a part of a table, `{new.column:x}` a new name. The kinds a marker may name are in `tidb/internal/ddlcorpus/corpus.go`.
- The mutations are MySQL's, without `LOCK`: TiDB parses the clause and reads it nowhere.
- A setup may set a global variable, `tidb_enable_check_constraint` for one. The recorder sets every global variable back after the case.
- A case has no id `setup`.
- A case that sets `ATTRIBUTES` makes a table of its own, with a name no other case uses. A server with no PD keeps the attributes by the table's name after a `DROP`, and the next table of that name gets them back when it is renamed or truncated.

### What no case can hold

Some statements leave a server that cannot be read, or cannot be repaired, after them. A new case near one of these is tried alone first (`OMNI_DDL_TRY`):

| Statement | Release | What follows |
| --- | --- | --- |
| `RENAME INDEX` of an index on an expression | 6.5 (measured), 7.1 to 8.1 (read in the source) | A read of `INFORMATION_SCHEMA.STATISTICS` panics: the hidden column gets a new name, and the index still names the old one |
| `ADD FOREIGN KEY` on a column with no index, which the rows refuse | 6.5 with `tidb_enable_foreign_key` on | The job makes the index first, and dropping it again is refused (1553) and tried for ever |
| `ADD FOREIGN KEY`, `DROP COLUMN` of its column, in one statement | 6.5 | The key stays on a column that is gone, and a read of `INFORMATION_SCHEMA.KEY_COLUMN_USAGE` panics (read in the source) |
| `PARTITION BY RANGE (...) INTERVAL (1)` over 10,000 values | 6.5, 7.5, 8.1 | The table gets 8,192 partitions or more, an answer of 4 MB |

## Recording

One target at a time, under a guard of the machine's memory:

```bash
OMNI_RECORD=1 OMNI_DDL_TARGETS=8.5.8 go test ./tidb/catalog/ -run '^TestDDLCorpus$' -count=1 -timeout 55m
```

A run holds the machine for every engine, so a target of many cases is recorded in parts, a few families each: `OMNI_DDL_FAMILIES=view,sequence` records those and leaves the target's other answers as they are. After a change of the fixture or the readout, the first part drops the target's old answers, and the replay fails until every family is recorded.

Each target runs every case twice, on servers of its own: once in the cases' order and once in reverse. An answer is written only where both runs agree on all of it. `OMNI_DDL_WORKERS` sets the servers a run has (2). A server is one container of the pinned image with its built-in store on a tmpfs (`tidb/internal/testcontainer.StartFresh`), which may take 2 GB and no swap. It departs from the image's settings in three:

| Setting | Value | Why |
| --- | --- | --- |
| `[log] enable-error-stack` | `true` | The log holds the Go stack of each error, which names a refusal's site |
| `tidb_ddl_error_count_limit` | 1 | A job that fails is tried again up to 512 times otherwise, a second apart |
| `tidb_enable_gogc_tuner` | `OFF` | TiDB puts off collecting garbage until its heap nears half the container's memory otherwise |

After a case the recorder repairs what it changed instead of building the fixture again: it drops each object that differs from the baseline and runs the fixture's statements for it. It reads everything back, and a server whose schema is not the baseline then is replaced, as is one that ran 500 cases.

An answer is the server's: the result and the rows it affected, or the error, its message, its SQLSTATE and its site; what `SHOW WARNINGS` lists; and what changed in `INFORMATION_SCHEMA` (its `ATTRIBUTES` too) and each object's `SHOW CREATE` text. The rows of `COLUMNS` that are a view's are a relation of their own, `view columns`. TiDB works them out from the tables as they are now, so a table's change shows there too, and a view that no longer resolves has none.

A refusal's site is the innermost function of the error's stack in the server's log: the failed job's, where a job raised it, else the statement's. `site: none` is a refusal whose error has no stack. A syntax error (1064) has no site.

Never answers: 8175 and 8176, with which TiDB cancels a statement to save memory, and a server the kernel killed for its memory. Either fails the target.

`OMNI_DDL_TRY=<regexp>` runs the matching cases and writes nothing, `OMNI_RECORD=verify` records and fails where the committed files differ, `OMNI_DDL_SWEEP=1` makes a trial run the answers alone on a release named by its image's tag, and `OMNI_DDL_REPORT=<dir>` writes each answer with its site's line, its grammar forms and how long it took, and keeps the servers' logs.

**Grammar forms.** The release's own parser, a Go package in its source tarball (`tidb/testdata/sources.tsv`), parses each statement and lists the rules it reduces (`tidb/internal/ddlcorpus/forms.go`). `forms/<release>.txt` holds each form and the first case that reached it. `TestDDLCorpus` holds each release's forms to its `parser.y` and to `grammar.tsv`, as MySQL's does: every form of a DDL statement, short of expressions, queries, names and literals, is one some case takes, or a row says why none can.

**TiDB's own tests.** `itests.tsv` lists each error TiDB's integration tests (`tests/integrationtest`, 8.5.8) expect of a DDL statement, with the case that raises it, or why none does.

## Error sites

`TestDDLSites` holds the answers to the places in each release's source that raise an error. Without a server, every site `sites/<release>.tsv` lists is one some answer on that release names, or a row of `waivers.tsv` waives it with a class (`ddlcorpus.WaiverClasses`), and every site an answer names is one the file lists. A waiver of a site a case reaches fails, and so does one that waives nothing.

A recording reads the source tarball `tidb/testdata/sources.tsv` names (`tidb/internal/tidbsource`). It needs no server, and follows a recording of answers:

```bash
OMNI_RECORD=1 go test ./tidb/catalog/ -run '^TestDDLSites$' -count=1
```

A site is a call that makes an error, or an error's name returned as it is. In scope are the functions `inventory.tsv` names, the actions of the grammar rules in `grammar.tsv`'s scope, and each function whose site an answer names. The reader works from the names in the source and reads no types, so three things are looser than a trace:

- An error made with no stack (`FastGenByArgs`) is named by the first function above it that calls `errors.Trace`. The reader finds those through the callers, by name, and lists every one it finds. More than sixteen are written `*`, any frame.
- On 6.5 and 7.1 `errors.Trace` adds no stack to such an error, so its site is `none`. The reader knows this from the version of `pingcap/errors` in the release's `go.mod` ([pingcap/errors#69](https://github.com/pingcap/errors/pull/69)).
- An answer with `site: none` reaches every site of its error number that can come with no stack. Which of them it was cannot be told.

The server never logs the stack of three errors: a syntax error, a duplicate key, and `infoschema`'s 1146, "table doesn't exist" (`errStrForLog` in `server/conn.go`). A 1146 site that a case reaches is waived as `unlogged`, and the row names the case.

## The patches before a target

A target speaks for the last patch of its line. TiDB changes DDL in patches too, so an earlier patch may do otherwise. On 2026-12-25 and 29 a sweep ran every written case once on each patch of the five lines, from 6.5.0, 7.1.0, 7.5.0, 8.1.0 and 8.5.2 on (`OMNI_DDL_SWEEP=1`), and committed nothing but this table: from which patch a line does what its target does. It leaves out the wording, SQLSTATE and sites of errors.

| Line | From | What a patch before it does otherwise |
| --- | --- | --- |
| 6.5 | 6.5.4 | `CREATE TABLE` with subpartitions makes a table with no partitions, and takes `HASH` with subpartitions, now 1500. `SURVIVAL_PREFERENCES` of a placement policy is a syntax error |
| 6.5 | 6.5.6 | `EXCHANGE PARTITION` of a `LIST COLUMNS` partition is refused (1737) |
| 6.5 | 6.5.10 | `DEFAULT (NEXT VALUE FOR s)`, in parentheses, is a syntax error. `SHOW CREATE` writes a default that is a function without parentheses |
| 6.5 | 6.5.11 | `STATISTICS.SUB_PART` is null for a prefix index. `DECIMAL(0)` stays `decimal(0,0)`. A generated column may name another table or database (now 1103, 1102), and its text holds the table's name. `COLUMNS` lists no column of a view that has a subquery for one ([#54343](https://github.com/pingcap/tidb/issues/54343)) |
| 6.5 | 6.5.12 | A view may read a user or system variable (now 1351). `CONVERT TO` takes a character set that makes a key too long (now 1071) |
| 7.1 | 7.1.1 | A table moved to another database is listed twice in `TABLES` ([#44585](https://github.com/pingcap/tidb/pull/44585)) |
| 7.1 | 7.1.2 | `EXCHANGE PARTITION` of a `LIST COLUMNS` partition is refused (1737) |
| 7.1 | 7.1.3 | `LAST PARTITION` of a table partitioned by days is refused (8200) |
| 7.1 | 7.1.5 | `SHOW CREATE PLACEMENT POLICY` leaves out `SURVIVAL_PREFERENCES` |
| 7.1 | 7.1.6 | As before 6.5.10 for defaults, before 6.5.11 for `SUB_PART`, `DECIMAL(0)` and a view's subquery, and before 6.5.12 for `CONVERT TO` |
| 7.5 | 7.5.1 | Adding a `NOT ENFORCED` check reads the rows (3819). A refused `ENFORCED` drops the check. A `CHECK` or `PARTITION BY` that names its column with the table is refused (1054). `ADD INDEX` takes a distributed task without fast reorganization (now 8200). Partitions of a `DATETIME` by an interval of months are named without the time. `LAST PARTITION` as before 7.1.3 |
| 7.5 | 7.5.2 | A refused `PARTITION BY` leaves the table with one partition, `pFullTable`. Defaults as before 6.5.10, `SURVIVAL_PREFERENCES` as before 7.1.5 |
| 7.5 | 7.5.3 | `DECIMAL(0)` and a view's subquery as before 6.5.11 |
| 7.5 | 7.5.4 | `SUB_PART` as before 6.5.11 |
| 7.5 | 7.5.5 | `ALTER TABLE ... PARTITION BY` takes a column that a unique key lacks (now 1503). `CONVERT TO` as before 6.5.12 |
| 7.5 | 7.5.6 | A view may read a variable, as before 6.5.12. `SHOW CREATE` leaves out `PRE_SPLIT_REGIONS` of an `AUTO_RANDOM` table |
| 7.5 | 7.5.7 | `EXCHANGE PARTITION` takes a table whose primary key is not clustered as the partitioned table's is (now 1736). A `TEXT` column's default may not be an expression (1101), but on 7.5.5 it may |
| 8.1 | 8.1.1 | `DECIMAL(0)` and a view's subquery as before 6.5.11. An index on too long a prefix, in no strict mode, is refused with 8214, now 1071 |
| 8.1 | 8.1.2 | `SUB_PART` as before 6.5.11 |
| 8.5 | 8.5.4 | A global index must be unique (8200) |
| 8.5 | 8.5.5 | `AFFINITY` is a syntax error. `MODIFY COLUMN` of a foreign key takes one whose parent or parent's column is missing (now 1146, 1054). It refuses a value out of the new type's range with 1690, now 1265. `TABLES` has no `TIDB_AFFINITY` and `TIDB_TABLE_MODE` |
| 8.5 | 8.5.6 | `FOR UPDATE OF` in a view does not know a table's alias (1046) |
| 8.5 | 8.5.7 | An index with `WHERE` is a syntax error. `STATISTICS` has no `PREDICATE` |

7.5.8 and 8.5.8 answer as 7.5.7 and 8.5.7 do. 8.5.0 and 8.5.1 are not compared. Asked for tables of several databases, their `TABLES` lists one under another's name ([#60593](https://github.com/pingcap/tidb/issues/60593)), so the recorder cannot read the fixture.

## Differences

`differences.txt` compares each case's answers, and the baselines, between neighboring releases, in MySQL's kinds. A row belongs in `rewrites.tsv` or `changes.tsv` only where a release writes, counts or names every object of a kind otherwise, and in `aliases.tsv` where one check moved to another function. What a release does otherwise with a statement stays real. A site needs no row in `aliases.tsv` where 8.3 moved a method of `ddl.ddl` to `ddl.executor` under its name, nor where one of the two is `none`. A table with a foreign key shows as rendering between 6.5 and 7.1 where 6.5 makes no index for the key. Write the file again after an edit of a table, and read what moved:

```bash
go test ./tidb/catalog/ -run '^TestDDLCorpus$' -count=1 -update-differences
```

## Holding omni to the answers

`TestDDLCorpusExec` runs every case on omni's catalog, on the fixture each release builds, and holds omni to the release's result and to what the statement changed. The catalog models one release, 8.5.5, so an older release's text is written as 8.5's first (`rewrites.tsv`, and for a foreign key the database of a parent in the table's own, which releases before 8.1 write).

What a statement changed is compared where the catalog holds it: the `SHOW CREATE` texts, a view's column types, and the names of partitions. `enginetest/ddlcorpus`'s `Judge` says what the two files hold and what moves a row. After a fix, `-update-compat` commits the differences that closed or turned into another, and never a case that agreed and no longer does. After a recording, judge again:

```bash
OMNI_RECORD=1 go test ./tidb/catalog/ -run '^TestDDLCorpusExec$' -count=1
```
