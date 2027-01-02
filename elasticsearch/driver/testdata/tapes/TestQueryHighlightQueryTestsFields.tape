-- pin: driver docker.elastic.co/elasticsearch/elasticsearch:8.19.25 sha256:5bfdf4313b9bc05c0d46fe219d6e67710eb0c7654ed6c275167bdf9beefc56f0 8.19.25

== TestQueryHighlightQueryTestsFields driver#1
> raw
| {"method":"PUT","route":"/people","body":"{\"settings\": {\"number_of_shards\": 1, \"number_of_replicas\": 0}, \"mappings\": {\"properties\": {\"ssn\": {\"type\": \"keyword\"}, \"name\": {\"type\": \"text\"}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"people\",\"shards_acknowledged\":true}"}
> raw
| {"method":"POST","route":"/people/_doc/1?refresh=true","body":"{\"ssn\": \"123-45-6789\", \"name\": \"Ann\"}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"1\",\"_index\":\"people\",\"_primary_term\":1,\"_seq_no\":0,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"forced_refresh\":true,\"result\":\"created\"}"}
> raw
| {"method":"GET","route":"/*?expand_wildcards=open,closed\u0026flat_settings=true"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"aliases\":{},\"mappings\":{\"properties\":{\"name\":{\"type\":\"text\"},\"ssn\":{\"type\":\"keyword\"}}},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"people\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}}}"}
> raw
| {"method":"GET","route":"/_data_stream"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"data_streams\":[]}"}
> raw
| {"method":"GET","route":"/_cat/indices?format=json\u0026pretty"}
< raw
| {"status":200,"contentType":"application/json","body":"[{\"index\":\"people\",\"docs.count\":\"1\",\"store.size\":\"4.6kb\"}]"}
> raw
| {"method":"GET","route":"/_alias"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".security-7\":{\"aliases\":{\".security\":{}}},\"people\":{\"aliases\":{}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"query\": {\"match_all\": {}}, \"highlight\": {\"fields\": {\"name\": {\"highlight_query\": {\"bool\": {\"must\": [{\"match\": {\"name\": \"Ann\"}}, {\"term\": {\"ssn\": \"123-45-6789\"}}]}}}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0,\"highlight\":{\"name\":[\"\\u003cem\\u003eAnn\\u003c/em\\u003e\"]}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"name\":{\"type\":\"text\"},\"ssn\":{\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"query\": {\"match_all\": {}}, \"highlight\": {\"fields\": {\"name\": {\"highlight_query\": {\"bool\": {\"must\": [{\"match\": {\"name\": \"Ann\"}}, {\"term\": {\"ssn\": \"000-00-0000\"}}]}}}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"name\":{\"type\":\"text\"},\"ssn\":{\"type\":\"keyword\"}}}}}"}
