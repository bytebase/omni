# SQL Server DDL behavior across releases

Status: 2026-12-25. Designed, tried on one family (`ALTER TABLE` on columns and constraints), and changed where that showed a need. The user has then agreed to the whole corpus. The recorder and what is done to tables are in; the other families follow, a pull request for each group of them (§11).

This is the SQL Server counterpart of the [PostgreSQL](2026-12-17-pg-ddl-behavior-across-releases-design.md) and [MySQL](2026-12-21-mysql-ddl-behavior-across-releases-design.md) corpora. What it does not mention works as in MySQL's.

A fact here is *measured* on a server (§12 says how), *read* in a source or a document, or *assumed*. A number with no such word is measured, on SQL Server 2022 unless another release is named. Server timings are left out (§6.6).

## Decisions

All settled by the user, 2026-12-25:

| | Question | Decision, and what it rests on |
| --- | --- | --- |
| D1 | What the answers judge (§9) | `mssql/catalog`'s `Exec`, and only that: the error code where the server refuses, the state change where it accepts. The catalog is the base layer. Moving WALK_THROUGH onto it is later work (§10) |
| D2 | How a case gets a clean fixture (§6.1) | It runs in a transaction that is rolled back. A case that may answer otherwise outside one runs a second time outside one. Of 448 statements 11 answered otherwise, each for a known reason |
| D3 | Releases (§3) | The latest cumulative updates of 2019, 2022 and 2025 in full. Their first releases are swept once with the written cases, and the differences listed |
| D4 | Profiles (§4) | Two, both in full: a case-insensitive and a case-sensitive database collation. Compatibility level, edition, `QUOTED_IDENTIFIER` and `ANSI_NULLS` are cases of their own |
| D5 | Object kinds (§2.1) | What a database holds and a migration changes, statistics and partition functions included |
| D6 | Coverage (§8) | (Operation, error code), and the grammar's forms. Errors in queries and expressions are covered once, as one group. Names of server functions stay out of this public repository |
| D7 | Size (§11) | All statement families, on all six targets. About 10,000 generated cases a target |
| D8 | What closes a pair (§8.4) | A case written to reach it, whatever that case answers |
| D9 | Refusals that follow from a table's rows (§9.1) | Not judged: the catalog holds no rows. The answers stay on file |
| D10 | How often the fixture is read back (§6.1) | After every case, on every target |

Settled for every engine: the work ends with the recording and the two tables of omni against the answers, and fixing omni is separate. Case files are per engine. The engine-neutral code is shared (§7.2).

## 1. Summary

**For every statement that creates, changes or drops a schema or an object in one, record on each supported SQL Server release what the statement does to the system catalog, or every error the release refuses it with. Then hold `mssql/catalog` to both.**

```text
sys.messages, triaged by hand ─▶ error codes and what each checks ──────┐
operations and what each takes ▶ (operation, code) pairs to answer for ─┤
ScriptDOM's syntax tree ───────▶ grammar forms each needing a case ─────┤
                                                                        ▼
fixture + cases ──▶ generator ──▶ cases ──▶ target × 2 ───▶ answers ──▶ checks
broken elements ───────▲              └──▶ ScriptDOM, no server ──▶ forms
written cases ──▶ first releases × 1 ──▶ sweep.tsv
                                          omni Exec ──▶ omni.tsv, omni_changes.tsv
```

One build answers everything. The server's source is closed, so there is no list of the places that raise an error. The other engines' corpora start from such a list. This one starts from the server's list of messages (§8).

| Term | Meaning |
| --- | --- |
| Target | A release and a profile: `2022/ci` |
| State | The number SQL Server sends beside an error's number. Checks that share an error number often differ in it |
| Twin | A case run a second time, outside a transaction. Its id is the case's and `/autocommit` |
| Element | A piece of a statement that breaks one rule: `z VARCHAR(9000)` where a column is defined |
| Transplant | An element written into a statement that takes one |

## 2. Scope

### 2.1 Statements

In scope: `CREATE`, `ALTER` and `DROP` of schemas, tables, views, procedures, functions, triggers, sequences, synonyms, types (alias and table), indexes (rowstore, columnstore, XML, spatial, JSON, vector), statistics, partition functions and schemes, XML schema collections, defaults and rules. Also `TRUNCATE TABLE`, `SELECT … INTO`, `sp_rename`, `ALTER SCHEMA … TRANSFER`, temporal tables, and comments (`MS_Description`).

`ALTER TABLE` is its own set of operations: columns, constraints, triggers, `SWITCH`, `REBUILD`, `SET`, and the `SYSTEM_TIME` period.

Out of scope, with about ten cases to hold that omni does not mistake them:

- memory-optimized tables, full-text, external tables, CLR, Service Broker, graph tables;
- logins, users, roles, permissions, security policies;
- database options, and what belongs to the instance.

Ledger tables get syntax cases only. A dropped ledger table stays, under another name, so few cases can say what a migration would meet.

### 2.2 What this does not claim

- **Permissions.** Every case runs as `sa`.
- **Azure SQL Database and Managed Instance.** No image runs them. ScriptDOM's parser takes some of their syntax, and the box product's refusal of it is what gets recorded.
- **Windows.** The images are Linux.
- **Updates between a release's first and its latest** (§3). Only the two ends are run.
- **That coverage is complete.** The list of messages is Microsoft's, but which operation can raise which message is worked out, not read (§8.4).

## 3. Releases

| Release | Recorded | Swept once |
| --- | --- | --- |
| 2019 | `2019-CU32-GDR14-ubuntu-20.04` | `2019-GA-ubuntu-16.04` |
| 2022 | `2022-CU28-GDR1-ubuntu-22.04` | `2022-RTM-ubuntu-20.04` |
| 2025 | `2025-CU11-GDR1-ubuntu-22.04` | `2025-RTM-ubuntu-22.04` |

These are the newest tags on 2026-12-25, when the recording began. The probes ran 2022 on CU27.

Each image gets a role of its own in `mssql/testdata/pins.tsv`, by digest. The pins that `compat.tsv`, `simulate.tsv` and the tapes use stay.

**A release is written by its year.** `2022+` is a range and `2019/cs` a target. The update it ran is in `pins.tsv` and in `index.tsv`'s head. A sweep's target is written `2022.0`, which the range `2022` holds.

**What changes between releases,** by the result (ok, or the first error) of 448 statements:

| From → to | Results that change | Among them |
| --- | --- | --- |
| 2019 → 2022 | 8 | `LEDGER`, ordered columnstore, `XML_COMPRESSION`; four views that use a function or clause new in 2022 |
| 2022 → 2025 | 7 | `JSON` and `VECTOR` columns, `CREATE JSON INDEX`, `REGEXP_REPLACE` in a view |

**First release against latest update: no result differs, on any of the three.** The sample is small, so the sweep repeats this with every written case under `ci`. A case that differs is run once more and listed in `sweep.tsv` only if it answers the same way again. The list says whether a release needs a second full target, and that is the user's to decide.

A state is not stable across releases. For one check on memory-optimized tables, 12331 came with three different states on the three releases. So a difference in the state alone counts as wording, not as another behavior.

## 4. Profiles and settings

| Profile | Database collation |
| --- | --- |
| `ci` | `SQL_Latin1_General_CP1_CI_AS`, the images' default |
| `cs` | `SQL_Latin1_General_CP1_CS_AS`, which differs in case sensitivity alone |

A database's collation decides how the names in it compare. Under a case-sensitive one, 6 of 448 results changed. Five of them turn on whether `T` and `t` are one name. The probe used another case-sensitive collation, `Latin1_General_100_CS_AS_SC`.

What else changes DDL, of 448 statements:

| Setting | Results that change | How the corpus handles it |
| --- | --- | --- |
| `QUOTED_IDENTIFIER` and `ANSI_NULLS` off | 15, all of them now 1934 or 1935 | Cases that set them in their setup |
| Compatibility level 100, on 2022 | 4; at 150, 2 | Cases that set it in their setup |
| Standard edition, on 2025 | 5, all 1712 on `ONLINE` | A partial target, `2025/std` |

**Compatibility level.** `ALTER DATABASE` is refused in a transaction (226). So a setup's leading `ALTER DATABASE CURRENT SET …` batches run before the case's transaction opens, and the recorder sets the option back after the case.

**Edition** is fixed when a server starts, so a case cannot choose it. `2025/std` is a target held to `2025/ci` (`Corpus.Against`): it runs the written cases alone and keeps the answers that differ. A case about an edition states both: `@std error 1712 | success`.

**Departures from the defaults.** Each worker's database has `AUTO_CREATE_STATISTICS` and Query Store off. With the first on, a statement that compares a column could leave statistics behind that a rollback does not remove. Turning both off changed no result.

The session's options are those Bytebase's driver sends (`go-mssqldb`'s).

## 5. Fixture and cases

### 5.1 Fixture

About 35 tables and what goes with them, in one database. All of it is in `dbo` but for what a case about schemas needs. It is the same for every family, since a change of the fixture makes every target record every case again: what a family needs beyond it, a case's setup makes.

- a plain table with rows, a heap, a clustered table without a key, a table of every built-in type;
- a foreign key's parent and child, a table a schema-bound view reads, and one whose computed column calls a function;
- a temporal table with its history, a partitioned table with its function and scheme, a columnstore table, a table with sparse columns and a column set, one with masked columns;
- a table with every kind of constraint, disabled and untrusted ones included, and one with triggers;
- a plain, a schema-bound and an indexed view; a procedure; scalar, inline and multi-statement functions; a synonym, a sequence, an alias and a table type, an XML schema collection.

A second database, `other`, is what three-part names and synonyms reach. Every worker of a server shares it, so a case may change it only in a transaction.

Files named `name@2025+.sql` add what only a newer release can hold, such as a table with a `JSON` column.

### 5.2 Case files

MySQL's format. What SQL Server needs of it:

- **Containers are schemas.** `{dbo.plain}` is an object, `{dbo.plain.a}` a part of one, `{dbo}` a schema. A view has parts too: its indexes. A trigger and a constraint are listed twice, as an object of the schema (`DROP TRIGGER`, `sp_rename`) and as a part of the table (`DISABLE TRIGGER`, `DROP CONSTRAINT`).
- **What stands alone:** schemas, partition functions and schemes.
- **Clauses:** `[IF EXISTS]` excuses a missing name, `[OR ALTER]` a taken one.
- **Names** hold 128 characters. A temporary table's holds 116, `#` included.
- **A setup of several batches.** `CREATE VIEW` must start its batch (111), and a cell is one line. The word `GO` between two statements of a setup cell splits it (`Dialect.SplitSetup`). The splitter reads tokens, so a `GO` in a string or in brackets does not.
- **A case's statement is one batch.** It may hold several statements where the server's own behavior needs them: whether a refusal lets the next one run, whether an error found at compilation keeps the earlier ones from running, or that a module must be alone in its batch.

**A name the server makes** (`DF__plain__z__4AB81AF0`) holds a hash of its object id. An answer writes `<generated>` in its place, with the table and column it belongs to, and a number where two of a kind belong to the same column.

**The database's own name.** Several workers share a server, so their databases have different names. Cases say `ddl_self`, and the recorder puts the worker's own name in on the way out and `ddl_self` back in what comes in.

### 5.3 Where the cases come from

1. **One success case for each form** of a statement in §2.1, and a case for each precondition the documentation names.
2. **The probe's 448 statements,** with intents read from their answers and checked against the documentation.
3. **The error codes in scope that no case raises** (§8.4).
4. **The grammar forms no case reaches** (§8.5).

None is MySQL's. The dialects share too little for a statement to carry over.

### 5.4 Mutations

The shared ones (`case`, `missing`, `kind`, `clauses-on`, `collision`, `long`), and three more:

- **Twins** (§6.2), through the dialect's `Mutate`.
- **Transplants** (§8.3), through `Mutate` too.
- **A wrong kind for any object.** `kind:` swaps only an object that has parts. `DROP PROCEDURE {dbo.p}` needs the swap too: a view, a function or a synonym in the procedure's place gets 3705 or 3701 according to the statement (§8.3).

## 6. Recording

### 6.1 A case

```text
reset:   ROLLBACK; read back and compare with the baseline
begin:   a new session, SET options, BEGIN TRANSACTION
setup:   each batch                       (then read)
execute: the statement, every message and error in order, then @@TRANCOUNT
read:    on the same connection, with the transaction still open
```

The fixture is read back after every case, on every target. In the pilot's recordings, of 1,618 cases on 2022/ci and as many on two other targets, two runs each, no rollback left a difference. Read back less often, a leftover would show in the cases after it before anyone saw it.

Two runs a target, in case order and reversed, each on a container of its own. A container holds one database for each worker, and each of these is a `Server` of the shared layer.

SQL Server runs DDL inside a transaction and undoes it. The reads run in the case's own session, since its locks would block any other.

**What a rollback leaves.** Reading the fixture back after each of the 448 showed:

| Left behind | How it is handled |
| --- | --- |
| Statistics the server made by itself | The option is off (§4) |
| Allocation rows after an `ONLINE` operation, which the server clears later. Until then, the next change to the table can be refused with 689 | The database goes back to a snapshot after such a case |
| The last value of an identity column or a sequence, and the counters behind object ids | The answer says that a value moved, not to what. Ids are never written |

**A database snapshot** made when the fixture is built covers what a rollback cannot: after a twin, and after an `ONLINE` or `RESUMABLE` operation.

**One view cannot be read in the case's transaction.** On 2025, `sys.json_index_paths` reads the table of each JSON index in a transaction of its own, and waits there for the case's where that has altered the table. The session is in a deadlock with itself, and is ended with 1205 every time. So a case that holds a schema lock on such a table is committed before the readout, and the database then goes back to its snapshot.

**So can another view.** `sys.selective_xml_index_paths` waits the same way in the transaction that altered such an index, on every release, and other views may after statements not tried yet. So a case whose readout ends in a deadlock is run again, committed, and read outside a transaction. Where that was the readout of its setup, the setup is run once more, in the transaction the statement then runs in.

**A deadlock's victim is run again,** up to three times, and fails the recording after that: 1205 says nothing of the statement.

### 6.2 Twins

Of 448 statements, 11 answered otherwise outside a transaction:

| Statements | In a transaction | Outside one |
| --- | --- | --- |
| `DROP` of several objects, one of them refused (3) | Everything is undone | Those before the refused one stay dropped. In one case a second error follows |
| Several statements in a batch, one refused (1) | Everything is undone | Those before it stay |
| `RESUMABLE = ON`, `CREATE FULLTEXT CATALOG` (2) | 574 | They run |
| `ALTER DATABASE` (3) | 226 | It runs |
| A memory-optimized table (1) | 12331 | 41337 |
| An `ALTER COLUMN` after another case's `ONLINE` operation (1) | 689 | It runs. This one was contamination (§6.1), not behavior |

**Which cases get a twin follows from their text,** since a replay writes the cases with no server: a statement that names several objects to drop, a batch of several statements, `CREATE SCHEMA` with statements in it, `ONLINE`, `RESUMABLE` or a memory-optimized object, and `SELECT … INTO` and `CREATE TABLE … AS SELECT`. Those two make their table before they read the rows, and leave it behind, empty, where a row is refused. The twin is a `Generated` with `Mode` set to `autocommit`, which `Begin` reads.

**The rule is checked by a trial** that runs each family's cases outside a transaction once (`OMNI_DDL_AUTOCOMMIT`): each that answers otherwise there must have a twin. Of the pilot's 1,555, 16 did, all with one. Of the 178 twins the cases on tables have on 2022/ci, 17 answer otherwise than their case. An earlier trial found a transplant that needed a twin and had none, so transplants get twins too, and only the shared mutations have none.

```text
== drop.table.several.view
-- 2019/ci 2019/cs 2022/ci 2022/cs 2025/ci 2025/cs
   DROP TABLE dbo.plain, dbo.v
result: ERROR 3705
message: Cannot use DROP TABLE with 'dbo.v' because 'dbo.v' is a view. Use DROP VIEW.
level: 16
state: 1
transaction: ended
changes: none
== drop.table.several.view/autocommit
-- 2022/ci …
   DROP TABLE dbo.plain, dbo.v
result: ERROR 3705
…
changes: 11 rows
- columns  dbo.plain.a
…
```

### 6.3 What an answer holds

- **Every error, in order.** 51 of 258 refusals carried more than one. In each the cause came first and the rest were general, as 1750 after a constraint's own error. The first is the answer's result, and the others follow as `then:` lines. Each has its level and state.
- **Whether the refusal ended the transaction** (`Answer.Ended`). 139 of 258 did. The setup is then undone too, so the shared layer compares with the fixture, not with what the setup left.
- **Warnings and notes,** with their numbers, as `warning: 1945 …`. `sp_rename`'s caution and the count of rows are among them.
- **The rows that changed.**

`Answer.Site` stays empty. An error of level 20 or more closes the connection and leaves the server up. That is an answer, `ERROR` with its number, and the recorder opens another connection.

**Not a crash:** a server that was killed. The container's `OOMKilled` flag and the server's own log decide, not its exit code. If the server did not say that it died by itself, the case fails, nothing is written, and the target is recorded again (§11.1).

### 6.4 What is read

68 catalog views and functions, in one query, each row named by what it describes and every id replaced by the name it stands for:

- **objects:** `objects`, `tables`, `views`, `procedures`, `columns`, `computed_columns`, `identity_columns`, `masked_columns`, `parameters`, `sql_modules`, `triggers`, `trigger_events`, `sequences`, `synonyms`, `periods`, `numbered_procedures`;
- **constraints and indexes:** `default_constraints`, `check_constraints`, `key_constraints`, `foreign_keys`, `foreign_key_columns`, `indexes`, `index_columns`, `xml_indexes`, `spatial_indexes`, `stats`, `stats_columns`, `partitions`, and their kin;
- **the rest of the database:** `schemas`, `types`, `table_types`, `partition_functions`, `partition_schemes`, `xml_schema_collections`, `extended_properties`, `sql_expression_dependencies`, `database_principals`, `database_permissions`, and others a statement in scope might touch.

Left out as noise: dates, row counts, sizes, and object, partition and allocation ids. That a table or index got new storage is written as a fact, as MySQL's `rebuilt` is.

**What a column shows is checked against statements that set it.** The first trials on indexes found that a partition's XML compression was read and not shown, so that `XML_COMPRESSION = ON` looked like `OFF`. A value is shown by its description where the view has one, and the description had been left out.

**Is anything missed?** The views are drawn on 13 base tables that an administrator's connection can read. The columns no view shows were read through and hold only physical layout. A trial checks this on real changes (`OMNI_DDL_BASE`): every base-table row a case changes must have a change in the readout, or be known to hold none.

**Written so that two servers, or two runs, agree:**

- A name the server made is numbered by what the object is, its definition and column, where two would get one name. Their dates of creation are sometimes equal and sometimes not.
- The database's own collation is written as that and not by its name, which would differ on every column between `ci` and `cs`.
- A column that a view of the catalog has on a newer release only is written where it holds something other than its default.
- Error 11432 ends in a number the server takes from nowhere, another one each time. It is left out.

**After a refusal the catalog is read too.** `DROP TABLE dbo.plain, dbo.missing` answers 3701, does not end the transaction, and drops `plain`. 5 of 258 refusals left a change: four like this one, and a batch of several statements.

SQL Server leaves no object marked invalid. A view whose table is gone keeps its row and its text.

### 6.5 Determinism

The pilot's two runs, one in the cases' order and one reversed, agreed on every answer but the number in 11432. In the probes, the 689 of §6.1 moved between two statements when the settings differed, since it depends on what ran before.

### 6.6 What is not published

The licence of SQL Server 2022 Developer edition, which the images run, asks for Microsoft's written approval before the results of a benchmark are disclosed (read). So this document, the README and the answers name no time a statement or a read took. The notes on the devbox hold them (§12).

It also bars disassembly, so no list of the places that raise an error was made from the binaries. The names of server functions, which Microsoft's public symbols give for a running server's call stacks, are used at a desk to look for missed pairs (§8.4). They go into no file here.

## 7. Files and code

### 7.1 Files

In `mssql/catalog/testdata/exec/`, behind a `go.mod` fence, as MySQL's. The recorder is `mssql/internal/ddlcorpus`, and the tests are `TestDDLCorpus`, `TestDDLCorpusPairs`, `TestDDLCorpusForms` and `TestDDLCorpusExec` in `mssql/catalog`. The README there says how to use them. The differences from MySQL's:

| File | Holds | Written by |
| --- | --- | --- |
| `other.sql` | The second database (§5.1) | Hand |
| `elements.tsv` | The pieces a transplant writes (§8.3) | Hand |
| `operations.tsv` | Each operation, and the kinds of element it takes (§8.2) | Hand |
| `inventory.tsv` | Each error code, and the kinds of element it checks, or why it is out (§8.2) | Hand |
| `aims.tsv` | The codes a case was written to reach (§8.4) | Hand |
| `waivers.tsv` | The pairs no case need reach, each with its class | Hand |
| `pairs/<release>.txt` | How each expected pair is settled, with a case (§8.4) | From the answers |
| `grammar.tsv` | The statements whose forms are asked for, and the exempt ones (§8.5) | Hand |
| `forms/` | The forms in scope, and those each release's cases take under `ci` | ScriptDOM, with no server |
| `sweep.tsv` | The written cases that answer otherwise on a first release | A sweep |
| `omni.tsv`, `omni_changes.tsv` | omni against the answers (§9) | `TestDDLCorpusExec` |

There is no `sites/` and no `mtr.tsv`. `differences.txt` compares 2019, 2022 and 2025 under `ci`.

### 7.2 What it uses of the shared layer

`enginetest/ddlcorpus` has the generator, the recording loop, the answer files, the checks and the two tables of omni. These are the parts that are SQL Server's own:

| Part | SQL Server's use |
| --- | --- |
| `Dialect` | `Container` is `schema`. `SplitSetup` splits at `GO`. `Mutate` adds the transplants and the twins |
| `Generated.Mode` | `autocommit`, for a twin |
| `Engine.CheckEvery` | 1 |
| `Server.Reset` | Rolls back, or goes back to the snapshot |
| `Server.End` | Does nothing. The transaction stays open for the last read, until `Reset` |
| `Server.Setup`, `Execute` | The first batch that is not a leading `ALTER DATABASE` opens the transaction |
| `Answer.More`, `Ended`, `Lines` | §6.3 |
| `Options.Trace` | Off: there is no `SiteReader`, and the forms are read apart from a recording (§8.5) |
| `Answers.MergeSome` | A target records in parts (§11.1) |
| `CheckForms` | Over a plain list of forms (§8.5) |
| `Corpus.Against` | `2025/std` |
| `Options.Sweep` | The first releases |

Transplants and the coverage list (§8) are in `mssql/internal/ddlcorpus`, for Oracle's corpus to take from there if it turns out to need the same.

## 8. Coverage

### 8.1 The unit

**An error code reached by one operation says nothing about the others.** A test of 2705 in `CREATE TABLE` does not show that `ALTER TABLE … ADD` checks for a duplicate column. So the unit is a pair: an operation and an error code.

- **Operation:** the statement and, for `ALTER TABLE`, the subcommand: `ALTER TABLE ADD COLUMN`, `CREATE FUNCTION INLINE`, `DROP SEQUENCE`. The probes used 86, some out of scope. About 90 are expected.
- **State:** `pairs/<release>.txt` lists the states a pair's answers show. That was several for 11 of 619 pairs in the probe. A state is no unit of its own: no list says which states a check has.
- **Query and expression errors are one group.** A view, a function's body, a computed column and a filter all bind names and types through the same checks. A code of this group is one pair, reached by any operation.

### 8.2 Two lists written by hand

**`inventory.tsv`:** `codes` (a number or a range), `class`, `takes`, `releases`, `note`. Every message of level 11 or more in a release's `sys.messages` falls in exactly one row. The class is:

- `ddl`: in scope, and `takes` names the kinds of element the check reads;
- `query`: in the shared group;
- `syntax`: the parser's own, which `mssql/parser`'s `compat.tsv` answers for;
- `other`: another operation's, not yet in the corpus;
- `out`, with the reason.

It is filled family by family, and holds numbers and our own words, not Microsoft's texts. An answer with a code it does not hold fails the check, which is how a new release shows what is new in it: 2025's cases brought three.

**A kind is as fine as the check that reads it.** The pilot first had one kind for `ONLINE`, which a column, a key and a drop each take and each check otherwise. Splitting such kinds took the pairs expected of its ten operations from 704 to 540, and lost none that a case reached.

**`operations.tsv`:** `operation`, `takes`, `releases`, `note`. `takes` names the kinds of element the grammar lets the operation hold: a column definition, a type, a new name, an existing object, a key's columns, an index option. A case's `op` must be one of these operations.

**The expected pairs are the two joined:** a code is expected of every operation that takes one of the kinds it checks.

The message's own text cannot do this. It names the operation for 16 of 727 observed pairs.

### 8.3 Transplants

An element is written into every operation that takes its kind, and the server says what each does with it. For example, a column that references a table that does not exist, `z INT REFERENCES dbo.missing(id)`:

| Written into | Answer |
| --- | --- |
| `CREATE TABLE`, `ALTER TABLE … ADD` | 1767 |
| `CREATE TYPE … AS TABLE`, a function's returned table, `ALTER COLUMN` | 156: the grammar takes no foreign key there |
| `CREATE TABLE #n` in a procedure's body | Accepted. The body is checked when it runs |

In the probe, 120 elements in the operations that take them made 1,516 statements. They reached 138 codes in 610 pairs. With the hand-written statements, 217 codes in 727 pairs.

**How they are written:**

1. **Kinds of value the dialect names.** A case writes `ALTER TABLE {dbo.plain} ADD {new.column:z} {column:INT}`, and `column` is one of the dialect's kinds.
2. **`elements.tsv`:** `kind`, `id`, `releases`, `text`. The text may hold object markers, as in `z INT REFERENCES {dbo.v}(id)`.
3. **The mutation.** In each success case with a value marker, write each element of the marker's kind that the release has, one at a time. The id is `<case>/<kind>:<element>`, with a number after the kind for a case's second marker of one kind. The operation is the case's.
4. **The twin,** where the element makes the statement one that §6.2 names.

A case that writes `INT` with no marker takes no elements. So a writer chooses one or two cases an operation to hold them, and the number of statements stays the number of operations times the elements of their kinds.

This is what PostgreSQL's generator does with `swaps.tsv` for its four kinds, opened to any kind.

### 8.4 The coverage list

**A pair, on a release, is one of:**

| | When |
| --- | --- |
| Reached | An answer of a case with that operation holds the code, among its first error or the later ones, on any profile |
| Tried | An element that raises the code in another operation was written into this one, and answered something else. Or `aims.tsv` says that a case was written to reach the pair, and it answered something else |
| Waived | A row of `waivers.tsv` says why no case can or need reach it |
| Open | None of these. The check fails |

The two lists expect more pairs than exist, since a check may read an element in one operation and not in another. `Tried` is what makes that usable: a statement was found or written for the pair, the server ran it, and its answer is on file. It is not proof that no other statement reaches the pair, so the file tells it from `reached`.

**The design first hoped that transplants would settle most pairs as tried. They settle 2%** (12 of 704): a piece fits few operations, so it is rarely asked again elsewhere. So a case is written at each pair that is left (D8). The pilot wrote 243, and they earn their place. On 2022/ci:

| Cases | | Pairs they add | Codes |
| --- | --- | --- | --- |
| Written from the documentation | 657 | 244 | 171 |
| Transplants | 436 | 101 | 31 |
| The shared mutations | 221 | 12 | 0 |
| Written at a code of the list | 243 | 149 | 68 |
| Twins | 61 | 2 | 2 |

A quarter of the codes come from nothing else. More than half of these cases reached the code they were written at, and the rest say which check comes first.

The same element is recognized across cases by its mutation's id without the marker it stands in: `column:fk.missing`, `missing`, `kind=view`.

**What the check reads** (`TestDDLCorpusPairs`):

1. **From the answers,** for each generated case on each target: its operation, every error code, and its state. No server is involved.
2. **The join** of `inventory.tsv` and `operations.tsv`, with the shared `query` group.
3. **`aims.tsv`:** `case`, `codes`. A case that no target answers fails, and so does a code the lists do not expect of its operation.
4. **`waivers.tsv`:** `operation` (`*` for any), `codes`, `releases`, `class`, `note`. A waiver whose pair is reached fails, and so does one that waives nothing.
5. **`pairs/<release>.txt`,** written from the answers as `differences.txt` is, and compared on every replay. A pair that nothing reaches any more then shows as a changed file.
6. **Failures:** an open pair, an answered code that `inventory.tsv` does not hold in scope, a case with an unlisted operation.

**Waiver classes:** `edition`, `platform` (Windows only, Azure only), `setting` (the instance's), `permission`, `concurrency`, `fault` (disk, corruption), `size` (needs more rows or objects than a case should make), `first` (another check always answers first), `other` (the operation does not make the check), `gap` (a case could reach it and none does yet).

**Call stacks,** at a desk. Extended Events can attach a stack to every error, and Microsoft's public symbols name its functions. A function that raises a code in one operation and runs in another suggests the pair. Left out one at a time, 423 of 539 known pairs were found this way. It also suggests pairs that cannot be, so it only adds candidates to look at.

**How large the list is,** estimated before the pilot:

| | Count | From |
| --- | --- | --- |
| Messages of level 11 or more, 2022 | 13,092 | Counted |
| In the 51 blocks of a hundred numbers that DDL touched | 3,111 | Counted |
| In scope as `ddl` | About 900 (670 to 1,120) | 43 of 150 drawn at random |
| In the `query` group | About 600 | 30 of the same 150 |
| Outside the 51 blocks | None sure, 2 in doubt | 110 drawn at random |
| Pairs | 2,000 to 3,000 | 2.7 operations a code in the same sample |

What is done to tables has 20 operations and, with the shared group, these pairs:

| | 2019 | 2022 | 2025 |
| --- | --- | --- | --- |
| Expected | 1,045 | 1,067 | 1,074 |
| Reached | 884 | 911 | 916 |
| Tried | 117 | 113 | 115 |
| Waived | 44 | 43 | 43 |

34 of those waived on 2022 are codes that only the queries of views and bodies ask for. On 2022/ci the answers hold 431 codes.

### 8.5 Grammar forms

SQL Server's own grammar is not published. ScriptDOM, Microsoft's T-SQL parser, is, under the MIT license. It gives a syntax tree with a class for each statement, option and clause.

**A form is a class, or a member of it that is set, with the member's value,** such as `AlterTableAlterColumnStatement.AlterTableAlterColumnOption=AddSparse`. A member is named after the class that declares it. The tree gives every class of index options the kinds of all of them, and nothing in it says which class takes which. Named by their own class, half of the forms of the pilot's statements were ones that cannot be.

- **What is in scope** (`grammar.tsv`): the forms below the statements it names as roots, short of names, expressions, queries and bodies, which are its stops. A family adds its statements. `forms/grammar.txt` lists the forms, as `mssql/scriptdom` finds them by reflection.
- **Which a case takes:** `mssql/scriptdom` reads each generated case with the parser of its release and the session's `QUOTED_IDENTIFIER`. `forms/<release>.txt` holds each form taken, with the first case that takes it.
- **No server is needed for either,** so they are read apart from a recording. Each file names the hash of what it was read from, and a replay fails where a case has changed since.
- **The check** (`TestDDLCorpusForms`): each form in scope is taken by a case of some release, or `grammar.tsv` says why none takes it. The tree is one for every release, and what an older one lacks shows as a refusal in its answers, so a form is not asked of each release.
- **The version** is 170.191.0, the newest with a parser for 2025.

### 8.6 Checks

MySQL's table (§8 there) holds, less its rows on the debug build and mysql-test, plus:

| Risk | Check |
| --- | --- |
| A rollback leaves something | The fixture is read back after every case and compared |
| A case answers otherwise outside a transaction, and no one knows | §6.2 |
| A pair or a form has no case | §8.4, §8.5 |
| A release raises a code nobody has met | `TestDDLCorpusPairs` fails on a number `inventory.tsv` lacks |
| Two workers' databases differ | Each reads the same baseline, or nothing is recorded |
| A server was killed | §6.3 |

## 9. Omni against the answers

`TestDDLCorpusExec` runs the fixture a target builds through `Exec` into a new catalog, then the case's setup, then its statement, and compares two things with the answer. `ALTER` and `DROP` are fully in scope, though no production path runs them through `Exec` today.

The code that keeps the two tables is the shared layer's (§7.2). A case that agreed and no longer does fails and is never written. A difference that closed or changed is committed with `-update-compat`.

### 9.1 The result

`omni.tsv` holds the server's result and omni's: ok, or the first error's number.

**A case with a twin is judged by the twin alone.** `Exec` models no transaction, so an answer such as 574 is not one it should give. The case's own row says *not judged*, and counts neither for nor against omni.

**So is a refusal that follows from a table's rows,** where omni takes the statement: a duplicate under a new key, a value that does not convert. `Exec` holds no rows. The codes are listed in the test, and the answers stay for a review that warns that a change depends on the data.

On what is done to tables, with the parser's false refusals that the pilot and the drafts found fixed ([#2416](https://github.com/bytebase/omni/pull/2416), [#2454](https://github.com/bytebase/omni/pull/2454)):

| | 2019/ci | 2019/cs | 2022/ci | 2022/cs | 2025/ci | 2025/cs |
| --- | --- | --- | --- | --- | --- | --- |
| Judged | 2,946 | 2,946 | 2,968 | 2,968 | 2,985 | 2,985 |
| Same result | 54.2% | 52.2% | 55.3% | 53.3% | 54.2% | 52.2% |
| Takes what the server refuses | 1,075 | 1,133 | 1,060 | 1,118 | 1,060 | 1,118 |
| Another error | 228 | 228 | 221 | 221 | 241 | 241 |
| Refuses what the server takes | 21 | 22 | 21 | 22 | 42 | 43 |
| Refuses the case's setup | 24 | 24 | 24 | 24 | 24 | 24 |
| Same change (§9.2) | 91.2% | 91.5% | 91.0% | 91.3% | 90.9% | 91.2% |

Two of three cases are refused, each written to reach one check, so the share says how many of the checks the catalog makes, not how often it is wrong on what users write. On the 448 statements of the probe it was 70.5%.

What the catalog refuses and the server takes is what it does not model: history tables (15 of the refused setups) and partition schemes (the other 9), the types `json` and `vector`, and 2025's `CREATE TABLE … WITH (DISTRIBUTION = …)`.

### 9.2 What a statement changed

For a case both take, the rows omni's catalog changed are compared with the rows the server's changed. For a case both refuse the same is done, since a refusal can leave a change (§6.4). A batch of several statements runs with `ContinueOnError`, as the server goes on after many refusals. Values are compared, not only which rows appear or go: most of `ALTER TABLE` changes a row in place.

**Compared:**

| What | Which facts |
| --- | --- |
| Schemas, and every object | Name, kind, and a trigger's table |
| Columns of tables and table types | Type, length, precision, nullability, collation, identity with seed and increment, sparse, `ROWGUIDCOL`, hidden |
| Default, check, key and foreign key constraints | Name, columns, expression, actions, disabled, untrusted, `NOT FOR REPLICATION` |
| Indexes | Type, unique, key columns with their order, included columns, filter, compression |
| Views, procedures, functions, triggers | Their text. For a trigger, also whether it is disabled |
| Sequences, synonyms, alias types | Every option, the target, the base type |
| Temporal tables | Period columns, history table, retention |
| Comments | `MS_Description` |

**Left out, since omni's metadata has no place for it:** a disabled index, fill factor and lock options, column masks, lock escalation, change tracking, partition functions and schemes, XML schema collections, defaults and rules made on their own, statistics, permissions, sensitivity labels. A case whose changes are all of these is listed as *not judged*, not as agreeing.

**Left out, since it follows from something compared, or is physical:** the columns of views and functions, parameters, dependencies, partitions and their rows, the tables inside an XML index.

**How the two are brought to one form:**

- **Type names.** `DOUBLE PRECISION` is `float`, and `DATETIME2` is `datetime2(7)`.
- **Names the server makes.** Both sides write `<generated>`. A name the user gave against one the server made is a difference.
- **Expressions.** The server rewrites them: `a IN (1, 2)` is stored as `[a]=(2) OR [a]=(1)`. The test drops what the rewriting adds or drops: the brackets around names, letter case outside strings, blanks, and the parentheses without which omni's parser reads the same tree. What then differs is listed as a difference of text. It does not use the catalog's own `expr_equal`, since omni must not judge itself.

**A prototype** ran this on 2022. Of 184 statements both take, 164 (89%) changed the same rows. Of the 20 that differ, some are for the list:

- `sp_rename` (6 forms) and `SELECT … INTO` succeed in `Exec` and change nothing;
- adding or dropping a column of a temporal table does not reach its history table;
- `NOCHECK CONSTRAINT` does not mark the constraint untrusted;
- a period column and a `SYSNAME` column come out nullable.

**Known from the first day.** The catalog models one release, 2022, and folds the case of names. So 2019, 2025 and every `cs` target will show differences that only §10's first two points can close.

## 10. What the catalog must learn before WALK_THROUGH can call it

This is an input to later work, and no part of this one. On PostgreSQL and the MySQL family, WALK_THROUGH replays a change in the engine's catalog and reports what it refuses. On SQL Server it has a model of its own (`mssql/review/walk_*.go`). Read in the code, and tried by running `Exec` on a catalog loaded from synced metadata:

1. **The release.** The catalog has none, and `review.Target.EngineVersion` already arrives. `ADD j json` answers 2715, which 2025 accepts.
2. **How names compare.** `LoadMetadata` drops `CaseSensitiveNames`, which sync reads. On a case-sensitive database, `DROP TABLE dbo.T` drops `dbo.t`. The flag covers letter case alone. Collations equate more than that, which is why the walk has its own classes of names. And the collation sync reads is the database's, while Azure SQL Database compares names by another.
3. **Saying that it did not follow a statement.** A statement `Exec` does not model answers ok, as one it applied: `sp_rename`, `SELECT … INTO`, `EXEC('…')`, `USE`, `IF … CREATE`, `ROLLBACK`. A caller has to stop there and cannot tell.
4. **What sync does not list.** The catalog takes any name it lacks for missing. It answers 3701 for a CLR procedure or function and for a table in `guest`, 218 or 2715 for a CLR type, 3728 for an edge constraint, and 3701 for a table in another database, which it looks for in its own. PostgreSQL's and MySQL's walks drop a refusal that an unlisted object could cure. SQL Server's would need the same list of codes.
5. **A report from the load.** `LoadMetadata` says nothing of what it could not load as defined. An encrypted module's text, for one, is only a placeholder.
6. **The session.** Temporary tables go into the database's schema, and a transaction is not followed.

## 11. Steps and cost

0. **The shared layer** ([#2343](https://github.com/bytebase/omni/pull/2343), [#2349](https://github.com/bytebase/omni/pull/2349)), and `mssql/scriptdom` at a release with a parser for 2025 ([#2361](https://github.com/bytebase/omni/pull/2361)). Done.
1. **The pilot,** on `ALTER TABLE`'s columns and constraints. Done. It showed that:
   - the forward and reversed runs agree, but for the number in 11432 (§6.4);
   - every rollback reads back equal to the baseline;
   - each case that answers otherwise outside a transaction has a twin, once transplants have them (§6.2);
   - every base-table row a case changes shows in the readout, or is physical layout. Two things are left out knowingly: the contents of statistics, and the dependencies on single columns that only the deprecated `sys.sql_dependencies` shows;
   - the answers settle few pairs as `tried`, so cases are written for them (§8.4);
   - a container with three databases peaks at 1.9 GB on 2022, 2.1 GB on 2019 and 2.5 GB on 2025.
2. **The other families,** in this order, a pull request for each group with its answers on all six targets:
   1. `CREATE TABLE`, `DROP` and `TRUNCATE TABLE`, `SELECT … INTO`, and the rest of `ALTER TABLE`. Done;
   2. indexes and statistics;
   3. views, procedures, functions and triggers;
   4. schemas, types, sequences, synonyms, partitioning, XML schema collections, defaults and rules, `sp_rename`, comments, and what is out of scope.

   For each family: cases from the documentation; its codes triaged into `inventory.tsv` and its operations into `operations.tsv`; a trial on 2022/ci, each answer read against the documentation; a case at each pair and form still open; trials on 2019/cs and 2025/ci, the two ends; the trial outside a transaction (§6.2); then the six targets.
3. **`2025/std`** and **the sweep** of the three first releases, with `sweep.tsv`.

| | Estimate | From |
| --- | --- | --- |
| Written cases | 5,000 to 6,000 | The cases on tables are 1,757. The drafts of the other families have about 3,900 |
| Generated cases a target | About 10,000 | Assumed. Tables have 3,178 on 2019, 3,200 on 2022 and 3,217 on 2025 |
| Full targets | 6, two runs each | §3, §4 |
| Partial target and sweeps | 4, written cases only | §3, §4 |
| Repository | About 15 MB | Computed from tables on all six targets: 1.1 MB of baselines, which do not grow, and 5 MB of the rest |

### 11.1 Not taking the machine down

The devbox has 31 GB, is shared with CI, and has gone down under a recording before.

- **Every run is guarded.** `guard.sh` lets one run at a time through across engines, does not start without the memory, and stops a run when memory or disk gets short. That holds for pilots, trials, sweeps and `OMNI_RECORD=verify` as well.
- **Budget: 9 GB.** At most two SQL Server containers, one a run, of 4 GB each. A sweep has one server and takes 4 GB. Reading the forms takes 1 GB, and no server.
- **A limit on each container,** with `--memory-swap` equal to `--memory`, so that it cannot spill into swap. SQL Server's own limit is set below it (`MSSQL_MEMORY_LIMIT_MB=3000`), so that the server gives memory back before the kernel acts.
- **More workers means more databases in a container, not more containers.** Three a run.
- **One target a command, or a part of one,** so that a stop loses that alone, and no run holds the machine for long. `OMNI_DDL_CASES` records the cases whose ids match and leaves the other answers as they are. A part recorded on another fixture, readout or image than the target's answers starts the target again, so that no two parts of a target come from different servers.
- **A killed server is never an answer** (§6.3).
- **Afterwards** no container is left, and a sweep's image is removed.

## 12. The probes behind the numbers

2026-12-24 and 25, on the shared devbox, one SQL Server container at a time. They came before the recorder and are not recordings. What is said of the pilot comes from its own recordings.

- **Statements.** 448 written by hand for the probe, on a fixture of its own, each once on 2019, 2022 and 2025 at their latest updates of that day and at their first releases. On 2022 also outside a transaction, under a case-sensitive collation, at three compatibility levels, and with `QUOTED_IDENTIFIER` and `ANSI_NULLS` off. On 2025 also as Standard edition.
- **Transplants.** 1,516 statements, once, on 2022.
- **Omni.** `mssql/catalog` at `ff1a17432`, on the 2022 answers.
- **Counts of results** leave out two statements whose 689 moved from run to run (§6.1).
- **Files.** `~/ddlwork/mssql` on the devbox: the statements, the fixture, the programs, the results and the timings (`NOTES.md`). They are scratch, not part of the corpus.
