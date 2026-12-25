# The MariaDB DDL corpus

What MariaDB does with each DDL statement, on each release it answers for, recorded and replayed without a server. `TestDDLCorpus` in `mariadb/catalog` runs it; `mariadb/internal/ddlcorpus` records it, and `enginetest/ddlcorpus` holds what every engine's corpus shares. It follows the MySQL corpus, whose [README](../../../../mysql/catalog/testdata/exec/README.md) says what the two have in common; this file says what is MariaDB's own. The design is `docs/specs/2026-12-24-mariadb-ddl-behavior-across-releases-design.md`.

So far it holds the constraints of `ALTER TABLE`, sequences, and one case of `CREATE TABLE`, on MariaDB 10.7.8 and 11.8.10 under `lower_case_table_names` 0 (`lctn0`). The other families, 10.11, 11.4 and 12.3, and the other two profiles follow (design, §10).

## Files

| File | Holds | Written by |
| --- | --- | --- |
| `cases/<family>.tsv` | The cases, one a row: `id`, `op`, `intent`, `releases`, `setup`, `statement` | Hand |
| `fixture/NN-<name>.sql` | The databases every case runs on, built again before each case. `NN-<name>@<range>.sql` runs on the releases of its range alone | Hand |
| `kinds.tsv` | The tables the kind mutation swaps a case's table for | Hand |
| `grammar.tsv` | The grammar forms the cases must reach: roots, stops and exempt forms | Hand |
| `inventory.tsv` | The server source whose error sites the cases must reach | Hand |
| `waivers.tsv` | The sites of that source no case need reach, each with its class | Hand |
| `answers/<family>.txt`, `setups/<family>.txt`, `index.tsv`, `objects/`, `baseline/`, `forms/` | The recorded answers, a target being a release and a profile (`11.8.10/lctn0`) | `TestDDLCorpus`, recording |
| `sites/<release>.tsv` | The error sites in scope of each release's source | `TestDDLSites`, recording |
| `rewrites.tsv`, `changes.tsv`, `renamed.tsv`, `aliases.tsv` | What a release writes, answers or names otherwise for every object or statement of a kind ("Differences") | Hand |
| `differences.txt` | The differences between neighboring releases | `-update-differences` |
| `omni.tsv`, `omni_changes.tsv` | What omni's `catalog.Exec` does with each case on each target, and what it changes, where that is not what MariaDB did ("Holding omni to the answers") | `TestDDLCorpusExec` |

Never edit a recorded file by hand. The `go.mod` here holds no code: it keeps the corpus out of the module zip.

## Writing cases

As MySQL's, with these differences:

- `op` is the SQL command and, after it, what of the command the case is about.
- `intent` is `success`, `error <number>` or `crash`, and may name a warning, which says why where the number does not: a foreign key is refused with 1005, whatever is wrong with it, so its intent is `error 1005 warning 150 There is no index in the referenced table`.
- **An intent speaks for the recorded releases alone.** A fix lands in every line MariaDB maintains on one date, under different numbers, so `11.5+ success | error 1064` says nothing of a patch of 10.11 nobody recorded.
- `[IF EXISTS]`, `[IF NOT EXISTS]` and `[OR REPLACE]` may stand at an item of an `ALTER` too. A missing or a taken name turns on the nearest one before it.
- `{rel.s_plain}` is a sequence and `{rel.pkg_plain}` a package. A sequence is a table to `INFORMATION_SCHEMA`, but has none of the columns a case names, so no kind mutation swaps one in.
- `ALGORITHM` has a fifth value, `NOCOPY`.
- A case whose answer is a known bug of MariaDB's names its ticket in a comment above it.
- A case that names one of the server's own databases ruins the server, since MariaDB lets `root` drop them. The recorder starts another.

## Recording

One target a command, or a part of one, under a guard of the machine's memory:

```bash
OMNI_RECORD=1 OMNI_DDL_TARGETS=11.8.10/lctn0 go test ./mariadb/catalog/ -run '^TestDDLCorpus$' -count=1 -timeout 55m
```

Each target runs every case three times, on servers of its own: in the cases' order, in reverse, and with gdb attached, which names each refusal's site and each statement's grammar forms. An answer is written only where the first two runs agree on all of it. A case takes 0.2 to 0.4 seconds on one server.

| Variable | Does |
| --- | --- |
| `OMNI_DDL_FAMILIES=sequence,view` | Records those families, and leaves the answers of the others as they are. A target whose fixture or readout changed loses the others' too, and is asked for again |
| `OMNI_DDL_WORKERS` | How many servers each of the three runs has (2) |
| `OMNI_DDL_TRY=<regexp>` | A trial: runs the matching cases and writes nothing |
| `OMNI_RECORD=verify` | Records, writes nothing, and fails where the committed files differ |
| `OMNI_DDL_REPORT=<dir>` | Writes each answer with its refusal's stack and line, its grammar forms and how long it took |

**Memory.** Each container has a limit, and no swap beside it: 512 MB for a server, 640 MB for one with gdb, 3 GB for the process that reads the symbols, of which a target has one. With two servers a run that is 7 GB, with four 10 GB. A server the kernel killed fails the recording: its log says nothing, where a server that crashed names the signal. A server gives its place to a new one after 1,500 cases, since what it holds grows with them.

**The server** (`mariadb/internal/testcontainer.StartFresh`) is the pinned image with its data on a tmpfs. It reads no option file, since the images' set a character set on some releases alone, and so runs on the compiled defaults, `latin1` before 11.6. The fixture's databases name theirs. It keeps no thread for the next connection (`--thread-cache-size=0`): a kept one hands on what the last statement left in memory, which `ALTER SEQUENCE ... AS` reads.

**An answer** is the server's: the result and the rows it affected, or the error, its message, its SQLSTATE and its site; what `SHOW WARNINGS` lists; and what changed in `INFORMATION_SCHEMA`, in each object's `SHOW CREATE` text and in each sequence's row. Temporary tables' names are written `#sql-*`. A refusal is read as a success is, since a refused statement may leave a change behind.

**Sites and forms.** The images hold a release build with no symbols. MariaDB's archive has them in a package of their own (`mariadb/testdata/sources.tsv`), and the recorder builds an image of the pin with that package and gdb. gdb stops where the server stores an error, and the site is the innermost function there that is not the error handling itself. It stops where the parser reduces by a rule too, and the rule's number names a form of the release's `sql_yacc.yy`. Every statement's rule lengths are held to the grammar's.

## Grammar forms

As MySQL's: from each root of `grammar.tsv`, every form and each rule a form names is in scope, short of a stop and of an exempt form, and some case reaches each form in scope on each release. MariaDB's grammar file holds two grammars, the default one and that of `sql_mode=ORACLE`. The scope is of the first, and a case may reach forms of either. `forms/<target>.txt` names, for each form, the first case of each family that reached it, so that a recording of one family leaves the others' as they are.

The roots are those of the families the corpus holds. When it holds them all they are `create`, `alter`, `drop`, `rename` and `truncate`.

## Error sites

As MySQL's: `sites/<release>.tsv` lists the sites of the functions `inventory.tsv` names, and of each function an answer names, and each is reached by some answer or waived. gdb names the function that raises an error, so a site has one frame, itself, and none lists `*`. The exception is a method that raises its error by a jump, as its last act: an answer names the function that called it, and the site lists those (`handedOn` in `mariadb/internal/ddlcorpus/sites.go`).

`later` is a class of its own: a site a statement of a family the corpus does not hold yet raises. No such row stays when the last family is in. Record the sites after the answers:

```bash
OMNI_RECORD=1 go test ./mariadb/catalog/ -run '^TestDDLSites$' -count=1 -timeout 30m
```

## Differences

`differences.txt` compares each case's answers, and the baselines, between neighboring releases, in MySQL's kinds. A row belongs in `rewrites.tsv`, `changes.tsv` or `renamed.tsv` only where a release writes, counts or names every object of a kind otherwise, and in `aliases.tsv` where one check moved to another function. A row's first release is the oldest of the recorded line that does so, which a fix also brings to older lines (`10.11.11` and `11.4.5`). What a release does otherwise with a statement stays real. No recording writes the file, so that a target can be recorded in parts. Write it when all of them are, or after an edit of a table, and read what moved:

```bash
go test ./mariadb/catalog/ -run '^TestDDLCorpus$' -count=1 -update-differences
```

## Holding omni to the answers

`TestDDLCorpusExec` runs every case on omni's catalog, set to the target's release, on the fixture that release builds, and holds omni to the server's result and to the rows the statement changed. `enginetest/ddlcorpus`'s `Judge` says what the two files hold and what moves a row, and `corpusComparison` which columns are compared. Left out, on both sides, is what the catalog has no place for: what InnoDB stores, `AUTO_INCREMENT`'s next value, a sequence's row, and the `sql_mode`, character set and collations a view, routine or event was made under. The fixture and each setup are compared once, under `(baseline)` and under the setup.

After a fix, `-update-compat` commits the differences that closed or turned into another, and never a case that agreed and no longer does. After a recording, judge again:

```bash
OMNI_RECORD=1 go test ./mariadb/catalog/ -run '^TestDDLCorpusExec$' -count=1
```
