-- Expressions on 14 and after: polymorphic functions over multiranges,
-- which 14 added, for the checks that resolve them (see 44-expressions.sql).

CREATE FUNCTION fn.f_ex_poly_multirange(a anymultirange, b anymultirange DEFAULT int4multirange()) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_poly_multirange_range(a anyrange, b anymultirange DEFAULT int4multirange()) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_poly_elem_multirange(a anyelement, b anymultirange) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_multirange(a anycompatiblemultirange, b anycompatiblemultirange DEFAULT int4multirange()) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_multirange_range(a anycompatiblerange, b anycompatiblemultirange DEFAULT int4multirange()) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_elem_multirange(a anycompatible, b anycompatiblemultirange) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_only_multirange(a anycompatiblemultirange) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
