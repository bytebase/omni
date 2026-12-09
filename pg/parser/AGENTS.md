# pg/parser maintenance conventions

Follow the root [AGENTS.md](../../AGENTS.md) first; this file adds the rules specific to the pg parser package. It assumes you are familiar with the package's overall layout and the upstream PostgreSQL grammar (`postgres/src/backend/parser/gram.y`). `redshift/parser` is a fork of this package and follows the same rules.

## FIRST-set discipline

omni's pg parser is hand-written recursive descent. Every disambiguation point that asks "could the current token start grammar production X?" is a **FIRST-set probe**.

**Rule:** every FIRST-set probe MUST go through a function named `isXStart(...)` defined in `first_sets.go`. Token enumerations may NOT be repeated at probe call sites.

**Why this rule exists:** before April 2026, FIRST sets for the type productions were duplicated across three places:
- `parseSimpleTypename`'s switch (the actual dispatch in `type.go`)
- `isAExprConstTypeCast`'s whitelist (`expr.go`, used as a typed-literal probe)
- `isBuiltinType`'s whitelist (`create_function.go`, used in `parseFuncArg` to disambiguate `param_name func_type`)

The third copy drifted: it was missing `JSON`, `DEC`, `NATIONAL`, `NCHAR`. A bytebase customer hit this when a generated `CREATE FUNCTION f(data json) ...` failed with `syntax error at or near "json"`. The fix was to introduce a single source of truth (`isSimpleTypenameStart` backed by `simpleTypenameLeadTokens`) and make every probe go through it. The rule above prevents the same drift from recurring.

### Enforcement

Drift is caught at three layers:

1. **PG oracle tests** (`first_set_oracle_test.go`) probe each predicate against the `parser` pin's PostgreSQL, recorded on tape, and assert the predicate's accept set matches PG's. Any drift between omni's slice and PG's grammar fails CI loudly. Not all productions can be oracle-tested — see "Why no PG oracle for X" below.

2. **In-Go bidirectional unit tests** for productions that cannot be oracle-tested (currently only `ConstTypename`, because PG's `AexprConst` grammar position is ambiguous with `func_name Sconst`). These iterate the entire `Keywords` table and assert the predicate matches the slice exactly.

3. **Code review:** any PR introducing a bare `case TOK_A, TOK_B, TOK_C:` cluster outside a dispatch switch should be flagged. If you're tempted to write such a cluster, ask: "is this the FIRST set of some production?" If yes, route it through `isXStart`. If no, document in a comment why it's not (operator categorization, error recovery, etc.).

## The canonical predicates

All defined in `first_sets.go` and documented inline. Read the doc comment on each before adding a new caller. (`isSelectStart` lives in `expr.go` and predates this refactor; it was reused at the migrated `copy.go` and `publication.go` call sites but is not part of the `first_sets.go` family.)

| Predicate | Backing slice | Composes from | Has PG oracle test? |
|---|---|---|---|
| `isSimpleTypenameStart` | `simpleTypenameLeadTokens` (21) | set + `isTypeFunctionName` (GenericType path) | Yes — `TestSimpleTypenameLeadTokensMatchPG` via `CAST(NULL AS X)` |
| `isConstTypenameStart` | reuses `simpleTypenameLeadSet` | set only (no fallthrough) | No — see "Why no PG oracle for ConstTypename" below; in-Go bidirectional test instead |
| `isTypenameStart` | reuses `simpleTypenameLeadSet` | `SETOF \|\| isSimpleTypenameStart` | Yes — `TestTypenameLeadTokensMatchPG` via `RETURNS X` |
| `isFuncTypeStart` | (delegate) | thin alias for `isTypenameStart` | Yes — `TestFuncTypeLeadTokensMatchPG` via param type position |
| `isAExprStart` | `aExprLeadTokens` (32) | set + `isConstTypenameStart` + `isColId` | Yes — `TestAExprLeadTokensMatchPG` via `SELECT X` |
| `isTableConstraintStart` | `tableConstraintLeadTokens` (7) | set only | No — TableConstraint is only reachable via CREATE/ALTER TABLE; in-Go positive/negative test instead |
| `isSelectLimitStart` | `selectLimitLeadTokens` (3) | set only | No — LIMIT, OFFSET, and FETCH are reserved and start nothing else after a sort or locking clause; `TestIsSelectLimitStartMatchesSlice` checks the whole `Keywords` table |
| `startsColNameKeywordColumnRef` | the col_name_keyword category | category + the token after it (not `(`, not an Sconst after a typed constant) | No — a keyword category; `TestStartsColNameKeywordColumnRef` checks the whole `Keywords` table |
| `isSeqOptElemStart` | `seqOptElemLeadTokens` (13) | set; NO only before CYCLE, MAXVALUE, MINVALUE | Yes — `TestSeqOptElemLeadTokensMatchPG` via `CREATE SEQUENCE s X`, plus the ALTER-only NO split |
| `isSeqOptElemLead` | reuses `seqOptElemLeadTokens` | set (NO leads whatever follows) | Yes — through `TestSeqOptElemLeadTokensMatchPG`, as `seqOptElemLeadTokens` |
| `isNumericOnlyStart` | `numericOnlyLeadTokens` (4) | set only | No — no keyword starts a NumericOnly; `TestIsNumericOnlyStartMatchesSlice` checks the whole `Keywords` table |
| `isKeyActionStart` | `keyActionLeadTokens` (4) | set only | No — `key_action` only follows `ON UPDATE` / `ON DELETE` in `REFERENCES`; `TestIsKeyActionStartMatchesSlice` checks the whole `Keywords` table |
| `isOptTableQualifiedNameStart`, `isTempStart`, `isDeallocateTargetStart` | TABLE or a ColId; `tempLeadTokens` (2); ALL or a ColId | take a `Token` (the one after the current), for `keywordLeads` | No — each is a category or a short list; `TestKeywordLeadPredicates` checks the whole `Keywords` table |
| `isFrameDirectionStart`, `isFetchOptionStart` | PRECEDING or FOLLOWING; ONLY or WITH | take a `Token`, for `keywordLeads` after UNBOUNDED and after FETCH's ROW/ROWS | No — two tokens each; `TestFrameAndFetchLeadPredicates` checks the whole `Keywords` table |
| `isJsonFormatStart`, `isRowsFromStart`, `isBareAliasStart` | FORMAT before JSON; ROWS before FROM; a ColId that leads no clause or join after a table_ref | `keywordLeads` and the ColId category | No — each is one keyword or a category; `TestClauseLeadPredicates` checks them on the statements that decide |
| `isXmlRootNoValueStart`, `isJsonNestedColumnStart`, `isFrameCurrentRowStart`, `isPeriodColumnStart` | NO before VALUE; NESTED before PATH or a string; CURRENT before ROW; PERIOD before anything but `,` or `)` in a foreign key's column list | `keywordLeads` | No — one keyword each; `TestClauseLeadPredicates` checks them on the statements that decide; `TestTemporalConstraintsMatchPG` holds PERIOD to PostgreSQL |
| `isCreateStmtTailStart` | `createStmtTailLeadTokens` (3) | set only | No — `(`, OF and PARTITION start nothing else after CREATE TABLE's name; `TestIsCreateStmtTailStartMatchesSlice` checks the whole `Keywords` table |
| `isSubTypeStart` | `subTypeLeadTokens` (3) | set only | No — ANY, SOME and ALL are reserved and start no a_expr; `TestIsSubTypeStartMatchesSlice` checks the whole `Keywords` table |
| `isAnyWithStart`, `isWithClauseStart` | `anyWithLeadTokens` (2: WITH, WITH_LA) | set only; `isWithClauseStart` is a thin alias | No — WITH is reserved and WITH_LA a lookahead token; `TestAnyWithLeadPredicates` checks the whole `Keywords` table and WITH_LA |
| `isRelationExprStart` | ONLY or a ColId | `isColId` | No — one keyword and a category; `TestIsRelationExprStart` checks the whole `Keywords` table |
| `startsIndirectFuncName`, `isColIdElemStart` | a ColId before `.` or `[`; a ColId before none of `(`, `.`, `[` | `isColId` and the token after it | Yes — `TestFuncExprWindowlessMatchesPG` via index, partition, statistics and FROM elements |
| `isBareColLabelStart` | `asLabelOnlyKeywords` (39, the complement) | IDENT, or a keyword not in the set | Yes — `TestBareColumnLabelsMatchPG` via `SELECT 1 X`; `TestKeywordsMatchKwlist` holds the set to `kwlist.h`'s `AS_LABEL` entries |

`startsTableConstraint` is the call-site form of `isTableConstraintStart`. EXCLUDE is the one unreserved lead, so it starts a constraint only when `USING` or `(` follows it, and names a column otherwise (`CREATE TABLE t (exclude int)`).

## Oracle probe templates

Each oracle test exercises its production at a chosen grammar position and uses PG's response code to classify "syntactically accepted" vs "syntactically rejected". The classifier is in `first_set_oracle_test.go`:

- SQLSTATE `42601` (`syntax_error`) → `probeReject`
- Anything else (success, undefined object, type mismatch, etc.) → `probeAccept`

The point is to ask "does PG's parser get past the lead token?", not "does the statement execute". Semantic errors are still "accept" for our purposes.

| Production | Probe template | Grammar position |
|---|---|---|
| SeqOptElem | `CREATE SEQUENCE omni_probe_seq %s` (with each continuation) | gram.y SeqOptElem; subtracts SEQUENCE, refused by init_params on execution |
| SimpleTypename | `SELECT CAST(NULL AS %s)` | gram.y:14130 (CAST → Typename) |
| ConstTypename | (none — ambiguous with `func_name Sconst`) | n/a |
| Typename | `CREATE FUNCTION __omni_probe() RETURNS %s AS $$ SELECT 1 $$ LANGUAGE sql` | gram.y:8488 (RETURNS func_type, FIRST sets coincide with Typename) |
| func_type | `CREATE FUNCTION __omni_probe(dummy_name %s) RETURNS int AS $$ SELECT 1 $$ LANGUAGE sql` | gram.y:8405 (func_arg → param_name func_type) |
| a_expr | `SELECT %s` | gram.y:14780 (target_el) |
| BareColLabel | `SELECT 1 %s` | gram.y target_el: a_expr BareColLabel |

### Subtraction lists

Some probes need to subtract tokens that PG accepts via a SURROUNDING grammar rule rather than the production under test. These are documented inline in each test:

- **SimpleTypename via CAST** subtracts `SETOF` — CAST exercises `Typename`, which has SETOF in its FIRST set, but `SimpleTypename` proper does not.
- **func_type via func arg** subtracts `IN_P, OUT_P, INOUT, VARIADIC, DEFAULT, ARRAY` — the surrounding `func_arg` grammar absorbs `arg_class`, the default-value clause, and the array-bounds suffix before they reach `func_type`.
- **BareColLabel via `SELECT 1`** subtracts `ISNULL, NOTNULL`: AS_LABEL keywords that PostgreSQL takes there as postfix operators, so the statement is valid without a label.
- **a_expr via SELECT** subtracts `ALL` — `SELECT ALL` parses as the duplicate-elimination quantifier from `select_clause`, not as an `a_expr` lead. (DISTINCT is NOT subtracted: bare `SELECT distinct` returns 42601 and is already correctly classified.)

When adding a new probe template, expect to discover a similar list. The procedure is: run the test without subtractions, observe "PG accepts but predicate rejects" drift, verify each token is genuinely absorbed by surrounding grammar (not a real bug), then add it to the subtraction map with an inline comment explaining why.

## Multi-token type rendering (`renderTypeCandidate`)

Several PG type keywords only form valid types in combination with follow-on tokens:
- `DOUBLE` → `DOUBLE PRECISION`
- `NATIONAL` → `NATIONAL CHARACTER` / `NATIONAL CHARACTER VARYING(n)`
- `BIT` → `BIT(n)` / `BIT VARYING(n)` (bare `BIT` parses with default length)
- `CHARACTER` → `CHARACTER(n)` / `CHARACTER VARYING(n)`

`renderTypeCandidate` in `first_set_oracle_test.go` enumerates all plausible forms (bare, `(1)`, `(1,1)`, `precision`, `character`, `character(1)`, `varying`, `varying(1)`, `character varying`, `character varying(1)`) and the runner accepts the candidate if ANY rendering parses. `SETOF` has its own special case (`setof int`, `setof varchar(10)`, `setof json`).

If you add a new multi-word type lead, extend `renderTypeCandidate` accordingly. The convention is:
- Bare-token types stay in the default 10-form list.
- Tokens that REQUIRE a continuation (like SETOF) get a dedicated branch.

## Expression continuations (`renderExpression`)

`a_expr` has many keyword leads that are syntax errors bare:
- `NOT` → needs an operand: `NOT TRUE`
- `EXISTS` → needs a subquery: `EXISTS (SELECT 1)`
- `CASE` → needs WHEN clauses: `CASE WHEN TRUE THEN 1 END`
- `CAST` → needs a target type: `CAST(NULL AS int)`
- `ARRAY` → needs `[...]`: `ARRAY[1]`
- `ROW` → needs a tuple: `ROW(1)`
- `NULLIF` / `COALESCE` / `GREATEST` / `LEAST` → need argument lists
- `INTERVAL` → needs a string literal: `INTERVAL '1 day'`

These are documented in `renderExpression`'s expansion map. **`COLLATE` is intentionally absent** — it is a postfix operator (`a_expr COLLATE any_name`), not an expression starter. Adding it would produce a misleading test where the rendering doesn't actually start with COLLATE.

## Why no PG oracle for ConstTypename

PG's grammar for `AexprConst` admits BOTH `ConstTypename Sconst` AND `func_name Sconst` at the same position. `func_name` starts on any `IDENT`, `UnreservedKeyword`, `TypeFuncNameKeyword`, or `ColNameKeyword`, so `SELECT between '1'`, `SELECT text '1'`, `SELECT foo '1'` all parse via the `func_name` branch — regardless of whether the lead is a real ConstTypename token. PG's accept signal at this position is therefore not specific to ConstTypename.

Solution: in-Go bidirectional unit test. `isConstTypenameStart` reuses `simpleTypenameLeadSet` (the two FIRST sets coincide in omni), and `TestIsConstTypenameStartRejectsAllOtherKeywords` iterates the entire `Keywords` table asserting the predicate matches the slice exactly. The hand-curated `TestIsConstTypenameStartRejectsNonTypeStarters` is kept alongside as readable documentation of the negative cases.

## Why no PG oracle for TableConstraint

`TableConstraint` is only reachable through `CREATE TABLE` and `ALTER TABLE` column-definition rules. The surrounding grammar admits column names (which can be any IDENT) at the same position as constraint leads, so PG's accept signal isn't specific to the constraint production. Coverage is provided by:
- `TestIsTableConstraintStartCoverage` — positive (7 lead tokens) and negative (IDENT, INT_P, SELECT, LIKE) checks
- The existing pg/parser parse tests for `CREATE TABLE` / `ALTER TABLE` that exercise the migrated call sites

## Adding a new production predicate

When you discover a new FIRST set that needs a single source of truth (typically when Phase 3 audit-style work surfaces a new probe site or a fresh production lands in PG):

1. **Add the lead-token slice** to `first_sets.go`. Include a doc comment with: a `gram.y` reference, a "DO NOT extend without ..." invariant, and a one-line justification for any subset/superset relationship to other slices.
2. **Add the predicate** as `isXStart`. Compose from existing predicates where possible (e.g., `isFuncTypeStart` is a thin alias for `isTypenameStart`). Avoid creating a new map if an existing one already represents the right set.
3. **Add the oracle test** in `first_set_oracle_test.go`. Choose a probe template that exercises the production at the cleanest possible grammar position. Run the test, observe drift, decide whether to fix the slice, fix the renderer, or add a subtraction (with documented justification).
4. **Migrate call sites** that previously hand-wrote the cluster. Use grep to find them. **Do not mass-replace** — read each call site, confirm the substitution is behavior-preserving, and adjust the surrounding control flow if necessary.
5. **Update this AGENTS.md** — add the new predicate to the canonical list and the new probe template to the table (or, for Redshift-only predicates in `redshift/parser`, add them to `redshift/parser/AGENTS.md`).

If the production cannot be oracle-tested (grammar ambiguity), use the in-Go bidirectional pattern from `TestIsConstTypenameStartRejectsAllOtherKeywords`: iterate the full `Keywords` table and assert the predicate's accept set matches the slice's membership exactly.

## Probe template authoring rules

Each probe template MUST:

1. **Cite the grammar production** it exercises in a doc comment (file:line in gram.y is fine).
2. **Justify why the surrounding production doesn't pollute the FIRST-set measurement.** If the surrounding rule has a broader FIRST set, document the subtractions needed.
3. **Use the lowest-overhead SQL** that exercises the position. Prefer `SELECT %s` over `CREATE FUNCTION ...` when both work.
4. **Not depend on a specific schema or session state.** Probes run inside a transaction that gets rolled back, so they should be self-contained.

## Oracle tests replay tapes

The oracle tests reach PostgreSQL through `testcontainer.OpenRole(t, ParserRole)` (`pg/internal/testcontainer`), which replays `testdata/tapes/<Test>.tape` and starts no server. A test that changes what it sends, or a new oracle test, is recorded on the `parser` pin's server, which needs Docker:

```bash
OMNI_RECORD=1 go test ./pg/parser/ -run '^TestName$'
```

What an oracle sends must not depend on omni's answer: ask PostgreSQL first, then parse. Each top-level test starts on a database of its own in a recording, so a fixture it needs is created on its own connection.

## PG version upgrade flow

`compat.tsv` and this package's oracle tests are judged by the `parser` row of `pg/testdata/pins.tsv` (`ParserRole` in `compat_test.go`): the PostgreSQL release whose `gram.y`, `kwlist.h` and `scan.l` sit in `pg/testdata` and whose grammar omni's parser targets. The `default` row records every other pg package's tapes and moves separately, in a change of its own. To move the parser to a new release:

1. In a PR of its own, bump the `parser` row of `pins.tsv` and replace `pg/testdata/gram.y`, `kwlist.h` and `scan.l` with the new tag's, with `tokens.tsv` (new keywords, removed ones, every `gram.y:<line>` citation) and `rules.tsv` (rules added and removed) to match. It changes no non-test Go code: `compatcheck` fails a pin bump that does. `TestKeywordsMatchKwlist` (`kwlist_test.go`) then fails on each keyword the new release adds, removes, recategorizes or relabels; list each in its `kwlistGaps` with the change that will make the table follow.
2. Record `compat.tsv` and the package's oracle tapes, then the pg/catalog simulate suites that read `compat.tsv` (`TestSimulation`, `TestSimulationPG18`, `TestQuerySimulation` and `TestQuerySimulationPG18`), and verify each with `OMNI_RECORD=verify`. Rows the new release takes and omni refuses are committed as known gaps.

   ```bash
   OMNI_RECORD=1 go test ./pg/parser/
   OMNI_RECORD=1 go test ./pg/catalog/ -run '^(TestSimulation|TestSimulationPG18|TestQuerySimulation|TestQuerySimulationPG18)$'
   ```
3. For each oracle drift: read the relevant `gram.y` change in the upstream release notes. A production where PostgreSQL added a lead token goes on the test's gap list with a pointer to the change that will close it, and a statement the new release answers otherwise in a strict oracle (`assertSyntaxMatchesPG`) goes on `syntaxGaps` (`strict_oracle_test.go`) with Parse's answer and the family that will close it. Adding the token to an omni slice, or making Parse answer as the new release does, is a parser change, made in a later PR with the parser support it needs.
4. The later PR that parses a listed keyword's syntax makes `keywords.go` follow `kwlist.h` for it: the entry in `Keywords` with its category, the constant in `tokens.go` named by `kwlist.h`'s second column (and a removed keyword's constant deleted), and `asLabelOnlyKeywords` (`first_sets.go`) for an `AS_LABEL` keyword. It edits them until `TestKeywordsMatchKwlist` passes without the keyword's `kwlistGaps` entry, and removes the entry.

The oracle tests are the upgrade signal. **Do not** try to anticipate PG grammar changes without recording against the new image.

## PR review checklist

When reviewing a pg/parser PR, ask:

- Does any new file or function add a `case TOK_A, TOK_B, TOK_C:` cluster? If yes, is it a FIRST-set probe? If yes, does it route through `isXStart` or define a new `isXStart`?
- If the PR adds a new `isXStart`, is there a corresponding oracle test (or in-Go bidirectional test for ambiguous productions)?
- If the PR modifies `parseSimpleTypename`'s case list (or any other dispatch switch with a paired predicate), does the corresponding `xxxLeadTokens` slice change in the same commit?
- Does the PR update `renderTypeCandidate` or `renderExpression` if it adds a multi-word type or a continuation-requiring keyword?
- Does the PR's commit message describe the FIRST set being touched, or just say "fix parser bug"?

PRs that introduce hand-written multi-token clusters in probe positions without an `isXStart` indirection should be sent back for refactor — the whole point of the discipline is that the next reader doesn't have to remember it.

## File map (for quick navigation)

**FIRST-set core:**
- `first_sets.go` — all canonical FIRST-set slices and predicates
- `first_set_oracle_test.go` — the oracle's connection, candidate enumeration, probe driver, bidirectional assertion helper, and all FIRST-set tests
- `create_function_json_test.go` — JSON / DEC / NATIONAL CHARACTER / NCHAR regression test with AST-shape assertions

**Reference data:**
- `keywords.go` — the source-of-truth `Keywords []Keyword` table mapping keyword strings to token IDs and category, written by hand from `pg/testdata/kwlist.h`
- `tokens.go` — the omni-side token constants (IDENT, ICONST, etc.)
- `kwlist_test.go` — `TestKeywordsMatchKwlist`, which holds `keywords.go`, the keyword constants in `tokens.go` and `asLabelOnlyKeywords` to `pg/testdata/kwlist.h`
- `name.go` — `isColId`, `isColLabel`, `isTypeFunctionName` (category-level predicates that the FIRST-set predicates compose with)

**Migrated call sites (FIRST-set probes use `isXStart` here):**
- `create_function.go` — `parseFuncArg` uses `isFuncTypeStart` (canonical example)
- `create_table.go` — `parseTableElement` and `parseTypedTableElement` use `startsTableConstraint`
- `alter_table.go` — `parseAlterTableAdd` uses `startsTableConstraint`
- `parser.go` — `isCreateTableElement` delegates to `startsTableConstraint`
- `expr.go` — `parseAExprInfix`, `parseLikeExpr` and `parseIlikeExpr` use `isSubTypeStart` after a subquery_Op; `isSelectStart` and `isSelectStartToken` take WITH_LA
- `parser.go`, `utility.go`, `copy.go`, `publication.go` — a statement, EXPLAIN's, a PreparableStmt and a rule action start a with_clause on WITH or WITH_LA (`isWithClauseStart`); `skipOptWith` and `expectAnyWith` read opt_with and any_with through `isAnyWithStart`
- `select.go` — `parseSelectOptions` uses `isSelectLimitStart`; `parseOptTempTableName` uses `isOptTableQualifiedNameStart` and `isTempStart` through `keywordLeads`
- `parser.go` — `startsCreateAsTail` (CREATE TABLE vs CREATE TABLE ... AS) uses `isCreateStmtTailStart`
- `maintenance.go` — `parseOptVacuumRelationList` uses `isRelationExprStart`
- `copy.go` — `parsePreparableStmt` uses `isSelectStart`
- `publication.go` — `parseRuleActionStmt` uses `isSelectStart` with WITH preserved
- `expr.go` — `isAExprConstTypeCast` is a one-line wrapper around `isConstTypenameStart`; also defines `isSelectStart`

**Dispatch switches (lockstep with FIRST-set slices):**
- `type.go` — `parseSimpleTypename` and friends (the dispatch switch that `isSimpleTypenameStart` mirrors)

**Documentation:**
- `pg/parser/docs/first-set-audit.md` — the Phase 3.1 audit output (one-time snapshot; re-run if a future audit is needed)
- `docs/plans/2026-04-14-pg-first-sets.md` (in repo root) — original implementation plan with full rationale and grammar references

## Backtracking discipline

omni's pg parser is hand-written recursive descent. When a grammar position has local ambiguity that requires lookahead, the canonical approaches in pg/parser are:

1. **Peek-then-commit using `peekNext()`** (preferred when the lookahead is a single token AND the peek doesn't need to register completion candidates). Examples: `parseStmt`'s CREATE dispatch (`parseCreateDispatch`), `_LA` token reclassification in `advance()`, `parseFuncType`'s `%TYPE` SETOF heuristic.
2. **`snapshotTokenStream` + `restoreTokenStream`** from `backtrack.go` (when peek isn't enough — e.g. the speculative parse needs to walk multiple tokens before deciding, OR omni's collect-mode model needs the speculative `advance()` calls to populate completion candidates). Examples: `parseFuncArg` (the speculative consume of `param_name` is the only way collect mode gets type-name candidates after `f(x |`), `parseFuncType`'s `%TYPE` branch.
3. **`Token` struct snapshot + manual `nextBuf` push** (when the speculative parse only consumes 1 token and rolling back via `nextBuf` push is more compact). Example: `parseCreateStmt`'s CTAS detection at `parser.go:894-918`.

**Choosing between (1) and (2)**: ask whether the speculative parse needs to populate completion candidates as a side effect. If yes, use (2). omni's collect mode treats `advance()` as the place that registers candidates for "what comes after this position", so a peek-only path skips that registration. The `parseFuncArg` history is the canonical example: a peek-then-commit rewrite (commit `3f644aa`) regressed IDE completion at `CREATE FUNCTION f(x |` from 353 candidates to 1, and was reverted to snapshot/restore in commit `efb0ff1`.

**Forbidden:** synthesizing a "rolled back" token by hand with a hardcoded `Type` field. Two prior bugs were caused by this anti-pattern (the deleted `pushBack(string)` in `create_function.go` and the partial state save in `parseFuncType`'s speculative branch). If you need to roll back, use `snapshotTokenStream` / `restoreTokenStream` — never reconstruct a token from a string.

The `tokenStreamState` snapshot covers cur, prev, nextBuf, hasNext, and the lexer's token-boundary state (Err, pos, start, state). It does **not** cover mid-token lexer state (literalbuf, dolqstart, utf16FirstPart, xcdepth, stateBeforeStrStop) or completion-mode state. If a future caller needs to roll back from inside a string literal or dollar-quoted block, extend `tokenStreamState` carefully and update its doc comment.

## Known limitations / follow-ups

### `%TYPE` references are not resolved by the catalog

omni's catalog has no PctType handler. `RETURNS schema.tab.col%TYPE` parses correctly into `TypeName{PctType: true, Names: [schema, tab, col]}`, but resolution falls through `typeNameParts` (which produces `(schema=tab, name=col)`) and fails as `type "tab.col" does not exist`. Full PctType resolution would require a separate "look up the type of column X in table Y" code path. Not currently a client request.
