package parser

import (
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestTemporalKeyConstraint pins PostgreSQL 18's WITHOUT OVERLAPS on a table's
// PRIMARY KEY or UNIQUE constraint (gram.y:4230 and gram.y:4265 at REL_18_7)
// as its action builds it: the period's column stays the last of Keys and
// without_overlaps is set; the constraint spans its whole text.
func TestTemporalKeyConstraint(t *testing.T) {
	for _, tc := range []struct {
		sql             string
		contype         nodes.ConstrType
		keys            string
		withoutOverlaps bool
		text            string
	}{
		{sql: "ALTER TABLE t ADD PRIMARY KEY (a, b WITHOUT OVERLAPS)", contype: nodes.CONSTR_PRIMARY, keys: "a,b", withoutOverlaps: true, text: "PRIMARY KEY (a, b WITHOUT OVERLAPS)"},
		{sql: "ALTER TABLE t ADD CONSTRAINT c UNIQUE NULLS NOT DISTINCT (a, b WITHOUT OVERLAPS) INCLUDE (x) DEFERRABLE", contype: nodes.CONSTR_UNIQUE, keys: "a,b", withoutOverlaps: true, text: "CONSTRAINT c UNIQUE NULLS NOT DISTINCT (a, b WITHOUT OVERLAPS) INCLUDE (x) DEFERRABLE"},
		{sql: "CREATE TABLE t (a int, b daterange, UNIQUE (b WITHOUT OVERLAPS))", contype: nodes.CONSTR_UNIQUE, keys: "b", withoutOverlaps: true, text: "UNIQUE (b WITHOUT OVERLAPS)"},
		{sql: "CREATE TABLE t (a int, without int, PRIMARY KEY (a, without))", contype: nodes.CONSTR_PRIMARY, keys: "a,without", text: "PRIMARY KEY (a, without)"},
		{sql: "CREATE TABLE t (without int, b int, PRIMARY KEY (without WITHOUT OVERLAPS))", contype: nodes.CONSTR_PRIMARY, keys: "without", withoutOverlaps: true, text: "PRIMARY KEY (without WITHOUT OVERLAPS)"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			con := onlyTableConstraint(t, tc.sql)
			if con.Contype != tc.contype {
				t.Fatalf("contype %d, want %d", con.Contype, tc.contype)
			}
			if got := strings.Join(stringItems(con.Keys), ","); got != tc.keys {
				t.Errorf("Keys %s, want %s", got, tc.keys)
			}
			if con.WithoutOverlaps != tc.withoutOverlaps {
				t.Errorf("WithoutOverlaps %t, want %t", con.WithoutOverlaps, tc.withoutOverlaps)
			}
			if text := tc.sql[con.Loc.Start:con.Loc.End]; text != tc.text {
				t.Errorf("the constraint spans %q, want %q", text, tc.text)
			}
		})
	}
}

// TestTemporalForeignKey pins PostgreSQL 18's PERIOD in a table's FOREIGN KEY
// (gram.y:4319 at REL_18_7): the period's column is appended to fk_attrs or
// pk_attrs, and fk_with_period or pk_with_period records it. PERIOD before
// ',' or ')' is a column's name.
func TestTemporalForeignKey(t *testing.T) {
	for _, tc := range []struct {
		sql                        string
		fkAttrs, pkAttrs           string
		fkWithPeriod, pkWithPeriod bool
		text                       string
	}{
		{sql: "ALTER TABLE t ADD FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b)", fkAttrs: "a,b", pkAttrs: "a,b", fkWithPeriod: true, pkWithPeriod: true, text: "FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b)"},
		{sql: "ALTER TABLE t ADD CONSTRAINT c FOREIGN KEY (a, PERIOD b) REFERENCES p NOT VALID", fkAttrs: "a,b", fkWithPeriod: true, text: "CONSTRAINT c FOREIGN KEY (a, PERIOD b) REFERENCES p NOT VALID"},
		{sql: "ALTER TABLE t ADD FOREIGN KEY (a, b) REFERENCES p (a, PERIOD b)", fkAttrs: "a,b", pkAttrs: "a,b", pkWithPeriod: true, text: "FOREIGN KEY (a, b) REFERENCES p (a, PERIOD b)"},
		{sql: "ALTER TABLE t ADD FOREIGN KEY (a, period) REFERENCES p (a, period)", fkAttrs: "a,period", pkAttrs: "a,period", text: "FOREIGN KEY (a, period) REFERENCES p (a, period)"},
		{sql: "ALTER TABLE t ADD FOREIGN KEY (period, PERIOD period) REFERENCES p", fkAttrs: "period,period", fkWithPeriod: true, text: "FOREIGN KEY (period, PERIOD period) REFERENCES p"},
		{sql: "CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, period, PERIOD \"B\") REFERENCES p ON DELETE NO ACTION)", fkAttrs: "a,period,B", fkWithPeriod: true, text: "FOREIGN KEY (a, period, PERIOD \"B\") REFERENCES p ON DELETE NO ACTION"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			con := onlyTableConstraint(t, tc.sql)
			if con.Contype != nodes.CONSTR_FOREIGN {
				t.Fatalf("contype %d, want CONSTR_FOREIGN", con.Contype)
			}
			if got := strings.Join(stringItems(con.FkAttrs), ","); got != tc.fkAttrs {
				t.Errorf("FkAttrs %s, want %s", got, tc.fkAttrs)
			}
			if got := strings.Join(stringItems(con.PkAttrs), ","); got != tc.pkAttrs {
				t.Errorf("PkAttrs %s, want %s", got, tc.pkAttrs)
			}
			if con.FkWithPeriod != tc.fkWithPeriod || con.PkWithPeriod != tc.pkWithPeriod {
				t.Errorf("FkWithPeriod=%t PkWithPeriod=%t, want %t %t", con.FkWithPeriod, con.PkWithPeriod, tc.fkWithPeriod, tc.pkWithPeriod)
			}
			if text := tc.sql[con.Loc.Start:con.Loc.End]; text != tc.text {
				t.Errorf("the constraint spans %q, want %q", text, tc.text)
			}
		})
	}
}

// onlyTableConstraint returns the one table constraint sql adds, by ALTER
// TABLE ... ADD or in CREATE TABLE's elements.
func onlyTableConstraint(t *testing.T, sql string) *nodes.Constraint {
	t.Helper()
	var found []*nodes.Constraint
	switch stmt := parseOneStmt(t, sql).(type) {
	case *nodes.AlterTableStmt:
		for _, item := range stmt.Cmds.Items {
			if con, ok := item.(*nodes.AlterTableCmd).Def.(*nodes.Constraint); ok {
				found = append(found, con)
			}
		}
	case *nodes.CreateStmt:
		for _, elt := range stmt.TableElts.Items {
			if con, ok := elt.(*nodes.Constraint); ok {
				found = append(found, con)
			}
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d table constraints, want 1", len(found))
	}
	return found[0]
}

// stringItems returns the names a list of String nodes holds.
func stringItems(list *nodes.List) []string {
	if list == nil {
		return nil
	}
	names := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		names = append(names, item.(*nodes.String).Str)
	}
	return names
}

// TestTemporalConstraintsMatchPG holds the parser to PostgreSQL 18's raw
// parser on WITHOUT OVERLAPS and PERIOD (opt_without_overlaps,
// optionalPeriodName and opt_column_and_period_list), wherever gram.y takes
// them and the near-misses around them.
func TestTemporalConstraintsMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		// WITHOUT OVERLAPS ends a key's column list, in every statement a
		// table constraint stands in.
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT OVERLAPS))", true},
		{"CREATE TABLE t (a int, b daterange, UNIQUE (a, b WITHOUT OVERLAPS))", true},
		{"CREATE TABLE t (a int, b daterange, UNIQUE NULLS NOT DISTINCT (a, b WITHOUT OVERLAPS) INCLUDE (a) WITH (fillfactor=1) USING INDEX TABLESPACE x DEFERRABLE)", true},
		{"CREATE TABLE t (a int, b daterange, CONSTRAINT c PRIMARY KEY (b WITHOUT OVERLAPS))", true},
		{"ALTER TABLE t ADD PRIMARY KEY (a, b WITHOUT OVERLAPS)", true},
		{"ALTER TABLE ONLY t ADD CONSTRAINT c UNIQUE (a, b WITHOUT OVERLAPS), ADD PRIMARY KEY (a, b WITHOUT OVERLAPS)", true},
		{"CREATE TABLE t PARTITION OF p (PRIMARY KEY (a, b WITHOUT OVERLAPS)) DEFAULT", true},
		{"CREATE TABLE t OF ty (UNIQUE (a, b WITHOUT OVERLAPS))", true},
		{"CREATE FOREIGN TABLE t (a int, b daterange, UNIQUE (a, b WITHOUT OVERLAPS)) SERVER s", true},
		{"CREATE SCHEMA s CREATE TABLE t (a int, b daterange, UNIQUE (a, b WITHOUT OVERLAPS))", true},
		// WITHOUT is unreserved: a column's name anywhere a name stands.
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, without))", true},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (without WITHOUT OVERLAPS))", true},
		// Only the last column, only once, only WITHOUT OVERLAPS.
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a WITHOUT OVERLAPS, b))", false},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT OVERLAPS, c))", false},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT OVERLAPS WITHOUT OVERLAPS))", false},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT))", false},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b OVERLAPS))", false},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (WITHOUT OVERLAPS))", false},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, overlaps))", false},
		{"ALTER TABLE t ADD UNIQUE (a WITHOUT OVERLAPS", false},
		// WITHOUT before TIME is the lexer's WITHOUT_LA, which the clause
		// does not take.
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT TIME ZONE))", false},
		// Nowhere else: a column's key, EXCLUDE, an existing index, a
		// foreign key.
		{"CREATE TABLE t (a int PRIMARY KEY (a WITHOUT OVERLAPS))", false},
		{"CREATE TABLE t (a int, b daterange, EXCLUDE USING gist (a WITH =, b WITHOUT OVERLAPS))", false},
		{"CREATE TABLE t (a int, b daterange, PRIMARY KEY USING INDEX i WITHOUT OVERLAPS)", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b WITHOUT OVERLAPS) REFERENCES p)", false},
		// processCASbits refuses a key's NOT VALID and NOT ENFORCED as ever.
		{"ALTER TABLE t ADD CONSTRAINT c UNIQUE (a, b WITHOUT OVERLAPS) NOT VALID", false},
		{"ALTER TABLE t ADD CONSTRAINT c UNIQUE (a, b WITHOUT OVERLAPS) NOT ENFORCED", false},
		// PERIOD ends a foreign key's referencing list, its referenced list,
		// or both.
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b))", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p)", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, b) REFERENCES p (a, PERIOD b))", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b) MATCH FULL ON DELETE CASCADE DEFERRABLE NOT VALID)", true},
		{"ALTER TABLE t ADD FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b) NOT ENFORCED", true},
		{"ALTER TABLE t ADD CONSTRAINT c FOREIGN KEY (a, PERIOD b) REFERENCES p ON DELETE SET NULL (a)", true},
		{`CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD "b") REFERENCES p)`, true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD between) REFERENCES p)", true},
		// PERIOD is unreserved: before ',' or ')' it is a column's name.
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (period) REFERENCES p)", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, period) REFERENCES p (a, period))", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, period, PERIOD b) REFERENCES p)", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD period) REFERENCES p)", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD) REFERENCES p (a, PERIOD))", true},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD))", true},
		// The period follows a comma, ends the list, and names a ColId.
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (PERIOD b) REFERENCES p)", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (PERIOD b))", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a PERIOD b))", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b, c) REFERENCES p)", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD) REFERENCES p (a, PERIOD b, c))", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD PERIOD b) REFERENCES p)", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD left) REFERENCES p)", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD select) REFERENCES p)", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD 1) REFERENCES p)", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b zzz))", false},
		{"CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a,))", false},
		{"ALTER TABLE t ADD FOREIGN KEY (a, PERIOD", false},
		// Nowhere else: a column's REFERENCES, a key's column list.
		{"CREATE TABLE t (a int, b daterange REFERENCES p (a, PERIOD b))", false},
		{"CREATE TABLE t (a int, b daterange, UNIQUE (a, PERIOD b))", false},
	})
}
