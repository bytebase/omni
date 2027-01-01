# One meaning per metadata field, in every engine

Status: 2026-12-30. Accepted, with the decisions in §7. All four steps of §6.2 are built in omni. Two things are left: the check of Redshift's late-binding views (§4), which needs a cluster, and Bytebase's part of each step (§6.1).

Every claim about code, and *today*, is omni `d41b93681`, before step 1, and Bytebase `08e02958cd`. A claim about a server says whether it was *measured* (§8) or is *assumed*.

## 1. Summary

A field of `proto/omni/metadata/database.proto` should mean the same thing whichever engine filled it. Today some do not:

| Field | MySQL family | PostgreSQL | Others |
| --- | --- | --- | --- |
| `TriggerMetadata.body` | What the trigger runs | The whole `CREATE TRIGGER` | CockroachDB, Oracle and SQL Server: the whole `CREATE TRIGGER` |
| `IndexMetadata.definition` | Empty | The whole `CREATE INDEX` | CockroachDB, Redshift: the same. SQL Server: `INCLUDE:` and `WHERE` text. Doris: a query. Cassandra, MongoDB: options as JSON. Every other engine: empty |
| `ViewMetadata.definition` | The query. MariaDB's ends in the check option | The query | SQL Server: the whole `CREATE VIEW`. MongoDB: options as JSON. The other engines: the query |
| `MaterializedViewMetadata.definition` | — | The query | Oracle: `BUILD … REFRESH … AS` and the query |

So shared code cannot read these fields without asking which engine wrote them. `metadata/describe` already does: it tests whether a trigger's body starts with `CREATE`.

The proposal is to store parts, give each part one meaning, and build a statement from the parts when one is needed. Fewer duplicates follow from that, but consistency is the reason.

[#2526](https://github.com/bytebase/omni/pull/2526) did this for the tables and views of six engines. This design finishes it for the smaller objects.

## 2. The rule

1. **One fact, one field.** A field means the same in every engine, and no fact is stored twice.
2. **Text only for what is text:** an expression, a view's query, the body of a trigger or an event, a routine's source.
3. **A whole `CREATE` only where the text is source code, or the server states nothing better.** §4 lists these. Beside the text, only the object's name and signature and what the text does not state are stored. The name field is the object's name, whatever the text says.
4. **A sync writes parts only, and does not fail on what it cannot read.** A statement is read clause by clause, so one that omni's parser refuses still gives its parts. The sync logs a clause no field holds, and the field that held whole statements is only ever read.

The cost is that a dump leaves such a clause out until it gets a field. The test that holds the written statement to the server's (§8) shows a new clause of the forms it covers when a new release is added to it. Writing the whole statement in that case would keep the clause, but then the old field could never be removed. A status omni does not know is stored as disabled, since an event left off does less harm than one turned on.

## 3. What changes

### 3.1 Engines disagree today

| # | Object | Engines to change | Before | After | Why |
| --- | --- | --- | --- | --- | --- |
| 1 | Event | MySQL, MariaDB, OceanBase | `definition`: a whole `CREATE EVENT`. MySQL's and MariaDB's is the server's, with its `DEFINER`; OceanBase's is built by the sync, without one | Schedule, start, end, status and `ON COMPLETION` in fields; `body` is the SQL it runs | The engines' strings differ, the name and comment are stored twice, and the schedule can only be read by parsing |
| 2 | Trigger | PostgreSQL, CockroachDB | `body`: the whole `CREATE TRIGGER`. PostgreSQL leaves `timing` and `event` empty | `timing`, `event`, level and condition in fields; `body` is `EXECUTE FUNCTION f()` | `body` is only what runs in MySQL, MariaDB and OceanBase, and PostgreSQL's timing can only be read by parsing |
| 3 | Trigger | Oracle, SQL Server | `body`: the whole `CREATE TRIGGER`. Oracle's is joined by the sync from the header and the code | Header in the fields of item 2; `body` is the code | The same, and the text can hold an old name on SQL Server |
| 4 | Index | PostgreSQL, CockroachDB, Redshift | Parts, and `definition`: the whole `CREATE INDEX` | Parts only, with `predicate`, `storing_columns` and what §3.4 adds | Every part but the filter and the options is stored twice, and the other engines store parts only |
| 5 | Index | SQL Server | `definition`: `INCLUDE:email WHERE ([status]='open')`, or `USING XML INDEX x FOR PATH` | `storing_columns`, `predicate`, and fields for the XML index | Spanner, OceanBase and Snowflake already use `storing_columns`, and Spanner `predicate` |
| 6 | Index | Cassandra | The options JSON in both `expressions` and `definition`; the primary key's columns in both too | The column in `expressions`, the other options in a field | The same text is stored twice, and `expressions` lists columns or expressions in every other engine |
| 7 | View | SQL Server | `definition`: the whole `CREATE VIEW` | `definition`: the query; column names, schema binding and check option in fields | `definition` is the query in 16 of the 19 engines with views, so reading a view's tables needs a special case here |
| 8 | View | MariaDB | `definition`: the query and `WITH CASCADED CHECK OPTION` | The option in `check_option`, as MySQL, TiDB, OceanBase and PostgreSQL store it | A field for it exists and four engines use it |
| 9 | View | MongoDB | `definition`: the options JSON | The source collection and the pipeline in fields | `definition` is a query elsewhere |
| 10 | Materialized view | Oracle | `definition`: `REFRESH COMPLETE ON DEMAND AS SELECT …` | `definition`: the query; the rest in `refresh`, as Databricks, StarRocks and Doris store it | A field for it exists and three engines use it |

The values below are from the recorded syncs. The field names under *after* are proposals, except the event's, which are built.

**Event**, MySQL:

```text
before  definition:     CREATE DEFINER=`root`@`%` EVENT `ev_daily_check` ON SCHEDULE EVERY 1 DAY
                        STARTS '2030-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE
                        DO BEGIN DELETE FROM orders WHERE total < 0; END

after   interval_value: 1
        interval_field: DAY
        starts:         2030-01-01 00:00:00
        status:         STATUS_DISABLED
        definer:        root@%
        body:           BEGIN DELETE FROM orders WHERE total < 0; END
```

**Trigger**, PostgreSQL. MySQL, MariaDB and OceanBase have the *after* shape already:

```text
before  body:      CREATE TRIGGER customer_touch BEFORE UPDATE ON app.customer FOR EACH ROW
                   WHEN ((old.name IS DISTINCT FROM new.name)) EXECUTE FUNCTION app.touch()

after   timing:    BEFORE
        event:     UPDATE
        level:     ROW
        condition: old.name IS DISTINCT FROM new.name
        body:      EXECUTE FUNCTION app.touch()
```

**Index**, SQL Server:

```text
before  expressions:     [status]
        definition:      INCLUDE:email WHERE ([status]='open')

after   expressions:     [status]
        storing_columns: [email]
        predicate:       ([status]='open')
```

**View**, SQL Server:

```text
before  definition: CREATE VIEW app.v_open_accounts AS
                    SELECT id AS acct_id, email AS acct_email FROM app.accounts WHERE status = 'open';

after   definition: SELECT id AS acct_id, email AS acct_email FROM app.accounts WHERE status = 'open'
```

#### Why SQL Server is split too

An earlier draft kept SQL Server's views and triggers whole, because `sys.sql_modules` holds the text as its author wrote it. Two things changed that:

- **The text can be wrong.** After `sp_rename` it still holds the old name (measured, §8). omni's dump copies it, so a renamed view, trigger or procedure comes back under its old name.
- **The query and the code can be cut out exactly.** They are the text after `AS`, comments included. What is lost is a comment or spacing before `AS`.

A view or trigger created `WITH ENCRYPTION` has no text to split. Today its `definition` is a comment saying so. After, the field is empty and the object is marked as having no text.

### 3.2 One engine has the object, and a fact is stored twice

| # | Object | Engine | Before | After |
| --- | --- | --- | --- | --- |
| 11 | Rule | PostgreSQL | The whole `CREATE RULE` in `definition` and again in `action` | `action` is what the rule does, as its comment says; `definition` empty |
| 12 | Event trigger | PostgreSQL | Parts, and a `definition` the sync builds from them | Parts only |
| 13 | Task | Snowflake | Parts, and all of `GET_DDL` in `definition` | Parts, the SQL it runs, and its settings |

### 3.3 Considered and left out

- **Doris rollup views stored as indexes.** `definition` is already only the query. A change would be a rename.
- **MongoDB index options.** The JSON repeats nothing and MongoDB has no other form for it. A change would be a rename.
- **ClickHouse's materialized views.** They are stored as tables, with the refresh clause in `ClickHouseMaterializedViewMetadata.refresh`. Using the shared field would mean moving the whole object to `MaterializedViewMetadata`.

*As built:* step 3 makes the first two after all, so that no sync writes `IndexMetadata.definition` and it is deprecated. Doris's query goes to `clauses`, after `AS`, and MongoDB's options to `options`.

### 3.4 Fields

Fields that exist and that more engines should fill: `predicate`, `storing_columns`, `type`, `descending`, `opclass_names` of an index, `timing` and `event` of a trigger, `check_option` of a view, `refresh` of a materialized view.

Fields to add. The event's are built; the other names are proposals:

| Message | New fields |
| --- | --- |
| `EventMetadata` | `definer`, `execute_at`, `interval_value`, `interval_field`, `starts`, `ends`, `status` (enabled, disabled, or disabled on a replica, which releases spell differently), `on_completion_preserve`, `body` |
| `TriggerMetadata` | `level` (row or statement), `condition`, `referencing`, the columns of `UPDATE OF`, and the enabled state of §3.6. PostgreSQL's constraint trigger adds whether it is one, its `FROM` table, `deferrable` and `initially_deferred`. SQL Server adds `EXECUTE AS` and `NOT FOR REPLICATION` |
| `IndexMetadata` | PostgreSQL: collation and nulls order of each key, `NULLS NOT DISTINCT`, storage parameters, tablespace, operator class parameters. CockroachDB: hash buckets and `PARTITION BY`. SQL Server: the XML index's kind and primary index |
| `ViewMetadata` | SQL Server's schema binding and `VIEW_METADATA`. MongoDB's source collection and pipeline |
| `TaskMetadata` | `body`, and the settings `SHOW TASKS` or the statement states |

Two existing fields also need one form:

- **`event` of a trigger.** SQL Server joins several with a comma, CockroachDB with ` OR `. The proposal is ` OR `, which is what a statement writes.
- **`timing` of a trigger.** Oracle's is `TRIGGER_TYPE`, such as `BEFORE EACH ROW`, which holds the level too. The level moves to `level`.

The `definition` fields that no engine fills any more are marked deprecated. They are not removed, because stored metadata holds them (§5).

### 3.5 Where the parts come from

The catalog, where it states them. A server's `CREATE` is still read where only it has a fact, and then parsed into fields. Two cases are known:

- **The body of a MySQL or MariaDB event.** `information_schema.EVENTS` states the schedule exactly but changes the body. For a body with `' it''s a\\\\b'`, MySQL 8.0.46 states `' it's a\\b'`, which no longer parses, and MariaDB 11.4.13 states `' it''s a\\b'`, which is another value (measured, §8). So the schedule comes from the table and the body from `SHOW CREATE EVENT`. The syncs already read the body of a trigger that holds a literal this way.
- **OceanBase** refuses `SHOW CREATE EVENT`, so its body comes from `information_schema.EVENTS`, as today. It keeps a literal as written (measured, §8). It leaves out the `BEGIN … END` around several statements, which the sync puts back. An event the account may not read has an empty body, and a dump leaves it out, as before.

PostgreSQL's catalog states each part of an index on its own (measured, §8), so nothing there needs parsing.

### 3.6 What the syncs lose today

Looking at the strings showed facts the metadata loses or a dump gets wrong. Each is fixed in the step that changes its object.

| Fact | Engines | Effect today |
| --- | --- | --- |
| A trigger is disabled | PostgreSQL, Oracle | The dump creates it enabled. PostgreSQL's `pg_get_triggerdef` gives the same text either way (measured). Oracle's sync does not read `STATUS` (read) |
| An object's new name | SQL Server: views, triggers, procedures, functions | The dump uses the old one (§3.1) |
| `REFRESH FAST` | Oracle | Stored as `FORCE`. Step 4 stores it. The dump still writes `FORCE`, because it writes no materialized view logs. A migration writes `FAST` |
| `ON PREBUILT TABLE` | Oracle | Dropped. Step 4 stores it. The dump still leaves it out, because the sync does not list the table under the view. A migration writes it |
| A trigger's `WHEN` condition | Oracle | Lost: `ALL_TRIGGERS` states it apart from the header (measured on 23ai), and the sync did not read it. Step 2 does |

**A trigger's state needs more than `disabled`.** PostgreSQL also has *always* and *replica only*. The proposal is one field with the values enabled, disabled, always and replica, where empty means *not recorded*. §5 says why that last one matters. SQL Server's `disabled` moves to it.

*As built:* step 2 keeps `disabled` and fills it for PostgreSQL and Oracle too. PostgreSQL's *always* and *replica only* are in `enable_mode`, which rules and event triggers have too. A trigger that an older sync of PostgreSQL or Oracle stored as its statement has an unknown state, and a comparison skips it. A trigger's rare clauses (`DEFERRABLE`, `FOLLOWS`, `EXECUTE AS`, `NOT FOR REPLICATION`) share one field, `clauses`, and `UPDATE OF` columns stay in `event`. SQL Server's events are joined with ` OR ` like every other engine's, and the comma of an older snapshot is still read.

*As built:* step 4 gives a view three fields. `lists_columns` says that a SQL Server view states its columns' names after its own, which `columns` holds. A dump cannot work it out: a list guessed for a `SELECT *` view older than a column of its table is refused. `clauses` holds SQL Server's `WITH` list, and `mongodb` a MongoDB view's source, stages and other options, such as a collation. A Snowflake task gets `body`, and `clauses` for those only `GET_DDL` states; the rest come from `SHOW TASKS`. The task's `definition` is deprecated and no sync writes it. A task the role may not read, or whose statement does not parse, has no `body`, and a dump writes a comment in its place. An encrypted SQL Server view keeps its comment in `definition`, since the server states no query, with what the system catalog does state in fields.

*As built:* step 3 adds three fields to an index: `collations`, `nulls_first` and `clauses`. No sync writes `definition`, and it is deprecated. An operator class's parameters are part of `opclass_names`. The rest follows one rule, so that a new setting or clause of an engine needs no new field:

| Field | Holds | Structure |
|---|---|---|
| `options` | The entries of a list of settings whose names the engine defines, such as `WITH (...)`, `OPTIONS (...)` or `SETTINGS` | A list of `name=value`, in the server's order |
| `clauses` | Any other SQL, also a setting that is a clause of its own, such as Snowflake's `CHANGE_TRACKING=TRUE` | A list, each clause one entry |

An index has both: `options: fillfactor=70` and `clauses: NULLS NOT DISTINCT`, or `clauses: USING XML INDEX [p] FOR PATH`. A MongoDB view's `options` stays one JSON document, since the proto check refuses a new structure under the same name. `engines/stored_statement_test.go` holds each name to its structure. PostgreSQL's `storage_parameters` and MySQL's `create_options` keep their names, because Bytebase releases have stored them.

*As built, after step 4:* every object is stored as its `CREATE` reads, so no engine needs a message of its own for it:

```
CREATE <kind> name (<columns>, <elements>) <partition_by> <clauses> AS <query>
ALTER ... name <alters>
```

| Field | Holds | Example |
|---|---|---|
| `kind` | The words between `CREATE` and the name, when they are not the plain ones | `TRANSIENT TABLE` (Snowflake) |
| `elements` | What stands beside the columns, keys and checks | `PROJECTION p (SELECT a ORDER BY b)` (ClickHouse) |
| `partition_by` | The whole clause that partitions a table | `PARTITIONED BY (ds)` (Hive) |
| `clauses` | Each other clause, starting with its keywords | `INTERLEAVE IN PARENT p ON DELETE CASCADE` (Spanner) |
| `query` | What follows `AS`, for a table | The query of a dynamic table (Snowflake) |
| `alters` | What only an `ALTER` sets | `SET TAG S.T='v'` (Snowflake) |

Keys and checks are in `indexes`, `foreign_keys` and `check_constraints` in every engine. An object that nothing but a dump reads, such as a file format, a row policy or a change stream, is an `ObjectMetadata` in `other_objects`, with its type, name and clauses. A renderer puts the clauses in the engine's order by the keywords they start with. A ClickHouse table that states no `PRIMARY KEY` has the key the server derives, with `is_constraint` unset, so a dump does not write it. A Hive `CHECK` of one column is stored as the table's, so a dump adds it with `ALTER TABLE`; Hive then states the same constraint.

- The parts come from the statement the server returns, split by the function that also reads an old snapshot, so no sync query changed.
- Each of the 189 PostgreSQL indexes in the sync goldens, built again from its parts, is the string `pg_get_indexdef` returned.
- There is no tablespace field: `pg_get_indexdef` never stated it.
- CockroachDB 24.1 does not state the operator class of a trigram index anywhere, so its dump still lacks it.
- Three other PostgreSQL faults are fixed on the way: the dump left out an index's collations and operator class parameters, the sync lost the subpartitions of a partition in another schema, and a migration could create a restored materialized view's index twice.

*As built, after step 4:* a view holds PostgreSQL's `security_invoker` (in `sql_security`, as `INVOKER`) and `security_barrier` (in `clauses`, as `WITH (security_barrier=true)`), which the sync did not read and a dump lost. MySQL and TiDB leave `algorithm` and `sql_security` empty for the defaults, as MariaDB does, and their dumps still write them. A Snowflake view no longer lists its own columns as its `dependency_columns`.

*As built, a last pass:* the fields that one engine's dump alone read are gone, and a fact that several engines have is stored the same way in each:

| Fact | Was | Is |
|---|---|---|
| A CockroachDB table's locality | `locality` | A table clause, `LOCALITY REGIONAL BY ROW` |
| A CockroachDB `UNIQUE WITHOUT INDEX` | `unique_constraints`, a message of its own | An index with the clause `WITHOUT INDEX` |
| A CockroachDB sequence's `VIRTUAL` and `PER NODE CACHE` | `virtual`, `node_cache_size` | Sequence clauses |
| The rest of an identity (SQL Server, Snowflake, Spanner) | `identity_options` | Column clauses |
| A PostgreSQL `CHECK` that is `NOT VALID` or `NOT ENFORCED` | Words at the end of `expression` | `not_validated` and `not_enforced`, as for a foreign key. `NO INHERIT` stays in `expression` |
| An identity column | `is_identity` in some engines | `is_identity` in every engine that has one |
| An index the planner may use | `visible` in some engines | `visible` in every engine |

A PostgreSQL snapshot that an older sync stored still reads the same. A CockroachDB one needs a new sync.

**The definer** is left out on purpose for functions, procedures, triggers and views in the MySQL family. Events were the exception: MySQL's and MariaDB's strings held it, and the restore script wrote it. Q1 in §7 settles it for all of them.

SQL Server's packed string also has a bug, though a rare one: with an included column named `last WHERE seen`, the dump writes `INCLUDE ([last]) WHERE seen b` (run on `d41b93681`). Item 5 removes it.

## 4. Exceptions

These keep the whole text:

| Object | Engines | Why |
| --- | --- | --- |
| Functions, procedures, packages | All | They are source code. They are consistent already, and their headers differ too much between engines to share fields |
| Policies, notebooks, Streamlit apps and the other kinds in `definedKinds` | Snowflake | The catalog does not state the parts, or states them as the statement would. No other engine has them |

An exception is written in the comment of its field and in the test of §6, and nowhere else.

SQL Server's procedures and functions stay whole, but the dump writes the name the metadata states in place of the one in the text.

Two things are close to an exception and need a look during the work:

- **PostgreSQL's `EXCLUDE` constraint** is stored with its `EXCLUDE` keyword. No other engine has one, so nothing disagrees.
- **Redshift's views** hold what `SHOW VIEW` answers. For a view `WITH NO SCHEMA BINDING` that is assumed to be the whole `CREATE VIEW`: `redshift/catalog` handles that form, but no recording has one. It needs a check on a real cluster, and if so the same split as item 7.

## 5. Metadata already stored

Bytebase keeps a snapshot of the metadata with each changelog and can compare a database with it. A resync does not change that snapshot, so omni has to read the old form for as long as the snapshots live.

Eight engines generate a migration from two snapshots: PostgreSQL, CockroachDB, MySQL, MariaDB, TiDB, OceanBase, SQL Server and Oracle. If one snapshot had the old form and the other the new, every trigger and index would look changed.

**omni reads both forms, in one place.** For each object, one function in the engine's catalog returns the parts: the fields, or the parts of the string that an older sync stored. Dumps, SDL, comparisons and text go through it, so old metadata needs no resync and no change in Bytebase. `analysis.MetadataUpgrader` does the same to a whole database in place, for a caller that shows the parts itself, as Bytebase's API will.

- No database needs a resync before it can be dumped or compared, unlike after #2526, because the old strings hold every fact the sync read.
- **What the old sync never read stays unknown.** An old PostgreSQL snapshot does not say which triggers were disabled. If that were read as *enabled*, a comparison would write `ENABLE TRIGGER` for a trigger someone turned off. So the facts of §3.6 need a *not recorded* value, and a comparison skips them when either side has it.
- A stored string is read the same way as the server's statement in a sync. One with no body is no `CREATE EVENT`, and is dumped as it is.
- **Bytebase reads stored metadata when it compares schemas, exports SDL or applies a declarative release.** A changelog's snapshot is never written again, and a database syncs on a schedule only where an interval is set, so the old form does not go away by itself. The dump text stored beside the metadata is shown as it is.
- **Bytebase's API has to carry the parts.** Its schema editor sends the metadata through `v1.EventMetadata`, which has only `definition`. An event that comes back without its parts stops the migration with an error, so that conversion has to change with the omni version.
- An earlier version of step 1 left the conversion to Bytebase, and failed on metadata that was not converted. That would have broken the dump of every stored schema with an event until Bytebase called it.
- The cost is a parse of each old string on each load until the database is synced again. Measured for step 3 on 10,000 old indexes: PostgreSQL's dump takes 0.09 s instead of 0.03 s, and CockroachDB writes the statements in 0.6 s instead of 0.4 s. A SQL Server index costs no parse.

The alternative is that each reader looks at the old string itself. About 20 files read `IndexMetadata.definition`, and each would hold both forms for good.

## 6. The work

### 6.1 Who has to change

- **Syncs** (`<engine>/driver`), which fill the fields.
- **Catalogs** (`<engine>/catalog`), which read them to dump and compare, and also write them when a script is replayed (`pg/catalog/metadata_apply.go`, `mssql/catalog/exec.go`, `mysql/catalog/database_metadata.go` and others). Both sides have to change together.
- **Reviews**: `pg/review` reads an index and a trigger.
- **`metadata/describe`**, which writes the objects as text.
- **Bytebase**:
  - Its API copies these fields in both directions (`backend/api/v1/database_converter.go`), so a field the API lacks is lost when a client sends metadata back. The API's index has no `predicate` today, its materialized view no `refresh`, and its event only `definition`.
  - Its UI shows `trigger.body` in the SQL editor and in the database page. For PostgreSQL it would show `EXECUTE FUNCTION f()` instead of the statement.

### 6.2 Steps

Each step is one pull request in omni, and one in Bytebase with the version bump.

| Step | Items | Why here |
| --- | --- | --- |
| 1 | Events (1), with the test and the conversion of §5 | Proves the approach on the smallest object |
| 2 | Rules (11) and event triggers (12) in one pull request, then triggers (2, 3), their enabled state, and SQL Server's names after a rename in the next | About 17 files read a trigger's text in `pg`, `cockroachdb`, `oracle` and `mssql` |
| 3 | Indexes (4, 5, 6) | The largest: about 20 files, and most of the new fields |
| 4 | Views (7, 8, 9), Oracle's materialized views (10), Snowflake's tasks (13) | Independent of the rest, and built before step 3 |

Redshift's part of item 4 is only to stop writing the string: nothing under `redshift/` reads it back.

### 6.3 Tests

- **No whole statement comes back.** `engines/stored_statement_test.go` holds each sync's golden files to this for tables and views. It now checks every string field of the metadata. The exceptions of §4 and the objects not yet done are listed in the test, an entry that no longer holds fails, and the list shrinks with each step. A golden without a trigger proves nothing about triggers, so each engine's corpus needs one of every kind it has.
- **Nothing is lost.** The dump and restore tests of each driver run on a corpus with every clause the new fields hold.
- **Old metadata still works.** Before a sync's golden changes, the old one is kept as a fixture. Converted, it must equal the new one.
- **No false difference.** Comparing an old snapshot of a schema with a new one of the same schema gives an empty migration, also when the schema has a disabled trigger. Checked once over the sync goldens of the eight engines that migrate, from before step 1 and after step 4, in both directions: only objects the corpus gained in between differ.
- **A renamed object keeps its new name.** SQL Server's dump and restore test renames a view, a trigger and a procedure first.

## 7. Decided

| | Question | Decision |
| --- | --- | --- |
| Q1 | What happens to the definer of an event, trigger or view in the MySQL family? | Store it in a field, and leave it out of the dump and the comparison for all of them. Writing it can break a restore: a trigger whose definer does not exist is created, and then every insert into its table fails; and an ordinary account may not create an object for another one (both measured). This changes the event, whose restore script wrote the definer, so a restored event runs as whoever restored it |
| Q2 | Does the old form get converted on load, or read by every reader? | By one function per object in omni, which every reader calls (§5) |
| Q3 | Does Bytebase's API keep `definition` for these objects? | No. It carries the parts, as omni does, and a page that shows a statement asks omni to write one. This changes what an API client sees, so it needs a line in Bytebase's release notes |
| Q4 | What does a dump do with a clause no field holds? | Leave it out, and log it in the sync (rule 4) |

## 8. What was measured

On 2026-12-30, on throwaway containers:

| Server | What | Result |
| --- | --- | --- |
| `mysql:8.0.46`, `mariadb:11.4.13` | An event with an interval, a start, an end, `ON COMPLETION PRESERVE`, `DISABLE`, a comment, and a body with a doubled quote and four backslashes | Each schedule column of `information_schema.EVENTS` held what `SHOW CREATE EVENT` states. The body did not (§3.5) |
| `mysql:8.0.46`, `mysql:8.4.13`, `mariadb:11.4.13`, OceanBase CE 4.3.5.6 | The events of each sync's corpus: one-time, recurring with bounds, a compound interval, a comment and a body with doubled quotes and backslashes | A dump restores each, and a second sync reads the same parts. OceanBase's `EVENT_DEFINITION` holds the body as written. No compound interval was tried on OceanBase |
| `mysql:5.7.16`, `8.0.46`, `8.4.13` and `9.7.4`, `mariadb:10.7.8`, `10.11.19`, `11.4.13` and `11.8.8` | 23 events: every compound unit, escapes in comments and bodies, `ANSI_QUOTES` and `NO_BACKSLASH_ESCAPES` | The statement written from the parts is `SHOW CREATE EVENT`'s, byte for byte, with three differences meant to be there: no `DEFINER`; `DISABLE ON SLAVE` where 8.4 writes `DISABLE ON REPLICA`, which older releases refuse; and one backslash in a comment under `NO_BACKSLASH_ESCAPES`, where the server writes two and a restore would keep both |
| `mysql:8.0.46`, `mysql:8.4.13` | An event `DISABLE ON SLAVE` | `STATUS` is `SLAVESIDE_DISABLED` on 8.0 and `REPLICA_SIDE_DISABLED` on 8.4. Both take `DISABLE ON SLAVE` |
| `mysql:8.0.46` | A trigger and an event whose definer does not exist | Both are created with a note (1449). An insert into the trigger's table then fails with error 1449 |
| `mysql:8.0.46` | An event for another account, created by an ordinary one | Refused with error 1227 |
| PostgreSQL 17 | A trigger before and after `DISABLE TRIGGER` | `pg_get_triggerdef` is the same; `tgenabled` changes from `O` to `D` |
| PostgreSQL 17 | An index with an expression key, collation, operator class, `DESC NULLS LAST`, `INCLUDE`, `NULLS NOT DISTINCT`, `fillfactor` and `WHERE` | `pg_index`, `pg_class`, `pg_opclass` and `pg_collation` state each part |
| Oracle 23ai | Materialized views with `REFRESH FAST ON COMMIT`, `BUILD DEFERRED` and `ON PREBUILT TABLE NEVER REFRESH` | `ALL_MVIEWS` states each |
| Snowflake 10.44 | Six tasks: a schedule, a condition, one and two predecessors, a finalizer, tags, six settings and a comment | The dump restores each and a second sync reads the same parts. Five statements are `GET_DDL`'s, without the database's name. In the sixth the comment follows the other settings, and its double quotes have no backslash |
| MongoDB 8.0.38 | A view with a collation | A dump restores it, and a second sync reads the same parts |
| SQL Server 2022 | A view and a trigger renamed with `sp_rename` | `sys.sql_modules` and `information_schema.VIEWS` still hold the old name |

Not measured: `SHOW VIEW` for a late-binding view on Redshift, and the cost of converting on load.
