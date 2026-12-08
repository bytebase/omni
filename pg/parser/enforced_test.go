package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// parseOneStmt parses sql, which holds one statement, and returns it.
func parseOneStmt(t *testing.T, sql string) nodes.Node {
	t.Helper()
	list, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("Parse(%q): %d statements, want 1", sql, len(list.Items))
	}
	return list.Items[0].(*nodes.RawStmt).Stmt
}

// TestEnforcedTableConstraint pins what a table constraint's [NOT] ENFORCED
// sets, as gram.y's processCASbits sets it: a check or foreign key is
// enforced unless NOT ENFORCED is written, and a NOT ENFORCED one is not
// valid either; EnforcedSpecified records that either clause was written.
// The kinds that take no ENFORCED leave IsEnforced unset.
func TestEnforcedTableConstraint(t *testing.T) {
	for _, tc := range []struct {
		sql                                        string
		enforced, specified, skipValidation, valid bool
		deferrable                                 bool
	}{
		{sql: "ALTER TABLE t ADD CHECK (a > 0)", enforced: true, valid: true},
		{sql: "ALTER TABLE t ADD CHECK (a > 0) ENFORCED", enforced: true, specified: true, valid: true},
		{sql: "ALTER TABLE t ADD CHECK (a > 0) NOT ENFORCED", specified: true, skipValidation: true},
		{sql: "ALTER TABLE t ADD CHECK (a > 0) ENFORCED NOT VALID", enforced: true, specified: true, skipValidation: true},
		{sql: "ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p NOT ENFORCED DEFERRABLE", specified: true, skipValidation: true, deferrable: true},
		{sql: "ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p", enforced: true, valid: true},
		{sql: "ALTER TABLE t ADD UNIQUE (a)", valid: true},
		{sql: "ALTER DOMAIN d ADD CHECK (VALUE > 0)", enforced: true},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			var con *nodes.Constraint
			switch stmt := parseOneStmt(t, tc.sql).(type) {
			case *nodes.AlterTableStmt:
				con = stmt.Cmds.Items[0].(*nodes.AlterTableCmd).Def.(*nodes.Constraint)
			case *nodes.AlterDomainStmt:
				con = stmt.Def.(*nodes.Constraint)
			}
			if con.IsEnforced != tc.enforced || con.EnforcedSpecified != tc.specified || con.SkipValidation != tc.skipValidation || con.Deferrable != tc.deferrable {
				t.Errorf("IsEnforced=%t EnforcedSpecified=%t SkipValidation=%t Deferrable=%t, want %t %t %t %t",
					con.IsEnforced, con.EnforcedSpecified, con.SkipValidation, con.Deferrable,
					tc.enforced, tc.specified, tc.skipValidation, tc.deferrable)
			}
			if _, isDomain := parseOneStmt(t, tc.sql).(*nodes.AlterDomainStmt); !isDomain && con.InitiallyValid != tc.valid {
				t.Errorf("InitiallyValid=%t, want %t", con.InitiallyValid, tc.valid)
			}
		})
	}
}

// TestEnforcedColumnConstraint pins that a column's [NOT] ENFORCED is an
// item of its constraint list of its own (gram.y ConstraintAttr), which
// parse analysis attaches to the check or foreign key before it, and that a
// column's REFERENCES leaves it to the list while it keeps DEFERRABLE.
func TestEnforcedColumnConstraint(t *testing.T) {
	for _, tc := range []struct {
		sql           string
		want          []nodes.ConstrType
		keyDeferrable bool
	}{
		{sql: "CREATE TABLE t (a int CHECK (a > 0) NOT ENFORCED)", want: []nodes.ConstrType{nodes.CONSTR_CHECK, nodes.CONSTR_ATTR_NOT_ENFORCED}},
		{sql: "CREATE TABLE t (a int REFERENCES p ENFORCED DEFERRABLE)", want: []nodes.ConstrType{nodes.CONSTR_FOREIGN, nodes.CONSTR_ATTR_ENFORCED, nodes.CONSTR_ATTR_DEFERRABLE}},
		{sql: "CREATE TABLE t (a int REFERENCES p DEFERRABLE NOT ENFORCED)", want: []nodes.ConstrType{nodes.CONSTR_FOREIGN, nodes.CONSTR_ATTR_NOT_ENFORCED}, keyDeferrable: true},
		{sql: "CREATE TABLE t (a int ENFORCED NOT NULL)", want: []nodes.ConstrType{nodes.CONSTR_ATTR_ENFORCED, nodes.CONSTR_NOTNULL}},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			stmt := parseOneStmt(t, tc.sql).(*nodes.CreateStmt)
			col := stmt.TableElts.Items[0].(*nodes.ColumnDef)
			var got []nodes.ConstrType
			for _, item := range col.Constraints.Items {
				con := item.(*nodes.Constraint)
				got = append(got, con.Contype)
				if con.Contype == nodes.CONSTR_FOREIGN && con.Deferrable != tc.keyDeferrable {
					t.Errorf("the key's Deferrable is %t, want %t", con.Deferrable, tc.keyDeferrable)
				}
				if con.Contype == nodes.CONSTR_ATTR_ENFORCED || con.Contype == nodes.CONSTR_ATTR_NOT_ENFORCED {
					if text := tc.sql[con.Loc.Start:con.Loc.End]; text != "ENFORCED" && text != "NOT ENFORCED" {
						t.Errorf("the attribute spans %q", text)
					}
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("constraints %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("constraints %v, want %v", got, tc.want)
				}
			}
		})
	}
}

// TestAlterConstraintDefinition pins ALTER CONSTRAINT's definition, an
// ATAlterConstraint naming the properties the statement changes, as
// PostgreSQL 18's gram.y builds it, and its location: the name through the
// last attribute.
func TestAlterConstraintDefinition(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want nodes.ATAlterConstraint
		text string
	}{
		{"ALTER TABLE t ALTER CONSTRAINT c", nodes.ATAlterConstraint{Conname: "c", IsEnforced: true}, "c"},
		{"ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED", nodes.ATAlterConstraint{Conname: "c", AlterEnforceability: true}, "c NOT ENFORCED"},
		{"ALTER TABLE t ALTER CONSTRAINT c ENFORCED", nodes.ATAlterConstraint{Conname: "c", AlterEnforceability: true, IsEnforced: true}, "c ENFORCED"},
		{"ALTER TABLE t ALTER CONSTRAINT c INITIALLY DEFERRED", nodes.ATAlterConstraint{Conname: "c", IsEnforced: true, AlterDeferrability: true, Deferrable: true, Initdeferred: true}, "c INITIALLY DEFERRED"},
		{"ALTER TABLE t ALTER CONSTRAINT c NOT DEFERRABLE ENFORCED", nodes.ATAlterConstraint{Conname: "c", AlterEnforceability: true, IsEnforced: true, AlterDeferrability: true}, "c NOT DEFERRABLE ENFORCED"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			stmt := parseOneStmt(t, tc.sql).(*nodes.AlterTableStmt)
			cmd := stmt.Cmds.Items[0].(*nodes.AlterTableCmd)
			if nodes.AlterTableType(cmd.Subtype) != nodes.AT_AlterConstraint || cmd.Name != "c" {
				t.Fatalf("subtype %d name %q", cmd.Subtype, cmd.Name)
			}
			got := *cmd.Def.(*nodes.ATAlterConstraint)
			if text := tc.sql[got.Loc.Start:got.Loc.End]; text != tc.text {
				t.Errorf("the definition spans %q, want %q", text, tc.text)
			}
			got.Loc = nodes.Loc{}
			if got != tc.want {
				t.Errorf("definition %+v, want %+v", got, tc.want)
			}
		})
	}
}
