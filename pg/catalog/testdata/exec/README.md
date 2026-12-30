# The DDL corpus

What PostgreSQL 12 to 18 do with each DDL statement, recorded and replayed without a server. The design is `docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md`; this file says how to work on the corpus. `TestDDLCorpus` in `pg/catalog` runs it; `pg/internal/ddlcorpus` records it, and `enginetest/ddlcorpus` holds what every engine's corpus shares: the case files and their intents, the templates, and the answer, setup and index files.

## Files

| File | Holds | Written by |
| --- | --- | --- |
| `cases/<family>.tsv` | The cases, one a row: `id`, `op`, `intent`, `releases`, `setup`, `statement` (design §5.1) | Hand |
| `fixture/NN-<name>.sql` | The fixture database every case runs on a clone of. `name.pgNN.sql` runs on NN and later, after `name.sql` | Hand |
| `kinds.tsv`, `swaps.tsv`, `dependents.tsv` | What the generator's mutations draw on (design §5.3) | Hand |
| `waivers.tsv` | The (entry group, site) pairs no case is asked for, each with a reason and a note (design §3.5) | Hand |
| `../../../testdata/ddl/guards.tsv` | Code that runs only under a condition, cut from the reach of the operations that cannot meet it (design §3.5) | Hand |
| `outside.tsv` | Sites outside the inventory an answer may show: checks of rows a setup wrote (`data`), and a catalog's unique index refusing a row the statement made (`catalog-key`) | Hand |
| `forms.tsv` | Forms the form check does not ask a success case to set | Hand |
| `changes.tsv`, `representations.tsv`, `aliases.tsv` | How the difference file classifies what changed between releases (design §8) | Hand |
| `answers/<family>.txt`, `setups/<family>.txt`, `index.tsv`, `objects/`, `baseline/` | The recorded answers | A recording |
| `differences.txt` | The differences between neighboring releases | `-update-differences` |
| `omni.tsv` | What omni's `catalog.Exec` does with each case on each release, beside what PostgreSQL did | `TestDDLCorpusExec` |

Never edit a recorded file by hand. The `go.mod` here holds no code: it keeps the corpus out of the module zip that Bytebase downloads, as `testdata/tapes/go.mod` does.

## Writing cases

A family's file starts with a comment saying what it holds. Each case:

- `id`: `<prefix>.<operation>[.<what it asks>]`, stable and never reused, unique across files.
- `op`: the operation as the table names it (`pg/testdata/ddl/REL_18_7/operations.tsv`, first column), such as `AlterTable TABLE AT_AddConstraint`, `Drop INDEX` or `CreateFunction`. An operation under another keyword is its own operation (`AlterTable VIEW AT_SetOptions`). A case of how two subcommands interact names both, joined by ` + `.
- `intent`: `success`; `skip` for a statement that succeeds and changes nothing; or the message format the case means to raise, as in the source (`cannot drop inherited column "%s"`), prefixed by its function where the format is not unique (`ATExecDropColumn: …`). One that differs by release is written `12-14 <format> | 15+ <format>`, and a release where it succeeds as `12 success | 13+ <format>`; a last part with no range holds on every release the parts before it leave out (`12 success | <format>`). An empty intent states none: the case asks what each release does, and gets no mutations.
- `releases`: `12+` when empty, else `15+`, `12-17`.
- `setup`: statements run and committed before the case, separated by `; `. It may `SET` a parameter for the session. Its effect is recorded (`setups/`).
- `statement`: one statement, a template (design §5.2). A success case marks what the generator may vary: `{rel.t_plain}`, `{srv_plain}` (a schema, or an extension, foreign data wrapper, server, publication, language, access method or event trigger), `{fn.f_plain:sig}` (a routine, written with its argument types; after `AGGREGATE` a routine of none is written `(*)`), `{rel.t_plain.b}`, `{new.column:c}`, `{type:integer}`, `{expr:a > 0}`, `{opts:fillfactor=70}`, `{coll:"C"}`, and the clauses `[IF EXISTS]`, `[IF NOT EXISTS]`, `[OR REPLACE]`, `[CASCADE]`, `[ONLY]`. A failure case is usually plain text. Operators, operator classes and families, casts, transforms and user mappings take no marker: their missing and collision cases are written by hand, as are those of a `skip` template, which gets no mutations.

The rules (design §5.1, §9):
- One subcommand a case, so its answer is the operation's.
- Each operation has success cases that together set every form its grammar writes (the form check, §7): each option, each clause that chooses a form.
- Each (entry group, site) pair the operation's group reaches is covered by a case whose answer shows the site, or guarded, or waived.
- A case fails a site through the fixture's objects or its own setup. A fixture object others can use goes in the fixture; one only this case needs goes in its setup.
- Every case runs as a superuser on its own clone, so permission checks, other sessions and concurrent drops are out of reach (waive them: `permissions`, `session`, `outside`).

## Waivers and guards

A waiver row is `group`, `site`, `format`, `releases`, `reason`, `note`:
- `group`: a group's name, `*` for every group, or `~` and a regular expression over group names (`~ AT_(AddColumn|AddIdentity)$`), or a shared group such as `@transformExpr`.
- `site`: a site's name as `sites.tsv` writes it (`ATExecDropColumn`, `transformColumnDefinition#2`), `via:elog`, or `*`.
- `format`: the exact format, empty for all of the site's formats, or `~` and a regular expression. A site whose message is no literal has no format; `~^$` takes it alone, where an empty format would take every site of its function.
- `reason`: `unreachable` (no statement of the group gets there: say why, citing the code), `out-of-scope`, `data` (needs rows the fixture does not hold), `session`, `permissions`, `outside` (another session), or `internal` (a check of a value PostgreSQL itself built).

Before waiving a site that a plain state might reach, try a case for it on 12 and 18. A waiver that an answer of its group contradicts fails the replay. A waiver that takes nothing fails too.

When one condition cuts the same code from many groups, write a guard instead (`pg/testdata/ddl/README.md` documents the columns), then regenerate the tables:

```bash
go test ./pg/internal/pgsource -run '^TestOperationTable$' -update
```

## Reading what a group reaches

`pg/testdata/ddl/REL_<tag>/reach.tsv` lists each group's sites with their depth. `groups.tsv` names each group's operations, and `sites.tsv` each site's file, line, SQLSTATE and formats, with the code the site sits under. To see why a group reaches a site, read the call chain down from the group's entry in the source, one depth at a time.

The PostgreSQL source of each pin is in `~/.cache/omni-enginetest/<hash>-REL_<tag>.tree/`, which `pgsource.Tree` fetches on first use.

## Trials

A trial runs the cases whose ids match a regular expression on warm servers of 12 and 18 and writes nothing (design §6.3):

```bash
OMNI_DDL_TRY='^at\.add_constraint' OMNI_DDL_TRY_SLOT=<yours> go test ./pg/catalog/ -run '^TestDDLCorpus$' -count=1 -v
```

For each case it prints the result, the site and which group's pair the site covers, and fails a case whose intent misses, whose syntax is wrong or that runs two subcommands. Then it prints each tried group's coverage from the trial's answers alone, with the pairs still uncovered, and the forms the tried success cases leave unset. Try every case of a group at once to read the group's real state. `OMNI_DDL_TRY_RELEASES=12,15,18` tries other releases. The servers stay up between trials as `omni-ddl-try-<slot>-pg<release>`; remove them with `docker rm -f` when done.

## Recording and replaying

A replay checks the cases against the answers, coverage and the difference file, with no server:

```bash
go test ./pg/catalog/ -run '^TestDDLCorpus$' -count=1 -v
```

A recording runs every case on every release twice, at the end of a batch, on a fixture change, on a readout change (raise `ReadoutRevision` in `pg/internal/ddlcorpus/files.go`) and on a pin bump. It starts fourteen servers and took 108 minutes for every batch on a shared machine, so run it where it can outlive your session, and check that no trial servers are left running first:

```bash
OMNI_RECORD=1 OMNI_DDL_RELEASES=all go test ./pg/catalog/ -run '^TestDDLCorpus$' -count=1 -v -timeout 200m
```

A change to some cases' rows alone (a new case, or a case's setup, statement or releases) records only those cases. `OMNI_DDL_CASES` is a regular expression over case ids; a mutation's id is its case's followed by `/`. It still records on two fresh servers per release, the second in reverse order, and still checks the shared catalogs. It replaces only the matched cases' answers on the releases `OMNI_DDL_RELEASES` names. Their setups are replaced too, except a setup another case still runs, which stays as it is. Every other answer is left as it is, and `index.tsv` and the difference file are written again:

```bash
OMNI_RECORD=1 OMNI_DDL_RELEASES=all OMNI_DDL_CASES='^(seq\.create_sequence\.array_names_exhausted|cv\.create\.too_many_columns)(/|$)' go test ./pg/catalog/ -run '^TestDDLCorpus$' -count=1 -v
```

Each case runs on its own clone of the fixture, so its answer depends only on the fixture, its setup and its statement, and a recording of some cases answers them as a recording of every case would. That holds only while nothing else that every answer depends on moved. So a recording of some cases is refused after a fixture change, a readout change or a pin bump. It is refused too when the cases asked for change which others run, as when a new case runs what another case's mutation ran and the mutation is dropped as a duplicate: it names those cases, which the pattern then takes in. A release whose baseline or objects come out otherwise than they are committed writes nothing. The form check needs every case's parse tree, so it runs only when every case records.

A recording whose server checks fail (the two runs disagree, a shared catalog changed, a setup statement failed, a fixture change moved an answer) writes nothing, and its log lists each line at fault. A missed intent or an uncovered pair fails the test but does not stop the answers from being written (design §7). What each earlier recording found is in `docs/specs/2026-12-17-pg-ddl-behavior-across-releases-record.md`.

Then rewrite the difference file and read what moved:

```bash
go test ./pg/catalog/ -run '^TestDDLCorpus$' -count=1 -update-differences
```

Then judge omni on the new answers:

```bash
OMNI_RECORD=1 go test ./pg/catalog/ -run '^TestDDLCorpusExec$' -count=1
```

## Holding omni to the answers

`TestDDLCorpusExec` runs every case on omni's catalog for each release from 12 to 18. For each release it:

1. creates the recording's roles;
2. loads the fixture into `NewWithVersion(release)`;
3. runs each case's setup and statement on a clone of that catalog.

Then it compares omni's result with that release's answer: whether the statement was taken, and the SQLSTATE it was refused with. It needs no server and runs the seven releases at once, in under a minute on an idle machine.

`omni.tsv` holds both results for every case. Each row is `id`, `releases`, `postgres`, `omni`. A run of neighboring releases with the same results shares one row. A statement of the fixture that omni refuses gets its own row, named `fixture/<file>:<line>`.

`postgres` is `ok` or a SQLSTATE. `omni` is one of:

- `ok`;
- a SQLSTATE;
- `syntax`, for a statement omni's parser refuses, which agrees with 42601;
- `error`, for a refusal that carries no SQLSTATE;
- `skip`, for a statement Exec does not run;
- `panic`;
- `setup:` followed by one of the above, when omni refuses the case's setup.

A row whose two results differ is a known difference. The test logs how many cases agree on each release.

A run fails when omni's result for a case moves:

- **A row that agreed and no longer does** is a regression. It is never written.
- **A known difference that closed, or turned into another one**, is committed with `-update-compat`:

  ```bash
  go test ./pg/catalog/ -run '^TestDDLCorpusExec$' -count=1 -update-compat
  ```

- **A case with no row, a row for a case the corpus no longer runs, or a row whose `postgres` result is not the answer's** means a recording changed the answers. Judge again with `OMNI_RECORD=1`, as above.

To read what omni gets wrong, filter the rows whose two results differ. For example, the statements PostgreSQL refuses and omni takes, on the releases each row names:

```bash
awk -F'\t' '$4 == "ok" && $3 != "ok"' omni.tsv
```

### What each statement changes

For a case that PostgreSQL and omni both take on a release, the test also compares what the statement changed. The recorded answer lists the catalog rows the statement added (`+`) and removed (`-`). omni reads the same rows from its catalog before and after the statement (`ddl_corpus_changes_test.go`) and names each one as the answers do, with `pg_identify_object`'s type and identity. This holds DROP ... CASCADE to the objects PostgreSQL drops, and CREATE to the dependencies PostgreSQL records.

The comparison covers these catalogs: `pg_namespace`, `pg_class`, `pg_type`, `pg_proc`, `pg_constraint`, `pg_index`, `pg_attrdef`, `pg_sequence`, `pg_attribute`, `pg_trigger`, `pg_rewrite`, `pg_policy`, `pg_extension`, `pg_inherits` and `pg_language`. It also covers the `pg_depend` rows between objects of those kinds, and the `pg_description` rows (comments) on them. It covers `pg_enum` (labels and their sort order), `pg_range` (subtype, collation, canonical and subtype-difference functions, multirange type), `pg_aggregate` (kind and number of direct arguments: the catalog does not keep an aggregate's support functions, transition types or initial values) and `pg_partitioned_table` (strategy, key columns, key collations and default partition; the key's operator classes are left with the operator catalogs, and its expressions with the texts). It covers the text search catalogs, `pg_ts_parser`, `pg_ts_template`, `pg_ts_dict`, `pg_ts_config` and `pg_ts_config_map` (which has no key, so a row is named by all its columns, its token type by the number the configuration's parser gives it), and `pg_conversion` (its encodings by the numbers `pg_enc` gives them), built-in objects among them, so that a change to a built-in configuration's map shows. Owners and privileges are compared too: the owner columns, as the role (the bootstrap superuser for one the catalog leaves unnamed); the ACL columns, which the readout builds from the grants the catalog records as aclupdate builds them (NULL while no grant was made, then `acldefault`'s entries, then each grantee's in the order the grants came, in `ACL_ALL_RIGHTS_STR` order); and the `pg_shdepend` rows of an owner other than the bootstrap superuser (`o`), of each role an ACL names but its owner (`a`), and of a policy's roles (`r`). An ACL that a REVOKE took back to its default reads as none in the catalog, which keeps no record that a grant was made. A comment is compared by the text an object is left with, as a row that comes: a built-in object comes with a description the catalog does not hold, so a COMMENT that changes it on the server sets one in the catalog. Comments on event triggers, collations, operators and their classes and families, which the catalog keeps but the readout does not name yet, are left out. It leaves out:

- every other catalog, among them operators, operator classes and families, access methods, casts, collations, statistics objects and publications, and the `pg_depend` rows that name an object of one of them;
- a row whose stored values did not change, only how a reference in it reads after a rename (`≈`): omni names every reference from the object it names, so such an echo of a rename holds nothing the renamed row does not;
- how many identical rows there are (`×N`);
- a row PostgreSQL removed and added again under the same name, as an index ALTER COLUMN TYPE rebuilds, which omni keeps; its new values cannot be held to omni's changes, which a row kept in place lists alone (`SkipRebuilt`).

Of a row a statement added, the test compares the values of the columns `comparedColumns` (`ddl_corpus_values_test.go`) lists for its catalog, written as the answers write them. Of a row it changed in place (`~`), it compares the new values of those of the columns that changed. A rename or SET SCHEMA is compared through the row's own name and schema columns (`relname`, `relnamespace`, `attname` and the rest). Each reference omni writes carries the key of the object it names, so that a row whose references only read otherwise is not counted as changed. `relnatts`, the expression texts and `connoinherit` are not compared in place (`notComparedInPlace` says why). An OID is written as the object's type and identity, `-` for none. A vector of OIDs is written as one object or a bracketed list. An array of another type is written as its text, NULL as `∅`, and a `"char"` of none as nothing. A column a release does not have (`attcompression` before 14, `tgparentid` before 13, `confdelsetcols` before 15, `conenforced` and `conperiod` before 18) is written only from the release that has it.

The readout writes some values from the catalog's structure, where PostgreSQL's value follows from what the catalog holds:

- the input, output, send, receive, analyze and subscript routines of an array, row, enum, range, multirange, domain or shell type;
- the columns of an index and of a sequence;
- a view's check option, as one of its reloptions;
- a table's `toast.*` options, as its TOAST table's (`reltoastoptions`);
- `connoinherit` of keys, exclusions, foreign keys and constraint triggers;
- an FK's `conindid`, from its dependency on the referenced index;
- the default `procost`, `prorows` and `relreplident`;
- `tgisinternal` of a trigger a partition cloned before 15;
- a dictionary's `dictinitoption`, as serialize_deflist writes its options: each name quoted as an identifier, a number bare, any other value as a literal.

It leaves out these columns:

- **The row's own key, which the header already holds:** `attrelid`, `indexrelid`, `seqrelid`.
- **Privileges the catalog records no grants of:** `lanacl`, and `pg_init_privs`.
- **Operators, operator classes and collations of keys, which are other catalogs:** `indclass`, `indcollation`, `conexclop`, `conpfeqop`, `conppeqop`, `conffeqop`.
- **Texts the catalog does not hold, and every stored parse tree's references (`... refs`):** `tgqual_text` (the catalog keeps a trigger's WHEN as text alone), `prosqlbody_text`, `typdefaultbin_text`, a rule's own `ruledef_text` (the catalog does not deparse a rule's actions).
- **State the catalog does not keep:** `atthasmissing`, `attoptions`, `attstattarget`, `relispopulated`, `relisshared`, `reltablespace`, `protrftypes`, `inhdetachpending`, `extconfig`, `extcondition`.

The readout writes the texts PostgreSQL's deparse writes from the catalog's own deparse, put in the forms PostgreSQL's functions build:

- `indexdef_text` as pg_get_indexdef: ON ONLY for a partitioned index, the access method, each key's collation, its operator class where it is not the default or has options, the options, its order, INCLUDE, NULLS NOT DISTINCT, WITH, and the predicate through `DeparseExpr`;
- a view's or materialized view's `ruledef_text` as pg_get_ruledef, around its query's deparse;
- `relpartbound_text` as pg_get_expr writes a bound, a datum quoted unless its key is a number or a boolean;
- `proargdefaults_text` as pg_get_function_arguments, the defaults through `DeparseExpr`;
- `prosrc` and `probin`;
- a domain's `typdefault`.

None of the texts is compared in place: a rename changes how they read, not what PostgreSQL stores.

omni keeps some facts in another form than pg_depend: a view's dependencies as the view's, a default's as its column's. The readout writes them as PostgreSQL's rows (`readoutDeps`), and adds the rows PostgreSQL records for what omni holds as structure: an object's schema, a row type's relation, a column's type, an extension's members, a dictionary's template, a configuration's parser and the dictionaries its map names. A text search object initdb made by SQL after pinning (the snowball template, its dictionaries and their configurations) is not pinned, so a dependency on it is recorded.

`omni_changes.tsv` lists every difference of a judged case. Each row is `id`, `releases`, `side` and `change`. The side is `pg` for a change only PostgreSQL made, or `omni` for one only omni made. The change is the answer's header line, with its mark. For a value, the line is followed by the column and the side's value (`+ pg_class  table rel.t  relpersistence = u`). A judged case with no row changes the same rows, with the same values, on both. The test logs, for each release, how many cases it judged and how many of them changed the same rows.

A run fails when a judged case's changes move:

- **A judged case that changed the same rows and no longer does** is a regression. It is never written.
- **A case whose differences closed or became others, a case newly judged (omni took it after refusing it), or a case no longer judged** is committed with `-update-compat`, as above.

To read what a DROP ... CASCADE leaves behind or takes too far:

```bash
awk -F'\t' '$1 ~ /cascade/' omni_changes.tsv
```
