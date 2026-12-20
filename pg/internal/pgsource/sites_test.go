package pgsource

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// A want is a site a release must hold, found by function and format.
type want struct {
	function, format string
	name, via        string
	sqlstate         string
	ddl              bool
}

// A reported error is one the pinned server reported, with psql's
// VERBOSITY=verbose LOCATION line, and the site it must resolve to.
type reported struct {
	file      string
	line      int
	routine   string
	message   string
	name      string // the site's name
	format    string // its format
	statement string // what provoked it, for the reader
}

var siteWants = map[string][]want{
	"REL_12_22": {
		{"RangeVarGetRelidExtended", `relation "%s" does not exist`, "RangeVarGetRelidExtended", "ereport-elevel", "42P01", true},
		{"renameatt_check", `"%s" is not a table, view, materialized view, composite type, index, or foreign table`, "renameatt_check", "ereport", "42809", true},
		{"renameatt_check", `cannot rename column of typed table`, "renameatt_check", "ereport", "42809", true},
		{"DefineCollation", `parameter "lc_collate" must be specified`, "DefineCollation", "ereport", "42P17", true},
		{"DefineCollation", `parameter "lc_ctype" must be specified`, "DefineCollation", "ereport", "42P17", true},
		{"ATExecAttachPartitionIdx", `cannot attach index "%s" as a partition of index "%s"`, "ATExecAttachPartitionIdx#1", "ereport", "55000", true},
		{"ATExecAttachPartitionIdx", `cannot attach index "%s" as a partition of index "%s"`, "ATExecAttachPartitionIdx#4", "ereport", "42P17", true},
		{"DropErrorMsgNonExistent", `table "%s" does not exist`, "DropErrorMsgNonExistent", "table:DropErrorMsgNonExistent", "42P01", true},
		{"DropErrorMsgNonExistent", `index "%s" does not exist`, "DropErrorMsgNonExistent", "table:DropErrorMsgNonExistent", "42704", true},
		{"DropErrorMsgWrongType", `"%s" is not a view`, "DropErrorMsgWrongType", "table:DropErrorMsgWrongType", "42809", true},
		{"ATWrongRelkindError", `"%s" is not a table or view`, "ATWrongRelkindError", "table:ATWrongRelkindError", "42809", true},
		{"aclcheck_error", `must be owner of table %s`, "aclcheck_error", "table:aclcheck_error", "42501", true},
		{"check_agglevels_and_constraints", `aggregate functions are not allowed in check constraints`, "check_agglevels_and_constraints", "table:check_agglevels_and_constraints", "42803", true},
		{"base_yyparse", `duplicate trigger events specified`, "base_yyparse", "parser_yyerror", "42601", true},
		{"processCASbits", `%s constraints cannot be marked NOT VALID`, "processCASbits", "ereport", "0A000", true},
		{"core_yylex", `unterminated quoted string`, "core_yylex", "scanner_yyerror", "42601", false},
		{"scanner_yyerror", `%s at or near "%s"`, "scanner_yyerror", "ereport", "42601", false},
		{"ATExecDropColumn", `cannot drop inherited column "%s"`, "ATExecDropColumn", "ereport", "42P16", true},
		{"heap_create_with_catalog", `relation "%s" already exists`, "heap_create_with_catalog", "ereport", "42P07", true},
	},
	"REL_18_7": {
		{"RangeVarGetRelidExtended", `relation "%s" does not exist`, "RangeVarGetRelidExtended", "ereport-elevel", "42P01", true},
		{"renameatt_check", `cannot rename columns of relation "%s"`, "renameatt_check", "ereport", "42809", true},
		{"renameatt_check", `cannot rename column of typed table`, "renameatt_check", "ereport", "42809", true},
		{"DefineCollation", `parameter "%s" must be specified`, "DefineCollation#1", "ereport", "42P17", true},
		{"DefineCollation", `parameter "%s" must be specified`, "DefineCollation#4", "ereport", "42P17", true},
		{"ATExecAttachPartitionIdx", `cannot attach index "%s" as a partition of index "%s"`, "ATExecAttachPartitionIdx#1", "ereport", "55000", true},
		{"ATExecAttachPartitionIdx", `cannot attach index "%s" as a partition of index "%s"`, "ATExecAttachPartitionIdx#4", "ereport", "42P17", true},
		{"DropErrorMsgNonExistent", `table "%s" does not exist`, "DropErrorMsgNonExistent", "table:DropErrorMsgNonExistent", "42P01", true},
		{"DropErrorMsgNonExistent", `index "%s" does not exist`, "DropErrorMsgNonExistent", "table:DropErrorMsgNonExistent", "42704", true},
		{"DropErrorMsgWrongType", `"%s" is not a view`, "DropErrorMsgWrongType", "table:DropErrorMsgWrongType", "42809", true},
		{"aclcheck_error", `must be owner of table %s`, "aclcheck_error", "table:aclcheck_error", "42501", true},
		{"check_agglevels_and_constraints", `aggregate functions are not allowed in check constraints`, "check_agglevels_and_constraints", "table:check_agglevels_and_constraints", "42803", true},
		{"base_yyparse", `duplicate trigger events specified`, "base_yyparse", "parser_yyerror", "42601", true},
		{"processCASbits", `%s constraints cannot be marked NOT VALID`, "processCASbits", "ereport", "0A000", true},
		{"core_yylex", `unterminated quoted string`, "core_yylex", "scanner_yyerror", "42601", false},
		{"scanner_yyerror", `%s at or near "%s"`, "scanner_yyerror", "ereport", "42601", false},
		{"ATExecDropColumn", `cannot drop inherited column "%s"`, "ATExecDropColumn", "ereport", "42P16", true},
		{"heap_create_with_catalog", `relation "%s" already exists`, "heap_create_with_catalog", "ereport", "42P07", true},
	},
}

// locatedErrors are what postgres:12.22-alpine and postgres:18.7-alpine
// reported (psql -v VERBOSITY=verbose, LOCATION lines) for a few statements.
// Their lines are the first line of each ereport call.
var locatedErrors = map[string][]reported{
	"REL_12_22": {
		{"tablecmds.c", 11054, "ATPrepAlterColumnType", `column "zz" of relation "t" does not exist`, "ATPrepAlterColumnType#1", `column "%s" of relation "%s" does not exist`, "ALTER TABLE t ALTER COLUMN zz TYPE text"},
		{"tablecmds.c", 7680, "ATExecDropColumn", `column "zz" of relation "t" does not exist`, "ATExecDropColumn", `column "%s" of relation "%s" does not exist`, "ALTER TABLE t DROP COLUMN zz"},
		{"collationcmds.c", 187, "DefineCollation", `parameter "lc_collate" must be specified`, "DefineCollation", `parameter "lc_collate" must be specified`, "CREATE COLLATION c1 (lc_ctype = 'C')"},
		{"tablecmds.c", 1192, "DropErrorMsgNonExistent", `table "nosuch" does not exist`, "DropErrorMsgNonExistent", `table "%s" does not exist`, "DROP TABLE nosuch"},
		{"scan.l", 1145, "scanner_yyerror", `duplicate trigger events specified at or near "insert"`, "base_yyparse", `duplicate trigger events specified`, "CREATE TRIGGER tr AFTER INSERT OR INSERT ON t EXECUTE FUNCTION f()"},
		{"int.c", 822, "int4div", `division by zero`, "int4div", `division by zero`, "SELECT 1/0"},
	},
	"REL_18_7": {
		{"parse_utilcmd.c", 3679, "transformAlterTableStmt", `column "zz" of relation "t" does not exist`, "transformAlterTableStmt#1", `column "%s" of relation "%s" does not exist`, "ALTER TABLE t ALTER COLUMN zz TYPE text"},
		{"tablecmds.c", 9955, "ATExecDropColumn", `column "zz" of relation "t" does not exist`, "ATExecDropColumn", `column "%s" of relation "%s" does not exist`, "ALTER TABLE t DROP COLUMN zz"},
		{"collationcmds.c", 262, "DefineCollation", `parameter "lc_collate" must be specified`, "DefineCollation#2", `parameter "%s" must be specified`, "CREATE COLLATION c1 (lc_ctype = 'C')"},
		{"tablecmds.c", 1513, "DropErrorMsgNonExistent", `table "nosuch" does not exist`, "DropErrorMsgNonExistent", `table "%s" does not exist`, "DROP TABLE nosuch"},
		{"parse_relation.c", 1498, "parserOpenTable", `relation "nosuch" does not exist`, "parserOpenTable#2", `relation "%s" does not exist`, "SELECT * FROM nosuch"},
		{"tablecmds.c", 3960, "renameatt_internal", `column "zz" does not exist`, "renameatt_internal", `column "%s" does not exist`, "ALTER TABLE t RENAME COLUMN zz TO y"},
		{"scan.l", 1236, "scanner_yyerror", `duplicate trigger events specified at or near "insert"`, "base_yyparse", `duplicate trigger events specified`, "CREATE TRIGGER tr AFTER INSERT OR INSERT ON t EXECUTE FUNCTION f()"},
	},
}

var vias = []string{"ereport", "ereport-elevel", "elog", "errsave", "parser_yyerror", "scanner_yyerror", "plpgsql_yyerror"}

func TestSites(t *testing.T) {
	for _, tag := range []string{"REL_12_22", "REL_18_7"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			sites, err := Sites(Tree(t, tag))
			if err != nil {
				t.Fatal(err)
			}
			keys := map[string]Site{}
			for _, s := range sites {
				if prev, dup := keys[s.Key()]; dup {
					t.Errorf("%s names two sites: %s:%d and %s:%d", s.Name, prev.File, prev.StartLine, s.File, s.StartLine)
				}
				keys[s.Key()] = s
				if s.Function == "" {
					t.Errorf("%s:%d: no function", s.File, s.StartLine)
				}
				if s.SQLSTATE != "" && len(s.SQLSTATE) != 5 {
					t.Errorf("%s:%d: SQLSTATE %q", s.File, s.StartLine, s.SQLSTATE)
				}
				if !slices.Contains(vias, s.Via) && s.Via != "table:"+s.Function {
					t.Errorf("%s:%d: via %q", s.File, s.StartLine, s.Via)
				}
				if s.EndLine < s.StartLine {
					t.Errorf("%s:%d: ends at %d", s.File, s.StartLine, s.EndLine)
				}
			}
			for _, w := range siteWants[tag] {
				var found []Site
				for _, s := range sites {
					if s.Function == w.function && slices.Contains(s.Formats, w.format) && s.Name == w.name {
						found = append(found, s)
					}
				}
				if len(found) != 1 {
					t.Errorf("%s %q: %d sites named %s, want 1", w.function, w.format, len(found), w.name)
					continue
				}
				s := found[0]
				if s.Via != w.via || s.SQLSTATE != w.sqlstate || s.DDL != w.ddl {
					t.Errorf("%s %q: via %s, SQLSTATE %s, DDL %v; want %s, %s, %v", s.Name, w.format, s.Via, s.SQLSTATE, s.DDL, w.via, w.sqlstate, w.ddl)
				}
			}

			x := NewIndex(sites)
			// every site a call raises resolves from either end of its span
			for _, s := range sites {
				if strings.HasPrefix(s.Via, "table:") {
					continue
				}
				for _, line := range []int{s.StartLine, s.EndLine} {
					got, ok := x.Resolve(path.Base(s.File), line, s.Function)
					if !ok || got.Key() != s.Key() {
						t.Errorf("Resolve(%s, %d, %s) = %s, %v; want %s", path.Base(s.File), line, s.Function, got.Name, ok, s.Name)
					}
				}
			}
			for _, e := range locatedErrors[tag] {
				got, ok := x.ResolveMessage(e.file, e.line, e.routine, e.message)
				if !ok || got.Name != e.name || !slices.Contains(got.Formats, e.format) {
					t.Errorf("%s: ResolveMessage(%s, %d, %s) = %s %q, %v; want %s %q", e.statement, e.file, e.line, e.routine, got.Name, got.Formats, ok, e.name, e.format)
				}
			}
			if _, ok := x.Resolve("tablecmds.c", 1, "ATExecDropColumn"); ok {
				t.Error("Resolve found a site outside every span")
			}
		})
	}
}
