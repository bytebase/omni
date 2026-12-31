package driver

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCollectionOptionsKeepTheServersDocument(t *testing.T) {
	got, err := collectionOptions(bson.M{
		"name": "c",
		"options": bson.D{
			{Key: "timeseries", Value: bson.D{{Key: "timeField", Value: "at"}, {Key: "metaField", Value: "sensor"}}},
		},
	})
	require.NoError(t, err)
	require.Equal(t, `{"timeseries":{"timeField":"at","metaField":"sensor"}}`, got)
}

func TestCollectionOptionsAreEmptyWhenThereAreNone(t *testing.T) {
	got, err := collectionOptions(bson.M{"name": "c", "options": bson.D{}})
	require.NoError(t, err)
	require.Empty(t, got)
}

// TestIndexOptionsLeaveTheKeyNameAndUniquenessToTheirFields holds the
// split: Expressions carries the key, Name and Unique have their own fields,
// and Options carries the other options listIndexes reports.
func TestIndexOptionsLeaveTheKeyNameAndUniquenessToTheirFields(t *testing.T) {
	got, err := indexOptions(bson.M{
		"key":                     bson.D{{Key: "a", Value: int32(1)}},
		"name":                    "a_1",
		"unique":                  true,
		"v":                       int32(2),
		"expireAfterSeconds":      int32(3600),
		"partialFilterExpression": bson.D{{Key: "a", Value: bson.D{{Key: "$gt", Value: "}"}}}},
	})
	require.NoError(t, err)
	require.Equal(t, []string{
		`expireAfterSeconds={"$numberInt":"3600"}`,
		`partialFilterExpression={"a":{"$gt":"}"}}`,
		`v={"$numberInt":"2"}`,
	}, got)
}
