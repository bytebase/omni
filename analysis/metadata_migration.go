package analysis

import (
	"context"
	"slices"

	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/metadata"
)

// MetadataMigrationRequest is two synced snapshots of one database.
type MetadataMigrationRequest struct {
	// From is the schema the migration starts from and To the schema it
	// produces; a nil database or nil Metadata is an empty schema.
	From *Database
	To   *Database
	// EngineVersion is the version of the server the migration runs on, or ""
	// when unknown.
	EngineVersion string
	// SkipSchemas names schemas the migration leaves alone.
	SkipSchemas []string
}

// MetadataMigrator generates the DDL that takes a database from one synced
// snapshot to another.
type MetadataMigrator interface {
	// MetadataMigration returns the migration, or "" when the snapshots
	// define the same schema.
	MetadataMigration(ctx context.Context, request MetadataMigrationRequest) (string, error)
}

// MetadataExtractor builds the metadata a schema's DDL text defines.
type MetadataExtractor interface {
	ExtractMetadata(ctx context.Context, script string) (*metadata.DatabaseSchemaMetadata, error)
}

// MetadataUpgrader reads metadata that an older sync stored in a form that this
// one no longer writes. A caller applies it once, to metadata it loads from its
// store: no other capability reads the older form.
type MetadataUpgrader interface {
	// UpgradeMetadata rewrites meta in place. An object it cannot read stays
	// as it was, and a dump of it fails.
	UpgradeMetadata(meta *metadata.DatabaseSchemaMetadata)
}

// WithoutSchemas returns meta without the named schemas, for an engine whose
// catalog has no option to skip them. It returns meta itself when names is
// empty.
func WithoutSchemas(meta *metadata.DatabaseSchemaMetadata, names []string) *metadata.DatabaseSchemaMetadata {
	if meta == nil || len(names) == 0 {
		return meta
	}
	out := proto.CloneOf(meta)
	out.Schemas = slices.DeleteFunc(out.Schemas, func(schema *metadata.SchemaMetadata) bool {
		return slices.Contains(names, schema.GetName())
	})
	return out
}
