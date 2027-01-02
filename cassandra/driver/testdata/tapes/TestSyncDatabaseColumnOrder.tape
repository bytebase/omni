-- pin: driver cassandra:5.0.9 sha256:acd754f07c73f3a166bb477354b56ce9a05690c3e5e2aaacc1aab2afddba6436 5.0.9

== TestSyncDatabaseColumnOrder driver#1
> raw
| {"op":"exec","statement":"CREATE TABLE readings (\n    sensor text,\n    day date,\n    seq int,\n    alpha text,\n    zone text STATIC,\n    beta text,\n    tags map\u003ctext, text\u003e,\n    PRIMARY KEY ((sensor, day), seq)\n)"}
< raw
| {}
> raw
| {"op":"exec","statement":"CREATE INDEX readings_tags ON readings (ENTRIES(tags))"}
< raw
| {}
> raw
| {"op":"exec","statement":"CREATE CUSTOM INDEX readings_beta ON readings (beta) USING 'StorageAttachedIndex' WITH OPTIONS = {'case_sensitive': 'false'}"}
< raw
| {}
> raw
| {"op":"exec","statement":"CREATE MATERIALIZED VIEW readings_by_alpha AS\n    SELECT sensor, day, seq, alpha, beta FROM readings\n    WHERE alpha IS NOT NULL AND sensor IS NOT NULL AND day IS NOT NULL AND seq IS NOT NULL\n    PRIMARY KEY (alpha, sensor, day, seq)"}
< raw
| {}
> raw
| {"op":"query","statement":"SELECT keyspace_name FROM system_schema.keyspaces WHERE keyspace_name = 'omni_driver'"}
< raw
| {"columns":[{"name":"keyspace_name","type":13}],"rowColumns":["keyspace_name"],"rows":[[{"kind":"string","text":"omni_driver"}]]}
> raw
| {"op":"query","statement":"\n\t\tSELECT\n\t\t\ttable_name,\n\t\t\tcolumn_name,\n\t\t\tkind,\n\t\t\tposition,\n\t\t\tclustering_order,\n\t\t\ttype\n\t\tFROM system_schema.columns\n\t\tWHERE keyspace_name = 'omni_driver'\n\t"}
< raw
| {"columns":[{"name":"table_name","type":13},{"name":"column_name","type":13},{"name":"kind","type":13},{"name":"position","type":9},{"name":"clustering_order","type":13},{"name":"type","type":13}],"rowColumns":["table_name","column_name","kind","position","clustering_order","type"],"rows":[[{"kind":"string","text":"readings"},{"kind":"string","text":"alpha"},{"kind":"string","text":"regular"},{"kind":"int","text":"-1"},{"kind":"string","text":"none"},{"kind":"string","text":"text"}],[{"kind":"string","text":"readings"},{"kind":"string","text":"beta"},{"kind":"string","text":"regular"},{"kind":"int","text":"-1"},{"kind":"string","text":"none"},{"kind":"string","text":"text"}],[{"kind":"string","text":"readings"},{"kind":"string","text":"day"},{"kind":"string","text":"partition_key"},{"kind":"int","text":"1"},{"kind":"string","text":"none"},{"kind":"string","text":"date"}],[{"kind":"string","text":"readings"},{"kind":"string","text":"sensor"},{"kind":"string","text":"partition_key"},{"kind":"int","text":"0"},{"kind":"string","text":"none"},{"kind":"string","text":"text"}],[{"kind":"string","text":"readings"},{"kind":"string","text":"seq"},{"kind":"string","text":"clustering"},{"kind":"int","text":"0"},{"kind":"string","text":"asc"},{"kind":"string","text":"int"}],[{"kind":"string","text":"readings"},{"kind":"string","text":"tags"},{"kind":"string","text":"regular"},{"kind":"int","text":"-1"},{"kind":"string","text":"none"},{"kind":"string","text":"map\u003ctext, text\u003e"}],[{"kind":"string","text":"readings"},{"kind":"string","text":"zone"},{"kind":"string","text":"static"},{"kind":"int","text":"-1"},{"kind":"string","text":"none"},{"kind":"string","text":"text"}],[{"kind":"string","text":"readings_by_alpha"},{"kind":"string","text":"alpha"},{"kind":"string","text":"partition_key"},{"kind":"int","text":"0"},{"kind":"string","text":"none"},{"kind":"string","text":"text"}],[{"kind":"string","text":"readings_by_alpha"},{"kind":"string","text":"beta"},{"kind":"string","text":"regular"},{"kind":"int","text":"-1"},{"kind":"string","text":"none"},{"kind":"string","text":"text"}],[{"kind":"string","text":"readings_by_alpha"},{"kind":"string","text":"day"},{"kind":"string","text":"clustering"},{"kind":"int","text":"1"},{"kind":"string","text":"asc"},{"kind":"string","text":"date"}],[{"kind":"string","text":"readings_by_alpha"},{"kind":"string","text":"sensor"},{"kind":"string","text":"clustering"},{"kind":"int","text":"0"},{"kind":"string","text":"asc"},{"kind":"string","text":"text"}],[{"kind":"string","text":"readings_by_alpha"},{"kind":"string","text":"seq"},{"kind":"string","text":"clustering"},{"kind":"int","text":"2"},{"kind":"string","text":"asc"},{"kind":"string","text":"int"}]]}
> raw
| {"op":"query","statement":"\n\t\tSELECT\n\t\t\ttable_name,\n\t\t\tindex_name,\n\t\t\tkind,\n\t\t\ttoJson(options)\n\t\tFROM system_schema.indexes\n\t\tWHERE keyspace_name = 'omni_driver'\n\t\tORDER BY table_name, index_name\n\t"}
< raw
| {"columns":[{"name":"table_name","type":13},{"name":"index_name","type":13},{"name":"kind","type":13},{"name":"system.tojson(options)","type":13}],"rowColumns":["table_name","index_name","kind","system.tojson(options)"],"rows":[[{"kind":"string","text":"readings"},{"kind":"string","text":"readings_beta"},{"kind":"string","text":"CUSTOM"},{"kind":"string","text":"{\"case_sensitive\": \"false\", \"class_name\": \"StorageAttachedIndex\", \"target\": \"beta\"}"}],[{"kind":"string","text":"readings"},{"kind":"string","text":"readings_tags"},{"kind":"string","text":"COMPOSITES"},{"kind":"string","text":"{\"target\": \"entries(tags)\"}"}]]}
> raw
| {"op":"query","statement":"SELECT JSON * FROM system_schema.tables WHERE keyspace_name = 'omni_driver'"}
< raw
| {"columns":[{"name":"[json]","type":13}],"rowColumns":["[json]"],"rows":[[{"kind":"string","text":"{\"keyspace_name\": \"omni_driver\", \"table_name\": \"readings\", \"additional_write_policy\": \"99p\", \"allow_auto_snapshot\": null, \"bloom_filter_fp_chance\": 0.01, \"caching\": {\"keys\": \"ALL\", \"rows_per_partition\": \"NONE\"}, \"cdc\": null, \"comment\": \"\", \"compaction\": {\"class\": \"org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy\", \"max_threshold\": \"32\", \"min_threshold\": \"4\"}, \"compression\": {\"chunk_length_in_kb\": \"16\", \"class\": \"org.apache.cassandra.io.compress.LZ4Compressor\"}, \"crc_check_chance\": 1.0, \"dclocal_read_repair_chance\": 0.0, \"default_time_to_live\": 0, \"extensions\": {}, \"flags\": [\"compound\"], \"gc_grace_seconds\": 864000, \"id\": \"00000000-0000-0000-0000-000000000000\", \"incremental_backups\": null, \"max_index_interval\": 2048, \"memtable\": null, \"memtable_flush_period_in_ms\": 0, \"min_index_interval\": 128, \"read_repair\": \"BLOCKING\", \"read_repair_chance\": 0.0, \"speculative_retry\": \"99p\"}"}]]}
> raw
| {"op":"query","statement":"SELECT JSON * FROM system_schema.views WHERE keyspace_name = 'omni_driver'"}
< raw
| {"columns":[{"name":"[json]","type":13}],"rowColumns":["[json]"],"rows":[[{"kind":"string","text":"{\"keyspace_name\": \"omni_driver\", \"view_name\": \"readings_by_alpha\", \"additional_write_policy\": \"99p\", \"allow_auto_snapshot\": null, \"base_table_id\": \"00000000-0000-0000-0000-000000000000\", \"base_table_name\": \"readings\", \"bloom_filter_fp_chance\": 0.01, \"caching\": {\"keys\": \"ALL\", \"rows_per_partition\": \"NONE\"}, \"cdc\": null, \"comment\": \"\", \"compaction\": {\"class\": \"org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy\", \"max_threshold\": \"32\", \"min_threshold\": \"4\"}, \"compression\": {\"chunk_length_in_kb\": \"16\", \"class\": \"org.apache.cassandra.io.compress.LZ4Compressor\"}, \"crc_check_chance\": 1.0, \"dclocal_read_repair_chance\": 0.0, \"default_time_to_live\": 0, \"extensions\": {}, \"gc_grace_seconds\": 864000, \"id\": \"00000000-0000-0000-0000-000000000000\", \"include_all_columns\": false, \"incremental_backups\": null, \"max_index_interval\": 2048, \"memtable\": null, \"memtable_flush_period_in_ms\": 0, \"min_index_interval\": 128, \"read_repair\": \"BLOCKING\", \"read_repair_chance\": 0.0, \"speculative_retry\": \"99p\", \"where_clause\": \"alpha IS NOT NULL AND sensor IS NOT NULL AND day IS NOT NULL AND seq IS NOT NULL\"}"}]]}
> raw
| {"op":"query","statement":"SELECT JSON * FROM system_schema.types WHERE keyspace_name = 'omni_driver'"}
< raw
| {"columns":[{"name":"[json]","type":13}]}
> raw
| {"op":"query","statement":"SELECT JSON * FROM system_schema.functions WHERE keyspace_name = 'omni_driver'"}
< raw
| {"columns":[{"name":"[json]","type":13}]}
> raw
| {"op":"query","statement":"SELECT JSON * FROM system_schema.aggregates WHERE keyspace_name = 'omni_driver'"}
< raw
| {"columns":[{"name":"[json]","type":13}]}
