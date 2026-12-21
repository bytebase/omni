package catalog

import (
	"fmt"
	"testing"
)

// TestObjectAddress holds the generic object commands (COMMENT, DROP,
// ALTER ... OWNER TO, RENAME TO, SET SCHEMA) to finding their object as
// get_object_address and the commands' own lookups do, with the codes
// PostgreSQL 12.22 and 18.7 gave. "" is a statement PostgreSQL took.
func TestObjectAddress(t *testing.T) {
	const setup = "CREATE ROLE r;" +
		"CREATE SCHEMA s;" +
		"CREATE SCHEMA s2;" +
		"CREATE TYPE e AS ENUM ('a');" +
		"CREATE TYPE comp AS (a int);" +
		"CREATE TYPE s.comp AS (b int);" +
		"CREATE TYPE sh;" +
		"CREATE TABLE t (a int);" +
		"CREATE TABLE public.pg_class (zz int);" +
		"CREATE SEQUENCE seq;" +
		"CREATE VIEW v AS SELECT 1 AS a;" +
		"CREATE MATERIALIZED VIEW mv AS SELECT 1 AS a;" +
		"CREATE RULE r AS ON INSERT TO t DO ALSO NOTHING;" +
		"CREATE RULE vr AS ON INSERT TO v DO INSTEAD NOTHING;" +
		"CREATE PROCEDURE q() LANGUAGE sql AS '';" +
		"CREATE PROCEDURE p() LANGUAGE sql AS '';" +
		"CREATE FUNCTION p(int) RETURNS int LANGUAGE sql AS 'SELECT 1';" +
		"CREATE FUNCTION ieq(int, int) RETURNS bool LANGUAGE sql AS 'SELECT false';" +
		"CREATE OPERATOR s.+ (LEFTARG = int, RIGHTARG = int, FUNCTION = ieq);" +
		"CREATE TEXT SEARCH CONFIGURATION tc (COPY = english);" +
		"CREATE FUNCTION vf(text[], oid) RETURNS int LANGUAGE sql AS 'SELECT 1';" +
		"CREATE FUNCTION hf() RETURNS int LANGUAGE sql AS 'SELECT 1';"
	tests := []struct {
		name, sql  string
		pg12, pg18 string
	}{
		// Routines: a built-in one is found, and pinned.
		{"comment on a built-in function", "COMMENT ON FUNCTION pg_catalog.now() IS 'x'", "", ""},
		{"owner of a built-in function", "ALTER FUNCTION now() OWNER TO r", "", ""},
		{"rename of a built-in function", "ALTER FUNCTION pg_catalog.now() RENAME TO now2", "", ""},
		{"set schema of a built-in function", "ALTER FUNCTION pg_catalog.now() SET SCHEMA s", "", ""},
		{"attribute of a built-in function", "ALTER FUNCTION now() STABLE", "", ""},
		{"setting of a built-in function", "ALTER FUNCTION now() SET search_path = public", "", ""},
		{"drop of a built-in function", "DROP FUNCTION now()", CodeDependentObjects, CodeDependentObjects},
		{"every name is looked up before the pin", "DROP FUNCTION now(), nosuch()", CodeUndefinedFunction, CodeUndefinedFunction},
		{"owner of an aggregate as a function", "ALTER FUNCTION sum(int) OWNER TO r", "", ""},
		{"attribute of an aggregate", "ALTER FUNCTION sum(int) STABLE", CodeWrongObjectType, CodeWrongObjectType},
		{"drop of an aggregate as a function", "DROP FUNCTION sum(int)", CodeWrongObjectType, CodeWrongObjectType},
		{"a name of a procedure and a function", "ALTER FUNCTION p OWNER TO r", CodeAmbiguousFunction, ""},
		{"a name of a procedure alone", "ALTER FUNCTION q OWNER TO r", CodeWrongObjectType, CodeUndefinedFunction},

		// Operators, classes and families.
		{"comment on a built-in operator", "COMMENT ON OPERATOR +(int, int) IS 'x'", "", ""},
		{"owner of a built-in operator", "ALTER OPERATOR +(int, int) OWNER TO r", "", ""},
		{"set schema of a built-in operator", "ALTER OPERATOR +(int, int) SET SCHEMA s2", "", ""},
		{"set schema onto an operator", "ALTER OPERATOR s.+(int, int) SET SCHEMA pg_catalog", CodeUniqueViolation, CodeUniqueViolation},
		{"comment on a built-in operator class", "COMMENT ON OPERATOR CLASS int4_ops USING btree IS 'x'", "", ""},
		{"comment on a built-in operator family", "COMMENT ON OPERATOR FAMILY integer_ops USING btree IS 'x'", "", ""},
		{"comment on a class in a missing schema", "COMMENT ON OPERATOR CLASS nosuch.x USING btree IS 'x'", CodeUndefinedSchema, CodeUndefinedSchema},
		{"comment on a class of a missing method", "COMMENT ON OPERATOR CLASS nosuch.x USING nosuch IS 'x'", CodeUndefinedObject, CodeUndefinedObject},

		// Kinds the catalog keeps none of: the schema alone is checked.
		{"comment on a conversion in a missing schema", "COMMENT ON CONVERSION nosuch.c IS 'x'", CodeUndefinedSchema, CodeUndefinedSchema},
		{"comment on a built-in configuration", "COMMENT ON TEXT SEARCH CONFIGURATION pg_catalog.english IS 'x'", "", ""},
		{"drop if exists in a missing schema", "DROP CONVERSION IF EXISTS nosuch.c", "", ""},
		{"drop statistics if exists in a missing schema", "DROP STATISTICS IF EXISTS nosuch.s", "", ""},
		{"drop a dictionary in a missing schema", "DROP TEXT SEARCH DICTIONARY nosuch.d", CodeUndefinedSchema, CodeUndefinedSchema},
		{"owner to a missing role first", "ALTER CONVERSION nosuch.c OWNER TO nosuchrole", CodeUndefinedObject, CodeUndefinedObject},
		{"owner of a conversion in a missing schema", "ALTER CONVERSION nosuch.c OWNER TO r", CodeUndefinedSchema, CodeUndefinedSchema},
		{"set schema of a conversion in a missing schema", "ALTER CONVERSION nosuch.c SET SCHEMA s", CodeUndefinedSchema, CodeUndefinedSchema},
		{"rename of a parser in a missing schema", "ALTER TEXT SEARCH PARSER nosuch.p RENAME TO q", CodeUndefinedSchema, CodeUndefinedSchema},
		{"configuration in a missing schema", "ALTER TEXT SEARCH CONFIGURATION nosuch.c ADD MAPPING FOR word WITH simple", CodeUndefinedObject, CodeUndefinedObject},
		{"dictionary of a mapping in a missing schema", "ALTER TEXT SEARCH CONFIGURATION tc ALTER MAPPING FOR word WITH nosuch.d", CodeUndefinedSchema, CodeUndefinedSchema},
		{"drop mapping if exists of a configuration in a missing schema", "ALTER TEXT SEARCH CONFIGURATION nosuch.c DROP MAPPING IF EXISTS FOR word", CodeUndefinedObject, CodeUndefinedObject},
		{"dictionary in a missing schema", "ALTER TEXT SEARCH DICTIONARY nosuch.d (x = 1)", CodeUndefinedSchema, CodeUndefinedSchema},

		// ALTER TYPE: a shell, a table's row type and an array type.
		{"set schema of a table's row type", "ALTER TYPE t SET SCHEMA s", CodeWrongObjectType, CodeWrongObjectType},
		{"set schema of a row type to its own schema", "ALTER TYPE t SET SCHEMA public", CodeWrongObjectType, CodeWrongObjectType},
		{"set schema of a view's row type", "ALTER TYPE v SET SCHEMA s", CodeWrongObjectType, CodeWrongObjectType},
		{"set schema of a system catalog's row type", "ALTER TYPE pg_catalog.pg_class SET SCHEMA s", CodeWrongObjectType, CodeWrongObjectType},
		{"set schema of an array type", "ALTER TYPE _e SET SCHEMA s", CodeWrongObjectType, CodeWrongObjectType},
		{"set schema of a shell", "ALTER TYPE sh SET SCHEMA s", CodeUndefinedObject, CodeUndefinedObject},
		{"set schema onto a type", "ALTER TYPE comp SET SCHEMA s", CodeDuplicateObject, CodeDuplicateObject},
		{"rename of a built-in type", "ALTER TYPE int4 RENAME TO myint", "", ""},
		{"rename of a shell", "ALTER TYPE sh RENAME TO sh2", CodeUndefinedObject, CodeUndefinedObject},
		{"rename of a system catalog's row type", "ALTER TYPE pg_catalog.pg_class RENAME TO x", CodeWrongObjectType, CodeWrongObjectType},
		{"rename of an array type", "ALTER TYPE _e RENAME TO x", CodeWrongObjectType, CodeWrongObjectType},
		{"rename of a constraint of a shell", "ALTER DOMAIN sh RENAME CONSTRAINT c TO c2", CodeUndefinedObject, CodeUndefinedObject},
		{"owner of a system catalog's row type", "ALTER TYPE pg_catalog.pg_class OWNER TO r", CodeWrongObjectType, CodeWrongObjectType},
		{"owner of an array type", "ALTER TYPE _e OWNER TO r", CodeWrongObjectType, CodeWrongObjectType},

		// COMMENT on relations PostgreSQL defines, columns and rules.
		{"comment on a system catalog", "COMMENT ON TABLE pg_catalog.pg_class IS 'x'", "", ""},
		{"comment on a system catalog as a view", "COMMENT ON VIEW pg_catalog.pg_class IS 'x'", CodeWrongObjectType, CodeWrongObjectType},
		{"comment on a system catalog as an index", "COMMENT ON INDEX pg_catalog.pg_class IS 'x'", CodeWrongObjectType, CodeWrongObjectType},
		{"comment on a system view", "COMMENT ON VIEW pg_catalog.pg_stats IS 'x'", "", ""},
		{"pg_catalog comes first on the search path", "COMMENT ON COLUMN pg_class.relname IS 'x'", "", ""},
		{"a column the system catalog lacks", "COMMENT ON COLUMN pg_class.zz IS 'x'", CodeUndefinedColumn, CodeUndefinedColumn},
		{"comment on a system column", "COMMENT ON COLUMN t.ctid IS 'x'", "", ""},
		{"a view has no system column", "COMMENT ON COLUMN v.ctid IS 'x'", CodeUndefinedColumn, CodeUndefinedColumn},
		{"comment on a column of a sequence", "COMMENT ON COLUMN seq.last_value IS 'x'", CodeWrongObjectType, CodeWrongObjectType},
		{"the column of a sequence comes first", "COMMENT ON COLUMN seq.a IS 'x'", CodeUndefinedColumn, CodeUndefinedColumn},
		{"comment on a column of information_schema", "COMMENT ON COLUMN information_schema.tables.table_name IS 'x'", "", ""},
		{"comment on a view's rule", "COMMENT ON RULE \"_RETURN\" ON v IS 'x'", "", ""},
		{"comment on a materialized view's rule", "COMMENT ON RULE \"_RETURN\" ON mv IS 'x'", "", ""},
		{"a table has no _RETURN rule", "COMMENT ON RULE \"_RETURN\" ON t IS 'x'", CodeUndefinedObject, CodeUndefinedObject},
		{"rename of a view's rule", "ALTER RULE \"_RETURN\" ON v RENAME TO x", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"rename of a rule to its own name", "ALTER RULE r ON t RENAME TO r", CodeDuplicateObject, CodeDuplicateObject},
		{"rename of a table's rule to _RETURN", "ALTER RULE r ON t RENAME TO \"_RETURN\"", "", CodeInvalidObjectDefinition},
		{"rename of a view's rule to _RETURN", "ALTER RULE vr ON v RENAME TO \"_RETURN\"", CodeDuplicateObject, CodeDuplicateObject},
		// PostgreSQL refuses a missing extension (42704), but the catalog
		// takes a comment on one it was not shown created: an SDL names
		// extensions it does not create (TestCommentOnExtension).
		{"comment on an extension not created", "COMMENT ON EXTENSION nosuch IS 'x'", "", ""},
		{"comment on a missing access method", "COMMENT ON ACCESS METHOD nosuch IS 'x'", CodeUndefinedObject, CodeUndefinedObject},
		{"comment on a built-in access method", "COMMENT ON ACCESS METHOD btree IS 'x'", "", ""},
		{"comment on a missing wrapper", "COMMENT ON FOREIGN DATA WRAPPER nosuch IS 'x'", CodeUndefinedObject, CodeUndefinedObject},
		{"comment on a missing server", "COMMENT ON SERVER nosuch IS 'x'", CodeUndefinedObject, CodeUndefinedObject},
		{"comment on a missing role", "COMMENT ON ROLE nosuch IS 'x'", CodeUndefinedObject, CodeUndefinedObject},
		{"comment on a missing tablespace", "COMMENT ON TABLESPACE nosuch IS 'x'", CodeUndefinedObject, CodeUndefinedObject},

		// Routines of a wrapper, and IMPORT FOREIGN SCHEMA's target.
		{"handler in a missing schema", "CREATE FOREIGN DATA WRAPPER w HANDLER nosuch.h", CodeUndefinedSchema, CodeUndefinedSchema},
		{"validator in a missing schema", "CREATE FOREIGN DATA WRAPPER w VALIDATOR nosuch.v", CodeUndefinedSchema, CodeUndefinedSchema},
		{"a validator's result type is not checked", "CREATE FOREIGN DATA WRAPPER w VALIDATOR vf", "", ""},
		{"a handler of another result type", "CREATE FOREIGN DATA WRAPPER w HANDLER hf", CodeWrongObjectType, CodeWrongObjectType},
		{"a validator given twice", "CREATE FOREIGN DATA WRAPPER w VALIDATOR vf VALIDATOR vf", CodeSyntaxError, CodeSyntaxError},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			version Version
			want    string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, r.version), func(t *testing.T) {
				c := NewWithVersion(r.version)
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if r.want == "" {
					if err != nil {
						t.Fatalf("got %v, want no error", err)
					}
					return
				}
				assertCode(t, err, r.want)
			})
		}
	}
}

// TestAlterStatisticsAddress holds ALTER STATISTICS, which PostgreSQL 13
// added, to checking its target before the schema its name gives, as
// PostgreSQL 18.7 does.
func TestAlterStatisticsAddress(t *testing.T) {
	c := NewWithVersion(PG18)
	assertCode(t, execSQLErr(c, "ALTER STATISTICS nosuch.s SET STATISTICS -2"), CodeInvalidParameterValue)
	assertCode(t, execSQLErr(c, "ALTER STATISTICS nosuch.s SET STATISTICS 10"), CodeUndefinedSchema)
	if err := execSQLErr(c, "ALTER STATISTICS IF EXISTS nosuch.s SET STATISTICS 10"); err != nil {
		t.Fatalf("IF EXISTS: %v", err)
	}
}
