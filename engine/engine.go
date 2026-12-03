// Package engine names the database engines omni supports, for the shared
// packages whose answer differs by engine.
package engine

import "strconv"

// Kind is a database engine. The zero Kind is no engine, and every shared
// package gives it its default answer.
type Kind int

const (
	_ Kind = iota
	BigQuery
	Cassandra
	ClickHouse
	CockroachDB
	CosmosDB
	Databricks
	Doris
	DynamoDB
	Elasticsearch
	Hive
	MariaDB
	MongoDB
	MSSQL
	MySQL
	OceanBase
	Oracle
	Postgres
	Redis
	Redshift
	Snowflake
	Spanner
	StarRocks
	TiDB
	Trino
	kindEnd
)

var names = [kindEnd]string{
	BigQuery:      "BIGQUERY",
	Cassandra:     "CASSANDRA",
	ClickHouse:    "CLICKHOUSE",
	CockroachDB:   "COCKROACHDB",
	CosmosDB:      "COSMOSDB",
	Databricks:    "DATABRICKS",
	Doris:         "DORIS",
	DynamoDB:      "DYNAMODB",
	Elasticsearch: "ELASTICSEARCH",
	Hive:          "HIVE",
	MariaDB:       "MARIADB",
	MongoDB:       "MONGODB",
	MSSQL:         "MSSQL",
	MySQL:         "MYSQL",
	OceanBase:     "OCEANBASE",
	Oracle:        "ORACLE",
	Postgres:      "POSTGRES",
	Redis:         "REDIS",
	Redshift:      "REDSHIFT",
	Snowflake:     "SNOWFLAKE",
	Spanner:       "SPANNER",
	StarRocks:     "STARROCKS",
	TiDB:          "TIDB",
	Trino:         "TRINO",
}

// String returns the engine's name in capitals, as messages spell it.
func (k Kind) String() string {
	if k > 0 && k < kindEnd {
		return names[k]
	}
	return "Kind(" + strconv.Itoa(int(k)) + ")"
}
