# pg -- PostgreSQL Parser

Recursive descent parser for PostgreSQL 17, producing a full AST with position tracking.

## Public API

```go
import "github.com/bytebase/omni/pg/analysis"

stmts, err := analysis.Engine.Parse(sql)
```

`Engine.Parse` returns each statement's text, byte range and node (`analysis.ParsedStatement` in the repo's root `analysis` package). `pg/parser` holds the calls under it: `Split`, which cuts a script into segments without parsing, `Parse`, and `CollectCompletion`.

## Packages

| Package | Description |
|---------|-------------|
| `pg/ast` | 210+ AST node types matching PostgreSQL internals |
| `pg/parser` | Recursive descent parser (~29,000 lines, 39 files) |
| `pg/catalog` | In-memory catalog simulation, DDL semantic analysis, type resolution |
| `pg/analysis` | Bytebase's query analysis: query span (column lineage, predicate columns, accessed tables), classification (read-only validation, statement types), changed resources, statement ranges, the result limit rewrite, EXPLAIN and its affected-rows estimate, editor diagnose, prior backup and restore SQL, and the system object lists |
| `pg/parsertest` | 746 test cases organized by SQL feature |
| `pg/pgregress` | PostgreSQL official regression test compatibility |
