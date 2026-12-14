-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: documentdb ghcr.io/documentdb/documentdb/documentdb-local:pg17-1.2.0 sha256:1d40546ccf53a0229f98a0848b7c3d6d74dc35a9fa535a1d1c8f70e3bed10d23 v1.2.0
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestListCommands/documentdb documentdb#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"25000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"21"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_list_cmds_documentdb","command":{"listCommands":{"$numberInt":"1"}}}
< raw
| {"commands":{"find":{"adminOnly":false,"apiVersions":[],"deprecatedApiVersions":[],"help":"Search for documents in a collection. For more details, refer to https://aka.ms/AAxlf5o.","secondaryOk":false,"requiresAuth":true,"secondaryOverrideOk":false},"ping":{"adminOnly":false,"apiVersions":[],"deprecatedApiVersions":[],"help":"Check if the server is able to respond to network requests.","secondaryOk":false,"requiresAuth":false}},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_list_cmds_documentdb","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"},"dropped":"testdb_list_cmds_documentdb"}

== TestListCommands/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_list_cmds_mongo4","command":{"listCommands":{"$numberInt":"1"}}}
< raw
| {"commands":{"find":{"help":"query for documents","requiresAuth":true,"slaveOk":false,"adminOnly":false,"slaveOverrideOk":true},"ping":{"help":"a way to check that the server is alive. responds immediately even if server is in a db lock.","requiresAuth":false,"slaveOk":true,"adminOnly":false}},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_list_cmds_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}

== TestListCommands/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_list_cmds_mongo8","command":{"listCommands":{"$numberInt":"1"}}}
< raw
| {"commands":{"find":{"help":"query for documents","requiresAuth":true,"secondaryOk":false,"adminOnly":false,"secondaryOverrideOk":true,"apiVersions":["1"],"deprecatedApiVersions":[]},"ping":{"help":"a way to check that the server is alive. responds immediately even if server is in a db lock.","requiresAuth":false,"secondaryOk":true,"adminOnly":false,"apiVersions":["1"],"deprecatedApiVersions":[]}},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_list_cmds_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
