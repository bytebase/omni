-- CREATE TYPE of a base type and CREATE TYPE ... AS RANGE: the shell types
-- their cases fill in, with the support functions those cases name. Each
-- borrows a built-in's code (LANGUAGE internal), which needs no C library.
-- Nothing here depends on another file's objects, and nothing depends on
-- these.

-- The shell a base type's cases complete, with an input, output, receive
-- and send function of integer's.
CREATE TYPE ty.b_tb_shell;
CREATE FUNCTION ty.b_tb_shell_in(cstring) RETURNS ty.b_tb_shell LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION ty.b_tb_shell_out(ty.b_tb_shell) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE FUNCTION ty.b_tb_shell_recv(internal) RETURNS ty.b_tb_shell LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE FUNCTION ty.b_tb_shell_send(ty.b_tb_shell) RETURNS bytea LANGUAGE internal IMMUTABLE STRICT AS 'int4send';

-- The shell a range type with a canonical function completes, and that
-- function, integer ranges' own.
CREATE TYPE ty.r_tb_canon;
CREATE FUNCTION ty.r_tb_canon_fn(ty.r_tb_canon) RETURNS ty.r_tb_canon LANGUAGE internal IMMUTABLE STRICT AS 'int4range_canonical';
