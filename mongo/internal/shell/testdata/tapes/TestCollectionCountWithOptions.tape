-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: documentdb ghcr.io/documentdb/documentdb/documentdb-local:pg17-1.2.0 sha256:1d40546ccf53a0229f98a0848b7c3d6d74dc35a9fa535a1d1c8f70e3bed10d23 v1.2.0
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestCollectionCountWithOptions/documentdb documentdb#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"25000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"21"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_documentdb","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"age":{"$numberInt":"30"},"name":"alice"},{"_id":{"$oid":"000000000000000000000002"},"age":{"$numberInt":"25"},"name":"bob"},{"_id":{"$oid":"000000000000000000000003"},"age":{"$numberInt":"35"},"name":"charlie"},{"_id":{"$oid":"000000000000000000000004"},"age":{"$numberInt":"28"},"name":"diana"},{"_id":{"$oid":"000000000000000000000005"},"age":{"$numberInt":"40"},"name":"eve"}]}}
< raw
| {"n":{"$numberInt":"5"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_documentdb","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$limit":{"$numberLong":"3"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_documentdb.users","firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"3"}}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_documentdb","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$skip":{"$numberLong":"2"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_documentdb.users","firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"3"}}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_documentdb","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$skip":{"$numberLong":"1"}},{"$limit":{"$numberLong":"2"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_documentdb.users","firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"2"}}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_documentdb","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{},"maxTimeMS":{"$numberLong":"5000"}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_documentdb.users","firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"5"}}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_documentdb","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"},"dropped":"testdb_coll_count_opts_documentdb"}

== TestCollectionCountWithOptions/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo4","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"age":{"$numberInt":"30"},"name":"alice"},{"_id":{"$oid":"000000000000000000000002"},"age":{"$numberInt":"25"},"name":"bob"},{"_id":{"$oid":"000000000000000000000003"},"age":{"$numberInt":"35"},"name":"charlie"},{"_id":{"$oid":"000000000000000000000004"},"age":{"$numberInt":"28"},"name":"diana"},{"_id":{"$oid":"000000000000000000000005"},"age":{"$numberInt":"40"},"name":"eve"}]}}
< raw
| {"n":{"$numberInt":"5"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo4","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$limit":{"$numberLong":"3"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"3"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo4.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo4","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$skip":{"$numberLong":"2"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"3"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo4.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo4","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$skip":{"$numberLong":"1"}},{"$limit":{"$numberLong":"2"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"2"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo4.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo4","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{},"maxTimeMS":{"$numberLong":"5000"}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"5"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo4.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_coll_count_opts_mongo4","ok":{"$numberDouble":"1.0"}}

== TestCollectionCountWithOptions/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo8","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"age":{"$numberInt":"30"},"name":"alice"},{"_id":{"$oid":"000000000000000000000002"},"age":{"$numberInt":"25"},"name":"bob"},{"_id":{"$oid":"000000000000000000000003"},"age":{"$numberInt":"35"},"name":"charlie"},{"_id":{"$oid":"000000000000000000000004"},"age":{"$numberInt":"28"},"name":"diana"},{"_id":{"$oid":"000000000000000000000005"},"age":{"$numberInt":"40"},"name":"eve"}]}}
< raw
| {"n":{"$numberInt":"5"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo8","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$limit":{"$numberLong":"3"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"3"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo8.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo8","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$skip":{"$numberLong":"2"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"3"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo8.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo8","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$skip":{"$numberLong":"1"}},{"$limit":{"$numberLong":"2"}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"2"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo8.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo8","command":{"aggregate":"users","pipeline":[{"$match":{}},{"$group":{"_id":{"$numberInt":"1"},"n":{"$sum":{"$numberInt":"1"}}}}],"cursor":{},"maxTimeMS":{"$numberLong":"5000"}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$numberInt":"1"},"n":{"$numberInt":"5"}}],"id":{"$numberLong":"0"},"ns":"testdb_coll_count_opts_mongo8.users"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_coll_count_opts_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
