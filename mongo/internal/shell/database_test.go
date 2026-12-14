package shell_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/bytebase/omni/mongo/internal/shell"
)

func TestShowDatabases(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_show_dbs_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a database by inserting a document
		_, err := db.Client.Database(dbName).Collection("test").InsertOne(ctx, bson.M{"x": 1})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name      string
			statement string
		}{
			{"show dbs", "show dbs"},
			{"show databases", "show databases"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.GreaterOrEqual(t, len(result.Value), 1)

				// Check that dbName is in the result (values are strings)
				found := false
				for _, v := range result.Value {
					if name, ok := v.(string); ok && name == dbName {
						found = true
						break
					}
				}
				require.True(t, found, "expected database '%s' in result", dbName)
			})
		}
	})
}

func TestShowCollections(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_show_colls_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create collections by inserting documents
		_, err := db.Client.Database(dbName).Collection("users").InsertOne(ctx, bson.M{"name": "alice"})
		require.NoError(t, err)
		_, err = db.Client.Database(dbName).Collection("orders").InsertOne(ctx, bson.M{"item": "book"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, "show collections")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, len(result.Value))

		// Check that both collections are in the result (values are strings)
		collectionSet := make(map[string]bool)
		for _, v := range result.Value {
			if name, ok := v.(string); ok {
				collectionSet[name] = true
			}
		}
		require.True(t, collectionSet["users"], "expected 'users' collection")
		require.True(t, collectionSet["orders"], "expected 'orders' collection")
	})
}

func TestGetCollectionNames(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_get_coll_names_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create collections by inserting documents
		_, err := db.Client.Database(dbName).Collection("products").InsertOne(ctx, bson.M{"name": "widget"})
		require.NoError(t, err)
		_, err = db.Client.Database(dbName).Collection("categories").InsertOne(ctx, bson.M{"name": "electronics"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, "db.getCollectionNames()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, len(result.Value))

		// Check that both collections are in the result (values are strings)
		collectionSet := make(map[string]bool)
		for _, v := range result.Value {
			if name, ok := v.(string); ok {
				collectionSet[name] = true
			}
		}
		require.True(t, collectionSet["products"], "expected 'products' collection")
		require.True(t, collectionSet["categories"], "expected 'categories' collection")
	})
}

func TestGetCollectionInfos(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_get_coll_infos_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create collections by inserting documents
		_, err := db.Client.Database(dbName).Collection("users").InsertOne(ctx, bson.M{"name": "alice"})
		require.NoError(t, err)
		_, err = db.Client.Database(dbName).Collection("orders").InsertOne(ctx, bson.M{"item": "book"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test without filter - should return all collections
		result, err := gc.Execute(ctx, dbName, "db.getCollectionInfos()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, len(result.Value))

		// Verify that results contain collection info structure
		rows := valuesToStrings(result.Value)
		for _, row := range rows {
			require.Contains(t, row, `"name"`)
			require.Contains(t, row, `"type"`)
		}
	})
}

func TestGetCollectionInfosWithFilter(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_infos_filter_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create collections by inserting documents
		_, err := db.Client.Database(dbName).Collection("users").InsertOne(ctx, bson.M{"name": "alice"})
		require.NoError(t, err)
		_, err = db.Client.Database(dbName).Collection("orders").InsertOne(ctx, bson.M{"item": "book"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test with filter - should return only matching collection
		result, err := gc.Execute(ctx, dbName, `db.getCollectionInfos({ name: "users" })`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))

		// Verify that the returned collection is "users"
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, `"name": "users"`)
		require.Contains(t, row, `"type": "collection"`)
	})
}

func TestGetCollectionInfosEmptyResult(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_infos_empty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection
		_, err := db.Client.Database(dbName).Collection("users").InsertOne(ctx, bson.M{"name": "alice"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test with filter that matches no collections
		result, err := gc.Execute(ctx, dbName, `db.getCollectionInfos({ name: "nonexistent" })`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 0, len(result.Value))
		require.Empty(t, result.Value)
	})
}

func TestGetCollectionInfosNameOnly(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_infos_nameonly_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection
		_, err := db.Client.Database(dbName).Collection("users").InsertOne(ctx, bson.M{"name": "test"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, `db.getCollectionInfos({}, { nameOnly: true })`)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(result.Value), 1)

		// With nameOnly: true, the result should contain "name" field
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, `"name"`)
	})
}

func TestGetCollectionInfosAuthorizedCollections(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_infos_auth_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection
		_, err := db.Client.Database(dbName).Collection("users").InsertOne(ctx, bson.M{"name": "test"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, `db.getCollectionInfos({}, { authorizedCollections: true })`)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(result.Value), 1)
	})
}

func TestGetCollectionInfosUnsupportedOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_infos_unsup_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		_, err := gc.Execute(ctx, dbName, `db.getCollectionInfos({}, { unknownOption: true })`)
		var optErr *shell.UnsupportedOptionError
		require.ErrorAs(t, err, &optErr)
		require.Equal(t, "getCollectionInfos()", optErr.Method)
	})
}

func TestGetCollectionInfosTooManyArgs(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_infos_args_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		_, err := gc.Execute(ctx, dbName, `db.getCollectionInfos({}, {}, {})`)
		require.Error(t, err)
		require.Contains(t, err.Error(), "takes at most 2 arguments")
	})
}

func TestCollectionAccessPatterns(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_access_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Insert a document
		collection := db.Client.Database(dbName).Collection("my-collection")
		_, err := collection.InsertOne(ctx, bson.M{"data": "test"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name      string
			statement string
		}{
			{"dot access", "db.users.find()"},
			{"bracket double quote", `db["my-collection"].find()`},
			{"bracket single quote", `db['my-collection'].find()`},
			{"getCollection", `db.getCollection("my-collection").find()`},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
			})
		}
	})
}
