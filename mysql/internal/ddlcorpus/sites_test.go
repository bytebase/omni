package ddlcorpus

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// TestReadSites: a grammar rule in grammar.tsv's scope puts its actions'
// sites in scope, and a code that is no constant reads as its expression.
func TestReadSites(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"share/messages_to_clients.txt": "start-error-number 1046\nER_NO_DB_ERROR\n  eng \"no\"\nER_SYNTAX_ERROR\n  eng \"no\"\n",
		"include/mysys_err.h":           "",
		"sql/sql_yacc.yy": "%%\nquery:\n  create { my_error(ER_NO_DB_ERROR, MYF(0)); }\n| select\n;\n" +
			"create:\n  CREATE_SYM { my_error(ER_SYNTAX_ERROR, MYF(0)); }\n;\nselect:\n  SELECT_SYM { my_error(ER_SYNTAX_ERROR, MYF(0)); }\n;\n%%\n",
		"sql/sql_table.cc": "bool f(int code) {\n  DBUG_TRACE;\n  my_error(code, MYF(0));\n  return true;\n}\n",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := ReadSites(root, &ddlcorpus.Scope{Roots: []string{"create"}})
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		file, fn, err string
		errno         int
		in            bool
	}
	got := map[row]bool{}
	for _, r := range rows {
		got[row{r.File, r.Func, r.Error, r.Errno, r.InScope}] = true
	}
	want := map[row]bool{
		{"sql/sql_yacc.yy", "rule:query", "ER_NO_DB_ERROR", 1046, false}:   true,
		{"sql/sql_yacc.yy", "rule:create", "ER_SYNTAX_ERROR", 1047, true}:  true,
		{"sql/sql_yacc.yy", "rule:select", "ER_SYNTAX_ERROR", 1047, false}: true,
		{"sql/sql_table.cc", "f", "code", 0, false}:                        true,
	}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(row{})); diff != "" {
		t.Errorf("sites (-want +got):\n%s", diff)
	}
}

func TestSiteFrame(t *testing.T) {
	if f, ok := SiteFrame("bool Sql_cmd_create_trigger::execute (sql_trigger.cc)"); f != "Sql_cmd_create_trigger::execute (sql_trigger.cc)" || !ok {
		t.Errorf("a site reads as %q, %v", f, ok)
	}
	if _, ok := SiteFrame(crashSite + "got signal 11 (?)"); ok {
		t.Error("a crash reads as a raise")
	}
}
