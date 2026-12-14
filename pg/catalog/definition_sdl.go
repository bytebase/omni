package catalog

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"google.golang.org/protobuf/proto"
)

// writePrimaryKeyConstraintSDL writes a single primary key constraint SDL
func writePrimaryKeyConstraintSDL(out io.Writer, index *metadatapb.IndexMetadata) error {
	if index == nil || !index.Primary {
		return errors.New("invalid primary key constraint")
	}

	if _, err := io.WriteString(out, `CONSTRAINT "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" PRIMARY KEY (`); err != nil {
		return err
	}
	for i, expression := range index.Expressions {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, expression); err != nil {
			return err
		}
	}
	_, err := io.WriteString(out, metadataKeyColumnsEnd(index)+keyConstraintTail(index))
	return err
}

// writeUniqueKeyConstraintSDL writes a single unique key constraint SDL
func writeUniqueKeyConstraintSDL(out io.Writer, index *metadatapb.IndexMetadata) error {
	if index == nil || !index.Unique || index.Primary || !index.IsConstraint {
		return errors.New("invalid unique key constraint")
	}

	if _, err := io.WriteString(out, `CONSTRAINT "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" `+uniqueKeyword(index)+` (`); err != nil {
		return err
	}
	for i, expression := range index.Expressions {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, expression); err != nil {
			return err
		}
	}
	_, err := io.WriteString(out, metadataKeyColumnsEnd(index)+keyConstraintTail(index))
	return err
}

func databaseSDL(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var buf strings.Builder

	tablesMissingColumns := collectTables(metadata.Schemas, tableMissingColumnMetadata)
	tablesWithoutColumns := collectTables(metadata.Schemas, tableHasNoColumns)

	// Write CREATE SCHEMA statements first for non-public schemas
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		if err := writeSchema(&buf, schema); err != nil {
			return "", err
		}

		// Write schema comment if present
		if len(schema.Comment) > 0 {
			if err := writeSchemaCommentSDL(&buf, schema); err != nil {
				return "", err
			}
		}
	}

	// Write extensions (before enum types and tables as they might provide types used in definitions)
	for _, extension := range metadata.Extensions {
		if err := writeExtension(&buf, extension); err != nil {
			return "", err
		}
	}

	// Foreign data wrappers and servers are database objects, declared beside
	// the extensions that provide their handlers.
	for _, wrapper := range metadata.ForeignDataWrappers {
		if err := writeForeignDataWrapper(&buf, wrapper); err != nil {
			return "", err
		}
	}
	for _, server := range metadata.ForeignServers {
		if err := writeForeignServer(&buf, server); err != nil {
			return "", err
		}
	}

	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		for _, collation := range schema.Collations {
			if collation.SkipDump {
				continue
			}
			if err := writeCollation(&buf, schema.Name, collation); err != nil {
				return "", err
			}
		}
	}

	// Build a map of serial and identity sequences that should be skipped
	// Serial sequences are identified by checking if their owner columns match the serial pattern
	// Identity sequences are identified by checking if their owner columns have IdentityGeneration set
	skipSequences := make(map[string]bool)
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		for _, table := range schema.Tables {
			if table.SkipDump {
				continue
			}
			for _, column := range table.Columns {
				// Check for serial columns
				isSerial, _ := isSerialColumn(column, table.Name, schema.Sequences)
				if isSerial {
					// Extract the sequence name from the DEFAULT clause to match the exact sequence
					// This ensures we skip the correct sequence, especially when multiple sequences
					// claim ownership of the same column.
					sequenceName := extractSequenceNameFromNextval(column.Default)

					// Find the sequence that belongs to this serial column
					for _, sequence := range schema.Sequences {
						// Match by sequence name AND ownership to ensure we skip the exact sequence
						// referenced in the DEFAULT clause
						if sequence.Name == sequenceName && sequence.OwnerTable == table.Name && sequence.OwnerColumn == column.Name {
							sequenceKey := schema.Name + "." + sequence.Name
							skipSequences[sequenceKey] = true
							break
						}
					}
				}
				// Check for identity columns
				if isIdentityColumn(column) {
					// Find the sequence that belongs to this identity column
					for _, sequence := range schema.Sequences {
						if sequence.OwnerTable == table.Name && sequence.OwnerColumn == column.Name {
							sequenceKey := schema.Name + "." + sequence.Name
							skipSequences[sequenceKey] = true
							break
						}
					}
				}
			}
		}
	}

	// Write all enum types before sequences and tables
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		for _, enumType := range schema.EnumTypes {
			if enumType.SkipDump {
				continue
			}
			if err := writeEnum(&buf, schema.Name, enumType); err != nil {
				return "", err
			}
			if _, err := buf.WriteString(";\n\n"); err != nil {
				return "", err
			}

			// Write enum type comment if present
			if len(enumType.Comment) > 0 {
				if err := writeEnumComment(&buf, schema.Name, enumType); err != nil {
					return "", err
				}
			}
		}
	}

	// Write all composite types before sequences and tables.
	if err := writeCompositeTypesSection(&buf, collectCompositeTypes(metadata.Schemas)); err != nil {
		return "", err
	}
	if err := writeDomainsAndRangesSDL(&buf, collectTypes(metadata.Schemas)); err != nil {
		return "", err
	}
	tables := collectTableMap(metadata.Schemas)
	foreignPartitions := collectForeignPartitionIDs(metadata.Schemas, collectExternalTables(metadata.Schemas))

	// Write all sequences before tables to ensure they exist before any table references them.
	// Skip sequences that belong to serial or identity columns as they will be implicitly created.
	sequenceOwnershipMap := make(map[string][]*metadatapb.SequenceMetadata)

	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}

		for _, sequence := range schema.Sequences {
			if sequence.SkipDump {
				continue
			}
			// Skip sequences that belong to serial or identity columns
			sequenceKey := schema.Name + "." + sequence.Name
			if skipSequences[sequenceKey] {
				continue
			}
			if err := writeSequenceSDL(&buf, schema.Name, sequence); err != nil {
				return "", err
			}
			if _, err := buf.WriteString(";\n\n"); err != nil {
				return "", err
			}

			// Write sequence comment if present
			if len(sequence.Comment) > 0 {
				if err := writeSequenceCommentSDL(&buf, schema.Name, sequence); err != nil {
					return "", err
				}
			}

			// Track sequences with owners for later ownership establishment
			if sequence.OwnerTable != "" && sequence.OwnerColumn != "" {
				tableID := getObjectID(schema.Name, sequence.OwnerTable)
				sequenceOwnershipMap[tableID] = append(sequenceOwnershipMap[tableID], sequence)
			}
		}
	}

	// Build a map of sequences by table for easy lookup during table creation
	tableSequencesMap := make(map[string][]*metadatapb.SequenceMetadata)
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		for _, sequence := range schema.Sequences {
			if sequence.SkipDump {
				continue
			}
			if sequence.OwnerTable != "" {
				tableKey := schema.Name + "." + sequence.OwnerTable
				tableSequencesMap[tableKey] = append(tableSequencesMap[tableKey], sequence)
			}
		}
	}

	dumpedTables := make(map[string]bool)
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		for _, table := range schema.Tables {
			if !table.SkipDump {
				dumpedTables[getObjectID(schema.Name, table.Name)] = true
			}
		}
	}

	// writeTable writes a table and everything declared on it.
	writeTable := func(schemaName string, table *metadatapb.TableMetadata) error {
		// Get sequences for this table
		tableKey := schemaName + "." + table.Name
		tableSequences := tableSequencesMap[tableKey]

		// Write CREATE TABLE statement
		if err := writeCreateTableSDL(&buf, schemaName, table, tableSequences, tablesMissingColumns, tables); err != nil {
			return err
		}

		if _, err := buf.WriteString(";\n\n"); err != nil {
			return err
		}

		// Write the table's partitions before its indexes: a partition takes
		// the parent's indexes at its own creation, under names of the
		// server's making rather than the snapshot's.
		if err := writePartitionTablesSDL(&buf, schemaName, table); err != nil {
			return err
		}

		// Write table comment if present
		if len(table.Comment) > 0 {
			if err := writeTableCommentSDL(&buf, schemaName, table); err != nil {
				return err
			}
		}

		// Write column comments if present
		for _, column := range table.Columns {
			if len(column.Comment) > 0 {
				if err := writeColumnCommentSDL(&buf, schemaName, table.Name, column); err != nil {
					return err
				}
			}
		}

		if err := writeTableConstraintCommentsSDL(&buf, schemaName, table, tablesMissingColumns); err != nil {
			return err
		}

		// Write CREATE INDEX statements for non-constraint indexes
		if err := writeIndexesSDL(&buf, schemaName, table); err != nil {
			return err
		}

		// Write each partition's own indexes, attached to the parent's.
		if err := writePartitionIndexesSDL(&buf, schemaName, table); err != nil {
			return err
		}

		// Write index comments if present. Skip when the table has no
		// column metadata — its indexes were not emitted, so a COMMENT ON
		// INDEX would target a nonexistent index.
		if !tableMissingColumnMetadata(table) {
			for _, index := range table.Indexes {
				// A key constraint's comment is the constraint's, written above.
				if !index.Primary && !(index.Unique && index.IsConstraint) {
					if len(index.Comment) > 0 {
						if err := writeIndexCommentSDL(&buf, schemaName, index); err != nil {
							return err
						}
					}
				}
			}
		}

		// Write CREATE TRIGGER statements
		if err := writeTriggersSDL(&buf, schemaName, table); err != nil {
			return err
		}

		if err := writeRowSecurity(&buf, schemaName, table); err != nil {
			return err
		}

		// Write trigger comments if present. Skip when the table has no
		// column metadata — its triggers were not emitted.
		if !tableMissingColumnMetadata(table) {
			for _, trigger := range table.Triggers {
				if len(trigger.Comment) > 0 {
					if err := writeTriggerCommentSDL(&buf, schemaName, table.Name, trigger); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}

	// A table comes after the tables it inherits from and each table its
	// foreign keys reference, from any schema: CREATE TABLE ... INHERITS
	// names parents that exist, and SDL writes a foreign key inside its
	// table and allows no ALTER TABLE that adds one. A table pulls each such
	// table not written yet into its place, so the order is the snapshot's
	// wherever neither asks otherwise. A cycle of references cannot be
	// ordered, and such a snapshot does not restore from its SDL. A
	// partition is written with its parent (writePartitionTablesSDL).
	written := make(map[string]bool)
	var writeTableAfterReferenced func(schemaName string, table *metadatapb.TableMetadata) error
	writeTableAfterReferenced = func(schemaName string, table *metadatapb.TableMetadata) error {
		id := getObjectID(schemaName, table.Name)
		if written[id] {
			return nil
		}
		written[id] = true
		for _, ref := range sdlReferencedTables(table, tablesMissingColumns) {
			if !dumpedTables[ref.id] || written[ref.id] {
				continue
			}
			if err := writeTableAfterReferenced(ref.schema, tables[ref.id]); err != nil {
				return err
			}
		}
		return writeTable(schemaName, table)
	}

	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}

		// Write tables (sequences are already written above)
		for _, table := range schema.Tables {
			if table.SkipDump {
				continue
			}
			if err := writeTableAfterReferenced(schema.Name, table); err != nil {
				return "", err
			}
		}

		// Write ALTER SEQUENCE OWNED BY statements for sequences that have owners
		// but are not serial or identity sequences
		for _, sequence := range schema.Sequences {
			if sequence.SkipDump {
				continue
			}
			// Skip sequences that belong to serial or identity columns
			sequenceKey := schema.Name + "." + sequence.Name
			if skipSequences[sequenceKey] {
				continue
			}
			// Write ALTER SEQUENCE OWNED BY for sequences with owners. Skip
			// when the owning table has no columns; the OWNED BY clause
			// would reference a column absent from the dump.
			if sequence.OwnerTable != "" && sequence.OwnerColumn != "" &&
				!tablesWithoutColumns[getObjectID(schema.Name, sequence.OwnerTable)] {
				if err := writeAlterSequenceOwnedBy(&buf, schema.Name, sequence); err != nil {
					return "", err
				}
			}
		}

		if err := writeForeignTablesSDL(&buf, schema, foreignPartitions); err != nil {
			return "", err
		}

		// Write views after tables
		for _, view := range schema.Views {
			if view.SkipDump {
				continue
			}

			if err := writeViewSDL(&buf, schema.Name, view); err != nil {
				return "", err
			}

			if _, err := buf.WriteString(";\n\n"); err != nil {
				return "", err
			}

			// Write view comment if present
			if len(view.Comment) > 0 {
				if err := writeViewCommentSDL(&buf, schema.Name, view); err != nil {
					return "", err
				}
			}
			if err := writeRelationColumnCommentsSDL(&buf, schema.Name, view.Name, view.Columns); err != nil {
				return "", err
			}
		}

		// Write materialized views after views
		for _, materializedView := range schema.MaterializedViews {
			if materializedView.SkipDump {
				continue
			}

			if err := writeMaterializedViewSDL(&buf, schema.Name, materializedView); err != nil {
				return "", err
			}

			if _, err := buf.WriteString(";\n\n"); err != nil {
				return "", err
			}

			// Write materialized view comment if present
			if len(materializedView.Comment) > 0 {
				if err := writeMaterializedViewCommentSDL(&buf, schema.Name, materializedView); err != nil {
					return "", err
				}
			}
			if err := writeRelationColumnCommentsSDL(&buf, schema.Name, materializedView.Name, materializedView.Columns); err != nil {
				return "", err
			}

			// Write indexes on materialized view
			for _, index := range materializedView.Indexes {
				// Skip constraint-based indexes as they are part of table definition
				if index.Primary || index.IsConstraint {
					continue
				}

				if err := writeIndexSDL(&buf, schema.Name, materializedView.Name, index, false); err != nil {
					return "", err
				}
				if _, err := buf.WriteString(";\n\n"); err != nil {
					return "", err
				}

				// Write index comment if present
				if len(index.Comment) > 0 {
					if err := writeIndexCommentSDL(&buf, schema.Name, index); err != nil {
						return "", err
					}
				}
			}
		}

		// Write functions and procedures after materialized views
		for _, function := range schema.Functions {
			if function.SkipDump {
				continue
			}

			if err := writeFunctionSDL(&buf, schema.Name, function); err != nil {
				return "", err
			}

			if _, err := buf.WriteString(";\n\n"); err != nil {
				return "", err
			}

			// Write function comment if present
			if len(function.Comment) > 0 {
				if err := writeFunctionCommentSDL(&buf, schema.Name, function); err != nil {
					return "", err
				}
			}
		}
	}

	// Write event triggers (last, as they depend on functions)
	for _, eventTrigger := range metadata.EventTriggers {
		if eventTrigger.SkipDump {
			continue
		}
		if err := writeEventTrigger(&buf, eventTrigger); err != nil {
			return "", err
		}
	}

	return buf.String(), nil
}

// isSerialColumn checks if a column is a serial/bigserial/smallserial type based on its properties
// Serial pattern: integer/bigint/smallint + NOT NULL + nextval(sequence) default
// extractSequenceNameFromNextval returns the name, without its schema, of the
// sequence a nextval() default names.
func extractSequenceNameFromNextval(defaultValue string) string {
	_, name, _ := nextvalSequence(defaultValue)
	return name
}

func isSerialColumn(column *metadatapb.ColumnMetadata, tableName string, sequences []*metadatapb.SequenceMetadata) (isSerial bool, serialType string) {
	// Serial columns must be NOT NULL. A serial's NOT NULL is inheritable,
	// and PostgreSQL 18 refuses NO INHERIT beside it (42601): a column whose
	// constraint is NO INHERIT is written as what a serial expands to, its
	// sequence, a nextval() default and ALTER SEQUENCE ... OWNED BY, which
	// give the same column with the constraint NO INHERIT.
	if column.Nullable || column.NotNullNoInherit {
		return false, ""
	}

	// Serial columns must have a nextval() default
	if !strings.Contains(strings.ToLower(column.Default), "nextval(") {
		return false, ""
	}

	// Check type and map to serial type
	var expectedSerialType string
	switch strings.ToLower(column.Type) {
	case "integer":
		expectedSerialType = "serial"
	case "bigint":
		expectedSerialType = "bigserial"
	case "smallint":
		expectedSerialType = "smallserial"
	default:
		return false, ""
	}

	// IMPORTANT: Only treat as serial if the sequence is owned by this column
	// This prevents converting columns that use independent sequences to serial type
	sequenceName := extractSequenceNameFromNextval(column.Default)
	if sequenceName == "" {
		return false, ""
	}

	// Check if any sequence with this name is owned by this column, named and
	// set as the serial would make it; one that is not is written itself.
	for _, seq := range sequences {
		if seq.Name == sequenceName && seq.OwnerTable == tableName && seq.OwnerColumn == column.Name {
			if seq.Name != tableName+"_"+column.Name+"_seq" || !hasSerialSequenceOptions(seq, strings.ToLower(column.Type)) {
				return false, ""
			}
			return true, expectedSerialType
		}
	}

	// Sequence is not owned by this column, so don't convert to serial
	return false, ""
}

// hasSerialSequenceOptions reports whether seq has the options a serial
// column of colType gives its sequence. A snapshot without a cache size means
// the default.
func hasSerialSequenceOptions(seq *metadatapb.SequenceMetadata, colType string) bool {
	maxValue := map[string]string{"smallint": "32767", "integer": "2147483647", "bigint": "9223372036854775807"}[colType]
	return seq.DataType == colType && seq.Start == "1" && seq.MinValue == "1" && seq.MaxValue == maxValue &&
		seq.Increment == "1" && (seq.CacheSize == "1" || seq.CacheSize == "") && !seq.Cycle
}

// writeColumnSDL writes a single column definition to the output writer
// This function is extracted from writeCreateTableSDL to enable code reuse
// sequences parameter is optional and used to find identity sequences for the column
// tableName is used to verify sequence ownership for serial column detection
func writeColumnSDL(out io.Writer, column *metadatapb.ColumnMetadata, tableName string, sequences []*metadatapb.SequenceMetadata, keys map[string]bool) error {
	if _, err := io.WriteString(out, `"`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(column.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" `); err != nil {
		return err
	}

	// Check if this is an identity column
	if isIdentityColumn(column) {
		// Find the sequence for this identity column
		var identitySequence *metadatapb.SequenceMetadata
		for _, seq := range sequences {
			if seq.OwnerColumn == column.Name {
				identitySequence = seq
				break
			}
		}

		// Write type
		if _, err := io.WriteString(out, column.Type); err != nil {
			return err
		}

		// Write GENERATED ... AS IDENTITY
		if _, err := io.WriteString(out, " GENERATED "); err != nil {
			return err
		}
		if column.IdentityGeneration == metadatapb.ColumnMetadata_ALWAYS {
			if _, err := io.WriteString(out, "ALWAYS"); err != nil {
				return err
			}
		} else {
			if _, err := io.WriteString(out, "BY DEFAULT"); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, " AS IDENTITY"); err != nil {
			return err
		}

		if identitySequence != nil {
			if _, err := io.WriteString(out, identityOptionsSDL(column, identitySequence)); err != nil {
				return err
			}
		}

		// Identity columns are implicitly NOT NULL; a constraint of another
		// name is written. NO INHERIT conflicts with the identity (42601).
		_, err := io.WriteString(out, sdlImplicitNotNullName(tableName, column))
		return err
	}

	// Check if this is a serial column and convert it back to serial type
	isSerial, serialType := isSerialColumn(column, tableName, sequences)
	if isSerial {
		// Use serial type instead of integer + nextval + NOT NULL
		if _, err := io.WriteString(out, serialType); err != nil {
			return err
		}
		// Skip DEFAULT and NOT NULL as they are implicit in serial, unless
		// the constraint has another name.
		if _, err := io.WriteString(out, sdlImplicitNotNullName(tableName, column)); err != nil {
			return err
		}
	} else {
		// Normal column handling
		if _, err := io.WriteString(out, column.Type); err != nil {
			return err
		}

		if column.Generation != nil {
			storage := "STORED"
			if column.Generation.Type == metadatapb.GenerationMetadata_TYPE_VIRTUAL {
				storage = "VIRTUAL"
			}
			if _, err := fmt.Fprintf(out, " GENERATED ALWAYS AS (%s) %s", column.Generation.Expression, storage); err != nil {
				return err
			}
		} else if column.Default != "" {
			if _, err := io.WriteString(out, ` DEFAULT `); err != nil {
				return err
			}
			if _, err := io.WriteString(out, column.Default); err != nil {
				return err
			}
		}

		// A key column's NO INHERIT conflicts with the key the CREATE TABLE
		// declares (42601), which SDL cannot add after it.
		if _, err := io.WriteString(out, notNullStyle{table: tableName, keys: keys}.columnClause(column)); err != nil {
			return err
		}
	}

	if column.Collation != "" {
		if column.CollationSchema != "" {
			if _, err := fmt.Fprintf(out, ` COLLATE "%s"."%s"`, escapeIdentifier(column.CollationSchema), escapeIdentifier(column.Collation)); err != nil {
				return err
			}
		} else if _, err := fmt.Fprintf(out, ` COLLATE "%s"`, escapeIdentifier(column.Collation)); err != nil {
			return err
		}
	}

	return nil
}

// tables, keyed by getObjectID, holds the parents a table inherits from.
func writeCreateTableSDL(out io.Writer, schemaName string, table *metadatapb.TableMetadata, sequences []*metadatapb.SequenceMetadata, tablesMissingColumns map[string]bool, tables map[string]*metadatapb.TableMetadata) error {
	create := `CREATE TABLE "`
	if table.Unlogged {
		create = `CREATE UNLOGGED TABLE "`
	}
	if _, err := io.WriteString(out, create); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(table.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" (`); err != nil {
		return err
	}

	// first tracks whether any element has been written inside the parens so
	// the separator on constraints is suppressed when there are no columns.
	first := true
	writeItemSep := func() error {
		if first {
			first = false
			_, err := io.WriteString(out, "\n    ")
			return err
		}
		_, err := io.WriteString(out, ",\n    ")
		return err
	}

	// Write columns
	declared := sdlColumns(table, tables)
	keys := keyColumns(table.Indexes)
	for _, column := range declared {
		if err := writeItemSep(); err != nil {
			return err
		}
		if err := writeColumnSDL(out, column, table.Name, sequences, keys); err != nil {
			return err
		}
	}
	if !tableMissingColumnMetadata(table) {
		for _, constraint := range append(ownNotNullsOfInheritedColumns(table, declared, tables, true), sdlNotValidNotNulls(table.Columns)...) {
			if err := writeItemSep(); err != nil {
				return err
			}
			if _, err := io.WriteString(out, constraint); err != nil {
				return err
			}
		}
	}

	// Write table constraints
	if err := writeTableConstraintsSDL(out, table, writeItemSep, tablesMissingColumns, tables); err != nil {
		return err
	}

	if _, err := io.WriteString(out, "\n)"); err != nil {
		return err
	}
	if err := writeInheritsClause(out, table.Inherits); err != nil {
		return err
	}

	if !tableMissingColumnMetadata(table) && partitionKeyReported(table.Partitions) {
		if _, err := io.WriteString(out, " PARTITION BY "); err != nil {
			return err
		}
		if _, err := io.WriteString(out, table.Partitions[0].Expression); err != nil {
			return err
		}
	}
	_, err := io.WriteString(out, formatWithClause(table.StorageParameters))
	return err
}

// sdlImplicitNotNullName names the NOT NULL constraint an identity or serial
// column makes for itself, when the snapshot gives it another name than the
// default.
func sdlImplicitNotNullName(tableName string, column *metadatapb.ColumnMetadata) string {
	if column.Nullable || column.NotNullConstraintName == "" || column.NotNullConstraintName == makePGObjectName(tableName, column.Name, "not_null") {
		return ""
	}
	return notNullConstraintClause(tableName, column, " NOT NULL", false)
}

// sdlNotValidNotNulls are the NOT VALID NOT NULL constraints of a table's
// columns, which an SDL, having no ALTER TABLE, declares in its CREATE TABLE
// as table constraints: CONSTRAINT name NOT NULL col [NO INHERIT] NOT
// VALID. LoadSDL keeps them NOT VALID (markSDLNotValidNotNulls).
func sdlNotValidNotNulls(columns []*metadatapb.ColumnMetadata) []string {
	var clauses []string
	for _, column := range columns {
		if column.Nullable || column.NotNullConstraintName == "" || !column.NotNullNotValidated || column.NotNullInherited {
			continue
		}
		body := fmt.Sprintf(` NOT NULL "%s"`, escapeIdentifier(column.Name))
		clauses = append(clauses, namedNotNullConstraint(column, body, column.NotNullNoInherit)+" NOT VALID")
	}
	return clauses
}

// sdlColumns is the columns a table's SDL declares: its own, and each it only
// inherits but whose default or NOT NULL it changed, which SDL, having no ALTER
// TABLE for them, declares as its own. A dropped inherited default is declared
// DEFAULT NULL, which overrides the parents' as no default would not. A NOT
// NULL constraint the snapshot names is declared as a table constraint
// instead (ownNotNullsOfInheritedColumns), which leaves the column inherited.
func sdlColumns(table *metadatapb.TableMetadata, tables map[string]*metadatapb.TableMetadata) []*metadatapb.ColumnMetadata {
	var columns []*metadatapb.ColumnMetadata
	for _, column := range table.Columns {
		if !column.Inherited {
			columns = append(columns, withoutInheritedDefault(table, column, tables))
			continue
		}
		parentDefault, parentNotNull, known := inheritedColumnProperties(table.Inherits, column.Name, tables)
		// A named constraint is no reason to declare the column.
		named := column.NotNullConstraintName != ""
		if named {
			parentNotNull = true
		}
		if !known {
			if column.Default != "" || !column.Nullable && !named {
				columns = append(columns, column)
			}
			continue
		}
		if column.Default == parentDefault && (column.Nullable || parentNotNull) && !parentDefaultsConflict(table.Inherits, column.Name, tables) {
			continue
		}
		if column.Default == "" && parentDefault != "" {
			column = proto.CloneOf(column)
			column.Default = "NULL"
		}
		columns = append(columns, column)
	}
	return columns
}

// writeDomainsAndRangesSDL writes the domains and range types among types,
// each after the types it is declared over.
func writeDomainsAndRangesSDL(b *strings.Builder, types []qualifiedType) error {
	for _, t := range orderTypes(types) {
		switch {
		case t.Domain != nil:
			name := fmt.Sprintf(`"%s"."%s"`, escapeIdentifier(t.Schema), escapeIdentifier(t.Domain.Name))
			writeCreateDomain(b, name, t.Domain, true)
			b.WriteString(";\n\n")
			writeDomainComments(b, name, t.Domain)
		case t.RangeType != nil:
			if err := writeRangeType(b, t.Schema, t.RangeType, true); err != nil {
				return err
			}
		default:
		}
	}
	return nil
}

// writeForeignTablesSDL writes a schema's foreign tables with their comments and
// triggers. A foreign table that is a partition is written with its parent.
func writeForeignTablesSDL(out io.Writer, schema *metadatapb.SchemaMetadata, foreignPartitions map[string]bool) error {
	for _, table := range schema.ExternalTables {
		if table.SkipDump || foreignPartitions[getObjectID(schema.Name, table.Name)] {
			continue
		}
		if err := writeForeignTable(out, schema.Name, table, table.CheckConstraints, true); err != nil {
			return err
		}
		if err := writeForeignTableComment(out, schema.Name, table); err != nil {
			return err
		}
		if err := writeRelationColumnCommentsSDL(out, schema.Name, table.Name, table.Columns); err != nil {
			return err
		}
		for _, check := range table.CheckConstraints {
			if len(check.Comment) > 0 {
				if err := writeConstraintComment(out, schema.Name, table.Name, check.Name, check.Comment); err != nil {
					return err
				}
			}
		}
		if err := writeNotNullComments(out, schema.Name, table.Name, table.Columns, nil); err != nil {
			return err
		}
		for _, trigger := range table.Triggers {
			if trigger.SkipDump {
				continue
			}
			if err := writeTriggerSDL(out, schema.Name, table.Name, trigger); err != nil {
				return err
			}
			if _, err := io.WriteString(out, ";\n\n"); err != nil {
				return err
			}
			if err := writeTriggerCommentSDL(out, schema.Name, table.Name, trigger); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeRelationColumnCommentsSDL(out io.Writer, schemaName, relation string, columns []*metadatapb.ColumnMetadata) error {
	for _, column := range columns {
		if len(column.Comment) > 0 {
			if err := writeColumnCommentSDL(out, schemaName, relation, column); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeTableConstraintCommentsSDL writes the comments of the key, check,
// exclusion and foreign key constraints the table's definition declares.
func writeTableConstraintCommentsSDL(out io.Writer, schemaName string, table *metadatapb.TableMetadata, tablesMissingColumns map[string]bool) error {
	if tableMissingColumnMetadata(table) {
		return nil
	}
	for _, index := range table.Indexes {
		if index.Comment != "" && (index.Primary || index.Unique && index.IsConstraint) {
			if err := writeConstraintComment(out, schemaName, table.Name, index.Name, index.Comment); err != nil {
				return err
			}
		}
	}
	for _, check := range table.CheckConstraints {
		if check.Comment != "" {
			if err := writeConstraintComment(out, schemaName, table.Name, check.Name, check.Comment); err != nil {
				return err
			}
		}
	}
	if err := writeExcludeConstraintComments(out, schemaName, table.Name, table.ExcludeConstraints); err != nil {
		return err
	}
	for _, fk := range table.ForeignKeys {
		if fk.Comment != "" && !tablesMissingColumns[getObjectID(fk.ReferencedSchema, fk.ReferencedTable)] {
			if err := writeConstraintComment(out, schemaName, table.Name, fk.Name, fk.Comment); err != nil {
				return err
			}
		}
	}
	return writeNotNullComments(out, schemaName, table.Name, table.Columns, nil)
}

// collectTableMap maps every table of schemas by getObjectID.
func collectTableMap(schemas []*metadatapb.SchemaMetadata) map[string]*metadatapb.TableMetadata {
	tables := make(map[string]*metadatapb.TableMetadata)
	for _, schema := range schemas {
		for _, table := range schema.Tables {
			tables[getObjectID(schema.Name, table.Name)] = table
		}
	}
	return tables
}

// sdlTableRef names a table by its schema and its getObjectID.
type sdlTableRef struct {
	schema, id string
}

// sdlReferencedTables returns the tables table's CREATE TABLE names: the
// parents its INHERITS lists, in their order, then the tables referenced by
// the foreign keys writeTableConstraintsSDL writes for it, in the order of
// its keys.
func sdlReferencedTables(table *metadatapb.TableMetadata, tablesMissingColumns map[string]bool) []sdlTableRef {
	var refs []sdlTableRef
	for _, parent := range table.Inherits {
		refs = append(refs, sdlTableRef{schema: parent.Schema, id: getObjectID(parent.Schema, parent.Table)})
	}
	if tableMissingColumnMetadata(table) {
		return refs
	}
	for _, fk := range table.ForeignKeys {
		id := getObjectID(fk.ReferencedSchema, fk.ReferencedTable)
		if tablesMissingColumns[id] {
			continue
		}
		refs = append(refs, sdlTableRef{schema: fk.ReferencedSchema, id: id})
	}
	return refs
}

func writeTableConstraintsSDL(out io.Writer, table *metadatapb.TableMetadata, writeSep func() error, tablesMissingColumns map[string]bool, tables map[string]*metadatapb.TableMetadata) error {
	if tableMissingColumnMetadata(table) {
		// Constraints would reference columns absent from the dump.
		return nil
	}

	// Write primary key constraint
	for _, index := range table.Indexes {
		if index.Primary {
			if err := writeSep(); err != nil {
				return err
			}
			if err := writePrimaryKeyConstraintSDL(out, index); err != nil {
				return err
			}
		}
	}

	// Write unique constraints
	for _, index := range table.Indexes {
		if index.Unique && !index.Primary && index.IsConstraint {
			if err := writeSep(); err != nil {
				return err
			}
			if err := writeUniqueKeyConstraintSDL(out, index); err != nil {
				return err
			}
		}
	}

	// Write check constraints
	for _, check := range localChecks(table.CheckConstraints) {
		if err := writeSep(); err != nil {
			return err
		}
		if err := writeCheckConstraintSDL(out, check); err != nil {
			return err
		}
	}

	// Write EXCLUDE constraints
	for _, exclude := range table.ExcludeConstraints {
		if err := writeSep(); err != nil {
			return err
		}
		if err := writeExcludeConstraintSDL(out, exclude); err != nil {
			return err
		}
	}

	// Write foreign key constraints. Skip foreign keys whose referenced
	// table has no column metadata; the REFERENCES clause would name
	// columns absent from the dump.
	for _, fk := range table.ForeignKeys {
		if tablesMissingColumns[getObjectID(fk.ReferencedSchema, fk.ReferencedTable)] {
			continue
		}
		if err := writeSep(); err != nil {
			return err
		}
		if err := writeForeignKeyConstraintSDL(out, fk, metadataPeriodFK(fk, tables)); err != nil {
			return err
		}
	}

	return nil
}

func writeIndexesSDL(out io.Writer, schemaName string, table *metadatapb.TableMetadata) error {
	if tableMissingColumnMetadata(table) {
		// Indexes would reference columns absent from the dump.
		return nil
	}
	for _, index := range table.Indexes {
		// Skip indexes that are constraints (primary key, unique constraints)
		// These are already handled in the CREATE TABLE statement
		if index.Primary || index.IsConstraint {
			continue
		}

		if err := writeIndexSDL(out, schemaName, table.Name, index, len(table.Partitions) > 0); err != nil {
			return err
		}

		if _, err := io.WriteString(out, ";\n\n"); err != nil {
			return err
		}
	}
	return nil
}

func writeIndexSDL(out io.Writer, schemaName string, tableName string, index *metadatapb.IndexMetadata, useOnlyClause bool) error {
	return writeIndexInternal(out, schemaName, tableName, index, useOnlyClause, false)
}

// sdltable is the part of a table a partition's definition needs: the name it
// is a partition of, the columns a snapshot without the partition's bound falls
// back to, and the constraints its partitions inherit instead of listing,
// NOT NULL ones by column.
type sdltable struct {
	schema   string
	name     string
	columns  []*metadatapb.ColumnMetadata
	checks   []*metadatapb.CheckConstraintMetadata
	excludes []*metadatapb.ExcludeConstraintMetadata
	notNulls map[string]*metadatapb.NotNullConstraintMetadata
}

// partitionKeyReported reports whether a snapshot says what a partitioned
// table's key is. Sync records the key on each of the table's partitions, so a
// snapshot holds it for all of them or none.
func partitionKeyReported(partitions []*metadatapb.TablePartitionMetadata) bool {
	return len(partitions) > 0 && partitions[0].GetExpression() != ""
}

// partitionOfParent reports whether the snapshot can write a partition as
// PARTITION OF its parent: sync records on each partition the key it inherits
// and the bound it holds, and without both LoadMetadata installs it as a plain
// table.
func partitionOfParent(partition *metadatapb.TablePartitionMetadata) bool {
	return partition.GetExpression() != "" && partition.GetValue() != ""
}

// writePartitionTablesSDL writes t's partitions, each as CREATE TABLE ...
// PARTITION OF its parent, parents before children: a partition takes its
// parent's columns, so listing them again would only repeat what CREATE TABLE
// PARTITION OF derives.
func writePartitionTablesSDL(out io.Writer, schemaName string, table *metadatapb.TableMetadata) error {
	if tableMissingColumnMetadata(table) {
		// The partition's definition would name columns the snapshot lacks.
		return nil
	}
	return writePartitionsSDL(out, schemaName, sdltable{
		schema:   schemaName,
		name:     table.Name,
		columns:  table.Columns,
		checks:   table.CheckConstraints,
		excludes: table.ExcludeConstraints,
		notNulls: columnNotNulls(table.Columns),
	}, table.Partitions)
}

func writePartitionsSDL(out io.Writer, parentSchema string, parent sdltable, partitions []*metadatapb.TablePartitionMetadata) error {
	for _, partition := range partitions {
		schema := partitionSchemaName(parentSchema, partition)
		if err := writePartitionSDL(out, schema, parent, partition); err != nil {
			return err
		}
		if len(partition.Comment) > 0 {
			if err := writePartitionCommentSDL(out, schema, partition); err != nil {
				return err
			}
		}
		for _, nn := range partition.NotNullConstraints {
			if nn.Comment != "" {
				if err := writeConstraintComment(out, schema, partition.Name, nn.Name, nn.Comment); err != nil {
					return err
				}
			}
		}
		if err := writePartitionsSDL(out, schema, sdltable{
			schema:   schema,
			name:     partition.Name,
			columns:  parent.columns,
			checks:   partition.CheckConstraints,
			excludes: partition.ExcludeConstraints,
			notNulls: partitionNotNulls(parent.notNulls, partition),
		}, partition.Subpartitions); err != nil {
			return err
		}
	}
	return nil
}

func writePartitionSDL(out io.Writer, schemaName string, parent sdltable, partition *metadatapb.TablePartitionMetadata) error {
	if !partitionOfParent(partition) {
		// A snapshot that holds no bound for the partition, or none of the key
		// it inherits, cannot say what the partition holds; the parent's
		// columns make it the plain table LoadMetadata installs from the same
		// snapshot.
		columns := parent.columns
		if len(partition.NotNullConstraints) > 0 {
			columns = partitionColumns(parent.columns, partitionNotNulls(parent.notNulls, partition))
		}
		if err := writeCreateTableSDL(out, schemaName, &metadatapb.TableMetadata{
			Name:               partition.Name,
			Columns:            columns,
			CheckConstraints:   partition.CheckConstraints,
			ExcludeConstraints: partition.ExcludeConstraints,
			StorageParameters:  partition.StorageParameters,
		}, nil, nil, nil); err != nil {
			return err
		}
		_, err := io.WriteString(out, ";\n\n")
		return err
	}

	if _, err := fmt.Fprintf(out, `CREATE TABLE "%s"."%s" PARTITION OF "%s"."%s"`, escapeIdentifier(schemaName), escapeIdentifier(partition.Name), escapeIdentifier(parent.schema), escapeIdentifier(parent.name)); err != nil {
		return err
	}
	if err := writePartitionElementsSDL(out, parent, partition); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, " %s", partition.Value); err != nil {
		return err
	}
	// A partition's own key is the expression its subpartitions report.
	if partitionKeyReported(partition.Subpartitions) {
		if _, err := fmt.Fprintf(out, " PARTITION BY %s", partition.Subpartitions[0].Expression); err != nil {
			return err
		}
	}
	_, err := io.WriteString(out, formatWithClause(partition.StorageParameters)+";\n\n")
	return err
}

// writePartitionElementsSDL writes the element list of a partition's CREATE
// TABLE ... PARTITION OF: the constraints the partition does not inherit, which
// are the ones named unlike its parent's, any key it holds alone, and the NOT
// NULL constraints PARTITION OF does not give it (partitionNotNullElementsSDL).
func writePartitionElementsSDL(out io.Writer, parent sdltable, partition *metadatapb.TablePartitionMetadata) error {
	inherited := make(map[string]bool, len(parent.checks)+len(parent.excludes))
	for _, check := range parent.checks {
		inherited[check.Name] = true
	}
	for _, exclude := range parent.excludes {
		inherited[exclude.Name] = true
	}

	first := true
	writeItemSep := func() error {
		if first {
			first = false
			_, err := io.WriteString(out, " (\n    ")
			return err
		}
		_, err := io.WriteString(out, ",\n    ")
		return err
	}

	// A partition can hold a primary key or unique constraint of its own, which
	// a snapshot records among its indexes with no parent's index to attach it
	// to; the parent's copies are attached and come with PARTITION OF. An
	// EXCLUDE constraint is written below, and a unique index that backs no
	// constraint is written as the index it is.
	for _, index := range partition.Indexes {
		if index.ParentIndexName != "" || (!index.Primary && !(index.Unique && index.IsConstraint)) {
			continue
		}
		if err := writeItemSep(); err != nil {
			return err
		}
		if index.Primary {
			if err := writePrimaryKeyConstraintSDL(out, index); err != nil {
				return err
			}
			continue
		}
		if err := writeUniqueKeyConstraintSDL(out, index); err != nil {
			return err
		}
	}
	for _, check := range partition.CheckConstraints {
		if inherited[check.Name] {
			continue
		}
		if err := writeItemSep(); err != nil {
			return err
		}
		if err := writeCheckConstraintSDL(out, check); err != nil {
			return err
		}
	}
	for _, exclude := range partition.ExcludeConstraints {
		if inherited[exclude.Name] {
			continue
		}
		if err := writeItemSep(); err != nil {
			return err
		}
		if err := writeExcludeConstraintSDL(out, exclude); err != nil {
			return err
		}
	}
	for _, element := range partitionNotNullElementsSDL(parent, partition) {
		if err := writeItemSep(); err != nil {
			return err
		}
		if _, err := io.WriteString(out, element); err != nil {
			return err
		}
	}

	if first {
		return nil
	}
	_, err := io.WriteString(out, "\n)")
	return err
}

// partitionNotNullElementsSDL are the elements a partition's CREATE TABLE ...
// PARTITION OF writes for the NOT NULL constraints the snapshot records for it
// (PostgreSQL 18). PARTITION OF gives a partition a valid copy of each of its
// parent's under the parent's name, and LoadSDL makes the copy of a NOT VALID
// one NOT VALID (markSDLNotValidNotNulls), so those need none. A valid one
// under another name, on a column the parent leaves nullable, NO INHERIT, or a
// valid copy of the parent's NOT VALID one is written on its column,
// "col" [CONSTRAINT name] NOT NULL [NO INHERIT], which PostgreSQL 12 to 17
// take, naming it unless the name is the partition's default. The copy is
// then the partition's own (conislocal), which neither PostgreSQL nor the
// metadata holds apart for a partition. A NOT VALID one of the partition's
// own is the table constraint CONSTRAINT name NOT NULL col NOT VALID, which
// LoadSDL keeps NOT VALID. A column of the partition's primary key, which the
// elements declare beside it, is written inheritable, as a table's is: the
// key refuses a NO INHERIT one (42601), and SDL has no ALTER to make it so
// after.
func partitionNotNullElementsSDL(parent sdltable, partition *metadatapb.TablePartitionMetadata) []string {
	var out []string
	keys := keyColumns(partition.Indexes)
	for _, nn := range partition.NotNullConstraints {
		inherited, ok := parent.notNulls[nn.Column]
		copied := ok && inherited.Name == nn.Name && !nn.NoInherit
		body := fmt.Sprintf(` NOT NULL "%s"`, escapeIdentifier(nn.Column))
		column := &metadatapb.ColumnMetadata{Name: nn.Column, NotNullConstraintName: nn.Name}
		switch {
		case nn.NotValidated && copied && inherited.NotValidated:
		case nn.NotValidated:
			out = append(out, namedNotNullConstraint(column, body, nn.NoInherit)+" NOT VALID")
		case copied && !inherited.NotValidated:
		default:
			out = append(out, fmt.Sprintf(`"%s"%s`, escapeIdentifier(nn.Column), notNullConstraintClause(partition.Name, column, " NOT NULL", nn.NoInherit && !keys[nn.Column])))
		}
	}
	return out
}

// writePartitionIndexesSDL writes the indexes of each partition and attaches
// each to the parent's index it belongs to: a partitioned index is one index
// per partition, and only the attachment makes the parent's complete. A key
// constraint is written with the partition's definition instead.
func writePartitionIndexesSDL(out io.Writer, schemaName string, table *metadatapb.TableMetadata) error {
	if tableMissingColumnMetadata(table) {
		// The partitions were not written, so no table holds their indexes.
		return nil
	}
	return writeSubPartitionIndexesSDL(out, schemaName, table.Partitions)
}

func writeSubPartitionIndexesSDL(out io.Writer, parentSchema string, partitions []*metadatapb.TablePartitionMetadata) error {
	for _, partition := range partitions {
		schema := partitionSchemaName(parentSchema, partition)
		for _, index := range partition.Indexes {
			if index.Primary || index.IsConstraint {
				continue
			}
			if err := writeIndexSDL(out, schema, partition.Name, index, len(partition.Subpartitions) > 0); err != nil {
				return err
			}
			if _, err := io.WriteString(out, ";\n\n"); err != nil {
				return err
			}
			if len(index.Comment) > 0 {
				if err := writeIndexCommentSDL(out, schema, index); err != nil {
					return err
				}
			}
			if err := writeAttachIndex(out, schema, index); err != nil {
				return err
			}
		}
		if err := writeSubPartitionIndexesSDL(out, schema, partition.Subpartitions); err != nil {
			return err
		}
	}
	return nil
}

func writeViewSDL(out io.Writer, schemaName string, view *metadatapb.ViewMetadata) error {
	if _, err := io.WriteString(out, `CREATE VIEW "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" AS `); err != nil {
		return err
	}

	// The view definition should already include the SELECT statement
	definition := strings.TrimSpace(view.Definition)
	// Remove trailing semicolon if present
	definition = strings.TrimSuffix(definition, ";")
	if view.CheckOption != "" {
		definition += "\n  WITH " + view.CheckOption + " CHECK OPTION"
	}

	_, err := io.WriteString(out, definition)
	return err
}

func writeMaterializedViewSDL(out io.Writer, schemaName string, view *metadatapb.MaterializedViewMetadata) error {
	if _, err := io.WriteString(out, `CREATE MATERIALIZED VIEW "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"`+formatWithClause(view.StorageParameters)+` AS `); err != nil {
		return err
	}

	// The materialized view definition should already include the SELECT statement
	definition := strings.TrimSpace(view.Definition)
	// Remove trailing semicolon if present
	definition = strings.TrimSuffix(definition, ";")

	_, err := io.WriteString(out, definition)
	return err
}

func writeFunctionSDL(out io.Writer, _ string, function *metadatapb.FunctionMetadata) error {
	// The function definition should already include the complete CREATE FUNCTION statement
	definition := strings.TrimSpace(function.Definition)
	// Remove trailing semicolon if present
	definition = strings.TrimSuffix(definition, ";")

	_, err := io.WriteString(out, definition)
	return err
}

func writeSequenceSDL(out io.Writer, schemaName string, sequence *metadatapb.SequenceMetadata) error {
	create := "CREATE SEQUENCE"
	if sequence.Unlogged {
		create = "CREATE UNLOGGED SEQUENCE"
	}
	if _, err := fmt.Fprintf(out, "%s \"%s\".\"%s\"", create, escapeIdentifier(schemaName), escapeIdentifier(sequence.Name)); err != nil {
		return err
	}

	// Add data type (always output for consistency with non-SDL format)
	if sequence.DataType != "" {
		if _, err := fmt.Fprintf(out, " AS %s", sequence.DataType); err != nil {
			return err
		}
	}

	// Add START WITH (always output for consistency with non-SDL format)
	if sequence.Start != "" {
		if _, err := fmt.Fprintf(out, " START WITH %s", sequence.Start); err != nil {
			return err
		}
	}

	// Add INCREMENT BY (always output for consistency with non-SDL format)
	if sequence.Increment != "" {
		if _, err := fmt.Fprintf(out, " INCREMENT BY %s", sequence.Increment); err != nil {
			return err
		}
	}

	// Add MINVALUE (always output for consistency with non-SDL format)
	if sequence.MinValue != "" {
		if _, err := fmt.Fprintf(out, " MINVALUE %s", sequence.MinValue); err != nil {
			return err
		}
	}

	// Add MAXVALUE (always output for consistency with non-SDL format)
	if sequence.MaxValue != "" {
		if _, err := fmt.Fprintf(out, " MAXVALUE %s", sequence.MaxValue); err != nil {
			return err
		}
	}

	// Add CYCLE/NO CYCLE (always output for consistency with non-SDL format)
	if sequence.Cycle {
		if _, err := io.WriteString(out, " CYCLE"); err != nil {
			return err
		}
	} else {
		if _, err := io.WriteString(out, " NO CYCLE"); err != nil {
			return err
		}
	}

	// Add CACHE (new field to match non-SDL format)
	if sequence.CacheSize != "" {
		if _, err := fmt.Fprintf(out, " CACHE %s", sequence.CacheSize); err != nil {
			return err
		}
	}

	return nil
}

// writeCheckConstraintSDL writes a single check constraint SDL
func writeCheckConstraintSDL(out io.Writer, check *metadatapb.CheckConstraintMetadata) error {
	if _, err := io.WriteString(out, `CONSTRAINT "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(check.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" CHECK `); err != nil {
		return err
	}
	if _, err := io.WriteString(out, check.Expression); err != nil {
		return err
	}
	return nil
}

func writeExcludeConstraintSDL(out io.Writer, exclude *metadatapb.ExcludeConstraintMetadata) error {
	if _, err := io.WriteString(out, `CONSTRAINT "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(exclude.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" `); err != nil {
		return err
	}
	// Expression already includes "EXCLUDE USING ..." prefix
	if _, err := io.WriteString(out, exclude.Expression); err != nil {
		return err
	}
	return nil
}

// writeForeignKeyConstraintSDL writes a single foreign key constraint SDL
func writeForeignKeyConstraintSDL(out io.Writer, fk *metadatapb.ForeignKeyMetadata, period bool) error {
	if _, err := io.WriteString(out, `CONSTRAINT "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(fk.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" FOREIGN KEY (`); err != nil {
		return err
	}
	for i, column := range fk.Columns {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
			if period && i == len(fk.Columns)-1 {
				if _, err := io.WriteString(out, "PERIOD "); err != nil {
					return err
				}
			}
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(column)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, ") REFERENCES "); err != nil {
		return err
	}

	// Always add schema qualifier according to project principle
	if fk.ReferencedSchema != "" {
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(fk.ReferencedSchema)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `".`); err != nil {
			return err
		}
	}

	if _, err := io.WriteString(out, `"`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(fk.ReferencedTable)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" ("); err != nil {
		return err
	}
	for i, column := range fk.ReferencedColumns {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
			if period && i == len(fk.ReferencedColumns)-1 {
				if _, err := io.WriteString(out, "PERIOD "); err != nil {
					return err
				}
			}
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(column)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, ")"); err != nil {
		return err
	}

	// MATCH SIMPLE is the default; FULL and PARTIAL are written, as a
	// definition writes them.
	if fk.MatchType == "FULL" || fk.MatchType == "PARTIAL" {
		if _, err := io.WriteString(out, " MATCH "+fk.MatchType); err != nil {
			return err
		}
	}

	// Add ON DELETE clause if specified
	if fk.OnDelete != "" && fk.OnDelete != "NO ACTION" {
		if _, err := io.WriteString(out, " ON DELETE "); err != nil {
			return err
		}
		if _, err := io.WriteString(out, fk.OnDelete); err != nil {
			return err
		}
	}

	// Add ON UPDATE clause if specified
	if fk.OnUpdate != "" && fk.OnUpdate != "NO ACTION" {
		if _, err := io.WriteString(out, " ON UPDATE "); err != nil {
			return err
		}
		if _, err := io.WriteString(out, fk.OnUpdate); err != nil {
			return err
		}
	}
	_, err := io.WriteString(out, deferrableClause(fk.Deferrable, fk.InitiallyDeferred)+notEnforcedClause(fk.GetNotEnforced()))
	return err
}

func writeMaterializedViewCommentSDL(out io.Writer, schemaName string, view *metadatapb.MaterializedViewMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON MATERIALIZED VIEW "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(view.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeSchemaCommentSDL(out io.Writer, schema *metadatapb.SchemaMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON SCHEMA "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(schema.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeTableCommentSDL(out io.Writer, schemaName string, table *metadatapb.TableMetadata) error {
	return writeRelationCommentSDL(out, schemaName, table.Name, table.Comment)
}

func writePartitionCommentSDL(out io.Writer, schemaName string, partition *metadatapb.TablePartitionMetadata) error {
	return writeRelationCommentSDL(out, schemaName, partition.Name, partition.Comment)
}

func writeRelationCommentSDL(out io.Writer, schemaName string, table string, text string) error {
	if _, err := io.WriteString(out, `COMMENT ON TABLE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(text)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeColumnCommentSDL(out io.Writer, schemaName, tableName string, column *metadatapb.ColumnMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON COLUMN "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(tableName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(column.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(column.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeViewCommentSDL(out io.Writer, schemaName string, view *metadatapb.ViewMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON VIEW "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(view.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeFunctionCommentSDL(out io.Writer, schemaName string, function *metadatapb.FunctionMetadata) error {
	// Determine if this is a PROCEDURE or FUNCTION by checking the definition
	objectType := "FUNCTION"
	if isDefinitionProcedure(function.Definition) {
		objectType = "PROCEDURE"
	}

	if _, err := io.WriteString(out, "COMMENT ON "+objectType+" \""); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `".`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, functionCommentTarget(function)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, ` IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(function.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeSequenceCommentSDL(out io.Writer, schemaName string, sequence *metadatapb.SequenceMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON SEQUENCE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(sequence.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeIndexCommentSDL(out io.Writer, schemaName string, index *metadatapb.IndexMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON INDEX "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(index.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeTriggersSDL(out io.Writer, schemaName string, table *metadatapb.TableMetadata) error {
	if tableMissingColumnMetadata(table) {
		// Trigger definitions (UPDATE OF, WHEN clauses) can reference
		// columns absent from the dump.
		return nil
	}
	for _, trigger := range table.Triggers {
		if trigger.SkipDump {
			continue
		}

		if err := writeTriggerSDL(out, schemaName, table.Name, trigger); err != nil {
			return err
		}

		if _, err := io.WriteString(out, ";\n\n"); err != nil {
			return err
		}
	}
	return nil
}

func writeTriggerSDL(out io.Writer, _ /* schemaName */, _ /* tableName */ string, trigger *metadatapb.TriggerMetadata) error {
	// For PostgreSQL, trigger.Body holds the complete CREATE TRIGGER statement.
	_, err := io.WriteString(out, trigger.Body)
	return err
}

func writeTriggerCommentSDL(out io.Writer, schemaName, tableName string, trigger *metadatapb.TriggerMetadata) error {
	if len(trigger.Comment) == 0 {
		return nil
	}

	if _, err := io.WriteString(out, `COMMENT ON TRIGGER "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(trigger.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" ON "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schemaName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(tableName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(trigger.Comment)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

// identityOptionsSDL writes the options of an identity column's sequence that
// differ from the ones PostgreSQL derives, as " (START WITH 7 CYCLE)", so a
// synced schema and its SDL load the same sequence.
//
// pg: src/backend/commands/sequence.c — init_params
func identityOptionsSDL(column *metadatapb.ColumnMetadata, seq *metadatapb.SequenceMetadata) string {
	typeName := seq.GetDataType()
	if typeName == "" {
		typeName = column.GetType()
	}
	var lo, hi int64
	var known bool
	switch strings.ToLower(typeName) {
	case "smallint", "int2":
		lo, hi, known = math.MinInt16, math.MaxInt16, true
	case "integer", "int", "int4":
		lo, hi, known = math.MinInt32, math.MaxInt32, true
	case "bigint", "int8":
		lo, hi, known = math.MinInt64, math.MaxInt64, true
	}
	increment := seq.GetIncrement()
	descending := strings.HasPrefix(increment, "-")
	minValue, maxValue, start := "1", strconv.FormatInt(hi, 10), seq.GetMinValue()
	if descending {
		minValue, maxValue, start = strconv.FormatInt(lo, 10), "-1", seq.GetMaxValue()
	}
	var opts []string
	if v := seq.GetStart(); v != "" && v != start {
		opts = append(opts, "START WITH "+v)
	}
	if increment != "" && increment != "1" {
		opts = append(opts, "INCREMENT BY "+increment)
	}
	if v := seq.GetMinValue(); v != "" && (!known || v != minValue) {
		opts = append(opts, "MINVALUE "+v)
	}
	if v := seq.GetMaxValue(); v != "" && (!known || v != maxValue) {
		opts = append(opts, "MAXVALUE "+v)
	}
	if v := seq.GetCacheSize(); v != "" && v != "1" {
		opts = append(opts, "CACHE "+v)
	}
	if seq.GetCycle() {
		opts = append(opts, "CYCLE")
	}
	if len(opts) == 0 {
		return ""
	}
	return " (" + strings.Join(opts, " ") + ")"
}
