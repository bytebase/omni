-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestLatencyStats/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_latency_mongo4","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"name":"alice"}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_latency_mongo4","command":{"aggregate":"users","pipeline":[{"$collStats":{"latencyStats":{"histograms":true}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"ns":"testdb_latency_mongo4.users","ns":"testdb_latency_mongo4.users","latencyStats":{"reads":{"ops":{"$numberLong":"1"}},"writes":{"ops":{"$numberLong":"1"}},"commands":{"ops":{"$numberLong":"0"}},"transactions":{"ops":{"$numberLong":"0"}}}}],"id":{"$numberLong":"0"},"ns":"testdb_latency_mongo4.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_latency_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_latency_mongo4","ok":{"$numberDouble":"1.0"}}

== TestLatencyStats/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_latency_mongo8","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"name":"alice"}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_latency_mongo8","command":{"aggregate":"users","pipeline":[{"$collStats":{"latencyStats":{"histograms":true}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"ns":"testdb_latency_mongo8.users","ns":"testdb_latency_mongo8.users","latencyStats":{"commands":{"ops":{"$numberLong":"0"},"queryableEncryptionLatencyMicros":{"$numberLong":"0"}},"reads":{"ops":{"$numberLong":"1"},"queryableEncryptionLatencyMicros":{"$numberLong":"0"}},"writes":{"ops":{"$numberLong":"1"},"queryableEncryptionLatencyMicros":{"$numberLong":"0"}},"transactions":{"ops":{"$numberLong":"0"},"queryableEncryptionLatencyMicros":{"$numberLong":"0"}}}}],"id":{"$numberLong":"0"},"ns":"testdb_latency_mongo8.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_latency_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
