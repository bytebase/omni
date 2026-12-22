package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestRowIndirectionXMLCollateChecks holds ROW constructors, (row).*,
// XMLELEMENT's attributes, XMLSERIALIZE and COLLATE in an expression to
// PostgreSQL 12.22's and 18.7's answers, as a query and as a column DEFAULT.
func TestRowIndirectionXMLCollateChecks(t *testing.T) {
	const setup = `CREATE TABLE t (a int, b text, xmlx int, "a:b" int, ":a" int);
CREATE DOMAIN dt AS text;`
	row := func(n int) string { return "ROW(" + strings.Repeat("1, ", n-1) + "1)" }
	tests := []struct {
		name, sql, code, message string
	}{
		// transformRowExpr: at most MaxTupleAttributeNumber entries.
		{"ROW of 1665 entries", "SELECT " + row(1665), CodeTooManyColumns, "ROW expressions can have at most 1664 entries"},
		{"ROW of 1665 entries in DEFAULT", "CREATE TABLE x (c int DEFAULT (" + row(1665) + "))", CodeTooManyColumns, ""},
		{"ROW of 1664 entries", "SELECT (" + row(1664) + ") IS NULL", "", ""},
		// transformIndirection refuses (row).* that no target list or row
		// expands.
		{"row expanded in a target list", "SELECT (ROW(1, 2)).*", "", ""},
		{"table row expanded in a target list", "SELECT (t).* FROM t", "", ""},
		{"row expanded in a row", "SELECT ROW((ROW(1, 2)).*)", "", ""},
		{"row expanded in a call", "SELECT row_to_json((ROW(1, 2)).*)", CodeFeatureNotSupported, `row expansion via "*" is not supported here`},
		{"row expanded in DEFAULT", "CREATE TABLE x (c int DEFAULT ((ROW(1, 2)).*))", CodeFeatureNotSupported, ""},
		{"field of an expanded row", "SELECT ((ROW(1, 2)).*).f1", CodeFeatureNotSupported, ""},
		{"row expanded in VALUES", "SELECT * FROM t, LATERAL (VALUES ((t).*)) v", "", ""},
		// transformXmlExpr: XMLELEMENT's attribute names, as XML names.
		{"XML attribute named twice", "SELECT XMLELEMENT(NAME a, XMLATTRIBUTES(1 AS b, 2 AS b))", CodeSyntaxError, `XML attribute name "b" appears more than once`},
		{"XML attribute of a column and a name", "SELECT XMLELEMENT(NAME e, XMLATTRIBUTES(a, 1 AS a)) FROM t", CodeSyntaxError, ""},
		{"XML attribute of a column twice", "SELECT XMLELEMENT(NAME e, XMLATTRIBUTES(a, t.a)) FROM t", CodeSyntaxError, ""},
		{"XML attribute in DEFAULT", "CREATE TABLE x (c xml DEFAULT (XMLELEMENT(NAME a, XMLATTRIBUTES(1 AS b, 2 AS b))))", CodeSyntaxError, ""},
		{"XML attribute of a column escaped for xml", "SELECT XMLELEMENT(NAME e, XMLATTRIBUTES(xmlx, 1 AS xmlx)) FROM t", "", ""},
		{"XML attribute of a column escaped for a colon", `SELECT XMLELEMENT(NAME e, XMLATTRIBUTES("a:b", 1 AS "a:b")) FROM t`, "", ""},
		{"XML attribute of a leading colon", `SELECT XMLELEMENT(NAME e, XMLATTRIBUTES(":a", 1 AS ":a")) FROM t`, CodeSyntaxError, ""},
		{"XML attributes differing in case", `SELECT XMLELEMENT(NAME e, XMLATTRIBUTES(1 AS "B", 2 AS b))`, "", ""},
		{"XMLFOREST of a column twice", "SELECT XMLFOREST(a, a) FROM t", "", ""},
		// transformXmlSerialize.
		{"XMLSERIALIZE as integer", "SELECT XMLSERIALIZE(DOCUMENT '<a/>' AS integer)", CodeCannotCoerce, "cannot cast XMLSERIALIZE result to integer"},
		{"XMLSERIALIZE as integer in DEFAULT", "CREATE TABLE x (c integer DEFAULT (XMLSERIALIZE(DOCUMENT '<a/>' AS integer)))", CodeCannotCoerce, ""},
		{"XMLSERIALIZE as xml", "SELECT XMLSERIALIZE(DOCUMENT '<a/>' AS xml)", CodeCannotCoerce, ""},
		{"XMLSERIALIZE as varchar", "SELECT XMLSERIALIZE(DOCUMENT '<a/>' AS varchar(5))", "", ""},
		{"XMLSERIALIZE as name", "SELECT XMLSERIALIZE(DOCUMENT '<a/>' AS name)", "", ""},
		{"XMLSERIALIZE as character", "SELECT XMLSERIALIZE(DOCUMENT '<a/>' AS character(3))", "", ""},
		{"XMLSERIALIZE as a domain over text", "SELECT XMLSERIALIZE(DOCUMENT '<a/>' AS dt)", "", ""},
		{"XMLSERIALIZE of an integer", "SELECT XMLSERIALIZE(CONTENT 1 AS text)", CodeDatatypeMismatch, "argument of XMLSERIALIZE must be type xml, not type integer"},
		{"XMLSERIALIZE of text", "SELECT XMLSERIALIZE(CONTENT 'x'::text AS text)", CodeDatatypeMismatch, ""},
		{"XMLSERIALIZE of a set", "SELECT XMLSERIALIZE(CONTENT unnest(ARRAY['<a/>'::xml]) AS text)", CodeDatatypeMismatch, "argument of XMLSERIALIZE must not return a set"},
		// transformCollateClause: LookupCollation, after the type's check.
		{"missing collation", "SELECT 'x' COLLATE no_such_collation", CodeUndefinedObject, ""},
		{"missing collation in DEFAULT", "CREATE TABLE x (c text DEFAULT ('x' COLLATE no_such_collation))", CodeUndefinedObject, ""},
		{"missing collation of an integer", "SELECT 1 COLLATE no_such_collation", CodeDatatypeMismatch, "collations are not supported by type integer"},
		{"built-in collations", `SELECT 'x' COLLATE "C", 'x' COLLATE pg_catalog."POSIX", 'x' COLLATE "en-x-icu"`, "", ""},
		{"collation of a missing schema", `SELECT 'x' COLLATE nosuchschema."C"`, CodeUndefinedSchema, ""},
		{"built-in collation in another schema", `SELECT 'x' COLLATE public."C"`, CodeUndefinedObject, ""},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, setup)
				err := runStatements(t, c, tt.sql)
				if tt.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.code)
				if e, ok := err.(*Error); tt.message != "" && ok && e.Message != tt.message {
					t.Fatalf("message: got %q, want %q", e.Message, tt.message)
				}
			})
		}
	}
}
