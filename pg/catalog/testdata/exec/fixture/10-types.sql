-- Types: a composite type a typed table is made of, and the values
-- {type:} markers swap in.
CREATE TYPE ty.ty_comp AS (a integer, b text);
CREATE TYPE ty.ty_shell;
CREATE DOMAIN ty.d_int AS integer;

-- The type family's representatives (kinds.tsv): an enum, a range (and,
-- from 14, the multirange it makes), a base type and a table whose row
-- type stands for a table's row type. The base type borrows integer's
-- input and output functions, which needs no C code.
CREATE TYPE ty.e_plain AS ENUM ('a', 'b');
CREATE TYPE ty.r_plain AS RANGE (subtype = integer);
CREATE TYPE ty.b_plain;
CREATE FUNCTION ty.b_plain_in(cstring) RETURNS ty.b_plain LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION ty.b_plain_out(ty.b_plain) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE TYPE ty.b_plain (INPUT = ty.b_plain_in, OUTPUT = ty.b_plain_out, LIKE = integer);
CREATE TABLE ty.t_rowtype (a integer, b text);
