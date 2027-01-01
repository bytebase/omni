-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestMigrationFidelity default#1
> exec
| CREATE SCHEMA fid_m;
< ok 0 -
> exec
| CREATE SCHEMA fid_new;
< ok 0 -
> exec
| COMMENT ON SCHEMA fid_m IS 'migrated';
< ok 0 -
> exec
| CREATE TYPE fid_m.status AS ENUM ('new', 'paid', 'done', 'void');
< ok 0 -
> exec
| CREATE TYPE fid_m.level AS ENUM ('low', 'mid', 'high');
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.ids START WITH 10 INCREMENT BY 2 CACHE 4;
< ok 0 -
> exec
| CREATE TABLE fid_m.customers (
|     id INT8 PRIMARY KEY,
|     email STRING,
|     nick STRING NOT VISIBLE,
|     age INT8 DEFAULT 18 NOT NULL,
|     joined TIMESTAMPTZ DEFAULT now(),
|     CONSTRAINT customers_age_check CHECK (age >= 18),
|     CONSTRAINT customers_email_check CHECK (email != '')
| );
< ok 0 -
> exec
| COMMENT ON TABLE fid_m.customers IS 'new';
< ok 0 -
> exec
| COMMENT ON COLUMN fid_m.customers.email IS 'login';
< ok 0 -
> exec
| CREATE INDEX customers_nick_idx ON fid_m.customers (nick DESC);
< ok 0 -
> exec
| CREATE UNIQUE INDEX customers_joined_key ON fid_m.customers (joined) STORING (email);
< ok 0 -
> exec
| COMMENT ON INDEX fid_m.customers@customers_joined_key IS 'joins';
< ok 0 -
> exec
| CREATE TABLE fid_m.orders (
|     id INT8 NOT NULL,
|     customer_id INT8,
|     status fid_m.status DEFAULT 'paid',
|     line INT8 NOT NULL DEFAULT 1,
|     CONSTRAINT orders_pkey PRIMARY KEY (id, line),
|     CONSTRAINT orders_customer_fk FOREIGN KEY (customer_id) REFERENCES fid_m.customers (id) ON DELETE CASCADE
| );
< ok 0 -
> exec
| CREATE TABLE fid_new.audit (at TIMESTAMPTZ, customer_id INT8 REFERENCES fid_m.customers (id), id INT8 DEFAULT nextval('fid_m.ids'));
< ok 0 -
> exec
| COMMENT ON TABLE fid_new.audit IS e'first;\n\nsecond';
< ok 0 -
> exec
| CREATE TYPE fid_m."Mood" AS ENUM ('ok');
< ok 0 -
> exec
| CREATE TABLE fid_m.moods (id INT8 PRIMARY KEY, m fid_m."Mood" DEFAULT 'ok');
< ok 0 -
> exec
| CREATE TABLE fid_m.rekey (replacement INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_m.tickets (id INT8 PRIMARY KEY, n INT8);
< ok 0 -
> exec
| CREATE TABLE fid_m.codes (id INT8 PRIMARY KEY, code STRING NOT NULL, label STRING, UNIQUE INDEX codes_code_key (code) STORING (label));
< ok 0 -
> exec
| CREATE TABLE fid_m.uses (id INT8 PRIMARY KEY, code STRING REFERENCES fid_m.codes (code));
< ok 0 -
> exec
| CREATE TABLE fid_m.amounts (id INT8 PRIMARY KEY, amount STRING, INDEX amounts_amount_idx (amount));
< ok 0 -
> exec
| CREATE TABLE fid_m.prices (id INT8 PRIMARY KEY, price FLOAT8, CONSTRAINT prices_price_check CHECK (price > 0));
< ok 0 -
> exec
| COMMENT ON CONSTRAINT prices_price_check ON fid_m.prices IS 'positive';
< ok 0 -
> exec
| CREATE FUNCTION fid_m.price_text() RETURNS STRING LANGUAGE SQL STABLE AS $$ SELECT max(price)::STRING FROM fid_m.prices $$;
< ok 0 -
> exec
| CREATE TABLE fid_m.owners (id INT8 PRIMARY KEY, b INT8);
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.owned_seq OWNED BY fid_m.owners.b;
< ok 0 -
> exec
| CREATE TABLE fid_m.calc (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_m.paints (id INT8 PRIMARY KEY, shade STRING);
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.cached_seq CACHE 8;
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.reset_seq;
< ok 0 -
> exec
| CREATE TABLE fid_m.seqkey (replacement INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TYPE fid_m.st AS ENUM ('new');
< ok 0 -
> exec
| CREATE TABLE fid_m.stt (id INT8 PRIMARY KEY, s fid_m.st DEFAULT 'new');
< ok 0 -
> exec
| CREATE TABLE fid_m.parent2 (id INT8 NOT NULL, replacement INT8 PRIMARY KEY, UNIQUE INDEX parent2_id_key (id));
< ok 0 -
> exec
| CREATE TABLE fid_m.child2 (id INT8 PRIMARY KEY, pid INT8 REFERENCES fid_m.parent2 (id));
< ok 0 -
> exec
| CREATE TABLE fid_m.rekey2 (id INT8, replacement INT8 PRIMARY KEY);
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
| omni_testmigrationfidelity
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
| fid_m
: string
| migrated
< row
: string
| fid_new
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
| fid_m
: string
| amounts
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
| fid_m
: string
| amounts
: string
| amount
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
| fid_m
: string
| calc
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
| fid_m
: string
| child2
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
| fid_m
: string
| child2
: string
| pid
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
| fid_m
: string
| codes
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
| fid_m
: string
| codes
: string
| code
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
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| codes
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
| fid_m
: string
| customers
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
| fid_m
: string
| customers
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
| fid_m
: string
| customers
: string
| nick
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
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| customers
: string
| age
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| 18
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
| fid_m
: string
| customers
: string
| joined
: string
| timestamp with time zone
: null
: null
: null
: int64 5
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
| fid_m
: string
| moods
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
| fid_m
: string
| moods
: string
| m
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'ok'
: string
| YES
: null
: string
| fid_m
: string
| Mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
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
| fid_m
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
| fid_m
: string
| orders
: string
| status
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| 'paid'
: string
| YES
: null
: string
| fid_m
: string
| status
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| orders
: string
| line
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| 1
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
| fid_m
: string
| owners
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
| fid_m
: string
| owners
: string
| b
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
| fid_m
: string
| paints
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
| fid_m
: string
| paints
: string
| shade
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
| fid_m
: string
| parent2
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
| fid_m
: string
| parent2
: string
| replacement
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
| fid_m
: string
| prices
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
| fid_m
: string
| prices
: string
| price
: string
| double precision
: null
: int64 53
: null
: int64 2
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
| fid_m
: string
| rekey
: string
| replacement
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
| fid_m
: string
| rekey2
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
| fid_m
: string
| rekey2
: string
| replacement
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
| fid_m
: string
| seqkey
: string
| replacement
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
| fid_m
: string
| stt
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
| fid_m
: string
| stt
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'new'
: string
| YES
: null
: string
| fid_m
: string
| st
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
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
| fid_m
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
< row
: string
| fid_m
: string
| uses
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
| fid_m
: string
| uses
: string
| code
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
| fid_new
: string
| audit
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
| fid_new
: string
| audit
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
| fid_new
: string
| audit
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_m.ids'::REGCLASS)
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
| fid_new
: string
| audit
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_m
: string
| amounts
: string
| amounts_amount_idx
: string
| CREATE INDEX amounts_amount_idx ON omni_testmigrationfidelity.fid_m.amounts USING btree (amount ASC)
: string
| CREATE INDEX amounts_amount_idx ON fid_m.amounts (amount ASC)
: null
: null
< row
: string
| fid_m
: string
| amounts
: string
| amounts_pkey
: string
| CREATE UNIQUE INDEX amounts_pkey ON omni_testmigrationfidelity.fid_m.amounts USING btree (id ASC)
: string
| CREATE UNIQUE INDEX amounts_pkey ON fid_m.amounts (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| calc
: string
| calc_pkey
: string
| CREATE UNIQUE INDEX calc_pkey ON omni_testmigrationfidelity.fid_m.calc USING btree (id ASC)
: string
| CREATE UNIQUE INDEX calc_pkey ON fid_m.calc (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| child2
: string
| child2_pkey
: string
| CREATE UNIQUE INDEX child2_pkey ON omni_testmigrationfidelity.fid_m.child2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child2_pkey ON fid_m.child2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| codes
: string
| codes_code_key
: string
| CREATE UNIQUE INDEX codes_code_key ON omni_testmigrationfidelity.fid_m.codes USING btree (code ASC) STORING (label)
: string
| CREATE UNIQUE INDEX codes_code_key ON fid_m.codes (code ASC) STORING (label)
: null
: null
< row
: string
| fid_m
: string
| codes
: string
| codes_pkey
: string
| CREATE UNIQUE INDEX codes_pkey ON omni_testmigrationfidelity.fid_m.codes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX codes_pkey ON fid_m.codes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_joined_key
: string
| CREATE UNIQUE INDEX customers_joined_key ON omni_testmigrationfidelity.fid_m.customers USING btree (joined ASC) STORING (email)
: string
| CREATE UNIQUE INDEX customers_joined_key ON fid_m.customers (joined ASC) STORING (email)
: null
: string
| joins
< row
: string
| fid_m
: string
| customers
: string
| customers_nick_idx
: string
| CREATE INDEX customers_nick_idx ON omni_testmigrationfidelity.fid_m.customers USING btree (nick DESC)
: string
| CREATE INDEX customers_nick_idx ON fid_m.customers (nick DESC)
: null
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_pkey
: string
| CREATE UNIQUE INDEX customers_pkey ON omni_testmigrationfidelity.fid_m.customers USING btree (id ASC)
: string
| CREATE UNIQUE INDEX customers_pkey ON fid_m.customers (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| moods
: string
| moods_pkey
: string
| CREATE UNIQUE INDEX moods_pkey ON omni_testmigrationfidelity.fid_m.moods USING btree (id ASC)
: string
| CREATE UNIQUE INDEX moods_pkey ON fid_m.moods (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| orders
: string
| orders_pkey
: string
| CREATE UNIQUE INDEX orders_pkey ON omni_testmigrationfidelity.fid_m.orders USING btree (id ASC, line ASC)
: string
| CREATE UNIQUE INDEX orders_pkey ON fid_m.orders (id ASC, line ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| owners
: string
| owners_pkey
: string
| CREATE UNIQUE INDEX owners_pkey ON omni_testmigrationfidelity.fid_m.owners USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owners_pkey ON fid_m.owners (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| paints
: string
| paints_pkey
: string
| CREATE UNIQUE INDEX paints_pkey ON omni_testmigrationfidelity.fid_m.paints USING btree (id ASC)
: string
| CREATE UNIQUE INDEX paints_pkey ON fid_m.paints (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| parent2
: string
| parent2_id_key
: string
| CREATE UNIQUE INDEX parent2_id_key ON omni_testmigrationfidelity.fid_m.parent2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parent2_id_key ON fid_m.parent2 (id ASC)
: null
: null
< row
: string
| fid_m
: string
| parent2
: string
| parent2_pkey
: string
| CREATE UNIQUE INDEX parent2_pkey ON omni_testmigrationfidelity.fid_m.parent2 USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX parent2_pkey ON fid_m.parent2 (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| prices
: string
| prices_pkey
: string
| CREATE UNIQUE INDEX prices_pkey ON omni_testmigrationfidelity.fid_m.prices USING btree (id ASC)
: string
| CREATE UNIQUE INDEX prices_pkey ON fid_m.prices (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| rekey
: string
| rekey_pkey
: string
| CREATE UNIQUE INDEX rekey_pkey ON omni_testmigrationfidelity.fid_m.rekey USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX rekey_pkey ON fid_m.rekey (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| rekey2
: string
| rekey2_pkey
: string
| CREATE UNIQUE INDEX rekey2_pkey ON omni_testmigrationfidelity.fid_m.rekey2 USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX rekey2_pkey ON fid_m.rekey2 (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| seqkey
: string
| seqkey_pkey
: string
| CREATE UNIQUE INDEX seqkey_pkey ON omni_testmigrationfidelity.fid_m.seqkey USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX seqkey_pkey ON fid_m.seqkey (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| stt
: string
| stt_pkey
: string
| CREATE UNIQUE INDEX stt_pkey ON omni_testmigrationfidelity.fid_m.stt USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stt_pkey ON fid_m.stt (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testmigrationfidelity.fid_m.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON fid_m.tickets (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| uses
: string
| uses_pkey
: string
| CREATE UNIQUE INDEX uses_pkey ON omni_testmigrationfidelity.fid_m.uses USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_pkey ON fid_m.uses (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_new
: string
| audit
: string
| audit_pkey
: string
| CREATE UNIQUE INDEX audit_pkey ON omni_testmigrationfidelity.fid_new.audit USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX audit_pkey ON fid_new.audit (rowid ASC)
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
| fid_m
: string
| amounts
: string
| table
: string
| CREATE TABLE fid_m.amounts (
| 	id INT8 NOT NULL,
| 	amount STRING NULL,
| 	CONSTRAINT amounts_pkey PRIMARY KEY (id ASC),
| 	INDEX amounts_amount_idx (amount ASC)
| )
< row
: string
| fid_m
: string
| cached_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_m.cached_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 8
< row
: string
| fid_m
: string
| calc
: string
| table
: string
| CREATE TABLE fid_m.calc (
| 	id INT8 NOT NULL,
| 	CONSTRAINT calc_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| child2
: string
| table
: string
| CREATE TABLE fid_m.child2 (
| 	id INT8 NOT NULL,
| 	pid INT8 NULL,
| 	CONSTRAINT child2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| codes
: string
| table
: string
| CREATE TABLE fid_m.codes (
| 	id INT8 NOT NULL,
| 	code STRING NOT NULL,
| 	label STRING NULL,
| 	CONSTRAINT codes_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX codes_code_key (code ASC) STORING (label)
| )
< row
: string
| fid_m
: string
| customers
: string
| table
: string
| CREATE TABLE fid_m.customers (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	nick STRING NOT VISIBLE NULL,
| 	age INT8 NOT NULL DEFAULT 18:::INT8,
| 	joined TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ,
| 	CONSTRAINT customers_pkey PRIMARY KEY (id ASC),
| 	INDEX customers_nick_idx (nick DESC),
| 	UNIQUE INDEX customers_joined_key (joined ASC) STORING (email),
| 	CONSTRAINT customers_age_check CHECK (age >= 18:::INT8),
| 	CONSTRAINT customers_email_check CHECK (email != '':::STRING)
| );
| COMMENT ON TABLE fid_m.customers IS 'new';
| COMMENT ON COLUMN fid_m.customers.email IS 'login';
| COMMENT ON INDEX fid_m.customers@customers_joined_key IS 'joins'
< row
: string
| fid_m
: string
| ids
: string
| sequence
: string
| CREATE SEQUENCE fid_m.ids MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 2 START 10 CACHE 4
< row
: string
| fid_m
: string
| moods
: string
| table
: string
| CREATE TABLE fid_m.moods (
| 	id INT8 NOT NULL,
| 	m fid_m."Mood" NULL DEFAULT 'ok':::fid_m."Mood",
| 	CONSTRAINT moods_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| orders
: string
| table
: string
| CREATE TABLE fid_m.orders (
| 	id INT8 NOT NULL,
| 	customer_id INT8 NULL,
| 	status fid_m.status NULL DEFAULT 'paid':::fid_m.status,
| 	line INT8 NOT NULL DEFAULT 1:::INT8,
| 	CONSTRAINT orders_pkey PRIMARY KEY (id ASC, line ASC)
| )
< row
: string
| fid_m
: string
| owners
: string
| table
: string
| CREATE TABLE fid_m.owners (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	CONSTRAINT owners_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| paints
: string
| table
: string
| CREATE TABLE fid_m.paints (
| 	id INT8 NOT NULL,
| 	shade STRING NULL,
| 	CONSTRAINT paints_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| parent2
: string
| table
: string
| CREATE TABLE fid_m.parent2 (
| 	id INT8 NOT NULL,
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT parent2_pkey PRIMARY KEY (replacement ASC),
| 	UNIQUE INDEX parent2_id_key (id ASC)
| )
< row
: string
| fid_m
: string
| prices
: string
| table
: string
| CREATE TABLE fid_m.prices (
| 	id INT8 NOT NULL,
| 	price FLOAT8 NULL,
| 	CONSTRAINT prices_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT prices_price_check CHECK (price > 0.0:::FLOAT8)
| );
| COMMENT ON CONSTRAINT prices_price_check ON fid_m.prices IS 'positive'
< row
: string
| fid_m
: string
| rekey
: string
| table
: string
| CREATE TABLE fid_m.rekey (
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT rekey_pkey PRIMARY KEY (replacement ASC)
| )
< row
: string
| fid_m
: string
| rekey2
: string
| table
: string
| CREATE TABLE fid_m.rekey2 (
| 	id INT8 NULL,
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT rekey2_pkey PRIMARY KEY (replacement ASC)
| )
< row
: string
| fid_m
: string
| seqkey
: string
| table
: string
| CREATE TABLE fid_m.seqkey (
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT seqkey_pkey PRIMARY KEY (replacement ASC)
| )
< row
: string
| fid_m
: string
| stt
: string
| table
: string
| CREATE TABLE fid_m.stt (
| 	id INT8 NOT NULL,
| 	s fid_m.st NULL DEFAULT 'new':::fid_m.st,
| 	CONSTRAINT stt_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| tickets
: string
| table
: string
| CREATE TABLE fid_m.tickets (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| uses
: string
| table
: string
| CREATE TABLE fid_m.uses (
| 	id INT8 NOT NULL,
| 	code STRING NULL,
| 	CONSTRAINT uses_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_new
: string
| audit
: string
| table
: string
| CREATE TABLE fid_new.audit (
| 	at TIMESTAMPTZ NULL,
| 	customer_id INT8 NULL,
| 	id INT8 NULL DEFAULT nextval('fid_m.ids'::REGCLASS),
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT audit_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON TABLE fid_new.audit IS e'first;\n\nsecond'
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
| fid_m
: string
| customers
: string
| customers_age_check
: string
| CHECK ((age >= 18))
: bool true
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_email_check
: string
| CHECK ((email != ''::STRING))
: bool true
: null
< row
: string
| fid_m
: string
| prices
: string
| prices_price_check
: string
| CHECK ((price > 0.0))
: bool true
: string
| positive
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
| fid_m
: string
| child2
: string
| child2_pid_fkey
: string
| fid_m
: string
| parent2
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (pid) REFERENCES fid_m.parent2(id)
: bool false
: null
< row
: string
| fid_m
: string
| orders
: string
| orders_customer_fk
: string
| fid_m
: string
| customers
: string
| c
: string
| a
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_m.customers(id) ON DELETE CASCADE
: bool false
: null
< row
: string
| fid_m
: string
| uses
: string
| uses_code_fkey
: string
| fid_m
: string
| codes
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (code) REFERENCES fid_m.codes(code)
: bool false
: null
< row
: string
| fid_new
: string
| audit
: string
| audit_customer_id_fkey
: string
| fid_m
: string
| customers
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_m.customers(id)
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
| fid_m
: string
| amounts
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| calc
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| child2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| codes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| customers
: int64 0
: string
| new
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| moods
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| orders
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| owners
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| paints
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| parent2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| prices
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| rekey
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| rekey2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| seqkey
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| stt
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| tickets
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| uses
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_new
: string
| audit
: int64 0
: string
| first;
|
| second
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
| fid_m
: string
| price_text
: string
| price_text()
: string
| CREATE FUNCTION fid_m.price_text()
| 	RETURNS STRING
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(price)::STRING FROM omni_testmigrationfidelity.fid_m.prices;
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
| fid_m
: string
| cached_seq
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
| fid_m
: string
| ids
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
| fid_m
: string
| owned_seq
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
| owners
: string
| b
< row
: string
| fid_m
: string
| reset_seq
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
| fid_m
: string
| Mood
: string
| ok
: null
: bool false
< row
: string
| fid_m
: string
| level
: string
| low
: null
: bool false
< row
: string
| fid_m
: string
| level
: string
| mid
: null
: bool false
< row
: string
| fid_m
: string
| level
: string
| high
: null
: bool false
< row
: string
| fid_m
: string
| st
: string
| new
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| new
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| paid
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| done
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| void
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
> exec
| DROP SCHEMA IF EXISTS "fid_m" CASCADE;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "fid_new" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_m;
< ok 0 -
> exec
| CREATE TYPE fid_m.status AS ENUM ('new', 'done');
< ok 0 -
> exec
| CREATE TYPE fid_m.level AS ENUM ('high');
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.ids START WITH 10;
< ok 0 -
> exec
| CREATE TABLE fid_m.customers (
|     id INT8 PRIMARY KEY,
|     email STRING NOT NULL,
|     nick STRING,
|     age INT4 DEFAULT 0,
|     legacy STRING,
|     CONSTRAINT customers_age_check CHECK (age >= 0)
| );
< ok 0 -
> exec
| COMMENT ON TABLE fid_m.customers IS 'old';
< ok 0 -
> exec
| COMMENT ON COLUMN fid_m.customers.legacy IS 'going';
< ok 0 -
> exec
| CREATE INDEX customers_nick_idx ON fid_m.customers (nick);
< ok 0 -
> exec
| CREATE INDEX customers_email_idx ON fid_m.customers (email);
< ok 0 -
> exec
| CREATE TABLE fid_m.orders (
|     id INT8 NOT NULL,
|     customer_id INT8 REFERENCES fid_m.customers (id),
|     status fid_m.status DEFAULT 'new',
|     CONSTRAINT orders_pkey PRIMARY KEY (id)
| );
< ok 0 -
> exec
| CREATE TABLE fid_m.gone (id INT8 PRIMARY KEY, customer_id INT8 REFERENCES fid_m.customers (id));
< ok 0 -
> exec
| CREATE TYPE fid_m."Mood" AS ENUM ('ok');
< ok 0 -
> exec
| CREATE TABLE fid_m.rekey (id INT8 PRIMARY KEY, replacement INT8 NOT NULL);
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.ticket_seq;
< ok 0 -
> exec
| CREATE TABLE fid_m.tickets (id INT8 PRIMARY KEY, n INT8 DEFAULT nextval('fid_m.ticket_seq'));
< ok 0 -
> exec
| CREATE TABLE fid_m.codes (id INT8 PRIMARY KEY, code STRING NOT NULL, label STRING, UNIQUE INDEX codes_code_key (code));
< ok 0 -
> exec
| CREATE TABLE fid_m.uses (id INT8 PRIMARY KEY, code STRING REFERENCES fid_m.codes (code));
< ok 0 -
> exec
| CREATE TABLE fid_m.amounts (id INT8 PRIMARY KEY, amount DECIMAL, INDEX amounts_amount_idx (amount));
< ok 0 -
> exec
| CREATE TABLE fid_m.prices (id INT8 PRIMARY KEY, price DECIMAL, CONSTRAINT prices_price_check CHECK (price > 0));
< ok 0 -
> exec
| COMMENT ON CONSTRAINT prices_price_check ON fid_m.prices IS 'positive';
< ok 0 -
> exec
| CREATE FUNCTION fid_m.price_text() RETURNS STRING LANGUAGE SQL STABLE AS $$ SELECT max(price)::STRING FROM fid_m.prices $$;
< ok 0 -
> exec
| CREATE TABLE fid_m.owners (id INT8 PRIMARY KEY, a INT8, b INT8);
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.owned_seq OWNED BY fid_m.owners.a;
< ok 0 -
> exec
| CREATE TABLE fid_m.gone_owner (id INT8 PRIMARY KEY, n INT8);
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.gone_owner_seq OWNED BY fid_m.gone_owner.n;
< ok 0 -
> exec
| CREATE TABLE fid_m.calc (id INT8 PRIMARY KEY, a INT8, b INT8 AS (a + 1) STORED);
< ok 0 -
> exec
| CREATE TYPE fid_m.shade AS ENUM ('light', 'dark');
< ok 0 -
> exec
| CREATE TABLE fid_m.paints (id INT8 PRIMARY KEY, shade fid_m.shade);
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.cached_seq CACHE 4;
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.reset_seq CACHE 4;
< ok 0 -
> exec
| CREATE SEQUENCE fid_m.sk_seq;
< ok 0 -
> exec
| CREATE TABLE fid_m.seqkey (id INT8 PRIMARY KEY DEFAULT nextval('fid_m.sk_seq'), replacement INT8 NOT NULL);
< ok 0 -
> exec
| CREATE TYPE fid_m.st AS ENUM ('old', 'new');
< ok 0 -
> exec
| CREATE TABLE fid_m.stt (id INT8 PRIMARY KEY, s fid_m.st DEFAULT 'old');
< ok 0 -
> exec
| CREATE TABLE fid_m.parent2 (id INT8 PRIMARY KEY, replacement INT8 NOT NULL);
< ok 0 -
> exec
| CREATE TABLE fid_m.child2 (id INT8 PRIMARY KEY, pid INT8 REFERENCES fid_m.parent2 (id));
< ok 0 -
> exec
| CREATE TABLE fid_m.rekey2 (id INT8 PRIMARY KEY, replacement INT8 NOT NULL);
< ok 0 -
> exec
| CREATE SCHEMA fid_gone;
< ok 0 -
> exec
| CREATE TYPE fid_gone.kind AS ENUM ('x');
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
| omni_testmigrationfidelity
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
| fid_gone
: null
< row
: string
| fid_m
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
| fid_m
: string
| amounts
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
| fid_m
: string
| amounts
: string
| amount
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
| fid_m
: string
| calc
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
| fid_m
: string
| calc
: string
| a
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
| fid_m
: string
| calc
: string
| b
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
| a + 1
: string
| s
: string
|
< row
: string
| fid_m
: string
| child2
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
| fid_m
: string
| child2
: string
| pid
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
| fid_m
: string
| codes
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
| fid_m
: string
| codes
: string
| code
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
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| codes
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
| fid_m
: string
| customers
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
| fid_m
: string
| customers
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
| NO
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
| fid_m
: string
| customers
: string
| nick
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
| fid_m
: string
| customers
: string
| age
: string
| integer
: null
: int64 32
: int64 0
: int64 4
: string
| 0
: string
| YES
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
|
< row
: string
| fid_m
: string
| customers
: string
| legacy
: string
| text
: null
: null
: null
: int64 5
: null
: string
| YES
: null
: string
| pg_catalog
: string
| text
: string
| going
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| gone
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
| fid_m
: string
| gone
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
| fid_m
: string
| gone_owner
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
| fid_m
: string
| gone_owner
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
| fid_m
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
| fid_m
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
| fid_m
: string
| orders
: string
| status
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| 'new'
: string
| YES
: null
: string
| fid_m
: string
| status
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| owners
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
| fid_m
: string
| owners
: string
| a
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
| fid_m
: string
| owners
: string
| b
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
| fid_m
: string
| paints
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
| fid_m
: string
| paints
: string
| shade
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: null
: string
| YES
: null
: string
| fid_m
: string
| shade
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| parent2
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
| fid_m
: string
| parent2
: string
| replacement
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
| fid_m
: string
| prices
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
| fid_m
: string
| prices
: string
| price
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
| fid_m
: string
| rekey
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
| fid_m
: string
| rekey
: string
| replacement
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
| fid_m
: string
| rekey2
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
| fid_m
: string
| rekey2
: string
| replacement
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
| fid_m
: string
| seqkey
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('fid_m.sk_seq'::REGCLASS)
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
| fid_m
: string
| seqkey
: string
| replacement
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
| fid_m
: string
| stt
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
| fid_m
: string
| stt
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'old'
: string
| YES
: null
: string
| fid_m
: string
| st
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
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
| fid_m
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
: string
| nextval('fid_m.ticket_seq'::REGCLASS)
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
| fid_m
: string
| uses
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
| fid_m
: string
| uses
: string
| code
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
| fid_m
: string
| amounts
: string
| amounts_amount_idx
: string
| CREATE INDEX amounts_amount_idx ON omni_testmigrationfidelity.fid_m.amounts USING btree (amount ASC)
: string
| CREATE INDEX amounts_amount_idx ON fid_m.amounts (amount ASC)
: null
: null
< row
: string
| fid_m
: string
| amounts
: string
| amounts_pkey
: string
| CREATE UNIQUE INDEX amounts_pkey ON omni_testmigrationfidelity.fid_m.amounts USING btree (id ASC)
: string
| CREATE UNIQUE INDEX amounts_pkey ON fid_m.amounts (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| calc
: string
| calc_pkey
: string
| CREATE UNIQUE INDEX calc_pkey ON omni_testmigrationfidelity.fid_m.calc USING btree (id ASC)
: string
| CREATE UNIQUE INDEX calc_pkey ON fid_m.calc (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| child2
: string
| child2_pkey
: string
| CREATE UNIQUE INDEX child2_pkey ON omni_testmigrationfidelity.fid_m.child2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child2_pkey ON fid_m.child2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| codes
: string
| codes_code_key
: string
| CREATE UNIQUE INDEX codes_code_key ON omni_testmigrationfidelity.fid_m.codes USING btree (code ASC)
: string
| CREATE UNIQUE INDEX codes_code_key ON fid_m.codes (code ASC)
: null
: null
< row
: string
| fid_m
: string
| codes
: string
| codes_pkey
: string
| CREATE UNIQUE INDEX codes_pkey ON omni_testmigrationfidelity.fid_m.codes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX codes_pkey ON fid_m.codes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_email_idx
: string
| CREATE INDEX customers_email_idx ON omni_testmigrationfidelity.fid_m.customers USING btree (email ASC)
: string
| CREATE INDEX customers_email_idx ON fid_m.customers (email ASC)
: null
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_nick_idx
: string
| CREATE INDEX customers_nick_idx ON omni_testmigrationfidelity.fid_m.customers USING btree (nick ASC)
: string
| CREATE INDEX customers_nick_idx ON fid_m.customers (nick ASC)
: null
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_pkey
: string
| CREATE UNIQUE INDEX customers_pkey ON omni_testmigrationfidelity.fid_m.customers USING btree (id ASC)
: string
| CREATE UNIQUE INDEX customers_pkey ON fid_m.customers (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| gone
: string
| gone_pkey
: string
| CREATE UNIQUE INDEX gone_pkey ON omni_testmigrationfidelity.fid_m.gone USING btree (id ASC)
: string
| CREATE UNIQUE INDEX gone_pkey ON fid_m.gone (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| gone_owner
: string
| gone_owner_pkey
: string
| CREATE UNIQUE INDEX gone_owner_pkey ON omni_testmigrationfidelity.fid_m.gone_owner USING btree (id ASC)
: string
| CREATE UNIQUE INDEX gone_owner_pkey ON fid_m.gone_owner (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| orders
: string
| orders_pkey
: string
| CREATE UNIQUE INDEX orders_pkey ON omni_testmigrationfidelity.fid_m.orders USING btree (id ASC)
: string
| CREATE UNIQUE INDEX orders_pkey ON fid_m.orders (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| owners
: string
| owners_pkey
: string
| CREATE UNIQUE INDEX owners_pkey ON omni_testmigrationfidelity.fid_m.owners USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owners_pkey ON fid_m.owners (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| paints
: string
| paints_pkey
: string
| CREATE UNIQUE INDEX paints_pkey ON omni_testmigrationfidelity.fid_m.paints USING btree (id ASC)
: string
| CREATE UNIQUE INDEX paints_pkey ON fid_m.paints (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| parent2
: string
| parent2_pkey
: string
| CREATE UNIQUE INDEX parent2_pkey ON omni_testmigrationfidelity.fid_m.parent2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parent2_pkey ON fid_m.parent2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| prices
: string
| prices_pkey
: string
| CREATE UNIQUE INDEX prices_pkey ON omni_testmigrationfidelity.fid_m.prices USING btree (id ASC)
: string
| CREATE UNIQUE INDEX prices_pkey ON fid_m.prices (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| rekey
: string
| rekey_pkey
: string
| CREATE UNIQUE INDEX rekey_pkey ON omni_testmigrationfidelity.fid_m.rekey USING btree (id ASC)
: string
| CREATE UNIQUE INDEX rekey_pkey ON fid_m.rekey (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| rekey2
: string
| rekey2_pkey
: string
| CREATE UNIQUE INDEX rekey2_pkey ON omni_testmigrationfidelity.fid_m.rekey2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX rekey2_pkey ON fid_m.rekey2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| seqkey
: string
| seqkey_pkey
: string
| CREATE UNIQUE INDEX seqkey_pkey ON omni_testmigrationfidelity.fid_m.seqkey USING btree (id ASC)
: string
| CREATE UNIQUE INDEX seqkey_pkey ON fid_m.seqkey (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| stt
: string
| stt_pkey
: string
| CREATE UNIQUE INDEX stt_pkey ON omni_testmigrationfidelity.fid_m.stt USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stt_pkey ON fid_m.stt (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testmigrationfidelity.fid_m.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON fid_m.tickets (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| uses
: string
| uses_pkey
: string
| CREATE UNIQUE INDEX uses_pkey ON omni_testmigrationfidelity.fid_m.uses USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_pkey ON fid_m.uses (id ASC)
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
| fid_m
: string
| amounts
: string
| table
: string
| CREATE TABLE fid_m.amounts (
| 	id INT8 NOT NULL,
| 	amount DECIMAL NULL,
| 	CONSTRAINT amounts_pkey PRIMARY KEY (id ASC),
| 	INDEX amounts_amount_idx (amount ASC)
| )
< row
: string
| fid_m
: string
| cached_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_m.cached_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 4
< row
: string
| fid_m
: string
| calc
: string
| table
: string
| CREATE TABLE fid_m.calc (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL AS (a + 1:::INT8) STORED,
| 	CONSTRAINT calc_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| child2
: string
| table
: string
| CREATE TABLE fid_m.child2 (
| 	id INT8 NOT NULL,
| 	pid INT8 NULL,
| 	CONSTRAINT child2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| codes
: string
| table
: string
| CREATE TABLE fid_m.codes (
| 	id INT8 NOT NULL,
| 	code STRING NOT NULL,
| 	label STRING NULL,
| 	CONSTRAINT codes_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX codes_code_key (code ASC)
| )
< row
: string
| fid_m
: string
| customers
: string
| table
: string
| CREATE TABLE fid_m.customers (
| 	id INT8 NOT NULL,
| 	email STRING NOT NULL,
| 	nick STRING NULL,
| 	age INT4 NULL DEFAULT 0:::INT8,
| 	legacy STRING NULL,
| 	CONSTRAINT customers_pkey PRIMARY KEY (id ASC),
| 	INDEX customers_nick_idx (nick ASC),
| 	INDEX customers_email_idx (email ASC),
| 	CONSTRAINT customers_age_check CHECK (age >= 0:::INT8)
| );
| COMMENT ON TABLE fid_m.customers IS 'old';
| COMMENT ON COLUMN fid_m.customers.legacy IS 'going'
< row
: string
| fid_m
: string
| gone
: string
| table
: string
| CREATE TABLE fid_m.gone (
| 	id INT8 NOT NULL,
| 	customer_id INT8 NULL,
| 	CONSTRAINT gone_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| gone_owner
: string
| table
: string
| CREATE TABLE fid_m.gone_owner (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	CONSTRAINT gone_owner_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| orders
: string
| table
: string
| CREATE TABLE fid_m.orders (
| 	id INT8 NOT NULL,
| 	customer_id INT8 NULL,
| 	status fid_m.status NULL DEFAULT 'new':::fid_m.status,
| 	CONSTRAINT orders_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| owners
: string
| table
: string
| CREATE TABLE fid_m.owners (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	CONSTRAINT owners_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| paints
: string
| table
: string
| CREATE TABLE fid_m.paints (
| 	id INT8 NOT NULL,
| 	shade fid_m.shade NULL,
| 	CONSTRAINT paints_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| parent2
: string
| table
: string
| CREATE TABLE fid_m.parent2 (
| 	id INT8 NOT NULL,
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT parent2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| prices
: string
| table
: string
| CREATE TABLE fid_m.prices (
| 	id INT8 NOT NULL,
| 	price DECIMAL NULL,
| 	CONSTRAINT prices_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT prices_price_check CHECK (price > 0:::DECIMAL)
| );
| COMMENT ON CONSTRAINT prices_price_check ON fid_m.prices IS 'positive'
< row
: string
| fid_m
: string
| rekey
: string
| table
: string
| CREATE TABLE fid_m.rekey (
| 	id INT8 NOT NULL,
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT rekey_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| rekey2
: string
| table
: string
| CREATE TABLE fid_m.rekey2 (
| 	id INT8 NOT NULL,
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT rekey2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| reset_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_m.reset_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 4
< row
: string
| fid_m
: string
| seqkey
: string
| table
: string
| CREATE TABLE fid_m.seqkey (
| 	id INT8 NOT NULL DEFAULT nextval('fid_m.sk_seq'::REGCLASS),
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT seqkey_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| stt
: string
| table
: string
| CREATE TABLE fid_m.stt (
| 	id INT8 NOT NULL,
| 	s fid_m.st NULL DEFAULT 'old':::fid_m.st,
| 	CONSTRAINT stt_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| tickets
: string
| table
: string
| CREATE TABLE fid_m.tickets (
| 	id INT8 NOT NULL,
| 	n INT8 NULL DEFAULT nextval('fid_m.ticket_seq'::REGCLASS),
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| uses
: string
| table
: string
| CREATE TABLE fid_m.uses (
| 	id INT8 NOT NULL,
| 	code STRING NULL,
| 	CONSTRAINT uses_pkey PRIMARY KEY (id ASC)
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
| fid_m
: string
| customers
: string
| customers_age_check
: string
| CHECK ((age >= 0))
: bool true
: null
< row
: string
| fid_m
: string
| prices
: string
| prices_price_check
: string
| CHECK ((price > 0))
: bool true
: string
| positive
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
| fid_m
: string
| child2
: string
| child2_pid_fkey
: string
| fid_m
: string
| parent2
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (pid) REFERENCES fid_m.parent2(id)
: bool false
: null
< row
: string
| fid_m
: string
| gone
: string
| gone_customer_id_fkey
: string
| fid_m
: string
| customers
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_m.customers(id)
: bool false
: null
< row
: string
| fid_m
: string
| orders
: string
| orders_customer_id_fkey
: string
| fid_m
: string
| customers
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_m.customers(id)
: bool false
: null
< row
: string
| fid_m
: string
| uses
: string
| uses_code_fkey
: string
| fid_m
: string
| codes
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (code) REFERENCES fid_m.codes(code)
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
| fid_m
: string
| amounts
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| calc
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| child2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| codes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| customers
: int64 0
: string
| old
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| gone
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| gone_owner
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| orders
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| owners
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| paints
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| parent2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| prices
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| rekey
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| rekey2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| seqkey
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| stt
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| tickets
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| uses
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
| fid_m
: string
| price_text
: string
| price_text()
: string
| CREATE FUNCTION fid_m.price_text()
| 	RETURNS STRING
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(price)::STRING FROM omni_testmigrationfidelity.fid_m.prices;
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
| fid_m
: string
| cached_seq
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
| fid_m
: string
| gone_owner_seq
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
| gone_owner
: string
| n
< row
: string
| fid_m
: string
| ids
: string
| INT8
: string
| 10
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
| fid_m
: string
| owned_seq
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
| owners
: string
| a
< row
: string
| fid_m
: string
| reset_seq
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
| fid_m
: string
| sk_seq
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
| fid_m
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
| fid_gone
: string
| kind
: string
| x
: null
: bool false
< row
: string
| fid_m
: string
| Mood
: string
| ok
: null
: bool false
< row
: string
| fid_m
: string
| level
: string
| high
: null
: bool false
< row
: string
| fid_m
: string
| shade
: string
| light
: null
: bool false
< row
: string
| fid_m
: string
| shade
: string
| dark
: null
: bool false
< row
: string
| fid_m
: string
| st
: string
| old
: null
: bool false
< row
: string
| fid_m
: string
| st
: string
| new
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| new
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| done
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
> exec
| ALTER SEQUENCE "fid_m"."owned_seq" OWNED BY NONE;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."seqkey" ALTER COLUMN "id" DROP DEFAULT;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."tickets" ALTER COLUMN "n" DROP DEFAULT;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."child2" DROP CONSTRAINT "child2_pid_fkey";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."gone" DROP CONSTRAINT "gone_customer_id_fkey";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."orders" DROP CONSTRAINT "orders_customer_id_fkey";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."uses" DROP CONSTRAINT "uses_code_fkey";
< ok 0 -
> exec
| DROP INDEX "fid_m"."amounts"@"amounts_amount_idx";
< ok 0 -
> exec
| DROP INDEX "fid_m"."codes"@"codes_code_key" CASCADE;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" DROP CONSTRAINT "customers_age_check";
< ok 0 -
> exec
| DROP INDEX "fid_m"."customers"@"customers_email_idx";
< ok 0 -
> exec
| DROP INDEX "fid_m"."customers"@"customers_nick_idx";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."prices" DROP CONSTRAINT "prices_price_check";
< ok 0 -
> exec
| DROP FUNCTION "fid_m"."price_text"();
< ok 0 -
> exec
| DROP TABLE "fid_m"."gone";
< ok 0 -
> exec
| DROP TABLE "fid_m"."gone_owner";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."calc" DROP COLUMN "b";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."calc" DROP COLUMN "a";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" DROP COLUMN "legacy";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."owners" DROP COLUMN "a";
< ok 0 -
> exec
| DROP SEQUENCE IF EXISTS "fid_m"."gone_owner_seq";
< ok 0 -
> exec
| DROP SEQUENCE IF EXISTS "fid_m"."sk_seq";
< ok 0 -
> exec
| DROP SEQUENCE IF EXISTS "fid_m"."ticket_seq";
< ok 0 -
> exec
| CREATE SCHEMA "fid_new";
< ok 0 -
> exec
| ALTER TYPE "fid_m"."level" ADD VALUE 'low' BEFORE 'high';
< ok 0 -
> exec
| ALTER TYPE "fid_m"."level" ADD VALUE 'mid' AFTER 'low';
< ok 0 -
> exec
| ALTER TYPE "fid_m"."status" ADD VALUE 'paid' AFTER 'new';
< ok 0 -
> exec
| ALTER TYPE "fid_m"."status" ADD VALUE 'void' AFTER 'done';
< ok 0 -
> exec
| ALTER SEQUENCE "fid_m"."cached_seq" CACHE 8;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_m"."ids" INCREMENT BY 2 CACHE 4;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_m"."reset_seq" CACHE 1;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."amounts" ALTER COLUMN "amount" SET DATA TYPE text;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ALTER COLUMN "email" DROP NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ALTER COLUMN "nick" SET NOT VISIBLE;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ALTER COLUMN "age" SET DATA TYPE bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ALTER COLUMN "age" SET DEFAULT 18;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ALTER COLUMN "age" SET NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ADD COLUMN "joined" timestamp with time zone DEFAULT now();
< ok 0 -
> exec
| ALTER TABLE "fid_m"."orders" ALTER COLUMN "status" SET DEFAULT 'paid';
< ok 0 -
> exec
| ALTER TABLE "fid_m"."orders" ADD COLUMN "line" bigint DEFAULT 1 NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."orders" DROP CONSTRAINT "orders_pkey", ADD CONSTRAINT "orders_pkey" PRIMARY KEY (id ASC, line ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_m"."paints" ALTER COLUMN "shade" SET DATA TYPE text;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."parent2" DROP CONSTRAINT "parent2_pkey", ADD CONSTRAINT "parent2_pkey" PRIMARY KEY (replacement ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_m"."prices" ALTER COLUMN "price" SET DATA TYPE double precision;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."rekey" DROP CONSTRAINT "rekey_pkey", ADD CONSTRAINT "rekey_pkey" PRIMARY KEY (replacement ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_m"."rekey" DROP COLUMN "id";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."rekey2" DROP CONSTRAINT "rekey2_pkey", ADD CONSTRAINT "rekey2_pkey" PRIMARY KEY (replacement ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_m"."rekey2" ALTER COLUMN "id" DROP NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."seqkey" DROP CONSTRAINT "seqkey_pkey", ADD CONSTRAINT "seqkey_pkey" PRIMARY KEY (replacement ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_m"."seqkey" DROP COLUMN "id";
< ok 0 -
> exec
| ALTER TABLE "fid_m"."stt" ALTER COLUMN "s" SET DEFAULT 'new';
< ok 0 -
> exec
| CREATE TABLE "fid_m"."moods" (
|     "id" bigint NOT NULL,
|     "m" "fid_m"."Mood" DEFAULT 'ok',
|     CONSTRAINT "moods_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE FUNCTION fid_m.price_text()
| 	RETURNS STRING
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT max(price)::STRING FROM fid_m.prices;
| $$;
< ok 0 -
> exec
| CREATE TABLE "fid_new"."audit" (
|     "at" timestamp with time zone,
|     "customer_id" bigint,
|     "id" bigint DEFAULT nextval('fid_m.ids'::REGCLASS)
| );
< ok 0 -
> exec
| DROP TYPE "fid_m"."shade";
< ok 0 -
> exec
| DROP TYPE "fid_gone"."kind";
< ok 0 -
> exec
| ALTER TYPE "fid_m"."st" DROP VALUE 'old';
< ok 0 -
> exec
| DROP SCHEMA "fid_gone";
< ok 0 -
> exec
| ALTER SEQUENCE "fid_m"."owned_seq" OWNED BY "fid_m"."owners"."b";
< ok 0 -
> exec
| CREATE INDEX amounts_amount_idx ON fid_m.amounts (amount ASC);
< ok 0 -
> exec
| CREATE UNIQUE INDEX codes_code_key ON fid_m.codes (code ASC) STORING (label);
< ok 0 -
> exec
| CREATE UNIQUE INDEX customers_joined_key ON fid_m.customers (joined ASC) STORING (email);
< ok 0 -
> exec
| CREATE INDEX customers_nick_idx ON fid_m.customers (nick DESC);
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ADD CONSTRAINT "customers_age_check" CHECK ((age >= 18));
< ok 0 -
> exec
| ALTER TABLE "fid_m"."customers" ADD CONSTRAINT "customers_email_check" CHECK ((email != ''::STRING));
< ok 0 -
> exec
| CREATE UNIQUE INDEX parent2_id_key ON fid_m.parent2 (id ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_m"."prices" ADD CONSTRAINT "prices_price_check" CHECK ((price > 0.0));
< ok 0 -
> exec
| ALTER TABLE "fid_m"."child2"
|     ADD CONSTRAINT "child2_pid_fkey" FOREIGN KEY ("pid")
|     REFERENCES "fid_m"."parent2" ("id");
< ok 0 -
> exec
| ALTER TABLE "fid_m"."orders"
|     ADD CONSTRAINT "orders_customer_fk" FOREIGN KEY ("customer_id")
|     REFERENCES "fid_m"."customers" ("id")
|     ON DELETE CASCADE;
< ok 0 -
> exec
| ALTER TABLE "fid_m"."uses"
|     ADD CONSTRAINT "uses_code_fkey" FOREIGN KEY ("code")
|     REFERENCES "fid_m"."codes" ("code");
< ok 0 -
> exec
| ALTER TABLE "fid_new"."audit"
|     ADD CONSTRAINT "audit_customer_id_fkey" FOREIGN KEY ("customer_id")
|     REFERENCES "fid_m"."customers" ("id");
< ok 0 -
> exec
| COMMENT ON SCHEMA "fid_m" IS 'migrated';
< ok 0 -
> exec
| COMMENT ON INDEX "fid_m"."customers"@"customers_joined_key" IS 'joins';
< ok 0 -
> exec
| COMMENT ON TABLE "fid_m"."customers" IS 'new';
< ok 0 -
> exec
| COMMENT ON COLUMN "fid_m"."customers"."email" IS 'login';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "prices_price_check" ON "fid_m"."prices" IS 'positive';
< ok 0 -
> exec
| COMMENT ON TABLE "fid_new"."audit" IS 'first;
|
| second';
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
| omni_testmigrationfidelity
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
| fid_m
: string
| migrated
< row
: string
| fid_new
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
| fid_m
: string
| amounts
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
| fid_m
: string
| amounts
: string
| amount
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
| fid_m
: string
| calc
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
| fid_m
: string
| child2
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
| fid_m
: string
| child2
: string
| pid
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
| fid_m
: string
| codes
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
| fid_m
: string
| codes
: string
| code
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
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| codes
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
| fid_m
: string
| customers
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
| fid_m
: string
| customers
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
| fid_m
: string
| customers
: string
| nick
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
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| customers
: string
| age
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| 18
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
| fid_m
: string
| customers
: string
| joined
: string
| timestamp with time zone
: null
: null
: null
: int64 6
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
| fid_m
: string
| moods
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
| fid_m
: string
| moods
: string
| m
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'ok'
: string
| YES
: null
: string
| fid_m
: string
| Mood
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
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
| fid_m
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
| fid_m
: string
| orders
: string
| status
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| 'paid'
: string
| YES
: null
: string
| fid_m
: string
| status
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
: string
| orders
: string
| line
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| 1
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
| fid_m
: string
| owners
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
| fid_m
: string
| owners
: string
| b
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
| fid_m
: string
| paints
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
| fid_m
: string
| paints
: string
| shade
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
| fid_m
: string
| parent2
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
| fid_m
: string
| parent2
: string
| replacement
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
| fid_m
: string
| prices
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
| fid_m
: string
| prices
: string
| price
: string
| double precision
: null
: int64 53
: null
: int64 2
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
| fid_m
: string
| rekey
: string
| replacement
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
| fid_m
: string
| rekey2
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
| fid_m
: string
| rekey2
: string
| replacement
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
| fid_m
: string
| seqkey
: string
| replacement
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
| fid_m
: string
| stt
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
| fid_m
: string
| stt
: string
| s
: string
| USER-DEFINED
: null
: null
: null
: int64 2
: string
| 'new'
: string
| YES
: null
: string
| fid_m
: string
| st
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_m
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
| fid_m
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
< row
: string
| fid_m
: string
| uses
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
| fid_m
: string
| uses
: string
| code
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
| fid_new
: string
| audit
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
| fid_new
: string
| audit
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
| fid_new
: string
| audit
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_m.ids'::REGCLASS)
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
| fid_new
: string
| audit
: string
| rowid
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_m
: string
| amounts
: string
| amounts_amount_idx
: string
| CREATE INDEX amounts_amount_idx ON omni_testmigrationfidelity.fid_m.amounts USING btree (amount ASC)
: string
| CREATE INDEX amounts_amount_idx ON fid_m.amounts (amount ASC)
: null
: null
< row
: string
| fid_m
: string
| amounts
: string
| amounts_pkey
: string
| CREATE UNIQUE INDEX amounts_pkey ON omni_testmigrationfidelity.fid_m.amounts USING btree (id ASC)
: string
| CREATE UNIQUE INDEX amounts_pkey ON fid_m.amounts (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| calc
: string
| calc_pkey
: string
| CREATE UNIQUE INDEX calc_pkey ON omni_testmigrationfidelity.fid_m.calc USING btree (id ASC)
: string
| CREATE UNIQUE INDEX calc_pkey ON fid_m.calc (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| child2
: string
| child2_pkey
: string
| CREATE UNIQUE INDEX child2_pkey ON omni_testmigrationfidelity.fid_m.child2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child2_pkey ON fid_m.child2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| codes
: string
| codes_code_key
: string
| CREATE UNIQUE INDEX codes_code_key ON omni_testmigrationfidelity.fid_m.codes USING btree (code ASC) STORING (label)
: string
| CREATE UNIQUE INDEX codes_code_key ON fid_m.codes (code ASC) STORING (label)
: null
: null
< row
: string
| fid_m
: string
| codes
: string
| codes_pkey
: string
| CREATE UNIQUE INDEX codes_pkey ON omni_testmigrationfidelity.fid_m.codes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX codes_pkey ON fid_m.codes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_joined_key
: string
| CREATE UNIQUE INDEX customers_joined_key ON omni_testmigrationfidelity.fid_m.customers USING btree (joined ASC) STORING (email)
: string
| CREATE UNIQUE INDEX customers_joined_key ON fid_m.customers (joined ASC) STORING (email)
: null
: string
| joins
< row
: string
| fid_m
: string
| customers
: string
| customers_nick_idx
: string
| CREATE INDEX customers_nick_idx ON omni_testmigrationfidelity.fid_m.customers USING btree (nick DESC)
: string
| CREATE INDEX customers_nick_idx ON fid_m.customers (nick DESC)
: null
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_pkey
: string
| CREATE UNIQUE INDEX customers_pkey ON omni_testmigrationfidelity.fid_m.customers USING btree (id ASC)
: string
| CREATE UNIQUE INDEX customers_pkey ON fid_m.customers (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| moods
: string
| moods_pkey
: string
| CREATE UNIQUE INDEX moods_pkey ON omni_testmigrationfidelity.fid_m.moods USING btree (id ASC)
: string
| CREATE UNIQUE INDEX moods_pkey ON fid_m.moods (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| orders
: string
| orders_pkey
: string
| CREATE UNIQUE INDEX orders_pkey ON omni_testmigrationfidelity.fid_m.orders USING btree (id ASC, line ASC)
: string
| CREATE UNIQUE INDEX orders_pkey ON fid_m.orders (id ASC, line ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| owners
: string
| owners_pkey
: string
| CREATE UNIQUE INDEX owners_pkey ON omni_testmigrationfidelity.fid_m.owners USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owners_pkey ON fid_m.owners (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| paints
: string
| paints_pkey
: string
| CREATE UNIQUE INDEX paints_pkey ON omni_testmigrationfidelity.fid_m.paints USING btree (id ASC)
: string
| CREATE UNIQUE INDEX paints_pkey ON fid_m.paints (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| parent2
: string
| parent2_id_key
: string
| CREATE UNIQUE INDEX parent2_id_key ON omni_testmigrationfidelity.fid_m.parent2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parent2_id_key ON fid_m.parent2 (id ASC)
: null
: null
< row
: string
| fid_m
: string
| parent2
: string
| parent2_pkey
: string
| CREATE UNIQUE INDEX parent2_pkey ON omni_testmigrationfidelity.fid_m.parent2 USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX parent2_pkey ON fid_m.parent2 (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| prices
: string
| prices_pkey
: string
| CREATE UNIQUE INDEX prices_pkey ON omni_testmigrationfidelity.fid_m.prices USING btree (id ASC)
: string
| CREATE UNIQUE INDEX prices_pkey ON fid_m.prices (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| rekey
: string
| rekey_pkey
: string
| CREATE UNIQUE INDEX rekey_pkey ON omni_testmigrationfidelity.fid_m.rekey USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX rekey_pkey ON fid_m.rekey (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| rekey2
: string
| rekey2_pkey
: string
| CREATE UNIQUE INDEX rekey2_pkey ON omni_testmigrationfidelity.fid_m.rekey2 USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX rekey2_pkey ON fid_m.rekey2 (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| seqkey
: string
| seqkey_pkey
: string
| CREATE UNIQUE INDEX seqkey_pkey ON omni_testmigrationfidelity.fid_m.seqkey USING btree (replacement ASC)
: string
| CREATE UNIQUE INDEX seqkey_pkey ON fid_m.seqkey (replacement ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| stt
: string
| stt_pkey
: string
| CREATE UNIQUE INDEX stt_pkey ON omni_testmigrationfidelity.fid_m.stt USING btree (id ASC)
: string
| CREATE UNIQUE INDEX stt_pkey ON fid_m.stt (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testmigrationfidelity.fid_m.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON fid_m.tickets (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_m
: string
| uses
: string
| uses_pkey
: string
| CREATE UNIQUE INDEX uses_pkey ON omni_testmigrationfidelity.fid_m.uses USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_pkey ON fid_m.uses (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_new
: string
| audit
: string
| audit_pkey
: string
| CREATE UNIQUE INDEX audit_pkey ON omni_testmigrationfidelity.fid_new.audit USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX audit_pkey ON fid_new.audit (rowid ASC)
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
| fid_m
: string
| amounts
: string
| table
: string
| CREATE TABLE fid_m.amounts (
| 	id INT8 NOT NULL,
| 	amount STRING NULL,
| 	CONSTRAINT amounts_pkey PRIMARY KEY (id ASC),
| 	INDEX amounts_amount_idx (amount ASC)
| )
< row
: string
| fid_m
: string
| cached_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_m.cached_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 8
< row
: string
| fid_m
: string
| calc
: string
| table
: string
| CREATE TABLE fid_m.calc (
| 	id INT8 NOT NULL,
| 	CONSTRAINT calc_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| child2
: string
| table
: string
| CREATE TABLE fid_m.child2 (
| 	id INT8 NOT NULL,
| 	pid INT8 NULL,
| 	CONSTRAINT child2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| codes
: string
| table
: string
| CREATE TABLE fid_m.codes (
| 	id INT8 NOT NULL,
| 	code STRING NOT NULL,
| 	label STRING NULL,
| 	CONSTRAINT codes_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX codes_code_key (code ASC) STORING (label)
| )
< row
: string
| fid_m
: string
| customers
: string
| table
: string
| CREATE TABLE fid_m.customers (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	nick STRING NOT VISIBLE NULL,
| 	age INT8 NOT NULL DEFAULT 18:::INT8,
| 	joined TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ,
| 	CONSTRAINT customers_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX customers_joined_key (joined ASC) STORING (email),
| 	INDEX customers_nick_idx (nick DESC),
| 	CONSTRAINT customers_age_check CHECK (age >= 18:::INT8),
| 	CONSTRAINT customers_email_check CHECK (email != '':::STRING)
| );
| COMMENT ON TABLE fid_m.customers IS 'new';
| COMMENT ON COLUMN fid_m.customers.email IS 'login';
| COMMENT ON INDEX fid_m.customers@customers_joined_key IS 'joins'
< row
: string
| fid_m
: string
| ids
: string
| sequence
: string
| CREATE SEQUENCE fid_m.ids MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 2 START 10 CACHE 4
< row
: string
| fid_m
: string
| moods
: string
| table
: string
| CREATE TABLE fid_m.moods (
| 	id INT8 NOT NULL,
| 	m fid_m."Mood" NULL DEFAULT 'ok':::fid_m."Mood",
| 	CONSTRAINT moods_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| orders
: string
| table
: string
| CREATE TABLE fid_m.orders (
| 	id INT8 NOT NULL,
| 	customer_id INT8 NULL,
| 	status fid_m.status NULL DEFAULT 'paid':::fid_m.status,
| 	line INT8 NOT NULL DEFAULT 1:::INT8,
| 	CONSTRAINT orders_pkey PRIMARY KEY (id ASC, line ASC)
| )
< row
: string
| fid_m
: string
| owners
: string
| table
: string
| CREATE TABLE fid_m.owners (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	CONSTRAINT owners_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| paints
: string
| table
: string
| CREATE TABLE fid_m.paints (
| 	id INT8 NOT NULL,
| 	shade STRING NULL,
| 	CONSTRAINT paints_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| parent2
: string
| table
: string
| CREATE TABLE fid_m.parent2 (
| 	id INT8 NOT NULL,
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT parent2_pkey PRIMARY KEY (replacement ASC),
| 	UNIQUE INDEX parent2_id_key (id ASC)
| )
< row
: string
| fid_m
: string
| prices
: string
| table
: string
| CREATE TABLE fid_m.prices (
| 	id INT8 NOT NULL,
| 	price FLOAT8 NULL,
| 	CONSTRAINT prices_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT prices_price_check CHECK (price > 0.0:::FLOAT8)
| );
| COMMENT ON CONSTRAINT prices_price_check ON fid_m.prices IS 'positive'
< row
: string
| fid_m
: string
| rekey
: string
| table
: string
| CREATE TABLE fid_m.rekey (
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT rekey_pkey PRIMARY KEY (replacement ASC)
| )
< row
: string
| fid_m
: string
| rekey2
: string
| table
: string
| CREATE TABLE fid_m.rekey2 (
| 	id INT8 NULL,
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT rekey2_pkey PRIMARY KEY (replacement ASC)
| )
< row
: string
| fid_m
: string
| seqkey
: string
| table
: string
| CREATE TABLE fid_m.seqkey (
| 	replacement INT8 NOT NULL,
| 	CONSTRAINT seqkey_pkey PRIMARY KEY (replacement ASC)
| )
< row
: string
| fid_m
: string
| stt
: string
| table
: string
| CREATE TABLE fid_m.stt (
| 	id INT8 NOT NULL,
| 	s fid_m.st NULL DEFAULT 'new':::fid_m.st,
| 	CONSTRAINT stt_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| tickets
: string
| table
: string
| CREATE TABLE fid_m.tickets (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_m
: string
| uses
: string
| table
: string
| CREATE TABLE fid_m.uses (
| 	id INT8 NOT NULL,
| 	code STRING NULL,
| 	CONSTRAINT uses_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_new
: string
| audit
: string
| table
: string
| CREATE TABLE fid_new.audit (
| 	at TIMESTAMPTZ NULL,
| 	customer_id INT8 NULL,
| 	id INT8 NULL DEFAULT nextval('fid_m.ids'::REGCLASS),
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT audit_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON TABLE fid_new.audit IS e'first;\n\nsecond'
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
| fid_m
: string
| customers
: string
| customers_age_check
: string
| CHECK ((age >= 18))
: bool true
: null
< row
: string
| fid_m
: string
| customers
: string
| customers_email_check
: string
| CHECK ((email != ''::STRING))
: bool true
: null
< row
: string
| fid_m
: string
| prices
: string
| prices_price_check
: string
| CHECK ((price > 0.0))
: bool true
: string
| positive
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
| fid_m
: string
| child2
: string
| child2_pid_fkey
: string
| fid_m
: string
| parent2
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (pid) REFERENCES fid_m.parent2(id)
: bool false
: null
< row
: string
| fid_m
: string
| orders
: string
| orders_customer_fk
: string
| fid_m
: string
| customers
: string
| c
: string
| a
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_m.customers(id) ON DELETE CASCADE
: bool false
: null
< row
: string
| fid_m
: string
| uses
: string
| uses_code_fkey
: string
| fid_m
: string
| codes
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (code) REFERENCES fid_m.codes(code)
: bool false
: null
< row
: string
| fid_new
: string
| audit
: string
| audit_customer_id_fkey
: string
| fid_m
: string
| customers
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_m.customers(id)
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
| fid_m
: string
| amounts
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| calc
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| child2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| codes
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| customers
: int64 0
: string
| new
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| moods
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| orders
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| owners
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| paints
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| parent2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| prices
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| rekey
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| rekey2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| seqkey
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| stt
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| tickets
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_m
: string
| uses
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_new
: string
| audit
: int64 0
: string
| first;
|
| second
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
| fid_m
: string
| price_text
: string
| price_text()
: string
| CREATE FUNCTION fid_m.price_text()
| 	RETURNS STRING
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(price)::STRING FROM omni_testmigrationfidelity.fid_m.prices;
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
| fid_m
: string
| cached_seq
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
| fid_m
: string
| ids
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
| fid_m
: string
| owned_seq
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
| owners
: string
| b
< row
: string
| fid_m
: string
| reset_seq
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
| fid_m
: string
| Mood
: string
| ok
: null
: bool false
< row
: string
| fid_m
: string
| level
: string
| low
: null
: bool false
< row
: string
| fid_m
: string
| level
: string
| mid
: null
: bool false
< row
: string
| fid_m
: string
| level
: string
| high
: null
: bool false
< row
: string
| fid_m
: string
| st
: string
| new
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| new
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| paid
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| done
: null
: bool false
< row
: string
| fid_m
: string
| status
: string
| void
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
> exec
| DROP SCHEMA IF EXISTS "fid_m" CASCADE;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "fid_new" CASCADE;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "fid_m" CASCADE;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "fid_new" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_v;
< ok 0 -
> exec
| CREATE TABLE fid_v.items (id INT8 PRIMARY KEY, name STRING, price DECIMAL(10, 2), bonus INT8);
< ok 0 -
> exec
| CREATE VIEW fid_v.priced AS SELECT id, name FROM fid_v.items WHERE price > 1;
< ok 0 -
> exec
| CREATE VIEW fid_v.priced_names AS SELECT name FROM fid_v.priced;
< ok 0 -
> exec
| CREATE VIEW fid_v.unchanged AS SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_v.totals AS SELECT name, sum(price) AS total FROM fid_v.items GROUP BY name;
< ok 0 -
> exec
| CREATE INDEX totals_total_idx ON fid_v.totals (total);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.add(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT a + b + 0 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_items() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.priced $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.touch() RETURNS INT8 LANGUAGE PLPGSQL AS $$ BEGIN RETURN (SELECT count(*) FROM fid_v.items); END $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.bonus() RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT 5 $$;
< ok 0 -
> exec
| ALTER TABLE fid_v.items ALTER COLUMN bonus SET DEFAULT fid_v.bonus();
< ok 0 -
> exec
| CREATE TABLE fid_v.tagged (id INT8 PRIMARY KEY, v INT8);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_old() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.items $$;
< ok 0 -
> exec
| CREATE VIEW fid_v.named (other) AS SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE TABLE fid_v.keep (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.callee() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 2 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.callee() $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_old_caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.count_old() $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.ab (id INT8 PRIMARY KEY, b INT8);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.read_ab() RETURNS INT8 LANGUAGE SQL AS $$ SELECT max(b) FROM fid_v.ab $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.xa() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 7 $$;
< ok 0 -
> exec
| ALTER TABLE fid_v.ab ADD COLUMN x INT8;
< ok 0 -
> exec
| ALTER TABLE fid_v.ab ALTER COLUMN x SET DEFAULT fid_v.xa();
< ok 0 -
> exec
| CREATE FUNCTION fid_v.xb() RETURNS INT8 LANGUAGE SQL AS $$ SELECT max(x) FROM fid_v.ab $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.rt() RETURNS STRING LANGUAGE SQL AS $$ SELECT 'x' $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.pab (id INT8 PRIMARY KEY, b INT8);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.seven() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 7 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.eight() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 8 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.nine() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 10 $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.grow (id INT8 PRIMARY KEY, s INT8 DEFAULT fid_v.seven(), e INT8 NOT NULL DEFAULT fid_v.eight(), z INT8 NOT NULL DEFAULT fid_v.nine());
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_v.grown AS SELECT id, s FROM fid_v.grow;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.next_id() RETURNS INT8 LANGUAGE SQL VOLATILE AS $$ SELECT unique_rowid() $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.keyed (id INT8 NOT NULL, n INT8 NOT NULL DEFAULT fid_v.next_id(), CONSTRAINT keyed_pkey PRIMARY KEY (n));
< ok 0 -
> exec
| CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT 0) RETURNS INT8 LANGUAGE SQL AS $$ SELECT n $$;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_v.m_named (after_name) AS SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.pf() RETURNS INT8 LANGUAGE SQL AS $$ SELECT COALESCE(max(b), 0) FROM fid_v.pab $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.puse (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.pf(), CONSTRAINT puse_v_check CHECK (v >= fid_v.pf() - 1000));
< ok 0 -
> exec
| ALTER TABLE fid_v.items ADD COLUMN doubled DECIMAL AS (price * 2) VIRTUAL;
< ok 0 -
> exec
| CREATE TABLE fid_v.scored (id INT8 PRIMARY KEY, score INT8 DEFAULT fid_v.add(1, 2));
< ok 0 -
> exec
| CREATE VIEW fid_v.cheap AS SELECT p.id FROM fid_v.priced AS p JOIN fid_v.items AS i ON i.id = p.id;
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
| omni_testmigrationfidelity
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
| fid_v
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
| fid_v
: string
| ab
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
| fid_v
: string
| ab
: string
| b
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
| fid_v
: string
| ab
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| fid_v.xa()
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
| fid_v
: string
| cheap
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
| fid_v
: string
| grow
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
| fid_v
: string
| grow
: string
| s
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.seven()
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
| fid_v
: string
| grow
: string
| e
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| fid_v.eight()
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
| fid_v
: string
| grow
: string
| z
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| fid_v.nine()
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
| fid_v
: string
| grown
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
| fid_v
: string
| grown
: string
| s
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
| fid_v
: string
| grown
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
| fid_v
: string
| items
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
| fid_v
: string
| items
: string
| name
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
| fid_v
: string
| items
: string
| price
: string
| numeric
: null
: int64 10
: int64 2
: int64 3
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
| fid_v
: string
| items
: string
| bonus
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| fid_v.bonus()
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
| fid_v
: string
| items
: string
| doubled
: string
| numeric
: null
: null
: null
: int64 5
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
| price * 2
: string
| v
: string
|
< row
: string
| fid_v
: string
| keep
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
| fid_v
: string
| keyed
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
| fid_v
: string
| keyed
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.next_id()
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
| fid_v
: string
| m_named
: string
| after_name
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
| fid_v
: string
| m_named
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
| fid_v
: string
| named
: string
| other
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
| fid_v
: string
| pab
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
| fid_v
: string
| pab
: string
| b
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
| fid_v
: string
| priced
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
| fid_v
: string
| priced
: string
| name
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
| fid_v
: string
| priced_names
: string
| name
: string
| text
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
| fid_v
: string
| puse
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
| fid_v
: string
| puse
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.pf()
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
| fid_v
: string
| scored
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
| fid_v
: string
| scored
: string
| score
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.add(1, 2)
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
| fid_v
: string
| tagged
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
| fid_v
: string
| tagged
: string
| v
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
| fid_v
: string
| totals
: string
| name
: string
| text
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
| fid_v
: string
| totals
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
| fid_v
: string
| totals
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
| fid_v
: string
| unchanged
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
| fid_v
: string
| ab
: string
| ab_pkey
: string
| CREATE UNIQUE INDEX ab_pkey ON omni_testmigrationfidelity.fid_v.ab USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ab_pkey ON fid_v.ab (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| grow
: string
| grow_pkey
: string
| CREATE UNIQUE INDEX grow_pkey ON omni_testmigrationfidelity.fid_v.grow USING btree (id ASC)
: string
| CREATE UNIQUE INDEX grow_pkey ON fid_v.grow (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| grown
: string
| grown_pkey
: string
| CREATE UNIQUE INDEX grown_pkey ON omni_testmigrationfidelity.fid_v.grown USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX grown_pkey ON fid_v.grown (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| items
: string
| items_pkey
: string
| CREATE UNIQUE INDEX items_pkey ON omni_testmigrationfidelity.fid_v.items USING btree (id ASC)
: string
| CREATE UNIQUE INDEX items_pkey ON fid_v.items (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| keep
: string
| keep_pkey
: string
| CREATE UNIQUE INDEX keep_pkey ON omni_testmigrationfidelity.fid_v.keep USING btree (id ASC)
: string
| CREATE UNIQUE INDEX keep_pkey ON fid_v.keep (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| keyed
: string
| keyed_pkey
: string
| CREATE UNIQUE INDEX keyed_pkey ON omni_testmigrationfidelity.fid_v.keyed USING btree (n ASC)
: string
| CREATE UNIQUE INDEX keyed_pkey ON fid_v.keyed (n ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| m_named
: string
| m_named_pkey
: string
| CREATE UNIQUE INDEX m_named_pkey ON omni_testmigrationfidelity.fid_v.m_named USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX m_named_pkey ON fid_v.m_named (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| pab
: string
| pab_pkey
: string
| CREATE UNIQUE INDEX pab_pkey ON omni_testmigrationfidelity.fid_v.pab USING btree (id ASC)
: string
| CREATE UNIQUE INDEX pab_pkey ON fid_v.pab (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| puse
: string
| puse_pkey
: string
| CREATE UNIQUE INDEX puse_pkey ON omni_testmigrationfidelity.fid_v.puse USING btree (id ASC)
: string
| CREATE UNIQUE INDEX puse_pkey ON fid_v.puse (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| scored
: string
| scored_pkey
: string
| CREATE UNIQUE INDEX scored_pkey ON omni_testmigrationfidelity.fid_v.scored USING btree (id ASC)
: string
| CREATE UNIQUE INDEX scored_pkey ON fid_v.scored (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| tagged
: string
| tagged_pkey
: string
| CREATE UNIQUE INDEX tagged_pkey ON omni_testmigrationfidelity.fid_v.tagged USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tagged_pkey ON fid_v.tagged (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| totals
: string
| totals_pkey
: string
| CREATE UNIQUE INDEX totals_pkey ON omni_testmigrationfidelity.fid_v.totals USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX totals_pkey ON fid_v.totals (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| totals
: string
| totals_total_idx
: string
| CREATE INDEX totals_total_idx ON omni_testmigrationfidelity.fid_v.totals USING btree (total ASC)
: string
| CREATE INDEX totals_total_idx ON fid_v.totals (total ASC)
: null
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
| fid_v
: string
| ab
: string
| table
: string
| CREATE TABLE fid_v.ab (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	x INT8 NULL DEFAULT fid_v.xa(),
| 	CONSTRAINT ab_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| grow
: string
| table
: string
| CREATE TABLE fid_v.grow (
| 	id INT8 NOT NULL,
| 	s INT8 NULL DEFAULT fid_v.seven(),
| 	e INT8 NOT NULL DEFAULT fid_v.eight(),
| 	z INT8 NOT NULL DEFAULT fid_v.nine(),
| 	CONSTRAINT grow_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| items
: string
| table
: string
| CREATE TABLE fid_v.items (
| 	id INT8 NOT NULL,
| 	name STRING NULL,
| 	price DECIMAL(10,2) NULL,
| 	bonus INT8 NULL DEFAULT fid_v.bonus(),
| 	doubled DECIMAL NULL AS (price * 2:::DECIMAL) VIRTUAL,
| 	CONSTRAINT items_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| keep
: string
| table
: string
| CREATE TABLE fid_v.keep (
| 	id INT8 NOT NULL,
| 	CONSTRAINT keep_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| keyed
: string
| table
: string
| CREATE TABLE fid_v.keyed (
| 	id INT8 NOT NULL,
| 	n INT8 NOT NULL DEFAULT fid_v.next_id(),
| 	CONSTRAINT keyed_pkey PRIMARY KEY (n ASC)
| )
< row
: string
| fid_v
: string
| pab
: string
| table
: string
| CREATE TABLE fid_v.pab (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	CONSTRAINT pab_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| puse
: string
| table
: string
| CREATE TABLE fid_v.puse (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_v.pf(),
| 	CONSTRAINT puse_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT puse_v_check CHECK (v >= (fid_v.pf() - 1000:::INT8))
| )
< row
: string
| fid_v
: string
| scored
: string
| table
: string
| CREATE TABLE fid_v.scored (
| 	id INT8 NOT NULL,
| 	score INT8 NULL DEFAULT fid_v.add(1:::INT8, 2:::INT8),
| 	CONSTRAINT scored_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| tagged
: string
| table
: string
| CREATE TABLE fid_v.tagged (
| 	id INT8 NOT NULL,
| 	v INT8 NULL,
| 	CONSTRAINT tagged_pkey PRIMARY KEY (id ASC)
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
| fid_v
: string
| puse
: string
| puse_v_check
: string
| CHECK ((v >= (fid_v.pf() - 1000)))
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
| fid_v
: string
| ab
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| grow
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| items
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| keep
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| keyed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| pab
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| puse
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| scored
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| tagged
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
| fid_v
: string
| cheap
: string
| SELECT p.id FROM omni_testmigrationfidelity.fid_v.priced AS p JOIN omni_testmigrationfidelity.fid_v.items AS i ON i.id = p.id
: null
< row
: string
| fid_v
: string
| named
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
: null
< row
: string
| fid_v
: string
| priced
: string
| SELECT id, name FROM omni_testmigrationfidelity.fid_v.items WHERE price > 1
: null
< row
: string
| fid_v
: string
| priced_names
: string
| SELECT name FROM omni_testmigrationfidelity.fid_v.priced
: null
< row
: string
| fid_v
: string
| unchanged
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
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
| fid_v
: string
| grown
: string
| SELECT id, s FROM omni_testmigrationfidelity.fid_v.grow
: null
< row
: string
| fid_v
: string
| m_named
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
: null
< row
: string
| fid_v
: string
| totals
: string
| SELECT name, sum(price) AS total FROM omni_testmigrationfidelity.fid_v.items GROUP BY name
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
| fid_v
: string
| cheap
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| cheap
: string
| fid_v
: string
| priced
: string
| id
< row
: string
| fid_v
: string
| cheap
: string
| fid_v
: string
| priced
: string
| name
< row
: string
| fid_v
: string
| grown
: string
| fid_v
: string
| grow
: string
| id
< row
: string
| fid_v
: string
| grown
: string
| fid_v
: string
| grow
: string
| s
< row
: string
| fid_v
: string
| m_named
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| named
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| name
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| price
< row
: string
| fid_v
: string
| priced_names
: string
| fid_v
: string
| priced
: string
| id
< row
: string
| fid_v
: string
| priced_names
: string
| fid_v
: string
| priced
: string
| name
< row
: string
| fid_v
: string
| totals
: string
| fid_v
: string
| items
: string
| name
< row
: string
| fid_v
: string
| totals
: string
| fid_v
: string
| items
: string
| price
< row
: string
| fid_v
: string
| unchanged
: string
| fid_v
: string
| items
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
| fid_v
: string
| add
: string
| add(int8, int8)
: string
| CREATE FUNCTION fid_v.add(a INT8, b INT8)
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT (a + b) + 0;
| $$
< row
: string
| fid_v
: string
| bonus
: string
| bonus()
: string
| CREATE FUNCTION fid_v.bonus()
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 5;
| $$
< row
: string
| fid_v
: string
| callee
: string
| callee()
: string
| CREATE FUNCTION fid_v.callee()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 2;
| $$
< row
: string
| fid_v
: string
| caller
: string
| caller()
: string
| CREATE FUNCTION fid_v.caller()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.callee();
| $$
< row
: string
| fid_v
: string
| count_items
: string
| count_items()
: string
| CREATE FUNCTION fid_v.count_items()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testmigrationfidelity.fid_v.priced;
| $$
< row
: string
| fid_v
: string
| count_old
: string
| count_old()
: string
| CREATE FUNCTION fid_v.count_old()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testmigrationfidelity.fid_v.items;
| $$
< row
: string
| fid_v
: string
| count_old_caller
: string
| count_old_caller()
: string
| CREATE FUNCTION fid_v.count_old_caller()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.count_old();
| $$
< row
: string
| fid_v
: string
| eight
: string
| eight()
: string
| CREATE FUNCTION fid_v.eight()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 8;
| $$
< row
: string
| fid_v
: string
| next_id
: string
| next_id()
: string
| CREATE FUNCTION fid_v.next_id()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT unique_rowid();
| $$
< row
: string
| fid_v
: string
| nine
: string
| nine()
: string
| CREATE FUNCTION fid_v.nine()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 10;
| $$
< row
: string
| fid_v
: string
| pdef
: string
| pdef(int8)
: string
| CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT 0:::INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT n;
| $$
< row
: string
| fid_v
: string
| pf
: string
| pf()
: string
| CREATE FUNCTION fid_v.pf()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT COALESCE(max(b), 0) FROM omni_testmigrationfidelity.fid_v.pab;
| $$
< row
: string
| fid_v
: string
| read_ab
: string
| read_ab()
: string
| CREATE FUNCTION fid_v.read_ab()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(b) FROM omni_testmigrationfidelity.fid_v.ab;
| $$
< row
: string
| fid_v
: string
| rt
: string
| rt()
: string
| CREATE FUNCTION fid_v.rt()
| 	RETURNS STRING
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 'x';
| $$
< row
: string
| fid_v
: string
| seven
: string
| seven()
: string
| CREATE FUNCTION fid_v.seven()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 7;
| $$
< row
: string
| fid_v
: string
| touch
: string
| touch()
: string
| CREATE FUNCTION fid_v.touch()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN (SELECT count(*) FROM omni_testmigrationfidelity.fid_v.items);
| 	END;
| $$
< row
: string
| fid_v
: string
| xa
: string
| xa()
: string
| CREATE FUNCTION fid_v.xa()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 7;
| $$
< row
: string
| fid_v
: string
| xb
: string
| xb()
: string
| CREATE FUNCTION fid_v.xb()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(x) FROM omni_testmigrationfidelity.fid_v.ab;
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
> exec
| DROP SCHEMA IF EXISTS "fid_v" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_v;
< ok 0 -
> exec
| CREATE TABLE fid_v.items (id INT8 PRIMARY KEY, name STRING, price DECIMAL(10, 2), legacy INT8, bonus INT8);
< ok 0 -
> exec
| CREATE VIEW fid_v.priced AS SELECT id, name, legacy FROM fid_v.items WHERE price > 0;
< ok 0 -
> exec
| CREATE VIEW fid_v.priced_names AS SELECT name FROM fid_v.priced;
< ok 0 -
> exec
| CREATE VIEW fid_v.unchanged AS SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE VIEW fid_v.dropped AS SELECT name FROM fid_v.items;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_v.totals AS SELECT name, sum(price) AS total FROM fid_v.items GROUP BY name;
< ok 0 -
> exec
| CREATE INDEX totals_name_idx ON fid_v.totals (name);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.add(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT a + b $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.gone() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_items() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.items $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.tagged (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.gone());
< ok 0 -
> exec
| CREATE TABLE fid_v.old_items (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_old() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_v.old_items $$;
< ok 0 -
> exec
| CREATE VIEW fid_v.named (renamed) AS SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.ra() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.rb() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.ra() $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.c_const() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.ct1 (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.c_const());
< ok 0 -
> exec
| CREATE FUNCTION fid_v.cz_read() RETURNS INT8 LANGUAGE SQL AS $$ SELECT count(*) FROM fid_v.ct1 $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.ct2 (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.cz_read());
< ok 0 -
> exec
| CREATE FUNCTION fid_v.colfn() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 3 $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.keep (id INT8 PRIMARY KEY, x INT8 DEFAULT fid_v.colfn());
< ok 0 -
> exec
| CREATE FUNCTION fid_v.callee() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.callee() $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_old_caller() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.count_old() $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.ab (id INT8 PRIMARY KEY, a INT8, b INT8);
< ok 0 -
> exec
| CREATE FUNCTION fid_v.read_ab() RETURNS INT8 LANGUAGE SQL AS $$ SELECT max(a) FROM fid_v.ab $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.rt() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.pab (id INT8 PRIMARY KEY, a INT8, b INT8);
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_v.m_named (before_name) AS SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE TABLE fid_v.grow (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| INSERT INTO fid_v.grow VALUES (1), (2);
< ok 2 -
> exec
| CREATE FUNCTION fid_v.nine() RETURNS INT8 LANGUAGE SQL AS $$ SELECT NULL::INT8 $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.keyed (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| INSERT INTO fid_v.keyed VALUES (1), (2);
< ok 2 -
> exec
| CREATE SEQUENCE fid_v.pseq;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT nextval('fid_v.pseq')) RETURNS INT8 LANGUAGE SQL AS $$ SELECT n $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.ov() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.ov(n INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_v.ov() + n $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.seven() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 7 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.pf() RETURNS INT8 LANGUAGE SQL AS $$ SELECT COALESCE(max(a), 0) FROM fid_v.pab $$;
< ok 0 -
> exec
| CREATE TABLE fid_v.puse (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_v.pf(), CONSTRAINT puse_v_check CHECK (v >= fid_v.pf() - 1000));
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
| omni_testmigrationfidelity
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
| fid_v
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
| fid_v
: string
| ab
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
| fid_v
: string
| ab
: string
| a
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
| fid_v
: string
| ab
: string
| b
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
| fid_v
: string
| ct1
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
| fid_v
: string
| ct1
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.c_const()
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
| fid_v
: string
| ct2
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
| fid_v
: string
| ct2
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.cz_read()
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
| fid_v
: string
| dropped
: string
| name
: string
| text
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
| fid_v
: string
| grow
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
| fid_v
: string
| items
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
| fid_v
: string
| items
: string
| name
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
| fid_v
: string
| items
: string
| price
: string
| numeric
: null
: int64 10
: int64 2
: int64 3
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
| fid_v
: string
| items
: string
| legacy
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_v
: string
| items
: string
| bonus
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
|
: string
|
: string
|
< row
: string
| fid_v
: string
| keep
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
| fid_v
: string
| keep
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.colfn()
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
| fid_v
: string
| keyed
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
| fid_v
: string
| m_named
: string
| before_name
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
| fid_v
: string
| m_named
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
| fid_v
: string
| named
: string
| renamed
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
| fid_v
: string
| old_items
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
| fid_v
: string
| pab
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
| fid_v
: string
| pab
: string
| a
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
| fid_v
: string
| pab
: string
| b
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
| fid_v
: string
| priced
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
| fid_v
: string
| priced
: string
| name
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
| fid_v
: string
| priced
: string
| legacy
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
| fid_v
: string
| priced_names
: string
| name
: string
| text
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
| fid_v
: string
| puse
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
| fid_v
: string
| puse
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.pf()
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
| fid_v
: string
| tagged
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
| fid_v
: string
| tagged
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.gone()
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
| fid_v
: string
| totals
: string
| name
: string
| text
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
| fid_v
: string
| totals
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
| fid_v
: string
| totals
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
| fid_v
: string
| unchanged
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
| fid_v
: string
| ab
: string
| ab_pkey
: string
| CREATE UNIQUE INDEX ab_pkey ON omni_testmigrationfidelity.fid_v.ab USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ab_pkey ON fid_v.ab (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| ct1
: string
| ct1_pkey
: string
| CREATE UNIQUE INDEX ct1_pkey ON omni_testmigrationfidelity.fid_v.ct1 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ct1_pkey ON fid_v.ct1 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| ct2
: string
| ct2_pkey
: string
| CREATE UNIQUE INDEX ct2_pkey ON omni_testmigrationfidelity.fid_v.ct2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ct2_pkey ON fid_v.ct2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| grow
: string
| grow_pkey
: string
| CREATE UNIQUE INDEX grow_pkey ON omni_testmigrationfidelity.fid_v.grow USING btree (id ASC)
: string
| CREATE UNIQUE INDEX grow_pkey ON fid_v.grow (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| items
: string
| items_pkey
: string
| CREATE UNIQUE INDEX items_pkey ON omni_testmigrationfidelity.fid_v.items USING btree (id ASC)
: string
| CREATE UNIQUE INDEX items_pkey ON fid_v.items (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| keep
: string
| keep_pkey
: string
| CREATE UNIQUE INDEX keep_pkey ON omni_testmigrationfidelity.fid_v.keep USING btree (id ASC)
: string
| CREATE UNIQUE INDEX keep_pkey ON fid_v.keep (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| keyed
: string
| keyed_pkey
: string
| CREATE UNIQUE INDEX keyed_pkey ON omni_testmigrationfidelity.fid_v.keyed USING btree (id ASC)
: string
| CREATE UNIQUE INDEX keyed_pkey ON fid_v.keyed (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| m_named
: string
| m_named_pkey
: string
| CREATE UNIQUE INDEX m_named_pkey ON omni_testmigrationfidelity.fid_v.m_named USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX m_named_pkey ON fid_v.m_named (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| old_items
: string
| old_items_pkey
: string
| CREATE UNIQUE INDEX old_items_pkey ON omni_testmigrationfidelity.fid_v.old_items USING btree (id ASC)
: string
| CREATE UNIQUE INDEX old_items_pkey ON fid_v.old_items (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| pab
: string
| pab_pkey
: string
| CREATE UNIQUE INDEX pab_pkey ON omni_testmigrationfidelity.fid_v.pab USING btree (id ASC)
: string
| CREATE UNIQUE INDEX pab_pkey ON fid_v.pab (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| puse
: string
| puse_pkey
: string
| CREATE UNIQUE INDEX puse_pkey ON omni_testmigrationfidelity.fid_v.puse USING btree (id ASC)
: string
| CREATE UNIQUE INDEX puse_pkey ON fid_v.puse (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| tagged
: string
| tagged_pkey
: string
| CREATE UNIQUE INDEX tagged_pkey ON omni_testmigrationfidelity.fid_v.tagged USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tagged_pkey ON fid_v.tagged (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| totals
: string
| totals_name_idx
: string
| CREATE INDEX totals_name_idx ON omni_testmigrationfidelity.fid_v.totals USING btree (name ASC)
: string
| CREATE INDEX totals_name_idx ON fid_v.totals (name ASC)
: null
: null
< row
: string
| fid_v
: string
| totals
: string
| totals_pkey
: string
| CREATE UNIQUE INDEX totals_pkey ON omni_testmigrationfidelity.fid_v.totals USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX totals_pkey ON fid_v.totals (rowid ASC)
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
| fid_v
: string
| ab
: string
| table
: string
| CREATE TABLE fid_v.ab (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	CONSTRAINT ab_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| ct1
: string
| table
: string
| CREATE TABLE fid_v.ct1 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_v.c_const(),
| 	CONSTRAINT ct1_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| ct2
: string
| table
: string
| CREATE TABLE fid_v.ct2 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_v.cz_read(),
| 	CONSTRAINT ct2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| grow
: string
| table
: string
| CREATE TABLE fid_v.grow (
| 	id INT8 NOT NULL,
| 	CONSTRAINT grow_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| items
: string
| table
: string
| CREATE TABLE fid_v.items (
| 	id INT8 NOT NULL,
| 	name STRING NULL,
| 	price DECIMAL(10,2) NULL,
| 	legacy INT8 NULL,
| 	bonus INT8 NULL,
| 	CONSTRAINT items_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| keep
: string
| table
: string
| CREATE TABLE fid_v.keep (
| 	id INT8 NOT NULL,
| 	x INT8 NULL DEFAULT fid_v.colfn(),
| 	CONSTRAINT keep_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| keyed
: string
| table
: string
| CREATE TABLE fid_v.keyed (
| 	id INT8 NOT NULL,
| 	CONSTRAINT keyed_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| old_items
: string
| table
: string
| CREATE TABLE fid_v.old_items (
| 	id INT8 NOT NULL,
| 	CONSTRAINT old_items_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| pab
: string
| table
: string
| CREATE TABLE fid_v.pab (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	CONSTRAINT pab_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| puse
: string
| table
: string
| CREATE TABLE fid_v.puse (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_v.pf(),
| 	CONSTRAINT puse_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT puse_v_check CHECK (v >= (fid_v.pf() - 1000:::INT8))
| )
< row
: string
| fid_v
: string
| tagged
: string
| table
: string
| CREATE TABLE fid_v.tagged (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_v.gone(),
| 	CONSTRAINT tagged_pkey PRIMARY KEY (id ASC)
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
| fid_v
: string
| puse
: string
| puse_v_check
: string
| CHECK ((v >= (fid_v.pf() - 1000)))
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
| fid_v
: string
| ab
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| ct1
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| ct2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| grow
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| items
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| keep
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| keyed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| old_items
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| pab
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| puse
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| tagged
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
| fid_v
: string
| dropped
: string
| SELECT name FROM omni_testmigrationfidelity.fid_v.items
: null
< row
: string
| fid_v
: string
| named
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
: null
< row
: string
| fid_v
: string
| priced
: string
| SELECT id, name, legacy FROM omni_testmigrationfidelity.fid_v.items WHERE price > 0
: null
< row
: string
| fid_v
: string
| priced_names
: string
| SELECT name FROM omni_testmigrationfidelity.fid_v.priced
: null
< row
: string
| fid_v
: string
| unchanged
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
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
| fid_v
: string
| m_named
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
: null
< row
: string
| fid_v
: string
| totals
: string
| SELECT name, sum(price) AS total FROM omni_testmigrationfidelity.fid_v.items GROUP BY name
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
| fid_v
: string
| dropped
: string
| fid_v
: string
| items
: string
| name
< row
: string
| fid_v
: string
| m_named
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| named
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| legacy
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| name
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| price
< row
: string
| fid_v
: string
| priced_names
: string
| fid_v
: string
| priced
: string
| id
< row
: string
| fid_v
: string
| priced_names
: string
| fid_v
: string
| priced
: string
| legacy
< row
: string
| fid_v
: string
| priced_names
: string
| fid_v
: string
| priced
: string
| name
< row
: string
| fid_v
: string
| totals
: string
| fid_v
: string
| items
: string
| name
< row
: string
| fid_v
: string
| totals
: string
| fid_v
: string
| items
: string
| price
< row
: string
| fid_v
: string
| unchanged
: string
| fid_v
: string
| items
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
| fid_v
: string
| add
: string
| add(int8, int8)
: string
| CREATE FUNCTION fid_v.add(a INT8, b INT8)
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
| fid_v
: string
| c_const
: string
| c_const()
: string
| CREATE FUNCTION fid_v.c_const()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$
< row
: string
| fid_v
: string
| callee
: string
| callee()
: string
| CREATE FUNCTION fid_v.callee()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$
< row
: string
| fid_v
: string
| caller
: string
| caller()
: string
| CREATE FUNCTION fid_v.caller()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.callee();
| $$
< row
: string
| fid_v
: string
| colfn
: string
| colfn()
: string
| CREATE FUNCTION fid_v.colfn()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 3;
| $$
< row
: string
| fid_v
: string
| count_items
: string
| count_items()
: string
| CREATE FUNCTION fid_v.count_items()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testmigrationfidelity.fid_v.items;
| $$
< row
: string
| fid_v
: string
| count_old
: string
| count_old()
: string
| CREATE FUNCTION fid_v.count_old()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testmigrationfidelity.fid_v.old_items;
| $$
< row
: string
| fid_v
: string
| count_old_caller
: string
| count_old_caller()
: string
| CREATE FUNCTION fid_v.count_old_caller()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.count_old();
| $$
< row
: string
| fid_v
: string
| cz_read
: string
| cz_read()
: string
| CREATE FUNCTION fid_v.cz_read()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testmigrationfidelity.fid_v.ct1;
| $$
< row
: string
| fid_v
: string
| gone
: string
| gone()
: string
| CREATE FUNCTION fid_v.gone()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$
< row
: string
| fid_v
: string
| nine
: string
| nine()
: string
| CREATE FUNCTION fid_v.nine()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT NULL::INT8;
| $$
< row
: string
| fid_v
: string
| ov
: string
| ov()
: string
| CREATE FUNCTION fid_v.ov()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$
< row
: string
| fid_v
: string
| ov
: string
| ov(int8)
: string
| CREATE FUNCTION fid_v.ov(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.ov() + n;
| $$
< row
: string
| fid_v
: string
| pdef
: string
| pdef(int8)
: string
| CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT nextval('fid_v.pseq':::STRING))
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT n;
| $$
< row
: string
| fid_v
: string
| pf
: string
| pf()
: string
| CREATE FUNCTION fid_v.pf()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT COALESCE(max(a), 0) FROM omni_testmigrationfidelity.fid_v.pab;
| $$
< row
: string
| fid_v
: string
| ra
: string
| ra()
: string
| CREATE FUNCTION fid_v.ra()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$
< row
: string
| fid_v
: string
| rb
: string
| rb()
: string
| CREATE FUNCTION fid_v.rb()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.ra();
| $$
< row
: string
| fid_v
: string
| read_ab
: string
| read_ab()
: string
| CREATE FUNCTION fid_v.read_ab()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(a) FROM omni_testmigrationfidelity.fid_v.ab;
| $$
< row
: string
| fid_v
: string
| rt
: string
| rt()
: string
| CREATE FUNCTION fid_v.rt()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$
< row
: string
| fid_v
: string
| seven
: string
| seven()
: string
| CREATE FUNCTION fid_v.seven()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 7;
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
| fid_v
: string
| pseq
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
> exec
| ALTER TABLE "fid_v"."keep" ALTER COLUMN "x" DROP DEFAULT;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."puse" ALTER COLUMN "v" DROP DEFAULT;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."tagged" ALTER COLUMN "v" DROP DEFAULT;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."puse" DROP CONSTRAINT "puse_v_check";
< ok 0 -
> exec
| DROP INDEX "fid_v"."totals"@"totals_name_idx";
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."colfn"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."count_old_caller"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."count_old"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."gone"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."ov"(int8);
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."ov"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."pdef"(int8);
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."pf"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."rb"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."ra"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."read_ab"();
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."rt"();
< ok 0 -
> exec
| DROP TABLE "fid_v"."ct2";
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."cz_read"();
< ok 0 -
> exec
| DROP TABLE "fid_v"."ct1";
< ok 0 -
> exec
| DROP FUNCTION "fid_v"."c_const"();
< ok 0 -
> exec
| DROP VIEW "fid_v"."dropped";
< ok 0 -
> exec
| DROP MATERIALIZED VIEW "fid_v"."m_named";
< ok 0 -
> exec
| DROP VIEW "fid_v"."named";
< ok 0 -
> exec
| DROP TABLE "fid_v"."old_items";
< ok 0 -
> exec
| DROP VIEW "fid_v"."priced_names";
< ok 0 -
> exec
| DROP VIEW "fid_v"."priced";
< ok 0 -
> exec
| ALTER TABLE "fid_v"."ab" DROP COLUMN "a";
< ok 0 -
> exec
| ALTER TABLE "fid_v"."items" DROP COLUMN "legacy";
< ok 0 -
> exec
| ALTER TABLE "fid_v"."keep" DROP COLUMN "x";
< ok 0 -
> exec
| ALTER TABLE "fid_v"."pab" DROP COLUMN "a";
< ok 0 -
> exec
| DROP SEQUENCE IF EXISTS "fid_v"."pseq";
< ok 0 -
> exec
| ALTER TABLE "fid_v"."ab" ADD COLUMN "x" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."grow" ADD COLUMN "s" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."grow" ADD COLUMN "e" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."grow" ADD COLUMN "z" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."items" ADD COLUMN "doubled" numeric AS (price * 2) VIRTUAL;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."keyed" ADD COLUMN "n" bigint;
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION fid_v.add(a INT8, b INT8)
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT (a + b) + 0;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.bonus()
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 5;
| $$;
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION fid_v.callee()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 2;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.eight()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 8;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.next_id()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT unique_rowid();
| $$;
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION fid_v.nine()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 10;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT 0:::INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT n;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.rt()
| 	RETURNS STRING
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 'x';
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.xa()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 7;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.read_ab()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT max(b) FROM fid_v.ab;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.xb()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT max(x) FROM fid_v.ab;
| $$;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_v"."grown" ("id", "s") AS 
| SELECT id, s FROM fid_v.grow;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_old()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT count(*) FROM fid_v.items;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.count_old_caller()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.count_old();
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.touch()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| BEGIN
| RETURN (SELECT count(*) FROM fid_v.items);
| END;
|
| $$;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_v"."m_named" ("after_name") AS 
| SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE VIEW "fid_v"."named" ("other") AS 
| SELECT id FROM fid_v.items;
< ok 0 -
> exec
| CREATE FUNCTION fid_v.pf()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT COALESCE(max(b), 0) FROM fid_v.pab;
| $$;
< ok 0 -
> exec
| CREATE VIEW "fid_v"."priced" ("id", "name") AS 
| SELECT id, name FROM fid_v.items WHERE price > 1;
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION fid_v.count_items()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT count(*) FROM fid_v.priced;
| $$;
< ok 0 -
> exec
| CREATE VIEW "fid_v"."cheap" ("id") AS 
| SELECT p.id FROM fid_v.priced AS p JOIN fid_v.items AS i ON i.id = p.id;
< ok 0 -
> exec
| CREATE VIEW "fid_v"."priced_names" ("name") AS 
| SELECT name FROM fid_v.priced;
< ok 0 -
> exec
| CREATE TABLE "fid_v"."scored" (
|     "id" bigint NOT NULL,
|     "score" bigint DEFAULT fid_v.add(1, 2),
|     CONSTRAINT "scored_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER TABLE "fid_v"."ab" ALTER COLUMN "x" SET DEFAULT fid_v.xa();
< ok 0 -
> exec
| UPDATE "fid_v"."ab" SET "x" = fid_v.xa() WHERE "x" IS NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."grow" ALTER COLUMN "s" SET DEFAULT fid_v.seven();
< ok 0 -
> exec
| UPDATE "fid_v"."grow" SET "s" = fid_v.seven() WHERE "s" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_v"."grow" ALTER COLUMN "e" SET DEFAULT fid_v.eight();
< ok 0 -
> exec
| UPDATE "fid_v"."grow" SET "e" = fid_v.eight() WHERE "e" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_v"."grow" ALTER COLUMN "e" SET NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."grow" ALTER COLUMN "z" SET DEFAULT fid_v.nine();
< ok 0 -
> exec
| UPDATE "fid_v"."grow" SET "z" = fid_v.nine() WHERE "z" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_v"."grow" ALTER COLUMN "z" SET NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."items" ALTER COLUMN "bonus" SET DEFAULT fid_v.bonus();
< ok 0 -
> exec
| ALTER TABLE "fid_v"."keyed" ALTER COLUMN "n" SET DEFAULT fid_v.next_id();
< ok 0 -
> exec
| UPDATE "fid_v"."keyed" SET "n" = fid_v.next_id() WHERE "n" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_v"."keyed" ALTER COLUMN "n" SET NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_v"."keyed" DROP CONSTRAINT "keyed_pkey", ADD CONSTRAINT "keyed_pkey" PRIMARY KEY (n ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_v"."puse" ALTER COLUMN "v" SET DEFAULT fid_v.pf();
< ok 0 -
> exec
| REFRESH MATERIALIZED VIEW "fid_v"."grown";
< ok 0 -
> exec
| ALTER TABLE "fid_v"."puse" ADD CONSTRAINT "puse_v_check" CHECK ((v >= (fid_v.pf() - 1000)));
< ok 0 -
> exec
| CREATE INDEX totals_total_idx ON fid_v.totals (total ASC);
< ok 0 -
> query
| SELECT id FROM fid_v.grown WHERE s IS NULL
< result
< column "id" "INT8"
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
| omni_testmigrationfidelity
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
| fid_v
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
| fid_v
: string
| ab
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
| fid_v
: string
| ab
: string
| b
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
| fid_v
: string
| ab
: string
| x
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| fid_v.xa()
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
| fid_v
: string
| cheap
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
| fid_v
: string
| grow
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
| fid_v
: string
| grow
: string
| s
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.seven()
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
| fid_v
: string
| grow
: string
| e
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| fid_v.eight()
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
| fid_v
: string
| grow
: string
| z
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| fid_v.nine()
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
| fid_v
: string
| grown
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
| fid_v
: string
| grown
: string
| s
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
| fid_v
: string
| grown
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
| fid_v
: string
| items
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
| fid_v
: string
| items
: string
| name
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
| fid_v
: string
| items
: string
| price
: string
| numeric
: null
: int64 10
: int64 2
: int64 3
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
| fid_v
: string
| items
: string
| bonus
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: string
| fid_v.bonus()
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
| fid_v
: string
| items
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
| price * 2
: string
| v
: string
|
< row
: string
| fid_v
: string
| keep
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
| fid_v
: string
| keyed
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
| fid_v
: string
| keyed
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.next_id()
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
| fid_v
: string
| m_named
: string
| after_name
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
| fid_v
: string
| m_named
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
| fid_v
: string
| named
: string
| other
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
| fid_v
: string
| pab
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
| fid_v
: string
| pab
: string
| b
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
| fid_v
: string
| priced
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
| fid_v
: string
| priced
: string
| name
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
| fid_v
: string
| priced_names
: string
| name
: string
| text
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
| fid_v
: string
| puse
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
| fid_v
: string
| puse
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.pf()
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
| fid_v
: string
| scored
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
| fid_v
: string
| scored
: string
| score
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_v.add(1, 2)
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
| fid_v
: string
| tagged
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
| fid_v
: string
| tagged
: string
| v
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
| fid_v
: string
| totals
: string
| name
: string
| text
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
| fid_v
: string
| totals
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
| fid_v
: string
| totals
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
| fid_v
: string
| unchanged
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
| fid_v
: string
| ab
: string
| ab_pkey
: string
| CREATE UNIQUE INDEX ab_pkey ON omni_testmigrationfidelity.fid_v.ab USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ab_pkey ON fid_v.ab (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| grow
: string
| grow_pkey
: string
| CREATE UNIQUE INDEX grow_pkey ON omni_testmigrationfidelity.fid_v.grow USING btree (id ASC)
: string
| CREATE UNIQUE INDEX grow_pkey ON fid_v.grow (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| grown
: string
| grown_pkey
: string
| CREATE UNIQUE INDEX grown_pkey ON omni_testmigrationfidelity.fid_v.grown USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX grown_pkey ON fid_v.grown (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| items
: string
| items_pkey
: string
| CREATE UNIQUE INDEX items_pkey ON omni_testmigrationfidelity.fid_v.items USING btree (id ASC)
: string
| CREATE UNIQUE INDEX items_pkey ON fid_v.items (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| keep
: string
| keep_pkey
: string
| CREATE UNIQUE INDEX keep_pkey ON omni_testmigrationfidelity.fid_v.keep USING btree (id ASC)
: string
| CREATE UNIQUE INDEX keep_pkey ON fid_v.keep (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| keyed
: string
| keyed_pkey
: string
| CREATE UNIQUE INDEX keyed_pkey ON omni_testmigrationfidelity.fid_v.keyed USING btree (n ASC)
: string
| CREATE UNIQUE INDEX keyed_pkey ON fid_v.keyed (n ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| m_named
: string
| m_named_pkey
: string
| CREATE UNIQUE INDEX m_named_pkey ON omni_testmigrationfidelity.fid_v.m_named USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX m_named_pkey ON fid_v.m_named (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| pab
: string
| pab_pkey
: string
| CREATE UNIQUE INDEX pab_pkey ON omni_testmigrationfidelity.fid_v.pab USING btree (id ASC)
: string
| CREATE UNIQUE INDEX pab_pkey ON fid_v.pab (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| puse
: string
| puse_pkey
: string
| CREATE UNIQUE INDEX puse_pkey ON omni_testmigrationfidelity.fid_v.puse USING btree (id ASC)
: string
| CREATE UNIQUE INDEX puse_pkey ON fid_v.puse (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| scored
: string
| scored_pkey
: string
| CREATE UNIQUE INDEX scored_pkey ON omni_testmigrationfidelity.fid_v.scored USING btree (id ASC)
: string
| CREATE UNIQUE INDEX scored_pkey ON fid_v.scored (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| tagged
: string
| tagged_pkey
: string
| CREATE UNIQUE INDEX tagged_pkey ON omni_testmigrationfidelity.fid_v.tagged USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tagged_pkey ON fid_v.tagged (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| totals
: string
| totals_pkey
: string
| CREATE UNIQUE INDEX totals_pkey ON omni_testmigrationfidelity.fid_v.totals USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX totals_pkey ON fid_v.totals (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_v
: string
| totals
: string
| totals_total_idx
: string
| CREATE INDEX totals_total_idx ON omni_testmigrationfidelity.fid_v.totals USING btree (total ASC)
: string
| CREATE INDEX totals_total_idx ON fid_v.totals (total ASC)
: null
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
| fid_v
: string
| ab
: string
| table
: string
| CREATE TABLE fid_v.ab (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	x INT8 NULL DEFAULT fid_v.xa(),
| 	CONSTRAINT ab_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| grow
: string
| table
: string
| CREATE TABLE fid_v.grow (
| 	id INT8 NOT NULL,
| 	s INT8 NULL DEFAULT fid_v.seven(),
| 	e INT8 NOT NULL DEFAULT fid_v.eight(),
| 	z INT8 NOT NULL DEFAULT fid_v.nine(),
| 	CONSTRAINT grow_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| items
: string
| table
: string
| CREATE TABLE fid_v.items (
| 	id INT8 NOT NULL,
| 	name STRING NULL,
| 	price DECIMAL(10,2) NULL,
| 	bonus INT8 NULL DEFAULT fid_v.bonus(),
| 	doubled DECIMAL NULL AS (price * 2:::DECIMAL) VIRTUAL,
| 	CONSTRAINT items_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| keep
: string
| table
: string
| CREATE TABLE fid_v.keep (
| 	id INT8 NOT NULL,
| 	CONSTRAINT keep_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| keyed
: string
| table
: string
| CREATE TABLE fid_v.keyed (
| 	id INT8 NOT NULL,
| 	n INT8 NOT NULL DEFAULT fid_v.next_id(),
| 	CONSTRAINT keyed_pkey PRIMARY KEY (n ASC)
| )
< row
: string
| fid_v
: string
| pab
: string
| table
: string
| CREATE TABLE fid_v.pab (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	CONSTRAINT pab_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| puse
: string
| table
: string
| CREATE TABLE fid_v.puse (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_v.pf(),
| 	CONSTRAINT puse_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT puse_v_check CHECK (v >= (fid_v.pf() - 1000:::INT8))
| )
< row
: string
| fid_v
: string
| scored
: string
| table
: string
| CREATE TABLE fid_v.scored (
| 	id INT8 NOT NULL,
| 	score INT8 NULL DEFAULT fid_v.add(1:::INT8, 2:::INT8),
| 	CONSTRAINT scored_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_v
: string
| tagged
: string
| table
: string
| CREATE TABLE fid_v.tagged (
| 	id INT8 NOT NULL,
| 	v INT8 NULL,
| 	CONSTRAINT tagged_pkey PRIMARY KEY (id ASC)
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
| fid_v
: string
| puse
: string
| puse_v_check
: string
| CHECK ((v >= (fid_v.pf() - 1000)))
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
| fid_v
: string
| ab
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| grow
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| items
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| keep
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| keyed
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| pab
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| puse
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| scored
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_v
: string
| tagged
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
| fid_v
: string
| cheap
: string
| SELECT p.id FROM omni_testmigrationfidelity.fid_v.priced AS p JOIN omni_testmigrationfidelity.fid_v.items AS i ON i.id = p.id
: null
< row
: string
| fid_v
: string
| named
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
: null
< row
: string
| fid_v
: string
| priced
: string
| SELECT id, name FROM omni_testmigrationfidelity.fid_v.items WHERE price > 1
: null
< row
: string
| fid_v
: string
| priced_names
: string
| SELECT name FROM omni_testmigrationfidelity.fid_v.priced
: null
< row
: string
| fid_v
: string
| unchanged
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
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
| fid_v
: string
| grown
: string
| SELECT id, s FROM omni_testmigrationfidelity.fid_v.grow
: null
< row
: string
| fid_v
: string
| m_named
: string
| SELECT id FROM omni_testmigrationfidelity.fid_v.items
: null
< row
: string
| fid_v
: string
| totals
: string
| SELECT name, sum(price) AS total FROM omni_testmigrationfidelity.fid_v.items GROUP BY name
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
| fid_v
: string
| cheap
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| cheap
: string
| fid_v
: string
| priced
: string
| id
< row
: string
| fid_v
: string
| cheap
: string
| fid_v
: string
| priced
: string
| name
< row
: string
| fid_v
: string
| grown
: string
| fid_v
: string
| grow
: string
| id
< row
: string
| fid_v
: string
| grown
: string
| fid_v
: string
| grow
: string
| s
< row
: string
| fid_v
: string
| m_named
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| named
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| id
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| name
< row
: string
| fid_v
: string
| priced
: string
| fid_v
: string
| items
: string
| price
< row
: string
| fid_v
: string
| priced_names
: string
| fid_v
: string
| priced
: string
| id
< row
: string
| fid_v
: string
| priced_names
: string
| fid_v
: string
| priced
: string
| name
< row
: string
| fid_v
: string
| totals
: string
| fid_v
: string
| items
: string
| name
< row
: string
| fid_v
: string
| totals
: string
| fid_v
: string
| items
: string
| price
< row
: string
| fid_v
: string
| unchanged
: string
| fid_v
: string
| items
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
| fid_v
: string
| add
: string
| add(int8, int8)
: string
| CREATE FUNCTION fid_v.add(a INT8, b INT8)
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT (a + b) + 0;
| $$
< row
: string
| fid_v
: string
| bonus
: string
| bonus()
: string
| CREATE FUNCTION fid_v.bonus()
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 5;
| $$
< row
: string
| fid_v
: string
| callee
: string
| callee()
: string
| CREATE FUNCTION fid_v.callee()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 2;
| $$
< row
: string
| fid_v
: string
| caller
: string
| caller()
: string
| CREATE FUNCTION fid_v.caller()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.callee();
| $$
< row
: string
| fid_v
: string
| count_items
: string
| count_items()
: string
| CREATE FUNCTION fid_v.count_items()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testmigrationfidelity.fid_v.priced;
| $$
< row
: string
| fid_v
: string
| count_old
: string
| count_old()
: string
| CREATE FUNCTION fid_v.count_old()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testmigrationfidelity.fid_v.items;
| $$
< row
: string
| fid_v
: string
| count_old_caller
: string
| count_old_caller()
: string
| CREATE FUNCTION fid_v.count_old_caller()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_v.count_old();
| $$
< row
: string
| fid_v
: string
| eight
: string
| eight()
: string
| CREATE FUNCTION fid_v.eight()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 8;
| $$
< row
: string
| fid_v
: string
| next_id
: string
| next_id()
: string
| CREATE FUNCTION fid_v.next_id()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT unique_rowid();
| $$
< row
: string
| fid_v
: string
| nine
: string
| nine()
: string
| CREATE FUNCTION fid_v.nine()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 10;
| $$
< row
: string
| fid_v
: string
| pdef
: string
| pdef(int8)
: string
| CREATE FUNCTION fid_v.pdef(n INT8 DEFAULT 0:::INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT n;
| $$
< row
: string
| fid_v
: string
| pf
: string
| pf()
: string
| CREATE FUNCTION fid_v.pf()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT COALESCE(max(b), 0) FROM omni_testmigrationfidelity.fid_v.pab;
| $$
< row
: string
| fid_v
: string
| read_ab
: string
| read_ab()
: string
| CREATE FUNCTION fid_v.read_ab()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(b) FROM omni_testmigrationfidelity.fid_v.ab;
| $$
< row
: string
| fid_v
: string
| rt
: string
| rt()
: string
| CREATE FUNCTION fid_v.rt()
| 	RETURNS STRING
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 'x';
| $$
< row
: string
| fid_v
: string
| seven
: string
| seven()
: string
| CREATE FUNCTION fid_v.seven()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 7;
| $$
< row
: string
| fid_v
: string
| touch
: string
| touch()
: string
| CREATE FUNCTION fid_v.touch()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN (SELECT count(*) FROM omni_testmigrationfidelity.fid_v.items);
| 	END;
| $$
< row
: string
| fid_v
: string
| xa
: string
| xa()
: string
| CREATE FUNCTION fid_v.xa()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 7;
| $$
< row
: string
| fid_v
: string
| xb
: string
| xb()
: string
| CREATE FUNCTION fid_v.xb()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT max(x) FROM omni_testmigrationfidelity.fid_v.ab;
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
> exec
| DROP SCHEMA IF EXISTS "fid_v" CASCADE;
< ok 0 -
> exec ^
< ok 0 -
> exec
| CREATE SCHEMA fid_i;
< ok 0 -
> exec
| CREATE TABLE fid_i.t (
|     id INT8 PRIMARY KEY,
|     a INT8 GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY 3 MAXVALUE 500 CACHE 10),
|     b INT8 NOT NULL DEFAULT 7,
|     c INT8 GENERATED ALWAYS AS IDENTITY (START WITH 100),
|     d INT8 GENERATED BY DEFAULT AS IDENTITY (MINVALUE 0 START WITH 0),
|     x STRING,
|     y STRING,
|     z STRING,
|     w STRING,
|     v STRING,
|     FAMILY f1 (id, a, b, c, d, y),
|     FAMILY f2 (x, z),
|     FAMILY f3 (w, v)
| );
< ok 0 -
> exec
| CREATE TABLE fid_i.refill (id INT8 PRIMARY KEY, y2 STRING, FAMILY p (id), FAMILY q (y2));
< ok 0 -
> exec
| CREATE TABLE fid_i.plain (id INT8 PRIMARY KEY, n INT4 GENERATED BY DEFAULT AS IDENTITY, s STRING, FAMILY "primary" (id, n), FAMILY side (s));
< ok 0 -
> exec
| ALTER SEQUENCE fid_i.t_d_seq RENAME TO fid_i.d_numbers;
< ok 0 -
> exec
| ALTER SEQUENCE fid_i.plain_n_seq RENAME TO fid_i.plain_numbers;
< ok 0 -
> exec
| CREATE TABLE fid_i.keeps (id INT8 PRIMARY KEY, v INT8);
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
| omni_testmigrationfidelity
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
| fid_i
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
| fid_i
: string
| keeps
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
| fid_i
: string
| keeps
: string
| v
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
| fid_i
: string
| plain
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
| fid_i
: string
| plain
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('fid_i.plain_numbers'::REGCLASS)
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
| fid_i
: string
| plain
: string
| s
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
| fid_i
: string
| refill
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
| fid_i
: string
| refill
: string
| y2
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
| fid_i
: string
| t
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
| fid_i
: string
| t
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_i.t_a_seq'::REGCLASS)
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
| fid_i
: string
| t
: string
| b
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| 7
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
| fid_i
: string
| t
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| nextval('fid_i.t_c_seq'::REGCLASS)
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
| fid_i
: string
| t
: string
| d
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: string
| nextval('fid_i.d_numbers'::REGCLASS)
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
| fid_i
: string
| t
: string
| x
: string
| text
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
| fid_i
: string
| t
: string
| y
: string
| text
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
| fid_i
: string
| t
: string
| z
: string
| text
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
| fid_i
: string
| t
: string
| w
: string
| text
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
| fid_i
: string
| t
: string
| v
: string
| text
: null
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
| fid_i
: string
| keeps
: string
| keeps_pkey
: string
| CREATE UNIQUE INDEX keeps_pkey ON omni_testmigrationfidelity.fid_i.keeps USING btree (id ASC)
: string
| CREATE UNIQUE INDEX keeps_pkey ON fid_i.keeps (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| plain
: string
| plain_pkey
: string
| CREATE UNIQUE INDEX plain_pkey ON omni_testmigrationfidelity.fid_i.plain USING btree (id ASC)
: string
| CREATE UNIQUE INDEX plain_pkey ON fid_i.plain (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| refill
: string
| refill_pkey
: string
| CREATE UNIQUE INDEX refill_pkey ON omni_testmigrationfidelity.fid_i.refill USING btree (id ASC)
: string
| CREATE UNIQUE INDEX refill_pkey ON fid_i.refill (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testmigrationfidelity.fid_i.t USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON fid_i.t (id ASC)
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
| fid_i
: string
| keeps
: string
| table
: string
| CREATE TABLE fid_i.keeps (
| 	id INT8 NOT NULL,
| 	v INT8 NULL,
| 	CONSTRAINT keeps_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_i
: string
| plain
: string
| table
: string
| CREATE TABLE fid_i.plain (
| 	id INT8 NOT NULL,
| 	n INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	s STRING NULL,
| 	CONSTRAINT plain_pkey PRIMARY KEY (id ASC),
| 	FAMILY "primary" (id, n),
| 	FAMILY side (s)
| )
< row
: string
| fid_i
: string
| refill
: string
| table
: string
| CREATE TABLE fid_i.refill (
| 	id INT8 NOT NULL,
| 	y2 STRING NULL,
| 	CONSTRAINT refill_pkey PRIMARY KEY (id ASC),
| 	FAMILY p (id),
| 	FAMILY q (y2)
| )
< row
: string
| fid_i
: string
| t
: string
| table
: string
| CREATE TABLE fid_i.t (
| 	id INT8 NOT NULL,
| 	a INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY 3 MAXVALUE 500 CACHE 10),
| 	b INT8 NOT NULL DEFAULT 7:::INT8,
| 	c INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (START WITH 100),
| 	d INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (MINVALUE 0 START WITH 0),
| 	x STRING NULL,
| 	y STRING NULL,
| 	z STRING NULL,
| 	w STRING NULL,
| 	v STRING NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id, a, b, c, d, y),
| 	FAMILY f2 (x, z),
| 	FAMILY f3 (w, v)
| )
< row
: string
| fid_i
: string
| t_a_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_i.t_a_seq MINVALUE 1 MAXVALUE 500 INCREMENT 3 START 1 CACHE 10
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
| fid_i
: string
| keeps
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| plain
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| refill
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| t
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
| fid_i
: string
| d_numbers
: string
| INT8
: string
| 0
: string
| 0
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| t
: string
| d
< row
: string
| fid_i
: string
| plain_numbers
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
| plain
: string
| n
< row
: string
| fid_i
: string
| t_a_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 500
: string
| 3
: string
| NO
: string
| t
: string
| a
< row
: string
| fid_i
: string
| t_c_seq
: string
| INT8
: string
| 100
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| t
: string
| c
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
> exec
| DROP SCHEMA IF EXISTS "fid_i" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_i;
< ok 0 -
> exec
| CREATE TABLE fid_i.t (
|     id INT8 PRIMARY KEY,
|     a INT8 GENERATED ALWAYS AS IDENTITY,
|     b INT8 GENERATED BY DEFAULT AS IDENTITY (START WITH 5),
|     c INT8 NOT NULL DEFAULT 0,
|     d INT8 GENERATED BY DEFAULT AS IDENTITY,
|     x STRING,
|     FAMILY f1 (id, a, b, c, d),
|     FAMILY f2 (x)
| );
< ok 0 -
> exec
| CREATE TABLE fid_i.refill (id INT8 PRIMARY KEY, y STRING, FAMILY p (id), FAMILY q (y));
< ok 0 -
> exec
| CREATE TABLE fid_i.plain (id INT8 PRIMARY KEY, n INT4 NOT NULL);
< ok 0 -
> exec
| CREATE TABLE fid_i.owner_gone (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_i.keeps (id INT8 PRIMARY KEY, v INT8 DEFAULT nextval('fid_i.owner_gone_id_seq'));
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
| omni_testmigrationfidelity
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
| fid_i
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
| fid_i
: string
| keeps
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
| fid_i
: string
| keeps
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_i.owner_gone_id_seq'::REGCLASS)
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
| fid_i
: string
| owner_gone
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('fid_i.owner_gone_id_seq'::REGCLASS)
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
| fid_i
: string
| plain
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
| fid_i
: string
| plain
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: null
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
|
< row
: string
| fid_i
: string
| refill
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
| fid_i
: string
| refill
: string
| y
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
| fid_i
: string
| t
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
| fid_i
: string
| t
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_i.t_a_seq'::REGCLASS)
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
| fid_i
: string
| t
: string
| b
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_i.t_b_seq'::REGCLASS)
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
| fid_i
: string
| t
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| 0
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
| fid_i
: string
| t
: string
| d
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: string
| nextval('fid_i.t_d_seq'::REGCLASS)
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
| fid_i
: string
| t
: string
| x
: string
| text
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
| fid_i
: string
| keeps
: string
| keeps_pkey
: string
| CREATE UNIQUE INDEX keeps_pkey ON omni_testmigrationfidelity.fid_i.keeps USING btree (id ASC)
: string
| CREATE UNIQUE INDEX keeps_pkey ON fid_i.keeps (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| owner_gone
: string
| owner_gone_pkey
: string
| CREATE UNIQUE INDEX owner_gone_pkey ON omni_testmigrationfidelity.fid_i.owner_gone USING btree (id ASC)
: string
| CREATE UNIQUE INDEX owner_gone_pkey ON fid_i.owner_gone (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| plain
: string
| plain_pkey
: string
| CREATE UNIQUE INDEX plain_pkey ON omni_testmigrationfidelity.fid_i.plain USING btree (id ASC)
: string
| CREATE UNIQUE INDEX plain_pkey ON fid_i.plain (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| refill
: string
| refill_pkey
: string
| CREATE UNIQUE INDEX refill_pkey ON omni_testmigrationfidelity.fid_i.refill USING btree (id ASC)
: string
| CREATE UNIQUE INDEX refill_pkey ON fid_i.refill (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testmigrationfidelity.fid_i.t USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON fid_i.t (id ASC)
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
| fid_i
: string
| keeps
: string
| table
: string
| CREATE TABLE fid_i.keeps (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT nextval('fid_i.owner_gone_id_seq'::REGCLASS),
| 	CONSTRAINT keeps_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_i
: string
| owner_gone
: string
| table
: string
| CREATE TABLE fid_i.owner_gone (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	CONSTRAINT owner_gone_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_i
: string
| plain
: string
| table
: string
| CREATE TABLE fid_i.plain (
| 	id INT8 NOT NULL,
| 	n INT4 NOT NULL,
| 	CONSTRAINT plain_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_i
: string
| refill
: string
| table
: string
| CREATE TABLE fid_i.refill (
| 	id INT8 NOT NULL,
| 	y STRING NULL,
| 	CONSTRAINT refill_pkey PRIMARY KEY (id ASC),
| 	FAMILY p (id),
| 	FAMILY q (y)
| )
< row
: string
| fid_i
: string
| t
: string
| table
: string
| CREATE TABLE fid_i.t (
| 	id INT8 NOT NULL,
| 	a INT8 NOT NULL GENERATED ALWAYS AS IDENTITY,
| 	b INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH 5),
| 	c INT8 NOT NULL DEFAULT 0:::INT8,
| 	d INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	x STRING NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id, a, b, c, d),
| 	FAMILY f2 (x)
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
| fid_i
: string
| keeps
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| owner_gone
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| plain
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| refill
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| t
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
| fid_i
: string
| owner_gone_id_seq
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
| owner_gone
: string
| id
< row
: string
| fid_i
: string
| t_a_seq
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
| t
: string
| a
< row
: string
| fid_i
: string
| t_b_seq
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
| t
: string
| b
< row
: string
| fid_i
: string
| t_d_seq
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
| t
: string
| d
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
> exec
| ALTER TABLE "fid_i"."keeps" ALTER COLUMN "v" DROP DEFAULT;
< ok 0 -
> exec
| DROP TABLE "fid_i"."owner_gone";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."refill" DROP COLUMN "y";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ALTER COLUMN "b" DROP IDENTITY;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_i"."t_d_seq" RENAME TO "fid_i"."d_numbers";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."plain" ALTER COLUMN "n" ADD GENERATED BY DEFAULT AS IDENTITY;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_i"."plain_n_seq" RENAME TO "fid_i"."plain_numbers";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."plain" ADD COLUMN "s" text CREATE FAMILY "side";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."refill" ADD COLUMN "y2" text CREATE FAMILY "q";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ALTER COLUMN "a" SET GENERATED BY DEFAULT;
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ALTER COLUMN "a" SET INCREMENT BY 3 SET MAXVALUE 500 SET CACHE 10;
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ALTER COLUMN "b" SET DEFAULT 7;
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ALTER COLUMN "c" DROP DEFAULT;
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ALTER COLUMN "c" ADD GENERATED ALWAYS AS IDENTITY (START WITH 100);
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ALTER COLUMN "d" SET MINVALUE 0 SET START WITH 0;
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ADD COLUMN "y" text;
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ADD COLUMN "z" text FAMILY "f2";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ADD COLUMN "w" text CREATE FAMILY "f3";
< ok 0 -
> exec
| ALTER TABLE "fid_i"."t" ADD COLUMN "v" text FAMILY "f3";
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
| omni_testmigrationfidelity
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
| fid_i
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
| fid_i
: string
| keeps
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
| fid_i
: string
| keeps
: string
| v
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
| fid_i
: string
| plain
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
| fid_i
: string
| plain
: string
| n
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('fid_i.plain_numbers'::REGCLASS)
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
| fid_i
: string
| plain
: string
| s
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
| fid_i
: string
| refill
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
| fid_i
: string
| refill
: string
| y2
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
| fid_i
: string
| t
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
| fid_i
: string
| t
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_i.t_a_seq'::REGCLASS)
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
| fid_i
: string
| t
: string
| b
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| 7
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
| fid_i
: string
| t
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| nextval('fid_i.t_c_seq'::REGCLASS)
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
| fid_i
: string
| t
: string
| d
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: string
| nextval('fid_i.d_numbers'::REGCLASS)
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
| fid_i
: string
| t
: string
| x
: string
| text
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
| fid_i
: string
| t
: string
| y
: string
| text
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
| fid_i
: string
| t
: string
| z
: string
| text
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
| fid_i
: string
| t
: string
| w
: string
| text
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
| fid_i
: string
| t
: string
| v
: string
| text
: null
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
| fid_i
: string
| keeps
: string
| keeps_pkey
: string
| CREATE UNIQUE INDEX keeps_pkey ON omni_testmigrationfidelity.fid_i.keeps USING btree (id ASC)
: string
| CREATE UNIQUE INDEX keeps_pkey ON fid_i.keeps (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| plain
: string
| plain_pkey
: string
| CREATE UNIQUE INDEX plain_pkey ON omni_testmigrationfidelity.fid_i.plain USING btree (id ASC)
: string
| CREATE UNIQUE INDEX plain_pkey ON fid_i.plain (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| refill
: string
| refill_pkey
: string
| CREATE UNIQUE INDEX refill_pkey ON omni_testmigrationfidelity.fid_i.refill USING btree (id ASC)
: string
| CREATE UNIQUE INDEX refill_pkey ON fid_i.refill (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_i
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testmigrationfidelity.fid_i.t USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON fid_i.t (id ASC)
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
| fid_i
: string
| keeps
: string
| table
: string
| CREATE TABLE fid_i.keeps (
| 	id INT8 NOT NULL,
| 	v INT8 NULL,
| 	CONSTRAINT keeps_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_i
: string
| plain
: string
| table
: string
| CREATE TABLE fid_i.plain (
| 	id INT8 NOT NULL,
| 	n INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	s STRING NULL,
| 	CONSTRAINT plain_pkey PRIMARY KEY (id ASC),
| 	FAMILY "primary" (id, n),
| 	FAMILY side (s)
| )
< row
: string
| fid_i
: string
| refill
: string
| table
: string
| CREATE TABLE fid_i.refill (
| 	id INT8 NOT NULL,
| 	y2 STRING NULL,
| 	CONSTRAINT refill_pkey PRIMARY KEY (id ASC),
| 	FAMILY p (id),
| 	FAMILY q (y2)
| )
< row
: string
| fid_i
: string
| t
: string
| table
: string
| CREATE TABLE fid_i.t (
| 	id INT8 NOT NULL,
| 	a INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (CACHE 10 MINVALUE 1 MAXVALUE 500 INCREMENT 3 START 1),
| 	b INT8 NOT NULL DEFAULT 7:::INT8,
| 	c INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (START WITH 100),
| 	d INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (MINVALUE 0 MAXVALUE 9223372036854775807 INCREMENT 1 START 0),
| 	x STRING NULL,
| 	y STRING NULL,
| 	z STRING NULL,
| 	w STRING NULL,
| 	v STRING NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id, a, b, c, d, y),
| 	FAMILY f2 (x, z),
| 	FAMILY f3 (w, v)
| )
< row
: string
| fid_i
: string
| t_a_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_i.t_a_seq MINVALUE 1 MAXVALUE 500 INCREMENT 3 START 1 CACHE 10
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
| fid_i
: string
| keeps
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| plain
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| refill
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_i
: string
| t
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
| fid_i
: string
| d_numbers
: string
| INT8
: string
| 0
: string
| 0
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| t
: string
| d
< row
: string
| fid_i
: string
| plain_numbers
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
| plain
: string
| n
< row
: string
| fid_i
: string
| t_a_seq
: string
| INT8
: string
| 1
: string
| 1
: string
| 500
: string
| 3
: string
| NO
: string
| t
: string
| a
< row
: string
| fid_i
: string
| t_c_seq
: string
| INT8
: string
| 100
: string
| 1
: string
| 9223372036854775807
: string
| 1
: string
| NO
: string
| t
: string
| c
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
> exec
| DROP SCHEMA IF EXISTS "fid_i" CASCADE;
< ok 0 -
> exec ^
< ok 0 -
> exec
| CREATE SCHEMA fid_o;
< ok 0 -
> exec
| CREATE TABLE fid_o.add_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '1 day');
< ok 0 -
> exec
| CREATE TABLE fid_o.change_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '5 days');
< ok 0 -
> exec
| CREATE TABLE fid_o.drop_ttl (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_o.drop_batch (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| CREATE TABLE fid_o.tuned (id INT8 PRIMARY KEY) WITH (exclude_data_from_backup = true);
< ok 0 -
> exec
| CREATE TABLE fid_o.touched (id INT8 PRIMARY KEY, a TIMESTAMPTZ ON UPDATE now(), b TIMESTAMPTZ, c INT8 ON UPDATE 2);
< ok 0 -
> exec
| CREATE TABLE fid_o.created (id INT8 PRIMARY KEY, x INT8 ON UPDATE 3) WITH (ttl_expire_after = '2 days');
< ok 0 -
> exec
| CREATE TABLE fid_o.switch_ttl (id INT8 PRIMARY KEY, expires TIMESTAMPTZ NOT NULL) WITH (ttl_expiration_expression = 'expires');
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
| omni_testmigrationfidelity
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
| fid_o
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
| fid_o
: string
| add_ttl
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
| fid_o
: string
| add_ttl
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '1 day'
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
| fid_o
: string
| change_ttl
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
| fid_o
: string
| change_ttl
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '5 days'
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
| fid_o
: string
| created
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
| fid_o
: string
| created
: string
| x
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
| fid_o
: string
| created
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '2 days'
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
| fid_o
: string
| drop_batch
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
| fid_o
: string
| drop_batch
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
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
| fid_o
: string
| drop_ttl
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
| fid_o
: string
| switch_ttl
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
| fid_o
: string
| switch_ttl
: string
| expires
: string
| timestamp with time zone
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
| fid_o
: string
| touched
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
| fid_o
: string
| touched
: string
| a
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
| fid_o
: string
| touched
: string
| b
: string
| timestamp with time zone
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
| fid_o
: string
| touched
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_o
: string
| tuned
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
| fid_o
: string
| add_ttl
: string
| add_ttl_pkey
: string
| CREATE UNIQUE INDEX add_ttl_pkey ON omni_testmigrationfidelity.fid_o.add_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX add_ttl_pkey ON fid_o.add_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| change_ttl
: string
| change_ttl_pkey
: string
| CREATE UNIQUE INDEX change_ttl_pkey ON omni_testmigrationfidelity.fid_o.change_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX change_ttl_pkey ON fid_o.change_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testmigrationfidelity.fid_o.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_o.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| drop_batch
: string
| drop_batch_pkey
: string
| CREATE UNIQUE INDEX drop_batch_pkey ON omni_testmigrationfidelity.fid_o.drop_batch USING btree (id ASC)
: string
| CREATE UNIQUE INDEX drop_batch_pkey ON fid_o.drop_batch (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| drop_ttl
: string
| drop_ttl_pkey
: string
| CREATE UNIQUE INDEX drop_ttl_pkey ON omni_testmigrationfidelity.fid_o.drop_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX drop_ttl_pkey ON fid_o.drop_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| switch_ttl
: string
| switch_ttl_pkey
: string
| CREATE UNIQUE INDEX switch_ttl_pkey ON omni_testmigrationfidelity.fid_o.switch_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX switch_ttl_pkey ON fid_o.switch_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testmigrationfidelity.fid_o.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_o.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| tuned
: string
| tuned_pkey
: string
| CREATE UNIQUE INDEX tuned_pkey ON omni_testmigrationfidelity.fid_o.tuned USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tuned_pkey ON fid_o.tuned (id ASC)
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
| fid_o
: string
| add_ttl
: string
| table
: string
| CREATE TABLE fid_o.add_ttl (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '1 day':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '1 day':::INTERVAL,
| 	CONSTRAINT add_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '1 day':::INTERVAL)
< row
: string
| fid_o
: string
| change_ttl
: string
| table
: string
| CREATE TABLE fid_o.change_ttl (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '5 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '5 days':::INTERVAL,
| 	CONSTRAINT change_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '5 days':::INTERVAL)
< row
: string
| fid_o
: string
| created
: string
| table
: string
| CREATE TABLE fid_o.created (
| 	id INT8 NOT NULL,
| 	x INT8 NULL ON UPDATE 3:::INT8,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '2 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '2 days':::INTERVAL,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '2 days':::INTERVAL)
< row
: string
| fid_o
: string
| drop_batch
: string
| table
: string
| CREATE TABLE fid_o.drop_batch (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT drop_batch_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
< row
: string
| fid_o
: string
| drop_ttl
: string
| table
: string
| CREATE TABLE fid_o.drop_ttl (
| 	id INT8 NOT NULL,
| 	CONSTRAINT drop_ttl_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_o
: string
| switch_ttl
: string
| table
: string
| CREATE TABLE fid_o.switch_ttl (
| 	id INT8 NOT NULL,
| 	expires TIMESTAMPTZ NOT NULL,
| 	CONSTRAINT switch_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'expires')
< row
: string
| fid_o
: string
| touched
: string
| table
: string
| CREATE TABLE fid_o.touched (
| 	id INT8 NOT NULL,
| 	a TIMESTAMPTZ NULL ON UPDATE now():::TIMESTAMPTZ,
| 	b TIMESTAMPTZ NULL,
| 	c INT8 NULL ON UPDATE 2:::INT8,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_o
: string
| tuned
: string
| table
: string
| CREATE TABLE fid_o.tuned (
| 	id INT8 NOT NULL,
| 	CONSTRAINT tuned_pkey PRIMARY KEY (id ASC)
| ) WITH (exclude_data_from_backup = true)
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
| fid_o
: string
| add_ttl
: int64 0
: null
: string
| ttl='on', ttl_expire_after='1 day':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| change_ttl
: int64 0
: null
: string
| ttl='on', ttl_expire_after='5 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| created
: int64 0
: null
: string
| ttl='on', ttl_expire_after='2 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| drop_batch
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| drop_ttl
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_o
: string
| switch_ttl
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='expires'
: bool false
: bool false
< row
: string
| fid_o
: string
| touched
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_o
: string
| tuned
: int64 0
: null
: string
| exclude_data_from_backup=true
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
> exec
| DROP SCHEMA IF EXISTS "fid_o" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_o;
< ok 0 -
> exec
| CREATE TABLE fid_o.add_ttl (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_o.change_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days', ttl_job_cron = '@daily');
< ok 0 -
> exec
| CREATE TABLE fid_o.drop_ttl (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days', ttl_select_batch_size = 50);
< ok 0 -
> exec
| CREATE TABLE fid_o.drop_batch (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days', ttl_select_batch_size = 50);
< ok 0 -
> exec
| CREATE TABLE fid_o.tuned (id INT8 PRIMARY KEY) WITH (sql_stats_automatic_collection_enabled = false);
< ok 0 -
> exec
| CREATE TABLE fid_o.touched (id INT8 PRIMARY KEY, a TIMESTAMPTZ, b TIMESTAMPTZ ON UPDATE now(), c INT8 ON UPDATE 1);
< ok 0 -
> exec
| CREATE TABLE fid_o.switch_ttl (id INT8 PRIMARY KEY, expires TIMESTAMPTZ NOT NULL) WITH (ttl_expire_after = '3 days');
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
| omni_testmigrationfidelity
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
| fid_o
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
| fid_o
: string
| add_ttl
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
| fid_o
: string
| change_ttl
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
| fid_o
: string
| change_ttl
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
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
| fid_o
: string
| drop_batch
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
| fid_o
: string
| drop_batch
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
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
| fid_o
: string
| drop_ttl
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
| fid_o
: string
| drop_ttl
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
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
| fid_o
: string
| switch_ttl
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
| fid_o
: string
| switch_ttl
: string
| expires
: string
| timestamp with time zone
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
| fid_o
: string
| switch_ttl
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '3 days'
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
| fid_o
: string
| touched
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
| fid_o
: string
| touched
: string
| a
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
| fid_o
: string
| touched
: string
| b
: string
| timestamp with time zone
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
| fid_o
: string
| touched
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_o
: string
| tuned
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
| fid_o
: string
| add_ttl
: string
| add_ttl_pkey
: string
| CREATE UNIQUE INDEX add_ttl_pkey ON omni_testmigrationfidelity.fid_o.add_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX add_ttl_pkey ON fid_o.add_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| change_ttl
: string
| change_ttl_pkey
: string
| CREATE UNIQUE INDEX change_ttl_pkey ON omni_testmigrationfidelity.fid_o.change_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX change_ttl_pkey ON fid_o.change_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| drop_batch
: string
| drop_batch_pkey
: string
| CREATE UNIQUE INDEX drop_batch_pkey ON omni_testmigrationfidelity.fid_o.drop_batch USING btree (id ASC)
: string
| CREATE UNIQUE INDEX drop_batch_pkey ON fid_o.drop_batch (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| drop_ttl
: string
| drop_ttl_pkey
: string
| CREATE UNIQUE INDEX drop_ttl_pkey ON omni_testmigrationfidelity.fid_o.drop_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX drop_ttl_pkey ON fid_o.drop_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| switch_ttl
: string
| switch_ttl_pkey
: string
| CREATE UNIQUE INDEX switch_ttl_pkey ON omni_testmigrationfidelity.fid_o.switch_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX switch_ttl_pkey ON fid_o.switch_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testmigrationfidelity.fid_o.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_o.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| tuned
: string
| tuned_pkey
: string
| CREATE UNIQUE INDEX tuned_pkey ON omni_testmigrationfidelity.fid_o.tuned USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tuned_pkey ON fid_o.tuned (id ASC)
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
| fid_o
: string
| add_ttl
: string
| table
: string
| CREATE TABLE fid_o.add_ttl (
| 	id INT8 NOT NULL,
| 	CONSTRAINT add_ttl_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_o
: string
| change_ttl
: string
| table
: string
| CREATE TABLE fid_o.change_ttl (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT change_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL, ttl_job_cron = '@daily')
< row
: string
| fid_o
: string
| drop_batch
: string
| table
: string
| CREATE TABLE fid_o.drop_batch (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT drop_batch_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL, ttl_select_batch_size = 50)
< row
: string
| fid_o
: string
| drop_ttl
: string
| table
: string
| CREATE TABLE fid_o.drop_ttl (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT drop_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL, ttl_select_batch_size = 50)
< row
: string
| fid_o
: string
| switch_ttl
: string
| table
: string
| CREATE TABLE fid_o.switch_ttl (
| 	id INT8 NOT NULL,
| 	expires TIMESTAMPTZ NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT switch_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
< row
: string
| fid_o
: string
| touched
: string
| table
: string
| CREATE TABLE fid_o.touched (
| 	id INT8 NOT NULL,
| 	a TIMESTAMPTZ NULL,
| 	b TIMESTAMPTZ NULL ON UPDATE now():::TIMESTAMPTZ,
| 	c INT8 NULL ON UPDATE 1:::INT8,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_o
: string
| tuned
: string
| table
: string
| CREATE TABLE fid_o.tuned (
| 	id INT8 NOT NULL,
| 	CONSTRAINT tuned_pkey PRIMARY KEY (id ASC)
| ) WITH (sql_stats_automatic_collection_enabled = false)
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
| fid_o
: string
| add_ttl
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_o
: string
| change_ttl
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL, ttl_job_cron='@daily'
: bool false
: bool false
< row
: string
| fid_o
: string
| drop_batch
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL, ttl_select_batch_size=50
: bool false
: bool false
< row
: string
| fid_o
: string
| drop_ttl
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL, ttl_select_batch_size=50
: bool false
: bool false
< row
: string
| fid_o
: string
| switch_ttl
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| touched
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_o
: string
| tuned
: int64 0
: null
: string
| sql_stats_automatic_collection_enabled=false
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
> exec
| ALTER TABLE "fid_o"."add_ttl" SET (ttl = 'on', ttl_expire_after = '1 day':::INTERVAL);
< ok 0 -
> exec
| ALTER TABLE "fid_o"."change_ttl" SET (ttl_expire_after = '5 days':::INTERVAL);
< ok 0 -
> exec
| ALTER TABLE "fid_o"."change_ttl" RESET (ttl_job_cron);
< ok 0 -
> exec
| ALTER TABLE "fid_o"."drop_batch" RESET (ttl_select_batch_size);
< ok 0 -
> exec
| ALTER TABLE "fid_o"."drop_ttl" RESET (ttl);
< ok 0 -
> exec
| ALTER TABLE "fid_o"."switch_ttl" SET (ttl_expiration_expression = 'expires');
< ok 0 -
> exec
| ALTER TABLE "fid_o"."switch_ttl" RESET (ttl_expire_after);
< ok 0 -
> exec
| ALTER TABLE "fid_o"."touched" ALTER COLUMN "a" SET ON UPDATE now():::TIMESTAMPTZ;
< ok 0 -
> exec
| ALTER TABLE "fid_o"."touched" ALTER COLUMN "b" DROP ON UPDATE;
< ok 0 -
> exec
| ALTER TABLE "fid_o"."touched" ALTER COLUMN "c" SET ON UPDATE 2:::INT8;
< ok 0 -
> exec
| ALTER TABLE "fid_o"."tuned" SET (exclude_data_from_backup = true);
< ok 0 -
> exec
| ALTER TABLE "fid_o"."tuned" RESET (sql_stats_automatic_collection_enabled);
< ok 0 -
> exec
| CREATE TABLE "fid_o"."created" (
|     "id" bigint NOT NULL,
|     "x" bigint ON UPDATE 3:::INT8,
|     CONSTRAINT "created_pkey" PRIMARY KEY (id ASC)
| ) WITH (ttl='on', ttl_expire_after='2 days':::INTERVAL);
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
| omni_testmigrationfidelity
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
| fid_o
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
| fid_o
: string
| add_ttl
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
| fid_o
: string
| add_ttl
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '1 day'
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
| fid_o
: string
| change_ttl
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
| fid_o
: string
| change_ttl
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '5 days'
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
| fid_o
: string
| created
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
| fid_o
: string
| created
: string
| x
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
| fid_o
: string
| created
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '2 days'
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
| fid_o
: string
| drop_batch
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
| fid_o
: string
| drop_batch
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| current_timestamp() + '3 days'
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
| fid_o
: string
| drop_ttl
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
| fid_o
: string
| switch_ttl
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
| fid_o
: string
| switch_ttl
: string
| expires
: string
| timestamp with time zone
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
| fid_o
: string
| touched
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
| fid_o
: string
| touched
: string
| a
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
| fid_o
: string
| touched
: string
| b
: string
| timestamp with time zone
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
| fid_o
: string
| touched
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_o
: string
| tuned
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
| fid_o
: string
| add_ttl
: string
| add_ttl_pkey
: string
| CREATE UNIQUE INDEX add_ttl_pkey ON omni_testmigrationfidelity.fid_o.add_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX add_ttl_pkey ON fid_o.add_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| change_ttl
: string
| change_ttl_pkey
: string
| CREATE UNIQUE INDEX change_ttl_pkey ON omni_testmigrationfidelity.fid_o.change_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX change_ttl_pkey ON fid_o.change_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testmigrationfidelity.fid_o.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_o.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| drop_batch
: string
| drop_batch_pkey
: string
| CREATE UNIQUE INDEX drop_batch_pkey ON omni_testmigrationfidelity.fid_o.drop_batch USING btree (id ASC)
: string
| CREATE UNIQUE INDEX drop_batch_pkey ON fid_o.drop_batch (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| drop_ttl
: string
| drop_ttl_pkey
: string
| CREATE UNIQUE INDEX drop_ttl_pkey ON omni_testmigrationfidelity.fid_o.drop_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX drop_ttl_pkey ON fid_o.drop_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| switch_ttl
: string
| switch_ttl_pkey
: string
| CREATE UNIQUE INDEX switch_ttl_pkey ON omni_testmigrationfidelity.fid_o.switch_ttl USING btree (id ASC)
: string
| CREATE UNIQUE INDEX switch_ttl_pkey ON fid_o.switch_ttl (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testmigrationfidelity.fid_o.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_o.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_o
: string
| tuned
: string
| tuned_pkey
: string
| CREATE UNIQUE INDEX tuned_pkey ON omni_testmigrationfidelity.fid_o.tuned USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tuned_pkey ON fid_o.tuned (id ASC)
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
| fid_o
: string
| add_ttl
: string
| table
: string
| CREATE TABLE fid_o.add_ttl (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '1 day':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '1 day':::INTERVAL,
| 	CONSTRAINT add_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '1 day':::INTERVAL)
< row
: string
| fid_o
: string
| change_ttl
: string
| table
: string
| CREATE TABLE fid_o.change_ttl (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '5 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '5 days':::INTERVAL,
| 	CONSTRAINT change_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '5 days':::INTERVAL)
< row
: string
| fid_o
: string
| created
: string
| table
: string
| CREATE TABLE fid_o.created (
| 	id INT8 NOT NULL,
| 	x INT8 NULL ON UPDATE 3:::INT8,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '2 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '2 days':::INTERVAL,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '2 days':::INTERVAL)
< row
: string
| fid_o
: string
| drop_batch
: string
| table
: string
| CREATE TABLE fid_o.drop_batch (
| 	id INT8 NOT NULL,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT drop_batch_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
< row
: string
| fid_o
: string
| drop_ttl
: string
| table
: string
| CREATE TABLE fid_o.drop_ttl (
| 	id INT8 NOT NULL,
| 	CONSTRAINT drop_ttl_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_o
: string
| switch_ttl
: string
| table
: string
| CREATE TABLE fid_o.switch_ttl (
| 	id INT8 NOT NULL,
| 	expires TIMESTAMPTZ NOT NULL,
| 	CONSTRAINT switch_ttl_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'expires')
< row
: string
| fid_o
: string
| touched
: string
| table
: string
| CREATE TABLE fid_o.touched (
| 	id INT8 NOT NULL,
| 	a TIMESTAMPTZ NULL ON UPDATE now():::TIMESTAMPTZ,
| 	b TIMESTAMPTZ NULL,
| 	c INT8 NULL ON UPDATE 2:::INT8,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_o
: string
| tuned
: string
| table
: string
| CREATE TABLE fid_o.tuned (
| 	id INT8 NOT NULL,
| 	CONSTRAINT tuned_pkey PRIMARY KEY (id ASC)
| ) WITH (exclude_data_from_backup = true)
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
| fid_o
: string
| add_ttl
: int64 0
: null
: string
| ttl='on', ttl_expire_after='1 day':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| change_ttl
: int64 0
: null
: string
| ttl='on', ttl_expire_after='5 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| created
: int64 0
: null
: string
| ttl='on', ttl_expire_after='2 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| drop_batch
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_o
: string
| drop_ttl
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_o
: string
| switch_ttl
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='expires'
: bool false
: bool false
< row
: string
| fid_o
: string
| touched
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_o
: string
| tuned
: int64 0
: null
: string
| exclude_data_from_backup=true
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
> exec
| DROP SCHEMA IF EXISTS "fid_o" CASCADE;
< ok 0 -
> exec ^
< ok 0 -
> exec
| CREATE SCHEMA fid_s;
< ok 0 -
> exec
| CREATE SEQUENCE fid_s.n_seq;
< ok 0 -
> exec
| CREATE SEQUENCE fid_s.m_seq START WITH 100;
< ok 0 -
> exec
| CREATE TABLE fid_s.filled (
|     id INT8 PRIMARY KEY,
|     n INT8 DEFAULT nextval('fid_s.n_seq'),
|     m INT8 NOT NULL DEFAULT nextval('fid_s.m_seq') + 1,
|     k INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'),
|     UNIQUE INDEX filled_k_key (k)
| );
< ok 0 -
> exec
| CREATE TABLE fid_s.empty (id INT8 PRIMARY KEY, n INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'));
< ok 0 -
> exec
| CREATE TABLE fid_s.touched (id INT8 PRIMARY KEY, u INT8 ON UPDATE 0, n INT8 DEFAULT nextval('fid_s.n_seq')) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_s.filled_n AS SELECT id, n FROM fid_s.filled;
< ok 0 -
> exec
| CREATE VIEW fid_s.filled_v AS SELECT id, m FROM fid_s.filled;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_s.filled_m AS SELECT id, m FROM fid_s.filled_v;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_s.inverse AS SELECT id, 1000 // COALESCE(n, 0) AS q FROM fid_s.filled;
< ok 0 -
> exec
| CREATE TABLE fid_s.ttl_new (id INT8 PRIMARY KEY, n INT8 DEFAULT nextval('fid_s.n_seq')) WITH (ttl_expire_after = '3 days');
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
| omni_testmigrationfidelity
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
| fid_s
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
| fid_s
: string
| empty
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
| fid_s
: string
| empty
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| filled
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
| fid_s
: string
| filled
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| filled
: string
| m
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_s.m_seq'::REGCLASS) + 1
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
| fid_s
: string
| filled
: string
| k
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| filled_m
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
| fid_s
: string
| filled_m
: string
| m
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
| fid_s
: string
| filled_m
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
| fid_s
: string
| filled_n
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
| fid_s
: string
| filled_n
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
| fid_s
: string
| filled_n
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
| fid_s
: string
| filled_v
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
| fid_s
: string
| filled_v
: string
| m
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
| fid_s
: string
| inverse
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
| fid_s
: string
| inverse
: string
| q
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
| fid_s
: string
| inverse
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
| fid_s
: string
| touched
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
| fid_s
: string
| touched
: string
| u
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
| fid_s
: string
| touched
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| touched
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 4
: string
| current_timestamp() + '3 days'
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
| fid_s
: string
| ttl_new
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
| fid_s
: string
| ttl_new
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| ttl_new
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '3 days'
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
| fid_s
: string
| empty
: string
| empty_pkey
: string
| CREATE UNIQUE INDEX empty_pkey ON omni_testmigrationfidelity.fid_s.empty USING btree (id ASC)
: string
| CREATE UNIQUE INDEX empty_pkey ON fid_s.empty (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| filled
: string
| filled_k_key
: string
| CREATE UNIQUE INDEX filled_k_key ON omni_testmigrationfidelity.fid_s.filled USING btree (k ASC)
: string
| CREATE UNIQUE INDEX filled_k_key ON fid_s.filled (k ASC)
: null
: null
< row
: string
| fid_s
: string
| filled
: string
| filled_pkey
: string
| CREATE UNIQUE INDEX filled_pkey ON omni_testmigrationfidelity.fid_s.filled USING btree (id ASC)
: string
| CREATE UNIQUE INDEX filled_pkey ON fid_s.filled (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| filled_m
: string
| filled_m_pkey
: string
| CREATE UNIQUE INDEX filled_m_pkey ON omni_testmigrationfidelity.fid_s.filled_m USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX filled_m_pkey ON fid_s.filled_m (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| filled_n
: string
| filled_n_pkey
: string
| CREATE UNIQUE INDEX filled_n_pkey ON omni_testmigrationfidelity.fid_s.filled_n USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX filled_n_pkey ON fid_s.filled_n (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| inverse
: string
| inverse_pkey
: string
| CREATE UNIQUE INDEX inverse_pkey ON omni_testmigrationfidelity.fid_s.inverse USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX inverse_pkey ON fid_s.inverse (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testmigrationfidelity.fid_s.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_s.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| ttl_new
: string
| ttl_new_pkey
: string
| CREATE UNIQUE INDEX ttl_new_pkey ON omni_testmigrationfidelity.fid_s.ttl_new USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ttl_new_pkey ON fid_s.ttl_new (id ASC)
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
| fid_s
: string
| empty
: string
| table
: string
| CREATE TABLE fid_s.empty (
| 	id INT8 NOT NULL,
| 	n INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	CONSTRAINT empty_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_s
: string
| filled
: string
| table
: string
| CREATE TABLE fid_s.filled (
| 	id INT8 NOT NULL,
| 	n INT8 NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	m INT8 NOT NULL DEFAULT nextval('fid_s.m_seq'::REGCLASS) + 1:::INT8,
| 	k INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	CONSTRAINT filled_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX filled_k_key (k ASC)
| )
< row
: string
| fid_s
: string
| touched
: string
| table
: string
| CREATE TABLE fid_s.touched (
| 	id INT8 NOT NULL,
| 	u INT8 NULL ON UPDATE 0:::INT8,
| 	n INT8 NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
< row
: string
| fid_s
: string
| ttl_new
: string
| table
: string
| CREATE TABLE fid_s.ttl_new (
| 	id INT8 NOT NULL,
| 	n INT8 NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT ttl_new_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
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
| fid_s
: string
| empty
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_s
: string
| filled
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_s
: string
| touched
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_s
: string
| ttl_new
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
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
| fid_s
: string
| filled_v
: string
| SELECT id, m FROM omni_testmigrationfidelity.fid_s.filled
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
| fid_s
: string
| filled_m
: string
| SELECT id, m FROM omni_testmigrationfidelity.fid_s.filled_v
: null
< row
: string
| fid_s
: string
| filled_n
: string
| SELECT id, n FROM omni_testmigrationfidelity.fid_s.filled
: null
< row
: string
| fid_s
: string
| inverse
: string
| SELECT id, 1000 // COALESCE(n, 0) AS q FROM omni_testmigrationfidelity.fid_s.filled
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
| fid_s
: string
| filled_m
: string
| fid_s
: string
| filled_v
: string
| id
< row
: string
| fid_s
: string
| filled_m
: string
| fid_s
: string
| filled_v
: string
| m
< row
: string
| fid_s
: string
| filled_n
: string
| fid_s
: string
| filled
: string
| id
< row
: string
| fid_s
: string
| filled_n
: string
| fid_s
: string
| filled
: string
| n
< row
: string
| fid_s
: string
| filled_v
: string
| fid_s
: string
| filled
: string
| id
< row
: string
| fid_s
: string
| filled_v
: string
| fid_s
: string
| filled
: string
| m
< row
: string
| fid_s
: string
| inverse
: string
| fid_s
: string
| filled
: string
| id
< row
: string
| fid_s
: string
| inverse
: string
| fid_s
: string
| filled
: string
| n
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
| fid_s
: string
| m_seq
: string
| INT8
: string
| 100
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
| fid_s
: string
| n_seq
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
> exec
| DROP SCHEMA IF EXISTS "fid_s" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_s;
< ok 0 -
> exec
| CREATE SEQUENCE fid_s.n_seq;
< ok 0 -
> exec
| CREATE TABLE fid_s.filled (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| INSERT INTO fid_s.filled VALUES (1), (2);
< ok 2 -
> exec
| CREATE TABLE fid_s.empty (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TABLE fid_s.touched (id INT8 PRIMARY KEY, u INT8 ON UPDATE 0) WITH (ttl_expire_after = '3 days');
< ok 0 -
> exec
| INSERT INTO fid_s.touched (id, u, crdb_internal_expiration) VALUES (1, 1, '2999-01-01'), (2, 2, '2999-01-01');
< ok 2 -
> exec
| CREATE TABLE fid_s.ttl_new (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| INSERT INTO fid_s.ttl_new VALUES (1);
< ok 1 -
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
| omni_testmigrationfidelity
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
| fid_s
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
| fid_s
: string
| empty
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
| fid_s
: string
| filled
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
| fid_s
: string
| touched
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
| fid_s
: string
| touched
: string
| u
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
| fid_s
: string
| touched
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '3 days'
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
| fid_s
: string
| ttl_new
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
| fid_s
: string
| empty
: string
| empty_pkey
: string
| CREATE UNIQUE INDEX empty_pkey ON omni_testmigrationfidelity.fid_s.empty USING btree (id ASC)
: string
| CREATE UNIQUE INDEX empty_pkey ON fid_s.empty (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| filled
: string
| filled_pkey
: string
| CREATE UNIQUE INDEX filled_pkey ON omni_testmigrationfidelity.fid_s.filled USING btree (id ASC)
: string
| CREATE UNIQUE INDEX filled_pkey ON fid_s.filled (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testmigrationfidelity.fid_s.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_s.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| ttl_new
: string
| ttl_new_pkey
: string
| CREATE UNIQUE INDEX ttl_new_pkey ON omni_testmigrationfidelity.fid_s.ttl_new USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ttl_new_pkey ON fid_s.ttl_new (id ASC)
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
| fid_s
: string
| empty
: string
| table
: string
| CREATE TABLE fid_s.empty (
| 	id INT8 NOT NULL,
| 	CONSTRAINT empty_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_s
: string
| filled
: string
| table
: string
| CREATE TABLE fid_s.filled (
| 	id INT8 NOT NULL,
| 	CONSTRAINT filled_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_s
: string
| touched
: string
| table
: string
| CREATE TABLE fid_s.touched (
| 	id INT8 NOT NULL,
| 	u INT8 NULL ON UPDATE 0:::INT8,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
< row
: string
| fid_s
: string
| ttl_new
: string
| table
: string
| CREATE TABLE fid_s.ttl_new (
| 	id INT8 NOT NULL,
| 	CONSTRAINT ttl_new_pkey PRIMARY KEY (id ASC)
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
| fid_s
: string
| empty
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_s
: string
| filled
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_s
: string
| touched
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_s
: string
| ttl_new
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
| fid_s
: string
| n_seq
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
> exec
| CREATE SEQUENCE "fid_s"."m_seq"
|     AS INT8
| 	START WITH 100
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."empty" ADD COLUMN "n" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."empty" ALTER COLUMN "n" SET DEFAULT nextval('fid_s.n_seq'::REGCLASS);
< ok 0 -
> exec
| UPDATE "fid_s"."empty" SET "n" = nextval('fid_s.n_seq'::REGCLASS) WHERE "n" IS NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."empty" ALTER COLUMN "n" SET NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."filled" ADD COLUMN "n" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."filled" ADD COLUMN "m" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."filled" ADD COLUMN "k" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."filled" ALTER COLUMN "n" SET DEFAULT nextval('fid_s.n_seq'::REGCLASS);
< ok 0 -
> exec
| UPDATE "fid_s"."filled" SET "n" = nextval('fid_s.n_seq'::REGCLASS) WHERE "n" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_s"."filled" ALTER COLUMN "m" SET DEFAULT nextval('fid_s.m_seq'::REGCLASS) + 1;
< ok 0 -
> exec
| UPDATE "fid_s"."filled" SET "m" = nextval('fid_s.m_seq'::REGCLASS) + 1 WHERE "m" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_s"."filled" ALTER COLUMN "m" SET NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."filled" ALTER COLUMN "k" SET DEFAULT nextval('fid_s.n_seq'::REGCLASS);
< ok 0 -
> exec
| UPDATE "fid_s"."filled" SET "k" = nextval('fid_s.n_seq'::REGCLASS) WHERE "k" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_s"."filled" ALTER COLUMN "k" SET NOT NULL;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."touched" ADD COLUMN "n" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."touched" ALTER COLUMN "n" SET DEFAULT nextval('fid_s.n_seq'::REGCLASS);
< ok 0 -
> exec
| UPDATE "fid_s"."touched" SET "n" = nextval('fid_s.n_seq'::REGCLASS), "u" = "u", crdb_internal_expiration = crdb_internal_expiration WHERE "n" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_s"."ttl_new" ADD COLUMN "n" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_s"."ttl_new" ALTER COLUMN "n" SET DEFAULT nextval('fid_s.n_seq'::REGCLASS);
< ok 0 -
> exec
| UPDATE "fid_s"."ttl_new" SET "n" = nextval('fid_s.n_seq'::REGCLASS) WHERE "n" IS NULL;
< ok 1 -
> exec
| ALTER TABLE "fid_s"."ttl_new" SET (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL);
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_s"."filled_n" ("id", "n") AS 
| SELECT id, n FROM fid_s.filled;
< ok 0 -
> exec
| CREATE VIEW "fid_s"."filled_v" ("id", "m") AS 
| SELECT id, m FROM fid_s.filled;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_s"."filled_m" ("id", "m") AS 
| SELECT id, m FROM fid_s.filled_v;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_s"."inverse" ("id", "q") AS 
| SELECT id, 1000 // COALESCE(n, 0) AS q FROM fid_s.filled;
< ok 0 -
> exec
| CREATE UNIQUE INDEX filled_k_key ON fid_s.filled (k ASC);
< ok 0 -
> query
| SELECT id FROM fid_s.filled_n WHERE n IS NULL
< result
< column "id" "INT8"
> query
| SELECT id FROM fid_s.filled_m WHERE m IS NULL
< result
< column "id" "INT8"
> query
| SELECT id FROM fid_s.touched WHERE u IS DISTINCT FROM id OR crdb_internal_expiration <> '2999-01-01' OR n IS NULL
< result
< column "id" "INT8"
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
| omni_testmigrationfidelity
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
| fid_s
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
| fid_s
: string
| empty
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
| fid_s
: string
| empty
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| filled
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
| fid_s
: string
| filled
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| filled
: string
| m
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_s.m_seq'::REGCLASS) + 1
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
| fid_s
: string
| filled
: string
| k
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| filled_m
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
| fid_s
: string
| filled_m
: string
| m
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
| fid_s
: string
| filled_m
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
| fid_s
: string
| filled_n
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
| fid_s
: string
| filled_n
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
| fid_s
: string
| filled_n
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
| fid_s
: string
| filled_v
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
| fid_s
: string
| filled_v
: string
| m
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
| fid_s
: string
| inverse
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
| fid_s
: string
| inverse
: string
| q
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
| fid_s
: string
| inverse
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
| fid_s
: string
| touched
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
| fid_s
: string
| touched
: string
| u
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
| fid_s
: string
| touched
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '3 days'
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
| fid_s
: string
| touched
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| ttl_new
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
| fid_s
: string
| ttl_new
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_s.n_seq'::REGCLASS)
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
| fid_s
: string
| ttl_new
: string
| crdb_internal_expiration
: string
| timestamp with time zone
: null
: null
: null
: int64 3
: string
| current_timestamp() + '3 days'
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
| fid_s
: string
| empty
: string
| empty_pkey
: string
| CREATE UNIQUE INDEX empty_pkey ON omni_testmigrationfidelity.fid_s.empty USING btree (id ASC)
: string
| CREATE UNIQUE INDEX empty_pkey ON fid_s.empty (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| filled
: string
| filled_k_key
: string
| CREATE UNIQUE INDEX filled_k_key ON omni_testmigrationfidelity.fid_s.filled USING btree (k ASC)
: string
| CREATE UNIQUE INDEX filled_k_key ON fid_s.filled (k ASC)
: null
: null
< row
: string
| fid_s
: string
| filled
: string
| filled_pkey
: string
| CREATE UNIQUE INDEX filled_pkey ON omni_testmigrationfidelity.fid_s.filled USING btree (id ASC)
: string
| CREATE UNIQUE INDEX filled_pkey ON fid_s.filled (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| filled_m
: string
| filled_m_pkey
: string
| CREATE UNIQUE INDEX filled_m_pkey ON omni_testmigrationfidelity.fid_s.filled_m USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX filled_m_pkey ON fid_s.filled_m (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| filled_n
: string
| filled_n_pkey
: string
| CREATE UNIQUE INDEX filled_n_pkey ON omni_testmigrationfidelity.fid_s.filled_n USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX filled_n_pkey ON fid_s.filled_n (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| inverse
: string
| inverse_pkey
: string
| CREATE UNIQUE INDEX inverse_pkey ON omni_testmigrationfidelity.fid_s.inverse USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX inverse_pkey ON fid_s.inverse (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testmigrationfidelity.fid_s.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_s.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_s
: string
| ttl_new
: string
| ttl_new_pkey
: string
| CREATE UNIQUE INDEX ttl_new_pkey ON omni_testmigrationfidelity.fid_s.ttl_new USING btree (id ASC)
: string
| CREATE UNIQUE INDEX ttl_new_pkey ON fid_s.ttl_new (id ASC)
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
| fid_s
: string
| empty
: string
| table
: string
| CREATE TABLE fid_s.empty (
| 	id INT8 NOT NULL,
| 	n INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	CONSTRAINT empty_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_s
: string
| filled
: string
| table
: string
| CREATE TABLE fid_s.filled (
| 	id INT8 NOT NULL,
| 	n INT8 NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	m INT8 NOT NULL DEFAULT nextval('fid_s.m_seq'::REGCLASS) + 1:::INT8,
| 	k INT8 NOT NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	CONSTRAINT filled_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX filled_k_key (k ASC)
| )
< row
: string
| fid_s
: string
| touched
: string
| table
: string
| CREATE TABLE fid_s.touched (
| 	id INT8 NOT NULL,
| 	u INT8 NULL ON UPDATE 0:::INT8,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	n INT8 NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
< row
: string
| fid_s
: string
| ttl_new
: string
| table
: string
| CREATE TABLE fid_s.ttl_new (
| 	id INT8 NOT NULL,
| 	n INT8 NULL DEFAULT nextval('fid_s.n_seq'::REGCLASS),
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT ttl_new_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL)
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
| fid_s
: string
| empty
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_s
: string
| filled
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_s
: string
| touched
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
: bool false
: bool false
< row
: string
| fid_s
: string
| ttl_new
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL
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
| fid_s
: string
| filled_v
: string
| SELECT id, m FROM omni_testmigrationfidelity.fid_s.filled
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
| fid_s
: string
| filled_m
: string
| SELECT id, m FROM omni_testmigrationfidelity.fid_s.filled_v
: null
< row
: string
| fid_s
: string
| filled_n
: string
| SELECT id, n FROM omni_testmigrationfidelity.fid_s.filled
: null
< row
: string
| fid_s
: string
| inverse
: string
| SELECT id, 1000 // COALESCE(n, 0) AS q FROM omni_testmigrationfidelity.fid_s.filled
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
| fid_s
: string
| filled_m
: string
| fid_s
: string
| filled_v
: string
| id
< row
: string
| fid_s
: string
| filled_m
: string
| fid_s
: string
| filled_v
: string
| m
< row
: string
| fid_s
: string
| filled_n
: string
| fid_s
: string
| filled
: string
| id
< row
: string
| fid_s
: string
| filled_n
: string
| fid_s
: string
| filled
: string
| n
< row
: string
| fid_s
: string
| filled_v
: string
| fid_s
: string
| filled
: string
| id
< row
: string
| fid_s
: string
| filled_v
: string
| fid_s
: string
| filled
: string
| m
< row
: string
| fid_s
: string
| inverse
: string
| fid_s
: string
| filled
: string
| id
< row
: string
| fid_s
: string
| inverse
: string
| fid_s
: string
| filled
: string
| n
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
| fid_s
: string
| m_seq
: string
| INT8
: string
| 100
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
| fid_s
: string
| n_seq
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
> exec
| DROP SCHEMA IF EXISTS "fid_s" CASCADE;
< ok 0 -
> exec ^
< ok 0 -
> exec
| CREATE SCHEMA fid_c;
< ok 0 -
> exec
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE TABLE fid_c.t (
|     id INT8 PRIMARY KEY,
|     a INT8,
|     b INT8,
|     c INT8,
|     d INT8,
|     CONSTRAINT kept UNIQUE WITHOUT INDEX (a),
|     CONSTRAINT changed UNIQUE WITHOUT INDEX (b) WHERE a > 0,
|     CONSTRAINT indexed UNIQUE (c),
|     CONSTRAINT unindexed UNIQUE WITHOUT INDEX (c, a),
|     CONSTRAINT added UNIQUE WITHOUT INDEX (d)
| );
< ok 0 -
> exec
| COMMENT ON CONSTRAINT kept ON fid_c.t IS 'after';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT added ON fid_c.t IS 'after';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT indexed ON fid_c.t IS 'after';
< ok 0 -
> exec
| CREATE TABLE fid_c.child (id INT8 PRIMARY KEY, b INT8, d INT8 REFERENCES fid_c.t (d));
< ok 0 -
> exec
| CREATE TABLE fid_c.keyless (a INT8);
< ok 0 -
> exec
| CREATE TABLE fid_c.keyless2 (a INT8);
< ok 0 -
> exec
| COMMENT ON COLUMN fid_c.keyless2.rowid IS 'after';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT keyless2_pkey ON fid_c.keyless2 IS 'after';
< ok 0 -
> exec
| COMMENT ON INDEX fid_c.keyless2@keyless2_pkey IS 'after';
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_node PER NODE CACHE 9;
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_session CACHE 5;
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_default PER NODE CACHE 1;
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_virtual VIRTUAL;
< ok 0 -
> exec
| CREATE TABLE fid_c.numbered (id INT8 PRIMARY KEY, n INT8 GENERATED BY DEFAULT AS IDENTITY (PER NODE CACHE 6), m INT8 GENERATED BY DEFAULT AS IDENTITY (VIRTUAL));
< ok 0 -
> exec
| CREATE TABLE fid_c.created (id INT8 PRIMARY KEY, a INT8 UNIQUE WITHOUT INDEX);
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
| omni_testmigrationfidelity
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
| fid_c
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
| fid_c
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
| fid_c
: string
| child
: string
| b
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
| fid_c
: string
| child
: string
| d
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
| fid_c
: string
| created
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
| fid_c
: string
| created
: string
| a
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
| fid_c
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
| fid_c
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
| fid_c
: string
| keyless2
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
| fid_c
: string
| keyless2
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
| after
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
| fid_c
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
| fid_c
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
| nextval('fid_c.numbered_n_seq'::REGCLASS)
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
| fid_c
: string
| numbered
: string
| m
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_c.numbered_m_seq'::REGCLASS)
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
| fid_c
: string
| t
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
| fid_c
: string
| t
: string
| a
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
| fid_c
: string
| t
: string
| b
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
| fid_c
: string
| t
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_c
: string
| t
: string
| d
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
| fid_c
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testmigrationfidelity.fid_c.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_c.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testmigrationfidelity.fid_c.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_c.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testmigrationfidelity.fid_c.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_c.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: string
| CREATE UNIQUE INDEX keyless2_pkey ON omni_testmigrationfidelity.fid_c.keyless2 USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless2_pkey ON fid_c.keyless2 (rowid ASC)
: string
| PRIMARY KEY
: string
| after
< row
: string
| fid_c
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON omni_testmigrationfidelity.fid_c.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON fid_c.numbered (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| t
: string
| indexed
: string
| CREATE UNIQUE INDEX indexed ON omni_testmigrationfidelity.fid_c.t USING btree (c ASC)
: string
| CREATE UNIQUE INDEX indexed ON fid_c.t (c ASC)
: null
: null
< row
: string
| fid_c
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testmigrationfidelity.fid_c.t USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON fid_c.t (id ASC)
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
| fid_c
: string
| created
: string
| unique_a
: bool true
: string
| UNIQUE WITHOUT INDEX (a)
: bool true
: null
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: bool false
: string
| PRIMARY KEY (rowid ASC)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| added
: bool true
: string
| UNIQUE WITHOUT INDEX (d)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| changed
: bool true
: string
| UNIQUE WITHOUT INDEX (b) WHERE (a > 0)
: bool true
: null
< row
: string
| fid_c
: string
| t
: string
| indexed
: bool false
: string
| UNIQUE (c ASC)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| kept
: bool true
: string
| UNIQUE WITHOUT INDEX (a)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| unindexed
: bool true
: string
| UNIQUE WITHOUT INDEX (c, a)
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
| fid_c
: string
| child
: string
| child_d_fkey
: string
| d
< row
: string
| fid_c
: string
| child
: string
| child_pkey
: string
| id
< row
: string
| fid_c
: string
| created
: string
| created_pkey
: string
| id
< row
: string
| fid_c
: string
| created
: string
| unique_a
: string
| a
< row
: string
| fid_c
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: string
| rowid
< row
: string
| fid_c
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| fid_c
: string
| numbered_m_seq
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| t
: string
| added
: string
| d
< row
: string
| fid_c
: string
| t
: string
| changed
: string
| b
< row
: string
| fid_c
: string
| t
: string
| indexed
: string
| c
< row
: string
| fid_c
: string
| t
: string
| kept
: string
| a
< row
: string
| fid_c
: string
| t
: string
| t_pkey
: string
| id
< row
: string
| fid_c
: string
| t
: string
| unindexed
: string
| c
< row
: string
| fid_c
: string
| t
: string
| unindexed
: string
| a
< row
: string
| fid_c
: string
| to_default
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_node
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_session
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_virtual
: string
| primary
: string
| value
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
| fid_c
: string
| child
: string
| table
: string
| CREATE TABLE fid_c.child (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	d INT8 NULL,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_c
: string
| created
: string
| table
: string
| CREATE TABLE fid_c.created (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT unique_a UNIQUE WITHOUT INDEX (a)
| )
< row
: string
| fid_c
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_c.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_c
: string
| keyless2
: string
| table
: string
| CREATE TABLE fid_c.keyless2 (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless2_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN fid_c.keyless2.rowid IS 'after';
| COMMENT ON INDEX fid_c.keyless2@keyless2_pkey IS 'after';
| COMMENT ON CONSTRAINT keyless2_pkey ON fid_c.keyless2 IS 'after'
< row
: string
| fid_c
: string
| numbered
: string
| table
: string
| CREATE TABLE fid_c.numbered (
| 	id INT8 NOT NULL,
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (PER NODE CACHE 6),
| 	m INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (VIRTUAL),
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_c
: string
| numbered_m_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_c.numbered_m_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| fid_c
: string
| numbered_n_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_c.numbered_n_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 6
< row
: string
| fid_c
: string
| t
: string
| table
: string
| CREATE TABLE fid_c.t (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	c INT8 NULL,
| 	d INT8 NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX indexed (c ASC),
| 	CONSTRAINT kept UNIQUE WITHOUT INDEX (a),
| 	CONSTRAINT changed UNIQUE WITHOUT INDEX (b) WHERE a > 0:::INT8,
| 	CONSTRAINT unindexed UNIQUE WITHOUT INDEX (a, c),
| 	CONSTRAINT added UNIQUE WITHOUT INDEX (d)
| );
| COMMENT ON CONSTRAINT indexed ON fid_c.t IS 'after';
| COMMENT ON CONSTRAINT kept ON fid_c.t IS 'after';
| COMMENT ON CONSTRAINT added ON fid_c.t IS 'after'
< row
: string
| fid_c
: string
| to_default
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_default MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 1
< row
: string
| fid_c
: string
| to_node
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_node MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 9
< row
: string
| fid_c
: string
| to_session
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_session MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 5
< row
: string
| fid_c
: string
| to_virtual
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_virtual MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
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
| fid_c
: string
| child
: string
| child_d_fkey
: string
| fid_c
: string
| t
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (d) REFERENCES fid_c.t(d)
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
| fid_c
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| keyless2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| numbered
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| t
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
| fid_c
: string
| numbered_m_seq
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
| m
< row
: string
| fid_c
: string
| numbered_n_seq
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
| n
< row
: string
| fid_c
: string
| to_default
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
| fid_c
: string
| to_node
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
| fid_c
: string
| to_session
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
| fid_c
: string
| to_virtual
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
> exec
| DROP SCHEMA IF EXISTS "fid_c" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_c;
< ok 0 -
> exec
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE TABLE fid_c.t (
|     id INT8 PRIMARY KEY,
|     a INT8,
|     b INT8,
|     c INT8,
|     gone INT8,
|     CONSTRAINT dropped UNIQUE WITHOUT INDEX (a, b),
|     CONSTRAINT kept UNIQUE WITHOUT INDEX (a),
|     CONSTRAINT changed UNIQUE WITHOUT INDEX (b),
|     CONSTRAINT indexed UNIQUE WITHOUT INDEX (c),
|     CONSTRAINT unindexed UNIQUE (c, a),
|     CONSTRAINT with_column UNIQUE WITHOUT INDEX (gone)
| );
< ok 0 -
> exec
| COMMENT ON CONSTRAINT kept ON fid_c.t IS 'before';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT t_pkey ON fid_c.t IS 'before';
< ok 0 -
> exec
| CREATE TABLE fid_c.child (id INT8 PRIMARY KEY, b INT8 REFERENCES fid_c.t (b));
< ok 0 -
> exec
| CREATE TABLE fid_c.keyless (a INT8);
< ok 0 -
> exec
| COMMENT ON COLUMN fid_c.keyless.rowid IS 'before';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT keyless_pkey ON fid_c.keyless IS 'before';
< ok 0 -
> exec
| COMMENT ON INDEX fid_c.keyless@keyless_pkey IS 'before';
< ok 0 -
> exec
| CREATE TABLE fid_c.keyless2 (a INT8);
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_node CACHE 3;
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_session PER NODE CACHE 7;
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_default PER NODE CACHE 7;
< ok 0 -
> exec
| CREATE SEQUENCE fid_c.to_virtual;
< ok 0 -
> exec
| CREATE TABLE fid_c.numbered (id INT8 PRIMARY KEY, n INT8 GENERATED BY DEFAULT AS IDENTITY (CACHE 4), m INT8 GENERATED BY DEFAULT AS IDENTITY);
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
| omni_testmigrationfidelity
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
| fid_c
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
| fid_c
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
| fid_c
: string
| child
: string
| b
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
| fid_c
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
| fid_c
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
| before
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
| fid_c
: string
| keyless2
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
| fid_c
: string
| keyless2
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
| fid_c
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
| fid_c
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
| nextval('fid_c.numbered_n_seq'::REGCLASS)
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
| fid_c
: string
| numbered
: string
| m
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_c.numbered_m_seq'::REGCLASS)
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
| fid_c
: string
| t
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
| fid_c
: string
| t
: string
| a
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
| fid_c
: string
| t
: string
| b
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
| fid_c
: string
| t
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_c
: string
| t
: string
| gone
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
| fid_c
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testmigrationfidelity.fid_c.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_c.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testmigrationfidelity.fid_c.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_c.keyless (rowid ASC)
: string
| PRIMARY KEY
: string
| before
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: string
| CREATE UNIQUE INDEX keyless2_pkey ON omni_testmigrationfidelity.fid_c.keyless2 USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless2_pkey ON fid_c.keyless2 (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON omni_testmigrationfidelity.fid_c.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON fid_c.numbered (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testmigrationfidelity.fid_c.t USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON fid_c.t (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| t
: string
| unindexed
: string
| CREATE UNIQUE INDEX unindexed ON omni_testmigrationfidelity.fid_c.t USING btree (c ASC, a ASC)
: string
| CREATE UNIQUE INDEX unindexed ON fid_c.t (c ASC, a ASC)
: null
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
| fid_c
: string
| keyless
: string
| keyless_pkey
: bool false
: string
| PRIMARY KEY (rowid ASC)
: bool true
: string
| before
< row
: string
| fid_c
: string
| t
: string
| changed
: bool true
: string
| UNIQUE WITHOUT INDEX (b)
: bool true
: null
< row
: string
| fid_c
: string
| t
: string
| dropped
: bool true
: string
| UNIQUE WITHOUT INDEX (a, b)
: bool true
: null
< row
: string
| fid_c
: string
| t
: string
| indexed
: bool true
: string
| UNIQUE WITHOUT INDEX (c)
: bool true
: null
< row
: string
| fid_c
: string
| t
: string
| kept
: bool true
: string
| UNIQUE WITHOUT INDEX (a)
: bool true
: string
| before
< row
: string
| fid_c
: string
| t
: string
| t_pkey
: bool false
: string
| PRIMARY KEY (id ASC)
: bool true
: string
| before
< row
: string
| fid_c
: string
| t
: string
| with_column
: bool true
: string
| UNIQUE WITHOUT INDEX (gone)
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
| fid_c
: string
| child
: string
| child_b_fkey
: string
| b
< row
: string
| fid_c
: string
| child
: string
| child_pkey
: string
| id
< row
: string
| fid_c
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: string
| rowid
< row
: string
| fid_c
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| fid_c
: string
| numbered_m_seq
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| t
: string
| changed
: string
| b
< row
: string
| fid_c
: string
| t
: string
| dropped
: string
| a
< row
: string
| fid_c
: string
| t
: string
| dropped
: string
| b
< row
: string
| fid_c
: string
| t
: string
| indexed
: string
| c
< row
: string
| fid_c
: string
| t
: string
| kept
: string
| a
< row
: string
| fid_c
: string
| t
: string
| t_pkey
: string
| id
< row
: string
| fid_c
: string
| t
: string
| unindexed
: string
| c
< row
: string
| fid_c
: string
| t
: string
| unindexed
: string
| a
< row
: string
| fid_c
: string
| t
: string
| with_column
: string
| gone
< row
: string
| fid_c
: string
| to_default
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_node
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_session
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_virtual
: string
| primary
: string
| value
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
| fid_c
: string
| child
: string
| table
: string
| CREATE TABLE fid_c.child (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_c
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_c.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN fid_c.keyless.rowid IS 'before';
| COMMENT ON INDEX fid_c.keyless@keyless_pkey IS 'before';
| COMMENT ON CONSTRAINT keyless_pkey ON fid_c.keyless IS 'before'
< row
: string
| fid_c
: string
| keyless2
: string
| table
: string
| CREATE TABLE fid_c.keyless2 (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless2_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_c
: string
| numbered
: string
| table
: string
| CREATE TABLE fid_c.numbered (
| 	id INT8 NOT NULL,
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (CACHE 4),
| 	m INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_c
: string
| numbered_n_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_c.numbered_n_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 4
< row
: string
| fid_c
: string
| t
: string
| table
: string
| CREATE TABLE fid_c.t (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	c INT8 NULL,
| 	gone INT8 NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX unindexed (c ASC, a ASC),
| 	CONSTRAINT dropped UNIQUE WITHOUT INDEX (a, b),
| 	CONSTRAINT kept UNIQUE WITHOUT INDEX (a),
| 	CONSTRAINT changed UNIQUE WITHOUT INDEX (b),
| 	CONSTRAINT indexed UNIQUE WITHOUT INDEX (c),
| 	CONSTRAINT with_column UNIQUE WITHOUT INDEX (gone)
| );
| COMMENT ON CONSTRAINT t_pkey ON fid_c.t IS 'before';
| COMMENT ON CONSTRAINT kept ON fid_c.t IS 'before'
< row
: string
| fid_c
: string
| to_default
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_default MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 7
< row
: string
| fid_c
: string
| to_node
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_node MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 3
< row
: string
| fid_c
: string
| to_session
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_session MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 7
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
| fid_c
: string
| child
: string
| child_b_fkey
: string
| fid_c
: string
| t
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (b) REFERENCES fid_c.t(b)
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
| fid_c
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| keyless2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| numbered
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| t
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
| fid_c
: string
| numbered_m_seq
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
| m
< row
: string
| fid_c
: string
| numbered_n_seq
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
| n
< row
: string
| fid_c
: string
| to_default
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
| fid_c
: string
| to_node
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
| fid_c
: string
| to_session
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
| fid_c
: string
| to_virtual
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
> exec
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| ALTER TABLE "fid_c"."child" DROP CONSTRAINT "child_b_fkey";
< ok 0 -
> exec
| DROP INDEX "fid_c"."t"@"unindexed" CASCADE;
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" DROP CONSTRAINT "changed";
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" DROP CONSTRAINT "dropped";
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" DROP CONSTRAINT "indexed";
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" DROP CONSTRAINT "with_column";
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" DROP COLUMN "gone";
< ok 0 -
> exec
| ALTER SEQUENCE "fid_c"."to_default" PER NODE CACHE 1;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_c"."to_node" CACHE 1 PER NODE CACHE 9;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_c"."to_session" CACHE 5;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_c"."to_virtual" VIRTUAL;
< ok 0 -
> exec
| ALTER TABLE "fid_c"."child" ADD COLUMN "d" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_c"."numbered" ALTER COLUMN "n" SET CACHE 1;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_c"."numbered_n_seq" PER NODE CACHE 6;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_c"."numbered_m_seq" VIRTUAL;
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" ADD COLUMN "d" bigint;
< ok 0 -
> exec
| CREATE TABLE "fid_c"."created" (
|     "id" bigint NOT NULL,
|     "a" bigint,
|     CONSTRAINT "created_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER TABLE "fid_c"."created" ADD CONSTRAINT "unique_a" UNIQUE WITHOUT INDEX (a);
< ok 0 -
> exec
| CREATE UNIQUE INDEX indexed ON fid_c.t (c ASC);
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" ADD CONSTRAINT "added" UNIQUE WITHOUT INDEX (d);
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" ADD CONSTRAINT "changed" UNIQUE WITHOUT INDEX (b) WHERE a > 0;
< ok 0 -
> exec
| ALTER TABLE "fid_c"."t" ADD CONSTRAINT "unindexed" UNIQUE WITHOUT INDEX (c, a);
< ok 0 -
> exec
| ALTER TABLE "fid_c"."child"
|     ADD CONSTRAINT "child_d_fkey" FOREIGN KEY ("d")
|     REFERENCES "fid_c"."t" ("d");
< ok 0 -
> exec
| COMMENT ON INDEX "fid_c"."keyless"@"keyless_pkey" IS NULL;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "keyless_pkey" ON "fid_c"."keyless" IS NULL;
< ok 0 -
> exec
| COMMENT ON COLUMN "fid_c"."keyless"."rowid" IS NULL;
< ok 0 -
> exec
| COMMENT ON INDEX "fid_c"."keyless2"@"keyless2_pkey" IS 'after';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "keyless2_pkey" ON "fid_c"."keyless2" IS 'after';
< ok 0 -
> exec
| COMMENT ON COLUMN "fid_c"."keyless2"."rowid" IS 'after';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "indexed" ON "fid_c"."t" IS 'after';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "t_pkey" ON "fid_c"."t" IS NULL;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "added" ON "fid_c"."t" IS 'after';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "kept" ON "fid_c"."t" IS 'after';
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
| omni_testmigrationfidelity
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
| fid_c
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
| fid_c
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
| fid_c
: string
| child
: string
| b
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
| fid_c
: string
| child
: string
| d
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
| fid_c
: string
| created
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
| fid_c
: string
| created
: string
| a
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
| fid_c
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
| fid_c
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
| fid_c
: string
| keyless2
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
| fid_c
: string
| keyless2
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
| after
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
| fid_c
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
| fid_c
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
| nextval('fid_c.numbered_n_seq'::REGCLASS)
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
| fid_c
: string
| numbered
: string
| m
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_c.numbered_m_seq'::REGCLASS)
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
| fid_c
: string
| t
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
| fid_c
: string
| t
: string
| a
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
| fid_c
: string
| t
: string
| b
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
| fid_c
: string
| t
: string
| c
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_c
: string
| t
: string
| d
: string
| bigint
: null
: int64 64
: int64 0
: int64 6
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
| fid_c
: string
| child
: string
| child_pkey
: string
| CREATE UNIQUE INDEX child_pkey ON omni_testmigrationfidelity.fid_c.child USING btree (id ASC)
: string
| CREATE UNIQUE INDEX child_pkey ON fid_c.child (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| created
: string
| created_pkey
: string
| CREATE UNIQUE INDEX created_pkey ON omni_testmigrationfidelity.fid_c.created USING btree (id ASC)
: string
| CREATE UNIQUE INDEX created_pkey ON fid_c.created (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testmigrationfidelity.fid_c.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_c.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: string
| CREATE UNIQUE INDEX keyless2_pkey ON omni_testmigrationfidelity.fid_c.keyless2 USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless2_pkey ON fid_c.keyless2 (rowid ASC)
: string
| PRIMARY KEY
: string
| after
< row
: string
| fid_c
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON omni_testmigrationfidelity.fid_c.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON fid_c.numbered (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_c
: string
| t
: string
| indexed
: string
| CREATE UNIQUE INDEX indexed ON omni_testmigrationfidelity.fid_c.t USING btree (c ASC)
: string
| CREATE UNIQUE INDEX indexed ON fid_c.t (c ASC)
: null
: null
< row
: string
| fid_c
: string
| t
: string
| t_pkey
: string
| CREATE UNIQUE INDEX t_pkey ON omni_testmigrationfidelity.fid_c.t USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_pkey ON fid_c.t (id ASC)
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
| fid_c
: string
| created
: string
| unique_a
: bool true
: string
| UNIQUE WITHOUT INDEX (a)
: bool true
: null
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: bool false
: string
| PRIMARY KEY (rowid ASC)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| added
: bool true
: string
| UNIQUE WITHOUT INDEX (d)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| changed
: bool true
: string
| UNIQUE WITHOUT INDEX (b) WHERE (a > 0)
: bool true
: null
< row
: string
| fid_c
: string
| t
: string
| indexed
: bool false
: string
| UNIQUE (c ASC)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| kept
: bool true
: string
| UNIQUE WITHOUT INDEX (a)
: bool true
: string
| after
< row
: string
| fid_c
: string
| t
: string
| unindexed
: bool true
: string
| UNIQUE WITHOUT INDEX (c, a)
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
| fid_c
: string
| child
: string
| child_d_fkey
: string
| d
< row
: string
| fid_c
: string
| child
: string
| child_pkey
: string
| id
< row
: string
| fid_c
: string
| created
: string
| created_pkey
: string
| id
< row
: string
| fid_c
: string
| created
: string
| unique_a
: string
| a
< row
: string
| fid_c
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| fid_c
: string
| keyless2
: string
| keyless2_pkey
: string
| rowid
< row
: string
| fid_c
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| fid_c
: string
| numbered_m_seq
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| t
: string
| added
: string
| d
< row
: string
| fid_c
: string
| t
: string
| changed
: string
| b
< row
: string
| fid_c
: string
| t
: string
| indexed
: string
| c
< row
: string
| fid_c
: string
| t
: string
| kept
: string
| a
< row
: string
| fid_c
: string
| t
: string
| t_pkey
: string
| id
< row
: string
| fid_c
: string
| t
: string
| unindexed
: string
| c
< row
: string
| fid_c
: string
| t
: string
| unindexed
: string
| a
< row
: string
| fid_c
: string
| to_default
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_node
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_session
: string
| primary
: string
| value
< row
: string
| fid_c
: string
| to_virtual
: string
| primary
: string
| value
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
| fid_c
: string
| child
: string
| table
: string
| CREATE TABLE fid_c.child (
| 	id INT8 NOT NULL,
| 	b INT8 NULL,
| 	d INT8 NULL,
| 	CONSTRAINT child_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_c
: string
| created
: string
| table
: string
| CREATE TABLE fid_c.created (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	CONSTRAINT created_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT unique_a UNIQUE WITHOUT INDEX (a)
| )
< row
: string
| fid_c
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_c.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_c
: string
| keyless2
: string
| table
: string
| CREATE TABLE fid_c.keyless2 (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless2_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN fid_c.keyless2.rowid IS 'after';
| COMMENT ON INDEX fid_c.keyless2@keyless2_pkey IS 'after';
| COMMENT ON CONSTRAINT keyless2_pkey ON fid_c.keyless2 IS 'after'
< row
: string
| fid_c
: string
| numbered
: string
| table
: string
| CREATE TABLE fid_c.numbered (
| 	id INT8 NOT NULL,
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1),
| 	m INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_c
: string
| numbered_m_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_c.numbered_m_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| fid_c
: string
| numbered_n_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_c.numbered_n_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 6
< row
: string
| fid_c
: string
| t
: string
| table
: string
| CREATE TABLE fid_c.t (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	c INT8 NULL,
| 	d INT8 NULL,
| 	CONSTRAINT t_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX indexed (c ASC),
| 	CONSTRAINT kept UNIQUE WITHOUT INDEX (a),
| 	CONSTRAINT added UNIQUE WITHOUT INDEX (d),
| 	CONSTRAINT changed UNIQUE WITHOUT INDEX (b) WHERE a > 0:::INT8,
| 	CONSTRAINT unindexed UNIQUE WITHOUT INDEX (a, c)
| );
| COMMENT ON CONSTRAINT kept ON fid_c.t IS 'after';
| COMMENT ON CONSTRAINT indexed ON fid_c.t IS 'after';
| COMMENT ON CONSTRAINT added ON fid_c.t IS 'after'
< row
: string
| fid_c
: string
| to_default
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_default MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 1
< row
: string
| fid_c
: string
| to_node
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_node MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 9
< row
: string
| fid_c
: string
| to_session
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_session MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 5
< row
: string
| fid_c
: string
| to_virtual
: string
| sequence
: string
| CREATE SEQUENCE fid_c.to_virtual MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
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
| fid_c
: string
| child
: string
| child_d_fkey
: string
| fid_c
: string
| t
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (d) REFERENCES fid_c.t(d)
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
| fid_c
: string
| child
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| created
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| keyless2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| numbered
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_c
: string
| t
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
| fid_c
: string
| numbered_m_seq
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
| m
< row
: string
| fid_c
: string
| numbered_n_seq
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
| n
< row
: string
| fid_c
: string
| to_default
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
| fid_c
: string
| to_node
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
| fid_c
: string
| to_session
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
| fid_c
: string
| to_virtual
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
> exec
| DROP SCHEMA IF EXISTS "fid_c" CASCADE;
< ok 0 -
> exec ^
< ok 0 -
> exec
| CREATE SCHEMA fid_g;
< ok 0 -
> exec
| CREATE TABLE fid_g.log (op STRING);
< ok 0 -
> exec
| CREATE SEQUENCE fid_g.numbers;
< ok 0 -
> exec
| CREATE TABLE fid_g.docs (id INT8 PRIMARY KEY, owner STRING, size INT8, n INT8 NOT NULL DEFAULT nextval('fid_g.numbers'));
< ok 0 -
> exec
| CREATE FUNCTION fid_g.log_it() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN INSERT INTO fid_g.log VALUES (TG_OP); RETURN NEW; END $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_g.replaced() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN OLD; END $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_g.may(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'y' $$;
< ok 0 -
> exec
| CREATE TRIGGER kept AFTER UPDATE ON fid_g.docs FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
< ok 0 -
> exec
| CREATE POLICY kept ON fid_g.docs FOR SELECT USING (fid_g.may(owner));
< ok 0 -
> exec
| CREATE POLICY on_column ON fid_g.docs FOR UPDATE USING (n > 0);
< ok 0 -
> exec
| CREATE POLICY on_type ON fid_g.docs FOR INSERT WITH CHECK (size > 0);
< ok 0 -
> exec
| CREATE TABLE fid_g.notes (id INT8 PRIMARY KEY, body STRING);
< ok 0 -
> exec
| CREATE TRIGGER replaced BEFORE INSERT ON fid_g.notes FOR EACH ROW EXECUTE FUNCTION fid_g.replaced();
< ok 0 -
> exec
| CREATE TRIGGER changed BEFORE UPDATE ON fid_g.notes FOR EACH ROW WHEN ((NEW).id > 1) EXECUTE FUNCTION fid_g.log_it();
< ok 0 -
> exec
| CREATE POLICY changed ON fid_g.notes AS RESTRICTIVE USING (id > 1);
< ok 0 -
> exec
| ALTER TABLE fid_g.notes ENABLE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE TABLE fid_g.new_table (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| ALTER TABLE fid_g.new_table ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE POLICY p ON fid_g.new_table USING (id > 0);
< ok 0 -
> exec
| CREATE TRIGGER t AFTER INSERT ON fid_g.new_table FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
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
| omni_testmigrationfidelity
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
| fid_g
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
| fid_g
: string
| docs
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
| fid_g
: string
| docs
: string
| owner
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
| fid_g
: string
| docs
: string
| size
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
| fid_g
: string
| docs
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
: string
| nextval('fid_g.numbers'::REGCLASS)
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
| fid_g
: string
| log
: string
| op
: string
| text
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
| fid_g
: string
| log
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
| fid_g
: string
| new_table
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
| fid_g
: string
| notes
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
| fid_g
: string
| notes
: string
| body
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
| fid_g
: string
| docs
: string
| docs_pkey
: string
| CREATE UNIQUE INDEX docs_pkey ON omni_testmigrationfidelity.fid_g.docs USING btree (id ASC)
: string
| CREATE UNIQUE INDEX docs_pkey ON fid_g.docs (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| log
: string
| log_pkey
: string
| CREATE UNIQUE INDEX log_pkey ON omni_testmigrationfidelity.fid_g.log USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX log_pkey ON fid_g.log (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| new_table
: string
| new_table_pkey
: string
| CREATE UNIQUE INDEX new_table_pkey ON omni_testmigrationfidelity.fid_g.new_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX new_table_pkey ON fid_g.new_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| notes
: string
| notes_pkey
: string
| CREATE UNIQUE INDEX notes_pkey ON omni_testmigrationfidelity.fid_g.notes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX notes_pkey ON fid_g.notes (id ASC)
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
| fid_g
: string
| docs
: string
| table
: string
| CREATE TABLE fid_g.docs (
| 	id INT8 NOT NULL,
| 	owner STRING NULL,
| 	size INT8 NULL,
| 	n INT8 NOT NULL DEFAULT nextval('fid_g.numbers'::REGCLASS),
| 	CONSTRAINT docs_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_g
: string
| log
: string
| table
: string
| CREATE TABLE fid_g.log (
| 	op STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT log_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_g
: string
| new_table
: string
| table
: string
| CREATE TABLE fid_g.new_table (
| 	id INT8 NOT NULL,
| 	CONSTRAINT new_table_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_g
: string
| notes
: string
| table
: string
| CREATE TABLE fid_g.notes (
| 	id INT8 NOT NULL,
| 	body STRING NULL,
| 	CONSTRAINT notes_pkey PRIMARY KEY (id ASC)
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
| fid_g
: string
| docs
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_g
: string
| log
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_g
: string
| new_table
: int64 0
: null
: null
: bool true
: bool true
< row
: string
| fid_g
: string
| notes
: int64 0
: null
: null
: bool true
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
< row
: string
| fid_g
: string
| docs
: string
| kept
: bool false
: string
| ["public"]
: string
| SELECT
: string
| fid_g.may(owner)
: null
< row
: string
| fid_g
: string
| docs
: string
| on_column
: bool false
: string
| ["public"]
: string
| UPDATE
: string
| n > 0:::INT8
: null
< row
: string
| fid_g
: string
| docs
: string
| on_type
: bool false
: string
| ["public"]
: string
| INSERT
: null
: string
| size > 0:::INT8
< row
: string
| fid_g
: string
| new_table
: string
| p
: bool false
: string
| ["public"]
: string
| ALL
: string
| id > 0:::INT8
: null
< row
: string
| fid_g
: string
| notes
: string
| changed
: bool true
: string
| ["public"]
: string
| ALL
: string
| id > 1:::INT8
: null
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
| fid_g
: string
| log_it
: string
| log_it()
: string
| CREATE FUNCTION fid_g.log_it()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	INSERT INTO fid_g.log VALUES (tg_op);
| 	RETURN new;
| 	END;
| $$
< row
: string
| fid_g
: string
| may
: string
| may(text)
: string
| CREATE FUNCTION fid_g.may(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'y';
| $$
< row
: string
| fid_g
: string
| replaced
: string
| replaced()
: string
| CREATE FUNCTION fid_g.replaced()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN old;
| 	END;
| $$
> query
|
| SELECT n.nspname, c.relname, has_table_privilege(c.oid, 'SELECT, INSERT, UPDATE, DELETE')
| FROM pg_catalog.pg_class c
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'r' AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "has_table_privilege" "BOOL"
< row
: string
| fid_g
: string
| docs
: bool true
< row
: string
| fid_g
: string
| log
: bool true
< row
: string
| fid_g
: string
| new_table
: bool true
< row
: string
| fid_g
: string
| notes
: bool true
> query
| SELECT * FROM (SELECT 0, trigger_name FROM [SHOW TRIGGERS FROM fid_g.docs] UNION ALL SELECT 1, trigger_name FROM [SHOW TRIGGERS FROM fid_g.log] UNION ALL SELECT 2, trigger_name FROM [SHOW TRIGGERS FROM fid_g.new_table] UNION ALL SELECT 3, trigger_name FROM [SHOW TRIGGERS FROM fid_g.notes]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| kept
< row
: int64 2
: string
| t
< row
: int64 3
: string
| changed
< row
: int64 3
: string
| replaced
> query
| SELECT * FROM (SELECT 0, create_statement FROM [SHOW CREATE TRIGGER kept ON fid_g.docs] UNION ALL SELECT 1, create_statement FROM [SHOW CREATE TRIGGER t ON fid_g.new_table] UNION ALL SELECT 2, create_statement FROM [SHOW CREATE TRIGGER changed ON fid_g.notes] UNION ALL SELECT 3, create_statement FROM [SHOW CREATE TRIGGER replaced ON fid_g.notes]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| CREATE TRIGGER kept AFTER UPDATE ON omni_testmigrationfidelity.fid_g.docs FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 1
: string
| CREATE TRIGGER t AFTER INSERT ON omni_testmigrationfidelity.fid_g.new_table FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 2
: string
| CREATE TRIGGER changed BEFORE UPDATE ON omni_testmigrationfidelity.fid_g.notes FOR EACH ROW WHEN (new).id > 1:::INT8 EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 3
: string
| CREATE TRIGGER replaced BEFORE INSERT ON omni_testmigrationfidelity.fid_g.notes FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.replaced()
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
| fid_g
: string
| numbers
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
> exec
| DROP SCHEMA IF EXISTS "fid_g" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_g;
< ok 0 -
> exec
| CREATE TABLE fid_g.log (op STRING);
< ok 0 -
> exec
| CREATE TABLE fid_g.docs (id INT8 PRIMARY KEY, owner STRING, legacy INT8, size INT4);
< ok 0 -
> exec
| INSERT INTO fid_g.docs VALUES (1, 'a', 1, 1), (2, 'b', 2, 2);
< ok 2 -
> exec
| CREATE FUNCTION fid_g.log_it() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN INSERT INTO fid_g.log VALUES (TG_OP); RETURN NEW; END $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_g.replaced() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN NEW; END $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_g.gone() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN NEW; END $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_g.may(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'x' $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_g.may_gone(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'x' $$;
< ok 0 -
> exec
| CREATE TRIGGER kept AFTER UPDATE ON fid_g.docs FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
< ok 0 -
> exec
| CREATE TRIGGER dropped BEFORE DELETE ON fid_g.docs FOR EACH ROW EXECUTE FUNCTION fid_g.gone();
< ok 0 -
> exec
| ALTER TABLE fid_g.docs ENABLE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE POLICY kept ON fid_g.docs FOR SELECT USING (fid_g.may(owner));
< ok 0 -
> exec
| CREATE POLICY dropped ON fid_g.docs FOR DELETE USING (fid_g.may_gone(owner));
< ok 0 -
> exec
| CREATE POLICY on_column ON fid_g.docs FOR UPDATE USING (legacy > 0);
< ok 0 -
> exec
| CREATE POLICY on_type ON fid_g.docs FOR INSERT WITH CHECK (size > 0);
< ok 0 -
> exec
| CREATE TABLE fid_g.notes (id INT8 PRIMARY KEY, body STRING);
< ok 0 -
> exec
| CREATE TRIGGER replaced BEFORE INSERT ON fid_g.notes FOR EACH ROW EXECUTE FUNCTION fid_g.replaced();
< ok 0 -
> exec
| CREATE TRIGGER changed BEFORE UPDATE ON fid_g.notes FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
< ok 0 -
> exec
| CREATE POLICY changed ON fid_g.notes USING (id > 0);
< ok 0 -
> exec
| ALTER TABLE fid_g.notes FORCE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE TABLE fid_g.old_table (id INT8 PRIMARY KEY, owner STRING);
< ok 0 -
> exec
| CREATE TRIGGER t BEFORE INSERT ON fid_g.old_table FOR EACH ROW EXECUTE FUNCTION fid_g.gone();
< ok 0 -
> exec
| CREATE POLICY p ON fid_g.old_table USING (fid_g.may_gone(owner));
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
| omni_testmigrationfidelity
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
| fid_g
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
| fid_g
: string
| docs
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
| fid_g
: string
| docs
: string
| owner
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
| fid_g
: string
| docs
: string
| legacy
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
| fid_g
: string
| docs
: string
| size
: string
| integer
: null
: int64 32
: int64 0
: int64 4
: null
: string
| YES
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
|
< row
: string
| fid_g
: string
| log
: string
| op
: string
| text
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
| fid_g
: string
| log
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
| fid_g
: string
| notes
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
| fid_g
: string
| notes
: string
| body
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
| fid_g
: string
| old_table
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
| fid_g
: string
| old_table
: string
| owner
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
| fid_g
: string
| docs
: string
| docs_pkey
: string
| CREATE UNIQUE INDEX docs_pkey ON omni_testmigrationfidelity.fid_g.docs USING btree (id ASC)
: string
| CREATE UNIQUE INDEX docs_pkey ON fid_g.docs (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| log
: string
| log_pkey
: string
| CREATE UNIQUE INDEX log_pkey ON omni_testmigrationfidelity.fid_g.log USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX log_pkey ON fid_g.log (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| notes
: string
| notes_pkey
: string
| CREATE UNIQUE INDEX notes_pkey ON omni_testmigrationfidelity.fid_g.notes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX notes_pkey ON fid_g.notes (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| old_table
: string
| old_table_pkey
: string
| CREATE UNIQUE INDEX old_table_pkey ON omni_testmigrationfidelity.fid_g.old_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX old_table_pkey ON fid_g.old_table (id ASC)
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
| fid_g
: string
| docs
: string
| table
: string
| CREATE TABLE fid_g.docs (
| 	id INT8 NOT NULL,
| 	owner STRING NULL,
| 	legacy INT8 NULL,
| 	size INT4 NULL,
| 	CONSTRAINT docs_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_g
: string
| log
: string
| table
: string
| CREATE TABLE fid_g.log (
| 	op STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT log_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_g
: string
| notes
: string
| table
: string
| CREATE TABLE fid_g.notes (
| 	id INT8 NOT NULL,
| 	body STRING NULL,
| 	CONSTRAINT notes_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_g
: string
| old_table
: string
| table
: string
| CREATE TABLE fid_g.old_table (
| 	id INT8 NOT NULL,
| 	owner STRING NULL,
| 	CONSTRAINT old_table_pkey PRIMARY KEY (id ASC)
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
| fid_g
: string
| docs
: int64 0
: null
: null
: bool true
: bool false
< row
: string
| fid_g
: string
| log
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_g
: string
| notes
: int64 0
: null
: null
: bool false
: bool true
< row
: string
| fid_g
: string
| old_table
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
< row
: string
| fid_g
: string
| docs
: string
| dropped
: bool false
: string
| ["public"]
: string
| DELETE
: string
| fid_g.may_gone(owner)
: null
< row
: string
| fid_g
: string
| docs
: string
| kept
: bool false
: string
| ["public"]
: string
| SELECT
: string
| fid_g.may(owner)
: null
< row
: string
| fid_g
: string
| docs
: string
| on_column
: bool false
: string
| ["public"]
: string
| UPDATE
: string
| legacy > 0:::INT8
: null
< row
: string
| fid_g
: string
| docs
: string
| on_type
: bool false
: string
| ["public"]
: string
| INSERT
: null
: string
| size > 0:::INT8
< row
: string
| fid_g
: string
| notes
: string
| changed
: bool false
: string
| ["public"]
: string
| ALL
: string
| id > 0:::INT8
: null
< row
: string
| fid_g
: string
| old_table
: string
| p
: bool false
: string
| ["public"]
: string
| ALL
: string
| fid_g.may_gone(owner)
: null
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
| fid_g
: string
| gone
: string
| gone()
: string
| CREATE FUNCTION fid_g.gone()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN new;
| 	END;
| $$
< row
: string
| fid_g
: string
| log_it
: string
| log_it()
: string
| CREATE FUNCTION fid_g.log_it()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	INSERT INTO fid_g.log VALUES (tg_op);
| 	RETURN new;
| 	END;
| $$
< row
: string
| fid_g
: string
| may
: string
| may(text)
: string
| CREATE FUNCTION fid_g.may(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'x';
| $$
< row
: string
| fid_g
: string
| may_gone
: string
| may_gone(text)
: string
| CREATE FUNCTION fid_g.may_gone(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'x';
| $$
< row
: string
| fid_g
: string
| replaced
: string
| replaced()
: string
| CREATE FUNCTION fid_g.replaced()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN new;
| 	END;
| $$
> query
|
| SELECT n.nspname, c.relname, has_table_privilege(c.oid, 'SELECT, INSERT, UPDATE, DELETE')
| FROM pg_catalog.pg_class c
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'r' AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "has_table_privilege" "BOOL"
< row
: string
| fid_g
: string
| docs
: bool true
< row
: string
| fid_g
: string
| log
: bool true
< row
: string
| fid_g
: string
| notes
: bool true
< row
: string
| fid_g
: string
| old_table
: bool true
> query
| SELECT * FROM (SELECT 0, trigger_name FROM [SHOW TRIGGERS FROM fid_g.docs] UNION ALL SELECT 1, trigger_name FROM [SHOW TRIGGERS FROM fid_g.log] UNION ALL SELECT 2, trigger_name FROM [SHOW TRIGGERS FROM fid_g.notes] UNION ALL SELECT 3, trigger_name FROM [SHOW TRIGGERS FROM fid_g.old_table]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| dropped
< row
: int64 0
: string
| kept
< row
: int64 2
: string
| changed
< row
: int64 2
: string
| replaced
< row
: int64 3
: string
| t
> query
| SELECT * FROM (SELECT 0, create_statement FROM [SHOW CREATE TRIGGER dropped ON fid_g.docs] UNION ALL SELECT 1, create_statement FROM [SHOW CREATE TRIGGER kept ON fid_g.docs] UNION ALL SELECT 2, create_statement FROM [SHOW CREATE TRIGGER changed ON fid_g.notes] UNION ALL SELECT 3, create_statement FROM [SHOW CREATE TRIGGER replaced ON fid_g.notes] UNION ALL SELECT 4, create_statement FROM [SHOW CREATE TRIGGER t ON fid_g.old_table]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| CREATE TRIGGER dropped BEFORE DELETE ON omni_testmigrationfidelity.fid_g.docs FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.gone()
< row
: int64 1
: string
| CREATE TRIGGER kept AFTER UPDATE ON omni_testmigrationfidelity.fid_g.docs FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 2
: string
| CREATE TRIGGER changed BEFORE UPDATE ON omni_testmigrationfidelity.fid_g.notes FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 3
: string
| CREATE TRIGGER replaced BEFORE INSERT ON omni_testmigrationfidelity.fid_g.notes FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.replaced()
< row
: int64 4
: string
| CREATE TRIGGER t BEFORE INSERT ON omni_testmigrationfidelity.fid_g.old_table FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.gone()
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
> exec
| DROP TRIGGER "dropped" ON "fid_g"."docs";
< ok 0 -
> exec
| DROP TRIGGER "kept" ON "fid_g"."docs";
< ok 0 -
> exec
| DROP POLICY "dropped" ON "fid_g"."docs";
< ok 0 -
> exec
| DROP POLICY "on_column" ON "fid_g"."docs";
< ok 0 -
> exec
| DROP POLICY "on_type" ON "fid_g"."docs";
< ok 0 -
> exec
| ALTER TABLE "fid_g"."docs" DISABLE ROW LEVEL SECURITY;
< ok 0 -
> exec
| DROP TRIGGER "changed" ON "fid_g"."notes";
< ok 0 -
> exec
| DROP TRIGGER "replaced" ON "fid_g"."notes";
< ok 0 -
> exec
| DROP POLICY "changed" ON "fid_g"."notes";
< ok 0 -
> exec
| ALTER TABLE "fid_g"."notes" NO FORCE ROW LEVEL SECURITY;
< ok 0 -
> exec
| DROP TRIGGER "t" ON "fid_g"."old_table";
< ok 0 -
> exec
| DROP POLICY "p" ON "fid_g"."old_table";
< ok 0 -
> exec
| DROP FUNCTION "fid_g"."gone"();
< ok 0 -
> exec
| DROP FUNCTION "fid_g"."may_gone"(text);
< ok 0 -
> exec
| DROP TABLE "fid_g"."old_table";
< ok 0 -
> exec
| ALTER TABLE "fid_g"."docs" DROP COLUMN "legacy";
< ok 0 -
> exec
| CREATE SEQUENCE "fid_g"."numbers"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| ALTER TABLE "fid_g"."docs" ALTER COLUMN "size" SET DATA TYPE bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_g"."docs" ADD COLUMN "n" bigint;
< ok 0 -
> exec
| ALTER TABLE "fid_g"."docs" ALTER COLUMN "n" SET DEFAULT nextval('fid_g.numbers'::REGCLASS);
< ok 0 -
> exec
| UPDATE "fid_g"."docs" SET "n" = nextval('fid_g.numbers'::REGCLASS) WHERE "n" IS NULL;
< ok 2 -
> exec
| ALTER TABLE "fid_g"."docs" ALTER COLUMN "n" SET NOT NULL;
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION fid_g.may(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'y';
| $$;
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION fid_g.replaced()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN old;
| 	END;
| $$;
< ok 0 -
> exec
| CREATE TABLE "fid_g"."new_table" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "new_table_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE POLICY "on_column" ON "fid_g"."docs" FOR UPDATE TO public USING (n > 0:::INT8);
< ok 0 -
> exec
| CREATE POLICY "on_type" ON "fid_g"."docs" FOR INSERT TO public WITH CHECK (size > 0:::INT8);
< ok 0 -
> exec
| CREATE TRIGGER kept AFTER UPDATE ON fid_g.docs FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
< ok 0 -
> exec
| CREATE POLICY "p" ON "fid_g"."new_table" FOR ALL TO public USING (id > 0:::INT8);
< ok 0 -
> exec
| ALTER TABLE "fid_g"."new_table" ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE TRIGGER t AFTER INSERT ON fid_g.new_table FOR EACH ROW EXECUTE FUNCTION fid_g.log_it();
< ok 0 -
> exec
| CREATE POLICY "changed" ON "fid_g"."notes" AS RESTRICTIVE FOR ALL TO public USING (id > 1:::INT8);
< ok 0 -
> exec
| ALTER TABLE "fid_g"."notes" ENABLE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE TRIGGER changed BEFORE UPDATE ON fid_g.notes FOR EACH ROW WHEN ((new).id > 1:::INT8) EXECUTE FUNCTION fid_g.log_it();
< ok 0 -
> exec
| CREATE TRIGGER replaced BEFORE INSERT ON fid_g.notes FOR EACH ROW EXECUTE FUNCTION fid_g.replaced();
< ok 0 -
> query
| SELECT op FROM fid_g.log
< result
< column "op" "TEXT"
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
| omni_testmigrationfidelity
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
| fid_g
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
| fid_g
: string
| docs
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
| fid_g
: string
| docs
: string
| owner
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
| fid_g
: string
| docs
: string
| size
: string
| bigint
: null
: int64 64
: int64 0
: int64 4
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
| fid_g
: string
| docs
: string
| n
: string
| bigint
: null
: int64 64
: int64 0
: int64 5
: string
| nextval('fid_g.numbers'::REGCLASS)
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
| fid_g
: string
| log
: string
| op
: string
| text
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
| fid_g
: string
| log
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
| fid_g
: string
| new_table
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
| fid_g
: string
| notes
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
| fid_g
: string
| notes
: string
| body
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
| fid_g
: string
| docs
: string
| docs_pkey
: string
| CREATE UNIQUE INDEX docs_pkey ON omni_testmigrationfidelity.fid_g.docs USING btree (id ASC)
: string
| CREATE UNIQUE INDEX docs_pkey ON fid_g.docs (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| log
: string
| log_pkey
: string
| CREATE UNIQUE INDEX log_pkey ON omni_testmigrationfidelity.fid_g.log USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX log_pkey ON fid_g.log (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| new_table
: string
| new_table_pkey
: string
| CREATE UNIQUE INDEX new_table_pkey ON omni_testmigrationfidelity.fid_g.new_table USING btree (id ASC)
: string
| CREATE UNIQUE INDEX new_table_pkey ON fid_g.new_table (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_g
: string
| notes
: string
| notes_pkey
: string
| CREATE UNIQUE INDEX notes_pkey ON omni_testmigrationfidelity.fid_g.notes USING btree (id ASC)
: string
| CREATE UNIQUE INDEX notes_pkey ON fid_g.notes (id ASC)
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
| fid_g
: string
| docs
: string
| table
: string
| CREATE TABLE fid_g.docs (
| 	id INT8 NOT NULL,
| 	owner STRING NULL,
| 	size INT8 NULL,
| 	n INT8 NOT NULL DEFAULT nextval('fid_g.numbers'::REGCLASS),
| 	CONSTRAINT docs_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_g
: string
| log
: string
| table
: string
| CREATE TABLE fid_g.log (
| 	op STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT log_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_g
: string
| new_table
: string
| table
: string
| CREATE TABLE fid_g.new_table (
| 	id INT8 NOT NULL,
| 	CONSTRAINT new_table_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_g
: string
| notes
: string
| table
: string
| CREATE TABLE fid_g.notes (
| 	id INT8 NOT NULL,
| 	body STRING NULL,
| 	CONSTRAINT notes_pkey PRIMARY KEY (id ASC)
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
| fid_g
: string
| docs
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_g
: string
| log
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_g
: string
| new_table
: int64 0
: null
: null
: bool true
: bool true
< row
: string
| fid_g
: string
| notes
: int64 0
: null
: null
: bool true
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
< row
: string
| fid_g
: string
| docs
: string
| kept
: bool false
: string
| ["public"]
: string
| SELECT
: string
| fid_g.may(owner)
: null
< row
: string
| fid_g
: string
| docs
: string
| on_column
: bool false
: string
| ["public"]
: string
| UPDATE
: string
| n > 0:::INT8
: null
< row
: string
| fid_g
: string
| docs
: string
| on_type
: bool false
: string
| ["public"]
: string
| INSERT
: null
: string
| size > 0:::INT8
< row
: string
| fid_g
: string
| new_table
: string
| p
: bool false
: string
| ["public"]
: string
| ALL
: string
| id > 0:::INT8
: null
< row
: string
| fid_g
: string
| notes
: string
| changed
: bool true
: string
| ["public"]
: string
| ALL
: string
| id > 1:::INT8
: null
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
| fid_g
: string
| log_it
: string
| log_it()
: string
| CREATE FUNCTION fid_g.log_it()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	INSERT INTO fid_g.log VALUES (tg_op);
| 	RETURN new;
| 	END;
| $$
< row
: string
| fid_g
: string
| may
: string
| may(text)
: string
| CREATE FUNCTION fid_g.may(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'y';
| $$
< row
: string
| fid_g
: string
| replaced
: string
| replaced()
: string
| CREATE FUNCTION fid_g.replaced()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN old;
| 	END;
| $$
> query
|
| SELECT n.nspname, c.relname, has_table_privilege(c.oid, 'SELECT, INSERT, UPDATE, DELETE')
| FROM pg_catalog.pg_class c
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'r' AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "has_table_privilege" "BOOL"
< row
: string
| fid_g
: string
| docs
: bool true
< row
: string
| fid_g
: string
| log
: bool true
< row
: string
| fid_g
: string
| new_table
: bool true
< row
: string
| fid_g
: string
| notes
: bool true
> query
| SELECT * FROM (SELECT 0, trigger_name FROM [SHOW TRIGGERS FROM fid_g.docs] UNION ALL SELECT 1, trigger_name FROM [SHOW TRIGGERS FROM fid_g.log] UNION ALL SELECT 2, trigger_name FROM [SHOW TRIGGERS FROM fid_g.new_table] UNION ALL SELECT 3, trigger_name FROM [SHOW TRIGGERS FROM fid_g.notes]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| kept
< row
: int64 2
: string
| t
< row
: int64 3
: string
| changed
< row
: int64 3
: string
| replaced
> query
| SELECT * FROM (SELECT 0, create_statement FROM [SHOW CREATE TRIGGER kept ON fid_g.docs] UNION ALL SELECT 1, create_statement FROM [SHOW CREATE TRIGGER t ON fid_g.new_table] UNION ALL SELECT 2, create_statement FROM [SHOW CREATE TRIGGER changed ON fid_g.notes] UNION ALL SELECT 3, create_statement FROM [SHOW CREATE TRIGGER replaced ON fid_g.notes]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| CREATE TRIGGER kept AFTER UPDATE ON omni_testmigrationfidelity.fid_g.docs FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 1
: string
| CREATE TRIGGER t AFTER INSERT ON omni_testmigrationfidelity.fid_g.new_table FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 2
: string
| CREATE TRIGGER changed BEFORE UPDATE ON omni_testmigrationfidelity.fid_g.notes FOR EACH ROW WHEN (new).id > 1:::INT8 EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.log_it()
< row
: int64 3
: string
| CREATE TRIGGER replaced BEFORE INSERT ON omni_testmigrationfidelity.fid_g.notes FOR EACH ROW EXECUTE FUNCTION omni_testmigrationfidelity.fid_g.replaced()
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
| fid_g
: string
| numbers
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
> exec
| DROP SCHEMA IF EXISTS "fid_g" CASCADE;
< ok 0 -
> exec ^
< ok 0 -
