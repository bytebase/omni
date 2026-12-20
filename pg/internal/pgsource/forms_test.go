package pgsource

import (
	"slices"
	"testing"
)

// TestForms pins what the form check asks of a few operations, read from the
// grammar of the oldest and the newest release.
func TestForms(t *testing.T) {
	for _, c := range []struct {
		tag, op string
		want    []string
	}{{
		tag: "REL_18_7", op: "Drop TABLE",
		// DROP's object type rule returns every type; DROP TABLE asks for
		// TABLE (41) alone, and for both values opt_drop_behavior returns.
		want: []string{"DROPSTMT.behavior=0", "DROPSTMT.behavior=1", "DROPSTMT.missing_ok=true", "DROPSTMT.objects", "DROPSTMT.removeType=41"},
	}, {
		tag: "REL_18_7", op: "AlterTable TABLE AT_AlterColumnType",
		// The statement's alternatives lead to every subcommand; only this
		// one's nodes are asked for, and USING sets raw_default.
		want: []string{"ALTERTABLECMD.def", "ALTERTABLECMD.name", "ALTERTABLECMD.subtype=24", "ALTERTABLESTMT.cmds", "ALTERTABLESTMT.missing_ok=true",
			"ALTERTABLESTMT.objtype=41", "ALTERTABLESTMT.relation", "COLUMNDEF.collClause", "COLUMNDEF.raw_default", "COLUMNDEF.typeName"},
	}, {
		tag: "REL_12_22", op: "Rename TABLE COLUMN",
		// OBJECT_TABLE is 39 on 12 and 41 on 18.
		want: []string{"RENAMESTMT.missing_ok=true", "RENAMESTMT.newname", "RENAMESTMT.relation", "RENAMESTMT.relationType=39", "RENAMESTMT.renameType=6", "RENAMESTMT.subname"},
	}} {
		root := Tree(t, c.tag)
		tb, err := ReadTable(root, testGuards(t))
		if err != nil {
			t.Fatal(err)
		}
		forms, err := Forms(root, tb.Operations)
		if err != nil {
			t.Fatal(err)
		}
		if got := forms[c.op]; !slices.Equal(got, c.want) {
			t.Errorf("%s %s:\n got %q\nwant %q", c.tag, c.op, got, c.want)
		}
	}
}
