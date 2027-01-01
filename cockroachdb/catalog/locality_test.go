package catalog_test

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/cockroachdb/catalog"
	"github.com/bytebase/omni/cockroachdb/driver"
	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	"github.com/bytebase/omni/metadata"
)

// localityBefore and localityAfter hold a table for each locality and for each
// change of one to another.
const (
	localityBefore = `CREATE SCHEMA fid_r;
CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY TABLE IN PRIMARY REGION;
CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY);
CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1) LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8) LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, "R a" crdb_internal_region NOT NULL, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS "R a";
CREATE TABLE fid_r.keyless (x INT8) LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days') LOCALITY GLOBAL;
CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
CREATE TABLE fid_r.computed (id INT8 PRIMARY KEY, x INT8, crdb_region crdb_internal_region NOT NULL AS (CASE WHEN x > 0 THEN 'us-east1' ELSE 'us-east1' END) STORED) LOCALITY REGIONAL BY ROW;
`
	localityAfter = `CREATE SCHEMA fid_r;
CREATE TABLE fid_r.stated_default (id INT8 PRIMARY KEY);
CREATE TABLE fid_r.to_global (id INT8 PRIMARY KEY) LOCALITY GLOBAL;
CREATE TABLE fid_r.to_default (id INT8 PRIMARY KEY);
CREATE TABLE fid_r.to_table (id INT8 PRIMARY KEY, x INT8 UNIQUE) LOCALITY REGIONAL BY TABLE IN "us-east1";
CREATE TABLE fid_r.to_row (id INT8 PRIMARY KEY, x INT8 UNIQUE, FAMILY f1 (id), FAMILY f2 (x));
ALTER TABLE fid_r.to_row SET LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.row_to_default (id INT8 PRIMARY KEY, x INT8, INDEX (x) WHERE x > 1);
CREATE TABLE fid_r.row_kept (id INT8 PRIMARY KEY USING HASH, x INT8, y INT8) LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.column_changes (id INT8 PRIMARY KEY, b crdb_internal_region NOT NULL) LOCALITY REGIONAL BY ROW AS b;
CREATE TABLE fid_r.keyless (x INT8) LOCALITY GLOBAL;
CREATE TABLE fid_r.child (id INT8 PRIMARY KEY, t INT8 REFERENCES fid_r.to_table (id)) LOCALITY REGIONAL BY ROW;
CREATE TABLE fid_r.expiring (id INT8 PRIMARY KEY) WITH (ttl_expire_after = '3 days');
CREATE TABLE fid_r.regions (id INT8 PRIMARY KEY, r crdb_internal_region DEFAULT 'us-east1');
CREATE TABLE fid_r.created (id INT8 PRIMARY KEY) LOCALITY REGIONAL BY ROW;
`
)

// TestLocalityFidelity is TestDefinitionFidelity and TestMigrationFidelity for
// a multi-region database, on a server with a region. The snapshots hold the
// schema public too, whose crdb_internal_region the database itself makes.
func TestLocalityFidelity(t *testing.T) {
	db := testcontainer.OpenRole(t, testcontainer.Regions)
	ctx := context.Background()
	name := testcontainer.Database(t)
	execScript(t, db, `ALTER DATABASE `+quoteIdent(name)+` SET PRIMARY REGION "us-east1";`)
	sync := func(t *testing.T) *metadata.DatabaseSchemaMetadata {
		t.Helper()
		synced, err := driver.SyncDatabase(ctx, db, name)
		require.NoError(t, err)
		return synced
	}
	render := func(t *testing.T, snapshot *metadata.DatabaseSchemaMetadata, opts catalog.DefinitionOptions) string {
		t.Helper()
		def, err := catalog.DatabaseDefinition(snapshot, opts)
		require.NoError(t, err)
		return def
	}
	const drop = "DROP SCHEMA fid_r CASCADE;"
	create := func(t *testing.T, script string) (*metadata.DatabaseSchemaMetadata, map[string]string) {
		t.Helper()
		execScript(t, db, script)
		snapshot, tables := sync(t), createTables(t, db)
		execScript(t, db, drop)
		return snapshot, tables
	}

	for _, script := range []struct{ name, sql string }{{"before", localityBefore}, {"after", localityAfter}} {
		t.Run("definition/"+script.name, func(t *testing.T) {
			stored, tables := create(t, script.sql)
			def := render(t, stored, catalog.DefinitionOptions{})
			sdl := render(t, stored, catalog.DefinitionOptions{SDLFormat: true})
			require.NotContains(t, def, "CREATE TYPE")
			for form, text := range map[string]string{"dump": def, "case": script.sql} {
				plan, err := catalog.BuildSDLMigrationPlan(sdl, text, catalog.SDLMigrationOptions{})
				require.NoError(t, err)
				require.Nil(t, plan, "SDL:\n%s\ndiffers from the %s by:\n%s", sdl, form, plan.SQL())
			}
			execScript(t, db, def)
			defer execScript(t, db, drop)
			require.Equal(t, def, render(t, sync(t), catalog.DefinitionOptions{}))
			require.Equal(t, tables, createTables(t, db))
		})
	}

	for _, direction := range []struct{ name, source, target string }{
		{"forward", localityBefore, localityAfter},
		{"back", localityAfter, localityBefore},
	} {
		for _, form := range []string{"metadata", "sdl"} {
			t.Run("migration/"+direction.name+"/"+form, func(t *testing.T) {
				target, _ := create(t, direction.target)
				execScript(t, db, direction.source)
				defer execScript(t, db, drop)
				migrate := func(from *metadata.DatabaseSchemaMetadata) string {
					if form == "metadata" {
						migration, err := catalog.MetadataMigration(from, target, catalog.MetadataMigrationOptions{})
						require.NoError(t, err)
						return migration
					}
					plan, err := catalog.BuildSDLMigrationPlan(render(t, from, catalog.DefinitionOptions{SDLFormat: true}), direction.target, catalog.SDLMigrationOptions{})
					require.NoError(t, err)
					return plan.SQL()
				}
				migration := migrate(sync(t))
				t.Logf("migration:\n%s", migration)
				execScript(t, db, migration+";")
				migrated := sync(t)
				require.Empty(t, migrate(migrated), "left over after:\n%s", migration)
				for _, table := range schemaTables(target) {
					require.Contains(t, schemaTables(migrated), table)
				}
			})
		}
	}
}

// schemaTables is each table of fid_r with its locality.
func schemaTables(snapshot *metadata.DatabaseSchemaMetadata) []string {
	var tables []string
	for _, schema := range caseSchemas(snapshot).Schemas {
		for _, table := range schema.Tables {
			tables = append(tables, table.Name+": "+strings.Join(table.Clauses, " "))
		}
	}
	return tables
}

// shardColumn is the hidden column of a hash-sharded key, which CockroachDB puts
// before or after the others by where CREATE TABLE states the key.
var shardColumn = regexp.MustCompile(`(?m)^\tcrdb_internal_\w+_shard_\d+ .*\n`)

// createTables returns the server's CREATE TABLE of each table of fid_r.
func createTables(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT descriptor_name, create_statement FROM crdb_internal.create_statements
		WHERE database_name = current_database() AND schema_name = 'fid_r' ORDER BY descriptor_name`)
	require.NoError(t, err)
	defer rows.Close()
	tables := make(map[string]string)
	for rows.Next() {
		var name, statement string
		require.NoError(t, rows.Scan(&name, &statement))
		tables[name] = shardColumn.ReplaceAllString(statement, "")
	}
	require.NoError(t, rows.Err())
	return tables
}
