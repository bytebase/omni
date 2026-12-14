package shell_test

import (
	"context"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/bytebase/omni/enginetest/tape"
	"github.com/bytebase/omni/mongo/internal/testcontainer"
)

// TestMain accounts for the package's tapes and disconnects from the servers a
// recording started.
func TestMain(m *testing.M) {
	code := tape.Main(m)
	testcontainer.Terminate()
	os.Exit(code)
}

// testDB is one pinned server, with the name its databases and subtests take.
type testDB struct {
	Name   string
	Client *mongo.Client
}

// runOnAllDBs runs a test on DocumentDB and on the oldest and newest MongoDB
// the shell is tested with.
func runOnAllDBs(t *testing.T, test func(t *testing.T, db testDB)) {
	t.Helper()
	runOn(t, "documentdb", testcontainer.DocumentDB, test)
	runOnMongoDBOnly(t, test)
}

// runOnMongoDBOnly is runOnAllDBs for what DocumentDB does not support.
func runOnMongoDBOnly(t *testing.T, test func(t *testing.T, db testDB)) {
	t.Helper()
	runOn(t, "mongo4", testcontainer.MongoDB44, test)
	runOn(t, "mongo8", testcontainer.Default, test)
}

func runOn(t *testing.T, name, role string, test func(t *testing.T, db testDB)) {
	t.Run(name, func(t *testing.T) {
		test(t, testDB{Name: name, Client: testcontainer.Connect(t, role)})
	})
}

func cleanupDatabase(t *testing.T, client *mongo.Client, name string) {
	t.Helper()
	if err := client.Database(name).Drop(context.Background()); err != nil {
		t.Errorf("drop %s: %v", name, err)
	}
}
