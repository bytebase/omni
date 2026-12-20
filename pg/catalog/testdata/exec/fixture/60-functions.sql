-- functions: routines the CreateFunction and AlterFunction cases need,
-- depending on no object of another fixture file. f_fx_srf returns a set,
-- which ROWS asks for.
CREATE FUNCTION fn.f_fx_srf() RETURNS SETOF integer LANGUAGE sql AS 'SELECT 1';
