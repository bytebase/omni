// Package deparse renders synced Spanner metadata back into GoogleSQL DDL, and
// attaches to it the statements a server states.
package deparse

import (
	"errors"
	"fmt"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

var errNoStatement = errors.New("its statement is not in the metadata")

// DatabaseDefinition renders a synced database as the statements that create it,
// which AttachStatements stored, in the order the server states them. That order
// puts an object after the ones it needs, but for a foreign key: the server
// states one inside its table, which may come before the table it references. The
// foreign keys of such a table are written last.
//
// An object the metadata does not hold, or marks skip_dump, is left out with its
// statements. One without a statement is an error.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	schemas := map[string]bool{"": true}
	for _, schema := range metadata.GetSchemas() {
		schemas[strings.ToLower(schema.GetName())] = !schema.GetSkipDump()
	}
	objects := dumpedObjects(metadata)
	statements := make(map[objectKey]string, len(objects))
	for _, o := range objects {
		statements[o.key()] = *o.statement
	}

	var b, foreignKeys strings.Builder
	written := make(map[objectKey]bool, len(objects))
	for _, s := range metadata.GetStatements() {
		key := newKey(s.GetObjectType(), s.GetSchema(), s.GetName())
		created, held := statements[key]
		if !schemas[key.schema] || inMetadata(s.GetObjectType()) && !held {
			continue
		}
		statement := s.GetStatement()
		if statement == "" {
			statement = created
			written[key] = true
		}
		if statement == "" {
			return "", missing(s.GetObjectType(), s.GetSchema(), s.GetName())
		}
		if s.GetObjectType() == "TABLE" {
			create, alters, references := splitForeignKeys(statement)
			for _, reference := range references {
				if !written[reference] {
					statement = create
					for _, alter := range alters {
						foreignKeys.WriteString(alter + ";\n")
					}
					break
				}
			}
		}
		b.WriteString(statement + ";\n")
	}
	for _, o := range objects {
		if !written[o.key()] {
			return "", missing(o.objectType, o.schema, o.name)
		}
	}
	return b.String() + foreignKeys.String(), nil
}

// missing is the error for an object no statement creates.
func missing(objectType, schema, name string) error {
	if schema != "" {
		name = strings.TrimSuffix(schema+"."+name, ".")
	}
	return fmt.Errorf("%s %s: %w", strings.ToLower(objectType), name, errNoStatement)
}
