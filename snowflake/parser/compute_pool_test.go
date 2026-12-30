package parser

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest/cputime"
	"github.com/bytebase/omni/snowflake/ast"
)

func mustObjectStmt(t *testing.T, input string) *ast.ObjectStmt {
	t.Helper()
	node := mustParseOne(t, input)
	stmt, ok := node.(*ast.ObjectStmt)
	if !ok {
		t.Fatalf("parse %q: got %T, want *ast.ObjectStmt", input, node)
	}
	if stmt.Loc.Start != 0 || stmt.Loc.End != len(input) {
		t.Errorf("parse %q: Loc = %+v, want {0 %d}", input, stmt.Loc, len(input))
	}
	for _, c := range stmt.Clauses {
		if c.Loc.Start < 0 || c.Loc.End > len(input) || c.Loc.Start >= c.Loc.End {
			t.Errorf("parse %q: clause %q Loc = %+v", input, c.Keywords, c.Loc)
		}
	}
	return stmt
}

func mustRejectObject(t *testing.T, input string) {
	t.Helper()
	if _, err := Parse(input); err == nil {
		t.Errorf("Parse(%q) succeeded, want an error", input)
	}
}

// clauseKeywords lists the Keywords of an ObjectStmt's clauses.
func clauseKeywords(s *ast.ObjectStmt) []string {
	var out []string
	for _, c := range s.Clauses {
		out = append(out, c.Keywords)
	}
	return out
}

func TestParseCreateComputePool(t *testing.T) {
	in := "CREATE COMPUTE POOL IF NOT EXISTS pool1 FOR APPLICATION app MIN_NODES = 1 MAX_NODES = 2 " +
		"INSTANCE_FAMILY = CPU_X64_XS AUTO_RESUME = TRUE COMMENT = 'c' " +
		"BACKUP_INSTANCE_FAMILIES = ('a', 'b') WITH TAG (t = 'v')"
	s := mustObjectStmt(t, in)
	if s.Verb != "CREATE" || s.Kind != "COMPUTE POOL" || !s.IfNotExists || s.Name.String() != "pool1" {
		t.Fatalf("got %+v", s)
	}
	if got := clauseKeywords(s); len(got) != 3 || got[0] != "FOR APPLICATION" || got[1] != "" || got[2] != "" {
		t.Fatalf("clauses = %q", got)
	}
	props, tags := s.Clauses[1], s.Clauses[2].Tags
	if len(props.Options) != 6 || len(tags) != 1 {
		t.Fatalf("options = %d, tags = %d", len(props.Options), len(tags))
	}
	if w, ok := optWords(props.Options, "INSTANCE_FAMILY"); !ok || w != "CPU_X64_XS" {
		t.Errorf("INSTANCE_FAMILY = %q", w)
	}
}

func TestParseAlterComputePool(t *testing.T) {
	for in, want := range map[string]string{
		"ALTER COMPUTE POOL IF EXISTS p SUSPEND":                    "SUSPEND",
		"ALTER COMPUTE POOL p RESUME":                               "RESUME",
		"ALTER COMPUTE POOL p STOP ALL":                             "STOP ALL",
		"ALTER COMPUTE POOL p STOP ALL OF TYPE a, b":                "STOP ALL OF TYPE",
		"ALTER COMPUTE POOL p SET BACKUP_INSTANCE_FAMILIES = ('s')": "SET",
		"ALTER COMPUTE POOL p UNSET AUTO_SUSPEND_SECS, COMMENT":     "UNSET",
	} {
		s := mustObjectStmt(t, in)
		if s.Verb != "ALTER" || len(s.Clauses) != 1 || s.Clauses[0].Keywords != want {
			t.Errorf("%q: clauses = %q, want [%q]", in, clauseKeywords(s), want)
		}
	}
}

func TestParseDropComputePool(t *testing.T) {
	node := mustParseOne(t, "DROP COMPUTE POOL IF EXISTS p")
	d, ok := node.(*ast.DropStmt)
	if !ok || d.Kind != ast.DropObject || d.Object != "COMPUTE POOL" || !d.IfExists || d.Name.String() != "p" {
		t.Fatalf("got %#v", node)
	}
}

func TestParseComputePoolRejects(t *testing.T) {
	for _, in := range []string{
		"CREATE COMPUTE POOL p MIN_NODES = 1 MAX_NODES = 1 INSTANCE_FAMILY = a SUSPEND",
		"ALTER COMPUTE POOL p",
		"ALTER COMPUTE POOL p SET",
		"ALTER COMPUTE POOL p UNSET",
		"ALTER COMPUTE POOL p RENAME TO q", // not documented
		"ALTER COMPUTE POOL p STOP",
		"ALTER COMPUTE POOL p SUSPEND RESUME",
		"ALTER 'COMPUTE' 'POOL' p 'SUSPEND'", // a string never stands for a keyword
		"ALTER COMPUTE \"POOL\" p SUSPEND",
		"ALTER COMPUTE POOL p STOP \"ALL\"",
		"ALTER COMPUTE POOL p UNSET 123",
		"ALTER COMPUTE POOL p SET WITH TAG (t = 'x')",
		"ALTER COMPUTE POOL p STOP ALL OF TYPE db.a",
		"CREATE COMPUTE POOL p MIN_NODES = 1 MAX_NODES = 1 INSTANCE_FAMILY = a WITH TAG ()",
		"CREATE COMPUTE POOL p MIN_NODES = 1 MAX_NODES = 1 INSTANCE_FAMILY = a WITH TAG (t = 'v',)",
		"CREATE COMPUTE POOL p MIN_NODES = 1 MAX_NODES = 1 INSTANCE_FAMILY = a TAG (t = 'v') TAG (u = 'v')",
		"ALTER COMPUTE POOL p SET TAG t = 'v' TAG u = 'v'",
		"ALTER COMPUTE POOL p SET TAG t = 'v',",
		"ALTER COMPUTE POOL p SET TAG (t = 'x')",
		"ALTER COMPUTE POOL p SET INSTANCE_FAMILY = foo.",
		"ALTER COMPUTE POOL p SET INSTANCE_FAMILY = foo..bar",
		"ALTER COMPUTE POOL p UNSET COMMENT, 1.5",
		"ALTER COMPUTE POOL p UNSET 'COMMENT'",
	} {
		mustRejectObject(t, in)
	}
}

func TestAtWords(t *testing.T) {
	p := &Parser{lexer: NewLexer("COMPUTE POOL x y"), input: "COMPUTE POOL x y"}
	p.advance()
	if !p.atWords("COMPUTE", "POOL", "X") || p.atWords("COMPUTE", "POOL", "Y") || !p.atWords("COMPUTE") {
		t.Fatal("atWords")
	}
	if p.cur.Loc.Start != 0 {
		t.Fatal("atWords consumed tokens")
	}
	if !p.acceptWords("COMPUTE", "POOL") || !p.curIsWord("X") {
		t.Fatal("acceptWords")
	}
}

// readObjectProperties reads in as a SET's property run.
func readObjectProperties(in string) (*ast.ObjectClause, error) {
	p := &Parser{lexer: NewLexer(in), input: in}
	p.advance()
	c, err := p.parseObjectProperties(&ast.ObjectStmt{}, "SET", true)
	if err == nil && p.cur.Type != tokEOF {
		err = p.syntaxErrorAtCur()
	}
	return c, err
}

func TestParseObjectValue(t *testing.T) {
	c, err := readObjectProperties("A = ('x', 'y') B = (c, d) C = (K = 's', L = (M = 1)) D = ((E = 1), (E = 2)) F = () G = -1")
	if err != nil {
		t.Fatal(err)
	}
	opts := c.Options
	if len(opts) != 6 || len(opts[0].List) != 2 || len(opts[1].Group) != 2 || !opts[1].Group[0].Bare ||
		len(opts[2].Group[1].Group) != 1 || len(opts[3].Group) != 2 || opts[4].Group == nil || opts[5].Lit.Value != "-1" {
		t.Fatalf("options = %+v", opts)
	}
	for _, in := range []string{
		"A = ('x' 'y')",
		"A = ('x' z)",
		"A = (K = )",
		"A = (",
		"A =",
	} {
		if _, err := readObjectProperties(in); err == nil {
			t.Errorf("%q: want an error", in)
		}
	}
}

func TestObjectValueMatches(t *testing.T) {
	c, err := readObjectProperties("S = 's' W = x B = TRUE L = ('a') M = (a, b) G = (K = 1)")
	if err != nil {
		t.Fatal(err)
	}
	want := []objectValue{propString, propName, propBool, propStrings, propNames, propGroup}
	if nameParts(`a."b.c".d`) != 3 || nameParts(`"x.y"`) != 1 {
		t.Fatal("nameParts")
	}
	if c, err := readObjectProperties(`Q = db.s.n`); err != nil || !propQName.matches(c.Options[0]) || propName.matches(c.Options[0]) {
		t.Fatalf("propQName: %v", err)
	}
	for i, o := range c.Options {
		for j, v := range want {
			// propName takes any word, so TRUE matches it too.
			if got := v.matches(o); got != (i == j || (i == 2 && j == 1)) {
				t.Errorf("%s matches %d = %v", o.Name, j, got)
			}
		}
	}
}

func TestParseObjectAsQuery(t *testing.T) {
	p := &Parser{lexer: NewLexer("AS SELECT a FROM t"), input: "AS SELECT a FROM t"}
	p.advance()
	s := &ast.ObjectStmt{}
	if err := p.parseObjectAsQuery(s); err != nil {
		t.Fatal(err)
	}
	if c := s.Clauses[0]; c.Keywords != "AS" || c.Query == nil || c.Loc.End != len("AS SELECT a FROM t") {
		t.Fatalf("clause = %+v", c)
	}
}

// A long run of distinct properties is read in linear time.
func TestObjectPropertiesStayLinear(t *testing.T) {
	var b strings.Builder
	b.WriteString("ALTER COMPUTE POOL p SET")
	for i := 0; i < 40000; i++ {
		fmt.Fprintf(&b, " X%d = 1", i)
	}
	var err error
	cputime.Within(t, 2*time.Second, "Parse of 40000 distinct properties", func() {
		_, err = Parse(b.String())
	})
	if err != nil {
		t.Fatal(err)
	}
}
