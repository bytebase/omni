package driver

import (
	"context"
	"io"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift/catalog"
)

// Dump writes db as the statements that create its schemas and what they hold. It
// writes nothing for a datashare database, which its producer defines.
func (*Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	if db.GetDatashare() {
		return nil
	}
	text, err := catalog.DatabaseDefinition(db)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, text)
	return err
}
