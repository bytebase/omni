package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestCreateRuleReplaceAndOrder pins that CREATE OR REPLACE RULE replaces a
// rule's event, INSTEAD and actions, and that the actions are analyzed and
// a non-SELECT rule named _RETURN is refused before a taken name is, as
// PostgreSQL 12.22 and 18.7 answered.
func TestCreateRuleReplaceAndOrder(t *testing.T) {
	setup := `CREATE TABLE t (a int, b text); CREATE TABLE log (a int);
		CREATE VIEW v AS SELECT a FROM t;
		CREATE RULE r_ins AS ON INSERT TO t DO INSTEAD NOTHING;`
	for _, tc := range []struct {
		stmt    string
		want    string
		event   nodes.CmdType
		instead bool
	}{
		{`CREATE OR REPLACE RULE r_ins AS ON UPDATE TO t DO ALSO NOTHING`, "", nodes.CMD_UPDATE, false},
		{`CREATE OR REPLACE RULE r_ins AS ON INSERT TO t DO ALSO INSERT INTO log VALUES (new.a)`, "", nodes.CMD_INSERT, false},
		{`CREATE RULE r_ins AS ON INSERT TO t DO INSTEAD INSERT INTO nosuch VALUES (1)`, CodeUndefinedTable, nodes.CMD_INSERT, true},
		{`CREATE RULE r_ins AS ON INSERT TO t DO ALSO INSERT INTO log VALUES (1) RETURNING *`, CodeFeatureNotSupported, nodes.CMD_INSERT, true},
		{`CREATE RULE "_RETURN" AS ON INSERT TO t DO INSTEAD NOTHING`, CodeInvalidObjectDefinition, nodes.CMD_INSERT, true},
		{`CREATE RULE "_RETURN" AS ON INSERT TO v DO INSTEAD NOTHING`, CodeInvalidObjectDefinition, nodes.CMD_INSERT, true},
		{`CREATE OR REPLACE RULE "_RETURN" AS ON INSERT TO v DO INSTEAD NOTHING`, CodeInvalidObjectDefinition, nodes.CMD_INSERT, true},
		{`CREATE RULE r_ins AS ON INSERT TO t DO INSTEAD NOTHING`, CodeDuplicateObject, nodes.CMD_INSERT, true},
	} {
		for _, v := range []Version{PG12, PG18} {
			got, c := execCodeVersion(t, v, setup, tc.stmt)
			if got != tc.want {
				t.Errorf("PG%d %s: code %q, want %q", v, tc.stmt, got, tc.want)
			}
			r := c.GetRelation("public", "t").Rules["r_ins"]
			if r == nil || r.Event != tc.event || r.Instead != tc.instead {
				t.Errorf("PG%d %s: rule %+v, want event %d instead %v", v, tc.stmt, r, tc.event, tc.instead)
			}
		}
	}
}
