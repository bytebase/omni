-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3
-- pin: v24.1 cockroachdb/cockroach:v24.1.0 sha256:cc4e3ee67104d6f6434c81b555d69d4eb319f8aa0c5495931ffbe9273adfc4b5 v24.1.0

== TestDriverOnOldestRelease v24.1#1
> exec
| -- The schema TestSyncDatabase syncs and the parity harness compares with
| -- Bytebase's driver. It covers each object kind CockroachDB's catalogs report,
| -- in the forms that change how the sync reads them.
|
| CREATE SCHEMA app;
< ok 0 -
> exec
| COMMENT ON SCHEMA app IS 'the application';
< ok 0 -
> exec
| CREATE SCHEMA "Mixed Case";
< ok 0 -
> exec
| CREATE SCHEMA audit;
< ok 0 -
> exec
| CREATE TYPE app.mood AS ENUM ('happy', 'sad', 'it''s complicated');
< ok 0 -
> exec
| COMMENT ON TYPE app.mood IS 'how it feels';
< error
| 42601 at or near "type": syntax error
| detail: source SQL:\nCOMMENT ON TYPE app.mood IS 'how it feels'\n           ^
> exec
| CREATE TYPE app.address AS (street STRING, city VARCHAR(50), zip INT8);
< ok 0 -
> exec
| CREATE SEQUENCE app.counter AS INT8 INCREMENT BY 5 MINVALUE -100 MAXVALUE 1000 START WITH 10 CACHE 3;
< ok 0 -
> exec
| CREATE SEQUENCE audit.big_seq AS INT8;
< ok 0 -
> exec
| -- A sequence the column it numbers owns.
| CREATE TABLE audit.tickets (id INT8 PRIMARY KEY, n INT8);
< ok 0 -
> exec
| CREATE SEQUENCE audit.ticket_seq OWNED BY audit.tickets.n;
< ok 0 -
> exec
| CREATE FUNCTION app.add(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT a + b $$;
< ok 0 -
> exec
| CREATE TABLE app.customer (
|     id INT8 PRIMARY KEY DEFAULT unique_rowid(),
|     alt_id INT8 UNIQUE,
|     email STRING NOT NULL,
|     name VARCHAR(50) COLLATE "en_US" NOT NULL DEFAULT 'anon',
|     mood app.mood DEFAULT 'happy',
|     home app.address,
|     tags STRING[] DEFAULT ARRAY[]::STRING[],
|     balance DECIMAL(12, 2) DEFAULT 0 CHECK (balance >= 0),
|     ratio FLOAT8,
|     small INT2,
|     created TIMESTAMPTZ DEFAULT now(),
|     CONSTRAINT customer_email_check CHECK (email != '')
| );
< ok 0 -
> exec
| COMMENT ON TABLE app.customer IS 'a customer';
< ok 0 -
> exec
| COMMENT ON COLUMN app.customer.email IS 'login';
< ok 0 -
> exec
| CREATE INDEX customer_name_idx ON app.customer (name DESC) STORING (balance);
< ok 0 -
> exec
| COMMENT ON INDEX app.customer@customer_name_idx IS 'names';
< ok 0 -
> exec
| CREATE TABLE app.orders (
|     id INT8 PRIMARY KEY,
|     customer_id INT8 NOT NULL REFERENCES app.customer(id) ON DELETE CASCADE ON UPDATE RESTRICT,
|     amount DECIMAL(10, 2) NOT NULL,
|     placed_at TIMESTAMP,
|     -- Computed columns: their expression is not a default.
|     amount_cents INT8 AS ((amount * 100)::INT8) STORED,
|     doubled DECIMAL AS (amount * 2) VIRTUAL,
|     CONSTRAINT orders_amount_positive CHECK (amount > 0)
| );
< ok 0 -
> exec
| COMMENT ON TABLE app.orders IS 'an order';
< ok 0 -
> exec
| CREATE INDEX orders_customer_idx ON app.orders (customer_id);
< ok 0 -
> exec
| COMMENT ON CONSTRAINT orders_customer_id_fkey ON app.orders IS 'its customer';
< ok 0 -
> exec
| -- pg_indexes states a hash-sharded index's STORING after its WITH, which
| -- CockroachDB's parser rejects.
| CREATE INDEX by_time ON app.customer (created) USING HASH STORING (ratio) WITH (bucket_count = 4);
< ok 0 -
> exec
| -- An index name is scoped to its table, so another table can reuse it.
| CREATE INDEX by_time ON app.orders (placed_at);
< ok 0 -
> exec
| COMMENT ON INDEX app.orders@by_time IS 'when placed';
< ok 0 -
> exec
| -- No primary key: CockroachDB adds a hidden rowid, which the sync marks
| -- invisible.
| CREATE TABLE audit.events (at TIMESTAMPTZ, note STRING);
< ok 0 -
> exec
| -- Storage parameters, row-level TTL among them, and ON UPDATE, which no
| -- catalog column states.
| CREATE TABLE audit.sessions (
|     id INT8 PRIMARY KEY,
|     touched TIMESTAMPTZ DEFAULT now() ON UPDATE now()
| ) WITH (ttl_expire_after = '30 days', ttl_job_cron = '@daily');
< ok 0 -
> exec
| CREATE VIEW app.customer_orders AS
|     SELECT c.id, c.name, o.id AS order_id, o.amount
|     FROM app.customer AS c JOIN app.orders AS o ON o.customer_id = c.id;
< ok 0 -
> exec
| -- pg_get_functiondef answers a procedure with its body alone.
| CREATE PROCEDURE app.touch_orders() LANGUAGE SQL AS $$ UPDATE app.orders SET amount = amount $$;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW app.order_totals AS
|     SELECT customer_id, sum(amount) AS total FROM app.orders GROUP BY customer_id;
< ok 0 -
> exec
| -- The first family outlives its last column.
| CREATE TABLE app.emptied (id INT8, gone STRING, kept STRING, FAMILY "First" (gone), FAMILY rest (id, kept), PRIMARY KEY (id));
< ok 0 -
> exec
| ALTER TABLE app.emptied DROP COLUMN gone;
< ok 0 -
> exec
| INSERT INTO app.customer (id, alt_id, email, name, mood, balance, ratio, small, created) VALUES
|     (1, 11, 'one@example.com', 'one', 'happy', 10.50, 1.5, 1, '2024-01-01 00:00:00+00'),
|     (2, 12, 'two@example.com', 'two', 'sad', 20.25, 2.5, 2, '2024-01-02 00:00:00+00');
< ok 2 -
> exec
| INSERT INTO app.orders (id, customer_id, amount, placed_at) VALUES
|     (1, 1, 10.50, '2024-02-01 12:00:00'),
|     (2, 1, 4.50, '2024-02-02 12:00:00'),
|     (3, 2, 20.25, '2024-02-03 12:00:00');
< ok 3 -
> exec
| ANALYZE app.customer;
< ok 0 -
> exec
| ANALYZE app.orders;
< ok 0 -
> exec
| CREATE TABLE app.big (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| INSERT INTO app.big SELECT generate_series(1, 100);
< ok 100 -
> exec
| ANALYZE app.big;
< ok 0 -

== TestDriverOnOldestRelease/activity v24.1#1
> query
|
| WITH waits AS (
| 	SELECT DISTINCT tw.session_id AS waiter, th.session_id AS holder
| 	FROM crdb_internal.cluster_locks AS w
| 	JOIN crdb_internal.cluster_locks AS h
| 		ON h.range_id = w.range_id AND h.lock_key = w.lock_key AND h.granted
| 	JOIN crdb_internal.cluster_transactions AS tw ON tw.id = w.txn_id
| 	JOIN crdb_internal.cluster_transactions AS th ON th.id = h.txn_id
| 	WHERE NOT w.granted AND tw.session_id != th.session_id
| ),
| target AS (
| 	SELECT max(session_id) AS session_id
| 	FROM crdb_internal.cluster_sessions
| 	WHERE application_name = $1 AND status != 'CLOSED'
| )
| SELECT
| 	s.session_id,
| 	(SELECT string_agg(holder, ',' ORDER BY holder) FROM waits WHERE waiter = s.session_id),
| 	COALESCE(NULLIF(s.active_queries, ''), s.last_active_query),
| 	lower(s.status),
| 	(SELECT q.database FROM crdb_internal.cluster_queries AS q WHERE q.session_id = s.session_id LIMIT 1),
| 	s.user_name,
| 	s.application_name,
| 	s.client_address,
| 	s.session_start,
| 	t.start,
| 	s.active_query_start
| FROM crdb_internal.cluster_sessions AS s
| LEFT JOIN crdb_internal.cluster_transactions AS t ON t.id::STRING = s.kv_txn
| WHERE s.status != 'CLOSED' AND (
| 	s.application_name = $1
| 	OR s.session_id IN (SELECT holder FROM waits WHERE waiter = (SELECT session_id FROM target))
| 	OR s.session_id IN (SELECT waiter FROM waits WHERE holder = (SELECT session_id FROM target))
| )
| ORDER BY s.session_id
: string
| omni-oldest-idle
< result
< column "session_id" "TEXT"
< column "string_agg" "TEXT"
< column "coalesce" "TEXT"
< column "lower" "TEXT"
< column "database" "TEXT"
< column "user_name" "TEXT"
< column "application_name" "TEXT"
< column "client_address" "TEXT"
< column "session_start" "TIMESTAMPTZ"
< column "start" "TIMESTAMP"
< column "active_query_start" "TIMESTAMPTZ"

== TestDriverOnOldestRelease/count_affected_rows v24.1#1
> exec
| ANALYZE app.customer; ANALYZE app.orders; ANALYZE app.big;
< ok 0 -
> query
| EXPLAIN INSERT INTO app.orders (id, customer_id, amount) VALUES (10, 1, 1.00)
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • insert fast path
< row
: string
|   into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
|   auto commit
< row
: string
|   FK check: customer@customer_pkey
< row
: string
|   size: 7 columns, 1 row
> query
| EXPLAIN INSERT INTO app.orders (id, customer_id, amount) SELECT id + 100, customer_id, amount FROM app.orders
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • root
< row
: string
| │
< row
: string
| ├── • insert
< row
: string
| │   │ into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
| │   │
< row
: string
| │   └── • buffer
< row
: string
| │       │ label: buffer 1
< row
: string
| │       │
< row
: string
| │       └── • render
< row
: string
| │           │
< row
: string
| │           └── • scan
< row
: string
| │                 estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
| │                 table: orders@orders_pkey
< row
: string
| │                 spans: FULL SCAN
< row
: string
| │
< row
: string
| └── • constraint-check
< row
: string
|     │
< row
: string
|     └── • error if rows
< row
: string
|         │
< row
: string
|         └── • lookup join (anti)
< row
: string
|             │ estimated row count: 0
< row
: string
|             │ table: customer@customer_pkey
< row
: string
|             │ equality: (customer_id) = (id)
< row
: string
|             │ equality cols are key
< row
: string
|             │
< row
: string
|             └── • scan buffer
< row
: string
|                   estimated row count: 3
< row
: string
|                   label: buffer 1
> query
| EXPLAIN INSERT INTO app.orders (id, customer_id, amount) VALUES (1, 1, 2.00) ON CONFLICT (id) DO UPDATE SET amount = excluded.amount
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • root
< row
: string
| │
< row
: string
| ├── • upsert
< row
: string
| │   │ into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
| │   │ arbiter indexes: orders_pkey
< row
: string
| │   │
< row
: string
| │   └── • buffer
< row
: string
| │       │ label: buffer 1
< row
: string
| │       │
< row
: string
| │       └── • render
< row
: string
| │           │
< row
: string
| │           └── • cross join (left outer)
< row
: string
| │               │ estimated row count: 1
< row
: string
| │               │
< row
: string
| │               ├── • values
< row
: string
| │               │     size: 6 columns, 1 row
< row
: string
| │               │
< row
: string
| │               └── • render
< row
: string
| │                   │
< row
: string
| │                   └── • scan
< row
: string
| │                         estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
| │                         table: orders@orders_pkey
< row
: string
| │                         spans: [/1 - /1]
< row
: string
| │
< row
: string
| └── • constraint-check
< row
: string
|     │
< row
: string
|     └── • error if rows
< row
: string
|         │
< row
: string
|         └── • lookup join (anti)
< row
: string
|             │ estimated row count: 0
< row
: string
|             │ table: customer@customer_pkey
< row
: string
|             │ equality: (upsert_customer_id) = (id)
< row
: string
|             │ equality cols are key
< row
: string
|             │
< row
: string
|             └── • scan buffer
< row
: string
|                   estimated row count: 1
< row
: string
|                   label: buffer 1
> query
| EXPLAIN UPSERT INTO app.customer (id, email) VALUES (3, 'three@example.com')
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • upsert
< row
: string
| │ into: customer(id, alt_id, email, name, mood, home, tags, balance, ratio, small, created, crdb_internal_created_shard_4)
< row
: string
| │ auto commit
< row
: string
| │ arbiter indexes: customer_pkey
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • cross join (left outer)
< row
: string
|         │ estimated row count: 1
< row
: string
|         │
< row
: string
|         ├── • values
< row
: string
|         │     size: 12 columns, 1 row
< row
: string
|         │
< row
: string
|         └── • render
< row
: string
|             │
< row
: string
|             └── • scan
< row
: string
|                   estimated row count: 0 (<0.01% of the table; stats collected 0 seconds ago)
< row
: string
|                   table: customer@customer_pkey
< row
: string
|                   spans: [/3 - /3]
> query
| EXPLAIN UPDATE app.orders SET amount = amount + 1 WHERE customer_id = 1
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • update
< row
: string
| │ table: orders
< row
: string
| │ set: amount, amount_cents, doubled
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • render
< row
: string
|         │
< row
: string
|         └── • index join
< row
: string
|             │ estimated row count: 2
< row
: string
|             │ table: orders@orders_pkey
< row
: string
|             │ locking strength: for update
< row
: string
|             │
< row
: string
|             └── • scan
< row
: string
|                   estimated row count: 2 (67% of the table; stats collected 0 seconds ago)
< row
: string
|                   table: orders@orders_customer_idx
< row
: string
|                   spans: [/1 - /1]
< row
: string
|                   locking strength: for update
< row
: string
|
< row
: string
| index recommendations: 1
< row
: string
| 1. type: index replacement
< row
: string
|    SQL commands: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (customer_id) STORING (amount, placed_at, amount_cents); DROP INDEX omni_testdriveronoldestrelease.app.orders@orders_customer_idx;
> query
| EXPLAIN UPDATE app.orders AS o SET amount = o.amount * 2 FROM app.customer AS c WHERE c.id = o.customer_id AND c.email = 'one@example.com'
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • update
< row
: string
| │ table: orders
< row
: string
| │ set: amount, amount_cents, doubled
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • render
< row
: string
|         │
< row
: string
|         └── • render
< row
: string
|             │
< row
: string
|             └── • lookup join
< row
: string
|                 │ estimated row count: 2
< row
: string
|                 │ table: customer@customer_pkey
< row
: string
|                 │ equality: (customer_id) = (id)
< row
: string
|                 │ equality cols are key
< row
: string
|                 │ pred: email = 'one@example.com'
< row
: string
|                 │
< row
: string
|                 └── • render
< row
: string
|                     │
< row
: string
|                     └── • scan
< row
: string
|                           estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|                           table: orders@orders_pkey
< row
: string
|                           spans: FULL SCAN
< row
: string
|
< row
: string
| index recommendations: 2
< row
: string
| 1. type: index creation
< row
: string
|    SQL command: CREATE INDEX ON omni_testdriveronoldestrelease.app.customer (email) STORING (alt_id, name, mood, home, tags, balance, ratio, small, created, crdb_internal_mvcc_timestamp, tableoid);
< row
: string
| 2. type: index replacement
< row
: string
|    SQL commands: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (customer_id) STORING (amount, placed_at, amount_cents); DROP INDEX omni_testdriveronoldestrelease.app.orders@orders_customer_idx;
> query
| EXPLAIN DELETE FROM app.orders WHERE id = 3
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete
< row
: string
| │ from: orders
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: [/3 - /3]
> query
| EXPLAIN DELETE FROM app.orders WHERE amount > 0 ORDER BY id LIMIT 1
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete
< row
: string
| │ from: orders
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • limit
< row
: string
|     │ count: 1
< row
: string
|     │
< row
: string
|     └── • filter
< row
: string
|         │ estimated row count: 3
< row
: string
|         │ filter: amount > 0
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 1 - 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN (SOFT LIMIT)
> query
| EXPLAIN DELETE FROM app.big WHERE id <= 50
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete range
< row
: string
|   from: big
< row
: string
|   spans: [ - /50]
> begin
< ok
> exec
| SET LOCAL optimizer_use_delete_range_fast_path = off
< error
| 42704 unrecognized configuration parameter "optimizer_use_delete_range_fast_path"
> rollback
< ok

== TestDriverOnOldestRelease/create_database v24.1#1
> exec
| CREATE ROLE oldest_owner
< ok 0 -
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| dump
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testdriveronoldestrelease
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> exec
| CREATE DATABASE "oldest_created" ENCODING "UTF8";
< ok 0 -
> exec
| ALTER DATABASE "oldest_created" OWNER TO "oldest_owner";
< ok 0 -
> query
| SELECT owner FROM [SHOW DATABASES] WHERE database_name = 'oldest_created'
< result
< column "owner" "NAME"
< row
: string
| oldest_owner
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| dump
: string
| UTF8
: string
| en_US.utf8
< row
: string
| oldest_created
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testdriveronoldestrelease
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> exec
| CREATE DATABASE "oldest_collated" ENCODING "UTF8" LC_COLLATE "C.UTF-8";
< ok 0 -
> exec
| ALTER DATABASE "oldest_collated" OWNER TO "oldest_owner";
< ok 0 -
> query
| SELECT owner FROM [SHOW DATABASES] WHERE database_name = 'oldest_collated'
< result
< column "owner" "NAME"
< row
: string
| oldest_owner

== TestDriverOnOldestRelease/dump default#1
> exec
| -- The schema TestDump dumps and restores.
|
| CREATE SCHEMA app;
< ok 0 -
> exec
| COMMENT ON SCHEMA app IS 'the application';
< ok 0 -
> exec
| CREATE TABLE app.parent (
|     id INT8 PRIMARY KEY,
|     label STRING NOT NULL
| );
< ok 0 -
> exec
| COMMENT ON TABLE app.parent IS 'a parent';
< ok 0 -
> exec
| COMMENT ON COLUMN app.parent.label IS 'the label';
< ok 0 -
> exec
| CREATE TABLE app.child (
|     id INT8 PRIMARY KEY,
|     parent_id INT8 NOT NULL REFERENCES app.parent(id) ON DELETE CASCADE ON UPDATE RESTRICT,
|     note STRING DEFAULT 'note'
| );
< ok 0 -
> exec
| CREATE INDEX child_note_idx ON app.child (note);
< ok 0 -
> exec
| CREATE VIEW app.child_view AS
|     SELECT c.id, c.note, p.label
|     FROM app.child AS c JOIN app.parent AS p ON p.id = c.parent_id;
< ok 0 -
> exec
| CREATE SEQUENCE app.counter AS INT8 INCREMENT BY 2 START WITH 10;
< ok 0 -
> exec
| CREATE TABLE app.ticket_use (id INT8 PRIMARY KEY, seat INT8);
< ok 0 -
> exec
| CREATE TABLE app.ticket (
|     id INT8 GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000) PRIMARY KEY,
|     seat INT4 GENERATED BY DEFAULT AS IDENTITY,
|     note STRING,
|     body STRING,
|     FAMILY hot (id, seat, note),
|     FAMILY cold (body)
| );
< ok 0 -
> exec
| COMMENT ON TABLE app.ticket IS 'a ticket';
< ok 0 -
> exec
| -- A sequence OWNED BY an identity column besides the identity's own.
| CREATE SEQUENCE app.extra OWNED BY app.ticket.id;
< ok 0 -
> exec
| -- A renamed identity sequence, called by a table created before its own.
| ALTER SEQUENCE app.ticket_seat_seq RENAME TO app.seat_numbers;
< ok 0 -
> exec
| ALTER TABLE app.ticket_use ALTER COLUMN seat SET DEFAULT nextval('app.seat_numbers');
< ok 0 -
> exec
| -- A default calling its own table's identity sequence.
| CREATE TABLE app.self_ref (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY);
< ok 0 -
> exec
| ALTER SEQUENCE app.self_ref_id_seq RENAME TO app."Self Seq";
< ok 0 -
> exec
| ALTER TABLE app.self_ref ADD COLUMN v INT8 DEFAULT nextval('app."Self Seq"');
< ok 0 -
> exec
| -- An identity table pulled ahead of a standalone sequence its default calls.
| CREATE TABLE app.early (id INT8 PRIMARY KEY, v INT8);
< ok 0 -
> exec
| CREATE TABLE app.owner2 (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, w INT8);
< ok 0 -
> exec
| ALTER TABLE app.early ALTER COLUMN v SET DEFAULT nextval('app.owner2_id_seq');
< ok 0 -
> exec
| CREATE SEQUENCE app.later_seq;
< ok 0 -
> exec
| ALTER TABLE app.owner2 ALTER COLUMN w SET DEFAULT nextval('app.later_seq');
< ok 0 -
> exec
| ALTER TABLE app.owner2 ADD COLUMN x INT8;
< ok 0 -
> exec
| ALTER TABLE app.owner2 ALTER COLUMN x SET ON UPDATE nextval('app.later_seq');
< ok 0 -
> exec
| -- Two tables whose defaults call each other's identity sequence.
| CREATE TABLE app.ping (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, peer INT8);
< ok 0 -
> exec
| CREATE TABLE app.pong (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, peer INT8 DEFAULT nextval('app.ping_id_seq'));
< ok 0 -
> exec
| ALTER TABLE app.ping ALTER COLUMN peer SET DEFAULT nextval('app.pong_id_seq');
< ok 0 -
> exec
| -- User-defined types, one of them with no value. 24.1 has no COMMENT ON TYPE, so
| -- none has a comment.
| CREATE TYPE app.mood AS ENUM ('sad', 'it''s ok');
< ok 0 -
> exec
| CREATE TYPE app.nothing AS ENUM ();
< ok 0 -
> exec
| CREATE TYPE app.pair AS (a INT8, b STRING);
< ok 0 -
> exec
| -- Type modifiers no catalog table states.
| CREATE TABLE app.typed (
|     id INT8 PRIMARY KEY,
|     names VARCHAR(9)[],
|     sizes DECIMAL(5,2)[],
|     moods app.mood[],
|     feeling app.mood DEFAULT 'sad',
|     span INTERVAL HOUR TO SECOND,
|     tick INTERVAL(3),
|     at TIMESTAMP(3),
|     clock TIME(2),
|     code STRING(7),
|     city STRING(7) COLLATE de
| );
< ok 0 -
> exec
| -- Index parameters no catalog table states.
| CREATE TABLE app.spots (
|     id INT8 PRIMARY KEY,
|     spot GEOMETRY,
|     INVERTED INDEX spots_spot_idx (spot) WITH (s2_max_level = 15, geometry_min_x = 0)
| );
< ok 0 -
> exec
| CREATE TABLE app.sharded (id INT8 PRIMARY KEY, n INT8, INDEX sharded_n_idx (n) USING HASH);
< ok 0 -
> exec
| -- Constraints not validated, on a table of a cycle of foreign keys. None has a
| -- comment: one on a constraint not validated makes CockroachDB's own
| -- pg_description fail in every database of the cluster.
| CREATE TABLE app.left_side (id INT8 PRIMARY KEY, other INT8, n INT8 CONSTRAINT left_n_small CHECK (n < 100));
< ok 0 -
> exec
| COMMENT ON CONSTRAINT left_n_small ON app.left_side IS 'a check';
< ok 0 -
> exec
| CREATE TABLE app.right_side (id INT8 PRIMARY KEY, other INT8 REFERENCES app.left_side (id));
< ok 0 -
> exec
| ALTER TABLE app.left_side ADD CONSTRAINT left_other_fkey FOREIGN KEY (other) REFERENCES app.right_side (id) NOT VALID;
< ok 0 -
> exec
| ALTER TABLE app.left_side ADD CONSTRAINT left_n_check CHECK (n > 0) NOT VALID;
< ok 0 -
> exec
| -- Unique constraints without an index, which only this setting lets a session
| -- create, one of them on a column the server's own statements leave unquoted.
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE TABLE app.members (
|     id INT8 PRIMARY KEY,
|     email STRING UNIQUE WITHOUT INDEX,
|     "Team Id" INT8,
|     active BOOL,
|     CONSTRAINT one_team UNIQUE WITHOUT INDEX ("Team Id", email) WHERE active,
|     CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX ("Team Id")
| );
< ok 0 -
> exec
| ALTER TABLE app.members ADD CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID;
< ok 0 -
> exec
| CREATE TABLE app.badges (id INT8 PRIMARY KEY, email STRING REFERENCES app.members (email), code STRING CONSTRAINT badge_code UNIQUE);
< ok 0 -
> exec
| -- Comments on constraints apart from those on their indexes, and on the hidden
| -- key of a table that has none.
| COMMENT ON CONSTRAINT one_team ON app.members IS 'one member a team';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT members_pkey ON app.members IS 'the member';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT badge_code ON app.badges IS 'the constraint';
< ok 0 -
> exec
| COMMENT ON INDEX app.badges@badge_code IS 'the index';
< ok 0 -
> exec
| CREATE TABLE app.keyless (a INT8);
< ok 0 -
> exec
| COMMENT ON COLUMN app.keyless.rowid IS 'the hidden column';
< ok 0 -
> exec
| COMMENT ON INDEX app.keyless@keyless_pkey IS 'its index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT keyless_pkey ON app.keyless IS 'its key';
< ok 0 -
> exec
| -- Sequence options no catalog table states.
| CREATE SEQUENCE app.per_node PER NODE CACHE 16;
< ok 0 -
> exec
| CREATE SEQUENCE app.unordered VIRTUAL;
< ok 0 -
> exec
| CREATE TABLE app.numbered (
|     id INT8 GENERATED ALWAYS AS IDENTITY (VIRTUAL) PRIMARY KEY,
|     n INT8 GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20)
| );
< ok 0 -
> exec
| -- A table whose schema is locked, which 24.1 lets nothing else change.
| CREATE TABLE app.locked (id INT8 PRIMARY KEY, parent_id INT8 REFERENCES app.parent (id), INDEX locked_parent_idx (parent_id));
< ok 0 -
> exec
| ALTER TABLE app.locked SET (schema_locked = true);
< ok 0 -
> exec
| CREATE TABLE app.expiring (id INT8 PRIMARY KEY, gone TIMESTAMPTZ) WITH (ttl_expiration_expression = 'gone');
< ok 0 -
> exec
| -- Routines, each called by an object created before it.
| CREATE TABLE app.calls (id INT8 PRIMARY KEY, v INT8);
< ok 0 -
> exec
| CREATE FUNCTION app.next_value(n INT8) RETURNS INT8 LANGUAGE SQL AS 'SELECT n + 1';
< ok 0 -
> exec
| ALTER TABLE app.calls ALTER COLUMN v SET DEFAULT app.next_value(1);
< ok 0 -
> exec
| CREATE PROCEDURE app.reset_calls() LANGUAGE SQL AS 'DELETE FROM app.calls WHERE id > 0';
< ok 0 -
> exec
| -- A view that came to read a table and a view created after it.
| CREATE VIEW app.a_view AS SELECT id FROM app.parent;
< ok 0 -
> exec
| CREATE TABLE app.z_table (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE VIEW app.z_view AS SELECT id FROM app.z_table;
< ok 0 -
> exec
| CREATE OR REPLACE VIEW app.a_view AS SELECT id FROM app.parent WHERE id IN (SELECT id FROM app.z_view);
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW app.stored AS SELECT id FROM app.a_view;
< ok 0 -
> exec
| -- A quoted name.
| CREATE TABLE app."T ""q"" x" (id INT8 PRIMARY KEY, "Col A" STRING COLLATE en, j JSONB, INVERTED INDEX "J idx" (j));
< ok 0 -
> exec
| INSERT INTO app.parent VALUES (1, 'one');
< ok 1 -
> exec
| INSERT INTO app.child VALUES (1, 1, 'note');
< ok 1 -
> exec
| ANALYZE app.parent;
< ok 0 -
> exec
| ANALYZE app.child;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 25.2
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| dump
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| the application
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| app
: string
| T "q" x
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| Col A
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: string
| en
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| j
: string
| jsonb
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| jsonb
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| a_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| code
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| calls
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| calls
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| app.next_value(1)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| note
: string
| text
: null
: null
: null
: int64 3
: string
| 'note'
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| note
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| label
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| early
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| early
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| gone
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| keyless
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: string
| the hidden column
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| Team Id
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| active
: string
| boolean
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| bool
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| numbered
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.numbered_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| numbered
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.numbered_n_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| owner2
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| owner2
: string
| w
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.later_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| owner2
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| parent
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| parent
: string
| label
: string
| text
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| text
: string
| the label
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ping
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ping
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| pong
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| pong
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| right_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| right_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| self_ref
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| self_ref
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| crdb_internal_n_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16)
: string
| v
: string
|
< row
: string
| app
: string
| spots
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| spots
: string
| spot
: string
| geometry
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| geometry
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ticket_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| ticket
: string
| seat
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ticket
: string
| note
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| body
: string
| text
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_use
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_use
: string
| seat
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| names
: string
| ARRAY
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _varchar
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| sizes
: string
| ARRAY
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| moods
: string
| ARRAY
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| app
: string
| _mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| feeling
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| 'sad'
: string
| YES
: null
: string
| app
: string
| mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| span
: string
| interval
: null
: null
: null
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| tick
: string
| interval
: null
: null
: null
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| at
: string
| timestamp without time zone
: null
: null
: null
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamp
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| clock
: string
| time without time zone
: null
: null
: null
: int64 9
: null
: string
| YES
: null
: string
| pg_catalog
: string
| time
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| code
: string
| text
: int64 7
: null
: null
: int64 10
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| city
: string
| text
: int64 7
: null
: null
: int64 11
: null
: string
| YES
: string
| de
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| z_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| z_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| J idx
: string
| CREATE INDEX "J idx" ON dump.app."T ""q"" x" USING gin (j)
: string
| CREATE INVERTED INDEX "J idx" ON app."T ""q"" x" (j)
: null
: null
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON dump.app."T ""q"" x" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON app."T ""q"" x" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| CREATE UNIQUE INDEX badge_code ON dump.app.badges USING btree (code ASC)
: string
| CREATE UNIQUE INDEX badge_code ON app.badges (code ASC)
: null
: string
| the index
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| CREATE UNIQUE INDEX badges_pkey ON dump.app.badges USING btree (id ASC)
: string
| CREATE UNIQUE INDEX badges_pkey ON app.badges (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| calls
: string
| calls_pkey
: string
| CREATE UNIQUE INDEX calls_pkey ON dump.app.calls USING btree (id ASC)
: string
| CREATE UNIQUE INDEX calls_pkey ON app.calls (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| child
: string
| child_note_idx
: string
| CREATE INDEX child_note_idx ON dump.app.child USING btree (note ASC)
: string
| CREATE INDEX child_note_idx ON app.child (note ASC)
: null
: null
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON dump.app.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON app.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| CREATE UNIQUE INDEX early_pkey ON dump.app.early USING btree (id ASC)
: string
| CREATE UNIQUE INDEX early_pkey ON app.early (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON dump.app.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON app.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON dump.app.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON app.keyless (rowid ASC)
: string
| PRIMARY KEY
: string
| its index
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| CREATE UNIQUE INDEX left_side_pkey ON dump.app.left_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX left_side_pkey ON app.left_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_idx
: string
| CREATE INDEX locked_parent_idx ON dump.app.locked USING btree (parent_id ASC)
: string
| CREATE INDEX locked_parent_idx ON app.locked (parent_id ASC)
: null
: null
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| CREATE UNIQUE INDEX locked_pkey ON dump.app.locked USING btree (id ASC)
: string
| CREATE UNIQUE INDEX locked_pkey ON app.locked (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| CREATE UNIQUE INDEX members_pkey ON dump.app.members USING btree (id ASC)
: string
| CREATE UNIQUE INDEX members_pkey ON app.members (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON dump.app.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON app.numbered (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| CREATE UNIQUE INDEX owner2_pkey ON dump.app.owner2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owner2_pkey ON app.owner2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| CREATE UNIQUE INDEX parent_pkey ON dump.app.parent USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parent_pkey ON app.parent (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| CREATE UNIQUE INDEX ping_pkey ON dump.app.ping USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ping_pkey ON app.ping (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| CREATE UNIQUE INDEX pong_pkey ON dump.app.pong USING btree (id ASC)
: string
| CREATE UNIQUE INDEX pong_pkey ON app.pong (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| CREATE UNIQUE INDEX right_side_pkey ON dump.app.right_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX right_side_pkey ON app.right_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| CREATE UNIQUE INDEX self_ref_pkey ON dump.app.self_ref USING btree (id ASC)
: string
| CREATE UNIQUE INDEX self_ref_pkey ON app.self_ref (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| sharded
: string
| sharded_n_idx
: string
| CREATE INDEX sharded_n_idx ON dump.app.sharded USING btree (n ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE INDEX sharded_n_idx ON app.sharded (n ASC) USING HASH WITH (bucket_count=16)
: null
: null
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| CREATE UNIQUE INDEX sharded_pkey ON dump.app.sharded USING btree (id ASC)
: string
| CREATE UNIQUE INDEX sharded_pkey ON app.sharded (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| CREATE UNIQUE INDEX spots_pkey ON dump.app.spots USING btree (id ASC)
: string
| CREATE UNIQUE INDEX spots_pkey ON app.spots (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_spot_idx
: string
| CREATE INDEX spots_spot_idx ON dump.app.spots USING gin (spot)
: string
| CREATE INVERTED INDEX spots_spot_idx ON app.spots (spot) WITH (s2_max_level=15, geometry_min_x=0)
: null
: null
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| CREATE UNIQUE INDEX stored_pkey ON dump.app.stored USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX stored_pkey ON app.stored (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| CREATE UNIQUE INDEX ticket_pkey ON dump.app.ticket USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_pkey ON app.ticket (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON dump.app.ticket_use USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON app.ticket_use (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| CREATE UNIQUE INDEX typed_pkey ON dump.app.typed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX typed_pkey ON app.typed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| CREATE UNIQUE INDEX z_table_pkey ON dump.app.z_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX z_table_pkey ON app.z_table (id ASC)
: string
| PRIMARY KEY
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| badges
: string
| badge_code
: bool false
: string
| UNIQUE (code ASC)
: bool true
: string
| the constraint
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: bool false
: string
| PRIMARY KEY (rowid ASC)
: bool true
: string
| its key
< row
: string
| app
: string
| members
: string
| Any Team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id)
: bool true
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: bool false
: string
| PRIMARY KEY (id ASC)
: bool true
: string
| the member
< row
: string
| app
: string
| members
: string
| one_active
: bool true
: string
| UNIQUE WITHOUT INDEX (active) NOT VALID
: bool false
: null
< row
: string
| app
: string
| members
: string
| one_team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id, email) WHERE (active)
: bool true
: string
| one member a team
< row
: string
| app
: string
| members
: string
| unique_email
: bool true
: string
| UNIQUE WITHOUT INDEX (email)
: bool true
: null
> query
|
| SELECT table_schema, table_name, constraint_name, column_name
| FROM information_schema.key_column_usage
| WHERE table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY table_schema, table_name, constraint_name, ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "constraint_name" "TEXT"
< column "column_name" "TEXT"
< row
: string
| app
: string
| Self Seq
: string
| primary
: string
| value
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| id
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| code
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| email
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| id
< row
: string
| app
: string
| calls
: string
| calls_pkey
: string
| id
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| id
< row
: string
| app
: string
| counter
: string
| primary
: string
| value
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| id
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| id
< row
: string
| app
: string
| extra
: string
| primary
: string
| value
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| app
: string
| later_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| other
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| id
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| Any Team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| one_active
: string
| active
< row
: string
| app
: string
| members
: string
| one_team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| one_team
: string
| email
< row
: string
| app
: string
| members
: string
| unique_email
: string
| email
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| app
: string
| numbered_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| id
< row
: string
| app
: string
| owner2_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| id
< row
: string
| app
: string
| per_node
: string
| primary
: string
| value
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| id
< row
: string
| app
: string
| ping_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| other
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| primary
: string
| value
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| id
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| id
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| id
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| rowid
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| id
< row
: string
| app
: string
| ticket_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| id
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| id
< row
: string
| app
: string
| unordered
: string
| primary
: string
| value
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| id
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| table
: string
| CREATE TABLE app."T ""q"" x" (
| 	id INT8 NOT NULL,
| 	"Col A" STRING COLLATE en NULL,
| 	j JSONB NULL,
| 	CONSTRAINT "T ""q"" x_pkey" PRIMARY KEY (id ASC),
| 	INVERTED INDEX "J idx" (j)
| )
< row
: string
| app
: string
| badges
: string
| table
: string
| CREATE TABLE app.badges (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	code STRING NULL,
| 	CONSTRAINT badges_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX badge_code (code ASC)
| );
| COMMENT ON INDEX app.badges@badge_code IS 'the index';
| COMMENT ON CONSTRAINT badge_code ON app.badges IS 'the constraint'
< row
: string
| app
: string
| calls
: string
| table
: string
| CREATE TABLE app.calls (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT app.next_value(1:::INT8),
| 	CONSTRAINT calls_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| child
: string
| table
: string
| CREATE TABLE app.child (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NOT NULL,
| 	note STRING NULL DEFAULT 'note':::STRING,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	INDEX child_note_idx (note ASC)
| )
< row
: string
| app
: string
| early
: string
| table
: string
| CREATE TABLE app.early (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT nextval('app.owner2_id_seq'::REGCLASS),
| 	CONSTRAINT early_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| expiring
: string
| table
: string
| CREATE TABLE app.expiring (
| 	id INT8 NOT NULL,
| 	gone TIMESTAMPTZ NULL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'gone')
< row
: string
| app
: string
| keyless
: string
| table
: string
| CREATE TABLE app.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN app.keyless.rowid IS 'the hidden column';
| COMMENT ON INDEX app.keyless@keyless_pkey IS 'its index';
| COMMENT ON CONSTRAINT keyless_pkey ON app.keyless IS 'its key'
< row
: string
| app
: string
| left_side
: string
| table
: string
| CREATE TABLE app.left_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	n INT8 NULL,
| 	CONSTRAINT left_side_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT left_n_small CHECK (n < 100:::INT8),
| 	CONSTRAINT left_n_check CHECK (n > 0:::INT8) NOT VALID
| );
| COMMENT ON CONSTRAINT left_n_small ON app.left_side IS 'a check'
< row
: string
| app
: string
| locked
: string
| table
: string
| CREATE TABLE app.locked (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NULL,
| 	CONSTRAINT locked_pkey PRIMARY KEY (id ASC),
| 	INDEX locked_parent_idx (parent_id ASC)
| ) WITH (schema_locked = true)
< row
: string
| app
: string
| members
: string
| table
: string
| CREATE TABLE app.members (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	"Team Id" INT8 NULL,
| 	active BOOL NULL,
| 	CONSTRAINT members_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT unique_email UNIQUE WITHOUT INDEX (email),
| 	CONSTRAINT one_team UNIQUE WITHOUT INDEX (email, Team Id) WHERE active,
| 	CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX (Team Id),
| 	CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID
| );
| COMMENT ON CONSTRAINT members_pkey ON app.members IS 'the member';
| COMMENT ON CONSTRAINT one_team ON app.members IS 'one member a team'
< row
: string
| app
: string
| numbered
: string
| table
: string
| CREATE TABLE app.numbered (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (VIRTUAL),
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20),
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| numbered_id_seq
: string
| sequence
: string
| CREATE SEQUENCE app.numbered_id_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| numbered_n_seq
: string
| sequence
: string
| CREATE SEQUENCE app.numbered_n_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 5 PER NODE CACHE 20
< row
: string
| app
: string
| owner2
: string
| table
: string
| CREATE TABLE app.owner2 (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	w INT8 NULL DEFAULT nextval('app.later_seq'::REGCLASS),
| 	x INT8 NULL ON UPDATE nextval('app.later_seq'::REGCLASS),
| 	CONSTRAINT owner2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| parent
: string
| table
: string
| CREATE TABLE app.parent (
| 	id INT8 NOT NULL,
| 	label STRING NOT NULL,
| 	CONSTRAINT parent_pkey PRIMARY KEY (id ASC)
| );
| COMMENT ON TABLE app.parent IS 'a parent';
| COMMENT ON COLUMN app.parent.label IS 'the label'
< row
: string
| app
: string
| per_node
: string
| sequence
: string
| CREATE SEQUENCE app.per_node MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 16
< row
: string
| app
: string
| ping
: string
| table
: string
| CREATE TABLE app.ping (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.pong_id_seq'::REGCLASS),
| 	CONSTRAINT ping_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| pong
: string
| table
: string
| CREATE TABLE app.pong (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.ping_id_seq'::REGCLASS),
| 	CONSTRAINT pong_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| right_side
: string
| table
: string
| CREATE TABLE app.right_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	CONSTRAINT right_side_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| self_ref
: string
| table
: string
| CREATE TABLE app.self_ref (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	v INT8 NULL DEFAULT nextval('app."Self Seq"'::REGCLASS),
| 	CONSTRAINT self_ref_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| sharded
: string
| table
: string
| CREATE TABLE app.sharded (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	crdb_internal_n_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT sharded_pkey PRIMARY KEY (id ASC),
| 	INDEX sharded_n_idx (n ASC) USING HASH WITH (bucket_count=16)
| )
< row
: string
| app
: string
| spots
: string
| table
: string
| CREATE TABLE app.spots (
| 	id INT8 NOT NULL,
| 	spot GEOMETRY NULL,
| 	CONSTRAINT spots_pkey PRIMARY KEY (id ASC),
| 	INVERTED INDEX spots_spot_idx (spot) WITH (s2_max_level=15, geometry_min_x=0)
| )
< row
: string
| app
: string
| ticket
: string
| table
: string
| CREATE TABLE app.ticket (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000),
| 	seat INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	note STRING NULL,
| 	body STRING NULL,
| 	CONSTRAINT ticket_pkey PRIMARY KEY (id ASC),
| 	FAMILY hot (id, seat, note),
| 	FAMILY cold (body)
| );
| COMMENT ON TABLE app.ticket IS 'a ticket'
< row
: string
| app
: string
| ticket_use
: string
| table
: string
| CREATE TABLE app.ticket_use (
| 	id INT8 NOT NULL,
| 	seat INT8 NULL DEFAULT nextval('app.seat_numbers'::REGCLASS),
| 	CONSTRAINT ticket_use_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| typed
: string
| table
: string
| CREATE TABLE app.typed (
| 	id INT8 NOT NULL,
| 	names VARCHAR(9)[] NULL,
| 	sizes DECIMAL(5,2)[] NULL,
| 	moods app.mood[] NULL,
| 	feeling app.mood NULL DEFAULT 'sad':::app.mood,
| 	span INTERVAL HOUR TO SECOND NULL,
| 	tick INTERVAL(3) NULL,
| 	at TIMESTAMP(3) NULL,
| 	clock TIME(2) NULL,
| 	code STRING(7) NULL,
| 	city STRING(7) COLLATE de NULL,
| 	CONSTRAINT typed_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| unordered
: string
| sequence
: string
| CREATE SEQUENCE app.unordered MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| z_table
: string
| table
: string
| CREATE TABLE app.z_table (
| 	id INT8 NOT NULL,
| 	CONSTRAINT z_table_pkey PRIMARY KEY (id ASC)
| )
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| left_side
: string
| left_n_check
: string
| CHECK ((n > 0)) NOT VALID
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_n_small
: string
| CHECK ((n < 100))
: bool true
: string
| a check
< row
: string
| app
: string
| sharded
: string
| check_crdb_internal_n_shard_16
: string
| CHECK ((crdb_internal_n_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| app
: string
| members
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (email) REFERENCES app.members(email)
: bool false
: null
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| app
: string
| parent
: string
| c
: string
| r
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id) ON DELETE CASCADE ON UPDATE RESTRICT
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| app
: string
| right_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.right_side(id) NOT VALID
: bool true
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| app
: string
| parent
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id)
: bool false
: null
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| app
: string
| left_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.left_side(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| app
: string
| T "q" x
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| badges
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| calls
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| early
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='gone'
: bool false
: bool false
< row
: string
| app
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| left_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| locked
: int64 0
: null
: string
| schema_locked=true
: bool false
: bool false
< row
: string
| app
: string
| members
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| numbered
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| owner2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| parent
: int64 0
: string
| a parent
: null
: bool false
: bool false
< row
: string
| app
: string
| ping
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| pong
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| right_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| self_ref
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| sharded
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| spots
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket
: int64 0
: string
| a ticket
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket_use
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| typed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| z_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| a_view
: string
| SELECT id FROM dump.app.parent WHERE id IN (SELECT id FROM dump.app.z_view)
: null
< row
: string
| app
: string
| child_view
: string
| SELECT c.id, c.note, p.label FROM dump.app.child AS c JOIN dump.app.parent AS p ON p.id = c.parent_id
: null
< row
: string
| app
: string
| z_view
: string
| SELECT id FROM dump.app.z_table
: null
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| stored
: string
| SELECT id FROM dump.app.a_view
: null
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	pg_attribute.attname as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE pg_attribute.attnum > 0
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| app
: string
| a_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| a_view
: string
| app
: string
| z_view
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| note
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| parent_id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| label
< row
: string
| app
: string
| stored
: string
| app
: string
| a_view
: string
| id
< row
: string
| app
: string
| z_view
: string
| app
: string
| z_table
: string
| id
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
< row
: string
| app
: string
| next_value
: string
| next_value(int8)
: string
| CREATE FUNCTION app.next_value(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT n + 1;
| $$
< row
: string
| app
: string
| reset_calls
: string
| reset_calls()
: string
| CREATE PROCEDURE app.reset_calls()
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	DELETE FROM dump.app.calls WHERE id > 0;
| $$
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
< row
: string
| app
: string
| Self Seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| self_ref
: string
| id
< row
: string
| app
: string
| counter
: string
| INT8
: string
| 10
: string
| 1
: string
| 9223372036854775807
: string
| 2
: string
| NO
: null
: null
< row
: string
| app
: string
| extra
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| ticket
: string
| id
< row
: string
| app
: string
| later_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| numbered_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| id
< row
: string
| app
: string
| numbered_n_seq
: string
| INT8
: string
| 5
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| n
< row
: string
| app
: string
| owner2_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| owner2
: string
| id
< row
: string
| app
: string
| per_node
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| ping_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| ping
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| pong
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| INT4
: string
| 1
: string
| 1
: string
| 2147483647
: string
| 1
: string
| NO
: string
| ticket
: string
| seat
< row
: string
| app
: string
| ticket_id_seq
: string
| INT8
: string
| 10
: string
| 1
: string
| 1000
: string
| 5
: string
| NO
: string
| ticket
: string
| id
< row
: string
| app
: string
| unordered
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| app
: string
| mood
: string
| sad
: null
: bool false
< row
: string
| app
: string
| mood
: string
| it's ok
: null
: bool false
< row
: string
| app
: string
| nothing
: null
: null
: bool false
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
< row
: string
| app
: string
| pair
: string
| a
: string
| bigint
: null
< row
: string
| app
: string
| pair
: string
| b
: string
| text
: null
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> commit
< ok

== TestDriverOnOldestRelease/dump v24.1#1
> exec
| -- The schema TestDump dumps and restores.
|
| CREATE SCHEMA app;
< ok 0 -
> exec
| COMMENT ON SCHEMA app IS 'the application';
< ok 0 -
> exec
| CREATE TABLE app.parent (
|     id INT8 PRIMARY KEY,
|     label STRING NOT NULL
| );
< ok 0 -
> exec
| COMMENT ON TABLE app.parent IS 'a parent';
< ok 0 -
> exec
| COMMENT ON COLUMN app.parent.label IS 'the label';
< ok 0 -
> exec
| CREATE TABLE app.child (
|     id INT8 PRIMARY KEY,
|     parent_id INT8 NOT NULL REFERENCES app.parent(id) ON DELETE CASCADE ON UPDATE RESTRICT,
|     note STRING DEFAULT 'note'
| );
< ok 0 -
> exec
| CREATE INDEX child_note_idx ON app.child (note);
< ok 0 -
> exec
| CREATE VIEW app.child_view AS
|     SELECT c.id, c.note, p.label
|     FROM app.child AS c JOIN app.parent AS p ON p.id = c.parent_id;
< ok 0 -
> exec
| CREATE SEQUENCE app.counter AS INT8 INCREMENT BY 2 START WITH 10;
< ok 0 -
> exec
| CREATE TABLE app.ticket_use (id INT8 PRIMARY KEY, seat INT8);
< ok 0 -
> exec
| CREATE TABLE app.ticket (
|     id INT8 GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000) PRIMARY KEY,
|     seat INT4 GENERATED BY DEFAULT AS IDENTITY,
|     note STRING,
|     body STRING,
|     FAMILY hot (id, seat, note),
|     FAMILY cold (body)
| );
< ok 0 -
> exec
| COMMENT ON TABLE app.ticket IS 'a ticket';
< ok 0 -
> exec
| -- A sequence OWNED BY an identity column besides the identity's own.
| CREATE SEQUENCE app.extra OWNED BY app.ticket.id;
< ok 0 -
> exec
| -- A renamed identity sequence, called by a table created before its own.
| ALTER SEQUENCE app.ticket_seat_seq RENAME TO app.seat_numbers;
< ok 0 -
> exec
| ALTER TABLE app.ticket_use ALTER COLUMN seat SET DEFAULT nextval('app.seat_numbers');
< ok 0 -
> exec
| -- A default calling its own table's identity sequence.
| CREATE TABLE app.self_ref (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY);
< ok 0 -
> exec
| ALTER SEQUENCE app.self_ref_id_seq RENAME TO app."Self Seq";
< ok 0 -
> exec
| ALTER TABLE app.self_ref ADD COLUMN v INT8 DEFAULT nextval('app."Self Seq"');
< ok 0 -
> exec
| -- An identity table pulled ahead of a standalone sequence its default calls.
| CREATE TABLE app.early (id INT8 PRIMARY KEY, v INT8);
< ok 0 -
> exec
| CREATE TABLE app.owner2 (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, w INT8);
< ok 0 -
> exec
| ALTER TABLE app.early ALTER COLUMN v SET DEFAULT nextval('app.owner2_id_seq');
< ok 0 -
> exec
| CREATE SEQUENCE app.later_seq;
< ok 0 -
> exec
| ALTER TABLE app.owner2 ALTER COLUMN w SET DEFAULT nextval('app.later_seq');
< ok 0 -
> exec
| ALTER TABLE app.owner2 ADD COLUMN x INT8;
< ok 0 -
> exec
| ALTER TABLE app.owner2 ALTER COLUMN x SET ON UPDATE nextval('app.later_seq');
< ok 0 -
> exec
| -- Two tables whose defaults call each other's identity sequence.
| CREATE TABLE app.ping (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, peer INT8);
< ok 0 -
> exec
| CREATE TABLE app.pong (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, peer INT8 DEFAULT nextval('app.ping_id_seq'));
< ok 0 -
> exec
| ALTER TABLE app.ping ALTER COLUMN peer SET DEFAULT nextval('app.pong_id_seq');
< ok 0 -
> exec
| -- User-defined types, one of them with no value. 24.1 has no COMMENT ON TYPE, so
| -- none has a comment.
| CREATE TYPE app.mood AS ENUM ('sad', 'it''s ok');
< ok 0 -
> exec
| CREATE TYPE app.nothing AS ENUM ();
< ok 0 -
> exec
| CREATE TYPE app.pair AS (a INT8, b STRING);
< ok 0 -
> exec
| -- Type modifiers no catalog table states.
| CREATE TABLE app.typed (
|     id INT8 PRIMARY KEY,
|     names VARCHAR(9)[],
|     sizes DECIMAL(5,2)[],
|     moods app.mood[],
|     feeling app.mood DEFAULT 'sad',
|     span INTERVAL HOUR TO SECOND,
|     tick INTERVAL(3),
|     at TIMESTAMP(3),
|     clock TIME(2),
|     code STRING(7),
|     city STRING(7) COLLATE de
| );
< ok 0 -
> exec
| -- Index parameters no catalog table states.
| CREATE TABLE app.spots (
|     id INT8 PRIMARY KEY,
|     spot GEOMETRY,
|     INVERTED INDEX spots_spot_idx (spot) WITH (s2_max_level = 15, geometry_min_x = 0)
| );
< ok 0 -
> exec
| CREATE TABLE app.sharded (id INT8 PRIMARY KEY, n INT8, INDEX sharded_n_idx (n) USING HASH);
< ok 0 -
> exec
| -- Constraints not validated, on a table of a cycle of foreign keys. None has a
| -- comment: one on a constraint not validated makes CockroachDB's own
| -- pg_description fail in every database of the cluster.
| CREATE TABLE app.left_side (id INT8 PRIMARY KEY, other INT8, n INT8 CONSTRAINT left_n_small CHECK (n < 100));
< ok 0 -
> exec
| COMMENT ON CONSTRAINT left_n_small ON app.left_side IS 'a check';
< ok 0 -
> exec
| CREATE TABLE app.right_side (id INT8 PRIMARY KEY, other INT8 REFERENCES app.left_side (id));
< ok 0 -
> exec
| ALTER TABLE app.left_side ADD CONSTRAINT left_other_fkey FOREIGN KEY (other) REFERENCES app.right_side (id) NOT VALID;
< ok 0 -
> exec
| ALTER TABLE app.left_side ADD CONSTRAINT left_n_check CHECK (n > 0) NOT VALID;
< ok 0 -
> exec
| -- Unique constraints without an index, which only this setting lets a session
| -- create, one of them on a column the server's own statements leave unquoted.
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE TABLE app.members (
|     id INT8 PRIMARY KEY,
|     email STRING UNIQUE WITHOUT INDEX,
|     "Team Id" INT8,
|     active BOOL,
|     CONSTRAINT one_team UNIQUE WITHOUT INDEX ("Team Id", email) WHERE active,
|     CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX ("Team Id")
| );
< ok 0 -
> exec
| ALTER TABLE app.members ADD CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID;
< ok 0 -
> exec
| CREATE TABLE app.badges (id INT8 PRIMARY KEY, email STRING REFERENCES app.members (email), code STRING CONSTRAINT badge_code UNIQUE);
< ok 0 -
> exec
| -- Comments on constraints apart from those on their indexes, and on the hidden
| -- key of a table that has none.
| COMMENT ON CONSTRAINT one_team ON app.members IS 'one member a team';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT members_pkey ON app.members IS 'the member';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT badge_code ON app.badges IS 'the constraint';
< ok 0 -
> exec
| COMMENT ON INDEX app.badges@badge_code IS 'the index';
< ok 0 -
> exec
| CREATE TABLE app.keyless (a INT8);
< ok 0 -
> exec
| COMMENT ON COLUMN app.keyless.rowid IS 'the hidden column';
< ok 0 -
> exec
| COMMENT ON INDEX app.keyless@keyless_pkey IS 'its index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT keyless_pkey ON app.keyless IS 'its key';
< ok 0 -
> exec
| -- Sequence options no catalog table states.
| CREATE SEQUENCE app.per_node PER NODE CACHE 16;
< ok 0 -
> exec
| CREATE SEQUENCE app.unordered VIRTUAL;
< ok 0 -
> exec
| CREATE TABLE app.numbered (
|     id INT8 GENERATED ALWAYS AS IDENTITY (VIRTUAL) PRIMARY KEY,
|     n INT8 GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20)
| );
< ok 0 -
> exec
| -- A table whose schema is locked, which 24.1 lets nothing else change.
| CREATE TABLE app.locked (id INT8 PRIMARY KEY, parent_id INT8 REFERENCES app.parent (id), INDEX locked_parent_idx (parent_id));
< ok 0 -
> exec
| ALTER TABLE app.locked SET (schema_locked = true);
< ok 0 -
> exec
| CREATE TABLE app.expiring (id INT8 PRIMARY KEY, gone TIMESTAMPTZ) WITH (ttl_expiration_expression = 'gone');
< ok 0 -
> exec
| -- Routines, each called by an object created before it.
| CREATE TABLE app.calls (id INT8 PRIMARY KEY, v INT8);
< ok 0 -
> exec
| CREATE FUNCTION app.next_value(n INT8) RETURNS INT8 LANGUAGE SQL AS 'SELECT n + 1';
< ok 0 -
> exec
| ALTER TABLE app.calls ALTER COLUMN v SET DEFAULT app.next_value(1);
< ok 0 -
> exec
| CREATE PROCEDURE app.reset_calls() LANGUAGE SQL AS 'DELETE FROM app.calls WHERE id > 0';
< ok 0 -
> exec
| -- A view that came to read a table and a view created after it.
| CREATE VIEW app.a_view AS SELECT id FROM app.parent;
< ok 0 -
> exec
| CREATE TABLE app.z_table (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE VIEW app.z_view AS SELECT id FROM app.z_table;
< ok 0 -
> exec
| CREATE OR REPLACE VIEW app.a_view AS SELECT id FROM app.parent WHERE id IN (SELECT id FROM app.z_view);
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW app.stored AS SELECT id FROM app.a_view;
< ok 0 -
> exec
| -- A quoted name.
| CREATE TABLE app."T ""q"" x" (id INT8 PRIMARY KEY, "Col A" STRING COLLATE en, j JSONB, INVERTED INDEX "J idx" (j));
< ok 0 -
> exec
| INSERT INTO app.parent VALUES (1, 'one');
< ok 1 -
> exec
| INSERT INTO app.child VALUES (1, 1, 'note');
< ok 1 -
> exec
| ANALYZE app.parent;
< ok 0 -
> exec
| ANALYZE app.child;
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 24.1
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| dump
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testdriveronoldestrelease
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| the application
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| app
: string
| Self Seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| T "q" x
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| Col A
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: string
| en
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| j
: string
| jsonb
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| jsonb
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| a_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| code
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| calls
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| calls
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| app.next_value(1)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| note
: string
| text
: null
: null
: null
: int64 3
: string
| 'note'
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| note
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| label
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| counter
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| early
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| early
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| gone
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| extra
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| keyless
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: string
| the hidden column
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| later_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| left_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| Team Id
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| active
: string
| boolean
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| bool
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| numbered
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.numbered_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| numbered
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.numbered_n_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| numbered_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| numbered_n_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| owner2
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| owner2
: string
| w
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.later_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| owner2
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| owner2_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| parent
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| parent
: string
| label
: string
| text
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| text
: string
| the label
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| per_node
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| ping
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ping
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ping_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| pong
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| pong
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| pong_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| right_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| right_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| seat_numbers
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| self_ref
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| self_ref
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| crdb_internal_n_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16)
: string
| v
: string
|
< row
: string
| app
: string
| spots
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| spots
: string
| spot
: string
| geometry
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| geometry
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ticket_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| ticket
: string
| seat
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ticket
: string
| note
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| body
: string
| text
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| ticket_use
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_use
: string
| seat
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| names
: string
| ARRAY
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _varchar
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| sizes
: string
| ARRAY
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| moods
: string
| ARRAY
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| app
: string
| _mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| feeling
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| 'sad'
: string
| YES
: null
: string
| app
: string
| mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| span
: string
| interval
: null
: null
: null
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| tick
: string
| interval
: null
: null
: null
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| at
: string
| timestamp without time zone
: null
: null
: null
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamp
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| clock
: string
| time without time zone
: null
: null
: null
: int64 9
: null
: string
| YES
: null
: string
| pg_catalog
: string
| time
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| code
: string
| text
: int64 7
: null
: null
: int64 10
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| city
: string
| text
: int64 7
: null
: null
: int64 11
: null
: string
| YES
: string
| de
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| unordered
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| z_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| z_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| J idx
: string
| CREATE INDEX "J idx" ON dump.app."T ""q"" x" USING gin (j)
: string
| CREATE INVERTED INDEX "J idx" ON app."T ""q"" x" (j)
: null
: null
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON dump.app."T ""q"" x" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON app."T ""q"" x" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| CREATE UNIQUE INDEX badge_code ON dump.app.badges USING btree (code ASC)
: string
| CREATE UNIQUE INDEX badge_code ON app.badges (code ASC)
: null
: string
| the index
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| CREATE UNIQUE INDEX badges_pkey ON dump.app.badges USING btree (id ASC)
: string
| CREATE UNIQUE INDEX badges_pkey ON app.badges (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| calls
: string
| calls_pkey
: string
| CREATE UNIQUE INDEX calls_pkey ON dump.app.calls USING btree (id ASC)
: string
| CREATE UNIQUE INDEX calls_pkey ON app.calls (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| child
: string
| child_note_idx
: string
| CREATE INDEX child_note_idx ON dump.app.child USING btree (note ASC)
: string
| CREATE INDEX child_note_idx ON app.child (note ASC)
: null
: null
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON dump.app.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON app.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| CREATE UNIQUE INDEX early_pkey ON dump.app.early USING btree (id ASC)
: string
| CREATE UNIQUE INDEX early_pkey ON app.early (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON dump.app.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON app.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON dump.app.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON app.keyless (rowid ASC)
: string
| PRIMARY KEY
: string
| its index
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| CREATE UNIQUE INDEX left_side_pkey ON dump.app.left_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX left_side_pkey ON app.left_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_idx
: string
| CREATE INDEX locked_parent_idx ON dump.app.locked USING btree (parent_id ASC)
: string
| CREATE INDEX locked_parent_idx ON app.locked (parent_id ASC)
: null
: null
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| CREATE UNIQUE INDEX locked_pkey ON dump.app.locked USING btree (id ASC)
: string
| CREATE UNIQUE INDEX locked_pkey ON app.locked (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| CREATE UNIQUE INDEX members_pkey ON dump.app.members USING btree (id ASC)
: string
| CREATE UNIQUE INDEX members_pkey ON app.members (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON dump.app.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON app.numbered (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| CREATE UNIQUE INDEX owner2_pkey ON dump.app.owner2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owner2_pkey ON app.owner2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| CREATE UNIQUE INDEX parent_pkey ON dump.app.parent USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parent_pkey ON app.parent (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| CREATE UNIQUE INDEX ping_pkey ON dump.app.ping USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ping_pkey ON app.ping (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| CREATE UNIQUE INDEX pong_pkey ON dump.app.pong USING btree (id ASC)
: string
| CREATE UNIQUE INDEX pong_pkey ON app.pong (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| CREATE UNIQUE INDEX right_side_pkey ON dump.app.right_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX right_side_pkey ON app.right_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| CREATE UNIQUE INDEX self_ref_pkey ON dump.app.self_ref USING btree (id ASC)
: string
| CREATE UNIQUE INDEX self_ref_pkey ON app.self_ref (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| sharded
: string
| sharded_n_idx
: string
| CREATE INDEX sharded_n_idx ON dump.app.sharded USING btree (n ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE INDEX sharded_n_idx ON app.sharded (n ASC) USING HASH WITH (bucket_count=16)
: null
: null
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| CREATE UNIQUE INDEX sharded_pkey ON dump.app.sharded USING btree (id ASC)
: string
| CREATE UNIQUE INDEX sharded_pkey ON app.sharded (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| CREATE UNIQUE INDEX spots_pkey ON dump.app.spots USING btree (id ASC)
: string
| CREATE UNIQUE INDEX spots_pkey ON app.spots (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_spot_idx
: string
| CREATE INDEX spots_spot_idx ON dump.app.spots USING gin (spot)
: string
| CREATE INVERTED INDEX spots_spot_idx ON app.spots (spot) WITH (s2_max_level=15, geometry_min_x=0)
: null
: null
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| CREATE UNIQUE INDEX stored_pkey ON dump.app.stored USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX stored_pkey ON app.stored (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| CREATE UNIQUE INDEX ticket_pkey ON dump.app.ticket USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_pkey ON app.ticket (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON dump.app.ticket_use USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON app.ticket_use (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| CREATE UNIQUE INDEX typed_pkey ON dump.app.typed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX typed_pkey ON app.typed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| CREATE UNIQUE INDEX z_table_pkey ON dump.app.z_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX z_table_pkey ON app.z_table (id ASC)
: string
| PRIMARY KEY
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| badges
: string
| badge_code
: bool false
: string
| UNIQUE (code ASC)
: bool true
: string
| the constraint
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: bool false
: string
| PRIMARY KEY (rowid ASC)
: bool true
: string
| its key
< row
: string
| app
: string
| members
: string
| Any Team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id)
: bool true
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: bool false
: string
| PRIMARY KEY (id ASC)
: bool true
: string
| the member
< row
: string
| app
: string
| members
: string
| one_active
: bool true
: string
| UNIQUE WITHOUT INDEX (active) NOT VALID
: bool false
: null
< row
: string
| app
: string
| members
: string
| one_team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id, email) WHERE (active)
: bool true
: string
| one member a team
< row
: string
| app
: string
| members
: string
| unique_email
: bool true
: string
| UNIQUE WITHOUT INDEX (email)
: bool true
: null
> query
|
| SELECT table_schema, table_name, constraint_name, column_name
| FROM information_schema.key_column_usage
| WHERE table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY table_schema, table_name, constraint_name, ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "constraint_name" "TEXT"
< column "column_name" "TEXT"
< row
: string
| app
: string
| Self Seq
: string
| primary
: string
| value
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| id
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| code
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| email
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| id
< row
: string
| app
: string
| calls
: string
| calls_pkey
: string
| id
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| id
< row
: string
| app
: string
| counter
: string
| primary
: string
| value
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| id
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| id
< row
: string
| app
: string
| extra
: string
| primary
: string
| value
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| app
: string
| later_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| other
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| id
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| Any Team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| one_active
: string
| active
< row
: string
| app
: string
| members
: string
| one_team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| one_team
: string
| email
< row
: string
| app
: string
| members
: string
| unique_email
: string
| email
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| app
: string
| numbered_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| id
< row
: string
| app
: string
| owner2_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| id
< row
: string
| app
: string
| per_node
: string
| primary
: string
| value
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| id
< row
: string
| app
: string
| ping_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| other
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| primary
: string
| value
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| id
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| id
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| id
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| rowid
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| id
< row
: string
| app
: string
| ticket_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| id
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| id
< row
: string
| app
: string
| unordered
: string
| primary
: string
| value
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| id
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| table
: string
| CREATE TABLE app."T ""q"" x" (
| 	id INT8 NOT NULL,
| 	"Col A" STRING COLLATE en NULL,
| 	j JSONB NULL,
| 	CONSTRAINT "T ""q"" x_pkey" PRIMARY KEY (id ASC),
| 	INVERTED INDEX "J idx" (j)
| )
< row
: string
| app
: string
| badges
: string
| table
: string
| CREATE TABLE app.badges (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	code STRING NULL,
| 	CONSTRAINT badges_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX badge_code (code ASC)
| );
| COMMENT ON INDEX app.badges@badge_code IS 'the index';
| COMMENT ON CONSTRAINT badge_code ON app.badges IS 'the constraint'
< row
: string
| app
: string
| calls
: string
| table
: string
| CREATE TABLE app.calls (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT app.next_value(1:::INT8),
| 	CONSTRAINT calls_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| child
: string
| table
: string
| CREATE TABLE app.child (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NOT NULL,
| 	note STRING NULL DEFAULT 'note':::STRING,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	INDEX child_note_idx (note ASC)
| )
< row
: string
| app
: string
| early
: string
| table
: string
| CREATE TABLE app.early (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT nextval('app.owner2_id_seq'::REGCLASS),
| 	CONSTRAINT early_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| expiring
: string
| table
: string
| CREATE TABLE app.expiring (
| 	id INT8 NOT NULL,
| 	gone TIMESTAMPTZ NULL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'gone')
< row
: string
| app
: string
| keyless
: string
| table
: string
| CREATE TABLE app.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN app.keyless.rowid IS 'the hidden column';
| COMMENT ON INDEX app.keyless@keyless_pkey IS 'its index';
| COMMENT ON CONSTRAINT keyless_pkey ON app.keyless IS 'its key'
< row
: string
| app
: string
| left_side
: string
| table
: string
| CREATE TABLE app.left_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	n INT8 NULL,
| 	CONSTRAINT left_side_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT left_n_small CHECK (n < 100:::INT8),
| 	CONSTRAINT left_n_check CHECK (n > 0:::INT8) NOT VALID
| );
| COMMENT ON CONSTRAINT left_n_small ON app.left_side IS 'a check'
< row
: string
| app
: string
| locked
: string
| table
: string
| CREATE TABLE app.locked (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NULL,
| 	CONSTRAINT locked_pkey PRIMARY KEY (id ASC),
| 	INDEX locked_parent_idx (parent_id ASC)
| ) WITH (schema_locked = true)
< row
: string
| app
: string
| members
: string
| table
: string
| CREATE TABLE app.members (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	"Team Id" INT8 NULL,
| 	active BOOL NULL,
| 	CONSTRAINT members_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT unique_email UNIQUE WITHOUT INDEX (email),
| 	CONSTRAINT one_team UNIQUE WITHOUT INDEX (email, Team Id) WHERE active,
| 	CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX (Team Id),
| 	CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID
| );
| COMMENT ON CONSTRAINT members_pkey ON app.members IS 'the member';
| COMMENT ON CONSTRAINT one_team ON app.members IS 'one member a team'
< row
: string
| app
: string
| numbered
: string
| table
: string
| CREATE TABLE app.numbered (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (VIRTUAL),
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20),
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| numbered_id_seq
: string
| sequence
: string
| CREATE SEQUENCE app.numbered_id_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| owner2
: string
| table
: string
| CREATE TABLE app.owner2 (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	w INT8 NULL DEFAULT nextval('app.later_seq'::REGCLASS),
| 	x INT8 NULL ON UPDATE nextval('app.later_seq'::REGCLASS),
| 	CONSTRAINT owner2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| parent
: string
| table
: string
| CREATE TABLE app.parent (
| 	id INT8 NOT NULL,
| 	label STRING NOT NULL,
| 	CONSTRAINT parent_pkey PRIMARY KEY (id ASC)
| );
| COMMENT ON TABLE app.parent IS 'a parent';
| COMMENT ON COLUMN app.parent.label IS 'the label'
< row
: string
| app
: string
| ping
: string
| table
: string
| CREATE TABLE app.ping (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.pong_id_seq'::REGCLASS),
| 	CONSTRAINT ping_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| pong
: string
| table
: string
| CREATE TABLE app.pong (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.ping_id_seq'::REGCLASS),
| 	CONSTRAINT pong_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| right_side
: string
| table
: string
| CREATE TABLE app.right_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	CONSTRAINT right_side_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| self_ref
: string
| table
: string
| CREATE TABLE app.self_ref (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	v INT8 NULL DEFAULT nextval('app."Self Seq"'::REGCLASS),
| 	CONSTRAINT self_ref_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| sharded
: string
| table
: string
| CREATE TABLE app.sharded (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	crdb_internal_n_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT sharded_pkey PRIMARY KEY (id ASC),
| 	INDEX sharded_n_idx (n ASC) USING HASH WITH (bucket_count=16)
| )
< row
: string
| app
: string
| spots
: string
| table
: string
| CREATE TABLE app.spots (
| 	id INT8 NOT NULL,
| 	spot GEOMETRY NULL,
| 	CONSTRAINT spots_pkey PRIMARY KEY (id ASC),
| 	INVERTED INDEX spots_spot_idx (spot) WITH (s2_max_level=15, geometry_min_x=0)
| )
< row
: string
| app
: string
| ticket
: string
| table
: string
| CREATE TABLE app.ticket (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000),
| 	seat INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	note STRING NULL,
| 	body STRING NULL,
| 	CONSTRAINT ticket_pkey PRIMARY KEY (id ASC),
| 	FAMILY hot (id, seat, note),
| 	FAMILY cold (body)
| );
| COMMENT ON TABLE app.ticket IS 'a ticket'
< row
: string
| app
: string
| ticket_use
: string
| table
: string
| CREATE TABLE app.ticket_use (
| 	id INT8 NOT NULL,
| 	seat INT8 NULL DEFAULT nextval('app.seat_numbers'::REGCLASS),
| 	CONSTRAINT ticket_use_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| typed
: string
| table
: string
| CREATE TABLE app.typed (
| 	id INT8 NOT NULL,
| 	names VARCHAR(9)[] NULL,
| 	sizes DECIMAL(5,2)[] NULL,
| 	moods dump.app.mood[] NULL,
| 	feeling dump.app.mood NULL DEFAULT 'sad':::dump.app.mood,
| 	span INTERVAL HOUR TO SECOND NULL,
| 	tick INTERVAL(3) NULL,
| 	at TIMESTAMP(3) NULL,
| 	clock TIME(2) NULL,
| 	code STRING(7) NULL,
| 	city STRING(7) COLLATE de NULL,
| 	CONSTRAINT typed_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| unordered
: string
| sequence
: string
| CREATE SEQUENCE app.unordered MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| z_table
: string
| table
: string
| CREATE TABLE app.z_table (
| 	id INT8 NOT NULL,
| 	CONSTRAINT z_table_pkey PRIMARY KEY (id ASC)
| )
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| left_side
: string
| left_n_check
: string
| CHECK ((n > 0)) NOT VALID
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_n_small
: string
| CHECK ((n < 100))
: bool true
: string
| a check
< row
: string
| app
: string
| sharded
: string
| check_crdb_internal_n_shard_16
: string
| CHECK ((crdb_internal_n_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| app
: string
| members
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (email) REFERENCES app.members(email)
: bool false
: null
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| app
: string
| parent
: string
| c
: string
| r
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id) ON DELETE CASCADE ON UPDATE RESTRICT
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| app
: string
| right_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.right_side(id) NOT VALID
: bool true
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| app
: string
| parent
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id)
: bool false
: null
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| app
: string
| left_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.left_side(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| app
: string
| T "q" x
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| badges
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| calls
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| early
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='gone'
: bool false
: bool false
< row
: string
| app
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| left_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| locked
: int64 0
: null
: string
| schema_locked=true
: bool false
: bool false
< row
: string
| app
: string
| members
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| numbered
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| owner2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| parent
: int64 0
: string
| a parent
: null
: bool false
: bool false
< row
: string
| app
: string
| ping
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| pong
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| right_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| self_ref
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| sharded
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| spots
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket
: int64 0
: string
| a ticket
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket_use
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| typed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| z_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| a_view
: string
| SELECT id FROM dump.app.parent WHERE id IN (SELECT id FROM dump.app.z_view)
: null
< row
: string
| app
: string
| child_view
: string
| SELECT c.id, c.note, p.label FROM dump.app.child AS c JOIN dump.app.parent AS p ON p.id = c.parent_id
: null
< row
: string
| app
: string
| z_view
: string
| SELECT id FROM dump.app.z_table
: null
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| stored
: string
| SELECT id FROM dump.app.a_view
: null
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	pg_attribute.attname as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE pg_attribute.attnum > 0
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| app
: string
| a_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| a_view
: string
| app
: string
| z_view
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| note
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| parent_id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| label
< row
: string
| app
: string
| stored
: string
| app
: string
| a_view
: string
| id
< row
: string
| app
: string
| z_view
: string
| app
: string
| z_table
: string
| id
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
< row
: string
| app
: string
| next_value
: string
| next_value(int8)
: string
| CREATE FUNCTION app.next_value(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	AS $$
| 	SELECT n + 1;
| $$
< row
: string
| app
: string
| reset_calls
: string
| reset_calls()
: string
| CREATE PROCEDURE app.reset_calls()
| 	LANGUAGE SQL
| 	AS $$
| 	DELETE FROM dump.app.calls WHERE id > 0;
| $$
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
< row
: string
| app
: string
| Self Seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| self_ref
: string
| id
< row
: string
| app
: string
| counter
: string
| INT8
: string
| 10
: string
| 1
: string
| 9223372036854775807
: string
| 2
: string
| NO
: null
: null
< row
: string
| app
: string
| extra
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| ticket
: string
| id
< row
: string
| app
: string
| later_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| numbered_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| id
< row
: string
| app
: string
| numbered_n_seq
: string
| INT8
: string
| 5
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| n
< row
: string
| app
: string
| owner2_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| owner2
: string
| id
< row
: string
| app
: string
| per_node
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| ping_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| ping
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| pong
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| INT4
: string
| 1
: string
| 1
: string
| 2147483647
: string
| 1
: string
| NO
: string
| ticket
: string
| seat
< row
: string
| app
: string
| ticket_id_seq
: string
| INT8
: string
| 10
: string
| 1
: string
| 1000
: string
| 5
: string
| NO
: string
| ticket
: string
| id
< row
: string
| app
: string
| unordered
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| app
: string
| mood
: string
| sad
: null
: bool false
< row
: string
| app
: string
| mood
: string
| it's ok
: null
: bool false
< row
: string
| app
: string
| nothing
: null
: null
: bool false
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
< row
: string
| app
: string
| pair
: string
| a
: string
| bigint
: null
< row
: string
| app
: string
| pair
: string
| b
: string
| text
: null
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> commit
< ok

== TestDriverOnOldestRelease/dump/from_24.1 v24.1#1
> exec
| DROP SCHEMA app CASCADE
< ok 0 -
> exec
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
< ok 0 -
> exec
| COMMENT ON SCHEMA "app" IS 'the application';
< ok 0 -
> exec
| CREATE TYPE "app"."mood" AS ENUM (
|     'sad',
|     'it''s ok'
| );
< ok 0 -
> exec
| CREATE TYPE "app"."nothing" AS ENUM (
|
| );
< ok 0 -
> exec
| CREATE TYPE "app"."pair" AS (
|     "a" bigint,
|     "b" text
| );
< ok 0 -
> exec
| CREATE SEQUENCE "app"."counter"
|     AS INT8
| 	START WITH 10
| 	INCREMENT BY 2
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."extra"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."later_seq"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."per_node"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."unordered"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	VIRTUAL
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE FUNCTION app.next_value(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	AS $$
| 	SELECT n + 1;
| $$;
< ok 0 -
> exec
| CREATE TABLE "app"."T ""q"" x" (
|     "id" bigint NOT NULL,
|     "Col A" text COLLATE "en",
|     "j" jsonb,
|     CONSTRAINT "T ""q"" x_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INVERTED INDEX "J idx" ON app."T ""q"" x" (j);
< ok 0 -
> exec
| CREATE TABLE "app"."badges" (
|     "id" bigint NOT NULL,
|     "email" text,
|     "code" text,
|     CONSTRAINT "badges_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE UNIQUE INDEX badge_code ON app.badges (code ASC);
< ok 0 -
> exec
| COMMENT ON INDEX "app"."badges"@"badge_code" IS 'the index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "badge_code" ON "app"."badges" IS 'the constraint';
< ok 0 -
> exec
| CREATE TABLE "app"."calls" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT app.next_value(1),
|     CONSTRAINT "calls_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE PROCEDURE app.reset_calls()
| 	LANGUAGE SQL
| 	AS $$
| DELETE FROM app.calls WHERE id > 0;
| $$;
< ok 0 -
> exec
| CREATE TABLE "app"."child" (
|     "id" bigint NOT NULL,
|     "parent_id" bigint NOT NULL,
|     "note" text DEFAULT 'note',
|     CONSTRAINT "child_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INDEX child_note_idx ON app.child (note ASC);
< ok 0 -
> exec
| CREATE TABLE "app"."expiring" (
|     "id" bigint NOT NULL,
|     "gone" timestamp with time zone,
|     CONSTRAINT "expiring_pkey" PRIMARY KEY (id ASC)
| ) WITH (ttl='on', ttl_expiration_expression='gone');
< ok 0 -
> exec
| CREATE TABLE "app"."keyless" (
|     "a" bigint
| );
< ok 0 -
> exec
| COMMENT ON COLUMN "app"."keyless"."rowid" IS 'the hidden column';
< ok 0 -
> exec
| COMMENT ON INDEX "app"."keyless"@"keyless_pkey" IS 'its index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "keyless_pkey" ON "app"."keyless" IS 'its key';
< ok 0 -
> exec
| CREATE TABLE "app"."left_side" (
|     "id" bigint NOT NULL,
|     "other" bigint,
|     "n" bigint,
|     CONSTRAINT "left_side_pkey" PRIMARY KEY (id ASC),
|     CONSTRAINT "left_n_small" CHECK ((n < 100))
| );
< ok 0 -
> exec
| ALTER TABLE "app"."left_side" ADD CONSTRAINT "left_n_check" CHECK ((n > 0)) NOT VALID;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "left_n_small" ON "app"."left_side" IS 'a check';
< ok 0 -
> exec
| CREATE TABLE "app"."locked" (
|     "id" bigint NOT NULL,
|     "parent_id" bigint,
|     CONSTRAINT "locked_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INDEX locked_parent_idx ON app.locked (parent_id ASC);
< ok 0 -
> exec
| CREATE TABLE "app"."members" (
|     "id" bigint NOT NULL,
|     "email" text,
|     "Team Id" bigint,
|     "active" boolean,
|     CONSTRAINT "members_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "members_pkey" ON "app"."members" IS 'the member';
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX ("Team Id");
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "one_active" UNIQUE WITHOUT INDEX (active) NOT VALID;
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "one_team" UNIQUE WITHOUT INDEX ("Team Id", email) WHERE active;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "one_team" ON "app"."members" IS 'one member a team';
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "unique_email" UNIQUE WITHOUT INDEX (email);
< ok 0 -
> exec
| CREATE TABLE "app"."numbered" (
|     "id" bigint GENERATED ALWAYS AS IDENTITY (VIRTUAL) NOT NULL,
|     "n" bigint GENERATED BY DEFAULT AS IDENTITY (START WITH 5) NOT NULL,
|     CONSTRAINT "numbered_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."owner2" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "w" bigint DEFAULT nextval('app.later_seq'::REGCLASS),
|     "x" bigint ON UPDATE nextval('app.later_seq'::REGCLASS),
|     CONSTRAINT "owner2_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."early" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT nextval('app.owner2_id_seq'::REGCLASS),
|     CONSTRAINT "early_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."parent" (
|     "id" bigint NOT NULL,
|     "label" text NOT NULL,
|     CONSTRAINT "parent_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| COMMENT ON TABLE "app"."parent" IS 'a parent';
< ok 0 -
> exec
| COMMENT ON COLUMN "app"."parent"."label" IS 'the label';
< ok 0 -
> exec
| CREATE VIEW "app"."child_view" ("id", "note", "label") AS 
| SELECT c.id, c.note, p.label FROM app.child AS c JOIN app.parent AS p ON p.id = c.parent_id;
< ok 0 -
> exec
| CREATE TABLE "app"."ping" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "peer" bigint,
|     CONSTRAINT "ping_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."pong" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "peer" bigint DEFAULT nextval('app.ping_id_seq'::REGCLASS),
|     CONSTRAINT "pong_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."right_side" (
|     "id" bigint NOT NULL,
|     "other" bigint,
|     CONSTRAINT "right_side_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."self_ref" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "v" bigint,
|     CONSTRAINT "self_ref_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER SEQUENCE "app"."self_ref_id_seq" RENAME TO "app"."Self Seq";
< ok 0 -
> exec
| CREATE TABLE "app"."sharded" (
|     "id" bigint NOT NULL,
|     "n" bigint,
|     CONSTRAINT "sharded_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INDEX sharded_n_idx ON app.sharded (n ASC) USING HASH WITH ('bucket_count' = 16);
< ok 0 -
> exec
| CREATE TABLE "app"."spots" (
|     "id" bigint NOT NULL,
|     "spot" geometry,
|     CONSTRAINT "spots_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INVERTED INDEX spots_spot_idx ON app.spots (spot) WITH ('s2_max_level' = 15, 'geometry_min_x' = 0);
< ok 0 -
> exec
| CREATE TABLE "app"."ticket" (
|     "id" bigint GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000) NOT NULL,
|     "seat" INT4 GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "note" text,
|     "body" text,
|     CONSTRAINT "ticket_pkey" PRIMARY KEY (id ASC),
|     FAMILY "hot" ("id", "seat", "note"),
|     FAMILY "cold" ("body")
| );
< ok 0 -
> exec
| ALTER SEQUENCE "app"."ticket_seat_seq" RENAME TO "app"."seat_numbers";
< ok 0 -
> exec
| COMMENT ON TABLE "app"."ticket" IS 'a ticket';
< ok 0 -
> exec
| CREATE TABLE "app"."ticket_use" (
|     "id" bigint NOT NULL,
|     "seat" bigint DEFAULT nextval('app.seat_numbers'::REGCLASS),
|     CONSTRAINT "ticket_use_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."typed" (
|     "id" bigint NOT NULL,
|     "names" VARCHAR(9)[],
|     "sizes" DECIMAL(5,2)[],
|     "moods" "app"."mood"[],
|     "feeling" "app"."mood" DEFAULT 'sad',
|     "span" INTERVAL HOUR TO SECOND,
|     "tick" INTERVAL(3),
|     "at" TIMESTAMP(3),
|     "clock" TIME(2),
|     "code" STRING(7),
|     "city" STRING(7) COLLATE "de",
|     CONSTRAINT "typed_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."z_table" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "z_table_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE VIEW "app"."z_view" ("id") AS 
| SELECT id FROM app.z_table;
< ok 0 -
> exec
| CREATE VIEW "app"."a_view" ("id") AS 
| SELECT id FROM app.parent WHERE id IN (SELECT id FROM app.z_view);
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "app"."stored" ("id") AS 
| SELECT id FROM app.a_view;
< ok 0 -
> exec
| ALTER TABLE "app"."ping" ALTER COLUMN "peer" SET DEFAULT nextval('app.pong_id_seq'::REGCLASS);
< ok 0 -
> exec
| ALTER TABLE "app"."self_ref" ALTER COLUMN "v" SET DEFAULT nextval('app."Self Seq"'::REGCLASS);
< ok 0 -
> exec
| ALTER TABLE "app"."badges"
|     ADD CONSTRAINT "badges_email_fkey" FOREIGN KEY ("email")
|     REFERENCES "app"."members" ("email");
< ok 0 -
> exec
| ALTER TABLE "app"."child"
|     ADD CONSTRAINT "child_parent_id_fkey" FOREIGN KEY ("parent_id")
|     REFERENCES "app"."parent" ("id")
|     ON DELETE CASCADE
|     ON UPDATE RESTRICT;
< ok 0 -
> exec
| ALTER TABLE "app"."left_side"
|     ADD CONSTRAINT "left_other_fkey" FOREIGN KEY ("other")
|     REFERENCES "app"."right_side" ("id")
|     NOT VALID;
< ok 0 -
> exec
| ALTER TABLE "app"."locked"
|     ADD CONSTRAINT "locked_parent_id_fkey" FOREIGN KEY ("parent_id")
|     REFERENCES "app"."parent" ("id");
< ok 0 -
> exec
| ALTER TABLE "app"."right_side"
|     ADD CONSTRAINT "right_side_other_fkey" FOREIGN KEY ("other")
|     REFERENCES "app"."left_side" ("id");
< ok 0 -
> exec
| ALTER TABLE "app"."locked" SET (schema_locked = true);
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 24.1
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| dump
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testdriveronoldestrelease
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| the application
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| app
: string
| Self Seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| T "q" x
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| Col A
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: string
| en
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| j
: string
| jsonb
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| jsonb
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| a_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| code
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| calls
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| calls
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| app.next_value(1)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| note
: string
| text
: null
: null
: null
: int64 3
: string
| 'note'
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| note
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| label
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| counter
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| early
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| early
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| gone
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| extra
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| keyless
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: string
| the hidden column
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| later_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| left_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| Team Id
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| active
: string
| boolean
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| bool
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| numbered
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.numbered_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| numbered
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.numbered_n_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| numbered_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| numbered_n_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| owner2
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| owner2
: string
| w
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.later_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| owner2
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| owner2_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| parent
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| parent
: string
| label
: string
| text
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| text
: string
| the label
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| per_node
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| ping
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ping
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ping_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| pong
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| pong
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| pong_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| right_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| right_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| seat_numbers
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| self_ref
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| self_ref
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| crdb_internal_n_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16)
: string
| v
: string
|
< row
: string
| app
: string
| spots
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| spots
: string
| spot
: string
| geometry
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| geometry
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ticket_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| ticket
: string
| seat
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ticket
: string
| note
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| body
: string
| text
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| ticket_use
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_use
: string
| seat
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| names
: string
| ARRAY
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _varchar
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| sizes
: string
| ARRAY
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| moods
: string
| ARRAY
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| app
: string
| _mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| feeling
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| 'sad'
: string
| YES
: null
: string
| app
: string
| mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| span
: string
| interval
: null
: null
: null
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| tick
: string
| interval
: null
: null
: null
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| at
: string
| timestamp without time zone
: null
: null
: null
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamp
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| clock
: string
| time without time zone
: null
: null
: null
: int64 9
: null
: string
| YES
: null
: string
| pg_catalog
: string
| time
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| code
: string
| text
: int64 7
: null
: null
: int64 10
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| city
: string
| text
: int64 7
: null
: null
: int64 11
: null
: string
| YES
: string
| de
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| unordered
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| z_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| z_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| J idx
: string
| CREATE INDEX "J idx" ON dump.app."T ""q"" x" USING gin (j)
: string
| CREATE INVERTED INDEX "J idx" ON app."T ""q"" x" (j)
: null
: null
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON dump.app."T ""q"" x" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON app."T ""q"" x" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| CREATE UNIQUE INDEX badge_code ON dump.app.badges USING btree (code ASC)
: string
| CREATE UNIQUE INDEX badge_code ON app.badges (code ASC)
: null
: string
| the index
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| CREATE UNIQUE INDEX badges_pkey ON dump.app.badges USING btree (id ASC)
: string
| CREATE UNIQUE INDEX badges_pkey ON app.badges (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| calls
: string
| calls_pkey
: string
| CREATE UNIQUE INDEX calls_pkey ON dump.app.calls USING btree (id ASC)
: string
| CREATE UNIQUE INDEX calls_pkey ON app.calls (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| child
: string
| child_note_idx
: string
| CREATE INDEX child_note_idx ON dump.app.child USING btree (note ASC)
: string
| CREATE INDEX child_note_idx ON app.child (note ASC)
: null
: null
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON dump.app.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON app.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| CREATE UNIQUE INDEX early_pkey ON dump.app.early USING btree (id ASC)
: string
| CREATE UNIQUE INDEX early_pkey ON app.early (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON dump.app.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON app.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON dump.app.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON app.keyless (rowid ASC)
: string
| PRIMARY KEY
: string
| its index
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| CREATE UNIQUE INDEX left_side_pkey ON dump.app.left_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX left_side_pkey ON app.left_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_idx
: string
| CREATE INDEX locked_parent_idx ON dump.app.locked USING btree (parent_id ASC)
: string
| CREATE INDEX locked_parent_idx ON app.locked (parent_id ASC)
: null
: null
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| CREATE UNIQUE INDEX locked_pkey ON dump.app.locked USING btree (id ASC)
: string
| CREATE UNIQUE INDEX locked_pkey ON app.locked (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| CREATE UNIQUE INDEX members_pkey ON dump.app.members USING btree (id ASC)
: string
| CREATE UNIQUE INDEX members_pkey ON app.members (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON dump.app.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON app.numbered (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| CREATE UNIQUE INDEX owner2_pkey ON dump.app.owner2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owner2_pkey ON app.owner2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| CREATE UNIQUE INDEX parent_pkey ON dump.app.parent USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parent_pkey ON app.parent (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| CREATE UNIQUE INDEX ping_pkey ON dump.app.ping USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ping_pkey ON app.ping (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| CREATE UNIQUE INDEX pong_pkey ON dump.app.pong USING btree (id ASC)
: string
| CREATE UNIQUE INDEX pong_pkey ON app.pong (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| CREATE UNIQUE INDEX right_side_pkey ON dump.app.right_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX right_side_pkey ON app.right_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| CREATE UNIQUE INDEX self_ref_pkey ON dump.app.self_ref USING btree (id ASC)
: string
| CREATE UNIQUE INDEX self_ref_pkey ON app.self_ref (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| sharded
: string
| sharded_n_idx
: string
| CREATE INDEX sharded_n_idx ON dump.app.sharded USING btree (n ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE INDEX sharded_n_idx ON app.sharded (n ASC) USING HASH WITH (bucket_count=16)
: null
: null
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| CREATE UNIQUE INDEX sharded_pkey ON dump.app.sharded USING btree (id ASC)
: string
| CREATE UNIQUE INDEX sharded_pkey ON app.sharded (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| CREATE UNIQUE INDEX spots_pkey ON dump.app.spots USING btree (id ASC)
: string
| CREATE UNIQUE INDEX spots_pkey ON app.spots (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_spot_idx
: string
| CREATE INDEX spots_spot_idx ON dump.app.spots USING gin (spot)
: string
| CREATE INVERTED INDEX spots_spot_idx ON app.spots (spot) WITH (s2_max_level=15, geometry_min_x=0)
: null
: null
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| CREATE UNIQUE INDEX stored_pkey ON dump.app.stored USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX stored_pkey ON app.stored (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| CREATE UNIQUE INDEX ticket_pkey ON dump.app.ticket USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_pkey ON app.ticket (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON dump.app.ticket_use USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON app.ticket_use (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| CREATE UNIQUE INDEX typed_pkey ON dump.app.typed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX typed_pkey ON app.typed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| CREATE UNIQUE INDEX z_table_pkey ON dump.app.z_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX z_table_pkey ON app.z_table (id ASC)
: string
| PRIMARY KEY
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| badges
: string
| badge_code
: bool false
: string
| UNIQUE (code ASC)
: bool true
: string
| the constraint
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: bool false
: string
| PRIMARY KEY (rowid ASC)
: bool true
: string
| its key
< row
: string
| app
: string
| members
: string
| Any Team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id)
: bool true
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: bool false
: string
| PRIMARY KEY (id ASC)
: bool true
: string
| the member
< row
: string
| app
: string
| members
: string
| one_active
: bool true
: string
| UNIQUE WITHOUT INDEX (active) NOT VALID
: bool false
: null
< row
: string
| app
: string
| members
: string
| one_team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id, email) WHERE (active)
: bool true
: string
| one member a team
< row
: string
| app
: string
| members
: string
| unique_email
: bool true
: string
| UNIQUE WITHOUT INDEX (email)
: bool true
: null
> query
|
| SELECT table_schema, table_name, constraint_name, column_name
| FROM information_schema.key_column_usage
| WHERE table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY table_schema, table_name, constraint_name, ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "constraint_name" "TEXT"
< column "column_name" "TEXT"
< row
: string
| app
: string
| Self Seq
: string
| primary
: string
| value
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| id
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| code
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| email
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| id
< row
: string
| app
: string
| calls
: string
| calls_pkey
: string
| id
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| id
< row
: string
| app
: string
| counter
: string
| primary
: string
| value
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| id
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| id
< row
: string
| app
: string
| extra
: string
| primary
: string
| value
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| app
: string
| later_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| other
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| id
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| Any Team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| one_active
: string
| active
< row
: string
| app
: string
| members
: string
| one_team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| one_team
: string
| email
< row
: string
| app
: string
| members
: string
| unique_email
: string
| email
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| app
: string
| numbered_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| id
< row
: string
| app
: string
| owner2_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| id
< row
: string
| app
: string
| per_node
: string
| primary
: string
| value
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| id
< row
: string
| app
: string
| ping_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| other
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| primary
: string
| value
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| id
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| id
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| id
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| rowid
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| id
< row
: string
| app
: string
| ticket_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| id
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| id
< row
: string
| app
: string
| unordered
: string
| primary
: string
| value
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| id
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| table
: string
| CREATE TABLE app."T ""q"" x" (
| 	id INT8 NOT NULL,
| 	"Col A" STRING COLLATE en NULL,
| 	j JSONB NULL,
| 	CONSTRAINT "T ""q"" x_pkey" PRIMARY KEY (id ASC),
| 	INVERTED INDEX "J idx" (j)
| )
< row
: string
| app
: string
| badges
: string
| table
: string
| CREATE TABLE app.badges (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	code STRING NULL,
| 	CONSTRAINT badges_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX badge_code (code ASC)
| );
| COMMENT ON INDEX app.badges@badge_code IS 'the index';
| COMMENT ON CONSTRAINT badge_code ON app.badges IS 'the constraint'
< row
: string
| app
: string
| calls
: string
| table
: string
| CREATE TABLE app.calls (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT app.next_value(1:::INT8),
| 	CONSTRAINT calls_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| child
: string
| table
: string
| CREATE TABLE app.child (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NOT NULL,
| 	note STRING NULL DEFAULT 'note':::STRING,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	INDEX child_note_idx (note ASC)
| )
< row
: string
| app
: string
| early
: string
| table
: string
| CREATE TABLE app.early (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT nextval('app.owner2_id_seq'::REGCLASS),
| 	CONSTRAINT early_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| expiring
: string
| table
: string
| CREATE TABLE app.expiring (
| 	id INT8 NOT NULL,
| 	gone TIMESTAMPTZ NULL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'gone')
< row
: string
| app
: string
| keyless
: string
| table
: string
| CREATE TABLE app.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN app.keyless.rowid IS 'the hidden column';
| COMMENT ON INDEX app.keyless@keyless_pkey IS 'its index';
| COMMENT ON CONSTRAINT keyless_pkey ON app.keyless IS 'its key'
< row
: string
| app
: string
| left_side
: string
| table
: string
| CREATE TABLE app.left_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	n INT8 NULL,
| 	CONSTRAINT left_side_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT left_n_small CHECK (n < 100:::INT8),
| 	CONSTRAINT left_n_check CHECK (n > 0:::INT8) NOT VALID
| );
| COMMENT ON CONSTRAINT left_n_small ON app.left_side IS 'a check'
< row
: string
| app
: string
| locked
: string
| table
: string
| CREATE TABLE app.locked (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NULL,
| 	CONSTRAINT locked_pkey PRIMARY KEY (id ASC),
| 	INDEX locked_parent_idx (parent_id ASC)
| ) WITH (schema_locked = true)
< row
: string
| app
: string
| members
: string
| table
: string
| CREATE TABLE app.members (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	"Team Id" INT8 NULL,
| 	active BOOL NULL,
| 	CONSTRAINT members_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX (Team Id),
| 	CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID,
| 	CONSTRAINT one_team UNIQUE WITHOUT INDEX (email, Team Id) WHERE active,
| 	CONSTRAINT unique_email UNIQUE WITHOUT INDEX (email)
| );
| COMMENT ON CONSTRAINT members_pkey ON app.members IS 'the member';
| COMMENT ON CONSTRAINT one_team ON app.members IS 'one member a team'
< row
: string
| app
: string
| numbered
: string
| table
: string
| CREATE TABLE app.numbered (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (VIRTUAL),
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH 5),
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| numbered_id_seq
: string
| sequence
: string
| CREATE SEQUENCE app.numbered_id_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| owner2
: string
| table
: string
| CREATE TABLE app.owner2 (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	w INT8 NULL DEFAULT nextval('app.later_seq'::REGCLASS),
| 	x INT8 NULL ON UPDATE nextval('app.later_seq'::REGCLASS),
| 	CONSTRAINT owner2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| parent
: string
| table
: string
| CREATE TABLE app.parent (
| 	id INT8 NOT NULL,
| 	label STRING NOT NULL,
| 	CONSTRAINT parent_pkey PRIMARY KEY (id ASC)
| );
| COMMENT ON TABLE app.parent IS 'a parent';
| COMMENT ON COLUMN app.parent.label IS 'the label'
< row
: string
| app
: string
| ping
: string
| table
: string
| CREATE TABLE app.ping (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.pong_id_seq'::REGCLASS),
| 	CONSTRAINT ping_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| pong
: string
| table
: string
| CREATE TABLE app.pong (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.ping_id_seq'::REGCLASS),
| 	CONSTRAINT pong_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| right_side
: string
| table
: string
| CREATE TABLE app.right_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	CONSTRAINT right_side_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| self_ref
: string
| table
: string
| CREATE TABLE app.self_ref (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	v INT8 NULL DEFAULT nextval('app."Self Seq"'::REGCLASS),
| 	CONSTRAINT self_ref_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| sharded
: string
| table
: string
| CREATE TABLE app.sharded (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	crdb_internal_n_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT sharded_pkey PRIMARY KEY (id ASC),
| 	INDEX sharded_n_idx (n ASC) USING HASH WITH (bucket_count=16)
| )
< row
: string
| app
: string
| spots
: string
| table
: string
| CREATE TABLE app.spots (
| 	id INT8 NOT NULL,
| 	spot GEOMETRY NULL,
| 	CONSTRAINT spots_pkey PRIMARY KEY (id ASC),
| 	INVERTED INDEX spots_spot_idx (spot) WITH (s2_max_level=15, geometry_min_x=0)
| )
< row
: string
| app
: string
| ticket
: string
| table
: string
| CREATE TABLE app.ticket (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000),
| 	seat INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	note STRING NULL,
| 	body STRING NULL,
| 	CONSTRAINT ticket_pkey PRIMARY KEY (id ASC),
| 	FAMILY hot (id, seat, note),
| 	FAMILY cold (body)
| );
| COMMENT ON TABLE app.ticket IS 'a ticket'
< row
: string
| app
: string
| ticket_use
: string
| table
: string
| CREATE TABLE app.ticket_use (
| 	id INT8 NOT NULL,
| 	seat INT8 NULL DEFAULT nextval('app.seat_numbers'::REGCLASS),
| 	CONSTRAINT ticket_use_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| typed
: string
| table
: string
| CREATE TABLE app.typed (
| 	id INT8 NOT NULL,
| 	names VARCHAR(9)[] NULL,
| 	sizes DECIMAL(5,2)[] NULL,
| 	moods dump.app.mood[] NULL,
| 	feeling dump.app.mood NULL DEFAULT 'sad':::dump.app.mood,
| 	span INTERVAL HOUR TO SECOND NULL,
| 	tick INTERVAL(3) NULL,
| 	at TIMESTAMP(3) NULL,
| 	clock TIME(2) NULL,
| 	code STRING(7) NULL,
| 	city STRING(7) COLLATE de NULL,
| 	CONSTRAINT typed_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| unordered
: string
| sequence
: string
| CREATE SEQUENCE app.unordered AS INT8 MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| z_table
: string
| table
: string
| CREATE TABLE app.z_table (
| 	id INT8 NOT NULL,
| 	CONSTRAINT z_table_pkey PRIMARY KEY (id ASC)
| )
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| left_side
: string
| left_n_check
: string
| CHECK ((n > 0)) NOT VALID
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_n_small
: string
| CHECK ((n < 100))
: bool true
: string
| a check
< row
: string
| app
: string
| sharded
: string
| check_crdb_internal_n_shard_16
: string
| CHECK ((crdb_internal_n_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| app
: string
| members
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (email) REFERENCES app.members(email)
: bool false
: null
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| app
: string
| parent
: string
| c
: string
| r
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id) ON DELETE CASCADE ON UPDATE RESTRICT
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| app
: string
| right_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.right_side(id) NOT VALID
: bool true
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| app
: string
| parent
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id)
: bool false
: null
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| app
: string
| left_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.left_side(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| app
: string
| T "q" x
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| badges
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| calls
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| early
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='gone'
: bool false
: bool false
< row
: string
| app
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| left_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| locked
: int64 0
: null
: string
| schema_locked=true
: bool false
: bool false
< row
: string
| app
: string
| members
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| numbered
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| owner2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| parent
: int64 0
: string
| a parent
: null
: bool false
: bool false
< row
: string
| app
: string
| ping
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| pong
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| right_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| self_ref
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| sharded
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| spots
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket
: int64 0
: string
| a ticket
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket_use
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| typed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| z_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| a_view
: string
| SELECT id FROM dump.app.parent WHERE id IN (SELECT id FROM dump.app.z_view)
: null
< row
: string
| app
: string
| child_view
: string
| SELECT c.id, c.note, p.label FROM dump.app.child AS c JOIN dump.app.parent AS p ON p.id = c.parent_id
: null
< row
: string
| app
: string
| z_view
: string
| SELECT id FROM dump.app.z_table
: null
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| stored
: string
| SELECT id FROM dump.app.a_view
: null
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	pg_attribute.attname as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE pg_attribute.attnum > 0
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| app
: string
| a_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| a_view
: string
| app
: string
| z_view
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| note
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| parent_id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| label
< row
: string
| app
: string
| stored
: string
| app
: string
| a_view
: string
| id
< row
: string
| app
: string
| z_view
: string
| app
: string
| z_table
: string
| id
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
< row
: string
| app
: string
| next_value
: string
| next_value(int8)
: string
| CREATE FUNCTION app.next_value(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	AS $$
| 	SELECT n + 1;
| $$
< row
: string
| app
: string
| reset_calls
: string
| reset_calls()
: string
| CREATE PROCEDURE app.reset_calls()
| 	LANGUAGE SQL
| 	AS $$
| 	DELETE FROM dump.app.calls WHERE id > 0;
| $$
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
< row
: string
| app
: string
| Self Seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| self_ref
: string
| id
< row
: string
| app
: string
| counter
: string
| INT8
: string
| 10
: string
| 1
: string
| 9223372036854775807
: string
| 2
: string
| NO
: null
: null
< row
: string
| app
: string
| extra
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| later_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| numbered_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| id
< row
: string
| app
: string
| numbered_n_seq
: string
| INT8
: string
| 5
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| n
< row
: string
| app
: string
| owner2_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| owner2
: string
| id
< row
: string
| app
: string
| per_node
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| ping_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| ping
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| pong
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| INT4
: string
| 1
: string
| 1
: string
| 2147483647
: string
| 1
: string
| NO
: string
| ticket
: string
| seat
< row
: string
| app
: string
| ticket_id_seq
: string
| INT8
: string
| 10
: string
| 1
: string
| 1000
: string
| 5
: string
| NO
: string
| ticket
: string
| id
< row
: string
| app
: string
| unordered
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| app
: string
| mood
: string
| sad
: null
: bool false
< row
: string
| app
: string
| mood
: string
| it's ok
: null
: bool false
< row
: string
| app
: string
| nothing
: null
: null
: bool false
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
< row
: string
| app
: string
| pair
: string
| a
: string
| bigint
: null
< row
: string
| app
: string
| pair
: string
| b
: string
| text
: null
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> commit
< ok

== TestDriverOnOldestRelease/dump/from_25.2 v24.1#1
> exec
| DROP SCHEMA app CASCADE
< ok 0 -
> exec
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "app";
< ok 0 -
> exec
| COMMENT ON SCHEMA "app" IS 'the application';
< ok 0 -
> exec
| CREATE TYPE "app"."mood" AS ENUM (
|     'sad',
|     'it''s ok'
| );
< ok 0 -
> exec
| CREATE TYPE "app"."nothing" AS ENUM (
|
| );
< ok 0 -
> exec
| CREATE TYPE "app"."pair" AS (
|     "a" bigint,
|     "b" text
| );
< ok 0 -
> exec
| CREATE SEQUENCE "app"."counter"
|     AS INT8
| 	START WITH 10
| 	INCREMENT BY 2
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."extra"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."later_seq"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."per_node"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	PER NODE CACHE 16
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "app"."unordered"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	VIRTUAL
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE FUNCTION app.next_value(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT n + 1;
| $$;
< error
| 0A000 at or near "invoker": syntax error: unimplemented: this syntax
| detail: source SQL:\nCREATE FUNCTION app.next_value(n INT8)\n	RETURNS INT8\n	VOLATILE\n	NOT LEAKPROOF\n	CALLED ON NULL INPUT\n	LANGUAGE SQL\n	SECURITY INVOKER\n          ^
| hint: You have attempted to use a feature that is not yet implemented.\n\nPlease check the public issue tracker to check whether this problem is\nalready tracked. If you cannot find it there, please report the error\nwith details by creating a new issue.\n\nIf you would rather not post publicly, please contact us directly\nusing the support form.\n\nWe appreciate your feedback.\n
> exec
| CREATE TABLE "app"."T ""q"" x" (
|     "id" bigint NOT NULL,
|     "Col A" text COLLATE "en",
|     "j" jsonb,
|     CONSTRAINT "T ""q"" x_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INVERTED INDEX "J idx" ON app."T ""q"" x" (j);
< ok 0 -
> exec
| CREATE TABLE "app"."badges" (
|     "id" bigint NOT NULL,
|     "email" text,
|     "code" text,
|     CONSTRAINT "badges_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE UNIQUE INDEX badge_code ON app.badges (code ASC);
< ok 0 -
> exec
| COMMENT ON INDEX "app"."badges"@"badge_code" IS 'the index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "badge_code" ON "app"."badges" IS 'the constraint';
< ok 0 -
> exec
| CREATE TABLE "app"."calls" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT app.next_value(1),
|     CONSTRAINT "calls_pkey" PRIMARY KEY (id ASC)
| );
< error
| 42883 unknown function: app.next_value()
> exec
| CREATE PROCEDURE app.reset_calls()
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| DELETE FROM app.calls WHERE id > 0;
| $$;
< error
| 0A000 at or near "invoker": syntax error: unimplemented: this syntax
| detail: source SQL:\nCREATE PROCEDURE app.reset_calls()\n	LANGUAGE SQL\n	SECURITY INVOKER\n          ^
| hint: You have attempted to use a feature that is not yet implemented.\n\nPlease check the public issue tracker to check whether this problem is\nalready tracked. If you cannot find it there, please report the error\nwith details by creating a new issue.\n\nIf you would rather not post publicly, please contact us directly\nusing the support form.\n\nWe appreciate your feedback.\n
> exec
| CREATE TABLE "app"."child" (
|     "id" bigint NOT NULL,
|     "parent_id" bigint NOT NULL,
|     "note" text DEFAULT 'note',
|     CONSTRAINT "child_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INDEX child_note_idx ON app.child (note ASC);
< ok 0 -
> exec
| CREATE TABLE "app"."expiring" (
|     "id" bigint NOT NULL,
|     "gone" timestamp with time zone,
|     CONSTRAINT "expiring_pkey" PRIMARY KEY (id ASC)
| ) WITH (ttl='on', ttl_expiration_expression='gone');
< ok 0 -
> exec
| CREATE TABLE "app"."keyless" (
|     "a" bigint
| );
< ok 0 -
> exec
| COMMENT ON COLUMN "app"."keyless"."rowid" IS 'the hidden column';
< ok 0 -
> exec
| COMMENT ON INDEX "app"."keyless"@"keyless_pkey" IS 'its index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "keyless_pkey" ON "app"."keyless" IS 'its key';
< ok 0 -
> exec
| CREATE TABLE "app"."left_side" (
|     "id" bigint NOT NULL,
|     "other" bigint,
|     "n" bigint,
|     CONSTRAINT "left_side_pkey" PRIMARY KEY (id ASC),
|     CONSTRAINT "left_n_small" CHECK ((n < 100))
| );
< ok 0 -
> exec
| ALTER TABLE "app"."left_side" ADD CONSTRAINT "left_n_check" CHECK ((n > 0)) NOT VALID;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "left_n_small" ON "app"."left_side" IS 'a check';
< ok 0 -
> exec
| CREATE TABLE "app"."locked" (
|     "id" bigint NOT NULL,
|     "parent_id" bigint,
|     CONSTRAINT "locked_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INDEX locked_parent_idx ON app.locked (parent_id ASC);
< ok 0 -
> exec
| CREATE TABLE "app"."members" (
|     "id" bigint NOT NULL,
|     "email" text,
|     "Team Id" bigint,
|     "active" boolean,
|     CONSTRAINT "members_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "members_pkey" ON "app"."members" IS 'the member';
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX ("Team Id");
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "one_active" UNIQUE WITHOUT INDEX (active) NOT VALID;
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "one_team" UNIQUE WITHOUT INDEX ("Team Id", email) WHERE active;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "one_team" ON "app"."members" IS 'one member a team';
< ok 0 -
> exec
| ALTER TABLE "app"."members" ADD CONSTRAINT "unique_email" UNIQUE WITHOUT INDEX (email);
< ok 0 -
> exec
| CREATE TABLE "app"."numbered" (
|     "id" bigint GENERATED ALWAYS AS IDENTITY (VIRTUAL) NOT NULL,
|     "n" bigint GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20) NOT NULL,
|     CONSTRAINT "numbered_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."owner2" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "w" bigint DEFAULT nextval('app.later_seq'::REGCLASS),
|     "x" bigint ON UPDATE nextval('app.later_seq'::REGCLASS),
|     CONSTRAINT "owner2_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."early" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT nextval('app.owner2_id_seq'::REGCLASS),
|     CONSTRAINT "early_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."parent" (
|     "id" bigint NOT NULL,
|     "label" text NOT NULL,
|     CONSTRAINT "parent_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| COMMENT ON TABLE "app"."parent" IS 'a parent';
< ok 0 -
> exec
| COMMENT ON COLUMN "app"."parent"."label" IS 'the label';
< ok 0 -
> exec
| CREATE VIEW "app"."child_view" ("id", "note", "label") AS 
| SELECT c.id, c.note, p.label FROM app.child AS c JOIN app.parent AS p ON p.id = c.parent_id;
< ok 0 -
> exec
| CREATE TABLE "app"."ping" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "peer" bigint,
|     CONSTRAINT "ping_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."pong" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "peer" bigint DEFAULT nextval('app.ping_id_seq'::REGCLASS),
|     CONSTRAINT "pong_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."right_side" (
|     "id" bigint NOT NULL,
|     "other" bigint,
|     CONSTRAINT "right_side_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."self_ref" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "v" bigint,
|     CONSTRAINT "self_ref_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER SEQUENCE "app"."self_ref_id_seq" RENAME TO "app"."Self Seq";
< ok 0 -
> exec
| CREATE TABLE "app"."sharded" (
|     "id" bigint NOT NULL,
|     "n" bigint,
|     CONSTRAINT "sharded_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INDEX sharded_n_idx ON app.sharded (n ASC) USING HASH WITH ('bucket_count' = 16);
< ok 0 -
> exec
| CREATE TABLE "app"."spots" (
|     "id" bigint NOT NULL,
|     "spot" geometry,
|     CONSTRAINT "spots_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE INVERTED INDEX spots_spot_idx ON app.spots (spot) WITH ('s2_max_level' = 15, 'geometry_min_x' = 0);
< ok 0 -
> exec
| CREATE TABLE "app"."ticket" (
|     "id" bigint GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000) NOT NULL,
|     "seat" INT4 GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "note" text,
|     "body" text,
|     CONSTRAINT "ticket_pkey" PRIMARY KEY (id ASC),
|     FAMILY "hot" ("id", "seat", "note"),
|     FAMILY "cold" ("body")
| );
< ok 0 -
> exec
| ALTER SEQUENCE "app"."ticket_seat_seq" RENAME TO "app"."seat_numbers";
< ok 0 -
> exec
| COMMENT ON TABLE "app"."ticket" IS 'a ticket';
< ok 0 -
> exec
| CREATE TABLE "app"."ticket_use" (
|     "id" bigint NOT NULL,
|     "seat" bigint DEFAULT nextval('app.seat_numbers'::REGCLASS),
|     CONSTRAINT "ticket_use_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."typed" (
|     "id" bigint NOT NULL,
|     "names" VARCHAR(9)[],
|     "sizes" DECIMAL(5,2)[],
|     "moods" "app"."mood"[],
|     "feeling" "app"."mood" DEFAULT 'sad',
|     "span" INTERVAL HOUR TO SECOND,
|     "tick" INTERVAL(3),
|     "at" TIMESTAMP(3),
|     "clock" TIME(2),
|     "code" STRING(7),
|     "city" STRING(7) COLLATE "de",
|     CONSTRAINT "typed_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "app"."z_table" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "z_table_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE VIEW "app"."z_view" ("id") AS 
| SELECT id FROM app.z_table;
< ok 0 -
> exec
| CREATE VIEW "app"."a_view" ("id") AS 
| SELECT id FROM app.parent WHERE id IN (SELECT id FROM app.z_view);
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "app"."stored" ("id") AS 
| SELECT id FROM app.a_view;
< ok 0 -
> exec
| ALTER TABLE "app"."ping" ALTER COLUMN "peer" SET DEFAULT nextval('app.pong_id_seq'::REGCLASS);
< ok 0 -
> exec
| ALTER TABLE "app"."self_ref" ALTER COLUMN "v" SET DEFAULT nextval('app."Self Seq"'::REGCLASS);
< ok 0 -
> exec
| ALTER TABLE "app"."badges"
|     ADD CONSTRAINT "badges_email_fkey" FOREIGN KEY ("email")
|     REFERENCES "app"."members" ("email");
< ok 0 -
> exec
| ALTER TABLE "app"."child"
|     ADD CONSTRAINT "child_parent_id_fkey" FOREIGN KEY ("parent_id")
|     REFERENCES "app"."parent" ("id")
|     ON DELETE CASCADE
|     ON UPDATE RESTRICT;
< ok 0 -
> exec
| ALTER TABLE "app"."left_side"
|     ADD CONSTRAINT "left_other_fkey" FOREIGN KEY ("other")
|     REFERENCES "app"."right_side" ("id")
|     NOT VALID;
< ok 0 -
> exec
| ALTER TABLE "app"."locked"
|     ADD CONSTRAINT "locked_parent_id_fkey" FOREIGN KEY ("parent_id")
|     REFERENCES "app"."parent" ("id");
< ok 0 -
> exec
| ALTER TABLE "app"."right_side"
|     ADD CONSTRAINT "right_side_other_fkey" FOREIGN KEY ("other")
|     REFERENCES "app"."left_side" ("id");
< ok 0 -
> exec
| ALTER TABLE "app"."locked" SET (schema_locked = true);
< ok 0 -
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 24.1
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| dump
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testdriveronoldestrelease
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| the application
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| app
: string
| Self Seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| T "q" x
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| Col A
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: string
| en
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| T "q" x
: string
| j
: string
| jsonb
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| jsonb
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| a_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| badges
: string
| code
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child
: string
| note
: string
| text
: null
: null
: null
: int64 3
: string
| 'note'
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| note
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| child_view
: string
| label
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| counter
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| early
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| early
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| expiring
: string
| gone
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| extra
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| keyless
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| keyless
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: string
| the hidden column
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| later_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| left_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| left_side
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| locked
: string
| parent_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| email
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| Team Id
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| members
: string
| active
: string
| boolean
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| bool
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| numbered
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.numbered_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| numbered
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.numbered_n_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| numbered_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| numbered_n_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| owner2
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.owner2_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| owner2
: string
| w
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.later_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| owner2
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| owner2_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| parent
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| parent
: string
| label
: string
| text
: null
: null
: null
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| text
: string
| the label
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| per_node
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| ping
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ping
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ping_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| pong
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.pong_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| pong
: string
| peer
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.ping_id_seq'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| pong_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| right_side
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| right_side
: string
| other
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| seat_numbers
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| self_ref
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| self_ref
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app."Self Seq"'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| sharded
: string
| crdb_internal_n_shard_16
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16)
: string
| v
: string
|
< row
: string
| app
: string
| spots
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| spots
: string
| spot
: string
| geometry
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| geometry
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| stored
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('app.ticket_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
| a
< row
: string
| app
: string
| ticket
: string
| seat
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
: string
| NO
: string
|
: string
|
: string
| d
< row
: string
| app
: string
| ticket
: string
| note
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket
: string
| body
: string
| text
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_id_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| ticket_use
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| ticket_use
: string
| seat
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('app.seat_numbers'::REGCLASS)
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| names
: string
| ARRAY
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _varchar
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| sizes
: string
| ARRAY
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| _numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| moods
: string
| ARRAY
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| app
: string
| _mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| feeling
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| 'sad'
: string
| YES
: null
: string
| app
: string
| mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| span
: string
| interval
: null
: null
: null
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| tick
: string
| interval
: null
: null
: null
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| interval
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| at
: string
| timestamp without time zone
: null
: null
: null
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamp
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| clock
: string
| time without time zone
: null
: null
: null
: int64 9
: null
: string
| YES
: null
: string
| pg_catalog
: string
| time
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| code
: string
| text
: int64 7
: null
: null
: int64 10
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| typed
: string
| city
: string
| text
: int64 7
: null
: null
: int64 11
: null
: string
| YES
: string
| de
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| unordered
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| z_table
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| z_view
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| J idx
: string
| CREATE INDEX "J idx" ON dump.app."T ""q"" x" USING gin (j)
: string
| CREATE INVERTED INDEX "J idx" ON app."T ""q"" x" (j)
: null
: null
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON dump.app."T ""q"" x" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "T ""q"" x_pkey" ON app."T ""q"" x" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| CREATE UNIQUE INDEX badge_code ON dump.app.badges USING btree (code ASC)
: string
| CREATE UNIQUE INDEX badge_code ON app.badges (code ASC)
: null
: string
| the index
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| CREATE UNIQUE INDEX badges_pkey ON dump.app.badges USING btree (id ASC)
: string
| CREATE UNIQUE INDEX badges_pkey ON app.badges (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| child
: string
| child_note_idx
: string
| CREATE INDEX child_note_idx ON dump.app.child USING btree (note ASC)
: string
| CREATE INDEX child_note_idx ON app.child (note ASC)
: null
: null
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON dump.app.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON app.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| CREATE UNIQUE INDEX early_pkey ON dump.app.early USING btree (id ASC)
: string
| CREATE UNIQUE INDEX early_pkey ON app.early (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON dump.app.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON app.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON dump.app.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON app.keyless (rowid ASC)
: string
| PRIMARY KEY
: string
| its index
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| CREATE UNIQUE INDEX left_side_pkey ON dump.app.left_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX left_side_pkey ON app.left_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_idx
: string
| CREATE INDEX locked_parent_idx ON dump.app.locked USING btree (parent_id ASC)
: string
| CREATE INDEX locked_parent_idx ON app.locked (parent_id ASC)
: null
: null
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| CREATE UNIQUE INDEX locked_pkey ON dump.app.locked USING btree (id ASC)
: string
| CREATE UNIQUE INDEX locked_pkey ON app.locked (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| CREATE UNIQUE INDEX members_pkey ON dump.app.members USING btree (id ASC)
: string
| CREATE UNIQUE INDEX members_pkey ON app.members (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON dump.app.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON app.numbered (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| CREATE UNIQUE INDEX owner2_pkey ON dump.app.owner2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owner2_pkey ON app.owner2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| CREATE UNIQUE INDEX parent_pkey ON dump.app.parent USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parent_pkey ON app.parent (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| CREATE UNIQUE INDEX ping_pkey ON dump.app.ping USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ping_pkey ON app.ping (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| CREATE UNIQUE INDEX pong_pkey ON dump.app.pong USING btree (id ASC)
: string
| CREATE UNIQUE INDEX pong_pkey ON app.pong (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| CREATE UNIQUE INDEX right_side_pkey ON dump.app.right_side USING btree (id ASC)
: string
| CREATE UNIQUE INDEX right_side_pkey ON app.right_side (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| CREATE UNIQUE INDEX self_ref_pkey ON dump.app.self_ref USING btree (id ASC)
: string
| CREATE UNIQUE INDEX self_ref_pkey ON app.self_ref (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| sharded
: string
| sharded_n_idx
: string
| CREATE INDEX sharded_n_idx ON dump.app.sharded USING btree (n ASC) USING HASH WITH (bucket_count=16)
: string
| CREATE INDEX sharded_n_idx ON app.sharded (n ASC) USING HASH WITH (bucket_count=16)
: null
: null
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| CREATE UNIQUE INDEX sharded_pkey ON dump.app.sharded USING btree (id ASC)
: string
| CREATE UNIQUE INDEX sharded_pkey ON app.sharded (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| CREATE UNIQUE INDEX spots_pkey ON dump.app.spots USING btree (id ASC)
: string
| CREATE UNIQUE INDEX spots_pkey ON app.spots (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| spots
: string
| spots_spot_idx
: string
| CREATE INDEX spots_spot_idx ON dump.app.spots USING gin (spot)
: string
| CREATE INVERTED INDEX spots_spot_idx ON app.spots (spot) WITH (s2_max_level=15, geometry_min_x=0)
: null
: null
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| CREATE UNIQUE INDEX stored_pkey ON dump.app.stored USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX stored_pkey ON app.stored (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| CREATE UNIQUE INDEX ticket_pkey ON dump.app.ticket USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_pkey ON app.ticket (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON dump.app.ticket_use USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ticket_use_pkey ON app.ticket_use (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| CREATE UNIQUE INDEX typed_pkey ON dump.app.typed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX typed_pkey ON app.typed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| CREATE UNIQUE INDEX z_table_pkey ON dump.app.z_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX z_table_pkey ON app.z_table (id ASC)
: string
| PRIMARY KEY
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| badges
: string
| badge_code
: bool false
: string
| UNIQUE (code ASC)
: bool true
: string
| the constraint
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: bool false
: string
| PRIMARY KEY (rowid ASC)
: bool true
: string
| its key
< row
: string
| app
: string
| members
: string
| Any Team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id)
: bool true
: null
< row
: string
| app
: string
| members
: string
| members_pkey
: bool false
: string
| PRIMARY KEY (id ASC)
: bool true
: string
| the member
< row
: string
| app
: string
| members
: string
| one_active
: bool true
: string
| UNIQUE WITHOUT INDEX (active) NOT VALID
: bool false
: null
< row
: string
| app
: string
| members
: string
| one_team
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id, email) WHERE (active)
: bool true
: string
| one member a team
< row
: string
| app
: string
| members
: string
| unique_email
: bool true
: string
| UNIQUE WITHOUT INDEX (email)
: bool true
: null
> query
|
| SELECT table_schema, table_name, constraint_name, column_name
| FROM information_schema.key_column_usage
| WHERE table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY table_schema, table_name, constraint_name, ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "constraint_name" "TEXT"
< column "column_name" "TEXT"
< row
: string
| app
: string
| Self Seq
: string
| primary
: string
| value
< row
: string
| app
: string
| T "q" x
: string
| T "q" x_pkey
: string
| id
< row
: string
| app
: string
| badges
: string
| badge_code
: string
| code
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| email
< row
: string
| app
: string
| badges
: string
| badges_pkey
: string
| id
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| child
: string
| child_pkey
: string
| id
< row
: string
| app
: string
| counter
: string
| primary
: string
| value
< row
: string
| app
: string
| early
: string
| early_pkey
: string
| id
< row
: string
| app
: string
| expiring
: string
| expiring_pkey
: string
| id
< row
: string
| app
: string
| extra
: string
| primary
: string
| value
< row
: string
| app
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| app
: string
| later_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| other
< row
: string
| app
: string
| left_side
: string
| left_side_pkey
: string
| id
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| parent_id
< row
: string
| app
: string
| locked
: string
| locked_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| Any Team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| members_pkey
: string
| id
< row
: string
| app
: string
| members
: string
| one_active
: string
| active
< row
: string
| app
: string
| members
: string
| one_team
: string
| Team Id
< row
: string
| app
: string
| members
: string
| one_team
: string
| email
< row
: string
| app
: string
| members
: string
| unique_email
: string
| email
< row
: string
| app
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| app
: string
| numbered_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| owner2
: string
| owner2_pkey
: string
| id
< row
: string
| app
: string
| owner2_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| parent
: string
| parent_pkey
: string
| id
< row
: string
| app
: string
| per_node
: string
| primary
: string
| value
< row
: string
| app
: string
| ping
: string
| ping_pkey
: string
| id
< row
: string
| app
: string
| ping_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| pong
: string
| pong_pkey
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| other
< row
: string
| app
: string
| right_side
: string
| right_side_pkey
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| primary
: string
| value
< row
: string
| app
: string
| self_ref
: string
| self_ref_pkey
: string
| id
< row
: string
| app
: string
| sharded
: string
| sharded_pkey
: string
| id
< row
: string
| app
: string
| spots
: string
| spots_pkey
: string
| id
< row
: string
| app
: string
| stored
: string
| stored_pkey
: string
| rowid
< row
: string
| app
: string
| ticket
: string
| ticket_pkey
: string
| id
< row
: string
| app
: string
| ticket_id_seq
: string
| primary
: string
| value
< row
: string
| app
: string
| ticket_use
: string
| ticket_use_pkey
: string
| id
< row
: string
| app
: string
| typed
: string
| typed_pkey
: string
| id
< row
: string
| app
: string
| unordered
: string
| primary
: string
| value
< row
: string
| app
: string
| z_table
: string
| z_table_pkey
: string
| id
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| app
: string
| T "q" x
: string
| table
: string
| CREATE TABLE app."T ""q"" x" (
| 	id INT8 NOT NULL,
| 	"Col A" STRING COLLATE en NULL,
| 	j JSONB NULL,
| 	CONSTRAINT "T ""q"" x_pkey" PRIMARY KEY (id ASC),
| 	INVERTED INDEX "J idx" (j)
| )
< row
: string
| app
: string
| badges
: string
| table
: string
| CREATE TABLE app.badges (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	code STRING NULL,
| 	CONSTRAINT badges_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX badge_code (code ASC)
| );
| COMMENT ON INDEX app.badges@badge_code IS 'the index';
| COMMENT ON CONSTRAINT badge_code ON app.badges IS 'the constraint'
< row
: string
| app
: string
| child
: string
| table
: string
| CREATE TABLE app.child (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NOT NULL,
| 	note STRING NULL DEFAULT 'note':::STRING,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC),
| 	INDEX child_note_idx (note ASC)
| )
< row
: string
| app
: string
| early
: string
| table
: string
| CREATE TABLE app.early (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT nextval('app.owner2_id_seq'::REGCLASS),
| 	CONSTRAINT early_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| expiring
: string
| table
: string
| CREATE TABLE app.expiring (
| 	id INT8 NOT NULL,
| 	gone TIMESTAMPTZ NULL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'gone')
< row
: string
| app
: string
| keyless
: string
| table
: string
| CREATE TABLE app.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN app.keyless.rowid IS 'the hidden column';
| COMMENT ON INDEX app.keyless@keyless_pkey IS 'its index';
| COMMENT ON CONSTRAINT keyless_pkey ON app.keyless IS 'its key'
< row
: string
| app
: string
| left_side
: string
| table
: string
| CREATE TABLE app.left_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	n INT8 NULL,
| 	CONSTRAINT left_side_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT left_n_small CHECK (n < 100:::INT8),
| 	CONSTRAINT left_n_check CHECK (n > 0:::INT8) NOT VALID
| );
| COMMENT ON CONSTRAINT left_n_small ON app.left_side IS 'a check'
< row
: string
| app
: string
| locked
: string
| table
: string
| CREATE TABLE app.locked (
| 	id INT8 NOT NULL,
| 	parent_id INT8 NULL,
| 	CONSTRAINT locked_pkey PRIMARY KEY (id ASC),
| 	INDEX locked_parent_idx (parent_id ASC)
| ) WITH (schema_locked = true)
< row
: string
| app
: string
| members
: string
| table
: string
| CREATE TABLE app.members (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	"Team Id" INT8 NULL,
| 	active BOOL NULL,
| 	CONSTRAINT members_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT "Any Team" UNIQUE WITHOUT INDEX (Team Id),
| 	CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID,
| 	CONSTRAINT one_team UNIQUE WITHOUT INDEX (email, Team Id) WHERE active,
| 	CONSTRAINT unique_email UNIQUE WITHOUT INDEX (email)
| );
| COMMENT ON CONSTRAINT members_pkey ON app.members IS 'the member';
| COMMENT ON CONSTRAINT one_team ON app.members IS 'one member a team'
< row
: string
| app
: string
| numbered
: string
| table
: string
| CREATE TABLE app.numbered (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (VIRTUAL),
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20),
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| numbered_id_seq
: string
| sequence
: string
| CREATE SEQUENCE app.numbered_id_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| owner2
: string
| table
: string
| CREATE TABLE app.owner2 (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	w INT8 NULL DEFAULT nextval('app.later_seq'::REGCLASS),
| 	x INT8 NULL ON UPDATE nextval('app.later_seq'::REGCLASS),
| 	CONSTRAINT owner2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| parent
: string
| table
: string
| CREATE TABLE app.parent (
| 	id INT8 NOT NULL,
| 	label STRING NOT NULL,
| 	CONSTRAINT parent_pkey PRIMARY KEY (id ASC)
| );
| COMMENT ON TABLE app.parent IS 'a parent';
| COMMENT ON COLUMN app.parent.label IS 'the label'
< row
: string
| app
: string
| ping
: string
| table
: string
| CREATE TABLE app.ping (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.pong_id_seq'::REGCLASS),
| 	CONSTRAINT ping_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| pong
: string
| table
: string
| CREATE TABLE app.pong (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	peer INT8 NULL DEFAULT nextval('app.ping_id_seq'::REGCLASS),
| 	CONSTRAINT pong_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| right_side
: string
| table
: string
| CREATE TABLE app.right_side (
| 	id INT8 NOT NULL,
| 	other INT8 NULL,
| 	CONSTRAINT right_side_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| self_ref
: string
| table
: string
| CREATE TABLE app.self_ref (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	v INT8 NULL DEFAULT nextval('app."Self Seq"'::REGCLASS),
| 	CONSTRAINT self_ref_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| sharded
: string
| table
: string
| CREATE TABLE app.sharded (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	crdb_internal_n_shard_16 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(n))), 16:::INT8)) VIRTUAL,
| 	CONSTRAINT sharded_pkey PRIMARY KEY (id ASC),
| 	INDEX sharded_n_idx (n ASC) USING HASH WITH (bucket_count=16)
| )
< row
: string
| app
: string
| spots
: string
| table
: string
| CREATE TABLE app.spots (
| 	id INT8 NOT NULL,
| 	spot GEOMETRY NULL,
| 	CONSTRAINT spots_pkey PRIMARY KEY (id ASC),
| 	INVERTED INDEX spots_spot_idx (spot) WITH (s2_max_level=15, geometry_min_x=0)
| )
< row
: string
| app
: string
| ticket
: string
| table
: string
| CREATE TABLE app.ticket (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MAXVALUE 1000),
| 	seat INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	note STRING NULL,
| 	body STRING NULL,
| 	CONSTRAINT ticket_pkey PRIMARY KEY (id ASC),
| 	FAMILY hot (id, seat, note),
| 	FAMILY cold (body)
| );
| COMMENT ON TABLE app.ticket IS 'a ticket'
< row
: string
| app
: string
| ticket_use
: string
| table
: string
| CREATE TABLE app.ticket_use (
| 	id INT8 NOT NULL,
| 	seat INT8 NULL DEFAULT nextval('app.seat_numbers'::REGCLASS),
| 	CONSTRAINT ticket_use_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| typed
: string
| table
: string
| CREATE TABLE app.typed (
| 	id INT8 NOT NULL,
| 	names VARCHAR(9)[] NULL,
| 	sizes DECIMAL(5,2)[] NULL,
| 	moods dump.app.mood[] NULL,
| 	feeling dump.app.mood NULL DEFAULT 'sad':::dump.app.mood,
| 	span INTERVAL HOUR TO SECOND NULL,
| 	tick INTERVAL(3) NULL,
| 	at TIMESTAMP(3) NULL,
| 	clock TIME(2) NULL,
| 	code STRING(7) NULL,
| 	city STRING(7) COLLATE de NULL,
| 	CONSTRAINT typed_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| unordered
: string
| sequence
: string
| CREATE SEQUENCE app.unordered AS INT8 MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| app
: string
| z_table
: string
| table
: string
| CREATE TABLE app.z_table (
| 	id INT8 NOT NULL,
| 	CONSTRAINT z_table_pkey PRIMARY KEY (id ASC)
| )
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| left_side
: string
| left_n_check
: string
| CHECK ((n > 0)) NOT VALID
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_n_small
: string
| CHECK ((n < 100))
: bool true
: string
| a check
< row
: string
| app
: string
| sharded
: string
| check_crdb_internal_n_shard_16
: string
| CHECK ((crdb_internal_n_shard_16 IN (0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)))
: bool true
: null
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| app
: string
| badges
: string
| badges_email_fkey
: string
| app
: string
| members
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (email) REFERENCES app.members(email)
: bool false
: null
< row
: string
| app
: string
| child
: string
| child_parent_id_fkey
: string
| app
: string
| parent
: string
| c
: string
| r
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id) ON DELETE CASCADE ON UPDATE RESTRICT
: bool false
: null
< row
: string
| app
: string
| left_side
: string
| left_other_fkey
: string
| app
: string
| right_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.right_side(id) NOT VALID
: bool true
: null
< row
: string
| app
: string
| locked
: string
| locked_parent_id_fkey
: string
| app
: string
| parent
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (parent_id) REFERENCES app.parent(id)
: bool false
: null
< row
: string
| app
: string
| right_side
: string
| right_side_other_fkey
: string
| app
: string
| left_side
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (other) REFERENCES app.left_side(id)
: bool false
: null
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| app
: string
| T "q" x
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| badges
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| early
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='gone'
: bool false
: bool false
< row
: string
| app
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| left_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| locked
: int64 0
: null
: string
| schema_locked=true
: bool false
: bool false
< row
: string
| app
: string
| members
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| numbered
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| owner2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| parent
: int64 0
: string
| a parent
: null
: bool false
: bool false
< row
: string
| app
: string
| ping
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| pong
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| right_side
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| self_ref
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| sharded
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| spots
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket
: int64 0
: string
| a ticket
: null
: bool false
: bool false
< row
: string
| app
: string
| ticket_use
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| typed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| z_table
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| a_view
: string
| SELECT id FROM dump.app.parent WHERE id IN (SELECT id FROM dump.app.z_view)
: null
< row
: string
| app
: string
| child_view
: string
| SELECT c.id, c.note, p.label FROM dump.app.child AS c JOIN dump.app.parent AS p ON p.id = c.parent_id
: null
< row
: string
| app
: string
| z_view
: string
| SELECT id FROM dump.app.z_table
: null
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| stored
: string
| SELECT id FROM dump.app.a_view
: null
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	pg_attribute.attname as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE pg_attribute.attnum > 0
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| app
: string
| a_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| a_view
: string
| app
: string
| z_view
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| note
< row
: string
| app
: string
| child_view
: string
| app
: string
| child
: string
| parent_id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| id
< row
: string
| app
: string
| child_view
: string
| app
: string
| parent
: string
| label
< row
: string
| app
: string
| stored
: string
| app
: string
| a_view
: string
| id
< row
: string
| app
: string
| z_view
: string
| app
: string
| z_table
: string
| id
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
< row
: string
| app
: string
| Self Seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| self_ref
: string
| id
< row
: string
| app
: string
| counter
: string
| INT8
: string
| 10
: string
| 1
: string
| 9223372036854775807
: string
| 2
: string
| NO
: null
: null
< row
: string
| app
: string
| extra
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| later_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| numbered_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| id
< row
: string
| app
: string
| numbered_n_seq
: string
| INT8
: string
| 5
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| numbered
: string
| n
< row
: string
| app
: string
| owner2_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| owner2
: string
| id
< row
: string
| app
: string
| per_node
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| app
: string
| ping_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| ping
: string
| id
< row
: string
| app
: string
| pong_id_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| pong
: string
| id
< row
: string
| app
: string
| seat_numbers
: string
| INT4
: string
| 1
: string
| 1
: string
| 2147483647
: string
| 1
: string
| NO
: string
| ticket
: string
| seat
< row
: string
| app
: string
| ticket_id_seq
: string
| INT8
: string
| 10
: string
| 1
: string
| 1000
: string
| 5
: string
| NO
: string
| ticket
: string
| id
< row
: string
| app
: string
| unordered
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| app
: string
| mood
: string
| sad
: null
: bool false
< row
: string
| app
: string
| mood
: string
| it's ok
: null
: bool false
< row
: string
| app
: string
| nothing
: null
: null
: bool false
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
< row
: string
| app
: string
| pair
: string
| a
: string
| bigint
: null
< row
: string
| app
: string
| pair
: string
| b
: string
| text
: null
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> commit
< ok

== TestDriverOnOldestRelease/explain v24.1#1
> exec
| ANALYZE app.customer; ANALYZE app.orders; ANALYZE app.big;
< ok 0 -
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT * FROM app.customer WHERE id = 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • scan
< row
: string
|   estimated row count: 1 (50% of the table; stats collected 0 seconds ago)
< row
: string
|   table: customer@customer_pkey
< row
: string
|   spans: [/1 - /1]
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT * FROM app.customer WHERE id = 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • scan
< row
: string
|   estimated row count: 1 (50% of the table; stats collected 0 seconds ago)
< row
: string
|   table: customer@customer_pkey
< row
: string
|   spans: [/1 - /1]
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMUV2L2zAQfO-vWPapLXuN_SootFxSash9NA60UEzYszY5cbLlamWuR_B_L3Iu9IMWaoO0mh12ZqQj6jePBldfbtfvq2t4uazqbf1p_Qrq1Xp1uYXX8GFzcwU8DG_aUVPoJMLnj6vNCpyFt1AiYR-sXHMniuYrltgQDjG0ohpiho4zobLf0RSErh_GlOGGsA1R0BwxueQFDW75zstG2EpcFEhoJbHzmYxn7XfnYjc8yBMSXgY_dr0acJaAfdrlXTp2nqDnTgi6ECzBfch14oMS3LHnvhWCyMkFAu3Ye4I2CiexSFgPnEcuykWBzUQYxvTTtSY-CJryl5jVEk0x0f8n3YgOoVf5LeS_lIo_lC7KqSEUe5hv_IgaxtjKbQztzD0db2bLM2BF06lbZjlNVX9uaYrC3cl-Q7j34XHnLBosnr-LvyzPf376veeD5mD1fXicx26fhmxrz16F8IofZClJYud6p8m1aPbsVabpxY8BAL8uy4Q
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT c.name, sum(o.amount) FROM app.customer AS c JOIN app.orders AS o ON o.customer_id = c.id GROUP BY c.name ORDER BY 2 DESC LIMIT 5;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • top-k
< row
: string
| │ estimated row count: 2
< row
: string
| │ order: -sum
< row
: string
| │ k: 5
< row
: string
| │
< row
: string
| └── • group (hash)
< row
: string
|     │ estimated row count: 2
< row
: string
|     │ group by: name
< row
: string
|     │
< row
: string
|     └── • lookup join
< row
: string
|         │ estimated row count: 3
< row
: string
|         │ table: customer@customer_pkey
< row
: string
|         │ equality: (customer_id) = (id)
< row
: string
|         │ equality cols are key
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT c.name, sum(o.amount) FROM app.customer AS c JOIN app.orders AS o ON o.customer_id = c.id GROUP BY c.name ORDER BY 2 DESC LIMIT 5;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • top-k
< row
: string
| │ estimated row count: 2
< row
: string
| │ order: -sum
< row
: string
| │ k: 5
< row
: string
| │
< row
: string
| └── • group (hash)
< row
: string
|     │ estimated row count: 2
< row
: string
|     │ group by: name
< row
: string
|     │
< row
: string
|     └── • lookup join
< row
: string
|         │ estimated row count: 3
< row
: string
|         │ table: customer@customer_pkey
< row
: string
|         │ equality: (customer_id) = (id)
< row
: string
|         │ equality cols are key
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUklFr20oQhd_vrxjmyYa1Y8nJy8IF-ca-RakspZYCDcWYrTR21UhadXdFGoz_e1nZSR1RhcYGiT0znPNpdvaofxTIcfH5Npj5IQzmfpzEn4IhxItgcZ1AOq5ESQx0Uw7kWJSyqcwQ_l9FSxB1PU4bbWRJCmYxpHAT-WErS5WR0laUEIUgX_o2eQb_QjrOM_iwiu5u4b_7UwREq_liZc8uzBfxNQT-0k_gChlWMqNQlKSRf0EH1wxrJVPSWior7dsGP_uJfMIwr-rGWHnNMJWKkO_R5KYg5JiIrwWtSGSkLibIMCMj8sI245HYO7429QM9IcNrWTRlpTmc4TM4DgEZxrWwxRGuDwxlY34HayN2hNw5I_XnyCcH9vewNzKvTqzOa9ZnGu8F68QbSPnQ1PBd5hXIioPnnH9EnjGwl4kMo8Zw8C6Z5_ayux125z3ss91O0U4YqS7c1-wt0iy834RRsgnvgmDgOUM7y7vlwHOHvTjTDo77HpxYKkPqYtpBcUfIMJH1Rw5XvcGXneDpe4JXpGtZaXoV3Jc06SSNnMOaIWW7dvH3qGWjUrpVMm17j8eoRW6FjLQ5Vh0bp41fPZe0USTKlxU8d3LedHL7nZyuk_um07Tfye06Td90uux3mtiJbQv5uMkz5Dg5_UZ_eJz-dj23hdhpe23xN_nY2iZPtR36VhSaGC7FA83JkCrzKtcmT5FvRaHpcPjn1wAwnrAj
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN WITH totals AS (SELECT customer_id, amount, row_number() OVER (PARTITION BY customer_id ORDER BY amount DESC) AS n FROM app.orders) SELECT * FROM totals WHERE n = 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • render
< row
: string
| │
< row
: string
| └── • filter
< row
: string
|     │ estimated row count: 1
< row
: string
|     │ filter: row_number = 1
< row
: string
|     │
< row
: string
|     └── • window
< row
: string
|         │ estimated row count: 3
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) WITH totals AS (SELECT customer_id, amount, row_number() OVER (PARTITION BY customer_id ORDER BY amount DESC) AS n FROM app.orders) SELECT * FROM totals WHERE n = 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • render
< row
: string
| │
< row
: string
| └── • filter
< row
: string
|     │ estimated row count: 1
< row
: string
|     │ filter: row_number = 1
< row
: string
|     │
< row
: string
|     └── • window
< row
: string
|         │ estimated row count: 3
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUkl-Lm0AUxd_7KYb7pGXSjealDBSym7iskMRUbdNSQpjVm1RWZ-zMSLqEfPcymm6TsAldBcX755wfZ9yB_lUCg-DbfHIbzogzDpM0-TxxySJMH4iRhpea3CbESYJJMEpJ1mgjK1SrIqeEV7IRhhIltyvRVI-oHJdEX4OYOPPbOA3TMJqRu-_HSySKx0Fsi90yGQfJyLUOgtzH0ZTwuv4gVY5Ku-Tg-b7rHGAWD0EcEEE-EQ8oCJnjjFeogf0AD5YUaiUz1FoqW9q1A2H-G1ifQiHqxtjykkImFQLbgSlMicAg5Y8lxshzVDd9oJCj4UVph6HDGXavVf2Ez0BhJMumEpq9lghQSGpumz1Y7inIxvwz1oZvEJh3RBqOgfX39P9hF4XI5RbVjXdKepw6I0PbjaPFavZlehfEjkucl_SHfs-9yOafsXlvYbsvSoMK1Y1_ytbVGRkO7NExxsJZ-vEiwuAMwX8LQoy6lkLjCcAlp_6ZU8_bLylgvmn_qR1o2agM50pm7Wz3GbXIbSFHbbquZ-20CcXfljYKefVyusdK3lUl_7KSd67kX1UaXGNaUliXcrsqcmDQP1y9Vx6HewB2gW-0DTv5KbetbPpc26jWvNRIYcqfcIwGVVWIQpsiA7bmpcb9_t2fAQDznWnP
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT id FROM app.customer WHERE id IN (SELECT customer_id FROM app.orders WHERE amount > 5);
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • lookup join
< row
: string
| │ estimated row count: 2
< row
: string
| │ table: customer@customer_pkey
< row
: string
| │ equality: (customer_id) = (id)
< row
: string
| │ equality cols are key
< row
: string
| │
< row
: string
| └── • distinct
< row
: string
|     │ estimated row count: 2
< row
: string
|     │ distinct on: customer_id
< row
: string
|     │
< row
: string
|     └── • filter
< row
: string
|         │ estimated row count: 2
< row
: string
|         │ filter: amount > 5
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN
< row
: string
|
< row
: string
| index recommendations: 1
< row
: string
| 1. type: index creation
< row
: string
|    SQL command: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (amount) STORING (customer_id);
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT id FROM app.customer WHERE id IN (SELECT customer_id FROM app.orders WHERE amount > 5);
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • lookup join
< row
: string
| │ estimated row count: 2
< row
: string
| │ table: customer@customer_pkey
< row
: string
| │ equality: (customer_id) = (id)
< row
: string
| │ equality cols are key
< row
: string
| │
< row
: string
| └── • distinct
< row
: string
|     │ estimated row count: 2
< row
: string
|     │ distinct on: customer_id
< row
: string
|     │
< row
: string
|     └── • filter
< row
: string
|         │ estimated row count: 2
< row
: string
|         │ filter: amount > 5
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUkk-P2jAQxe_9FNacupK35A-9-MQKsmoqWLaA1EotQm48UJfETm1H2xXiu1cOgULUoAJSosyM3_tpnndgf-XAIPnyPH5In8jbUTpfzD-N78g8GSfDBZGCPM6mE8LL8l1WWacLNOTzh2SW-JY_0Qwem6vzE9oINLaZ54WulCPfqiCIkby_AwpKC3ziBVpgXyGEJYXS6Ayt1caXdvVAKn4DCyhIVVbOl5cUMm0Q2A6cdDkCgwX_nuMMuUDTC4CCQMdl7ofhwDA4vFblFl-BwlDnVaEsO8emDSFQmJfcN-9huaegK_fX2Dq-QWDhGWk6Ahbs6f_DPsrcoUHTCy9JD3VGBtFpSYyxUTJMJw9joDCtHCODsBMqakGFt0CNpHVSZa4XXUJd8YtbftEtfh-1VE1g8aXjMZLBKZsmtLHW26okP7VURKt6FWdJSnFaUdSJ3G8hx7cgz9CWWlm8wO1yClpO9-F-SQHFpr7sO7C6Mhk-G53Vs4fPaY1cFwRad-iG3s66VB1b1hnkxenanSuFV5WibqWwrRRdVYq7laK2UnxVqd-tFPiNrXP9spICGATN7_4fj-bfB3-Ab6yPbf5Dv9Syi9fSL33Nc4sUJnyLI3RoCqn8nc-ArXlucb9_82cAM7ijAQ
< row
: string
|
< row
: string
| index recommendations: 1
< row
: string
| 1. type: index creation
< row
: string
|    SQL command: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (amount) STORING (customer_id);
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT * FROM app.customer_orders;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • lookup join
< row
: string
| │ estimated row count: 3
< row
: string
| │ table: customer@customer_pkey
< row
: string
| │ equality: (customer_id) = (id)
< row
: string
| │ equality cols are key
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: FULL SCAN
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT * FROM app.customer_orders;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • lookup join
< row
: string
| │ estimated row count: 3
< row
: string
| │ table: customer@customer_pkey
< row
: string
| │ equality: (customer_id) = (id)
< row
: string
| │ equality cols are key
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUkVFv0zAUhd_5FdZ5AuRCU9iLn4LWIgV162j6gISiyiS3xTTxDbajMVX578hpV7aKTZBIiXx9cs534j38zxoKsy838w_ZtXg5zfJV_nn-SuSz-exyJV6Lj8vFldBt-6bsfOCG3JpdRc5DwnJF17ohD_UVCQqJ1nFJ3rOLo_0gyKpfUGMJY9suxHEhUbIjqD2CCTVBYaW_1bQkXZF7O4ZERUGbOopxCEsPr3W7oztIXHLdNdYrYSopTlxxoRvubIBE3uooGKHoJbgLf8J90FuCSh7QZlOocS__HfgTG3vkTR7z3tOkJ6wj85x517XiBxsr2CqRTs6LWN0QJBZdUCJ9L9MLmSYyffdkg8lZg-R_GizJt2w9PaJ_Kml8ljRK-kKCqu1w9Ht47lxJN47LQXtYLgbkYVCRD4fdJMb5kNn7LR8c6eZ0AA-dkmedJs85FRKbmm_XpoLC-HiN_vI43heIH-itj78o_863g-3qro0FN7r2JHGldzSlQK4x1vhgSqiNrj31_YvfAwATfRBM
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT * FROM app.order_totals;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • scan
< row
: string
|   missing stats
< row
: string
|   table: order_totals@order_totals_pkey
< row
: string
|   spans: FULL SCAN
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT * FROM app.order_totals;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • scan
< row
: string
|   missing stats
< row
: string
|   table: order_totals@order_totals_pkey
< row
: string
|   spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMkF_L0zAYxe_9FOVcqWTa3niRK-XdhMLeP669EKSU2DybYWkT86TMUfrdJd3EKQpvC4HnnJOcXzKBv1tIbD4_bT-UD9nLdVnV1aftq6zabDd3dfY6-7h7vM-U929c0BTa6KKyDIHBaXpQPTHkFxRoBHxwHTG7kKRpCZT6B2QuYAY_xiQ3Ap0LBDkhmmgJErX6amlHSlN4m0NAU1TGpjBuK9_fDq0_0hkCd86O_cAy60aOrqfQGi2yJQOByqvkrdDMAm6Mvxk4qgNBFjfQ5Royn8XzuXfE3g1MfyD_ryn_q2lVzI0A6cPyfhPYjaGjp-C6JXsZHxfkRdDE8eIWqY5jOfyyOAZS_QW_Edhbd2qNhkR-_Vb_WK7_O6QN6sDpYtU3d1qOrc8-Ye2VZRK4V0daU6TQm8FwNB3kXlmmeX7xcwAocrr3
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT name, balance FROM app.customer@customer_name_idx WHERE balance > 0;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • filter
< row
: string
| │ estimated row count: 2
< row
: string
| │ filter: balance > 0
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 2 (100% of the table; stats collected 0 seconds ago)
< row
: string
|       table: customer@customer_name_idx
< row
: string
|       spans: FULL SCAN
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT name, balance FROM app.customer@customer_name_idx WHERE balance > 0;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • filter
< row
: string
| │ estimated row count: 2
< row
: string
| │ filter: balance > 0
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 2 (100% of the table; stats collected 0 seconds ago)
< row
: string
|       table: customer@customer_name_idx
< row
: string
|       spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUkVFr2zAUhd_3K8R52kBZ7exhoKeWxGWGpO2SwAabCap9k4nJlqcr047g_z7ktFlTlrLaYOyjo3M-Xe_AvywUsq83s4v8Sryd5svV8vPsnVhms2yyEo2uSYpbbXVTkrhcXM-Fbtv3ZcfB1eTPH1_W0bg21b348ilbZIcd37sk-UAigUTjKrrSNTHUN6QoJFrvSmJ2Pkq7wZBX91CJhGnaLkS5kCidJ6gdggmWoLDSt5YWpCvyZzG4oqCNjWac5oLExNmublgdHwoSy1ZHeYSil3Bd-FvNQW8JKn3Cmk-hkl7-P-6lsYE8-bP0mHWvK3E-PkxJKTXNJvn8YnYSZfwMJX0NyoK4dQ3TEcippuRZ0yjtCwmqtsMf3IFd50u68a4cvPvP6wF5ECrisF9NYx2HvHlc4uBJ14dJPk1KX0wav5RUSGysu1ubCgrJwzX6x-Ph_oi4QW85jmj5w90NsavfbTzgRlsmibn-SVMK5GvTGA6mhNpoy9T3b_4MABW4DFI
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT app.add(1, 2);
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • values
< row
: string
|   size: 1 column, 1 row
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT app.add(1, 2);
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • values
< row
: string
|   size: 1 column, 1 row
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMj09LwzAYxu9-ivKcNsi09SS5iduhMOe0OwhSJDTvZjBrat7UKaXfXZpOFPGwBAJ53j-_5-nAbxYSi8f18jpfJZN5XmyK--U0KRbLxc0mUU1zrrSeZCK5nEKgdppWak8M-YQMpUDjXUXMzg9SFxty_QGZCpi6acMglwKV8wTZIZhgCRLWVcom78q2xEl6kUJAU1DGxv5ewLXhZ5qD2hFk9guXzyHTXpxOfCBuXM10Ein9Q5plfSlAeheTd2DX-orW3lUx6fi9i4uioInDWM0GHIe8_i5x8KT2o_1SYGvd4dloSKTHM_vnOd4rDANqx0Ow4sUd4trNZzPY2irLJHCrXmlOgfze1IaDqSC3yjL1_dnXAGNenM0
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT * FROM app.orders WHERE id = 1 FOR UPDATE;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • render
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: [/1 - /1]
< row
: string
|       locking strength: for update
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT * FROM app.orders WHERE id = 1 FOR UPDATE;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • render
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: [/1 - /1]
< row
: string
|       locking strength: for update
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMUe-L1DAQ_e5fMcwnPXJee-oHA0KXbQ8Lu7drW1GQUmIzu5Zrm5pJOY-l_7ukvcUfKFwLSebNm7z3yAn5e4sSk8_7zSq9hedxmhf5h80LyJNNsi7gAm6y3RbUMLw0VpNl-PQ-yRJoNLyDEG52GXzcx6siQYG90XSrOmKUXzDEUuBgTU3MxnroNBNS_QNlILDph9F5uBRYG0soT-ga1xJKLNTXljJSmuxVgAI1OdW0noyLiWjZquGOHlDg2rRj17OERguoR3amI1v5QnVm7J2AoVU16Uq5M1TV1DtGgfmg_ORVOCtl1GuyEqJQQHQtIHolIHotIHrjzxfXUso4Wafb1QbLSaAZ3a8U7NSRUIa_xU5jlMEknp48Ix5Mz_RH6P8pBX8pXYZTKZD0cX6BE7IZbU17a-qZu5S72fIMaGK3dEMvxy7tzy12llS32C8FHlpzXzUaJQaP3-U_lsf_LfoBdWQfLP9m7udri4fB2zqolkngVt1RTI5s1_QNu6ZGeVAt0zQ9-zkAHhnPQg
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN VALUES (1, 'a'), (2, 'b');
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • values
< row
: string
|   size: 2 columns, 2 rows
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) VALUES (1, 'a'), (2, 'b');
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • values
< row
: string
|   size: 2 columns, 2 rows
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMkNFL6zAUxt_vXxG-l26Qcdv7mLfB9lDYndNOEaRIbE9nMWtqTuqU0v9dmiqK-LAQAvnOyfl9X3rws4HC-na3WaZbMVul2T673MzFzXJzvc7ELJEi0tFcitk_KaKHaA6Jxpa01UdiqDskyCVaZwtitm6U-tCQlq9QsUTdtJ0f5VyisI6gevjaG4KCsYU24kWbjljEf2NIlOR1bUL_IGE7__WavT4QVPINl66g4kGeT7wibm3DdBYp_kFaJEMuQeUhJO_BtnMF7ZwtQtLpehEGBaEk9lM1GXHs0-azxN6RPk72c4nK2NN9XUIh_liLX45pJ-M3VUYfeAyWPdpTGLt_a0dblTZMEv_1E63IkzvWTc2-LqAqbZiG4c_7ACE_nIY
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN SELECT * FROM app.orders
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • render
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: FULL SCAN
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) SELECT * FROM app.orders
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • render
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMUE2L2zAQvfdXiDm1y6S1t-1FJy9JCoZkdxvnUCjGqNYkNStLqkZmuxj_9yK7oR-0sMZImjdv9N7TCPzNgITtp_vdTXkrXm7K6lh93L0S1Xa3XR_FlfhwuNsL5f1rFzQFBgTrNN2qnhjkZ8ihRvDBtcTsQoLGmVDq7yAzhM76ISa4RmhdIJAjxC4aAglH9cXQgZSm8CYDBE1RdSaRYRErlq3xD_QECGtnht6yFJ1G0Q4cXU-hSYXq3WAjCm9US7pR8QI1LdmYTFdepckVIBzIagpSFDmK4hpF8RZF8Q5F8T6dr66llJvtutzf7KCeENwQf0XgqM4EMv8tc7kBmU34_NgHYu8s0x-J_6eU_aW0yqcagfR5fv4R2A2hpfvg2pm7lHez5RnQxHHp5kmOY2kvLY6BVL_YrxFOxj02nQYJ2c9v9Y9l-fMc0oA6cwpWfXWP87XHJ59snZRhQtirB9pQpNB3tuPYtSBPyjBN04sfAwChNciJ
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN INSERT INTO app.orders (id, customer_id, amount) VALUES (10, 1, 1.00);
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • insert fast path
< row
: string
|   into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
|   auto commit
< row
: string
|   FK check: customer@customer_pkey
< row
: string
|   size: 7 columns, 1 row
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) INSERT INTO app.orders (id, customer_id, amount) VALUES (10, 1, 1.00);
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • insert fast path
< row
: string
|   into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
|   auto commit
< row
: string
|   FK check: customer@customer_pkey
< row
: string
|   size: 7 columns, 1 row
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMj82q2zAQhfd9CjGrBJRU6lK7QLIwpE4au6VQTBDSJBWVLVcjkxbjdy-yW3q53EWEGJgzP9-cEeinBwWHr-fjrijZal9UdfXpuGZFWR0uNSvK-sR0329DtBhp5SxnZqAUWozXnOg2DF1asy-74-dDxVZScCY5k1sh1sChCxZL3SKB-gYSGg59DAaJQszSODcU9hcowcF1_ZCy3HAwISKoEZJLHkGBD0Z7ZjKMifcCOFhM2vm5feIQhvR_mJK-Iyj5glbsQYmJPw-8IPWhI3yKJF6RNnJqOKC9z8ZHoDBEg-cYzGx0SU_zolmwSGmpyoyjVHT_SpQi6nY5v-Fw8-FxdRYUiL9v80ZYvvwAeUDfKRurvofHvLb-3eezbtoTcviof-AeE8bWdY6SM6Bu2hNO07s_AwAMvqto
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN INSERT INTO app.orders (id, customer_id, amount) SELECT id + 100, customer_id, amount FROM app.orders;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • root
< row
: string
| │
< row
: string
| ├── • insert
< row
: string
| │   │ into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
| │   │
< row
: string
| │   └── • buffer
< row
: string
| │       │ label: buffer 1
< row
: string
| │       │
< row
: string
| │       └── • render
< row
: string
| │           │
< row
: string
| │           └── • scan
< row
: string
| │                 estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
| │                 table: orders@orders_pkey
< row
: string
| │                 spans: FULL SCAN
< row
: string
| │
< row
: string
| └── • constraint-check
< row
: string
|     │
< row
: string
|     └── • error if rows
< row
: string
|         │
< row
: string
|         └── • lookup join (anti)
< row
: string
|             │ estimated row count: 0
< row
: string
|             │ table: customer@customer_pkey
< row
: string
|             │ equality: (customer_id) = (id)
< row
: string
|             │ equality cols are key
< row
: string
|             │
< row
: string
|             └── • scan buffer
< row
: string
|                   estimated row count: 3
< row
: string
|                   label: buffer 1
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) INSERT INTO app.orders (id, customer_id, amount) SELECT id + 100, customer_id, amount FROM app.orders;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • root
< row
: string
| │
< row
: string
| ├── • insert
< row
: string
| │   │ into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
| │   │
< row
: string
| │   └── • buffer
< row
: string
| │       │ label: buffer 1
< row
: string
| │       │
< row
: string
| │       └── • render
< row
: string
| │           │
< row
: string
| │           └── • scan
< row
: string
| │                 estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
| │                 table: orders@orders_pkey
< row
: string
| │                 spans: FULL SCAN
< row
: string
| │
< row
: string
| └── • constraint-check
< row
: string
|     │
< row
: string
|     └── • error if rows
< row
: string
|         │
< row
: string
|         └── • lookup join (anti)
< row
: string
|             │ estimated row count: 0
< row
: string
|             │ table: customer@customer_pkey
< row
: string
|             │ equality: (customer_id) = (id)
< row
: string
|             │ equality cols are key
< row
: string
|             │
< row
: string
|             └── • scan buffer
< row
: string
|                   estimated row count: 3
< row
: string
|                   label: buffer 1
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUUmFr2zAQ_b5fIe5T0iqrlHwZ-pSQeGBwnCz2YLCFoFmXzFS2PEmmK8H_fcje2qy0pTPG5p7eved7vjO4nxoERF-2ySJOyWgVZ3n2KRmTOM2iXU7iNN8Q2TTvjVVo3ahUlBSt86ZCewiFrExb-zHJoiRa5qRU5Jpwxp5lkY-7zfpCDSjURmEqK3QgvgKHPYXGmgKdMzZA554Qq18gGIWyblof4D2FwlgEcQZfeo0gIJffNe5QKrQ3DCgo9LLUgQzDp8-H16G5xXugsDS6rWonyAsTAYWskYEwAQo7rBVaQeb8mjMmhIjT_AMl8ykl8xkly0WWj9LPSbLI8ngdZflivR1TMprPrgb6KlrG60UyfmicXU0f4VB_axmb4QUX9h0F0_rHkZ2XJwTBLzKKVyBYR98ekzaF1KQI_4ywG_5PUC8ZTp8Y8v8x3KFrTO3wTU7sidOEd3sKqE79fpzBmdYWuLWm6PdhKDe9UA8odH445cHO-bj-e-S8RVk95HWpxF9Vmr6mtKdw1ObuUCoQwP5ck2cew81nEBrkyYWIsh_mrpfN75sw4FFqhxTW8hZX6NFWZV06XxYgjlI77Lp3vwcAsEopOg
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN INSERT INTO app.orders (id, customer_id, amount) VALUES (1, 1, 2.00) ON CONFLICT (id) DO UPDATE SET amount = excluded.amount;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • root
< row
: string
| │
< row
: string
| ├── • upsert
< row
: string
| │   │ into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
| │   │ arbiter indexes: orders_pkey
< row
: string
| │   │
< row
: string
| │   └── • buffer
< row
: string
| │       │ label: buffer 1
< row
: string
| │       │
< row
: string
| │       └── • render
< row
: string
| │           │
< row
: string
| │           └── • cross join (left outer)
< row
: string
| │               │ estimated row count: 1
< row
: string
| │               │
< row
: string
| │               ├── • values
< row
: string
| │               │     size: 6 columns, 1 row
< row
: string
| │               │
< row
: string
| │               └── • render
< row
: string
| │                   │
< row
: string
| │                   └── • scan
< row
: string
| │                         estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
| │                         table: orders@orders_pkey
< row
: string
| │                         spans: [/1 - /1]
< row
: string
| │
< row
: string
| └── • constraint-check
< row
: string
|     │
< row
: string
|     └── • error if rows
< row
: string
|         │
< row
: string
|         └── • lookup join (anti)
< row
: string
|             │ estimated row count: 0
< row
: string
|             │ table: customer@customer_pkey
< row
: string
|             │ equality: (upsert_customer_id) = (id)
< row
: string
|             │ equality cols are key
< row
: string
|             │
< row
: string
|             └── • scan buffer
< row
: string
|                   estimated row count: 1
< row
: string
|                   label: buffer 1
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) INSERT INTO app.orders (id, customer_id, amount) VALUES (1, 1, 2.00) ON CONFLICT (id) DO UPDATE SET amount = excluded.amount;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • root
< row
: string
| │
< row
: string
| ├── • upsert
< row
: string
| │   │ into: orders(id, customer_id, amount, placed_at, amount_cents, doubled)
< row
: string
| │   │ arbiter indexes: orders_pkey
< row
: string
| │   │
< row
: string
| │   └── • buffer
< row
: string
| │       │ label: buffer 1
< row
: string
| │       │
< row
: string
| │       └── • render
< row
: string
| │           │
< row
: string
| │           └── • cross join (left outer)
< row
: string
| │               │ estimated row count: 1
< row
: string
| │               │
< row
: string
| │               ├── • values
< row
: string
| │               │     size: 6 columns, 1 row
< row
: string
| │               │
< row
: string
| │               └── • render
< row
: string
| │                   │
< row
: string
| │                   └── • scan
< row
: string
| │                         estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
| │                         table: orders@orders_pkey
< row
: string
| │                         spans: [/1 - /1]
< row
: string
| │
< row
: string
| └── • constraint-check
< row
: string
|     │
< row
: string
|     └── • error if rows
< row
: string
|         │
< row
: string
|         └── • lookup join (anti)
< row
: string
|             │ estimated row count: 0
< row
: string
|             │ table: customer@customer_pkey
< row
: string
|             │ equality: (upsert_customer_id) = (id)
< row
: string
|             │ equality cols are key
< row
: string
|             │
< row
: string
|             └── • scan buffer
< row
: string
|                   estimated row count: 1
< row
: string
|                   label: buffer 1
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUVGFvnEYQ_d5fMZpPdjX2sXBO7JUq7emOKESEcw_cVmqt0xbGDgrHUhaaRNb992o5N7mjOddGaGGHt-_xZnbnAe1fFUoMf7uOZ1ECJ4sozdKf41OIkjRcZRAl2RJ005ybtuDWnpQFQd7bzmy4XbuJ3pi-7k7hl1l8E6ZwIggEgX_ueaewTGC-TN7E0TyDk7I4hcUSbq4XsyyENMwel8JPwJ_zqi-4ON9FkLA2BSd6wxbl7yjwlrBpTc7WmtaFHgZAVHxG6RGWddN3LnxLmJuWUT5gV3YVo8TK5LqCv3XVswVv4iFhwZ0uqwG_JTR992217fQ9oxR7ctECpbel5ytm-s-KV6wLbifiQA53OVS7x7r5yF-QcG6qflNbCUdSS9BUOudirbt_Q-uc684iYdpot3IiBmMrrgtuJajgR19KuQjn0ftZTKAEgfIJVECgpgTqAo8590fOxVHn3wz39WCIi3Fu_x_ynfS91fbDO1PW3E78AzRmXxqWEIdvMljeZOEK3i2jBAmXfSedR-WTCkhNSV2QekXqNalLUlekhEdKCFLCP-o7GPn2X1LxxJyZZhIc_u3XYvwn-QTqFYG6JFBXrjieGxxKONjrR-g-LPij97yAvf2izmdp-OvbMFGXUZrcxHHm3v0wTkN1FSaLo06nI6fBS5zuTlPu9iCIyfTA8THBi5Hg9CWCK7aNqS0_S8kbKZ2J7S0hF_dDG3lAa_o25-vW5EPb2E2XA9EQKNh2u6--k7Nd5BrL0A5s17LefO0F-0ziBUz-PpMYM_lPMgUHTN4-kz9mCp5kmh5nCsZM0yeZLo4zeS73d5X5tC4LlOg9XmffGXa3cNvprtL31m2A9IP5NNC6U29R3unKMuF7_ZEX3HG7KevSdmWO8k5XlrfbH_4ZAEaXIEY
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN UPSERT INTO app.customer (id, email) VALUES (3, 'three@example.com');
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • upsert
< row
: string
| │ into: customer(id, alt_id, email, name, mood, home, tags, balance, ratio, small, created, crdb_internal_created_shard_4)
< row
: string
| │ auto commit
< row
: string
| │ arbiter indexes: customer_pkey
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • cross join (left outer)
< row
: string
|         │ estimated row count: 1
< row
: string
|         │
< row
: string
|         ├── • values
< row
: string
|         │     size: 12 columns, 1 row
< row
: string
|         │
< row
: string
|         └── • render
< row
: string
|             │
< row
: string
|             └── • scan
< row
: string
|                   estimated row count: 0 (<0.01% of the table; stats collected 1 second ago)
< row
: string
|                   table: customer@customer_pkey
< row
: string
|                   spans: [/3 - /3]
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) UPSERT INTO app.customer (id, email) VALUES (3, 'three@example.com');
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • upsert
< row
: string
| │ into: customer(id, alt_id, email, name, mood, home, tags, balance, ratio, small, created, crdb_internal_created_shard_4)
< row
: string
| │ auto commit
< row
: string
| │ arbiter indexes: customer_pkey
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • cross join (left outer)
< row
: string
|         │ estimated row count: 1
< row
: string
|         │
< row
: string
|         ├── • values
< row
: string
|         │     size: 12 columns, 1 row
< row
: string
|         │
< row
: string
|         └── • render
< row
: string
|             │
< row
: string
|             └── • scan
< row
: string
|                   estimated row count: 0 (<0.01% of the table; stats collected 1 second ago)
< row
: string
|                   table: customer@customer_pkey
< row
: string
|                   spans: [/3 - /3]
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUlHFv2zYQxf_fp-D4j23gEouUnDgECjCItVWFq2S2sg3YAoORLolQSdREqk0Q-LsPlOPWFuq0MQzhKD_-nvmOuGdq_iuooOHfV_PzKCbDWbRMln_MR-T6ahkuEhLFySVRdX2ctsbqEpthngHBUuXFiPx5Pr8Ol2ToAxnYhwZR4qMq6wKPU10ORhRopTOMVYmGin8oozdA60anaIxu3KvnThBlj1R4QPOqbq17fQM01Q1S8UxtbgukghY6VQX5rIoWDfHGHgWaoVV50enXQHVrv-02Vt0jFWzHLppR4a3h5x0TdVvgAlWGzZjt2dFtFnJbrOpP-ESBXuiiLSsjiAtJFXb1NSwglSoRSKl1BuRBu9qqewPkVhWqShFIo2yugZhSFQWQtEFlMaNAl7VyyLHfnXqBVYaNIKXOhnfVZ58Py2wyTJvsdpVXFptKFceZsm1pVlavbp8smqFkbDQaQSCEiOJkOgIiGRDJgUgfiAyAyAkQeQJEngKRUyDyzGk892D0ULy8Fy87GO-3VNtKNxk2mO0lerOGH0u-06P3yjx80HmFzZjvqWnyVKMg8_C3hFxeJ-GCfLiMYgr0srXCnV5ykD7IAOQE5AnIU5BTkGfgDi0ZA8k4SOaDZAFINgHJTkCyU5BsCpKdgeQeSO44HCT3QfLgYE5-Lyf-lmsY6yNdj_39020vQddG_6WVzOv1krF-QzuZkzCnYZ3ICZhTMCfhDsLdRu7EvIMHW4eu-PXdYCCEWCaLKP4dyMX5MvzrfRhLFkTL-Ho-T7oFC-fLUHIWxrN_W8_z8Z0nhJiFF9HH8_nBXbzbxfwwnkXx0Hu5sMC2Bd8W_ksxOoQKNqTphvQ4CDz3pyXzPOadweNg2lunu-vRwV4GvV76b-nlZoiluq0sYeNgr6eHDCc9w-Athgs0ta4M_pST13M6YusboJjdd9P7mRrdNileNTrtpvVmedmBuhcZGrv5lTs7YyM3z7spbGyDqvw6gndJ7A0kvktifRJ_leTvkbxdEu-T_FdJwWGS3ycFr5Imh0mey_6u0F9WeUYF9V4-R995bL5sQt0GdW_cBVg-6C8d1s1BQ8WdKgwC_ag-4QwtNmVe5cbmKRV3qjC4Xv_y_wA1kmy1
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN UPDATE app.orders SET amount = amount + 1 WHERE customer_id = 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • update
< row
: string
| │ table: orders
< row
: string
| │ set: amount, amount_cents, doubled
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • render
< row
: string
|         │
< row
: string
|         └── • index join
< row
: string
|             │ estimated row count: 2
< row
: string
|             │ table: orders@orders_pkey
< row
: string
|             │ locking strength: for update
< row
: string
|             │
< row
: string
|             └── • scan
< row
: string
|                   estimated row count: 2 (67% of the table; stats collected 0 seconds ago)
< row
: string
|                   table: orders@orders_customer_idx
< row
: string
|                   spans: [/1 - /1]
< row
: string
|                   locking strength: for update
< row
: string
|
< row
: string
| index recommendations: 1
< row
: string
| 1. type: index replacement
< row
: string
|    SQL commands: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (customer_id) STORING (amount, placed_at, amount_cents); DROP INDEX omni_testdriveronoldestrelease.app.orders@orders_customer_idx;
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) UPDATE app.orders SET amount = amount + 1 WHERE customer_id = 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • update
< row
: string
| │ table: orders
< row
: string
| │ set: amount, amount_cents, doubled
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • render
< row
: string
|         │
< row
: string
|         └── • index join
< row
: string
|             │ estimated row count: 2
< row
: string
|             │ table: orders@orders_pkey
< row
: string
|             │ locking strength: for update
< row
: string
|             │
< row
: string
|             └── • scan
< row
: string
|                   estimated row count: 2 (67% of the table; stats collected 0 seconds ago)
< row
: string
|                   table: orders@orders_customer_idx
< row
: string
|                   spans: [/1 - /1]
< row
: string
|                   locking strength: for update
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUU21r2z4Qf___FOJeJe2lsez-uyEouDSBeaRpl6RssIWg2tfM1JY8SaYtId99KA9tapbQGmNbd-ffk9AC7J8CBPR_3AwukiFr9ZLxZPxt0Ga3N72LSZ_JqjrRJiNj2bg_YbLUtXLsfPtxzDj7_qU_6rO0tk6XZGZ5xs4ZBwSlMxrKkiyIn8BhilAZnZK12vjSYjWQZE8gAoRcVbXz5SlCqg2BWIDLXUEgYCLvChqRzMh0A0DIyMm88MOwlhavX7MdDU-AcKmLulRWsDzDXX2AMK6kb3R5pxsCwnXtBIs5TJcIunavUqyTcwLBd7QnPRDBEt8v_6vO1UY9P6S-eqDnA6pxkzmyqpApZTPptqVZSspZQBiRysgIlprsbpYrR0bJ4kRam89VSX5QWteKo2MuhOj1L5OriwEObweDl1WLBxi228ji6CjcGWIxRxaHvo4sPkUW_783rbCRFv9IWkPd0VU3fBvU1tcrObL4DFn8aSOKI2vF_IgHwavmthDJcPLZd5tWftVBENHO7F4vUcNL-BEvhU5lwVK_RSzoRm887SM8bRBGHyEcka20svQupqDB1OHLKQJl89WJXYDVtUnpxuh0dULXy-sV0KqQkXXrLvd01iVq27LOkCxfTsouEj-IFO5H4k2k8CBStB8pbCJFB5FO9yMFPrH7Qj_O8gwEBJur84_H-uZn4H-Qc-u3bfxbP65gJ8-VD_1eFpYQruQD9ciRKXOVW5enIO5lYWm5_O_vAEkTzbA
< row
: string
|
< row
: string
| index recommendations: 1
< row
: string
| 1. type: index replacement
< row
: string
|    SQL commands: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (customer_id) STORING (amount, placed_at, amount_cents); DROP INDEX omni_testdriveronoldestrelease.app.orders@orders_customer_idx;
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN UPDATE app.orders AS o SET amount = o.amount * 2 FROM app.customer AS c WHERE c.id = o.customer_id AND c.email = 'one@example.com';
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • update
< row
: string
| │ table: orders
< row
: string
| │ set: amount, amount_cents, doubled
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • render
< row
: string
|         │
< row
: string
|         └── • render
< row
: string
|             │
< row
: string
|             └── • lookup join
< row
: string
|                 │ estimated row count: 2
< row
: string
|                 │ table: customer@customer_pkey
< row
: string
|                 │ equality: (customer_id) = (id)
< row
: string
|                 │ equality cols are key
< row
: string
|                 │ pred: email = 'one@example.com'
< row
: string
|                 │
< row
: string
|                 └── • render
< row
: string
|                     │
< row
: string
|                     └── • scan
< row
: string
|                           estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|                           table: orders@orders_pkey
< row
: string
|                           spans: FULL SCAN
< row
: string
|
< row
: string
| index recommendations: 2
< row
: string
| 1. type: index creation
< row
: string
|    SQL command: CREATE INDEX ON omni_testdriveronoldestrelease.app.customer (email) STORING (alt_id, name, mood, home, tags, balance, ratio, small, created, crdb_internal_mvcc_timestamp, tableoid);
< row
: string
| 2. type: index replacement
< row
: string
|    SQL commands: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (customer_id) STORING (amount, placed_at, amount_cents); DROP INDEX omni_testdriveronoldestrelease.app.orders@orders_customer_idx;
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) UPDATE app.orders AS o SET amount = o.amount * 2 FROM app.customer AS c WHERE c.id = o.customer_id AND c.email = 'one@example.com';
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • update
< row
: string
| │ table: orders
< row
: string
| │ set: amount, amount_cents, doubled
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • render
< row
: string
|     │
< row
: string
|     └── • render
< row
: string
|         │
< row
: string
|         └── • render
< row
: string
|             │
< row
: string
|             └── • lookup join
< row
: string
|                 │ estimated row count: 2
< row
: string
|                 │ table: customer@customer_pkey
< row
: string
|                 │ equality: (customer_id) = (id)
< row
: string
|                 │ equality cols are key
< row
: string
|                 │ pred: email = 'one@example.com'
< row
: string
|                 │
< row
: string
|                 └── • render
< row
: string
|                     │
< row
: string
|                     └── • scan
< row
: string
|                           estimated row count: 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|                           table: orders@orders_pkey
< row
: string
|                           spans: FULL SCAN
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJycVHFv4rgT_f_3KUbzz0Ll0jiBX7eWVgpauDtOlPaA1Z10V0UmnrK5JnYuNrtbVXz3kwN0IWqq7SEwsWfmjd97jp_Q_pOjwPEft9PhZAad0WSxXPw27cKn29FwOQZZlj1TKaosDBdgYDFegizMRjv4AKa3fzyDEH6a31zX6enGOlNQ5QtS-P2X8XwMnbSXqbriEE0y1YXhbORDVMgshw_wzmiK6Zssypx6qSnedZGhNopmsiCL4k_keMewrExK1prKLz3VCRP1DUXAMNPlxvnlO4apqQjFE7rM5YQCl3KV05ykouoiQIaKnMxyn4w7hvHuLykf6BEZfjT5ptBWQKYYHG2b7QVgUOYyJZVId1hKUtLOIsNFKX3lOTKck1ZUCYijs1AIMRp_nFwPpwxiziAOGcQRg7jPIB7g3Zah2bjvFKyTa0LBjzhPRiiCLftx2r-aTO9Z81PWB07xM7k986kxD5sS_jaZBqP91pHhzQziq5dMEkIslvPJ7OemZjJ3tVy1vQy0LIhBYYxi8Nn4ZyfXlsFK5lKnxKCSLjMMbCHznEFakXSkGDKEtFKrJNOOKi3zpPiSponLCrJOFqWHWeVkMnUkdmFU515_icJOoQadk_Kekm5T2MSZZPXoyHZiftntdllfCDGZLd93m7YwiP-_t-uSQfyeQXzl54EfvIncu8i9jdz7yAd-qEt8PvcF_KrV3LBhLn-LuTNzbsqL8NTXgwintKW12VoX5E-ptK4T90_O4-zTdPo86_CAhd02Jf67Cv7nq8KgVY6oIUf4djmil-Vo5cIZdGJ-xoPgux7d3WHw0eZr-9cmCCI6ym3l0m9wid7CJTepzCH11woEF_0TTm0NB42G_bc0nJMtjbb0Q52CRqdzvr1jSGpd39NPaM2mSum2Mml9L--mNzVQvaDIul2U-3bWTfQhZF1Fsni-546R-KtIYTsSbyKFryJF7UhhEyl6FanfjhQ1kfqvIg3akQKv_X1uviaZQoHB_nP-wrD78kv0BXJt_QFYfDZfa9jlY-ntu5e5JYbX8oFG5KgqMp1Zl6Uo7mVuabv9378DAHZZiS4
< row
: string
|
< row
: string
| index recommendations: 2
< row
: string
| 1. type: index creation
< row
: string
|    SQL command: CREATE INDEX ON omni_testdriveronoldestrelease.app.customer (email) STORING (alt_id, name, mood, home, tags, balance, ratio, small, created, crdb_internal_mvcc_timestamp, tableoid);
< row
: string
| 2. type: index replacement
< row
: string
|    SQL commands: CREATE INDEX ON omni_testdriveronoldestrelease.app.orders (customer_id) STORING (amount, placed_at, amount_cents); DROP INDEX omni_testdriveronoldestrelease.app.orders@orders_customer_idx;
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN DELETE FROM app.orders WHERE id = 3;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete
< row
: string
| │ from: orders
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: [/3 - /3]
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) DELETE FROM app.orders WHERE id = 3;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete
< row
: string
| │ from: orders
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • scan
< row
: string
|       estimated row count: 1 (33% of the table; stats collected 0 seconds ago)
< row
: string
|       table: orders@orders_pkey
< row
: string
|       spans: [/3 - /3]
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUkduL1DAUxt_9K8L3pJB12t0XCQiKU7Ewe3FmQEHKEJszY9i0iTkp6zL0f5e0XtZFl7WUlnPJ9_tyzhH81UGh-ni1el1fiKfLerPdvF89E8tqVW0r8XZ9eS50CM99NBRZfHhXrSthjXgpziDRe0MXuiOG-oQSjUSIviVmH3PqODXU5htUIWH7MKScbiRaHwnqiGSTIyhs9WdHa9KG4qKAhKGkrcvNmMmv5t8uXNMtJN54N3Q9K2GNFO3AyXcUdzkITrdkdjpBYhN07lmcLQo0o4Qf0m8LnPSBoMo7nuslVDHKx9t2vtVOtH7okygW5R_G_wU8vQcs_we4Jg6-Z3oUqbhHOinHRoLMYdrXEeyH2NJV9O20nzm8nISmhCFOc7XMOE51_7PEKZLufs3rrlL5oNLpQ0qNxN75m501UCh-PCd_-cxv-QL5gD5wHtHmi7-ZZLe3IV9wrx2TxLm-piUlip3tLSfbQu21YxrHJ98HAGvN9vQ
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN DELETE FROM app.orders WHERE amount > 0 ORDER BY id LIMIT 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete
< row
: string
| │ from: orders
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • limit
< row
: string
|     │ count: 1
< row
: string
|     │
< row
: string
|     └── • filter
< row
: string
|         │ estimated row count: 3
< row
: string
|         │ filter: amount > 0
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 1 - 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN (SOFT LIMIT)
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) DELETE FROM app.orders WHERE amount > 0 ORDER BY id LIMIT 1;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete
< row
: string
| │ from: orders
< row
: string
| │ auto commit
< row
: string
| │
< row
: string
| └── • limit
< row
: string
|     │ count: 1
< row
: string
|     │
< row
: string
|     └── • filter
< row
: string
|         │ estimated row count: 3
< row
: string
|         │ filter: amount > 0
< row
: string
|         │
< row
: string
|         └── • scan
< row
: string
|               estimated row count: 1 - 3 (100% of the table; stats collected 0 seconds ago)
< row
: string
|               table: orders@orders_pkey
< row
: string
|               spans: FULL SCAN (SOFT LIMIT)
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyUklFvmz4Uxd__n-LqPv0nOQsme5mf0hWqIZGmI5G2aYsiD99kVg1mtlFXRXz3Cdi6NlqiFiGQjy_n_HTwAf0PgwLTTzf5RXYN_yfZar36kL-CJM3TdQpXxXIBsmleW6fIefj4Pi1SkJVt6wBf2yiaEUSwLJK0gHefQSvIs0W2Bo4Ma6voWlbkUXxBjhuGjbMleW9dLx2GgUz9RBEx1HXThl7eMCytIxQHDDoYQoFr-c1QQVKRm0bIUFGQ2vTDOGLNx9e2uaV7ZHhpTVvVXoBWDMrWB1uR2_aLEZxBY2RJaisDMlw1sp-d4KZjaNvwl8MHuScU_BF4lqCIOvZ89ittAjlyU_4UfNQFzGcPNQohkvQyW1zkyHDZBgFzzuYxm79BhrmudAB-EjI-guQvgTS2lAbKvhuIpvET0lOBs6PA-CWBBfnG1p6elRQdJU14t2FIaj-crAN627qSbpwth5M0LpeD0SAo8mHc5X2cD1n9Z8sHR7J6-KmPnfhZp_i0Ez92is86zc4xbRjujL3baoUCo9_X5B-P8eZvsf9A7n1f9uq7vRts1_dNX9VOGk8MF_KWEgrkKl1rH3SJYieNp67779cArStMrQ
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN DELETE FROM app.big WHERE id <= 50;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete range
< row
: string
|   from: big
< row
: string
|   spans: [ - /50]
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| UTC
> query
| EXPLAIN (DISTSQL) DELETE FROM app.big WHERE id <= 50;
< result
< column "info" "TEXT"
< row
: string
| distribution: local
< row
: string
| vectorized: true
< row
: string
|
< row
: string
| • delete range
< row
: string
|   from: big
< row
: string
|   spans: [ - /50]
< row
: string
|
< row
: string
| Diagram: https://cockroachdb.github.io/distsqlplan/decode.html#eJyMkF9L5DAUxd_3U4T7tAuZ3XTFl4APQisW5p8zAwpaJDa3NZhpam7KKKXfXZoqivgwIQRybnJ-99we6NmChOxmPT_Pl-x3mm9326v5H5Zm82yXsYvNasFU2_59MDW7vsw2GTOa3XVCnJRn7FQAh8ZpXKo9EshbSKDg0HpXIpHzo9THB7l-ASk4mKbtwigXHErnEWQPwQSLIMG6Ulmm0WJA5lVTIxP_RoLGoIyNvwYOrgufHhRUjSCTL9A8BSkGfjx3g9S6hvAokvhGmiVDwQF1HfP3QK7zJa69K2Pe6bqKRlHQSGGqJiOOQt58lCh4VPup_YJDZd3h3miQIN7X7Idj2v_HMVVW1TQG2z66Q7TdvbZjW5WyhBwW6glTDOj3pjEUTAmyUpZwGH69DQBBJKRY

== TestDriverOnOldestRelease/owner v24.1#1
> query
|
| 		SELECT
| 			u.rolname
| 		FROM
| 			pg_roles AS u JOIN pg_database AS d ON (d.datdba = u.oid)
| 		WHERE
| 			d.datname = current_database();
| 		
< result
< column "rolname" "NAME"
< row
: string
| root

== TestDriverOnOldestRelease/sync_database v24.1#1
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 24.1
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testdriveronoldestrelease
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
> query
| SHOW search_path
< result
< column "search_path" "TEXT"
< row
: string
| "$user", public
> begin
< ok
> query
|
| SELECT nspname, obj_description(oid, 'pg_namespace')
| FROM pg_catalog.pg_namespace
| WHERE nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nspname;
|
< result
< column "nspname" "NAME"
< column "obj_description" "TEXT"
< row
: string
| Mixed Case
: null
< row
: string
| app
: string
| the application
< row
: string
| audit
: null
< row
: string
| public
: null
> query
|
| SELECT
| 	cols.table_schema,
| 	cols.table_name,
| 	cols.column_name,
| 	cols.data_type,
| 	cols.character_maximum_length,
| 	cols.numeric_precision,
| 	cols.numeric_scale,
| 	cols.ordinal_position,
| 	cols.column_default,
| 	cols.is_nullable,
| 	cols.collation_name,
| 	cols.udt_schema,
| 	cols.udt_name,
| 	pg_catalog.col_description(c.oid, cols.ordinal_position::int) as column_comment,
| 	cols.is_hidden,
| 	cols.generation_expression,
| 	(SELECT a.attgenerated FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attgenerated,
| 	(SELECT a.attidentity FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attname = cols.column_name) AS attidentity
| FROM INFORMATION_SCHEMA.COLUMNS AS cols
| LEFT JOIN pg_namespace n ON n.nspname = cols.table_schema
| LEFT JOIN pg_class c ON c.relname = cols.table_name AND c.relnamespace = n.oid AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
| WHERE cols.table_schema NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "TEXT"
< column "table_name" "TEXT"
< column "column_name" "TEXT"
< column "data_type" "TEXT"
< column "character_maximum_length" "INT8"
< column "numeric_precision" "INT8"
< column "numeric_scale" "INT8"
< column "ordinal_position" "INT8"
< column "column_default" "TEXT"
< column "is_nullable" "TEXT"
< column "collation_name" "TEXT"
< column "udt_schema" "TEXT"
< column "udt_name" "TEXT"
< column "column_comment" "TEXT"
< column "is_hidden" "TEXT"
< column "generation_expression" "TEXT"
< column "attgenerated" "CHAR"
< column "attidentity" "CHAR"
< row
: string
| app
: string
| big
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| counter
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| app
: string
| customer
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| alt_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| email
: string
| text
: null
: null
: null
: int64 3
: null
: string
| NO
: null
: string
| pg_catalog
: string
| text
: string
| login
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| name
: string
| character varying
: int64 50
: null
: null
: int64 4
: string
| 'anon'
: string
| NO
: string
| en_US
: string
| pg_catalog
: string
| varchar
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| mood
: string
| USER-DEFINED
: null
: null
: null
: int64 5
: string
| 'happy'
: string
| YES
: null
: string
| app
: string
| mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| home
: string
| USER-DEFINED
: null
: null
: null
: int64 6
: null
: string
| YES
: null
: string
| app
: string
| address
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| tags
: string
| ARRAY
: null
: null
: null
: int64 7
: string
| ARRAY[]
: string
| YES
: null
: string
| pg_catalog
: string
| _text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| balance
: string
| numeric
: null
: int64 12
: int64 2
: int64 8
: string
| 0
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| ratio
: string
| double precision
: null
: int64 53
: null
: int64 9
: null
: string
| YES
: null
: string
| pg_catalog
: string
| float8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| small
: string
| smallint
: null
: int64 16
: int64 0
: int64 10
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int2
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| created
: string
| timestamp with time zone
: null
: null
: null
: int64 11
: string
| now()
: string
| YES
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer
: string
| crdb_internal_created_shard_4
: string
| bigint
: null
: int64 64
: int64 0
: int64 12
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
| mod(fnv32(md5(crdb_internal.datums_to_bytes(created))), 4)
: string
| v
: string
|
< row
: string
| app
: string
| customer_orders
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer_orders
: string
| name
: string
| character varying
: int64 50
: null
: null
: int64 2
: null
: string
| YES
: string
| en_US
: string
| pg_catalog
: string
| varchar
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer_orders
: string
| order_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| customer_orders
: string
| amount
: string
| numeric
: null
: int64 10
: int64 2
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| emptied
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| emptied
: string
| kept
: string
| text
: null
: null
: null
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| order_totals
: string
| customer_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| order_totals
: string
| total
: string
| numeric
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| order_totals
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| app
: string
| orders
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| orders
: string
| customer_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| orders
: string
| amount
: string
| numeric
: null
: int64 10
: int64 2
: int64 3
: null
: string
| NO
: null
: string
| pg_catalog
: string
| numeric
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| orders
: string
| placed_at
: string
| timestamp without time zone
: null
: null
: null
: int64 4
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamp
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| app
: string
| orders
: string
| amount_cents
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
| (amount * 100)::INT8
: string
| s
: string
|
< row
: string
| app
: string
| orders
: string
| doubled
: string
| numeric
: null
: null
: null
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
: string
| NO
: string
| amount * 2
: string
| v
: string
|
< row
: string
| audit
: string
| big_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| audit
: string
| events
: string
| at
: string
| timestamp with time zone
: null
: null
: null
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| audit
: string
| events
: string
| note
: string
| text
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| audit
: string
| events
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| unique_rowid()
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| audit
: string
| sessions
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| audit
: string
| sessions
: string
| touched
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| now()
: string
| YES
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| audit
: string
| sessions
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '30 days'
: string
| NO
: null
: string
| pg_catalog
: string
| timestamptz
: null
: string
| YES
: string
|
: string
|
: string
|
< row
: string
| audit
: string
| ticket_seq
: string
| value
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: null
: null
< row
: string
| audit
: string
| tickets
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| audit
: string
| tickets
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
> query
|
| SELECT idx.schemaname, idx.tablename, idx.indexname, idx.indexdef, ti.create_statement, (SELECT constraint_type
| 	FROM information_schema.table_constraints
| 	WHERE constraint_schema = idx.schemaname
| 	AND constraint_name = idx.indexname
| 	AND table_schema = idx.schemaname
| 	AND table_name = idx.tablename
| 	AND constraint_type = 'PRIMARY KEY') AS constraint_type,
| 	obj_description(idx.crdb_oid, 'pg_class') AS comment
| FROM pg_indexes AS idx
| JOIN pg_namespace n ON n.nspname = idx.schemaname
| JOIN pg_class t ON t.relname = idx.tablename AND t.relnamespace = n.oid AND t.relkind IN ('r', 'm')
| LEFT JOIN crdb_internal.table_indexes ti ON ti.descriptor_id = t.oid::INT8 AND ti.index_name = idx.indexname
| WHERE idx.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY idx.schemaname, idx.tablename, idx.indexname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "indexname" "NAME"
< column "indexdef" "TEXT"
< column "create_statement" "TEXT"
< column "constraint_type" "TEXT"
< column "comment" "TEXT"
< row
: string
| app
: string
| big
: string
| big_pkey
: string
| CREATE UNIQUE INDEX big_pkey ON omni_testdriveronoldestrelease.app.big USING btree (id ASC)
: string
| CREATE UNIQUE INDEX big_pkey ON app.big (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| customer
: string
| by_time
: string
| CREATE INDEX by_time ON omni_testdriveronoldestrelease.app.customer USING btree (created ASC) USING HASH WITH (bucket_count=4) STORING (ratio)
: string
| CREATE INDEX by_time ON app.customer (created ASC) USING HASH STORING (ratio) WITH (bucket_count=4)
: null
: null
< row
: string
| app
: string
| customer
: string
| customer_alt_id_key
: string
| CREATE UNIQUE INDEX customer_alt_id_key ON omni_testdriveronoldestrelease.app.customer USING btree (alt_id ASC)
: string
| CREATE UNIQUE INDEX customer_alt_id_key ON app.customer (alt_id ASC)
: null
: null
< row
: string
| app
: string
| customer
: string
| customer_name_idx
: string
| CREATE INDEX customer_name_idx ON omni_testdriveronoldestrelease.app.customer USING btree (name DESC) STORING (balance)
: string
| CREATE INDEX customer_name_idx ON app.customer (name DESC) STORING (balance)
: null
: string
| names
< row
: string
| app
: string
| customer
: string
| customer_pkey
: string
| CREATE UNIQUE INDEX customer_pkey ON omni_testdriveronoldestrelease.app.customer USING btree (id ASC)
: string
| CREATE UNIQUE INDEX customer_pkey ON app.customer (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| emptied
: string
| emptied_pkey
: string
| CREATE UNIQUE INDEX emptied_pkey ON omni_testdriveronoldestrelease.app.emptied USING btree (id ASC)
: string
| CREATE UNIQUE INDEX emptied_pkey ON app.emptied (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| order_totals
: string
| order_totals_pkey
: string
| CREATE UNIQUE INDEX order_totals_pkey ON omni_testdriveronoldestrelease.app.order_totals USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX order_totals_pkey ON app.order_totals (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| app
: string
| orders
: string
| by_time
: string
| CREATE INDEX by_time ON omni_testdriveronoldestrelease.app.orders USING btree (placed_at ASC)
: string
| CREATE INDEX by_time ON app.orders (placed_at ASC)
: null
: string
| when placed
< row
: string
| app
: string
| orders
: string
| orders_customer_idx
: string
| CREATE INDEX orders_customer_idx ON omni_testdriveronoldestrelease.app.orders USING btree (customer_id ASC)
: string
| CREATE INDEX orders_customer_idx ON app.orders (customer_id ASC)
: null
: null
< row
: string
| app
: string
| orders
: string
| orders_pkey
: string
| CREATE UNIQUE INDEX orders_pkey ON omni_testdriveronoldestrelease.app.orders USING btree (id ASC)
: string
| CREATE UNIQUE INDEX orders_pkey ON app.orders (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| audit
: string
| events
: string
| events_pkey
: string
| CREATE UNIQUE INDEX events_pkey ON omni_testdriveronoldestrelease.audit.events USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX events_pkey ON audit.events (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| audit
: string
| sessions
: string
| sessions_pkey
: string
| CREATE UNIQUE INDEX sessions_pkey ON omni_testdriveronoldestrelease.audit.sessions USING btree (id ASC)
: string
| CREATE UNIQUE INDEX sessions_pkey ON audit.sessions (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| audit
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testdriveronoldestrelease.audit.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON audit.tickets (id ASC)
: string
| PRIMARY KEY
: null
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
| 	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "without_index" "BOOL"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
> query
|
| SELECT schema_name, descriptor_name, descriptor_type, CASE descriptor_type WHEN 'sequence' THEN create_statement ELSE create_nofks END
| FROM (
| 	SELECT c.oid::INT8 AS id
| 	FROM pg_catalog.pg_class c
| 	JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| 	WHERE c.relkind IN ('r', 'S') AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ) own
| INNER LOOKUP JOIN crdb_internal.create_statements ON descriptor_id = own.id
| WHERE descriptor_type = 'table' OR descriptor_type = 'sequence' AND (create_statement LIKE '% CACHE %' OR create_statement LIKE '% VIRTUAL%')
| ORDER BY schema_name, descriptor_name;
< result
< column "schema_name" "TEXT"
< column "descriptor_name" "TEXT"
< column "descriptor_type" "TEXT"
< column "create_nofks" "TEXT"
< row
: string
| app
: string
| big
: string
| table
: string
| CREATE TABLE app.big (
| 	id INT8 NOT NULL,
| 	CONSTRAINT big_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| app
: string
| counter
: string
| sequence
: string
| CREATE SEQUENCE app.counter AS INT8 MINVALUE -100 MAXVALUE 1000 INCREMENT 5 START 10 CACHE 3
< row
: string
| app
: string
| customer
: string
| table
: string
| CREATE TABLE app.customer (
| 	id INT8 NOT NULL DEFAULT unique_rowid(),
| 	alt_id INT8 NULL,
| 	email STRING NOT NULL,
| 	name VARCHAR(50) COLLATE en_US NOT NULL DEFAULT 'anon':::STRING,
| 	mood omni_testdriveronoldestrelease.app.mood NULL DEFAULT 'happy':::omni_testdriveronoldestrelease.app.mood,
| 	home ADDRESS NULL,
| 	tags STRING[] NULL DEFAULT ARRAY[]:::STRING[],
| 	balance DECIMAL(12,2) NULL DEFAULT 0:::DECIMAL,
| 	ratio FLOAT8 NULL,
| 	small INT2 NULL,
| 	created TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ,
| 	crdb_internal_created_shard_4 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(created))), 4:::INT8)) VIRTUAL,
| 	CONSTRAINT customer_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX customer_alt_id_key (alt_id ASC),
| 	INDEX customer_name_idx (name DESC) STORING (balance),
| 	INDEX by_time (created ASC) USING HASH STORING (ratio) WITH (bucket_count=4),
| 	CONSTRAINT customer_email_check CHECK (email != '':::STRING),
| 	CONSTRAINT check_balance CHECK (balance >= 0:::DECIMAL)
| );
| COMMENT ON TABLE app.customer IS 'a customer';
| COMMENT ON COLUMN app.customer.email IS 'login';
| COMMENT ON INDEX app.customer@customer_name_idx IS 'names'
< row
: string
| app
: string
| emptied
: string
| table
: string
| CREATE TABLE app.emptied (
| 	id INT8 NOT NULL,
| 	kept STRING NULL,
| 	CONSTRAINT emptied_pkey PRIMARY KEY (id ASC),
| 	FAMILY "First" (),
| 	FAMILY rest (id, kept)
| )
< row
: string
| app
: string
| orders
: string
| table
: string
| CREATE TABLE app.orders (
| 	id INT8 NOT NULL,
| 	customer_id INT8 NOT NULL,
| 	amount DECIMAL(10,2) NOT NULL,
| 	placed_at TIMESTAMP NULL,
| 	amount_cents INT8 NULL AS ((amount * 100:::DECIMAL)::INT8) STORED,
| 	doubled DECIMAL NULL AS (amount * 2:::DECIMAL) VIRTUAL,
| 	CONSTRAINT orders_pkey PRIMARY KEY (id ASC),
| 	INDEX orders_customer_idx (customer_id ASC),
| 	INDEX by_time (placed_at ASC),
| 	CONSTRAINT orders_amount_positive CHECK (amount > 0:::DECIMAL)
| );
| COMMENT ON TABLE app.orders IS 'an order';
| COMMENT ON INDEX app.orders@by_time IS 'when placed';
| COMMENT ON CONSTRAINT orders_customer_id_fkey ON app.orders IS 'its customer'
< row
: string
| audit
: string
| events
: string
| table
: string
| CREATE TABLE audit.events (
| 	at TIMESTAMPTZ NULL,
| 	note STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT events_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| audit
: string
| sessions
: string
| table
: string
| CREATE TABLE audit.sessions (
| 	id INT8 NOT NULL,
| 	touched TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ ON UPDATE now():::TIMESTAMPTZ,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '30 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '30 days':::INTERVAL,
| 	CONSTRAINT sessions_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '30 days':::INTERVAL, ttl_job_cron = '@daily')
< row
: string
| audit
: string
| tickets
: string
| table
: string
| CREATE TABLE audit.tickets (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC)
| )
> query
|
| SELECT nsp.nspname, rel.relname, con.conname, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
| FROM pg_catalog.pg_constraint con
| JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
| JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace
| WHERE con.contype = 'c'
| 	AND nsp.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY nsp.nspname, rel.relname, con.conname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "conname" "NAME"
< column "pg_get_constraintdef" "TEXT"
< column "convalidated" "BOOL"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| customer
: string
| check_balance
: string
| CHECK ((balance >= 0))
: bool true
: null
< row
: string
| app
: string
| customer
: string
| check_crdb_internal_created_shard_4
: string
| CHECK ((crdb_internal_created_shard_4 IN (0, 1, 2, 3)))
: bool true
: null
< row
: string
| app
: string
| customer
: string
| customer_email_check
: string
| CHECK ((email != ''::STRING))
: bool true
: null
< row
: string
| app
: string
| orders
: string
| orders_amount_positive
: string
| CHECK ((amount > 0))
: bool true
: null
> query
|
| SELECT
| 	n.nspname AS fk_schema,
| 	fk_cls.relname AS fk_table,
| 	conname AS fk_name,
| 	ref_nsp.nspname AS fk_ref_schema,
| 	ref_cls.relname AS fk_ref_table,
| 	confdeltype AS delete_option,
| 	confupdtype AS update_option,
| 	confmatchtype AS match_option,
| 	pg_get_constraintdef(c.oid) AS fk_def,
| 	NOT c.convalidated AS not_validated,
| 	obj_description(c.oid, 'pg_constraint') AS fk_comment
| FROM
| 	pg_constraint c
| 	JOIN pg_namespace n ON n.oid = c.connamespace
| 	JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 	JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 	JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 	JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| WHERE
| 	n.nspname NOT IN('crdb_internal','information_schema','pg_catalog','pg_extension')
| 	AND c.contype = 'f'
| ORDER BY fk_schema, fk_table, fk_name;
< result
< column "fk_schema" "NAME"
< column "fk_table" "NAME"
< column "fk_name" "NAME"
< column "fk_ref_schema" "NAME"
< column "fk_ref_table" "NAME"
< column "delete_option" "CHAR"
< column "update_option" "CHAR"
< column "match_option" "CHAR"
< column "fk_def" "TEXT"
< column "not_validated" "BOOL"
< column "fk_comment" "TEXT"
< row
: string
| app
: string
| orders
: string
| orders_customer_id_fkey
: string
| app
: string
| customer
: string
| c
: string
| r
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES app.customer(id) ON DELETE CASCADE ON UPDATE RESTRICT
: bool false
: string
| its customer
> query
| SELECT
| 		foreign_table.foreign_table_schema,
| 		foreign_table.foreign_table_name,
| 		foreign_table.foreign_server_catalog,
| 		foreign_table.foreign_server_name
| 	FROM information_schema.foreign_tables AS foreign_table
| 	ORDER BY foreign_table.foreign_table_schema, foreign_table.foreign_table_name;
< result
< column "foreign_table_schema" "TEXT"
< column "foreign_table_name" "TEXT"
< column "foreign_server_catalog" "TEXT"
< column "foreign_server_name" "TEXT"
> query
|
| 	SELECT tbl.schemaname, tbl.tablename,
| 		GREATEST(pc.reltuples::bigint, 0::BIGINT) AS estimate,
| 		obj_description(pc.oid, 'pg_class') AS comment,
| 		array_to_string(pc.reloptions, ', ') AS options,
| 		COALESCE(pc.relrowsecurity, false) AS row_security,
| 		COALESCE(pc.relforcerowsecurity, false) AS force_row_security
| 	FROM pg_catalog.pg_tables tbl
| 	LEFT JOIN pg_namespace n ON n.nspname = tbl.schemaname
| 	LEFT JOIN pg_class pc ON pc.relname = tbl.tablename AND pc.relnamespace = n.oid AND pc.relkind IN ('r', 'p')
| 	WHERE tbl.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension') AND (pc.relispartition IS NULL OR pc.relispartition IS FALSE)
| 	ORDER BY tbl.schemaname, tbl.tablename;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "estimate" "INT8"
< column "comment" "TEXT"
< column "options" "TEXT"
< column "row_security" "BOOL"
< column "force_row_security" "BOOL"
< row
: string
| app
: string
| big
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| customer
: int64 0
: string
| a customer
: null
: bool false
: bool false
< row
: string
| app
: string
| emptied
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| app
: string
| orders
: int64 0
: string
| an order
: null
: bool false
: bool false
< row
: string
| audit
: string
| events
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| audit
: string
| sessions
: int64 0
: null
: string
| ttl='on', ttl_expire_after='30 days':::INTERVAL, ttl_job_cron='@daily'
: bool false
: bool false
< row
: string
| audit
: string
| tickets
: int64 0
: null
: null
: bool false
: bool false
> query
|
| SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
| FROM pg_catalog.pg_policies
| WHERE schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY schemaname, tablename, policyname;
< result
< column "schemaname" "NAME"
< column "tablename" "NAME"
< column "policyname" "NAME"
< column "?column?" "BOOL"
< column "array_to_json" "TEXT"
< column "cmd" "TEXT"
< column "qual" "TEXT"
< column "with_check" "TEXT"
> query
|
| SELECT
| 	n.nspname AS schema_name,
| 	c.relname AS table_name,
| 	i2.nspname AS inh_schema_name,
| 	i2.relname AS inh_table_name,
| 	i2.partstrat AS partition_type,
| 	pg_get_expr(c.relpartbound, c.oid) AS rel_part_bound
| FROM
| 	pg_catalog.pg_class c
| 	LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
|     LEFT JOIN (
| 		pg_inherits i 
| 		INNER JOIN pg_class c2 ON i.inhparent = c2.oid 
| 		LEFT JOIN pg_namespace n2 ON n2.oid = c2.relnamespace
| 		LEFT JOIN pg_partitioned_table p ON p.partrelid = c2.oid
| 	) i2 ON i2.inhrelid = c.oid 
| WHERE
| 	((c.relkind = 'r'::"char") OR (c.relkind = 'f'::"char") OR (c.relkind = 'p'::"char"))
| 	AND c.relispartition IS TRUE 
| 	AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY c.oid;
< result
< column "schema_name" "NAME"
< column "table_name" "NAME"
< column "inh_schema_name" "NAME"
< column "inh_table_name" "NAME"
< column "partition_type" "CHAR"
< column "rel_part_bound" "TEXT"
> query
|
| SELECT v.schemaname, v.viewname, v.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_views v
| LEFT JOIN pg_namespace n ON n.nspname = v.schemaname
| LEFT JOIN pg_class c ON c.relname = v.viewname AND c.relnamespace = n.oid AND c.relkind = 'v'
| WHERE v.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY v.schemaname, v.viewname;
< result
< column "schemaname" "NAME"
< column "viewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| customer_orders
: string
| SELECT c.id, c.name, o.id AS order_id, o.amount FROM omni_testdriveronoldestrelease.app.customer AS c JOIN omni_testdriveronoldestrelease.app.orders AS o ON o.customer_id = c.id
: null
> query
|
| SELECT m.schemaname, m.matviewname, m.definition, obj_description(c.oid, 'pg_class')
| FROM pg_catalog.pg_matviews m
| LEFT JOIN pg_namespace n ON n.nspname = m.schemaname
| LEFT JOIN pg_class c ON c.relname = m.matviewname AND c.relnamespace = n.oid AND c.relkind = 'm'
| WHERE m.schemaname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY m.schemaname, m.matviewname;
< result
< column "schemaname" "NAME"
< column "matviewname" "NAME"
< column "definition" "TEXT"
< column "obj_description" "TEXT"
< row
: string
| app
: string
| order_totals
: string
| SELECT customer_id, sum(amount) AS total FROM omni_testdriveronoldestrelease.app.orders GROUP BY customer_id
: null
> query
|
| SELECT dependency_ns.nspname as view_schema,
| 	dependency_view.relname as view_name,
| 	source_ns.nspname as source_schema,
| 	source_table.relname as source_table,
| 	pg_attribute.attname as column_name
| FROM pg_depend
| 	JOIN pg_rewrite ON pg_depend.objid = pg_rewrite.oid
| 	JOIN pg_class as dependency_view ON pg_rewrite.ev_class = dependency_view.oid
| 	JOIN pg_class as source_table ON pg_depend.refobjid = source_table.oid
| 	JOIN pg_attribute ON pg_depend.refobjid = pg_attribute.attrelid
| 		AND pg_depend.refobjsubid = pg_attribute.attnum
| 	JOIN pg_namespace dependency_ns ON dependency_ns.oid = dependency_view.relnamespace
| 	JOIN pg_namespace source_ns ON source_ns.oid = source_table.relnamespace
| WHERE pg_attribute.attnum > 0
| 	-- Only consider SELECT rules (view definitions), not INSERT/UPDATE/DELETE rules
| 	AND pg_rewrite.ev_type = '1'
| 	AND dependency_ns.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY 1,2,3,4,5;
< result
< column "view_schema" "NAME"
< column "view_name" "NAME"
< column "source_schema" "NAME"
< column "source_table" "NAME"
< column "column_name" "NAME"
< row
: string
| app
: string
| customer_orders
: string
| app
: string
| customer
: string
| id
< row
: string
| app
: string
| customer_orders
: string
| app
: string
| customer
: string
| name
< row
: string
| app
: string
| customer_orders
: string
| app
: string
| orders
: string
| amount
< row
: string
| app
: string
| customer_orders
: string
| app
: string
| orders
: string
| customer_id
< row
: string
| app
: string
| customer_orders
: string
| app
: string
| orders
: string
| id
< row
: string
| app
: string
| order_totals
: string
| app
: string
| orders
: string
| amount
< row
: string
| app
: string
| order_totals
: string
| app
: string
| orders
: string
| customer_id
> query
|
| select n.nspname as function_schema,
| 	p.proname as function_name,
| 	p.proname || '(' || pg_get_function_identity_arguments(p.oid) || ')' as function_signature,
| 	case when l.lanname = 'internal' then p.prosrc
| 			when p.prokind = 'p' then (
| 				select s.create_statement from crdb_internal.create_procedure_statements as s
| 				where s.procedure_id + 100000 = p.oid::INT8)
| 			else pg_get_functiondef(p.oid)
| 			end as definition
| from pg_proc p
| left join pg_namespace n on p.pronamespace = n.oid
| left join pg_language l on p.prolang = l.oid
| left join pg_type t on t.oid = p.prorettype 
| where n.nspname not in ('crdb_internal','information_schema','pg_catalog','pg_extension')
| order by function_schema, function_name, function_signature;
< result
< column "function_schema" "NAME"
< column "function_name" "NAME"
< column "function_signature" "TEXT"
< column "definition" "TEXT"
< row
: string
| app
: string
| add
: string
| add(int8, int8)
: string
| CREATE FUNCTION app.add(a INT8, b INT8)
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	AS $$
| 	SELECT a + b;
| $$
< row
: string
| app
: string
| touch_orders
: string
| touch_orders()
: string
| CREATE PROCEDURE app.touch_orders()
| 	LANGUAGE SQL
| 	AS $$
| 	UPDATE omni_testdriveronoldestrelease.app.orders SET amount = amount;
| $$
> query
|
| 		SELECT s.sequence_schema, s.sequence_name, s.data_type, s.start_value, s.minimum_value, s.maximum_value, s.increment, s.cycle_option,
| 			(SELECT t.relname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class t ON t.oid = d.refobjid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1),
| 			(SELECT a.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 				WHERE d.objid = c.oid AND d.deptype = 'a' AND d.refobjsubid > 0 LIMIT 1)
| 		FROM information_schema.sequences s
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.nspname = s.sequence_schema
| 		LEFT JOIN pg_catalog.pg_class c ON c.relname = s.sequence_name AND c.relnamespace = n.oid AND c.relkind = 'S'
| 		ORDER BY s.sequence_schema, s.sequence_name;
< result
< column "sequence_schema" "TEXT"
< column "sequence_name" "TEXT"
< column "data_type" "TEXT"
< column "start_value" "TEXT"
< column "minimum_value" "TEXT"
< column "maximum_value" "TEXT"
< column "increment" "TEXT"
< column "cycle_option" "TEXT"
< column "relname" "NAME"
< column "attname" "NAME"
< row
: string
| app
: string
| counter
: string
| INT8
: string
| 10
: string
| -100
: string
| 1000
: string
| 5
: string
| NO
: null
: null
< row
: string
| audit
: string
| big_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: null
: null
< row
: string
| audit
: string
| ticket_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| tickets
: string
| n
> query
|
| SELECT pn.nspname, pt.typname, pe.enumlabel, (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0),
| 	pn.nspname = 'public' AND pt.typname = 'crdb_internal_region' AND EXISTS (
| 		SELECT 1 FROM crdb_internal.databases WHERE name = current_database() AND primary_region IS NOT NULL)
| FROM pg_type pt
| JOIN pg_namespace pn ON pt.typnamespace = pn.oid
| LEFT JOIN pg_enum pe ON pe.enumtypid = pt.oid
| WHERE pt.typtype = 'e' AND pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, pe.enumsortorder;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "enumlabel" "TEXT"
< column "description" "TEXT"
< column "?column?" "BOOL"
< row
: string
| app
: string
| mood
: string
| happy
: null
: bool false
< row
: string
| app
: string
| mood
: string
| sad
: null
: bool false
< row
: string
| app
: string
| mood
: string
| it's complicated
: null
: bool false
> query
|
| SELECT pn.nspname, pt.typname, a.attname, pg_catalog.format_type(a.atttypid, a.atttypmod), (SELECT d.description FROM pg_description d
| 	WHERE d.classoid = 'pg_type'::REGCLASS AND d.objoid = (pt.oid::INT8 - 100000)::OID AND d.objsubid = 0)
| FROM pg_type pt
| JOIN pg_class pc ON pc.oid = pt.typrelid AND pc.relkind = 'c'
| JOIN pg_namespace pn ON pn.oid = pt.typnamespace
| JOIN pg_attribute a ON a.attrelid = pc.oid AND a.attnum > 0 AND NOT a.attisdropped
| WHERE pn.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY pn.nspname, pt.typname, a.attnum;
< result
< column "nspname" "NAME"
< column "typname" "NAME"
< column "attname" "NAME"
< column "format_type" "TEXT"
< column "description" "TEXT"
< row
: string
| app
: string
| address
: string
| street
: string
| text
: null
< row
: string
| app
: string
| address
: string
| city
: string
| character varying(50)
: null
< row
: string
| app
: string
| address
: string
| zip
: string
| bigint
: null
> query
|
| 		SELECT e.extname, e.extversion, n.nspname, c.description
| 		FROM pg_catalog.pg_extension e
| 		LEFT JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
| 		LEFT JOIN pg_catalog.pg_description c ON c.objoid = e.oid AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
| 		WHERE n.nspname != 'pg_catalog'
| 		ORDER BY e.extname;
< result
< column "extname" "NAME"
< column "extversion" "TEXT"
< column "nspname" "NAME"
< column "description" "TEXT"
> commit
< ok

== TestDriverOnOldestRelease/sync_instance v24.1#1
> query
| SHOW CLUSTER SETTING version;
< result
< column "version" "TEXT"
< row
: string
| 24.1
> query
|
| 		SELECT r.rolname, r.rolsuper, r.rolinherit, r.rolcreaterole, r.rolcreatedb, r.rolcanlogin, r.rolreplication, r.rolvaliduntil, r.rolbypassrls
| 		FROM pg_catalog.pg_roles r
| 		WHERE r.rolname !~ '^pg_'
| 		ORDER BY r.rolname;
| 	
< result
< column "rolname" "NAME"
< column "rolsuper" "BOOL"
< column "rolinherit" "BOOL"
< column "rolcreaterole" "BOOL"
< column "rolcreatedb" "BOOL"
< column "rolcanlogin" "BOOL"
< column "rolreplication" "BOOL"
< column "rolvaliduntil" "TIMESTAMPTZ"
< column "rolbypassrls" "BOOL"
< row
: string
| admin
: bool true
: bool true
: bool true
: bool true
: bool true
: bool false
: null
: bool false
< row
: string
| node
: bool true
: bool true
: bool true
: bool true
: bool false
: bool false
: null
: bool false
< row
: string
| root
: bool true
: bool true
: bool true
: bool true
: bool true
: bool false
: null
: bool false
> query
| SELECT datname, pg_encoding_to_char(encoding), datcollate FROM pg_database ORDER BY datname;
< result
< column "datname" "NAME"
< column "pg_encoding_to_char" "TEXT"
< column "datcollate" "TEXT"
< row
: string
| defaultdb
: string
| UTF8
: string
| en_US.utf8
< row
: string
| omni_testdriveronoldestrelease
: string
| UTF8
: string
| en_US.utf8
< row
: string
| postgres
: string
| UTF8
: string
| en_US.utf8
< row
: string
| system
: string
| UTF8
: string
| en_US.utf8
