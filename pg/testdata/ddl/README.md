# PostgreSQL DDL operation tables

One directory per source tag of `pg/testdata/sources.tsv`, read from PostgreSQL's
source at that tag by `pg/internal/pgsource` (design:
`docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md`, §3). Nothing here
is edited by hand. `TestOperationTable` builds every table again and fails when one
differs from what is committed; to rewrite them after changing the reader:

```bash
go test ./pg/internal/pgsource -run '^TestOperationTable$' -update
```

Every file is tab-separated, sorted, and opens with `#` lines naming its columns. A
cell escapes backslash, tab, newline and carriage return as `\\`, `\t`, `\n` and
`\r`. A site's formats are its last cells, one each, so a row has as many cells as
the site has formats.

## sites.tsv

The error sites of the DDL code: the C files under `src/` that `ddlFiles` in
`pg/internal/pgsource/sites.go` names (design §3.1's directories, plus the shared
analysis a DDL statement's inputs pass through). Columns: `name`, `sqlstate`, `via`,
`file`, `start`, `end`, `format...`.

- A site is one place that raises an error: `ereport(ERROR, ...)`, an `ereport`
  whose level can be ERROR, `elog(ERROR, ...)`, `errsave`/`ereturn`, a grammar
  action's `parser_yyerror`, the scanner's `yyerror`, or one entry of a message
  picked at run time (`table:<function>`: `DropErrorMsgNonExistent`,
  `aclcheck_error`, the expression kinds of `parse_agg.c`). `via` says which.
- `name` is the raising function, with `#n` when the function raises the same
  formats more than once (`ATExecAttachPartitionIdx#3`, the third in source order).
  A site is identified by its name and its formats together: a function raising
  two different messages has two sites of the same name.
- `start` is the line of the raising call, the line PostgreSQL reports, and `end`
  the line of its closing parenthesis. Lines move with every patch release; the
  name and formats do not.
- `sqlstate` is empty when the code is computed or one of several. `formats` are
  the message formats, unescaped from C, `%` directives as written.

## operations.tsv

What PostgreSQL dispatches a statement to (design §3.2). Columns: `operation`,
`keyword`, `node`, `subkind`, `group`, `scope`, `targets`, `internal`, `grammar`,
`types`, `guarded`, `kinds`, `statements`.

- An operation is an arm of the dispatch switches (`ProcessUtilitySlow`,
  `standard_ProcessUtility`, `ExecDropStmt`, `ExecRenameStmt`,
  `ExecAlterObjectSchemaStmt`, `ExecAlterOwnerStmt`, ALTER TABLE's `ATPrepCmd` and
  `ATExecCmd`) or, inside one, of a switch on the statement's kind (`DefineStmt`,
  `AlterDomainStmt`). One arm for many object types stays one operation and lists
  them under `types`; a switch's default arm is the operation named `default`.
- A keyword operation (`keyword` set) is a statement of a relation keyword:
  ALTER TABLE, VIEW, INDEX, SEQUENCE, MATERIALIZED VIEW, FOREIGN TABLE and, for
  composite types' ATTRIBUTE subcommands, TYPE, each with its subcommand
  (`AlterTable VIEW AT_ColumnDefault`), and RENAME of a column, constraint or
  trigger under each (`Rename VIEW COLUMN`). `grammar` names the gram.y
  alternatives it comes from as `rule:index` (0-based, into
  `pgsource.ReadGrammar(...).Rules[rule].Alts`): the statement's, then the
  subcommand's.
- `targets`, for an ALTER TABLE subcommand under a keyword: whether the
  subcommand's `ATSimplePermissions` admits that relation kind (`yes`), refuses
  every such statement (`no`), or the subcommand checks the kind elsewhere (`?`).
- `internal` are the subcommands PostgreSQL makes up and queues for this one
  (`AT_ReAddIndex` from ALTER COLUMN TYPE and, from 17, SET EXPRESSION;
  `AT_CheckNotNull` from SET NOT NULL before 18). Their arms count as the
  operation's own.
- `guarded` are the guards of `guards.tsv` whose code the operation does not run
  (design §3.5).
- `kinds` are the expression kinds (`EXPR_KIND_*`) the operation's code assigns
  or passes, which select its sites below expression analysis (`reach.tsv`).
- `statements` are the operations of the statements PostgreSQL builds and runs
  for this one (design §3.2): the nodes its transform makes (`makeNode`, or a
  function that returns one) and appends to a list the dispatcher runs
  (`cxt.blist`, `cxt.alist`, or the list `transformCreateStmt` returns). ADD
  COLUMN's identity sequence is `CreateSeq` and `AlterSeq`; CREATE TABLE's
  indexes are `Index`. An ALTER TABLE statement resolves to the subcommands it
  carries, under the relation kind it names. A statement's operation counts as
  the operation's own, at one call deeper than where the statement is made,
  with the statements it makes in turn.
- `scope` is `yes`, or `no:` and why (design §3.3): `cluster` (roles, databases,
  tablespaces, subscriptions, event triggers), `privileges` (GRANT, REVOKE,
  default privileges), `security-label`, `not-ddl`, or `not-in-grammar` (a
  dispatch label no gram.y alternative produces).

## groups.tsv

Operations that call the same entry functions and raise the same sites in their
dispatch code are one entry group, named after its first operation. Columns:
`group`, `in scope` (some operation of it is), `operations` (how many),
`entries` (`file:function`, comma-separated). A group named `@` and a function
(`@transformExpr`, `@DefineIndex`, `@init_params`) is a shared group, below.

## reach.tsv

The DDL sites each in-scope entry group can reach, at the fewest calls. Columns:
`group`, `depth`, `site` (its name), `format...`.

- Depth 0 is a site in the dispatch arm itself or in a function the arm calls;
  each further call adds one. The dispatch functions that only pass a statement
  on (`ExecDropStmt`, `AlterTable`, `ATController`, `ATPrepCmd`, `ATExecCmd`, ...)
  add none.
- The walk follows calls and functions passed as arguments, through DDL code only,
  and does not enter the utility dispatchers. In a function that switches on a
  subcommand, object type or expression kind, it takes only the arms the operation
  selects; in ALTER TABLE's pass loop, only the passes the operation's `ATPrepCmd`
  arms queue it in. It skips the code a guard of `guards.tsv` cuts for the
  operation.
- The sites of an operation's `statements` count as its own, one call deeper
  than where the statement is built.
- Expression analysis (`transformExpr`) checks an expression the same way whatever
  statement holds it, except for what it checks only for some expression kinds (a
  subquery, an aggregate or a set-returning function where the kind forbids it, a
  system column in a check constraint). A group's walk stops there: the group gets
  one row naming the shared group (`@transformExpr`, no format), which a case of
  the group covers by showing any of its sites, and the sites below that run only
  for the group's `kinds`. The shared group `@transformExpr` holds the rest, at
  their depth below `transformExpr`, and the answers of every case cover it.
  `@DefineIndex` (index build) and `@init_params` (sequence options) are shared
  the same way, with no kinds: a group that reaches the function gets one row
  naming it, and the shared group holds the function's sites.

## guards.tsv

Written by hand: the code an operation cannot run although a call reaches it
(design §3.5). Columns: `id`, `function`, `condition` (an `if` whose condition,
normalized, is this or begins with it), `call` (or a single call, by callee),
`setter` (a regular expression over C code: an operation whose walked code matches
it runs the guarded code; or `node:` and statement nodes joined by `|`, met by the
operations of those nodes, for code that runs only for the statements whose
grammar sets a field, such as a CreateStmt's `partbound`; or `node:!` and nodes,
met by every other node's operations, for code that checks what those statements
build themselves with fixed values, such as DefineSequence's three columns; or
empty, met by none), `observable` (a line an answer's changes hold when the
code ran, which the coverage check fails for an operation the guard cuts),
`releases` (the major releases whose code it reads: empty for every release,
`15+`, `12-14` or `16`), and `note`. A guard of a release whose function exists
but whose code does not fails the build of the tables.

## Limits

- Reach over-approximates. A call is resolved by name, not by the values that
  flow to it: a site reachable through any path counts, guarded or not. Depth does
  not tell the noise from real checks, so coverage asks for every row at every
  depth, and only a guard or a waiver removes one (design §3.5).
- A site inside a `#define` body is not read (a handful per release, none in DDL
  code).
- gram.y's own sites are listed but reached by no group: the parser runs before
  dispatch.
- A subcommand a user can write that PostgreSQL also queues internally is not
  credited from the internal queue.
- A statement list concatenated into another (`list_concat`) is not followed, and
  what lands in `cxt.alist` between two resets that `transformAlterTableStmt`
  reads back (the index and foreign key statements of ADD COLUMN and ADD
  CONSTRAINT) is taken as subcommands, not statements. CREATE TABLE ... LIKE
  ... INCLUDING STATISTICS on 12 and 13 builds its statistics so, and they are
  not credited (from 14 `expandTableLikeClause` returns them).
