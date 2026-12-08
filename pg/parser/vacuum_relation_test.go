package parser

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestVacuumRelation pins the tree PostgreSQL 18's vacuum_relation builds
// (relation_expr opt_name_list, gram.y:12021 at REL_18_7): ONLY name and
// ONLY (name) do not recurse into children (inh false), name * does, as a
// bare name does. Extended marks the three extended_relation_expr forms,
// which PostgreSQL 17's qualified_name did not take. The relation's Loc runs
// from ONLY or the name to the name, the ')' or the '*'; the
// VacuumRelation's through its column list.
func TestVacuumRelation(t *testing.T) {
	type rel struct {
		name     string
		inh      bool
		extended bool
		relText  string // the text the RangeVar's Loc spans
		text     string // the text the VacuumRelation's Loc spans
		cols     int
	}
	for _, tc := range []struct {
		sql    string
		vacuum bool
		rels   []rel
	}{
		{sql: "ANALYZE a", rels: []rel{{"a", true, false, "a", "a", 0}}},
		{sql: "ANALYZE ONLY a", rels: []rel{{"a", false, true, "ONLY a", "ONLY a", 0}}},
		{sql: "ANALYZE ONLY (s.a) (b, c)", rels: []rel{{"a", false, true, "ONLY (s.a)", "ONLY (s.a) (b, c)", 2}}},
		{sql: "analyse only(a)", rels: []rel{{"a", false, true, "only(a)", "only(a)", 0}}},
		{sql: "ANALYZE VERBOSE a * (b)", rels: []rel{{"a", true, true, "a *", "a * (b)", 1}}},
		{sql: "VACUUM a (b)", vacuum: true, rels: []rel{{"a", true, false, "a", "a (b)", 1}}},
		{sql: "VACUUM FULL ONLY a, b *, c", vacuum: true, rels: []rel{
			{"a", false, true, "ONLY a", "ONLY a", 0},
			{"b", true, true, "b *", "b *", 0},
			{"c", true, false, "c", "c", 0},
		}},
		{sql: "VACUUM (ANALYZE) ONLY a (b)", vacuum: true, rels: []rel{{"a", false, true, "ONLY a", "ONLY a (b)", 1}}},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			stmt, ok := parseOneStmt(t, tc.sql).(*nodes.VacuumStmt)
			if !ok {
				t.Fatalf("not a VacuumStmt")
			}
			if stmt.IsVacuumCmd != tc.vacuum {
				t.Errorf("IsVacuumCmd = %v, want %v", stmt.IsVacuumCmd, tc.vacuum)
			}
			if stmt.Loc != (nodes.Loc{Start: 0, End: len(tc.sql)}) {
				t.Errorf("Loc = %+v, want the whole statement", stmt.Loc)
			}
			if stmt.Rels == nil || len(stmt.Rels.Items) != len(tc.rels) {
				t.Fatalf("Rels = %v, want %d", stmt.Rels, len(tc.rels))
			}
			from := 0
			for i, want := range tc.rels {
				got := stmt.Rels.Items[i].(*nodes.VacuumRelation)
				if got.Relation.Relname != want.name || got.Relation.Inh != want.inh || got.Extended != want.extended {
					t.Errorf("relation %d = {%q inh=%v extended=%v}, want {%q inh=%v extended=%v}",
						i, got.Relation.Relname, got.Relation.Inh, got.Extended, want.name, want.inh, want.extended)
				}
				start := strings.Index(tc.sql[from:], want.text) + from
				from = start + len(want.text)
				if wantLoc := (nodes.Loc{Start: start, End: start + len(want.relText)}); got.Relation.Loc != wantLoc {
					t.Errorf("relation %d: RangeVar.Loc = %+v, want %+v", i, got.Relation.Loc, wantLoc)
				}
				if wantLoc := (nodes.Loc{Start: start, End: from}); got.Loc != wantLoc {
					t.Errorf("relation %d: Loc = %+v, want %+v", i, got.Loc, wantLoc)
				}
				cols := 0
				if got.VaCols != nil {
					cols = len(got.VaCols.Items)
				}
				if cols != want.cols {
					t.Errorf("relation %d: %d columns, want %d", i, cols, want.cols)
				}
			}
		})
	}
}

// TestIsRelationExprStart checks isRelationExprStart against the whole
// Keywords table: ONLY, and the ColId categories that start qualified_name.
func TestIsRelationExprStart(t *testing.T) {
	for _, kw := range Keywords {
		p := &Parser{cur: Token{Type: kw.Token, Str: kw.Name}}
		want := kw.Token == ONLY || kw.Category == UnreservedKeyword || kw.Category == ColNameKeyword
		if got := p.isRelationExprStart(); got != want {
			t.Errorf("isRelationExprStart(%q) = %v, want %v", kw.Name, got, want)
		}
	}
	for _, tok := range []Token{{Type: IDENT, Str: "a"}} {
		p := &Parser{cur: tok}
		if !p.isRelationExprStart() {
			t.Errorf("isRelationExprStart(%q) = false, want true", tok.Str)
		}
	}
	for _, tok := range []Token{{Type: '('}, {Type: '*'}, {Type: ';'}, {Type: 0}} {
		p := &Parser{cur: tok}
		if p.isRelationExprStart() {
			t.Errorf("isRelationExprStart(%q) = true, want false", rune(tok.Type))
		}
	}
}

// TestVacuumRelationSyntaxMatchesPG holds VACUUM and ANALYZE's relation
// list to the parser pin's raw parser: PostgreSQL 18's vacuum_relation reads
// a relation_expr, so ONLY name, ONLY (name) and name * name a relation, in
// each form of both statements, with a column list after any of them, and
// mixed in one list. The near-misses: ONLY twice, a '*' after ONLY's forms
// or after a column list, an empty or doubled ONLY (...), and an alias,
// which relation_expr_opt_alias takes elsewhere and vacuum_relation does not.
func TestVacuumRelationSyntaxMatchesPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"ANALYZE ONLY a", true},
		{"ANALYZE ONLY(a)", true},
		{"ANALYZE a *", true},
		{"ANALYZE ONLY a (a)", true},
		{"ANALYZE ONLY (a) (a, b)", true},
		{"ANALYZE a * (a)", true},
		{"ANALYZE a *(a, b)", true},
		{"ANALYZE VERBOSE ONLY a", true},
		{"ANALYZE (VERBOSE) ONLY a", true},
		{"ANALYSE ONLY a", true},
		{"ANALYZE ONLY a, ONLY b, c *", true},
		{"ANALYZE ONLY s.a", true},
		{"ANALYZE ONLY (s.a)", true},
		{"ANALYZE ONLY (a) (b), c * (d)", true},
		{"analyze only a", true},
		{"VACUUM ONLY a", true},
		{"VACUUM ONLY(a)", true},
		{"VACUUM a *", true},
		{"VACUUM FULL ONLY a", true},
		{"VACUUM FULL FREEZE VERBOSE ANALYZE ONLY a", true},
		{"VACUUM (ANALYZE) ONLY a (a)", true},
		{"VACUUM ANALYZE a * (a)", true},
		{"VACUUM (FULL, ANALYZE) a *, ONLY b", true},
		{"VACUUM ONLY a.b.c", true},
		{"ANALYZE ONLY ONLY a", false},
		{"ANALYZE ONLY (a) *", false},
		{"ANALYZE ONLY a *", false},
		{"ANALYZE ONLY", false},
		{"ANALYZE ONLY ()", false},
		{"ANALYZE a * *", false},
		{"ANALYZE * a", false},
		{"ANALYZE ONLY (a, b)", false},
		{"ANALYZE ONLY ((a))", false},
		{"ANALYZE ONLY a (b) *", false},
		{"ANALYZE a.*", false},
		{"ANALYZE ONLY a x", false},
		{"VACUUM ONLY a AS x", false},
		{"VACUUM FULL ONLY", false},
	})
}
