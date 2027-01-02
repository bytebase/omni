-- pin: driver amazon/dynamodb-local:3.3.2 sha256:6ada631ec7aa5fc83446855eb17233e3dad184fec47477e8140c6c569cfe0c86 3.3.2

== TestDump driver#1
> raw
| {"op":"createTable","statement":"{\"TableName\":\"provisioned\",\"AttributeDefinitions\":[{\"AttributeName\":\"owner\",\"AttributeType\":\"S\"},{\"AttributeName\":\"seq\",\"AttributeType\":\"N\"},{\"AttributeName\":\"label\",\"AttributeType\":\"B\"}],\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"ProvisionedThroughput\":{\"ReadCapacityUnits\":3,\"WriteCapacityUnits\":4},\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-seq\",\"KeySchema\":[{\"AttributeName\":\"seq\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"KEYS_ONLY\"},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":1,\"WriteCapacityUnits\":1}},{\"IndexName\":\"by-label\",\"KeySchema\":[{\"AttributeName\":\"label\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"INCLUDE\",\"NonKeyAttributes\":[\"note\",\"it's \\\"quoted\\\"\"]},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":5,\"WriteCapacityUnits\":6}}],\"LocalSecondaryIndexes\":[{\"IndexName\":\"by-owner-label\",\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"label\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"StreamSpecification\":{\"StreamEnabled\":true,\"StreamViewType\":\"NEW_AND_OLD_IMAGES\"}}"}
< raw
| {}
> raw
| {"op":"createTable","statement":"{\"TableName\":\"on.demand\",\"AttributeDefinitions\":[{\"AttributeName\":\"id\",\"AttributeType\":\"S\"}],\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-id\",\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]}"}
< raw
| {}
> raw
| {"op":"listTables","limit":100}
< raw
| {"tables":["on.demand","provisioned"]}
> raw
| {"op":"describeTable","table":"on.demand"}
< raw
| {"table":{"name":"on.demand","status":"ACTIVE","keySchema":[{"attributeName":"id","keyType":"HASH"}],"secondaryIndexes":[{"name":"by-id","global":true,"keySchema":[{"attributeName":"id","keyType":"HASH"}]}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"id\",\"AttributeType\":\"S\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"DeletionProtectionEnabled\":false,\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-id\",\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"TableName\":\"on.demand\"}"}}
> raw
| {"op":"describeTable","table":"provisioned"}
< raw
| {"table":{"name":"provisioned","status":"ACTIVE","keySchema":[{"attributeName":"owner","keyType":"HASH"},{"attributeName":"seq","keyType":"RANGE"}],"secondaryIndexes":[{"name":"by-label","global":true,"keySchema":[{"attributeName":"label","keyType":"HASH"},{"attributeName":"seq","keyType":"RANGE"}]},{"name":"by-seq","global":true,"keySchema":[{"attributeName":"seq","keyType":"HASH"}]},{"name":"by-owner-label","keySchema":[{"attributeName":"owner","keyType":"HASH"},{"attributeName":"label","keyType":"RANGE"}]}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"label\",\"AttributeType\":\"B\"},{\"AttributeName\":\"owner\",\"AttributeType\":\"S\"},{\"AttributeName\":\"seq\",\"AttributeType\":\"N\"}],\"DeletionProtectionEnabled\":false,\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-label\",\"KeySchema\":[{\"AttributeName\":\"label\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"NonKeyAttributes\":[\"note\",\"it's \\\"quoted\\\"\"],\"ProjectionType\":\"INCLUDE\"},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":5,\"WriteCapacityUnits\":6}},{\"IndexName\":\"by-seq\",\"KeySchema\":[{\"AttributeName\":\"seq\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"KEYS_ONLY\"},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":1,\"WriteCapacityUnits\":1}}],\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"LocalSecondaryIndexes\":[{\"IndexName\":\"by-owner-label\",\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"label\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"ProvisionedThroughput\":{\"ReadCapacityUnits\":3,\"WriteCapacityUnits\":4},\"StreamSpecification\":{\"StreamEnabled\":true,\"StreamViewType\":\"NEW_AND_OLD_IMAGES\"},\"TableName\":\"provisioned\"}"}}
> raw
| {"op":"deleteTable","table":"on.demand"}
< raw
| {}
> raw
| {"op":"deleteTable","table":"provisioned"}
< raw
| {}
> raw
| {"op":"createTable","statement":"{\"AttributeDefinitions\":[{\"AttributeName\":\"id\",\"AttributeType\":\"S\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"DeletionProtectionEnabled\":false,\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-id\",\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"TableName\":\"on.demand\"}"}
< raw
| {}
> raw
| {"op":"createTable","statement":"{\"AttributeDefinitions\":[{\"AttributeName\":\"label\",\"AttributeType\":\"B\"},{\"AttributeName\":\"owner\",\"AttributeType\":\"S\"},{\"AttributeName\":\"seq\",\"AttributeType\":\"N\"}],\"DeletionProtectionEnabled\":false,\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-label\",\"KeySchema\":[{\"AttributeName\":\"label\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"NonKeyAttributes\":[\"note\",\"it's \\\"quoted\\\"\"],\"ProjectionType\":\"INCLUDE\"},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":5,\"WriteCapacityUnits\":6}},{\"IndexName\":\"by-seq\",\"KeySchema\":[{\"AttributeName\":\"seq\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"KEYS_ONLY\"},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":1,\"WriteCapacityUnits\":1}}],\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"LocalSecondaryIndexes\":[{\"IndexName\":\"by-owner-label\",\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"label\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"ProvisionedThroughput\":{\"ReadCapacityUnits\":3,\"WriteCapacityUnits\":4},\"StreamSpecification\":{\"StreamEnabled\":true,\"StreamViewType\":\"NEW_AND_OLD_IMAGES\"},\"TableName\":\"provisioned\"}"}
< raw
| {}
> raw
| {"op":"listTables","limit":100}
< raw
| {"tables":["on.demand","provisioned"]}
> raw
| {"op":"describeTable","table":"on.demand"}
< raw
| {"table":{"name":"on.demand","status":"ACTIVE","keySchema":[{"attributeName":"id","keyType":"HASH"}],"secondaryIndexes":[{"name":"by-id","global":true,"keySchema":[{"attributeName":"id","keyType":"HASH"}]}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"id\",\"AttributeType\":\"S\"}],\"BillingMode\":\"PAY_PER_REQUEST\",\"DeletionProtectionEnabled\":false,\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-id\",\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"KeySchema\":[{\"AttributeName\":\"id\",\"KeyType\":\"HASH\"}],\"TableName\":\"on.demand\"}"}}
> raw
| {"op":"describeTable","table":"provisioned"}
< raw
| {"table":{"name":"provisioned","status":"ACTIVE","keySchema":[{"attributeName":"owner","keyType":"HASH"},{"attributeName":"seq","keyType":"RANGE"}],"secondaryIndexes":[{"name":"by-label","global":true,"keySchema":[{"attributeName":"label","keyType":"HASH"},{"attributeName":"seq","keyType":"RANGE"}]},{"name":"by-seq","global":true,"keySchema":[{"attributeName":"seq","keyType":"HASH"}]},{"name":"by-owner-label","keySchema":[{"attributeName":"owner","keyType":"HASH"},{"attributeName":"label","keyType":"RANGE"}]}],"createRequest":"{\"AttributeDefinitions\":[{\"AttributeName\":\"label\",\"AttributeType\":\"B\"},{\"AttributeName\":\"owner\",\"AttributeType\":\"S\"},{\"AttributeName\":\"seq\",\"AttributeType\":\"N\"}],\"DeletionProtectionEnabled\":false,\"GlobalSecondaryIndexes\":[{\"IndexName\":\"by-label\",\"KeySchema\":[{\"AttributeName\":\"label\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"NonKeyAttributes\":[\"note\",\"it's \\\"quoted\\\"\"],\"ProjectionType\":\"INCLUDE\"},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":5,\"WriteCapacityUnits\":6}},{\"IndexName\":\"by-seq\",\"KeySchema\":[{\"AttributeName\":\"seq\",\"KeyType\":\"HASH\"}],\"Projection\":{\"ProjectionType\":\"KEYS_ONLY\"},\"ProvisionedThroughput\":{\"ReadCapacityUnits\":1,\"WriteCapacityUnits\":1}}],\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"seq\",\"KeyType\":\"RANGE\"}],\"LocalSecondaryIndexes\":[{\"IndexName\":\"by-owner-label\",\"KeySchema\":[{\"AttributeName\":\"owner\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"label\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}],\"ProvisionedThroughput\":{\"ReadCapacityUnits\":3,\"WriteCapacityUnits\":4},\"StreamSpecification\":{\"StreamEnabled\":true,\"StreamViewType\":\"NEW_AND_OLD_IMAGES\"},\"TableName\":\"provisioned\"}"}}
