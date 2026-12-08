package parser

import (
	"errors"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestOpclassRecheckRemovedMatchesPG holds an operator class item's RECHECK
// to the parser pin's raw parser. PostgreSQL 18 removed opt_recheck from
// opclass_item (gram.y:6698 at REL_18_7) and RECHECK from kwlist.h, so it
// refuses RECHECK after an OPERATOR item, in CREATE OPERATOR CLASS and ALTER
// OPERATOR FAMILY ... ADD, with or without a purpose; 17 took it there with a
// NOTICE. recheck is an identifier now, as it was a name before.
func TestOpclassRecheckRemovedMatchesPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < RECHECK", false},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < (int4, int4) RECHECK", false},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < recheck, FUNCTION 1 btint4cmp(int4, int4)", false},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < FOR SEARCH RECHECK", false},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < FOR ORDER BY integer_ops RECHECK", false},
		{`CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < "recheck"`, false},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS FUNCTION 1 btint4cmp(int4, int4) RECHECK", false},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS STORAGE int4 RECHECK", false},
		{"ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int) RECHECK", false},
		{"ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int) FOR SEARCH RECHECK", false},
		{"ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 < RECHECK", false},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int4, int4)", true},
		{"ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int)", true},
		{"CREATE TABLE recheck (recheck int)", true},
		{"SELECT 1 recheck", true},
		{"SELECT recheck FROM (SELECT 1 AS recheck) recheck", true},
	})
}

// TestParseReleaseRecheck pins ParseRelease's RECHECK difference from Parse:
// a release before 18 takes RECHECK at the end of an operator class item's
// OPERATOR, as PostgreSQL 17's opt_recheck did (17.12 answers each of these
// as the cases say), and reads the item as it reads one without it.
func TestParseReleaseRecheck(t *testing.T) {
	for _, tc := range []struct {
		sql string
		pos int // where 17 refuses it, or -1 where 17 takes it
	}{
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < RECHECK", -1},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < (int4, int4) recheck", -1},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < FOR SEARCH Recheck, FUNCTION 1 btint4cmp(int4, int4)", -1},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < FOR ORDER BY integer_ops RECHECK", -1},
		{"ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int) RECHECK", -1},
		{`CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < "recheck"`, 66},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < RECHECK RECHECK", 74},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS FUNCTION 1 btint4cmp(int4, int4) RECHECK", 86},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS STORAGE int4 RECHECK", 66},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			list, err := ParseRelease(tc.sql, 17)
			if tc.pos >= 0 {
				var pe *ParseError
				if !errors.As(err, &pe) || pe.Position != tc.pos {
					t.Fatalf("ParseRelease(17) = %v, want a syntax error at %d", err, tc.pos)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseRelease(17): %v", err)
			}
			if _, err := Parse(tc.sql); err == nil {
				t.Errorf("Parse takes it, as PostgreSQL 18 does not")
			}
			if _, err := ParseRelease(tc.sql, 18); err == nil {
				t.Errorf("ParseRelease(18) takes it, as PostgreSQL 18 does not")
			}
			var item *nodes.CreateOpClassItem
			nodes.Inspect(list, func(n nodes.Node) bool {
				if it, ok := n.(*nodes.CreateOpClassItem); ok && item == nil {
					item = it
				}
				return true
			})
			if item == nil || item.Itemtype != nodes.OPCLASS_ITEM_OPERATOR || item.Number != 1 {
				t.Fatalf("first item = %+v, want OPERATOR 1", item)
			}
		})
	}
}
