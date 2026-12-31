# Databricks parser test data

`compat.tsv` holds one statement per row with two verdicts: omni's, and that of
the pinned Databricks workspace (SQL release 4.2.0). `TestCompatibility`
(`../compat_test.go`) replays it on every run with no credentials and no
network.

## Where the rows come from

- **Grammar rows and near-misses.** One statement for each reachable
  alternative of two grammars, then the same statement with a token dropped, a
  word inserted, a keyword swapped or the end cut off.
  - `../../testdata/SqlBaseParser.g4` with `SqlBaseLexer.g4`: Apache Spark's
    grammar at `v4.0.5` (Apache-2.0, `../../testdata/Spark.LICENSE`), which
    Databricks SQL extends.
  - `../../testdata/DatabricksSQL.g4`: what the Databricks SQL reference adds,
    transcribed from its Syntax blocks. It judges nothing; the workspace does.
- **`suite:databricks-examples`**: the examples printed in the reference that
  the workspace accepts, on one line each.
- **`suite:databricks-near-misses`**: those examples with one token changed.
- **`suite:spark-sql-tests`**: statements that omni and the workspace once
  disagreed on, from the SQL tests of Apache Spark's main branch (Apache-2.0),
  which the workspace follows more closely than `v4.0.5`.
- **`suite:databricks-forms`**: probes of what that branch adds, such as
  `JSON_VALUE`, `JSON_TABLE`, `UNNEST`, `GAP FILL` and `CHANGES`, and of the
  checks the workspace makes while it parses.
- **Other `suite:databricks-*`** rows: probes for one area each.
- **`suite:unit-tests`**: the statements of `../parser_test.go`.
- **`suite:spark-astbuilder`, `suite:keywords`, `suite:keyword-choices`,
  `suite:overcorrections`**: Spark's parse-time checks and keywords used as
  names, now judged by the workspace.

Token forms are in `../../testdata/tokens.tsv`. 22 alternatives have no
generated row: they are Spark entry points and helper rules a statement never
reaches.

| Rows | Total | Agree | Only the workspace accepts | Only omni accepts |
| --- | --- | --- | --- | --- |
| Alternatives | 4,923 | 4,917 | 6 | 0 |
| Near-misses of alternatives | 11,519 | 11,518 | 1 | 0 |
| Spark's hand-written suites | 343 | 343 | 0 | 0 |
| `suite:databricks-names` | 69 | 69 | 0 | 0 |
| `suite:databricks-objects` | 118 | 118 | 0 | 0 |
| `suite:databricks-privileges` | 57 | 57 | 0 | 0 |
| `suite:databricks-tables` | 181 | 181 | 0 | 0 |
| `suite:databricks-delta` | 88 | 88 | 0 | 0 |
| `suite:databricks-dml` | 45 | 45 | 0 | 0 |
| `suite:databricks-routines` | 88 | 88 | 0 | 0 |
| `suite:databricks-scripts` | 61 | 61 | 0 | 0 |
| `suite:databricks-queries` | 126 | 126 | 0 | 0 |
| `suite:databricks-show` | 96 | 96 | 0 | 0 |
| `suite:databricks-probes` | 1,820 | 1,785 | 34 | 1 |
| `suite:databricks-forms` | 1,391 | 1,360 | 19 | 12 |
| `suite:spark-sql-tests` | 422 | 416 | 4 | 2 |
| `suite:unit-tests` | 836 | 835 | 0 | 1 |
| `suite:databricks-examples` | 1,573 | 1,573 | 0 | 0 |
| `suite:databricks-near-misses` | 1,494 | 1,484 | 10 | 0 |
| **All** | **25,250** | **25,160** | **74** | **16** |

## The judge

The judge is the workspace pinned as role `default` in
`../../testdata/pins.tsv`. It **runs no row**: a row may drop, grant or load
something, and Databricks has no command that only parses. Each probe
(`enginetest/compat/databricks.go`, `DatabricksVerdict`) is a text that fails
before anything runs:

1. The statement in a `BEGIN ... END` script, before a literal the parser
   refuses. The whole script is parsed first, so it never starts.
2. The statement with a stray `)` after it. An error at the `)` says the text
   before it is one whole statement.
3. `EXPLAIN` of the statement, which plans a command without running it, where
   the two above do not settle it, and for `SET`, `RESET`, `REFRESH`, `ADD` and
   `LIST`, which read the rest of the text as their argument.

A verdict is about syntax and the checks made while parsing. A statement that
parses and then fails because a table is missing is accepted.

To judge new rows (or every row after a pin bump), or to check every committed
answer again, put a token in a file outside the repo and run:

```bash
DATABRICKS_HOST=<host> DATABRICKS_TOKEN="$(cat <token file>)" OMNI_RECORD=1 go test ./databricks/parser/ -run '^TestCompatibility$'
```

```bash
DATABRICKS_HOST=<host> DATABRICKS_TOKEN="$(cat <token file>)" OMNI_RECORD=verify go test ./databricks/parser/ -run '^TestCompatibility$'
```

The first request starts the SQL warehouse, which bills while it is awake.
After a parser fix, commit the rows that now agree:

```bash
go test ./databricks/parser/ -run '^TestCompatibility$' -update-compat
```

## Remaining differences

**The workspace accepts, omni refuses:**

- **Function bodies, conditions and `SET VAR`.** Databricks parses the body of
  `CREATE FUNCTION ... RETURN`, a `CHECK`, the `WHEN` of a policy and the value of
  `SET VAR` without the checks it makes everywhere else, so `RETURN DATE'x'` or
  `RETURN CAST(1 AS foo)` parses, and the statement fails when it runs. Omni makes
  the checks and reports the mistake at once, but for the rows of a `VALUES` in a
  function body.
- **`ASOF JOIN`.** The workspace has it switched off, and reports that only for a
  query that is no part of a function or a script.
- **A literal of a type this parser lacks**, as `UUID 'ff...'`.
- **`VALUES (1), (2, 3) LIMIT ?`.** The workspace leaves a query with an unbound
  marker unevaluated.
- **`SKEWED BY (a) ON (?)`.** The workspace stops at the unbound marker. With a
  value in its place it refuses the clause, as omni does.
- **Extra words before a securable** (`GRANT SELECT ON ON TABLE a TO b`,
  `SHOW GRANTS ON ON TABLE a`), which the workspace skips.
- **A clause keyword as a name** where the next words decide it:
  `SELECT c FROM MINUS SELECT 1`, `SELECT name, age FROM LIMIT -1`,
  `SHOW STATISTICS FROM FOR COLUMNS b AS JSON`, `MERGE INTO t AS USING USING s`,
  `PIVOT (sum(a) AS FOR b IN (1))`.
- **`FROM IDENTIFIER(a => TABLE(IDENTIFIER()))`.** `IDENTIFIER()` parses only
  after an earlier `IDENTIFIER(`, which is ANTLR's prediction state and not a
  rule.

**Omni accepts, the workspace refuses:**

- **An inline table whose constants fail to evaluate**
  (`VALUES (CAST('nan' AS INT))`). Databricks evaluates a `VALUES` of constants
  while it parses. Omni checks the number and the types of its columns, and
  computes nothing.
- **The time of `CHANGES FROM TIMESTAMP`** where it is a function, on which the
  workspace fails with `assertion failed`, or fails to evaluate.
- **`IDENTIFIER((SELECT 'a', 'b'))`** and **`DESCRIBE VOLUME a.b.c.d`**, whose
  names the workspace looks up, and a parameter of a function named by
  `IDENTIFIER('a.b')`.
- **`SET x = ';'`**, which a script cuts at the semicolon.
- **`REMOVE 's' '/Volumes/a/b/c/d'`** (no row). The workspace checks the path
  while it parses.
- **`SET PATH = IDENTIFIER('a')`.** The workspace evaluates the name.
- **`TRIM(FROM (SELECT 'a'))`**, in one row of `suite:unit-tests`. There the
  workspace reads `SELECT 'a'` as a literal of a type named `SELECT`.

## Notes

- `databricks/parser` checks what Spark's `AstBuilder` checks while it builds
  the tree: literal ranges, typed literals, duplicate clauses, reserved
  properties, script labels and the like. What Databricks finds later (missing
  tables, types) is not a syntax error and is not checked.
- `Parse` also takes a script of several statements; a row is one statement, and
  the spans of a script are covered in `../parser_test.go`.
