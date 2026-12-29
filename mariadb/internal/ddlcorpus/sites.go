package ddlcorpus

import (
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/mysqlsource"
)

// parsers are the frames of a grammar's actions and of a syntax error: gdb
// names the parser, and not the rule.
var parsers = []string{"MYSQLparse (sql/sql_yacc.yy)", "ORAparse (sql/sql_yacc.yy)"}

// ReadSites reads the places that raise an error in the source tree at root.
// gdb names the function a place is in, so a row has that one frame, and
// those that handedOn gives it.
func ReadSites(root string) ([]ddlcorpus.SiteRow, error) {
	sites, err := mysqlsource.Inventory(root, func(string) bool { return true })
	if err != nil {
		return nil, err
	}
	var rows []ddlcorpus.SiteRow
	for _, s := range sites {
		r := s.Row()
		switch {
		case s.Rule != "" || s.Func == "yyerror":
			r.Frames = parsers
		case machinery[s.Func]:
			continue // it raises what its caller asks for
		default:
			own := s.Func + " (" + s.File + ")"
			r.Frames = []string{own}
			if r.Errno != 0 {
				r.Frames = append(r.Frames, handedOn[own]...)
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// handedOn are the frames an answer may name for the errors of a virtual
// method. It raises them by a jump, as its last act, so it is not on the
// stack, and the call that reached it names no function (gdb/symbols.py).
var handedOn = map[string][]string{
	"ha_sequence::print_error (sql/ha_sequence.cc)": {
		"Sql_cmd_truncate_table::handler_truncate (sql/sql_truncate.cc)",
		"copy_data_between_tables (sql/sql_table.cc)",
	},
}

// SiteFrame is the frame an answer's site names, as the rows of ReadSites
// name it; false for the site of a refusal the traced server died on.
func SiteFrame(site string) (string, bool) {
	return site, !strings.HasPrefix(site, "asserts ") && !strings.HasPrefix(site, "got signal ")
}
