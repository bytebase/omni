-- Routines the relation family's dependents call.
CREATE FUNCTION fn.f_trigger() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;

-- The routine family's representatives (kinds.tsv): a function, a
-- procedure, an aggregate and a window function, each of one integer
-- argument but the window function, which borrows row_number's code.
CREATE FUNCTION fn.f_plain(integer) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT $1';
CREATE PROCEDURE fn.p_plain(integer) LANGUAGE sql AS 'SELECT 1';
CREATE AGGREGATE fn.agg_plain(integer) (SFUNC = int4pl, STYPE = integer);
CREATE FUNCTION fn.w_plain() RETURNS bigint LANGUAGE internal WINDOW AS 'window_row_number';
