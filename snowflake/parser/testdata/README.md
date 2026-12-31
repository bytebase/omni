# Snowflake parser test data

## `compat.tsv`: the docs' statements, judged by an account

`compat.tsv` holds a statement for each alternative of each rule in
`../../testdata/SnowflakeDocs.g4`, then its near-misses: the statement with one
token dropped, the end cut off, a stray word inserted, or a keyword swapped.
Each row has omni's verdict and that of a real account, the `parser` row of
`../../testdata/pins.tsv`. `TestCompatibility` (`../compat_test.go`) replays the
file and asks nobody.

The account judges syntax and runs nothing (`compat.SnowflakeVerdict`). It checks
the name and the value of most properties after parsing, so it accepts
`ALTER TABLE a SET zzz = 1`. It is a Standard Edition account, and refuses some
documented forms of other editions and of previews.

| Rows | Total | Agree | Only the account accepts | Only omni accepts |
| --- | --- | --- | --- | --- |
| One per alternative | 20,428 | 20,108 | 0 | 320 |
| Near-misses | 55,372 | 55,194 | 138 | 40 |
| `suite:` | 1,496 | 1,496 | 0 | 0 |
| All | 77,296 | 76,798 | 138 | 360 |

The `suite:combined` rows are what the docs' grammar does not write: queries, DML,
DDL and scripts that combine several features, and the forms on either side of each
one the account reads. They come from public Snowflake SQL and from generated
statements that omni and the account once read apart. What omni still refuses though
the account reads it is in no page and mostly compiles to nothing: `&`, `|`, `^` and
`~`, `EXCEPT ALL` and `INTERSECT ALL`, `SEMI JOIN`, `COUNT(*) WITHIN GROUP`,
`IFF(t.*, ...)`, `CONNECT_BY_ROOT NOT a`, two aliases on one table and names of more
than three parts.

## The grammar and its fixes

`SnowflakeDocs.g4` is the Syntax sections of the 779 pages
https://docs.snowflake.com/en/sql-reference/sql-all lists, converted by
`../cmd/docsgrammar` with `enginetest/grammar/docs`. 765 pages have syntax and
758 have a rule. `../../testdata/pins.tsv` pins the index URL, the SHA-256 of
the blocks read, and the date.

`../../testdata/docs-fixes.tsv` holds the hand corrections. This pin bump drops
the two rows whose pages moved on 2026-11-18: `create-dbt-project` and
`execute-dbt-project` now write `DBT_VERSION = '<version_number>'` themselves.
The other fixes added by this bump are page by page, each with its reason in
the file: the required `INCREMENT` and `SET` action of `ALTER SEQUENCE`, the
internal stage's empty `SET`, the resource monitor's `SET`/`TRIGGERS` choice,
the enumerated DCM `LOG_LEVEL`, the service role's
`<service_name>!<service_role_name>` name, the workspace form of `EXECUTE DBT
PROJECT`, the Iceberg REST column parentheses and `[ ... ]` tails, the `ALTER
LISTING` version name and stage/manifest values, the missing `|` in `ALTER
SCHEMA`'s `UNSET` list, the DCM `USING` name/value pairs and bind variable, and
`CREATE EXTERNAL TABLE`'s template `LOCATION` and non-empty column list. The
DCM bind variable is `$<session_variable>` or the client `?`; the scripting
`:name` form has no generated row because this notation writes `:` and the name
as two tokens, which the row generator separates.

The object-type sample read `ACCOUNT` first, so `GRANT OWNERSHIP ON ACCOUNT
a`, `GRANT`/`REVOKE CALLER PRIVILEGES ON ACCOUNT a` and `SHOW GRANTS ON
ACCOUNT a` were rows. The converter now reads `<object_type>` on the pages
whose syntax writes it before a name as a type that takes one: `ACCOUNT` is
not among them, because those pages write `ON ACCOUNT`, or `ON ALL
<object_type_plural> IN ACCOUNT`, as a form of their own, and `GRANT
OWNERSHIP`'s `object_type` parameter lists no `ACCOUNT`. `SCHEMA` comes first,
so the statement a row derives is `ON SCHEMA a`. See `objectTypeTakesName` and
`namedObjectTypeChoice` in `../cmd/docsgrammar`.

### The name sample: the page's own form has the name

The recognizer that generates the rows reads a name class (`ID`) as any word,
keywords included, because Snowflake reserves so few of them. So a form of one page with its name
dropped reads as another page's statement: `DROP APPLICATION PACKAGE` is `DROP
APPLICATION` named `PACKAGE`, `USE ROLE` is `USE` named `ROLE`, and `ALTER
ACCOUNT UNSET TAG` is the generic `UNSET <param_name>`. Omni's parser takes the
longer form (it reads `PACKAGE`, `ROLE` and `TAG` as the object word and then
wants the name), and each page writes that word as a form of its own.

`../cmd/docsgrammar` writes the name of the pages that own such a form by the
sample `a`, the text `tokens.tsv` gives `ID`, instead of by the name class
(`sampledNames` there lists each page and placeholder, with the page's URL).
The row's statement is the one the class derived (`DROP APPLICATION a`).

`alter-task`'s `UNSET` list shares its placeholder with the page's `SET` form,
which keeps the class: docs-fixes names the `UNSET` occurrence
`<unset_parameter>`. Reading the sample there, and not the class, is what makes
the page's own `UNSET TAG <tag_name>` the only form that writes `TAG`.
Similarly, `show-semantic-dimensions`, `show-semantic-facts` and
`show-semantic-metrics` sample `<semantic_view_name>` as `a`: Snowflake's
[reserved and limited keywords](https://docs.snowflake.com/en/sql-reference/reserved-keywords)
say `SCHEMA` and `DATABASE` cannot be used as an identifier in `SHOW ... IN
<identifier>`, so the dropped-database near-miss `IN SCHEMA.a` must not read as
`<semantic_view_name>`.

`../../testdata/tokens.tsv` samples every token class the grammar uses. Its
`(every site)` rows name a page's `IF EXISTS`, `IF NOT EXISTS`, `OR REPLACE`,
`TEMP`/`TEMPORARY`, `TRANSIENT` and `RESTRICT`/`CASCADE` groups that stand in
more than one of the page's forms, so each form gets a row with the clause
written out, not only the one form its own row reaches.

## Recording

To judge new rows, or every row again after a release (move the pin first):

```bash
OMNI_RECORD=1 go test ./snowflake/parser/ -run '^TestCompatibility$' -timeout 20m
```

It needs `SNOWFLAKE_DSN` (`../../driver/VERIFY.md`) and takes about five minutes
for the whole file. To commit the verdicts a parser change closed:

```bash
go test ./snowflake/parser/ -run '^TestCompatibility$' -update-compat
```

To rebuild the grammar from the live docs, then judge the rows it adds:

```bash
go run ./snowflake/parser/cmd/docsgrammar -cache /tmp/snowflake-docs
OMNI_RECORD=1 go test ./snowflake/parser/ -run '^TestCompatibility$'
```
