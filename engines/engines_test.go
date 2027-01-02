package engines

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
	pgcompletion "github.com/bytebase/omni/pg/completion"
	"github.com/bytebase/omni/review"
)

// kinds lists every Kind the engine package names.
func kinds() []engine.Kind {
	var all []engine.Kind
	for k := engine.Kind(1); k.String() != "Kind("+strconv.Itoa(int(k))+")"; k++ {
		all = append(all, k)
	}
	return all
}

// source names the package value comes from: its type's, or for a type a
// shared package declares generic over an engine's AST (v1review.Engine), the
// engine's package of that name.
func source(value any) string {
	const omni = "github.com/bytebase/omni/"
	typ := reflect.TypeOf(value)
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	path := strings.TrimPrefix(typ.PkgPath(), omni)
	if _, arg, ok := strings.Cut(typ.String(), "["+omni); ok {
		dir, _, _ := strings.Cut(arg, "/")
		return dir + "/" + path
	}
	return path
}

func TestValuesPackages(t *testing.T) {
	want := map[engine.Kind][]string{
		engine.BigQuery:      {"bigquery/analysis", "bigquery/deparse", "bigquery/v1review"},
		engine.Cassandra:     {"cassandra/analysis", "cassandra/deparse"},
		engine.ClickHouse:    {"clickhouse/analysis", "clickhouse/completion"},
		engine.CockroachDB:   {"cockroachdb/analysis", "cockroachdb/catalog", "cockroachdb/completion"},
		engine.CosmosDB:      {"cosmosdb/analysis"},
		engine.Databricks:    {"databricks/analysis", "databricks/completion", "databricks/deparse"},
		engine.Doris:         {"doris/analysis", "doris/completion", "doris/deparse"},
		engine.DynamoDB:      {"dynamodb/analysis", "dynamodb/completion"},
		engine.Elasticsearch: {"elasticsearch/analysis"},
		engine.Hive:          {"hive/analysis", "hive/deparse"},
		engine.MariaDB:       {"mariadb/analysis", "mariadb/completion", "mariadb/review", "mariadb/v1review"},
		engine.MongoDB:       {"mongo/analysis", "mongo/catalog", "mongo/completion"},
		engine.MSSQL:         {"mssql/analysis", "mssql/catalog", "mssql/completion", "mssql/review", "mssql/v1review"},
		engine.MySQL:         {"mysql/analysis", "mysql/completion", "mysql/review", "mysql/v1review"},
		engine.OceanBase:     {"oceanbase/analysis", "oceanbase/completion", "oceanbase/review", "oceanbase/v1review"},
		engine.Oracle:        {"oracle/analysis", "oracle/catalog", "oracle/completion", "oracle/review", "oracle/v1review"},
		engine.Postgres:      {"pg/analysis", "pg/completion", "pg/review", "pg/v1review"},
		engine.Redis:         {"redis/analysis"},
		engine.Redshift:      {"redshift/analysis", "redshift/completion", "redshift/v1review"},
		engine.Snowflake:     {"snowflake/analysis", "snowflake/completion", "snowflake/deparse", "snowflake/review", "snowflake/v1review"},
		engine.Spanner:       {"spanner/analysis", "spanner/deparse"},
		engine.StarRocks:     {"starrocks/analysis", "starrocks/completion", "starrocks/deparse"},
		engine.TiDB:          {"tidb/analysis", "tidb/completion", "tidb/review", "tidb/v1review"},
		engine.Trino:         {"trino/analysis", "trino/completion", "trino/deparse"},
	}
	for _, kind := range append(kinds(), 0) {
		var got []string
		for _, value := range Values(kind) {
			got = append(got, source(value))
		}
		if !slices.Equal(got, want[kind]) {
			t.Errorf("Values(%s) come from %v, want %v", kind, got, want[kind])
		}
	}
}

func TestCapability(t *testing.T) {
	completer, ok := Capability[analysis.Completer](engine.Postgres)
	if !ok || completer != pgcompletion.Engine {
		t.Errorf("Capability[Completer](Postgres) = %v, %v; want pg/completion's Engine", completer, ok)
	}
	if _, ok := Capability[review.Reviewer](engine.Redshift); ok {
		t.Error("Redshift has a SQL Review V2 reviewer")
	}
	if _, ok := Capability[analysis.DatabaseLinker](engine.Oracle); !ok {
		t.Error("Oracle has no database linker")
	}
	for _, kind := range []engine.Kind{engine.MySQL, engine.MariaDB} {
		if _, ok := Capability[analysis.SingleLiner](kind); !ok {
			t.Errorf("%s has no single liner", kind)
		}
	}
	if _, ok := Capability[analysis.Splitter](0); ok {
		t.Error("the zero Kind has a splitter")
	}
}

// TestCapabilityKinds holds which engines offer the capabilities Bytebase
// finds only through the registry.
func TestCapabilityKinds(t *testing.T) {
	for name, tc := range map[string]struct {
		has  func(engine.Kind) bool
		want []engine.Kind
	}{
		"AccessResolver": {
			has:  has[analysis.AccessResolver],
			want: []engine.Kind{engine.BigQuery, engine.Cassandra, engine.Databricks, engine.MariaDB, engine.MSSQL, engine.MySQL, engine.OceanBase, engine.Oracle, engine.Postgres, engine.Redshift, engine.Snowflake, engine.Spanner, engine.TiDB, engine.Trino},
		},
		"DocumentMasker": {has: has[analysis.DocumentMasker], want: []engine.Kind{engine.CosmosDB, engine.Elasticsearch, engine.MongoDB}},
		"SDLParseTexter": {has: has[analysis.SDLParseTexter], want: []engine.Kind{engine.MySQL}},
		"SessionSchemaResolver": {
			has:  has[analysis.SessionSchemaResolver],
			want: []engine.Kind{engine.MariaDB, engine.MySQL, engine.OceanBase, engine.Oracle, engine.Postgres, engine.TiDB},
		},
		"ExecutionDescriber": {has: has[analysis.ExecutionDescriber], want: []engine.Kind{engine.Elasticsearch, engine.MongoDB, engine.MSSQL}},
	} {
		var got []engine.Kind
		for _, kind := range kinds() {
			if tc.has(kind) {
				got = append(got, kind)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s engines are %v, want %v", name, got, tc.want)
		}
	}
}

// TestDatabaseDefinition holds that a synced database of any engine can be written
// as its restore script without a connection, but Redis, which has no schema, and
// which engines' scripts have a header.
func TestDatabaseDefinition(t *testing.T) {
	headers := []engine.Kind{engine.MariaDB, engine.MySQL, engine.OceanBase, engine.Postgres, engine.TiDB}
	for _, kind := range kinds() {
		definer, ok := Capability[analysis.Definer](kind)
		if kind == engine.Redis {
			if ok {
				t.Error("Redis has a definition writer")
			}
			continue
		}
		if !ok || definer.Definitions().Database == nil {
			t.Errorf("%s has no writer of a database's definition", kind)
			continue
		}
		write := func(options analysis.DefinitionOptions) string {
			text, err := definer.Definitions().Database(&metadata.DatabaseSchemaMetadata{Name: "d", Schemas: []*metadata.SchemaMetadata{{Name: "s"}}}, options)
			if err != nil {
				t.Errorf("%s: %v", kind, err)
			}
			return text
		}
		plain, headed := write(analysis.DefinitionOptions{}), write(analysis.DefinitionOptions{PrintHeader: true})
		if slices.Contains(headers, kind) != (plain != headed) {
			t.Errorf("%s writes %q, and with a header %q", kind, plain, headed)
		}
	}
}

func TestSessionSchema(t *testing.T) {
	type answer struct {
		schema string
		ok     bool
	}
	for _, tc := range []struct {
		kind               engine.Kind
		database, selected string
		want               answer
	}{
		{engine.Postgres, "db", "", answer{"", false}},
		{engine.Postgres, "db", "s", answer{"s", true}},
		{engine.Oracle, "DB", "", answer{"DB", true}},
		{engine.Oracle, "DB", "S", answer{"S", true}},
		{engine.Oracle, "", "", answer{"", false}},
		{engine.MySQL, "db", "s", answer{"", true}},
		{engine.MariaDB, "db", "", answer{"", true}},
		{engine.TiDB, "db", "", answer{"", true}},
		{engine.OceanBase, "db", "", answer{"", true}},
	} {
		resolver, _ := Capability[analysis.SessionSchemaResolver](tc.kind)
		schema, ok := resolver.SessionSchema(tc.database, tc.selected)
		if got := (answer{schema, ok}); got != tc.want {
			t.Errorf("%s.SessionSchema(%q, %q) = %v, want %v", tc.kind, tc.database, tc.selected, got, tc.want)
		}
	}
}

func TestExecution(t *testing.T) {
	for kind, want := range map[engine.Kind]analysis.Execution{
		engine.MSSQL:         {ScriptScoped: true},
		engine.Elasticsearch: {ExplainRuns: true},
		engine.MongoDB:       {CreateDatabaseInDatabase: true},
	} {
		describer, _ := Capability[analysis.ExecutionDescriber](kind)
		if got := describer.Execution(); got != want {
			t.Errorf("%s.Execution() = %+v, want %+v", kind, got, want)
		}
	}
}

func has[T any](kind engine.Kind) bool {
	_, ok := Capability[T](kind)
	return ok
}
