package driver

import (
	"context"
	"testing"

	"cloud.google.com/go/bigquery"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// TestColumnMetadata covers the mapping from one INFORMATION_SCHEMA.COLUMNS row
// onto a synced column, including the two absences a row states: no collation, and
// no default, which reads as the text "NULL".
func TestColumnMetadata(t *testing.T) {
	column, err := columnMetadata(columnRow{
		TableName:       "customers",
		ColumnName:      "city",
		OrdinalPosition: bigquery.NullInt64{Int64: 2, Valid: true},
		IsNullable:      "YES",
		DataType:        "STRING",
	})
	require.NoError(t, err)
	require.Equal(t, &metadatapb.ColumnMetadata{
		Name:     "city",
		Position: 2,
		Nullable: true,
		Type:     "STRING",
		Default:  "NULL",
	}, column)

	column, err = columnMetadata(columnRow{
		TableName:       "customers",
		ColumnName:      "id",
		OrdinalPosition: bigquery.NullInt64{Int64: 1, Valid: true},
		IsNullable:      "NO",
		DataType:        "INT64",
		CollationName:   bigquery.NullString{StringVal: "und:ci", Valid: true},
		ColumnDefault:   bigquery.NullString{StringVal: "0", Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, &metadatapb.ColumnMetadata{
		Name:      "id",
		Position:  1,
		Nullable:  false,
		Type:      "INT64",
		Collation: "und:ci",
		Default:   "0",
	}, column)

	// A row whose nullability BigQuery does not answer is an error rather than a
	// guess.
	_, err = columnMetadata(columnRow{ColumnName: "flag", IsNullable: "MAYBE", DataType: "BOOL"})
	require.Error(t, err)
	require.Contains(t, err.Error(), `unrecognized is_nullable value "MAYBE"`)
}

// TestColumnMetadataReadsTheNullTextAsNoValue covers what the service states for a
// column that has neither a collation nor a default: the text "NULL" in both views,
// which the client decodes as a value, so a collation read without it would say every
// column in the dataset is collated "NULL".
func TestColumnMetadataReadsTheNullTextAsNoValue(t *testing.T) {
	column, err := columnMetadata(columnRow{
		TableName:       "customers",
		ColumnName:      "city",
		OrdinalPosition: bigquery.NullInt64{Int64: 2, Valid: true},
		IsNullable:      "YES",
		DataType:        "STRING",
		CollationName:   bigquery.NullString{StringVal: noValueText, Valid: true},
		ColumnDefault:   bigquery.NullString{StringVal: noValueText, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, &metadatapb.ColumnMetadata{
		Name:     "city",
		Position: 2,
		Nullable: true,
		Type:     "STRING",
		Default:  noValueText,
	}, column)
}

// TestConvertYesNo pins the two answers INFORMATION_SCHEMA states.
func TestConvertYesNo(t *testing.T) {
	yes, err := convertYesNo("YES")
	require.NoError(t, err)
	require.True(t, yes)

	no, err := convertYesNo("NO")
	require.NoError(t, err)
	require.False(t, no)

	_, err = convertYesNo("yes")
	require.Error(t, err)
}

// TestSyncDatabaseWithoutADataset pins that a driver open on no dataset reports
// the contract's not-found instead of asking the service about an empty name.
func TestSyncDatabaseWithoutADataset(t *testing.T) {
	_, err := (&Driver{}).SyncDatabase(context.Background())
	require.ErrorIs(t, err, driver.ErrNotFound)
}

// TestDecodeTableMetadata covers the rows of the bulk metadata query: the
// description is a string literal, and a row that cannot be read exactly is left
// for a request of its own.
func TestDecodeTableMetadata(t *testing.T) {
	name, table, ok := decodeTableMetadata([]bigquery.Value{"t", int64(2), int64(19), `"a \"b\"\n\\ \u0001 é 漢 😀"`})
	require.True(t, ok)
	require.Equal(t, "t", name)
	require.Equal(t, &bigquery.TableMetadata{NumRows: 2, NumBytes: 19, Description: "a \"b\"\n\\ \u0001 é 漢 😀"}, table)

	_, table, ok = decodeTableMetadata([]bigquery.Value{"t", int64(0), int64(0), nil})
	require.True(t, ok)
	require.Empty(t, table.Description)

	for _, values := range [][]bigquery.Value{
		{"t", nil, int64(0), nil},
		{"t", int64(0), int64(0), "not a literal"},
		{"t", int64(0), int64(0)},
	} {
		_, _, ok = decodeTableMetadata(values)
		require.False(t, ok, "%v", values)
	}
}
