package driver

import (
	"context"
	"io"

	"github.com/bytebase/omni/elasticsearch/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Dump writes db as analysis.DatabaseDefinition does.
func (*Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	text, err := analysis.DatabaseDefinition(db)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, text)
	return err
}
