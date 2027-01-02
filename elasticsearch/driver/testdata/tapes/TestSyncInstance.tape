-- pin: driver docker.elastic.co/elasticsearch/elasticsearch:8.19.25 sha256:5bfdf4313b9bc05c0d46fe219d6e67710eb0c7654ed6c275167bdf9beefc56f0 8.19.25

== TestSyncInstance driver#1
> raw
| {"method":"PUT","route":"/alpha","body":"{  \"settings\": {    \"number_of_shards\": 1,    \"number_of_replicas\": 0  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"alpha\",\"shards_acknowledged\":true}"}
> raw
| {"method":"POST","route":"/alpha/_doc/1","body":"{\"name\": \"row 1\", \"n\": 1}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"1\",\"_index\":\"alpha\",\"_primary_term\":1,\"_seq_no\":0,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/alpha/_doc/2","body":"{\"name\": \"row 2\", \"n\": 2}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"2\",\"_index\":\"alpha\",\"_primary_term\":1,\"_seq_no\":1,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/alpha/_doc/3","body":"{\"name\": \"row 3\", \"n\": 3}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"3\",\"_index\":\"alpha\",\"_primary_term\":1,\"_seq_no\":2,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/alpha/_doc/big","body":"{\"big\": 9007199254740993, \"name\": \"big\"}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"big\",\"_index\":\"alpha\",\"_primary_term\":1,\"_seq_no\":3,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/alpha/_doc/app_bulk","body":"{\"errors\": true, \"items\": [{\"update\": {\"error\": {\"reason\": \"logged application error\"}}}]}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"app_bulk\",\"_index\":\"alpha\",\"_primary_term\":1,\"_seq_no\":4,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/alpha/_refresh"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1}}"}
> raw
| {"method":"PUT","route":"/beta","body":"{  \"settings\": {    \"number_of_shards\": 1,    \"number_of_replicas\": 0  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"beta\",\"shards_acknowledged\":true}"}
> raw
| {"method":"POST","route":"/beta/_doc/1","body":"{\"name\": \"row 1\", \"n\": 1}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"1\",\"_index\":\"beta\",\"_primary_term\":1,\"_seq_no\":0,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/beta/_doc/2","body":"{\"name\": \"row 2\", \"n\": 2}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"2\",\"_index\":\"beta\",\"_primary_term\":1,\"_seq_no\":1,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/beta/_doc/3","body":"{\"name\": \"row 3\", \"n\": 3}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"3\",\"_index\":\"beta\",\"_primary_term\":1,\"_seq_no\":2,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/beta/_doc/4","body":"{\"name\": \"row 4\", \"n\": 4}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"4\",\"_index\":\"beta\",\"_primary_term\":1,\"_seq_no\":3,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/beta/_doc/5","body":"{\"name\": \"row 5\", \"n\": 5}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"5\",\"_index\":\"beta\",\"_primary_term\":1,\"_seq_no\":4,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"result\":\"created\"}"}
> raw
| {"method":"POST","route":"/beta/_refresh"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1}}"}
> raw
| {"method":"PUT","route":"/hidden-one","body":"{  \"settings\": {    \"number_of_shards\": 1,    \"number_of_replicas\": 0,    \"index.hidden\": true  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"hidden-one\",\"shards_acknowledged\":true}"}
> raw
| {"method":"GET","route":"/"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"version\":{\"number\":\"8.19.25\"}}"}
> raw
| {"method":"GET","route":"/*?expand_wildcards=open,closed\u0026flat_settings=true"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"alpha\":{\"aliases\":{},\"mappings\":{\"properties\":{\"big\":{\"type\":\"long\"},\"errors\":{\"type\":\"boolean\"},\"items\":{\"properties\":{\"update\":{\"properties\":{\"error\":{\"properties\":{\"reason\":{\"type\":\"text\",\"fields\":{\"keyword\":{\"type\":\"keyword\",\"ignore_above\":256}}}}}}}}},\"n\":{\"type\":\"long\"},\"name\":{\"type\":\"text\",\"fields\":{\"keyword\":{\"type\":\"keyword\",\"ignore_above\":256}}}}},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"alpha\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}},\"beta\":{\"aliases\":{},\"mappings\":{\"properties\":{\"n\":{\"type\":\"long\"},\"name\":{\"type\":\"text\",\"fields\":{\"keyword\":{\"type\":\"keyword\",\"ignore_above\":256}}}}},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"beta\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}}}"}
> raw
| {"method":"GET","route":"/_data_stream"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"data_streams\":[]}"}
> raw
| {"method":"GET","route":"/_cat/indices?format=json\u0026pretty"}
< raw
| {"status":200,"contentType":"application/json","body":"[{\"index\":\"alpha\",\"docs.count\":\"5\",\"store.size\":\"6.6kb\"},{\"index\":\"beta\",\"docs.count\":\"5\",\"store.size\":\"5.1kb\"}]"}
> raw
| {"method":"GET","route":"/_alias"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".security-7\":{\"aliases\":{\".security\":{}}},\"alpha\":{\"aliases\":{}},\"beta\":{\"aliases\":{}},\"hidden-one\":{\"aliases\":{}}}"}
> raw
| {"method":"GET","route":"/_security/user"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"apm_system\":{\"roles\":[\"apm_system\"]},\"beats_system\":{\"roles\":[\"beats_system\"]},\"elastic\":{\"roles\":[\"superuser\"]},\"kibana\":{\"roles\":[\"kibana_system\"]},\"kibana_system\":{\"roles\":[\"kibana_system\"]},\"logstash_system\":{\"roles\":[\"logstash_system\"]},\"remote_monitoring_user\":{\"roles\":[\"remote_monitoring_collector\",\"remote_monitoring_agent\"]}}"}
