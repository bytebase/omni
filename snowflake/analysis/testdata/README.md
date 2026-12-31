# snowflake/analysis test data

## span.tsv: query spans judged by Snowflake

`span.tsv` holds `Engine.QuerySpans` to a Snowflake account (the `span` row of
`snowflake/testdata/pins.tsv`). For each query of `span/queries.sql`, asked in a
session on a fixture of `span/fixtures`, it has three rows, one per aspect of
the span, each with omni's answer and the account's:

| aspect | omni | Snowflake |
| --- | --- | --- |
| `results` | the names of `Results` | the output column names a describe of the query returns |
| `lineage` | each result's `SourceColumns`, results separated by `\|` | the columns that `EXPLAIN USING JSON SELECT $n FROM (<query>)` scans, for each output column `n` |
| `tables` | the tables of `SourceColumns` | the tables that `EXPLAIN USING JSON <query>` scans |

A query the account refuses has `error:refused` in each of its expected cells.
No query runs: the account only compiles it.

omni resolves each query as Bytebase does, against the metadata a sync stores
for the fixture. The readings of the account's answers are in `span_test.go`:

- The plan for one output column also scans the columns that decide which rows
  there are. Those are the columns the plan of `SELECT COUNT(*) FROM (<query>)`
  scans, and the row states neither that they are sources nor that they are not.
- A plan names no column when it reads a part of one (`detail:a`), which the row
  leaves unstated too.
- A plan reads through a view and does not name it, so the views are left out of
  omni's answer.
- A plan reads through a SQL function too, so `lineage` holds what omni says a
  function reads. One in another language, or in Snowflake Scripting, can read no
  table: the plan shows its arguments alone.

The conversation is on `tapes/TestQuerySpanFidelity.tape` (see
`snowflake/internal/testcontainer/span.go`), so the test needs no account.

### Running it

```bash
go test ./snowflake/analysis/ -run '^TestQuerySpanFidelity$'                  # replay
go test ./snowflake/analysis/ -run '^TestQuerySpanFidelity$' -update-compat   # commit a closed gap
OMNI_RECORD=1 go test ./snowflake/analysis/ -run '^TestQuerySpanFidelity$'    # after changing the corpus or a fixture
```

A recording needs `SNOWFLAKE_DSN` and a database `OMNI_RECORD`, whose schemas it
replaces: `snowflake/driver/VERIFY.md` says how to make both and what to drop
afterwards. `-span-show <text>` prints both whole answers for the queries that
hold the text.

A query that a plan answers without a scan (`COUNT(*)`, `MAX(id)`, a stream with
no changes) states no table, so use another form of it.

### Known differences

- `ORDER BY … LIMIT`: the plan scans the ordering column to choose the rows.
  omni names it as a predicate column, not a source.
- A correlated scalar subquery: the plan scans the columns of its condition.
  omni does not call them sources of the value.
- The condition in a function's body, for the same reason.
- The tables a function reads: omni names them as sources of the value, and not
  in `tables`.
- Overloads: Snowflake chooses one by the types of the arguments, which omni does
  not know. omni names what each that takes as many arguments reads.
- A CTE that nothing reads: Snowflake drops it from the plan. omni names its
  tables, since the statement does.
- `SELECT mail FROM secured`: the plan hides what a secure view reads. omni names
  it where the account shows the view's definition.

## query-span/*.yaml

Corpora recorded from Bytebase's old adapters, corrected where an account
answers otherwise.
