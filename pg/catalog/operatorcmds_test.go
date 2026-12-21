package catalog

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// operatorLinks lists the operators of schema op in OID order, a shell
// before the operator whose link made it, as PostgreSQL's pg_operator
// reads: name, whether it has a function (false for a shell), its
// commutator's name and its negator's.
func operatorLinks(c *Catalog) string {
	ns := c.schemaByName["op"].OID
	var oids []uint32
	for oid := range c.operByOID {
		if oid >= FirstNormalObjectId && c.operatorSchemas[oid] == ns {
			oids = append(oids, oid)
		}
	}
	slices.Sort(oids)
	name := func(oid uint32) string {
		if op := c.operByOID[oid]; op != nil {
			return op.Name
		}
		return ""
	}
	var lines []string
	for _, oid := range oids {
		op := c.operByOID[oid]
		lines = append(lines, fmt.Sprintf("%s|%t|%s|%s", op.Name, op.Code != 0, name(op.Com), name(op.Negate)))
	}
	return strings.Join(lines, "\n")
}

// TestOperatorShells holds CREATE OPERATOR to what PostgreSQL 12 and 18 do
// with the commutator and negator an operator names, as probed on 12.22 and
// 18.7: one that does not exist is made a shell, a later CREATE OPERATOR
// fills it in, and the links run both ways.
func TestOperatorShells(t *testing.T) {
	tests := []struct {
		name       string
		sql        string
		pg12, pg18 string // operatorLinks after sql, or the error code
	}{
		{
			name: "a commutator that does not exist is made a shell",
			sql:  "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt, COMMUTATOR = OPERATOR(op.>%>));",
			pg12: ">%>|false|<%<|\n<%<|true|>%>|",
			pg18: ">%>|false|<%<|\n<%<|true|>%>|",
		},
		{
			// 12 fills the shell's links in afresh; from 14 they are kept.
			name: "filling a shell",
			sql: "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt, COMMUTATOR = OPERATOR(op.>%>));" +
				"CREATE OPERATOR op.>%> (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4gt, NEGATOR = OPERATOR(op.<=%));",
			pg12: ">%>|true||<=%\n<%<|true|>%>|\n<=%|false||>%>",
			pg18: ">%>|true|<%<|<=%\n<%<|true|>%>|\n<=%|false||>%>",
		},
		{
			name: "one shell as both commutator and negator",
			sql:  "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt, COMMUTATOR = OPERATOR(op.>%>), NEGATOR = OPERATOR(op.>%>));",
			pg12: ">%>|false|<%<|<%<\n<%<|true|>%>|>%>",
			pg18: ">%>|false|<%<|<%<\n<%<|true|>%>|>%>",
		},
		{
			name: "a self-commutator",
			sql:  "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt, COMMUTATOR = OPERATOR(op.<%<));",
			pg12: "<%<|true|<%<|",
			pg18: "<%<|true|<%<|",
		},
		{
			name: "a commutator another operator holds",
			sql: "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt, COMMUTATOR = OPERATOR(op.>%>));" +
				"CREATE OPERATOR op.<=% (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4le, COMMUTATOR = OPERATOR(op.>%>));",
			pg12: ">%>|false|<%<|\n<%<|true|>%>|\n<=%|true|>%>|",
			pg18: CodeInvalidFunctionDefinition,
		},
		{
			name: "a shell that is its own negator",
			sql: "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt, COMMUTATOR = OPERATOR(op.>%>));" +
				"CREATE OPERATOR op.>%> (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4gt, NEGATOR = OPERATOR(op.>%>));",
			pg12: ">%>|true||>%>\n<%<|true|>%>|",
			pg18: CodeInvalidFunctionDefinition,
		},
		{
			name: "a postfix operator",
			sql:  "CREATE OPERATOR op.!% (LEFTARG = bigint, FUNCTION = int8um);",
			pg12: "!%|true||",
			pg18: CodeInvalidFunctionDefinition,
		},
		{
			name: "a procedure as the function",
			sql: "CREATE PROCEDURE op.p(integer) LANGUAGE sql AS '';" +
				"CREATE OPERATOR op.#%# (RIGHTARG = integer, FUNCTION = op.p);",
			pg12: "#%#|true||",
			pg18: CodeUndefinedFunction,
		},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			version Version
			want    string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, r.version), func(t *testing.T) {
				c := NewWithVersion(r.version)
				execSQL(t, c, "CREATE SCHEMA op;")
				err := execSQLErr(c, tt.sql)
				if !strings.Contains(r.want, "|") {
					assertCode(t, err, r.want)
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if got := operatorLinks(c); got != r.want {
					t.Errorf("operators:\n%s\nwant:\n%s", got, r.want)
				}
			})
		}
	}
}

// TestOperatorShellRefused holds a refused CREATE OPERATOR to leaving no
// shell, and an expression to refusing a shell it resolves to, as
// PostgreSQL 12.22 and 18.7 do.
func TestOperatorShellRefused(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			c := NewWithVersion(v)
			execSQL(t, c, "CREATE SCHEMA op;")
			// int4um does not return boolean, so it may have no negator.
			assertCode(t, execSQLErr(c, "CREATE OPERATOR op.### (RIGHTARG = integer, FUNCTION = int4um, NEGATOR = OPERATOR(op.!##));"),
				CodeInvalidFunctionDefinition)
			if got := operatorLinks(c); got != "" {
				t.Errorf("operators after a refused CREATE OPERATOR:\n%s", got)
			}

			execSQL(t, c, "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt, COMMUTATOR = OPERATOR(op.>%>));")
			err := execSQLErr(c, "CREATE VIEW v AS SELECT 1 OPERATOR(op.>%>) 2;")
			assertCode(t, err, CodeUndefinedFunction)
			if want := "operator is only a shell: integer op.>%> integer"; err.(*Error).Message != want {
				t.Errorf("message: got %q, want %q", err.(*Error).Message, want)
			}
		})
	}
}

// TestAlterOperatorLinks holds ALTER OPERATOR ... SET to what PostgreSQL
// 12.22 and 18.7 do with a commutator, a negator and MERGES: 12 refuses to
// change them, 18 sets them and links the other operators back.
func TestAlterOperatorLinks(t *testing.T) {
	const setup = "CREATE OPERATOR op.<%< (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4lt);" +
		"CREATE OPERATOR op.>%> (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4gt);" +
		"CREATE OPERATOR op.>=% (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4ge);"
	const alter = "ALTER OPERATOR op.<%<(integer, integer) SET (COMMUTATOR = OPERATOR(op.>%>), NEGATOR = OPERATOR(op.>=%), MERGES = true, HASHES = false);"

	c := NewWithVersion(PG12)
	execSQL(t, c, "CREATE SCHEMA op;"+setup)
	assertCode(t, execSQLErr(c, alter), CodeSyntaxError)

	c = NewWithVersion(PG18)
	execSQL(t, c, "CREATE SCHEMA op;"+setup)
	execSQL(t, c, alter)
	if got, want := operatorLinks(c), "<%<|true|>%>|>=%\n>%>|true|<%<|\n>=%|true||<%<"; got != want {
		t.Errorf("operators:\n%s\nwant:\n%s", got, want)
	}
	op := c.opernameGetOprid(mustParseNameList(t, "op.<%<"), INT4OID, INT4OID)
	if !op.CanMerge || op.CanHash {
		t.Errorf("merges %t, hashes %t: want true, false", op.CanMerge, op.CanHash)
	}
	// Once set, a link may not change.
	execSQL(t, c, "CREATE OPERATOR op.>>% (LEFTARG = integer, RIGHTARG = integer, FUNCTION = int4gt);")
	assertCode(t, execSQLErr(c, "ALTER OPERATOR op.<%<(integer, integer) SET (COMMUTATOR = OPERATOR(op.>>%));"),
		CodeInvalidFunctionDefinition)
	// The estimators change on every release, and NONE removes them.
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, "CREATE SCHEMA op;"+setup)
		execSQL(t, c, "ALTER OPERATOR op.<%<(integer, integer) SET (RESTRICT = scalarltsel, JOIN = scalarltjoinsel);")
		op := c.opernameGetOprid(mustParseNameList(t, "op.<%<"), INT4OID, INT4OID)
		if op.Rest == 0 || op.Join == 0 {
			t.Errorf("%d: estimators not set: %+v", v, op)
		}
		execSQL(t, c, "ALTER OPERATOR op.<%<(integer, integer) SET (RESTRICT = NONE, JOIN = NONE);")
		if op.Rest != 0 || op.Join != 0 {
			t.Errorf("%d: estimators not removed: %+v", v, op)
		}
	}
}

// mustParseNameList parses a dotted operator name as a DefElem's qualified
// name holds it.
func mustParseNameList(t *testing.T, name string) *nodes.List {
	t.Helper()
	l := &nodes.List{}
	for _, part := range strings.Split(name, ".") {
		l.Items = append(l.Items, &nodes.String{Str: part})
	}
	return l
}
