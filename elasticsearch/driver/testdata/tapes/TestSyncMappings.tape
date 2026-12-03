-- pin: driver docker.elastic.co/elasticsearch/elasticsearch:8.19.25 sha256:5bfdf4313b9bc05c0d46fe219d6e67710eb0c7654ed6c275167bdf9beefc56f0 8.19.25

== TestSyncMappings driver#1
> raw
| {"method":"PUT","route":"/people","body":"{\"settings\": {\"number_of_shards\": 1, \"number_of_replicas\": 0}, \"mappings\": {\"runtime\": {\"ssn_rt\": {\"type\": \"keyword\", \"script\": {\"source\": \"emit(doc['ssn'].value)\"}}, \"comp\": {\"type\": \"composite\", \"script\": \"emit(['a': doc['ssn'].value])\", \"fields\": {\"a\": {\"type\": \"keyword\"}}}}, \"properties\": {\"ssn\": {\"type\": \"keyword\", \"copy_to\": \"all_text\", \"fields\": {\"raw\": {\"type\": \"text\"}}}, \"ssn_alias\": {\"type\": \"alias\", \"path\": \"ssn\"}, \"name\": {\"type\": \"text\"}, \"addr\": {\"properties\": {\"zip\": {\"type\": \"keyword\", \"copy_to\": [\"all_text\"]}}}, \"all_text\": {\"type\": \"text\", \"fields\": {\"kw\": {\"type\": \"keyword\"}}}, \"kids\": {\"type\": \"nested\", \"properties\": {\"kssn\": {\"type\": \"keyword\"}}}, \"attributes\": {\"type\": \"passthrough\", \"priority\": 10, \"properties\": {\"pssn\": {\"type\": \"keyword\"}}}, \"loc\": {\"type\": \"geo_point\"}, \"attrs\": {\"type\": \"flattened\"}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"people\",\"shards_acknowledged\":true}"}
> raw
| {"method":"POST","route":"/people/_doc/1?refresh=true","body":"{\"ssn\": \"Ann 123-45-6789\", \"name\": \"Ann\", \"kids\": [{\"kssn\": \"kid-6789\"}], \"attributes\": {\"pssn\": \"pt-6789\"}, \"loc\": {\"lat\": 1, \"lon\": 2}, \"attrs\": {\"k\": \"v\"}}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"1\",\"_index\":\"people\",\"_primary_term\":1,\"_seq_no\":0,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"forced_refresh\":true,\"result\":\"created\"}"}
> raw
| {"method":"PUT","route":"/orders","body":"{\"settings\": {\"number_of_shards\": 1, \"number_of_replicas\": 0}, \"mappings\": {\"runtime\": {\"order_rt\": {\"type\": \"keyword\", \"script\": {\"source\": \"emit(doc['status'].value)\"}}}, \"properties\": {\"status\": {\"type\": \"keyword\"}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"orders\",\"shards_acknowledged\":true}"}
> raw
| {"method":"POST","route":"/orders/_doc/1?refresh=true","body":"{\"status\": \"open\"}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"1\",\"_index\":\"orders\",\"_primary_term\":1,\"_seq_no\":0,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"forced_refresh\":true,\"result\":\"created\"}"}
> raw
| {"method":"PUT","route":"/closed-one","body":"{\"settings\": {\"number_of_shards\": 1, \"number_of_replicas\": 0}, \"mappings\": {\"properties\": {\"c\": {\"type\": \"keyword\"}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"closed-one\",\"shards_acknowledged\":true}"}
> raw
| {"method":"POST","route":"/closed-one/_close"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"indices\":{\"closed-one\":{\"closed\":true}},\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/_index_template/omni-logs","body":"{\"index_patterns\": [\"logs-omni-*\"], \"data_stream\": {}, \"priority\": 500, \"template\": {\"settings\": {\"number_of_shards\": 1, \"number_of_replicas\": 0}, \"mappings\": {\"properties\": {\"@timestamp\": {\"type\": \"date\"}, \"user\": {\"type\": \"keyword\"}}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/_data_stream/logs-omni-app"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/logs-omni-app/_create/1?refresh=true","body":"{\"@timestamp\": \"2026-11-25T00:00:00Z\", \"user\": \"first-6789\"}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"1\",\"_index\":\".ds-logs-omni-app-0000.00.00-000001\",\"_primary_term\":1,\"_seq_no\":0,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"forced_refresh\":true,\"result\":\"created\"}"}
> raw
| {"method":"PUT","route":"/_index_template/omni-logs","body":"{\"index_patterns\": [\"logs-omni-*\"], \"data_stream\": {}, \"priority\": 500, \"template\": {\"settings\": {\"number_of_shards\": 1, \"number_of_replicas\": 0}, \"mappings\": {\"properties\": {\"@timestamp\": {\"type\": \"date\"}, \"user\": {\"type\": \"keyword\"}, \"user_alias\": {\"type\": \"alias\", \"path\": \"user\"}}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"POST","route":"/logs-omni-app/_rollover"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"conditions\":{},\"dry_run\":false,\"lazy\":false,\"new_index\":\".ds-logs-omni-app-0000.00.00-000002\",\"old_index\":\".ds-logs-omni-app-0000.00.00-000001\",\"rolled_over\":true,\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/logs-omni-app/_create/2?refresh=true","body":"{\"@timestamp\": \"2026-11-25T00:00:01Z\", \"user\": \"second-6789\"}\n"}
< raw
| {"status":201,"contentType":"application/json","body":"{\"_id\":\"2\",\"_index\":\".ds-logs-omni-app-0000.00.00-000002\",\"_primary_term\":1,\"_seq_no\":0,\"_shards\":{\"failed\":0,\"successful\":1,\"total\":1},\"_version\":1,\"forced_refresh\":true,\"result\":\"created\"}"}
> raw
| {"method":"GET","route":"/*/_settings?filter_path=**.hidden\u0026expand_wildcards=all"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".ds-logs-omni-app-0000.00.00-000001\":{\"settings\":{\"index\":{\"hidden\":\"true\"}}},\".ds-logs-omni-app-0000.00.00-000002\":{\"settings\":{\"index\":{\"hidden\":\"true\"}}},\".security-7\":{\"settings\":{\"index\":{\"hidden\":\"true\"}}}}"}
> raw
| {"method":"GET","route":"/_data_stream"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"data_streams\":[{\"name\":\"logs-omni-app\",\"hidden\":false,\"indices\":[{\"index_name\":\".ds-logs-omni-app-0000.00.00-000001\"},{\"index_name\":\".ds-logs-omni-app-0000.00.00-000002\"}]}]}"}
> raw
| {"method":"GET","route":"/_cat/indices?format=json\u0026pretty"}
< raw
| {"status":200,"contentType":"application/json","body":"[{\"index\":\".ds-logs-omni-app-0000.00.00-000001\",\"docs.count\":\"1\",\"store.size\":\"3.6kb\"},{\"index\":\".ds-logs-omni-app-0000.00.00-000002\",\"docs.count\":\"1\",\"store.size\":\"3.6kb\"},{\"index\":\"closed-one\",\"docs.count\":\"\",\"store.size\":\"\"},{\"index\":\"orders\",\"docs.count\":\"1\",\"store.size\":\"4kb\"},{\"index\":\"people\",\"docs.count\":\"2\",\"store.size\":\"7.9kb\"}]"}
> raw
| {"method":"GET","route":"/closed-one,logs-omni-app,orders,people/_mapping?ignore_unavailable=true"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".ds-logs-omni-app-0000.00.00-000001\":{\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"user\":{\"type\":\"keyword\"}}}},\".ds-logs-omni-app-0000.00.00-000002\":{\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"user\":{\"type\":\"keyword\"},\"user_alias\":{\"path\":\"user\",\"type\":\"alias\"}}}},\"closed-one\":{\"mappings\":{\"properties\":{\"c\":{\"type\":\"keyword\"}}}},\"orders\":{\"mappings\":{\"properties\":{\"status\":{\"type\":\"keyword\"}},\"runtime\":{\"order_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['status'].value)\"},\"type\":\"keyword\"}}}},\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/_alias"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".security-7\":{\"aliases\":{\".security\":{}}},\"closed-one\":{\"aliases\":{}},\"orders\":{\"aliases\":{}},\"people\":{\"aliases\":{}}}"}
