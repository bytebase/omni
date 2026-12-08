package parser

import "testing"

// TestConstraintAttributesMatchPG pins the constraint attributes each kind
// takes. gram.y's processCASbits refuses DEFERRABLE on a check or a NOT
// NULL, NOT VALID on a key, an exclusion constraint or a constraint
// trigger, and NO INHERIT on those, on a foreign key and on a domain's NOT
// NULL; ALTER CONSTRAINT takes NO INHERIT and refuses NOT VALID;
// ConstraintAttributeSpec refuses conflicting attributes; and a column's
// constraint list takes no NOT VALID, and NO INHERIT only on a check or a
// NOT NULL. PostgreSQL 18 adds [NOT] ENFORCED, which processCASbits refuses
// on all but a check and a foreign key, and reports each refusal at the
// constraint's first attribute.
func TestConstraintAttributesMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"CREATE TABLE n (id int, PRIMARY KEY (id) NOT VALID)", false},  // PRIMARY KEY constraints cannot be marked NOT VALID
		{"CREATE TABLE n (id int, PRIMARY KEY (id) NO INHERIT)", false}, // PRIMARY KEY constraints cannot be marked NO INHERIT
		{"CREATE TABLE n (id int, PRIMARY KEY (id) DEFERRABLE INITIALLY DEFERRED)", true},
		{"ALTER TABLE t ADD CONSTRAINT k PRIMARY KEY USING INDEX i NOT VALID", false}, // PRIMARY KEY constraints cannot be marked NOT VALID
		{"CREATE TABLE n (id int, UNIQUE (id) NOT VALID)", false},                     // UNIQUE constraints cannot be marked NOT VALID
		{"ALTER TABLE t ADD CONSTRAINT k UNIQUE USING INDEX i NO INHERIT", false},     // UNIQUE constraints cannot be marked NO INHERIT
		{"CREATE TABLE n (id int, UNIQUE (id) DEFERRABLE)", true},
		{"CREATE TABLE n (id int, EXCLUDE (id WITH =) NOT VALID)", false},  // EXCLUDE constraints cannot be marked NOT VALID
		{"CREATE TABLE n (id int, EXCLUDE (id WITH =) NO INHERIT)", false}, // EXCLUDE constraints cannot be marked NO INHERIT
		{"CREATE TABLE n (id int, EXCLUDE (id WITH =) INITIALLY DEFERRED)", true},
		{"CREATE TABLE n (id int, CHECK (id > 0) DEFERRABLE)", false},         // CHECK constraints cannot be marked DEFERRABLE
		{"CREATE TABLE n (id int, CHECK (id > 0) INITIALLY DEFERRED)", false}, // CHECK constraints cannot be marked DEFERRABLE
		{"CREATE TABLE n (id int, CHECK (id > 0) NOT VALID NO INHERIT)", true},
		{"CREATE TABLE n (id int, CHECK (id > 0) NOT DEFERRABLE INITIALLY IMMEDIATE)", true},
		{"CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NO INHERIT)", false}, // FOREIGN KEY constraints cannot be marked NO INHERIT
		{"CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NOT VALID DEFERRABLE)", true},
		{"ALTER TABLE t ADD CONSTRAINT x CHECK (x > 0) DEFERRABLE", false},  // CHECK constraints cannot be marked DEFERRABLE
		{"ALTER TABLE t ADD CONSTRAINT x PRIMARY KEY (x) NOT VALID", false}, // PRIMARY KEY constraints cannot be marked NOT VALID
		{"ALTER TABLE t ADD CONSTRAINT x FOREIGN KEY (x) REFERENCES p NOT VALID", true},
		{"CREATE TABLE n OF ty (PRIMARY KEY (id) NOT VALID)", false},                   // PRIMARY KEY constraints cannot be marked NOT VALID
		{"CREATE TABLE n PARTITION OF t (CHECK (id > 0) DEFERRABLE) DEFAULT", false},   // CHECK constraints cannot be marked DEFERRABLE
		{"CREATE FOREIGN TABLE n (id int, CHECK (id > 0) DEFERRABLE) SERVER s", false}, // CHECK constraints cannot be marked DEFERRABLE

		// Conflicting attributes, refused at the one that conflicts.
		{"CREATE TABLE n (id int, PRIMARY KEY (id) NOT DEFERRABLE INITIALLY DEFERRED)", false},      // constraint declared INITIALLY DEFERRED must be DEFERRABLE
		{"CREATE TABLE n (id int, PRIMARY KEY (id) DEFERRABLE NOT DEFERRABLE)", false},              // conflicting constraint properties
		{"CREATE TABLE n (id int, PRIMARY KEY (id) INITIALLY IMMEDIATE INITIALLY DEFERRED)", false}, // conflicting constraint properties
		{"CREATE TABLE n (id int, PRIMARY KEY (id) DEFERRABLE DEFERRABLE)", true},
		{"CREATE TABLE n (id int, PRIMARY KEY (id) INITIALLY)", false},

		// ALTER CONSTRAINT changes deferrability, enforceability and
		// inheritability; a constraint trigger only deferrability.
		{"ALTER TABLE t ALTER CONSTRAINT c DEFERRABLE INITIALLY DEFERRED", true},
		{"ALTER TABLE t ALTER CONSTRAINT c NOT VALID", false}, // constraints cannot be altered to be NOT VALID
		{"ALTER TABLE t ALTER CONSTRAINT c NO INHERIT", true},
		{"CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t DEFERRABLE FOR EACH ROW EXECUTE FUNCTION f()", true},
		{"CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NOT VALID FOR EACH ROW EXECUTE FUNCTION f()", false},  // TRIGGER constraints cannot be marked NOT VALID
		{"CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NO INHERIT FOR EACH ROW EXECUTE FUNCTION f()", false}, // TRIGGER constraints cannot be marked NO INHERIT

		// A domain's check takes NOT VALID and NO INHERIT, its NOT NULL
		// neither.
		{"ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) NOT VALID NO INHERIT", true},
		{"ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) DEFERRABLE", false}, // CHECK constraints cannot be marked DEFERRABLE
		{"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL NO INHERIT", false},          // NOT NULL constraints cannot be marked NO INHERIT
		{"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL NOT VALID", false},           // NOT NULL constraints cannot be marked NOT VALID
		{"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL DEFERRABLE", false},          // NOT NULL constraints cannot be marked DEFERRABLE

		// A column's constraint list.
		{"CREATE TABLE n (id int REFERENCES t DEFERRABLE INITIALLY DEFERRED)", true},
		{"CREATE TABLE n (id int REFERENCES t NOT VALID)", false},
		{"CREATE TABLE n (id int REFERENCES t DEFERRABLE NOT VALID)", false},
		{"CREATE TABLE n (id int REFERENCES t NO INHERIT)", false},
		{"CREATE TABLE n (id int CHECK (id > 0) NO INHERIT)", true},
		{"CREATE TABLE n (id int CHECK (id > 0) NOT VALID)", false},
		{"CREATE TABLE n (id int NOT VALID)", false},
		{"ALTER TABLE t ADD COLUMN id int REFERENCES t NOT VALID", false},
		{"CREATE TABLE n OF ty (id WITH OPTIONS NOT VALID)", false},
		{"CREATE DOMAIN d AS int CHECK (VALUE > 0) NOT VALID", false},
		{"CREATE DOMAIN d AS int NOT NULL NO INHERIT", true},

		// [NOT] ENFORCED (PostgreSQL 18): a check and a foreign key take it;
		// the other kinds, a domain's constraints and a constraint trigger
		// refuse it at the first attribute.
		{"CREATE TABLE n (id int, CHECK (id > 0) NOT ENFORCED)", true},
		{"CREATE TABLE n (id int, CHECK (id > 0) ENFORCED NOT VALID NO INHERIT)", true},
		{"CREATE TABLE n (id int, CHECK (id > 0) ENFORCED ENFORCED)", true},
		{"CREATE TABLE n (id int, CHECK (id > 0) NOT ENFORCED ENFORCED)", false},              // conflicting constraint properties
		{"CREATE TABLE n (id int, CHECK (id > 0) ENFORCED NOT ENFORCED)", false},              // conflicting constraint properties
		{"CREATE TABLE n (id int, CHECK (id > 0) NO INHERIT NOT ENFORCED DEFERRABLE)", false}, // CHECK constraints cannot be marked DEFERRABLE
		{"CREATE TABLE n (id int, CHECK (id > 0) NOT)", false},
		{"CREATE TABLE n (id int, CONSTRAINT c CHECK (id > 0) NOT ENFORCED NOT VALID)", true},
		{"CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NOT ENFORCED DEFERRABLE)", true},
		{"ALTER TABLE t ADD CONSTRAINT c FOREIGN KEY (a) REFERENCES p NOT VALID NOT ENFORCED", true},
		{"CREATE TABLE n (id int, PRIMARY KEY (id) ENFORCED)", false},           // PRIMARY KEY constraints cannot be marked ENFORCED
		{"CREATE TABLE n (id int, UNIQUE (id) NOT ENFORCED)", false},            // UNIQUE constraints cannot be marked NOT ENFORCED
		{"CREATE TABLE n (id int, EXCLUDE (id WITH =) ENFORCED)", false},        // EXCLUDE constraints cannot be marked ENFORCED
		{"ALTER TABLE t ADD CONSTRAINT k UNIQUE USING INDEX i ENFORCED", false}, // UNIQUE constraints cannot be marked ENFORCED
		{"CREATE FOREIGN TABLE n (id int, CHECK (id > 0) NOT ENFORCED) SERVER s", true},
		{"CREATE TABLE n PARTITION OF t (CHECK (id > 0) NOT ENFORCED) DEFAULT", true},
		{"ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) NOT ENFORCED", false}, // CHECK constraints cannot be marked NOT ENFORCED
		{"ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) ENFORCED", false},     // CHECK constraints cannot be marked ENFORCED
		{"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL ENFORCED", false},              // NOT NULL constraints cannot be marked ENFORCED
		{"ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED", true},
		{"ALTER TABLE t ALTER CONSTRAINT c ENFORCED DEFERRABLE INITIALLY DEFERRED", true},
		{"ALTER TABLE t ALTER CONSTRAINT c ENFORCED NOT ENFORCED", false},  // conflicting constraint properties
		{"ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED NOT VALID", false}, // constraints cannot be altered to be NOT VALID
		{"ALTER TABLE t ALTER CONSTRAINT c", true},
		{"CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t ENFORCED FOR EACH ROW EXECUTE FUNCTION f()", false},     // TRIGGER constraints cannot be marked ENFORCED
		{"CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NOT ENFORCED FOR EACH ROW EXECUTE FUNCTION f()", false}, // TRIGGER constraints cannot be marked NOT ENFORCED
		// A column's list reads [NOT] ENFORCED as an attribute of its own,
		// which parse analysis, not the grammar, places.
		{"CREATE TABLE n (id int CHECK (id > 0) NOT ENFORCED)", true},
		{"CREATE TABLE n (id int REFERENCES t ENFORCED DEFERRABLE)", true},
		{"CREATE TABLE n (id int REFERENCES t DEFERRABLE NOT ENFORCED)", true},
		{"CREATE TABLE n (id int PRIMARY KEY NOT ENFORCED)", true},
		{"CREATE TABLE n (id int ENFORCED ENFORCED)", true},
		{"ALTER TABLE t ADD COLUMN id int CHECK (id > 0) NOT ENFORCED", true},
		{"CREATE TABLE n OF ty (id WITH OPTIONS CHECK (id > 0) NOT ENFORCED)", true},
		{"CREATE DOMAIN d AS int CHECK (VALUE > 0) NOT ENFORCED", true},
		{"CREATE DOMAIN d AS int ENFORCED", true},
		// ENFORCED is an unreserved keyword.
		{"CREATE TABLE enforced (enforced int)", true},
		{"ALTER TABLE t ADD CONSTRAINT enforced CHECK (enforced) NOT ENFORCED", true},
	})
}

// TestCreateSchemaIfNotExistsMatchesPG pins that the IF NOT EXISTS forms of
// CREATE SCHEMA take no schema elements, refused at the first one.
func TestCreateSchemaIfNotExistsMatchesPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"CREATE SCHEMA IF NOT EXISTS s CREATE TABLE n (id int)", false},                                     // CREATE SCHEMA IF NOT EXISTS cannot include schema elements
		{"CREATE SCHEMA IF NOT EXISTS AUTHORIZATION r CREATE TABLE n (id int)", false},                       // CREATE SCHEMA IF NOT EXISTS cannot include schema elements
		{"CREATE SCHEMA IF NOT EXISTS s AUTHORIZATION r CREATE VIEW v AS SELECT 1 CREATE SEQUENCE q", false}, // CREATE SCHEMA IF NOT EXISTS cannot include schema elements
		{"CREATE SCHEMA IF NOT EXISTS s", true},
		{"CREATE SCHEMA IF NOT EXISTS s AUTHORIZATION r", true},
		{"CREATE SCHEMA IF NOT EXISTS AUTHORIZATION r", true},
		{"CREATE SCHEMA s CREATE TABLE n (id int)", true},
		{"CREATE SCHEMA AUTHORIZATION r CREATE TABLE n (id int)", true},
	})
}

// TestRoutineBodyStatementsMatchPG pins routine_body_stmt_list: every
// statement of a BEGIN ATOMIC body, the empty one included, ends in a
// semicolon. The parser took a body without them, and looped forever on a
// token no statement starts with.
func TestRoutineBodyStatementsMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC RETURN 1; END", true},
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; RETURN 2; END", true},
		{"CREATE FUNCTION f() LANGUAGE sql BEGIN ATOMIC END", true},
		{"CREATE FUNCTION f() LANGUAGE sql BEGIN ATOMIC ; END", true},
		{"CREATE FUNCTION f() LANGUAGE sql BEGIN ATOMIC ; ; SELECT 1; END", true},
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC RETURN 1 END", false},
		{"CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; RETURN 2 END", false},
		{"CREATE FUNCTION a() BEGIN ATOMIC; zzz END", false},
		{"CREATE FUNCTION a() BEGIN ATOMIC zzz END", false},
		{"CREATE FUNCTION a() BEGIN ATOMIC zzz; END", false},
		{"CREATE FUNCTION a() BEGIN ATOMIC a; END", false},
		{"CREATE FUNCTION a() BEGIN ATOMIC RETURN a zzz; END", false},
		{"CREATE FUNCTION a() BEGIN ATOMIC RETURNING a; END", false},
	})
}

// TestMissingNamesMatchPG pins four statements that leave out a name the
// grammar requires. The parser panicked on each: it read the name's parts
// after failing to parse it.
func TestMissingNamesMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"ALTER EXTENSION a ADD OPERATOR CLASS b USING c", true},
		{"ALTER EXTENSION a ADD OPERATOR FAMILY b USING c", true},
		{"ALTER EXTENSION a ADD OPERATOR CLASS USING a", false},
		{"ALTER EXTENSION a ADD OPERATOR FAMILY USING a", false},
		{"ALTER EXTENSION a ADD OPERATOR CLASS b c", false},
		{"ALTER EXTENSION a ADD OPERATOR FAMILY b USING", false},
		{"CREATE FUNCTION a(b c.d%TYPE) RETURNS int LANGUAGE sql RETURN 1", true},
		{"CREATE FUNCTION a(a.% TYPE)", false},
		{"ALTER SYSTEM SET a TO TRUE", true},
		{"ALTER SYSTEM SET TO TRUE", false},
	})
}

// TestDDLFormsMatchPG pins DDL clauses omni read past where gram.y stops:
// a required part left out, an option list cut short, a key action given
// twice, and the forms gram.y's actions refuse (MATCH PARTIAL, a column
// list on ON UPDATE, an unknown partitioning strategy or row security
// option, SET CATALOG).
func TestDDLFormsMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"CREATE TABLE t (a int", false},
		{"CREATE TABLE t (a int) INHERITS (p", false},
		{"CREATE TABLE t (a, ) AS SELECT 1, 2", false},
		{"CREATE TABLE t (a int REFERENCES p ON UPDATE CASCADE ON UPDATE CASCADE)", false},
		{"CREATE TABLE t (a int REFERENCES p ON DELETE SET NULL (a) ON UPDATE SET DEFAULT)", true},
		{"CREATE TABLE t (a int REFERENCES p ON UPDATE SET NULL (a))", false}, // a column list with SET NULL is only supported for ON DELETE actions
		{"CREATE TABLE t (a int REFERENCES p MATCH PARTIAL)", false},          // MATCH PARTIAL not yet implemented
		{"CREATE TABLE t (a int) PARTITION BY LIST (a)", true},
		{"CREATE TABLE t (a int) PARTITION BY foo (a)", false}, // unrecognized partitioning strategy "foo"
		{"CREATE TABLE t (LIKE p INCLUDING)", false},
		{"CREATE TABLE t (a int UNIQUE NULLS)", false},
		{"CREATE TABLE t (a int GENERATED ALWAYS AS IDENTITY ())", false},
		{"CREATE TABLE t (a int, EXCLUDE USING (a WITH =))", false},
		{"CREATE TABLE t (a int, UNIQUE (a) USING INDEX TABLESPACE)", false},
		{"CREATE INDEX ON t (a COLLATE)", false},
		{"CREATE SEQUENCE s CACHE", false},
		{"CREATE SEQUENCE s NO", false},
		{"ALTER SEQUENCE s CACHE 1 NO INHERIT", false},
		{"ALTER SEQUENCE s RESTART WITH", false},
		{"ALTER SEQUENCE s RESTART CACHE 1", true},
		{"ALTER TABLE t ALTER a RESTART WITH", false},
		{"CREATE FUNCTION f(a int,) RETURNS int AS 'x' LANGUAGE sql", false},
		{"CREATE FUNCTION f() RETURNS TABLE (a) AS 'x' LANGUAGE sql", false},
		{"DROP AGGREGATE a", false},
		{"COMMENT ON AGGREGATE a(ORDER BY int) IS NULL", true},
		{"COMMENT ON OPERATOR ~(int) IS NULL", false}, // missing argument
		{"CREATE POLICY p ON t AS foo", false},        // unrecognized row security option "foo"
		{"CREATE POLICY p ON t AS \"permissive\" FOR SELECT", true},
		{"CREATE POLICY p ON t FOR", false},
		{"ALTER POLICY p ON t USING ()", false},
		{"ALTER ROLE r SET LOCAL x = 1", false},
		{"ALTER ROLE r IN DATABASE d", false},
		{"ALTER ROLE ALL IN DATABASE d RESET ALL", true},
		{"ALTER GROUP g RENAME TO", false},
		{"DROP DATABASE d WITH", false},
		{"DROP DATABASE d (FORCE, FORCE)", true},
		{"DROP DATABASE d (foo)", false},
		{"SET CATALOG 'x'", false}, // current database cannot be changed
		{"SET SESSION CHARACTERISTICS AS TRANSACTION", false},
		{"BEGIN ISOLATION LEVEL", false},
		{"ALTER DOMAIN d SET DEFAULT", false},
		{"ALTER TABLE t ALTER a TYPE int USING", false},
		{"CREATE DOMAIN d int INITIALLY", false},
	})
}

// TestOptWhereClauseMatchesPG pins OptWhereClause (gram.y:4371), WHERE '('
// a_expr ')': an EXCLUDE constraint's predicate takes the parentheses, so a
// bare expression, or one that goes on past them, is refused.
func TestOptWhereClauseMatchesPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"ALTER TABLE t ADD EXCLUDE (a WITH =) WHERE (a > 0)", true},
		{"ALTER TABLE t ADD EXCLUDE (a WITH =) WHERE a > 0", false},
		{"ALTER TABLE t ADD EXCLUDE (a WITH =) WHERE (a) OR b", false},
		{"CREATE TABLE t (a int, EXCLUDE USING gist (a WITH &&) WHERE (a IS NOT NULL) DEFERRABLE)", true},
		{"CREATE TABLE t (a int, EXCLUDE USING gist (a WITH &&) WHERE a IS NOT NULL)", false},
		{"ALTER PUBLICATION p ADD TABLE t WHERE (a > 0)", true},
		{"ALTER PUBLICATION p ADD TABLE t WHERE a > 0", false},
	})
}

// TestTypedTablePartitionAndSignOperatorsMatchPG pins two gram.y forms omni
// refused: OptPartitionSpec after CREATE TABLE ... OF any_name
// (gram.y:3608), and a bare + or - as a definition's argument, which
// def_arg and operator_def_arg take through qual_all_Op's MathOp
// (gram.y:16478) when no number follows.
func TestTypedTablePartitionAndSignOperatorsMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"CREATE TABLE t OF typ PARTITION BY RANGE (a)", true},
		{"CREATE TABLE IF NOT EXISTS t OF typ (a WITH OPTIONS NOT NULL) PARTITION BY HASH (a) USING heap", true},
		{"CREATE TABLE t OF typ PARTITION BY RANGE", false},
		{"CREATE OPERATOR === (FUNCTION = f, COMMUTATOR = +)", true},
		{"ALTER TYPE t SET (a = -)", true},
		{"ALTER TYPE t SET (a = - 1)", true},
		{"ALTER TYPE t SET (a = + +)", false},
	})
}

// TestFuncExprWindowlessMatchesPG pins func_expr_windowless (gram.y), the
// function an index, EXCLUDE, ON CONFLICT, partition or statistics element
// and a FROM item take: a func_application with any func_name, a
// func_expr_common_subexpr or a json_aggregate_func, but no constant or
// other c_expr and no WITHIN GROUP, FILTER or OVER, whose keywords are then
// names. CALL takes a func_application too.
func TestFuncExprWindowlessMatchesPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"CREATE INDEX i ON t (true)", false},
		{"CREATE INDEX i ON t ((true))", true},
		{"CREATE INDEX i ON t (null)", false},
		{"CREATE INDEX i ON t (1)", false},
		{"CREATE INDEX i ON t ('a')", false},
		{"CREATE INDEX i ON t ($1)", false},
		{"CREATE INDEX i ON t (DEFAULT)", false},
		{"CREATE INDEX i ON t (a, true DESC)", false},
		{"CREATE INDEX i ON t (a) INCLUDE (true)", false},
		{"CREATE INDEX i ON t (ROW(a, b))", false},
		{"CREATE INDEX i ON t ((ROW(a, b)))", true},
		{"CREATE INDEX i ON t (row)", true},
		{"CREATE INDEX i ON t (ARRAY[a])", false},
		{"CREATE INDEX i ON t (CASE WHEN a THEN 1 END)", false},
		{"CREATE INDEX i ON t (EXISTS (SELECT 1))", false},
		{"CREATE INDEX i ON t (grouping(a))", false},
		{"CREATE INDEX i ON t (coalesce(a, b))", true},
		{"CREATE INDEX i ON t (merge_action())", true},
		{"CREATE INDEX i ON t (json_arrayagg(a))", true},
		{"CREATE INDEX i ON t (current_schema())", true},
		{"CREATE INDEX i ON t (collation for (a))", true},
		{"CREATE INDEX i ON t (public.lower(a))", true},
		{"CREATE INDEX i ON t (a.b.c(x) DESC)", true},
		{"CREATE INDEX i ON t (row.f(a))", true},
		{"CREATE INDEX i ON t (s.f(a) COLLATE \"C\" text_ops (x = 1))", true},
		{"CREATE INDEX i ON t (a.b)", false},
		{"CREATE INDEX i ON t (a[1])", false},
		{"CREATE INDEX i ON t (a.b[1](x))", false},
		{"CREATE INDEX i ON t (a.*)", false},
		{"CREATE INDEX i ON t (left.f(a))", false},
		{"CREATE INDEX i ON t (s.f '1')", false},
		{"CREATE INDEX i ON t (f(1) '1')", false},
		{"CREATE INDEX i ON t (f(a) OVER ())", false},
		{"CREATE INDEX i ON t (f(a) OVER w)", false},
		{"CREATE INDEX i ON t (f(a) FILTER (WHERE a))", false},
		{"CREATE INDEX i ON t (percentile_cont(0.5) WITHIN GROUP (ORDER BY a))", false},
		{"CREATE INDEX i ON t (json_objectagg(a: b) OVER ())", false},
		{"CREATE INDEX i ON t (f(a) over)", true},
		{"INSERT INTO t VALUES (1) ON CONFLICT (true) DO NOTHING", false},
		{"INSERT INTO t VALUES (1) ON CONFLICT (s.f(a)) DO NOTHING", true},
		{"CREATE TABLE t (a int, EXCLUDE (ROW(a, b) WITH =))", false},
		{"ALTER TABLE t ADD EXCLUDE USING gist (s.f(a) WITH &&)", true},
		{"CREATE TABLE t (a int) PARTITION BY RANGE (1)", false},
		{"CREATE TABLE t (a int) PARTITION BY RANGE (CASE WHEN a THEN 1 END)", false},
		{"CREATE TABLE t (a int) PARTITION BY RANGE (f(a) OVER ())", false},
		{"CREATE TABLE t (a int) PARTITION BY HASH (s.f(a) s.opc)", true},
		{"CREATE TABLE t (a int) PARTITION BY RANGE (f(a) over)", true},
		{"CREATE STATISTICS s ON true, a FROM t", false},
		{"CREATE STATISTICS s ON ROW(a, b), a FROM t", false},
		{"CREATE STATISTICS s ON f(a) FILTER (WHERE a), a FROM t", false},
		{"CREATE STATISTICS s ON a, s.f(a) FROM t", true},
		{"SELECT * FROM f(a) OVER ()", false},
		{"SELECT * FROM f(a) FILTER (WHERE a)", false},
		{"SELECT * FROM f(a) WITHIN GROUP (ORDER BY a)", false},
		{"SELECT * FROM f(a) filter (x)", true},
		{"SELECT * FROM s.f(a) over", true},
		{"SELECT * FROM json_arrayagg(a) FILTER (WHERE a)", false},
		{"SELECT * FROM grouping(a)", false},
		{"SELECT * FROM current_schema()", true},
		{"SELECT * FROM current_schema() OVER ()", false},
		{"SELECT * FROM t, LATERAL collation('a') '1'", false},
		{"SELECT * FROM merge_action()", true},
		{"SELECT * FROM t, LATERAL true", false},
		{"SELECT * FROM t, LATERAL ROW(1)", false},
		{"SELECT * FROM t, LATERAL text 'a'", false},
		{"SELECT * FROM t, LATERAL a.b", false},
		{"SELECT * FROM t, LATERAL coalesce", false},
		{"SELECT * FROM t, LATERAL a.b.c(x)", true},
		{"SELECT * FROM t, LATERAL f(a) filter (x)", true},
		{"SELECT * FROM ROWS FROM (1)", false},
		{"SELECT * FROM ROWS FROM (a)", false},
		{"SELECT * FROM ROWS FROM (f(a) OVER ())", false},
		{"SELECT * FROM ROWS FROM (s.f(a), coalesce(1, 2))", true},
		{"CALL f() OVER ()", false},
		{"CALL f(1) '1'", false},
		{"SELECT current_schema()", true},
		{"SELECT f(a) OVER (), count(*) FILTER (WHERE a), json_arrayagg(a) OVER () FROM t", true},
	})
}
