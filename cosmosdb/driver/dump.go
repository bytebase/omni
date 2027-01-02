package driver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	metadatapb "github.com/bytebase/omni/metadata"
)

// Dump writes db as the JSON body of the request that creates each container,
// POST /dbs/<database>/colls.
func (*Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	var out bytes.Buffer
	for _, schema := range db.GetSchemas() {
		for _, table := range schema.GetTables() {
			if table.GetCreateOptions() == "" {
				return fmt.Errorf("the metadata of container %s states no definition: sync it again", table.GetName())
			}
			if err := json.Indent(&out, []byte(table.GetCreateOptions()), "", "  "); err != nil {
				return fmt.Errorf("container %s: %w", table.GetName(), err)
			}
			out.WriteString("\n\n")
		}
	}
	_, err := w.Write(out.Bytes())
	return err
}
