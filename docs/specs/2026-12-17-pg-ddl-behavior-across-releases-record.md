# PostgreSQL DDL behavior across releases: the record

Status: steps 0 to 2 done, 2026-12-20. Step 3, holding omni to the answers (design D4), has not started.

This is the record of building what [the design](2026-12-17-pg-ddl-behavior-across-releases-design.md) describes. It covers the prototype and two reviews on 2026-12-17, and on 2026-12-18 the operation table, the recorder, every batch of cases and the recordings of PostgreSQL 12 to 18. The design says what the corpus is and how it works now. This file keeps what that took:
- what was measured;
- what failed, why, and what each failure changed;
- what PostgreSQL turned out to do.

Times are UTC. A count is PostgreSQL 18.7's unless a release is named. A bare § is a section of the design; this record's own sections are named by their titles.

## 1. Where it ended

| | |
| --- | --- |
| Cases | 5,599, written by hand in 31 files |
| Cases a release, once generated | 11,850 (12), 12,033 (13), 12,359 (14), 12,643 (15), 12,671 (16), 12,815 (17), 13,141 (18) |
| Fixture | 34 files; 716 objects on 12, 776 on 18 |
| Operations in scope | 445 of 504 on 12, 473 of 533 on 18 |
| Guards, waivers, form exemptions | 57, 1,354 and 224 rows |
| `outside.tsv`, `changes.tsv` | 6 and 8 rows |
| The last recording | Every case on all seven releases, twice, in 108 minutes, on a 20-core machine that CI's runners shared |
| Recorded files | Answers 29 MB, setups 39 MB, baselines 6.6 MB, the index 1.1 MB, the difference file 0.5 MB |

Coverage on each release, in (entry group, site) pairs after guards:

| Release | Groups | Pairs | Shown by an answer | Waived | Uncovered |
| --- | --- | --- | --- | --- | --- |
| 12 | 121 | 9,750 | 3,177 | 6,573 (67%) | 0 |
| 13 | 125 | 10,043 | 3,285 | 6,758 (67%) | 0 |
| 14 | 126 | 10,975 | 3,412 | 7,563 (69%) | 0 |
| 15 | 127 | 11,387 | 3,428 | 7,959 (70%) | 0 |
| 16 | 127 | 11,486 | 3,420 | 8,066 (70%) | 0 |
| 17 | 128 | 12,115 | 3,512 | 8,603 (71%) | 0 |
| 18 | 127 | 12,724 | 3,658 | 9,066 (71%) | 0 |

Most waiver rows are patterns over groups, so 1,354 rows take 6,573 to 9,066 pairs. Two of every three pairs are waived: out of reach through the call graph's over-reach, a check of PostgreSQL's own work, or out of the corpus's scope (permissions, session state, rows). As batch 1 had found, reading why a site cannot be reached was more of the work than writing cases.

The cases by batch (design §9):

| Batch | Files | Cases |
| --- | --- | --- |
| 1. ALTER TABLE and the other ALTER keywords | `alter_table`, `at_column_forms`, `at_constraints`, `at_relation_state`, `at_partitions`, `at_storage`, `at_inheritance` | 1,637 |
| 2. CREATE TABLE | `create_table`, `create_partitions`, `create_table_as`, `expressions` | 1,012 |
| 3. DROP, RENAME, SET SCHEMA, OWNER TO, COMMENT | `rename_relations`, `rename_objects`, `set_schema`, `owner`, `drop`, `comment` | 735 |
| 4. Indexes, views, sequences, statistics | `indexes_sequences`, `views_stats`, `create_index` | 389 |
| 5. Types and domains | `types_composite_enum`, `types_base_range`, `domains` | 414 |
| 6. Functions, triggers, rules, policies | `functions`, `aggregates`, `triggers_rules_policies` | 486 |
| 7. The rest | `extensions`, `foreign_data`, `operators`, `textsearch_collations`, `publications_misc` | 926 |

## 2. Timeline

| When | What | Outcome |
| --- | --- | --- |
| 12-17 | The prototype: 44 cases over six operations on 12.22 and 18.7 | The result was the same on both releases in all 44 cases |
| 12-17 | The draft operation table from 18.7's source | 360 operations, 1,998 sites, and the defects that step 0 fixed |
| 12-17 | Design revisions 1 to 3, reviews 1 and 2 | 24 problems, then 17; clones, entry groups, the form check's zero values |
| 12-17 to 12-18 | Step 0: the table from every pin's source, the recorder, the generator and the checks | The prototype's cases, as templates, pass on 12 to 18 |
| 12-18, to 07:45 | Batch 1's column operations | 526 cases, recorded on 12 to 18; a recording cut from 38 to 8.5 minutes |
| 12-18 | Revision 5: batch 1's thirteen findings folded into the design | — |
| 12-18, to 10:40 | Step 1a | Queued statements, setup files, the one-operation check and trials; recorded |
| 12-18, 10:40 to 17:00 | The rest of batch 1 and batches 2 to 7, in five waves of five or six writers | 5,599 cases |
| 12-18, 17:00 to 20:26 | The recordings of every batch | The first failed after 96 minutes, on one case of 12; the second passed in 108. The replay passed with every group at 0 uncovered |

## 3. The prototype

- **Setup.** A fixture of eight statements: a schema, two tables with keys, a check, a default and a foreign key, an expression index, a view, a comment and a grant. It ran as a non-superuser owner, `app_owner`, which design D2 later dropped. 44 cases over six operations: rename column, drop column, alter column type, add column, drop table, create index. They were recorded on 12.22 and 18.7, each case in a transaction that was rolled back.
- **Outcomes.** The result (`ok` or the SQLSTATE) was the same on both releases in all 44 cases. The answers were the same in 30. The other 14 differed in:
  - reworded messages;
  - an error position 18 adds;
  - the NOT NULL constraints 18 stores;
  - view deparse;
  - columns 18 has.
- **Check order.** A non-owner who also broke another precondition got 42501 on both releases.
- **A mislabel.** `DROP COLUMN id`, written as a success, was refused with 2BP01, because the fixture's view used `id`. One-purpose fixture objects and the intent check came from this.
- **Speed.** At first every catalog was read in full after each case: about 40 seconds for the 44 cases. Reading the baseline once, then scanning each row's key and `xmin` and rendering only the rows that name user objects, took that to 5.5 seconds on 12 and 3.4 on 18. The output was identical to the slow path's.
- **Determinism.** Two fresh recordings agreed on all 46 files on each release, with the exclusions in place. With the `pg_attver` exclusion turned off, the check reported 13 lines on 18.7, all `attoptions = {pg_attver=…}`: 18.7 writes another value there on every run.
- **Calibration.** DROP COLUMN's six specific sites are all reached by the regression suite, and they match the hand-made cases.

Clones were measured apart from the prototype, on a 60-table fixture: 30 rounds of creating a clone, connecting, running one statement and dropping it.

| | 12.22 | 18.7 |
| --- | --- | --- |
| Default settings | 250 ms | 58 ms |
| `fsync`, `full_page_writes`, `synchronous_commit` off | 64 ms | 62 ms |
| The same, data directory in memory | 54 ms | — |

12 to 14 can only copy a database file by file, with a checkpoint at each create and drop. `FILE_COPY` on 18.7 takes 187 ms. With the settings off, every release costs about 60 ms a case.

The prototype lacked what revisions 2 and 3 added:
- clones;
- sites in answers, and their names;
- counts for rows with no key;
- the trigger filter;
- sequence state;
- the booleans;
- expression references;
- a full read after a built-in row that defines a name moves;
- the reversed second run, and the shared-catalog and case checks.

## 4. The draft operation table

The draft was built from 18.7's source before step 0. Its numbers are estimates, and some were wrong for the reasons below.

| Source | Draft, PostgreSQL 18.7 |
| --- | --- |
| Error sites in the DDL code (`commands`, `catalog`, `parser/parse_utilcmd.c`, `rewrite`, `partitioning`, `tcop/utility.c`) | 1,998 |
| Operations from the dispatch switches | 360, without the keyword operations |
| The regression suite | 16,875 DDL statements, 2,181 of them refused. All but 80 refusals match a site. Omni's parser could not parse 547 of the 51,208 statements, which only meant those examples were not found |

In scope, the draft left 290 operations and 1,315 sites within two calls of one of them. 558 of those sites had a regression example to adapt. It split them by how many operations reach each one:

| Kind | Sites | Example |
| --- | --- | --- |
| Specific: three operations or fewer reach it | 692 | `cannot drop inherited column "%s"` in `ATExecDropColumn` |
| Shared: more operations reach it | 623 | `relation "%s" does not exist`; `column "%s" has pseudo-type %s` |

And by batch:

| Batch | Specific sites | With a regression example |
| --- | --- | --- |
| 1 | 112 | 69 |
| 2 | 123 | 65 |
| 3 | 51 | 10 |
| 4 | 33 | 12 |
| 5 | 71 | 25 |
| 6 | 86 | 23 |
| 7 | 216 | 84 |
| Total | 692 | 288 |

**Messages.** 567 sites shared their message format with another. `column "%s" of relation "%s" does not exist` alone had 27. 150 (function, format) groups still held 359 sites, which is why a site's name carries an ordinal (design §3.1). 344 DDL messages exist only in 18, and 140 only in 12.

**Defects,** which step 0 fixed:
- It read only `ereport(ERROR` in `.c` files. It missed `ereport(elevel` sites, the 84 sites in `gram.y` (38 of them not syntax errors), the `parser_yyerror` checks, and the expression and storage-option checks.
- It cut a message at its first comma: 38 formats on 18 and 44 on 12. It could not name the 30 in-scope sites whose message is chosen from a table at run time.
- It named a site by function and format, which left 359 sites in 150 groups.
- Its call graph counted a function named in a comment as a call. `heap.c` mentions `ATExecDropColumn`, so CREATE TABLE seemed to reach `cannot drop inherited column`.
- Its operation list mapped fields that are not object types through the object type names, and made operations such as `AlterTSConfiguration ACCESS_METHOD`. It split COMMENT, GRANT and `RemoveObjects` by type, which the dispatch doesn't. It had no keyword operations. It gave every subcommand to `TABLE`, but only some to other keywords, following the regression suite.
- So its shared/specific split was unreliable. All six DROP COLUMN sites came out shared by four or five operations.

**The estimates against the result:**

| | Estimated | Result |
| --- | --- | --- |
| Fixture objects | 40 to 50 for ALTER TABLE, one to two hundred in all | 716 (12) to 776 (18) |
| Cases from DROP COLUMN's success template | About 40 | 55 |
| Cases a release | 18,000 to 40,000 | 11,850 to 13,141 |
| A recording of all seven releases at full size | About two hours | 108 minutes |

The fixture grew far past the estimate because each family, and from wave 1 each writer, made objects of its own rather than share them (see *What the merges taught*).

## 5. The reviews

Two adversarial reviews read revisions 1 and 2 before anything was built.

### 5.1 Review 1

| Finding | Severity | Answer |
| --- | --- | --- |
| A 42601 is not always a syntax error | Blocking | The syntax check reads the error's routine and message (design §7) |
| `CONCURRENTLY` cannot run in a transaction | Blocking | A clone mode; since revision 3 the only mode (§6.1) |
| The form check can't pass, and can be gamed | Blocking | `skip` cases excluded, trees from PostgreSQL; since revision 3, zero values and an exemption list (§7) |
| The site inventory misses `elevel`, `gram.y`, expression and option checks; message formats cut at commas; run-time messages | Significant | §3.1; value mutations (§5.3) |
| A message doesn't identify its site | Significant | Answers carry the site's name (§3.1, §6.4) |
| Coverage per site misses where omni doesn't share code | Significant | Coverage per entry group and site (§3.4) |
| A distorted operation table | Significant | §3.2, Appendix A |
| Adding objects can change existing answers | Significant | The fixture check reruns every case; schemas with one purpose each (§4, §7) |
| Release kinds hide a real change and report noise | Significant | Expression references, representations, baseline differences, wording that includes details (§6.2, §8.2) |
| Identical catalog rows | Significant | Counted (§6.2) |
| `tgisinternal` hides cloned triggers on 12 to 14 | Significant | Filter by constraint type (§6.2) |
| Generated cases have no release range | Significant | Generated per release; grammar a release lacks is an answer (§5.3) |
| State Bytebase reads outside the catalogs | Significant | Sequence state and booleans (§6.2) |
| The base fixture isn't the same on every release | Significant | "What every pinned release accepts" (§4) |
| Data checks, OWNER TO without roles, same-transaction setup | Significant | The data waiver, two owner roles, committed setup on a clone (§1, §4, §6.1) |
| "No omni code" was contradicted | Significant | Trees from PostgreSQL; omni's parser only indexes examples (§1, §3.1) |
| Numbers that don't add up | Minor | Corrected |
| Cost and storage | Minor | No tape; tens of megabytes; since revision 3 a measured cost (§6.1, §6.3, D3) |
| `IF EXISTS` guards more than the next object | Minor | Since revision 3, the engine answers (§5.2) |
| Kind families incomplete | Minor | §5.3 |
| The fast readout misses renamed built-ins; `regproc` as text | Minor | A full read; `regproc` as a reference (§6.3, §6.4) |
| Temporary schema names | Minor | `pg_temp` (§6.2) |
| Fold lists differ by release | Minor | Read per release; since revision 3, credited to each operation that makes them (§3.2) |
| Nothing guards answer files | Minor | The edits check, the case check and a verify run (§7) |

### 5.2 Review 2

Review 2 found 9 of review 1's answers fixed, 14 partly fixed and one unsized, and 17 new problems. Two of the new ones came from revision 2 itself: writing the `relhas*` flags as booleans, and the keyword mutation.

| Finding | Severity | Answer |
| --- | --- | --- |
| Cases in one transaction leak into the next: `relhasindex` updated in place, sequences not transactional | Blocking | Every case on its own clone; the flags excluded as lagging hints; the second run reversed; a shared-catalog check (§6.1, §6.2, §6.6, §7) |
| The form check still can't pass: constant assignments, values no success case can have, out-of-scope targets, statements with no effect | Blocking | Zero values ask nothing; alternatives attributed to operations; an exemption list with four reasons that goes stale like a waiver (§7) |
| The keyword mutation: syntax errors, the keyword's own check stops first, matching pairs never generated, `ALTER TYPE` missing | Significant | The keyword is part of the operation; the kind mutation asks the keyword's check (§3.2, §5.3) |
| (entry, site) coverage is unsized, and an answer can't name the entry it came through | Significant | Entry groups; waivers per group (§3.4, §7). Revision 3 also had a budget with a fallback; revision 4 dropped both and counts every depth, with guards for the noise (§3.5) |
| Function and format leave 359 sites in 150 groups | Significant | A site's name carries an ordinal, resolved from the line against the pin's source (§3.1) |
| Nothing ties cases to answers without a server | Significant | CI regenerates the cases and compares them with the answer files (§7) |
| Cost understated about tenfold | Significant | Measured clone cost; an estimate per case; workers (§6.1, §6.3) |
| `duplicate trigger events specified` is a real check through the syntax error routine | Minor | It is a site (§3.1); a syntax error's message begins `syntax error` (§7) |
| Expression and option checks are not in the inventory | Minor | They are sites, and coverage asks for them (§3.1, §5.2) |
| Fold lists: `SET EXPRESSION` makes `AT_ReAdd*` on 17 and 18; `AT_CheckNotNull` exists on 12 to 17 | Minor | Internal subcommands credited to each operation that makes them, per release (§3.2) |
| No kind for a renamed catalog column | Minor | The renamed-column kind (§8.2) |
| The trigger filter hides constraint triggers and leaves OIDs in internal names | Minor | Foreign-key triggers only; the OID in a name written as `#` (§6.2) |
| `RESTART` changes the `relfilenode` | Minor | Corrected (§6.2) |
| The `IF EXISTS` parent rule is over-generalized | Minor | The engine answers (§5.2) |
| Mutations' mode is unstated | Minor | Moot: one mode (§6.1) |
| The §6.4 example isn't prototype output; the prototype ran as a non-superuser | Minor | Labeled; *The prototype* above says who ran it |
| §5.4's arithmetic | Minor | Corrected |
| The full read triggers by case type | Minor | It triggers on any moved built-in row that defines a name (§6.3) |
| The collision mutation's "existing name" must stay stable | Minor | Dedicated collision targets (§4) |
| The generator is not in the edits check | Minor | Added (§7) |

## 6. Step 0

Step 0 rebuilt the table with the fixes of §4, from each pin's source. It also built the recorder from the prototype (clones and workers, the server settings, sites, sequence state, the readout, the shared-catalog check, the reversed second run), the generator, the checks, the case check CI runs, and the base fixture.

Step 0's table on 18.7 held 473 in-scope operations in 124 entry groups, and 28,312 (entry group, site) pairs at any depth, 9,170 of them within two calls. That was before the guards. Most of the deep pairs were the call graph's noise.

## 7. Batch 1: the column operations

Batch 1 started with ALTER TABLE's column operations, as the template for the rest: 526 hand-written cases, about 2,270 a release once generated. On 18.7 their 16 entry groups had 2,387 pairs:
- 509 shown by an answer;
- 1,878 waived (79%), by 322 waiver rows, most of them patterns over groups;
- none left.

### 7.1 The recordings

Revision 4 recorded day to day on 18 alone, and all seven releases at the end of a batch. The first recordings of every release (rows 1 to 5 under *Every recording*) were slow, and two were thrown away by intents that missed on old releases.

| Readout | All seven releases | Load |
| --- | --- | --- |
| Every row's key and `xmin` scanned, every user and moved row rendered and compared | 37.5 minutes | 60 and up |
| The same, with rows carried over unchanged skipped in the comparison | 13 minutes | About 100 |
| The transaction-ID readout (design §6.3) | 8.5 minutes | 35 to 48 |

The transaction-ID readout reads a catalog's changed rows by their `xmin` past a mark, and its removed rows from per-catalog counts. Two checks held it to the full readout:
- on 152 cases of 18.7, 78 of them with setup, its changes equalled a full read's;
- a verify run of all seven releases (`OMNI_RECORD=verify`) changed no answer.

A readout after a statement went from about 107 ms to 74 ms on 18.7. Rendering only the user rows that changed was considered and not done: a rename, a drop or a shadowing schema changes how other rows read without writing them. Recording only the cases whose inputs changed was rejected too (design D10).

### 7.2 What it found

What batch 1 found about PostgreSQL is in the answers and the difference file (*What PostgreSQL showed*). It found thirteen problems in the framework, which revision 5 answered:

| Finding | Answer | Built |
| --- | --- | --- |
| A recording of all seven releases took 38 minutes | The transaction-ID readout, and no rendering of carried-over rows (design §6.3) | Yes. 8.5 minutes; a verify run changed no answer |
| One wrong intent threw away a recording of every release | Checks of what the cases mean run on replay and don't keep answers from being written (§7) | Yes |
| The walk did not follow the statements a transform hands to the utility dispatch, so identity operations missed the sequence options' checks | Queued statements credited like internal subcommands; `init_params` a shared function (§3.2, §3.4) | Yes. Node guards on `DefineRelation` (§3.5); 37 new cases, covering ADD COLUMN, ADD IDENTITY and `@init_params` on 12 to 18 |
| Two input checks were outside the inventory: `parse_coerce.c`, `parse_oper.c` | Both added; an answer's site outside the inventory fails until it is added or listed in `outside.tsv` (§3.1, §7) | Yes |
| Shared code asked once per caller would repeat hundreds of pairs | Shared functions: `@transformExpr`, `@DefineIndex` (§3.4) | Yes |
| A case with two subcommands was credited to the wrong one | One subcommand per case; an interaction case names every operation, and a site is credited only to the one named group that reaches it; a check reads the tree (§5.1, §7) | Yes. Two cases became interaction cases |
| A waiver claimed a damaged catalog for a check a legal statement reaches on 12 | The stale-waiver check caught it. A note per waiver, and a try on 12 and 18 before waiving a reachable-looking site (§3.5, §9) | Yes |
| A sequence's new `relfilenode` from `RESTART` read as a table rewrite | The guard check reads tables only (§3.5) | Yes |
| The form check listed every form of operations that can never succeed | Operations no relation of their keyword can reach are skipped; others listed as always refused in `forms.tsv`; the clauses-on mutation for `IF EXISTS` (§5.3, §7) | Yes |
| The difference file repeated release-wide storage changes as real, case after case | Release changes in `changes.tsv` (§8.2) | Yes |
| A setup's effect was not recorded, so what it built differently read as the statement's difference | A setup file per family; setup differences (§6.4, §6.5, §8.2) | Yes |
| A check that depends on the OID a server assigns can't be recorded deterministically | Out of scope, stated (§1); its sites waived | Yes |
| The key scan kept a stale count when one of two identical built-in rows was removed | Counts per catalog in the transaction-ID readout (§6.3) | Yes |

The stories behind some of them:
- **The two intents.** A recording of all seven releases took 38 minutes, and the intent check then threw it away. In one run `at.drop_expression.not_generated` answered 55000 on 13 to 16, where its intent was written from 18. In the next, `at.set_options.equals` and `at.alter_column_options.equals` met PostgreSQL 12, which does not check an option name for `=`. Since revision 5, a check of what a case means fails the test but no longer keeps the answers from being written (design §7).
- **The waiver a case contradicted.** On 12, two `elog` checks are reached by a legal statement. `more than one owned sequence found` comes from an identity column with a second sequence `OWNED BY` it, followed by DROP IDENTITY or ALTER COLUMN TYPE. `unexpected object depending on column` comes from ALTER COLUMN TYPE on a foreign table with a stored generated column. Neither happens from 13 on. The first had been waived as a damaged catalog, until a case reached it.
- **The interaction case.** A case with ADD COLUMN and ALTER COLUMN TYPE, written to fail ALTER COLUMN TYPE's re-add, failed in ADD COLUMN's constraint instead, because PostgreSQL runs subcommands in passes. Its answer was credited to the wrong operation.
- **The rewrite guard.** The first guard check took `ALTER SEQUENCE … RESTART`, which an identity option set through ALTER TABLE runs, for a table rewrite. It reported 17 false failures a release on SET an identity option.
- **The form check's report.** Run as a report on 18.7, the form check named 106 operations:
  - 58 admit no relation of their keyword, and it listed every one of their forms;
  - 4 had no successful case. Three are under ALTER VIEW and always refused. The fourth, `ALTER TABLE … ALTER COLUMN … OPTIONS`, succeeds on a foreign table and needed a case;
  - 44 lacked a few forms, 189 in all, most of them the statement's own `IF EXISTS` under each keyword. The generator turned `[IF EXISTS]` on only for a missing object, where the statement does nothing. The clauses-on mutation fixed that.
- **Release changes.** From 14 a sequence has no row type, and from 18 a NOT NULL column has a `pg_constraint` row. Every case that made or dropped such an object showed it again: 164 of the 193 real lines from 13 to 14 were the sequence row type, and most of the 164 from 17 to 18 the NOT NULL constraint. With `changes.tsv`'s first seven rows, the real lines fell from 193 to 55 between 13 and 14, from 85 to 11 between 14 and 15, and from 164 to 41 between 17 and 18. Most of what was left were rows a setup made and the statement removed, which the setup files then explained.
- **The two missing inventory files.** A `CHECK` whose expression is not boolean is refused in `coerce_to_boolean` (`parse_coerce.c`). A domain's check that names an operator its new type lacks is refused in `op_error` (`parse_oper.c`). With the two files in, 18.7's reach grew by 720 pairs, 76 of them in `@transformExpr`. Batch 1's column operations gained 105: 2 shown by answers already, 84 waived, and 19 new cases, such as a `ROW(…)` coerced to a composite column through a DEFAULT, a USING or a generation expression, and a rebuilt CHECK that is no longer boolean.
- **Queued statements.** Crediting `CREATE SEQUENCE` to ADD IDENTITY at first gave its group 505 pairs on 18.7, since `CREATE SEQUENCE` builds its relation through `DefineRelation`. Most of `DefineRelation` checks what only CREATE TABLE's grammar sets. Guards that name statement nodes cut the group to 161 pairs.
- **The setup that read as the statement.** A case whose setup ran `SET NOT NULL` and whose statement dropped the column showed, on 18 alone, a NOT NULL constraint row going away. On 18, `SET NOT NULL` recursing to an inheritance child also reuses the parent's constraint name. Nothing recorded either until the setup files.

## 8. Step 1a

Step 1a built revision 5's framework changes before the rest of batch 1:
- queued statements in the walk, with `@init_params`;
- the inventory check with `parse_coerce.c` and `parse_oper.c`, and `outside.tsv`;
- the one-operation check, and interaction cases;
- the form check's skips, and `forms.tsv`;
- release changes (`changes.tsv`);
- setup files;
- trials on warm servers.

Its recording of every release failed twice before it passed (rows 6 to 8 under *Every recording*). It found three more problems:

| Finding | Answer | Built |
| --- | --- | --- |
| A role and an enum label were written as their OIDs, which the second recording's server assigns otherwise: the determinism check failed on four setups. Before that, on 18, `pg_identify_object` refused a `pg_enum` OID outright (`unsupported object class: 3501`) | Roles are named from `pg_authid`, which the readout does not otherwise read; `pg_enum`'s rows are named by their type and label (design §6.2) | Yes |
| Built-in objects of different catalogs share OIDs: genbki numbers each catalog's rows from 10000, and 714 OIDs belong to more than one catalog on 12. An operator class read as a type | Every OID column is named within the catalog it refers to, from `pg_get_catalog_foreign_keys` (§6.2) | Yes. 9 real lines between 14 and 15 were this |
| The tree reader stopped at the bare word `A_Expr` and `A_Const` write before their fields (`NULLIF`, `NULL`) | Read as a field (§7) | Yes |

## 9. The waves: batches 2 to 7 and the rest of batch 1

### 9.1 How a wave ran

Each wave split its batches' entry groups among five or six writers. A writer was an agent with a copy of the worktree and its own pair of warm servers, 12 and 18 (`OMNI_DDL_TRY_SLOT`). Every writer shared one brief, which grew a section after each wave with what the merge had taught. A writer:
1. read the source for its groups;
2. wrote cases, fixture objects, waivers and guards in files of its own;
3. tried them on 12 and 18 until its groups showed 0 uncovered;
4. ran one trial on all seven releases at the end;
5. returned a report: the objects and cases it added, the release differences it saw, the sites the inventory missed, and each guard, waiver and exemption with its reason.

The main thread then:
1. merged the drafts against a snapshot of the tree from the wave's start;
2. checked every name a setup creates against every fixture file;
3. ran a trial of every case on 12 and 18;
4. fixed what the merge broke;
5. recorded every release.

| Wave | Batches | Writers | Files, cases |
| --- | --- | --- | --- |
| 1 | The rest of batch 1 | constraints, relstate, partitions, storage, inherit | `at_constraints` 221, `at_relation_state` 154, `at_partitions` 158, `at_storage` 171, `at_inheritance` 269 |
| 2 | 2 and 4, and batch 1's missing forms | colforms, create_cols, create_parts, views_stats, indexes_seq, exprs | `at_column_forms` 79, `create_table` 437, `create_partitions` 227, `create_table_as` 139, `views_stats` 160, `indexes_sequences` 226, `expressions` 209 |
| 3 | 5 and 6 | types_comp, types_base_range, domains, functions, aggregates, trig_rule_policy | `types_composite_enum` 128, `types_base_range` 147, `domains` 139, `functions` 163, `aggregates` 105, `triggers_rules_policies` 218 |
| 4 | 7 | ext, fdw, operators, textsearch, pubmisc | `extensions` 163, `foreign_data` 102, `operators` 286, `textsearch_collations` 145, `publications_misc` 230 |
| 5 | 3, which needs every other family's objects | rename_rel, rename_obj, schema, owner, drop, comment | `rename_relations` 92, `rename_objects` 48, `set_schema` 151, `owner` 113, `drop` 227, `comment` 104 |

`alter_table` (585: batch 1's column operations and step 1a's cases) and `create_index` (3, from step 0) make up the rest of the 5,599.

The trial of every case on 12 and 18 after each merge took 5 minutes after wave 1 and 23 minutes after wave 5.

### 9.2 What the merges taught

The drafts merged cleanly line by line. They met in the database, which no writer's own trials could show:
- **The same name.** Two fixture files made one table, and a setup's `CREATE TABLE rel.t_unlogged` failed once another writer's fixture made `rel.t_unlogged`. Writers now name a fixture object for their share (`rel.t_cp_list`) and a setup's objects for their case, and the driver checks every name a setup creates against every fixture file.
- **A fixture object that changes other cases.** A table partitioned on a column of the base fixture's composite type made every `ALTER TYPE ty.ty_comp` case fail: a type a column uses cannot be altered. Since then a writer's fixture object depends only on objects of its own, and ALTER TYPE's cases got their own type.
- **Shared groups.** `@transformExpr`, `@DefineIndex` and `@init_params` reach most groups. In wave 2 each was given to one writer, who tried every case before counting what was left. From wave 3 the main thread kept them.
- **A waiver states a pair, not a path.** A writer waived `select_common_type_from_oids` for ADD COLUMN as unreachable, because ADD COLUMN's own call asks with noerror set. But an expression in the column's default calls a function, and that call reaches the same site with noerror unset. Coverage credits the case's own group for any path, so the waiver was wrong. Two waivers of this kind were replaced by cases (`ex.*_compat_no_common_type`, `ix.*.without_overlaps_no_equality`).
- **Two writers' waivers can contradict each other's cases.** A create_parts waiver said `process_owned_by` was unreachable for CREATE, and a create_cols case reached it. Only the merged trial showed this.
- **A trial runs the fixture check.** From wave 3, a trial compares each answer the answer files hold with what the case answers now. So a writer sees a fixture object that leaks into another case's answer before the merge.
- **Objects a database holds once.** An extension installs once per database, so in wave 4 one writer owned `postgres_fdw` and `file_fdw` and another every other contrib extension. A case that needs another share's extension creates it in its setup.
- **Shared catalogs.** A case may not create a role: the shared-catalog check fails it. The recorder creates the three roles cases use (`fx_owner`, `owner_a`, `owner_b`) on each server before the fixture.
- **Small traps** the brief collected: a trial pattern that ends a case id must end in `([./]|$)`, or the mutations drop out and the form check reports false gaps; an array literal `'{a}'` in a template reads as a marker, so write `'{"a"}'` or `ARRAY['a']`; a grammar error's format ends ` at or near %s`, and an intent must include it.

### 9.3 Framework findings

| Finding | Answer | Built |
| --- | --- | --- |
| The walk cut every arm of a switch on an object's class, so what ALTER … TYPE refuses by a dependent's class was in no group's reach | Dispatchers' arms stay cut; a switch on the statement's own object follows its class's arms; any other class switch follows every arm (design §3.5) | Yes. The table gained 295 reach rows on 18.7 and 181 on 12. Batch 1's groups needed three cases (a function body, a publication's WHERE and column list, a table's row type used by a column) and waivers for the rest |
| A variable or struct member named like a function (`Form_pg_operator oper`, `oper->objname`) read as a call of `oper()`, which gave four operator groups about 100 pairs they cannot reach | A name after `.` or `->`, or before `->`, `.`, `[` or a lone `=`, is no mention of a function (design Appendix A) | Yes. Six waivers of these pairs were deleted |
| Input PostgreSQL never checks itself fails in a catalog's unique index: an enum label given twice, a CHECK and a NOT NULL of one name on 18, two text search objects of one name | `_bt_check_unique` is listed in `outside.tsv` with the reason `catalog-key` (§3.1) | Yes |
| The detail of such an error names the OID the run gave the new object, and overloaded functions came out of the objects list in the server's order: a recording of every release failed its determinism check after 54 minutes | The numbers of a catalog key's detail from 16384 on are written `{oid}`; the objects list sorts by kind and detail too (§6.2) | Yes |
| `get_object_address` looks a name up again when an invalidation arrived meanwhile (objectaddress.c:1110), and another clone's CREATE DATABASE sends one. So the notice a `%TYPE` argument raises came once or twice: the final recording failed its determinism check on 12, for one case of 11,850, after 95 minutes | A notice repeated at once is written once (readout revision 3) | Yes |
| Temporary TOAST tables are named by their OID, and an error names `pg_temp_N`: a recording of batch 1 failed its determinism check on seven setups and two cases | Temporary TOAST tables are left out, and `pg_temp_N` and the clone's name are normalized in errors and notices (readout revision 2) | Yes |
| A readout change (`reltoastoptions`) made every committed answer differ, which the fixture check read as the fixture's doing | A readout revision in the answer index; answers of another revision are not compared, and every release records again (§7) | Yes |
| A setup's `SET search_path` changed how every view and statistics object of that schema deparses | The readout pins `search_path` to its default while it reads (§6.2) | Yes |
| Lookups that check a statement's input live outside the inventory's files: a wrapper or server by name (foreign.c), an index access method's routines (amapi.c), a cast by its types (lsyscache.c, from 13), a publication and a subscription by name (lsyscache.c, from 16), a new relation's descriptor (tupdesc.c), CREATE TABLE AS's checks (analyze.c), an operator class's options (indexam.c) | Each function added to `ddlFunctions` (§3.1) | Yes |
| The form check asked Rename TYPE for ALTER TYPE … RENAME ATTRIBUTE's forms, and ALTER EXTENSION … ADD for a `+1` no tree prints | RenameStmt's `relationType` names no operation's kind; a number's sign is dropped (§7) | Yes |
| A routine marker under AGGREGATE wrote `fn.w_plain()`, which the grammar refuses | After AGGREGATE, no arguments are written `(*)` (§5.2) | Yes, after three writers had worked around it with hand-written cases |
| Two markers of one kind in a template derived cases of one name, and the later answer replaced the earlier one without a word | The later ones are numbered (`…/type:text#2`) (§5.3) | Yes |
| A site whose message is no literal has no format, and an empty format in a waiver takes every site of the function | `~^$` takes the formatless site alone | Yes |
| Operators, operator classes and families, casts, transforms and user mappings are not in the objects list, so they take no marker and get no generated mutations | Their missing and collision cases are written by hand | No (*Not built*) |
| `kinds.tsv` has no representatives of the families batch 7 added, and no trigger, rule or policy child | The writers proposed them | No (*Not built*) |
| contrib's validators (postgres_fdw, file_fdw) and the text search templates' option checks are outside `src/backend`, so no case shows a refused option of theirs | Out of the inventory; every option a case sends is valid | No (*Not built*) |
| A system mutation under ALTER SCHEMA … RENAME renames `pg_catalog`, after which the readout cannot run | The template leaves the schema unmarked, and its cases are written by hand | No (*Not built*) |
| `get_object_address(OBJECT_EXTENSION)` inside ALTER EXTENSION and DEPENDS ON EXTENSION is not followed, so `extension "%s" does not exist` is in no group's reach there | Answers show it and credit nothing | No (*Not built*) |

### 9.4 What the writers reported

The writers' reports held more than the merges showed. Fixed during the merges:
- **Tree reading.** 16 prints a constraint's type as a word, and from 16 a node's dump prefixes its supertype's fields (`:base.relation`). PartitionStrategy's character constants (`'l'`, `'r'`, `'h'`, 16+) were read as 0, 1 and 2. Each broke the form check for whole operations. Two writers fixed the first two separately, and the merge kept one fix of each.
- **Forms one release cannot set.** On 16 an ALTER FOREIGN TABLE's `ADD CONSTRAINT` cannot set a constraint's `keys`, and `forms.tsv` has no releases column. The check now reads each case's tree from the newest release in its range and holds it to 18's grammar.
- **Waiver row 13** (`*`, `via:elog`, internal) was narrowed by three writers on their own, and the merge joined the three.

Lessons for the next round:
- **Site ordinals move between releases.** `validate_relation_kind` has no ordinal on 16 and is `#2` from 17, and `enforce_generic_type_consistency`'s ordinals shift too. A waiver that names one ordinal leaves another release's site uncovered. Name the function, or the format.
- **A guard is global.** One writer's guard cuts other writers' groups, and can empty a waiver of theirs, which then fails as taking nothing. Some writers declined to add guards for that reason. Guards are best added by the driver, after the merge.
- **A framework edit in one copy changes other writers' groups.** One writer's foreign.c addition gave four other writers' groups uncovered pairs, and two writers made the same lsyscache.c fix. Framework changes go through the driver.
- **Writers' copies go stale.** Most copies in waves 4 and 5 held answers of an older readout revision, so their fixture check compared nothing, and their fixture files were first checked at the merged replay. Copy the newest answer files into every copy before a wave starts.
- **A trial does not report a waiver that takes nothing.** The replay does. Five writers wrote their own checker.
- **One all-release trial per writer,** under the machine's load limit, meant some of the 13 to 17 numbers in reports were derived, not observed.
- **Waiver patterns are RE2,** which has no lookahead, so an exclusion is spelled out character by character. Row 18's `~^(%s|[a-z ]+) with OID %u does not exist$` misses the hyphen of `foreign-data wrapper`, and five writers added a row each instead. Widening it to `[a-z -]+` would take those five rows.

Generator limits the writers worked around, not fixed:
- an `integer[]` swap where the grammar takes only a simple type name (`SimpleTypename`, `any_name`) is a syntax error;
- a `{fn.…:sig}` marker on a function with an `internal` argument builds dependents whose setup fails;
- `dependents.tsv` cannot tell a partition from a table, or build a dependent on an unlogged table;
- a `skip` template gets no mutations;
- a system mutation can break the readout itself: `INHERITS (pg_class)` on a foreign table broke every catalog read after it in its clone, and the case now names a literal parent.

Setups that reach into the catalog or the server, to review:
- a pending DETACH is made by `UPDATE pg_inherits`;
- a TOAST table is renamed under `allow_system_table_mods`;
- large objects are made with fixed OIDs;
- an event trigger stays enabled during its case;
- a loopback `IMPORT FOREIGN SCHEMA` makes the clone's DROP DATABASE wait up to five seconds.

Judgment calls to confirm:
- CREATE TABLE AS's rewriter sites for a data-modifying WITH are waived as out of scope;
- SET TABLESPACE has no success case;
- writers kept their cases away from input checks in files outside the inventory, rather than add the files (listed under *Not built*).

## 10. Every recording

Every recording of all seven releases, each run twice on fourteen servers with four workers a server. Cases are 12's count. The time is the whole run's.

| # | Finished | Cases | Time | Result | Why, and what changed |
| --- | --- | --- | --- | --- | --- |
| 1 | 12-18 05:02 | 1,164 | 18 min | Passed | Batch 1's first column operations |
| 2 | 06:06 | 1,944 | 38 min | Failed | Intent: `at.drop_expression.not_generated` answered 55000 on 13 to 16. Intents got release ranges |
| 3 | 06:47 | 1,947 | 38 min | Failed | Intent: 12 does not refuse an option name holding `=`. After it, a missed intent no longer throws a recording away |
| 4 | 07:16 | 1,953 | 13 min | Passed | Rows carried over unchanged are skipped in the comparison |
| 5 | 07:44 | — | — | Passed | A verify run of the transaction-ID readout: no answer changed |
| 6 | 10:11 | 2,072 | 8.5 min | Failed | Determinism: a role's and an enum label's OIDs. Named from `pg_authid`, and by type and label |
| 7 | 10:22 | 2,072 | 8 min | Failed | The tree reader stopped at `A_Const`'s bare `NULL` |
| 8 | 10:38 | 2,072 | 9 min | Passed | Step 1a |
| 9 | 12:05 | 4,843 | 35 min | Failed | Determinism: temporary TOAST tables named by OID; `pg_temp_N` in two errors. Readout revision 2 |
| 10 | 14:37 | 8,109 | 54 min | Failed | Determinism: OIDs in a catalog key's detail (`enum.create.label_twice`, and on 18 `ct.create.constraint_name_check_not_null`); the objects list's order. `{oid}` and a total sort |
| 11 | 16:29 | 9,504 | 85 min | Passed | Batches 1, 2 and 4 to 7 |
| 12 | 18:36 | 11,850 | 96 min | Failed | Determinism, on 12 only: `dr.drop_function.type_reference`'s notice came twice in one run and once in the other. Readout revision 3 |
| 13 | 20:26 | 11,850 | 108 min | Passed | Every batch |

Before row 1, revision 4 recorded on 18 alone, family by family. One of those runs, ALTER COLUMN TYPE's on 12 and 18, also met data checks whose intents were written from 18 and `pg_identify_object` refusing a `pg_enum` OID on 18 (*Step 1a*).

What the failures have in common:
- **Four of the five failures after row 3 were the determinism check,** and each found a value the server picks: an OID in an owner column, an enum label's OID, a temporary TOAST table's name, an OID in a unique-key violation's detail, the number of times a lookup retried. None of them showed in a trial, which runs each case once. Only two runs on two servers with different counters find them.
- **A failure costs the whole recording.** The check compares the two runs after both end. Row 12 failed on one case of 11,850 on one release, after 96 minutes.
- **The machine was shared.** CI's runners, and during the waves up to six writers' warm servers, ran beside the recording. A case took 0.18 seconds of a release's run on 12 in step 1a's recording and 0.38 in the last one, as the fixture grew and the machine filled.

## 11. What PostgreSQL showed

The difference file holds every difference between neighboring releases (design §8.2). Its counts, in lines:

| Releases | Real | Rendering | Baseline | Wording | Representation | New column | Release change | Setup |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 12 → 13 | 226 | 0 | 26 | 168 | 600 | 352 | 0 | 3 |
| 13 → 14 | 982 | 0 | 350 | 126 | 0 | 15,676 | 633 | 137 |
| 14 → 15 | 130 | 0 | 11 | 1,787 | 0 | 1,497 | 294 | 82 |
| 15 → 16 | 336 | 214 | 56 | 137 | 0 | 38 | 216 | 22 |
| 16 → 17 | 302 | 0 | 36 | 176 | 11,108 | 39 | 0 | 6 |
| 17 → 18 | 389 | 0 | 82 | 247 | 0 | 1,593 | 648 | 97 |

No line was a renamed column. 741 cases and 72 setups have at least one real line. The families with the most real lines are CREATE EXTENSION, range types, CREATE TABLE, ALTER TABLE and publications.

The release changes, rows every object of a kind stores otherwise (`changes.tsv`):
- **From 14,** a sequence has no row type: no `pg_type` row, no `pg_depend` row tying one to it, and an empty `pg_class.reltype`.
- **From 15,** a generated column depends on the columns its expression uses through its default value, not directly.
- **From 16,** a view's `_RETURN` rule no longer depends normally on its own view.
- **From 18,** a NOT NULL column has a `pg_constraint` row and a `pg_depend` row for it.

Notable real differences, each pinned by the case named. They were found by the writers and checked against the difference file:

**Tables and columns**
- **12 only:** `SET UNLOGGED, SET LOGGED` in one statement is accepted (`at.set_unlogged.twice`).
- **From 13:** an option name holding `=` is refused in every `OPTIONS` list; 12 stores it (`cfdw.create.option_equals`).
- **From 15:** an UNLOGGED table's serial and identity sequences are unlogged too, and SET LOGGED or UNLOGGED changes them with the table (`ct.create.serial_unlogged`, `at.set_unlogged.identity`).
- **From 16:** when every `_name` spelling of an array type is taken, CREATE TABLE, TYPE, DOMAIN, VIEW and SEQUENCE add digits and succeed, where 12 to 15 fail with 42710 (`ct.create.array_type_name_exhausted`).
- **From 17:** a partitioned table takes a table access method and an EXCLUDE constraint (`at.set_access_method.partitioned`, `at.add_constraint.exclude_partitioned`), and `CREATE MATERIALIZED VIEW pg_temp.x` makes a temporary materialized view (`cmv.create_matview.temp_schema`).
- **From 18:** SET LOGGED or UNLOGGED on a partitioned table, which 12 to 17 accept and do nothing with, is refused, and so is `CREATE UNLOGGED TABLE … PARTITION BY` (`at.set_logged.partitioned`, `ctp.partition_by.unlogged`). `NULL` and `PRIMARY KEY` on one column conflict (`ct.create.null_primary_key`).

**Constraints, partitions, inheritance**
- **From 13:** a BEFORE ROW trigger on a partitioned table is accepted, and so is a whole-row OLD or NEW in its WHEN, which on 12 hits an XX000 check, also when a partition is attached later (`trig.create.partitioned_before`, `trig.clone.attach_old`).
- **15 only:** PRIMARY KEY USING INDEX takes a NULLS NOT DISTINCT index (`at.add_constraint.using_index_nulls_not_distinct`).
- **From 15:** a generated column's expression depends on its column internally (`changes.tsv`). So `LIKE … INCLUDING DEFAULTS` with `INHERITS` of the same generated column fails with 2BP01 (`ct.create.like_default_inherits_generated`).
- **From 16:** the generated-column inheritance rules reversed. A partition or a child may override its parent's expression, which 12 to 15 refuse, and a generated child column over a plain parent column is refused, which 12 to 15 accept (`ctp.partition_of.generated_own`, `ct.create.inherits_generated_plain_parent`).
- **From 17:** ADD COLUMN … IDENTITY on a partitioned table is accepted, and ATTACH PARTITION of a table with its own identity column is refused (`at.add_column.identity_partitioned`, `at.attach_partition.identity`).
- **From 18:**
  - A NOT NULL constraint is a named `pg_constraint` row. Its name can collide, it can be renamed and commented on by name, and DROP NOT NULL on an inherited column is refused (`at.add_column.not_null_name_taken`, `rncon.table.not_null`, `at.drop_not_null.inherited`).
  - A foreign key whose nondeterministic collations differ from the referenced key's is refused (`at.add_constraint.foreign_key_collation`).
  - A NOT VALID foreign key on a partitioned table, and DROP CONSTRAINT on ONLY the parent, are accepted. ADD PRIMARY KEY on ONLY a parent with children is refused. ALTER CONSTRAINT on a partition's inherited foreign key moves from XX000 to 55000 (`at.add_constraint.foreign_key_not_valid_partitioned`, `at.add_constraint.primary_key_only_parent`, `at.alter_constraint.partition`).

**Indexes, views, sequences**
- **From 14:** a sequence has no row type, so a type may take a sequence's name (`rnrel.sequence/collision:seq_rnr_new=type`). A view whose outer aggregate uses a nested CTE is refused (`ex.view_aggregate_nested_cte`).
- **From 15:** CREATE OR REPLACE VIEW refuses to change a column's collation (`cv.or_replace.collation`).

**Types and domains**
- **From 14:** CREATE TYPE … AS RANGE also makes a multirange type with its array, constructors and casts, about 36 catalog rows where 12 and 13 write 13 (`range.create`).
- **From 17:** OWNER TO on a range changes its multirange too, and OWNER TO on a multirange, which 14 to 16 accept, is refused (`own.type.range`, `own.type.multirange`). A domain's NOT NULL is a `pg_constraint` row: it can be dropped by name, and a NOT NULL and a CHECK cannot share one (`adom.drop_constraint.not_null`, `dom.create.not_null_name_taken`).
- **From 18:** `NOT NULL NOT NULL` on a domain is refused (`dom.create.not_null_twice`); GENERATED or IDENTITY on a domain moves from XX000 to 0A000 (`dom.create.generated_identity`); ADD NOT NULL NO INHERIT, accepted on 17, is refused (`adom.add_constraint.not_null_no_inherit`).

**Functions, triggers, rules**
- **From 14:** a procedure takes OUT parameters (`func.create.procedure.out`). A routine named without arguments that resolves to the wrong kind moves from 42809 to 42883 (`own.function.unspecified/kind:fn.f_plain=fn.p_plain`).
- **From 15:** renaming a trigger recurses to partitions, so renaming a partition's cloned trigger is refused: XX000 on 15 to 17, 0A000 on 18 (`rntrg.rename.partition_clone`).
- **From 16:** CREATE RULE … ON SELECT no longer turns a table into a view (`rule.create.select_table`).
- **From 17:** ALTER FUNCTION … SUPPORT fails with XX000 when the function has two `pg_depend` rows on its old support function. 12 to 16 succeed and delete both rows (`afunc.support_two_dependencies`).

**Extensions, foreign data, operators, collations, publications**
- **12 only:** CREATE LANGUAGE with a `pg_pltemplate` name uses the template and refuses a user handler that does not match it (`cplang.create.template_handler`).
- **12 and 13 only:** ALTER FOREIGN DATA WRAPPER … NO VALIDATOR also deletes the wrapper's dependency on its handler (`afdw.alter.no_validator`).
- **From 13:** a partitioned table can be added to a publication (`cpub.create.partitioned`).
- **From 14:** postfix operators are gone. CREATE OPERATOR with only LEFTARG is refused, and a `(type, NONE)` signature moves from 42883 to 42601 (`cop.create.postfix`, `dr.drop_operator.postfix`).
- **From 15:** CREATE COLLATION refuses a repeated LOCALE, and an ICU collation's `collcollate` is empty (`coll.create.locale_twice`, `coll.create.icu`). CREATE EXTENSION of an extension that is not available moves from 58P01 to 0A000 (`cext.create.not_available`). Pinned objects have no `p` rows in `pg_depend`, so renaming `pg_catalog.now()` touches one row fewer (`rnobj.function/system:fn.f_plain=pg_catalog.now()`).
- **From 17:** the array type of an extension's type gets its own membership row in `pg_depend` (`cext.create`).
- **From 18:** a stored generated column can be in a publication's column list (`cpub.create.generated_column_list`).

Found while writing cases, and pinned by no case:
- On 18, `pg_get_functiondef` fails on a function whose body is `RETURN row_number() OVER ()`, which would break the readout. Cases keep `{expr:}` out of `RETURN` bodies.
- On 17 and 18, a prefix operator's COMMUTATOR answers XX000.
- The images are Alpine's. On musl every locale reports UTF-8, and the ICU and contrib versions differ by image, which is one reason `collversion` is not read.

The values a server picks, which the determinism check found and the readout now writes as what they name or leaves out:
- `pg_attver` in `attoptions`, on 18;
- the OIDs of roles and enum labels;
- temporary TOAST tables' names, and the number in `pg_temp_N`;
- the OID in a catalog unique index's violation detail;
- how many times `get_object_address` retried a lookup, which decides how many times its notice is raised.

## 12. Running it

- **Servers.** A recording runs fourteen servers, two of each release, with four workers on each. Each writer's trial servers stay up between trials as `omni-ddl-try-<slot>-pg<release>`. A writer counted the running containers before its all-release trial, and waited while there were too many. Trial servers were removed after each wave.
- **Detached recordings.** From row 12, a recording could outlast the two hours a command of the session may run. It ran detached (`setsid nohup`), and wrote its exit code to a file beside its log.
- **The source.** Each pin's source is fetched once into `~/.cache/omni-enginetest/<hash>-REL_<tag>.tree/`. Regenerating the operation tables from it takes about six seconds.
- **A replay** of every case, with coverage, the difference file and every check that needs no server, takes about 16 seconds.
- **The writers' copies** of the worktree came to about 1 GB in all after the answer files were removed from them.

## 13. Not built

- **Markers** for operators, operator classes and families, casts, transforms and user mappings. Their missing and collision cases are hand-written; their kind, dependent and name-resolution mutations do not exist.
- **Kind families and dependents** beyond relations, types and routines. `kinds.tsv` has no constraint family, no representatives of batch 7's families, and no trigger, rule or policy child. `dependents.tsv` has none for a sequence (a column default, an owned-by column) or a key (a foreign key). The writers' proposals: `tablefunc`, `fdw_fd_plain`, `srv_fd_plain`, `op.opf_plain`, `op.opc_plain`, `am_op_plain`, `ts.tsp_plain`, `ts.tst_plain`, `ts.tsd_plain`, `ts.tsc_plain`, `ts.coll_plain`, `ts.conv_plain`, `pub_pm_plain`, `sch_pm_plain`, `lang_pm_plain`, and `drp.t_dr_hold`'s trigger, rule and policy.
- **contrib's option validators** and the text search templates' option checks, outside `src/backend`.
- **The system mutation of ALTER SCHEMA … RENAME,** which would rename `pg_catalog`.
- **`get_object_address(OBJECT_EXTENSION)`,** which the walk does not follow inside ALTER EXTENSION and DEPENDS ON EXTENSION.
- **Calls the walk cannot see,** through fmgr (a language's validator) and from grammar actions (`processCASbits`, `mergeTableFuncParameters`).
- **Input checks in files outside the inventory,** which the writers kept their cases away from: `regproc.c`, `parse_clause.c`, `makefuncs.c`, `functions.c`, `pl_handler.c`, `guc.c`, the text search dictionaries' `dict_*.c`, `pg_locale*.c` and `conv.c`. A writer measured that the rest of `acl.c` would add 750 to 915 pairs a release.
- **The generator's limits** under *What the writers reported*, and waiver row 18's hyphen.
- **Step 3:** writing omni's catalog state as the same rows, and comparing each change with the engine's (design D4).
