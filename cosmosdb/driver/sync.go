package driver

import (
	"context"
	"fmt"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// SyncInstance syncs the instance meta: the account's databases, without their
// containers. Cosmos DB reports no version and no roles.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	names, err := d.client.ListDatabases(ctx)
	if err != nil {
		return nil, err
	}
	var databases []*metadatapb.DatabaseSchemaMetadata
	for _, name := range names {
		databases = append(databases, &metadatapb.DatabaseSchemaMetadata{
			Name: name,
		})
	}
	return &driver.Instance{
		Databases: databases,
	}, nil
}

// SyncDatabase syncs the database schema: one schema holding one table per
// container, with no columns, because a container's items are schemaless, and with
// the body of the request that creates it. A database that does not exist is
// driver.ErrNotFound.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	listed, err := d.client.ListContainers(ctx, d.databaseName)
	if err != nil {
		if isNotFound(err) {
			return nil, fmt.Errorf("%w: database %s does not exist: %w", driver.ErrNotFound, d.databaseName, err)
		}
		return nil, err
	}
	var containers []*metadatapb.TableMetadata
	for _, container := range listed {
		containers = append(containers, &metadatapb.TableMetadata{
			Name:          container.Name,
			CreateOptions: container.CreateRequest,
		})
	}
	return &metadatapb.DatabaseSchemaMetadata{
		Name: d.databaseName,
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Tables: containers,
			},
		},
	}, nil
}
