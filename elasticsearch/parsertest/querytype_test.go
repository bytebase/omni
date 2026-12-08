package parsertest

import (
	"testing"

	"github.com/bytebase/omni/elasticsearch"
)

func TestClassifyRequest(t *testing.T) {
	const (
		selectType = elasticsearch.QueryTypeSelect
		info       = elasticsearch.QueryTypeSelectInfoSchema
		ddl        = elasticsearch.QueryTypeDDL
		dml        = elasticsearch.QueryTypeDML
	)
	cases := []struct {
		name   string
		method string
		url    string
		want   elasticsearch.QueryType
	}{
		// GET and HEAD read documents, or metadata.
		{"GET index search", "GET", "/my-index/_search", selectType},
		{"GET relative search", "GET", "_search", selectType},
		{"GET all indices search", "GET", "/_all/_search", selectType},
		{"GET index list search", "GET", "/index1,index2/_search", selectType},
		{"GET document", "GET", "/my-index/_doc/1", selectType},
		{"GET explain", "GET", "/my-index/_explain/1", selectType},
		{"GET scroll", "GET", "/_search/scroll", selectType},
		{"GET sql", "GET", "/_sql?format=txt", selectType},
		{"GET ml results", "GET", "/_ml/anomaly_detectors/job/results/records", selectType},
		{"GET ml datafeed preview", "GET", "/_ml/datafeeds/feed/_preview", selectType},
		{"GET transform preview", "GET", "/_transform/t/_preview", selectType},
		{"GET connector secret", "GET", "/_connector/_secret/id", selectType},
		{"GET search application search", "GET", "/_application/search_application/app/_search", selectType},
		{"GET ingest simulate", "GET", "/_ingest/pipeline/p/_simulate", selectType},
		{"GET analyze", "GET", "/_analyze", selectType},
		{"GET fleet global checkpoints", "GET", "/my-index/_fleet/global_checkpoints", selectType},
		{"GET source", "GET", "/my-index/_source/1", selectType},
		{"HEAD document", "HEAD", "/my-index/_doc/1", selectType},
		{"GET root", "GET", "/", info},
		{"HEAD root", "HEAD", "/", info},
		{"GET index", "GET", "/my-index", info},
		{"HEAD index", "HEAD", "/my-index", info},
		{"GET all indices", "GET", "/_all", info},
		{"GET _cat/indices", "GET", "/_cat/indices", info},
		{"GET _cluster/health", "GET", "/_cluster/health", info},
		{"GET _nodes/stats", "GET", "/_nodes/stats", info},
		{"GET mapping", "GET", "/my-index/_mapping", info},
		{"GET settings", "GET", "/_settings", info},
		{"GET alias", "GET", "/my-index/_alias/a", info},
		{"GET stats", "GET", "/my-index/_stats", info},
		{"GET index template", "GET", "/_index_template/t", info},
		{"GET ilm explain", "GET", "/my-index/_ilm/explain", info},
		{"GET tasks", "GET", "/_tasks", info},
		{"GET security user", "GET", "/_security/user", info},
		{"GET ml jobs", "GET", "/_ml/anomaly_detectors", info},
		{"GET stored script", "GET", "/_scripts/s", info},
		{"HEAD alias", "HEAD", "/_alias/a", info},
		{"relative GET _cat/health", "GET", "_cat/health", info},

		// A GET that Elasticsearch runs as a write, and a HEAD that falls
		// back to it.
		{"GET flush", "GET", "/my-index/_flush", ddl},
		{"GET root flush", "GET", "/_flush", ddl},
		{"HEAD flush", "HEAD", "/_flush", ddl},
		{"GET refresh", "GET", "/my-index/_refresh", ddl},
		{"GET reload search analyzers", "GET", "/my-index/_reload_search_analyzers", ddl},
		{"GET painless execute", "GET", "/_scripts/painless/_execute", ddl},
		{"GET enroll kibana", "GET", "/_security/enroll/kibana", ddl},
		{"GET enroll node", "GET", "/_security/enroll/node", ddl},

		// A GET to an API not known to answer one is typed as a POST to it.
		{"GET unknown API", "GET", "/_unknown", ddl},
		{"GET index close", "GET", "/my-index/_close", ddl},
		{"GET bulk", "GET", "/_bulk", dml},
		{"GET index path that is not an API", "GET", "/my-index/foo", ddl},

		// An index name or document ID that looks like an API is not one.
		{"GET index named like _cat", "GET", "/my_cat/_search", selectType},
		{"POST doc to index named like a search", "POST", "/logs_search/_doc", dml},
		{"POST doc to index named like sql", "POST", "/my_sql_logs/_doc", dml},
		{"POST doc to index named like count", "POST", "/foo_count/_doc", dml},
		{"POST doc to index named like explain", "POST", "/x_explain/_doc", dml},
		{"POST doc with ID _explain", "POST", "/my-index/_doc/_explain", dml},
		{"POST doc with ID _search", "POST", "/my-index/_doc/_search", dml},
		{"PUT index named like docs", "PUT", "/my_docs", ddl},
		{"DELETE index named like doc", "DELETE", "/my_doc", ddl},

		// Elasticsearch decodes a segment before it routes it.
		{"GET percent-encoded flush", "GET", "/my-index/%5Fflush", ddl},
		{"POST percent-encoded doc", "POST", "/my-index/%5Fdoc", dml},
		{"GET percent-encoded index search", "GET", "/%3Clogs-%7Bnow%2Fd%7D%3E/_search", selectType},
		{"GET undecodable path", "GET", "/my-index/%zz", ddl},

		// DELETE drops an index or object; a document delete is DML.
		{"DELETE document", "DELETE", "/my-index/_doc/1", dml},
		{"DELETE index", "DELETE", "/my-index", ddl},
		{"DELETE alias", "DELETE", "/my-index/_alias/a", ddl},
		{"DELETE scroll", "DELETE", "/_search/scroll", ddl},

		// PUT writes a document or changes a definition.
		{"PUT _doc with id", "PUT", "/my-index/_doc/1", dml},
		{"PUT _create with id", "PUT", "/my-index/_create/1", dml},
		{"PUT _bulk", "PUT", "/_bulk", dml},
		{"PUT index _bulk", "PUT", "/my-index/_bulk", dml},
		{"PUT index", "PUT", "/my-index", ddl},
		{"PUT mapping", "PUT", "/my-index/_mapping", ddl},
		{"PUT settings", "PUT", "/my-index/_settings", ddl},
		{"PUT cluster settings", "PUT", "/_cluster/settings", ddl},

		// POST reads through the search APIs.
		{"POST _search", "POST", "/my-index/_search", selectType},
		{"POST _search with query string", "POST", "/my-index/_search?size=0", selectType},
		{"POST _search/template", "POST", "/my-index/_search/template", selectType},
		{"POST scroll", "POST", "/_search/scroll", selectType},
		{"POST _msearch", "POST", "/_msearch", selectType},
		{"POST _msearch/template", "POST", "/_msearch/template", selectType},
		{"POST _count", "POST", "/my-index/_count", selectType},
		{"POST _mget", "POST", "/my-index/_mget", selectType},
		{"POST _explain", "POST", "/my-index/_explain/1", selectType},
		{"POST _field_caps", "POST", "/_field_caps", selectType},
		{"POST _validate/query", "POST", "/my-index/_validate/query", selectType},
		{"POST _search_shards", "POST", "/my-index/_search_shards", selectType},
		{"POST _terms_enum", "POST", "/my-index/_terms_enum", selectType},
		{"POST _termvectors", "POST", "/my-index/_termvectors", selectType},
		{"POST _mtermvectors", "POST", "/_mtermvectors", selectType},
		{"POST _render/template", "POST", "/_render/template", selectType},
		{"POST _rank_eval", "POST", "/_rank_eval", selectType},
		{"POST _knn_search", "POST", "/my-index/_knn_search", selectType},
		{"POST _mvt", "POST", "/my-index/_mvt/field/0/0/0", selectType},
		{"POST _sql", "POST", "/_sql", selectType},
		{"POST _sql/translate", "POST", "/_sql/translate", selectType},
		{"POST ES|QL query", "POST", "/_query", selectType},
		{"POST ES|QL async query", "POST", "/_query/async", selectType},
		{"POST _eql/search", "POST", "/my-index/_eql/search", selectType},
		{"POST fleet search", "POST", "/my-index/_fleet/_fleet_search", selectType},
		{"POST fleet msearch", "POST", "/_fleet/_fleet_msearch", selectType},
		{"POST _graph/explore", "POST", "/my-index/_graph/explore", selectType},
		{"POST _rollup_search", "POST", "/my-index/_rollup_search", selectType},
		{"POST _async_search", "POST", "/my-index/_async_search", selectType},
		{"POST search application search", "POST", "/_application/search_application/app/_search", selectType},
		{"POST ml explain", "POST", "/_ml/data_frame/analytics/_explain", selectType},
		{"POST allocation explain", "POST", "/_cluster/allocation/explain", info},

		// POST writes documents.
		{"POST _doc", "POST", "/my-index/_doc", dml},
		{"POST _create", "POST", "/my-index/_create/1", dml},
		{"POST _update", "POST", "/my-index/_update/1", dml},
		{"POST _bulk", "POST", "/_bulk", dml},
		{"POST _delete_by_query", "POST", "/my-index/_delete_by_query", dml},
		{"POST _update_by_query", "POST", "/my-index/_update_by_query", dml},
		{"POST _reindex", "POST", "/_reindex", dml},
		{"POST reindex rethrottle", "POST", "/_reindex/task/_rethrottle", dml},
		{"POST sql cursor close", "POST", "/_sql/close", dml},
		{"POST ES|QL async query stop", "POST", "/_query/async/id/stop", dml},

		// Every other POST is DDL.
		{"POST index create", "POST", "/my-new-index", ddl},
		{"POST _aliases", "POST", "/_aliases", ddl},
		{"POST _shrink", "POST", "/my-index/_shrink/my-shrunk-index", ddl},
		{"POST flush", "POST", "/my-index/_flush", ddl},
		{"POST cluster reroute", "POST", "/_cluster/reroute", ddl},
		{"POST cluster voting config exclusions", "POST", "/_cluster/voting_config_exclusions", ddl},
		{"POST cluster settings", "POST", "/_cluster/settings", ddl},
		{"POST _cat", "POST", "/_cat/indices", ddl},
		{"POST reload secure settings", "POST", "/_nodes/reload_secure_settings", ddl},
		{"POST node reload secure settings", "POST", "/_nodes/node-1/reload_secure_settings", ddl},
		{"POST reload search analyzers", "POST", "/my-index/_reload_search_analyzers", ddl},
		{"POST searchable snapshots cache clear", "POST", "/_searchable_snapshots/cache/clear", ddl},
		{"POST cross-cluster API key", "POST", "/_security/cross_cluster/api_key", ddl},
		{"POST API key bulk update", "POST", "/_security/api_key/_bulk_update", ddl},
		{"POST painless execute", "POST", "/_scripts/painless/_execute", ddl},
		{"POST ml job open", "POST", "/_ml/anomaly_detectors/job/_open", ddl},
		{"POST unknown API", "POST", "/_unknown", ddl},
		{"POST path that is not an endpoint", "POST", "/my-index/_search_template", ddl},

		// PATCH, the one other Console method, routes to no endpoint; a
		// method the Console does not send is typed as a write too.
		{"PATCH document", "PATCH", "/my-index/_doc/1", dml},
		{"CONNECT", "CONNECT", "/", dml},
		{"OPTIONS", "OPTIONS", "/", dml},

		// Methods match whatever their case.
		{"lowercase get", "get", "/my-index/_search", selectType},
		{"mixed case Post", "Post", "/_bulk", dml},
		{"lowercase delete", "delete", "/my-index/_doc/1", dml},
		{"uppercase API segment", "GET", "/my-index/_FLUSH", ddl},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := elasticsearch.ClassifyRequest(tc.method, tc.url)
			if got != tc.want {
				t.Errorf("ClassifyRequest(%q, %q) = %v, want %v", tc.method, tc.url, got, tc.want)
			}
		})
	}
}
