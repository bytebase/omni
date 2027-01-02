-- pin: driver docker.elastic.co/elasticsearch/elasticsearch:8.19.25 sha256:5bfdf4313b9bc05c0d46fe219d6e67710eb0c7654ed6c275167bdf9beefc56f0 8.19.25

== TestDump driver#1
> raw
| {"method":"PUT","route":"/alpha","body":"{  \"settings\": {    \"number_of_replicas\": 0,    \"index.refresh_interval\": \"30s\",    \"sort.field\": \"n\",    \"sort.order\": \"desc\",    \"analysis\": {\"analyzer\": {\"folded\": {\"type\": \"custom\", \"tokenizer\": \"standard\", \"filter\": [\"lowercase\", \"asciifolding\"]}}}  },  \"mappings\": {    \"dynamic\": \"strict\",    \"_source\": {\"excludes\": [\"secret\"]},    \"properties\": {      \"n\": {\"type\": \"long\"},      \"title\": {\"type\": \"text\", \"analyzer\": \"folded\", \"fields\": {\"raw\": {\"type\": \"keyword\", \"ignore_above\": 256}}},      \"secret\": {\"type\": \"keyword\", \"meta\": {\"note\": \"it's \\\"quoted\\\" # not a comment\"}}    }  },  \"aliases\": {    \"both\": {\"is_write_index\": true},    \"recent\": {\"filter\": {\"range\": {\"n\": {\"gte\": 9007199254740993}}}, \"routing\": \"1\"}  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"alpha\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/%E6%97%A5%E8%AA%8C%2B1","body":"{\"settings\": {\"number_of_replicas\": 0}, \"aliases\": {\"both\": {}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"日誌+1\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/closed-index","body":"{\"settings\": {\"number_of_replicas\": 0}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"closed-index\",\"shards_acknowledged\":true}"}
> raw
| {"method":"POST","route":"/closed-index/_close"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"indices\":{\"closed-index\":{\"closed\":true}},\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/original","body":"{\"settings\": {\"number_of_replicas\": 0, \"index.blocks.write\": true}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"original\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/original/_clone/copied"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"copied\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/hidden-one","body":"{\"settings\": {\"number_of_replicas\": 0, \"index.hidden\": true}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"hidden-one\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/metrics-omni","body":"{  \"settings\": {\"number_of_replicas\": 0, \"index.mode\": \"time_series\", \"index.routing_path\": [\"host\"], \"index.time_series.start_time\": \"2026-01-01T00:00:00Z\", \"index.time_series.end_time\": \"2028-01-01T00:00:00Z\"},  \"mappings\": {\"properties\": {\"@timestamp\": {\"type\": \"date\"}, \"host\": {\"type\": \"keyword\", \"time_series_dimension\": true}}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"metrics-omni\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/_index_template/omni-logs","body":"{\"index_patterns\": [\"logs-omni-*\"], \"data_stream\": {}, \"priority\": 500, \"template\": {\"settings\": {\"number_of_replicas\": 0}}}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/_data_stream/logs-omni-app"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"GET","route":"/*?expand_wildcards=open,closed\u0026flat_settings=true"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".ds-logs-omni-app-0000.00.00-000001\":{\"aliases\":{},\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"}}},\"settings\":{\"index.hidden\":\"true\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\".ds-logs-omni-app-0000.00.00-000001\",\"index.routing.allocation.include._tier_preference\":\"data_hot\",\"index.version.created\":\"8537000\"}},\"alpha\":{\"aliases\":{\"both\":{\"is_write_index\":true},\"recent\":{\"filter\":{\"range\":{\"n\":{\"gte\":9007199254740993}}},\"index_routing\":\"1\",\"search_routing\":\"1\"}},\"mappings\":{\"dynamic\":\"strict\",\"_source\":{\"excludes\":[\"secret\"]},\"properties\":{\"n\":{\"type\":\"long\"},\"secret\":{\"type\":\"keyword\",\"meta\":{\"note\":\"it's \\\"quoted\\\" # not a comment\"}},\"title\":{\"type\":\"text\",\"fields\":{\"raw\":{\"type\":\"keyword\",\"ignore_above\":256}},\"analyzer\":\"folded\"}}},\"settings\":{\"index.analysis.analyzer.folded.filter\":[\"lowercase\",\"asciifolding\"],\"index.analysis.analyzer.folded.tokenizer\":\"standard\",\"index.analysis.analyzer.folded.type\":\"custom\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"alpha\",\"index.refresh_interval\":\"30s\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.sort.field\":\"n\",\"index.sort.order\":\"desc\",\"index.version.created\":\"8537000\"}},\"closed-index\":{\"aliases\":{},\"mappings\":{},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"closed-index\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.verified_before_close\":\"true\",\"index.version.created\":\"8537000\"}},\"copied\":{\"aliases\":{},\"mappings\":{},\"settings\":{\"index.blocks.write\":\"true\",\"index.number_of_replicas\":\"1\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"copied\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.routing_partition_size\":\"1\",\"index.version.created\":\"8537000\"}},\"metrics-omni\":{\"aliases\":{},\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"host\":{\"type\":\"keyword\",\"time_series_dimension\":true}}},\"settings\":{\"index.mapping.source.mode\":\"STORED\",\"index.mode\":\"time_series\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"metrics-omni\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.routing_path\":[\"host\"],\"index.time_series.end_time\":\"2028-01-01T00:00:00Z\",\"index.time_series.start_time\":\"2026-01-01T00:00:00Z\",\"index.version.created\":\"8537000\"}},\"original\":{\"aliases\":{},\"mappings\":{},\"settings\":{\"index.blocks.write\":\"true\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"original\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}},\"日誌+1\":{\"aliases\":{\"both\":{}},\"mappings\":{},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"日誌+1\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}}}"}
> raw
| {"method":"GET","route":"/_data_stream"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"data_streams\":[{\"name\":\"logs-omni-app\",\"hidden\":false,\"indices\":[{\"index_name\":\".ds-logs-omni-app-0000.00.00-000001\"}]}]}"}
> raw
| {"method":"GET","route":"/_cat/indices?format=json\u0026pretty"}
< raw
| {"status":200,"contentType":"application/json","body":"[{\"index\":\".ds-logs-omni-app-0000.00.00-000001\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"alpha\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"closed-index\",\"docs.count\":\"\",\"store.size\":\"\"},{\"index\":\"copied\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"metrics-omni\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"original\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"日誌+1\",\"docs.count\":\"0\",\"store.size\":\"227b\"}]"}
> raw
| {"method":"GET","route":"/_alias"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".security-7\":{\"aliases\":{\".security\":{}}},\"alpha\":{\"aliases\":{\"both\":{},\"recent\":{}}},\"closed-index\":{\"aliases\":{}},\"copied\":{\"aliases\":{}},\"hidden-one\":{\"aliases\":{}},\"metrics-omni\":{\"aliases\":{}},\"original\":{\"aliases\":{}},\"日誌+1\":{\"aliases\":{\"both\":{}}}}"}
> raw
| {"method":"DELETE","route":"/alpha"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"DELETE","route":"/closed-index"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"DELETE","route":"/copied"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"DELETE","route":"/metrics-omni"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"DELETE","route":"/original"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"DELETE","route":"/日誌+1"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/alpha","body":"{  \"aliases\": {    \"both\": {      \"is_write_index\": true    },    \"recent\": {      \"filter\": {        \"range\": {          \"n\": {            \"gte\": 9007199254740993          }        }      },      \"index_routing\": \"1\",      \"search_routing\": \"1\"    }  },  \"mappings\": {    \"dynamic\": \"strict\",    \"_source\": {      \"excludes\": [        \"secret\"      ]    },    \"properties\": {      \"n\": {        \"type\": \"long\"      },      \"secret\": {        \"type\": \"keyword\",        \"meta\": {          \"note\": \"it's \\\"quoted\\\" # not a comment\"        }      },      \"title\": {        \"type\": \"text\",        \"fields\": {          \"raw\": {            \"type\": \"keyword\",            \"ignore_above\": 256          }        },        \"analyzer\": \"folded\"      }    }  },  \"settings\": {    \"index.analysis.analyzer.folded.filter\": [      \"lowercase\",      \"asciifolding\"    ],    \"index.analysis.analyzer.folded.tokenizer\": \"standard\",    \"index.analysis.analyzer.folded.type\": \"custom\",    \"index.number_of_replicas\": \"0\",    \"index.number_of_shards\": \"1\",    \"index.refresh_interval\": \"30s\",    \"index.routing.allocation.include._tier_preference\": \"data_content\",    \"index.sort.field\": \"n\",    \"index.sort.order\": \"desc\"  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"alpha\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/closed-index","body":"{  \"aliases\": {},  \"mappings\": {},  \"settings\": {    \"index.number_of_replicas\": \"0\",    \"index.number_of_shards\": \"1\",    \"index.routing.allocation.include._tier_preference\": \"data_content\"  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"closed-index\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/copied","body":"{  \"aliases\": {},  \"mappings\": {},  \"settings\": {    \"index.blocks.write\": \"true\",    \"index.number_of_replicas\": \"1\",    \"index.number_of_shards\": \"1\",    \"index.routing.allocation.include._tier_preference\": \"data_content\",    \"index.routing_partition_size\": \"1\"  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"copied\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/metrics-omni","body":"{  \"aliases\": {},  \"mappings\": {    \"_data_stream_timestamp\": {      \"enabled\": true    },    \"properties\": {      \"@timestamp\": {        \"type\": \"date\"      },      \"host\": {        \"type\": \"keyword\",        \"time_series_dimension\": true      }    }  },  \"settings\": {    \"index.mapping.source.mode\": \"STORED\",    \"index.mode\": \"time_series\",    \"index.number_of_replicas\": \"0\",    \"index.number_of_shards\": \"1\",    \"index.routing.allocation.include._tier_preference\": \"data_content\",    \"index.routing_path\": [      \"host\"    ],    \"index.time_series.end_time\": \"2028-01-01T00:00:00Z\",    \"index.time_series.start_time\": \"2026-01-01T00:00:00Z\"  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"metrics-omni\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/original","body":"{  \"aliases\": {},  \"mappings\": {},  \"settings\": {    \"index.blocks.write\": \"true\",    \"index.number_of_replicas\": \"0\",    \"index.number_of_shards\": \"1\",    \"index.routing.allocation.include._tier_preference\": \"data_content\"  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"original\",\"shards_acknowledged\":true}"}
> raw
| {"method":"PUT","route":"/%E6%97%A5%E8%AA%8C+1","body":"{  \"aliases\": {    \"both\": {}  },  \"mappings\": {},  \"settings\": {    \"index.number_of_replicas\": \"0\",    \"index.number_of_shards\": \"1\",    \"index.routing.allocation.include._tier_preference\": \"data_content\"  }}\n"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"acknowledged\":true,\"index\":\"日誌+1\",\"shards_acknowledged\":true}"}
> raw
| {"method":"GET","route":"/*?expand_wildcards=open,closed\u0026flat_settings=true"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".ds-logs-omni-app-0000.00.00-000001\":{\"aliases\":{},\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"}}},\"settings\":{\"index.hidden\":\"true\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\".ds-logs-omni-app-0000.00.00-000001\",\"index.routing.allocation.include._tier_preference\":\"data_hot\",\"index.version.created\":\"8537000\"}},\"alpha\":{\"aliases\":{\"both\":{\"is_write_index\":true},\"recent\":{\"filter\":{\"range\":{\"n\":{\"gte\":9007199254740993}}},\"index_routing\":\"1\",\"search_routing\":\"1\"}},\"mappings\":{\"dynamic\":\"strict\",\"_source\":{\"excludes\":[\"secret\"]},\"properties\":{\"n\":{\"type\":\"long\"},\"secret\":{\"type\":\"keyword\",\"meta\":{\"note\":\"it's \\\"quoted\\\" # not a comment\"}},\"title\":{\"type\":\"text\",\"fields\":{\"raw\":{\"type\":\"keyword\",\"ignore_above\":256}},\"analyzer\":\"folded\"}}},\"settings\":{\"index.analysis.analyzer.folded.filter\":[\"lowercase\",\"asciifolding\"],\"index.analysis.analyzer.folded.tokenizer\":\"standard\",\"index.analysis.analyzer.folded.type\":\"custom\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"alpha\",\"index.refresh_interval\":\"30s\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.sort.field\":\"n\",\"index.sort.order\":\"desc\",\"index.version.created\":\"8537000\"}},\"closed-index\":{\"aliases\":{},\"mappings\":{},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"closed-index\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}},\"copied\":{\"aliases\":{},\"mappings\":{},\"settings\":{\"index.blocks.write\":\"true\",\"index.number_of_replicas\":\"1\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"copied\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.routing_partition_size\":\"1\",\"index.version.created\":\"8537000\"}},\"metrics-omni\":{\"aliases\":{},\"mappings\":{\"_data_stream_timestamp\":{\"enabled\":true},\"properties\":{\"@timestamp\":{\"type\":\"date\"},\"host\":{\"type\":\"keyword\",\"time_series_dimension\":true}}},\"settings\":{\"index.mapping.source.mode\":\"STORED\",\"index.mode\":\"time_series\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"metrics-omni\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.routing_path\":[\"host\"],\"index.time_series.end_time\":\"2028-01-01T00:00:00Z\",\"index.time_series.start_time\":\"2026-01-01T00:00:00Z\",\"index.version.created\":\"8537000\"}},\"original\":{\"aliases\":{},\"mappings\":{},\"settings\":{\"index.blocks.write\":\"true\",\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"original\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}},\"日誌+1\":{\"aliases\":{\"both\":{}},\"mappings\":{},\"settings\":{\"index.number_of_replicas\":\"0\",\"index.number_of_shards\":\"1\",\"index.provided_name\":\"日誌+1\",\"index.routing.allocation.include._tier_preference\":\"data_content\",\"index.version.created\":\"8537000\"}}}"}
> raw
| {"method":"GET","route":"/_data_stream"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"data_streams\":[{\"name\":\"logs-omni-app\",\"hidden\":false,\"indices\":[{\"index_name\":\".ds-logs-omni-app-0000.00.00-000001\"}]}]}"}
> raw
| {"method":"GET","route":"/_cat/indices?format=json\u0026pretty"}
< raw
| {"status":200,"contentType":"application/json","body":"[{\"index\":\".ds-logs-omni-app-0000.00.00-000001\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"alpha\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"closed-index\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"copied\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"metrics-omni\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"original\",\"docs.count\":\"0\",\"store.size\":\"227b\"},{\"index\":\"日誌+1\",\"docs.count\":\"0\",\"store.size\":\"227b\"}]"}
> raw
| {"method":"GET","route":"/_alias"}
< raw
| {"status":200,"contentType":"application/json","body":"{\".security-7\":{\"aliases\":{\".security\":{}}},\"alpha\":{\"aliases\":{\"both\":{},\"recent\":{}}},\"closed-index\":{\"aliases\":{}},\"copied\":{\"aliases\":{}},\"hidden-one\":{\"aliases\":{}},\"metrics-omni\":{\"aliases\":{}},\"original\":{\"aliases\":{}},\"日誌+1\":{\"aliases\":{\"both\":{}}}}"}
