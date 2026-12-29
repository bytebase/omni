package driver

import (
	"context"
	"io"

	"github.com/bytebase/omni/clickhouse/deparse"
	metadatapb "github.com/bytebase/omni/metadata"
)

// Dump writes db as the DDL that creates it.
func (*Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	text, err := deparse.DatabaseDefinition(db)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, text)
	return err
}
