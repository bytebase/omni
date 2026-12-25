package ddlcorpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSiteRows(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("inventory.tsv", "sql/sql_table.cc\t.*\ttables\nsql/handler.cc\tha_create_table\tstorage\nsql/gone.cc\t.*\tnothing\n")
	inv, err := loadInventory(dir)
	if err != nil {
		t.Fatal(err)
	}
	own := func(f string) []string { return []string{f} }
	places := []SiteRow{
		{File: "sql/sql_table.cc", Func: "mysql_create_table", Errno: 1050, Error: "ER_TABLE_EXISTS_ERROR", Frames: own("mysql_create_table (sql_table.cc)")},
		{File: "sql/sql_table.cc", Func: "mysql_create_table", Errno: 1050, Error: "ER_TABLE_EXISTS_ERROR", Frames: own("mysql_create_table (sql_table.cc)")},
		{File: "sql/sql_table.cc", Func: "mysql_create_table", Errno: 1051, Error: "ER_BAD_TABLE_ERROR", Warns: true, Frames: own("mysql_create_table (sql_table.cc)")},
		{File: "sql/sql_table.cc", Func: "pick", Errno: 0, Error: "code", Frames: []string{AnyFrame}},
		{File: "sql/handler.cc", Func: "ha_create_table", Errno: 1005, Error: "ER_CANT_CREATE_TABLE", Frames: own("ha_create_table (handler.cc)")},
		{File: "sql/handler.cc", Func: "ha_commit_trans", Errno: 1180, Error: "ER_ERROR_DURING_COMMIT", Frames: own("ha_commit_trans (handler.cc)")},
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1146, Error: "ER_NO_SUCH_TABLE", Frames: own("open_table (sql_base.cc)")},
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1100, Error: "ER_TABLE_NOT_LOCKED", Frames: own("open_table (sql_base.cc)")},
		{File: "sql/field.cc", Func: "Field::store", Errno: 1406, Error: "ER_DATA_TOO_LONG", Warns: true, Frames: []string{AnyFrame}},
		{File: "sql/field.cc", Func: "Field::store", Errno: 1366, Error: "ER_TRUNCATED_WRONG_VALUE", Warns: true, Frames: []string{AnyFrame}},
		{File: "sql/sql_yacc.yy", Func: "rule:create", InScope: true, Errno: 1050, Error: "ER_TABLE_EXISTS_ERROR", Frames: own("parse_sql (sql_parse.cc)")},
		{File: "sql/sql_yacc.yy", Func: "rule:select", Errno: 1054, Error: "ER_BAD_FIELD_ERROR", Frames: own("parse_sql (sql_parse.cc)")},
	}
	rows, dropped, used := siteRows(places, inv, []answered{
		{Case: "a", Target: "8.0.46/lctn0", Errno: 1146, Frame: "open_table (sql_base.cc)"},
		{Case: "b", Target: "8.0.46/lctn0", Errno: 1406, Frame: "copy_data_between_tables (sql_table.cc)"},
	})
	if dropped != 1 {
		t.Errorf("dropped %d, want 1", dropped)
	}
	var got []string
	for _, r := range rows {
		got = append(got, strings.Join([]string{r.File, r.Func, r.Error}, " "))
	}
	want := []string{
		"sql/field.cc Field::store ER_DATA_TOO_LONG",
		"sql/handler.cc ha_create_table ER_CANT_CREATE_TABLE",
		"sql/sql_base.cc open_table ER_TABLE_NOT_LOCKED",
		"sql/sql_base.cc open_table ER_NO_SUCH_TABLE",
		"sql/sql_table.cc mysql_create_table ER_TABLE_EXISTS_ERROR",
		"sql/sql_yacc.yy rule:create ER_TABLE_EXISTS_ERROR",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("rows (-want +got):\n%s", diff)
	}
	if rows[4].Count != 2 {
		t.Errorf("mysql_create_table 1050 has %d places, want 2", rows[4].Count)
	}
	if diff := cmp.Diff([]string{"inventory.tsv:3: sql/gone.cc holds no site in any release's source"}, unusedInventory(inv, []map[int]bool{used})); diff != "" {
		t.Errorf("unused (-want +got):\n%s", diff)
	}
	back, err := parseSites((&Sites{Engine: "MySQL"}).text(MustVersion("8.0.46"), rows, dropped))
	if err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		rows[i].Warns, rows[i].InScope = false, false
	}
	if diff := cmp.Diff(rows, back); diff != "" {
		t.Errorf("round trip (-want +got):\n%s", diff)
	}
}

func TestCheckSites(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "waivers.tsv"), []byte(
		"sql/sql_base.cc\topen_table\t1100\t\tconcurrency\tanother session's lock\n"+
			"sql/sql_base.cc\topen_table\t1146\t\tgap\t\n"+
			"sql/handler.cc\t*\t*\t5.7\tfault\tnot this release\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waivers, err := LoadWaivers(dir, map[string]string{"concurrency": "", "gap": "", "fault": ""})
	if err != nil {
		t.Fatal(err)
	}
	rows := []SiteRow{
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1100, Error: "ER_TABLE_NOT_LOCKED", Frames: []string{"open_table (sql_base.cc)"}},
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1146, Error: "ER_NO_SUCH_TABLE", Frames: []string{"open_table (sql_base.cc)"}},
		{File: "sql/handler.cc", Func: "ha_create_table", Errno: 1005, Error: "ER_CANT_CREATE_TABLE", Frames: []string{"ha_create_table (handler.cc)"}},
		{File: "sql/field.cc", Func: "Field::store", Errno: 1406, Error: "ER_DATA_TOO_LONG", Frames: []string{AnyFrame}},
	}
	refusals := []answered{
		{Case: "a", Target: "8.0.46/lctn0", Errno: 1146, Frame: "open_table (sql_base.cc)"},
		{Case: "b", Target: "8.0.46/lctn0", Errno: 1406, Frame: "copy_data_between_tables (sql_table.cc)"},
		{Case: "c", Target: "8.0.46/lctn0", Errno: 1064, Frame: "parse_sql (sql_parse.cc)"},
	}
	took := map[int]bool{}
	got := checkSites(MustVersion("8.0.46"), rows, refusals, waivers, took)
	want := []string{
		"8.0.46/lctn0: c's error 1064 at parse_sql (sql_parse.cc) is no site sites/8.0.46.tsv lists: record the sites again",
		"waivers.tsv:2: a on 8.0.46/lctn0 reaches sql/sql_base.cc open_table 1146",
		"sites/8.0.46.tsv: no case reaches 1 sites and waivers.tsv waives none of them:\n\tsql/handler.cc\tha_create_table\t1005\tER_CANT_CREATE_TABLE",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("problems (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"waivers.tsv:2: waives no unreached site (sql/sql_base.cc open_table 1146)", "waivers.tsv:3: waives no unreached site (sql/handler.cc * *)"}, UnusedWaivers(waivers, took)); diff != "" {
		t.Errorf("unused (-want +got):\n%s", diff)
	}
}

// TestSitesNoFrame: a refusal for which the server names no place reaches
// the sites of its error that can raise it so, or that no one can place, and
// brings in them alone; and the places of one row are named by the frames of
// either.
func TestSitesNoFrame(t *testing.T) {
	places := []SiteRow{
		{File: "ddl/table.go", Func: "ddl.drop", Errno: 1146, Error: "ErrNoSuchTable", Frames: []string{"ddl.drop (ddl/table.go)"}},
		{File: "ddl/table.go", Func: "ddl.drop", Errno: 1146, Error: "ErrNoSuchTable", Frames: []string{NoFrame}},
		{File: "infoschema/get.go", Func: "infoschema.Get", Errno: 1146, Error: "ErrTableNotExists", Frames: []string{NoFrame}},
		{File: "infoschema/get.go", Func: "infoschema.Get", Errno: 1049, Error: "ErrDatabaseNotExists", Frames: []string{NoFrame}},
		{File: "util/any.go", Func: "util.Any", Errno: 1146, Error: "ErrAny", Frames: []string{AnyFrame}},
		{File: "util/any.go", Func: "util.Code", Errno: 0, Error: "code", Frames: []string{"util.Code (util/any.go)", NoFrame}},
		{File: "util/any.go", Func: "util.Placed", Errno: 1146, Error: "ErrPlaced", Frames: []string{"util.Placed (util/any.go)"}},
	}
	none := answered{Case: "a", Target: "8.5.8", Errno: 1146, Frame: NoFrame}
	rows, dropped, _ := siteRows(places, nil, []answered{none})
	want := []SiteRow{
		{File: "ddl/table.go", Func: "ddl.drop", Errno: 1146, Error: "ErrNoSuchTable", Count: 2, Frames: []string{"ddl.drop (ddl/table.go)", NoFrame}},
		{File: "infoschema/get.go", Func: "infoschema.Get", Errno: 1146, Error: "ErrTableNotExists", Count: 1, Frames: []string{NoFrame}},
		{File: "util/any.go", Func: "util.Any", Errno: 1146, Error: "ErrAny", Count: 1, Frames: []string{AnyFrame}},
	}
	if diff := cmp.Diff(want, rows); diff != "" || dropped != 0 {
		t.Errorf("dropped %d; rows (-want +got):\n%s", dropped, diff)
	}
	if got := checkSites(MustVersion("8.5.8"), rows, []answered{none}, nil, map[int]bool{}); got != nil {
		t.Errorf("a refusal with no frame does not reach them: %q", got)
	}
	named := answered{Case: "b", Target: "8.5.8", Errno: 1049, Frame: NoFrame}
	if got := checkSites(MustVersion("8.5.8"), rows[:1], []answered{none, named}, nil, map[int]bool{}); len(got) != 1 || !strings.Contains(got[0], "b's error 1049 at none is no site") {
		t.Errorf("a refusal with no frame that no site explains: %q", got)
	}
}

// TestSitesCheck: a recording writes a release's file, a verify run holds it
// to the source and writes nothing, and a replay holds the answers to it.
func TestSitesCheck(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("inventory.tsv", "ddl/\t.*\tthe statements\n")
	write("waivers.tsv", "ddl/drop.go\tddl.wait\t*\t\tfault\tnever\n")
	answers := NewAnswers([]string{"1", "2"}, "a test")
	for id, a := range map[string]*Answer{
		"drop":  {Statement: "DROP TABLE t", Code: "1051", Message: "no", Site: "ddl.drop", File: "ddl/drop.go"},
		"crash": {Statement: "DROP TABLE u", Code: "1051", Message: "no", Site: "died in ddl.drop", File: "ddl/drop.go"},
		"ok":    {Statement: "DROP TABLE v"},
	} {
		answers.Text[id] = map[string]string{"1": a.Text()}
	}
	places := []SiteRow{
		{File: "ddl/drop.go", Func: "ddl.drop", Errno: 1051, Error: "ErrBadTable", Frames: []string{"ddl.drop (ddl/drop.go)"}},
		{File: "ddl/drop.go", Func: "ddl.wait", Errno: 8001, Error: "ErrMemory", Frames: []string{"ddl.wait (ddl/drop.go)"}},
		{File: "server/conn.go", Func: "server.conn", Errno: 1045, Error: "ErrAccess", Frames: []string{"server.conn (server/conn.go)"}},
	}
	s := &Sites{Dir: dir, Releases: []Version{MustVersion("1")}, Engine: "Engine", Waivers: map[string]string{"fault": ""},
		Read:  func(testing.TB, Version) ([]SiteRow, error) { return places, nil },
		Frame: func(site string) (string, bool) { return site, !strings.HasPrefix(site, "died ") }}
	check := func(mode string, want ...string) {
		t.Helper()
		recordMode(t, mode)
		r := reported(t, func(tb testing.TB) { s.Check(tb, answers) })
		if diff := cmp.Diff(want, r.errors); diff != "" || r.fatal != "" {
			t.Errorf("mode %q: fatal %q, problems (-want +got):\n%s", mode, r.fatal, diff)
		}
	}
	check("", "1: no sites file; record it")
	check("1")
	const recorded = "# The sites of Engine 1's source in scope (inventory.tsv and the\n" +
		"# functions answers reach): file, function, errno, error, places, frames (*: any).\n" +
		"# 0 sites with neither a constant code nor a frame are left out.\n" +
		"ddl/drop.go\tddl.drop\t1051\tErrBadTable\t1\tddl.drop (ddl/drop.go)\n" +
		"ddl/drop.go\tddl.wait\t8001\tErrMemory\t1\tddl.wait (ddl/drop.go)\n"
	file := func() string {
		b, err := os.ReadFile(filepath.Join(dir, "sites", "1.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if diff := cmp.Diff(recorded, file()); diff != "" {
		t.Errorf("the sites file (-want +got):\n%s", diff)
	}
	check("")
	check("verify")

	places[0].Errno = 1146
	places = append(places, places[0])
	check("")
	recordMode(t, "verify")
	r := reported(t, func(tb testing.TB) { s.Check(tb, answers) })
	if len(r.errors) != 1 || !strings.HasPrefix(r.errors[0], "sites/1.tsv is not what the source gives now: record it again\n") {
		t.Errorf("a verify run of another source: %q", r.errors)
	}
	if file() != recorded {
		t.Errorf("a verify run wrote\n%s", file())
	}
	write("inventory.tsv", "ddl/\t.*\tthe statements\nddl/gone.go\t.*\tgone\n")
	check("1", "inventory.tsv:2: ddl/gone.go holds no site in any release's source")
	check("", "1: drop's error 1051 at ddl.drop (ddl/drop.go) is no site sites/1.tsv lists: record the sites again",
		"sites/1.tsv: no case reaches 1 sites and waivers.tsv waives none of them:\n\tddl/drop.go\tddl.drop\t1146\tErrBadTable")
}
