-- pin: driver docker.elastic.co/elasticsearch/elasticsearch:8.19.25 sha256:5bfdf4313b9bc05c0d46fe219d6e67710eb0c7654ed6c275167bdf9beefc56f0 8.19.25

== TestMaskingOfDerivedFields driver#1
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
| {"method":"GET","route":"/*?expand_wildcards=open,closed\u0026flat_settings=true"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".ds-logs-omni-app-0000.00.00-000001\":{\"aliases\":{},\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"user\":{\"type\":\"keyword\"}}},\"settings\":{\"index.hidden\":\"true\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\".ds-logs-omni-app-0000.00.00-000001\",\"index.routing.allocation.include._tier_preference\":\"data_hot\",\"index.version.created\":\"8537000\"}},\".ds-logs-omni-app-0000.00.00-000002\":{\"aliases\":{},\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"user\":{\"type\":\"keyword\"},\"user_alias\":{\"type\":\"alias\",\"path\":\"user\"}}},\"settings\":{\"index.hidden\":\"true\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\".ds-logs-omni-app-0000.00.00-000002\",\"index.routing.allocation.include._tier_preference\":\"data_hot\",\"index.version.created\":\"8537000\"}},\"closed-one\":{\"aliases\":{},\"mappings\":{\"properties\":{\"c\":{\"type\":\"keyword\"}}},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"closed-one\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.verified_before_close\":\"true\",\"index.version.created\":\"8537000\"}},\"orders\":{\"aliases\":{},\"mappings\":{\"runtime\":{\"order_rt\":{\"type\":\"keyword\",\"script\":{\"source\":\"emit(doc['status'].value)\",\"lang\":\"painless\"}}},\"properties\":{\"status\":{\"type\":\"keyword\"}}},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"orders\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}},\"people\":{\"aliases\":{},\"mappings\":{\"runtime\":{\"comp\":{\"type\":\"composite\",\"script\":{\"source\":\"emit(['a': doc['ssn'].value])\",\"lang\":\"painless\"},\"fields\":{\"a\":{\"type\":\"keyword\"}}},\"ssn_rt\":{\"type\":\"keyword\",\"script\":{\"source\":\"emit(doc['ssn'].value)\",\"lang\":\"painless\"}}},\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"type\":\"keyword\",\"copy_to\":[\"all_text\"]}}},\"all_text\":{\"type\":\"text\",\"fields\":{\"kw\":{\"type\":\"keyword\"}}},\"attributes\":{\"type\":\"passthrough\",\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}}},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"type\":\"nested\",\"properties\":{\"kssn\":{\"type\":\"keyword\"}}},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"type\":\"keyword\",\"fields\":{\"raw\":{\"type\":\"text\"}},\"copy_to\":[\"all_text\"]},\"ssn_alias\":{\"type\":\"alias\",\"path\":\"ssn\"}}},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"people\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}}}"}
> raw
| {"method":"GET","route":"/_data_stream"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"data_streams\":[{\"name\":\"logs-omni-app\",\"hidden\":false,\"indices\":[{\"index_name\":\".ds-logs-omni-app-0000.00.00-000001\"},{\"index_name\":\".ds-logs-omni-app-0000.00.00-000002\"}]}]}"}
> raw
| {"method":"GET","route":"/_cat/indices?format=json\u0026pretty"}
< raw
| {"status":200,"contentType":"application/json","body":"[{\"index\":\".ds-logs-omni-app-0000.00.00-000001\",\"docs.count\":\"1\",\"store.size\":\"3.6kb\"},{\"index\":\".ds-logs-omni-app-0000.00.00-000002\",\"docs.count\":\"1\",\"store.size\":\"3.6kb\"},{\"index\":\"closed-one\",\"docs.count\":\"\",\"store.size\":\"\"},{\"index\":\"orders\",\"docs.count\":\"1\",\"store.size\":\"4kb\"},{\"index\":\"people\",\"docs.count\":\"2\",\"store.size\":\"7.9kb\"}]"}
> raw
| {"method":"GET","route":"/_alias"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".security-7\":{\"aliases\":{\".security\":{}}},\"closed-one\":{\"aliases\":{}},\"orders\":{\"aliases\":{}},\"people\":{\"aliases\":{}}}"}
> raw
| {"method":"PUT","route":"/people/_mapping","body":"{\"properties\": {\"ssn_alias2\": {\"type\": \"alias\", \"path\": \"ssn\"}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"fields\": [\"ssn_alias\", \"ssn.raw\", \"all_text\", \"all_text.kw\", \"pssn\", \"kids.kssn\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0,\"fields\":{\"all_text\":[\"Ann 123-45-6789\"],\"all_text.kw\":[\"Ann 123-45-6789\"],\"kids\":[{\"kssn\":[\"kid-6789\"]}],\"pssn\":[\"pt-6789\"],\"ssn.raw\":[\"Ann 123-45-6789\"],\"ssn_alias\":[\"Ann 123-45-6789\"]}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"sort\": [\"ssn_alias\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":null,\"sort\":[\"Ann 123-45-6789\"]}],\"max_score\":null,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"query\": {\"match\": {\"name\": \"Ann\"}}, \"highlight\": {\"require_field_match\": false, \"fields\": {\"all_text\": {\"number_of_fragments\": 0}, \"ssn.raw\": {\"number_of_fragments\": 0}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":0.2876821,\"highlight\":{\"all_text\":[\"\\u003cem\\u003eAnn\\u003c/em\\u003e 123-45-6789\"],\"ssn.raw\":[\"\\u003cem\\u003eAnn\\u003c/em\\u003e 123-45-6789\"]}}],\"max_score\":0.2876821,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0,\"_source\":{\"attributes\":{\"pssn\":\"pt-6789\"},\"attrs\":{\"k\":\"v\"},\"kids\":[{\"kssn\":\"kid-6789\"}],\"loc\":{\"lat\":1,\"lon\":2},\"name\":\"Ann\",\"ssn\":\"Ann 123-45-6789\"}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/logs-omni-app/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".ds-logs-omni-app-0000.00.00-000001\":{\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"user\":{\"type\":\"keyword\"}}}},\".ds-logs-omni-app-0000.00.00-000002\":{\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"user\":{\"type\":\"keyword\"},\"user_alias\":{\"path\":\"user\",\"type\":\"alias\"}}}}}"}
> raw
| {"method":"GET","route":"/logs-omni-app/_search","body":"{\"_source\": false, \"fields\": [\"user_alias\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":2,\"total\":2},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\".ds-logs-omni-app-0000.00.00-000001\",\"_score\":1.0},{\"_id\":\"2\",\"_index\":\".ds-logs-omni-app-0000.00.00-000002\",\"_score\":1.0,\"fields\":{\"user_alias\":[\"second-6789\"]}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":2}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"fields\": [\"ssn_alias2\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0,\"fields\":{\"ssn_alias2\":[\"Ann 123-45-6789\"]}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"query\": {\"term\": {\"ssn_alias\": \"Ann 123-45-6789\"}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":0.2876821,\"_source\":{\"attributes\":{\"pssn\":\"pt-6789\"},\"attrs\":{\"k\":\"v\"},\"kids\":[{\"kssn\":\"kid-6789\"}],\"loc\":{\"lat\":1,\"lon\":2},\"name\":\"Ann\",\"ssn\":\"Ann 123-45-6789\"}}],\"max_score\":0.2876821,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_count","body":"{\"query\": {\"term\": {\"ssn_alias2\": \"Ann 123-45-6789\"}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"count\":1}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_count","body":"{\"query\": {\"match\": {\"all_text\": \"123-45-6789\"}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"count\":1}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"fields\": [\"ssn_rt\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0,\"fields\":{\"ssn_rt\":[\"Ann 123-45-6789\"]}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"sort\": [\"ssn_rt\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":null,\"sort\":[\"Ann 123-45-6789\"]}],\"max_score\":null,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"fields\": [\"*\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0,\"fields\":{\"all_text\":[\"Ann 123-45-6789\"],\"all_text.kw\":[\"Ann 123-45-6789\"],\"attributes.pssn\":[\"pt-6789\"],\"attrs\":[{\"k\":\"v\"}],\"comp.a\":[\"Ann 123-45-6789\"],\"kids\":[{\"kssn\":[\"kid-6789\"]}],\"loc\":[{\"coordinates\":[2.0,1.0],\"type\":\"Point\"}],\"name\":[\"Ann\"],\"pssn\":[\"pt-6789\"],\"ssn\":[\"Ann 123-45-6789\"],\"ssn.raw\":[\"Ann 123-45-6789\"],\"ssn_alias\":[\"Ann 123-45-6789\"],\"ssn_alias2\":[\"Ann 123-45-6789\"],\"ssn_rt\":[\"Ann 123-45-6789\"]}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
> raw
| {"method":"GET","route":"/people/_mapping"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"people\":{\"mappings\":{\"properties\":{\"addr\":{\"properties\":{\"zip\":{\"copy_to\":[\"all_text\"],\"type\":\"keyword\"}}},\"all_text\":{\"fields\":{\"kw\":{\"type\":\"keyword\"}},\"type\":\"text\"},\"attributes\":{\"priority\":10,\"properties\":{\"pssn\":{\"type\":\"keyword\"}},\"type\":\"passthrough\"},\"attrs\":{\"type\":\"flattened\"},\"kids\":{\"properties\":{\"kssn\":{\"type\":\"keyword\"}},\"type\":\"nested\"},\"loc\":{\"type\":\"geo_point\"},\"name\":{\"type\":\"text\"},\"ssn\":{\"copy_to\":[\"all_text\"],\"fields\":{\"raw\":{\"type\":\"text\"}},\"type\":\"keyword\"},\"ssn_alias\":{\"path\":\"ssn\",\"type\":\"alias\"},\"ssn_alias2\":{\"path\":\"ssn\",\"type\":\"alias\"}},\"runtime\":{\"comp\":{\"fields\":{\"a\":{\"type\":\"keyword\"}},\"script\":{\"lang\":\"painless\",\"source\":\"emit(['a': doc['ssn'].value])\"},\"type\":\"composite\"},\"ssn_rt\":{\"script\":{\"lang\":\"painless\",\"source\":\"emit(doc['ssn'].value)\"},\"type\":\"keyword\"}}}}}"}
> raw
| {"method":"PUT","route":"/people/_mapping","body":"{\"properties\": {\"ssn_alias3\": {\"type\": \"alias\", \"path\": \"ssn\"}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"GET","route":"/people/_search","body":"{\"_source\": false, \"fields\": [\"ssn_alias*\"]}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"_shards\":{\"failed\":0,\"skipped\":0,\"successful\":1,\"total\":1},\"hits\":{\"hits\":[{\"_id\":\"1\",\"_index\":\"people\",\"_score\":1.0,\"fields\":{\"ssn_alias\":[\"Ann 123-45-6789\"],\"ssn_alias2\":[\"Ann 123-45-6789\"],\"ssn_alias3\":[\"Ann 123-45-6789\"]}}],\"max_score\":1.0,\"total\":{\"relation\":\"eq\",\"value\":1}},\"timed_out\":false,\"took\":0}"}
