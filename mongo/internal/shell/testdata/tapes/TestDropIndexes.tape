-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: documentdb ghcr.io/documentdb/documentdb/documentdb-local:pg17-1.2.0 sha256:1d40546ccf53a0229f98a0848b7c3d6d74dc35a9fa535a1d1c8f70e3bed10d23 v1.2.0
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestDropIndexes/documentdb documentdb#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"25000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"21"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_documentdb","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"email":"alice@example.com","name":"alice"}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_documentdb","command":{"createIndexes":"users","indexes":[{"key":{"name":{"$numberInt":"1"}},"name":"name_1"}]}}
< raw
| {"raw":{"defaultShard":{"numIndexesBefore":{"$numberInt":"1"},"numIndexesAfter":{"$numberInt":"2"},"createdCollectionAutomatically":false,"ok":{"$numberInt":"1"}}},"ok":{"$numberInt":"1"}}
> raw
| {"database":"testdb_drop_idxs_documentdb","command":{"createIndexes":"users","indexes":[{"key":{"email":{"$numberInt":"1"}},"name":"email_1"}]}}
< raw
| {"raw":{"defaultShard":{"numIndexesBefore":{"$numberInt":"2"},"numIndexesAfter":{"$numberInt":"3"},"createdCollectionAutomatically":false,"ok":{"$numberInt":"1"}}},"ok":{"$numberInt":"1"}}
> raw
| {"database":"testdb_drop_idxs_documentdb","command":{"dropIndexes":"users","index":"*"}}
< raw
| {"ok":{"$numberInt":"1"},"nIndexesWas":{"$numberLong":"3"}}
> raw
| {"database":"testdb_drop_idxs_documentdb","command":{"listIndexes":"users","cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_drop_idxs_documentdb.users","firstBatch":[{"v":{"$numberInt":"2"},"key":{"_id":{"$numberInt":"1"}},"name":"_id_"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_documentdb","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"},"dropped":"testdb_drop_idxs_documentdb"}

== TestDropIndexes/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo4","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"email":"alice@example.com","name":"alice"}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo4","command":{"createIndexes":"users","indexes":[{"key":{"name":{"$numberInt":"1"}},"name":"name_1"}]}}
< raw
| {"createdCollectionAutomatically":false,"numIndexesBefore":{"$numberInt":"1"},"numIndexesAfter":{"$numberInt":"2"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo4","command":{"createIndexes":"users","indexes":[{"key":{"email":{"$numberInt":"1"}},"name":"email_1"}]}}
< raw
| {"createdCollectionAutomatically":false,"numIndexesBefore":{"$numberInt":"2"},"numIndexesAfter":{"$numberInt":"3"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo4","command":{"dropIndexes":"users","index":"*"}}
< raw
| {"nIndexesWas":{"$numberInt":"3"},"msg":"non-_id indexes dropped for collection","ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo4","command":{"listIndexes":"users","cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_drop_idxs_mongo4.users","firstBatch":[{"v":{"$numberInt":"2"},"key":{"_id":{"$numberInt":"1"}},"name":"_id_"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_drop_idxs_mongo4","ok":{"$numberDouble":"1.0"}}

== TestDropIndexes/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo8","command":{"insert":"users","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"email":"alice@example.com","name":"alice"}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo8","command":{"createIndexes":"users","indexes":[{"key":{"name":{"$numberInt":"1"}},"name":"name_1"}]}}
< raw
| {"numIndexesBefore":{"$numberInt":"1"},"numIndexesAfter":{"$numberInt":"2"},"createdCollectionAutomatically":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo8","command":{"createIndexes":"users","indexes":[{"key":{"email":{"$numberInt":"1"}},"name":"email_1"}]}}
< raw
| {"numIndexesBefore":{"$numberInt":"2"},"numIndexesAfter":{"$numberInt":"3"},"createdCollectionAutomatically":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo8","command":{"dropIndexes":"users","index":"*"}}
< raw
| {"nIndexesWas":{"$numberInt":"3"},"msg":"non-_id indexes dropped for collection","ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo8","command":{"listIndexes":"users","cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_drop_idxs_mongo8.users","firstBatch":[{"v":{"$numberInt":"2"},"key":{"_id":{"$numberInt":"1"}},"name":"_id_"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_drop_idxs_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
