package shell_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/bytebase/omni/mongo/internal/shell"
)

// TestStream holds that Stream passes what Execute returns, for a cursor and for
// an answer that is none, and that an error from the callback ends the read at
// the value it refused. The documents fit one batch, because a cursor left open
// has an ID that moves between recordings.
func TestStream(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_stream_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)
		ctx := context.Background()

		documents := make([]any, 5)
		for i := range documents {
			documents[i] = bson.D{{Key: "_id", Value: int32(i + 1)}}
		}
		_, err := db.Client.Database(dbName).Collection("numbers").InsertMany(ctx, documents)
		require.NoError(t, err)

		gc := shell.NewClient(db.Client)
		for _, statement := range []string{
			"db.numbers.find().sort({_id: 1})",
			"db.numbers.aggregate([{$sort: {_id: 1}}])",
			"db.numbers.countDocuments()",
		} {
			result, err := gc.Execute(ctx, dbName, statement)
			require.NoError(t, err)
			var values []any
			require.NoError(t, gc.Stream(ctx, dbName, statement, func(value any) error {
				values = append(values, value)
				return nil
			}))
			require.Equal(t, result.Value, values, statement)
		}

		stop := errors.New("stop")
		read := 0
		require.Equal(t, stop, gc.Stream(ctx, dbName, "db.numbers.find().sort({_id: 1})", func(any) error {
			read++
			if read == 3 {
				return stop
			}
			return nil
		}))
		require.Equal(t, 3, read)
	})
}

// TestStreamErrors holds that a statement that cannot be read and one the server
// refuses are Stream's errors, as they are Execute's.
func TestStreamErrors(t *testing.T) {
	runOn(t, "mongo8", "default", func(t *testing.T, db testDB) {
		gc := shell.NewClient(db.Client)
		none := func(any) error { return errors.New("a failed statement answered a value") }
		for _, statement := range []string{"db.c.find(", "db.c.find({$nope: 1})", "db.c.aggregate([{$nope: 1}])"} {
			_, want := gc.Execute(context.Background(), "testdb_stream_errors", statement)
			require.Error(t, want)
			require.EqualError(t, gc.Stream(context.Background(), "testdb_stream_errors", statement, none), want.Error())
		}
	})
}
