# databricks/analysis test data

## span.tsv: query spans judged by Databricks

`span.tsv` holds `Engine.QuerySpans` to a workspace (the `driver` row of
`databricks/testdata/pins.tsv`). For each query of `span/queries.sql`, asked in a
schema of a fixture of `span/fixtures`, it has three rows, one per aspect of the
span, each with omni's answer and the workspace's:

| aspect | omni | Databricks |
| --- | --- | --- |
| `results` | the names of `Results` | the column names `DESCRIBE QUERY` lists |
| `lineage` | each result's `SourceColumns`, results separated by `\|` | the table columns that the analyzed plan of `EXPLAIN EXTENDED` makes each output column of |
| `tables` | the tables of `SourceColumns` and `TablesBehindViews` | the tables the plan reads |

A query the workspace refuses has `error:refused` in each of its expected cells.
No query runs.

`span_plan_test.go` follows the numbers that a plan gives its columns down to
the tables. It fails on an operator it does not know. Its readings:

- A plan names neither the views nor the functions it reads through, so they are
  left out of omni's answer. The tables a function reads are left out of `tables`,
  as `Accesses` leaves them out.
- A plan does not say which function of a select list a query belongs to when
  more than one is called, nor which column a JSON path (`doc:a`) reads. The row
  leaves those unstated (`~`).

The conversation is on `tapes/TestQuerySpanFidelity.tape`, with the plans' steps
alone: no locations, owners or user names. The test needs no workspace.

### Running it

```bash
go test ./databricks/analysis/ -run '^TestQuerySpanFidelity$'                  # replay
go test ./databricks/analysis/ -run '^TestQuerySpanFidelity$' -update-compat   # commit a closed gap
OMNI_RECORD=1 go test ./databricks/analysis/ -run '^TestQuerySpanFidelity$'    # after changing the corpus or a fixture
```

A recording needs the credentials of `databricks/driver/VERIFY.md`. It creates
the schemas `omni_span` and `omni_span_hr` and drops them. Dropped tables count
toward the metastore's limit of 500 for some time, so record once, not often.

### Known differences

- Names of columns without an alias: omni writes windows, lambdas and some
  functions as the query does, where Databricks fills in defaults.
- Ambiguous names, and an alias inside a window: the workspace refuses them. omni
  answers with every column the name may mean.
