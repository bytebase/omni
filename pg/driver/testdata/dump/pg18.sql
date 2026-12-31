
SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

CREATE SCHEMA IF NOT EXISTS "Mixed Case";

ALTER SCHEMA "Mixed Case" OWNER TO "postgres";

CREATE SCHEMA IF NOT EXISTS "app";

ALTER SCHEMA "app" OWNER TO "corpus_owner";

COMMENT ON SCHEMA "app" IS 'the application';

CREATE SCHEMA IF NOT EXISTS "audit";

ALTER SCHEMA "audit" OWNER TO "postgres";

COMMENT ON SCHEMA "public" IS 'standard public schema';

CREATE SCHEMA IF NOT EXISTS "trgm";

ALTER SCHEMA "trgm" OWNER TO "postgres";

CREATE EXTENSION IF NOT EXISTS "btree_gist" WITH SCHEMA "public" VERSION '1.8';

COMMENT ON EXTENSION "btree_gist" IS 'support for indexing common datatypes in GiST';

CREATE EXTENSION IF NOT EXISTS "citext" WITH SCHEMA "public" VERSION '1.8';

COMMENT ON EXTENSION "citext" IS 'data type for case-insensitive character strings';

CREATE EXTENSION IF NOT EXISTS "hstore" WITH SCHEMA "public" VERSION '1.8';

COMMENT ON EXTENSION "hstore" IS 'key/value pairs';

CREATE EXTENSION IF NOT EXISTS "pg_trgm" WITH SCHEMA "trgm" VERSION '1.6';

COMMENT ON EXTENSION "pg_trgm" IS 'text similarity measurement and index searching based on trigrams';

CREATE EXTENSION IF NOT EXISTS "postgres_fdw" WITH SCHEMA "public" VERSION '1.2';

COMMENT ON EXTENSION "postgres_fdw" IS 'foreign-data wrapper for remote PostgreSQL servers';

CREATE COLLATION "app"."ci" (provider = icu, locale = 'und-u-ks-level2', deterministic = false);

CREATE TYPE "app"."mood" AS ENUM (
    'happy',
    'sad',
    'it''s complicated'
);

COMMENT ON TYPE "app"."mood" IS 'how it feels';

CREATE TYPE "public"."size" AS ENUM (

);

CREATE TYPE "app"."address" AS (
    "street" text COLLATE "C",
    "city" character varying(50),
    "zip" integer
);

COMMENT ON TYPE "app"."address" IS 'postal address';

COMMENT ON COLUMN "app"."address"."street" IS 'street line';

CREATE TYPE "app"."addresses" AS (
    "home" app.address,
    "others" app.address[]
);

CREATE TYPE "app"."empty_type" AS (

);

CREATE TYPE "app"."float_range" AS RANGE (
    subtype = double precision,
    multirange_type_name = app.float_multirange
);

CREATE DOMAIN "app"."Mixed Domain" AS text;

CREATE DOMAIN "app"."code" AS character varying(10) COLLATE pg_catalog."C" DEFAULT 'x'::character varying
    CONSTRAINT "code_check" CHECK (VALUE::text <> ''::text);

CREATE DOMAIN "app"."email" AS public.citext
    CONSTRAINT "email_check" CHECK (VALUE OPERATOR(public.~) '@'::public.citext);

CREATE DOMAIN "app"."positive_int" AS integer NOT NULL
    CONSTRAINT "positive_int_check" CHECK (VALUE > 0);

CREATE DOMAIN "app"."raffle" AS bigint;

CREATE DOMAIN "app"."small_positive" AS app.positive_int
    CONSTRAINT "small_positive_check" CHECK (VALUE::integer < 100);

CREATE SEQUENCE "app"."counter"
    AS integer
	START WITH 10
	INCREMENT BY 5
	MINVALUE -100
	MAXVALUE 1000
	CACHE 3
	CYCLE;

COMMENT ON SEQUENCE "app"."counter" IS 'counts by five';

CREATE SEQUENCE "app"."orders_id_seq"
    AS bigint
	START WITH 1
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	CACHE 1
	NO CYCLE;

CREATE SEQUENCE "app"."owned_seq"
    AS bigint
	START WITH 1
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	CACHE 1
	NO CYCLE;

CREATE SEQUENCE "app"."raffle_seq"
    AS bigint
	START WITH 1
	INCREMENT BY 2
	MINVALUE 1
	MAXVALUE 9223372036854775807
	CACHE 1
	NO CYCLE;

CREATE SEQUENCE "app"."seq_owner_id_seq"
    AS integer
	START WITH 1
	INCREMENT BY 3
	MINVALUE 1
	MAXVALUE 2147483647
	CACHE 2
	NO CYCLE;

CREATE SEQUENCE "audit"."big_seq"
    AS bigint
	START WITH 1
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	CACHE 1
	NO CYCLE;

CREATE UNLOGGED SEQUENCE "audit"."scratch_id_seq"
    AS integer
	START WITH 1
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 2147483647
	CACHE 1
	NO CYCLE;

CREATE SEQUENCE "public"."plain_a_seq"
    AS integer
	START WITH 1
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 2147483647
	CACHE 1
	NO CYCLE;

SET default_tablespace = '';

CREATE SERVER "loopback" FOREIGN DATA WRAPPER "postgres_fdw" OPTIONS (host 'localhost', dbname 'postgres');

CREATE TABLE "Mixed Case"."Table" (
    "Id" integer NOT NULL,
    "Value" text
);

ALTER TABLE "Mixed Case"."Table" OWNER TO "postgres";

ALTER TABLE ONLY "Mixed Case"."Table" ADD CONSTRAINT "Table_pkey" PRIMARY KEY ("Id") WITH (fillfactor='90') DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE "app"."Own Measure" (
    "Id" integer NOT NULL,
    "On" date NOT NULL
) PARTITION BY RANGE ("On");

ALTER TABLE "app"."Own Measure" OWNER TO "postgres";

CREATE TABLE "app"."Own Measure 2025" (
    "Id" integer CONSTRAINT "Own Measure_Id_not_null" NOT NULL,
    "On" date CONSTRAINT "Own Measure_On_not_null" NOT NULL
);

ALTER TABLE ONLY "app"."Own Measure" ATTACH PARTITION "app"."Own Measure 2025" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');

CREATE INDEX "own_measure_id" ON ONLY "app"."Own Measure" ("Id");

CREATE INDEX "Own Measure 2025_Id_idx" ON "app"."Own Measure 2025" ("Id");

ALTER INDEX "app"."own_measure_id" ATTACH PARTITION "app"."Own Measure 2025_Id_idx";

CREATE OR REPLACE FUNCTION app.add(a integer, b integer DEFAULT 1)
 RETURNS integer
 LANGUAGE sql
 IMMUTABLE STRICT
AS $function$ SELECT a + b $function$
;

COMMENT ON FUNCTION "app"."add"(integer, integer) IS 'adds integers';

CREATE OR REPLACE FUNCTION app.add(a numeric, b numeric)
 RETURNS numeric
 LANGUAGE sql
 IMMUTABLE
AS $function$ SELECT a + b $function$
;

CREATE TABLE "app"."animal" (
    "name" text,
    "legs" integer,
    CONSTRAINT "animal_legs_check" CHECK (legs >= 0)
);

ALTER TABLE "app"."animal" OWNER TO "postgres";

CREATE TABLE "app"."attached" (
    "id" integer NOT NULL,
    "v" text
) PARTITION BY LIST (v);

ALTER TABLE "app"."attached" OWNER TO "postgres";

CREATE TABLE "app"."attached_x" (
    "id" integer NOT NULL,
    "v" text NOT NULL,
    CONSTRAINT "attached_x_positive" CHECK (id > 0)
);

ALTER TABLE ONLY "app"."attached" ATTACH PARTITION "app"."attached_x" FOR VALUES IN ('x');

CREATE INDEX "attached_x_id" ON "app"."attached_x" (id);

CREATE TABLE "app"."booking" (
    "room" integer,
    "during" tstzrange,
    CONSTRAINT "booking_no_overlap" EXCLUDE USING gist (room WITH =, during WITH &&) WITH (fillfactor='60') DEFERRABLE INITIALLY DEFERRED
);

ALTER TABLE "app"."booking" OWNER TO "postgres";

CREATE TABLE "app"."cross_schema" (
    "id" integer NOT NULL,
    "v" text NOT NULL
) PARTITION BY LIST (v);

ALTER TABLE "app"."cross_schema" OWNER TO "postgres";

CREATE TABLE "audit"."cross_schema_a" (
    "id" integer CONSTRAINT "cross_schema_id_not_null" NOT NULL,
    "v" text CONSTRAINT "cross_schema_v_not_null" NOT NULL
);

COMMENT ON TABLE "audit"."cross_schema_a" IS 'remote';

CREATE TABLE "audit"."cross_schema_b" (
    "id" integer CONSTRAINT "cross_schema_id_not_null" NOT NULL,
    "v" text CONSTRAINT "cross_schema_v_not_null" NOT NULL
) PARTITION BY RANGE (id);

CREATE TABLE "audit"."cross_schema_b1" (
    "id" integer CONSTRAINT "cross_schema_id_not_null" NOT NULL,
    "v" text CONSTRAINT "cross_schema_v_not_null" NOT NULL
);

ALTER TABLE ONLY "audit"."cross_schema_b" ATTACH PARTITION "audit"."cross_schema_b1" FOR VALUES FROM (1) TO (10);

ALTER TABLE ONLY "app"."cross_schema" ATTACH PARTITION "audit"."cross_schema_a" FOR VALUES IN ('a');

ALTER TABLE ONLY "app"."cross_schema" ATTACH PARTITION "audit"."cross_schema_b" FOR VALUES IN ('b');

CREATE INDEX "cross_schema_id" ON ONLY "app"."cross_schema" (id);

CREATE INDEX "cross_schema_a_id_idx" ON "audit"."cross_schema_a" (id);

CREATE INDEX "cross_schema_b_id_idx" ON ONLY "audit"."cross_schema_b" (id);

CREATE INDEX "cross_schema_b1_id_idx" ON "audit"."cross_schema_b1" (id);

ALTER INDEX "app"."cross_schema_id" ATTACH PARTITION "audit"."cross_schema_a_id_idx";

ALTER INDEX "app"."cross_schema_id" ATTACH PARTITION "audit"."cross_schema_b_id_idx";

ALTER INDEX "audit"."cross_schema_b_id_idx" ATTACH PARTITION "audit"."cross_schema_b1_id_idx";

CREATE TABLE "app"."customer" (
    "id" bigint NOT NULL,
    "alt_id" integer NOT NULL,
    "email" app.email NOT NULL,
    "name" text COLLATE "C" DEFAULT 'anon'::text NOT NULL,
    "nick" text COLLATE "app"."ci",
    "mood" app.mood DEFAULT 'happy'::app.mood,
    "home" app.address,
    "tags" _text DEFAULT '{}'::text[],
    "matrix" _int4,
    "attrs" public.hstore,
    "doc" jsonb DEFAULT '{"a": [1, 2]}'::jsonb,
    "balance" numeric(12,2) DEFAULT 0,
    "ratio" double precision,
    "score" real,
    "small" smallint,
    "flag" boolean DEFAULT true,
    "ts" timestamp(3) without time zone DEFAULT now(),
    "tstz" timestamp with time zone,
    "born" date,
    "alarm" time(2) with time zone,
    "span" interval(1),
    "bits" bit(3),
    "vbits" bit varying(8),
    "ip" inet,
    "mac" macaddr,
    "pt" point,
    "words" tsvector,
    "uid" uuid,
    "raw" bytea DEFAULT '\xdeadbeef'::bytea,
    "counter" integer DEFAULT nextval('app.counter'::regclass),
    "owned" bigint DEFAULT nextval('app.owned_seq'::regclass),
    "full_name" text GENERATED ALWAYS AS ((((name || ' <'::text) || (email)::text) || '>'::text)) STORED,
    "Quoted Col" text,
    "updated_at" timestamp with time zone,
    "moods" app._mood,
    CONSTRAINT "customer_balance_check" CHECK (balance >= 0::numeric),
    CONSTRAINT "customer_name_check" CHECK (length(name) > 0)
) WITH (fillfactor='80', autovacuum_enabled='false', toast.autovacuum_enabled='false');

ALTER SEQUENCE "app"."owned_seq" OWNED BY "app"."customer"."owned";

ALTER TABLE "app"."customer" OWNER TO "corpus_owner";

COMMENT ON TABLE "app"."customer" IS 'who buys';

COMMENT ON COLUMN "app"."customer"."email" IS 'unique email';

COMMENT ON CONSTRAINT "customer_name_check" ON "app"."customer" IS 'the name a customer is known by';

ALTER TABLE "app"."customer" ALTER COLUMN "alt_id" ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME "app"."customer_alt_id_seq"
    START WITH 1
    INCREMENT BY 1
    MINVALUE 1
    MAXVALUE 2147483647
    CACHE 1
);

ALTER TABLE "app"."customer" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME "app"."customer_id_seq"
    START WITH 100
    INCREMENT BY 2
    MINVALUE 1
    MAXVALUE 9223372036854775807
    CACHE 1
);

ALTER TABLE ONLY "app"."customer" ADD CONSTRAINT "customer_pkey" PRIMARY KEY (id);

ALTER TABLE ONLY "app"."customer" ADD CONSTRAINT "customer_email_key" UNIQUE (email) WITH (fillfactor='70') DEFERRABLE;

COMMENT ON CONSTRAINT "customer_email_key" ON "app"."customer" IS 'one account per email';

CREATE INDEX "customer_brin" ON "app"."customer" USING BRIN (ts) WITH (pages_per_range='16');

CREATE INDEX "customer_include" ON "app"."customer" (alt_id) INCLUDE (name, mood);

CREATE INDEX "customer_lower_name" ON "app"."customer" (lower(name) DESC NULLS LAST);

CREATE INDEX "customer_opclass" ON "app"."customer" (name text_pattern_ops, nick);

CREATE INDEX "customer_partial" ON "app"."customer" (mood, id) WHERE flag;

COMMENT ON INDEX "app"."customer_partial" IS 'happy flags';

CREATE INDEX "customer_tags" ON "app"."customer" USING GIN (tags);

CREATE OR REPLACE FUNCTION app.customer_count()
 RETURNS bigint
 LANGUAGE sql
 STABLE
AS $function$SELECT count(*) FROM app.customer$function$
;

CREATE TABLE "app"."gen_parent" (
    "x" integer,
    "y" integer GENERATED ALWAYS AS ((x * 2)) STORED
);

ALTER TABLE "app"."gen_parent" OWNER TO "postgres";

CREATE OR REPLACE FUNCTION app.is_even(n bigint)
 RETURNS boolean
 LANGUAGE sql
 IMMUTABLE
AS $function$ SELECT n % 2 = 0 $function$
;

CREATE OR REPLACE FUNCTION app.items_named(p text)
 RETURNS SETOF text
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'app'
AS $function$ SELECT p $function$
;

CREATE TABLE "app"."measurement" (
    "city_id" integer NOT NULL,
    "logdate" date NOT NULL,
    "region" text NOT NULL,
    "peak" integer,
    CONSTRAINT "measurement_peak_check" CHECK (peak > '-100'::integer)
) PARTITION BY RANGE (logdate);

ALTER TABLE "app"."measurement" OWNER TO "postgres";

COMMENT ON CONSTRAINT "measurement_peak_check" ON "app"."measurement" IS 'a peak is above the floor';

CREATE TABLE "app"."measurement_2025" (
    "city_id" integer CONSTRAINT "measurement_city_id_not_null" NOT NULL,
    "logdate" date CONSTRAINT "measurement_logdate_not_null" NOT NULL,
    "region" text CONSTRAINT "measurement_region_not_null" NOT NULL,
    "peak" integer,
    CONSTRAINT "measurement_peak_check" CHECK (peak > '-100'::integer)
) PARTITION BY LIST (region);

CREATE TABLE "app"."measurement_2025_eu" (
    "city_id" integer CONSTRAINT "measurement_city_id_not_null" NOT NULL,
    "logdate" date CONSTRAINT "measurement_logdate_not_null" NOT NULL,
    "region" text CONSTRAINT "measurement_region_not_null" NOT NULL,
    "peak" integer,
    CONSTRAINT "measurement_peak_check" CHECK (peak > '-100'::integer)
);

CREATE TABLE "app"."measurement_2025_other" (
    "city_id" integer CONSTRAINT "measurement_city_id_not_null" NOT NULL,
    "logdate" date CONSTRAINT "measurement_logdate_not_null" NOT NULL,
    "region" text CONSTRAINT "measurement_region_not_null" NOT NULL,
    "peak" integer,
    CONSTRAINT "measurement_peak_check" CHECK (peak > '-100'::integer)
);

ALTER TABLE ONLY "app"."measurement_2025" ATTACH PARTITION "app"."measurement_2025_eu" FOR VALUES IN ('eu');

ALTER TABLE ONLY "app"."measurement_2025" ATTACH PARTITION "app"."measurement_2025_other" DEFAULT;

CREATE TABLE "app"."measurement_2026" (
    "city_id" integer CONSTRAINT "measurement_city_id_not_null" NOT NULL,
    "logdate" date CONSTRAINT "measurement_logdate_not_null" NOT NULL,
    "region" text CONSTRAINT "measurement_region_not_null" NOT NULL,
    "peak" integer,
    CONSTRAINT "measurement_peak_check" CHECK (peak > '-100'::integer)
) WITH (fillfactor='50');

COMMENT ON CONSTRAINT "measurement_peak_check" ON "app"."measurement_2026" IS 'this year''s peaks';

COMMENT ON TABLE "app"."measurement_2026" IS 'this year';

ALTER TABLE ONLY "app"."measurement" ATTACH PARTITION "app"."measurement_2025" FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');

ALTER TABLE ONLY "app"."measurement" ATTACH PARTITION "app"."measurement_2026" FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');

CREATE INDEX "measurement_city" ON ONLY "app"."measurement" (city_id, logdate);

CREATE UNIQUE INDEX "measurement_key" ON ONLY "app"."measurement" (city_id, logdate, region);

CREATE INDEX "measurement_2025_city_id_logdate_idx" ON ONLY "app"."measurement_2025" (city_id, logdate);

CREATE UNIQUE INDEX "measurement_2025_city_id_logdate_region_idx" ON ONLY "app"."measurement_2025" (city_id, logdate, region);

CREATE INDEX "measurement_2025_eu_city_id_logdate_idx" ON "app"."measurement_2025_eu" (city_id, logdate);

CREATE UNIQUE INDEX "measurement_2025_eu_city_id_logdate_region_idx" ON "app"."measurement_2025_eu" (city_id, logdate, region);

CREATE INDEX "measurement_2025_other_city_id_logdate_idx" ON "app"."measurement_2025_other" (city_id, logdate);

CREATE UNIQUE INDEX "measurement_2025_other_city_id_logdate_region_idx" ON "app"."measurement_2025_other" (city_id, logdate, region);

CREATE INDEX "measurement_2026_city_id_logdate_idx" ON "app"."measurement_2026" (city_id, logdate);

CREATE UNIQUE INDEX "measurement_2026_city_id_logdate_region_idx" ON "app"."measurement_2026" (city_id, logdate, region);

ALTER INDEX "app"."measurement_city" ATTACH PARTITION "app"."measurement_2025_city_id_logdate_idx";

ALTER INDEX "app"."measurement_key" ATTACH PARTITION "app"."measurement_2025_city_id_logdate_region_idx";

ALTER INDEX "app"."measurement_2025_city_id_logdate_idx" ATTACH PARTITION "app"."measurement_2025_eu_city_id_logdate_idx";

ALTER INDEX "app"."measurement_2025_city_id_logdate_region_idx" ATTACH PARTITION "app"."measurement_2025_eu_city_id_logdate_region_idx";

ALTER INDEX "app"."measurement_2025_city_id_logdate_idx" ATTACH PARTITION "app"."measurement_2025_other_city_id_logdate_idx";

ALTER INDEX "app"."measurement_2025_city_id_logdate_region_idx" ATTACH PARTITION "app"."measurement_2025_other_city_id_logdate_region_idx";

ALTER INDEX "app"."measurement_city" ATTACH PARTITION "app"."measurement_2026_city_id_logdate_idx";

ALTER INDEX "app"."measurement_key" ATTACH PARTITION "app"."measurement_2026_city_id_logdate_region_idx";

CREATE TABLE "app"."mixed_typed" (
    "v" app."Mixed Domain",
    "m" app.mood
);

ALTER TABLE "app"."mixed_typed" OWNER TO "postgres";

CREATE TABLE "app"."multi_bound" (
    "a" integer NOT NULL,
    "b" integer NOT NULL
) PARTITION BY RANGE (a, b);

ALTER TABLE "app"."multi_bound" OWNER TO "postgres";

CREATE TABLE "app"."multi_bound_low" (
    "a" integer CONSTRAINT "multi_bound_a_not_null" NOT NULL,
    "b" integer CONSTRAINT "multi_bound_b_not_null" NOT NULL
);

CREATE TABLE "app"."multi_bound_high" (
    "a" integer CONSTRAINT "multi_bound_a_not_null" NOT NULL,
    "b" integer CONSTRAINT "multi_bound_b_not_null" NOT NULL
);

ALTER TABLE ONLY "app"."multi_bound" ATTACH PARTITION "app"."multi_bound_low" FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);

ALTER TABLE ONLY "app"."multi_bound" ATTACH PARTITION "app"."multi_bound_high" FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);

CREATE OR REPLACE FUNCTION app.names_insert()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN NEW;
END
$function$
;

CREATE TABLE "app"."orders" (
    "id" bigint DEFAULT nextval('app.orders_id_seq'::regclass) NOT NULL,
    "customer_id" bigint NOT NULL,
    "placed_on" date NOT NULL,
    "total" numeric
);

ALTER TABLE "app"."orders" ADD CONSTRAINT "orders_total_check" CHECK (total >= 0::numeric) NOT VALID;

ALTER SEQUENCE "app"."orders_id_seq" OWNED BY "app"."orders"."id";

ALTER TABLE "app"."orders" OWNER TO "postgres";

ALTER TABLE ONLY "app"."orders" ADD CONSTRAINT "orders_pkey" PRIMARY KEY (id, placed_on);

CREATE TABLE "app"."pet" (
    "owner" text DEFAULT 'nobody'::text NOT NULL,
    "code" app.code
);

ALTER TABLE "app"."pet" OWNER TO "postgres";

CREATE TABLE "app"."raffled" (
    "t" app.raffle
);

ALTER TABLE "app"."raffled" OWNER TO "postgres";

CREATE TABLE "app"."ref_source" (
    "x" integer,
    "y" integer
);

ALTER TABLE "app"."ref_source" OWNER TO "postgres";

CREATE TABLE "app"."ref_target" (
    "a" integer,
    "b" integer
);

ALTER TABLE "app"."ref_target" OWNER TO "postgres";

ALTER TABLE ONLY "app"."ref_target" ADD CONSTRAINT "ref_target_a_b_key" UNIQUE (a, b);

CREATE OR REPLACE PROCEDURE app.reset(IN n integer)
 LANGUAGE plpgsql
AS $procedure$
BEGIN
    PERFORM setval('app.counter', n);
END
$procedure$
;

CREATE TABLE "app"."seq_owner" (
    "id" integer DEFAULT nextval('app.seq_owner_id_seq'::regclass) NOT NULL,
    "payload" text
);

ALTER SEQUENCE "app"."seq_owner_id_seq" OWNED BY "app"."seq_owner"."id";

ALTER TABLE "app"."seq_owner" OWNER TO "postgres";

CREATE TABLE "app"."sharded" (
    "id" integer,
    "v" text
) PARTITION BY HASH (id);

ALTER TABLE "app"."sharded" OWNER TO "postgres";

CREATE TABLE "app"."sharded_0" (
    "id" integer,
    "v" text
);

CREATE TABLE "app"."sharded_1" (
    "id" integer,
    "v" text
);

ALTER TABLE ONLY "app"."sharded" ATTACH PARTITION "app"."sharded_0" FOR VALUES WITH (modulus 2, remainder 0);

ALTER TABLE ONLY "app"."sharded" ATTACH PARTITION "app"."sharded_1" FOR VALUES WITH (modulus 2, remainder 1);

CREATE TABLE "app"."ticket" (
    "id" integer NOT NULL,
    "waited" interval day to second(3),
    "note" text
);

ALTER TABLE "app"."ticket" OWNER TO "postgres";

ALTER TABLE "app"."ticket" ALTER COLUMN "id" ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME "app"."ticket_id_seq"
    START WITH 1
    INCREMENT BY 1
    MINVALUE 1
    MAXVALUE 100
    CACHE 1
    CYCLE
);

CREATE INDEX "ticket_mixed" ON "app"."ticket" (note COLLATE "C" DESC NULLS LAST, lower(note) COLLATE "POSIX" text_pattern_ops, (id + 1) NULLS FIRST) INCLUDE (waited) WITH (fillfactor='70') WHERE note <> ' WHERE '::text;

CREATE INDEX "ticket_note_trgm" ON "app"."ticket" USING GIN (note trgm.gin_trgm_ops);

CREATE OR REPLACE FUNCTION app.touch()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END
$function$
;

CREATE OR REPLACE FUNCTION audit.on_ddl()
 RETURNS event_trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    RAISE NOTICE 'ddl: %', tg_tag;
END
$function$
;

CREATE UNLOGGED TABLE "audit"."scratch" (
    "note" text,
    "id" integer DEFAULT nextval('audit.scratch_id_seq'::regclass) NOT NULL
);

ALTER SEQUENCE "audit"."scratch_id_seq" OWNED BY "audit"."scratch"."id";

ALTER TABLE "audit"."scratch" OWNER TO "postgres";

CREATE TABLE "public"."plain" (
    "a" integer DEFAULT nextval('public.plain_a_seq'::regclass) NOT NULL,
    "b" text
);

ALTER SEQUENCE "public"."plain_a_seq" OWNED BY "public"."plain"."a";

ALTER TABLE "public"."plain" OWNER TO "postgres";

CREATE TABLE "public"."z_source" (
    "v" integer
);

ALTER TABLE "public"."z_source" OWNER TO "postgres";

CREATE FOREIGN TABLE "audit"."remote_animal" (
    "name" text,
    "legs" integer,
    "tag" text,
    CONSTRAINT "animal_legs_check" CHECK (legs >= 0),
    CONSTRAINT "animal_named" CHECK (name <> ''::text)
) SERVER "loopback";

CREATE FOREIGN TABLE "audit"."remote_orders" (
    "id" integer NOT NULL,
    "note" character varying(30)
) SERVER "loopback" OPTIONS (schema_name 'public', table_name 'orders');

CREATE TABLE "app"."dog" (
    "breed" text
) INHERITS ("app"."animal");

ALTER TABLE "app"."dog" OWNER TO "postgres";

CREATE VIEW "app"."customer_names" AS 
 SELECT id,
    name
   FROM app.customer
  WITH CASCADED CHECK OPTION;

CREATE VIEW "app"."owner's view" AS 
 SELECT id
   FROM app.customer;

CREATE TABLE "app"."gen_child" (
) INHERITS ("app"."gen_parent");

ALTER TABLE ONLY "app"."gen_child" ALTER COLUMN "y" SET NOT NULL;

ALTER TABLE "app"."gen_child" OWNER TO "postgres";

CREATE VIEW "app"."happy_customer" AS 
 SELECT c.id,
    c.name,
    o.total
   FROM (app.customer c
     JOIN app.orders o ON ((o.customer_id = c.id)))
  WHERE (c.mood = 'happy'::app.mood);

COMMENT ON VIEW "app"."happy_customer" IS 'happy ones';

COMMENT ON COLUMN "app"."happy_customer"."name" IS 'the customer''s name';

CREATE MATERIALIZED VIEW "app"."order_totals" WITH (fillfactor='70', toast.autovacuum_enabled='false') AS 
 SELECT customer_id,
    sum(total) AS total
   FROM app.orders
  GROUP BY customer_id
  WITH NO DATA;

CREATE UNIQUE INDEX "order_totals_customer" ON "app"."order_totals" (customer_id);

COMMENT ON MATERIALIZED VIEW "app"."order_totals" IS 'per customer';

COMMENT ON COLUMN "app"."order_totals"."total" IS 'summed';

CREATE VIEW "app"."guarded_tickets" WITH (security_barrier='true') AS 
 SELECT id,
    note
   FROM app.ticket
  WHERE (id > 0)
  WITH CASCADED CHECK OPTION;

CREATE VIEW "app"."open_tickets" AS 
 SELECT id,
    note
   FROM app.ticket
  WHERE (note IS NOT NULL)
  WITH LOCAL CHECK OPTION;

CREATE VIEW "public"."a_count" AS 
 SELECT count(*) AS n
   FROM public.z_source;

CREATE TABLE "app"."cub" (
    "owner" text DEFAULT NULL,
    "age" app.small_positive
) INHERITS ("app"."dog", "app"."pet");

ALTER TABLE ONLY "app"."cub" ALTER COLUMN "breed" SET DEFAULT 'mixed'::text;

ALTER TABLE ONLY "app"."cub" ALTER COLUMN "breed" SET NOT NULL;

ALTER TABLE "app"."cub" OWNER TO "postgres";

CREATE DOMAIN "app"."dog_row" AS app.dog;

CREATE VIEW "app"."view_on_view" AS 
 SELECT name
   FROM app.happy_customer;

CREATE TYPE "app"."adoption" AS (
    "pet" app.dog_row
);

CREATE TABLE "app"."adopted" (
    "d" app.dog_row
);

ALTER TABLE "app"."adopted" OWNER TO "postgres";

ALTER TABLE "app"."animal" ADD CONSTRAINT "animal_named" CHECK (name <> ''::text) NOT VALID;

ALTER TABLE "app"."dog" VALIDATE CONSTRAINT "animal_named";

COMMENT ON CONSTRAINT "animal_named" ON "app"."animal" IS 'named';

ALTER DOMAIN "app"."code" ADD CONSTRAINT "code_short" CHECK (length(VALUE::text) < 8) NOT VALID;

COMMENT ON DOMAIN "app"."code" IS 'short code';

COMMENT ON CONSTRAINT "code_short" ON DOMAIN "app"."code" IS 'not yet checked';

ALTER DOMAIN "app"."raffle" SET DEFAULT nextval('app.raffle_seq'::regclass);

ALTER DOMAIN "app"."raffle" ADD CONSTRAINT "raffle_even" CHECK (app.is_even(VALUE));

COMMENT ON CONSTRAINT "raffle_even" ON DOMAIN "app"."raffle" IS 'even';

CREATE TRIGGER customer_touch BEFORE UPDATE ON app.customer FOR EACH ROW WHEN ((old.name IS DISTINCT FROM new.name)) EXECUTE FUNCTION app.touch();

COMMENT ON TRIGGER "customer_touch" ON "app"."customer" IS 'keeps updated_at';

CREATE CONSTRAINT TRIGGER orders_touch AFTER INSERT ON app.orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION app.touch();

CREATE TRIGGER names_insert INSTEAD OF INSERT ON app.customer_names FOR EACH ROW EXECUTE FUNCTION app.names_insert();

CREATE RULE plain_log AS
    ON INSERT TO public.plain
   WHERE new.b IS NOT NULL DO  INSERT INTO audit.scratch (note)
  VALUES (new.b);

CREATE RULE plain_nothing AS
    ON DELETE TO public.plain DO INSTEAD NOTHING;

ALTER TABLE "app"."orders"
    ADD CONSTRAINT "orders_customer_fk" FOREIGN KEY ("customer_id")
    REFERENCES "app"."customer" ("id")
    ON DELETE CASCADE
    ON UPDATE SET NULL DEFERRABLE INITIALLY DEFERRED;

COMMENT ON CONSTRAINT "orders_customer_fk" ON "app"."orders" IS 'an order belongs to a customer';

ALTER TABLE "app"."ref_source"
    ADD CONSTRAINT "ref_source_x_y_fkey" FOREIGN KEY ("x", "y")
    REFERENCES "app"."ref_target" ("a", "b")
    MATCH FULL
    ON DELETE SET DEFAULT;

ALTER TABLE "app"."customer" ENABLE ROW LEVEL SECURITY;

ALTER TABLE "app"."customer" FORCE ROW LEVEL SECURITY;

CREATE POLICY "customer edit" ON "app"."customer" AS RESTRICTIVE FOR UPDATE TO PUBLIC USING (flag) WITH CHECK ((length(name) > 0));

CREATE POLICY "customer_insert" ON "app"."customer" FOR INSERT TO "pg_monitor" WITH CHECK ((mood <> 'sad'::app.mood));

CREATE POLICY "customer_self" ON "app"."customer" TO PUBLIC USING ((name = CURRENT_USER));

COMMENT ON POLICY "customer_self" ON "app"."customer" IS 'one''s own row';

CREATE EVENT TRIGGER "corpus_ddl" ON ddl_command_end
  WHEN TAG IN ('CREATE TABLE', 'ALTER TABLE')
  EXECUTE FUNCTION "audit"."on_ddl"();

COMMENT ON EVENT TRIGGER "corpus_ddl" IS 'logs DDL';

CREATE EVENT TRIGGER "corpus_drop" ON sql_drop
  EXECUTE FUNCTION "audit"."on_ddl"();

ALTER EVENT TRIGGER "corpus_drop" DISABLE;

