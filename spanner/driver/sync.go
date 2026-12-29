package driver

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	metadatapb "github.com/bytebase/omni/metadata"

	"github.com/bytebase/omni/driver"
)

// SyncInstance reads the instance's databases with their names and nothing else:
// Spanner reports no version and no roles, and a database's schema is a
// SyncDatabase of its own. PostgreSQL-dialect databases are skipped: the driver
// serves GoogleSQL only.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	databases, err := d.client.ListDatabases(ctx)
	if err != nil {
		return nil, err
	}
	metadata := make([]*metadatapb.DatabaseSchemaMetadata, 0, len(databases))
	for _, database := range databases {
		if database.Dialect == DialectPostgresSQL {
			continue
		}
		// database.Name is of the form
		// `projects/<project>/instances/<instance>/databases/<database>`, and a
		// sync reports the last part.
		databaseName, err := getDatabaseFromDSN(database.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to get database name from %s: %w", database.Name, err)
		}
		metadata = append(metadata, &metadatapb.DatabaseSchemaMetadata{Name: databaseName})
	}
	return &driver.Instance{Databases: metadata}, nil
}

// SyncDatabase reads the schema of Config.Database from the INFORMATION_SCHEMA
// of one consistent snapshot. A database that is not there is
// driver.ErrNotFound.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	database, err := d.client.GetDatabase(ctx, d.databasePath(""))
	if err != nil {
		// A database the admin API does not have is driver.ErrNotFound, whatever
		// the client wrapped the server's answer in.
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("database %q not found: %w", d.databaseName, driver.ErrNotFound)
		}
		return nil, fmt.Errorf("failed to check if database exists: %w", err)
	}
	if database.Dialect == DialectPostgresSQL {
		return nil, errPostgres(d.databaseName)
	}

	tx, err := d.client.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Close()

	metadata, err := syncDatabase(ctx, tx, d.databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to sync database %q: %w", d.databaseName, err)
	}
	return metadata, nil
}
