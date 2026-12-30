-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3
-- pin: v24.1 cockroachdb/cockroach:v24.1.0 sha256:cc4e3ee67104d6f6434c81b555d69d4eb319f8aa0c5495931ffbe9273adfc4b5 v24.1.0
-- pin: v26.1 cockroachdb/cockroach:v26.1.0 sha256:56ef280835cdde196ab549b665159b880846fddc0d7e9a58afc2c909e2a29e6c v26.1.0
-- pin: v26.4 cockroachdb/cockroach:v26.4.3 sha256:e65ed42aecf4ff3090301a06c3bfcc1e7a079bc97878cefb844b7b811f40c764 v26.4.3

== TestCreateClausesWithoutPrivileges/default default#1
> exec
|
| CREATE TABLE touched (id INT PRIMARY KEY, at TIMESTAMP DEFAULT now() ON UPDATE now(), FAMILY f1 (id), FAMILY f2 (at));
| CREATE SEQUENCE cached CACHE 10;
| CREATE USER no_privileges;
< ok 0 -
> begin
< ok
> exec
| SET LOCAL ROLE root
< ok 0 -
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
| public
: string
| cached
: string
| sequence
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 10
< row
: string
| public
: string
| touched
: string
| table
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| )
> rollback
< ok
> begin
< ok
> exec
| SET LOCAL ROLE no_privileges
< ok 0 -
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
| public
: string
| cached
: string
| sequence
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 10
< row
: string
| public
: string
| touched
: string
| table
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| )
> rollback
< ok

== TestCreateClausesWithoutPrivileges/v24.1 v24.1#1
> exec
|
| CREATE TABLE touched (id INT PRIMARY KEY, at TIMESTAMP DEFAULT now() ON UPDATE now(), FAMILY f1 (id), FAMILY f2 (at));
| CREATE SEQUENCE cached CACHE 10;
| CREATE USER no_privileges;
< ok 0 -
> begin
< ok
> exec
| SET LOCAL ROLE root
< ok 0 -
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
| public
: string
| cached
: string
| sequence
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 10
< row
: string
| public
: string
| touched
: string
| table
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| )
> rollback
< ok
> begin
< ok
> exec
| SET LOCAL ROLE no_privileges
< ok 0 -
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
| public
: string
| cached
: string
| sequence
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 CACHE 10
< row
: string
| public
: string
| touched
: string
| table
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| )
> rollback
< ok

== TestCreateClausesWithoutPrivileges/v26.1 v26.1#1
> exec
|
| CREATE TABLE touched (id INT PRIMARY KEY, at TIMESTAMP DEFAULT now() ON UPDATE now(), FAMILY f1 (id), FAMILY f2 (at));
| CREATE SEQUENCE cached CACHE 10;
| CREATE USER no_privileges;
< ok 0 -
> begin
< ok
> exec
| SET LOCAL ROLE root
< ok 0 -
> query
| SHOW CREATE ALL TABLES
< result
< column "create_statement" "TEXT"
< row
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| ) WITH (schema_locked = true);
< row
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 10;
> rollback
< ok
> begin
< ok
> exec
| SET LOCAL ROLE no_privileges
< ok 0 -
> query
| SHOW CREATE ALL TABLES
< result
< column "create_statement" "TEXT"
< row
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| ) WITH (schema_locked = true);
< row
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 10;
> rollback
< ok

== TestCreateClausesWithoutPrivileges/v26.4 v26.4#1
> exec
|
| CREATE TABLE touched (id INT PRIMARY KEY, at TIMESTAMP DEFAULT now() ON UPDATE now(), FAMILY f1 (id), FAMILY f2 (at));
| CREATE SEQUENCE cached CACHE 10;
| CREATE USER no_privileges;
< ok 0 -
> begin
< ok
> exec
| SET LOCAL ROLE root
< ok 0 -
> query
| SHOW CREATE ALL TABLES
< result
< column "create_statement" "TEXT"
< row
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| ) WITH (schema_locked = true);
< row
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 10;
> rollback
< ok
> begin
< ok
> exec
| SET LOCAL ROLE no_privileges
< ok 0 -
> query
| SHOW CREATE ALL TABLES
< result
< column "create_statement" "TEXT"
< row
: string
| CREATE TABLE public.touched (
| 	id INT8 NOT NULL,
| 	at TIMESTAMP NULL DEFAULT now():::TIMESTAMP ON UPDATE now():::TIMESTAMP,
| 	CONSTRAINT touched_pkey PRIMARY KEY (id ASC),
| 	FAMILY f1 (id),
| 	FAMILY f2 (at)
| ) WITH (schema_locked = true);
< row
: string
| CREATE SEQUENCE public.cached MINVALUE 1 MAXVALUE 9223372036854775807 INCREMENT 1 START 1 PER NODE CACHE 10;
> rollback
< ok
