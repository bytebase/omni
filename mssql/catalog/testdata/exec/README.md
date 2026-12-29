# The SQL Server DDL corpus

What SQL Server does with each DDL statement, on each release and collation it answers for, recorded and replayed without a server. `TestDDLCorpus` in `mssql/catalog` runs it; `mssql/internal/ddlcorpus` records it, and `enginetest/ddlcorpus` holds what every engine's corpus shares. It follows the MySQL corpus, whose [README](../../../../mysql/catalog/testdata/exec/README.md) says what the two have in common; this file says what is SQL Server's own. The design is `docs/specs/2026-12-24-mssql-ddl-behavior-across-releases-design.md`.

A target is a release and the collation of the database, case-insensitive or case-sensitive: `2022/ci`, `2019/cs`. So far the corpus holds what is done to tables. The other families follow (design, §11).

## Files

| File | Holds | Written by |
| --- | --- | --- |
| `cases/<family>.tsv` | The cases, one a row: `id`, `op`, `intent`, `releases`, `setup`, `statement` | Hand |
| `fixture/NN-<name>.sql` | The database every case runs on. `name@<range>.sql` runs on the releases of its range, after `name.sql` | Hand |
| `other.sql` | A second database, which three-part names and synonyms reach | Hand |
| `kinds.tsv` | The objects the kind mutation swaps a case's table for | Hand |
| `elements.tsv` | The pieces a transplant writes into a case ("Writing cases") | Hand |
| `operations.tsv`, `inventory.tsv`, `aims.tsv`, `waivers.tsv` | Which error codes are asked of which statement ("Coverage") | Hand |
| `grammar.tsv` | Which grammar forms are asked for ("Coverage") | Hand |
| `answers/<family>.txt`, `setups/<family>.txt`, `index.tsv`, `objects/`, `baseline/` | The recorded answers | A recording |
| `forms/` | The forms in scope, and those each release's cases take | `TestDDLCorpusForms`, with ScriptDOM and no server |
| `pairs/<release>.txt` | How each pair of a statement and an error code is settled | `TestDDLCorpusPairs` with `-update-compat` |
| `changes.tsv` | What a release stores or answers otherwise for every object or statement of a kind ("Differences") | Hand |
| `differences.txt` | The differences between neighboring releases | `-update-differences` |
| `omni.tsv`, `omni_changes.tsv` | What omni's `catalog.Exec` does with each case on each target, and what it changes, where that is not what SQL Server did ("Holding omni to the answers") | `TestDDLCorpusExec` |

Never edit a file that is not written by hand. The `go.mod` here holds no code: it keeps the corpus out of the module zip.

## Writing cases

As MySQL's, with these differences:

- `op` is a row of `operations.tsv`, such as `ALTER TABLE ADD COLUMN`.
- `intent` is `success` or `error <number>`, the first error's. It may name a warning, `success warning 1945`, and differ by target: `2022+ error 574 | error 155`, `@cs error 4902 | success`.
- `setup` holds one or more batches. The word `GO` between two statements starts the next batch, which `CREATE VIEW` and its like need. A setup that begins with `ALTER DATABASE CURRENT SET ...` runs that outside the case's transaction, which refuses it, and the recorder puts the option back after the case.
- `statement` is one batch. It holds several statements only where the case asks what a batch of them does.
- `{dbo.plain}` marks an object, `{dbo.plain.a}` a part of one, `{dbo}` a schema, and `{new.column:z}` a new name of a kind. `[IF EXISTS]` and `[OR ALTER]` mark clauses that excuse a missing or a taken name. The kinds are in `mssql/internal/ddlcorpus/corpus.go`.
- The database is called `ddl_self` in the cases and the answers. Each worker's has a name of its own.
- A name the server makes is written `<generated>`, with what it belongs to.

**Mutations.** A success case with a marker is varied by the shared mutations (`case`, `missing`, `kind`, `clauses-on`, `collision`, `long`), and by two of SQL Server's own:

- **Transplants.** `{column:INT}` marks a value of a kind, here what follows a column's name. Each row of `elements.tsv` of that kind is written in its place, one at a time: most break one rule, and the server says which of its statements check it. The id is `<case>/column:<element>`. One or two cases of an operation hold a marker of each kind it takes.
- **Twins.** A case runs in a transaction, which is rolled back. One that may answer otherwise outside a transaction runs there a second time, as `<case>/autocommit`: a batch of several statements, a `DROP` of several objects, and any statement with `ONLINE`, `RESUMABLE`, `MEMORY_OPTIMIZED`, `ALTER INDEX ... RESUME` or `ALTER DATABASE`, a `SELECT ... INTO`, and a `CREATE SCHEMA` with statements in it (`NeedsTwin`).

The fixture is every family's, and a change of it makes every target record every case again. What a case needs beyond it goes into its setup.

## Coverage

SQL Server's source is closed, so nothing lists the places that raise an error. The corpus starts from the server's list of messages instead, and asks for **pairs of an operation and an error code** (design, §8):

- `operations.tsv` names the kinds of element each operation takes: a type, a key's columns, an index option.
- `inventory.tsv` names, for each error code, the kinds of element whose check raises it. A code is expected of every operation that takes one of its kinds. The codes of queries and expressions are one group, expected once, of any operation.
- A pair is **reached** where an answer of the operation holds the code. It is **tried** where an element that raises the code elsewhere was transplanted into the operation and answered something else, or where a case of `aims.tsv` was written to reach it and answered something else. `waivers.tsv` says why a pair has no case. Any other pair is open, and fails `TestDDLCorpusPairs`.

After a change of the answers or of these lists, write `pairs/` again and read what moved:

```bash
go test ./mssql/catalog/ -run '^TestDDLCorpusPairs$' -count=1 -update-compat
```

**Grammar forms.** SQL Server's grammar is not published. ScriptDOM, Microsoft's T-SQL parser, has a class for each statement, option and clause (`mssql/scriptdom/Forms.cs` says what a form is). `grammar.tsv` names the statements in scope, and each form of theirs is taken by a case or exempt there, with a reason. After a change of a case, read the forms again, which takes no SQL Server:

```bash
OMNI_RECORD=1 go test ./mssql/catalog/ -run '^TestDDLCorpusForms$' -count=1
```

## Recording

One target or a part of one at a time, under a guard of the machine's memory:

```bash
OMNI_RECORD=1 OMNI_DDL_TARGETS=2022/ci go test ./mssql/catalog/ -run '^TestDDLCorpus$' -count=1 -timeout 55m
```

A target runs every case twice, in two containers of its release's pinned image: once in the cases' order and once in reverse. An answer is written only where both agree on all of it. A container may take 4 GB and no swap, and holds a database for each of `OMNI_DDL_WORKERS` workers (3). After each case the transaction is rolled back, or the database put back from a snapshot where a rollback does not do, and the whole fixture is read back and compared.

`OMNI_DDL_CASES=<regexp>` records a part: the cases whose ids match. The others keep their answers. A part recorded on another fixture, readout or image than the target's answers starts the target again, and the other parts have to follow.

`OMNI_DDL_TRY=<regexp>` runs the matching cases and writes nothing, and `OMNI_RECORD=verify` records and fails where the committed files differ. What makes a trial a sweep of one run, runs it outside a transaction, or reports the rows of the server's base tables a case changed is said at `TestDDLCorpus`. `OMNI_DDL_REPORT=<dir>` writes a trial's answers.

An answer is the server's: the result, each error with its level and state, the warnings, whether the transaction ended, and the rows of the catalog views the statement changed (`mssql/internal/ddlcorpus/readout.go`). Names stand for ids. Dates, sizes, row counts and ids are left out, and a table or index that got new storage says so.

Never answers: 1205 of a deadlock with the server's own work, and a server the kernel killed for its memory. A case is run again after the first, and either fails the target in the end. A server that stops by itself before it has answered anything is started again, three times at most.

No file here says how long a statement took: the images' license asks for Microsoft's approval before a benchmark is published.

## Differences

`differences.txt` compares each case's answers, and the baselines, between 2019, 2022 and 2025 under `ci`, in MySQL's kinds. An error's state is wording: a release numbers the states of one check anew. What `cs` answers otherwise than `ci` shows in `index.tsv`. A row belongs in `changes.tsv` only where a release stores every object of a kind otherwise; a `rewrites.tsv`, as MySQL's, would hold what a release only writes otherwise. Write the file again after an edit of a table, and read what moved:

```bash
go test ./mssql/catalog/ -run '^TestDDLCorpus$' -count=1 -update-differences
```

## Holding omni to the answers

`TestDDLCorpusExec` runs every case on omni's catalog, on the fixture each release builds, and holds omni to the server's result and to what the statement changed. The catalog models one release, 2022, and folds the case of names, so 2019, 2025 and `cs` show differences that follow from that.

Not judged: a case whose twin is judged in its place, since the catalog models no transaction; and a refusal that follows from a table's rows where omni takes the statement, since the catalog holds none.

What a statement changed is compared where omni's metadata has a place for it (design, §9.2). `enginetest/ddlcorpus`'s `Judge` says what the two files hold and what moves a row. After a fix, `-update-compat` commits the differences that closed or turned into another, and never a case that agreed and no longer does. After a recording, judge again:

```bash
OMNI_RECORD=1 go test ./mssql/catalog/ -run '^TestDDLCorpusExec$' -count=1
```
