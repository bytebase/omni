package analysis

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/v1review/code"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/catalog"
)

func mysqlSDLRequest(t *testing.T, source, target, version string) analysis.SDLMigrationRequest {
	t.Helper()
	meta, err := Engine.ExtractMetadata(context.Background(), source)
	if err != nil {
		t.Fatalf("ExtractMetadata: %v", err)
	}
	return analysis.SDLMigrationRequest{
		Source:        source,
		Target:        target,
		Current:       &analysis.Database{Name: "app", Metadata: meta},
		EngineVersion: version,
	}
}

func mysqlSDLFindings(t *testing.T, request analysis.SDLMigrationRequest) (drops, replaces []string) {
	t.Helper()
	findings, err := Engine.SDLChanges(context.Background(), request)
	if err != nil {
		t.Fatalf("SDLChanges: %v", err)
	}
	for _, finding := range findings {
		if finding.Error {
			t.Fatalf("unexpected error finding %+v", finding)
		}
		switch finding.Code {
		case code.SDLDropOperation:
			drops = append(drops, finding.Content)
		case code.SDLReplaceOperation:
			replaces = append(replaces, finding.Content)
		default:
			t.Fatalf("unexpected finding %+v", finding)
		}
	}
	return drops, replaces
}

func TestMySQLSDLChangesDropsTablesAndColumns(t *testing.T) {
	current := `CREATE TABLE author (id INT PRIMARY KEY AUTO_INCREMENT, name VARCHAR(100) NOT NULL, bio TEXT) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE book (id INT PRIMARY KEY AUTO_INCREMENT, title VARCHAR(200) NOT NULL) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`
	drops, replaces := mysqlSDLFindings(t, mysqlSDLRequest(t, current, current, "8.0"))
	if len(drops) != 0 || len(replaces) != 0 {
		t.Fatalf("unchanged schema: drops %q, replaces %q", drops, replaces)
	}

	target := "CREATE TABLE author (id INT PRIMARY KEY AUTO_INCREMENT, name VARCHAR(100) NOT NULL) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	drops, replaces = mysqlSDLFindings(t, mysqlSDLRequest(t, current, target, "8.0"))
	want := []string{
		"Dropping table 'book' will result in data loss.",
		"Dropping a column from table 'author' will result in data loss. (ALTER TABLE `author` DROP COLUMN `bio`)",
	}
	slices.Sort(drops)
	slices.Sort(want)
	if !slices.Equal(drops, want) || len(replaces) != 0 {
		t.Fatalf("drops = %q, replaces = %q", drops, replaces)
	}
}

func TestMySQLSDLChangesTellsReplacementsFromDrops(t *testing.T) {
	current := `CREATE TABLE author (id INT PRIMARY KEY) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE VIEW v_keep AS SELECT id FROM author;
CREATE VIEW v_drop AS SELECT id FROM author;
CREATE FUNCTION f_rep(a INT) RETURNS INT DETERMINISTIC RETURN a + 1;
CREATE FUNCTION f_drop(a INT) RETURNS INT DETERMINISTIC RETURN a;
`
	target := `CREATE TABLE author (id INT PRIMARY KEY) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE VIEW v_keep AS SELECT id + 1 AS id FROM author;
CREATE VIEW v_new AS SELECT id FROM author;
CREATE FUNCTION f_rep(a INT) RETURNS INT DETERMINISTIC RETURN a + 2;
CREATE FUNCTION f_new(a INT) RETURNS INT DETERMINISTIC RETURN a;
`
	request := mysqlSDLRequest(t, current, target, "8.0")
	drops, replaces := mysqlSDLFindings(t, request)
	slices.Sort(drops)
	slices.Sort(replaces)
	if want := []string{"Dropping function 'f_drop' will affect dependent objects.", "Dropping view 'v_drop' will affect dependent objects."}; !slices.Equal(drops, want) {
		t.Fatalf("drops = %q", drops)
	}
	if want := []string{"Function 'f_rep' definition will be replaced.", "View 'v_keep' definition will be replaced."}; !slices.Equal(replaces, want) {
		t.Fatalf("replaces = %q", replaces)
	}

	// A lone view create is a replacement only because the current schema has
	// the view.
	request.Current = nil
	_, replaces = mysqlSDLFindings(t, request)
	if want := []string{"Function 'f_rep' definition will be replaced."}; !slices.Equal(replaces, want) {
		t.Fatalf("replaces without the current schema = %q", replaces)
	}
}

func TestMySQLSDLMigrationRecreatesUnderSessionContext(t *testing.T) {
	current := &analysis.Database{Name: "app", Metadata: &metadata.DatabaseSchemaMetadata{
		Name: "app",
		Schemas: []*metadata.SchemaMetadata{{
			Functions: []*metadata.FunctionMetadata{{
				Name:                "f",
				Definition:          "CREATE FUNCTION `f`(a int) RETURNS int DETERMINISTIC RETURN a + 1",
				SqlMode:             "PIPES_AS_CONCAT",
				CharacterSetClient:  "utf8mb4",
				CollationConnection: "utf8mb4_0900_ai_ci",
			}},
		}},
	}}
	request := analysis.SDLMigrationRequest{
		Source:        "CREATE FUNCTION `f`(a int) RETURNS int DETERMINISTIC RETURN a + 1;\n",
		Target:        "CREATE FUNCTION f(a INT) RETURNS INT DETERMINISTIC RETURN a + 2;\n",
		Current:       current,
		EngineVersion: "8.0.32",
	}
	sql, err := Engine.SDLMigration(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "SET sql_mode = 'PIPES_AS_CONCAT'") || strings.Contains(sql, catalog.DefaultSDLDatabase) {
		t.Fatalf("migration = %q", sql)
	}

	request.Current = nil
	sql, err = Engine.SDLMigration(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sql, "SET sql_mode") || strings.Contains(sql, catalog.DefaultSDLDatabase) {
		t.Fatalf("migration without the current schema = %q", sql)
	}
}

func TestMySQLSDLRefusesServersBelow80(t *testing.T) {
	const table = "CREATE TABLE `t` (`id` int NOT NULL, PRIMARY KEY (`id`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	const changed = "CREATE TABLE `t` (`id` int NOT NULL, `c` int, PRIMARY KEY (`id`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	for _, version := range []string{"5.7.44", "5.7", "5.6.51", "5.7.44-log", " 5.7.25 ", "5.7.mysql_aurora.2.11.2"} {
		request := mysqlSDLRequest(t, table, changed, version)
		if _, err := Engine.SDLMigration(context.Background(), request); err == nil || !strings.Contains(err.Error(), "requires MySQL 8.0 or later") {
			t.Fatalf("migration, version %q: err = %v", version, err)
		}
		findings, err := Engine.SDLChanges(context.Background(), request)
		if err != nil || len(findings) != 1 || findings[0].Code != code.Unsupported || !findings[0].Error {
			t.Fatalf("changes, version %q: %+v, %v", version, findings, err)
		}
	}
	for _, version := range []string{"8.0.32", "8.0", "8.4.0", "9.0.1", "8.0.mysql_aurora.3.05.2", "", "not-a-version"} {
		request := mysqlSDLRequest(t, table, changed, version)
		sql, err := Engine.SDLMigration(context.Background(), request)
		if err != nil || !strings.Contains(sql, "ADD COLUMN") {
			t.Fatalf("migration, version %q: %q, %v", version, sql, err)
		}
		findings, err := Engine.SDLChanges(context.Background(), request)
		if err != nil || len(findings) != 0 {
			t.Fatalf("changes, version %q: %+v, %v", version, findings, err)
		}
	}
}
