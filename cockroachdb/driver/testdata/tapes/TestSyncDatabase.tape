-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestSyncDatabase default#1
> exec
| -- The schema TestSyncDatabase syncs and the parity harness compares with
| -- Bytebase's driver. It covers each object kind CockroachDB's catalogs report,
| -- in the forms that change how the sync reads them.
|
| CREATE SCHEMA app;
| COMMENT ON SCHEMA app IS 'the application';
| CREATE SCHEMA "Mixed Case";
| CREATE SCHEMA audit;
|
| CREATE TYPE app.mood AS ENUM ('happy', 'sad', 'it''s complicated');
| COMMENT ON TYPE app.mood IS 'how it feels';
| CREATE TYPE app.address AS (street STRING, city VARCHAR(50), zip INT8);
|
| CREATE SEQUENCE app.counter AS INT8 INCREMENT BY 5 MINVALUE -100 MAXVALUE 1000 START WITH 10 CACHE 3;
| CREATE SEQUENCE audit.big_seq AS INT8;
| -- A sequence the column it numbers owns.
| CREATE TABLE audit.tickets (id INT8 PRIMARY KEY, n INT8);
| CREATE SEQUENCE audit.ticket_seq OWNED BY audit.tickets.n;
|
| CREATE FUNCTION app.add(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT a + b $$;
|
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
| COMMENT ON TABLE app.customer IS 'a customer';
| COMMENT ON COLUMN app.customer.email IS 'login';
| CREATE INDEX customer_name_idx ON app.customer (name DESC) STORING (balance);
| COMMENT ON INDEX app.customer@customer_name_idx IS 'names';
|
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
| COMMENT ON TABLE app.orders IS 'an order';
| CREATE INDEX orders_customer_idx ON app.orders (customer_id);
| COMMENT ON CONSTRAINT orders_customer_id_fkey ON app.orders IS 'its customer';
| -- pg_indexes states a hash-sharded index's STORING after its WITH, which
| -- CockroachDB's parser rejects.
| CREATE INDEX by_time ON app.customer (created) USING HASH STORING (ratio) WITH (bucket_count = 4);
| -- An index name is scoped to its table, so another table can reuse it.
| CREATE INDEX by_time ON app.orders (placed_at);
| COMMENT ON INDEX app.orders@by_time IS 'when placed';
|
| -- No primary key: CockroachDB adds a hidden rowid, which the sync marks
| -- invisible.
| CREATE TABLE audit.events (at TIMESTAMPTZ, note STRING);
|
| -- Storage parameters, row-level TTL among them, and ON UPDATE, which no
| -- catalog column states.
| CREATE TABLE audit.sessions (
|     id INT8 PRIMARY KEY,
|     touched TIMESTAMPTZ DEFAULT now() ON UPDATE now()
| ) WITH (ttl_expire_after = '30 days', ttl_job_cron = '@daily');
|
| CREATE VIEW app.customer_orders AS
|     SELECT c.id, c.name, o.id AS order_id, o.amount
|     FROM app.customer AS c JOIN app.orders AS o ON o.customer_id = c.id;
|
| -- pg_get_functiondef answers a procedure with its body alone.
| CREATE PROCEDURE app.touch_orders() LANGUAGE SQL AS $$ UPDATE app.orders SET amount = amount $$;
|
| CREATE MATERIALIZED VIEW app.order_totals AS
|     SELECT customer_id, sum(amount) AS total FROM app.orders GROUP BY customer_id;
|
| -- The first family outlives its last column.
| CREATE TABLE app.emptied (id INT8, gone STRING, kept STRING, FAMILY "First" (gone), FAMILY rest (id, kept), PRIMARY KEY (id));
| ALTER TABLE app.emptied DROP COLUMN gone;
|
| INSERT INTO app.customer (id, alt_id, email, name, mood, balance, ratio, small, created) VALUES
|     (1, 11, 'one@example.com', 'one', 'happy', 10.50, 1.5, 1, '2024-01-01 00:00:00+00'),
|     (2, 12, 'two@example.com', 'two', 'sad', 20.25, 2.5, 2, '2024-01-02 00:00:00+00');
| INSERT INTO app.orders (id, customer_id, amount, placed_at) VALUES
|     (1, 1, 10.50, '2024-02-01 12:00:00'),
|     (2, 1, 4.50, '2024-02-02 12:00:00'),
|     (3, 2, 20.25, '2024-02-03 12:00:00');
|
| ANALYZE app.customer;
| ANALYZE app.orders;
|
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
| omni_testsyncdatabase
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
| 'anon' COLLATE en_US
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
| customer
: string
| by_time
: string
| CREATE INDEX by_time ON omni_testsyncdatabase.app.customer USING btree (created ASC) USING HASH WITH (bucket_count=4) STORING (ratio)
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
| CREATE UNIQUE INDEX customer_alt_id_key ON omni_testsyncdatabase.app.customer USING btree (alt_id ASC)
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
| CREATE INDEX customer_name_idx ON omni_testsyncdatabase.app.customer USING btree (name DESC) STORING (balance)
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
| CREATE UNIQUE INDEX customer_pkey ON omni_testsyncdatabase.app.customer USING btree (id ASC)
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
| CREATE UNIQUE INDEX emptied_pkey ON omni_testsyncdatabase.app.emptied USING btree (id ASC)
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
| CREATE UNIQUE INDEX order_totals_pkey ON omni_testsyncdatabase.app.order_totals USING btree (rowid ASC)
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
| CREATE INDEX by_time ON omni_testsyncdatabase.app.orders USING btree (placed_at ASC)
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
| CREATE INDEX orders_customer_idx ON omni_testsyncdatabase.app.orders USING btree (customer_id ASC)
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
| CREATE UNIQUE INDEX orders_pkey ON omni_testsyncdatabase.app.orders USING btree (id ASC)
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
| CREATE UNIQUE INDEX events_pkey ON omni_testsyncdatabase.audit.events USING btree (rowid ASC)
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
| CREATE UNIQUE INDEX sessions_pkey ON omni_testsyncdatabase.audit.sessions USING btree (id ASC)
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
| CREATE UNIQUE INDEX tickets_pkey ON omni_testsyncdatabase.audit.tickets USING btree (id ASC)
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
| 	name VARCHAR(50) COLLATE en_US NOT NULL DEFAULT 'anon':::STRING COLLATE en_US,
| 	mood app.mood NULL DEFAULT 'happy':::app.mood,
| 	home app.address NULL,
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
| SELECT c.id, c.name, o.id AS order_id, o.amount FROM omni_testsyncdatabase.app.customer AS c JOIN omni_testsyncdatabase.app.orders AS o ON o.customer_id = c.id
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
| SELECT customer_id, sum(amount) AS total FROM omni_testsyncdatabase.app.orders GROUP BY customer_id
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
| 	SECURITY INVOKER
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
| 	SECURITY INVOKER
| 	AS $$
| 	UPDATE omni_testsyncdatabase.app.orders SET amount = amount;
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
: string
| how it feels
: bool false
< row
: string
| app
: string
| mood
: string
| sad
: string
| how it feels
: bool false
< row
: string
| app
: string
| mood
: string
| it's complicated
: string
| how it feels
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
