package driver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"

	"github.com/bytebase/omni/driver"
)

// SyncInstance syncs the instance: DynamoDB's pseudo database, named
// {account_id}-{region} because DynamoDB has no databases of its own and
// Bytebase names one per account and region. DynamoDB reports no version and no
// roles.
//
// The account ID is the one fact DynamoDB itself does not answer, and this
// driver asks STS for it as Bytebase's did when the caller passes none. A
// caller that already knows it passes Options.AccountID and STS is not
// asked. The error texts are the ones Bytebase reported.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	accountID := d.accountID
	if accountID == "" {
		answered, err := d.client.CallerAccount(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get caller identity: %w", err)
		}
		if answered == "" {
			return nil, errors.New("account id is empty in the caller identity")
		}
		accountID = answered
	}
	if d.region == "" {
		return nil, errors.New("region is empty in the AWS config")
	}
	return &driver.Instance{
		Databases: []*metadatapb.DatabaseSchemaMetadata{
			{
				Name: formatDatabaseName(accountID, d.region),
			},
		},
	}, nil
}

// SyncDatabase syncs the database schema: one schema holding one table per
// table of the region, with every key attribute of the table and of its
// secondary indexes as a column, and an index for the table's key schema and
// for each secondary index it reports. DynamoDB has no databases, so
// Config.Database names nothing the sync reads and a sync never reports
// driver.ErrNotFound.
//
// A table the credential is denied describing is left out, with a warning that
// names it, rather than failing the sync: ListTables is an account-level action
// and DescribeTable takes resource and tag conditions, so a policy can name a
// table in the listing and refuse its description. Every other failure of a
// description still fails the sync.
func (d *Driver) SyncDatabase(ctx context.Context) (*metadatapb.DatabaseSchemaMetadata, error) {
	schemaMetadata := &metadatapb.SchemaMetadata{}

	tableNames, err := d.listAllTables(ctx)
	if err != nil {
		return nil, err
	}

	// DynamoDB does not support batch describe table, so the driver describes
	// one table at a time. Those round trips are why a region with many tables
	// syncs slowly.
	for _, tableName := range tableNames {
		tableMetadata, err := d.syncTable(ctx, tableName)
		if err != nil {
			// The access boundary is the policy's, so the driver reports what
			// the credential may read and nothing more: one table the role
			// cannot describe leaves the other tables of the instance synced.
			if !describeDenied(err) {
				return nil, err
			}
			slog.Warn("skipped DynamoDB table the role cannot describe",
				slog.String("table", tableName), slog.String("error", err.Error()))
			continue
		}
		if tableMetadata != nil {
			schemaMetadata.Tables = append(schemaMetadata.Tables, tableMetadata)
		}
	}

	return &metadatapb.DatabaseSchemaMetadata{
		Name: d.databaseName,
		Schemas: []*metadatapb.SchemaMetadata{
			schemaMetadata,
		},
	}, nil
}

func (d *Driver) syncTable(ctx context.Context, tableName string) (*metadatapb.TableMetadata, error) {
	tableMetadata := &metadatapb.TableMetadata{
		Name: tableName,
	}
	table, err := d.client.DescribeTable(ctx, tableName)
	if err != nil {
		return nil, err
	}
	// A table that is not fully available yet, or no longer is, is left out
	// rather than synced half-made.
	if table.Status != tableStatusActive {
		return nil, nil
	}
	// A key attribute is a column whoever uses it as a key: an index over an
	// attribute the metadata did not list would name a column the table does
	// not have.
	columnsMap := make(map[string]bool)
	for _, key := range table.KeySchema {
		columnsMap[key.AttributeName] = true
	}
	if len(table.KeySchema) > 0 {
		var hashKeyAttributes, rangeKeyAttributes []string
		for _, keySchema := range table.KeySchema {
			switch keySchema.KeyType {
			case keyTypeHash:
				hashKeyAttributes = append(hashKeyAttributes, keySchema.AttributeName)
			case keyTypeRange:
				rangeKeyAttributes = append(rangeKeyAttributes, keySchema.AttributeName)
			default:
				// Unknown key type, ignore
			}
		}
		tableMetadata.Indexes = append(tableMetadata.Indexes, &metadatapb.IndexMetadata{
			Name:        strings.Join(hashKeyAttributes, ","),
			Expressions: append([]string{}, hashKeyAttributes...),
			Type:        keyTypeHash,
		})
		// A table whose key has no sort key reports no RANGE index: an index
		// named by nothing and over nothing describes no index the engine has.
		if len(rangeKeyAttributes) > 0 {
			tableMetadata.Indexes = append(tableMetadata.Indexes, &metadatapb.IndexMetadata{
				Name:        strings.Join(rangeKeyAttributes, ","),
				Expressions: append([]string{}, rangeKeyAttributes...),
				Type:        keyTypeRange,
			})
		}
	}
	for _, index := range table.SecondaryIndexes {
		indexType := keyTypeLocalSecondary
		if index.Global {
			indexType = keyTypeGlobalSecondary
		}
		expressions := make([]string, 0, len(index.KeySchema))
		for _, key := range index.KeySchema {
			expressions = append(expressions, key.AttributeName)
			columnsMap[key.AttributeName] = true
		}
		tableMetadata.Indexes = append(tableMetadata.Indexes, &metadatapb.IndexMetadata{
			Name:        index.Name,
			Expressions: expressions,
			Type:        indexType,
		})
	}
	sortedColumns := make([]string, 0, len(columnsMap))
	for key := range columnsMap {
		sortedColumns = append(sortedColumns, key)
	}
	slices.Sort(sortedColumns)
	tableMetadata.Columns = make([]*metadatapb.ColumnMetadata, 0, len(sortedColumns))
	for _, key := range sortedColumns {
		tableMetadata.Columns = append(tableMetadata.Columns, &metadatapb.ColumnMetadata{
			Name: key,
		})
	}
	tableMetadata.Name = table.Name
	// DynamoDB reports the item count as an estimate it refreshes periodically,
	// so a table that was just written may still report 0.
	tableMetadata.RowCount = table.ItemCount

	return tableMetadata, nil
}

func (d *Driver) listAllTables(ctx context.Context) ([]string, error) {
	var result []string
	var exclusiveStartTableName string
	for {
		tableNames, lastEvaluatedTableName, err := d.client.ListTables(ctx, exclusiveStartTableName, 100)
		if err != nil {
			return nil, err
		}
		result = append(result, tableNames...)
		if lastEvaluatedTableName == "" {
			break
		}
		exclusiveStartTableName = lastEvaluatedTableName
	}
	return result, nil
}

func formatDatabaseName(accountID string, region string) string {
	return accountID + "-" + region
}

// codedAPIError is what an AWS API error states beyond its text: the code the
// service named the failure with. Every error type the SDK builds for a service
// failure implements it, including the generic one it builds for a DynamoDB
// failure the DynamoDB API does not model, and reading only the code keeps this
// package's SDK use where client.go has it.
type codedAPIError interface {
	error
	ErrorCode() string
}

// describeDenied reports whether err is the endpoint refusing to describe a
// table because the credential may not: AccessDeniedException, and the
// UnauthorizedOperation a query refusal is spelled as. DescribeTable names no
// AccessDeniedException in its own error list, so the SDK answers one as an
// unmodeled API error. Throttling, network, and every other failure is not
// denied access and fails the sync.
func describeDenied(err error) bool {
	var apiErr codedAPIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.ErrorCode() {
	case "AccessDeniedException", "AccessDenied", "UnauthorizedOperation":
		return true
	}
	return false
}
