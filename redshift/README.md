# redshift -- Amazon Redshift Parser

Recursive descent parser for Amazon Redshift SQL, producing a full AST with position tracking. The engine is a fork of `pg/` that tracks Redshift's PostgreSQL 8.0 heritage plus its own extensions (COPY/UNLOAD, DISTKEY/SORTKEY, external schemas, and so on).

## Public API

```go
import "github.com/bytebase/omni/redshift/analysis"

stmts, err := analysis.Engine.Parse(sql)
```

`Engine.Parse` returns each statement's text, byte range and node (`analysis.ParsedStatement` in the repo's root `analysis` package). `redshift/parser` holds the calls under it: `Split`, which cuts a script into segments without parsing, `Parse`, and `CollectCompletion`.

## Packages

| Package | Description |
|---------|-------------|
| `redshift/ast` | AST node types, forked from `pg/ast` |
| `redshift/parser` | Recursive descent parser |
| `redshift/catalog` | In-memory catalog of a synced snapshot, query analysis, and object definitions |
| `redshift/completion` | Parser-native C3-style SQL completion |
| `redshift/analysis` | `Engine`, the capabilities Bytebase reads: split, parse, statement ranges, diagnostics, read-only check, explain, query span, changed resources |
| `redshift/driver` | The driver contract: connect, sync, query, execute, row estimates. **Unverified against a cluster**; see `redshift/driver/VERIFY.md` |
| `redshift/compat` | Compatibility report against the AWS command manifest |
| `redshift/parsertest` | Parser test cases organized by SQL feature |
| `redshift/pgregress` | The files of PostgreSQL's regression suite that hold few statements Redshift lacks |

Parser maintenance conventions are shared with `pg/parser`; see `redshift/parser/CLAUDE.md`.
