# pg/pgregress

PostgreSQL's own regression scripts, held to PostgreSQL: for every statement
psql would send from them, `Parse` accepts it exactly when the raw parser of
the `parser` pin's PostgreSQL (`../testdata/pins.tsv`) does.

## The corpus

`testdata/sql` is `src/test/regress/sql/*.sql` of
[postgres/postgres](https://github.com/postgres/postgres) at **`REL_18_7`**,
the `parser` pin's source tag, copied verbatim: 237 scripts. The test fails
when the pin's tag and the corpus's (`corpusTag` in `regress_test.go`)
differ, so a bump of the `parser` pin refreshes the corpus with it:

```bash
tag=REL_18_7
git clone --depth 1 --branch "$tag" --filter=blob:none --sparse \
  https://github.com/postgres/postgres.git /tmp/postgres-"$tag"
git -C /tmp/postgres-"$tag" sparse-checkout set src/test/regress/sql
rm pg/pgregress/testdata/sql/*.sql
cp /tmp/postgres-"$tag"/src/test/regress/sql/*.sql pg/pgregress/testdata/sql/
```

Then set `corpusTag`, record the test (below), and bring `regressGaps` to
what it reports. `pg/splittest`'s `TestInvariantsOverPgregress` and
`cockroachdb/completion`'s `TestProbePrefixKeepsKeywords` read the same
scripts. `redshift/pgregress` keeps its own, older copy.

## The test

`TestPGRegressMatchesPG` (`regress_test.go`) splits each script into the
statements psql sends (`ExtractStatements`), asks PostgreSQL about each
distinct one, and compares. PostgreSQL's verdict is the raw-parse probe of
`compat.tsv`'s judge (`compat.RawParseHead`): the statement follows `SELECT
1/0` in one simple query, so nothing of it runs, and a statement the scripts
expect to fail when it runs (a missing table, a type mismatch) is an
acceptance. Only the accept or reject is held; `compat.tsv` holds the byte of
a rejection.

The answers replay from `testdata/tapes/TestPGRegressMatchesPG.tape` (5.7
MB), and the test starts no server. A recording takes about 10 seconds:

```bash
OMNI_RECORD=1 go test ./pg/pgregress/ -run '^TestPGRegressMatchesPG$'
```

The scripts are psql input. How the harness reads what is psql's and not
PostgreSQL's:

- **Metacommands** never reach the server. A backslash outside quotes starts
  them, and they run to the end of the line, or to `\\`, after which psql
  reads SQL again. One that sends the query buffer (`\g`, `\gx`, `\gset`,
  `\gdesc`, `\gexec`, `\crosstabview`, `\watch`, and psql 18's
  `\sendpipeline` and `\parse`) ends the statement; `\r` and `\reset`
  discard it. `\copy`, `\!`, `\sf` and the other commands whose argument is
  the whole line take its backslashes with it. `\if`, `\elif`, `\else` and
  `\endif` are followed as psql follows them: a branch that does not run
  sends nothing, and the text it adds to a query is dropped. A condition
  psql reads from a variable (`\if :skip_test`) is taken as false, the
  runs the scripts are written for.
- **COPY data** after `COPY ... FROM stdin` and `\copy ... from stdin`, up
  to `\.`, is skipped.
- **Variables** (`:name`, `:'name'`, `:"name"`, `:{?name}`) are psql's
  values, which the text does not hold. Each is replaced by a placeholder
  (`psql_var`, `'psql_var'`, `"psql_var"`) before either parser sees the
  statement (`judgedText`), so both judge the same text.
- **Comments** before a statement's first token are dropped, as psql drops
  them.
- **String literals** are split as psql reads them, following the scripts'
  `SET standard_conforming_strings`, and judged with it on, the server's
  default and `Parse`'s.
- **Encoding**: `collate.windows.win1252.sql` is WIN1252, which it sets as
  its client encoding; the harness converts it to UTF-8.

## The gaps

`regressGaps` (`gaps_test.go`) lists each statement the two disagree on, by
`file#index`, with both verdicts and a cause. A listed statement passes only
while both give those verdicts; a new disagreement fails with the entry to
add, and a closed gap fails until its entry is removed.

| | Statements |
|---|---:|
| Statements (distinct) | 52,002 (40,305) |
| Agree with PostgreSQL 18.7 | 51,874 |
| False refusals (PostgreSQL accepts, `Parse` refuses) | 125 |
| False accepts (`Parse` accepts, PostgreSQL refuses) | 3 |
| Shared rejections at another byte | 0 |
