package driver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDump holds the dump of the tables testdata/dump/corpus.json creates to
// testdata/dump/database.json, and restores it over the deleted tables, which sync
// as before.
func TestDump(t *testing.T) {
	ctx := context.Background()
	client := OpenTapeEmpty(t)
	d := &Driver{client: client, databaseName: testDatabaseName}
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.json"))
	require.NoError(t, err)
	createTables(t, client, corpus)
	source, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	var dump bytes.Buffer
	require.NoError(t, d.Dump(ctx, &dump, source))
	golden := filepath.Join("testdata", "dump", "database.json")
	if *update {
		require.NoError(t, os.WriteFile(golden, dump.Bytes(), 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), dump.String())

	for _, table := range source.Schemas[0].Tables {
		require.NoError(t, client.deleteTable(table.Name))
	}
	createTables(t, client, dump.Bytes())
	restored, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	if diff := cmp.Diff(source, restored, protocmp.Transform()); diff != "" {
		t.Errorf("the restored tables differ (-source +restored):\n%s", diff)
	}
}

// createTables sends each CreateTable request of a dump.
func createTables(t *testing.T, client *tapeClient, requests []byte) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(requests))
	for {
		var input json.RawMessage
		err := decoder.Decode(&input)
		if errors.Is(err, io.EOF) {
			return
		}
		require.NoError(t, err)
		var compact bytes.Buffer
		require.NoError(t, json.Compact(&compact, input))
		require.NoError(t, client.createTable(compact.String()))
	}
}

func TestDumpWithoutDefinition(t *testing.T) {
	err := (&Driver{}).Dump(context.Background(), &bytes.Buffer{}, &metadatapb.DatabaseSchemaMetadata{
		Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "orders"}}}},
	})
	require.ErrorContains(t, err, "orders")
}

// TestCreateRequest holds what DynamoDB Local does not keep or would not let
// TestDump delete.
func TestCreateRequest(t *testing.T) {
	request, err := createRequest(&types.TableDescription{
		TableName:                 aws.String("t"),
		KeySchema:                 []types.KeySchemaElement{{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash}},
		BillingModeSummary:        &types.BillingModeSummary{BillingMode: types.BillingModePayPerRequest},
		ProvisionedThroughput:     &types.ProvisionedThroughputDescription{ReadCapacityUnits: aws.Int64(0), WriteCapacityUnits: aws.Int64(0)},
		DeletionProtectionEnabled: aws.Bool(true),
		SSEDescription:            &types.SSEDescription{Status: types.SSEStatusEnabled, SSEType: types.SSETypeKms, KMSMasterKeyArn: aws.String("arn:aws:kms:us-east-1:000000000000:key/k")},
		TableClassSummary:         &types.TableClassSummary{TableClass: types.TableClassStandardInfrequentAccess},
	})
	require.NoError(t, err)
	require.Equal(t, `{"BillingMode":"PAY_PER_REQUEST","DeletionProtectionEnabled":true,"KeySchema":[{"AttributeName":"id","KeyType":"HASH"}],"SSESpecification":{"Enabled":true,"KMSMasterKeyId":"arn:aws:kms:us-east-1:000000000000:key/k","SSEType":"KMS"},"TableClass":"STANDARD_INFREQUENT_ACCESS","TableName":"t"}`, request)
}
