package catalog

import (
	"fmt"
	"strings"
	"testing"
)

func TestCreateAccessMethod(t *testing.T) {
	c := New()

	// Built-in AMs should already exist.
	if am := c.LookupAccessMethod("btree"); am == nil {
		t.Fatal("expected btree to exist")
	}
	if am := c.LookupAccessMethod("hash"); am == nil {
		t.Fatal("expected hash to exist")
	}
	if am := c.LookupAccessMethod("gist"); am == nil {
		t.Fatal("expected gist to exist")
	}

	// Create a custom access method.
	execSQL(t, c, `CREATE FUNCTION my_handler(internal) RETURNS index_am_handler AS 'my_handler' LANGUAGE C;`)
	execSQL(t, c, `CREATE ACCESS METHOD myam TYPE INDEX HANDLER my_handler;`)

	am := c.LookupAccessMethod("myam")
	if am == nil {
		t.Fatal("expected myam to exist")
	}
	if am.Type != 'i' {
		t.Errorf("access method type: got %c, want 'i'", am.Type)
	}
}

func TestCreateAccessMethod_Duplicate(t *testing.T) {
	c := New()
	execSQL(t, c, `CREATE FUNCTION h(internal) RETURNS index_am_handler AS 'h' LANGUAGE C;`)
	execSQL(t, c, `CREATE ACCESS METHOD dup_am TYPE INDEX HANDLER h;`)

	err := execSQLErr(c, `CREATE ACCESS METHOD dup_am TYPE INDEX HANDLER h;`)
	if err == nil {
		t.Fatal("expected error for duplicate access method")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCreateOpFamily(t *testing.T) {
	c := New()

	execSQL(t, c, `CREATE OPERATOR FAMILY my_fam USING btree;`)

	var found bool
	for _, fam := range c.opFamilies {
		if fam.Name == "my_fam" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected my_fam operator family to exist")
	}
}

func TestDefineOpClass_Default(t *testing.T) {
	c := New()

	// Create type + comparison functions + operators for the opclass.
	execSQL(t, c, `CREATE TYPE mytype;`)
	execSQL(t, c, `CREATE FUNCTION mytypein(cstring) RETURNS mytype AS 'mytypein' LANGUAGE C STRICT IMMUTABLE;`)
	execSQL(t, c, `CREATE FUNCTION mytypeout(mytype) RETURNS cstring AS 'mytypeout' LANGUAGE C STRICT IMMUTABLE;`)
	execSQL(t, c, `CREATE TYPE mytype (INPUT = mytypein, OUTPUT = mytypeout, LIKE = text);`)
	execSQL(t, c, `CREATE FUNCTION mytype_cmp(mytype, mytype) RETURNS integer AS 'mytype_cmp' LANGUAGE C IMMUTABLE STRICT;`)
	execSQL(t, c, `CREATE FUNCTION mytype_eq(mytype, mytype) RETURNS boolean AS 'mytype_eq' LANGUAGE C IMMUTABLE STRICT;`)
	execSQL(t, c, `CREATE OPERATOR = (LEFTARG = mytype, RIGHTARG = mytype, PROCEDURE = mytype_eq);`)

	execSQL(t, c, `CREATE OPERATOR CLASS mytype_ops DEFAULT FOR TYPE mytype USING btree AS
		OPERATOR 1 =,
		FUNCTION 1 mytype_cmp(mytype, mytype);`)

	mytypeOID := lookupTypeOID(t, c, "mytype")
	btreeAM := c.LookupAccessMethod("btree")
	if btreeAM == nil {
		t.Fatal("expected btree AM to exist")
	}

	opc := c.opClassByKey[opClassKey{amOID: btreeAM.OID, typeOID: mytypeOID}]
	if opc == nil {
		t.Fatal("expected default opclass for (btree, mytype)")
	}
	if opc.Name != "mytype_ops" {
		t.Errorf("opclass name: got %q, want %q", opc.Name, "mytype_ops")
	}
	if !opc.IsDefault {
		t.Error("expected opclass to be default")
	}
}

func TestDefineOpClass_CustomAM(t *testing.T) {
	c := New()

	execSQL(t, c, `CREATE FUNCTION my_handler(internal) RETURNS index_am_handler AS 'my_handler' LANGUAGE C;`)
	execSQL(t, c, `CREATE ACCESS METHOD custom_am TYPE INDEX HANDLER my_handler;`)

	execSQL(t, c, `CREATE TYPE mytype;`)
	execSQL(t, c, `CREATE FUNCTION mytypein(cstring) RETURNS mytype AS 'mytypein' LANGUAGE C STRICT IMMUTABLE;`)
	execSQL(t, c, `CREATE FUNCTION mytypeout(mytype) RETURNS cstring AS 'mytypeout' LANGUAGE C STRICT IMMUTABLE;`)
	execSQL(t, c, `CREATE TYPE mytype (INPUT = mytypein, OUTPUT = mytypeout, LIKE = text);`)
	execSQL(t, c, `CREATE FUNCTION mytype_eq(mytype, mytype) RETURNS boolean AS 'mytype_eq' LANGUAGE C IMMUTABLE STRICT;`)
	execSQL(t, c, `CREATE OPERATOR = (LEFTARG = mytype, RIGHTARG = mytype, PROCEDURE = mytype_eq);`)

	execSQL(t, c, `CREATE OPERATOR CLASS mytype_ops DEFAULT FOR TYPE mytype USING custom_am AS
		OPERATOR 1 =;`)

	// Verify it was registered.
	var found bool
	for _, opc := range c.opClasses {
		if opc.Name == "mytype_ops" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected mytype_ops opclass under custom_am")
	}
}

func TestDefineIndex_CustomAM(t *testing.T) {
	c := New()

	execSQL(t, c, `CREATE FUNCTION my_handler(internal) RETURNS index_am_handler AS 'my_handler' LANGUAGE C;`)
	execSQL(t, c, `CREATE ACCESS METHOD custom_am TYPE INDEX HANDLER my_handler;`)
	// PostgreSQL needs a default operator class to index a column without one.
	execSQL(t, c, `CREATE OPERATOR CLASS int4_custom_ops DEFAULT FOR TYPE integer USING custom_am AS OPERATOR 1 <;`)
	execSQL(t, c, `CREATE TABLE t (id integer);`)
	execSQL(t, c, `CREATE INDEX t_idx ON t USING custom_am (id);`)

	// Verify the index uses the custom AM.
	rel := c.GetRelation("", "t")
	if rel == nil {
		t.Fatal("expected table t")
	}
	idxs := c.IndexesOf(rel.OID)
	if len(idxs) == 0 {
		t.Fatal("expected at least one index on t")
	}
	if idxs[0].AccessMethod != "custom_am" {
		t.Errorf("index AM: got %q, want %q", idxs[0].AccessMethod, "custom_am")
	}
}

func TestDefineIndex_UnknownAM(t *testing.T) {
	c := New()

	execSQL(t, c, `CREATE TABLE t (id integer);`)
	err := execSQLErr(c, `CREATE INDEX t_idx ON t USING nonexistent_am (id);`)
	if err == nil {
		t.Fatal("expected error for unknown access method")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("unexpected error: %v", err)
	}
}

// TestOpFamilyMembers holds CREATE OPERATOR CLASS and ALTER OPERATOR FAMILY
// to what PostgreSQL 12.22 and 18.7 answered for each statement in turn,
// "" for success: the numbers and signatures an access method allows, which
// members a class needs, and what dropping a member, an operator or a
// function does then.
func TestOpFamilyMembers(t *testing.T) {
	runVersionSteps(t, []versionStepTest{
		{
			// 18 checks the support functions of a method that orders by
			// what its handler answers, and says "ordering".
			name: "a btree comparison function of three arguments",
			steps: []versionStep{
				{sql: "CREATE FUNCTION op.f3(integer, integer, integer) RETURNS integer LANGUAGE sql AS 'SELECT 1';"},
				{
					sql:  "CREATE OPERATOR CLASS op.c FOR TYPE integer USING btree AS FUNCTION 1 op.f3(integer, integer, integer);",
					pg12: CodeInvalidObjectDefinition, pg18: CodeInvalidObjectDefinition,
					msg12: "btree comparison functions must have two arguments",
					msg18: "ordering comparison functions must have two arguments",
				},
			},
		},
		{
			name: "gist support function 12, which 18 added",
			steps: []versionStep{{
				sql:   "CREATE OPERATOR CLASS op.c FOR TYPE integer USING gist AS FUNCTION 12 int4pl(integer, integer);",
				pg12:  CodeInvalidObjectDefinition,
				msg12: "invalid function number 12, must be between 1 and 9",
			}},
		},
		{
			// From 14 btree binds a member of one type to the family's
			// class of that type, and leaves a cross-type one loose.
			name: "btree members added to a family with a class",
			steps: []versionStep{
				{sql: "CREATE OPERATOR FAMILY op.f USING btree;"},
				{sql: "CREATE OPERATOR CLASS op.c FOR TYPE integer USING btree FAMILY op.f AS OPERATOR 1 <;"},
				{sql: "ALTER OPERATOR FAMILY op.f USING btree ADD OPERATOR 2 <= (integer, integer), FUNCTION 1 btint4cmp(integer, integer), OPERATOR 1 < (integer, bigint);"},
				{
					sql: "ALTER OPERATOR FAMILY op.f USING btree DROP OPERATOR 2 (integer, integer);", pg18: CodeDependentObjects,
					msg18: "cannot drop operator 2 (integer, integer) of operator family op.f for access method btree: <=(integer,integer) because operator class op.c for access method btree requires it",
				},
				{sql: "ALTER OPERATOR FAMILY op.f USING btree DROP FUNCTION 1 (integer, integer);", pg18: CodeDependentObjects},
				{sql: "ALTER OPERATOR FAMILY op.f USING btree DROP OPERATOR 1 (integer, bigint);"},
			},
		},
		{
			name: "a member a class needs",
			steps: []versionStep{
				{sql: "CREATE OPERATOR CLASS op.c FOR TYPE integer USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(integer, integer);"},
				{sql: "ALTER OPERATOR FAMILY op.c USING btree DROP OPERATOR 1 (integer, integer);", pg12: CodeDependentObjects, pg18: CodeDependentObjects},
				{sql: "ALTER OPERATOR FAMILY op.c USING btree DROP OPERATOR 2 (integer, integer);", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
				{sql: "ALTER OPERATOR FAMILY op.c USING btree ADD OPERATOR 1 < (integer, integer);", pg12: CodeDuplicateObject, pg18: CodeDuplicateObject},
			},
		},
		{
			name: "a class whose member its family holds",
			steps: []versionStep{
				{sql: "CREATE OPERATOR FAMILY op.f USING btree;"},
				{sql: "ALTER OPERATOR FAMILY op.f USING btree ADD OPERATOR 1 < (integer, integer);"},
				{sql: "CREATE OPERATOR CLASS op.c FOR TYPE integer USING btree FAMILY op.f AS OPERATOR 1 <;", pg12: CodeUniqueViolation, pg18: CodeUniqueViolation},
			},
		},
		{
			name: "a default class for a type pg_catalog has one for",
			steps: []versionStep{{
				sql:  "CREATE OPERATOR CLASS op.c DEFAULT FOR TYPE integer USING btree AS OPERATOR 1 <;",
				pg12: CodeDuplicateObject, pg18: CodeDuplicateObject,
			}},
		},
		{
			// pg_catalog's hash class for record came in 14.
			name: "a default hash class for record",
			steps: []versionStep{{
				sql:  "CREATE OPERATOR CLASS op.rh DEFAULT FOR TYPE record USING hash AS OPERATOR 1 = (record, record);",
				pg18: CodeDuplicateObject,
			}},
		},
		{
			name: "a function a class needs",
			steps: []versionStep{
				{sql: "CREATE FUNCTION op.cmp(integer, integer) RETURNS integer LANGUAGE sql AS 'SELECT 0';"},
				{sql: "CREATE OPERATOR CLASS op.c FOR TYPE integer USING btree AS OPERATOR 1 <, FUNCTION 1 op.cmp(integer, integer);"},
				{sql: "DROP FUNCTION op.cmp(integer, integer);", pg12: CodeDependentObjects, pg18: CodeDependentObjects},
				{sql: "DROP FUNCTION op.cmp(integer, integer) CASCADE;"},
				{sql: "DROP OPERATOR CLASS op.c USING btree;", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
			},
		},
		{
			name: "a loose function",
			steps: []versionStep{
				{sql: "CREATE FUNCTION op.cmp(integer, bigint) RETURNS integer LANGUAGE sql AS 'SELECT 0';"},
				{sql: "CREATE OPERATOR FAMILY op.f USING btree;"},
				{sql: "ALTER OPERATOR FAMILY op.f USING btree ADD FUNCTION 1 op.cmp(integer, bigint);"},
				{sql: "DROP FUNCTION op.cmp(integer, bigint);"},
				{sql: "ALTER OPERATOR FAMILY op.f USING btree DROP FUNCTION 1 (integer, bigint);", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
			},
		},
		{
			// From 14 gist binds its required support functions to the
			// family they are added to, and leaves operators loose.
			name: "a gist support function added to a family",
			steps: []versionStep{
				{sql: "CREATE FUNCTION op.cons(internal, integer, smallint, oid, internal) RETURNS boolean LANGUAGE internal AS 'gist_box_consistent';"},
				{sql: "CREATE OPERATOR FAMILY op.f USING gist;"},
				{sql: "ALTER OPERATOR FAMILY op.f USING gist ADD FUNCTION 1 (integer, integer) op.cons(internal, integer, smallint, oid, internal);"},
				{sql: "ALTER OPERATOR FAMILY op.f USING gist DROP FUNCTION 1 (integer, integer);", pg18: CodeDependentObjects},
				{sql: "DROP FUNCTION op.cons(internal, integer, smallint, oid, internal);", pg18: CodeDependentObjects},
				{sql: "DROP FUNCTION op.cons(internal, integer, smallint, oid, internal) CASCADE;", pg12: CodeUndefinedFunction},
				{sql: "ALTER OPERATOR FAMILY op.f USING gist ADD FUNCTION 1 (integer, integer) gist_box_consistent(internal, box, smallint, oid, internal);", pg18: CodeUndefinedObject},
			},
		},
		{
			name: "a gist class's operator",
			steps: []versionStep{
				{sql: "CREATE OPERATOR op.&&& (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq);"},
				{sql: "CREATE OPERATOR CLASS op.c FOR TYPE integer USING gist AS OPERATOR 1 op.&&&, FUNCTION 1 gist_box_consistent(internal, box, smallint, oid, internal);"},
				{sql: "ALTER OPERATOR FAMILY op.c USING gist DROP OPERATOR 1 (integer, integer);", pg12: CodeDependentObjects},
				{sql: "DROP OPERATOR op.&&& (integer, integer);", pg12: CodeDependentObjects},
				{sql: "DROP OPERATOR CLASS op.c USING gist;"},
			},
		},
		{
			name: "a member of a family of pg_catalog's",
			steps: []versionStep{
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (integer, integer);", pg12: CodeDependentObjects, pg18: CodeDependentObjects},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (integer, bigint);", pg12: CodeDependentObjects, pg18: CodeDependentObjects},
			},
		},
		{
			name: "a member a statement added to a family of pg_catalog's",
			steps: []versionStep{
				{sql: "CREATE FUNCTION lt_i4n(int4, numeric) RETURNS bool LANGUAGE sql IMMUTABLE AS 'SELECT $1 < $2';"},
				{sql: "CREATE OPERATOR < (LEFTARG = int4, RIGHTARG = numeric, FUNCTION = lt_i4n);"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree ADD OPERATOR 1 < (int4, numeric);"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree ADD OPERATOR 1 < (int4, numeric);", pg12: CodeDuplicateObject, pg18: CodeDuplicateObject},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (int4, numeric);"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (int4, numeric);", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree ADD OPERATOR 1 < (int4, numeric);"},
				{sql: "DROP OPERATOR < (int4, numeric);"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (int4, numeric);", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
				{sql: "CREATE TYPE e AS ENUM ('x');"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (int4, e);", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
				{sql: "CREATE FUNCTION cmp_i4n(int4, numeric) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 0';"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree ADD FUNCTION 1 (int4, numeric) cmp_i4n(int4, numeric);"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP FUNCTION 1 (int4, numeric);"},
				{sql: "ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (int4, int4);", pg12: CodeDependentObjects, pg18: CodeDependentObjects},
				// A required support function added to a family of
				// pg_catalog's drops even where amadjustmembers makes it
				// the family's: the family is pinned, and
				// recordDependencyOn records no dependency on it.
				{sql: "ALTER OPERATOR FAMILY box_ops USING gist ADD FUNCTION 1 (integer, integer) gist_box_consistent(internal, box, smallint, oid, internal);"},
				{sql: "ALTER OPERATOR FAMILY box_ops USING gist DROP FUNCTION 1 (integer, integer);"},
			},
		},
	})
}

// versionStep is a statement and what PostgreSQL 12 and 18 answered it.
type versionStep struct {
	sql        string
	pg12, pg18 string // the error code, or "" for success
	msg12      string // a part of 12's message, when it differs from 18's
	msg18      string
}

// versionStepTest is a run of statements in a fresh catalog with schema op.
type versionStepTest struct {
	name  string
	steps []versionStep
}

// runVersionSteps runs each test's statements in turn on 12 and on 18, and
// holds each to the answer PostgreSQL gave.
func runVersionSteps(t *testing.T, tests []versionStepTest) {
	t.Helper()
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, "CREATE SCHEMA op;")
				for _, s := range tt.steps {
					code, msg := s.pg18, s.msg18
					if v == PG12 {
						code, msg = s.pg12, s.msg12
					}
					err := execSQLErr(c, s.sql)
					if code == "" {
						if err != nil {
							t.Fatalf("%s: %v", s.sql, err)
						}
						continue
					}
					assertCode(t, err, code)
					if msg != "" && (err == nil || !strings.Contains(err.Error(), msg)) {
						t.Errorf("%s: got %v, want a message with %q", s.sql, err, msg)
					}
				}
			})
		}
	}
}

// TestExclusionOperatorLeftFamily holds an exclusion constraint to the
// operators its class's family holds, as PostgreSQL 18.7 does: from 14 a
// gist class's operator is loose in the family and goes with its
// operator, so the operator made again is no member.
func TestExclusionOperatorLeftFamily(t *testing.T) {
	c := NewWithVersion(PG18)
	execSQL(t, c, `CREATE SCHEMA op;
		CREATE OPERATOR op.&&& (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq, COMMUTATOR = OPERATOR(op.&&&));
		CREATE OPERATOR CLASS op.c FOR TYPE integer USING gist AS OPERATOR 1 op.&&&, FUNCTION 1 gist_box_consistent(internal, box, smallint, oid, internal);
		CREATE TABLE op.t (a integer);
		DROP OPERATOR op.&&& (integer, integer);
		CREATE OPERATOR op.&&& (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4eq, COMMUTATOR = OPERATOR(op.&&&));`)
	err := execSQLErr(c, "ALTER TABLE op.t ADD EXCLUDE USING gist (a op.c WITH OPERATOR(op.&&&));")
	assertCode(t, err, CodeWrongObjectType)
	if want := `operator op.&&&(integer,integer) is not a member of operator family "c"`; err != nil && !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want %q", err, want)
	}
}

// TestDropOperatorObjects holds DROP OPERATOR, OPERATOR CLASS and OPERATOR
// FAMILY to what PostgreSQL 12.22 and 18.7 answered: pg_catalog's objects
// are pinned, a family takes its classes with it unless something depends
// on one, and every name is looked up before anything is dropped.
func TestDropOperatorObjects(t *testing.T) {
	runVersionSteps(t, []versionStepTest{
		{
			name: "a postfix operator with IF EXISTS",
			steps: []versionStep{
				{sql: "DROP OPERATOR IF EXISTS op.=#= (integer, NONE);"},
				{sql: "DROP OPERATOR op.=#= (integer, NONE);", pg12: CodeUndefinedFunction, pg18: CodeSyntaxError},
			},
		},
		{
			name: "an operator of pg_catalog's",
			steps: []versionStep{
				{sql: "DROP OPERATOR pg_catalog.+ (integer, integer), op.+ (integer, integer);", pg12: CodeUndefinedFunction, pg18: CodeUndefinedFunction},
				{
					sql: "DROP OPERATOR pg_catalog.+ (integer, integer);", pg12: CodeDependentObjects, pg18: CodeDependentObjects,
					msg18: "cannot drop operator +(integer,integer) because it is required by the database system",
				},
			},
		},
		{
			name: "a family that does not exist",
			steps: []versionStep{
				{sql: "DROP OPERATOR FAMILY IF EXISTS op.x USING no_such_am;", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
				{sql: "DROP OPERATOR CLASS IF EXISTS op.x USING no_such_am;", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
				{sql: "DROP OPERATOR FAMILY IF EXISTS op.x USING btree;"},
				{sql: "DROP OPERATOR FAMILY IF EXISTS nosuch.x USING btree;"},
				{sql: "DROP OPERATOR FAMILY nosuch.x USING btree;", pg12: CodeUndefinedSchema, pg18: CodeUndefinedSchema},
				{sql: "DROP OPERATOR FAMILY op.x USING heap;", pg12: CodeObjectNotInPrerequisiteState, pg18: CodeObjectNotInPrerequisiteState},
			},
		},
		{
			name: "a family whose class an index uses",
			steps: []versionStep{
				{sql: "CREATE OPERATOR CLASS op.c FOR TYPE integer USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(integer, integer);"},
				{sql: "CREATE TABLE op.t (a integer);"},
				{sql: "CREATE INDEX t_a_idx ON op.t (a op.c);"},
				{sql: "DROP OPERATOR FAMILY op.c USING btree;", pg12: CodeDependentObjects, pg18: CodeDependentObjects},
				{sql: "DROP INDEX op.t_a_idx;"},
				{sql: "DROP OPERATOR FAMILY op.c USING btree;"},
				{sql: "DROP OPERATOR CLASS op.c USING btree;", pg12: CodeUndefinedObject, pg18: CodeUndefinedObject},
			},
		},
		{
			// pg_catalog comes first on the search path.
			name: "a class of pg_catalog's named without its schema",
			steps: []versionStep{
				{sql: "CREATE OPERATOR CLASS public.int4_ops FOR TYPE integer USING btree AS OPERATOR 1 <;"},
				{sql: "DROP OPERATOR CLASS int4_ops USING btree;", pg12: CodeDependentObjects, pg18: CodeDependentObjects},
				{sql: "DROP OPERATOR CLASS public.int4_ops USING btree;"},
			},
		},
		{
			name: "xid8's class and family, which 13 added",
			steps: []versionStep{
				{sql: "DROP OPERATOR CLASS xid8_ops USING btree;", pg12: CodeUndefinedObject, pg18: CodeDependentObjects},
				{sql: "DROP OPERATOR FAMILY xid8_ops USING btree;", pg12: CodeUndefinedObject, pg18: CodeDependentObjects},
			},
		},
	})
}

// TestSnapshotDropsBuiltinFamilyMember checks that a snapshot, which holds
// none of an operator family's members, takes ALTER OPERATOR FAMILY ... DROP
// of a member of a family of pg_catalog's: the server's statements may have
// added it, and PostgreSQL pins only initdb's.
func TestSnapshotDropsBuiltinFamilyMember(t *testing.T) {
	c, _ := loadSnapshot(t, false)
	for _, sql := range []string{
		"ALTER OPERATOR FAMILY integer_ops USING btree DROP OPERATOR 1 (int4, numeric)",
		"ALTER OPERATOR FAMILY pg_catalog.integer_ops USING btree DROP FUNCTION 1 (int4, numeric)",
	} {
		results, err := c.Exec(sql, nil)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		if err := results[0].Error; err != nil {
			t.Errorf("%s: %v, want success", sql, err)
		}
	}
}
