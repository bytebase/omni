package shell_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/mongo/internal/shell"
)

func TestParseError(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_parse_error_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		_, err := gc.Execute(ctx, dbName, "db.users.find({ name: })")
		require.Error(t, err)

		var parseErr *shell.ParseError
		require.ErrorAs(t, err, &parseErr)
	})
}

func TestUnsupportedOperation(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_unsup_op_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		gc := shell.NewClient(db.Client)
		ctx := context.Background()

		// createSearchIndex is NOT in the registry - should return UnsupportedOperationError
		_, err := gc.Execute(ctx, dbName, `db.movies.createSearchIndex({ name: "default", definition: { mappings: { dynamic: true } } })`)
		require.Error(t, err)

		var unsupportedErr *shell.UnsupportedOperationError
		require.ErrorAs(t, err, &unsupportedErr)
		require.Equal(t, "createSearchIndex()", unsupportedErr.Operation)
	})
}

func TestUnsupportedOptionError(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_unsup_opt_err_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		// find() with unsupported option 'collation'
		_, err := gc.Execute(ctx, dbName, `db.users.find({}, {}, { collation: { locale: "en" } })`)
		var optErr *shell.UnsupportedOptionError
		require.ErrorAs(t, err, &optErr)
		require.Equal(t, "find()", optErr.Method)
		require.Equal(t, "collation", optErr.Option)
	})
}

func TestFindOneUnsupportedOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_findone_unsup_opt_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		_, err := gc.Execute(ctx, dbName, `db.users.findOne({}, {}, { collation: { locale: "en" } })`)
		var optErr *shell.UnsupportedOptionError
		require.ErrorAs(t, err, &optErr)
		require.Equal(t, "findOne()", optErr.Method)
		require.Equal(t, "collation", optErr.Option)
	})
}

func TestAggregateUnsupportedOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_agg_unsup_opt_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		_, err := gc.Execute(ctx, dbName, `db.users.aggregate([], { allowDiskUse: true })`)
		var optErr *shell.UnsupportedOptionError
		require.ErrorAs(t, err, &optErr)
		require.Equal(t, "aggregate()", optErr.Method)
		require.Equal(t, "allowDiskUse", optErr.Option)
	})
}

func TestCountDocumentsUnsupportedOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_count_unsup_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		_, err := gc.Execute(ctx, dbName, `db.users.countDocuments({}, { collation: { locale: "en" } })`)
		var optErr *shell.UnsupportedOptionError
		require.ErrorAs(t, err, &optErr)
		require.Equal(t, "countDocuments()", optErr.Method)
	})
}

func TestDistinctUnsupportedOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_distinct_unsup_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		_, err := gc.Execute(ctx, dbName, `db.users.distinct("city", {}, { collation: { locale: "en" } })`)
		var optErr *shell.UnsupportedOptionError
		require.ErrorAs(t, err, &optErr)
		require.Equal(t, "distinct()", optErr.Method)
	})
}

func TestEstimatedDocumentCountUnsupportedOption(t *testing.T) {
	runOnAllDBs(t, func(t *testing.T, db testDB) {
		dbName := fmt.Sprintf("testdb_est_count_unsup_%s", db.Name)
		defer cleanupDatabase(t, db.Client, dbName)

		ctx := context.Background()

		gc := shell.NewClient(db.Client)

		_, err := gc.Execute(ctx, dbName, `db.users.estimatedDocumentCount({ comment: "test" })`)
		var optErr *shell.UnsupportedOptionError
		require.ErrorAs(t, err, &optErr)
		require.Equal(t, "estimatedDocumentCount()", optErr.Method)
		require.Equal(t, "comment", optErr.Option)
	})
}
