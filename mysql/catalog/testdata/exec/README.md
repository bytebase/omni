# The MySQL DDL corpus

What MySQL does with each DDL statement, on each release and `lower_case_table_names` profile it answers for, recorded and replayed without a server. `TestDDLCorpus` in `mysql/catalog` runs it; `mysql/internal/ddlcorpus` records it, and `enginetest/ddlcorpus` holds what every engine's corpus shares. It follows the PostgreSQL corpus (`pg/catalog/testdata/exec`).

It answers for MySQL 5.7.16 (the oldest release Docker serves and Bytebase supports), 5.7.44, 8.0.46, 8.4.13 and 9.7.4, each under `lctn0`, `lctn1` and `lctn2`, and for the 8.0 minors where an answer changes, under `lctn0` ("Releases"), on every statement that creates, changes or drops a database or an object inside one: `ALTER TABLE` (columns, indexes, constraints, partitions, table options), `CREATE`, `DROP`, `RENAME` and `TRUNCATE TABLE`, `CREATE` and `DROP INDEX`, and the statements on databases, views, triggers, stored procedures and functions, and events, run as `root`.

## Files

| File | Holds | Written by |
| --- | --- | --- |
| `cases/<family>.tsv` | The cases, one a row: `id`, `op`, `intent`, `releases`, `setup`, `statement` | Hand |
| `fixture/NN-<name>.sql` | The databases every case runs on, built again before each case. `name@<range>.sql` runs on the releases of its range, after `name.sql` | Hand |
| `kinds.tsv` | The tables the kind mutation swaps a case's table for | Hand |
| `grammar.tsv` | The grammar forms the cases must reach: roots, stops and exempt forms | Hand |
| `inventory.tsv` | The server source whose error sites the cases must reach | Hand |
| `waivers.tsv` | The sites of that source no case need reach, each with its class | Hand |
| `mtr.tsv` | Each error mysql-test expects of a DDL statement, and the case that raises it or why none does | Hand |
| `sites/<release>.tsv` | The error sites in scope of each release's source | `TestDDLSites`, recording |
| `answers/<family>.txt`, `setups/<family>.txt`, `index.tsv`, `objects/`, `baseline/`, `forms/` | The recorded answers, a target being a release and a profile (`8.0.46/lctn1`) | A recording |
| `rewrites.tsv`, `changes.tsv`, `renamed.tsv` | What a release reads out or answers otherwise for every object or statement of a kind ("Differences") | Hand |
| `differences.txt` | The differences between neighboring releases ("Differences") | `-update-differences`, a recording |
| `omni.tsv` | What omni's `catalog.Exec` does with each case on each target, beside what MySQL did ("Holding omni to the answers") | `TestDDLCorpusExec` |
| `omni_changes.tsv` | Where the rows omni's statement changes differ from the ones MySQL's changed ("What each statement changes") | `TestDDLCorpusExec` |

Never edit a recorded file by hand. The `go.mod` here holds no code: it keeps the corpus out of the module zip.

## Releases

A sweep ran the written cases on every 8.0 minor from 8.0.11 (`OMNI_DDL_SWEEP=1`, below). Each minor whose answers differ from the minor before it is a boundary release: 8.0.11 to 8.0.14, 8.0.16 to 8.0.24, 8.0.26 to 8.0.33, and 8.0.41. A minor between two boundaries answers as the boundary before it, and 8.0.42 to 8.0.45 as 8.0.46. A boundary records under `lctn0` alone and on the release build alone, so its answers name no site and it has no forms. An intent holds on boundaries too, so it names the minor where an answer changed: `-8.0.12 error 1064 | success`. Some minors die on a case, as 8.0.28 to 8.0.32 do on a virtual column whose default names itself; the answer is then `result: crash`, and the intent `crash`. Sweep again after adding cases, and add a boundary where a new case's answer changes on a minor that is not one.

## Writing cases

- `id`: `<prefix>.<operation>[.<what it asks>]`, stable and unique across files.
- `op`: the SQL command and the `Alter_info` flag `sql/sql_alter.h` sets for it, as in `SQLCOM_ALTER_TABLE ALTER_DROP_COLUMN`.
- `intent`: `success`, `error <number>`, or `crash`. One that differs by release or profile is written `8.0.16+ success | 5.7 error 1146`, `@lctn0 error 1146 | success`: the first part whose scope holds a target is the intent there, so a part with no scope comes last, and a part an earlier one covers is refused.
- `releases`: every release when empty, else `8.0.16+`, `5.7-8.0.28`, `8.0`.
- `setup`: statements run before the case, in its session. What it changed is recorded in `setups/`.
- `statement`: a template. `{rel}` is a database, `{rel.t_plain}` an object in one (a table, view, trigger, procedure, function or event), `{rel.t_plain.b}` an object of a table (a column, index, constraint, partition or subpartition), `{new.column:x}` a name the statement creates, of that kind. `[IF EXISTS]`, `[IF NOT EXISTS]` and `[OR REPLACE]` are clauses the case is written without and a mutation adds.
- A success case's markers are what its mutations vary: the name in another case (`case:`, and `case-db:` for an object's database), a missing object or database (`missing:`, `missing-db:`, with `if-exists` when the template has `[IF EXISTS]`), each kind of table of `kinds.tsv` in place of a table (`kind:`), every clause at once (`clauses-on`), a new name that is taken (`collision:`, with `if-not-exists` or `or-replace` when the template has the clause), in another case (`case:`) or 64 and 65 characters long (`long64:`, `long65:`), and, for `ALTER TABLE`, `CREATE INDEX` and `DROP INDEX`, each `ALGORITHM` and `LOCK` clause. A mutation that writes a statement a case already holds is dropped.

## Grammar forms

The debug build logs each reduction its parser makes (`parser_debug`), and a recording writes each form a target's cases reached, with the first case to reach it, to `forms/<target>.txt`. `TestDDLCorpus` holds each release's forms to its `sql_yacc.yy` (`mysql/testdata/sources.tsv`, the release's source tag) and to `grammar.tsv`: from each root, every form and each rule a form names is in scope, short of a stop (expressions, queries, names and literals, which the parser corpus holds, and a stored program's body) and of an exempt form (statements on accounts, tablespaces, servers and the instance, and a loadable function), and some case reaches each form in scope. A form no case reaches gets a case, or a row in `grammar.tsv` saying why none can; a row no release's grammar uses fails.

## Error sites

`TestDDLSites` holds the answers to the places in each release's source that raise an error. A recording (`OMNI_RECORD=1 go test ./mysql/catalog/ -run '^TestDDLSites$' -count=1 -timeout 30m`) reads the source tarball `mysql/testdata/sources.tsv` names (`enginetest/mysqlsource`): each call of `my_error` and its kin, InnoDB's `ib_senderrf` at error level, and a field's warning, in the server, its storage engines and `mysys` (whose global errors, below 1000, `include/mysys_err.h` numbers), with the error its code names (error 0, any, for a code no constant names, as one the function takes as a parameter), and the trace frames a debug build would name it by, its function's own `DBUG_TRACE` or `DBUG_ENTER`, or those of the callers that open one, found by name, through callers that open none. A function that more than sixteen traced functions call so, or that none calls by name (a checker `std::any_of` calls), is one a text search cannot place, and its sites list `*`, any frame, as does a site inside a lambda, which runs where it is called. It writes to `sites/<release>.tsv` the sites in scope: those of the functions `inventory.tsv` names, of the actions of the grammar rules in `grammar.tsv`'s scope, and of each function whose site an answer names (an answer names a site by its refusal's errno and frame), with a warning only where an answer names it. Record the sites again after recording answers. `OMNI_RECORD=verify` reads the source the same way, writes nothing, fails where a committed sites file differs from it, and then replays.

Without a server, every site of the file is reached by some answer on that release, or a `waivers.tsv` row waives it with a class (`ddlcorpus.WaiverClasses`): `privilege`, `setting`, `engine`, `fault`, `concurrency`, `scope`, `internal`, `upgrade`, `crash`, a site a case reaches where the debug build dies before naming it, or `gap`, which owns that a case could reach it and none does yet. Each answer's site is one the file lists. A waiver of one function and errno that a case reaches fails, and so does a waiver that waives nothing.

## mysql-test

`mtr.tsv` lists each error 8.0.46's mysql-test expects of a DDL statement (`--error`, paired with the statement after it) and how the corpus answers for it: `case <id>`, a case that raises it on some target, which `TestDDLCorpus` checks, or a verdict (`ddlcorpus.MTRVerdicts`) saying why none does.

## Recording

```bash
OMNI_RECORD=1 go test ./mysql/catalog/ -run '^TestDDLCorpus$' -count=1 -timeout 12h
```

On a 20-core machine, a representative release's three profiles take 20 to 90 minutes with `OMNI_DDL_WORKERS=2` (18 servers with the debug build's), three boundaries about an hour with the default 3, and every target, one release after another, about 11 hours.

Each target records on servers of its own, which `mysql/internal/testcontainer.StartFresh` starts from the release's pin (`mysql/testdata/pins.tsv`) with the image's settings and the profile's `lower_case_table_names`; `lctn2` runs in a privileged container on a case-insensitive tmpfs, which needs Linux 6.13 or later. Before each case a worker drops every database but the system's and builds the fixture again, and every twentieth time it reads the result back and fails unless it is the baseline. Three runs: the answers on the release build, the same cases in reverse order on other release servers, which must answer alike, and the debug build, which names each refusal's site from its call trace and reads each statement's grammar reductions with `parser_debug` (a boundary release has the first two alone). A target whose two runs disagree, or one of whose setups fails, writes nothing; one whose answers miss an intent writes them and fails. The debug build is `mysqld-debug`: 5.7.16's image ships it, and for the others a package in `mysql/testdata/sources.tsv` holds it (`mysql-community-server-debug` from 8.0 on, and 5.7.44's server package, which its image deletes it from).

A target's answers are stale once the fixture its release builds or the readout changes (`index.tsv` names what each was recorded on), and `TestDDLCorpus` fails until that target records again; targets record one at a time or together.

An answer is the server's: the result and the rows it affected or the error, its message and SQLSTATE, what `SHOW WARNINGS` then lists, and what changed in `INFORMATION_SCHEMA` and in each object's `SHOW CREATE` text. Two parts of a message differ between servers and are written with `*`: the name of the temporary table a copying `ALTER TABLE` builds, as `#sql-*`, and, before 8.0, the errno a rename error (1025) ends with, as `errno: *`, since 5.7 writes there whatever handler error the session had last. The comment of a view whose tables or columns are gone is read with a query of its own: 8.0.11 to 8.0.15 repeat the first such view's error on every later one a query reads. A refusal's site is where the debug build raised it: the innermost traced function when the diagnostics area last took an error, or, where that was a copy (a stored function's or trigger's error reaching its caller, an error of the parse reaching the statement), when it took the same error number last; a case on which the debug build fails an assertion or dies, where the release build refuses, names the assertion or the signal as its site, and its server is started again. A release build that dies on a case answers `result: crash`, and its server is started again.

`OMNI_DDL_TARGETS=8.0.46/lctn0` records one target, `OMNI_DDL_WORKERS` sets the servers per run (3), `OMNI_DDL_PARALLEL` the targets recording at once (3), `OMNI_DDL_TRY=<regexp>` runs the matching cases and writes nothing, `OMNI_RECORD=verify` records and writes nothing but fails where a file it would write (answers, setups, index, baseline, objects, forms; with `OMNI_DDL_TRY`, the matching cases' answers) differs from the committed one, `OMNI_DDL_SWEEP=1` makes such a trial run the answers alone, on a release the corpus need not record (by its image's tag), and `OMNI_DDL_REPORT=<dir>` writes each answer, each refusal's stack, each case's reductions and how long it took.

## Differences

`differences.txt` compares each case's answers, and each baseline, between neighboring releases under `lctn0`: 5.7.16, 5.7.44, each 8.0 boundary, 8.4.13 and 9.7.4, a case that some release does not answer being compared between the releases that do. The classifier is `enginetest/ddlcorpus`'s, which the PostgreSQL corpus's difference file comes from too, and it puts each line that differs in one kind:

- `real`: the release does something else with the statement: another result, notice, number of rows affected, row it changes or value it writes.
- `rendering`: the same definition written otherwise: a `SHOW CREATE` text, a table's `CREATE_OPTIONS` listed in another order, a view's definition that qualifies its columns otherwise.
- `baseline`: a row only one release's fixture holds, or a case's line about one.
- `wording`: an error's message or site that changed where its code and check did not, or a notice's text where its level and code did not.
- `new column`, `renamed column`: a column the newer release's readout adds, or one `renamed.tsv` renames or removes.
- `release change`: a line a row of `rewrites.tsv` or `changes.tsv` accounts for, counted under that row.
- `setup`: a case's line about a row its setup changed on one release alone, which the setup's own entry lists.

The file lists the real, rendering and baseline lines case by case and counts the rest; its head counts each kind for each pair of releases, and each row's release changes. Read the real lines for what a release changed.

The tables are reviewed by hand, and each row cites why: a release's notes, or the answers or baselines that show it.

- `rewrites.tsv`: first release, `relation.column` or a relation, a regular expression and its replacement, note. It rewrites a value the older release writes into the one the newer writes (8.0.19 drops an integer's display width), or, for a relation alone, the names of its rows (8.0.19 names a partition's InnoDB table `#p#`, not `#P#`). A column's rows apply in turn.
- `changes.tsv`: first release, relation, a regular expression over a row's name, a condition on one of its columns (`ENGINE ~ MEMORY$`), a column, note. It accounts for a row one release's answer shows and the other's does not, or, with a column, for that column of a row: from that release on, MySQL reads out every such row otherwise. A relation of `result` or `rows affected` names that line of an answer instead, and its expression matches `older → newer` as the file writes them (8.0.12 answers 1822 where 8.0.11 answered 1215). A relation of `notices` names one notice that one release raises and the other does not, its expression matching `∅ → notice` or `notice → ∅`, and rows must account for each such notice of an answer (8.0.17 warns 1681 on an integer's display width). The notices beside a result a row accounts for go with it.
- `renamed.tsv`: older `relation.column`, newer `relation.column` (empty when removed), first release, note.

A row belongs in a table only where a release writes, counts or names every object of a kind otherwise, takes another default, warns on every statement of a kind, or refuses what it refused before with another code. What a release does otherwise with a statement (refuses it, accepts it, changes other rows) stays real, case by case. A row that accounts for no line fails, as does a file that differs from what the answers and tables give. After a recording or an edit of a table, write the file again and read what moved:

```bash
go test ./mysql/catalog/ -run '^TestDDLCorpus$' -count=1 -update-differences
```

The file compares the releases under `lctn0` alone; how `lctn1` and `lctn2` differ from it on one release is not classified yet.

## Holding omni to the answers

`TestDDLCorpusExec` runs every case on omni's catalog for each target. For each case it:

1. loads the fixture the target's release builds into a new catalog, of version `MySQL84` for 8.4 and later and `MySQL80` otherwise (the catalog has no 5.7 and no 9.x), set to the profile's `lower_case_table_names` (`SetLowerCaseTableNames`);
2. runs the case's setup and statement on it.

Then it compares omni's result with the target's answer: whether the statement was taken, and the error number it was refused with, and, where both took it, what it changed ("What each statement changes"). Targets that run a case alike, on the same fixture, catalog version and profile, share omni's result. It needs no server.

`omni.tsv` holds both results for every case. Each row is `id`, `targets`, `mysql`, `omni`. `targets` is a run of one profile's neighboring releases with the same results, written `8.0.46/lctn1` or `5.7.16-9.7.4/lctn0`, a range counting only the releases that profile records; profiles whose runs span the same releases with the same results share the row, as in `5.7.16-9.7.4/lctn0,lctn1,lctn2`. A statement of the fixture that omni refuses gets its own row, named `fixture/<file>:<line>`.

`mysql` is `ok`, an error number or `crash`. `omni` is one of:

- `ok`;
- an error number, 1064 for a statement omni's parser refuses (as `TestSimulation` reads it);
- `error`, for a refusal that carries no number;
- `skip`, for a statement Exec does not run;
- `panic`;
- `setup:` followed by one of the above, when omni refuses the case's setup.

A row whose two results differ is a known difference. The test logs how many cases agree on each target.

A run fails when omni's result for a case moves:

- **A row that agreed and no longer does** is a regression. It is never written.
- **A known difference that closed, or turned into another one**, is committed with `-update-compat`:

  ```bash
  go test ./mysql/catalog/ -run '^TestDDLCorpusExec$' -count=1 -update-compat
  ```

- **A case with no row, a row for a case the corpus no longer runs, or a row whose `mysql` result is not the answer's** means a recording changed the answers. Judge again after the recording:

  ```bash
  OMNI_RECORD=1 go test ./mysql/catalog/ -run '^TestDDLCorpusExec$' -count=1
  ```

To read what omni gets wrong, filter the rows whose two results differ. For example, the statements MySQL refuses and omni takes, on the targets each row names:

```bash
awk -F'\t' '$4 == "ok" && $3 != "ok"' omni.tsv
```

### What each statement changes

For a case that MySQL and omni both take on a target, the test also compares what the statement changed. The recorded answer lists the rows the readout read that the statement added (`+`), removed (`-`) and changed in place (`~`, with each column's old and new value). omni reads the same rows from its catalog before and after the statement (`ddl_corpus_changes_test.go`), named and keyed as the readout names them (`columns  rel.t_plain.b`), and the test compares the two sides' changes:

- what SHOW CREATE writes for each database, table, view, trigger, function, procedure and event, line by line: the lines a statement adds and removes, so a line the two sides already write otherwise shows only where a statement changes it;
- the INFORMATION_SCHEMA rows of `SCHEMATA`, `TABLES`, `COLUMNS` (a view's too), `STATISTICS`, `TABLE_CONSTRAINTS`, `KEY_COLUMN_USAGE`, `REFERENTIAL_CONSTRAINTS`, `CHECK_CONSTRAINTS`, `VIEWS`, `TRIGGERS`, `ROUTINES`, `PARAMETERS`, `EVENTS` and `PARTITIONS`, in the columns the catalog keeps (`changeColumns`).

It leaves out, of both sides:

- InnoDB's own tables (`innodb_*`), which hold the storage engine's state (table ids, rebuilds, instant columns), and the `*_extensions` tables;
- a table's `AUTO_INCREMENT`, in `TABLES` and in SHOW CREATE TABLE, which the rows the fixture inserts move and the catalog, holding no rows, cannot know;
- the columns the catalog does not keep: a session's character set and SQL mode beside a view, trigger, routine or event, a routine's and an event's database collation, an event's schedule times, a database's encryption;
- a relation or column a release does not read yet (`changeSince`: `CHECK_CONSTRAINTS` before 8.0.16, `COLUMNS.SRS_ID` before 8.0).

The catalog writes what 8.0 or 8.4 writes. A target's values are first written as the newest release writes them (`rewrites.tsv`), on both sides, and a table's options in `CREATE_OPTIONS` in order, which releases list in orders of their own.

`omni_changes.tsv` lists every difference of a judged case. Each row is `id`, `targets`, `side` and `change`. The side is `mysql` for a change only MySQL made, or `omni` for one only omni made. The change is the answer's header line, with its mark, and for a column the value that side wrote (`~ columns  rel.v_plain.b  COLUMN_TYPE = bigint`), or for a SHOW CREATE text the line that side added (`+`) or removed (`-`), or wrote at another place (`~`). A judged case with no row changes the same rows on both. The test logs, for each target, how many cases it judged and how many of them changed the same rows.

A run fails when a judged case's changes move:

- **A judged case that changed the same rows and no longer does** is a regression. It is never written.
- **A case whose differences closed or became others, a case newly judged (omni took it after refusing it), or a case no longer judged** is committed with `-update-compat`, as above.

To read what omni writes otherwise in SHOW CREATE TABLE, on the targets each row names:

```bash
awk -F'\t' '$4 ~ /^~ show create table/' omni_changes.tsv
```
