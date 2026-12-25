package ddlcorpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/mysqlsource"
)

func TestSiteRows(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("inventory.tsv", "sql/sql_table.cc\t.*\ttables\nsql/handler.cc\tha_create_table\tstorage\nsql/gone.cc\t.*\tnothing\n")
	inv, err := LoadInventory(dir)
	if err != nil {
		t.Fatal(err)
	}
	own := func(f string) []string { return []string{f} }
	sites := []mysqlsource.Site{
		{File: "sql/sql_table.cc", Func: "mysql_create_table", Errno: 1050, Name: "ER_TABLE_EXISTS_ERROR", Frames: own("mysql_create_table (sql_table.cc)")},
		{File: "sql/sql_table.cc", Func: "mysql_create_table", Errno: 1050, Name: "ER_TABLE_EXISTS_ERROR", Frames: own("mysql_create_table (sql_table.cc)")},
		{File: "sql/sql_table.cc", Func: "mysql_create_table", Errno: 1051, Name: "ER_BAD_TABLE_ERROR", Warns: true, Frames: own("mysql_create_table (sql_table.cc)")},
		{File: "sql/sql_table.cc", Func: "pick", Errno: 0, Code: "code", Frames: []string{mysqlsource.AnyFrame}},
		{File: "sql/handler.cc", Func: "ha_create_table", Errno: 1005, Name: "ER_CANT_CREATE_TABLE", Frames: own("ha_create_table (handler.cc)")},
		{File: "sql/handler.cc", Func: "ha_commit_trans", Errno: 1180, Name: "ER_ERROR_DURING_COMMIT", Frames: own("ha_commit_trans (handler.cc)")},
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1146, Name: "ER_NO_SUCH_TABLE", Frames: own("open_table (sql_base.cc)")},
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1100, Name: "ER_TABLE_NOT_LOCKED", Frames: own("open_table (sql_base.cc)")},
		{File: "sql/field.cc", Func: "Field::store", Errno: 1406, Name: "ER_DATA_TOO_LONG", Warns: true, Frames: []string{mysqlsource.AnyFrame}},
		{File: "sql/field.cc", Func: "Field::store", Errno: 1366, Name: "ER_TRUNCATED_WRONG_VALUE", Warns: true, Frames: []string{mysqlsource.AnyFrame}},
		{File: "sql/sql_yacc.yy", Func: "MYSQLparse", Rule: "create", Errno: 1050, Name: "ER_TABLE_EXISTS_ERROR", Frames: own("parse_sql (sql_parse.cc)")},
		{File: "sql/sql_yacc.yy", Func: "MYSQLparse", Rule: "select", Errno: 1054, Name: "ER_BAD_FIELD_ERROR", Frames: own("parse_sql (sql_parse.cc)")},
	}
	answered := []Answered{
		{Case: "a", Target: "8.0.46/lctn0", Errno: 1146, Frame: "open_table (sql_base.cc)"},
		{Case: "b", Target: "8.0.46/lctn0", Errno: 1406, Frame: "copy_data_between_tables (sql_table.cc)"},
	}
	rows, dropped, used := SiteRows(sites, inv, map[string]bool{"create": true}, answered)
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
	if diff := cmp.Diff([]string{"inventory.tsv:3: sql/gone.cc holds no site in any release's source"}, UnusedInventory(inv, used)); diff != "" {
		t.Errorf("unused (-want +got):\n%s", diff)
	}
	back, err := ParseSites(SitesText("8.0.46", rows, dropped))
	if err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		rows[i].warns = false
	}
	if diff := cmp.Diff(rows, back, cmp.AllowUnexported(SiteRow{})); diff != "" {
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
	waivers, err := ddlcorpus.LoadWaivers(dir, WaiverClasses)
	if err != nil {
		t.Fatal(err)
	}
	rows := []SiteRow{
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1100, Error: "ER_TABLE_NOT_LOCKED", Frames: []string{"open_table (sql_base.cc)"}},
		{File: "sql/sql_base.cc", Func: "open_table", Errno: 1146, Error: "ER_NO_SUCH_TABLE", Frames: []string{"open_table (sql_base.cc)"}},
		{File: "sql/handler.cc", Func: "ha_create_table", Errno: 1005, Error: "ER_CANT_CREATE_TABLE", Frames: []string{"ha_create_table (handler.cc)"}},
		{File: "sql/field.cc", Func: "Field::store", Errno: 1406, Error: "ER_DATA_TOO_LONG", Frames: []string{mysqlsource.AnyFrame}},
	}
	answered := []Answered{
		{Case: "a", Target: "8.0.46/lctn0", Errno: 1146, Frame: "open_table (sql_base.cc)"},
		{Case: "b", Target: "8.0.46/lctn0", Errno: 1406, Frame: "copy_data_between_tables (sql_table.cc)"},
		{Case: "c", Target: "8.0.46/lctn0", Errno: 1064, Frame: "parse_sql (sql_parse.cc)"},
	}
	took := map[int]bool{}
	got := CheckSites(ddlcorpus.MustVersion("8.0.46"), rows, answered, waivers, took)
	want := []string{
		"8.0.46/lctn0: c's error 1064 at parse_sql (sql_parse.cc) is no site sites/8.0.46.tsv lists: record the sites again",
		"waivers.tsv:2: a on 8.0.46/lctn0 reaches sql/sql_base.cc open_table 1146",
		"sites/8.0.46.tsv: no case reaches 1 sites and waivers.tsv waives none of them:\n\tsql/handler.cc\tha_create_table\t1005\tER_CANT_CREATE_TABLE",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("problems (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"waivers.tsv:2: waives no unreached site (sql/sql_base.cc open_table 1146)", "waivers.tsv:3: waives no unreached site (sql/handler.cc * *)"}, ddlcorpus.UnusedWaivers(waivers, took)); diff != "" {
		t.Errorf("unused (-want +got):\n%s", diff)
	}
}
