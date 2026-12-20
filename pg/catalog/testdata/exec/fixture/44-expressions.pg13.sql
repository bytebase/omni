-- Expressions on 13 and after: polymorphic functions over the anycompatible
-- family, which 13 added, for the checks that resolve it (see
-- 44-expressions.sql).

CREATE FUNCTION fn.f_ex_compat_cast(a anycompatible, b anycompatible DEFAULT 1) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_range(a anycompatiblerange, b anycompatiblerange DEFAULT int4range(1, 2)) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_range_elem(a anycompatible, b anycompatiblerange DEFAULT int4range(1, 2)) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_elem_range(a anycompatible, b anycompatiblerange) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_only_range(a anycompatiblerange) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_array(a anycompatible, b anycompatiblearray) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_unknown_nonarray(a anycompatiblenonarray, b anycompatible DEFAULT '{1}'::integer[]) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE FUNCTION fn.f_ex_compat_no_common(a anycompatible, b anycompatible DEFAULT '2000-01-01'::date) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
