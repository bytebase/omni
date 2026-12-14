-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestRenameCollectionWithDropTarget/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo4","command":{"insert":"source","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"x":{"$numberInt":"1"}}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo4","command":{"insert":"target","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000002"},"y":{"$numberInt":"2"}}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"admin","command":{"renameCollection":"testdb_rename_drop_mongo4.source","to":"testdb_rename_drop_mongo4.target","dropTarget":true}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo4","command":{"listCollections":{"$numberInt":"1"},"filter":{},"nameOnly":true,"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_rename_drop_mongo4.$cmd.listCollections","firstBatch":[{"name":"target","type":"collection"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo4","command":{"find":"target","filter":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$oid":"000000000000000000000001"},"x":{"$numberInt":"1"}}],"id":{"$numberLong":"0"},"ns":"testdb_rename_drop_mongo4.target"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_rename_drop_mongo4","ok":{"$numberDouble":"1.0"}}

== TestRenameCollectionWithDropTarget/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo8","command":{"insert":"source","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"x":{"$numberInt":"1"}}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo8","command":{"insert":"target","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000002"},"y":{"$numberInt":"2"}}]}}
< raw
| {"n":{"$numberInt":"1"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"admin","command":{"renameCollection":"testdb_rename_drop_mongo8.source","to":"testdb_rename_drop_mongo8.target","dropTarget":true}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo8","command":{"listCollections":{"$numberInt":"1"},"filter":{},"nameOnly":true,"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_rename_drop_mongo8.$cmd.listCollections","firstBatch":[{"name":"target","type":"collection"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo8","command":{"find":"target","filter":{}}}
< raw
| {"cursor":{"firstBatch":[{"_id":{"$oid":"000000000000000000000001"},"x":{"$numberInt":"1"}}],"id":{"$numberLong":"0"},"ns":"testdb_rename_drop_mongo8.target"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_rename_drop_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
