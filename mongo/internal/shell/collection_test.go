package shell_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/bytebase/omni/mongo/internal/shell"
)

// valueToJSON converts a result value to a JSON string for assertion.
func valueToJSON(v any) string {
	bytes, err := bson.MarshalExtJSONIndent(v, false, false, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(bytes)
}

// valuesToStrings converts result values to JSON strings.
func valuesToStrings(values []any) []string {
	result := make([]string, len(values))
	for i, v := range values {
		result[i] = valueToJSON(v)
	}
	return result
}

func TestFindEmptyCollection(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_empty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		result, err := gc.Execute(ctx, dbName, "db.users.find()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 0, len(result.Value))
		require.Empty(t, result.Value)
	})
}

func TestFindWithDocuments(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_docs_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Insert test documents
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30},
			bson.M{"name": "bob", "age": 25},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)
		result, err := gc.Execute(ctx, dbName, "db.users.find()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, len(result.Value))
		require.Len(t, result.Value, 2)

		// Verify JSON format
		rows := valuesToStrings(result.Value)
		for _, row := range rows {
			require.Contains(t, row, "name")
			require.Contains(t, row, "age")
			require.Contains(t, row, "_id")
		}
	})
}

func TestFindWithEmptyFilter(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_empty_filter_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("items")
		_, err := collection.InsertOne(ctx, bson.M{"item": "test"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)
		result, err := gc.Execute(ctx, dbName, "db.items.find({})")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestFindOneEmptyCollection(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_empty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		result, err := gc.Execute(ctx, dbName, "db.users.findOne()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 0, len(result.Value))
		require.Empty(t, result.Value)
	})
}

func TestFindOneWithDocuments(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_docs_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30},
			bson.M{"name": "bob", "age": 25},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)
		result, err := gc.Execute(ctx, dbName, "db.users.findOne()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))
		require.Len(t, result.Value, 1)
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, "name")
		require.Contains(t, row, "age")
		require.Contains(t, row, "_id")
	})
}

func TestFindOneWithFilter(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_filter_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30},
			bson.M{"name": "bob", "age": 25},
			bson.M{"name": "carol", "age": 35},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name        string
			statement   string
			expectMatch bool
			checkResult func(t *testing.T, row string)
		}{
			{
				name:        "filter by string",
				statement:   `db.users.findOne({ name: "bob" })`,
				expectMatch: true,
				checkResult: func(t *testing.T, row string) {
					require.Contains(t, row, `"bob"`)
					require.Contains(t, row, `"age": 25`)
				},
			},
			{
				name:        "filter by number",
				statement:   `db.users.findOne({ age: 35 })`,
				expectMatch: true,
				checkResult: func(t *testing.T, row string) {
					require.Contains(t, row, `"carol"`)
				},
			},
			{
				name:        "filter with no match",
				statement:   `db.users.findOne({ name: "nobody" })`,
				expectMatch: false,
			},
			{
				name:        "filter with $gt operator",
				statement:   `db.users.findOne({ age: { $gt: 30 } })`,
				expectMatch: true,
				checkResult: func(t *testing.T, row string) {
					require.Contains(t, row, `"carol"`)
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
				if tc.expectMatch {
					require.Equal(t, 1, len(result.Value))
					if tc.checkResult != nil {
						tc.checkResult(t, valueToJSON(result.Value[0]))
					}
				} else {
					require.Equal(t, 0, len(result.Value))
				}
			})
		}
	})
}

func TestFindOneWithOptions(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_options_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("items")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "apple", "price": 1},
			bson.M{"name": "banana", "price": 2},
			bson.M{"name": "carrot", "price": 3},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name        string
			statement   string
			checkResult func(t *testing.T, row string)
		}{
			{
				name:      "sort ascending - returns first",
				statement: `db.items.findOne().sort({ price: 1 })`,
				checkResult: func(t *testing.T, row string) {
					require.Contains(t, row, `"apple"`)
				},
			},
			{
				name:      "sort descending - returns first",
				statement: `db.items.findOne().sort({ price: -1 })`,
				checkResult: func(t *testing.T, row string) {
					require.Contains(t, row, `"carrot"`)
				},
			},
			{
				name:      "skip",
				statement: `db.items.findOne().sort({ price: 1 }).skip(1)`,
				checkResult: func(t *testing.T, row string) {
					require.Contains(t, row, `"banana"`)
				},
			},
			{
				name:      "projection include",
				statement: `db.items.findOne().projection({ name: 1, _id: 0 })`,
				checkResult: func(t *testing.T, row string) {
					require.Contains(t, row, `"name"`)
					require.NotContains(t, row, `"_id"`)
					require.NotContains(t, row, `"price"`)
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, 1, len(result.Value))
				tc.checkResult(t, valueToJSON(result.Value[0]))
			})
		}
	})
}

func TestFindWithFilter(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_filter_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30, "active": true},
			bson.M{"name": "bob", "age": 25, "active": false},
			bson.M{"name": "carol", "age": 35, "active": true},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name          string
			statement     string
			expectedCount int
			checkResult   func(t *testing.T, rows []string)
		}{
			{
				name:          "filter by string",
				statement:     `db.users.find({ name: "alice" })`,
				expectedCount: 1,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"alice"`)
				},
			},
			{
				name:          "filter by number",
				statement:     `db.users.find({ age: 25 })`,
				expectedCount: 1,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"bob"`)
				},
			},
			{
				name:          "filter by boolean",
				statement:     `db.users.find({ active: true })`,
				expectedCount: 2,
			},
			{
				name:          "filter with $gt operator",
				statement:     `db.users.find({ age: { $gt: 28 } })`,
				expectedCount: 2,
			},
			{
				name:          "filter with $lte operator",
				statement:     `db.users.find({ age: { $lte: 25 } })`,
				expectedCount: 1,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"bob"`)
				},
			},
			{
				name:          "filter with multiple conditions",
				statement:     `db.users.find({ active: true, age: { $gte: 30 } })`,
				expectedCount: 2,
			},
			{
				name:          "filter with $in operator",
				statement:     `db.users.find({ name: { $in: ["alice", "bob"] } })`,
				expectedCount: 2,
			},
			{
				name:          "filter with no matches",
				statement:     `db.users.find({ name: "nobody" })`,
				expectedCount: 0,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.expectedCount, len(result.Value))
				if tc.checkResult != nil && len(result.Value) > 0 {
					tc.checkResult(t, valuesToStrings(result.Value))
				}
			})
		}
	})
}

func TestFindWithCursorModifications(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_cursor_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("items")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "apple", "price": 1, "category": "fruit"},
			bson.M{"name": "banana", "price": 2, "category": "fruit"},
			bson.M{"name": "carrot", "price": 3, "category": "vegetable"},
			bson.M{"name": "date", "price": 4, "category": "fruit"},
			bson.M{"name": "eggplant", "price": 5, "category": "vegetable"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name          string
			statement     string
			expectedCount int
			checkResult   func(t *testing.T, rows []string)
		}{
			{
				name:          "sort ascending",
				statement:     `db.items.find().sort({ price: 1 })`,
				expectedCount: 5,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"apple"`)
					require.Contains(t, rows[4], `"eggplant"`)
				},
			},
			{
				name:          "sort descending",
				statement:     `db.items.find().sort({ price: -1 })`,
				expectedCount: 5,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"eggplant"`)
					require.Contains(t, rows[4], `"apple"`)
				},
			},
			{
				name:          "limit",
				statement:     `db.items.find().limit(2)`,
				expectedCount: 2,
			},
			{
				name:          "skip",
				statement:     `db.items.find().sort({ price: 1 }).skip(2)`,
				expectedCount: 3,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"carrot"`)
				},
			},
			{
				name:          "sort and limit",
				statement:     `db.items.find().sort({ price: -1 }).limit(3)`,
				expectedCount: 3,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"eggplant"`)
					require.Contains(t, rows[2], `"carrot"`)
				},
			},
			{
				name:          "skip and limit",
				statement:     `db.items.find().sort({ price: 1 }).skip(1).limit(2)`,
				expectedCount: 2,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"banana"`)
					require.Contains(t, rows[1], `"carrot"`)
				},
			},
			{
				name:          "projection include",
				statement:     `db.items.find().projection({ name: 1 })`,
				expectedCount: 5,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"name"`)
					require.Contains(t, rows[0], `"_id"`)
					require.NotContains(t, rows[0], `"price"`)
					require.NotContains(t, rows[0], `"category"`)
				},
			},
			{
				name:          "projection exclude",
				statement:     `db.items.find().projection({ _id: 0, category: 0 })`,
				expectedCount: 5,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"name"`)
					require.Contains(t, rows[0], `"price"`)
					require.NotContains(t, rows[0], `"_id"`)
					require.NotContains(t, rows[0], `"category"`)
				},
			},
			{
				name:          "filter with sort and limit",
				statement:     `db.items.find({ category: "fruit" }).sort({ price: -1 }).limit(2)`,
				expectedCount: 2,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"date"`)
					require.Contains(t, rows[1], `"banana"`)
				},
			},
			{
				name:          "all modifiers combined",
				statement:     `db.items.find({ category: "fruit" }).sort({ price: 1 }).skip(1).limit(2).projection({ name: 1, price: 1, _id: 0 })`,
				expectedCount: 2,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"banana"`)
					require.Contains(t, rows[1], `"date"`)
					require.NotContains(t, rows[0], `"_id"`)
					require.NotContains(t, rows[0], `"category"`)
				},
			},
			{
				name:          "method chain order: limit before sort",
				statement:     `db.items.find().limit(3).sort({ price: -1 })`,
				expectedCount: 3,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"eggplant"`)
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.expectedCount, len(result.Value))
				if tc.checkResult != nil && len(result.Value) > 0 {
					tc.checkResult(t, valuesToStrings(result.Value))
				}
			})
		}
	})
}

func TestFindWithProjectionArg(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_proj_arg_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Insert test data
		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30, "city": "NYC"},
			bson.M{"name": "Bob", "age": 25, "city": "LA"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// find with projection as 2nd argument
		result, err := gc.Execute(ctx, dbName, `db.users.find({}, { name: 1, _id: 0 })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))

		// Verify only 'name' field is returned
		rows := valuesToStrings(result.Value)
		for _, row := range rows {
			require.Contains(t, row, "name")
			require.NotContains(t, row, "age")
			require.NotContains(t, row, "city")
		}
	})
}

func TestFindWithHintOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_hint_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
			bson.M{"name": "Bob", "age": 25},
		})
		require.NoError(t, err)

		// Create index
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "name", Value: 1}},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// find with hint option (index name)
		result, err := gc.Execute(ctx, dbName, `db.users.find({}, {}, { hint: "name_1" })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestFindWithMaxMinOptions(t *testing.T) {
	runOnMongoDBOnly(t, func(t *testing.T, db testDB) {
		// DocumentDB doesn't support min/max options.
		dbName := fmt.Sprintf("testdb_find_maxmin_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("items")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"price": 10},
			bson.M{"price": 20},
			bson.M{"price": 30},
			bson.M{"price": 40},
			bson.M{"price": 50},
		})
		require.NoError(t, err)

		// Create index on price field (required for min/max)
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "price", Value: 1}},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// find with min and max options (requires hint)
		result, err := gc.Execute(ctx, dbName, `db.items.find({}, {}, { hint: { price: 1 }, min: { price: 20 }, max: { price: 40 } })`)
		require.NoError(t, err)
		// Should return items with price 20 and 30 (max is exclusive)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestFindWithMaxTimeMSOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_find_maxtime_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice"},
			bson.M{"name": "Bob"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// find with maxTimeMS option
		result, err := gc.Execute(ctx, dbName, `db.users.find({}, {}, { maxTimeMS: 5000 })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestFindOneWithProjectionAndOptions(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_proj_opts_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30, "city": "NYC"},
			bson.M{"name": "Bob", "age": 25, "city": "LA"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// findOne with projection as 2nd argument
		result, err := gc.Execute(ctx, dbName, `db.users.findOne({}, { name: 1, _id: 0 })`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, "name")
		require.NotContains(t, row, "age")
	})
}

func TestFindOneWithHintOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_hint_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
			bson.M{"name": "Bob", "age": 25},
		})
		require.NoError(t, err)

		// Create index
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "name", Value: 1}},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// findOne with hint option (index name)
		result, err := gc.Execute(ctx, dbName, `db.users.findOne({}, {}, { hint: "name_1" })`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestFindOneWithMaxTimeMSOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_maxtime_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice"},
			bson.M{"name": "Bob"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// findOne with maxTimeMS option
		result, err := gc.Execute(ctx, dbName, `db.users.findOne({}, {}, { maxTimeMS: 5000 })`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestAggregateBasic(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_basic_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("items")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "apple", "price": 1, "category": "fruit"},
			bson.M{"name": "banana", "price": 2, "category": "fruit"},
			bson.M{"name": "carrot", "price": 3, "category": "vegetable"},
			bson.M{"name": "date", "price": 4, "category": "fruit"},
			bson.M{"name": "eggplant", "price": 5, "category": "vegetable"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name          string
			statement     string
			expectedCount int
			checkResult   func(t *testing.T, rows []string)
		}{
			{
				name:          "empty pipeline",
				statement:     `db.items.aggregate([])`,
				expectedCount: 5,
			},
			{
				name:          "empty pipeline no args",
				statement:     `db.items.aggregate()`,
				expectedCount: 5,
			},
			{
				name:          "$match stage",
				statement:     `db.items.aggregate([{ $match: { category: "fruit" } }])`,
				expectedCount: 3,
			},
			{
				name:          "$sort ascending",
				statement:     `db.items.aggregate([{ $sort: { price: 1 } }])`,
				expectedCount: 5,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"apple"`)
					require.Contains(t, rows[4], `"eggplant"`)
				},
			},
			{
				name:          "$sort descending",
				statement:     `db.items.aggregate([{ $sort: { price: -1 } }])`,
				expectedCount: 5,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"eggplant"`)
					require.Contains(t, rows[4], `"apple"`)
				},
			},
			{
				name:          "$limit stage",
				statement:     `db.items.aggregate([{ $limit: 2 }])`,
				expectedCount: 2,
			},
			{
				name:          "$skip stage",
				statement:     `db.items.aggregate([{ $sort: { price: 1 } }, { $skip: 3 }])`,
				expectedCount: 2,
			},
			{
				name:          "$project include",
				statement:     `db.items.aggregate([{ $project: { name: 1, _id: 0 } }])`,
				expectedCount: 5,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"name"`)
					require.NotContains(t, rows[0], `"_id"`)
					require.NotContains(t, rows[0], `"price"`)
				},
			},
			{
				name:          "$count stage",
				statement:     `db.items.aggregate([{ $count: "total" }])`,
				expectedCount: 1,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"total": 5`)
				},
			},
			{
				name:          "multi-stage: match and sort",
				statement:     `db.items.aggregate([{ $match: { category: "fruit" } }, { $sort: { price: -1 } }])`,
				expectedCount: 3,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"date"`)
				},
			},
			{
				name:          "multi-stage: match, sort, limit",
				statement:     `db.items.aggregate([{ $match: { category: "fruit" } }, { $sort: { price: 1 } }, { $limit: 2 }])`,
				expectedCount: 2,
				checkResult: func(t *testing.T, rows []string) {
					require.Contains(t, rows[0], `"apple"`)
					require.Contains(t, rows[1], `"banana"`)
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.expectedCount, len(result.Value))
				if tc.checkResult != nil && len(result.Value) > 0 {
					tc.checkResult(t, valuesToStrings(result.Value))
				}
			})
		}
	})
}

func TestAggregateGroup(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_group_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("sales")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"item": "apple", "quantity": 10, "price": 1.5},
			bson.M{"item": "banana", "quantity": 5, "price": 2.0},
			bson.M{"item": "apple", "quantity": 8, "price": 1.5},
			bson.M{"item": "banana", "quantity": 3, "price": 2.0},
			bson.M{"item": "carrot", "quantity": 15, "price": 0.5},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name          string
			statement     string
			expectedCount int
			checkResult   func(t *testing.T, rows []string)
		}{
			{
				name:          "$group by field",
				statement:     `db.sales.aggregate([{ $group: { _id: "$item" } }, { $sort: { _id: 1 } }])`,
				expectedCount: 3,
			},
			{
				name:          "$group with $sum",
				statement:     `db.sales.aggregate([{ $group: { _id: "$item", totalQuantity: { $sum: "$quantity" } } }, { $sort: { _id: 1 } }])`,
				expectedCount: 3,
			},
			{
				name:          "$group with $avg",
				statement:     `db.sales.aggregate([{ $group: { _id: "$item", avgQuantity: { $avg: "$quantity" } } }, { $sort: { _id: 1 } }])`,
				expectedCount: 3,
			},
			{
				name: "$group with multiple accumulators",
				statement: `db.sales.aggregate([
				{ $group: {
					_id: "$item",
					totalQuantity: { $sum: "$quantity" },
					avgQuantity: { $avg: "$quantity" },
					count: { $sum: 1 }
				}},
				{ $sort: { _id: 1 } }
			])`,
				expectedCount: 3,
			},
			{
				name: "$group then $sort",
				statement: `db.sales.aggregate([
				{ $group: { _id: "$item", total: { $sum: "$quantity" } } },
				{ $sort: { total: -1 } }
			])`,
				expectedCount: 3,
				checkResult: func(t *testing.T, rows []string) {
					// apple has 18 total, should be first
					require.Contains(t, rows[0], `"apple"`)
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				result, err := gc.Execute(ctx, dbName, tc.statement)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.expectedCount, len(result.Value))
				if tc.checkResult != nil && len(result.Value) > 0 {
					tc.checkResult(t, valuesToStrings(result.Value))
				}
			})
		}
	})
}

func TestAggregateCollectionAccess(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_coll_access_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("my-items")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "test1"},
			bson.M{"name": "test2"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		tests := []struct {
			name      string
			statement string
		}{
			{"dot notation", `db.users.aggregate([])`},
			{"bracket notation", `db["my-items"].aggregate([{ $limit: 1 }])`},
			{"getCollection", `db.getCollection("my-items").aggregate([{ $limit: 1 }])`},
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

// TestAggregateFilteredSubset tests the "Filtered Subset" example from MongoDB docs
// https://www.mongodb.com/docs/manual/tutorial/aggregation-examples/filtered-subset/
func TestAggregateFilteredSubset(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_filtered_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("persons")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{
				"person_id":   "6392529400",
				"firstname":   "Elise",
				"lastname":    "Smith",
				"dateofbirth": time.Date(1972, 1, 13, 9, 32, 7, 0, time.UTC),
				"vocation":    "ENGINEER",
				"address":     bson.M{"number": 5625, "street": "Tipa Circle", "city": "Wojzinmoj"},
			},
			bson.M{
				"person_id":   "1723338115",
				"firstname":   "Olive",
				"lastname":    "Ranieri",
				"dateofbirth": time.Date(1985, 5, 12, 23, 14, 30, 0, time.UTC),
				"gender":      "FEMALE",
				"vocation":    "ENGINEER",
				"address":     bson.M{"number": 9303, "street": "Mele Circle", "city": "Tobihbo"},
			},
			bson.M{
				"person_id":   "8732762874",
				"firstname":   "Toni",
				"lastname":    "Jones",
				"dateofbirth": time.Date(1991, 11, 23, 16, 53, 56, 0, time.UTC),
				"vocation":    "POLITICIAN",
				"address":     bson.M{"number": 1, "street": "High Street", "city": "Upper Abbeywoodington"},
			},
			bson.M{
				"person_id":   "7363629563",
				"firstname":   "Bert",
				"lastname":    "Gooding",
				"dateofbirth": time.Date(1941, 4, 7, 22, 11, 52, 0, time.UTC),
				"vocation":    "FLORIST",
				"address":     bson.M{"number": 13, "street": "Upper Bold Road", "city": "Redringtonville"},
			},
			bson.M{
				"person_id":   "1029648329",
				"firstname":   "Sophie",
				"lastname":    "Celements",
				"dateofbirth": time.Date(1959, 7, 6, 17, 35, 45, 0, time.UTC),
				"vocation":    "ENGINEER",
				"address":     bson.M{"number": 5, "street": "Innings Close", "city": "Basilbridge"},
			},
			bson.M{
				"person_id":   "7363626383",
				"firstname":   "Carl",
				"lastname":    "Simmons",
				"dateofbirth": time.Date(1998, 12, 26, 13, 13, 55, 0, time.UTC),
				"vocation":    "ENGINEER",
				"address":     bson.M{"number": 187, "street": "Hillside Road", "city": "Kenningford"},
			},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Find 3 youngest engineers
		statement := `db.persons.aggregate([
		{ $match: { vocation: "ENGINEER" } },
		{ $sort: { dateofbirth: -1 } },
		{ $limit: 3 },
		{ $unset: ["_id", "vocation", "address"] }
	])`

		result, err := gc.Execute(ctx, dbName, statement)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 3, len(result.Value))

		rows := valuesToStrings(result.Value)
		// Carl (1998) should be first (youngest)
		require.Contains(t, rows[0], `"Carl"`)
		// Olive (1985) should be second
		require.Contains(t, rows[1], `"Olive"`)
		// Elise (1972) should be third
		require.Contains(t, rows[2], `"Elise"`)

		// Verify _id, vocation, and address are excluded
		require.NotContains(t, rows[0], `"_id"`)
		require.NotContains(t, rows[0], `"vocation"`)
		require.NotContains(t, rows[0], `"address"`)
	})
}

// TestAggregateGroupAndTotal tests the "Group and Total" example from MongoDB docs
// https://www.mongodb.com/docs/manual/tutorial/aggregation-examples/group-and-total/
func TestAggregateGroupAndTotal(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_group_total_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("orders")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{
				"customer_id": "elise_smith@myemail.com",
				"orderdate":   time.Date(2020, 5, 30, 8, 35, 52, 0, time.UTC),
				"value":       231.43,
			},
			bson.M{
				"customer_id": "elise_smith@myemail.com",
				"orderdate":   time.Date(2020, 1, 13, 9, 32, 7, 0, time.UTC),
				"value":       99.99,
			},
			bson.M{
				"customer_id": "oranieri@warmmail.com",
				"orderdate":   time.Date(2020, 1, 1, 8, 25, 37, 0, time.UTC),
				"value":       63.13,
			},
			bson.M{
				"customer_id": "tj@wheresmyemail.com",
				"orderdate":   time.Date(2019, 5, 28, 19, 13, 32, 0, time.UTC),
				"value":       2.01,
			},
			bson.M{
				"customer_id": "tj@wheresmyemail.com",
				"orderdate":   time.Date(2020, 11, 23, 22, 56, 53, 0, time.UTC),
				"value":       187.99,
			},
			bson.M{
				"customer_id": "tj@wheresmyemail.com",
				"orderdate":   time.Date(2020, 8, 18, 23, 4, 48, 0, time.UTC),
				"value":       4.59,
			},
			bson.M{
				"customer_id": "elise_smith@myemail.com",
				"orderdate":   time.Date(2020, 12, 26, 8, 55, 46, 0, time.UTC),
				"value":       48.50,
			},
			bson.M{
				"customer_id": "tj@wheresmyemail.com",
				"orderdate":   time.Date(2021, 2, 28, 7, 49, 32, 0, time.UTC),
				"value":       1024.89,
			},
			bson.M{
				"customer_id": "elise_smith@myemail.com",
				"orderdate":   time.Date(2020, 10, 3, 13, 49, 44, 0, time.UTC),
				"value":       102.24,
			},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Group orders by customer for year 2020
		statement := `db.orders.aggregate([
		{ $match: {
			orderdate: {
				$gte: ISODate("2020-01-01T00:00:00Z"),
				$lt: ISODate("2021-01-01T00:00:00Z")
			}
		}},
		{ $sort: { orderdate: 1 } },
		{ $group: {
			_id: "$customer_id",
			first_purchase_date: { $first: "$orderdate" },
			total_value: { $sum: "$value" },
			total_orders: { $sum: 1 }
		}},
		{ $sort: { first_purchase_date: 1 } },
		{ $set: { customer_id: "$_id" } },
		{ $unset: ["_id"] }
	])`

		result, err := gc.Execute(ctx, dbName, statement)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 3, len(result.Value))

		rows := valuesToStrings(result.Value)
		// oranieri should be first (earliest order in 2020: Jan 1)
		require.Contains(t, rows[0], `"oranieri@warmmail.com"`)

		// Verify structure
		require.Contains(t, rows[0], `"customer_id"`)
		require.Contains(t, rows[0], `"total_value"`)
		require.Contains(t, rows[0], `"total_orders"`)
		require.NotContains(t, rows[0], `"_id"`)
	})
}

// TestAggregateUnwindArrays tests the "Unpack Arrays" example from MongoDB docs
// https://www.mongodb.com/docs/manual/tutorial/aggregation-examples/unpack-arrays/
func TestAggregateUnwindArrays(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_unwind_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		collection := db.Client.Database(dbName).Collection("orders")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{
				"order_id": 6363763262239,
				"products": []bson.M{
					{"prod_id": "abc12345", "name": "Asus Laptop", "price": 431.43},
					{"prod_id": "def45678", "name": "Karcher Hose Set", "price": 22.13},
				},
			},
			bson.M{
				"order_id": 1197372932325,
				"products": []bson.M{
					{"prod_id": "abc12345", "name": "Asus Laptop", "price": 429.99},
				},
			},
			bson.M{
				"order_id": 9812343774839,
				"products": []bson.M{
					{"prod_id": "pqr88223", "name": "Morphy Richards Food Mixer", "price": 431.43},
					{"prod_id": "def45678", "name": "Karcher Hose Set", "price": 21.78},
				},
			},
			bson.M{
				"order_id": 4433997244387,
				"products": []bson.M{
					{"prod_id": "def45678", "name": "Karcher Hose Set", "price": 23.43},
					{"prod_id": "jkl77336", "name": "Picky Pencil Sharpener", "price": 0.67},
					{"prod_id": "xyz11228", "name": "Russell Hobbs Chrome Kettle", "price": 15.76},
				},
			},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Unpack products, filter by price > 15, group by product
		statement := `db.orders.aggregate([
		{ $unwind: { path: "$products" } },
		{ $match: { "products.price": { $gt: 15 } } },
		{ $group: {
			_id: "$products.prod_id",
			product: { $first: "$products.name" },
			total_value: { $sum: "$products.price" },
			quantity: { $sum: 1 }
		}},
		{ $set: { product_id: "$_id" } },
		{ $unset: ["_id"] },
		{ $sort: { product_id: 1 } }
	])`

		result, err := gc.Execute(ctx, dbName, statement)
		require.NoError(t, err)
		require.NotNil(t, result)
		// Should have: abc12345 (2x), def45678 (3x but all > 15), pqr88223 (1x), xyz11228 (1x)
		require.Equal(t, 4, len(result.Value))

		rows := valuesToStrings(result.Value)
		// Verify structure
		require.Contains(t, rows[0], `"product_id"`)
		require.Contains(t, rows[0], `"product"`)
		require.Contains(t, rows[0], `"total_value"`)
		require.Contains(t, rows[0], `"quantity"`)
	})
}

// TestAggregateOneToOneJoin tests the "One-to-One Join" example from MongoDB docs
// https://www.mongodb.com/docs/manual/tutorial/aggregation-examples/one-to-one-join/
func TestAggregateOneToOneJoin(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_join_1to1_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create products collection
		productsCollection := db.Client.Database(dbName).Collection("products")
		_, err := productsCollection.InsertMany(ctx, []any{
			bson.M{
				"id":          "a1b2c3d4",
				"name":        "Asus Laptop",
				"category":    "ELECTRONICS",
				"description": "Good value laptop for students",
			},
			bson.M{
				"id":          "z9y8x7w6",
				"name":        "The Day Of The Triffids",
				"category":    "BOOKS",
				"description": "Classic post-apocalyptic novel",
			},
			bson.M{
				"id":          "ff11gg22hh33",
				"name":        "Morphy Richards Food Mixer",
				"category":    "KITCHENWARE",
				"description": "Luxury mixer turning good cakes into great",
			},
			bson.M{
				"id":          "pqr678st",
				"name":        "Karcher Hose Set",
				"category":    "GARDEN",
				"description": "Hose + nozzles + winder for tidy storage",
			},
		})
		require.NoError(t, err)

		// Create orders collection
		ordersCollection := db.Client.Database(dbName).Collection("orders")
		_, err = ordersCollection.InsertMany(ctx, []any{
			bson.M{
				"customer_id": "elise_smith@myemail.com",
				"orderdate":   time.Date(2020, 5, 30, 8, 35, 52, 0, time.UTC),
				"product_id":  "a1b2c3d4",
				"value":       431.43,
			},
			bson.M{
				"customer_id": "tj@wheresmyemail.com",
				"orderdate":   time.Date(2019, 5, 28, 19, 13, 32, 0, time.UTC),
				"product_id":  "z9y8x7w6",
				"value":       5.01,
			},
			bson.M{
				"customer_id": "oranieri@warmmail.com",
				"orderdate":   time.Date(2020, 1, 1, 8, 25, 37, 0, time.UTC),
				"product_id":  "ff11gg22hh33",
				"value":       63.13,
			},
			bson.M{
				"customer_id": "jjones@tepidmail.com",
				"orderdate":   time.Date(2020, 12, 26, 8, 55, 46, 0, time.UTC),
				"product_id":  "a1b2c3d4",
				"value":       429.65,
			},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Join orders to products
		statement := `db.orders.aggregate([
		{ $match: {
			orderdate: {
				$gte: ISODate("2020-01-01T00:00:00Z"),
				$lt: ISODate("2021-01-01T00:00:00Z")
			}
		}},
		{ $lookup: {
			from: "products",
			localField: "product_id",
			foreignField: "id",
			as: "product_mapping"
		}},
		{ $set: { product_mapping: { $first: "$product_mapping" } } },
		{ $set: {
			product_name: "$product_mapping.name",
			product_category: "$product_mapping.category"
		}},
		{ $unset: ["_id", "product_id", "product_mapping"] }
	])`

		result, err := gc.Execute(ctx, dbName, statement)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 3, len(result.Value)) // Only 2020 orders: elise, oranieri, jjones

		rows := valuesToStrings(result.Value)
		// Verify joined fields exist
		require.Contains(t, rows[0], `"product_name"`)
		require.Contains(t, rows[0], `"product_category"`)
		require.NotContains(t, rows[0], `"_id"`)
		require.NotContains(t, rows[0], `"product_mapping"`)
	})
}

// TestAggregateMultiFieldJoin tests the "Multi-Field Join" example from MongoDB docs
// https://www.mongodb.com/docs/manual/tutorial/aggregation-examples/multi-field-join/
func TestAggregateMultiFieldJoin(t *testing.T) {
	runOnMongoDBOnly(t, func(t *testing.T, db testDB) {
		// DocumentDB doesn't support $lookup with let/pipeline.
		dbName := fmt.Sprintf("testdb_agg_join_multi_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create products collection
		productsCollection := db.Client.Database(dbName).Collection("products")
		_, err := productsCollection.InsertMany(ctx, []any{
			bson.M{
				"name":        "Asus Laptop",
				"variation":   "Ultra HD",
				"category":    "ELECTRONICS",
				"description": "Great for watching movies",
			},
			bson.M{
				"name":        "Asus Laptop",
				"variation":   "Normal Display",
				"category":    "ELECTRONICS",
				"description": "Good value laptop for students",
			},
			bson.M{
				"name":        "The Day Of The Triffids",
				"variation":   "1st Edition",
				"category":    "BOOKS",
				"description": "Classic post-apocalyptic novel",
			},
			bson.M{
				"name":        "The Day Of The Triffids",
				"variation":   "2nd Edition",
				"category":    "BOOKS",
				"description": "Classic post-apocalyptic novel",
			},
			bson.M{
				"name":        "Morphy Richards Food Mixer",
				"variation":   "Deluxe",
				"category":    "KITCHENWARE",
				"description": "Luxury mixer turning good cakes into great",
			},
			bson.M{
				"name":        "Karcher Hose Set",
				"variation":   "Full Monty",
				"category":    "GARDEN",
				"description": "Hose + nozzles + winder for tidy storage",
			},
		})
		require.NoError(t, err)

		// Create orders collection
		ordersCollection := db.Client.Database(dbName).Collection("orders")
		_, err = ordersCollection.InsertMany(ctx, []any{
			bson.M{
				"customer_id":       "elise_smith@myemail.com",
				"orderdate":         time.Date(2020, 5, 30, 8, 35, 52, 0, time.UTC),
				"product_name":      "Asus Laptop",
				"product_variation": "Normal Display",
				"value":             431.43,
			},
			bson.M{
				"customer_id":       "tj@wheresmyemail.com",
				"orderdate":         time.Date(2019, 5, 28, 19, 13, 32, 0, time.UTC),
				"product_name":      "The Day Of The Triffids",
				"product_variation": "2nd Edition",
				"value":             5.01,
			},
			bson.M{
				"customer_id":       "oranieri@warmmail.com",
				"orderdate":         time.Date(2020, 1, 1, 8, 25, 37, 0, time.UTC),
				"product_name":      "Morphy Richards Food Mixer",
				"product_variation": "Deluxe",
				"value":             63.13,
			},
			bson.M{
				"customer_id":       "jjones@tepidmail.com",
				"orderdate":         time.Date(2020, 12, 26, 8, 55, 46, 0, time.UTC),
				"product_name":      "Asus Laptop",
				"product_variation": "Normal Display",
				"value":             429.65,
			},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Multi-field join using $lookup with let and pipeline
		statement := `db.products.aggregate([
		{ $lookup: {
			from: "orders",
			let: { prdname: "$name", prdvartn: "$variation" },
			pipeline: [
				{ $match: {
					$expr: {
						$and: [
							{ $eq: ["$product_name", "$$prdname"] },
							{ $eq: ["$product_variation", "$$prdvartn"] }
						]
					}
				}},
				{ $match: {
					orderdate: {
						$gte: ISODate("2020-01-01T00:00:00Z"),
						$lt: ISODate("2021-01-01T00:00:00Z")
					}
				}},
				{ $unset: ["_id", "product_name", "product_variation"] }
			],
			as: "orders"
		}},
		{ $match: { orders: { $ne: [] } } },
		{ $unset: ["_id"] }
	])`

		result, err := gc.Execute(ctx, dbName, statement)
		require.NoError(t, err)
		require.NotNil(t, result)
		// Should have: Asus Laptop Normal Display (2 orders), Morphy Richards (1 order)
		require.Equal(t, 2, len(result.Value))

		rows := valuesToStrings(result.Value)
		// Verify structure
		require.Contains(t, rows[0], `"orders"`)
		require.Contains(t, rows[0], `"name"`)
		require.Contains(t, rows[0], `"variation"`)
		require.NotContains(t, rows[0], `"_id"`)
	})
}

func TestAggregateWithOptions(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_options_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
			bson.M{"name": "Bob", "age": 25},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// aggregate with maxTimeMS option
		result, err := gc.Execute(ctx, dbName, `db.users.aggregate([{ $match: { age: { $gt: 20 } } }], { maxTimeMS: 5000 })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestAggregateWithHintOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_hint_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
			bson.M{"name": "Bob", "age": 25},
		})
		require.NoError(t, err)

		// Create index on age field
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "age", Value: 1}},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// aggregate with hint option (index name)
		result, err := gc.Execute(ctx, dbName, `db.users.aggregate([{ $match: { age: { $gt: 20 } } }], { hint: "age_1" })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))

		// aggregate with hint option (index spec)
		result, err = gc.Execute(ctx, dbName, `db.users.aggregate([{ $match: { age: { $gt: 20 } } }], { hint: { age: 1 } })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestAggregateTooManyArguments(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_too_many_args_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		_, err := gc.Execute(ctx, dbName, `db.users.aggregate([], {}, "extra")`)
		require.Error(t, err)
		require.Contains(t, err.Error(), "aggregate() takes at most 2 arguments")
	})
}

func TestGetIndexes(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_get_indexes_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with a document (this creates the default _id index)
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertOne(ctx, bson.M{"name": "alice", "email": "alice@example.com"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test getIndexes - should return at least the _id index
		result, err := gc.Execute(ctx, dbName, "db.users.getIndexes()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.GreaterOrEqual(t, len(result.Value), 1)

		// Verify the _id index exists
		found := false
		rows := valuesToStrings(result.Value)
		for _, row := range rows {
			if strings.Contains(row, `"name": "_id_"`) {
				found = true
				break
			}
		}
		require.True(t, found, "expected _id_ index")
	})
}

func TestGetIndexesWithCustomIndex(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_indexes_custom_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection and add a custom index
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertOne(ctx, bson.M{"name": "alice", "email": "alice@example.com"})
		require.NoError(t, err)

		// Create an index on the email field
		_, err = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "email", Value: 1}},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, "db.users.getIndexes()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, len(result.Value)) // _id index + email index

		// Verify both indexes exist
		hasIdIndex := false
		hasEmailIndex := false
		rows := valuesToStrings(result.Value)
		for _, row := range rows {
			if strings.Contains(row, `"name": "_id_"`) {
				hasIdIndex = true
			}
			if strings.Contains(row, `"email"`) {
				hasEmailIndex = true
			}
		}
		require.True(t, hasIdIndex, "expected _id_ index")
		require.True(t, hasEmailIndex, "expected email index")
	})
}

func TestGetIndexesBracketNotation(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_indexes_bracket_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with hyphenated name
		collection := db.Client.Database(dbName).Collection("user-logs")
		_, err := collection.InsertOne(ctx, bson.M{"message": "test"})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test with bracket notation
		result, err := gc.Execute(ctx, dbName, `db["user-logs"].getIndexes()`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.GreaterOrEqual(t, len(result.Value), 1)

		// Verify the _id index exists
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, `"name": "_id_"`)
	})
}

func TestCountDocuments(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30},
			bson.M{"name": "bob", "age": 25},
			bson.M{"name": "charlie", "age": 35},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test countDocuments without filter
		result, err := gc.Execute(ctx, dbName, "db.users.countDocuments()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(3), count)
	})
}

func TestCountDocumentsWithFilter(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_filter_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30, "status": "active"},
			bson.M{"name": "bob", "age": 25, "status": "inactive"},
			bson.M{"name": "charlie", "age": 35, "status": "active"},
			bson.M{"name": "diana", "age": 28, "status": "active"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test countDocuments with filter
		result, err := gc.Execute(ctx, dbName, `db.users.countDocuments({ status: "active" })`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(3), count)

		// Test with comparison operator
		result, err = gc.Execute(ctx, dbName, `db.users.countDocuments({ age: { $gte: 30 } })`)
		require.NoError(t, err)
		count, ok = result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)
	})
}

func TestCountDocumentsEmptyCollection(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_empty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		// Test countDocuments on empty/non-existent collection
		result, err := gc.Execute(ctx, dbName, "db.users.countDocuments()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(0), count)
	})
}

func TestCountDocumentsWithEmptyFilter(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_empty_filter_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("items")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"item": "a"},
			bson.M{"item": "b"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test countDocuments with empty filter {}
		result, err := gc.Execute(ctx, dbName, "db.items.countDocuments({})")
		require.NoError(t, err)
		require.NotNil(t, result)
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)
	})
}

func TestCountDocumentsWithOptions(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_options_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30},
			bson.M{"name": "bob", "age": 25},
			bson.M{"name": "charlie", "age": 35},
			bson.M{"name": "diana", "age": 28},
			bson.M{"name": "eve", "age": 32},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test with limit option
		result, err := gc.Execute(ctx, dbName, `db.users.countDocuments({}, { limit: 3 })`)
		require.NoError(t, err)
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(3), count)

		// Test with skip option
		result, err = gc.Execute(ctx, dbName, `db.users.countDocuments({}, { skip: 2 })`)
		require.NoError(t, err)
		count, ok = result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(3), count)

		// Test with both limit and skip
		result, err = gc.Execute(ctx, dbName, `db.users.countDocuments({}, { skip: 1, limit: 2 })`)
		require.NoError(t, err)
		count, ok = result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)
	})
}

func TestCountDocumentsWithHint(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_hint_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents and an index
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "status": "active"},
			bson.M{"name": "bob", "status": "inactive"},
			bson.M{"name": "charlie", "status": "active"},
		})
		require.NoError(t, err)

		// Create an index on status
		_, err = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "status", Value: 1}},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test with hint using index name
		result, err := gc.Execute(ctx, dbName, `db.users.countDocuments({ status: "active" }, { hint: "status_1" })`)
		require.NoError(t, err)
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)

		// Test with hint using index specification document
		result, err = gc.Execute(ctx, dbName, `db.users.countDocuments({ status: "active" }, { hint: { status: 1 } })`)
		require.NoError(t, err)
		count, ok = result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)
	})
}

func TestCountDocumentsMaxTimeMS(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_maxtime_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice"},
			bson.M{"name": "Bob"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, `db.users.countDocuments({}, { maxTimeMS: 5000 })`)
		require.NoError(t, err)
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)
	})
}

func TestEstimatedDocumentCount(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_est_count_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice"},
			bson.M{"name": "bob"},
			bson.M{"name": "charlie"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test estimatedDocumentCount
		result, err := gc.Execute(ctx, dbName, "db.users.estimatedDocumentCount()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(3), count)
	})
}

func TestEstimatedDocumentCountEmptyCollection(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_est_count_empty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		// Test estimatedDocumentCount on empty/non-existent collection
		result, err := gc.Execute(ctx, dbName, "db.users.estimatedDocumentCount()")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result.Value))
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(0), count)
	})
}

func TestEstimatedDocumentCountWithEmptyOptions(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_est_count_opts_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("items")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"item": "a"},
			bson.M{"item": "b"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test estimatedDocumentCount with empty options {}
		result, err := gc.Execute(ctx, dbName, "db.items.estimatedDocumentCount({})")
		require.NoError(t, err)
		require.NotNil(t, result)
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)
	})
}

func TestEstimatedDocumentCountMaxTimeMS(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_est_count_maxtime_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice"},
			bson.M{"name": "Bob"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, `db.users.estimatedDocumentCount({ maxTimeMS: 5000 })`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		count, ok := result.Value[0].(int64)
		require.True(t, ok)
		require.Equal(t, int64(2), count)
	})
}

// TestCollectionCount covers db.coll.count() — the deprecated collection method
// still heavily used in mongosh scripts. Zero-arg routes to estimatedDocumentCount
// (preserving the fast metadata path); any-arg routes to countDocuments.
func TestCollectionCount(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_count_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30, "status": "active"},
			bson.M{"name": "bob", "age": 25, "status": "inactive"},
			bson.M{"name": "charlie", "age": 35, "status": "active"},
			bson.M{"name": "diana", "age": 28, "status": "active"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// count() — zero args, fast path
		result, err := gc.Execute(ctx, dbName, "db.users.count()")
		require.NoError(t, err)
		require.Equal(t, int64(4), result.Value[0].(int64))

		// count({}) — explicit empty filter, accurate path
		result, err = gc.Execute(ctx, dbName, "db.users.count({})")
		require.NoError(t, err)
		require.Equal(t, int64(4), result.Value[0].(int64))

		// count(filter)
		result, err = gc.Execute(ctx, dbName, `db.users.count({ status: "active" })`)
		require.NoError(t, err)
		require.Equal(t, int64(3), result.Value[0].(int64))

		// count(filter) with comparison operator
		result, err = gc.Execute(ctx, dbName, `db.users.count({ age: { $gte: 30 } })`)
		require.NoError(t, err)
		require.Equal(t, int64(2), result.Value[0].(int64))
	})
}

func TestCollectionCountWithOptions(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_count_opts_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30},
			bson.M{"name": "bob", "age": 25},
			bson.M{"name": "charlie", "age": 35},
			bson.M{"name": "diana", "age": 28},
			bson.M{"name": "eve", "age": 40},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// limit option
		result, err := gc.Execute(ctx, dbName, `db.users.count({}, { limit: 3 })`)
		require.NoError(t, err)
		require.Equal(t, int64(3), result.Value[0].(int64))

		// skip option
		result, err = gc.Execute(ctx, dbName, `db.users.count({}, { skip: 2 })`)
		require.NoError(t, err)
		require.Equal(t, int64(3), result.Value[0].(int64))

		// skip + limit
		result, err = gc.Execute(ctx, dbName, `db.users.count({}, { skip: 1, limit: 2 })`)
		require.NoError(t, err)
		require.Equal(t, int64(2), result.Value[0].(int64))

		// maxTimeMS option
		result, err = gc.Execute(ctx, dbName, `db.users.count({}, { maxTimeMS: 5000 })`)
		require.NoError(t, err)
		require.Equal(t, int64(5), result.Value[0].(int64))
	})
}

func TestCollectionCountEmptyCollection(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_coll_count_empty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		// Zero-arg count on missing collection
		result, err := gc.Execute(ctx, dbName, "db.users.count()")
		require.NoError(t, err)
		require.Equal(t, int64(0), result.Value[0].(int64))

		// count({}) on missing collection
		result, err = gc.Execute(ctx, dbName, "db.users.count({})")
		require.NoError(t, err)
		require.Equal(t, int64(0), result.Value[0].(int64))
	})
}

func TestDistinct(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_distinct_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "alice", "status": "active"},
			bson.M{"name": "bob", "status": "inactive"},
			bson.M{"name": "charlie", "status": "active"},
			bson.M{"name": "diana", "status": "active"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test distinct on status field
		result, err := gc.Execute(ctx, dbName, `db.users.distinct("status")`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, len(result.Value))

		// Verify both values are present
		values := make(map[string]bool)
		for _, v := range result.Value {
			if s, ok := v.(string); ok {
				values[s] = true
			}
		}
		require.True(t, values["active"])
		require.True(t, values["inactive"])
	})
}

func TestDistinctWithFilter(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_distinct_filter_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with documents
		collection := db.Client.Database(dbName).Collection("products")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"category": "electronics", "brand": "Apple", "price": 999},
			bson.M{"category": "electronics", "brand": "Samsung", "price": 799},
			bson.M{"category": "electronics", "brand": "Apple", "price": 1299},
			bson.M{"category": "clothing", "brand": "Nike", "price": 99},
			bson.M{"category": "clothing", "brand": "Adidas", "price": 89},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test distinct with filter
		result, err := gc.Execute(ctx, dbName, `db.products.distinct("brand", { category: "electronics" })`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2, len(result.Value))

		// Verify only electronics brands are returned
		values := make(map[string]bool)
		for _, v := range result.Value {
			if s, ok := v.(string); ok {
				values[s] = true
			}
		}
		require.True(t, values["Apple"])
		require.True(t, values["Samsung"])
		require.False(t, values["Nike"])
		require.False(t, values["Adidas"])
	})
}

func TestDistinctEmptyCollection(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_distinct_empty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		// Test distinct on empty/non-existent collection
		result, err := gc.Execute(ctx, dbName, `db.users.distinct("status")`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 0, len(result.Value))
		require.Empty(t, result.Value)
	})
}

func TestDistinctBracketNotation(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_distinct_bracket_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with hyphenated name
		collection := db.Client.Database(dbName).Collection("user-logs")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"level": "info"},
			bson.M{"level": "warn"},
			bson.M{"level": "error"},
			bson.M{"level": "info"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test with bracket notation
		result, err := gc.Execute(ctx, dbName, `db["user-logs"].distinct("level")`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 3, len(result.Value))
	})
}

func TestDistinctNumericValues(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_distinct_numeric_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		// Create a collection with numeric values
		collection := db.Client.Database(dbName).Collection("scores")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"score": 100},
			bson.M{"score": 85},
			bson.M{"score": 100},
			bson.M{"score": 90},
			bson.M{"score": 85},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// Test distinct on numeric field
		result, err := gc.Execute(ctx, dbName, `db.scores.distinct("score")`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 3, len(result.Value)) // 100, 85, 90
	})
}

func TestDistinctMaxTimeMS(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_distinct_maxtime_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "city": "NYC"},
			bson.M{"name": "Bob", "city": "LA"},
			bson.M{"name": "Charlie", "city": "NYC"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		result, err := gc.Execute(ctx, dbName, `db.users.distinct("city", {}, { maxTimeMS: 5000 })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestCursorCount(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_cursor_count_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "status": "active"},
			bson.M{"name": "Bob", "status": "inactive"},
			bson.M{"name": "Charlie", "status": "active"},
			bson.M{"name": "Diana", "status": "active"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// find().count() — empty filter
		result, err := gc.Execute(ctx, dbName, "db.users.find().count()")
		require.NoError(t, err)
		require.Equal(t, int64(4), result.Value[0].(int64))

		// find(filter).count() — accumulates filter from find()
		result, err = gc.Execute(ctx, dbName, `db.users.find({ status: "active" }).count()`)
		require.NoError(t, err)
		require.Equal(t, int64(3), result.Value[0].(int64))

		// find().skip().limit().count() — modern mongosh always honors skip/limit on cursor.count
		result, err = gc.Execute(ctx, dbName, "db.users.find().skip(1).limit(2).count()")
		require.NoError(t, err)
		require.Equal(t, int64(2), result.Value[0].(int64))

		// itcount and size are aliases for count on a find cursor
		result, err = gc.Execute(ctx, dbName, `db.users.find({ status: "active" }).itcount()`)
		require.NoError(t, err)
		require.Equal(t, int64(3), result.Value[0].(int64))

		result, err = gc.Execute(ctx, dbName, `db.users.find({ status: "active" }).size()`)
		require.NoError(t, err)
		require.Equal(t, int64(3), result.Value[0].(int64))
	})
}

func TestAggregateItcountUnsupported(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_itcount_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		// aggregate cursors expose itcount() in mongosh but require pipeline rewriting
		// ($count stage). Out of scope until telemetry shows demand.
		_, err := gc.Execute(ctx, dbName, "db.users.aggregate([{ $match: {} }]).itcount()")
		require.Error(t, err)

		var unsupportedErr *shell.UnsupportedOperationError
		require.ErrorAs(t, err, &unsupportedErr)
		require.Equal(t, "itcount()", unsupportedErr.Operation)
	})
}

// TestCursorCountRejectsArgs guards against mongosh's legacy
// cursor.count(applySkipLimit) form silently dropping the boolean: the arg is
// a no-op in modern drivers, and silently dropping it would make incorrect
// caller assumptions hard to debug.
func TestCursorCountRejectsArgs(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_cursor_count_args_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		for _, stmt := range []string{
			"db.users.find().count(true)",
			"db.users.find().count(false)",
			"db.users.find().itcount(true)",
			"db.users.find().size(1)",
		} {
			_, err := gc.Execute(ctx, dbName, stmt)
			require.Error(t, err, "expected %q to be rejected", stmt)
			require.Contains(t, err.Error(), "takes no arguments")
		}
	})
}

func TestCursorHintMethod(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_cursor_hint_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
			bson.M{"name": "Bob", "age": 25},
		})
		require.NoError(t, err)

		// Create index
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "name", Value: 1}},
		})
		require.NoError(t, err)

		// Use hint() cursor method with string
		result, err := gc.Execute(ctx, dbName, `db.users.find({}).hint("name_1")`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestCursorHintMethodWithDocument(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_cursor_hint_doc_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
		})
		require.NoError(t, err)

		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "name", Value: 1}},
		})
		require.NoError(t, err)

		// Use hint() cursor method with document
		result, err := gc.Execute(ctx, dbName, `db.users.find({}).hint({ name: 1 })`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestCursorMaxMethod(t *testing.T) {
	runOnMongoDBOnly(t, func(t *testing.T, db testDB) {
		// DocumentDB doesn't support min/max cursor methods.
		dbName := fmt.Sprintf("testdb_cursor_max_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
			bson.M{"name": "Bob", "age": 25},
			bson.M{"name": "Carol", "age": 35},
		})
		require.NoError(t, err)

		// Create index on age for max() to work
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "age", Value: 1}},
		})
		require.NoError(t, err)

		// Use max() cursor method - returns documents with age < 30
		result, err := gc.Execute(ctx, dbName, `db.users.find({}).hint({ age: 1 }).max({ age: 30 })`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, `"Bob"`)
	})
}

func TestCursorMinMethod(t *testing.T) {
	runOnMongoDBOnly(t, func(t *testing.T, db testDB) {
		// DocumentDB doesn't support min/max cursor methods.
		dbName := fmt.Sprintf("testdb_cursor_min_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		coll := db.Client.Database(dbName).Collection("users")
		_, err := coll.InsertMany(ctx, []any{
			bson.M{"name": "Alice", "age": 30},
			bson.M{"name": "Bob", "age": 25},
			bson.M{"name": "Carol", "age": 35},
		})
		require.NoError(t, err)

		// Create index on age for min() to work
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "age", Value: 1}},
		})
		require.NoError(t, err)

		// Use min() cursor method - returns documents with age >= 30
		result, err := gc.Execute(ctx, dbName, `db.users.find({}).hint({ age: 1 }).min({ age: 30 })`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
	})
}

func TestPrettyNoOp(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_pretty_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		collection := db.Client.Database(dbName).Collection("users")
		// Insert in reverse alphabetical order so sort assertions are meaningful.
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "bob", "age": 25},
			bson.M{"name": "alice", "age": 30},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// pretty() should be a no-op cursor method
		result, err := gc.Execute(ctx, dbName, `db.users.find().pretty()`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))

		// pretty() chained after sort — inserted bob first, sort should put alice first
		result, err = gc.Execute(ctx, dbName, `db.users.find().sort({name: 1}).pretty()`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))
		rows := valuesToStrings(result.Value)
		require.Contains(t, rows[0], `"alice"`)

		// aggregate().pretty()
		result, err = gc.Execute(ctx, dbName, `db.users.aggregate([{$match: {name: "alice"}}]).pretty()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestToArrayNoOp(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_toarray_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		collection := db.Client.Database(dbName).Collection("users")
		_, err := collection.InsertMany(ctx, []any{
			bson.M{"name": "bob", "age": 25},
			bson.M{"name": "alice", "age": 30},
			bson.M{"name": "carol", "age": 28},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// toArray() at the end of a find()
		result, err := gc.Execute(ctx, dbName, `db.users.find().toArray()`)
		require.NoError(t, err)
		require.Equal(t, 3, len(result.Value))

		// toArray() with a filter and projection — the most common shape from the wild
		result, err = gc.Execute(ctx, dbName, `db.users.find({ name: "alice" }, { _id: 0, name: 1 }).toArray()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		rows := valuesToStrings(result.Value)
		require.Contains(t, rows[0], `"alice"`)

		// toArray() chained after limit()
		result, err = gc.Execute(ctx, dbName, `db.users.find().limit(2).toArray()`)
		require.NoError(t, err)
		require.Equal(t, 2, len(result.Value))

		// aggregate().toArray()
		result, err = gc.Execute(ctx, dbName, `db.users.aggregate([{$match: {name: "alice"}}]).toArray()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestExplain(t *testing.T) {
	runOnMongoDBOnly(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_explain_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		_, err := db.Client.Database(dbName).Collection("users").InsertMany(ctx, []any{
			bson.M{"name": "alice", "age": 30, "city": "NYC"},
			bson.M{"name": "bob", "age": 25, "city": "SF"},
			bson.M{"name": "carol", "age": 28, "city": "NYC"},
		})
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)

		// find().explain() — default verbosity is queryPlanner
		result, err := gc.Execute(ctx, dbName, `db.users.find({ city: "NYC" }).explain()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		require.Contains(t, valueToJSON(result.Value[0]), `"queryPlanner"`)

		// find().explain("executionStats") — explicit verbosity
		result, err = gc.Execute(ctx, dbName, `db.users.find({ name: "alice" }).explain("executionStats")`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		require.Contains(t, valueToJSON(result.Value[0]), `"executionStats"`)

		// aggregate().explain()
		result, err = gc.Execute(ctx, dbName, `db.users.aggregate([{ $match: { city: "NYC" } }]).explain()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		require.Contains(t, valueToJSON(result.Value[0]), `"queryPlanner"`)

		// aggregate(pipeline, {explain: true}) — option form, the wild case
		result, err = gc.Execute(ctx, dbName, `db.users.aggregate([{ $match: { city: "NYC" } }], { explain: true })`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		require.Contains(t, valueToJSON(result.Value[0]), `"queryPlanner"`)

		// count({…}).explain() — legacy count command form
		result, err = gc.Execute(ctx, dbName, `db.users.count({ city: "NYC" }).explain()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))

		// count().explain() — zero-arg routes to estimatedDocumentCount, still uses count command
		result, err = gc.Execute(ctx, dbName, `db.users.count().explain()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))

		// distinct().explain()
		result, err = gc.Execute(ctx, dbName, `db.users.distinct("city").explain()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))

		// Negative cases
		_, err = gc.Execute(ctx, dbName, `db.users.find().explain("bogus")`)
		require.Error(t, err)
		require.Contains(t, err.Error(), "verbosity")

		_, err = gc.Execute(ctx, dbName, `db.users.find().explain("queryPlanner", "extra")`)
		require.Error(t, err)
		require.Contains(t, err.Error(), "at most 1 argument")

		// explain on an unsupported operation type — write ops aren't covered yet
		_, err = gc.Execute(ctx, dbName, `db.users.deleteOne({ name: "alice" }).explain()`)
		require.Error(t, err)
		require.Contains(t, err.Error(), "explain() is not supported")
	})
}
