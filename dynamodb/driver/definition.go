package driver

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssdk "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// createRequest returns the CreateTable request that makes the described table, as
// the JSON the API takes.
func createRequest(table *types.TableDescription) (string, error) {
	input := awssdk.CreateTableInput{
		TableName:                 table.TableName,
		AttributeDefinitions:      table.AttributeDefinitions,
		KeySchema:                 table.KeySchema,
		DeletionProtectionEnabled: table.DeletionProtectionEnabled,
		OnDemandThroughput:        table.OnDemandThroughput,
		StreamSpecification:       table.StreamSpecification,
	}
	// The order of these means nothing, and the service may change it.
	slices.SortFunc(input.AttributeDefinitions, func(a, b types.AttributeDefinition) int {
		return cmp.Compare(aws.ToString(a.AttributeName), aws.ToString(b.AttributeName))
	})
	onDemand := table.BillingModeSummary != nil && table.BillingModeSummary.BillingMode == types.BillingModePayPerRequest
	throughput := func(described *types.ProvisionedThroughputDescription) *types.ProvisionedThroughput {
		if onDemand || described == nil {
			return nil
		}
		return &types.ProvisionedThroughput{ReadCapacityUnits: described.ReadCapacityUnits, WriteCapacityUnits: described.WriteCapacityUnits}
	}
	if onDemand {
		input.BillingMode = types.BillingModePayPerRequest
	}
	input.ProvisionedThroughput = throughput(table.ProvisionedThroughput)
	if table.TableClassSummary != nil {
		input.TableClass = table.TableClassSummary.TableClass
	}
	if sse := table.SSEDescription; sse != nil && sse.Status == types.SSEStatusEnabled {
		input.SSESpecification = &types.SSESpecification{Enabled: aws.Bool(true), SSEType: sse.SSEType, KMSMasterKeyId: sse.KMSMasterKeyArn}
	}
	for _, index := range table.GlobalSecondaryIndexes {
		input.GlobalSecondaryIndexes = append(input.GlobalSecondaryIndexes, types.GlobalSecondaryIndex{
			IndexName:             index.IndexName,
			KeySchema:             index.KeySchema,
			Projection:            index.Projection,
			OnDemandThroughput:    index.OnDemandThroughput,
			ProvisionedThroughput: throughput(index.ProvisionedThroughput),
		})
	}
	slices.SortFunc(input.GlobalSecondaryIndexes, func(a, b types.GlobalSecondaryIndex) int {
		return cmp.Compare(aws.ToString(a.IndexName), aws.ToString(b.IndexName))
	})
	for _, index := range table.LocalSecondaryIndexes {
		input.LocalSecondaryIndexes = append(input.LocalSecondaryIndexes, types.LocalSecondaryIndex{
			IndexName:  index.IndexName,
			KeySchema:  index.KeySchema,
			Projection: index.Projection,
		})
	}
	slices.SortFunc(input.LocalSecondaryIndexes, func(a, b types.LocalSecondaryIndex) int {
		return cmp.Compare(aws.ToString(a.IndexName), aws.ToString(b.IndexName))
	})
	for _, index := range table.VectorIndexes {
		input.VectorIndexes = append(input.VectorIndexes, types.VectorIndex{
			IndexName:        index.IndexName,
			Dimensions:       index.Dimensions,
			DistanceFunction: index.DistanceFunction,
			Projection:       index.Projection,
			SearchSchema:     index.SearchSchema,
			VectorAttribute:  index.VectorAttribute,
		})
	}

	// The SDK's types write a field that is not set as null or "".
	b, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	var request any
	if err := json.Unmarshal(b, &request); err != nil {
		return "", err
	}
	b, err = json.Marshal(withoutUnset(request))
	return string(b), err
}

func withoutUnset(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for name, field := range v {
			if field == nil || field == "" {
				delete(v, name)
			} else {
				v[name] = withoutUnset(field)
			}
		}
	case []any:
		for i := range v {
			v[i] = withoutUnset(v[i])
		}
	default:
	}
	return v
}
