package v1review

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/pg/ast"
)

// ProbeSessionSettings returns, for each index in want, the SET ROLE,
// SET search_path and RESET ALL statements a live probe of stmts[i] replays
// first, in script order. texts[i] is the text of stmts[i] as the probe runs
// it. A statement's own setting counts toward its own index.
func ProbeSessionSettings(stmts []ast.Node, texts []string, want []int) map[int][]string {
	wanted := make(map[int]bool, len(want))
	for _, i := range want {
		wanted[i] = true
	}
	result := make(map[int][]string, len(want))
	var settings sessionSettings
	for i, node := range stmts {
		settings.add(unwrapRaw(node), texts[i])
		if wanted[i] {
			result[i] = settings.statements()
		}
	}
	return result
}

// sessionSettings replays the settings of a script in order: a ROLLBACK drops
// the settings made in its transaction, and a transaction's end drops its
// SET LOCAL settings.
type sessionSettings struct {
	settings         []sessionSetting
	transactionStart int
	inTransaction    bool
}

type sessionSetting struct {
	name  string
	text  string
	local bool
}

func (s *sessionSettings) add(node ast.Node, text string) {
	switch n := node.(type) {
	case *ast.VariableSetStmt:
		if isRoleOrSearchPathSet(n) {
			// SET ... FROM CURRENT keeps the SET LOCAL value of its setting past the transaction.
			if n.Kind == ast.VAR_SET_CURRENT && !n.IsLocal {
				for i := range s.settings {
					if strings.EqualFold(s.settings[i].name, n.Name) {
						s.settings[i].local = false
					}
				}
			}
			s.settings = append(s.settings, sessionSetting{name: n.Name, text: text, local: n.IsLocal})
		}
	case *ast.DiscardStmt:
		if n.Target == ast.DISCARD_ALL {
			s.settings, s.transactionStart = nil, 0
		}
	case *ast.TransactionStmt:
		switch n.Kind {
		case ast.TRANS_STMT_BEGIN, ast.TRANS_STMT_START:
			// A BEGIN inside a transaction only warns.
			if !s.inTransaction {
				s.transactionStart, s.inTransaction = len(s.settings), true
			}
		case ast.TRANS_STMT_COMMIT, ast.TRANS_STMT_ROLLBACK:
			// A ROLLBACK outside a transaction only warns.
			if n.Kind == ast.TRANS_STMT_ROLLBACK && s.inTransaction {
				s.settings = s.settings[:s.transactionStart]
			}
			s.settings = slices.DeleteFunc(s.settings, func(setting sessionSetting) bool { return setting.local })
			s.transactionStart, s.inTransaction = len(s.settings), n.Chain
		default:
		}
	default:
	}
}

func (s *sessionSettings) statements() []string {
	var statements []string
	for _, setting := range s.settings {
		statements = append(statements, setting.text)
	}
	return statements
}

func isRoleOrSearchPathSet(stmt *ast.VariableSetStmt) bool {
	if stmt == nil {
		return false
	}
	name := strings.ToLower(stmt.Name)
	return name == "role" || name == "search_path" || stmt.Kind == ast.VAR_RESET_ALL
}
