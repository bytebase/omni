# mssql-scriptdom harness

A small .NET console app that parses T-SQL with
`Microsoft.SqlServer.TransactSql.ScriptDom` and emits a compact JSON shape
covering the fields we diff against omni's mssql parser.

## Build & run

```bash
dotnet build -c Release
echo "SELECT * FROM (VALUES (1,2)) AS t(a,b)" | dotnet bin/Release/net8.0/mssql-scriptdom-harness.dll
```

Output:
```json
{"shape":{"kind":"Script","stmts":[{"kind":"Select","query":{"kind":"QuerySpec","select_list":[{"kind":"SelectStar"}],"from":[{"kind":"InlineDerivedTable","alias":"t","columns":["a","b"]}]}}]}}
```

## Batch / line mode

Set `MSSQL_HARNESS_LINE=1` and feed one base64-encoded SQL per line on
stdin. The harness emits one JSON line per input. Avoids newline-in-SQL
ambiguity and lets callers reuse a single process across many fixtures.

## Forms mode

Set `MSSQL_HARNESS_FORMS=1`, and the harness names the grammar forms of
statements for the DDL corpus (`mssql/catalog/testdata/exec`): one request a
line, one line of JSON back. `RunForms` in `Program.cs` lists the requests,
and `Forms.cs` says what a form is. `TestDDLCorpusForms` in `mssql/catalog`
reaches it through `testcontainer.StartForms`.

## Consumers

The tests in `mssql/parser` that diff omni's AST against ScriptDOM's
(`scriptdom_harness_test.go`, and the collation, `AT TIME ZONE` and
unclosed-parenthesis tests) reach this harness through
`testcontainer.OpenScriptDOM`: a replay of each test's tape, or, in a
recording, this harness built and run in the .NET SDK image that
`mssql/testdata/pins.tsv` pins as `scriptdom`, by digest. The pin's tag is
the ScriptDOM version `harness.csproj` references, exactly (`[v]`, not a
bare minimum version), and `packages.lock.json` resolves; a recording fails
while either differs from the pin, and restore runs in locked mode, so a
build that resolves another version fails. The NuGet cache persists in
`$TMPDIR/omni-scriptdom-nuget-<uid>`; once it holds the package, the build
restores from it without the network. To move the pin, change the version in
`harness.csproj` and `pins.tsv`, regenerate the lock file with
`dotnet restore --force-evaluate -p:RestoreLockedMode=false` in the SDK
image, and record the tests again:

```bash
OMNI_RECORD=1 go test ./mssql/parser/
```

## Shape covered

Only the fields we currently diff on:

- **statements**: Select / Insert / other (tagged by class name)
- **select list**: SelectScalar (alias + expr_kind), SelectStar, SelectSetVariable
- **FROM table references**: NamedTableReference, QueryDerivedTable,
  InlineDerivedTable, SchemaObjectFunctionTableReference, OpenJsonTableReference,
  PredictTableReference, VariableMethodCallTableReference, QualifiedJoin /
  UnqualifiedJoin
- **alias** + **columns[]** (plain name list) + **with_cols[{name,type}]** (WITH-clause
  of OPENJSON and PREDICT)
- **exprs[]** (top level, beside `shape`): when the first statement is a
  SELECT query specification, the operator shape of each select item, such
  as `(+ # (collate # Latin1_General_CI_AS))` for `'a' + 'b' COLLATE
  Latin1_General_CI_AS`: binary and unary operators, AT TIME ZONE (`atz`),
  parentheses, and where ScriptDOM keeps a collation, with any other operand
  as `#`

Extend `Program.cs::Shape.OfTableRef` / `OfSelectElement` as new scenarios
require additional fields.
