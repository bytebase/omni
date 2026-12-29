package driver

import (
	"context"
	"io"

	"github.com/bytebase/omni/databricks/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Dump writes db as the Databricks SQL that creates it.
func (*Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	text, err := deparse.DatabaseDefinition(db)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, text)
	return err
}
