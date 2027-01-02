-- pin: driver aws:redshift:1.0.613398 sha256:f1824e4557437d8831eceb491cab0c5e11b6fcc467f56ebeec57a7e499bd035c 2027-01-02

== TestDump driver#1
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> begin
< ok
> query
|
| 		SELECT
| 			schema_name,
| 			schema_type = 'external'
| 		FROM
| 			SVV_ALL_SCHEMAS
| 		WHERE
| 			database_name = $1
| 			AND substr(schema_name, 1, 3) <> 'pg_' AND schema_name <> 'information_schema'
| 		ORDER BY
| 			schema_name;
| 	
: string
| dev
< result
< column "schema_name" "VARCHAR" "string"
< column "?column?" "BOOL" "bool"
< row
: string
| app
: bool false
< row
: string
| public
: bool false
> query
|
| 	SELECT
| 		cols.table_schema,
| 		cols.table_name,
| 		cols.column_name,
| 		cols.data_type,
| 		cols.character_maximum_length,
| 		cols.numeric_precision,
| 		cols.numeric_scale,
| 		cols.ordinal_position,
| 		cols.column_default,
| 		cols.is_nullable,
| 		cols.collation_name,
| 		cols.udt_schema,
| 		cols.udt_name,
| 		pg_catalog.col_description(pc.oid, cols.ordinal_position::int) as column_comment
| 	FROM 
| 		INFORMATION_SCHEMA.COLUMNS AS cols
| 		JOIN pg_namespace AS pns ON pns.nspname = cols.table_schema
| 		LEFT JOIN pg_class AS pc ON pc.relname = cols.table_name AND pns.oid = pc.relnamespace
| 	WHERE substr(cols.table_schema, 1, 3) <> 'pg_' AND cols.table_schema <> 'information_schema'
| 	ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "VARCHAR" "string"
< column "table_name" "VARCHAR" "string"
< column "column_name" "VARCHAR" "string"
< column "data_type" "VARCHAR" "string"
< column "character_maximum_length" "INT4" "int32"
< column "numeric_precision" "INT4" "int32"
< column "numeric_scale" "INT4" "int32"
< column "ordinal_position" "INT4" "int32"
< column "column_default" "VARCHAR" "string"
< column "is_nullable" "VARCHAR" "string"
< column "collation_name" "VARCHAR" "string"
< column "udt_schema" "VARCHAR" "string"
< column "udt_name" "VARCHAR" "string"
< column "column_comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| a_keys
: string
| b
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
< row
: string
| app
: string
| a_keys
: string
| c
: string
| integer
: null
: int64 32
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| a_reads_mv
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| a_reads_z
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| by_key
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| by_key
: string
| Mixed Col
: string
| character varying
: int64 10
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
| varchar
: null
< row
: string
| app
: string
| by_key
: string
| sensitive
: string
| character
: int64 3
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
| bpchar
: null
< row
: string
| app
: string
| by_key
: string
| d
: string
| date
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
| date
: null
< row
: string
| app
: string
| by_key
: string
| ts
: string
| timestamp with time zone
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
| timestamptz
: null
< row
: string
| app
: string
| by_key
: string
| tz
: string
| time with time zone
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
| timetz
: null
< row
: string
| app
: string
| by_key
: string
| t
: string
| time without time zone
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
| time
: null
< row
: string
| app
: string
| by_key
: string
| s
: string
| super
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
| super
: null
< row
: string
| app
: string
| by_key
: string
| g
: string
| geometry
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
| geometry
: null
< row
: string
| app
: string
| by_key
: string
| gg
: string
| geography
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
| geography
: null
< row
: string
| app
: string
| by_key
: string
| h
: string
| hllsketch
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
| hllsketch
: null
< row
: string
| app
: string
| by_key
: string
| v
: string
| binary varying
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
| varbyte
: null
< row
: string
| app
: string
| by_key
: string
| iy
: string
| intervaly2m
: null
: null
: null
: int64 13
: null
: string
| YES
: null
: string
| pg_catalog
: string
| intervaly2m
: null
< row
: string
| app
: string
| by_key
: string
| ids
: string
| intervald2s
: null
: null
: null
: int64 14
: null
: string
| YES
: null
: string
| pg_catalog
: string
| intervald2s
: null
< row
: string
| app
: string
| by_key
: string
| r
: string
| real
: null
: int64 24
: null
: int64 15
: null
: string
| YES
: null
: string
| pg_catalog
: string
| float4
: null
< row
: string
| app
: string
| by_key
: string
| dp
: string
| double precision
: null
: int64 53
: null
: int64 16
: null
: string
| YES
: null
: string
| pg_catalog
: string
| float8
: null
< row
: string
| app
: string
| by_key
: string
| si
: string
| smallint
: null
: int64 16
: int64 0
: int64 17
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int2
: null
< row
: string
| app
: string
| evenly
: string
| b
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| evenly
: string
| a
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
< row
: string
| app
: string
| evenly
: string
| c
: string
| integer
: null
: int64 32
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| everywhere
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: string
| "identity"(01, 0, '5,3'::text)
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| everywhere
: string
| b
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| default_identity(02, 1, '1,2'::text)
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| everywhere
: string
| c
: string
| character varying
: int64 30
: null
: null
: int64 3
: string
| 'it\'s \\ x'::character varying
: string
| YES
: null
: string
| pg_catalog
: string
| varchar
: null
< row
: string
| app
: string
| everywhere
: string
| d
: string
| timestamp without time zone
: null
: null
: null
: int64 4
: string
| getdate()
: string
| YES
: null
: string
| pg_catalog
: string
| timestamp
: null
< row
: string
| app
: string
| everywhere
: string
| e
: string
| date
: null
: null
: null
: int64 5
: string
| ('now'::text)::date
: string
| YES
: null
: string
| pg_catalog
: string
| date
: null
< row
: string
| app
: string
| everywhere
: string
| f
: string
| integer
: null
: int64 32
: int64 0
: int64 6
: string
| (3 + 4)
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| facts
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| facts
: string
| lookup_id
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
< row
: string
| app
: string
| facts
: string
| amount
: string
| numeric
: null
: int64 12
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
< row
: string
| app
: string
| facts
: string
| flag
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
< row
: string
| app
: string
| facts
: string
| seen
: string
| timestamp without time zone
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
| timestamp
: null
< row
: string
| app
: string
| facts
: string
| notes
: string
| character varying
: int64 80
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
| varchar
: null
< row
: string
| app
: string
| long_view
: string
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
< row
: string
| app
: string
| long_view
: string
| amount
: string
| numeric
: null
: int64 12
: int64 2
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
< row
: string
| app
: string
| long_view
: string
| notes
: string
| character varying
: int64 80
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
| varchar
: null
< row
: string
| app
: string
| long_view
: string
| flag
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
< row
: string
| app
: string
| long_view
: string
| seen
: string
| timestamp without time zone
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
| timestamp
: null
< row
: string
| app
: string
| long_view
: string
| lookup_id
: string
| integer
: null
: int64 32
: int64 0
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| long_view
: string
| next_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| long_view
: string
| doubled
: string
| numeric
: null
: int64 14
: int64 2
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
< row
: string
| app
: string
| mv
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| mv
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
< row
: string
| app
: string
| recent
: string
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
< row
: string
| app
: string
| recent
: string
| amount
: string
| numeric
: null
: int64 12
: int64 2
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
< row
: string
| app
: string
| very_long_view
: string
| identifier_column_one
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
< row
: string
| app
: string
| very_long_view
: string
| amount_column_two
: string
| numeric
: null
: int64 12
: int64 2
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
< row
: string
| app
: string
| very_long_view
: string
| notes_column_three
: string
| character varying
: int64 80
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
| varchar
: null
< row
: string
| app
: string
| very_long_view
: string
| flag_column_four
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
< row
: string
| app
: string
| very_long_view
: string
| seen_column_five
: string
| timestamp without time zone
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
| timestamp
: null
< row
: string
| app
: string
| very_long_view
: string
| lookup_column_six
: string
| integer
: null
: int64 32
: int64 0
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| very_long_view
: string
| next_identifier_seven
: string
| bigint
: null
: int64 64
: int64 0
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| very_long_view
: string
| doubled_amount_eight
: string
| numeric
: null
: int64 14
: int64 2
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
< row
: string
| app
: string
| very_long_view
: string
| tripled_identifier_nine
: string
| bigint
: null
: int64 64
: int64 0
: int64 9
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| very_long_view
: string
| notes_with_suffix_ten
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
< row
: string
| app
: string
| z_named
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| z_named
: string
| y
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
< row
: string
| public
: string
| lookup
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| public
: string
| lookup
: string
| label
: string
| character varying
: int64 20
: null
: null
: int64 2
: string
| 'x'::character varying
: string
| NO
: null
: string
| pg_catalog
: string
| varchar
: string
| a column comment
> query
|
| 	WITH index_positions AS (
| 		SELECT generate_series(0, 31) as pos
| 	)
| 	SELECT 
| 		pgidx.schemaname,
| 		pgidx.tablename, 
| 		pgidx.indexname,
| 		pgidx.indexdef,
| 		ix.indisunique,
| 		ix.indisprimary,
| 		p.pos + 1 as position,
| 		pg_get_indexdef(pc.oid, p.pos + 1, true) as column_expression,
| 		obj_description(pc.oid) AS comment
| 	FROM
| 		pg_indexes AS pgidx 
| 		JOIN pg_namespace AS pns ON pns.nspname = pgidx.schemaname
| 		JOIN pg_class AS pc ON pc.relname = pgidx.indexname AND pns.oid = pc.relnamespace
| 		JOIN pg_index AS ix ON ix.indexrelid = pc.oid
| 		CROSS JOIN index_positions p
| 	WHERE 
| 		substr(pgidx.schemaname, 1, 3) <> 'pg_' AND pgidx.schemaname <> 'information_schema'
| 		AND ix.indkey[p.pos] > 0  -- Only process positions that have actual columns
| 	ORDER BY
| 		pgidx.schemaname, pgidx.tablename, pgidx.indexname, p.pos;
< result
< column "schemaname" "NAME" "string"
< column "tablename" "NAME" "string"
< column "indexname" "NAME" "string"
< column "indexdef" "VARCHAR" "string"
< column "indisunique" "BOOL" "bool"
< column "indisprimary" "BOOL" "bool"
< column "position" "INT4" "int32"
< column "column_expression" "VARCHAR" "string"
< column "comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: string
| a_keys_b_key
: string
| CREATE UNIQUE INDEX a_keys_b_key ON app.a_keys USING btree (b)
: bool true
: bool false
: int64 1
: string
| b
: null
< row
: string
| app
: string
| a_keys
: string
| a_keys_pkey
: string
| CREATE UNIQUE INDEX a_keys_pkey ON app.a_keys USING btree (a)
: bool true
: bool true
: int64 1
: string
| a
: null
< row
: string
| app
: string
| a_keys
: string
| b_and_c
: string
| CREATE UNIQUE INDEX b_and_c ON app.a_keys USING btree (b, c)
: bool true
: bool false
: int64 1
: string
| b
: null
< row
: string
| app
: string
| a_keys
: string
| b_and_c
: string
| CREATE UNIQUE INDEX b_and_c ON app.a_keys USING btree (b, c)
: bool true
: bool false
: int64 2
: string
| c
: null
< row
: string
| app
: string
| facts
: string
| facts_pkey
: string
| CREATE UNIQUE INDEX facts_pkey ON app.facts USING btree (id)
: bool true
: bool true
: int64 1
: string
| id
: null
< row
: string
| public
: string
| lookup
: string
| lookup_pkey
: string
| CREATE UNIQUE INDEX lookup_pkey ON lookup USING btree (id)
: bool true
: bool true
: int64 1
: string
| id
: null
> query
|
| 	SELECT
| 		n.nspname AS fk_schema,
| 		fk_cls.relname AS fk_table,
| 		conname AS fk_name,
| 		ref_nsp.nspname AS fk_ref_schema,
| 		ref_cls.relname AS fk_ref_table,
| 		confdeltype AS delete_option,
| 		confupdtype AS update_option,
| 		confmatchtype AS match_option,
| 		pg_get_constraintdef(c.oid) AS fk_def
| 	FROM
| 		pg_constraint c
| 		JOIN pg_namespace n ON n.oid = c.connamespace
| 		JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 		JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 		JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 		JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| 	WHERE
| 		substr(n.nspname, 1, 3) <> 'pg_' AND n.nspname <> 'information_schema'
| 		AND c.contype = 'f'
| 	ORDER BY fk_schema, fk_table, fk_name;
| 	
< result
< column "fk_schema" "NAME" "string"
< column "fk_table" "NAME" "string"
< column "fk_name" "NAME" "string"
< column "fk_ref_schema" "NAME" "string"
< column "fk_ref_table" "NAME" "string"
< column "delete_option" "CHAR" "string"
< column "update_option" "CHAR" "string"
< column "match_option" "CHAR" "string"
< column "fk_def" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: string
| a_keys_c_fkey
: string
| app
: string
| facts
: string
| a
: string
| a
: string
| u
: string
| FOREIGN KEY (c) REFERENCES app.facts(id)
< row
: string
| app
: string
| a_keys
: string
| a_keys_c_fkey1
: string
| app
: string
| a_keys
: string
| a
: string
| a
: string
| u
: string
| FOREIGN KEY (c) REFERENCES app.a_keys(a)
< row
: string
| app
: string
| facts
: string
| facts_lookup_id_fkey
: string
| public
: string
| lookup
: string
| a
: string
| a
: string
| u
: string
| FOREIGN KEY (lookup_id) REFERENCES lookup(id)
> query
|
| 	SELECT
| 		n.nspname,
| 		c.relname,
| 		c.reldiststyle,
| 		a.attname,
| 		format_type(a.atttypid, a.atttypmod),
| 		format_encoding(a.attencodingtype::integer),
| 		a.attencrypttype,
| 		a.attisdistkey,
| 		a.attsortkeyord
| 	FROM pg_class AS c
| 	JOIN pg_namespace AS n ON n.oid = c.relnamespace
| 	JOIN pg_attribute AS a ON a.attrelid = c.oid
| 	WHERE c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped AND substr(n.nspname, 1, 3) <> 'pg_' AND n.nspname <> 'information_schema'
| 	ORDER BY n.nspname, c.relname, abs(a.attsortkeyord), a.attnum;
< result
< column "nspname" "NAME" "string"
< column "relname" "NAME" "string"
< column "reldiststyle" "INT2" "int16"
< column "attname" "NAME" "string"
< column "format_type" "VARCHAR" "string"
< column "format_encoding" "BPCHAR" "string"
< column "attencrypttype" "INT2" "int16"
< column "attisdistkey" "BOOL" "bool"
< column "attsortkeyord" "INT4" "int32"
< row
: string
| app
: string
| a_keys
: int64 9
: string
| a
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| a_keys
: int64 9
: string
| b
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| a_keys
: int64 9
: string
| c
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| id
: string
| integer
: string
| az64
: int64 0
: bool true
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| sensitive
: string
| character(3)
: string
| lzo
: int64 1
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| ts
: string
| timestamp with time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| tz
: string
| time with time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| t
: string
| time without time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| s
: string
| super
: string
| zstd
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| g
: string
| geometry
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| gg
: string
| geography
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| h
: string
| hllsketch
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| v
: string
| binary varying(16)
: string
| lzo
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| iy
: string
| interval year to month
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| ids
: string
| interval day to second
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| r
: string
| real
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| dp
: string
| double precision
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| si
: string
| smallint
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| d
: string
| date
: string
| none
: int64 0
: bool false
: int64 1
< row
: string
| app
: string
| by_key
: int64 1
: string
| Mixed Col
: string
| character varying(10)
: string
| zstd
: int64 2
: bool false
: int64 2
< row
: string
| app
: string
| evenly
: int64 0
: string
| c
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| evenly
: int64 0
: string
| a
: string
| integer
: string
| none
: int64 0
: bool false
: int64 -1
< row
: string
| app
: string
| evenly
: int64 0
: string
| b
: string
| integer
: string
| none
: int64 0
: bool false
: int64 2
< row
: string
| app
: string
| everywhere
: int64 8
: string
| a
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| b
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| c
: string
| character varying(30)
: string
| lzo
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| d
: string
| timestamp without time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| e
: string
| date
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| f
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| id
: string
| bigint
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| lookup_id
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| amount
: string
| numeric(12,2)
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| flag
: string
| boolean
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| seen
: string
| timestamp without time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| notes
: string
| character varying(80)
: string
| lzo
: int64 0
: bool false
: int64 0
< row
: string
| public
: string
| lookup
: int64 9
: string
| id
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| public
: string
| lookup
: int64 9
: string
| label
: string
| character varying(20)
: string
| lzo
: int64 0
: bool false
: int64 0
> query
|
| 	SELECT
| 		ptbl.schemaname,
| 		ptbl.tablename,
| 		0, -- data size
| 		0, -- index size
| 		GREATEST(pc.reltuples::bigint, 0::bigint) AS estimate,
| 		obj_description(pc.oid) AS comment
| 	FROM pg_catalog.pg_tables AS ptbl
| 	JOIN pg_namespace AS pns ON pns.nspname = ptbl.schemaname
| 	LEFT JOIN pg_class AS pc ON pc.relname = ptbl.tablename AND pns.oid = pc.relnamespace
| 	WHERE substr(ptbl.schemaname, 1, 3) <> 'pg_' AND ptbl.schemaname <> 'information_schema'
| 	ORDER BY ptbl.schemaname, ptbl.tablename;
< result
< column "schemaname" "NAME" "string"
< column "tablename" "NAME" "string"
< column "?column?" "INT4" "int32"
< column "?column?" "INT4" "int32"
< column "estimate" "INT8" "int64"
< column "comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| by_key
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| evenly
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| everywhere
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| facts
: int64 0
: int64 0
: int64 0
: null
< row
: string
| public
: string
| lookup
: int64 0
: int64 0
: int64 0
: string
| a synced comment
> query
|
| SELECT
| 	pgv.schemaname,
| 	pgv.viewname,
| 	obj_description(pc.oid) AS comment
| FROM pg_catalog.pg_views AS pgv
| JOIN pg_namespace AS pns ON pns.nspname = pgv.schemaname
| JOIN pg_class AS pc ON pc.relname = pgv.viewname AND pns.oid = pc.relnamespace
| WHERE substr(pgv.schemaname, 1, 3) <> 'pg_' AND pgv.schemaname <> 'information_schema'
| ORDER BY pgv.schemaname, pgv.viewname;
< result
< column "schemaname" "NAME" "string"
< column "viewname" "NAME" "string"
< column "comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_reads_mv
: null
< row
: string
| app
: string
| a_reads_z
: string
| a view's comment
< row
: string
| app
: string
| late
: null
< row
: string
| app
: string
| late_named
: null
< row
: string
| app
: string
| long_view
: null
< row
: string
| app
: string
| mv
: null
< row
: string
| app
: string
| recent
: null
< row
: string
| app
: string
| very_long_view
: null
< row
: string
| app
: string
| z_named
: null
> query
| SHOW VIEW "app"."a_reads_mv";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT mv.a FROM app.mv;
> query
| SHOW VIEW "app"."a_reads_z";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT z_named.x FROM app.z_named;
> query
| SHOW VIEW "app"."late";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| CREATE VIEW app.late AS SELECT * FROM app.evenly WITH NO SCHEMA BINDING;
> query
| SHOW VIEW "app"."late_named";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| CREATE OR REPLACE VIEW app.late_named (x, "y z") AS SELECT a, b FROM app.evenly
|   WITH NO SCHEMA BINDING;
> query
| SHOW VIEW "app"."long_view";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT f.id, f.amount, f.notes, f.flag, f.seen, f.lookup_id, (f.id + 1) AS next_id, (f.amount * (2)::numeric) AS doubled FROM app.facts f WHERE ((f.seen > '2025-01-01 00:00:00'::timestamp without time zone) AND (f.flag = true));
> query
| SHOW VIEW "app"."mv";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| /* a materialized view */ CREATE MATERIALIZED VIEW app.mv
|   BACKUP NO DISTSTYLE KEY DISTKEY (a) COMPOUND SORTKEY (a, n) AUTO REFRESH YES
|   AS SELECT a, count(*) AS n FROM app.evenly GROUP BY a;
> query
| SHOW VIEW "app"."recent";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT facts.id, facts.amount FROM app.facts WHERE (facts.seen > '2026-01-01 00:00:00'::timestamp without time zone);
> query
| SHOW VIEW "app"."very_long_view";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT f.id AS identifier_column_one, f.amount AS amount_column_two, f.notes AS notes_column_three, f.flag AS flag_column_four, f.seen AS seen_column_five, f.lookup_id AS lookup_column_six, (f.id + 1) AS next_identifier_seven, (f.amount * (2)::numeric) AS doubled_amount_eight, (f.id * 3) AS tripled_identifier_nine, ((f.notes)::text || 'x'::text) AS notes_with_suffix_ten FROM app.facts f WHERE ((((f.seen > '2025-01-01 00:00:00'::timestamp without time zone) AND (f.flag = true)) AND (f.amount > (0)::numeric(12,2))) AND (f.notes IS NOT NULL));
> query
| SHOW VIEW "app"."z_named";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT evenly.a AS x, evenly.b AS y FROM app.evenly;
> query
|
| 	SELECT
| 		n.nspname,
| 		p.proname,
| 		p.prokind = 'p',
| 		l.lanname,
| 		oidvectortypes(p.proargtypes),
| 		format_type(p.prorettype, NULL),
| 		CASE p.provolatile WHEN 'i' THEN 'IMMUTABLE' WHEN 's' THEN 'STABLE' ELSE 'VOLATILE' END,
| 		p.prosrc
| 	FROM pg_proc_info AS p
| 	JOIN pg_namespace AS n ON n.oid = p.pronamespace
| 	JOIN pg_language AS l ON l.oid = p.prolang
| 	WHERE has_schema_privilege(n.nspname, 'USAGE') AND substr(n.nspname, 1, 3) <> 'pg_' AND n.nspname <> 'information_schema'
| 	ORDER BY n.nspname, p.proname, oidvectortypes(p.proargtypes);
< result
< column "nspname" "NAME" "string"
< column "proname" "NAME" "string"
< column "?column?" "BOOL" "bool"
< column "lanname" "NAME" "string"
< column "oidvectortypes" "VARCHAR" "string"
< column "format_type" "VARCHAR" "string"
< column "case" "VARCHAR" "string"
< column "prosrc" "VARCHAR" "string"
< row
: string
| app
: string
| a_twice
: bool false
: string
| sql
: string
| double precision
: string
| double precision
: string
| STABLE
: string
|  select app.z_add($1, 1.5) + length('$$') 
< row
: string
| app
: string
| p
: bool true
: string
| plpgsql
: string
| integer
: string
| -
: string
| VOLATILE
: string
|  BEGIN INSERT INTO app.evenly VALUES (a, a, a); END; 
< row
: string
| app
: string
| p
: bool true
: string
| plpgsql
: string
| integer, character varying
: string
| -
: string
| VOLATILE
: string
|
| BEGIN
|   b := 'x$$'; c := a; -- it's
| END;
|
< row
: string
| app
: string
| z_add
: bool false
: string
| sql
: string
| double precision, numeric
: string
| double precision
: string
| STABLE
: string
|  select $1 + $2 
> query
| SHOW PROCEDURE "app"."p"(integer);
< result
< column "Stored Procedure Definition" "VARCHAR" "string"
< row
: string
| CREATE OR REPLACE PROCEDURE app.p(a integer)
|  NONATOMIC
|  LANGUAGE plpgsql
| AS $$ BEGIN INSERT INTO app.evenly VALUES (a, a, a); END; $$
|
> query
| SHOW PROCEDURE "app"."p"(integer, character varying);
< result
< column "Stored Procedure Definition" "VARCHAR" "string"
< row
: string
| CREATE OR REPLACE PROCEDURE app.p(a integer, INOUT b character varying(10), OUT c numeric(10,2))
|  LANGUAGE plpgsql
|  SECURITY DEFINER
|  SET search_path TO app, public
| AS $_$
| BEGIN
|   b := 'x$$'; c := a; -- it's
| END;
| $_$
|
> commit
< ok
> begin
< ok
> exec
| DROP SCHEMA app CASCADE;
< ok 0 -
> exec
|  DROP TABLE public.lookup;
< ok 0 -
> commit
< ok
> begin
< ok
> exec
| SET enable_case_sensitive_identifier TO true;
< ok 0 -
> exec
|
| CREATE SCHEMA IF NOT EXISTS "app";
< ok 0 -
> exec
|
|
| --
| -- Function structure for `z_add`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE FUNCTION "app"."z_add"(double precision, numeric)
|  RETURNS double precision
|  STABLE
| AS $$ select $1 + $2 $$ LANGUAGE sql;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- Function structure for `a_twice`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE FUNCTION "app"."a_twice"(double precision)
|  RETURNS double precision
|  STABLE
| AS $_$ select app.z_add($1, 1.5) + length('$$') $_$ LANGUAGE sql;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `by_key`
| --
| CREATE TABLE "app"."by_key" (
|   "id" integer ENCODE az64,
|   "Mixed Col" character varying(10) COLLATE CASE_INSENSITIVE ENCODE zstd,
|   "sensitive" character(3) COLLATE CASE_SENSITIVE ENCODE lzo,
|   "d" date ENCODE raw,
|   "ts" timestamp with time zone ENCODE az64,
|   "tz" time with time zone ENCODE az64,
|   "t" time without time zone ENCODE az64,
|   "s" super ENCODE zstd,
|   "g" geometry ENCODE raw,
|   "gg" geography ENCODE raw,
|   "h" hllsketch ENCODE raw,
|   "v" binary varying(16) ENCODE lzo,
|   "iy" interval year to month ENCODE raw,
|   "ids" interval day to second ENCODE raw,
|   "r" real ENCODE raw,
|   "dp" double precision ENCODE raw,
|   "si" smallint ENCODE az64
| )
| DISTSTYLE KEY
| DISTKEY ("id")
| SORTKEY ("d", "Mixed Col");
< ok 0 -
> exec
|
|
| --
| -- Table structure for `evenly`
| --
| CREATE TABLE "app"."evenly" (
|   "b" integer ENCODE raw,
|   "a" integer ENCODE raw,
|   "c" integer ENCODE az64
| )
| DISTSTYLE EVEN
| INTERLEAVED SORTKEY ("a", "b");
< ok 0 -
> exec
|
|
| --
| -- Table structure for `everywhere`
| --
| CREATE TABLE "app"."everywhere" (
|   "a" integer IDENTITY(5, 3) ENCODE az64,
|   "b" integer GENERATED BY DEFAULT AS IDENTITY(1, 2) ENCODE az64,
|   "c" character varying(30) ENCODE lzo DEFAULT 'it''s \\ x'::character varying,
|   "d" timestamp without time zone ENCODE az64 DEFAULT getdate(),
|   "e" date ENCODE az64 DEFAULT CURRENT_DATE,
|   "f" integer ENCODE az64 NOT NULL DEFAULT (3 + 4)
| )
| DISTSTYLE ALL;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `lookup`
| --
| CREATE TABLE "public"."lookup" (
|   "id" integer ENCODE az64 NOT NULL,
|   "label" character varying(20) ENCODE lzo NOT NULL DEFAULT 'x'::character varying,
|   CONSTRAINT "lookup_pkey" PRIMARY KEY (id)
| );
< ok 0 -
> exec
|
| COMMENT ON TABLE "public"."lookup" IS 'a synced comment';
< ok 0 -
> exec
|
| COMMENT ON COLUMN "public"."lookup"."label" IS 'a column comment';
< ok 0 -
> exec
|
|
| --
| -- Table structure for `facts`
| --
| CREATE TABLE "app"."facts" (
|   "id" bigint ENCODE az64 NOT NULL,
|   "lookup_id" integer ENCODE az64,
|   "amount" numeric(12,2) ENCODE az64,
|   "flag" boolean ENCODE raw,
|   "seen" timestamp without time zone ENCODE az64,
|   "notes" character varying(80) ENCODE lzo,
|   CONSTRAINT "facts_pkey" PRIMARY KEY (id),
|   CONSTRAINT "facts_lookup_id_fkey" FOREIGN KEY ("lookup_id") REFERENCES "public"."lookup"("id")
| );
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_keys`
| --
| CREATE TABLE "app"."a_keys" (
|   "a" integer ENCODE az64 NOT NULL,
|   "b" integer ENCODE az64,
|   "c" integer ENCODE az64,
|   CONSTRAINT "a_keys_pkey" PRIMARY KEY (a),
|   CONSTRAINT "a_keys_b_key" UNIQUE (b),
|   CONSTRAINT "b_and_c" UNIQUE (b, c),
|   CONSTRAINT "a_keys_c_fkey" FOREIGN KEY ("c") REFERENCES "app"."facts"("id"),
|   CONSTRAINT "a_keys_c_fkey1" FOREIGN KEY ("c") REFERENCES "app"."a_keys"("a")
| );
< ok 0 -
> exec
|
|
| --
| -- View structure for `late`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."late" AS SELECT * FROM app.evenly
| WITH NO SCHEMA BINDING;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- View structure for `late_named`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."late_named" ("x", "y z") AS SELECT a, b FROM app.evenly
| WITH NO SCHEMA BINDING;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- View structure for `long_view`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."long_view" AS SELECT f.id, f.amount, f.notes, f.flag, f.seen, f.lookup_id, (f.id + 1) AS next_id, (f.amount * (2)::numeric) AS doubled FROM app.facts f WHERE ((f.seen > '2025-01-01 00:00:00'::timestamp without time zone) AND (f.flag = true));
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- View structure for `recent`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."recent" AS SELECT facts.id, facts.amount FROM app.facts WHERE (facts.seen > '2026-01-01 00:00:00'::timestamp without time zone);
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- View structure for `very_long_view`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."very_long_view" AS SELECT f.id AS identifier_column_one, f.amount AS amount_column_two, f.notes AS notes_column_three, f.flag AS flag_column_four, f.seen AS seen_column_five, f.lookup_id AS lookup_column_six, (f.id + 1) AS next_identifier_seven, (f.amount * (2)::numeric) AS doubled_amount_eight, (f.id * 3) AS tripled_identifier_nine, ((f.notes)::text || 'x'::text) AS notes_with_suffix_ten FROM app.facts f WHERE ((((f.seen > '2025-01-01 00:00:00'::timestamp without time zone) AND (f.flag = true)) AND (f.amount > (0)::numeric(12,2))) AND (f.notes IS NOT NULL));
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- View structure for `z_named`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."z_named" AS SELECT evenly.a AS x, evenly.b AS y FROM app.evenly;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_reads_z`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."a_reads_z" AS SELECT z_named.x FROM app.z_named;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
| COMMENT ON VIEW "app"."a_reads_z" IS 'a view''s comment';
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `mv`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE MATERIALIZED VIEW "app"."mv"
| BACKUP NO
| DISTSTYLE KEY
| DISTKEY (a)
| COMPOUND SORTKEY (a, n)
| AUTO REFRESH YES AS SELECT a, count(*) AS n FROM app.evenly GROUP BY a;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_reads_mv`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE VIEW "app"."a_reads_mv" AS SELECT mv.a FROM app.mv;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- Procedure structure for `p`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE PROCEDURE app.p(a integer)
|  NONATOMIC
|  LANGUAGE plpgsql
| AS $$ BEGIN INSERT INTO app.evenly VALUES (a, a, a); END; $$;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> exec
|
|
| --
| -- Procedure structure for `p`
| --
| SET search_path TO "app", public;
< ok 0 -
> exec
|
| CREATE OR REPLACE PROCEDURE app.p(a integer, INOUT b character varying(10), OUT c numeric(10,2))
|  LANGUAGE plpgsql
|  SECURITY DEFINER
|  SET search_path TO app, public
| AS $_$
| BEGIN
|   b := 'x$$'; c := a; -- it's
| END;
| $_$;
< ok 0 -
> exec
|
| RESET search_path;
< ok 0 -
> commit
< ok
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> begin
< ok
> query
|
| 		SELECT
| 			schema_name,
| 			schema_type = 'external'
| 		FROM
| 			SVV_ALL_SCHEMAS
| 		WHERE
| 			database_name = $1
| 			AND substr(schema_name, 1, 3) <> 'pg_' AND schema_name <> 'information_schema'
| 		ORDER BY
| 			schema_name;
| 	
: string
| dev
< result
< column "schema_name" "VARCHAR" "string"
< column "?column?" "BOOL" "bool"
< row
: string
| app
: bool false
< row
: string
| public
: bool false
> query
|
| 	SELECT
| 		cols.table_schema,
| 		cols.table_name,
| 		cols.column_name,
| 		cols.data_type,
| 		cols.character_maximum_length,
| 		cols.numeric_precision,
| 		cols.numeric_scale,
| 		cols.ordinal_position,
| 		cols.column_default,
| 		cols.is_nullable,
| 		cols.collation_name,
| 		cols.udt_schema,
| 		cols.udt_name,
| 		pg_catalog.col_description(pc.oid, cols.ordinal_position::int) as column_comment
| 	FROM 
| 		INFORMATION_SCHEMA.COLUMNS AS cols
| 		JOIN pg_namespace AS pns ON pns.nspname = cols.table_schema
| 		LEFT JOIN pg_class AS pc ON pc.relname = cols.table_name AND pns.oid = pc.relnamespace
| 	WHERE substr(cols.table_schema, 1, 3) <> 'pg_' AND cols.table_schema <> 'information_schema'
| 	ORDER BY cols.table_schema, cols.table_name, cols.ordinal_position;
< result
< column "table_schema" "VARCHAR" "string"
< column "table_name" "VARCHAR" "string"
< column "column_name" "VARCHAR" "string"
< column "data_type" "VARCHAR" "string"
< column "character_maximum_length" "INT4" "int32"
< column "numeric_precision" "INT4" "int32"
< column "numeric_scale" "INT4" "int32"
< column "ordinal_position" "INT4" "int32"
< column "column_default" "VARCHAR" "string"
< column "is_nullable" "VARCHAR" "string"
< column "collation_name" "VARCHAR" "string"
< column "udt_schema" "VARCHAR" "string"
< column "udt_name" "VARCHAR" "string"
< column "column_comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| a_keys
: string
| b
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
< row
: string
| app
: string
| a_keys
: string
| c
: string
| integer
: null
: int64 32
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| a_reads_mv
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| a_reads_z
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| by_key
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| by_key
: string
| Mixed Col
: string
| character varying
: int64 10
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
| varchar
: null
< row
: string
| app
: string
| by_key
: string
| sensitive
: string
| character
: int64 3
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
| bpchar
: null
< row
: string
| app
: string
| by_key
: string
| d
: string
| date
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
| date
: null
< row
: string
| app
: string
| by_key
: string
| ts
: string
| timestamp with time zone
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
| timestamptz
: null
< row
: string
| app
: string
| by_key
: string
| tz
: string
| time with time zone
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
| timetz
: null
< row
: string
| app
: string
| by_key
: string
| t
: string
| time without time zone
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
| time
: null
< row
: string
| app
: string
| by_key
: string
| s
: string
| super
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
| super
: null
< row
: string
| app
: string
| by_key
: string
| g
: string
| geometry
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
| geometry
: null
< row
: string
| app
: string
| by_key
: string
| gg
: string
| geography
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
| geography
: null
< row
: string
| app
: string
| by_key
: string
| h
: string
| hllsketch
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
| hllsketch
: null
< row
: string
| app
: string
| by_key
: string
| v
: string
| binary varying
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
| varbyte
: null
< row
: string
| app
: string
| by_key
: string
| iy
: string
| intervaly2m
: null
: null
: null
: int64 13
: null
: string
| YES
: null
: string
| pg_catalog
: string
| intervaly2m
: null
< row
: string
| app
: string
| by_key
: string
| ids
: string
| intervald2s
: null
: null
: null
: int64 14
: null
: string
| YES
: null
: string
| pg_catalog
: string
| intervald2s
: null
< row
: string
| app
: string
| by_key
: string
| r
: string
| real
: null
: int64 24
: null
: int64 15
: null
: string
| YES
: null
: string
| pg_catalog
: string
| float4
: null
< row
: string
| app
: string
| by_key
: string
| dp
: string
| double precision
: null
: int64 53
: null
: int64 16
: null
: string
| YES
: null
: string
| pg_catalog
: string
| float8
: null
< row
: string
| app
: string
| by_key
: string
| si
: string
| smallint
: null
: int64 16
: int64 0
: int64 17
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int2
: null
< row
: string
| app
: string
| evenly
: string
| b
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| evenly
: string
| a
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
< row
: string
| app
: string
| evenly
: string
| c
: string
| integer
: null
: int64 32
: int64 0
: int64 3
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| everywhere
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: string
| "identity"(03, 0, '5,3'::text)
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| everywhere
: string
| b
: string
| integer
: null
: int64 32
: int64 0
: int64 2
: string
| default_identity(04, 1, '1,2'::text)
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| everywhere
: string
| c
: string
| character varying
: int64 30
: null
: null
: int64 3
: string
| 'it\'s \\ x'::character varying
: string
| YES
: null
: string
| pg_catalog
: string
| varchar
: null
< row
: string
| app
: string
| everywhere
: string
| d
: string
| timestamp without time zone
: null
: null
: null
: int64 4
: string
| getdate()
: string
| YES
: null
: string
| pg_catalog
: string
| timestamp
: null
< row
: string
| app
: string
| everywhere
: string
| e
: string
| date
: null
: null
: null
: int64 5
: string
| ('now'::text)::date
: string
| YES
: null
: string
| pg_catalog
: string
| date
: null
< row
: string
| app
: string
| everywhere
: string
| f
: string
| integer
: null
: int64 32
: int64 0
: int64 6
: string
| (3 + 4)
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| facts
: string
| id
: string
| bigint
: null
: int64 64
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| facts
: string
| lookup_id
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
< row
: string
| app
: string
| facts
: string
| amount
: string
| numeric
: null
: int64 12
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
< row
: string
| app
: string
| facts
: string
| flag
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
< row
: string
| app
: string
| facts
: string
| seen
: string
| timestamp without time zone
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
| timestamp
: null
< row
: string
| app
: string
| facts
: string
| notes
: string
| character varying
: int64 80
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
| varchar
: null
< row
: string
| app
: string
| long_view
: string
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
< row
: string
| app
: string
| long_view
: string
| amount
: string
| numeric
: null
: int64 12
: int64 2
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
< row
: string
| app
: string
| long_view
: string
| notes
: string
| character varying
: int64 80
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
| varchar
: null
< row
: string
| app
: string
| long_view
: string
| flag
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
< row
: string
| app
: string
| long_view
: string
| seen
: string
| timestamp without time zone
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
| timestamp
: null
< row
: string
| app
: string
| long_view
: string
| lookup_id
: string
| integer
: null
: int64 32
: int64 0
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| long_view
: string
| next_id
: string
| bigint
: null
: int64 64
: int64 0
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| long_view
: string
| doubled
: string
| numeric
: null
: int64 14
: int64 2
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
< row
: string
| app
: string
| mv
: string
| a
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| mv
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
< row
: string
| app
: string
| recent
: string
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
< row
: string
| app
: string
| recent
: string
| amount
: string
| numeric
: null
: int64 12
: int64 2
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
< row
: string
| app
: string
| very_long_view
: string
| identifier_column_one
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
< row
: string
| app
: string
| very_long_view
: string
| amount_column_two
: string
| numeric
: null
: int64 12
: int64 2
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
< row
: string
| app
: string
| very_long_view
: string
| notes_column_three
: string
| character varying
: int64 80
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
| varchar
: null
< row
: string
| app
: string
| very_long_view
: string
| flag_column_four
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
< row
: string
| app
: string
| very_long_view
: string
| seen_column_five
: string
| timestamp without time zone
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
| timestamp
: null
< row
: string
| app
: string
| very_long_view
: string
| lookup_column_six
: string
| integer
: null
: int64 32
: int64 0
: int64 6
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| very_long_view
: string
| next_identifier_seven
: string
| bigint
: null
: int64 64
: int64 0
: int64 7
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| very_long_view
: string
| doubled_amount_eight
: string
| numeric
: null
: int64 14
: int64 2
: int64 8
: null
: string
| YES
: null
: string
| pg_catalog
: string
| numeric
: null
< row
: string
| app
: string
| very_long_view
: string
| tripled_identifier_nine
: string
| bigint
: null
: int64 64
: int64 0
: int64 9
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int8
: null
< row
: string
| app
: string
| very_long_view
: string
| notes_with_suffix_ten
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
< row
: string
| app
: string
| z_named
: string
| x
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| YES
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| app
: string
| z_named
: string
| y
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
< row
: string
| public
: string
| lookup
: string
| id
: string
| integer
: null
: int64 32
: int64 0
: int64 1
: null
: string
| NO
: null
: string
| pg_catalog
: string
| int4
: null
< row
: string
| public
: string
| lookup
: string
| label
: string
| character varying
: int64 20
: null
: null
: int64 2
: string
| 'x'::character varying
: string
| NO
: null
: string
| pg_catalog
: string
| varchar
: string
| a column comment
> query
|
| 	WITH index_positions AS (
| 		SELECT generate_series(0, 31) as pos
| 	)
| 	SELECT 
| 		pgidx.schemaname,
| 		pgidx.tablename, 
| 		pgidx.indexname,
| 		pgidx.indexdef,
| 		ix.indisunique,
| 		ix.indisprimary,
| 		p.pos + 1 as position,
| 		pg_get_indexdef(pc.oid, p.pos + 1, true) as column_expression,
| 		obj_description(pc.oid) AS comment
| 	FROM
| 		pg_indexes AS pgidx 
| 		JOIN pg_namespace AS pns ON pns.nspname = pgidx.schemaname
| 		JOIN pg_class AS pc ON pc.relname = pgidx.indexname AND pns.oid = pc.relnamespace
| 		JOIN pg_index AS ix ON ix.indexrelid = pc.oid
| 		CROSS JOIN index_positions p
| 	WHERE 
| 		substr(pgidx.schemaname, 1, 3) <> 'pg_' AND pgidx.schemaname <> 'information_schema'
| 		AND ix.indkey[p.pos] > 0  -- Only process positions that have actual columns
| 	ORDER BY
| 		pgidx.schemaname, pgidx.tablename, pgidx.indexname, p.pos;
< result
< column "schemaname" "NAME" "string"
< column "tablename" "NAME" "string"
< column "indexname" "NAME" "string"
< column "indexdef" "VARCHAR" "string"
< column "indisunique" "BOOL" "bool"
< column "indisprimary" "BOOL" "bool"
< column "position" "INT4" "int32"
< column "column_expression" "VARCHAR" "string"
< column "comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: string
| a_keys_b_key
: string
| CREATE UNIQUE INDEX a_keys_b_key ON app.a_keys USING btree (b)
: bool true
: bool false
: int64 1
: string
| b
: null
< row
: string
| app
: string
| a_keys
: string
| a_keys_pkey
: string
| CREATE UNIQUE INDEX a_keys_pkey ON app.a_keys USING btree (a)
: bool true
: bool true
: int64 1
: string
| a
: null
< row
: string
| app
: string
| a_keys
: string
| b_and_c
: string
| CREATE UNIQUE INDEX b_and_c ON app.a_keys USING btree (b, c)
: bool true
: bool false
: int64 1
: string
| b
: null
< row
: string
| app
: string
| a_keys
: string
| b_and_c
: string
| CREATE UNIQUE INDEX b_and_c ON app.a_keys USING btree (b, c)
: bool true
: bool false
: int64 2
: string
| c
: null
< row
: string
| app
: string
| facts
: string
| facts_pkey
: string
| CREATE UNIQUE INDEX facts_pkey ON app.facts USING btree (id)
: bool true
: bool true
: int64 1
: string
| id
: null
< row
: string
| public
: string
| lookup
: string
| lookup_pkey
: string
| CREATE UNIQUE INDEX lookup_pkey ON lookup USING btree (id)
: bool true
: bool true
: int64 1
: string
| id
: null
> query
|
| 	SELECT
| 		n.nspname AS fk_schema,
| 		fk_cls.relname AS fk_table,
| 		conname AS fk_name,
| 		ref_nsp.nspname AS fk_ref_schema,
| 		ref_cls.relname AS fk_ref_table,
| 		confdeltype AS delete_option,
| 		confupdtype AS update_option,
| 		confmatchtype AS match_option,
| 		pg_get_constraintdef(c.oid) AS fk_def
| 	FROM
| 		pg_constraint c
| 		JOIN pg_namespace n ON n.oid = c.connamespace
| 		JOIN pg_class fk_cls ON fk_cls.oid = c.conrelid
| 		JOIN pg_namespace fk_nsp ON fk_nsp.oid = fk_cls.relnamespace
| 		JOIN pg_class ref_cls ON ref_cls.oid = c.confrelid
| 		JOIN pg_namespace ref_nsp ON ref_nsp.oid = ref_cls.relnamespace
| 	WHERE
| 		substr(n.nspname, 1, 3) <> 'pg_' AND n.nspname <> 'information_schema'
| 		AND c.contype = 'f'
| 	ORDER BY fk_schema, fk_table, fk_name;
| 	
< result
< column "fk_schema" "NAME" "string"
< column "fk_table" "NAME" "string"
< column "fk_name" "NAME" "string"
< column "fk_ref_schema" "NAME" "string"
< column "fk_ref_table" "NAME" "string"
< column "delete_option" "CHAR" "string"
< column "update_option" "CHAR" "string"
< column "match_option" "CHAR" "string"
< column "fk_def" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: string
| a_keys_c_fkey
: string
| app
: string
| facts
: string
| a
: string
| a
: string
| u
: string
| FOREIGN KEY (c) REFERENCES app.facts(id)
< row
: string
| app
: string
| a_keys
: string
| a_keys_c_fkey1
: string
| app
: string
| a_keys
: string
| a
: string
| a
: string
| u
: string
| FOREIGN KEY (c) REFERENCES app.a_keys(a)
< row
: string
| app
: string
| facts
: string
| facts_lookup_id_fkey
: string
| public
: string
| lookup
: string
| a
: string
| a
: string
| u
: string
| FOREIGN KEY (lookup_id) REFERENCES lookup(id)
> query
|
| 	SELECT
| 		n.nspname,
| 		c.relname,
| 		c.reldiststyle,
| 		a.attname,
| 		format_type(a.atttypid, a.atttypmod),
| 		format_encoding(a.attencodingtype::integer),
| 		a.attencrypttype,
| 		a.attisdistkey,
| 		a.attsortkeyord
| 	FROM pg_class AS c
| 	JOIN pg_namespace AS n ON n.oid = c.relnamespace
| 	JOIN pg_attribute AS a ON a.attrelid = c.oid
| 	WHERE c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped AND substr(n.nspname, 1, 3) <> 'pg_' AND n.nspname <> 'information_schema'
| 	ORDER BY n.nspname, c.relname, abs(a.attsortkeyord), a.attnum;
< result
< column "nspname" "NAME" "string"
< column "relname" "NAME" "string"
< column "reldiststyle" "INT2" "int16"
< column "attname" "NAME" "string"
< column "format_type" "VARCHAR" "string"
< column "format_encoding" "BPCHAR" "string"
< column "attencrypttype" "INT2" "int16"
< column "attisdistkey" "BOOL" "bool"
< column "attsortkeyord" "INT4" "int32"
< row
: string
| app
: string
| a_keys
: int64 9
: string
| a
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| a_keys
: int64 9
: string
| b
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| a_keys
: int64 9
: string
| c
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| id
: string
| integer
: string
| az64
: int64 0
: bool true
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| sensitive
: string
| character(3)
: string
| lzo
: int64 1
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| ts
: string
| timestamp with time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| tz
: string
| time with time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| t
: string
| time without time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| s
: string
| super
: string
| zstd
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| g
: string
| geometry
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| gg
: string
| geography
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| h
: string
| hllsketch
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| v
: string
| binary varying(16)
: string
| lzo
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| iy
: string
| interval year to month
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| ids
: string
| interval day to second
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| r
: string
| real
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| dp
: string
| double precision
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| si
: string
| smallint
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| by_key
: int64 1
: string
| d
: string
| date
: string
| none
: int64 0
: bool false
: int64 1
< row
: string
| app
: string
| by_key
: int64 1
: string
| Mixed Col
: string
| character varying(10)
: string
| zstd
: int64 2
: bool false
: int64 2
< row
: string
| app
: string
| evenly
: int64 0
: string
| c
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| evenly
: int64 0
: string
| a
: string
| integer
: string
| none
: int64 0
: bool false
: int64 -1
< row
: string
| app
: string
| evenly
: int64 0
: string
| b
: string
| integer
: string
| none
: int64 0
: bool false
: int64 2
< row
: string
| app
: string
| everywhere
: int64 8
: string
| a
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| b
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| c
: string
| character varying(30)
: string
| lzo
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| d
: string
| timestamp without time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| e
: string
| date
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| everywhere
: int64 8
: string
| f
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| id
: string
| bigint
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| lookup_id
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| amount
: string
| numeric(12,2)
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| flag
: string
| boolean
: string
| none
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| seen
: string
| timestamp without time zone
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| app
: string
| facts
: int64 9
: string
| notes
: string
| character varying(80)
: string
| lzo
: int64 0
: bool false
: int64 0
< row
: string
| public
: string
| lookup
: int64 9
: string
| id
: string
| integer
: string
| az64
: int64 0
: bool false
: int64 0
< row
: string
| public
: string
| lookup
: int64 9
: string
| label
: string
| character varying(20)
: string
| lzo
: int64 0
: bool false
: int64 0
> query
|
| 	SELECT
| 		ptbl.schemaname,
| 		ptbl.tablename,
| 		0, -- data size
| 		0, -- index size
| 		GREATEST(pc.reltuples::bigint, 0::bigint) AS estimate,
| 		obj_description(pc.oid) AS comment
| 	FROM pg_catalog.pg_tables AS ptbl
| 	JOIN pg_namespace AS pns ON pns.nspname = ptbl.schemaname
| 	LEFT JOIN pg_class AS pc ON pc.relname = ptbl.tablename AND pns.oid = pc.relnamespace
| 	WHERE substr(ptbl.schemaname, 1, 3) <> 'pg_' AND ptbl.schemaname <> 'information_schema'
| 	ORDER BY ptbl.schemaname, ptbl.tablename;
< result
< column "schemaname" "NAME" "string"
< column "tablename" "NAME" "string"
< column "?column?" "INT4" "int32"
< column "?column?" "INT4" "int32"
< column "estimate" "INT8" "int64"
< column "comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_keys
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| by_key
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| evenly
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| everywhere
: int64 0
: int64 0
: int64 0
: null
< row
: string
| app
: string
| facts
: int64 0
: int64 0
: int64 0
: null
< row
: string
| public
: string
| lookup
: int64 0
: int64 0
: int64 0
: string
| a synced comment
> query
|
| SELECT
| 	pgv.schemaname,
| 	pgv.viewname,
| 	obj_description(pc.oid) AS comment
| FROM pg_catalog.pg_views AS pgv
| JOIN pg_namespace AS pns ON pns.nspname = pgv.schemaname
| JOIN pg_class AS pc ON pc.relname = pgv.viewname AND pns.oid = pc.relnamespace
| WHERE substr(pgv.schemaname, 1, 3) <> 'pg_' AND pgv.schemaname <> 'information_schema'
| ORDER BY pgv.schemaname, pgv.viewname;
< result
< column "schemaname" "NAME" "string"
< column "viewname" "NAME" "string"
< column "comment" "VARCHAR" "string"
< row
: string
| app
: string
| a_reads_mv
: null
< row
: string
| app
: string
| a_reads_z
: string
| a view's comment
< row
: string
| app
: string
| late
: null
< row
: string
| app
: string
| late_named
: null
< row
: string
| app
: string
| long_view
: null
< row
: string
| app
: string
| mv
: null
< row
: string
| app
: string
| recent
: null
< row
: string
| app
: string
| very_long_view
: null
< row
: string
| app
: string
| z_named
: null
> query
| SHOW VIEW "app"."a_reads_mv";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT mv.a FROM app.mv;
> query
| SHOW VIEW "app"."a_reads_z";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT z_named.x FROM app.z_named;
> query
| SHOW VIEW "app"."late";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
|
| CREATE OR REPLACE VIEW "app"."late" AS SELECT * FROM app.evenly
| WITH NO SCHEMA BINDING;
> query
| SHOW VIEW "app"."late_named";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
|
| CREATE OR REPLACE VIEW "app"."late_named" ("x", "y z") AS SELECT a, b FROM app.evenly
| WITH NO SCHEMA BINDING;
> query
| SHOW VIEW "app"."long_view";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT f.id, f.amount, f.notes, f.flag, f.seen, f.lookup_id, (f.id + 1) AS next_id, (f.amount * ((2)::numeric)::numeric(18,0)) AS doubled FROM app.facts f WHERE ((f.seen > '2025-01-01 00:00:00'::timestamp without time zone) AND (f.flag = true));
> query
| SHOW VIEW "app"."mv";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
|
| CREATE MATERIALIZED VIEW "app"."mv"
| BACKUP NO
| DISTSTYLE KEY
| DISTKEY (a)
| COMPOUND SORTKEY (a, n)
| AUTO REFRESH YES AS SELECT a, count(*) AS n FROM app.evenly GROUP BY a;
> query
| SHOW VIEW "app"."recent";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT facts.id, facts.amount FROM app.facts WHERE (facts.seen > '2026-01-01 00:00:00'::timestamp without time zone);
> query
| SHOW VIEW "app"."very_long_view";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT f.id AS identifier_column_one, f.amount AS amount_column_two, f.notes AS notes_column_three, f.flag AS flag_column_four, f.seen AS seen_column_five, f.lookup_id AS lookup_column_six, (f.id + 1) AS next_identifier_seven, (f.amount * ((2)::numeric)::numeric(18,0)) AS doubled_amount_eight, (f.id * 3) AS tripled_identifier_nine, ((f.notes)::text || ('x'::character varying)::text) AS notes_with_suffix_ten FROM app.facts f WHERE ((((f.seen > '2025-01-01 00:00:00'::timestamp without time zone) AND (f.flag = true)) AND (f.amount > ((0)::numeric)::numeric(12,2))) AND (f.notes IS NOT NULL));
> query
| SHOW VIEW "app"."z_named";
< result
< column "Show View DDL statement" "VARCHAR" "string"
< row
: string
| SELECT evenly.a AS x, evenly.b AS y FROM app.evenly;
> query
|
| 	SELECT
| 		n.nspname,
| 		p.proname,
| 		p.prokind = 'p',
| 		l.lanname,
| 		oidvectortypes(p.proargtypes),
| 		format_type(p.prorettype, NULL),
| 		CASE p.provolatile WHEN 'i' THEN 'IMMUTABLE' WHEN 's' THEN 'STABLE' ELSE 'VOLATILE' END,
| 		p.prosrc
| 	FROM pg_proc_info AS p
| 	JOIN pg_namespace AS n ON n.oid = p.pronamespace
| 	JOIN pg_language AS l ON l.oid = p.prolang
| 	WHERE has_schema_privilege(n.nspname, 'USAGE') AND substr(n.nspname, 1, 3) <> 'pg_' AND n.nspname <> 'information_schema'
| 	ORDER BY n.nspname, p.proname, oidvectortypes(p.proargtypes);
< result
< column "nspname" "NAME" "string"
< column "proname" "NAME" "string"
< column "?column?" "BOOL" "bool"
< column "lanname" "NAME" "string"
< column "oidvectortypes" "VARCHAR" "string"
< column "format_type" "VARCHAR" "string"
< column "case" "VARCHAR" "string"
< column "prosrc" "VARCHAR" "string"
< row
: string
| app
: string
| a_twice
: bool false
: string
| sql
: string
| double precision
: string
| double precision
: string
| STABLE
: string
|  select app.z_add($1, 1.5) + length('$$') 
< row
: string
| app
: string
| p
: bool true
: string
| plpgsql
: string
| integer
: string
| -
: string
| VOLATILE
: string
|  BEGIN INSERT INTO app.evenly VALUES (a, a, a); END; 
< row
: string
| app
: string
| p
: bool true
: string
| plpgsql
: string
| integer, character varying
: string
| -
: string
| VOLATILE
: string
|
| BEGIN
|   b := 'x$$'; c := a; -- it's
| END;
|
< row
: string
| app
: string
| z_add
: bool false
: string
| sql
: string
| double precision, numeric
: string
| double precision
: string
| STABLE
: string
|  select $1 + $2 
> query
| SHOW PROCEDURE "app"."p"(integer);
< result
< column "Stored Procedure Definition" "VARCHAR" "string"
< row
: string
| CREATE OR REPLACE PROCEDURE app.p(a integer)
|  NONATOMIC
|  LANGUAGE plpgsql
| AS $$ BEGIN INSERT INTO app.evenly VALUES (a, a, a); END; $$
|
> query
| SHOW PROCEDURE "app"."p"(integer, character varying);
< result
< column "Stored Procedure Definition" "VARCHAR" "string"
< row
: string
| CREATE OR REPLACE PROCEDURE app.p(a integer, INOUT b character varying(10), OUT c numeric(10,2))
|  LANGUAGE plpgsql
|  SECURITY DEFINER
|  SET search_path TO app, public
| AS $_$
| BEGIN
|   b := 'x$$'; c := a; -- it's
| END;
| $_$
|
> commit
< ok
