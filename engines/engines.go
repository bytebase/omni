// Package engines answers each engine's capability values by engine.Kind: its
// analysis package's Engine and, where it has them, its catalog, completion,
// deparse, review (SQL Review V2) and v1review (SQL Review V1) packages'. A
// caller reads a capability by the contract interface the value implements.
// Driver engines are in engines/drivers, so a caller of this package links no
// database client.
package engines

import (
	"slices"

	bigqueryanalysis "github.com/bytebase/omni/bigquery/analysis"
	bigquerydeparse "github.com/bytebase/omni/bigquery/deparse"
	bigqueryv1review "github.com/bytebase/omni/bigquery/v1review"
	cassandraanalysis "github.com/bytebase/omni/cassandra/analysis"
	cassandradeparse "github.com/bytebase/omni/cassandra/deparse"
	clickhouseanalysis "github.com/bytebase/omni/clickhouse/analysis"
	clickhousecompletion "github.com/bytebase/omni/clickhouse/completion"
	cockroachdbanalysis "github.com/bytebase/omni/cockroachdb/analysis"
	cockroachdbcatalog "github.com/bytebase/omni/cockroachdb/catalog"
	cockroachdbcompletion "github.com/bytebase/omni/cockroachdb/completion"
	cosmosdbanalysis "github.com/bytebase/omni/cosmosdb/analysis"
	databricksanalysis "github.com/bytebase/omni/databricks/analysis"
	databrickscompletion "github.com/bytebase/omni/databricks/completion"
	databricksdeparse "github.com/bytebase/omni/databricks/deparse"
	dorisanalysis "github.com/bytebase/omni/doris/analysis"
	doriscompletion "github.com/bytebase/omni/doris/completion"
	dorisdeparse "github.com/bytebase/omni/doris/deparse"
	dynamodbanalysis "github.com/bytebase/omni/dynamodb/analysis"
	dynamodbcompletion "github.com/bytebase/omni/dynamodb/completion"
	elasticsearchanalysis "github.com/bytebase/omni/elasticsearch/analysis"
	"github.com/bytebase/omni/engine"
	hiveanalysis "github.com/bytebase/omni/hive/analysis"
	hivedeparse "github.com/bytebase/omni/hive/deparse"
	mariadbanalysis "github.com/bytebase/omni/mariadb/analysis"
	mariadbcompletion "github.com/bytebase/omni/mariadb/completion"
	mariadbreview "github.com/bytebase/omni/mariadb/review"
	mariadbv1review "github.com/bytebase/omni/mariadb/v1review"
	mongoanalysis "github.com/bytebase/omni/mongo/analysis"
	mongocatalog "github.com/bytebase/omni/mongo/catalog"
	mongocompletion "github.com/bytebase/omni/mongo/completion"
	mssqlanalysis "github.com/bytebase/omni/mssql/analysis"
	mssqlcatalog "github.com/bytebase/omni/mssql/catalog"
	mssqlcompletion "github.com/bytebase/omni/mssql/completion"
	mssqlreview "github.com/bytebase/omni/mssql/review"
	mssqlv1review "github.com/bytebase/omni/mssql/v1review"
	mysqlanalysis "github.com/bytebase/omni/mysql/analysis"
	mysqlcompletion "github.com/bytebase/omni/mysql/completion"
	mysqlreview "github.com/bytebase/omni/mysql/review"
	mysqlv1review "github.com/bytebase/omni/mysql/v1review"
	oceanbaseanalysis "github.com/bytebase/omni/oceanbase/analysis"
	oceanbasecompletion "github.com/bytebase/omni/oceanbase/completion"
	oceanbasereview "github.com/bytebase/omni/oceanbase/review"
	oceanbasev1review "github.com/bytebase/omni/oceanbase/v1review"
	oracleanalysis "github.com/bytebase/omni/oracle/analysis"
	oraclecatalog "github.com/bytebase/omni/oracle/catalog"
	oraclecompletion "github.com/bytebase/omni/oracle/completion"
	oraclereview "github.com/bytebase/omni/oracle/review"
	oraclev1review "github.com/bytebase/omni/oracle/v1review"
	pganalysis "github.com/bytebase/omni/pg/analysis"
	pgcompletion "github.com/bytebase/omni/pg/completion"
	pgreview "github.com/bytebase/omni/pg/review"
	pgv1review "github.com/bytebase/omni/pg/v1review"
	redisanalysis "github.com/bytebase/omni/redis/analysis"
	redshiftanalysis "github.com/bytebase/omni/redshift/analysis"
	redshiftcompletion "github.com/bytebase/omni/redshift/completion"
	redshiftv1review "github.com/bytebase/omni/redshift/v1review"
	snowflakeanalysis "github.com/bytebase/omni/snowflake/analysis"
	snowflakecompletion "github.com/bytebase/omni/snowflake/completion"
	snowflakedeparse "github.com/bytebase/omni/snowflake/deparse"
	snowflakereview "github.com/bytebase/omni/snowflake/review"
	snowflakev1review "github.com/bytebase/omni/snowflake/v1review"
	spanneranalysis "github.com/bytebase/omni/spanner/analysis"
	spannerdeparse "github.com/bytebase/omni/spanner/deparse"
	starrocksanalysis "github.com/bytebase/omni/starrocks/analysis"
	starrockscompletion "github.com/bytebase/omni/starrocks/completion"
	starrocksdeparse "github.com/bytebase/omni/starrocks/deparse"
	tidbanalysis "github.com/bytebase/omni/tidb/analysis"
	tidbcompletion "github.com/bytebase/omni/tidb/completion"
	tidbreview "github.com/bytebase/omni/tidb/review"
	tidbv1review "github.com/bytebase/omni/tidb/v1review"
	trinoanalysis "github.com/bytebase/omni/trino/analysis"
	trinocompletion "github.com/bytebase/omni/trino/completion"
	trinodeparse "github.com/bytebase/omni/trino/deparse"
)

var values = map[engine.Kind][]any{
	engine.BigQuery:      {bigqueryanalysis.Engine, bigquerydeparse.Engine, bigqueryv1review.Engine},
	engine.Cassandra:     {cassandraanalysis.Engine, cassandradeparse.Engine},
	engine.ClickHouse:    {clickhouseanalysis.Engine, clickhousecompletion.Engine},
	engine.CockroachDB:   {cockroachdbanalysis.Engine, cockroachdbcatalog.Engine, cockroachdbcompletion.Engine},
	engine.CosmosDB:      {cosmosdbanalysis.Engine},
	engine.Databricks:    {databricksanalysis.Engine, databrickscompletion.Engine, databricksdeparse.Engine},
	engine.Doris:         {dorisanalysis.Engine, doriscompletion.Engine, dorisdeparse.Engine},
	engine.DynamoDB:      {dynamodbanalysis.Engine, dynamodbcompletion.Engine},
	engine.Elasticsearch: {elasticsearchanalysis.Engine},
	engine.Hive:          {hiveanalysis.Engine, hivedeparse.Engine},
	engine.MariaDB:       {mariadbanalysis.Engine, mariadbcompletion.Engine, mariadbreview.Engine, mariadbv1review.Engine},
	engine.MongoDB:       {mongoanalysis.Engine, mongocatalog.Engine, mongocompletion.Engine},
	engine.MSSQL:         {mssqlanalysis.Engine, mssqlcatalog.Engine, mssqlcompletion.Engine, mssqlreview.Engine, mssqlv1review.Engine},
	engine.MySQL:         {mysqlanalysis.Engine, mysqlcompletion.Engine, mysqlreview.Engine, mysqlv1review.Engine},
	engine.OceanBase:     {oceanbaseanalysis.Engine, oceanbasecompletion.Engine, oceanbasereview.Engine, oceanbasev1review.Engine},
	engine.Oracle:        {oracleanalysis.Engine, oraclecatalog.Engine, oraclecompletion.Engine, oraclereview.Engine, oraclev1review.Engine},
	engine.Postgres:      {pganalysis.Engine, pgcompletion.Engine, pgreview.Engine, pgv1review.Engine},
	engine.Redis:         {redisanalysis.Engine},
	engine.Redshift:      {redshiftanalysis.Engine, redshiftcompletion.Engine, redshiftv1review.Engine},
	engine.Snowflake:     {snowflakeanalysis.Engine, snowflakecompletion.Engine, snowflakedeparse.Engine, snowflakereview.Engine, snowflakev1review.Engine},
	engine.Spanner:       {spanneranalysis.Engine, spannerdeparse.Engine},
	engine.StarRocks:     {starrocksanalysis.Engine, starrockscompletion.Engine, starrocksdeparse.Engine},
	engine.TiDB:          {tidbanalysis.Engine, tidbcompletion.Engine, tidbreview.Engine, tidbv1review.Engine},
	engine.Trino:         {trinoanalysis.Engine, trinocompletion.Engine, trinodeparse.Engine},
}

// Values returns a copy of kind's capability values, none for the zero Kind.
func Values(kind engine.Kind) []any {
	return slices.Clone(values[kind])
}

// Capability returns kind's value implementing T, the contract interface of a
// capability.
func Capability[T any](kind engine.Kind) (T, bool) {
	for _, value := range values[kind] {
		if c, ok := value.(T); ok {
			return c, true
		}
	}
	var zero T
	return zero, false
}
