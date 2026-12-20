-- Composite and enum types, and ALTER TYPE ... SET: a base type of variable
-- length whose storage is not PLAIN, which ALTER TYPE ... SET (STORAGE = ...)
-- changes among the non-PLAIN strategies and refuses to make PLAIN, with a
-- receive and a send function of its own. Its functions borrow text's
-- built-in input, output, receive and send code, which needs no C code. No
-- existing object depends on anything here, and nothing here on an existing
-- object.
CREATE TYPE ty.b_tc_var;
CREATE FUNCTION ty.b_tc_var_in(cstring) RETURNS ty.b_tc_var LANGUAGE internal IMMUTABLE STRICT AS 'textin';
CREATE FUNCTION ty.b_tc_var_out(ty.b_tc_var) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'textout';
CREATE FUNCTION ty.b_tc_var_recv(internal) RETURNS ty.b_tc_var LANGUAGE internal IMMUTABLE STRICT AS 'textrecv';
CREATE FUNCTION ty.b_tc_var_send(ty.b_tc_var) RETURNS bytea LANGUAGE internal IMMUTABLE STRICT AS 'textsend';
CREATE TYPE ty.b_tc_var (INPUT = ty.b_tc_var_in, OUTPUT = ty.b_tc_var_out, INTERNALLENGTH = VARIABLE, STORAGE = extended);
