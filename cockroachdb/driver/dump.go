package driver

import (
	"context"
	"io"

	"github.com/bytebase/omni/cockroachdb/catalog"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Dump writes db as the DDL that creates it.
func (*Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	text, err := catalog.DatabaseDefinition(db, catalog.DefinitionOptions{})
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, text)
	return err
}
