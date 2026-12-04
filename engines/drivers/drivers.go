// Package drivers answers each engine's driver.Engine by engine.Kind. It is
// apart from package engines because it links every engine's database client.
package drivers

import (
	bigquerydriver "github.com/bytebase/omni/bigquery/driver"
	cassandradriver "github.com/bytebase/omni/cassandra/driver"
	clickhousedriver "github.com/bytebase/omni/clickhouse/driver"
	cockroachdbdriver "github.com/bytebase/omni/cockroachdb/driver"
	cosmosdbdriver "github.com/bytebase/omni/cosmosdb/driver"
	databricksdriver "github.com/bytebase/omni/databricks/driver"
	dorisdriver "github.com/bytebase/omni/doris/driver"
	"github.com/bytebase/omni/driver"
	dynamodbdriver "github.com/bytebase/omni/dynamodb/driver"
	elasticsearchdriver "github.com/bytebase/omni/elasticsearch/driver"
	"github.com/bytebase/omni/engine"
	hivedriver "github.com/bytebase/omni/hive/driver"
	mariadbdriver "github.com/bytebase/omni/mariadb/driver"
	mongodriver "github.com/bytebase/omni/mongo/driver"
	mssqldriver "github.com/bytebase/omni/mssql/driver"
	mysqldriver "github.com/bytebase/omni/mysql/driver"
	oceanbasedriver "github.com/bytebase/omni/oceanbase/driver"
	oracledriver "github.com/bytebase/omni/oracle/driver"
	pgdriver "github.com/bytebase/omni/pg/driver"
	redisdriver "github.com/bytebase/omni/redis/driver"
	redshiftdriver "github.com/bytebase/omni/redshift/driver"
	snowflakedriver "github.com/bytebase/omni/snowflake/driver"
	spannerdriver "github.com/bytebase/omni/spanner/driver"
	starrocksdriver "github.com/bytebase/omni/starrocks/driver"
	tidbdriver "github.com/bytebase/omni/tidb/driver"
	trinodriver "github.com/bytebase/omni/trino/driver"
)

var engines = map[engine.Kind]driver.Engine{
	engine.BigQuery:      bigquerydriver.Engine,
	engine.Cassandra:     cassandradriver.Engine,
	engine.ClickHouse:    clickhousedriver.Engine,
	engine.CockroachDB:   cockroachdbdriver.Engine,
	engine.CosmosDB:      cosmosdbdriver.Engine,
	engine.Databricks:    databricksdriver.Engine,
	engine.Doris:         dorisdriver.Engine,
	engine.DynamoDB:      dynamodbdriver.Engine,
	engine.Elasticsearch: elasticsearchdriver.Engine,
	engine.Hive:          hivedriver.Engine,
	engine.MariaDB:       mariadbdriver.Engine,
	engine.MongoDB:       mongodriver.Engine,
	engine.MSSQL:         mssqldriver.Engine,
	engine.MySQL:         mysqldriver.Engine,
	engine.OceanBase:     oceanbasedriver.Engine,
	engine.Oracle:        oracledriver.Engine,
	engine.Postgres:      pgdriver.Engine,
	engine.Redis:         redisdriver.Engine,
	engine.Redshift:      redshiftdriver.Engine,
	engine.Snowflake:     snowflakedriver.Engine,
	engine.Spanner:       spannerdriver.Engine,
	engine.StarRocks:     starrocksdriver.Engine,
	engine.TiDB:          tidbdriver.Engine,
	engine.Trino:         trinodriver.Engine,
}

// Engine returns kind's driver, none for the zero Kind.
func Engine(kind engine.Kind) (driver.Engine, bool) {
	e, ok := engines[kind]
	return e, ok
}
