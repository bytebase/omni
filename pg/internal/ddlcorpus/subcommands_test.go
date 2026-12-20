package ddlcorpus

import "testing"

// TestSubcommands holds the one-operation check's count to the trees 16
// and later print (design §5.1, §7).
func TestSubcommands(t *testing.T) {
	for _, c := range []struct {
		tree string
		want int
	}{
		{`{QUERY :commandType 6 :utilityStmt {ALTERTABLESTMT :relation {RANGEVAR :relname t} :cmds ({ALTERTABLECMD :subtype 0} {ALTERTABLECMD :subtype 4}) :objtype 41 :missing_ok false}}`, 2},
		{`{QUERY :commandType 6 :utilityStmt {ALTERTABLESTMT :relation {RANGEVAR :relname t} :cmds ({ALTERTABLECMD :subtype 0}) :objtype 41 :missing_ok false}}`, 1},
		{`{QUERY :commandType 6 :utilityStmt {INDEXSTMT :idxname <> :unique false}}`, 1},
		// A_Expr and A_Const write a bare word before their fields.
		{`{QUERY :utilityStmt {ALTERTABLESTMT :cmds ({ALTERTABLECMD :subtype 4 :def {COLUMNDEF :raw_default {A_EXPR NULLIF :name ({STRING :sval "="}) :lexpr {A_CONST NULL :location 5} :rexpr {A_CONST :val 1 :location 9}}}})}}`, 1},
	} {
		tree, err := ParseNodeTree(c.tree)
		if err != nil {
			t.Fatal(err)
		}
		if got := Subcommands(tree); got != c.want {
			t.Errorf("Subcommands(%s) = %d, want %d", c.tree, got, c.want)
		}
	}
	g := Generated{ID: "x", Op: "AlterTable TABLE AT_AlterColumnType"}
	a := &Answer{Code: "0A000", Tree: `{QUERY :utilityStmt {ALTERTABLESTMT :cmds ({ALTERTABLECMD :subtype 4} {ALTERTABLECMD :subtype 4})}}`}
	if len(checkAnswer(16, g, a)) == 0 {
		t.Errorf("two subcommands under one operation pass the one-operation check")
	}
	g.Op = "AlterTable TABLE AT_AlterColumnType + AlterTable TABLE AT_AlterColumnType"
	if p := checkAnswer(16, g, a); len(p) != 0 {
		t.Errorf("an interaction case fails the one-operation check: %v", p)
	}
}
