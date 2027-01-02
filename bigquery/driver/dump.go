package driver

import (
	"context"
	"io"

	"github.com/bytebase/omni/bigquery/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Dump writes db as the GoogleSQL that creates it.
func (d *Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	_, err := io.WriteString(w, deparse.DatabaseDefinition(d.project, db))
	return err
}
