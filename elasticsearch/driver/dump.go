package driver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"

	metadatapb "github.com/bytebase/omni/metadata"
)

// Dump writes db as the Dev Console requests that create its indices, each with
// its aliases, mappings and settings. A data stream is named in a comment.
func (*Driver) Dump(_ context.Context, w io.Writer, db *metadatapb.DatabaseSchemaMetadata) error {
	var out bytes.Buffer
	for _, schema := range db.GetSchemas() {
		for _, table := range schema.GetTables() {
			if table.GetSkipDump() {
				fmt.Fprintf(&out, "# data stream %s is left out\n\n", table.GetName())
				continue
			}
			if table.GetCreateOptions() == "" {
				return fmt.Errorf("the metadata of index %s states no definition: sync it again", table.GetName())
			}
			fmt.Fprintf(&out, "PUT /%s\n", url.PathEscape(table.GetName()))
			if err := json.Indent(&out, []byte(table.GetCreateOptions()), "", "  "); err != nil {
				return fmt.Errorf("index %s: %w", table.GetName(), err)
			}
			out.WriteString("\n\n")
		}
	}
	_, err := w.Write(out.Bytes())
	return err
}
