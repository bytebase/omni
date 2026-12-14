package shell_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/bytebase/omni/mongo/internal/shell"
)

// These tests verify BSON helper function conversions through the full pipeline.
// Since the helper functions are not exported, we test them end-to-end.

// getDocField extracts the value of a field from a bson.D document.
func getDocField(doc bson.D, key string) any {
	for _, elem := range doc {
		if elem.Key == key {
			return elem.Value
		}
	}
	return nil
}

func TestObjectIdHelper(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_objectid_helper_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test ObjectId with valid hex string
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({_id: ObjectId("507f1f77bcf86cd799439011"), name: "test"})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({_id: ObjectId("507f1f77bcf86cd799439011")})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		id := getDocField(doc, "_id")
		require.NotNil(t, id)
		// Check the ObjectId hex matches
		oid, ok := id.(bson.ObjectID)
		require.True(t, ok)
		require.Equal(t, "507f1f77bcf86cd799439011", oid.Hex())
	})
}

func TestObjectIdHelperGenerated(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_objectid_gen_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test ObjectId() without arguments (generates new ObjectId)
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({name: "test"})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		// Should have an _id field with ObjectId
		id := getDocField(doc, "_id")
		require.NotNil(t, id)
	})
}

func TestISODateHelper(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_isodate_helper_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test ISODate with valid ISO string
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({created: ISODate("2024-01-15T10:30:00Z")})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		created := getDocField(doc, "created")
		require.NotNil(t, created)
	})
}

func TestNumberLongHelper(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_numberlong_helper_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test NumberLong with large number (beyond JS safe integer)
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({bignum: NumberLong("9007199254740993")})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		bignum := getDocField(doc, "bignum")
		require.Equal(t, int64(9007199254740993), bignum)
	})
}

func TestNumberIntHelper(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_numberint_helper_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test NumberInt
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({count: NumberInt(42)})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		count := getDocField(doc, "count")
		require.Equal(t, int32(42), count)
	})
}

func TestUUIDHelper(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_uuid_helper_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test UUID helper
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({uuid: UUID("550e8400-e29b-41d4-a716-446655440000")})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		// UUID should be in the output (as binary subtype 4)
		uuid := getDocField(doc, "uuid")
		require.NotNil(t, uuid)
	})
}

func TestTimestampHelper(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_timestamp_helper_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test Timestamp(t, i) format
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({ts: Timestamp(1234567890, 1)})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		ts := getDocField(doc, "ts")
		require.NotNil(t, ts)
	})
}

func TestDecimal128Helper(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_decimal128_helper_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Test Decimal128 (NumberDecimal)
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({price: NumberDecimal("123.456")})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		price := getDocField(doc, "price")
		require.NotNil(t, price)
	})
}

func TestInt32StringArg(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := "testdb_int32str_" + db.Name
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// Int32("123") should parse the string as int32
		_, err := gc.Execute(ctx, dbName, `db.test.insertOne({val: Int32("123")})`)
		require.NoError(t, err)

		result, err := gc.Execute(ctx, dbName, `db.test.findOne({})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok := result.Value[0].(bson.D)
		require.True(t, ok)
		val := getDocField(doc, "val")
		require.Equal(t, int32(123), val)

		// NumberInt("456") should also work
		_, err = gc.Execute(ctx, dbName, `db.test.insertOne({val2: NumberInt("456")})`)
		require.NoError(t, err)

		result, err = gc.Execute(ctx, dbName, `db.test.findOne({val2: {$exists: true}})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok = result.Value[0].(bson.D)
		require.True(t, ok)
		val2 := getDocField(doc, "val2")
		require.Equal(t, int32(456), val2)

		// NumberLong("1774250313") — from real user report
		_, err = gc.Execute(ctx, dbName, `db.test.insertOne({val3: NumberLong("1774250313")})`)
		require.NoError(t, err)

		result, err = gc.Execute(ctx, dbName, `db.test.findOne({val3: {$exists: true}})`)
		require.NoError(t, err)
		require.Equal(t, 1, len(result.Value))
		doc, ok = result.Value[0].(bson.D)
		require.True(t, ok)
		val3 := getDocField(doc, "val3")
		require.Equal(t, int64(1774250313), val3)
	})
}
