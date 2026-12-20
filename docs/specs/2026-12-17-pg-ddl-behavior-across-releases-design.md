# PostgreSQL DDL behavior across releases

Status: revision 6, 2026-12-20. Steps 0 to 2 are built (§10). Every batch of §9 is recorded on PostgreSQL 12 to 18, and on every release every in-scope (entry group, site) pair is covered, guarded or waived. Open: holding omni to the answers (D4), and the gaps listed in §10.

This document says what the corpus is and how it works. [The record](2026-12-17-pg-ddl-behavior-across-releases-record.md) says how it got here: the prototype, the draft operation table, both reviews, what each batch and recording found, and what PostgreSQL turned out to do. Counts here are measured. Where a count differs by release, PostgreSQL 18.7's is given, and the record has every release's.

## 1. Summary

**For every DDL operation PostgreSQL has, record on each release Bytebase supports, 12 through 18, what one statement does to the system catalogs, or how the release refuses it. The cases come from PostgreSQL's source: a success case for each operation, and a case for each check the operation makes.**

```text
PostgreSQL source, per release ──▶ operations × preconditions ──┐
PostgreSQL regression suite ─────▶ examples ────────────────────┤
                                                                ▼
fixture + hand-written cases ──▶ generator ──▶ cases ──▶ PostgreSQL 12 … 18 ──▶ catalog changes + the error's site ──▶ answers
                                                         each case on its own
                                                         copy of the fixture
                                                                                  │
              twice · intent · syntax · coverage · inventory · forms · fixture · shared catalogs · cases · edits (§7)
```

No omni code records an answer or judges one. PostgreSQL itself names each error's source function and prints each statement's parse tree; omni's parser only helps find regression examples (§3.1). How omni is held to the answers comes after (D4).

| Term | Meaning |
| --- | --- |
| Operation | What PostgreSQL dispatches a DDL statement to: a statement type and its sub-kind, such as the `DROP COLUMN` subcommand of ALTER TABLE, under the keyword that starts it (§3.2) |
| Site | One place in the source that raises an error, named by its function, its message format and, where a function raises the same format more than once, an ordinal (§3.1) |
| Precondition | A check an operation makes before it changes anything. Each is a site |
| Entry | A function a dispatch arm calls for an operation, such as `ATExecDropColumn` |
| Entry group | The operations that call the same set of entries. Coverage is counted per entry group and site (§3.4) |
| Fixture | The database every case starts from (§4) |
| Clone | A copy of the fixture database that one case runs on and then drops (§6.1) |
| Case | A statement, with what it is meant to show (§5) |
| Mutation | A case the generator derives from a success case by breaking one shared precondition (§5.3) |
| Answer | What the release did: refused, with the error and the site that raised it, or which catalog rows it added, removed or changed (§6) |
| Pin | The exact release an answer comes from, one per major release, as `pg/testdata/pins.tsv` names them |
| Trial | A run of chosen cases on warm servers of 12 and 18 that writes nothing (§6.3) |

**What this does not claim:**
- **Permissions.** Every case runs as a superuser. Ownership, grants and default privileges come later (D2).
- **Session state.** Open cursors, pending trigger events, an enclosing transaction block and other sessions' temporary tables are not in the catalog, and Bytebase never simulates them.
- **Data.** Checks that depend on rows in user tables are waived: `contains null values`, `is violated by some row`. Omni's catalog has no rows to consult.
- **Cluster objects.** Roles, databases, tablespaces, subscriptions and event triggers come later (D1).
- **That the preconditions are complete.** They are read from the source through a call graph that over-reaches and stops at dynamic dispatch (§3.5, Appendix A). The coverage check proves that every listed site has a case, not that the list holds every site.
- **Patch releases other than the pin.** A patch release can add grammar, as 15.9 and 16.5 added `LOGGED` and `UNLOGGED` to sequence options. It can add checks too. The pinned patches of 14 to 18 refuse some changes to a table whose row type an expression index or a partition key uses (`report_type_used_in_expr`), which earlier patches of those majors allowed.
- **What depends on the OIDs a server hands out.** A rewrite names its transient table `pg_temp_` and the table's OID (`make_new_heap`). So a user table of that name in the same schema makes the rewrite fail, on one server and not on the next. The determinism check (§6.6) would catch such an answer, and the site is waived as out of scope (§3.5).

## 2. Why the current judge is not enough

`pg/catalog/testdata/simulate.tsv` and its `pg18`, `queries` and `programs` suites hold 28,695 rows: what PostgreSQL 17 and 18 did with each statement on the fixtures it runs on, 21 in all. The statements come from the grammar, the shortest one for each alternative with every name written `a`.

The judge of a success is omni's own code. The test reads the engine's schema back as DDL (`simulationFormsQuery`) and loads that DDL into omni's catalog. It then compares the result with omni's through omni's `Diff`, after clearing what the DDL does not write (`forgetUnreadNotNullAttributes`). So:
- **A bug shared by `Exec` and the loader cancels out.** Omni misreads the engine's DDL the way it misapplies the statement, and the row agrees.
- **What the forms do not write is never compared.** A PostgreSQL 18 NOT NULL constraint's `NO INHERIT` and its validity are cleared before the comparison for this reason.
- **The statements cover the grammar, not the checks.** An alternative runs once per fixture, so whether omni refuses a statement for the engine's reason is tested only where some fixture happens to break a precondition.

This design keeps what works (pins, recording, replay) and changes three things:
- what a case is: a precondition, not a grammar alternative;
- what judges a success: catalog rows, not omni's `Diff`;
- how many releases answer: seven, not two.

## 3. Operations and preconditions

### 3.1 Where they come from

All three sources are read at each pin's source tag, by `pg/internal/pgsource`, into `pg/testdata/ddl/REL_<tag>/`:

| Source | Gives | PostgreSQL 18.7 |
| --- | --- | --- |
| Error sites in `src/backend`, `.c` and `.y` files | Each check: file, function, SQLSTATE, message format (`sites.tsv`) | 3,422 in the DDL code and the inventory's other files, below |
| The dispatch switches (`ProcessUtilitySlow`, `standard_ProcessUtility`, `ATPrepCmd`, `ATExecCmd`, `ExecDropStmt`, `ExecRenameStmt`, `ExecAlterObjectSchemaStmt`, `ExecAlterOwnerStmt`), the grammar's alternatives, and a call graph from the dispatch arms | Each operation, its entries, and the sites it can reach with their call depth (`operations.tsv`, `groups.tsv`, `reach.tsv`) | 533 operations, the keyword operations of §3.2 included |
| The regression suite (`src/test/regress`), each statement paired with the first `ERROR` its expected output shows | Examples the engine has checked of an operation refused for a reason | 16,875 DDL statements, 2,181 of them refused; all but 80 refusals match a site |

The regression examples are indexed by parsing each statement with omni's parser, which drops the statements it cannot parse (547 of 51,208). That only decides which examples are found, never an answer.

**What a site is.** The sites include:
- every `ereport(ERROR, …)`;
- every `ereport(elevel, …)` whose level can be `ERROR`. `RangeVarGetRelidExtended` raises `relation "%s" does not exist` this way;
- the sites in `gram.y` that are not syntax errors. Most raise through `ereport`, such as `%s constraints cannot be marked NOT VALID`. A few go through `parser_yyerror`, the routine syntax errors use: `duplicate trigger events specified` (gram.y:6087);
- one site for each entry of the message tables PostgreSQL chooses from at run time: `DropErrorMsgNonExistent`, `DropErrorMsgWrongType`, `aclcheck_error`'s;
- the checks of an input that DDL reaches outside the DDL directories (`commands`, `catalog`, `parser/parse_utilcmd.c`, `rewrite`, `partitioning`, `tcop/utility.c`). These are expression analysis (`parse_agg.c`, `parse_expr.c`, `parse_func.c`, `parse_coerce.c`, `parse_oper.c`), type names (`parse_type.c`), column and relation references (`parse_relation.c`), opening a table (`table.c`) or, from 17, a sequence (`sequence.c`), and storage options (`reloptions.c`). Expression analysis picks a message for each kind of expression and raises it with `errmsg_internal("%s", err)` (parse_agg.c:488–599), so each message it can pick is a site of its own;
- the input checks of some functions in files that are otherwise out of the corpus (`ddlFunctions` in `pg/internal/pgsource/sites.go`). The rest of those files is privilege checks, index access and caches:
  - `acl.c`'s role lookups (`get_role_oid`, `get_rolespec_oid` and the rest), which `OWNER TO` and every statement that names a role go through;
  - `indexam.c`'s `index_opclass_options`, which checks an operator class's options (13+);
  - `amapi.c`'s `GetIndexAmRoutine` and `GetIndexAmRoutineByAmId`, which check an index access method's handler;
  - `foreign.c`'s lookups of a foreign data wrapper or a server by name;
  - `lsyscache.c`'s lookups of a cast by its types, and of a publication or a subscription by name, on the releases that keep them there;
  - `tupdesc.c`'s `BuildDescForRelation`, which checks a new relation's columns;
  - `analyze.c`'s `transformCreateTableAsStmt`.

**The answers check the list.** The files and functions above were chosen by reading the code and the regression suite, and every batch found some the reading missed. Every answer names its site, so a site outside the list shows up as soon as a case reaches it. That fails the inventory check (§7) until the site is accounted for:
- **An input check** brings its file, or its function, into the list.
- **A check of rows** stays out, listed in `outside.tsv` with the `data` reason. These are a domain's check on stored values (`heap_datum_version_mismatch_error`), a unique index built over duplicates (`comparetup_index_btree`, `comparetup_index_btree_tiebreak`) and a foreign key re-checked after a rewrite (`ri_ReportViolation`). A case that writes rows in its setup reaches them. An entry that no answer shows fails the check, as a stale waiver does.
- **A catalog's unique index** stays out too, with the `catalog-key` reason. Some input PostgreSQL never checks itself: an enum's label given twice, two text search objects of one name, or on 18 a constraint name a CHECK and a NOT NULL share. It reaches the catalog's unique index and fails there (`_bt_check_unique`, 23505). Indexing code is no DDL code, and its file would bring in every index access check, so the site is listed rather than the file.

**An answer names its site.** PostgreSQL sends the function, file and line of every error it raises: psql's `LOCATION:` line, pgx's `PgError.Routine`, `File` and `Line`. The message never identifies a site: 1,695 of 18.7's 3,422 sites share their message format with another, and `column "%s" of relation "%s" does not exist` alone has 33. The function does, mostly. 223 (function, format) groups still hold 548 sites: `DefineCollation` raises `parameter "%s" must be specified` at collationcmds.c:253 and :278, and `ATExecAttachPartitionIdx` raises one message at five sites that differ only in their detail.

So a site's name is its function, its format and, inside such a group, an ordinal: `ATExecAttachPartitionIdx#3` is the third site in that function with that format, in source order. The recorder resolves the line PostgreSQL sends against the pin's source, which it has, and writes the name. The line itself is never written, since it moves with every patch release.

### 3.2 Operations

An operation is what the dispatch tells apart:
- **An ALTER subcommand under its keyword.** `ALTER VIEW … ALTER COLUMN … SET DEFAULT` and `ALTER TABLE … ALTER COLUMN … SET DEFAULT` are two operations. Each keyword reaches its own set of subcommands in the grammar: partition commands exist only under `ALTER TABLE`, and `ALTER SEQUENCE … RENAME COLUMN` is a syntax error. The keyword also decides the first check: `RangeVarCallbackForAlterRelation` refuses a relation of another kind (`"%s" is not a view`, tablecmds.c:20404) before any subcommand runs. The keywords are `TABLE`, `VIEW`, `INDEX`, `SEQUENCE`, `MATERIALIZED VIEW`, `FOREIGN TABLE`, and `TYPE` for a composite type's `ADD`, `DROP`, `ALTER` and `RENAME ATTRIBUTE` (gram.y:3265). The grammar's alternatives give every (keyword, subcommand) pair it accepts.
- **DROP, RENAME, SET SCHEMA and OWNER TO, for each object type,** where the dispatch has an arm per type. Where it has one arm for many types (`RemoveObjects`, `CommentObject`, `ExecuteGrantStmt`), the types stay one operation, and the kind mutation varies the type.
- **Every other statement type,** with `DefineStmt` split by kind: aggregate, operator, collation, base type, and the text search objects.

PostgreSQL makes up ALTER TABLE subcommands of its own while it transforms the ones a user wrote, such as `AT_AddIndex`, the `AT_ReAdd*` subcommands and `AT_CookedColumnDefault`. These are not operations. A site they reach counts for each user operation that makes them: `AT_ReAdd*` for `ALTER COLUMN TYPE`, and on 17 and 18 also for `ALTER COLUMN SET EXPRESSION` (tablecmds.c:9293). Which subcommands exist, and which user operations make them, is read from each release's own source: `AT_CheckNotNull`, for one, exists on 12 to 17 and not on 18.

The transform also builds whole statements and runs them through the utility dispatch. On 18.7:
- an identity column gets its sequence through a `CREATE SEQUENCE` and an `ALTER SEQUENCE … OWNED BY` (`generateSerialSequence`, parse_utilcmd.c:516–577);
- `ALTER COLUMN … SET` an identity option becomes an `ALTER SEQUENCE` (parse_utilcmd.c:3689);
- CREATE TABLE's indexes, foreign keys and the statistics `LIKE` copies run the same way.

ALTER TABLE runs these statements through `ProcessUtilityForAlterTable` (tablecmds.c:5777 and 6149) from 13 on, and through `ProcessUtilitySlow`'s loop on 12 (utility.c:1184). CREATE TABLE runs them through that loop on every release.

They are internal statements, and count like internal subcommands: the operation of each one is credited to every user operation that builds it. Identity columns need this. CREATE SEQUENCE checks its options in `init_params`, and ADD COLUMN, ADD IDENTITY and SET an identity option reach those checks only through the statements they build: `ADD GENERATED ALWAYS AS IDENTITY (INCREMENT 0)` is refused there. CREATE TABLE reaches most of its index and foreign key checks the same way.

How the table reads them (`pg/internal/pgsource/statements.go`; `statements` in `operations.tsv`):
- A statement is a node of a statement type that a transform makes (`makeNode`, or a call of a function that returns one) and appends to a list the dispatcher runs: `cxt.blist` before the command, `cxt.alist` after it, or the list a function returns when `ProcessUtilitySlow` runs that list (`transformCreateStmt`, `expandTableLikeClause`).
- An `ALTER TABLE` statement resolves to the subcommands it carries, under the relation kind it names (`ALTER FOREIGN TABLE … ALTER COLUMN … OPTIONS` for ADD COLUMN's `OPTIONS`); any other to its operation by node.
- `transformAlterTableStmt` reads back what lands in `cxt.alist` between two resets and turns it into subcommands (ADD COLUMN's index and foreign key). That range is not a statement list, and the subcommands are counted as such.
- A list concatenated into another (`list_concat`) is not followed. On 12 and 13 that leaves out the statistics `LIKE … INCLUDING STATISTICS` copies.
- A statement's operation counts as the builder's at one call deeper than where it is built, with the statements it builds in turn.

On 18.7, ADD COLUMN and ADD IDENTITY credit `CREATE SEQUENCE` and `ALTER SEQUENCE`; SET an identity option and ALTER COLUMN TYPE credit `ALTER SEQUENCE`; CREATE TABLE credits index, constraint, comment, sequence and statistics statements. `CREATE SEQUENCE` builds its relation through `DefineRelation`, most of which checks what only CREATE TABLE's grammar sets. Guards that name statement nodes (§3.5) keep those checks out of the groups that build a sequence.

CREATE TABLE is one operation, since one function, `DefineRelation`, handles all its forms. Each form (`PARTITION OF`, `INHERITS`, `OF` a type, `LIKE`) still needs a success case, and the form check asks for it (§7).

### 3.3 Scope

Objects inside a database (D1). Roles, databases, tablespaces, subscriptions, event triggers, `GRANT`, `REVOKE`, default privileges and security labels are out. OWNER TO is in, since an object's owner is part of its state, and the roles it needs exist only for it (§4).

On 18.7, 473 of the 533 operations are in scope. The rest are cluster objects (30), statements that are not DDL (27), privileges (2) and security labels (1). On 12.22, 445 of 504 are.

### 3.4 Coverage: entry group and site

A site counts as covered once for each entry group that reaches it, not once in all.

PostgreSQL shares code that omni does not. `column "%s" has pseudo-type %s` is one site, in `CheckAttributeType` (`heap.c`). CREATE TABLE, ADD COLUMN, ALTER COLUMN TYPE, CREATE VIEW and CREATE INDEX all reach it. Omni checks it only for views: it takes `CREATE TABLE t1 (a anyelement)` and `ALTER TABLE t2 ADD COLUMN b anyelement`, which PostgreSQL 18 refuses with 42P16. One case per site would leave that gap open.

**Why entry groups.** An answer names the function that raised the error, not the entry the case came through. Most operations have more than one entry: DROP COLUMN has `ATSimplePermissions`, `ATPrepDropColumn` and `ATExecDropColumn`. So an answer can only be credited to the operation it ran, and through it to the operation's entry group. Operations that run the same entries share a group, so a keyword variant or object type that runs the same code is not asked twice, while a site shared by different code is asked once per caller.

**Every depth counts, and nothing falls back.** Bytebase answers for each statement it runs, not for each error PostgreSQL has, so every error a statement can raise is that statement's to cover: CREATE TABLE's own, all of them, whether another operation covers the same site or not. A depth limit would drop real checks. `cannot use generated column "%s" in column generation expression` (`check_nested_generated_walker`) is four calls from CREATE TABLE, ADD COLUMN and SET EXPRESSION; under a limit of two, no operation would ask for it.

**Shared functions.** A few functions check what they are given the same way, whichever statement calls them:
- expression analysis (`transformExpr`) checks an expression;
- index build (`DefineIndex`) builds an index, whether CREATE INDEX, a constraint or a rebuild asked for it;
- sequence options (`init_params`) check sequence options, whether CREATE SEQUENCE, ALTER SEQUENCE or an identity column wrote them.

Asked per group, each would add the same few hundred pairs to every group that calls it. So the walk stops at a shared function, and its sites form a shared group, `@` and the function's name (`@transformExpr`):
- A group that calls a shared function has one pair for it. Any of its answers that shows a site of the shared group covers that pair.
- The answers of every case cover the shared group itself.
- A site that runs only for some callers stays with each such caller. For expression analysis these are the sites that depend on the kind of expression: a subquery or an aggregate where the kind forbids it, or a system column in a check constraint.

What a caller brings to a shared function is not shared. An index over a column whose type ALTER COLUMN TYPE changes is a case of ALTER COLUMN TYPE, written by hand; the table does not ask for it.

**Size.** On 18.7, 127 entry groups reach 12,724 pairs after guards. Answers show 3,658 of them and waivers take 9,066, 71%; none is left. On 12.22, 121 groups reach 9,750 pairs, and waivers take 67%. Most waiver rows are patterns over groups (§3.5), so 1,354 rows do this. Mutations cover most shared pairs without hand-writing (§5.3). The reach's noise, not the cases, is most of a batch's work, and §9 turns a reason that repeats across groups into a guard.

### 3.5 Reach

The call graph joins functions by name and does not see the conditions a call runs under, so it lists sites an operation cannot reach, more of them the deeper it goes. Depth does not separate them from real checks: the generated-column check above is four calls deep, and `reportDependentObjects`, which every DROP reaches, is at 5 to 11. So depth filters nothing. Two things remove the noise instead.

**Guards.** A guard says that a call runs only under a condition, and which operations never meet it (`pg/testdata/ddl/guards.tsv`). On 18.7, DROP COLUMN reaches `schema "%s" already exists` (`NamespaceCreate`) five calls deep: `ATRewriteTables` → `make_new_heap` → `LookupCreationNamespace("pg_temp")` → `InitTempTableNamespace` → `NamespaceCreate`. `ATRewriteTables` builds a new heap only when a subcommand asked for a rewrite (`tab->rewrite > 0`, tablecmds.c:5921), which DROP COLUMN never does. One guard, "`ATRewriteTables` calls `make_new_heap` only for a rewrite", removes that subtree from every ALTER TABLE operation that does not rewrite. Each guard cites the line of its condition.

A guard can also say which statements meet it by their node. Some shared code tests a field that only some statements' grammar sets: `DefineRelation` makes a partition only when a CreateStmt has `partbound` (`node:CreateStmt|CreateForeignTableStmt`), which the CreateStmt `DefineSequence` builds never holds. Other code checks what a statement builds itself from fixed values: `DefineSequence`'s three columns pass every check `MergeAttributes` makes (`node:!CreateSeqStmt`, every node but that one).

Where the condition shows in an answer, the check reads it. An answer marks a relation `rewritten` when its `relfilenode` changes (§6.2), so a case that rewrites a table, under an operation the guard exempts, fails the check. The check reads tables and not sequences. `ALTER SEQUENCE … RESTART` also gives the sequence a new `relfilenode`, and an identity option set through ALTER TABLE runs it. That is not `ATRewriteTables`.

**Waivers.** What guards leave is waived per (entry group, site), with a reason (§7), on the releases it names (`13+`), since what a group reaches changes with the release. A waiver may take:
- a single site, by its name with its ordinal (`coerce_record_to_complex#2`);
- every site of a function, by the function's name alone;
- a site whose message is no literal, alone, by the format `~^$`;
- a pattern of group names: `~ AT_(AddColumn|AlterColumnType)$`;
- every site whose format matches a pattern. The pattern can be limited to `elog(ERROR, …)` sites, which are PostgreSQL's checks of its own work: `cache lookup failed for …`, `unrecognized node type`.

A check that only a damaged catalog trips, such as `elog(ERROR, "invalid range bound datum")` (partbounds.c:3456, a NULL bound in `pg_class.relpartbound`), is waived as internal, for every group at once.

**A waiver is a claim, and the answers test it.** A waived pair that an answer of its group shows fails the check (§7). On 12, legal statements reach two `elog` checks that 13 on cannot, and one of them had been waived as a damaged catalog until a case reached it (the record has both). So the rules for internal and unreachable waivers:
- The note says why the site can't be reached: the path never taken, or the check that runs first.
- Where a plain state might reach the site, a case tries it on the oldest and the newest release before the waiver is written.
- A waiver states a pair, not a path. Coverage credits a case's own group for any path to the site, so "unreachable" means that no input the statement takes gets there: not its own call, and not an expression, a function the expression calls, or an index the statement builds or rebuilds.
- The `elog` patterns leave out what a case has reached: the pattern for `unexpected …` stops short of `unexpected object depending`.

The table keeps every pair at every depth, so a guard or a waiver is the only way a pair leaves coverage, and each says why.

**Switches on an object's class.** The walk stops at a function that dispatches on a kind (Appendix A). A switch on an object's class (`getObjectClass`, a `classId` compared with `RelationRelationId` and the like) is not always one. ALTER COLUMN TYPE switches on the class of each object that depends on the column (`ATExecAlterColumnType` on 12 to 16, `RememberAllDependentForRebuilding` from 17), and its arms raise `cannot alter type of a column used by a function or procedure` (14+) and `… publication WHERE clause` (15+). From 14, `check_composite_type_dependency` switches the same way before it reports a row type's users. So the walk tells three kinds of class switch apart:
- **Dispatchers** run code for an object they are handed and decide nothing about the statement: `doDeletion`, `getObjectDescription`, `getObjectIdentityParts`, `shdepReassignOwned` and the like. No arm is followed. What they reach belongs to the operation that handles that kind of object.
- **Switches on the statement's own object** (`report_name_conflict`, `report_namespace_conflict`, `shdepLockAndCheckObject`) follow the arms of the classes the operation's object type maps to, or every arm when it names none.
- **Every other class switch** follows every arm. The class it switches on comes from the catalog (what depends on a column), not from the statement.

## 4. Fixture

One database, `fx`, the same on every release, built by a superuser and owned by `fx_owner`. Two more roles, `owner_a` and `owner_b`, exist only to own objects in OWNER TO cases. The recorder creates the three on each server before the fixture. No case creates a role: the shared-catalog check would fail it (§7).
- **One schema per family:** relations, types, routines and so on. Many checks are about dependencies across families, such as a column of a type or a default that calls a function, so the families share a database. Each family's objects are built by a file of its own (`fixture/NN-<family>.sql`), run in a fixed order, so batches that add objects in parallel do not edit one file.
- **One purpose per object.** A small table for each state, never one table carrying every feature. A statement that rewrites a table would otherwise report every index and constraint on it.
- **One purpose per schema, too, for operations on a whole schema.** `DROP SCHEMA … CASCADE`, `ALTER SCHEMA … RENAME` and the name-resolution mutations each get a small schema of their own. Otherwise their answers grow with every object the family schemas gain.
- **Dependents only on dedicated objects.** A view on a column belongs to the object kept for "a column a view uses". The generic "something depends on it" is built by the case (§5.3).
- **A file's objects depend only on its own.** A fixture object that depends on another file's object changes that object's cases: a column of another file's composite type makes every `ALTER TYPE` case on that type fail, since a type a column uses cannot be altered. A file that needs such a state builds both objects.
- **Names say whose they are.** A fixture object carries its file's prefix (`rel.t_cp_list`), and an object a setup creates is named for its case (`rel.t_fk_logged_source`). The driver checks every name a setup creates against every fixture file (§9).
- **Objects a database holds once,** such as an extension, are made by one file. A case that needs one that another file owns creates it in its setup.
- **Collision targets are dedicated too.** For each kind there is one object the collision mutation names, so its choice stays the same as the fixture grows.
- **Append-only.** Objects are added; existing ones never change. Adding a dependent to an existing object would still change its answers, so the fixture check reruns every case and fails if an existing answer changes (§7).
- **Shared names.** The representatives of each kind (`t_plain`, `v_plain`, `mv_plain`, `ft_plain`, `t_partitioned`, `t_typed` and the rest) have the same columns, `a` and `b`. Where a kind allows it, they also have the same child objects, such as a check constraint `ck_a` and a trigger `trg_a`. A mutation that swaps the relation keeps the child's name, and the release answers whatever that makes.
- **Nothing at the database level.** A clone copies the database's contents but not its settings (`ALTER DATABASE … SET`, kept in the shared `pg_db_role_setting`) and not its owner. So the fixture sets none, the recorder sets each session's settings when it connects, and every clone is created with `fx`'s owner. That matters for `public` from 15 on, which `pg_database_owner` owns.
- **Release files.** The base fixture uses only what every pinned release accepts. Postfix operators are an example of what it must not use: 12 and 13 take them, and 14 on refuse them. What a later release adds goes in a file for that release (`34-storage.pg15.sql`, `31-constraints.pg18.sql`), run on it and after, following the file of the same name.
- **Names say the state:** `t_plain`, `t_inh_child`, `t_partitioned`, `v_plain`, `seq_plain`.

The objects come from the preconditions. Each specific site names a state its target must be in. DROP COLUMN's six:

| Precondition | State | Objects |
| --- | --- | --- |
| `cannot drop column from typed table` | A table of a composite type | A composite type, and `t_typed OF` it |
| `cannot drop system column "%s"` | None | `ctid` |
| `cannot drop inherited column "%s"` | An inheritance child | `t_inh_parent`, `t_inh_child` |
| `cannot drop column "%s" because it is part of the partition key of relation "%s"` | A partitioned table | `t_partitioned` and one partition |
| `cannot drop column from only the partitioned table when partitions exist` | A partitioned table with a partition | The same |
| `column "%s" of relation "%s" does not exist` | None | A mutation |

Size: 34 files. The objects list the generator reads (`objects/pg<N>.tsv`) holds 716 objects on 12 and 776 on 18.

## 5. Cases

### 5.1 The file

One file per family (`cases/<family>.tsv`), one case per row:

| Column | Holds |
| --- | --- |
| `id` | A stable name, never reused. Answers are keyed by it |
| `op` | The operation (§3.2) |
| `intent` | `success`, `skip` (succeeds and changes nothing, as `IF NOT EXISTS` on an existing object does), or the site the case means to hit: a message format, prefixed with its function where the format is not unique (`ATExecDropColumn: …`). It may differ by release (§8.1) |
| `releases` | Where the case runs: `12+` (the default), `15+`, `12-17` |
| `setup` | Statements run first. Often empty |
| `statement` | The template (§5.2) |

Four of DROP COLUMN's cases, with `op` and `releases` left out:

```text
at.drop_column            success                                    ALTER TABLE [IF EXISTS] [ONLY] {rel.t_plain} DROP COLUMN [IF EXISTS] {rel.t_plain.b} [CASCADE]
at.drop_column.typed      cannot drop column from typed table        ALTER TABLE {rel.t_typed} DROP COLUMN {rel.t_typed.b}
at.drop_column.inherited  cannot drop inherited column "%s"          ALTER TABLE {rel.t_inh_child} DROP COLUMN {rel.t_inh_child.b}
at.drop_column.partkey    cannot drop column "%s" because it is part of the partition key of relation "%s"    ALTER TABLE {rel.t_partitioned} DROP COLUMN {rel.t_partitioned.k}
```

The file holds no expected answers. The engine's answers are recorded beside it (§6). `pg/catalog/testdata/exec/README.md` is the writer's guide to the files.

**One operation per case.** An ALTER TABLE with two subcommands runs two operations, and coverage credits its answer to the one operation its `op` names. PostgreSQL does not run subcommands in the order written. It runs them in passes:
- ADD COLUMN's `CHECK`, `NOT NULL` and foreign key become `AT_AddConstraint` in a later pass;
- ALTER COLUMN TYPE drops the objects it rebuilds at the end of its pass, and re-adds them in passes after it.

So a case written to fail its second subcommand can fail in the first one's later pass instead, and its answer would be credited to the wrong operation.

The rules:
- A case writes one subcommand.
- A case about how subcommands interact names the operation of each subcommand in `op`, joined by ` + ` (`AlterTable TABLE AT_DropColumn + AlterTable TABLE AT_AlterColumnType`). It keeps its intent. Coverage credits the site it shows to the one operation named whose entry group reaches the site, and to none when more than one does: only then could the answer have come from another subcommand. A site that only an interaction reaches, such as `cannot alter type of column "%s" twice`, is still asked of its operation.
- From 16, the statement's tree shows how many subcommands it has (§7). A case whose subcommands are more than one and not as many as the operations its `op` names fails the check.

A few cases break two preconditions at once, written by hand where the order the engine checks them in is worth pinning. The generator never combines mutations: most combinations ask nothing, since a check behind a missing object never runs.

### 5.2 Templates

Text outside a marker is written as it stands. Only what the generator may vary is marked.

**Object markers:**

| Marker | Writes | The generator |
| --- | --- | --- |
| `{rel.t_plain}` | `rel.t_plain`: a top-level object, qualified | Swaps it |
| `{srv_plain}` | `srv_plain`: a schema, or an object of a kind that has none (extension, foreign data wrapper, server, publication, language, access method, event trigger) | Swaps it; its missing case has no schema to miss, and it takes no name resolution |
| `{rel.t_plain.b}` | `b`: a column, constraint, trigger, rule or policy, by its name alone | Swaps it |
| `{fn.f_plain:sig}` | `fn.f_plain(integer)`, the signature read from the fixture. After `AGGREGATE`, a routine of no arguments is written `(*)`, since the grammar refuses `()` there | Swaps it |
| `{new.column:a2}` | `a2`, a name the statement creates, and the kind of object it names (`column`, `index`, …), which says what it collides with | Collides it, lengthens it |

Operators, operator classes and families, casts, transforms and user mappings have no marker (§10). Their missing and collision cases are written by hand.

**Value markers,** for the inputs that shared helpers check:

| Marker | Writes | The generator |
| --- | --- | --- |
| `{type:int}` | A type | Swaps it for a missing type, a pseudo-type, a shell type, a domain, an array, a type of a later release |
| `{expr:a > 0}` | An expression | Swaps it for a subquery, an aggregate, a window function, a set-returning function, a volatile function, a column reference, a parameter |
| `{opts:fillfactor=70}` | A storage option list | Swaps it for an unknown option, a value out of range, an option of another kind |
| `{coll:"C"}` | A collation | Swaps it for a missing collation and a nondeterministic one |

Value markers are how most expression and storage-option sites get their cases. Since those sites are in the inventory (§3.1), the coverage check asks for them, and a template that leaves a value unmarked leaves its sites uncovered.

A success case written without markers is fixed text: it has no mutations. `CREATE INDEX ON t (a)` after setup has taken the name the server would pick is such a case. Text in braces reads as a marker, so an array literal is written `'{"a"}'` or `ARRAY['a']`, not `'{a}'`.

**Clause markers:** `[IF EXISTS]`, `[IF NOT EXISTS]`, `[OR REPLACE]`, `[CASCADE]` and `[ONLY]` write nothing in the success case. A mutation turns on the one it serves.

The rules:
- **A marker's type is read from the fixture.** The template doesn't declare it.
- **What a clause guards is the engine's answer, not the generator's assumption.** The missing mutation makes one object missing and runs the statement with and without each `IF EXISTS` marker in the template. The engine then says what the clause covers: `DROP TRIGGER IF EXISTS trg_a ON` a missing table skips with a notice, and `ALTER TABLE` a missing table `DROP COLUMN IF EXISTS b` raises 42P01, on 12 and on 18.
- **Generation fails** on a reference the fixture doesn't hold, so a typo never becomes a missing-object case; on a path that names two kinds of child; and on a `{new.…:}` name the fixture already holds.
- **Clauses that choose a form are written out,** in success cases of their own: `CONCURRENTLY`, `RESTRICT`, `USING` and the like.

### 5.3 Mutations

From each success case, the generator derives one case for each shared precondition a marker lets it break. It runs for each release in the case's range, against that release's fixture.

**Object mutations:**

| Mutation | Applies to | Derived cases |
| --- | --- | --- |
| Missing | Each object marker | The object missing; its schema missing (3F000, not 42P01); each with and without each `[IF EXISTS]` |
| Kind | Each object marker | Each other representative of its family; for a parent, with and without `[ONLY]`. Under a keyword operation this asks the keyword's check: `ALTER VIEW` on a table |
| Dependent | Each object marker | One for each dependent its type has; with and without `[CASCADE]` |
| System | Each object marker | A built-in of its family |
| Collision | Each `{new.…:}` | The dedicated object of the same kind (§4); one of another kind in the same namespace; the object's own name. Each with and without `[IF NOT EXISTS]` and `[OR REPLACE]` |
| Name resolution | Each object marker | Written unqualified, with `search_path` set in setup: found; not found; shadowed by an object of the same name earlier in the path; shadowed by `pg_catalog` |
| Long name | Each `{new.…:}` | A name over 63 bytes; two long names equal once truncated |
| Clauses on | A template with `[IF EXISTS]`, `[IF NOT EXISTS]` or `[CASCADE]` | The success case with every one of them turned on and its objects present. It is the only case that sets the forms those clauses write (§7) |

**Value mutations:** the swaps in §5.2, one case each.

The kind families:

| Family | Representatives |
| --- | --- |
| Relation | Table, partitioned table, partition, inheritance parent, inheritance child, typed table, view, materialized view, sequence, index, partitioned index, foreign table, composite type |
| Type | Composite, enum, domain, range, multirange (14+), base, a table's row type |
| Routine | Function, procedure, aggregate, window function |

An object in two families, such as a composite type, is swapped across both. A constraint family (check, foreign key, primary key, unique, exclusion, not null, constraint trigger), the families of batch 7, and triggers, rules and policies as children have no representatives yet (§10).

The dependents:

| Object | Dependents |
| --- | --- |
| Column | A view, an index, a check constraint, a generated column, a statistics object, a foreign key, a policy, an owned sequence, a trigger's `WHEN` |
| Table, view | A view, an inheritance child, a foreign key, a publication, a trigger |
| Type | A table column, a domain, a function's argument |
| Function | A view, a view over it as a window function, a column default, a policy |

An object has several, because dependency types behave differently. A view blocks a drop; an index goes with it. That difference is what the catalog has to model. A sequence's dependents (a column default, an owned-by column) and a key's (a foreign key) are not built yet (§10).

The system built-ins are `pg_catalog.pg_class` with `ctid` for a column, `int4`, `now()`, and the schemas `pg_catalog` and `public`. A superuser can drop `public` and rename `now()`, and those are answers too. A system mutation that would rename `pg_catalog` is not generated: the readout cannot run after it.

**A mutation is a question, not an expected refusal.**
- **Unexpected successes are answers.** For historical reasons `ALTER TABLE` can rename a view, as ALTER VIEW's documentation notes, so the kind mutation of a rename succeeds there. `ALTER TABLE … RENAME COLUMN` succeeds on a composite type.
- **Grammar a release lacks is an answer.** A clause a mutation adds can be a syntax error on some releases, such as `CREATE OR REPLACE TRIGGER` before 14. That is recorded as a fact about the release, not as a malformed case (§7).
- **Duplicates of hand-written cases are dropped,** since the hand-written one carries an intent.
- **A derived case is named** by its template's id and the mutation (`at.add_column/type:text`). Two markers of one kind in a template derive cases with the same name, so the later ones are numbered in the template's order (`…/type:text#2`).

Not mutated: permissions (D2) and session state (§1).

What the mutations draw on is data beside the cases, not code, so a batch that adds a representative or a dependent edits a table and not the generator:
- `kinds.tsv`: each family's representatives, and which of them are parents that `[ONLY]` applies to.
- `dependents.tsv`: for each object type, each dependent the dependent mutation builds, as the setup statement that builds it.
- `swaps.tsv`: the system built-ins, the collision targets, the name-resolution shadows, the long-name setups and the value swaps.

### 5.4 Size

The 5,599 hand-written cases generate 11,850 cases on 12 and 13,141 on 18. DROP COLUMN's success template alone yields 55 across the releases: missing, kind (with and without `[ONLY]` on the parents), dependent, system, name resolution and clauses on. A template with value markers yields 5 to 8 more for each. Many answers repeat, since dozens of subcommands refuse a sequence alike, and a refusal is three or four lines.

## 6. Recording and answers

### 6.1 A recording

**Every case runs on its own clone of the fixture.** PostgreSQL's `ROLLBACK` does not undo everything a statement does:
- `CREATE INDEX` sets its table's `relhasindex` with an update in place, which a rollback leaves behind (index.c:2910: "a non-transactional, overwrite-in-place update"). It does not move the row's `xmin` either. On 12.22 and 18.7, `BEGIN; CREATE INDEX …; ROLLBACK` leaves it set.
- `nextval` and `setval` are not transactional. `ADD COLUMN … DEFAULT nextval(…)` on a table with a row advances the sequence for good.
- Some statements refuse to run in a transaction block (`CONCURRENTLY`, 25001 from `PreventInTransactionBlock`), and some setup must commit before a statement can use it: an enum value added in the same transaction is refused with 55P04, which a real migration would not meet.

Running every case in one database and rolling it back would let one case's leftovers show up as changes in the cases after it, so answers would depend on case order. A clone has no such leftovers to pass on.

For each release, a recording takes a fresh container from the pinned image by digest, started with `fsync`, `full_page_writes`, `synchronous_commit` and `autovacuum` off. It creates the three roles (§4), builds `fx`, closes every connection to it, and reads the baseline on a clone of its own. Each case then runs:

```text
CREATE DATABASE c TEMPLATE fx OWNER <fx's owner>
connect to c                  -- the recorder sets the session's settings
<setup>, each statement committed   -- then a full read, which replaces the baseline for this case
<statement>, autocommit       -- on an error: record it
<read the catalogs>           -- compared with the baseline: the answer's changes
disconnect; DROP DATABASE c
```

A setup statement that fails fails the recording.

**Why a clone is a full rollback.** Nothing writes `fx` after it is built. A clone copies its files byte for byte, OIDs and `xmin`s included: the catalog signature of a clone (every `pg_class` row's OID, name, `xmin` and kind, and every `pg_depend` row) equals the template's on 12.22 and 18.7. So one baseline serves every clone, and every row of a fresh clone carries a transaction ID from before the case, which is what lets the readout find the rows a case wrote (§6.3). The baseline is read on a clone rather than on `fx` itself, so what `CREATE DATABASE` writes outside the copy, such as the clone's own copies of the template's shared dependencies, is in the baseline too.

What a clone does not undo, and why it does not matter:
- **The cluster's OID and transaction ID counters** advance. No OID reaches an answer (§6.2), and the determinism check runs the second recording with both counters moved (§6.6).
- **The shared catalogs.** A case in scope writes none of them except the rows of its own database, which `DROP DATABASE` removes. The shared-catalog check confirms it (§7).
- **The clone's name** is in its own rows. It is written as `{db}`.

**Cost.** Creating a clone, connecting, running one statement and dropping the clone costs about 60 ms on every release, with `fsync`, `full_page_writes` and `synchronous_commit` off, which a throwaway test server never needs. With default settings it costs 250 ms on 12: 12 to 14 can only copy a database file by file, with a checkpoint at each create and drop. The record has the measurements.

**Workers.** Cases on different clones do not touch each other, so a recording runs four at once on each server, one clone each. The interleaving then decides which OIDs each case gets, which no answer contains. A single database could not do this: cases would wait on each other's locks.

### 6.2 What is read

**Catalogs and columns.** Every system catalog and every column is read, less an explicit list:
- Skipped catalogs: `pg_statistic`, `pg_statistic_ext_data`, `pg_largeobject`.
- Columns excluded because they are physical or depend on history, such as `relpages`, `reltuples`, the frozen transaction IDs, `attcacheoff`, `indcheckxmin` and `collversion`. The full list lives in the recorder.
- Columns excluded because they are hints that lag behind what they describe: `relhasindex`, `relhastriggers`, `relhasrules`, `relhassubclass`. `DROP INDEX` on a table's last index leaves `relhasindex` set until a `VACUUM` clears it, so the flag says nothing the index rows don't.
- Option entries the server writes for itself: `pg_attver` in `attoptions`, which 18.7 writes with another value on every run.

**Facts written as booleans.** These would otherwise be excluded and invisible:
- the relation was rewritten (`relfilenode` changed);
- a column has a missing value (`atthasmissing`). The value itself is left out: `ADD COLUMN d date DEFAULT CURRENT_DATE` stores the day it ran.

**Sequence state.** A sequence's `last_value` and `is_called` are not in a catalog, and Bytebase syncs them. They are read for every user sequence. `ALTER SEQUENCE … RESTART WITH 100` changes them and also gives the sequence a new `relfilenode`, so its answer shows a rewrite as well.

**Row filters drop bookkeeping:**
- dropped and system columns, and TOAST relations, in `pg_toast` and in the temporary `pg_toast_temp_N` schemas alike. A TOAST table's name holds an OID, so its row and its row type are left out, and its options (`ALTER TABLE … SET (toast.…)`) are read onto its relation's `pg_class` row as `reltoastoptions`;
- the triggers that implement a foreign key: those whose `tgconstraint` names a constraint of type `f`. Not every trigger with `tgisinternal` set is one: on 12 to 14, a row trigger cloned to a partition has it set, and filtering on it would read as "12 to 14 don't clone triggers". A user's constraint trigger (type `t`) stays;
- in the shared catalogs, every row of another database. Only the clone's own rows are read, so the other workers' clones never show.

**Identity.** No OID reaches an answer:
- An OID is written as the object it names, through `pg_identify_object`. An OID column is named within the catalog it refers to, which `pg_get_catalog_foreign_keys` gives: genbki numbers each catalog's built-in rows from 10000, so on 12, 714 OIDs belong to more than one catalog.
- A role is named from `pg_authid`, which the readout does not otherwise read. A `pg_enum` row, which `pg_identify_object` does not name, is named by its type and label.
- The OID that ends an internal trigger's name, such as a deferrable unique key's `Unique_ConstraintTrigger_…`, is written as `#`, and the trigger is named by its constraint.
- A catalog with no key holds identical rows. On 12, `CREATE INDEX ON t (a, a)` writes two `pg_depend` rows where 14, 15 and 18 write one. Such a row is keyed by all its columns, and the answer shows a count.
- Temporary schemas are written as `pg_temp`, since their number depends on the release and the connection. The clone's name is written as `{db}`. Both are written so in an error's message, detail and context and in notices as well: `SET LOGGED` on a temporary table names `pg_temp_3` in its error.
- A catalog unique index's violation (§3.1, `catalog-key`) names the key that clashed, with the OIDs the run assigned. In that detail, a number from 16384 on is written `{oid}`.

**Notices.** A notice repeated at once is written once. `get_object_address` looks a name up again when an invalidation arrived meanwhile (objectaddress.c:1110), and another clone's `CREATE DATABASE` sends one. So a notice raised during the lookup, such as the one a `%TYPE` argument raises, comes once or twice.

**Expressions.** A stored expression is written as the server's own deparse (`pg_get_expr`, `pg_get_indexdef`, `pg_get_ruledef` and the rest), followed by the objects its stored tree references: functions, operators, types and collations, by name. The deparse can hide a change of function. `extract(year from now())` is stored as `date_part` on 12 and as `EXTRACT` on 14, a different function with a different result type, and no `pg_depend` row records it, since built-ins are pinned. The reference list shows it. The readout pins `search_path` to its default while it reads: a setup's `SET search_path` would otherwise change how every view and statistics object in that schema deparses.

**The readout's revision.** `ReadoutRevision` in `pg/internal/ddlcorpus/files.go` names what the readout reads and how it writes it, and the answer index opens with `# fixture <hash> readout <n>`. A change that alters answers the fixture did not, such as a new derived column or a normalized message, raises it. Then every release records again, and the fixture check (§7) compares nothing, since answers read another way say nothing about what the fixture changed. Revision 3 is current.

### 6.3 Speed

A full read of every catalog after a case takes 350 to 460 ms on 18.7. The recorder reads less, in three steps.

**What a case wrote.** Before the setup, and again before the statement, the recorder notes the server's next transaction ID (`txid_snapshot_xmax`). A catalog row whose `xmin` is at or past that mark was written by the case. A removed row leaves nothing to find, so the recorder also counts each catalog's rows. If the count is what it was, less the rows the case replaced and plus the rows it wrote, nothing was removed. If not, the recorder reads that catalog's keys in full to find what went. An in-place update keeps a row's `xmin`. On 12 to 18, the ones a case can cause write only columns the readout excludes (`relhasindex`, `relpages`, `reltuples` and the frozen transaction IDs, from `index_update_stats` and `vac_update_relstats`) or rows of `pg_database`, a skipped shared catalog.

**What is rendered.** Every row that names a user object (an OID of 16384 or more) is rendered again. A rename or a drop changes such a row's rendering without writing it, and a row can name a user object it was not written for. Built-in rows are rendered only when written. The rest are carried over from the baseline as they are, and the comparison skips them without rendering. When a case writes a built-in row that defines a name (in `pg_class`, `pg_proc`, `pg_type`, `pg_namespace`, `pg_operator` and the like), the case gets a full read, since rows naming that object change their rendering without being written. A hand-written case that renames `public` is caught the same way as a system mutation.

**Rows with no key** are counted (§6.2), and a count that moves is a change.

**Measured.** A readout after a statement takes 74 ms on 18.7. The last recording ran every case on all seven releases, twice, on fourteen servers, in 108 minutes, on a 20-core machine that CI's runners shared. Two checks held this readout to a full read: on 152 cases of 18.7 its changes equalled a full read's, and a verify run of every release (`OMNI_RECORD=verify`) changed no answer.

**Not done:**
- Rendering only the user rows that changed. A rename, a drop or a shadowing schema changes how other rows read without writing them.
- Recording only the cases whose inputs changed (D10).

**Day to day,** a case is tried, not recorded. A trial (`OMNI_DDL_TRY=<pattern>`) runs the cases whose ids match, once, on warm servers of 12 and 18, the releases where intents and waivers most often turn out wrong. A warm server is a container that stays up between trials and keeps the fixture as a template named by its hash. For each case a trial reports:
- the result and the site;
- which group's pair the site would cover;
- what the intent, syntax and one-operation checks say;
- what the fixture check says, against the committed answers of the same readout revision.

It writes no file, so every answer still comes from a recording of every case, and a trial is not an incremental recording (D10). A trial of 130 cases takes about 15 seconds on warm servers, and a trial of every case on 12 and 18 about 23 minutes. Each writer of cases has its own pair of servers (`OMNI_DDL_TRY_SLOT`).

All seven releases record, every case twice: at the end of each batch, on a fixture change, which the fixture check (§7) needs, on a readout change (§6.2), and on every pin bump.

### 6.4 An answer

The answer of the kind mutation that renames a column of a sequence, as recorded:

```text
== at.rename_column/kind:rel.t_plain=rel.seq_plain
-- 12 13 14
   ALTER TABLE rel.seq_plain RENAME COLUMN a TO a2
result: ERROR 42809
site: renameatt_check (tablecmds.c)
message: "seq_plain" is not a table, view, materialized view, composite type, index, or foreign table
changes: none
-- 15 16 17 18
   ALTER TABLE rel.seq_plain RENAME COLUMN a TO a2
result: ERROR 42809
site: renameatt_check (tablecmds.c)
message: cannot rename columns of relation "seq_plain"
detail: This operation is not supported for sequences.
changes: none
```

An answer holds:
- the statement as run;
- `result:`, which is `ok`, or `ERROR` and the SQLSTATE;
- for an error, its site (§3.1). Then the message, detail, hint and position, and the error's schema, table, column, constraint and data type fields;
- each notice and warning with its site and detail. `drop cascades to …` lists what a `CASCADE` took;
- the changes, each row as a header with its columns below it, from the state the setup left.

**What the setup did** is recorded too, in a file beside the answers (§6.5). Without it, two things go wrong:
- A release can store what a setup builds otherwise. A case whose setup runs `SET NOT NULL` and whose statement drops the column shows, on 18 alone, a NOT NULL constraint row going away. With no record of the setup, that line reads as a real difference of DROP COLUMN.
- A setup statement can behave otherwise on some release. On 18, `SET NOT NULL` recursing to an inheritance child reuses the parent's constraint name.

The setup's changes are read against the baseline, as a case's are. The recorder reads them already: they are the state the case starts from.

| Mark | The row | Lines below the header |
| --- | --- | --- |
| `+` | Added | Every column |
| `-` | Removed | None; the baseline has it |
| `~` | Changed | Each changed column, old → new |
| `≈` | Unchanged, but an object it names was renamed | Each column whose rendering changed |

A column holding a function as text (`regproc`) is a reference like an OID. A row whose only change is a renamed function in it is `≈`, not `~`.

A row header must be unique within an answer. Rows with no key carry their count (§6.2), so a repeated header means the header leaves out a key column. The recording fails until the header includes it.

### 6.5 Files

All in `pg/catalog/testdata/exec/`:
- **One answer file per family** (`answers/<family>.txt`). Under each case, releases with the same answer are grouped, as above.
- **An index** (`index.tsv`), one row per case and one cell per release. It opens with the fixture's hash and the readout's revision (§6.2). A cell holds the result and a letter, and equal letters mean equal answers:

```text
id                                                12        13        14        15        16        17        18
at.rename_column/kind:rel.t_plain=rel.seq_plain   42809 A   42809 A   42809 A   42809 B   42809 B   42809 B   42809 B
```

- **One baseline per release** (`baseline/pg<N>.txt`), and the fixture's objects per release (`objects/pg<N>.tsv`), which the generator reads.
- **One setup file per family** (`setups/<family>.txt`): for each distinct setup, its changes on each release, written as an answer's changes are and grouped the same way. A setup opens with `== setup` and its statements as an answer's head writes them. The cases a generator derives from one success case share its setup, so a setup is written once, not once per mutation. The determinism check, the fixture check and the edits check (§7) read it as they read the answers. A replay fails a case whose setup has no entry for a release it answers on, and an entry no answer ran.
- **The difference file** (`differences.txt`), from the answers and baselines (§8.2).

A changed answer then shows in a diff under its case and release. The recorded files come to about 76 MB: answers 29 MB, setup files 39 MB, baselines 6.6 MB, the index 1.1 MB, which D3 weighs.

### 6.6 Determinism

Every recording runs twice, on two fresh servers at once. The second first spends 5,000 OIDs and 500 transaction IDs, and runs the cases in reverse order. Answers are written only if every file agrees. Otherwise the recording fails and lists each differing line under its row. The fix is an exclusion (§6.2), or writing the value as the object it names.

Every value a server picks that §6.2 excludes or names was found this way, and none of them in a trial, which runs each case once on one server. The record lists them.

The reversed order costs nothing, and it would catch a leak from one case to the next that clones were meant to prevent and did not.

Two recordings at once cannot catch a value that depends on the day. The one such value found, a missing value from a date default, is written as a boolean (§6.2).

## 7. Checks

Checks fall into two groups.

**Checks of what the server answered** stop a recording, and nothing is written until they pass:
- the two runs agree;
- the shared catalogs are unchanged;
- no header repeats;
- every setup statement succeeds;
- the fixture check.

**Checks of what the cases mean** read the committed answers. So they run on every replay, with no server, and a fix to a case file or a waiver needs no recording. They fail the test, but they don't keep a recording's answers from being written:
- intent and syntax;
- coverage, waivers and guards;
- the inventory;
- the case check.

The form check and the one-operation check read the statements' parse trees, which only a recording or a trial has. So they run there, and like the checks above they fail the test without keeping its answers from being written.

A new fixture is the exception: its answers are written for every release or for none, since the fixture check compares each release with its old answers. A new readout revision is handled the same way (§6.2).

| Risk | Check |
| --- | --- |
| An answer depends on the run | The two recordings agree (§6.6) |
| A case does not do what it says | Intent, on every release in its range: a `success` case raises no error and changes a row; a `skip` case raises no error and changes nothing; any other case is refused by the site it names, or an alias of it (§8.3) |
| A template is malformed | An error raised by `scanner_yyerror` whose message begins `syntax error`, unless the case is a mutation that added a clause. 42601 alone does not decide it: 148 DDL sites raise 42601 for real checks, such as `multiple default values specified`. Nor does the routine alone: `duplicate trigger events specified` goes through it as well |
| A precondition has no case | Every in-scope (entry group, site) pair, at every depth, is named by a case's intent, seen in the answer of a case of an operation in that group, guarded or waived |
| A waiver goes stale | A waived pair that an answer of the same entry group shows, a waiver that takes no pair, or a site the release's source no longer has |
| A guard is wrong | A guard whose cited line no longer holds its condition in the release's source, or an answer that shows the condition for an operation the guard exempts (§3.5) |
| The inventory misses a check | The inventory check: an answer's site that is in no file or function of the inventory, unless `outside.tsv` lists it, or an entry there that no answer shows (§3.1) |
| A case is credited to the wrong operation | A case whose tree holds more than one subcommand, and not as many as the operations its `op` names (§5.1). Trees are read while recording and not kept, so the check runs in recordings and trials, from 16 |
| A form has no success case | The form check, below |
| A fixture edit changes behavior | A change to the fixture alone changes no existing answer, and the new baseline differs from the old only by added rows. A trial runs it too, against the committed answers |
| A case leaks outside its clone | The shared catalogs, read before and after a recording, are equal |
| Two rows read alike | A header repeated within an answer (§6.4) |
| Cases and answers drift apart | Without a server, CI regenerates every case from the templates and each release's committed objects, and fails unless the ids and statements equal those in the answer files and the index names the current fixture's hash and readout revision. This is what the test does when `OMNI_RECORD` is unset |
| An answer is edited by hand | CI fails a change to the answer files unless the same change touches the cases, the fixture, the generator, a pin or the recorder. A verify run (`OMNI_RECORD=verify`, as in the compatibility design's D5) records again and diffs every file a recording writes: the answers, the setups' changes, the baselines and the objects. It needs fourteen servers and runs on demand |

Waivers take one of seven reasons:
- session state;
- permissions;
- data;
- out of scope;
- unreachable: the call graph over-reached;
- outside: the check needs an outside condition, such as another session or a full disk;
- internal: PostgreSQL checks something it built or read earlier in the same statement, which only a damaged catalog or a concurrent drop fails.

A waiver row holds its group, site, format, releases, reason and a note saying why (§3.5).

**The form check.** PostgreSQL prints each statement's parse tree, from 16 on, with every field (`debug_print_parse`). The check reads the trees of the success cases, from the newest release in each case's range, and holds them to the newest release's grammar. It runs when the newest release records or is tried, never on a replay, since answer files keep no tree. A form one release refuses and another accepts is held to the newest: on 16, an ALTER FOREIGN TABLE's `ADD CONSTRAINT` can set a constraint's `keys` only through a UNIQUE, PRIMARY KEY or EXCLUDE that a foreign table refuses, and from 18 its `NOT NULL a` sets it. 16 prints a constraint's type as a word (`NOT_NULL`) where 17 on print its number; the reader maps the word to the number.

What it asks for comes from the grammar. Each alternative in `gram.y` belongs to the operation its node type and sub-kind dispatch to, and the fields it assigns are that operation's. For each operation:
- every field one of its alternatives sets to something other than the field's zero value (`NULL`, `NIL`, `false`, `0`, `InvalidOid`) is set in some success case, on the statement node and on the DDL nodes under it: column definitions, constraints, partition specs and bounds. `n->cooked_default = NULL` and `n->indexOid = InvalidOid` set nothing, so they ask nothing;
- for a field that holds one of several values (a foreign key action, a trigger timing, a parameter mode, a replica identity kind), every value its alternatives can set appears;
- the option names its alternatives spell, such as a function's `VOLATILE` or a sequence's `INCREMENT`, each appear.

Some of what the grammar accepts can never appear in a success case. Each such field, value or option is listed with one of four reasons:

| Reason | Example | Then |
| --- | --- | --- |
| Set only by a transformation | Fields PostgreSQL fills in while it transforms the statement | — |
| Out of scope | `COMMENT ON DATABASE`, `ROLE`, `SUBSCRIPTION`, `TABLESPACE` | — |
| Always refused | `CREATE SEQUENCE … SEQUENCE NAME` (42601) and `… LOGGED` (XX000, `option "logged" not recognized`) on 18.7; `ALTER INDEX … DROP COLUMN` | A refusal case names it |
| No effect | `SET WITHOUT OIDS` (tablecmds.c:5562) | A `skip` case names it |

The exemptions are in `forms.tsv` (224 rows): the operation, the form or `*` for all of them, the reason, the case that shows a refusal or a statement with no effect, and a note. An entry goes stale like a waiver: when a success case sets what it lists, the check fails.

**Operations that never succeed** are not asked for forms. The table says, for each keyword operation of ALTER TABLE, whether the subcommand's `ATSimplePermissions` admits that keyword's relations (`targets`). Where it admits none, as with `ALTER INDEX … ADD COLUMN`, no case can succeed. The form check skips such an operation, and its refusal is a case like any other. Another operation that always fails is listed whole as always refused, with the case that shows it. `ALTER VIEW … ADD IDENTITY` is one. `ATSimplePermissions` admits a view (tablecmds.c:5007), and then the column must be NOT NULL, which no view's column is.

The check fails the test. It asks only of the operations the corpus has cases of. It reads the trees a recording prints, once for all the releases run. A trial runs some of the cases, so there it only reports.

Some things are left out:
- **Expressions and free-form storage options** are not read. Value markers ask about them (§5.2).
- **Skip cases.** A `skip` case does not count: `CREATE TABLE IF NOT EXISTS` on an existing table names every field and does nothing.
- **What the tree does not carry.** A number's sign is dropped (`ALTER EXTENSION … ADD` prints no `+1`), and RenameStmt's `relationType` names no operation's kind.
- **Old releases.** Releases before 16 print only some statements. 12 prints `?` for ALTER TABLE. A case whose range ends before 16 is listed for review.

## 8. Releases

### 8.1 Ranges

A case's `releases` limits where it runs. `RECHECK` in an operator class is `12-17`, since 18 removed it. A generated case runs where its template does.

An intent can differ by release, written as ranges:

```text
12-14 cannot … | 15+ success
```

The first recording or trial that meets such a difference fails the intent check, and whoever reads the engine's answers writes the ranges. The difference is then a reviewed fact in the case file.

### 8.2 Kinds of difference

The baselines are compared first. A row in only one release's baseline, such as 18's NOT NULL constraints, is a baseline difference, listed once. A case's lines about such rows are attributed to it, not to the operation. A rename on 18 carries a `≈` line for the NOT NULL constraint's dependency on the column. That is 18's baseline showing through, not a different rename.

The setups are compared the same way (§6.4). A row that a case's setup changed on only one of two releases is a setup difference, and the case's lines about it are attributed to the setup. The setup's own differences are listed once, under `(setup)` and its statements, and classified like a case's.

**Release changes.** Some releases store every object of a kind otherwise, and every case that makes or drops such an object would show it again:
- from 14, a sequence has no row type: no `pg_type` row, no `pg_depend` row tying one to the sequence, and `pg_class.reltype` is empty;
- from 18, a NOT NULL column has a `pg_constraint` row and its `pg_depend` row.

A short reviewed list, `changes.tsv`, names each release change. Its columns:
- the release the change starts on;
- the catalog;
- a pattern of the row's header;
- optionally, a column value the row must show (`contype ~ ^n$`);
- for rows both releases show, the column that differs.

The classifier files a line that a change accounts for under it, counts it, and lists the change once for the pair of releases. A line about the same rows that the change does not account for stays real: a sequence that keeps its row type on 14, or a NOT NULL constraint on 18 with an unexpected name. A change that accounts for no line fails, as a stale waiver does.

A removed row shows no columns, so a condition on a column value is read from the baseline, or for a row a setup made, from the setup file. The list has eight rows: a sequence's row type (14, three rows), a generated column's dependencies (15, two), a view's rule's dependency on its own view (16), and the NOT NULL constraint (18, two).

Then, between neighboring releases, each differing line of a case is one of:

| Kind | When | Example |
| --- | --- | --- |
| Wording | The same SQLSTATE, and sites that are one precondition (§8.3). A detail, hint or position added or changed counts here | The sequence rename in §6.4; an error position 18 adds |
| Rendering | Deparsed text differs, and the objects it references don't | A view after a column rename: 12 writes `t.a`, 18 writes `a` |
| Representation | A value pair declared equivalent, in a short reviewed list (`representations.tsv`) | `attstattarget`: -1 on 12 to 16, NULL from 17, both meaning "the default" |
| New column | An added row has a column the older release lacks | `attcompression`, from 14 |
| Renamed column | A catalog column renamed or removed, in a short reviewed list | `pg_collation.colliculocale` on 15 and 16, `colllocale` from 17 |
| Release change | Rows a release stores for every object of a kind, in `changes.tsv` | A sequence's row type, gone from 14 |
| Setup | A row the case's setup left on only one of the two releases | A NOT NULL constraint the setup made on 18 and the statement drops |
| Real | Anything else: the outcome, the SQLSTATE, which rows change, a shared column's value, or what an expression references | `extract` stored as `date_part` on 12 and as `EXTRACT` on 14 |

Lines are classified, not cases. One case can hold several kinds of difference.

- **Real differences make the release difference list:** the case, the releases, what changed. Omni's release gates are built from it.
- **Rendering differences are kept apart from real ones, not dropped.** Bytebase syncs a view's definition as that release renders it, and the metadata omni writes after a change has to match.
- **Wording, representation, new-column, renamed-column and release-change differences are counted, not reviewed.** The representation, renamed-column and release-change lists are reviewed when an entry is added. Setup differences are listed under the setup, once, and its own real differences are read there.

The difference file opens with each pair's count of every kind. It is rewritten with `-update-differences`, never by hand.

### 8.3 Message aliases

A table (`aliases.tsv`) maps a site on one release to the same precondition on another. Since answers name their site, most sites map by function and SQLSTATE. A table entry is needed where the function or the format changed. It grows on demand:
1. The intent check fails on a site that looks moved.
2. The recorder proposes candidates from the releases' sources: the same function or its successor, the same SQLSTATE.
3. A person confirms one.

One family is aligned in a single pass. Between 12 and 18, the eleven "`is not a table, view, …`" messages became "`cannot … relation`" with a detail naming the kind, most of them in 15.

The table serves:
- the intent check (§7);
- the wording kind (§8.2);
- coverage, which maps an older release's site to the same precondition.

Omni's own messages need not follow the target release (D6).

### 8.4 Pins

One patch release per major, the pins in `pg/testdata/pins.tsv`. Moving a pin is a recording, and its new real differences are read, as with every pin bump in omni. A new major release such as 19 is a pin and a recording: coverage lists its new sites, and §8.2 its differences.

## 9. Writing the cases

Batches by family, in the order Bytebase leans on them:

| Batch | Family | Case files | Cases |
| --- | --- | --- | --- |
| 1 | ALTER TABLE and the other ALTER keywords: columns, constraints, partitions, the rest | `alter_table`, `at_column_forms`, `at_constraints`, `at_relation_state`, `at_partitions`, `at_storage`, `at_inheritance` | 1,637 |
| 2 | CREATE TABLE, every form | `create_table`, `create_partitions`, `create_table_as`, `expressions` | 1,012 |
| 3 | DROP, RENAME, SET SCHEMA, OWNER TO, COMMENT | `rename_relations`, `rename_objects`, `set_schema`, `owner`, `drop`, `comment` | 735 |
| 4 | Indexes, views, sequences, statistics | `indexes_sequences`, `views_stats`, `create_index` | 389 |
| 5 | Types and domains | `types_composite_enum`, `types_base_range`, `domains` | 414 |
| 6 | Functions, triggers, rules, policies | `functions`, `aggregates`, `triggers_rules_policies` | 486 |
| 7 | The rest: extensions, publications, foreign data, collations, text search, operators, casts | `extensions`, `foreign_data`, `operators`, `textsearch_collations`, `publications_misc` | 926 |

Each batch also owns the (entry group, site) pairs its operations reach that no mutation covers. Batch 3 comes last: its operations act on objects of every other family.

Each batch:
1. **Inputs:** the family's rows from the table, their regression examples, and for each site the condition in the source that raises it.
2. **Fixture:** name the state each precondition needs, and add objects for it to the family's fixture file (§4).
3. **Success cases,** one subcommand each (§5.1), until the form check passes.
4. **A case for each pair still uncovered:**
   - Adapt the regression example to fixture names.
   - Failing that, build the case from the condition in the source.
   - Failing that, take the pair out with a reason. Where one condition cuts the same code for many groups, that is a guard, which states the condition once and is checked against the source (§3.5). Otherwise it is a waiver, with a note saying why. A site that a plain state might reach is tried on 12 and 18 before it is waived.
5. **Try on 12 and 18** (§6.3) until every check passes, then record on 12 to 18. An intent that differs by release takes the ranges the answers show (§8.1). A recording is started by whoever drives the batch, once the cases it would record are reviewed.
6. **Report:**
   - the objects added and the cases written;
   - the release differences found, and the release changes added;
   - the sites the inventory check found;
   - each guard, waiver and form exemption, with its reason.

The reviewer reads the report, not every case.

**Writing in parallel.** A batch's entry groups are split among four to six writers, each an agent with its own warm servers. A writer reads the source, tries its cases, and returns drafts in files of its own: cases, waivers, guards and the fixture objects they need. It edits no shared file: it proposes representatives, dependents and inventory additions in its report. The writer's rules are this section's and §4's:
- one subcommand a case;
- a note for every waiver, and a waiver states a pair, not a path (§3.5);
- a try on 12 and 18 before waiving a site that looks reachable;
- a guard for a condition that repeats;
- fixture objects named for the writer's share, depending only on its own objects;
- before finishing, a trial of its cases on every release.

A trial runs the fixture check against the committed answers, so a writer sees a fixture object that leaks into another case's answer before the merge.

The batch's driver merges the drafts, owns the fixture and the tables the generator reads, owns the shared groups (`@transformExpr`, `@DefineIndex`, `@init_params`), records, and runs every check. Drafts that merge cleanly line by line still meet in the database: two writers can make one name, and one writer's waiver can say a site is unreachable that another writer's case reaches. So after a merge, and before any recording, the driver checks every name a setup creates against every fixture file and runs a trial of every case on 12 and 18. A waiver an answer contradicts fails (§7), and the driver reads a sample of the rest.

## 10. Rollout

| Step | What | Status |
| --- | --- | --- |
| 0 | The table from each pin's source: sites with their names, keyword operations, entry groups, the internal subcommands each operation makes. The recorder: clones and workers, the server settings, sites, sequence state, the readout of §6.2, the shared-catalog check, the reversed second run. The generator, the checks, the case check CI runs, and the base fixture | Done, 2026-12-18 |
| 1 | Batch 1, starting with ALTER TABLE's column operations, as the template for the rest | Done, 2026-12-18 |
| 1a | The framework changes batch 1's column operations called for: queued statements with `@init_params`; the inventory check with `outside.tsv`; the one-operation check and interaction cases; the form check's skips; release changes; setup files; trials | Done, 2026-12-18 |
| 2 | Batches 2 to 7 and the rest of batch 1, in parallel by family (§9) | Done, 2026-12-18. 5,599 cases in 31 files, on a fixture of 34 files; 11,850 (12) to 13,141 (18) generated cases a release; 57 guards, 1,354 waivers and 224 form exemptions; every release recorded, every group at 0 uncovered |
| 3 | Holding omni to the answers | Open (D4) |

**Not built:**
- **Markers for operators, operator classes and families, casts, transforms and user mappings** (§5.2). Their missing and collision cases are hand-written, and they get no kind, dependent or name-resolution mutations.
- **More kind families and dependents** (§5.3): constraints; the families of batch 7 (the writers proposed `tablefunc`, `fdw_fd_plain`, `srv_fd_plain`, `op.opf_plain`, `op.opc_plain`, `am_op_plain`, the `ts.*_plain` objects, `pub_pm_plain`, `sch_pm_plain`, `lang_pm_plain`); triggers, rules and policies as children; a sequence's and a key's dependents.
- **contrib's option validators** (postgres_fdw, file_fdw) and the text search templates' option checks, which are outside `src/backend` and so outside the inventory. Every option a case sends them is valid.
- **The system mutation of ALTER SCHEMA … RENAME** (§5.3).
- **`get_object_address(OBJECT_EXTENSION)`** inside ALTER EXTENSION and DEPENDS ON EXTENSION, which the walk does not follow. `extension "%s" does not exist` is in no group's reach there; answers show it and credit nothing.
- **Calls the walk cannot see:** through fmgr, as a language's validator is called, and from grammar actions (`processCASbits`, `mergeTableFuncParameters`). Answers show those sites and credit nothing.
- **Input checks in files outside the inventory,** which the writers kept their cases away from rather than add the file: `regproc.c` (a `regclass` literal), `parse_clause.c`, `makefuncs.c`, `functions.c` and `pl_handler.c` (a routine body's checks), `guc.c` (a routine's `SET`), the text search dictionaries' `dict_*.c`, `pg_locale*.c` and `conv.c`. Each is a file to add, or a function of it (§3.1), with the pairs it brings.

## 11. Decisions

- **D1. Scope.** Decided: objects inside a database. Cluster objects follow.
- **D2. Permissions.** Decided: deferred, and every case runs as a superuser. Two roles exist to own objects in OWNER TO cases, and a third owns the fixture database. Ownership never refuses first then. The system catalog check needs a superuser anyway: PostgreSQL checks ownership first, so a non-owner never reaches it.
- **D3. Where it lives.** Decided:
  - cases, fixture and answers in `pg/catalog/testdata/exec/`, by family;
  - the operation table under `pg/testdata/ddl/`;
  - the recorder and generator in `pg/internal/ddlcorpus`, the table's reader in `pg/internal/pgsource`, and the test in `pg/catalog` (`TestDDLCorpus`), recording under `OMNI_RECORD=1`, and checking cases against answers without a server otherwise (§7).

  The answers are the recording's output, and no replay reaches a server, so no tape of the catalog reads is kept. Taped, those reads would be gigabytes. The recorded files come to about 76 MB, and they are committed, as `compat.tsv` is. A `go.mod` in `pg/catalog/testdata/exec/` and in `pg/testdata/ddl/` keeps them and the operation tables out of the module zip Bytebase downloads, as the tapes' does. The `simulate.tsv` suites stay until D4 replaces their judge.
- **D4. Holding omni to the answers.** Open. Omni would write its catalog state as the same rows, for the columns it models, and a column list would mask the rest. The prototype classified 336 columns of the 27 core catalogs:

  | Class | Columns |
  | --- | --- |
  | Keys | 32 |
  | Physical | 16 |
  | Depend on history | 4 |
  | Derived from other columns | 37 |
  | Modeled | 194 |
  | Modeled in part | 13 |
  | Not modeled | 40 |

  A replay would then compare omni's change with the engine's, row by row.
- **D5. Other engines.** Open. The recorder is PostgreSQL's, since it reads PostgreSQL's catalogs. The case file, templates, mutations and checks are not, and could move into `enginetest` once a second engine uses them.
- **D6. Messages.** Recommended: omni need not write the target release's wording. Bytebase reads the SQLSTATE and the precondition.
- **D7. Coverage unit.** Decided: (entry group, site) at every depth, with no fallback (§3.4). Noise leaves through guards and waivers, never through a depth limit (§3.5). Shared functions are one group each, which their callers enter (§3.4).
- **D8. Isolation.** Decided: every case on its own clone; no transaction mode (§6.1).
- **D9. Cost.** Decided: day to day, trials of the cases being written on warm servers of 12 and 18, which write nothing; recordings of every case on all seven releases at the end of each batch, on a fixture or readout change and on a pin bump (§6.3). Trials run on 12 and 18 because that is where intents and waivers broke in batch 1. Writers work in parallel by entry group (§9). Narrowing the scope to the objects Bytebase syncs was considered and not taken.
- **D10. Incremental recording.** Decided: not now. Every recording runs every case of the releases it records, and keeps no answer from an earlier run. Reusing the answers of unchanged cases would cut a day-to-day run to what a change touches. But an answer depends on more than its case's row: the fixture, the generator, the recorder and the pin. One dependency missed keeps a stale answer that no check sees. The transaction-ID readout (§6.3) made a full run short enough for now.

## Appendix A. How the operation table is built

`pg/internal/pgsource` builds it from each pin's source, and `TestOperationTable` writes it under `pg/testdata/ddl/REL_<tag>/`:
- **Sites.** For every `ereport` whose level is or can be `ERROR`, in `.c` and `.y` files, and every non-syntax `parser_yyerror` in `gram.y`, the table records its file, function, SQLSTATE and name (§3.1), and every `errmsg` alternative. Adjacent literals are joined, and the message is not cut at commas. For messages chosen at run time, every entry of the table they come from becomes a site, as does every message expression analysis can pick.
- **Regression examples.** Each `.sql` file is split, each statement is found in the echo of the expected output, and the first `ERROR` before the next statement is taken. The operation is named by parsing the statement with omni's parser, reading only fields that hold an object type.
- **Matching.** A recorded answer names its site, so it matches exactly. A regression example, which has only the message, matches every site with that format in reach of its operation.
- **Call graph.** Comments and strings are stripped first. A function is a column-0 definition with its body. An edge is a call, or a function named as an argument, which covers callbacks. A name after `.` or `->`, or before `->`, `.`, `[` or a lone `=`, is a struct member or a variable and no edge, so a parameter named `oper` does not call `oper()`. A dispatch arm is the code under a `case` label. The walk stops outside the DDL code, at shared functions (§3.4) and at functions that dispatch on a kind, and follows class switches as §3.5 says. It records each function's depth. Entry groups are the operations whose arms call the same set of functions.
- **Operations from the grammar.** Each alternative of `gram.y` is mapped to the node type and sub-kind it builds, which gives the (keyword, subcommand) pairs and the fields each operation's alternatives set (§7).
- **Internal subcommands and statements.** The subcommands each release makes up are read from its own `AlterTableType`, `ATExecCmd` and the functions that queue them, with the user operations that queue each. The statements a transform builds are read as §3.2 says.
- **Guards** (`guards.tsv`) cut the code a condition keeps from some operations, by function and call, or by statement node (§3.5).
