-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestFindWithMaxMinOptions/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo4","command":{"insert":"items","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"price":{"$numberInt":"10"}},{"_id":{"$oid":"000000000000000000000002"},"price":{"$numberInt":"20"}},{"_id":{"$oid":"000000000000000000000003"},"price":{"$numberInt":"30"}},{"_id":{"$oid":"000000000000000000000004"},"price":{"$numberInt":"40"}},{"_id":{"$oid":"000000000000000000000005"},"price":{"$numberInt":"50"}}]}}
< raw
| {"n":{"$numberInt":"5"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo4","command":{"createIndexes":"items","indexes":[{"key":{"price":{"$numberInt":"1"}},"name":"price_1"}]}}
< raw
| {"createdCollectionAutomatically":false,"numIndexesBefore":{"$numberInt":"1"},"numIndexesAfter":{"$numberInt":"2"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo4","command":{"find":"items","filter":{},"hint":{"price":{"$numberInt":"1"}},"max":{"price":{"$numberInt":"40"}},"min":{"price":{"$numberInt":"20"}},"projection":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$oid":"000000000000000000000002"},"price":{"$numberInt":"20"}},{"_id":{"$oid":"000000000000000000000003"},"price":{"$numberInt":"30"}}],"id":{"$numberLong":"0"},"ns":"testdb_find_maxmin_mongo4.items"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_find_maxmin_mongo4","ok":{"$numberDouble":"1.0"}}

== TestFindWithMaxMinOptions/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo8","command":{"insert":"items","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"price":{"$numberInt":"10"}},{"_id":{"$oid":"000000000000000000000002"},"price":{"$numberInt":"20"}},{"_id":{"$oid":"000000000000000000000003"},"price":{"$numberInt":"30"}},{"_id":{"$oid":"000000000000000000000004"},"price":{"$numberInt":"40"}},{"_id":{"$oid":"000000000000000000000005"},"price":{"$numberInt":"50"}}]}}
< raw
| {"n":{"$numberInt":"5"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo8","command":{"createIndexes":"items","indexes":[{"key":{"price":{"$numberInt":"1"}},"name":"price_1"}]}}
< raw
| {"numIndexesBefore":{"$numberInt":"1"},"numIndexesAfter":{"$numberInt":"2"},"createdCollectionAutomatically":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo8","command":{"find":"items","filter":{},"hint":{"price":{"$numberInt":"1"}},"max":{"price":{"$numberInt":"40"}},"min":{"price":{"$numberInt":"20"}},"projection":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$oid":"000000000000000000000002"},"price":{"$numberInt":"20"}},{"_id":{"$oid":"000000000000000000000003"},"price":{"$numberInt":"30"}}],"id":{"$numberLong":"0"},"ns":"testdb_find_maxmin_mongo8.items"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_find_maxmin_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
