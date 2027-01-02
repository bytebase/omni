-- pin: emulator mcr.microsoft.com/cosmosdb/linux/azure-cosmos-emulator:2.14.28 sha256:9a4f69121f20c1d6502db84625c71ebb441ab61b01880a7b2d3d8031c6dac429 2.14.28

== TestDump emulator#1
> raw
| {"op":"CreateContainer","database":"cosmosspare","statement":"{\"id\":\"plain\",\"partitionKey\":{\"paths\":[\"/country\"],\"kind\":\"Hash\",\"version\":2}}"}
< raw
| {}
> raw
| {"op":"CreateContainer","database":"cosmosspare","statement":"{\"id\":\"every option\",\"partitionKey\":{\"paths\":[\"/tenant\",\"/user\"],\"kind\":\"MultiHash\",\"version\":2},\"defaultTtl\":3600,\"indexingPolicy\":{\"indexingMode\":\"consistent\",\"automatic\":true,\"includedPaths\":[{\"path\":\"/*\"}],\"excludedPaths\":[{\"path\":\"/secret/?\"},{\"path\":\"/\\\"_etag\\\"/?\"}],\"compositeIndexes\":[[{\"path\":\"/name\",\"order\":\"ascending\"},{\"path\":\"/age\",\"order\":\"descending\"}]],\"spatialIndexes\":[{\"path\":\"/place/*\",\"types\":[\"Point\",\"Polygon\"]}]},\"uniqueKeyPolicy\":{\"uniqueKeys\":[{\"paths\":[\"/email\"]}]},\"conflictResolutionPolicy\":{\"mode\":\"LastWriterWins\",\"conflictResolutionPath\":\"/version\",\"conflictResolutionProcedure\":\"\"},\"computedProperties\":[{\"name\":\"lowerName\",\"query\":\"SELECT VALUE LOWER(c.name) FROM c\"}]}"}
< raw
| {}
> raw
| {"op":"ListContainers","database":"cosmosspare"}
< raw
| {"containers":[{"Name":"every option","CreateRequest":"{\"computedProperties\":[{\"name\":\"lowerName\",\"query\":\"SELECT VALUE LOWER(c.name) FROM c\"}],\"conflictResolutionPolicy\":{\"mode\":\"LastWriterWins\",\"conflictResolutionPath\":\"/version\",\"conflictResolutionProcedure\":\"\"},\"defaultTtl\":3600,\"geospatialConfig\":{\"type\":\"Geography\"},\"id\":\"every option\",\"indexingPolicy\":{\"indexingMode\":\"consistent\",\"automatic\":true,\"includedPaths\":[{\"path\":\"/*\"}],\"excludedPaths\":[{\"path\":\"/secret/?\"},{\"path\":\"/\\\"_etag\\\"/?\"}],\"spatialIndexes\":[{\"path\":\"/place/*\",\"types\":[\"Point\",\"LineString\",\"Polygon\",\"MultiPolygon\"]}],\"compositeIndexes\":[[{\"path\":\"/name\",\"order\":\"ascending\"},{\"path\":\"/age\",\"order\":\"descending\"}]]},\"partitionKey\":{\"paths\":[\"/tenant\",\"/user\"],\"kind\":\"MultiHash\",\"version\":2},\"uniqueKeyPolicy\":{\"uniqueKeys\":[{\"paths\":[\"/email\"]}]}}"},{"Name":"plain","CreateRequest":"{\"conflictResolutionPolicy\":{\"mode\":\"LastWriterWins\",\"conflictResolutionPath\":\"/_ts\",\"conflictResolutionProcedure\":\"\"},\"geospatialConfig\":{\"type\":\"Geography\"},\"id\":\"plain\",\"indexingPolicy\":{\"indexingMode\":\"consistent\",\"automatic\":true,\"includedPaths\":[{\"path\":\"/*\"}],\"excludedPaths\":[{\"path\":\"/\\\"_etag\\\"/?\"}]},\"partitionKey\":{\"paths\":[\"/country\"],\"kind\":\"Hash\",\"version\":2}}"}]}
> raw
| {"op":"DeleteContainer","database":"cosmosspare","container":"every option"}
< raw
| {}
> raw
| {"op":"DeleteContainer","database":"cosmosspare","container":"plain"}
< raw
| {}
> raw
| {"op":"CreateContainer","database":"cosmosspare","statement":"{\"computedProperties\":[{\"name\":\"lowerName\",\"query\":\"SELECT VALUE LOWER(c.name) FROM c\"}],\"conflictResolutionPolicy\":{\"mode\":\"LastWriterWins\",\"conflictResolutionPath\":\"/version\",\"conflictResolutionProcedure\":\"\"},\"defaultTtl\":3600,\"geospatialConfig\":{\"type\":\"Geography\"},\"id\":\"every option\",\"indexingPolicy\":{\"indexingMode\":\"consistent\",\"automatic\":true,\"includedPaths\":[{\"path\":\"/*\"}],\"excludedPaths\":[{\"path\":\"/secret/?\"},{\"path\":\"/\\\"_etag\\\"/?\"}],\"spatialIndexes\":[{\"path\":\"/place/*\",\"types\":[\"Point\",\"LineString\",\"Polygon\",\"MultiPolygon\"]}],\"compositeIndexes\":[[{\"path\":\"/name\",\"order\":\"ascending\"},{\"path\":\"/age\",\"order\":\"descending\"}]]},\"partitionKey\":{\"paths\":[\"/tenant\",\"/user\"],\"kind\":\"MultiHash\",\"version\":2},\"uniqueKeyPolicy\":{\"uniqueKeys\":[{\"paths\":[\"/email\"]}]}}"}
< raw
| {}
> raw
| {"op":"CreateContainer","database":"cosmosspare","statement":"{\"conflictResolutionPolicy\":{\"mode\":\"LastWriterWins\",\"conflictResolutionPath\":\"/_ts\",\"conflictResolutionProcedure\":\"\"},\"geospatialConfig\":{\"type\":\"Geography\"},\"id\":\"plain\",\"indexingPolicy\":{\"indexingMode\":\"consistent\",\"automatic\":true,\"includedPaths\":[{\"path\":\"/*\"}],\"excludedPaths\":[{\"path\":\"/\\\"_etag\\\"/?\"}]},\"partitionKey\":{\"paths\":[\"/country\"],\"kind\":\"Hash\",\"version\":2}}"}
< raw
| {}
> raw
| {"op":"ListContainers","database":"cosmosspare"}
< raw
| {"containers":[{"Name":"every option","CreateRequest":"{\"computedProperties\":[{\"name\":\"lowerName\",\"query\":\"SELECT VALUE LOWER(c.name) FROM c\"}],\"conflictResolutionPolicy\":{\"mode\":\"LastWriterWins\",\"conflictResolutionPath\":\"/version\",\"conflictResolutionProcedure\":\"\"},\"defaultTtl\":3600,\"geospatialConfig\":{\"type\":\"Geography\"},\"id\":\"every option\",\"indexingPolicy\":{\"indexingMode\":\"consistent\",\"automatic\":true,\"includedPaths\":[{\"path\":\"/*\"}],\"excludedPaths\":[{\"path\":\"/secret/?\"},{\"path\":\"/\\\"_etag\\\"/?\"}],\"spatialIndexes\":[{\"path\":\"/place/*\",\"types\":[\"Point\",\"LineString\",\"Polygon\",\"MultiPolygon\"]}],\"compositeIndexes\":[[{\"path\":\"/name\",\"order\":\"ascending\"},{\"path\":\"/age\",\"order\":\"descending\"}]]},\"partitionKey\":{\"paths\":[\"/tenant\",\"/user\"],\"kind\":\"MultiHash\",\"version\":2},\"uniqueKeyPolicy\":{\"uniqueKeys\":[{\"paths\":[\"/email\"]}]}}"},{"Name":"plain","CreateRequest":"{\"conflictResolutionPolicy\":{\"mode\":\"LastWriterWins\",\"conflictResolutionPath\":\"/_ts\",\"conflictResolutionProcedure\":\"\"},\"geospatialConfig\":{\"type\":\"Geography\"},\"id\":\"plain\",\"indexingPolicy\":{\"indexingMode\":\"consistent\",\"automatic\":true,\"includedPaths\":[{\"path\":\"/*\"}],\"excludedPaths\":[{\"path\":\"/\\\"_etag\\\"/?\"}]},\"partitionKey\":{\"paths\":[\"/country\"],\"kind\":\"Hash\",\"version\":2}}"}]}
> raw
| {"op":"DeleteContainer","database":"cosmosspare","container":"every option"}
< raw
| {}
> raw
| {"op":"DeleteContainer","database":"cosmosspare","container":"plain"}
< raw
| {}
