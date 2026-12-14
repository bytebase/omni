-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: documentdb ghcr.io/documentdb/documentdb/documentdb-local:pg17-1.2.0 sha256:1d40546ccf53a0229f98a0848b7c3d6d74dc35a9fa535a1d1c8f70e3bed10d23 v1.2.0
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestAggregateUnwindArrays/documentdb documentdb#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"25000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"21"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_documentdb","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"order_id":{"$numberLong":"6363763262239"},"products":[{"name":"Asus Laptop","price":{"$numberDouble":"431.43"},"prod_id":"abc12345"},{"name":"Karcher Hose Set","price":{"$numberDouble":"22.13"},"prod_id":"def45678"}]},{"_id":{"$oid":"000000000000000000000002"},"order_id":{"$numberLong":"1197372932325"},"products":[{"name":"Asus Laptop","price":{"$numberDouble":"429.99"},"prod_id":"abc12345"}]},{"_id":{"$oid":"000000000000000000000003"},"order_id":{"$numberLong":"9812343774839"},"products":[{"name":"Morphy Richards Food Mixer","price":{"$numberDouble":"431.43"},"prod_id":"pqr88223"},{"name":"Karcher Hose Set","price":{"$numberDouble":"21.78"},"prod_id":"def45678"}]},{"_id":{"$oid":"000000000000000000000004"},"order_id":{"$numberLong":"4433997244387"},"products":[{"name":"Karcher Hose Set","price":{"$numberDouble":"23.43"},"prod_id":"def45678"},{"name":"Picky Pencil Sharpener","price":{"$numberDouble":"0.67"},"prod_id":"jkl77336"},{"name":"Russell Hobbs Chrome Kettle","price":{"$numberDouble":"15.76"},"prod_id":"xyz11228"}]}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_documentdb","command":{"aggregate":"orders","pipeline":[{"$unwind":{"path":"$products"}},{"$match":{"products.price":{"$gt":{"$numberInt":"15"}}}},{"$group":{"_id":"$products.prod_id","product":{"$first":"$products.name"},"total_value":{"$sum":"$products.price"},"quantity":{"$sum":{"$numberInt":"1"}}}},{"$set":{"product_id":"$_id"}},{"$unset":["_id"]},{"$sort":{"product_id":{"$numberInt":"1"}}}],"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_agg_unwind_documentdb.orders","firstBatch":[{"product":"Asus Laptop","total_value":{"$numberDouble":"861.4200000000001"},"quantity":{"$numberInt":"2"},"product_id":"abc12345"},{"product":"Karcher Hose Set","total_value":{"$numberDouble":"67.34"},"quantity":{"$numberInt":"3"},"product_id":"def45678"},{"product":"Morphy Richards Food Mixer","total_value":{"$numberDouble":"431.43"},"quantity":{"$numberInt":"1"},"product_id":"pqr88223"},{"product":"Russell Hobbs Chrome Kettle","total_value":{"$numberDouble":"15.76"},"quantity":{"$numberInt":"1"},"product_id":"xyz11228"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_documentdb","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"},"dropped":"testdb_agg_unwind_documentdb"}

== TestAggregateUnwindArrays/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_mongo4","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"order_id":{"$numberLong":"6363763262239"},"products":[{"name":"Asus Laptop","price":{"$numberDouble":"431.43"},"prod_id":"abc12345"},{"name":"Karcher Hose Set","price":{"$numberDouble":"22.13"},"prod_id":"def45678"}]},{"_id":{"$oid":"000000000000000000000002"},"order_id":{"$numberLong":"1197372932325"},"products":[{"name":"Asus Laptop","price":{"$numberDouble":"429.99"},"prod_id":"abc12345"}]},{"_id":{"$oid":"000000000000000000000003"},"order_id":{"$numberLong":"9812343774839"},"products":[{"name":"Morphy Richards Food Mixer","price":{"$numberDouble":"431.43"},"prod_id":"pqr88223"},{"name":"Karcher Hose Set","price":{"$numberDouble":"21.78"},"prod_id":"def45678"}]},{"_id":{"$oid":"000000000000000000000004"},"order_id":{"$numberLong":"4433997244387"},"products":[{"name":"Karcher Hose Set","price":{"$numberDouble":"23.43"},"prod_id":"def45678"},{"name":"Picky Pencil Sharpener","price":{"$numberDouble":"0.67"},"prod_id":"jkl77336"},{"name":"Russell Hobbs Chrome Kettle","price":{"$numberDouble":"15.76"},"prod_id":"xyz11228"}]}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_mongo4","command":{"aggregate":"orders","pipeline":[{"$unwind":{"path":"$products"}},{"$match":{"products.price":{"$gt":{"$numberInt":"15"}}}},{"$group":{"_id":"$products.prod_id","product":{"$first":"$products.name"},"total_value":{"$sum":"$products.price"},"quantity":{"$sum":{"$numberInt":"1"}}}},{"$set":{"product_id":"$_id"}},{"$unset":["_id"]},{"$sort":{"product_id":{"$numberInt":"1"}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"product":"Asus Laptop","total_value":{"$numberDouble":"861.4200000000001"},"quantity":{"$numberInt":"2"},"product_id":"abc12345"},{"product":"Karcher Hose Set","total_value":{"$numberDouble":"67.34"},"quantity":{"$numberInt":"3"},"product_id":"def45678"},{"product":"Morphy Richards Food Mixer","total_value":{"$numberDouble":"431.43"},"quantity":{"$numberInt":"1"},"product_id":"pqr88223"},{"product":"Russell Hobbs Chrome Kettle","total_value":{"$numberDouble":"15.76"},"quantity":{"$numberInt":"1"},"product_id":"xyz11228"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_unwind_mongo4.orders"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_agg_unwind_mongo4","ok":{"$numberDouble":"1.0"}}

== TestAggregateUnwindArrays/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_mongo8","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"order_id":{"$numberLong":"6363763262239"},"products":[{"name":"Asus Laptop","price":{"$numberDouble":"431.43"},"prod_id":"abc12345"},{"name":"Karcher Hose Set","price":{"$numberDouble":"22.13"},"prod_id":"def45678"}]},{"_id":{"$oid":"000000000000000000000002"},"order_id":{"$numberLong":"1197372932325"},"products":[{"name":"Asus Laptop","price":{"$numberDouble":"429.99"},"prod_id":"abc12345"}]},{"_id":{"$oid":"000000000000000000000003"},"order_id":{"$numberLong":"9812343774839"},"products":[{"name":"Morphy Richards Food Mixer","price":{"$numberDouble":"431.43"},"prod_id":"pqr88223"},{"name":"Karcher Hose Set","price":{"$numberDouble":"21.78"},"prod_id":"def45678"}]},{"_id":{"$oid":"000000000000000000000004"},"order_id":{"$numberLong":"4433997244387"},"products":[{"name":"Karcher Hose Set","price":{"$numberDouble":"23.43"},"prod_id":"def45678"},{"name":"Picky Pencil Sharpener","price":{"$numberDouble":"0.67"},"prod_id":"jkl77336"},{"name":"Russell Hobbs Chrome Kettle","price":{"$numberDouble":"15.76"},"prod_id":"xyz11228"}]}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_mongo8","command":{"aggregate":"orders","pipeline":[{"$unwind":{"path":"$products"}},{"$match":{"products.price":{"$gt":{"$numberInt":"15"}}}},{"$group":{"_id":"$products.prod_id","product":{"$first":"$products.name"},"total_value":{"$sum":"$products.price"},"quantity":{"$sum":{"$numberInt":"1"}}}},{"$set":{"product_id":"$_id"}},{"$unset":["_id"]},{"$sort":{"product_id":{"$numberInt":"1"}}}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"product":"Asus Laptop","total_value":{"$numberDouble":"861.4200000000001"},"quantity":{"$numberInt":"2"},"product_id":"abc12345"},{"product":"Karcher Hose Set","total_value":{"$numberDouble":"67.34"},"quantity":{"$numberInt":"3"},"product_id":"def45678"},{"product":"Morphy Richards Food Mixer","total_value":{"$numberDouble":"431.43"},"quantity":{"$numberInt":"1"},"product_id":"pqr88223"},{"product":"Russell Hobbs Chrome Kettle","total_value":{"$numberDouble":"15.76"},"quantity":{"$numberInt":"1"},"product_id":"xyz11228"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_unwind_mongo8.orders"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_unwind_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
