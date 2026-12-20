-- CREATE and ALTER PUBLICATION, CREATE SCHEMA, CREATE CAST, CREATE TRANSFORM
-- and CREATE LANGUAGE (the pubmisc share). Objects with a schema are in pub;
-- publications, schemas and languages are named pub_pm_*, sch_pm_* and
-- lang_pm_*. Nothing here depends on another file's objects. Each *_plain
-- object is a representative for the next wave: nothing depends on it and no
-- case alters it. Each *_taken object is the name or the pair a created one
-- collides with.
CREATE SCHEMA pub;

-- Publications: pub_pm_alter is the one ALTER PUBLICATION's cases change; it
-- publishes pub.t_pm_member, which ALTER PUBLICATION ... DROP TABLE removes.
CREATE TABLE pub.t_pm_member (a integer, b text);
CREATE PUBLICATION pub_pm_plain;
CREATE PUBLICATION pub_pm_taken;
CREATE PUBLICATION pub_pm_alter FOR TABLE pub.t_pm_member;

-- Schemas.
CREATE SCHEMA sch_pm_plain;
CREATE SCHEMA sch_pm_taken;

-- Casts: pub.b_pm_cast is a base type laid out as integer, which a cast
-- WITHOUT FUNCTION may equate with integer, and pub.f_pm_cast casts it to
-- integer. The cast to text is taken; the cast to bigint is the
-- representative.
CREATE TYPE pub.b_pm_cast;
CREATE FUNCTION pub.b_pm_cast_in(cstring) RETURNS pub.b_pm_cast LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION pub.b_pm_cast_out(pub.b_pm_cast) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE TYPE pub.b_pm_cast (INPUT = pub.b_pm_cast_in, OUTPUT = pub.b_pm_cast_out, LIKE = integer);
CREATE FUNCTION pub.f_pm_cast(pub.b_pm_cast) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE CAST (pub.b_pm_cast AS text) WITH INOUT;
CREATE CAST (pub.b_pm_cast AS bigint) WITH INOUT;

-- Languages: a handler, inline handler and validator in C, plpgsql's, which
-- every image has.
CREATE FUNCTION pub.f_pm_handler() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler';
CREATE FUNCTION pub.f_pm_inline(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler';
CREATE FUNCTION pub.f_pm_validator(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator';
CREATE LANGUAGE lang_pm_plain HANDLER pub.f_pm_handler;
CREATE LANGUAGE lang_pm_taken HANDLER pub.f_pm_handler;

-- Transforms: pub.b_pm_trf is a base type laid out as integer, and
-- pub.f_pm_from_sql and pub.f_pm_to_sql the FROM SQL and TO SQL functions a
-- transform of it takes. Its transform for sql is the representative, and
-- the one for lang_pm_taken is taken.
CREATE TYPE pub.b_pm_trf;
CREATE FUNCTION pub.b_pm_trf_in(cstring) RETURNS pub.b_pm_trf LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION pub.b_pm_trf_out(pub.b_pm_trf) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE TYPE pub.b_pm_trf (INPUT = pub.b_pm_trf_in, OUTPUT = pub.b_pm_trf_out, LIKE = integer);
CREATE FUNCTION pub.f_pm_from_sql(internal) RETURNS internal LANGUAGE internal IMMUTABLE STRICT AS 'prsd_lextype';
CREATE FUNCTION pub.f_pm_to_sql(internal) RETURNS pub.b_pm_trf LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE TRANSFORM FOR pub.b_pm_trf LANGUAGE sql (FROM SQL WITH FUNCTION pub.f_pm_from_sql(internal), TO SQL WITH FUNCTION pub.f_pm_to_sql(internal));
CREATE TRANSFORM FOR pub.b_pm_trf LANGUAGE lang_pm_taken (FROM SQL WITH FUNCTION pub.f_pm_from_sql(internal), TO SQL WITH FUNCTION pub.f_pm_to_sql(internal));
