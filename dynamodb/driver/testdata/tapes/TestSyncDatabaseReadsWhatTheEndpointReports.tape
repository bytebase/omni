-- pin: driver amazon/dynamodb-local:3.3.2 sha256:6ada631ec7aa5fc83446855eb17233e3dad184fec47477e8140c6c569cfe0c86 3.3.2

== TestSyncDatabaseReadsWhatTheEndpointReports driver#1
> raw
| {"op":"listTables","limit":100}
< raw
| {"tables":["orders","paged","people","writes"]}
> raw
| {"op":"describeTable","table":"orders"}
< raw
| {"table":{"name":"orders","status":"ACTIVE","itemCount":2,"keySchema":[{"attributeName":"pk","keyType":"HASH"}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"pk\",\"AttributeType\":\"S\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"DeletionProtectionEnabled\":false,\"KeySchema\":[{\"AttributeName\":\"pk\",\"KeyType\":\"HASH\"}],\"TableName\":\"orders\"}"}}
> raw
| {"op":"describeTable","table":"paged"}
< raw
| {"table":{"name":"paged","status":"ACTIVE","itemCount":5,"keySchema":[{"attributeName":"owner","keyType":"HASH"},{"attributeName":"seq","keyType":"RANGE"}],"secondaryIndexes":[{"name":"by-label","global":true,"keySchema":[{"attributeName":"label","keyType":"HASH"}]},{"name":"by-owner-label","keySchema":[{"attributeName":"owner","keyType":"HASH"},{"attributeName":"label","keyType":"RANGE"}]}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"label\",\"AttributeType\":\"S\"},{\"AttributeName\":\"owner\",\"AttributeType\":\"S\"},{\"AttributeName\":\"seq\",\"AttributeType\":\"S\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"DeletionProtectionEnabled\":false,\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-label\",\"KeySchema\":[{\"AttributeName\":\"label\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"LocalSecondaryIndexes\":[{\"IndexName\":\"by-owner-label\",\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"label\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"TableName\":\"paged\"}"}}
> raw
| {"op":"describeTable","table":"people"}
< raw
| {"table":{"name":"people","status":"ACTIVE","itemCount":3,"keySchema":[{"attributeName":"id","keyType":"HASH"},{"attributeName":"email","keyType":"RANGE"}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"email\",\"AttributeType\":\"S\"},{\"AttributeName\":\"id\",\"AttributeType\":\"S\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"DeletionProtectionEnabled\":false,\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"email\",\"KeyType\":\"RANGE\"}],\"TableName\":\"people\"}"}}
> raw
| {"op":"describeTable","table":"writes"}
< raw
| {"table":{"name":"writes","status":"ACTIVE","keySchema":[{"attributeName":"id","keyType":"HASH"}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"id\",\"AttributeType\":\"S\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"DeletionProtectionEnabled\":false,\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"TableName\":\"writes\"}"}}
