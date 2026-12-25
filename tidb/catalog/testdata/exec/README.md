# The TiDB DDL corpus

What TiDB does with each DDL statement, on each release it answers for, recorded and replayed without a server. `TestDDLCorpus` in `tidb/catalog` runs it; `tidb/internal/ddlcorpus` records it, and `enginetest/ddlcorpus` holds what every engine's corpus shares. It follows the MySQL corpus, whose [README](../../../../mysql/catalog/testdata/exec/README.md) says what the two have in common; this file says what is TiDB's own. The design is `docs/specs/2026-12-24-tidb-ddl-behavior-across-releases-design.md`.

It answers for the last patch of each long-term line from 6.5: 6.5.12, 7.1.6, 7.5.8, 8.1.2 and 8.5.8. So far it holds `CREATE TABLE`, `CREATE INDEX`, `DROP INDEX`, and `ALTER TABLE` on columns, indexes, constraints and partitions. The other statements follow (design, §11).

## Files

| File | Holds | Written by |
| --- | --- | --- |
| `cases/<family>.tsv` | The cases, one a row: `id`, `op`, `intent`, `releases`, `setup`, `statement` | Hand |
| `fixture/NN-<name>.sql` | The databases every case runs on. `name@<range>.sql` runs on the releases of its range, after `name.sql` | Hand |
| `kinds.tsv` | The tables the kind mutation swaps a case's table for | Hand |
| `answers/<family>.txt`, `setups/<family>.txt`, `index.tsv`, `objects/`, `baseline/`, `forms/` | The recorded answers, a target being a release (`8.5.8`) | A recording |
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

**Grammar forms.** The release's own parser, a Go package in its source tarball (`tidb/testdata/sources.tsv`), parses each statement and lists the rules it reduces (`tidb/internal/ddlcorpus/forms.go`). `forms/<release>.txt` holds each form and the first case that reached it.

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
