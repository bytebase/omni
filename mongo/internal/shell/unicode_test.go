package shell_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/mongo/internal/shell"
)

func TestUnicodeInsertAndQuery(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_unicode_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		gc := shell.NewClient(db.Client)

		// Insert CJK document
		_, err := gc.Execute(ctx, dbName, `db.users.insertOne({"name": "张三", "city": "北京"})`)
		require.NoError(t, err)

		// Query by unicode field value
		result, err := gc.Execute(ctx, dbName, `db.users.findOne({"name": "张三"})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, "张三")
		require.Contains(t, row, "北京")
	})
}

func TestUnicodeArabic(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_arabic_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		gc := shell.NewClient(db.Client)

		// Insert Arabic document
		_, err := gc.Execute(ctx, dbName, `db.users.insertOne({"name": "محمد", "city": "القاهرة"})`)
		require.NoError(t, err)

		// Query by Arabic field value
		result, err := gc.Execute(ctx, dbName, `db.users.findOne({"name": "محمد"})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, "محمد")
	})
}

func TestUnicodeEmoji(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_emoji_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		gc := shell.NewClient(db.Client)

		// Insert document with emoji
		_, err := gc.Execute(ctx, dbName, `db.users.insertOne({"name": "Test 🎉", "tags": ["🔥", "✨"]})`)
		require.NoError(t, err)

		// Query and verify emoji preserved
		result, err := gc.Execute(ctx, dbName, `db.users.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		row := valueToJSON(result.Value[0])
		require.Contains(t, row, "🎉")
		require.Contains(t, row, "🔥")
	})
}

func TestUnicodeInCollectionName(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_unicode_coll_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		gc := shell.NewClient(db.Client)

		// Insert into unicode-named collection
		_, err := gc.Execute(ctx, dbName, `db["用户表"].insertOne({"name": "test"})`)
		require.NoError(t, err)

		// Query unicode-named collection
		result, err := gc.Execute(ctx, dbName, `db["用户表"].find()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestUnicodeEmojiInCollectionName(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_emoji_coll_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		gc := shell.NewClient(db.Client)

		// Insert into emoji-named collection
		_, err := gc.Execute(ctx, dbName, `db["users🎉"].insertOne({"name": "test"})`)
		require.NoError(t, err)

		// Query emoji-named collection
		result, err := gc.Execute(ctx, dbName, `db["users🎉"].find()`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
	})
}

func TestUnicodeRoundTrip(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_roundtrip_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()
		gc := shell.NewClient(db.Client)

		data, err := os.ReadFile("testdata/unicode_samples.json")
		require.NoError(t, err)
		var docs []any
		require.NoError(t, json.Unmarshal(data, &docs))

		// Insert all unicode samples using driver directly
		collection := db.Client.Database(dbName).Collection("samples")
		_, err = collection.InsertMany(ctx, docs)
		require.NoError(t, err)

		// Query each and verify round-trip integrity
		result, err := gc.Execute(ctx, dbName, `db.samples.find()`)
		require.NoError(t, err)
		require.Equal(t, len(docs), len(result.Value))

		// Spot check specific unicode values
		allRows := ""
		for _, v := range result.Value {
			allRows += valueToJSON(v)
		}
		require.Contains(t, allRows, "张三")   // Chinese
		require.Contains(t, allRows, "田中太郎") // Japanese
		require.Contains(t, allRows, "김철수")  // Korean
		require.Contains(t, allRows, "محمد") // Arabic
		require.Contains(t, allRows, "🎉")    // Emoji
	})
}
