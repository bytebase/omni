-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: documentdb ghcr.io/documentdb/documentdb/documentdb-local:pg17-1.2.0 sha256:1d40546ccf53a0229f98a0848b7c3d6d74dc35a9fa535a1d1c8f70e3bed10d23 v1.2.0
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestAggregateFilteredSubset/documentdb documentdb#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"25000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"21"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_documentdb","command":{"insert":"persons","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"address":{"city":"Wojzinmoj","number":{"$numberInt":"5625"},"street":"Tipa Circle"},"dateofbirth":{"$date":{"$numberLong":"64143127000"}},"firstname":"Elise","lastname":"Smith","person_id":"6392529400","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000002"},"address":{"city":"Tobihbo","number":{"$numberInt":"9303"},"street":"Mele Circle"},"dateofbirth":{"$date":{"$numberLong":"484787670000"}},"firstname":"Olive","gender":"FEMALE","lastname":"Ranieri","person_id":"1723338115","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000003"},"address":{"city":"Upper Abbeywoodington","number":{"$numberInt":"1"},"street":"High Street"},"dateofbirth":{"$date":{"$numberLong":"690915236000"}},"firstname":"Toni","lastname":"Jones","person_id":"8732762874","vocation":"POLITICIAN"},{"_id":{"$oid":"000000000000000000000004"},"address":{"city":"Redringtonville","number":{"$numberInt":"13"},"street":"Upper Bold Road"},"dateofbirth":{"$date":{"$numberLong":"-906774488000"}},"firstname":"Bert","lastname":"Gooding","person_id":"7363629563","vocation":"FLORIST"},{"_id":{"$oid":"000000000000000000000005"},"address":{"city":"Basilbridge","number":{"$numberInt":"5"},"street":"Innings Close"},"dateofbirth":{"$date":{"$numberLong":"-331021455000"}},"firstname":"Sophie","lastname":"Celements","person_id":"1029648329","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000006"},"address":{"city":"Kenningford","number":{"$numberInt":"187"},"street":"Hillside Road"},"dateofbirth":{"$date":{"$numberLong":"914678035000"}},"firstname":"Carl","lastname":"Simmons","person_id":"7363626383","vocation":"ENGINEER"}]}}
< raw
| {"n":{"$numberInt":"6"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_documentdb","command":{"aggregate":"persons","pipeline":[{"$match":{"vocation":"ENGINEER"}},{"$sort":{"dateofbirth":{"$numberInt":"-1"}}},{"$limit":{"$numberInt":"3"}},{"$unset":["_id","vocation","address"]}],"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_agg_filtered_documentdb.persons","firstBatch":[{"dateofbirth":{"$date":{"$numberLong":"914678035000"}},"firstname":"Carl","lastname":"Simmons","person_id":"7363626383"},{"dateofbirth":{"$date":{"$numberLong":"484787670000"}},"firstname":"Olive","gender":"FEMALE","lastname":"Ranieri","person_id":"1723338115"},{"dateofbirth":{"$date":{"$numberLong":"64143127000"}},"firstname":"Elise","lastname":"Smith","person_id":"6392529400"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_documentdb","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"},"dropped":"testdb_agg_filtered_documentdb"}

== TestAggregateFilteredSubset/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_mongo4","command":{"insert":"persons","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"address":{"city":"Wojzinmoj","number":{"$numberInt":"5625"},"street":"Tipa Circle"},"dateofbirth":{"$date":{"$numberLong":"64143127000"}},"firstname":"Elise","lastname":"Smith","person_id":"6392529400","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000002"},"address":{"city":"Tobihbo","number":{"$numberInt":"9303"},"street":"Mele Circle"},"dateofbirth":{"$date":{"$numberLong":"484787670000"}},"firstname":"Olive","gender":"FEMALE","lastname":"Ranieri","person_id":"1723338115","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000003"},"address":{"city":"Upper Abbeywoodington","number":{"$numberInt":"1"},"street":"High Street"},"dateofbirth":{"$date":{"$numberLong":"690915236000"}},"firstname":"Toni","lastname":"Jones","person_id":"8732762874","vocation":"POLITICIAN"},{"_id":{"$oid":"000000000000000000000004"},"address":{"city":"Redringtonville","number":{"$numberInt":"13"},"street":"Upper Bold Road"},"dateofbirth":{"$date":{"$numberLong":"-906774488000"}},"firstname":"Bert","lastname":"Gooding","person_id":"7363629563","vocation":"FLORIST"},{"_id":{"$oid":"000000000000000000000005"},"address":{"city":"Basilbridge","number":{"$numberInt":"5"},"street":"Innings Close"},"dateofbirth":{"$date":{"$numberLong":"-331021455000"}},"firstname":"Sophie","lastname":"Celements","person_id":"1029648329","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000006"},"address":{"city":"Kenningford","number":{"$numberInt":"187"},"street":"Hillside Road"},"dateofbirth":{"$date":{"$numberLong":"914678035000"}},"firstname":"Carl","lastname":"Simmons","person_id":"7363626383","vocation":"ENGINEER"}]}}
< raw
| {"n":{"$numberInt":"6"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_mongo4","command":{"aggregate":"persons","pipeline":[{"$match":{"vocation":"ENGINEER"}},{"$sort":{"dateofbirth":{"$numberInt":"-1"}}},{"$limit":{"$numberInt":"3"}},{"$unset":["_id","vocation","address"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"dateofbirth":{"$date":{"$numberLong":"914678035000"}},"firstname":"Carl","lastname":"Simmons","person_id":"7363626383"},{"dateofbirth":{"$date":{"$numberLong":"484787670000"}},"firstname":"Olive","gender":"FEMALE","lastname":"Ranieri","person_id":"1723338115"},{"dateofbirth":{"$date":{"$numberLong":"64143127000"}},"firstname":"Elise","lastname":"Smith","person_id":"6392529400"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_filtered_mongo4.persons"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_agg_filtered_mongo4","ok":{"$numberDouble":"1.0"}}

== TestAggregateFilteredSubset/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_mongo8","command":{"insert":"persons","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"address":{"city":"Wojzinmoj","number":{"$numberInt":"5625"},"street":"Tipa Circle"},"dateofbirth":{"$date":{"$numberLong":"64143127000"}},"firstname":"Elise","lastname":"Smith","person_id":"6392529400","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000002"},"address":{"city":"Tobihbo","number":{"$numberInt":"9303"},"street":"Mele Circle"},"dateofbirth":{"$date":{"$numberLong":"484787670000"}},"firstname":"Olive","gender":"FEMALE","lastname":"Ranieri","person_id":"1723338115","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000003"},"address":{"city":"Upper Abbeywoodington","number":{"$numberInt":"1"},"street":"High Street"},"dateofbirth":{"$date":{"$numberLong":"690915236000"}},"firstname":"Toni","lastname":"Jones","person_id":"8732762874","vocation":"POLITICIAN"},{"_id":{"$oid":"000000000000000000000004"},"address":{"city":"Redringtonville","number":{"$numberInt":"13"},"street":"Upper Bold Road"},"dateofbirth":{"$date":{"$numberLong":"-906774488000"}},"firstname":"Bert","lastname":"Gooding","person_id":"7363629563","vocation":"FLORIST"},{"_id":{"$oid":"000000000000000000000005"},"address":{"city":"Basilbridge","number":{"$numberInt":"5"},"street":"Innings Close"},"dateofbirth":{"$date":{"$numberLong":"-331021455000"}},"firstname":"Sophie","lastname":"Celements","person_id":"1029648329","vocation":"ENGINEER"},{"_id":{"$oid":"000000000000000000000006"},"address":{"city":"Kenningford","number":{"$numberInt":"187"},"street":"Hillside Road"},"dateofbirth":{"$date":{"$numberLong":"914678035000"}},"firstname":"Carl","lastname":"Simmons","person_id":"7363626383","vocation":"ENGINEER"}]}}
< raw
| {"n":{"$numberInt":"6"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_mongo8","command":{"aggregate":"persons","pipeline":[{"$match":{"vocation":"ENGINEER"}},{"$sort":{"dateofbirth":{"$numberInt":"-1"}}},{"$limit":{"$numberInt":"3"}},{"$unset":["_id","vocation","address"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"dateofbirth":{"$date":{"$numberLong":"914678035000"}},"firstname":"Carl","lastname":"Simmons","person_id":"7363626383"},{"dateofbirth":{"$date":{"$numberLong":"484787670000"}},"firstname":"Olive","gender":"FEMALE","lastname":"Ranieri","person_id":"1723338115"},{"dateofbirth":{"$date":{"$numberLong":"64143127000"}},"firstname":"Elise","lastname":"Smith","person_id":"6392529400"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_filtered_mongo8.persons"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_filtered_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
