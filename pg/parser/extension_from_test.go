package parser

import (
	"errors"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestParseReleaseExtensionFrom holds CREATE EXTENSION's FROM to each
// release's grammar: before 13 it names the version to update from, an
// old_version option (gram.y REL_12_22, create_extension_opt_item); from 13,
// and in Parse, the grammar's action refuses it with 0A000.
func TestParseReleaseExtensionFrom(t *testing.T) {
	const sql = "CREATE EXTENSION pg_trgm VERSION '1.3' FROM '1.0'"
	list, err := ParseRelease(sql, 12)
	if err != nil {
		t.Fatalf("ParseRelease(12): %v", err)
	}
	stmt, ok := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.CreateExtensionStmt)
	if !ok {
		t.Fatalf("ParseRelease(12) = %T, want *nodes.CreateExtensionStmt", list.Items[0].(*nodes.RawStmt).Stmt)
	}
	var got []string
	for _, item := range stmt.Options.Items {
		de := item.(*nodes.DefElem)
		got = append(got, de.Defname+"="+de.Arg.(*nodes.String).Str)
	}
	if len(got) != 2 || got[0] != "new_version=1.3" || got[1] != "old_version=1.0" {
		t.Fatalf("ParseRelease(12) options = %v, want [new_version=1.3 old_version=1.0]", got)
	}
	from := stmt.Options.Items[1].(*nodes.DefElem).Loc
	if text := sql[from.Start:from.End]; text != "FROM '1.0'" {
		t.Fatalf("old_version spans %q, want %q", text, "FROM '1.0'")
	}

	for name, parse := range map[string]func(string) (*nodes.List, error){
		"ParseRelease(13)": func(s string) (*nodes.List, error) { return ParseRelease(s, 13) },
		"ParseRelease(18)": func(s string) (*nodes.List, error) { return ParseRelease(s, 18) },
		"Parse":            Parse,
	} {
		_, err := parse(sql)
		var pe *ParseError
		if !errors.As(err, &pe) || pe.Code != "0A000" || pe.Position != len("CREATE EXTENSION pg_trgm VERSION '1.3' ") {
			t.Errorf("%s = %v, want a 0A000 ParseError at FROM", name, err)
		}
	}
}
