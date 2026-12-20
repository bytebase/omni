-- Expressions: the routines, operators and types the expression cases
-- (cases/expressions.tsv) call, so expression analysis meets each check.
-- Nothing else uses them.

-- A procedure, which an expression cannot call.
CREATE PROCEDURE fn.p_ex_proc() LANGUAGE sql AS $$ SELECT 1 $$;

-- Two overloads a call with two integers matches equally well.
CREATE FUNCTION fn.f_ex_ambiguous(integer, bigint) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_ambiguous(bigint, integer) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;

-- Polymorphic functions whose defaults supply a type the call's own
-- arguments contradict: a call is matched on the arguments it writes, and
-- the defaults' types are checked against them only afterwards.
CREATE FUNCTION fn.f_ex_poly_elem(a anyelement, b anyelement DEFAULT 1) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_poly_array(a anyarray, b anyarray DEFAULT '{1}'::integer[]) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_poly_range(a anyrange, b anyrange DEFAULT int4range(1, 2)) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_poly_array_elem(a anyelement, b anyarray DEFAULT '{1}'::integer[]) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_poly_range_elem(a anyelement, b anyrange DEFAULT int4range(1, 2)) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
-- Polymorphic functions whose unknown arguments leave a type undecided.
CREATE FUNCTION fn.f_ex_poly_elem_range(a anyelement, b anyrange) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_poly_elem_array(a anyelement, b anyarray) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
-- Polymorphic functions a call with an untyped literal matches, whose
-- defaults then decide the type that literal's parameter cannot take.
CREATE FUNCTION fn.f_ex_poly_unknown_nonarray(a anynonarray, b anyelement DEFAULT '{1}'::integer[]) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;

-- A domain whose = operator yields an integer, and one whose = operator
-- returns a set, for the constructs that compare with =: NULLIF, IS
-- DISTINCT FROM, row comparison, ANY/ALL. A case finds them with
-- search_path set to fn.
CREATE DOMAIN ty.d_ex_eq_int AS integer;
CREATE FUNCTION fn.f_ex_eq_int(ty.d_ex_eq_int, ty.d_ex_eq_int) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE OPERATOR fn.= (LEFTARG = ty.d_ex_eq_int, RIGHTARG = ty.d_ex_eq_int, FUNCTION = fn.f_ex_eq_int);
CREATE DOMAIN ty.d_ex_eq_srf AS integer;
CREATE FUNCTION fn.f_ex_eq_srf(ty.d_ex_eq_srf, ty.d_ex_eq_srf) RETURNS SETOF boolean LANGUAGE sql AS $$ SELECT true $$;
CREATE OPERATOR fn.= (LEFTARG = ty.d_ex_eq_srf, RIGHTARG = ty.d_ex_eq_srf, FUNCTION = fn.f_ex_eq_srf);

-- An operator that is only a shell: CREATE OPERATOR made fn.>~< as the
-- commutator it names and nothing defines.
CREATE OPERATOR fn.<~> (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq, COMMUTATOR = OPERATOR(fn.>~<));

-- A prefix operator over a built-in function that returns internal.
CREATE OPERATOR fn.~# (RIGHTARG = cstring, FUNCTION = internal_in);

-- A base type in the array category that is not an array: an ARRAY of it
-- and of an array has it as the elements' common type, which has no
-- element type.
CREATE TYPE ty.ty_ex_cat_a;
CREATE FUNCTION fn.f_ex_cat_a_in(cstring) RETURNS ty.ty_ex_cat_a LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION fn.f_ex_cat_a_out(ty.ty_ex_cat_a) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE TYPE ty.ty_ex_cat_a (INPUT = fn.f_ex_cat_a_in, OUTPUT = fn.f_ex_cat_a_out, LIKE = integer, CATEGORY = 'A');

-- A base type in the string category with no implicit cast to text, which
-- a JSON parse cannot read.
CREATE TYPE ty.ty_ex_cat_s;
CREATE FUNCTION fn.f_ex_cat_s_in(cstring) RETURNS ty.ty_ex_cat_s LANGUAGE internal IMMUTABLE STRICT AS 'textin';
CREATE FUNCTION fn.f_ex_cat_s_out(ty.ty_ex_cat_s) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'textout';
CREATE TYPE ty.ty_ex_cat_s (INPUT = fn.f_ex_cat_s_in, OUTPUT = fn.f_ex_cat_s_out, LIKE = text, CATEGORY = 'S');

-- A function whose VARIADIC parameter takes elements of any type: a call
-- passing arrays needs an array of an array type, which does not exist.
CREATE FUNCTION fn.f_ex_variadic(VARIADIC anyarray) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;

-- Two procedures a CALL with two integers matches equally well.
CREATE PROCEDURE fn.p_ex_ambiguous(integer, bigint) LANGUAGE sql AS $$ SELECT 1 $$;
CREATE PROCEDURE fn.p_ex_ambiguous(bigint, integer) LANGUAGE sql AS $$ SELECT 1 $$;

-- Aggregates: one whose argument has a name; one whose VARIADIC "any"
-- arguments a call passes one by one rather than as an array, so it may
-- pass 100; and ordered-set aggregates whose aggregated arguments are
-- VARIADIC, after a plain direct argument or sharing a VARIADIC one. The
-- last three use built-in support functions, as "any" takes no SQL ones.
CREATE FUNCTION fn.f_ex_agg_sfunc(integer, integer) RETURNS integer LANGUAGE sql AS $$ SELECT $1 $$;
CREATE AGGREGATE fn.agg_ex_named(x integer) (SFUNC = fn.f_ex_agg_sfunc, STYPE = integer);
CREATE AGGREGATE fn.agg_ex_any(VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = numeric_avg);
CREATE AGGREGATE fn.agg_ex_os(float8 ORDER BY VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = percentile_cont_float8_final);
CREATE AGGREGATE fn.agg_ex_osv(VARIADIC "any" ORDER BY VARIADIC "any") (SFUNC = ordered_set_transition_multi, STYPE = internal, FINALFUNC = rank_final);

-- A window function that returns a set.
CREATE FUNCTION fn.f_ex_window_set() RETURNS SETOF bigint WINDOW LANGUAGE internal AS 'window_row_number';
