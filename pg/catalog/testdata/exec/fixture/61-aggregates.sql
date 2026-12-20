-- CREATE AGGREGATE (cases/aggregates.tsv): support functions the cases name
-- and the objects a created aggregate's name collides with. Built-in support
-- functions serve where one fits (int4pl, int4_avg_accum, numeric_avg_accum,
-- ordered_set_transition, ...); these are the ones no built-in is.

-- The transition function of the success template, marked so the generator
-- asks for it missing and resolved by search_path.
CREATE FUNCTION fn.f_ag_add(integer, integer) RETURNS integer LANGUAGE sql IMMUTABLE STRICT AS 'SELECT $1 + $2';

-- A variadic transition function, for an aggregate of VARIADIC integer[].
CREATE FUNCTION fn.f_ag_variadic(integer, VARIADIC integer[]) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT $1';

-- A final function that is not strict, so it may take extra arguments
-- (FINALFUNC_EXTRA, MFINALFUNC_EXTRA).
CREATE FUNCTION fn.f_ag_final_extra(float8, float8) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT $1';

-- What a created aggregate's name collides with (swaps.tsv): an aggregate
-- and a function of the template's argument types.
CREATE AGGREGATE fn.agg_ag_taken(integer) (SFUNC = int4pl, STYPE = integer);
CREATE FUNCTION fn.f_ag_taken(integer) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT $1';
