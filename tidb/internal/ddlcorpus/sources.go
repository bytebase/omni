package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
	"github.com/bytebase/omni/tidb/internal/tidbsource"
)

// sourcePackages are the packages of a release's source whose errors a DDL
// statement's refusal can be: DDL's own, and what reads its names, types,
// character sets and expressions.
var sourcePackages = []string{
	"ddl", "executor", "planner/core", "infoschema", "meta", "table", "table/tables",
	"parser", "parser/ast", "parser/charset", "util", "util/collate", "expression", "types", "domain",
}

// ReadSites reads the places that raise an error in a release's source, whose
// tarball sources names. The actions of the grammar rules in grammar.tsv's
// scope are in scope.
func ReadSites(t testing.TB, sources string, release ddlcorpus.Version, scope *ddlcorpus.Scope) ([]ddlcorpus.SiteRow, error) {
	r, err := releaseOf(release)
	if err != nil {
		return nil, err
	}
	root := t.TempDir()
	if err := extract(enginetest.Fetched(t, sources, r.source), "", root); err != nil {
		return nil, fmt.Errorf("%s: %w", r.source, err)
	}
	return readSites(root, r.parser, scope)
}

func readSites(root, parser string, scope *ddlcorpus.Scope) ([]ddlcorpus.SiteRow, error) {
	sites, err := tidbsource.Sites(root, sourcePackages)
	if err != nil {
		return nil, err
	}
	y, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(parser), "parser.y"))
	if err != nil {
		return nil, err
	}
	g, err := grammar.ReadBisonRules(string(y))
	if err != nil {
		return nil, err
	}
	forms, _ := scope.Forms(g)
	rules := map[string]bool{}
	for _, f := range forms {
		rule, _, _ := strings.Cut(f, ":")
		rules[tidbsource.RulePrefix+rule] = true
	}
	rows := make([]ddlcorpus.SiteRow, len(sites))
	for i, s := range sites {
		rows[i] = s.Row()
		rows[i].InScope = rules[s.Func]
	}
	return rows, nil
}

// closure is what a stack writes of a function within a function.
var closure = regexp.MustCompile(`(?:\.func\d+|\.\d+|\.gowrap\d+|\.deferwrap\d+)+( \()`)

// SiteFrame is the frame an answer's site names, as the rows of ReadSites
// name it: a closure's is its function's.
func SiteFrame(site string) (string, bool) { return closure.ReplaceAllString(site, "$1"), true }

// WaiverClasses are why a site may go unreached, the class a waiver names.
var WaiverClasses = map[string]string{
	"privilege":   "refuses a user without a privilege; the corpus runs as root",
	"setting":     "needs a server setting or option no recording starts with",
	"cluster":     "needs TiKV, PD or TiFlash, or a second TiDB server",
	"fault":       "needs a failure: memory, a write, a lost or damaged definition",
	"concurrency": "needs another session: a lock, a wait, a cancelled job",
	"scope":       "raised for an object or statement outside the corpus",
	"internal":    "guards an invariant the server's own callers keep",
	"upgrade":     "needs an object an older release made",
	"unlogged":    "a case reaches it, which the row names; the server logs no stack of this error",
	"gap":         "a case could reach it; none does yet",
}
