-- Operators, operator classes and families, and access methods: the objects
-- the cases of cases/operators.tsv (CREATE and ALTER OPERATOR, CREATE
-- OPERATOR CLASS and FAMILY, ALTER OPERATOR FAMILY ... ADD/DROP, CREATE
-- ACCESS METHOD) alter or name. Each is built on built-in functions and
-- types alone, so no other fixture object gains a dependent.
CREATE SCHEMA op;

-- The representatives of each kind created here, which nothing depends on
-- and no case alters: an operator, an operator family, an operator class
-- (in a family of its own) and an index access method.
CREATE OPERATOR op.=#= (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq);
CREATE OPERATOR FAMILY op.opf_plain USING btree;
CREATE OPERATOR FAMILY op.opf_opc_plain USING btree;
CREATE OPERATOR CLASS op.opc_plain FOR TYPE integer USING btree FAMILY op.opf_opc_plain AS
  OPERATOR 1 <, OPERATOR 2 <=, OPERATOR 3 =, OPERATOR 4 >=, OPERATOR 5 >,
  FUNCTION 1 btint4cmp(integer, integer);
CREATE ACCESS METHOD am_op_plain TYPE INDEX HANDLER bthandler;

-- ALTER OPERATOR's targets: a boolean operator with estimators and no
-- links, the operator it may take as negator, a boolean operator whose
-- commutator (itself), negator, MERGES and HASHES are set, an integer
-- operator and a prefix operator.
CREATE OPERATOR op.=## (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq, RESTRICT = eqsel, JOIN = eqjoinsel);
CREATE OPERATOR op.!## (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4ne);
CREATE OPERATOR op.!=# (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4ne);
CREATE OPERATOR op.==# (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq,
  COMMUTATOR = OPERATOR(op.==#), NEGATOR = OPERATOR(op.!=#), MERGES, HASHES);
CREATE OPERATOR op.+## (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4pl);
CREATE OPERATOR op.~## (RIGHTARG = integer, FUNCTION = int4um);

-- An index access method of btree's handler, which CREATE OPERATOR CLASS
-- and FAMILY name through a marker, and an empty btree family a created
-- operator class joins.
CREATE ACCESS METHOD am_op_btree TYPE INDEX HANDLER bthandler;
CREATE OPERATOR FAMILY op.opf_copc USING btree;

-- ALTER OPERATOR FAMILY's targets: a btree family holding operator 1 and
-- support function 1 for integer, and an empty gist and hash family.
CREATE OPERATOR FAMILY op.opf_aopf USING btree;
ALTER OPERATOR FAMILY op.opf_aopf USING btree ADD
  OPERATOR 1 < (integer, integer),
  FUNCTION 1 (integer, integer) btint4cmp(integer, integer);
CREATE OPERATOR FAMILY op.opf_aopf_gist USING gist;
CREATE OPERATOR FAMILY op.opf_aopf_hash USING hash;
