package ddlcorpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/mariadb/internal/testcontainer"
	"github.com/google/go-cmp/cmp"
)

func TestParseRaised(t *testing.T) {
	got, err := parseRaised("1064 1f 7f0000000000zz a0\n\n-1005 b0\n")
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]raised{{1064, false, []uint64{0x1f, 0, 0xa0}}, {1005, true, []uint64{0xb0}}}, got, cmp.AllowUnexported(raised{})); d != "" {
		t.Error(d)
	}
	if _, err := parseRaised("Python Exception\n"); err == nil {
		t.Error("read what is no error's line")
	}
}

func TestSiteOf(t *testing.T) {
	// Each address names one stack, the way symbols.py would.
	stacks := map[uint64][]frame{}
	stack := func(fns ...string) []uint64 {
		pc := uint64(len(stacks) + 1)
		for i, f := range fns {
			fr := frame{fn: f, file: "sql/" + f + ".cc"}
			if i == 0 {
				fr.line = 7
			}
			stacks[pc] = append(stacks[pc], fr)
		}
		return []uint64{pc}
	}
	name := func(pcs []uint64) ([]frame, error) { return stacks[pcs[0]], nil }

	raise := []string{"Diagnostics_area::set_error_status", "THD::raise_condition", "my_error"}
	first := raised{1005, false, stack(append(raise, "create", "mysql_alter_table", "dispatch_command", "do_command", "start_thread")...)}
	last := raised{1022, false, stack(append(raise, "check_key", "mysql_alter_table", "dispatch_command")...)}
	copied := raised{1005, false, stack("Diagnostics_area::set_error_status", "copy_error", "dispatch_command")}
	other := raised{1022, false, stack("Diagnostics_area::set_error_status", "copy_error", "dispatch_command")}

	kept := raised{1050, true, stack("Postponed_error_handler::handle_condition", "THD::handle_condition", "THD::raise_condition", "my_error", "check_rename", "dispatch_command")}
	emitted := raised{1050, false, stack(append(raise, "Postponed_error_handler::emit_errors", "mysql_rename_tables", "dispatch_command")...)}

	for _, c := range []struct {
		name  string
		all   []raised
		code  int
		site  string
		stack []string
	}{
		{name: "none"},
		{"the last raise", []raised{first, last}, 1022, "check_key",
			[]string{"dispatch_command (sql/dispatch_command.cc)", "mysql_alter_table (sql/mysql_alter_table.cc)", "check_key (sql/check_key.cc)"}},
		{"a copy gives the raise it copies", []raised{first, copied}, 1005, "create",
			[]string{"dispatch_command (sql/dispatch_command.cc)", "mysql_alter_table (sql/mysql_alter_table.cc)", "create (sql/create.cc)"}},
		{"a copy of an error nobody raised", []raised{first, other}, 1022, "copy_error",
			[]string{"dispatch_command (sql/dispatch_command.cc)", "copy_error (sql/copy_error.cc)"}},
		{"an error kept back and raised again", []raised{first, kept, emitted}, 1050, "check_rename",
			[]string{"dispatch_command (sql/dispatch_command.cc)", "check_rename (sql/check_rename.cc)"}},
		{"an error kept back and dropped", []raised{last, kept}, 1022, "check_key",
			[]string{"dispatch_command (sql/dispatch_command.cc)", "mysql_alter_table (sql/mysql_alter_table.cc)", "check_key (sql/check_key.cc)"}},
	} {
		site, stack, err := siteOf(c.all, c.code, name)
		if err != nil {
			t.Fatal(err)
		}
		if site.fn != c.site {
			t.Errorf("%s: at %q, want %q", c.name, site.fn, c.site)
		}
		if d := cmp.Diff(c.stack, stack); d != "" {
			t.Errorf("%s (-want +got):\n%s", c.name, d)
		}
	}
}

func TestFramesOf(t *testing.T) {
	in := func(calls string, fns ...string) *address {
		a := &address{calls: frame{fn: calls}}
		for _, f := range fns {
			a.in = append(a.in, frame{fn: f})
		}
		return a
	}
	var got []string
	for _, f := range framesOf([]*address{
		in("", "raise"),
		in("raise", "my_error"),
		in("open_table_error", "ha_discover_table"),          // which jumped to my_error
		in("ha_discover_table", "inlined", "open_table_def"), // as the stack says
		in(""), // a library's
		in("open_table_def", "caller"),
	}) {
		got = append(got, f.fn)
	}
	want := []string{"raise", "my_error", "open_table_error", "ha_discover_table", "inlined", "open_table_def", "caller"}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestBareName(t *testing.T) {
	for in, want := range map[string]string{
		"my_error": "my_error",
		"ha_innobase::create(char const*, TABLE*)":              "ha_innobase::create",
		"(anonymous namespace)::check(int)":                     "(anonymous namespace)::check",
		"List<Item_func(int)>::push(Item*)":                     "List<Item_func(int)>::push",
		"Predicate::operator()(int) const":                      "Predicate::operator()",
		"mysql_alter_table(THD*, st_mysql_const_lex_string*) c": "mysql_alter_table",
	} {
		if got := bareName(in); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}

func TestSourceFile(t *testing.T) {
	for in, want := range map[string]string{
		"./sql/sql_table.cc": "sql/sql_table.cc",
		"/usr/src/mariadb-1:11.8.10+maria~ubu2404/sql/sql_table.cc": "sql/sql_table.cc",
		"sql/sql_yacc.yy":                       "sql/sql_yacc.yy",
		"/usr/include/c++/13/bits/stl_vector.h": "/usr/include/c++/13/bits/stl_vector.h",
	} {
		if got := sourceFile(in); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}

func TestReadForms(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lengths-MYSQLparse.txt"), []byte("0 2 1 0 3"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &server{
		srv:     &testcontainer.Fresh{LogDir: dir},
		engine:  &engine{rules: map[string][]yaccRule{"MYSQLparse": {{"a: B", 1}, {"", 0}, {"c: D E", 3}}}},
		checked: map[string]bool{},
	}
	// The PREPARE's parse, the statement's, and a view's that it opened.
	got, err := s.readForms("PARSE MYSQLparse\n2\nPARSE MYSQLparse\n4\n3\n2\n4\nPARSE MYSQLparse\n2\n")
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]string{"a: B", "c: D E"}, got); d != "" {
		t.Error(d)
	}
	for want, text := range map[string]string{
		"want at least 2":    "PARSE MYSQLparse\n2\n",
		"a parse by":         "PARSE MYSQLparse\n2\nPARSE other\n2\n",
		"reduces by rule":    "PARSE MYSQLparse\n2\nPARSE MYSQLparse\n5\n",
		`reduces by rule "1`: "PARSE MYSQLparse\n2\nPARSE MYSQLparse\n1\n",
	} {
		if _, err := s.readForms(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}
