package parser

import (
	"errors"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestNotNullTableConstraint pins PostgreSQL 18's NOT NULL table constraint
// (gram.y:4217) as its action builds it: the column in Keys, NOT VALID and
// NO INHERIT as processCASbits sets them, and the constraint spanning from
// its first token, CONSTRAINT when it is named, to its last.
func TestNotNullTableConstraint(t *testing.T) {
	for _, tc := range []struct {
		sql                       string
		name, col                 string
		noInherit, skipValidation bool
		text                      string
	}{
		{sql: "ALTER TABLE t ADD NOT NULL a", col: "a", text: "NOT NULL a"},
		{sql: "ALTER TABLE t ADD CONSTRAINT c NOT NULL a NO INHERIT", name: "c", col: "a", noInherit: true, text: "CONSTRAINT c NOT NULL a NO INHERIT"},
		{sql: "ALTER TABLE t ADD NOT NULL \"A b\" NOT VALID", col: "A b", skipValidation: true, text: "NOT NULL \"A b\" NOT VALID"},
		{sql: "ALTER TABLE t ADD NOT NULL a NOT DEFERRABLE INITIALLY IMMEDIATE", col: "a", text: "NOT NULL a NOT DEFERRABLE INITIALLY IMMEDIATE"},
		{sql: "CREATE TABLE t (a int, NOT NULL a NO INHERIT NOT VALID)", col: "a", noInherit: true, skipValidation: true, text: "NOT NULL a NO INHERIT NOT VALID"},
		{sql: "CREATE TABLE t OF ty (CONSTRAINT c NOT NULL inherit)", name: "c", col: "inherit", text: "CONSTRAINT c NOT NULL inherit"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			var con *nodes.Constraint
			switch stmt := parseOneStmt(t, tc.sql).(type) {
			case *nodes.AlterTableStmt:
				cmd := stmt.Cmds.Items[0].(*nodes.AlterTableCmd)
				if nodes.AlterTableType(cmd.Subtype) != nodes.AT_AddConstraint {
					t.Fatalf("subtype %d, want AT_AddConstraint", cmd.Subtype)
				}
				con = cmd.Def.(*nodes.Constraint)
			case *nodes.CreateStmt:
				for _, elt := range stmt.TableElts.Items {
					if c, ok := elt.(*nodes.Constraint); ok {
						con = c
					}
				}
			}
			if con == nil || con.Contype != nodes.CONSTR_NOTNULL {
				t.Fatalf("constraint %+v, want a CONSTR_NOTNULL", con)
			}
			if con.Keys == nil || len(con.Keys.Items) != 1 || con.Keys.Items[0].(*nodes.String).Str != tc.col {
				t.Errorf("Keys %v, want [%s]", con.Keys, tc.col)
			}
			if con.Conname != tc.name || con.IsNoInherit != tc.noInherit || con.SkipValidation != tc.skipValidation || con.InitiallyValid == tc.skipValidation {
				t.Errorf("Conname=%q IsNoInherit=%t SkipValidation=%t InitiallyValid=%t, want %q %t %t %t",
					con.Conname, con.IsNoInherit, con.SkipValidation, con.InitiallyValid, tc.name, tc.noInherit, tc.skipValidation, !tc.skipValidation)
			}
			if con.IsEnforced || con.Deferrable {
				t.Errorf("IsEnforced=%t Deferrable=%t, want neither: processCASbits takes no place for them", con.IsEnforced, con.Deferrable)
			}
			if text := tc.sql[con.Loc.Start:con.Loc.End]; text != tc.text {
				t.Errorf("the constraint spans %q, want %q", text, tc.text)
			}
		})
	}
}

// TestNotNullColumnConstraint pins a column's NOT NULL opt_no_inherit
// (gram.y:3946): enforced and valid, as PostgreSQL 18's action sets it, and
// not inherited when NO INHERIT follows.
func TestNotNullColumnConstraint(t *testing.T) {
	for _, tc := range []struct {
		sql       string
		noInherit bool
		text      string
	}{
		{sql: "CREATE TABLE t (a int NOT NULL)", text: "NOT NULL"},
		{sql: "CREATE TABLE t (a int NOT NULL NO INHERIT DEFAULT 1)", noInherit: true, text: "NOT NULL NO INHERIT"},
		{sql: "CREATE TABLE t (a int CONSTRAINT c NOT NULL NO INHERIT)", noInherit: true, text: "CONSTRAINT c NOT NULL NO INHERIT"},
		{sql: "ALTER TABLE t ADD COLUMN a int NOT NULL NO INHERIT", noInherit: true, text: "NOT NULL NO INHERIT"},
		{sql: "CREATE DOMAIN d AS int NOT NULL NO INHERIT", noInherit: true, text: "NOT NULL NO INHERIT"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			var constraints *nodes.List
			switch stmt := parseOneStmt(t, tc.sql).(type) {
			case *nodes.CreateStmt:
				constraints = stmt.TableElts.Items[0].(*nodes.ColumnDef).Constraints
			case *nodes.AlterTableStmt:
				constraints = stmt.Cmds.Items[0].(*nodes.AlterTableCmd).Def.(*nodes.ColumnDef).Constraints
			case *nodes.CreateDomainStmt:
				constraints = stmt.Constraints
			}
			var con *nodes.Constraint
			for _, item := range constraints.Items {
				if c := item.(*nodes.Constraint); c.Contype == nodes.CONSTR_NOTNULL {
					con = c
				}
			}
			if con == nil {
				t.Fatal("no CONSTR_NOTNULL")
			}
			if con.IsNoInherit != tc.noInherit || !con.IsEnforced || !con.InitiallyValid || con.SkipValidation || con.Keys != nil {
				t.Errorf("IsNoInherit=%t IsEnforced=%t InitiallyValid=%t SkipValidation=%t Keys=%v, want %t true true false nil",
					con.IsNoInherit, con.IsEnforced, con.InitiallyValid, con.SkipValidation, con.Keys, tc.noInherit)
			}
			if text := tc.sql[con.Loc.Start:con.Loc.End]; text != tc.text {
				t.Errorf("the constraint spans %q, want %q", text, tc.text)
			}
		})
	}
}

// TestAlterConstraintInheritability pins ALTER CONSTRAINT's [NO] INHERIT:
// NO INHERIT is an attribute of ConstraintAttributeSpec, which processCASbits
// lets through (gram.y:2655), and INHERIT an alternative of its own, whose
// action sets nothing else (gram.y:2687).
func TestAlterConstraintInheritability(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want nodes.ATAlterConstraint
		text string
	}{
		{"ALTER TABLE t ALTER CONSTRAINT c NO INHERIT", nodes.ATAlterConstraint{Conname: "c", IsEnforced: true, AlterInheritability: true, Noinherit: true}, "c NO INHERIT"},
		{"ALTER TABLE t ALTER CONSTRAINT c INHERIT", nodes.ATAlterConstraint{Conname: "c", AlterInheritability: true}, "c INHERIT"},
		{"ALTER TABLE t ALTER CONSTRAINT c DEFERRABLE NO INHERIT", nodes.ATAlterConstraint{Conname: "c", IsEnforced: true, AlterDeferrability: true, Deferrable: true, AlterInheritability: true, Noinherit: true}, "c DEFERRABLE NO INHERIT"},
		{"ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED NO INHERIT", nodes.ATAlterConstraint{Conname: "c", AlterEnforceability: true, AlterInheritability: true, Noinherit: true}, "c NOT ENFORCED NO INHERIT"},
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

// TestNotNullConstraintsMatchPG holds PostgreSQL 18's NOT NULL table
// constraint, a column's NOT NULL NO INHERIT and ALTER CONSTRAINT's
// [NO] INHERIT to the parser pin's raw parser, with the neighbouring forms
// it refuses: the attributes processCASbits refuses, a domain's NOT NULL NO
// INHERIT, and the near-misses the grammar stops at.
func TestNotNullConstraintsMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		// The table constraint, wherever a table's elements or ALTER TABLE's
		// ADD stand. It takes NOT VALID and NO INHERIT.
		{"CREATE TABLE n (a int, NOT NULL a)", true},
		{"CREATE TABLE n (a int, CONSTRAINT c NOT NULL a NO INHERIT NOT VALID)", true},
		{"CREATE TABLE n (a int, NOT NULL a NOT VALID NO INHERIT NOT DEFERRABLE INITIALLY IMMEDIATE)", true},
		{"CREATE TABLE n (NOT NULL a, a int)", true},
		{"CREATE TABLE n OF ty (NOT NULL a NO INHERIT)", true},
		{"CREATE TABLE n PARTITION OF t (NOT NULL a) DEFAULT", true},
		{"CREATE FOREIGN TABLE n (a int, NOT NULL a) SERVER s", true},
		{"CREATE SCHEMA s CREATE TABLE n (a int, NOT NULL a)", true},
		{"ALTER TABLE ONLY t ADD NOT NULL a NOT VALID, ADD CONSTRAINT c NOT NULL b NO INHERIT", true},
		{"ALTER FOREIGN TABLE t ADD NOT NULL a", true},
		{"CREATE TABLE inherit (inherit int, NOT NULL inherit)", true},
		// The column is a ColId.
		{`CREATE TABLE n (a int, NOT NULL "A")`, true},
		{"CREATE TABLE n (a int, NOT NULL name)", true},
		{"CREATE TABLE n (a int, NOT NULL between)", true},
		{"CREATE TABLE n (a int, NOT NULL left)", false},
		{"CREATE TABLE n (a int, NOT NULL select)", false},
		{"CREATE TABLE n (a int, NOT NULL (a))", false},
		{"CREATE TABLE n (a int, NOT NULL a b)", false},
		{"ALTER TABLE t ADD NOT NULL a NOT", false},
		// processCASbits refuses the rest at the first attribute.
		{"CREATE TABLE n (a int, NOT NULL a DEFERRABLE)", false},                    // NOT NULL constraints cannot be marked DEFERRABLE
		{"CREATE TABLE n (a int, NOT NULL a NO INHERIT INITIALLY DEFERRED)", false}, // NOT NULL constraints cannot be marked DEFERRABLE
		{"CREATE TABLE n (a int, NOT NULL a ENFORCED)", false},                      // NOT NULL constraints cannot be marked ENFORCED
		{"CREATE TABLE n (a int, NOT NULL a NOT ENFORCED)", false},                  // NOT NULL constraints cannot be marked NOT ENFORCED
		{"ALTER TABLE t ADD CONSTRAINT c NOT NULL a NO INHERIT DEFERRABLE", false},  // NOT NULL constraints cannot be marked DEFERRABLE
		// ADD reads NOT as a constraint's, never as IF NOT EXISTS or a column.
		{"ALTER TABLE t ADD NOT EXISTS a int", false},
		{"ALTER TABLE t ADD COLUMN NOT NULL a", false},
		{"ALTER TABLE t ADD IF NOT EXISTS NOT NULL a", false},

		// A column's NOT NULL takes NO INHERIT, once.
		{"CREATE TABLE n (a int NOT NULL NO INHERIT)", true},
		{"CREATE TABLE n (a int CONSTRAINT c NOT NULL NO INHERIT DEFAULT 1)", true},
		{"ALTER TABLE t ADD COLUMN a int NOT NULL NO INHERIT", true},
		{"CREATE TABLE n OF ty (a WITH OPTIONS NOT NULL NO INHERIT)", true},
		{"CREATE FOREIGN TABLE n (a int NOT NULL NO INHERIT) SERVER s", true},
		{"CREATE DOMAIN d AS int CONSTRAINT c NOT NULL NO INHERIT", true},
		{"CREATE TABLE n (a int NOT NULL NO INHERIT NO INHERIT)", false},
		{"CREATE TABLE n (a int NOT NULL NO)", false},
		{"CREATE TABLE n (a int NOT NULL NO zzz)", false},
		{"CREATE TABLE n (a int NULL NO INHERIT)", false},
		{"CREATE TABLE n (a int NO INHERIT)", false},

		// ALTER CONSTRAINT: NO INHERIT among the attributes, INHERIT alone.
		{"ALTER TABLE t ALTER CONSTRAINT c INHERIT", true},
		{"ALTER TABLE t ALTER CONSTRAINT c NO INHERIT NO INHERIT", true},
		{"ALTER TABLE t ALTER CONSTRAINT c DEFERRABLE NO INHERIT", true},
		{"ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED NO INHERIT", true},
		{"ALTER TABLE t ALTER CONSTRAINT inherit INHERIT", true},
		{"ALTER TABLE t ALTER CONSTRAINT c INHERIT, ALTER CONSTRAINT d NO INHERIT", true},
		{"ALTER TABLE t ALTER CONSTRAINT c NO INHERIT NOT VALID", false}, // constraints cannot be altered to be NOT VALID
		{"ALTER TABLE t ALTER CONSTRAINT c INHERIT NO INHERIT", false},
		{"ALTER TABLE t ALTER CONSTRAINT c NO INHERIT INHERIT", false},
		{"ALTER TABLE t ALTER CONSTRAINT c INHERIT DEFERRABLE", false},
		{"ALTER TABLE t ALTER CONSTRAINT c INHERITS", false},
		{"ALTER TABLE t ALTER CONSTRAINT c NO", false},

		// A domain's NOT NULL takes none of the attributes but NOT
		// DEFERRABLE and INITIALLY IMMEDIATE; the refusal comes before the
		// token after the attributes.
		{"ALTER DOMAIN d ADD NOT NULL NO INHERIT", false},     // NOT NULL constraints cannot be marked NO INHERIT
		{"ALTER DOMAIN d ADD NOT NULL NO INHERIT zzz", false}, // NOT NULL constraints cannot be marked NO INHERIT
		{"ALTER DOMAIN d ADD NOT NULL NOT ENFORCED", false},   // NOT NULL constraints cannot be marked NOT ENFORCED
		{"ALTER DOMAIN d ADD NOT NULL NOT DEFERRABLE INITIALLY IMMEDIATE", true},
	})
}

// TestParseReleaseDomainNotNullNoInherit pins that a release before 18 takes
// NO INHERIT after ALTER DOMAIN ... ADD NOT NULL, which PostgreSQL 17.12's
// processCASbits let through, while 18's refuses it at the attribute (0A000,
// TestNotNullConstraintsMatchPG); NOT VALID stays refused at both releases.
func TestParseReleaseDomainNotNullNoInherit(t *testing.T) {
	for _, sql := range []string{
		"ALTER DOMAIN d ADD NOT NULL NO INHERIT",
		"ALTER DOMAIN d ADD CONSTRAINT c NOT NULL NO INHERIT",
	} {
		list, err := ParseRelease(sql, 17)
		if err != nil {
			t.Fatalf("ParseRelease(%q, 17): %v", sql, err)
		}
		con := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.AlterDomainStmt).Def.(*nodes.Constraint)
		if con.Contype != nodes.CONSTR_NOTNULL || !con.IsNoInherit {
			t.Errorf("ParseRelease(%q, 17): constraint %+v, want a NO INHERIT CONSTR_NOTNULL", sql, con)
		}
		var pe *ParseError
		if _, err := ParseRelease(sql, 18); !errors.As(err, &pe) || pe.Code != "0A000" {
			t.Errorf("ParseRelease(%q, 18) = %v, want the 0A000 refusal", sql, err)
		}
	}
	for _, release := range []int{17, 18} {
		var pe *ParseError
		if _, err := ParseRelease("ALTER DOMAIN d ADD NOT NULL NO INHERIT NOT VALID", release); !errors.As(err, &pe) || pe.Code != "0A000" {
			t.Errorf("ParseRelease(NOT VALID, %d) = %v, want the 0A000 refusal", release, err)
		}
	}
}
