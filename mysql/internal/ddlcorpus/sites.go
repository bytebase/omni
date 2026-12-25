package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
	"github.com/bytebase/omni/enginetest/mysqlsource"
)

// grammarFile is the grammar's path in the source, whose rules
// grammar.tsv's scope holds.
const grammarFile = "sql/sql_yacc.yy"

// ReadSites reads the places that raise an error in the source tree at root.
// The actions of the grammar rules in grammar.tsv's scope are in scope.
func ReadSites(root string, scope *ddlcorpus.Scope) ([]ddlcorpus.SiteRow, error) {
	sites, err := mysqlsource.Inventory(root, func(string) bool { return true })
	if err != nil {
		return nil, err
	}
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(grammarFile)))
	if err != nil {
		return nil, err
	}
	g, err := grammar.ReadBisonRules(string(src))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", grammarFile, err)
	}
	forms, _ := scope.Forms(g)
	rules := map[string]bool{}
	for _, f := range forms {
		rule, _, _ := strings.Cut(f, ":")
		rules[rule] = true
	}
	rows := make([]ddlcorpus.SiteRow, len(sites))
	for i, s := range sites {
		rows[i] = s.Row()
		rows[i].InScope = s.File == grammarFile && rules[s.Rule]
	}
	return rows, nil
}

// SiteFrame is the frame an answer's site names, as the rows of ReadSites
// name it; false for the site of a refusal the debug build died on.
func SiteFrame(site string) (string, bool) {
	return mysqlsource.FrameKey(site), !strings.HasPrefix(site, crashSite)
}
