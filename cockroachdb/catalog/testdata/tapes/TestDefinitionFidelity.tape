-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestDefinitionFidelity default#1
> exec
| CREATE SCHEMA fid_cols;
< ok 0 -
> exec
| COMMENT ON SCHEMA fid_cols IS 'columns';
< ok 0 -
> exec
| CREATE TYPE fid_cols.mood AS ENUM ('happy', 'sad', 'it''s complicated');
< ok 0 -
> exec
| CREATE TYPE fid_cols.address AS (street STRING, city VARCHAR(50), zip INT8);
< ok 0 -
> exec
| CREATE TABLE fid_cols.customers (
|     id INT8 PRIMARY KEY DEFAULT unique_rowid(),
|     alt_id INT8 UNIQUE,
|     email STRING NOT NULL,
|     name VARCHAR(50) COLLATE "en_US" NOT NULL DEFAULT 'anon',
|     mood fid_cols.mood DEFAULT 'happy',
|     home fid_cols.address,
|     tags STRING[] DEFAULT ARRAY[]::STRING[],
|     balance DECIMAL(12, 2) DEFAULT 0 CHECK (balance >= 0) CHECK (balance < 1000000),
|     ratio FLOAT8,
|     small INT2,
|     secret STRING NOT VISIBLE,
|     doc JSONB,
|     created TIMESTAMPTZ DEFAULT now(),
|     CONSTRAINT customers_email_check CHECK (email != ''),
|     CHECK (balance != 13)
| );
< ok 0 -
> exec
| COMMENT ON TABLE fid_cols.customers IS 'a customer';
< ok 0 -
> exec
| COMMENT ON COLUMN fid_cols.customers.email IS 'login';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT customers_email_check ON fid_cols.customers IS 'not empty';
< ok 0 -
> exec
| CREATE INDEX customers_name_idx ON fid_cols.customers (name DESC) STORING (balance);
< ok 0 -
> exec
| COMMENT ON INDEX fid_cols.customers@customers_name_idx IS 'names';
< ok 0 -
> exec
| CREATE INDEX customers_small_idx ON fid_cols.customers (small) WHERE small > 0;
< ok 0 -
> exec
| CREATE INDEX customers_lower_email_idx ON fid_cols.customers (lower(email));
< ok 0 -
> exec
| CREATE INVERTED INDEX customers_doc_idx ON fid_cols.customers (doc);
< ok 0 -
> exec
| CREATE INDEX customers_ratio_idx ON fid_cols.customers (ratio) USING HASH WITH (bucket_count = 8);
< ok 0 -
> exec
| CREATE INDEX customers_created_idx ON fid_cols.customers (created) NOT VISIBLE;
< ok 0 -
> exec
| CREATE INDEX customers_half_idx ON fid_cols.customers (upper(email) DESC, (small + 1)) WHERE email != ' WHERE ' VISIBILITY 0.5;
< ok 0 -
> exec
| CREATE INVERTED INDEX customers_small_doc_idx ON fid_cols.customers (small, doc) WHERE small > 1;
< ok 0 -
> exec
| CREATE TABLE fid_cols.order_lines (
|     order_id INT8 NOT NULL,
|     line INT4 NOT NULL,
|     customer_id INT8 NOT NULL REFERENCES fid_cols.customers (id) ON DELETE CASCADE ON UPDATE RESTRICT,
|     amount DECIMAL(10, 2) NOT NULL,
|     CONSTRAINT order_lines_pkey PRIMARY KEY (order_id ASC, line DESC),
|     CONSTRAINT order_lines_amount_positive CHECK (amount > 0)
| );
< ok 0 -
> exec
| CREATE TABLE fid_cols.events (at TIMESTAMPTZ, note STRING);
< ok 0 -
> exec
| CREATE TABLE fid_cols.custom_key (rowid_custom INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(), v INT8, PRIMARY KEY (rowid_custom));
< ok 0 -
> exec
| CREATE TABLE fid_cols.sharded (id INT8 NOT NULL, small INT4, PRIMARY KEY (id) USING HASH WITH (bucket_count = 4));
< ok 0 -
> exec
| COMMENT ON TYPE fid_cols.mood IS 'how it''s going';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT order_lines_customer_id_fkey ON fid_cols.order_lines IS 'its customer';
< ok 0 -
> exec
| CREATE INDEX customers_alt_idx ON fid_cols.customers (alt_id) USING HASH STORING (email) WITH (bucket_count = 4);
< ok 0 -
> exec
| CREATE INDEX by_value ON fid_cols.custom_key (v);
< ok 0 -
> exec
| CREATE INDEX by_value ON fid_cols.sharded (small);
< ok 0 -
> exec
| COMMENT ON INDEX fid_cols.sharded@by_value IS 'small';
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
| omni_testdefinitionfidelity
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
| fid_cols
: string
| columns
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
| fid_cols
: string
| custom_key
: string
| rowid_custom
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
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_cols
: string
| custom_key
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
| fid_cols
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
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
| fid_cols
: string
| customers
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
| fid_cols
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
: string
| secret
: string
| text
: null
: null
: null
: int64 11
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
| fid_cols
: string
| customers
: string
| doc
: string
| jsonb
: null
: null
: null
: int64 12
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
| fid_cols
: string
| customers
: string
| created
: string
| timestamp with time zone
: null
: null
: null
: int64 13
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
| fid_cols
: string
| customers
: string
| crdb_internal_ratio_shard_8
: string
| bigint
: null
: int64 64
: int64 0
: int64 15
: null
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
| mod(fnv32(md5(crdb_internal.datums_to_bytes(ratio))), 8)
: string
| v
: string
|
< row
: string
| fid_cols
: string
| customers
: string
| crdb_internal_alt_id_shard_4
: string
| bigint
: null
: int64 64
: int64 0
: int64 18
: null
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
| mod(fnv32(md5(crdb_internal.datums_to_bytes(alt_id))), 4)
: string
| v
: string
|
< row
: string
| fid_cols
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
| fid_cols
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
| fid_cols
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
| fid_cols
: string
| order_lines
: string
| order_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_cols
: string
| order_lines
: string
| line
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
| fid_cols
: string
| order_lines
: string
| customer_id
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
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_cols
: string
| order_lines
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
| fid_cols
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
| fid_cols
: string
| sharded
: string
| small
: string
| integer
: null
: int64 32
: int64 0
: int64 2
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
| fid_cols
: string
| sharded
: string
| crdb_internal_id_shard_4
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
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 4)
: string
| v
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
| fid_cols
: string
| custom_key
: string
| by_value
: string
| CREATE INDEX by_value ON omni_testdefinitionfidelity.fid_cols.custom_key USING btree (v ASC)
: string
| CREATE INDEX by_value ON fid_cols.custom_key (v ASC)
: null
: null
< row
: string
| fid_cols
: string
| custom_key
: string
| custom_key_pkey
: string
| CREATE UNIQUE INDEX custom_key_pkey ON omni_testdefinitionfidelity.fid_cols.custom_key USING btree (rowid_custom ASC)
: string
| CREATE UNIQUE INDEX custom_key_pkey ON fid_cols.custom_key (rowid_custom ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_alt_id_key
: string
| CREATE UNIQUE INDEX customers_alt_id_key ON omni_testdefinitionfidelity.fid_cols.customers USING btree (alt_id ASC)
: string
| CREATE UNIQUE INDEX customers_alt_id_key ON fid_cols.customers (alt_id ASC)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_alt_idx
: string
| CREATE INDEX customers_alt_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (alt_id ASC) USING HASH WITH (bucket_count=4) STORING (email)
: string
| CREATE INDEX customers_alt_idx ON fid_cols.customers (alt_id ASC) USING HASH STORING (email) WITH (bucket_count=4)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_created_idx
: string
| CREATE INDEX customers_created_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (created ASC) NOT VISIBLE
: string
| CREATE INDEX customers_created_idx ON fid_cols.customers (created ASC) NOT VISIBLE
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_doc_idx
: string
| CREATE INDEX customers_doc_idx ON omni_testdefinitionfidelity.fid_cols.customers USING gin (doc)
: string
| CREATE INVERTED INDEX customers_doc_idx ON fid_cols.customers (doc)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_half_idx
: string
| CREATE INDEX customers_half_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (upper(email) DESC, (small + 1) ASC) WHERE (email != ' WHERE '::STRING) VISIBILITY 0.50
: string
| CREATE INDEX customers_half_idx ON fid_cols.customers (upper(email) DESC, (small + 1:::INT8) ASC) WHERE email != ' WHERE ':::STRING VISIBILITY 0.50
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_lower_email_idx
: string
| CREATE INDEX customers_lower_email_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (lower(email) ASC)
: string
| CREATE INDEX customers_lower_email_idx ON fid_cols.customers (lower(email) ASC)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_name_idx
: string
| CREATE INDEX customers_name_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (name DESC) STORING (balance)
: string
| CREATE INDEX customers_name_idx ON fid_cols.customers (name DESC) STORING (balance)
: null
: string
| names
< row
: string
| fid_cols
: string
| customers
: string
| customers_pkey
: string
| CREATE UNIQUE INDEX customers_pkey ON omni_testdefinitionfidelity.fid_cols.customers USING btree (id ASC)
: string
| CREATE UNIQUE INDEX customers_pkey ON fid_cols.customers (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_ratio_idx
: string
| CREATE INDEX customers_ratio_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (ratio ASC) USING HASH WITH (bucket_count=8)
: string
| CREATE INDEX customers_ratio_idx ON fid_cols.customers (ratio ASC) USING HASH WITH (bucket_count=8)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_small_doc_idx
: string
| CREATE INDEX customers_small_doc_idx ON omni_testdefinitionfidelity.fid_cols.customers USING gin (small ASC, doc) WHERE (small > 1)
: string
| CREATE INVERTED INDEX customers_small_doc_idx ON fid_cols.customers (small ASC, doc) WHERE small > 1:::INT8
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_small_idx
: string
| CREATE INDEX customers_small_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (small ASC) WHERE (small > 0)
: string
| CREATE INDEX customers_small_idx ON fid_cols.customers (small ASC) WHERE small > 0:::INT8
: null
: null
< row
: string
| fid_cols
: string
| events
: string
| events_pkey
: string
| CREATE UNIQUE INDEX events_pkey ON omni_testdefinitionfidelity.fid_cols.events USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX events_pkey ON fid_cols.events (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| order_lines
: string
| order_lines_pkey
: string
| CREATE UNIQUE INDEX order_lines_pkey ON omni_testdefinitionfidelity.fid_cols.order_lines USING btree (order_id ASC, line DESC)
: string
| CREATE UNIQUE INDEX order_lines_pkey ON fid_cols.order_lines (order_id ASC, line DESC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| sharded
: string
| by_value
: string
| CREATE INDEX by_value ON omni_testdefinitionfidelity.fid_cols.sharded USING btree (small ASC)
: string
| CREATE INDEX by_value ON fid_cols.sharded (small ASC)
: null
: string
| small
< row
: string
| fid_cols
: string
| sharded
: string
| sharded_pkey
: string
| CREATE UNIQUE INDEX sharded_pkey ON omni_testdefinitionfidelity.fid_cols.sharded USING btree (id ASC) USING HASH WITH (bucket_count=4)
: string
| CREATE UNIQUE INDEX sharded_pkey ON fid_cols.sharded (id ASC) USING HASH WITH (bucket_count=4)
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
| fid_cols
: string
| custom_key
: string
| table
: string
| CREATE TABLE fid_cols.custom_key (
| 	rowid_custom INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	v INT8 NULL,
| 	CONSTRAINT custom_key_pkey PRIMARY KEY (rowid_custom ASC),
| 	INDEX by_value (v ASC)
| )
< row
: string
| fid_cols
: string
| customers
: string
| table
: string
| CREATE TABLE fid_cols.customers (
| 	id INT8 NOT NULL DEFAULT unique_rowid(),
| 	alt_id INT8 NULL,
| 	email STRING NOT NULL,
| 	name VARCHAR(50) COLLATE en_US NOT NULL DEFAULT 'anon':::STRING COLLATE en_US,
| 	mood fid_cols.mood NULL DEFAULT 'happy':::fid_cols.mood,
| 	home fid_cols.address NULL,
| 	tags STRING[] NULL DEFAULT ARRAY[]:::STRING[],
| 	balance DECIMAL(12,2) NULL DEFAULT 0:::DECIMAL,
| 	ratio FLOAT8 NULL,
| 	small INT2 NULL,
| 	secret STRING NOT VISIBLE NULL,
| 	doc JSONB NULL,
| 	created TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ,
| 	crdb_internal_ratio_shard_8 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(ratio))), 8:::INT8)) VIRTUAL,
| 	crdb_internal_alt_id_shard_4 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(alt_id))), 4:::INT8)) VIRTUAL,
| 	CONSTRAINT customers_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX customers_alt_id_key (alt_id ASC),
| 	INDEX customers_name_idx (name DESC) STORING (balance),
| 	INDEX customers_small_idx (small ASC) WHERE small > 0:::INT8,
| 	INDEX customers_lower_email_idx (lower(email) ASC),
| 	INVERTED INDEX customers_doc_idx (doc),
| 	INDEX customers_ratio_idx (ratio ASC) USING HASH WITH (bucket_count=8),
| 	INDEX customers_created_idx (created ASC) NOT VISIBLE,
| 	INDEX customers_half_idx (upper(email) DESC, (small + 1:::INT8) ASC) WHERE email != ' WHERE ':::STRING VISIBILITY 0.50,
| 	INVERTED INDEX customers_small_doc_idx (small ASC, doc) WHERE small > 1:::INT8,
| 	INDEX customers_alt_idx (alt_id ASC) USING HASH STORING (email) WITH (bucket_count=4),
| 	CONSTRAINT customers_email_check CHECK (email != '':::STRING),
| 	CONSTRAINT check_balance CHECK (balance != 13:::DECIMAL),
| 	CONSTRAINT check_balance1 CHECK (balance >= 0:::DECIMAL),
| 	CONSTRAINT check_balance2 CHECK (balance < 1000000:::DECIMAL)
| );
| COMMENT ON TABLE fid_cols.customers IS 'a customer';
| COMMENT ON COLUMN fid_cols.customers.email IS 'login';
| COMMENT ON INDEX fid_cols.customers@customers_name_idx IS 'names';
| COMMENT ON CONSTRAINT customers_email_check ON fid_cols.customers IS 'not empty'
< row
: string
| fid_cols
: string
| events
: string
| table
: string
| CREATE TABLE fid_cols.events (
| 	at TIMESTAMPTZ NULL,
| 	note STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT events_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_cols
: string
| order_lines
: string
| table
: string
| CREATE TABLE fid_cols.order_lines (
| 	order_id INT8 NOT NULL,
| 	line INT4 NOT NULL,
| 	customer_id INT8 NOT NULL,
| 	amount DECIMAL(10,2) NOT NULL,
| 	CONSTRAINT order_lines_pkey PRIMARY KEY (order_id ASC, line DESC),
| 	CONSTRAINT order_lines_amount_positive CHECK (amount > 0:::DECIMAL)
| );
| COMMENT ON CONSTRAINT order_lines_customer_id_fkey ON fid_cols.order_lines IS 'its customer'
< row
: string
| fid_cols
: string
| sharded
: string
| table
: string
| CREATE TABLE fid_cols.sharded (
| 	id INT8 NOT NULL,
| 	small INT4 NULL,
| 	crdb_internal_id_shard_4 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 4:::INT8)) VIRTUAL,
| 	CONSTRAINT sharded_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=4),
| 	INDEX by_value (small ASC)
| );
| COMMENT ON INDEX fid_cols.sharded@by_value IS 'small'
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
| fid_cols
: string
| customers
: string
| check_balance
: string
| CHECK ((balance != 13))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_balance1
: string
| CHECK ((balance >= 0))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_balance2
: string
| CHECK ((balance < 1000000))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_crdb_internal_alt_id_shard_4
: string
| CHECK ((crdb_internal_alt_id_shard_4 IN (0, 1, 2, 3)))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_crdb_internal_ratio_shard_8
: string
| CHECK ((crdb_internal_ratio_shard_8 IN (0, 1, 2, 3, 4, 5, 6, 7)))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_email_check
: string
| CHECK ((email != ''::STRING))
: bool true
: string
| not empty
< row
: string
| fid_cols
: string
| order_lines
: string
| order_lines_amount_positive
: string
| CHECK ((amount > 0))
: bool true
: null
< row
: string
| fid_cols
: string
| sharded
: string
| check_crdb_internal_id_shard_4
: string
| CHECK ((crdb_internal_id_shard_4 IN (0, 1, 2, 3)))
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
| fid_cols
: string
| order_lines
: string
| order_lines_customer_id_fkey
: string
| fid_cols
: string
| customers
: string
| c
: string
| r
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_cols.customers(id) ON DELETE CASCADE ON UPDATE RESTRICT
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
| fid_cols
: string
| custom_key
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 0
: string
| a customer
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| events
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| order_lines
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| sharded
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
| fid_cols
: string
| mood
: string
| happy
: string
| how it's going
: bool false
< row
: string
| fid_cols
: string
| mood
: string
| sad
: string
| how it's going
: bool false
< row
: string
| fid_cols
: string
| mood
: string
| it's complicated
: string
| how it's going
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
| fid_cols
: string
| address
: string
| street
: string
| text
: null
< row
: string
| fid_cols
: string
| address
: string
| city
: string
| character varying(50)
: null
< row
: string
| fid_cols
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
> exec
| DROP SCHEMA IF EXISTS "fid_cols" CASCADE;
< ok 0 -
> exec
| SET statement_timeout = 0;
< ok 0 -
> exec
| SET lock_timeout = 0;
< ok 0 -
> exec
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
| SET standard_conforming_strings = on;
< ok 0 -
> exec
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
| SET check_function_bodies = false;
< ok 0 -
> exec
| SET xmloption = content;
< ok 0 -
> exec
| SET client_min_messages = warning;
< ok 0 -
> exec
| SET row_security = off;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_cols";
< ok 0 -
> exec
| COMMENT ON SCHEMA "fid_cols" IS 'columns';
< ok 0 -
> exec
| CREATE TYPE "fid_cols"."address" AS (
|     "street" text,
|     "city" character varying(50),
|     "zip" bigint
| );
< ok 0 -
> exec
| CREATE TYPE "fid_cols"."mood" AS ENUM (
|     'happy',
|     'sad',
|     'it''s complicated'
| );
< ok 0 -
> exec
| COMMENT ON TYPE "fid_cols"."mood" IS 'how it''s going';
< ok 0 -
> exec
| SET default_tablespace = '';
< ok 0 -
> exec
| CREATE TABLE "fid_cols"."custom_key" (
|     "rowid_custom" bigint NOT VISIBLE DEFAULT unique_rowid() NOT NULL,
|     "v" bigint,
|     CONSTRAINT "custom_key_pkey" PRIMARY KEY (rowid_custom ASC)
| );
< ok 0 -
> exec
| CREATE INDEX by_value ON fid_cols.custom_key (v ASC);
< ok 0 -
> exec
| CREATE TABLE "fid_cols"."customers" (
|     "id" bigint DEFAULT unique_rowid() NOT NULL,
|     "alt_id" bigint,
|     "email" text NOT NULL,
|     "name" character varying(50) COLLATE "en_US" DEFAULT ('anon' COLLATE en_US) NOT NULL,
|     "mood" "fid_cols"."mood" DEFAULT 'happy',
|     "home" "fid_cols"."address",
|     "tags" text[] DEFAULT ARRAY[],
|     "balance" numeric(12,2) DEFAULT 0,
|     "ratio" double precision,
|     "small" smallint,
|     "secret" text NOT VISIBLE,
|     "doc" jsonb,
|     "created" timestamp with time zone DEFAULT now(),
|     CONSTRAINT "customers_pkey" PRIMARY KEY (id ASC),
|     CONSTRAINT "check_balance" CHECK ((balance != 13)),
|     CONSTRAINT "check_balance1" CHECK ((balance >= 0)),
|     CONSTRAINT "check_balance2" CHECK ((balance < 1000000)),
|     CONSTRAINT "customers_email_check" CHECK ((email != ''::STRING))
| );
< ok 0 -
> exec
| COMMENT ON TABLE "fid_cols"."customers" IS 'a customer';
< ok 0 -
> exec
| COMMENT ON COLUMN "fid_cols"."customers"."email" IS 'login';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "customers_email_check" ON "fid_cols"."customers" IS 'not empty';
< ok 0 -
> exec
| CREATE UNIQUE INDEX customers_alt_id_key ON fid_cols.customers (alt_id ASC);
< ok 0 -
> exec
| CREATE INDEX customers_alt_idx ON fid_cols.customers (alt_id ASC) USING HASH STORING (email) WITH ('bucket_count' = 4);
< ok 0 -
> exec
| CREATE INDEX customers_created_idx ON fid_cols.customers (created ASC) NOT VISIBLE;
< ok 0 -
> exec
| CREATE INVERTED INDEX customers_doc_idx ON fid_cols.customers (doc);
< ok 0 -
> exec
| CREATE INDEX customers_half_idx ON fid_cols.customers (upper(email) DESC, (small + 1) ASC) WHERE (email != ' WHERE '::STRING) VISIBILITY 0.50;
< ok 0 -
> exec
| CREATE INDEX customers_lower_email_idx ON fid_cols.customers (lower(email) ASC);
< ok 0 -
> exec
| CREATE INDEX customers_name_idx ON fid_cols.customers (name DESC) STORING (balance);
< ok 0 -
> exec
| COMMENT ON INDEX "fid_cols"."customers"@"customers_name_idx" IS 'names';
< ok 0 -
> exec
| CREATE INDEX customers_ratio_idx ON fid_cols.customers (ratio ASC) USING HASH WITH ('bucket_count' = 8);
< ok 0 -
> exec
| CREATE INVERTED INDEX customers_small_doc_idx ON fid_cols.customers (small ASC, doc) WHERE (small > 1);
< ok 0 -
> exec
| CREATE INDEX customers_small_idx ON fid_cols.customers (small ASC) WHERE (small > 0);
< ok 0 -
> exec
| CREATE TABLE "fid_cols"."events" (
|     "at" timestamp with time zone,
|     "note" text
| );
< ok 0 -
> exec
| CREATE TABLE "fid_cols"."order_lines" (
|     "order_id" bigint NOT NULL,
|     "line" INT4 NOT NULL,
|     "customer_id" bigint NOT NULL,
|     "amount" numeric(10,2) NOT NULL,
|     CONSTRAINT "order_lines_pkey" PRIMARY KEY (order_id ASC, line DESC),
|     CONSTRAINT "order_lines_amount_positive" CHECK ((amount > 0))
| );
< ok 0 -
> exec
| CREATE TABLE "fid_cols"."sharded" (
|     "id" bigint NOT NULL,
|     "small" INT4,
|     CONSTRAINT "sharded_pkey" PRIMARY KEY (id ASC) USING HASH WITH ('bucket_count' = 4)
| );
< ok 0 -
> exec
| CREATE INDEX by_value ON fid_cols.sharded (small ASC);
< ok 0 -
> exec
| COMMENT ON INDEX "fid_cols"."sharded"@"by_value" IS 'small';
< ok 0 -
> exec
| ALTER TABLE "fid_cols"."order_lines"
|     ADD CONSTRAINT "order_lines_customer_id_fkey" FOREIGN KEY ("customer_id")
|     REFERENCES "fid_cols"."customers" ("id")
|     ON DELETE CASCADE
|     ON UPDATE RESTRICT;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "order_lines_customer_id_fkey" ON "fid_cols"."order_lines" IS 'its customer';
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
| omni_testdefinitionfidelity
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
|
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
| fid_cols
: string
| columns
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
| fid_cols
: string
| custom_key
: string
| rowid_custom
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
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_cols
: string
| custom_key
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
| fid_cols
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
: string
| name
: string
| character varying
: int64 50
: null
: null
: int64 4
: string
| ('anon' COLLATE en_US)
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
| fid_cols
: string
| customers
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
| fid_cols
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
| fid_cols
: string
| customers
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
| fid_cols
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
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
| fid_cols
: string
| customers
: string
| secret
: string
| text
: null
: null
: null
: int64 11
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
| fid_cols
: string
| customers
: string
| doc
: string
| jsonb
: null
: null
: null
: int64 12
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
| fid_cols
: string
| customers
: string
| created
: string
| timestamp with time zone
: null
: null
: null
: int64 13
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
| fid_cols
: string
| customers
: string
| crdb_internal_alt_id_shard_4
: string
| bigint
: null
: int64 64
: int64 0
: int64 14
: null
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
| mod(fnv32(md5(crdb_internal.datums_to_bytes(alt_id))), 4)
: string
| v
: string
|
< row
: string
| fid_cols
: string
| customers
: string
| crdb_internal_ratio_shard_8
: string
| bigint
: null
: int64 64
: int64 0
: int64 18
: null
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
| mod(fnv32(md5(crdb_internal.datums_to_bytes(ratio))), 8)
: string
| v
: string
|
< row
: string
| fid_cols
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
| fid_cols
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
| fid_cols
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
| fid_cols
: string
| order_lines
: string
| order_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_cols
: string
| order_lines
: string
| line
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
| fid_cols
: string
| order_lines
: string
| customer_id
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
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_cols
: string
| order_lines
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
| fid_cols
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
| fid_cols
: string
| sharded
: string
| small
: string
| integer
: null
: int64 32
: int64 0
: int64 2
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
| fid_cols
: string
| sharded
: string
| crdb_internal_id_shard_4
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
| mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 4)
: string
| v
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
| fid_cols
: string
| custom_key
: string
| by_value
: string
| CREATE INDEX by_value ON omni_testdefinitionfidelity.fid_cols.custom_key USING btree (v ASC)
: string
| CREATE INDEX by_value ON fid_cols.custom_key (v ASC)
: null
: null
< row
: string
| fid_cols
: string
| custom_key
: string
| custom_key_pkey
: string
| CREATE UNIQUE INDEX custom_key_pkey ON omni_testdefinitionfidelity.fid_cols.custom_key USING btree (rowid_custom ASC)
: string
| CREATE UNIQUE INDEX custom_key_pkey ON fid_cols.custom_key (rowid_custom ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_alt_id_key
: string
| CREATE UNIQUE INDEX customers_alt_id_key ON omni_testdefinitionfidelity.fid_cols.customers USING btree (alt_id ASC)
: string
| CREATE UNIQUE INDEX customers_alt_id_key ON fid_cols.customers (alt_id ASC)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_alt_idx
: string
| CREATE INDEX customers_alt_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (alt_id ASC) USING HASH WITH (bucket_count=4) STORING (email)
: string
| CREATE INDEX customers_alt_idx ON fid_cols.customers (alt_id ASC) USING HASH STORING (email) WITH (bucket_count=4)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_created_idx
: string
| CREATE INDEX customers_created_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (created ASC) NOT VISIBLE
: string
| CREATE INDEX customers_created_idx ON fid_cols.customers (created ASC) NOT VISIBLE
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_doc_idx
: string
| CREATE INDEX customers_doc_idx ON omni_testdefinitionfidelity.fid_cols.customers USING gin (doc)
: string
| CREATE INVERTED INDEX customers_doc_idx ON fid_cols.customers (doc)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_half_idx
: string
| CREATE INDEX customers_half_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (upper(email) DESC, (small + 1) ASC) WHERE (email != ' WHERE '::STRING) VISIBILITY 0.50
: string
| CREATE INDEX customers_half_idx ON fid_cols.customers (upper(email) DESC, (small + 1:::INT8) ASC) WHERE email != ' WHERE ':::STRING VISIBILITY 0.50
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_lower_email_idx
: string
| CREATE INDEX customers_lower_email_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (lower(email) ASC)
: string
| CREATE INDEX customers_lower_email_idx ON fid_cols.customers (lower(email) ASC)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_name_idx
: string
| CREATE INDEX customers_name_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (name DESC) STORING (balance)
: string
| CREATE INDEX customers_name_idx ON fid_cols.customers (name DESC) STORING (balance)
: null
: string
| names
< row
: string
| fid_cols
: string
| customers
: string
| customers_pkey
: string
| CREATE UNIQUE INDEX customers_pkey ON omni_testdefinitionfidelity.fid_cols.customers USING btree (id ASC)
: string
| CREATE UNIQUE INDEX customers_pkey ON fid_cols.customers (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_ratio_idx
: string
| CREATE INDEX customers_ratio_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (ratio ASC) USING HASH WITH (bucket_count=8)
: string
| CREATE INDEX customers_ratio_idx ON fid_cols.customers (ratio ASC) USING HASH WITH (bucket_count=8)
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_small_doc_idx
: string
| CREATE INDEX customers_small_doc_idx ON omni_testdefinitionfidelity.fid_cols.customers USING gin (small ASC, doc) WHERE (small > 1)
: string
| CREATE INVERTED INDEX customers_small_doc_idx ON fid_cols.customers (small ASC, doc) WHERE small > 1:::INT8
: null
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_small_idx
: string
| CREATE INDEX customers_small_idx ON omni_testdefinitionfidelity.fid_cols.customers USING btree (small ASC) WHERE (small > 0)
: string
| CREATE INDEX customers_small_idx ON fid_cols.customers (small ASC) WHERE small > 0:::INT8
: null
: null
< row
: string
| fid_cols
: string
| events
: string
| events_pkey
: string
| CREATE UNIQUE INDEX events_pkey ON omni_testdefinitionfidelity.fid_cols.events USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX events_pkey ON fid_cols.events (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| order_lines
: string
| order_lines_pkey
: string
| CREATE UNIQUE INDEX order_lines_pkey ON omni_testdefinitionfidelity.fid_cols.order_lines USING btree (order_id ASC, line DESC)
: string
| CREATE UNIQUE INDEX order_lines_pkey ON fid_cols.order_lines (order_id ASC, line DESC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_cols
: string
| sharded
: string
| by_value
: string
| CREATE INDEX by_value ON omni_testdefinitionfidelity.fid_cols.sharded USING btree (small ASC)
: string
| CREATE INDEX by_value ON fid_cols.sharded (small ASC)
: null
: string
| small
< row
: string
| fid_cols
: string
| sharded
: string
| sharded_pkey
: string
| CREATE UNIQUE INDEX sharded_pkey ON omni_testdefinitionfidelity.fid_cols.sharded USING btree (id ASC) USING HASH WITH (bucket_count=4)
: string
| CREATE UNIQUE INDEX sharded_pkey ON fid_cols.sharded (id ASC) USING HASH WITH (bucket_count=4)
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
| fid_cols
: string
| custom_key
: string
| table
: string
| CREATE TABLE fid_cols.custom_key (
| 	rowid_custom INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	v INT8 NULL,
| 	CONSTRAINT custom_key_pkey PRIMARY KEY (rowid_custom ASC),
| 	INDEX by_value (v ASC)
| )
< row
: string
| fid_cols
: string
| customers
: string
| table
: string
| CREATE TABLE fid_cols.customers (
| 	id INT8 NOT NULL DEFAULT unique_rowid(),
| 	alt_id INT8 NULL,
| 	email STRING NOT NULL,
| 	name VARCHAR(50) COLLATE en_US NOT NULL DEFAULT ('anon':::STRING COLLATE en_US),
| 	mood fid_cols.mood NULL DEFAULT 'happy':::fid_cols.mood,
| 	home fid_cols.address NULL,
| 	tags STRING[] NULL DEFAULT ARRAY[]:::STRING[],
| 	balance DECIMAL(12,2) NULL DEFAULT 0:::DECIMAL,
| 	ratio FLOAT8 NULL,
| 	small INT2 NULL,
| 	secret STRING NOT VISIBLE NULL,
| 	doc JSONB NULL,
| 	created TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ,
| 	crdb_internal_alt_id_shard_4 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(alt_id))), 4:::INT8)) VIRTUAL,
| 	crdb_internal_ratio_shard_8 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(ratio))), 8:::INT8)) VIRTUAL,
| 	CONSTRAINT customers_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX customers_alt_id_key (alt_id ASC),
| 	INDEX customers_alt_idx (alt_id ASC) USING HASH STORING (email) WITH (bucket_count=4),
| 	INDEX customers_created_idx (created ASC) NOT VISIBLE,
| 	INVERTED INDEX customers_doc_idx (doc),
| 	INDEX customers_half_idx (upper(email) DESC, (small + 1:::INT8) ASC) WHERE email != ' WHERE ':::STRING VISIBILITY 0.50,
| 	INDEX customers_lower_email_idx (lower(email) ASC),
| 	INDEX customers_name_idx (name DESC) STORING (balance),
| 	INDEX customers_ratio_idx (ratio ASC) USING HASH WITH (bucket_count=8),
| 	INVERTED INDEX customers_small_doc_idx (small ASC, doc) WHERE small > 1:::INT8,
| 	INDEX customers_small_idx (small ASC) WHERE small > 0:::INT8,
| 	CONSTRAINT check_balance CHECK (balance != 13:::DECIMAL),
| 	CONSTRAINT check_balance1 CHECK (balance >= 0:::DECIMAL),
| 	CONSTRAINT check_balance2 CHECK (balance < 1000000:::DECIMAL),
| 	CONSTRAINT customers_email_check CHECK (email != '':::STRING)
| );
| COMMENT ON TABLE fid_cols.customers IS 'a customer';
| COMMENT ON COLUMN fid_cols.customers.email IS 'login';
| COMMENT ON INDEX fid_cols.customers@customers_name_idx IS 'names';
| COMMENT ON CONSTRAINT customers_email_check ON fid_cols.customers IS 'not empty'
< row
: string
| fid_cols
: string
| events
: string
| table
: string
| CREATE TABLE fid_cols.events (
| 	at TIMESTAMPTZ NULL,
| 	note STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT events_pkey PRIMARY KEY (rowid ASC)
| )
< row
: string
| fid_cols
: string
| order_lines
: string
| table
: string
| CREATE TABLE fid_cols.order_lines (
| 	order_id INT8 NOT NULL,
| 	line INT4 NOT NULL,
| 	customer_id INT8 NOT NULL,
| 	amount DECIMAL(10,2) NOT NULL,
| 	CONSTRAINT order_lines_pkey PRIMARY KEY (order_id ASC, line DESC),
| 	CONSTRAINT order_lines_amount_positive CHECK (amount > 0:::DECIMAL)
| );
| COMMENT ON CONSTRAINT order_lines_customer_id_fkey ON fid_cols.order_lines IS 'its customer'
< row
: string
| fid_cols
: string
| sharded
: string
| table
: string
| CREATE TABLE fid_cols.sharded (
| 	id INT8 NOT NULL,
| 	small INT4 NULL,
| 	crdb_internal_id_shard_4 INT8 NOT VISIBLE NOT NULL AS (mod(fnv32(md5(crdb_internal.datums_to_bytes(id))), 4:::INT8)) VIRTUAL,
| 	CONSTRAINT sharded_pkey PRIMARY KEY (id ASC) USING HASH WITH (bucket_count=4),
| 	INDEX by_value (small ASC)
| );
| COMMENT ON INDEX fid_cols.sharded@by_value IS 'small'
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
| fid_cols
: string
| customers
: string
| check_balance
: string
| CHECK ((balance != 13))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_balance1
: string
| CHECK ((balance >= 0))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_balance2
: string
| CHECK ((balance < 1000000))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_crdb_internal_alt_id_shard_4
: string
| CHECK ((crdb_internal_alt_id_shard_4 IN (0, 1, 2, 3)))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| check_crdb_internal_ratio_shard_8
: string
| CHECK ((crdb_internal_ratio_shard_8 IN (0, 1, 2, 3, 4, 5, 6, 7)))
: bool true
: null
< row
: string
| fid_cols
: string
| customers
: string
| customers_email_check
: string
| CHECK ((email != ''::STRING))
: bool true
: string
| not empty
< row
: string
| fid_cols
: string
| order_lines
: string
| order_lines_amount_positive
: string
| CHECK ((amount > 0))
: bool true
: null
< row
: string
| fid_cols
: string
| sharded
: string
| check_crdb_internal_id_shard_4
: string
| CHECK ((crdb_internal_id_shard_4 IN (0, 1, 2, 3)))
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
| fid_cols
: string
| order_lines
: string
| order_lines_customer_id_fkey
: string
| fid_cols
: string
| customers
: string
| c
: string
| r
: string
| s
: string
| FOREIGN KEY (customer_id) REFERENCES fid_cols.customers(id) ON DELETE CASCADE ON UPDATE RESTRICT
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
| fid_cols
: string
| custom_key
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| customers
: int64 0
: string
| a customer
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| events
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| order_lines
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_cols
: string
| sharded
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
| fid_cols
: string
| mood
: string
| happy
: string
| how it's going
: bool false
< row
: string
| fid_cols
: string
| mood
: string
| sad
: string
| how it's going
: bool false
< row
: string
| fid_cols
: string
| mood
: string
| it's complicated
: string
| how it's going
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
| fid_cols
: string
| address
: string
| street
: string
| text
: null
< row
: string
| fid_cols
: string
| address
: string
| city
: string
| character varying(50)
: null
< row
: string
| fid_cols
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
> exec
| DROP SCHEMA IF EXISTS "fid_cols" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_routines;
< ok 0 -
> exec
| CREATE SEQUENCE fid_routines.counter AS INT8 INCREMENT BY 5 MINVALUE -100 MAXVALUE 1000 START WITH 10 CACHE 3;
< ok 0 -
> exec
| CREATE SEQUENCE fid_routines.plain;
< ok 0 -
> exec
| CREATE TABLE fid_routines.tickets (id INT8 PRIMARY KEY, n INT8);
< ok 0 -
> exec
| CREATE SEQUENCE fid_routines.ticket_seq OWNED BY fid_routines.tickets.n;
< ok 0 -
> exec
| CREATE TABLE fid_routines.items (
|     id INT8 PRIMARY KEY DEFAULT nextval('fid_routines.plain'),
|     name STRING NOT NULL,
|     price DECIMAL(10, 2),
|     cents INT8 AS ((price * 100)::INT8) STORED,
|     doubled DECIMAL AS (price * 2) VIRTUAL
| );
< ok 0 -
> exec
| CREATE VIEW fid_routines.v_items AS SELECT id, name FROM fid_routines.items WHERE price > 0;
< ok 0 -
> exec
| CREATE VIEW fid_routines.v_item_names AS SELECT name FROM fid_routines.v_items;
< ok 0 -
> exec
| CREATE VIEW fid_routines.v_renamed (item_id, item_name) AS SELECT id, name FROM fid_routines.items;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_routines.item_totals AS SELECT name, sum(price) AS total FROM fid_routines.items GROUP BY name;
< ok 0 -
> exec
| CREATE INDEX item_totals_name_idx ON fid_routines.item_totals (name);
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.add(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL IMMUTABLE AS $$ SELECT a + b $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.add(a STRING, b STRING) RETURNS STRING LANGUAGE SQL IMMUTABLE AS $$ SELECT a || b $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.item_count() RETURNS INT8 LANGUAGE SQL STABLE AS $$ SELECT count(*) FROM fid_routines.v_items $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.touch() RETURNS INT8 LANGUAGE PLPGSQL AS $$
| BEGIN
|     RETURN (SELECT count(*) FROM fid_routines.items);
| END
| $$;
< ok 0 -
> exec
| CREATE PROCEDURE fid_routines.reset_prices() LANGUAGE SQL AS $$ UPDATE fid_routines.items SET price = 0 $$;
< ok 0 -
> exec
| CREATE TABLE fid_routines.scored (id INT8 PRIMARY KEY, score INT8 DEFAULT fid_routines.add(1, 2));
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.a_constant() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE TABLE fid_routines.t1 (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_routines.a_constant());
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.z_read() RETURNS INT8 LANGUAGE SQL AS $$ SELECT count(*) FROM fid_routines.t1 $$;
< ok 0 -
> exec
| CREATE TABLE fid_routines.t2 (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_routines.z_read());
< ok 0 -
> exec
| CREATE FUNCTION fid_routines."Quoted"() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 2 $$;
< ok 0 -
> exec
| CREATE TABLE fid_routines.t3 (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_routines."Quoted"());
< ok 0 -
> exec
| CREATE TABLE fid_routines.z_rel (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE VIEW fid_routines.a_count AS SELECT count(*) AS n FROM fid_routines.z_rel;
< ok 0 -
> exec
| CREATE VIEW fid_routines.z_cte AS WITH a_count AS (SELECT 1 AS id) SELECT id FROM a_count;
< ok 0 -
> exec
| CREATE VIEW fid_routines.a_reads_z AS SELECT id FROM fid_routines.z_cte;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_routines.a_mcount AS SELECT count(*) AS n FROM fid_routines.z_rel;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW fid_routines.m_renamed (item_count) AS SELECT count(*) FROM fid_routines.z_rel;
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
| omni_testdefinitionfidelity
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
|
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
| fid_routines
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
| fid_routines
: string
| a_count
: string
| n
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
| fid_routines
: string
| a_mcount
: string
| n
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
| fid_routines
: string
| a_mcount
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
| fid_routines
: string
| a_reads_z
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
| fid_routines
: string
| item_totals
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
| fid_routines
: string
| item_totals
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
| fid_routines
: string
| item_totals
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
| fid_routines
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
: string
| nextval('fid_routines.plain'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_routines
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
| fid_routines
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
| fid_routines
: string
| items
: string
| cents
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
| (price * 100)::INT8
: string
| s
: string
|
< row
: string
| fid_routines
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
| fid_routines
: string
| m_renamed
: string
| item_count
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
| fid_routines
: string
| m_renamed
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
| fid_routines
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
| fid_routines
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
| fid_routines.add(1, 2)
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
| fid_routines
: string
| t1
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
| fid_routines
: string
| t1
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_routines.a_constant()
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
| fid_routines
: string
| t2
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
| fid_routines
: string
| t2
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_routines.z_read()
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
| fid_routines
: string
| t3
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
| fid_routines
: string
| t3
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_routines."Quoted"()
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
| fid_routines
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
| fid_routines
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
| fid_routines
: string
| v_item_names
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
| fid_routines
: string
| v_items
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
| fid_routines
: string
| v_items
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
| fid_routines
: string
| v_renamed
: string
| item_id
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
| fid_routines
: string
| v_renamed
: string
| item_name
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
| fid_routines
: string
| z_cte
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
| fid_routines
: string
| z_rel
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
| fid_routines
: string
| a_mcount
: string
| a_mcount_pkey
: string
| CREATE UNIQUE INDEX a_mcount_pkey ON omni_testdefinitionfidelity.fid_routines.a_mcount USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX a_mcount_pkey ON fid_routines.a_mcount (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| item_totals
: string
| item_totals_name_idx
: string
| CREATE INDEX item_totals_name_idx ON omni_testdefinitionfidelity.fid_routines.item_totals USING btree (name ASC)
: string
| CREATE INDEX item_totals_name_idx ON fid_routines.item_totals (name ASC)
: null
: null
< row
: string
| fid_routines
: string
| item_totals
: string
| item_totals_pkey
: string
| CREATE UNIQUE INDEX item_totals_pkey ON omni_testdefinitionfidelity.fid_routines.item_totals USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX item_totals_pkey ON fid_routines.item_totals (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| items
: string
| items_pkey
: string
| CREATE UNIQUE INDEX items_pkey ON omni_testdefinitionfidelity.fid_routines.items USING btree (id ASC)
: string
| CREATE UNIQUE INDEX items_pkey ON fid_routines.items (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| m_renamed
: string
| m_renamed_pkey
: string
| CREATE UNIQUE INDEX m_renamed_pkey ON omni_testdefinitionfidelity.fid_routines.m_renamed USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX m_renamed_pkey ON fid_routines.m_renamed (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| scored
: string
| scored_pkey
: string
| CREATE UNIQUE INDEX scored_pkey ON omni_testdefinitionfidelity.fid_routines.scored USING btree (id ASC)
: string
| CREATE UNIQUE INDEX scored_pkey ON fid_routines.scored (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| t1
: string
| t1_pkey
: string
| CREATE UNIQUE INDEX t1_pkey ON omni_testdefinitionfidelity.fid_routines.t1 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t1_pkey ON fid_routines.t1 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| t2
: string
| t2_pkey
: string
| CREATE UNIQUE INDEX t2_pkey ON omni_testdefinitionfidelity.fid_routines.t2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t2_pkey ON fid_routines.t2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| t3
: string
| t3_pkey
: string
| CREATE UNIQUE INDEX t3_pkey ON omni_testdefinitionfidelity.fid_routines.t3 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t3_pkey ON fid_routines.t3 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testdefinitionfidelity.fid_routines.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON fid_routines.tickets (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| z_rel
: string
| z_rel_pkey
: string
| CREATE UNIQUE INDEX z_rel_pkey ON omni_testdefinitionfidelity.fid_routines.z_rel USING btree (id ASC)
: string
| CREATE UNIQUE INDEX z_rel_pkey ON fid_routines.z_rel (id ASC)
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
| fid_routines
: string
| counter
: string
| sequence
: string
| CREATE SEQUENCE fid_routines.counter AS INT8 MINVALUE -100 MAXVALUE 1000 INCREMENT 5 START 10 CACHE 3
< row
: string
| fid_routines
: string
| items
: string
| table
: string
| CREATE TABLE fid_routines.items (
| 	id INT8 NOT NULL DEFAULT nextval('fid_routines.plain'::REGCLASS),
| 	name STRING NOT NULL,
| 	price DECIMAL(10,2) NULL,
| 	cents INT8 NULL AS ((price * 100:::DECIMAL)::INT8) STORED,
| 	doubled DECIMAL NULL AS (price * 2:::DECIMAL) VIRTUAL,
| 	CONSTRAINT items_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| scored
: string
| table
: string
| CREATE TABLE fid_routines.scored (
| 	id INT8 NOT NULL,
| 	score INT8 NULL DEFAULT fid_routines.add(1:::INT8, 2:::INT8),
| 	CONSTRAINT scored_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| t1
: string
| table
: string
| CREATE TABLE fid_routines.t1 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_routines.a_constant(),
| 	CONSTRAINT t1_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| t2
: string
| table
: string
| CREATE TABLE fid_routines.t2 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_routines.z_read(),
| 	CONSTRAINT t2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| t3
: string
| table
: string
| CREATE TABLE fid_routines.t3 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_routines."Quoted"(),
| 	CONSTRAINT t3_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| tickets
: string
| table
: string
| CREATE TABLE fid_routines.tickets (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| z_rel
: string
| table
: string
| CREATE TABLE fid_routines.z_rel (
| 	id INT8 NOT NULL,
| 	CONSTRAINT z_rel_pkey PRIMARY KEY (id ASC)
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
| fid_routines
: string
| items
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| scored
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| t1
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| t2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| t3
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| tickets
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| z_rel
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
| fid_routines
: string
| a_count
: string
| SELECT count(*) AS n FROM omni_testdefinitionfidelity.fid_routines.z_rel
: null
< row
: string
| fid_routines
: string
| a_reads_z
: string
| SELECT id FROM omni_testdefinitionfidelity.fid_routines.z_cte
: null
< row
: string
| fid_routines
: string
| v_item_names
: string
| SELECT name FROM omni_testdefinitionfidelity.fid_routines.v_items
: null
< row
: string
| fid_routines
: string
| v_items
: string
| SELECT id, name FROM omni_testdefinitionfidelity.fid_routines.items WHERE price > 0
: null
< row
: string
| fid_routines
: string
| v_renamed
: string
| SELECT id, name FROM omni_testdefinitionfidelity.fid_routines.items
: null
< row
: string
| fid_routines
: string
| z_cte
: string
| WITH a_count AS (SELECT 1 AS id) SELECT id FROM a_count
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
| fid_routines
: string
| a_mcount
: string
| SELECT count(*) AS n FROM omni_testdefinitionfidelity.fid_routines.z_rel
: null
< row
: string
| fid_routines
: string
| item_totals
: string
| SELECT name, sum(price) AS total FROM omni_testdefinitionfidelity.fid_routines.items GROUP BY name
: null
< row
: string
| fid_routines
: string
| m_renamed
: string
| SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.z_rel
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
| fid_routines
: string
| a_reads_z
: string
| fid_routines
: string
| z_cte
: string
| id
< row
: string
| fid_routines
: string
| item_totals
: string
| fid_routines
: string
| items
: string
| name
< row
: string
| fid_routines
: string
| item_totals
: string
| fid_routines
: string
| items
: string
| price
< row
: string
| fid_routines
: string
| v_item_names
: string
| fid_routines
: string
| v_items
: string
| id
< row
: string
| fid_routines
: string
| v_item_names
: string
| fid_routines
: string
| v_items
: string
| name
< row
: string
| fid_routines
: string
| v_items
: string
| fid_routines
: string
| items
: string
| id
< row
: string
| fid_routines
: string
| v_items
: string
| fid_routines
: string
| items
: string
| name
< row
: string
| fid_routines
: string
| v_items
: string
| fid_routines
: string
| items
: string
| price
< row
: string
| fid_routines
: string
| v_renamed
: string
| fid_routines
: string
| items
: string
| id
< row
: string
| fid_routines
: string
| v_renamed
: string
| fid_routines
: string
| items
: string
| name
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
| fid_routines
: string
| Quoted
: string
| Quoted()
: string
| CREATE FUNCTION fid_routines."Quoted"()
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
| fid_routines
: string
| a_constant
: string
| a_constant()
: string
| CREATE FUNCTION fid_routines.a_constant()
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
| fid_routines
: string
| add
: string
| add(int8, int8)
: string
| CREATE FUNCTION fid_routines.add(a INT8, b INT8)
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
| fid_routines
: string
| add
: string
| add(text, text)
: string
| CREATE FUNCTION fid_routines.add(a STRING, b STRING)
| 	RETURNS STRING
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT a || b;
| $$
< row
: string
| fid_routines
: string
| item_count
: string
| item_count()
: string
| CREATE FUNCTION fid_routines.item_count()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.v_items;
| $$
< row
: string
| fid_routines
: string
| reset_prices
: string
| reset_prices()
: string
| CREATE PROCEDURE fid_routines.reset_prices()
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	UPDATE omni_testdefinitionfidelity.fid_routines.items SET price = 0;
| $$
< row
: string
| fid_routines
: string
| touch
: string
| touch()
: string
| CREATE FUNCTION fid_routines.touch()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN (SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.items);
| 	END;
| $$
< row
: string
| fid_routines
: string
| z_read
: string
| z_read()
: string
| CREATE FUNCTION fid_routines.z_read()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.t1;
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
| fid_routines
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
| fid_routines
: string
| plain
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
| fid_routines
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
| DROP SCHEMA IF EXISTS "fid_routines" CASCADE;
< ok 0 -
> exec
| SET statement_timeout = 0;
< ok 0 -
> exec
| SET lock_timeout = 0;
< ok 0 -
> exec
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
| SET standard_conforming_strings = on;
< ok 0 -
> exec
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
| SET check_function_bodies = false;
< ok 0 -
> exec
| SET xmloption = content;
< ok 0 -
> exec
| SET client_min_messages = warning;
< ok 0 -
> exec
| SET row_security = off;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_routines";
< ok 0 -
> exec
| CREATE SEQUENCE "fid_routines"."counter"
|     AS INT8
| 	START WITH 10
| 	INCREMENT BY 5
| 	MINVALUE -100
| 	MAXVALUE 1000
| 	CACHE 3
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "fid_routines"."plain"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "fid_routines"."ticket_seq"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	NO CYCLE;
< ok 0 -
> exec
| SET default_tablespace = '';
< ok 0 -
> exec
| CREATE FUNCTION fid_routines."Quoted"()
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
| CREATE FUNCTION fid_routines.a_constant()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.add(a INT8, b INT8)
| 	RETURNS INT8
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT a + b;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.add(a STRING, b STRING)
| 	RETURNS STRING
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT a || b;
| $$;
< ok 0 -
> exec
| CREATE TABLE "fid_routines"."items" (
|     "id" bigint DEFAULT nextval('fid_routines.plain'::REGCLASS) NOT NULL,
|     "name" text NOT NULL,
|     "price" numeric(10,2),
|     "cents" bigint AS ((price * 100)::INT8) STORED,
|     "doubled" numeric AS (price * 2) VIRTUAL,
|     CONSTRAINT "items_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE PROCEDURE fid_routines.reset_prices()
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| UPDATE fid_routines.items SET price = 0;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.touch()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| BEGIN
| RETURN (SELECT count(*) FROM fid_routines.items);
| END;
|
| $$;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_routines"."item_totals" ("name", "total") AS 
| SELECT name, sum(price) AS total FROM fid_routines.items GROUP BY name;
< ok 0 -
> exec
| CREATE INDEX item_totals_name_idx ON fid_routines.item_totals (name ASC);
< ok 0 -
> exec
| CREATE TABLE "fid_routines"."scored" (
|     "id" bigint NOT NULL,
|     "score" bigint DEFAULT fid_routines.add(1, 2),
|     CONSTRAINT "scored_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_routines"."t1" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_routines.a_constant(),
|     CONSTRAINT "t1_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.z_read()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT count(*) FROM fid_routines.t1;
| $$;
< ok 0 -
> exec
| CREATE TABLE "fid_routines"."t2" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_routines.z_read(),
|     CONSTRAINT "t2_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_routines"."t3" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_routines."Quoted"(),
|     CONSTRAINT "t3_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_routines"."tickets" (
|     "id" bigint NOT NULL,
|     "n" bigint,
|     CONSTRAINT "tickets_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE VIEW "fid_routines"."v_items" ("id", "name") AS 
| SELECT id, name FROM fid_routines.items WHERE price > 0;
< ok 0 -
> exec
| CREATE FUNCTION fid_routines.item_count()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT count(*) FROM fid_routines.v_items;
| $$;
< ok 0 -
> exec
| CREATE VIEW "fid_routines"."v_item_names" ("name") AS 
| SELECT name FROM fid_routines.v_items;
< ok 0 -
> exec
| CREATE VIEW "fid_routines"."v_renamed" ("item_id", "item_name") AS 
| SELECT id, name FROM fid_routines.items;
< ok 0 -
> exec
| CREATE VIEW "fid_routines"."z_cte" ("id") AS 
| WITH a_count AS (SELECT 1 AS id) SELECT id FROM a_count;
< ok 0 -
> exec
| CREATE VIEW "fid_routines"."a_reads_z" ("id") AS 
| SELECT id FROM fid_routines.z_cte;
< ok 0 -
> exec
| CREATE TABLE "fid_routines"."z_rel" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "z_rel_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE VIEW "fid_routines"."a_count" ("n") AS 
| SELECT count(*) AS n FROM fid_routines.z_rel;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_routines"."a_mcount" ("n") AS 
| SELECT count(*) AS n FROM fid_routines.z_rel;
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW "fid_routines"."m_renamed" ("item_count") AS 
| SELECT count(*) FROM fid_routines.z_rel;
< ok 0 -
> exec
| ALTER SEQUENCE "fid_routines"."ticket_seq" OWNED BY "fid_routines"."tickets"."n";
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
| omni_testdefinitionfidelity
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
|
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
| fid_routines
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
| fid_routines
: string
| a_count
: string
| n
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
| fid_routines
: string
| a_mcount
: string
| n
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
| fid_routines
: string
| a_mcount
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
| fid_routines
: string
| a_reads_z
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
| fid_routines
: string
| item_totals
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
| fid_routines
: string
| item_totals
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
| fid_routines
: string
| item_totals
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
| fid_routines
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
: string
| nextval('fid_routines.plain'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_routines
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
| fid_routines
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
| fid_routines
: string
| items
: string
| cents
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
| (price * 100)::INT8
: string
| s
: string
|
< row
: string
| fid_routines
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
| fid_routines
: string
| m_renamed
: string
| item_count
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
| fid_routines
: string
| m_renamed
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
| fid_routines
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
| fid_routines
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
| fid_routines.add(1, 2)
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
| fid_routines
: string
| t1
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
| fid_routines
: string
| t1
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_routines.a_constant()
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
| fid_routines
: string
| t2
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
| fid_routines
: string
| t2
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_routines.z_read()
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
| fid_routines
: string
| t3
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
| fid_routines
: string
| t3
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_routines."Quoted"()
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
| fid_routines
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
| fid_routines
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
| fid_routines
: string
| v_item_names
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
| fid_routines
: string
| v_items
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
| fid_routines
: string
| v_items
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
| fid_routines
: string
| v_renamed
: string
| item_id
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
| fid_routines
: string
| v_renamed
: string
| item_name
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
| fid_routines
: string
| z_cte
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
| fid_routines
: string
| z_rel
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
| fid_routines
: string
| a_mcount
: string
| a_mcount_pkey
: string
| CREATE UNIQUE INDEX a_mcount_pkey ON omni_testdefinitionfidelity.fid_routines.a_mcount USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX a_mcount_pkey ON fid_routines.a_mcount (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| item_totals
: string
| item_totals_name_idx
: string
| CREATE INDEX item_totals_name_idx ON omni_testdefinitionfidelity.fid_routines.item_totals USING btree (name ASC)
: string
| CREATE INDEX item_totals_name_idx ON fid_routines.item_totals (name ASC)
: null
: null
< row
: string
| fid_routines
: string
| item_totals
: string
| item_totals_pkey
: string
| CREATE UNIQUE INDEX item_totals_pkey ON omni_testdefinitionfidelity.fid_routines.item_totals USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX item_totals_pkey ON fid_routines.item_totals (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| items
: string
| items_pkey
: string
| CREATE UNIQUE INDEX items_pkey ON omni_testdefinitionfidelity.fid_routines.items USING btree (id ASC)
: string
| CREATE UNIQUE INDEX items_pkey ON fid_routines.items (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| m_renamed
: string
| m_renamed_pkey
: string
| CREATE UNIQUE INDEX m_renamed_pkey ON omni_testdefinitionfidelity.fid_routines.m_renamed USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX m_renamed_pkey ON fid_routines.m_renamed (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| scored
: string
| scored_pkey
: string
| CREATE UNIQUE INDEX scored_pkey ON omni_testdefinitionfidelity.fid_routines.scored USING btree (id ASC)
: string
| CREATE UNIQUE INDEX scored_pkey ON fid_routines.scored (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| t1
: string
| t1_pkey
: string
| CREATE UNIQUE INDEX t1_pkey ON omni_testdefinitionfidelity.fid_routines.t1 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t1_pkey ON fid_routines.t1 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| t2
: string
| t2_pkey
: string
| CREATE UNIQUE INDEX t2_pkey ON omni_testdefinitionfidelity.fid_routines.t2 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t2_pkey ON fid_routines.t2 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| t3
: string
| t3_pkey
: string
| CREATE UNIQUE INDEX t3_pkey ON omni_testdefinitionfidelity.fid_routines.t3 USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t3_pkey ON fid_routines.t3 (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testdefinitionfidelity.fid_routines.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON fid_routines.tickets (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_routines
: string
| z_rel
: string
| z_rel_pkey
: string
| CREATE UNIQUE INDEX z_rel_pkey ON omni_testdefinitionfidelity.fid_routines.z_rel USING btree (id ASC)
: string
| CREATE UNIQUE INDEX z_rel_pkey ON fid_routines.z_rel (id ASC)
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
| fid_routines
: string
| counter
: string
| sequence
: string
| CREATE SEQUENCE fid_routines.counter AS INT8 MINVALUE -100 MAXVALUE 1000 INCREMENT 5 START 10 CACHE 3
< row
: string
| fid_routines
: string
| items
: string
| table
: string
| CREATE TABLE fid_routines.items (
| 	id INT8 NOT NULL DEFAULT nextval('fid_routines.plain'::REGCLASS),
| 	name STRING NOT NULL,
| 	price DECIMAL(10,2) NULL,
| 	cents INT8 NULL AS ((price * 100:::DECIMAL)::INT8) STORED,
| 	doubled DECIMAL NULL AS (price * 2:::DECIMAL) VIRTUAL,
| 	CONSTRAINT items_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| scored
: string
| table
: string
| CREATE TABLE fid_routines.scored (
| 	id INT8 NOT NULL,
| 	score INT8 NULL DEFAULT fid_routines.add(1:::INT8, 2:::INT8),
| 	CONSTRAINT scored_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| t1
: string
| table
: string
| CREATE TABLE fid_routines.t1 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_routines.a_constant(),
| 	CONSTRAINT t1_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| t2
: string
| table
: string
| CREATE TABLE fid_routines.t2 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_routines.z_read(),
| 	CONSTRAINT t2_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| t3
: string
| table
: string
| CREATE TABLE fid_routines.t3 (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_routines."Quoted"(),
| 	CONSTRAINT t3_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| tickets
: string
| table
: string
| CREATE TABLE fid_routines.tickets (
| 	id INT8 NOT NULL,
| 	n INT8 NULL,
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_routines
: string
| z_rel
: string
| table
: string
| CREATE TABLE fid_routines.z_rel (
| 	id INT8 NOT NULL,
| 	CONSTRAINT z_rel_pkey PRIMARY KEY (id ASC)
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
| fid_routines
: string
| items
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| scored
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| t1
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| t2
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| t3
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| tickets
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_routines
: string
| z_rel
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
| fid_routines
: string
| a_count
: string
| SELECT count(*) AS n FROM omni_testdefinitionfidelity.fid_routines.z_rel
: null
< row
: string
| fid_routines
: string
| a_reads_z
: string
| SELECT id FROM omni_testdefinitionfidelity.fid_routines.z_cte
: null
< row
: string
| fid_routines
: string
| v_item_names
: string
| SELECT name FROM omni_testdefinitionfidelity.fid_routines.v_items
: null
< row
: string
| fid_routines
: string
| v_items
: string
| SELECT id, name FROM omni_testdefinitionfidelity.fid_routines.items WHERE price > 0
: null
< row
: string
| fid_routines
: string
| v_renamed
: string
| SELECT id, name FROM omni_testdefinitionfidelity.fid_routines.items
: null
< row
: string
| fid_routines
: string
| z_cte
: string
| WITH a_count AS (SELECT 1 AS id) SELECT id FROM a_count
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
| fid_routines
: string
| a_mcount
: string
| SELECT count(*) AS n FROM omni_testdefinitionfidelity.fid_routines.z_rel
: null
< row
: string
| fid_routines
: string
| item_totals
: string
| SELECT name, sum(price) AS total FROM omni_testdefinitionfidelity.fid_routines.items GROUP BY name
: null
< row
: string
| fid_routines
: string
| m_renamed
: string
| SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.z_rel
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
| fid_routines
: string
| a_reads_z
: string
| fid_routines
: string
| z_cte
: string
| id
< row
: string
| fid_routines
: string
| item_totals
: string
| fid_routines
: string
| items
: string
| name
< row
: string
| fid_routines
: string
| item_totals
: string
| fid_routines
: string
| items
: string
| price
< row
: string
| fid_routines
: string
| v_item_names
: string
| fid_routines
: string
| v_items
: string
| id
< row
: string
| fid_routines
: string
| v_item_names
: string
| fid_routines
: string
| v_items
: string
| name
< row
: string
| fid_routines
: string
| v_items
: string
| fid_routines
: string
| items
: string
| id
< row
: string
| fid_routines
: string
| v_items
: string
| fid_routines
: string
| items
: string
| name
< row
: string
| fid_routines
: string
| v_items
: string
| fid_routines
: string
| items
: string
| price
< row
: string
| fid_routines
: string
| v_renamed
: string
| fid_routines
: string
| items
: string
| id
< row
: string
| fid_routines
: string
| v_renamed
: string
| fid_routines
: string
| items
: string
| name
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
| fid_routines
: string
| Quoted
: string
| Quoted()
: string
| CREATE FUNCTION fid_routines."Quoted"()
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
| fid_routines
: string
| a_constant
: string
| a_constant()
: string
| CREATE FUNCTION fid_routines.a_constant()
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
| fid_routines
: string
| add
: string
| add(int8, int8)
: string
| CREATE FUNCTION fid_routines.add(a INT8, b INT8)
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
| fid_routines
: string
| add
: string
| add(text, text)
: string
| CREATE FUNCTION fid_routines.add(a STRING, b STRING)
| 	RETURNS STRING
| 	IMMUTABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT a || b;
| $$
< row
: string
| fid_routines
: string
| item_count
: string
| item_count()
: string
| CREATE FUNCTION fid_routines.item_count()
| 	RETURNS INT8
| 	STABLE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.v_items;
| $$
< row
: string
| fid_routines
: string
| reset_prices
: string
| reset_prices()
: string
| CREATE PROCEDURE fid_routines.reset_prices()
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	UPDATE omni_testdefinitionfidelity.fid_routines.items SET price = 0;
| $$
< row
: string
| fid_routines
: string
| touch
: string
| touch()
: string
| CREATE FUNCTION fid_routines.touch()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	RETURN (SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.items);
| 	END;
| $$
< row
: string
| fid_routines
: string
| z_read
: string
| z_read()
: string
| CREATE FUNCTION fid_routines.z_read()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) FROM omni_testdefinitionfidelity.fid_routines.t1;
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
| fid_routines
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
| fid_routines
: string
| plain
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
| fid_routines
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
| DROP SCHEMA IF EXISTS "fid_routines" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_ident;
< ok 0 -
> exec
| CREATE TABLE fid_ident.tickets (
|     id INT8 GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MINVALUE 10 MAXVALUE 1000 CACHE 20) PRIMARY KEY,
|     seat INT4 GENERATED BY DEFAULT AS IDENTITY,
|     down INT2 GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2),
|     note STRING,
|     body STRING,
|     FAMILY hot (id, seat, down, note),
|     FAMILY cold (body)
| );
< ok 0 -
> exec
| ALTER SEQUENCE fid_ident.tickets_seat_seq RENAME TO fid_ident.seat_numbers;
< ok 0 -
> exec
| CREATE TABLE fid_ident.a_uses (id INT8 PRIMARY KEY DEFAULT nextval('fid_ident.tickets_id_seq'), seat INT8 DEFAULT nextval('fid_ident.seat_numbers'));
< ok 0 -
> exec
| CREATE TABLE fid_ident.self_ref (id INT8 GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY);
< ok 0 -
> exec
| ALTER TABLE fid_ident.self_ref ADD COLUMN v INT8 DEFAULT nextval('fid_ident.self_ref_id_seq');
< ok 0 -
> exec
| CREATE TABLE fid_ident.swap (id INT8 PRIMARY KEY, a INT8 GENERATED BY DEFAULT AS IDENTITY, b INT8 GENERATED BY DEFAULT AS IDENTITY);
< ok 0 -
> exec
| ALTER SEQUENCE fid_ident.swap_a_seq RENAME TO fid_ident.swap_tmp;
< ok 0 -
> exec
| ALTER SEQUENCE fid_ident.swap_b_seq RENAME TO fid_ident.swap_a_seq;
< ok 0 -
> exec
| ALTER SEQUENCE fid_ident.swap_tmp RENAME TO fid_ident.swap_b_seq;
< ok 0 -
> exec
| CREATE TABLE fid_ident.a_on_update (id INT8 PRIMARY KEY, n INT8 ON UPDATE nextval('fid_ident.tickets_id_seq'));
< ok 0 -
> exec
| CREATE TABLE fid_ident.keyless (a INT8, b STRING, FAMILY (a), FAMILY (b));
< ok 0 -
> exec
| CREATE TABLE fid_ident.key_alone (rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(), b INT8, PRIMARY KEY (rowid), FAMILY f0 (rowid), FAMILY f1 (b));
< ok 0 -
> exec
| CREATE TABLE fid_ident.named_one (id INT8 PRIMARY KEY, v INT8, FAMILY solo (id, v));
< ok 0 -
> exec
| CREATE TABLE fid_ident.late (id INT8 PRIMARY KEY, a INT8, FAMILY f1 (id), FAMILY f2 (a));
< ok 0 -
> exec
| ALTER TABLE fid_ident.late ADD COLUMN b INT8;
< ok 0 -
> exec
| ALTER TABLE fid_ident.late ADD COLUMN c INT8 CREATE FAMILY f3;
< ok 0 -
> exec
| ALTER TABLE fid_ident.late ADD COLUMN d INT8 FAMILY f2;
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
| omni_testdefinitionfidelity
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
|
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
| fid_ident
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
| fid_ident
: string
| a_on_update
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
| fid_ident
: string
| a_on_update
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
| fid_ident
: string
| a_uses
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('fid_ident.tickets_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_ident
: string
| a_uses
: string
| seat
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_ident.seat_numbers'::REGCLASS)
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
| fid_ident
: string
| key_alone
: string
| rowid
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
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_ident
: string
| key_alone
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
| fid_ident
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
| fid_ident
: string
| keyless
: string
| b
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
| fid_ident
: string
| keyless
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
< row
: string
| fid_ident
: string
| named_one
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
| fid_ident
: string
| named_one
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
| fid_ident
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
| nextval('fid_ident.self_ref_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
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
| nextval('fid_ident.self_ref_id_seq'::REGCLASS)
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
| fid_ident
: string
| swap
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
| fid_ident
: string
| swap
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_ident.swap_b_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
: string
| swap
: string
| b
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_ident.swap_a_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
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
: string
| nextval('fid_ident.tickets_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
: string
| tickets
: string
| seat
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('fid_ident.seat_numbers'::REGCLASS)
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
| fid_ident
: string
| tickets
: string
| down
: string
| smallint
: null
: int64 16
: int64 0
: int64 3
: string
| nextval('fid_ident.tickets_down_seq'::REGCLASS)
: string
| NO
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
| d
< row
: string
| fid_ident
: string
| tickets
: string
| note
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
| fid_ident
: string
| tickets
: string
| body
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
| fid_ident
: string
| a_on_update
: string
| a_on_update_pkey
: string
| CREATE UNIQUE INDEX a_on_update_pkey ON omni_testdefinitionfidelity.fid_ident.a_on_update USING btree (id ASC)
: string
| CREATE UNIQUE INDEX a_on_update_pkey ON fid_ident.a_on_update (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| a_uses
: string
| a_uses_pkey
: string
| CREATE UNIQUE INDEX a_uses_pkey ON omni_testdefinitionfidelity.fid_ident.a_uses USING btree (id ASC)
: string
| CREATE UNIQUE INDEX a_uses_pkey ON fid_ident.a_uses (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| key_alone
: string
| key_alone_pkey
: string
| CREATE UNIQUE INDEX key_alone_pkey ON omni_testdefinitionfidelity.fid_ident.key_alone USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX key_alone_pkey ON fid_ident.key_alone (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testdefinitionfidelity.fid_ident.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_ident.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| late
: string
| late_pkey
: string
| CREATE UNIQUE INDEX late_pkey ON omni_testdefinitionfidelity.fid_ident.late USING btree (id ASC)
: string
| CREATE UNIQUE INDEX late_pkey ON fid_ident.late (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| named_one
: string
| named_one_pkey
: string
| CREATE UNIQUE INDEX named_one_pkey ON omni_testdefinitionfidelity.fid_ident.named_one USING btree (id ASC)
: string
| CREATE UNIQUE INDEX named_one_pkey ON fid_ident.named_one (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| self_ref
: string
| self_ref_pkey
: string
| CREATE UNIQUE INDEX self_ref_pkey ON omni_testdefinitionfidelity.fid_ident.self_ref USING btree (id ASC)
: string
| CREATE UNIQUE INDEX self_ref_pkey ON fid_ident.self_ref (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| swap
: string
| swap_pkey
: string
| CREATE UNIQUE INDEX swap_pkey ON omni_testdefinitionfidelity.fid_ident.swap USING btree (id ASC)
: string
| CREATE UNIQUE INDEX swap_pkey ON fid_ident.swap (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testdefinitionfidelity.fid_ident.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON fid_ident.tickets (id ASC)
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
| fid_ident
: string
| a_on_update
: string
| table
: string
| CREATE TABLE fid_ident.a_on_update (
| 	id INT8 NOT NULL,
| 	n INT8 NULL ON UPDATE nextval('fid_ident.tickets_id_seq'::REGCLASS),
| 	CONSTRAINT a_on_update_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| a_uses
: string
| table
: string
| CREATE TABLE fid_ident.a_uses (
| 	id INT8 NOT NULL DEFAULT nextval('fid_ident.tickets_id_seq'::REGCLASS),
| 	seat INT8 NULL DEFAULT nextval('fid_ident.seat_numbers'::REGCLASS),
| 	CONSTRAINT a_uses_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| key_alone
: string
| table
: string
| CREATE TABLE fid_ident.key_alone (
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	b INT8 NULL,
| 	CONSTRAINT key_alone_pkey PRIMARY KEY (rowid ASC),
| 	FAMILY f0 (rowid),
| 	FAMILY f1 (b)
| )
< row
: string
| fid_ident
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_ident.keyless (
| 	a INT8 NULL,
| 	b STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC),
| 	FAMILY fam_0_a_rowid (a, rowid),
| 	FAMILY fam_1_b (b)
| )
< row
: string
| fid_ident
: string
| late
: string
| table
: string
| CREATE TABLE fid_ident.late (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	c INT8 NULL,
| 	d INT8 NULL,
| 	CONSTRAINT late_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id, b),
| 	FAMILY f2 (a, d),
| 	FAMILY f3 (c)
| )
< row
: string
| fid_ident
: string
| named_one
: string
| table
: string
| CREATE TABLE fid_ident.named_one (
| 	id INT8 NOT NULL,
| 	v INT8 NULL,
| 	CONSTRAINT named_one_pkey PRIMARY KEY (id ASC),
| 	FAMILY solo (id, v)
| )
< row
: string
| fid_ident
: string
| self_ref
: string
| table
: string
| CREATE TABLE fid_ident.self_ref (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	v INT8 NULL DEFAULT nextval('fid_ident.self_ref_id_seq'::REGCLASS),
| 	CONSTRAINT self_ref_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| swap
: string
| table
: string
| CREATE TABLE fid_ident.swap (
| 	id INT8 NOT NULL,
| 	a INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	b INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	CONSTRAINT swap_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| tickets
: string
| table
: string
| CREATE TABLE fid_ident.tickets (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (START WITH 10 INCREMENT BY 5 MINVALUE 10 MAXVALUE 1000 CACHE 20),
| 	seat INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	down INT2 NOT NULL GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2),
| 	note STRING NULL,
| 	body STRING NULL,
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC),
| 	FAMILY hot (id, seat, down, note),
| 	FAMILY cold (body)
| )
< row
: string
| fid_ident
: string
| tickets_id_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_ident.tickets_id_seq MINVALUE 10 MAXVALUE 1000 INCREMENT 5 START 10 CACHE 20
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
| fid_ident
: string
| a_on_update
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| a_uses
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| key_alone
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| late
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| named_one
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| self_ref
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| swap
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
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
| fid_ident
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
| tickets
: string
| seat
< row
: string
| fid_ident
: string
| self_ref_id_seq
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
| fid_ident
: string
| swap_a_seq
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
| swap
: string
| b
< row
: string
| fid_ident
: string
| swap_b_seq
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
| swap
: string
| a
< row
: string
| fid_ident
: string
| tickets_down_seq
: string
| INT2
: string
| -1
: string
| -32768
: string
| -1
: string
| -2
: string
| NO
: string
| tickets
: string
| down
< row
: string
| fid_ident
: string
| tickets_id_seq
: string
| INT8
: string
| 10
: string
| 10
: string
| 1000
: string
| 5
: string
| NO
: string
| tickets
: string
| id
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
| DROP SCHEMA IF EXISTS "fid_ident" CASCADE;
< ok 0 -
> exec
| SET statement_timeout = 0;
< ok 0 -
> exec
| SET lock_timeout = 0;
< ok 0 -
> exec
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
| SET standard_conforming_strings = on;
< ok 0 -
> exec
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
| SET check_function_bodies = false;
< ok 0 -
> exec
| SET xmloption = content;
< ok 0 -
> exec
| SET client_min_messages = warning;
< ok 0 -
> exec
| SET row_security = off;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_ident";
< ok 0 -
> exec
| SET default_tablespace = '';
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."key_alone" (
|     "rowid" bigint NOT VISIBLE DEFAULT unique_rowid() NOT NULL,
|     "b" bigint,
|     CONSTRAINT "key_alone_pkey" PRIMARY KEY (rowid ASC),
|     FAMILY "f0" ("rowid"),
|     FAMILY "f1" ("b")
| );
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."keyless" (
|     "a" bigint,
|     "b" text,
|     FAMILY "fam_0_a_rowid" ("a"),
|     FAMILY "fam_1_b" ("b")
| );
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."late" (
|     "id" bigint NOT NULL,
|     "a" bigint,
|     "b" bigint,
|     "c" bigint,
|     "d" bigint,
|     CONSTRAINT "late_pkey" PRIMARY KEY (id ASC),
|     FAMILY "f1" ("id", "b"),
|     FAMILY "f2" ("a", "d"),
|     FAMILY "f3" ("c")
| );
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."named_one" (
|     "id" bigint NOT NULL,
|     "v" bigint,
|     CONSTRAINT "named_one_pkey" PRIMARY KEY (id ASC),
|     FAMILY "solo" ("id", "v")
| );
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."self_ref" (
|     "id" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "v" bigint,
|     CONSTRAINT "self_ref_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."swap" (
|     "id" bigint NOT NULL,
|     "a" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "b" bigint GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     CONSTRAINT "swap_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER SEQUENCE "fid_ident"."swap_a_seq" RENAME TO "fid_ident"."swap_a_seq_renaming";
< ok 0 -
> exec
| ALTER SEQUENCE "fid_ident"."swap_b_seq" RENAME TO "fid_ident"."swap_a_seq";
< ok 0 -
> exec
| ALTER SEQUENCE "fid_ident"."swap_a_seq_renaming" RENAME TO "fid_ident"."swap_b_seq";
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."tickets" (
|     "id" bigint GENERATED ALWAYS AS IDENTITY (INCREMENT BY 5 MINVALUE 10 MAXVALUE 1000 CACHE 20) NOT NULL,
|     "seat" INT4 GENERATED BY DEFAULT AS IDENTITY NOT NULL,
|     "down" smallint GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2) NOT NULL,
|     "note" text,
|     "body" text,
|     CONSTRAINT "tickets_pkey" PRIMARY KEY (id ASC),
|     FAMILY "hot" ("id", "seat", "down", "note"),
|     FAMILY "cold" ("body")
| );
< ok 0 -
> exec
| ALTER SEQUENCE "fid_ident"."tickets_seat_seq" RENAME TO "fid_ident"."seat_numbers";
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."a_on_update" (
|     "id" bigint NOT NULL,
|     "n" bigint ON UPDATE nextval('fid_ident.tickets_id_seq'::REGCLASS),
|     CONSTRAINT "a_on_update_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_ident"."a_uses" (
|     "id" bigint DEFAULT nextval('fid_ident.tickets_id_seq'::REGCLASS) NOT NULL,
|     "seat" bigint DEFAULT nextval('fid_ident.seat_numbers'::REGCLASS),
|     CONSTRAINT "a_uses_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER TABLE "fid_ident"."self_ref" ALTER COLUMN "v" SET DEFAULT nextval('fid_ident.self_ref_id_seq'::REGCLASS);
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
| omni_testdefinitionfidelity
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
|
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
| fid_ident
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
| fid_ident
: string
| a_on_update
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
| fid_ident
: string
| a_on_update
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
| fid_ident
: string
| a_uses
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: string
| nextval('fid_ident.tickets_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| fid_ident
: string
| a_uses
: string
| seat
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_ident.seat_numbers'::REGCLASS)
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
| fid_ident
: string
| key_alone
: string
| rowid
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
| YES
: string
|
: string
|
: string
|
< row
: string
| fid_ident
: string
| key_alone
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
| fid_ident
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
| fid_ident
: string
| keyless
: string
| b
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
| fid_ident
: string
| keyless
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
| fid_ident
: string
| late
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
< row
: string
| fid_ident
: string
| named_one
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
| fid_ident
: string
| named_one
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
| fid_ident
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
| nextval('fid_ident.self_ref_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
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
| nextval('fid_ident.self_ref_id_seq'::REGCLASS)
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
| fid_ident
: string
| swap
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
| fid_ident
: string
| swap
: string
| a
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| nextval('fid_ident.swap_b_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
: string
| swap
: string
| b
: string
| bigint
: null
: int64 64
: int64 0
: int64 3
: string
| nextval('fid_ident.swap_a_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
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
: string
| nextval('fid_ident.tickets_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_ident
: string
| tickets
: string
| seat
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| nextval('fid_ident.seat_numbers'::REGCLASS)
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
| fid_ident
: string
| tickets
: string
| down
: string
| smallint
: null
: int64 16
: int64 0
: int64 3
: string
| nextval('fid_ident.tickets_down_seq'::REGCLASS)
: string
| NO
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
| d
< row
: string
| fid_ident
: string
| tickets
: string
| note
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
| fid_ident
: string
| tickets
: string
| body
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
| fid_ident
: string
| a_on_update
: string
| a_on_update_pkey
: string
| CREATE UNIQUE INDEX a_on_update_pkey ON omni_testdefinitionfidelity.fid_ident.a_on_update USING btree (id ASC)
: string
| CREATE UNIQUE INDEX a_on_update_pkey ON fid_ident.a_on_update (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| a_uses
: string
| a_uses_pkey
: string
| CREATE UNIQUE INDEX a_uses_pkey ON omni_testdefinitionfidelity.fid_ident.a_uses USING btree (id ASC)
: string
| CREATE UNIQUE INDEX a_uses_pkey ON fid_ident.a_uses (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| key_alone
: string
| key_alone_pkey
: string
| CREATE UNIQUE INDEX key_alone_pkey ON omni_testdefinitionfidelity.fid_ident.key_alone USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX key_alone_pkey ON fid_ident.key_alone (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testdefinitionfidelity.fid_ident.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_ident.keyless (rowid ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| late
: string
| late_pkey
: string
| CREATE UNIQUE INDEX late_pkey ON omni_testdefinitionfidelity.fid_ident.late USING btree (id ASC)
: string
| CREATE UNIQUE INDEX late_pkey ON fid_ident.late (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| named_one
: string
| named_one_pkey
: string
| CREATE UNIQUE INDEX named_one_pkey ON omni_testdefinitionfidelity.fid_ident.named_one USING btree (id ASC)
: string
| CREATE UNIQUE INDEX named_one_pkey ON fid_ident.named_one (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| self_ref
: string
| self_ref_pkey
: string
| CREATE UNIQUE INDEX self_ref_pkey ON omni_testdefinitionfidelity.fid_ident.self_ref USING btree (id ASC)
: string
| CREATE UNIQUE INDEX self_ref_pkey ON fid_ident.self_ref (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| swap
: string
| swap_pkey
: string
| CREATE UNIQUE INDEX swap_pkey ON omni_testdefinitionfidelity.fid_ident.swap USING btree (id ASC)
: string
| CREATE UNIQUE INDEX swap_pkey ON fid_ident.swap (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_ident
: string
| tickets
: string
| tickets_pkey
: string
| CREATE UNIQUE INDEX tickets_pkey ON omni_testdefinitionfidelity.fid_ident.tickets USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tickets_pkey ON fid_ident.tickets (id ASC)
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
| fid_ident
: string
| a_on_update
: string
| table
: string
| CREATE TABLE fid_ident.a_on_update (
| 	id INT8 NOT NULL,
| 	n INT8 NULL ON UPDATE nextval('fid_ident.tickets_id_seq'::REGCLASS),
| 	CONSTRAINT a_on_update_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| a_uses
: string
| table
: string
| CREATE TABLE fid_ident.a_uses (
| 	id INT8 NOT NULL DEFAULT nextval('fid_ident.tickets_id_seq'::REGCLASS),
| 	seat INT8 NULL DEFAULT nextval('fid_ident.seat_numbers'::REGCLASS),
| 	CONSTRAINT a_uses_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| key_alone
: string
| table
: string
| CREATE TABLE fid_ident.key_alone (
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	b INT8 NULL,
| 	CONSTRAINT key_alone_pkey PRIMARY KEY (rowid ASC),
| 	FAMILY f0 (rowid),
| 	FAMILY f1 (b)
| )
< row
: string
| fid_ident
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_ident.keyless (
| 	a INT8 NULL,
| 	b STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC),
| 	FAMILY fam_0_a_rowid (a, rowid),
| 	FAMILY fam_1_b (b)
| )
< row
: string
| fid_ident
: string
| late
: string
| table
: string
| CREATE TABLE fid_ident.late (
| 	id INT8 NOT NULL,
| 	a INT8 NULL,
| 	b INT8 NULL,
| 	c INT8 NULL,
| 	d INT8 NULL,
| 	CONSTRAINT late_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id, b),
| 	FAMILY f2 (a, d),
| 	FAMILY f3 (c)
| )
< row
: string
| fid_ident
: string
| named_one
: string
| table
: string
| CREATE TABLE fid_ident.named_one (
| 	id INT8 NOT NULL,
| 	v INT8 NULL,
| 	CONSTRAINT named_one_pkey PRIMARY KEY (id ASC),
| 	FAMILY solo (id, v)
| )
< row
: string
| fid_ident
: string
| self_ref
: string
| table
: string
| CREATE TABLE fid_ident.self_ref (
| 	id INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	v INT8 NULL DEFAULT nextval('fid_ident.self_ref_id_seq'::REGCLASS),
| 	CONSTRAINT self_ref_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| swap
: string
| table
: string
| CREATE TABLE fid_ident.swap (
| 	id INT8 NOT NULL,
| 	a INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	b INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	CONSTRAINT swap_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_ident
: string
| tickets
: string
| table
: string
| CREATE TABLE fid_ident.tickets (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (INCREMENT BY 5 MINVALUE 10 MAXVALUE 1000 CACHE 20),
| 	seat INT4 NOT NULL GENERATED BY DEFAULT AS IDENTITY,
| 	down INT2 NOT NULL GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2),
| 	note STRING NULL,
| 	body STRING NULL,
| 	CONSTRAINT tickets_pkey PRIMARY KEY (id ASC),
| 	FAMILY hot (id, seat, down, note),
| 	FAMILY cold (body)
| )
< row
: string
| fid_ident
: string
| tickets_id_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_ident.tickets_id_seq MINVALUE 10 MAXVALUE 1000 INCREMENT 5 START 10 CACHE 20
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
| fid_ident
: string
| a_on_update
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| a_uses
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| key_alone
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| late
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| named_one
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| self_ref
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
: string
| swap
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_ident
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
| fid_ident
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
| tickets
: string
| seat
< row
: string
| fid_ident
: string
| self_ref_id_seq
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
| fid_ident
: string
| swap_a_seq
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
| swap
: string
| b
< row
: string
| fid_ident
: string
| swap_b_seq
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
| swap
: string
| a
< row
: string
| fid_ident
: string
| tickets_down_seq
: string
| INT2
: string
| -1
: string
| -32768
: string
| -1
: string
| -2
: string
| NO
: string
| tickets
: string
| down
< row
: string
| fid_ident
: string
| tickets_id_seq
: string
| INT8
: string
| 10
: string
| 10
: string
| 1000
: string
| 5
: string
| NO
: string
| tickets
: string
| id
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
| DROP SCHEMA IF EXISTS "fid_ident" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_store;
< ok 0 -
> exec
| CREATE TABLE fid_store.expiring (id INT8 PRIMARY KEY, created TIMESTAMPTZ NOT NULL DEFAULT now()) WITH (ttl_expire_after = '3 days', ttl_job_cron = '@daily');
< ok 0 -
> exec
| CREATE TABLE fid_store.expires_at (id INT8 PRIMARY KEY, expires TIMESTAMPTZ NOT NULL) WITH (ttl_expiration_expression = 'expires', ttl_select_batch_size = 100);
< ok 0 -
> exec
| CREATE TABLE fid_store.tuned (id INT8 PRIMARY KEY) WITH (sql_stats_automatic_collection_enabled = false, exclude_data_from_backup = true);
< ok 0 -
> exec
| CREATE TABLE fid_store.touched (id INT8 PRIMARY KEY, at TIMESTAMPTZ DEFAULT now() ON UPDATE now(), n INT8 ON UPDATE 0, s STRING ON UPDATE 'it''s');
< ok 0 -
> exec
| COMMENT ON TABLE fid_store.touched IS 'reads ON UPDATE';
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
| omni_testdefinitionfidelity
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
|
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
| fid_store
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
| fid_store
: string
| expires_at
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
| fid_store
: string
| expires_at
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
| fid_store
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
| fid_store
: string
| expiring
: string
| created
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| now()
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
| fid_store
: string
| expiring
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
| fid_store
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
| fid_store
: string
| touched
: string
| at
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
| fid_store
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
| fid_store
: string
| touched
: string
| s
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
| fid_store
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
| fid_store
: string
| expires_at
: string
| expires_at_pkey
: string
| CREATE UNIQUE INDEX expires_at_pkey ON omni_testdefinitionfidelity.fid_store.expires_at USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expires_at_pkey ON fid_store.expires_at (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_store
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testdefinitionfidelity.fid_store.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_store.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_store
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testdefinitionfidelity.fid_store.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_store.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_store
: string
| tuned
: string
| tuned_pkey
: string
| CREATE UNIQUE INDEX tuned_pkey ON omni_testdefinitionfidelity.fid_store.tuned USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tuned_pkey ON fid_store.tuned (id ASC)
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
| fid_store
: string
| expires_at
: string
| table
: string
| CREATE TABLE fid_store.expires_at (
| 	id INT8 NOT NULL,
| 	expires TIMESTAMPTZ NOT NULL,
| 	CONSTRAINT expires_at_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'expires', ttl_select_batch_size = 100)
< row
: string
| fid_store
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_store.expiring (
| 	id INT8 NOT NULL,
| 	created TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL, ttl_job_cron = '@daily')
< row
: string
| fid_store
: string
| touched
: string
| table
: string
| CREATE TABLE fid_store.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ ON UPDATE now():::TIMESTAMPTZ,
| 	n INT8 NULL ON UPDATE 0:::INT8,
| 	s STRING NULL ON UPDATE e'it\'s':::STRING,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| );
| COMMENT ON TABLE fid_store.touched IS 'reads ON UPDATE'
< row
: string
| fid_store
: string
| tuned
: string
| table
: string
| CREATE TABLE fid_store.tuned (
| 	id INT8 NOT NULL,
| 	CONSTRAINT tuned_pkey PRIMARY KEY (id ASC)
| ) WITH (exclude_data_from_backup = true, sql_stats_automatic_collection_enabled = false)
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
| fid_store
: string
| expires_at
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='expires', ttl_select_batch_size=100
: bool false
: bool false
< row
: string
| fid_store
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL, ttl_job_cron='@daily'
: bool false
: bool false
< row
: string
| fid_store
: string
| touched
: int64 0
: string
| reads ON UPDATE
: null
: bool false
: bool false
< row
: string
| fid_store
: string
| tuned
: int64 0
: null
: string
| exclude_data_from_backup=true, sql_stats_automatic_collection_enabled=false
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
| DROP SCHEMA IF EXISTS "fid_store" CASCADE;
< ok 0 -
> exec
| SET statement_timeout = 0;
< ok 0 -
> exec
| SET lock_timeout = 0;
< ok 0 -
> exec
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
| SET standard_conforming_strings = on;
< ok 0 -
> exec
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
| SET check_function_bodies = false;
< ok 0 -
> exec
| SET xmloption = content;
< ok 0 -
> exec
| SET client_min_messages = warning;
< ok 0 -
> exec
| SET row_security = off;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_store";
< ok 0 -
> exec
| SET default_tablespace = '';
< ok 0 -
> exec
| CREATE TABLE "fid_store"."expires_at" (
|     "id" bigint NOT NULL,
|     "expires" timestamp with time zone NOT NULL,
|     CONSTRAINT "expires_at_pkey" PRIMARY KEY (id ASC)
| ) WITH (ttl='on', ttl_expiration_expression='expires', ttl_select_batch_size=100);
< ok 0 -
> exec
| CREATE TABLE "fid_store"."expiring" (
|     "id" bigint NOT NULL,
|     "created" timestamp with time zone DEFAULT now() NOT NULL,
|     CONSTRAINT "expiring_pkey" PRIMARY KEY (id ASC)
| ) WITH (ttl='on', ttl_expire_after='3 days':::INTERVAL, ttl_job_cron='@daily');
< ok 0 -
> exec
| CREATE TABLE "fid_store"."touched" (
|     "id" bigint NOT NULL,
|     "at" timestamp with time zone DEFAULT now() ON UPDATE now():::TIMESTAMPTZ,
|     "n" bigint ON UPDATE 0:::INT8,
|     "s" text ON UPDATE e'it\'s':::STRING,
|     CONSTRAINT "touched_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| COMMENT ON TABLE "fid_store"."touched" IS 'reads ON UPDATE';
< ok 0 -
> exec
| CREATE TABLE "fid_store"."tuned" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "tuned_pkey" PRIMARY KEY (id ASC)
| ) WITH (exclude_data_from_backup=true, sql_stats_automatic_collection_enabled=false);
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
| omni_testdefinitionfidelity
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
|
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
| fid_store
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
| fid_store
: string
| expires_at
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
| fid_store
: string
| expires_at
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
| fid_store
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
| fid_store
: string
| expiring
: string
| created
: string
| timestamp with time zone
: null
: null
: null
: int64 2
: string
| now()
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
| fid_store
: string
| expiring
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
| fid_store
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
| fid_store
: string
| touched
: string
| at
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
| fid_store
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
| fid_store
: string
| touched
: string
| s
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
| fid_store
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
| fid_store
: string
| expires_at
: string
| expires_at_pkey
: string
| CREATE UNIQUE INDEX expires_at_pkey ON omni_testdefinitionfidelity.fid_store.expires_at USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expires_at_pkey ON fid_store.expires_at (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_store
: string
| expiring
: string
| expiring_pkey
: string
| CREATE UNIQUE INDEX expiring_pkey ON omni_testdefinitionfidelity.fid_store.expiring USING btree (id ASC)
: string
| CREATE UNIQUE INDEX expiring_pkey ON fid_store.expiring (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_store
: string
| touched
: string
| touched_pkey
: string
| CREATE UNIQUE INDEX touched_pkey ON omni_testdefinitionfidelity.fid_store.touched USING btree (id ASC)
: string
| CREATE UNIQUE INDEX touched_pkey ON fid_store.touched (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_store
: string
| tuned
: string
| tuned_pkey
: string
| CREATE UNIQUE INDEX tuned_pkey ON omni_testdefinitionfidelity.fid_store.tuned USING btree (id ASC)
: string
| CREATE UNIQUE INDEX tuned_pkey ON fid_store.tuned (id ASC)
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
| fid_store
: string
| expires_at
: string
| table
: string
| CREATE TABLE fid_store.expires_at (
| 	id INT8 NOT NULL,
| 	expires TIMESTAMPTZ NOT NULL,
| 	CONSTRAINT expires_at_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expiration_expression = 'expires', ttl_select_batch_size = 100)
< row
: string
| fid_store
: string
| expiring
: string
| table
: string
| CREATE TABLE fid_store.expiring (
| 	id INT8 NOT NULL,
| 	created TIMESTAMPTZ NOT NULL DEFAULT now():::TIMESTAMPTZ,
| 	crdb_internal_expiration TIMESTAMPTZ NOT VISIBLE NOT NULL DEFAULT current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL ON UPDATE current_timestamp():::TIMESTAMPTZ + '3 days':::INTERVAL,
| 	CONSTRAINT expiring_pkey PRIMARY KEY (id ASC)
| ) WITH (ttl = 'on', ttl_expire_after = '3 days':::INTERVAL, ttl_job_cron = '@daily')
< row
: string
| fid_store
: string
| touched
: string
| table
: string
| CREATE TABLE fid_store.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMPTZ NULL DEFAULT now():::TIMESTAMPTZ ON UPDATE now():::TIMESTAMPTZ,
| 	n INT8 NULL ON UPDATE 0:::INT8,
| 	s STRING NULL ON UPDATE e'it\'s':::STRING,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC)
| );
| COMMENT ON TABLE fid_store.touched IS 'reads ON UPDATE'
< row
: string
| fid_store
: string
| tuned
: string
| table
: string
| CREATE TABLE fid_store.tuned (
| 	id INT8 NOT NULL,
| 	CONSTRAINT tuned_pkey PRIMARY KEY (id ASC)
| ) WITH (exclude_data_from_backup = true, sql_stats_automatic_collection_enabled = false)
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
| fid_store
: string
| expires_at
: int64 0
: null
: string
| ttl='on', ttl_expiration_expression='expires', ttl_select_batch_size=100
: bool false
: bool false
< row
: string
| fid_store
: string
| expiring
: int64 0
: null
: string
| ttl='on', ttl_expire_after='3 days':::INTERVAL, ttl_job_cron='@daily'
: bool false
: bool false
< row
: string
| fid_store
: string
| touched
: int64 0
: string
| reads ON UPDATE
: null
: bool false
: bool false
< row
: string
| fid_store
: string
| tuned
: int64 0
: null
: string
| exclude_data_from_backup=true, sql_stats_automatic_collection_enabled=false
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
| DROP SCHEMA IF EXISTS "fid_store" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_a;
< ok 0 -
> exec
| CREATE SCHEMA "Fid Mixed";
< ok 0 -
> exec
| CREATE TABLE fid_a.parents (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| CREATE TYPE "Fid Mixed"."Kind" AS ENUM ('first', 'second');
< ok 0 -
> exec
| CREATE TABLE "Fid Mixed"."Children" (
|     id INT8 PRIMARY KEY,
|     "Parent Id" INT8 REFERENCES fid_a.parents (id),
|     kind "Fid Mixed"."Kind" DEFAULT 'first'
| );
< ok 0 -
> exec
| CREATE FUNCTION fid_a.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.g() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.f() $$;
< ok 0 -
> exec
| CREATE FUNCTION "Fid Mixed".f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.g() $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.f(n INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.g() + n $$;
< ok 0 -
> exec
| CREATE TABLE fid_a.uses_g (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_a.g());
< ok 0 -
> exec
| CREATE FUNCTION fid_a.h(n INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT n $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.k() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.h(1:::INT8) $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.h(s STRING) RETURNS STRING LANGUAGE SQL AS $$ SELECT fid_a.k()::STRING || s $$;
< ok 0 -
> exec
| CREATE TABLE fid_a.uses_k (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_a.k());
< ok 0 -
> exec
| CREATE FUNCTION fid_a.p() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE TABLE fid_a.t_p (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_a.p());
< ok 0 -
> exec
| CREATE FUNCTION fid_a.p(n INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT count(*) + n FROM fid_a.t_p $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.z(n INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT n $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.a_calls_z() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.z(1:::INT8) $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.z(s STRING) RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.a_calls_z() $$;
< ok 0 -
> exec
| CREATE TABLE fid_a.uses_a (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_a.a_calls_z());
< ok 0 -
> exec
| CREATE FUNCTION fid_a.arr(a INT8[]) RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.b_calls_arr() RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.arr(ARRAY[1, 2]) $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.arr(a INT8, b INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT fid_a.b_calls_arr() $$;
< ok 0 -
> exec
| CREATE TABLE fid_a.uses_b (id INT8 PRIMARY KEY, v INT8 DEFAULT fid_a.b_calls_arr());
< ok 0 -
> exec
| CREATE VIEW "Fid Mixed".family AS SELECT p.id, c.id AS child FROM fid_a.parents AS p JOIN "Fid Mixed"."Children" AS c ON c."Parent Id" = p.id;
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
| omni_testdefinitionfidelity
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
|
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
| Fid Mixed
: null
< row
: string
| fid_a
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
| Fid Mixed
: string
| Children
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
| Fid Mixed
: string
| Children
: string
| Parent Id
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
| Fid Mixed
: string
| Children
: string
| kind
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| 'first'
: string
| YES
: null
: string
| Fid Mixed
: string
| Kind
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| Fid Mixed
: string
| family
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
| Fid Mixed
: string
| family
: string
| child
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
| fid_a
: string
| parents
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
| fid_a
: string
| t_p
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
| fid_a
: string
| t_p
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.p()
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
| fid_a
: string
| uses_a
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
| fid_a
: string
| uses_a
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.a_calls_z()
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
| fid_a
: string
| uses_b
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
| fid_a
: string
| uses_b
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.b_calls_arr()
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
| fid_a
: string
| uses_g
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
| fid_a
: string
| uses_g
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.g()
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
| fid_a
: string
| uses_k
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
| fid_a
: string
| uses_k
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.k()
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
| Fid Mixed
: string
| Children
: string
| Children_pkey
: string
| CREATE UNIQUE INDEX "Children_pkey" ON omni_testdefinitionfidelity."Fid Mixed"."Children" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "Children_pkey" ON "Fid Mixed"."Children" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| parents
: string
| parents_pkey
: string
| CREATE UNIQUE INDEX parents_pkey ON omni_testdefinitionfidelity.fid_a.parents USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parents_pkey ON fid_a.parents (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| t_p
: string
| t_p_pkey
: string
| CREATE UNIQUE INDEX t_p_pkey ON omni_testdefinitionfidelity.fid_a.t_p USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_p_pkey ON fid_a.t_p (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_a
: string
| uses_a_pkey
: string
| CREATE UNIQUE INDEX uses_a_pkey ON omni_testdefinitionfidelity.fid_a.uses_a USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_a_pkey ON fid_a.uses_a (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_b
: string
| uses_b_pkey
: string
| CREATE UNIQUE INDEX uses_b_pkey ON omni_testdefinitionfidelity.fid_a.uses_b USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_b_pkey ON fid_a.uses_b (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_g
: string
| uses_g_pkey
: string
| CREATE UNIQUE INDEX uses_g_pkey ON omni_testdefinitionfidelity.fid_a.uses_g USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_g_pkey ON fid_a.uses_g (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_k
: string
| uses_k_pkey
: string
| CREATE UNIQUE INDEX uses_k_pkey ON omni_testdefinitionfidelity.fid_a.uses_k USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_k_pkey ON fid_a.uses_k (id ASC)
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
| Fid Mixed
: string
| Children
: string
| table
: string
| CREATE TABLE "Fid Mixed"."Children" (
| 	id INT8 NOT NULL,
| 	"Parent Id" INT8 NULL,
| 	kind "Fid Mixed"."Kind" NULL DEFAULT 'first':::"Fid Mixed"."Kind",
| 	CONSTRAINT "Children_pkey" PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| parents
: string
| table
: string
| CREATE TABLE fid_a.parents (
| 	id INT8 NOT NULL,
| 	CONSTRAINT parents_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| t_p
: string
| table
: string
| CREATE TABLE fid_a.t_p (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.p(),
| 	CONSTRAINT t_p_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_a
: string
| table
: string
| CREATE TABLE fid_a.uses_a (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.a_calls_z(),
| 	CONSTRAINT uses_a_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_b
: string
| table
: string
| CREATE TABLE fid_a.uses_b (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.b_calls_arr(),
| 	CONSTRAINT uses_b_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_g
: string
| table
: string
| CREATE TABLE fid_a.uses_g (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.g(),
| 	CONSTRAINT uses_g_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_k
: string
| table
: string
| CREATE TABLE fid_a.uses_k (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.k(),
| 	CONSTRAINT uses_k_pkey PRIMARY KEY (id ASC)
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
< row
: string
| Fid Mixed
: string
| Children
: string
| Children_Parent Id_fkey
: string
| fid_a
: string
| parents
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY ("Parent Id") REFERENCES fid_a.parents(id)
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
| Fid Mixed
: string
| Children
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| parents
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| t_p
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_a
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_b
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_g
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_k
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
| Fid Mixed
: string
| family
: string
| SELECT p.id, c.id AS child FROM omni_testdefinitionfidelity.fid_a.parents AS p JOIN omni_testdefinitionfidelity."Fid Mixed"."Children" AS c ON c."Parent Id" = p.id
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
| Fid Mixed
: string
| family
: string
| Fid Mixed
: string
| Children
: string
| Parent Id
< row
: string
| Fid Mixed
: string
| family
: string
| Fid Mixed
: string
| Children
: string
| id
< row
: string
| Fid Mixed
: string
| family
: string
| fid_a
: string
| parents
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
| Fid Mixed
: string
| f
: string
| f()
: string
| CREATE FUNCTION "Fid Mixed".f()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.g();
| $$
< row
: string
| fid_a
: string
| a_calls_z
: string
| a_calls_z()
: string
| CREATE FUNCTION fid_a.a_calls_z()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.z(1:::INT8);
| $$
< row
: string
| fid_a
: string
| arr
: string
| arr(_int8)
: string
| CREATE FUNCTION fid_a.arr(a INT8[])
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
| fid_a
: string
| arr
: string
| arr(int8, int8)
: string
| CREATE FUNCTION fid_a.arr(a INT8, b INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.b_calls_arr();
| $$
< row
: string
| fid_a
: string
| b_calls_arr
: string
| b_calls_arr()
: string
| CREATE FUNCTION fid_a.b_calls_arr()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.arr(ARRAY[1:::INT8, 2:::INT8]:::INT8[]);
| $$
< row
: string
| fid_a
: string
| f
: string
| f()
: string
| CREATE FUNCTION fid_a.f()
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
| fid_a
: string
| f
: string
| f(int8)
: string
| CREATE FUNCTION fid_a.f(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.g() + n;
| $$
< row
: string
| fid_a
: string
| g
: string
| g()
: string
| CREATE FUNCTION fid_a.g()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.f();
| $$
< row
: string
| fid_a
: string
| h
: string
| h(int8)
: string
| CREATE FUNCTION fid_a.h(n INT8)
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
| fid_a
: string
| h
: string
| h(text)
: string
| CREATE FUNCTION fid_a.h(s STRING)
| 	RETURNS STRING
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.k()::STRING || s;
| $$
< row
: string
| fid_a
: string
| k
: string
| k()
: string
| CREATE FUNCTION fid_a.k()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.h(1:::INT8);
| $$
< row
: string
| fid_a
: string
| p
: string
| p()
: string
| CREATE FUNCTION fid_a.p()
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
| fid_a
: string
| p
: string
| p(int8)
: string
| CREATE FUNCTION fid_a.p(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) + n FROM omni_testdefinitionfidelity.fid_a.t_p;
| $$
< row
: string
| fid_a
: string
| z
: string
| z(int8)
: string
| CREATE FUNCTION fid_a.z(n INT8)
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
| fid_a
: string
| z
: string
| z(text)
: string
| CREATE FUNCTION fid_a.z(s STRING)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.a_calls_z();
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
< row
: string
| Fid Mixed
: string
| Kind
: string
| first
: null
: bool false
< row
: string
| Fid Mixed
: string
| Kind
: string
| second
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
| DROP SCHEMA IF EXISTS "Fid Mixed" CASCADE;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "fid_a" CASCADE;
< ok 0 -
> exec
| SET statement_timeout = 0;
< ok 0 -
> exec
| SET lock_timeout = 0;
< ok 0 -
> exec
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
| SET standard_conforming_strings = on;
< ok 0 -
> exec
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
| SET check_function_bodies = false;
< ok 0 -
> exec
| SET xmloption = content;
< ok 0 -
> exec
| SET client_min_messages = warning;
< ok 0 -
> exec
| SET row_security = off;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "Fid Mixed";
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_a";
< ok 0 -
> exec
| CREATE TYPE "Fid Mixed"."Kind" AS ENUM (
|     'first',
|     'second'
| );
< ok 0 -
> exec
| SET default_tablespace = '';
< ok 0 -
> exec
| CREATE TABLE "Fid Mixed"."Children" (
|     "id" bigint NOT NULL,
|     "Parent Id" bigint,
|     "kind" "Fid Mixed"."Kind" DEFAULT 'first',
|     CONSTRAINT "Children_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE FUNCTION fid_a.arr(a INT8[])
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.b_calls_arr()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.arr(ARRAY[1:::INT8, 2:::INT8]:::INT8[]);
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.arr(a INT8, b INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.b_calls_arr();
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.f()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.g()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.f();
| $$;
< ok 0 -
> exec
| CREATE FUNCTION "Fid Mixed".f()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.g();
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.f(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.g() + n;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.h(n INT8)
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
| CREATE FUNCTION fid_a.k()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.h(1:::INT8);
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.h(s STRING)
| 	RETURNS STRING
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.k()::STRING || s;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.p()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT 1;
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.z(n INT8)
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
| CREATE FUNCTION fid_a.a_calls_z()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.z(1:::INT8);
| $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_a.z(s STRING)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.a_calls_z();
| $$;
< ok 0 -
> exec
| CREATE TABLE "fid_a"."parents" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "parents_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE VIEW "Fid Mixed"."family" ("id", "child") AS 
| SELECT p.id, c.id AS child FROM fid_a.parents AS p JOIN "Fid Mixed"."Children" AS c ON c."Parent Id" = p.id;
< ok 0 -
> exec
| CREATE TABLE "fid_a"."t_p" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_a.p(),
|     CONSTRAINT "t_p_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE FUNCTION fid_a.p(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| SELECT count(*) + n FROM fid_a.t_p;
| $$;
< ok 0 -
> exec
| CREATE TABLE "fid_a"."uses_a" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_a.a_calls_z(),
|     CONSTRAINT "uses_a_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_a"."uses_b" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_a.b_calls_arr(),
|     CONSTRAINT "uses_b_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_a"."uses_g" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_a.g(),
|     CONSTRAINT "uses_g_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_a"."uses_k" (
|     "id" bigint NOT NULL,
|     "v" bigint DEFAULT fid_a.k(),
|     CONSTRAINT "uses_k_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER TABLE "Fid Mixed"."Children"
|     ADD CONSTRAINT "Children_Parent Id_fkey" FOREIGN KEY ("Parent Id")
|     REFERENCES "fid_a"."parents" ("id");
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
| omni_testdefinitionfidelity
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
|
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
| Fid Mixed
: null
< row
: string
| fid_a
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
| Fid Mixed
: string
| Children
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
| Fid Mixed
: string
| Children
: string
| Parent Id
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
| Fid Mixed
: string
| Children
: string
| kind
: string
| USER-DEFINED
: null
: null
: null
: int64 3
: string
| 'first'
: string
| YES
: null
: string
| Fid Mixed
: string
| Kind
: null
: string
| NO
: string
|
: string
|
: string
|
< row
: string
| Fid Mixed
: string
| family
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
| Fid Mixed
: string
| family
: string
| child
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
| fid_a
: string
| parents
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
| fid_a
: string
| t_p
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
| fid_a
: string
| t_p
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.p()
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
| fid_a
: string
| uses_a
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
| fid_a
: string
| uses_a
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.a_calls_z()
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
| fid_a
: string
| uses_b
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
| fid_a
: string
| uses_b
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.b_calls_arr()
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
| fid_a
: string
| uses_g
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
| fid_a
: string
| uses_g
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.g()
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
| fid_a
: string
| uses_k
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
| fid_a
: string
| uses_k
: string
| v
: string
| bigint
: null
: int64 64
: int64 0
: int64 2
: string
| fid_a.k()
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
| Fid Mixed
: string
| Children
: string
| Children_pkey
: string
| CREATE UNIQUE INDEX "Children_pkey" ON omni_testdefinitionfidelity."Fid Mixed"."Children" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "Children_pkey" ON "Fid Mixed"."Children" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| parents
: string
| parents_pkey
: string
| CREATE UNIQUE INDEX parents_pkey ON omni_testdefinitionfidelity.fid_a.parents USING btree (id ASC)
: string
| CREATE UNIQUE INDEX parents_pkey ON fid_a.parents (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| t_p
: string
| t_p_pkey
: string
| CREATE UNIQUE INDEX t_p_pkey ON omni_testdefinitionfidelity.fid_a.t_p USING btree (id ASC)
: string
| CREATE UNIQUE INDEX t_p_pkey ON fid_a.t_p (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_a
: string
| uses_a_pkey
: string
| CREATE UNIQUE INDEX uses_a_pkey ON omni_testdefinitionfidelity.fid_a.uses_a USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_a_pkey ON fid_a.uses_a (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_b
: string
| uses_b_pkey
: string
| CREATE UNIQUE INDEX uses_b_pkey ON omni_testdefinitionfidelity.fid_a.uses_b USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_b_pkey ON fid_a.uses_b (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_g
: string
| uses_g_pkey
: string
| CREATE UNIQUE INDEX uses_g_pkey ON omni_testdefinitionfidelity.fid_a.uses_g USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_g_pkey ON fid_a.uses_g (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_a
: string
| uses_k
: string
| uses_k_pkey
: string
| CREATE UNIQUE INDEX uses_k_pkey ON omni_testdefinitionfidelity.fid_a.uses_k USING btree (id ASC)
: string
| CREATE UNIQUE INDEX uses_k_pkey ON fid_a.uses_k (id ASC)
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
| Fid Mixed
: string
| Children
: string
| table
: string
| CREATE TABLE "Fid Mixed"."Children" (
| 	id INT8 NOT NULL,
| 	"Parent Id" INT8 NULL,
| 	kind "Fid Mixed"."Kind" NULL DEFAULT 'first':::"Fid Mixed"."Kind",
| 	CONSTRAINT "Children_pkey" PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| parents
: string
| table
: string
| CREATE TABLE fid_a.parents (
| 	id INT8 NOT NULL,
| 	CONSTRAINT parents_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| t_p
: string
| table
: string
| CREATE TABLE fid_a.t_p (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.p(),
| 	CONSTRAINT t_p_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_a
: string
| table
: string
| CREATE TABLE fid_a.uses_a (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.a_calls_z(),
| 	CONSTRAINT uses_a_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_b
: string
| table
: string
| CREATE TABLE fid_a.uses_b (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.b_calls_arr(),
| 	CONSTRAINT uses_b_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_g
: string
| table
: string
| CREATE TABLE fid_a.uses_g (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.g(),
| 	CONSTRAINT uses_g_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_a
: string
| uses_k
: string
| table
: string
| CREATE TABLE fid_a.uses_k (
| 	id INT8 NOT NULL,
| 	v INT8 NULL DEFAULT fid_a.k(),
| 	CONSTRAINT uses_k_pkey PRIMARY KEY (id ASC)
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
< row
: string
| Fid Mixed
: string
| Children
: string
| Children_Parent Id_fkey
: string
| fid_a
: string
| parents
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY ("Parent Id") REFERENCES fid_a.parents(id)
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
| Fid Mixed
: string
| Children
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| parents
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| t_p
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_a
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_b
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_g
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_a
: string
| uses_k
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
| Fid Mixed
: string
| family
: string
| SELECT p.id, c.id AS child FROM omni_testdefinitionfidelity.fid_a.parents AS p JOIN omni_testdefinitionfidelity."Fid Mixed"."Children" AS c ON c."Parent Id" = p.id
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
| Fid Mixed
: string
| family
: string
| Fid Mixed
: string
| Children
: string
| Parent Id
< row
: string
| Fid Mixed
: string
| family
: string
| Fid Mixed
: string
| Children
: string
| id
< row
: string
| Fid Mixed
: string
| family
: string
| fid_a
: string
| parents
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
| Fid Mixed
: string
| f
: string
| f()
: string
| CREATE FUNCTION "Fid Mixed".f()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.g();
| $$
< row
: string
| fid_a
: string
| a_calls_z
: string
| a_calls_z()
: string
| CREATE FUNCTION fid_a.a_calls_z()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.z(1:::INT8);
| $$
< row
: string
| fid_a
: string
| arr
: string
| arr(_int8)
: string
| CREATE FUNCTION fid_a.arr(a INT8[])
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
| fid_a
: string
| arr
: string
| arr(int8, int8)
: string
| CREATE FUNCTION fid_a.arr(a INT8, b INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.b_calls_arr();
| $$
< row
: string
| fid_a
: string
| b_calls_arr
: string
| b_calls_arr()
: string
| CREATE FUNCTION fid_a.b_calls_arr()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.arr(ARRAY[1:::INT8, 2:::INT8]:::INT8[]);
| $$
< row
: string
| fid_a
: string
| f
: string
| f()
: string
| CREATE FUNCTION fid_a.f()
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
| fid_a
: string
| f
: string
| f(int8)
: string
| CREATE FUNCTION fid_a.f(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.g() + n;
| $$
< row
: string
| fid_a
: string
| g
: string
| g()
: string
| CREATE FUNCTION fid_a.g()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.f();
| $$
< row
: string
| fid_a
: string
| h
: string
| h(int8)
: string
| CREATE FUNCTION fid_a.h(n INT8)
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
| fid_a
: string
| h
: string
| h(text)
: string
| CREATE FUNCTION fid_a.h(s STRING)
| 	RETURNS STRING
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.k()::STRING || s;
| $$
< row
: string
| fid_a
: string
| k
: string
| k()
: string
| CREATE FUNCTION fid_a.k()
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.h(1:::INT8);
| $$
< row
: string
| fid_a
: string
| p
: string
| p()
: string
| CREATE FUNCTION fid_a.p()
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
| fid_a
: string
| p
: string
| p(int8)
: string
| CREATE FUNCTION fid_a.p(n INT8)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT count(*) + n FROM omni_testdefinitionfidelity.fid_a.t_p;
| $$
< row
: string
| fid_a
: string
| z
: string
| z(int8)
: string
| CREATE FUNCTION fid_a.z(n INT8)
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
| fid_a
: string
| z
: string
| z(text)
: string
| CREATE FUNCTION fid_a.z(s STRING)
| 	RETURNS INT8
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT fid_a.a_calls_z();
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
< row
: string
| Fid Mixed
: string
| Kind
: string
| first
: null
: bool false
< row
: string
| Fid Mixed
: string
| Kind
: string
| second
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
| DROP SCHEMA IF EXISTS "Fid Mixed" CASCADE;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "fid_a" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_uniq;
< ok 0 -
> exec
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE TABLE fid_uniq.members (
|     id INT8 PRIMARY KEY,
|     email STRING UNIQUE WITHOUT INDEX,
|     "Team Id" INT8,
|     active BOOL,
|     CONSTRAINT one_team UNIQUE WITHOUT INDEX ("Team Id", email) WHERE active,
|     UNIQUE WITHOUT INDEX ("Team Id")
| );
< ok 0 -
> exec
| ALTER TABLE fid_uniq.members ADD CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT one_team ON fid_uniq.members IS 'one member a team';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT members_pkey ON fid_uniq.members IS 'the member';
< ok 0 -
> exec
| CREATE TABLE fid_uniq.badges (id INT8 PRIMARY KEY, email STRING REFERENCES fid_uniq.members (email), code STRING CONSTRAINT badge_code UNIQUE);
< ok 0 -
> exec
| COMMENT ON CONSTRAINT badge_code ON fid_uniq.badges IS 'the constraint';
< ok 0 -
> exec
| COMMENT ON INDEX fid_uniq.badges@badge_code IS 'the index';
< ok 0 -
> exec
| CREATE TABLE fid_uniq.keyless (a INT8);
< ok 0 -
> exec
| COMMENT ON COLUMN fid_uniq.keyless.rowid IS 'the hidden column';
< ok 0 -
> exec
| COMMENT ON INDEX fid_uniq.keyless@keyless_pkey IS 'its index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT keyless_pkey ON fid_uniq.keyless IS 'its key';
< ok 0 -
> exec
| CREATE SEQUENCE fid_uniq.per_node PER NODE CACHE 16;
< ok 0 -
> exec
| CREATE SEQUENCE fid_uniq.unordered VIRTUAL;
< ok 0 -
> exec
| CREATE TABLE fid_uniq.numbered (
|     id INT8 GENERATED ALWAYS AS IDENTITY (VIRTUAL) PRIMARY KEY,
|     n INT8 GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20)
| );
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
| omni_testdefinitionfidelity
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
|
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| nextval('fid_uniq.numbered_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_uniq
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
| nextval('fid_uniq.numbered_n_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_uniq
: string
| badges
: string
| badge_code
: string
| CREATE UNIQUE INDEX badge_code ON omni_testdefinitionfidelity.fid_uniq.badges USING btree (code ASC)
: string
| CREATE UNIQUE INDEX badge_code ON fid_uniq.badges (code ASC)
: null
: string
| the index
< row
: string
| fid_uniq
: string
| badges
: string
| badges_pkey
: string
| CREATE UNIQUE INDEX badges_pkey ON omni_testdefinitionfidelity.fid_uniq.badges USING btree (id ASC)
: string
| CREATE UNIQUE INDEX badges_pkey ON fid_uniq.badges (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_uniq
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testdefinitionfidelity.fid_uniq.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_uniq.keyless (rowid ASC)
: string
| PRIMARY KEY
: string
| its index
< row
: string
| fid_uniq
: string
| members
: string
| members_pkey
: string
| CREATE UNIQUE INDEX members_pkey ON omni_testdefinitionfidelity.fid_uniq.members USING btree (id ASC)
: string
| CREATE UNIQUE INDEX members_pkey ON fid_uniq.members (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_uniq
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON omni_testdefinitionfidelity.fid_uniq.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON fid_uniq.numbered (id ASC)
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
: string
| members
: string
| unique_Team Id
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id)
: bool true
: null
< row
: string
| fid_uniq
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
| fid_uniq
: string
| badges
: string
| badge_code
: string
| code
< row
: string
| fid_uniq
: string
| badges
: string
| badges_email_fkey
: string
| email
< row
: string
| fid_uniq
: string
| badges
: string
| badges_pkey
: string
| id
< row
: string
| fid_uniq
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| fid_uniq
: string
| members
: string
| members_pkey
: string
| id
< row
: string
| fid_uniq
: string
| members
: string
| one_active
: string
| active
< row
: string
| fid_uniq
: string
| members
: string
| one_team
: string
| Team Id
< row
: string
| fid_uniq
: string
| members
: string
| one_team
: string
| email
< row
: string
| fid_uniq
: string
| members
: string
| unique_Team Id
: string
| Team Id
< row
: string
| fid_uniq
: string
| members
: string
| unique_email
: string
| email
< row
: string
| fid_uniq
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| fid_uniq
: string
| numbered_id_seq
: string
| primary
: string
| value
< row
: string
| fid_uniq
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| fid_uniq
: string
| per_node
: string
| primary
: string
| value
< row
: string
| fid_uniq
: string
| unordered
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
| fid_uniq
: string
| badges
: string
| table
: string
| CREATE TABLE fid_uniq.badges (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	code STRING NULL,
| 	CONSTRAINT badges_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX badge_code (code ASC)
| );
| COMMENT ON INDEX fid_uniq.badges@badge_code IS 'the index';
| COMMENT ON CONSTRAINT badge_code ON fid_uniq.badges IS 'the constraint'
< row
: string
| fid_uniq
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_uniq.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN fid_uniq.keyless.rowid IS 'the hidden column';
| COMMENT ON INDEX fid_uniq.keyless@keyless_pkey IS 'its index';
| COMMENT ON CONSTRAINT keyless_pkey ON fid_uniq.keyless IS 'its key'
< row
: string
| fid_uniq
: string
| members
: string
| table
: string
| CREATE TABLE fid_uniq.members (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	"Team Id" INT8 NULL,
| 	active BOOL NULL,
| 	CONSTRAINT members_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT unique_email UNIQUE WITHOUT INDEX (email),
| 	CONSTRAINT one_team UNIQUE WITHOUT INDEX (email, Team Id) WHERE active,
| 	CONSTRAINT "unique_Team Id" UNIQUE WITHOUT INDEX (Team Id),
| 	CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID
| );
| COMMENT ON CONSTRAINT members_pkey ON fid_uniq.members IS 'the member';
| COMMENT ON CONSTRAINT one_team ON fid_uniq.members IS 'one member a team'
< row
: string
| fid_uniq
: string
| numbered
: string
| table
: string
| CREATE TABLE fid_uniq.numbered (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (VIRTUAL),
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20),
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_uniq
: string
| numbered_id_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.numbered_id_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| fid_uniq
: string
| numbered_n_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.numbered_n_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 5 PER NODE CACHE 20
< row
: string
| fid_uniq
: string
| per_node
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.per_node MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 16
< row
: string
| fid_uniq
: string
| unordered
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.unordered MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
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
| fid_uniq
: string
| badges
: string
| badges_email_fkey
: string
| fid_uniq
: string
| members
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (email) REFERENCES fid_uniq.members(email)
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
| fid_uniq
: string
| badges
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_uniq
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_uniq
: string
| members
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_uniq
: string
| numbered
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| DROP SCHEMA IF EXISTS "fid_uniq" CASCADE;
< ok 0 -
> exec
| SET statement_timeout = 0;
< ok 0 -
> exec
| SET lock_timeout = 0;
< ok 0 -
> exec
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
| SET standard_conforming_strings = on;
< ok 0 -
> exec
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
| SET check_function_bodies = false;
< ok 0 -
> exec
| SET xmloption = content;
< ok 0 -
> exec
| SET client_min_messages = warning;
< ok 0 -
> exec
| SET row_security = off;
< ok 0 -
> exec
| SET experimental_enable_unique_without_index_constraints = true;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_uniq";
< ok 0 -
> exec
| CREATE SEQUENCE "fid_uniq"."per_node"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	PER NODE CACHE 16
| 	NO CYCLE;
< ok 0 -
> exec
| CREATE SEQUENCE "fid_uniq"."unordered"
|     AS INT8
| 	START WITH 1
| 	INCREMENT BY 1
| 	MINVALUE 1
| 	MAXVALUE 9223372036854775807
| 	VIRTUAL
| 	NO CYCLE;
< ok 0 -
> exec
| SET default_tablespace = '';
< ok 0 -
> exec
| CREATE TABLE "fid_uniq"."badges" (
|     "id" bigint NOT NULL,
|     "email" text,
|     "code" text,
|     CONSTRAINT "badges_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE UNIQUE INDEX badge_code ON fid_uniq.badges (code ASC);
< ok 0 -
> exec
| COMMENT ON INDEX "fid_uniq"."badges"@"badge_code" IS 'the index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "badge_code" ON "fid_uniq"."badges" IS 'the constraint';
< ok 0 -
> exec
| CREATE TABLE "fid_uniq"."keyless" (
|     "a" bigint
| );
< ok 0 -
> exec
| COMMENT ON COLUMN "fid_uniq"."keyless"."rowid" IS 'the hidden column';
< ok 0 -
> exec
| COMMENT ON INDEX "fid_uniq"."keyless"@"keyless_pkey" IS 'its index';
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "keyless_pkey" ON "fid_uniq"."keyless" IS 'its key';
< ok 0 -
> exec
| CREATE TABLE "fid_uniq"."members" (
|     "id" bigint NOT NULL,
|     "email" text,
|     "Team Id" bigint,
|     "active" boolean,
|     CONSTRAINT "members_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "members_pkey" ON "fid_uniq"."members" IS 'the member';
< ok 0 -
> exec
| ALTER TABLE "fid_uniq"."members" ADD CONSTRAINT "one_active" UNIQUE WITHOUT INDEX (active) NOT VALID;
< ok 0 -
> exec
| ALTER TABLE "fid_uniq"."members" ADD CONSTRAINT "one_team" UNIQUE WITHOUT INDEX ("Team Id", email) WHERE active;
< ok 0 -
> exec
| COMMENT ON CONSTRAINT "one_team" ON "fid_uniq"."members" IS 'one member a team';
< ok 0 -
> exec
| ALTER TABLE "fid_uniq"."members" ADD CONSTRAINT "unique_Team Id" UNIQUE WITHOUT INDEX ("Team Id");
< ok 0 -
> exec
| ALTER TABLE "fid_uniq"."members" ADD CONSTRAINT "unique_email" UNIQUE WITHOUT INDEX (email);
< ok 0 -
> exec
| CREATE TABLE "fid_uniq"."numbered" (
|     "id" bigint GENERATED ALWAYS AS IDENTITY (VIRTUAL) NOT NULL,
|     "n" bigint GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20) NOT NULL,
|     CONSTRAINT "numbered_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| ALTER TABLE "fid_uniq"."badges"
|     ADD CONSTRAINT "badges_email_fkey" FOREIGN KEY ("email")
|     REFERENCES "fid_uniq"."members" ("email");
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
| omni_testdefinitionfidelity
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
|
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| nextval('fid_uniq.numbered_id_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_uniq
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
| nextval('fid_uniq.numbered_n_seq'::REGCLASS)
: string
| NO
: null
: string
| pg_catalog
: string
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
| fid_uniq
: string
| badges
: string
| badge_code
: string
| CREATE UNIQUE INDEX badge_code ON omni_testdefinitionfidelity.fid_uniq.badges USING btree (code ASC)
: string
| CREATE UNIQUE INDEX badge_code ON fid_uniq.badges (code ASC)
: null
: string
| the index
< row
: string
| fid_uniq
: string
| badges
: string
| badges_pkey
: string
| CREATE UNIQUE INDEX badges_pkey ON omni_testdefinitionfidelity.fid_uniq.badges USING btree (id ASC)
: string
| CREATE UNIQUE INDEX badges_pkey ON fid_uniq.badges (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_uniq
: string
| keyless
: string
| keyless_pkey
: string
| CREATE UNIQUE INDEX keyless_pkey ON omni_testdefinitionfidelity.fid_uniq.keyless USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX keyless_pkey ON fid_uniq.keyless (rowid ASC)
: string
| PRIMARY KEY
: string
| its index
< row
: string
| fid_uniq
: string
| members
: string
| members_pkey
: string
| CREATE UNIQUE INDEX members_pkey ON omni_testdefinitionfidelity.fid_uniq.members USING btree (id ASC)
: string
| CREATE UNIQUE INDEX members_pkey ON fid_uniq.members (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_uniq
: string
| numbered
: string
| numbered_pkey
: string
| CREATE UNIQUE INDEX numbered_pkey ON omni_testdefinitionfidelity.fid_uniq.numbered USING btree (id ASC)
: string
| CREATE UNIQUE INDEX numbered_pkey ON fid_uniq.numbered (id ASC)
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
: string
| members
: string
| unique_Team Id
: bool true
: string
| UNIQUE WITHOUT INDEX (Team Id)
: bool true
: null
< row
: string
| fid_uniq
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
| fid_uniq
: string
| badges
: string
| badge_code
: string
| code
< row
: string
| fid_uniq
: string
| badges
: string
| badges_email_fkey
: string
| email
< row
: string
| fid_uniq
: string
| badges
: string
| badges_pkey
: string
| id
< row
: string
| fid_uniq
: string
| keyless
: string
| keyless_pkey
: string
| rowid
< row
: string
| fid_uniq
: string
| members
: string
| members_pkey
: string
| id
< row
: string
| fid_uniq
: string
| members
: string
| one_active
: string
| active
< row
: string
| fid_uniq
: string
| members
: string
| one_team
: string
| Team Id
< row
: string
| fid_uniq
: string
| members
: string
| one_team
: string
| email
< row
: string
| fid_uniq
: string
| members
: string
| unique_Team Id
: string
| Team Id
< row
: string
| fid_uniq
: string
| members
: string
| unique_email
: string
| email
< row
: string
| fid_uniq
: string
| numbered
: string
| numbered_pkey
: string
| id
< row
: string
| fid_uniq
: string
| numbered_id_seq
: string
| primary
: string
| value
< row
: string
| fid_uniq
: string
| numbered_n_seq
: string
| primary
: string
| value
< row
: string
| fid_uniq
: string
| per_node
: string
| primary
: string
| value
< row
: string
| fid_uniq
: string
| unordered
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
| fid_uniq
: string
| badges
: string
| table
: string
| CREATE TABLE fid_uniq.badges (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	code STRING NULL,
| 	CONSTRAINT badges_pkey PRIMARY KEY (id ASC),
| 	UNIQUE INDEX badge_code (code ASC)
| );
| COMMENT ON INDEX fid_uniq.badges@badge_code IS 'the index';
| COMMENT ON CONSTRAINT badge_code ON fid_uniq.badges IS 'the constraint'
< row
: string
| fid_uniq
: string
| keyless
: string
| table
: string
| CREATE TABLE fid_uniq.keyless (
| 	a INT8 NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT keyless_pkey PRIMARY KEY (rowid ASC)
| );
| COMMENT ON COLUMN fid_uniq.keyless.rowid IS 'the hidden column';
| COMMENT ON INDEX fid_uniq.keyless@keyless_pkey IS 'its index';
| COMMENT ON CONSTRAINT keyless_pkey ON fid_uniq.keyless IS 'its key'
< row
: string
| fid_uniq
: string
| members
: string
| table
: string
| CREATE TABLE fid_uniq.members (
| 	id INT8 NOT NULL,
| 	email STRING NULL,
| 	"Team Id" INT8 NULL,
| 	active BOOL NULL,
| 	CONSTRAINT members_pkey PRIMARY KEY (id ASC),
| 	CONSTRAINT one_active UNIQUE WITHOUT INDEX (active) NOT VALID,
| 	CONSTRAINT one_team UNIQUE WITHOUT INDEX (email, Team Id) WHERE active,
| 	CONSTRAINT "unique_Team Id" UNIQUE WITHOUT INDEX (Team Id),
| 	CONSTRAINT unique_email UNIQUE WITHOUT INDEX (email)
| );
| COMMENT ON CONSTRAINT members_pkey ON fid_uniq.members IS 'the member';
| COMMENT ON CONSTRAINT one_team ON fid_uniq.members IS 'one member a team'
< row
: string
| fid_uniq
: string
| numbered
: string
| table
: string
| CREATE TABLE fid_uniq.numbered (
| 	id INT8 NOT NULL GENERATED ALWAYS AS IDENTITY (VIRTUAL),
| 	n INT8 NOT NULL GENERATED BY DEFAULT AS IDENTITY (START WITH 5 PER NODE CACHE 20),
| 	CONSTRAINT numbered_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_uniq
: string
| numbered_id_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.numbered_id_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
< row
: string
| fid_uniq
: string
| numbered_n_seq
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.numbered_n_seq MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 5 PER NODE CACHE 20
< row
: string
| fid_uniq
: string
| per_node
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.per_node AS INT8 MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 16
< row
: string
| fid_uniq
: string
| unordered
: string
| sequence
: string
| CREATE SEQUENCE fid_uniq.unordered AS INT8 MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 VIRTUAL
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
| fid_uniq
: string
| badges
: string
| badges_email_fkey
: string
| fid_uniq
: string
| members
: string
| a
: string
| a
: string
| s
: string
| FOREIGN KEY (email) REFERENCES fid_uniq.members(email)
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
| fid_uniq
: string
| badges
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_uniq
: string
| keyless
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_uniq
: string
| members
: int64 0
: null
: null
: bool false
: bool false
< row
: string
| fid_uniq
: string
| numbered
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| fid_uniq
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
| DROP SCHEMA IF EXISTS "fid_uniq" CASCADE;
< ok 0 -
> exec
| CREATE SCHEMA fid_guard;
< ok 0 -
> exec
| CREATE TYPE fid_guard.pair AS (a INT8, b STRING);
< ok 0 -
> exec
| COMMENT ON TYPE fid_guard.pair IS 'two values';
< ok 0 -
> exec
| CREATE TABLE fid_guard.log (op STRING);
< ok 0 -
> exec
| CREATE TABLE fid_guard."Doc s" (id INT8 PRIMARY KEY, "Own er" STRING, n INT8);
< ok 0 -
> exec
| CREATE FUNCTION fid_guard.may_read(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'x' $$;
< ok 0 -
> exec
| CREATE FUNCTION fid_guard."Log It"() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN INSERT INTO fid_guard.log VALUES (TG_OP); RETURN NEW; END $$;
< ok 0 -
> exec
| ALTER TABLE fid_guard."Doc s" ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE POLICY everyone ON fid_guard."Doc s";
< ok 0 -
> exec
| CREATE POLICY "By Owner" ON fid_guard."Doc s" AS RESTRICTIVE FOR SELECT TO root, public USING (fid_guard.may_read("Own er"));
< ok 0 -
> exec
| CREATE POLICY adds ON fid_guard."Doc s" FOR INSERT WITH CHECK ("Own er" = 'it''s' AND n > 0);
< ok 0 -
> exec
| CREATE POLICY edits ON fid_guard."Doc s" FOR UPDATE USING (n > 0) WITH CHECK (n > 1);
< ok 0 -
> exec
| CREATE TRIGGER "Log Change" BEFORE INSERT OR UPDATE ON fid_guard."Doc s" FOR EACH ROW WHEN ((NEW).n > 1) EXECUTE FUNCTION fid_guard."Log It"('one', 'two');
< ok 0 -
> exec
| CREATE TRIGGER log_removal AFTER DELETE ON fid_guard."Doc s" FOR EACH ROW EXECUTE FUNCTION fid_guard."Log It"();
< ok 0 -
> exec
| CREATE TABLE fid_guard.forced (id INT8 PRIMARY KEY);
< ok 0 -
> exec
| ALTER TABLE fid_guard.forced FORCE ROW LEVEL SECURITY;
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
| omni_testdefinitionfidelity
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
|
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
| fid_guard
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
| fid_guard
: string
| Doc s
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
| fid_guard
: string
| Doc s
: string
| Own er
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
| fid_guard
: string
| Doc s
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
| fid_guard
: string
| forced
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
| fid_guard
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
| fid_guard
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
| fid_guard
: string
| Doc s
: string
| Doc s_pkey
: string
| CREATE UNIQUE INDEX "Doc s_pkey" ON omni_testdefinitionfidelity.fid_guard."Doc s" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "Doc s_pkey" ON fid_guard."Doc s" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_guard
: string
| forced
: string
| forced_pkey
: string
| CREATE UNIQUE INDEX forced_pkey ON omni_testdefinitionfidelity.fid_guard.forced USING btree (id ASC)
: string
| CREATE UNIQUE INDEX forced_pkey ON fid_guard.forced (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_guard
: string
| log
: string
| log_pkey
: string
| CREATE UNIQUE INDEX log_pkey ON omni_testdefinitionfidelity.fid_guard.log USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX log_pkey ON fid_guard.log (rowid ASC)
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
| fid_guard
: string
| Doc s
: string
| table
: string
| CREATE TABLE fid_guard."Doc s" (
| 	id INT8 NOT NULL,
| 	"Own er" STRING NULL,
| 	n INT8 NULL,
| 	CONSTRAINT "Doc s_pkey" PRIMARY KEY (id ASC)
| )
< row
: string
| fid_guard
: string
| forced
: string
| table
: string
| CREATE TABLE fid_guard.forced (
| 	id INT8 NOT NULL,
| 	CONSTRAINT forced_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_guard
: string
| log
: string
| table
: string
| CREATE TABLE fid_guard.log (
| 	op STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT log_pkey PRIMARY KEY (rowid ASC)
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
| fid_guard
: string
| Doc s
: int64 0
: null
: null
: bool true
: bool true
< row
: string
| fid_guard
: string
| forced
: int64 0
: null
: null
: bool false
: bool true
< row
: string
| fid_guard
: string
| log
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
| fid_guard
: string
| Doc s
: string
| By Owner
: bool true
: string
| ["public", "root"]
: string
| SELECT
: string
| fid_guard.may_read("Own er")
: null
< row
: string
| fid_guard
: string
| Doc s
: string
| adds
: bool false
: string
| ["public"]
: string
| INSERT
: null
: string
| ("Own er" = e'it\'s':::STRING) AND (n > 0:::INT8)
< row
: string
| fid_guard
: string
| Doc s
: string
| edits
: bool false
: string
| ["public"]
: string
| UPDATE
: string
| n > 0:::INT8
: string
| n > 1:::INT8
< row
: string
| fid_guard
: string
| Doc s
: string
| everyone
: bool false
: string
| ["public"]
: string
| ALL
: null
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
| fid_guard
: string
| Log It
: string
| Log It()
: string
| CREATE FUNCTION fid_guard."Log It"()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	INSERT INTO fid_guard.log VALUES (tg_op);
| 	RETURN new;
| 	END;
| $$
< row
: string
| fid_guard
: string
| may_read
: string
| may_read(text)
: string
| CREATE FUNCTION fid_guard.may_read(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'x';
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
| fid_guard
: string
| Doc s
: bool true
< row
: string
| fid_guard
: string
| forced
: bool true
< row
: string
| fid_guard
: string
| log
: bool true
> query
| SELECT * FROM (SELECT 0, trigger_name FROM [SHOW TRIGGERS FROM fid_guard."Doc s"] UNION ALL SELECT 1, trigger_name FROM [SHOW TRIGGERS FROM fid_guard.forced] UNION ALL SELECT 2, trigger_name FROM [SHOW TRIGGERS FROM fid_guard.log]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| "Log Change"
< row
: int64 0
: string
| log_removal
> query
| SELECT * FROM (SELECT 0, create_statement FROM [SHOW CREATE TRIGGER log_removal ON fid_guard."Doc s"]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| CREATE TRIGGER log_removal AFTER DELETE ON omni_testdefinitionfidelity.fid_guard."Doc s" FOR EACH ROW EXECUTE FUNCTION omni_testdefinitionfidelity.fid_guard."Log It"()
> query
|
| SELECT n.nspname, c.relname, t.trigger::STRING, fn.nspname, f.proname
| FROM (
| 	SELECT id, jsonb_array_elements(descriptor->'table'->'triggers') AS trigger
| 	FROM crdb_internal.kv_catalog_descriptor
| 	WHERE descriptor->'table'->'triggers' IS NOT NULL
| ) t
| JOIN pg_catalog.pg_class c ON c.oid::INT8 = t.id
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| JOIN pg_catalog.pg_proc f ON f.oid::INT8 = (t.trigger->>'funcId')::INT8 + 100000
| JOIN pg_catalog.pg_namespace fn ON fn.oid = f.pronamespace
| WHERE n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname, (t.trigger->>'id')::INT8;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "trigger" "TEXT"
< column "nspname" "NAME"
< column "proname" "NAME"
< row
: string
| fid_guard
: string
| Doc s
: string
| {"actionTime": "BEFORE", "dependsOn": [299], "dependsOnRoutines": [302], "enabled": true, "events": [{"type": "INSERT"}, {"type": "UPDATE"}], "forEachRow": true, "funcArgs": ["one", "two"], "funcBody": "BEGIN\nINSERT INTO omni_testdefinitionfidelity.fid_guard.log VALUES (tg_op);\nRETURN new;\nEND;\n", "funcId": 302, "id": 1, "name": "Log Change", "whenExpr": "((new).n > 1)"}
: string
| fid_guard
: string
| Log It
< row
: string
| fid_guard
: string
| Doc s
: string
| {"actionTime": "AFTER", "dependsOn": [299], "dependsOnRoutines": [302], "enabled": true, "events": [{"type": "DELETE"}], "forEachRow": true, "funcBody": "BEGIN\nINSERT INTO omni_testdefinitionfidelity.fid_guard.log VALUES (tg_op);\nRETURN new;\nEND;\n", "funcId": 302, "id": 2, "name": "log_removal"}
: string
| fid_guard
: string
| Log It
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
< row
: string
| fid_guard
: string
| pair
: string
| a
: string
| bigint
: string
| two values
< row
: string
| fid_guard
: string
| pair
: string
| b
: string
| text
: string
| two values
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
| DROP SCHEMA IF EXISTS "fid_guard" CASCADE;
< ok 0 -
> exec
| SET statement_timeout = 0;
< ok 0 -
> exec
| SET lock_timeout = 0;
< ok 0 -
> exec
| SET idle_in_transaction_session_timeout = 0;
< ok 0 -
> exec
| SET client_encoding = 'UTF8';
< ok 0 -
> exec
| SET standard_conforming_strings = on;
< ok 0 -
> exec
| SELECT pg_catalog.set_config('search_path', '', false);
< ok 1 -
> exec
| SET check_function_bodies = false;
< ok 0 -
> exec
| SET xmloption = content;
< ok 0 -
> exec
| SET client_min_messages = warning;
< ok 0 -
> exec
| SET row_security = off;
< ok 0 -
> exec
| CREATE SCHEMA IF NOT EXISTS "fid_guard";
< ok 0 -
> exec
| CREATE TYPE "fid_guard"."pair" AS (
|     "a" bigint,
|     "b" text
| );
< ok 0 -
> exec
| COMMENT ON TYPE "fid_guard"."pair" IS 'two values';
< ok 0 -
> exec
| SET default_tablespace = '';
< ok 0 -
> exec
| CREATE FUNCTION fid_guard.may_read(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'x';
| $$;
< ok 0 -
> exec
| CREATE TABLE "fid_guard"."Doc s" (
|     "id" bigint NOT NULL,
|     "Own er" text,
|     "n" bigint,
|     CONSTRAINT "Doc s_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_guard"."forced" (
|     "id" bigint NOT NULL,
|     CONSTRAINT "forced_pkey" PRIMARY KEY (id ASC)
| );
< ok 0 -
> exec
| CREATE TABLE "fid_guard"."log" (
|     "op" text
| );
< ok 0 -
> exec
| CREATE FUNCTION fid_guard."Log It"()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	INSERT INTO fid_guard.log VALUES (tg_op);
| 	RETURN new;
| 	END;
| $$;
< ok 0 -
> exec
| CREATE POLICY "By Owner" ON "fid_guard"."Doc s" AS RESTRICTIVE FOR SELECT TO public, root USING (fid_guard.may_read("Own er"));
< ok 0 -
> exec
| CREATE POLICY "adds" ON "fid_guard"."Doc s" FOR INSERT TO public WITH CHECK (("Own er" = e'it\'s':::STRING) AND (n > 0:::INT8));
< ok 0 -
> exec
| CREATE POLICY "edits" ON "fid_guard"."Doc s" FOR UPDATE TO public USING (n > 0:::INT8) WITH CHECK (n > 1:::INT8);
< ok 0 -
> exec
| CREATE POLICY "everyone" ON "fid_guard"."Doc s" FOR ALL TO public;
< ok 0 -
> exec
| ALTER TABLE "fid_guard"."Doc s" ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
< ok 0 -
> exec
| CREATE TRIGGER "Log Change" BEFORE INSERT OR UPDATE ON fid_guard."Doc s" FOR EACH ROW WHEN ((new).n > 1) EXECUTE FUNCTION fid_guard."Log It"('one', 'two');
< ok 0 -
> exec
| CREATE TRIGGER log_removal AFTER DELETE ON fid_guard."Doc s" FOR EACH ROW EXECUTE FUNCTION fid_guard."Log It"();
< ok 0 -
> exec
| ALTER TABLE "fid_guard"."forced" FORCE ROW LEVEL SECURITY;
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
| omni_testdefinitionfidelity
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
|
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
| fid_guard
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
| fid_guard
: string
| Doc s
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
| fid_guard
: string
| Doc s
: string
| Own er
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
| fid_guard
: string
| Doc s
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
| fid_guard
: string
| forced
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
| fid_guard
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
| fid_guard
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
| fid_guard
: string
| Doc s
: string
| Doc s_pkey
: string
| CREATE UNIQUE INDEX "Doc s_pkey" ON omni_testdefinitionfidelity.fid_guard."Doc s" USING btree (id ASC)
: string
| CREATE UNIQUE INDEX "Doc s_pkey" ON fid_guard."Doc s" (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_guard
: string
| forced
: string
| forced_pkey
: string
| CREATE UNIQUE INDEX forced_pkey ON omni_testdefinitionfidelity.fid_guard.forced USING btree (id ASC)
: string
| CREATE UNIQUE INDEX forced_pkey ON fid_guard.forced (id ASC)
: string
| PRIMARY KEY
: null
< row
: string
| fid_guard
: string
| log
: string
| log_pkey
: string
| CREATE UNIQUE INDEX log_pkey ON omni_testdefinitionfidelity.fid_guard.log USING btree (rowid ASC)
: string
| CREATE UNIQUE INDEX log_pkey ON fid_guard.log (rowid ASC)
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
| fid_guard
: string
| Doc s
: string
| table
: string
| CREATE TABLE fid_guard."Doc s" (
| 	id INT8 NOT NULL,
| 	"Own er" STRING NULL,
| 	n INT8 NULL,
| 	CONSTRAINT "Doc s_pkey" PRIMARY KEY (id ASC)
| )
< row
: string
| fid_guard
: string
| forced
: string
| table
: string
| CREATE TABLE fid_guard.forced (
| 	id INT8 NOT NULL,
| 	CONSTRAINT forced_pkey PRIMARY KEY (id ASC)
| )
< row
: string
| fid_guard
: string
| log
: string
| table
: string
| CREATE TABLE fid_guard.log (
| 	op STRING NULL,
| 	rowid INT8 NOT VISIBLE NOT NULL DEFAULT unique_rowid(),
| 	CONSTRAINT log_pkey PRIMARY KEY (rowid ASC)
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
| fid_guard
: string
| Doc s
: int64 0
: null
: null
: bool true
: bool true
< row
: string
| fid_guard
: string
| forced
: int64 0
: null
: null
: bool false
: bool true
< row
: string
| fid_guard
: string
| log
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
| fid_guard
: string
| Doc s
: string
| By Owner
: bool true
: string
| ["public", "root"]
: string
| SELECT
: string
| fid_guard.may_read("Own er")
: null
< row
: string
| fid_guard
: string
| Doc s
: string
| adds
: bool false
: string
| ["public"]
: string
| INSERT
: null
: string
| ("Own er" = e'it\'s':::STRING) AND (n > 0:::INT8)
< row
: string
| fid_guard
: string
| Doc s
: string
| edits
: bool false
: string
| ["public"]
: string
| UPDATE
: string
| n > 0:::INT8
: string
| n > 1:::INT8
< row
: string
| fid_guard
: string
| Doc s
: string
| everyone
: bool false
: string
| ["public"]
: string
| ALL
: null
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
| fid_guard
: string
| Log It
: string
| Log It()
: string
| CREATE FUNCTION fid_guard."Log It"()
| 	RETURNS TRIGGER
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE plpgsql
| 	SECURITY INVOKER
| 	AS $$
| 	BEGIN
| 	INSERT INTO fid_guard.log VALUES (tg_op);
| 	RETURN new;
| 	END;
| $$
< row
: string
| fid_guard
: string
| may_read
: string
| may_read(text)
: string
| CREATE FUNCTION fid_guard.may_read(o STRING)
| 	RETURNS BOOL
| 	VOLATILE
| 	NOT LEAKPROOF
| 	CALLED ON NULL INPUT
| 	LANGUAGE SQL
| 	SECURITY INVOKER
| 	AS $$
| 	SELECT o = 'x';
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
| fid_guard
: string
| Doc s
: bool true
< row
: string
| fid_guard
: string
| forced
: bool true
< row
: string
| fid_guard
: string
| log
: bool true
> query
| SELECT * FROM (SELECT 0, trigger_name FROM [SHOW TRIGGERS FROM fid_guard."Doc s"] UNION ALL SELECT 1, trigger_name FROM [SHOW TRIGGERS FROM fid_guard.forced] UNION ALL SELECT 2, trigger_name FROM [SHOW TRIGGERS FROM fid_guard.log]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| "Log Change"
< row
: int64 0
: string
| log_removal
> query
| SELECT * FROM (SELECT 0, create_statement FROM [SHOW CREATE TRIGGER log_removal ON fid_guard."Doc s"]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| CREATE TRIGGER log_removal AFTER DELETE ON omni_testdefinitionfidelity.fid_guard."Doc s" FOR EACH ROW EXECUTE FUNCTION omni_testdefinitionfidelity.fid_guard."Log It"()
> query
|
| SELECT n.nspname, c.relname, t.trigger::STRING, fn.nspname, f.proname
| FROM (
| 	SELECT id, jsonb_array_elements(descriptor->'table'->'triggers') AS trigger
| 	FROM crdb_internal.kv_catalog_descriptor
| 	WHERE descriptor->'table'->'triggers' IS NOT NULL
| ) t
| JOIN pg_catalog.pg_class c ON c.oid::INT8 = t.id
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| JOIN pg_catalog.pg_proc f ON f.oid::INT8 = (t.trigger->>'funcId')::INT8 + 100000
| JOIN pg_catalog.pg_namespace fn ON fn.oid = f.pronamespace
| WHERE n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname, (t.trigger->>'id')::INT8;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "trigger" "TEXT"
< column "nspname" "NAME"
< column "proname" "NAME"
< row
: string
| fid_guard
: string
| Doc s
: string
| {"actionTime": "BEFORE", "dependsOn": [310], "dependsOnRoutines": [311], "enabled": true, "events": [{"type": "INSERT"}, {"type": "UPDATE"}], "forEachRow": true, "funcArgs": ["one", "two"], "funcBody": "BEGIN\nINSERT INTO omni_testdefinitionfidelity.fid_guard.log VALUES (tg_op);\nRETURN new;\nEND;\n", "funcId": 311, "id": 1, "name": "Log Change", "whenExpr": "((new).n > 1)"}
: string
| fid_guard
: string
| Log It
< row
: string
| fid_guard
: string
| Doc s
: string
| {"actionTime": "AFTER", "dependsOn": [310], "dependsOnRoutines": [311], "enabled": true, "events": [{"type": "DELETE"}], "forEachRow": true, "funcBody": "BEGIN\nINSERT INTO omni_testdefinitionfidelity.fid_guard.log VALUES (tg_op);\nRETURN new;\nEND;\n", "funcId": 311, "id": 2, "name": "log_removal"}
: string
| fid_guard
: string
| Log It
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
< row
: string
| fid_guard
: string
| pair
: string
| a
: string
| bigint
: string
| two values
< row
: string
| fid_guard
: string
| pair
: string
| b
: string
| text
: string
| two values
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
| DROP SCHEMA IF EXISTS "fid_guard" CASCADE;
< ok 0 -
