# pg parser test data

`compat.tsv` holds a statement per row, with omni's verdict and the
PostgreSQL of the `parser` pin's (`../../testdata/pins.tsv`), the release
`gram.y` is read from. `TestCompatibility`
(`../compat_test.go`) reads it through `enginetest/compat`, which describes the
columns and what passes, and starts no server.

## Rows

| Rule | Rows | From |
|---|---|---|
| Generated (`Rule/symbols`, near-misses `!drop-2`, `!swap`) | 16,153 | `../../testdata/gram.y` and `../../testdata/tokens.tsv` |
| `suite:lexer` | 250 | the token forms `tokens.tsv` does not spell (below) |
| `suite:psql` | 7 | psql-adjacent non-metacommand and variable forms rejected by both server and omni |
| `suite:pg18-removed` | 2 | forms PostgreSQL 18's grammar removed, which the generator cannot write (below) |
| `suite:paren-fuzz` | 2,827 | the paren dispatch fuzz (`../paren_oracle_fuzz_test.go`) |
| `suite:merge-values` | 22 | MERGE's `INSERT VALUES` with an expression in a value (below) |
| `suite:insert-paren-source` | 56 | a parenthesized INSERT source with clauses after it (below) |
| `suite:column-number` | 17 | the range gram.y's action holds a column number to in `ALTER ... ALTER [COLUMN] <number> SET STATISTICS` (below) |
| `suite:set-with-oids` | 13 | `SET WITH OIDS`, which PostgreSQL 12 removed, and the OIDS forms left (below) |
| `suite:json-table-exists` | 12 | the clauses a `JSON_TABLE` EXISTS column takes (below) |
| `suite:indirection` | 50 | a column's subscripts with fields after them, and what takes no subscript (below) |
| `suite:subquery-op` | 31 | every operator `subquery_Op` takes before `ANY`, `SOME` or `ALL` (below) |
| `suite:with-la` | 41 | a `WITH` before `TIME` or `ORDINALITY` that is not a type's or a function's (below) |
| `suite:foreign-partition-elements` | 15 | the element list of `CREATE FOREIGN TABLE ... PARTITION OF` (below) |

**Generated rows.** For each alternative of each rule in `gram.y`, the
shortest statement that reaches it, then its near-misses: the statement with
one token dropped, the end cut off, a stray word inserted, or a keyword
swapped. 13 alternatives get no row: the five `MODE_*` entry points
`raw_parser` uses for a type name and for PL/pgSQL, and the rules only they
reach. A rule `tokens.tsv` marks `(every site)` (`opt_or_replace`,
`opt_if_not_exists` and the other optional clauses listed there) also gets a
row at each alternative that names it, with the clause written out
(`Rule/symbols+opt_or_replace`), whose near-misses drop the clause's tokens. A
rule it marks `(every alternative)` (`opt_drop_behavior`, `OptTemp`,
`object_type_any_name` and the other keyword choices listed there) gets a row
for each of its forms at each such alternative
(`Rule/symbols+opt_drop_behavior/RESTRICT`). `TestCompatibility` regenerates
these rows and fails if the file holds others.

**`suite:lexer`** is every form `scan.l` reads that a generated row does not
write, each in a `SELECT`: strings with `''` and with a newline between
literals, `E''` and its escapes (octal, hex, `\u`, `\U`, surrogate pairs, an
escape that makes a zero byte or an invalid character), `U&''` and `U&""`
with and without `UESCAPE`, `B''` and `X''`, dollar quoting (tags, nesting,
case, a tag that is not one), quoted and unquoted identifiers, numbers
(decimal, `0x`, `0o`, `0b`, `_` separators, exponents, trailing junk),
parameters, operators (the `+-` and comment rules of `{operator}`, the
two-character tokens, `OPERATOR()`), nested and unterminated comments, and the
whitespace characters.

**`suite:psql`** holds 7 psql-adjacent forms (`SELECT 1 \;`, `\`, `\1`, `\\`,
`SELECT :a`, `SELECT :'a'`, `SELECT :"a"`) that neither PostgreSQL nor omni
accepts (both reject at the same byte). The 8 client-side `psql` backslash
metacommands (`\d`, `\dt`, `\copy`, `\restrict`, `\echo`, `\gset`, `\g`,
`\gexec`) are intentional client-mode extensions that `Parse` reads as comments
(`../lexer.go`, `../../internal/metacmd`) so scripts written for `psql` and
`pg_dump` parse cleanly; those 8 forms are pinned directly in
`../metacmd_test.go` rather than `compat.tsv`.

**`suite:pg18-removed`** holds forms an older release's grammar took and
PostgreSQL 18's has no token for, so no generated row can write them: an
operator class item's `RECHECK`, in `CREATE OPERATOR CLASS` and in `ALTER
OPERATOR FAMILY ... ADD` (17 took it with a NOTICE; `opt_recheck` and the
keyword are gone at `REL_18_7`). `../opclass_recheck_test.go` probes its
neighbours.

**`suite:merge-values`** holds MERGE's `INSERT VALUES` with an operator, a
cast, `IS`, `BETWEEN` or `COLLATE` in a value, with and without a column list
and `OVERRIDING`, followed by another `WHEN` or `RETURNING`, and their
near-misses: an empty list, a dangling operator or comma, a second row, no
parentheses. `merge_values_clause` takes an `expr_list` (`gram.y:12737`);
`Parse` read each value as a type modifier's, a constant alone, until the fix
that added these rows. `../merge_values_test.go` checks the tree.

**`suite:insert-paren-source`** holds a parenthesized INSERT source followed
by a set operation, `ORDER BY`, `LIMIT`/`OFFSET`/`FETCH` or a locking clause,
with a column list, `OVERRIDING`, an alias, a nested paren, and `VALUES`,
`TABLE` and `WITH` inside, then their near-misses: what a select_no_parens
cannot continue with (`WHERE`, `FROM`, an alias, a second select, `WITH TIES`
alone) and a clause given twice. `insert_rest`'s `SelectStmt` is a
select_no_parens whose select_clause is the parenthesized select
(`gram.y:12843`); `Parse` stopped at its `)` until the fix that added these
rows. `../insert_parenthesized_select_test.go` checks the tree.

**`suite:column-number`**, **`suite:set-with-oids`** and
**`suite:json-table-exists`** hold forms `Parse` accepted and PostgreSQL
refuses, found by `../../pgregress` (`regressGaps`), with the neighbours that
share each cause. No generated row writes them: the generator writes a
column number as 1, which the action accepts, and the other two forms have
no alternative of their own. `suite:column-number`
is `ALTER opt_column Iconst SET STATISTICS` with a column number outside 1 to
32767, which `gram.y`'s action refuses (22023) at the number once the command
is read, before the token after it: 0, 32768, 65537, `0x8000`, after a
syntax error in the command and before one after it, and in the other
`ALTER` statements that share `alter_table_cmd`. `suite:set-with-oids` is
`SET WITH OIDS` in those statements, refused at `WITH`, beside `SET WITHOUT
OIDS`, which `gram.y` keeps, and `CREATE TABLE ... WITH OIDS`.
`suite:json-table-exists` is an EXISTS column, which takes `json_behavior ON
ERROR` alone and no `FORMAT JSON` before `EXISTS`, beside the regular and
formatted columns, which take `ON EMPTY`.

**`suite:indirection`** holds a column reference's indirection with a field,
`.*` or a quoted or reserved label after a subscript, in a select list,
`UPDATE ... SET`, an `INSERT` column list, `ON CONFLICT`, `RETURNING`,
`FETCH FIRST` and a `b_expr` (`BETWEEN`'s bound), a func_name of three and four
parts, then what gram.y refuses: a subscript or a field after a constant, a
function call, `ARRAY[]`, `ROW()`, `CASE` or `COLLATE`, a `*` that is not
last, a func_name holding a subscript or a `*`, and a subscripted column as an
index element. `columnref` is `ColId indirection` and
`indirection_el` takes `.attr_name` after `[ ]` (`gram.y:16938`); `Parse`
applied a subscript as a postfix operator on any expression, so it read no
field after one and took a subscript where no `c_expr` does, until the fix
that added these rows. `../columnref_indirection_test.go` checks the tree.

**`suite:subquery-op`** holds each `MathOp` before `ANY`, `SOME` or `ALL`,
over an array and over a sub-SELECT, a parenthesized sub-SELECT and one that
continues with `UNION`, with the operators around them, then the operators
`subquery_Op` does not take (`SIMILAR TO`, `IS DISTINCT FROM`, `AT TIME ZONE`,
`::`), a list, an empty pair of parentheses and a `b_expr`, which has no
`sub_type`. `subquery_Op` is `all_Op`, `Op` or any `MathOp`
(`gram.y:16671`); `Parse` took a comparison, `+`, `-` or an `Op` there and
refused `*`, `/`, `%` and `^`, and read `ANY ((SELECT 1))` as an array, until
the fix that added these rows.
`../subquery_op_test.go` checks the tree.

**`suite:with-la`** holds a CTE named `time` or `ordinality` before each
statement a `with_clause` leads, at the start of a statement, inside an
expression, after `EXPLAIN`, in `COPY`, `PREPARE` and a rule action, and
`ALTER TEXT SEARCH CONFIGURATION`'s `any_with`, then the positions where the
name cannot stand (`WITH time zone AS`) and each `opt_with` that a `TIME` or
an `ORDINALITY` cannot follow, which PostgreSQL refuses at that word.
`base_yylex` makes a `WITH` before `TIME` or `ORDINALITY` a `WITH_LA`, which
`with_clause`, `opt_with` and `any_with` take (`gram.y:13010`, `gram.y:1178`,
`gram.y:11799`); `Parse` read a `WITH_LA` only where it parsed a SELECT
without looking at its first token, and refused it at the `WITH` wherever it
dispatched on that token, until the fix that added these rows.
`../with_la_test.go` checks the tree.

**`suite:foreign-partition-elements`** holds the element list of `CREATE
FOREIGN TABLE ... PARTITION OF`: column options with and without `WITH
OPTIONS`, a column constraint of each kind, `COLLATE`, table constraints,
then what the list does not take: a column with a type, an empty pair of
parentheses, `LIKE`, a column's `OPTIONS` and a trailing comma. The list is
`OptTypedTableElementList` (`gram.y:5713`), as `CREATE TABLE ... PARTITION
OF`'s is; `Parse` read `OptTableElementList` there, which wants a type after
each column name, until the fix that added these rows.
`../foreign_partition_test.go` checks the tree.

**`suite:paren-fuzz`** is the statements `TestParenFuzzRows` generates: 10,000
draws from a fixed seed over the template families, 2,827 distinct. The test
fails when the rows are not what it generates, and checks the one thing a
verdict does not say: where PostgreSQL accepts a statement whose first FROM
item opens with a paren, omni routes it to a subquery or a joined table. It
replaces the paren oracle's own corpus (`paren-fuzz-corpus/`,
`paren-fuzz-defer/`) and the `PAREN_FUZZ_SIZE` it read.

## Where the verdict comes from

The judge sends `SELECT 1/0;` and the statement on the next line, in one
simple query (`compatJudge`, read by `compat.RawParseVerdict`). PostgreSQL
parses the whole text before it runs any of it, so:

- **Division by zero** means the statement parsed: `accept`. Nothing of the
  statement ran, so the judge needs no transaction and leaves nothing behind.
- **Any other error** is the raw parser's, whatever its SQLSTATE: 42601 from
  `scan.l` and `gram.y`, and what a grammar action chooses (0A000 for
  `CREATE ASSERTION`, which `gram.y` refuses). The verdict is `reject@<byte>`,
  the byte the server points at, and `omniVerdict` writes `ParseError.Position`
  the same way. So a row agrees only when omni rejects at the same byte.
- **No position:** 2 rows, the escape strings that make a zero byte or an
  invalid character (`E'\0'`, `E'\xff'`), which the server reports with no
  position. The verdict is a bare `reject`. PostgreSQL 17 reported none for
  the errors grammar actions raise either (an unknown partitioning strategy,
  `processCASbits`, `WITH TIES` without `ORDER BY`); 18 points at them.

What this cannot tell:

- **Analysis is not parsing.** A statement `gram.y` takes and parse analysis
  refuses (`SELECT a FROM` a missing table) is `accept`, as it should be.
- **A zero byte** cannot be sent: the protocol carries a query as a C string.
  No row holds one.

## Counts at `REL_18_7`

PostgreSQL 18.7 server compatibility is **19,496 / 19,496 (100.00%)**
(`16,153` PG 18 grammar rows + `250` `suite:lexer` + `7` `suite:psql` + `2`
`suite:pg18-removed` + `2,827` `suite:paren-fuzz` + `22` `suite:merge-values`
+ `56` `suite:insert-paren-source` + `17` `suite:column-number` + `13`
`suite:set-with-oids` + `12` `suite:json-table-exists` + `50`
`suite:indirection` + `31` `suite:subquery-op` + `41` `suite:with-la` + `15`
`suite:foreign-partition-elements`). At
`REL_17_12` it was 19,095 / 19,095. Every row agrees; `TestCompatibility`
fails a row whose verdict moves.

| Rows | Total | Same verdict | Same byte | Only PostgreSQL accepts | Only omni accepts |
|---|---|---|---|---|---|
| Alternatives | 4,654 | 4,654 | 4,654 | 0 | 0 |
| Near-misses | 11,499 | 11,499 | 11,499 | 0 | 0 |
| `suite:lexer` | 250 | 250 | 250 | 0 | 0 |
| `suite:psql` | 7 | 7 | 7 | 0 | 0 |
| `suite:pg18-removed` | 2 | 2 | 2 | 0 | 0 |
| `suite:paren-fuzz` | 2,827 | 2,827 | 2,827 | 0 | 0 |
| `suite:merge-values` | 22 | 22 | 22 | 0 | 0 |
| `suite:insert-paren-source` | 56 | 56 | 56 | 0 | 0 |
| `suite:column-number` | 17 | 17 | 17 | 0 | 0 |
| `suite:set-with-oids` | 13 | 13 | 13 | 0 | 0 |
| `suite:json-table-exists` | 12 | 12 | 12 | 0 | 0 |
| `suite:indirection` | 50 | 50 | 50 | 0 | 0 |
| `suite:subquery-op` | 31 | 31 | 31 | 0 | 0 |
| `suite:with-la` | 41 | 41 | 41 | 0 | 0 |
| `suite:foreign-partition-elements` | 15 | 15 | 15 | 0 | 0 |
| **All** | **19,496** | **19,496** | **19,496** | **0** | **0** |

Alternatives count each alternative and each form an `(every site)` or
`(every alternative)` row of `tokens.tsv` writes out. PostgreSQL accepts
4,430 of the 4,654. A grammar action refuses the others as the generator
writes them: `CREATE ASSERTION`, an operator written with one argument type
(`DROP OPERATOR ~(a)`), a publication object with no `TABLE` before it, a
`JSON_TABLE` path with no name, a window frame that ends before it starts,
`OVERLAPS` with rows of the wrong length, `CREATE OR REPLACE CONSTRAINT
TRIGGER`, an unknown partitioning strategy, `WITH TIES` without `ORDER BY`,
a constraint attribute a constraint cannot take (`processCASbits`).

## Commands

From `<repo root>`. Judge new rows, or every row after a pin bump:

```bash
OMNI_RECORD=1 go test ./pg/parser/ -run '^TestCompatibility$'
```

It starts the `parser` pin's image and judges all 19,496 rows in under ten
seconds.
Commit rows a parser fix moved:

```bash
go test ./pg/parser/ -run '^TestCompatibility$' -update-compat
```

After a change to the paren fuzz's generator, rewrite its rows, then judge
the new ones:

```bash
go test ./pg/parser/ -run '^TestParenFuzzRows$' -update-compat
```

## `tapes/`: the oracle tests' recordings

Every other test here that asks PostgreSQL something reaches the `parser`
pin's server through `testcontainer.OpenRole` (`pg/internal/testcontainer`)
and replays
`tapes/<Test>.tape`: each request the test sends, and the pinned server's
answer. `enginetest/tape` describes the format and what fails a replay. After
changing what a test sends, record it:

```bash
OMNI_RECORD=1 go test ./pg/parser/ -run '^TestName$'
```

The whole package records in about 15 seconds: 37 tapes, 27,270 requests.
