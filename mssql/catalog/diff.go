package catalog

import (
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/analysis"
	mssqlparser "github.com/bytebase/omni/mssql/parser"
)

// DiffAction says what happened to an object between two snapshots.
type DiffAction string

const (
	DiffCreate DiffAction = "CREATE"
	DiffDrop   DiffAction = "DROP"
	DiffAlter  DiffAction = "ALTER"
)

// SchemaDiffEntry describes a schema that was added, dropped, or altered.
type SchemaDiffEntry struct {
	Action     DiffAction
	SchemaName string
	OldSchema  *metadata.SchemaMetadata
	NewSchema  *metadata.SchemaMetadata
}

// TableDiffEntry describes a table change. A table's columns, indexes, foreign
// keys, checks and triggers are compared only for an altered table.
type TableDiffEntry struct {
	Action     DiffAction
	SchemaName string
	TableName  string
	OldTable   *metadata.TableMetadata
	NewTable   *metadata.TableMetadata

	Columns     []*ColumnDiffEntry
	Indexes     []*IndexDiffEntry
	ForeignKeys []*ForeignKeyDiffEntry
	Checks      []*CheckConstraintDiffEntry
	Triggers    []*TriggerDiffEntry
}

// ColumnDiffEntry describes a column change.
type ColumnDiffEntry struct {
	Action    DiffAction
	OldColumn *metadata.ColumnMetadata
	NewColumn *metadata.ColumnMetadata
	// collationChanged reports, for an altered column, that its collation
	// changes once an omitted COLLATE resolves to the database's default.
	collationChanged bool
}

// IndexDiffEntry describes an index or key constraint change.
type IndexDiffEntry struct {
	Action   DiffAction
	OldIndex *metadata.IndexMetadata
	NewIndex *metadata.IndexMetadata
}

// ForeignKeyDiffEntry describes a foreign key change.
type ForeignKeyDiffEntry struct {
	Action        DiffAction
	OldForeignKey *metadata.ForeignKeyMetadata
	NewForeignKey *metadata.ForeignKeyMetadata
}

// CheckConstraintDiffEntry describes a check constraint change.
type CheckConstraintDiffEntry struct {
	Action             DiffAction
	OldCheckConstraint *metadata.CheckConstraintMetadata
	NewCheckConstraint *metadata.CheckConstraintMetadata
}

// TriggerDiffEntry describes a trigger change.
type TriggerDiffEntry struct {
	Action     DiffAction
	OldTrigger *metadata.TriggerMetadata
	NewTrigger *metadata.TriggerMetadata
}

// SynonymDiffEntry describes a synonym change.
type SynonymDiffEntry struct {
	Action      DiffAction
	SchemaName  string
	SynonymName string
	OldSynonym  *metadata.SynonymMetadata
	NewSynonym  *metadata.SynonymMetadata
}

// ViewDiffEntry describes a view change.
type ViewDiffEntry struct {
	Action     DiffAction
	SchemaName string
	ViewName   string
	OldView    *metadata.ViewMetadata
	NewView    *metadata.ViewMetadata
}

// FunctionDiffEntry describes a function change.
type FunctionDiffEntry struct {
	Action       DiffAction
	SchemaName   string
	FunctionName string
	OldFunction  *metadata.FunctionMetadata
	NewFunction  *metadata.FunctionMetadata
}

// ProcedureDiffEntry describes a procedure change.
type ProcedureDiffEntry struct {
	Action        DiffAction
	SchemaName    string
	ProcedureName string
	OldProcedure  *metadata.ProcedureMetadata
	NewProcedure  *metadata.ProcedureMetadata
}

// SequenceDiffEntry describes a sequence change.
type SequenceDiffEntry struct {
	Action       DiffAction
	SchemaName   string
	SequenceName string
	OldSequence  *metadata.SequenceMetadata
	NewSequence  *metadata.SequenceMetadata
}

// UserDefinedTypeDiffEntry describes a user-defined type change. SQL Server
// cannot alter a type, so the migration drops and creates an altered one.
type UserDefinedTypeDiffEntry struct {
	Action     DiffAction
	SchemaName string
	TypeName   string
	OldType    *metadata.UserDefinedTypeMetadata
	NewType    *metadata.UserDefinedTypeMetadata
}

// SchemaDiff holds every difference between two catalog states.
type SchemaDiff struct {
	DatabaseName     string
	Schemas          []*SchemaDiffEntry
	Tables           []*TableDiffEntry
	Views            []*ViewDiffEntry
	Synonyms         []*SynonymDiffEntry
	Functions        []*FunctionDiffEntry
	Procedures       []*ProcedureDiffEntry
	Sequences        []*SequenceDiffEntry
	UserDefinedTypes []*UserDefinedTypeDiffEntry
}

// IsEmpty reports whether the two snapshots differ in nothing the migration
// generator models.
func (d *SchemaDiff) IsEmpty() bool {
	return len(d.Schemas) == 0 &&
		len(d.Tables) == 0 &&
		len(d.Views) == 0 &&
		len(d.Synonyms) == 0 &&
		len(d.Functions) == 0 &&
		len(d.Procedures) == 0 &&
		len(d.Sequences) == 0 &&
		len(d.UserDefinedTypes) == 0
}

// Diff compares from and to. from is the current state and to is the desired one.
func Diff(from, to *Catalog) *SchemaDiff {
	diff := &SchemaDiff{DatabaseName: to.DatabaseName()}
	// The migration runs on from's database, so a column written without
	// COLLATE on either side takes from's default collation. A desired state
	// parsed from SQL text knows none, so the synced side supplies it.
	collation := from.collation
	if collation == "" {
		collation = to.collation
	}

	for _, name := range sortedSchemaNames(from.schemas) {
		oldSchema := from.schemaByName[name]
		if peerSchema(to, from, name) == nil {
			diff.Schemas = append(diff.Schemas, &SchemaDiffEntry{
				Action:     DiffDrop,
				SchemaName: name,
				OldSchema:  oldSchema,
			})
			if oldSchema != nil {
				addDroppedSchemaObjects(diff, name, oldSchema)
			}
		}
	}

	for _, name := range sortedSchemaNames(to.schemas) {
		newSchema := to.schemaByName[name]
		if newSchema == nil {
			continue
		}
		oldSchema := peerSchema(from, to, name)
		if oldSchema == nil {
			diff.Schemas = append(diff.Schemas, &SchemaDiffEntry{
				Action:     DiffCreate,
				SchemaName: name,
				NewSchema:  newSchema,
			})
			addNewSchemaObjects(diff, name, newSchema)
			continue
		}
		if oldSchema.Comment != newSchema.Comment {
			diff.Schemas = append(diff.Schemas, &SchemaDiffEntry{
				Action:     DiffAlter,
				SchemaName: name,
				OldSchema:  oldSchema,
				NewSchema:  newSchema,
			})
		}
		compareSchemaObjects(diff, name, oldSchema, newSchema, collation, from, to)
	}
	keepImpliedHistoryTables(diff, from, to)

	sortDiff(diff)
	return diff
}

// keepImpliedHistoryTables keeps the history table of a table the target
// still versions with it, though the target does not state the history table
// itself, as a desired state that only names it in HISTORY_TABLE does not:
// dropping it would lose the history.
func keepImpliedHistoryTables(diff *SchemaDiff, from, to *Catalog) {
	implied := make(map[string]bool)
	impliedSchemas := make(map[string]bool)
	for _, schema := range to.schemas {
		for _, table := range schema.Tables {
			if historySchema, historyTable := impliedHistoryTable(from, to, schema.Name, table); historyTable != "" {
				implied[strings.ToLower(historySchema+"."+historyTable)] = true
				impliedSchemas[strings.ToLower(historySchema)] = true
			}
		}
	}
	diff.Tables = slices.DeleteFunc(diff.Tables, func(tableDiff *TableDiffEntry) bool {
		return tableDiff.Action == DiffDrop && implied[strings.ToLower(tableDiff.SchemaName+"."+tableDiff.TableName)]
	})
	diff.Schemas = slices.DeleteFunc(diff.Schemas, func(schemaDiff *SchemaDiffEntry) bool {
		return schemaDiff.Action == DiffDrop && impliedSchemas[strings.ToLower(schemaDiff.SchemaName)]
	})
}

// impliedHistoryTable returns the history table of a target table that the
// target versions with it but does not state, or "".
func impliedHistoryTable(from, to *Catalog, schemaName string, table *metadata.TableMetadata) (string, string) {
	period := table.GetSystemTime()
	if !period.GetSystemVersioning() {
		return "", ""
	}
	historySchema, historyTable := period.HistorySchema, period.HistoryTable
	if historyTable == "" {
		source := from.GetTable(schemaName, table.Name).GetSystemTime()
		historySchema, historyTable = source.GetHistorySchema(), source.GetHistoryTable()
	}
	if historyTable == "" || to.GetTable(historySchema, historyTable) != nil || from.GetTable(historySchema, historyTable) == nil {
		return "", ""
	}
	return historySchema, historyTable
}

func peerSchema(target, peer *Catalog, name string) *metadata.SchemaMetadata {
	if schema := target.schemaByName[name]; schema != nil {
		return schema
	}
	targetFold := target.schemasByFold[normalize(name)]
	peerFold := peer.schemasByFold[normalize(name)]
	if len(targetFold) == 1 && len(peerFold) == 1 {
		return targetFold[0]
	}
	return nil
}

// addDroppedSchemaObjects turns a removed schema into object-level drops, so
// the dependency-ordered drop phases empty it before DROP SCHEMA runs and
// every foreign key sees its own drop.
func addDroppedSchemaObjects(diff *SchemaDiff, schemaName string, schema *metadata.SchemaMetadata) {
	for _, name := range sortedTableNames(schema) {
		table := tableByName(schema, name)
		if table != nil && !table.GetSkipDump() {
			diff.Tables = append(diff.Tables, &TableDiffEntry{
				Action:     DiffDrop,
				SchemaName: schemaName,
				TableName:  name,
				OldTable:   table,
			})
		}
	}
	for _, name := range sortedViewNames(schema) {
		view := viewByName(schema, name)
		if view != nil && !view.GetSkipDump() {
			diff.Views = append(diff.Views, &ViewDiffEntry{
				Action:     DiffDrop,
				SchemaName: schemaName,
				ViewName:   name,
				OldView:    view,
			})
		}
	}
	for _, function := range schema.GetFunctions() {
		if function.GetSkipDump() {
			continue
		}
		name := function.Signature
		if name == "" {
			name = function.Name
		}
		diff.Functions = append(diff.Functions, &FunctionDiffEntry{
			Action:       DiffDrop,
			SchemaName:   schemaName,
			FunctionName: name,
			OldFunction:  function,
		})
	}
	for _, name := range sortedProcedureNames(schema) {
		procedure := procedureByName(schema, name)
		if procedure != nil && !procedure.SkipDump {
			diff.Procedures = append(diff.Procedures, &ProcedureDiffEntry{
				Action:        DiffDrop,
				SchemaName:    schemaName,
				ProcedureName: name,
				OldProcedure:  procedure,
			})
		}
	}
	for _, synonym := range schema.Synonyms {
		diff.Synonyms = append(diff.Synonyms, &SynonymDiffEntry{
			Action:      DiffDrop,
			SchemaName:  schemaName,
			SynonymName: synonym.Name,
			OldSynonym:  synonym,
		})
	}
	for _, sequence := range schema.GetSequences() {
		if sequence.GetSkipDump() {
			continue
		}
		diff.Sequences = append(diff.Sequences, &SequenceDiffEntry{
			Action:       DiffDrop,
			SchemaName:   schemaName,
			SequenceName: sequence.Name,
			OldSequence:  sequence,
		})
	}
	for _, userType := range schema.UserDefinedTypes {
		diff.UserDefinedTypes = append(diff.UserDefinedTypes, &UserDefinedTypeDiffEntry{Action: DiffDrop, SchemaName: schemaName, TypeName: userType.Name, OldType: userType})
	}
}

func addNewSchemaObjects(diff *SchemaDiff, schemaName string, schema *metadata.SchemaMetadata) {
	for _, name := range sortedTableNames(schema) {
		table := tableByName(schema, name)
		if table != nil && !table.GetSkipDump() {
			diff.Tables = append(diff.Tables, &TableDiffEntry{
				Action:     DiffCreate,
				SchemaName: schemaName,
				TableName:  name,
				NewTable:   table,
			})
		}
	}
	for _, name := range sortedViewNames(schema) {
		view := viewByName(schema, name)
		if view != nil && !view.GetSkipDump() {
			diff.Views = append(diff.Views, &ViewDiffEntry{
				Action:     DiffCreate,
				SchemaName: schemaName,
				ViewName:   name,
				NewView:    view,
			})
		}
	}
	for _, synonym := range schema.Synonyms {
		diff.Synonyms = append(diff.Synonyms, &SynonymDiffEntry{Action: DiffCreate, SchemaName: schemaName, SynonymName: synonym.Name, NewSynonym: synonym})
	}
	for _, function := range schema.GetFunctions() {
		if function.GetSkipDump() {
			continue
		}
		name := function.Signature
		if name == "" {
			name = function.Name
		}
		diff.Functions = append(diff.Functions, &FunctionDiffEntry{
			Action:       DiffCreate,
			SchemaName:   schemaName,
			FunctionName: name,
			NewFunction:  function,
		})
	}
	for _, name := range sortedProcedureNames(schema) {
		procedure := procedureByName(schema, name)
		if procedure != nil && !procedure.SkipDump {
			diff.Procedures = append(diff.Procedures, &ProcedureDiffEntry{
				Action:        DiffCreate,
				SchemaName:    schemaName,
				ProcedureName: name,
				NewProcedure:  procedure,
			})
		}
	}
	for _, sequence := range schema.GetSequences() {
		if sequence.GetSkipDump() {
			continue
		}
		diff.Sequences = append(diff.Sequences, &SequenceDiffEntry{
			Action:       DiffCreate,
			SchemaName:   schemaName,
			SequenceName: sequence.Name,
			NewSequence:  sequence,
		})
	}
	for _, userType := range schema.UserDefinedTypes {
		diff.UserDefinedTypes = append(diff.UserDefinedTypes, &UserDefinedTypeDiffEntry{Action: DiffCreate, SchemaName: schemaName, TypeName: userType.Name, NewType: userType})
	}
}

func compareSchemaObjects(diff *SchemaDiff, schemaName string, oldSchema, newSchema *metadata.SchemaMetadata, collation string, from, to *Catalog) {
	for _, name := range sortedTableNames(oldSchema) {
		oldTable := tableByName(oldSchema, name)
		if newTable := tableByName(newSchema, name); newTable == nil {
			if oldTable != nil && !oldTable.GetSkipDump() {
				diff.Tables = append(diff.Tables, &TableDiffEntry{
					Action:     DiffDrop,
					SchemaName: schemaName,
					TableName:  name,
					OldTable:   oldTable,
				})
			}
		}
	}
	for _, name := range sortedTableNames(newSchema) {
		newTable := tableByName(newSchema, name)
		if newTable == nil || newTable.GetSkipDump() {
			continue
		}
		oldTable := tableByName(oldSchema, name)
		if oldTable == nil {
			diff.Tables = append(diff.Tables, &TableDiffEntry{
				Action:     DiffCreate,
				SchemaName: schemaName,
				TableName:  name,
				NewTable:   newTable,
			})
			continue
		}
		if oldTable.GetSkipDump() {
			continue
		}
		if tableDiff := compareTableDetails(schemaName, name, oldTable, newTable, collation); tableDiff != nil {
			diff.Tables = append(diff.Tables, tableDiff)
		}
	}

	compareViews(diff, schemaName, oldSchema, newSchema)
	compareSynonyms(diff, schemaName, oldSchema, newSchema)
	compareFunctions(diff, schemaName, oldSchema, newSchema)
	compareProcedures(diff, schemaName, oldSchema, newSchema)
	compareSequences(diff, schemaName, oldSchema, newSchema, from, to)
	compareUserDefinedTypes(diff, schemaName, oldSchema, newSchema, collation)
}

func compareUserDefinedTypes(diff *SchemaDiff, schemaName string, oldSchema, newSchema *metadata.SchemaMetadata, collation string) {
	for _, oldType := range oldSchema.UserDefinedTypes {
		if userDefinedTypeByName(newSchema, oldType.Name) == nil {
			diff.UserDefinedTypes = append(diff.UserDefinedTypes, &UserDefinedTypeDiffEntry{Action: DiffDrop, SchemaName: schemaName, TypeName: oldType.Name, OldType: oldType})
		}
	}
	for _, newType := range newSchema.UserDefinedTypes {
		oldType := userDefinedTypeByName(oldSchema, newType.Name)
		switch {
		case oldType == nil:
			diff.UserDefinedTypes = append(diff.UserDefinedTypes, &UserDefinedTypeDiffEntry{Action: DiffCreate, SchemaName: schemaName, TypeName: newType.Name, NewType: newType})
		case !userDefinedTypesEqual(oldType, newType, collation):
			diff.UserDefinedTypes = append(diff.UserDefinedTypes, &UserDefinedTypeDiffEntry{Action: DiffAlter, SchemaName: schemaName, TypeName: newType.Name, OldType: oldType, NewType: newType})
		}
	}
}

func compareTableDetails(schemaName, tableName string, oldTable, newTable *metadata.TableMetadata, collation string) *TableDiffEntry {
	tableDiff := &TableDiffEntry{
		Action:     DiffAlter,
		SchemaName: schemaName,
		TableName:  tableName,
		OldTable:   oldTable,
		NewTable:   newTable,
	}
	hasChanges := false
	if changes := compareColumns(oldTable, newTable, collation); len(changes) > 0 {
		tableDiff.Columns = changes
		hasChanges = true
	}
	if changes := compareIndexes(oldTable, newTable); len(changes) > 0 {
		tableDiff.Indexes = changes
		hasChanges = true
	}
	if changes := compareForeignKeys(oldTable.ForeignKeys, newTable.ForeignKeys); len(changes) > 0 {
		tableDiff.ForeignKeys = changes
		hasChanges = true
	}
	if changes := compareCheckConstraints(oldTable.CheckConstraints, newTable.CheckConstraints); len(changes) > 0 {
		tableDiff.Checks = changes
		hasChanges = true
	}
	if changes := compareTriggers(oldTable.Triggers, newTable.Triggers); len(changes) > 0 {
		tableDiff.Triggers = changes
		hasChanges = true
	}
	if oldTable.Comment != newTable.Comment || oldTable.DataCompression != newTable.DataCompression {
		hasChanges = true
	}
	if !periodsEqual(oldTable.SystemTime, newTable.SystemTime) || !versioningEqual(oldTable.SystemTime, newTable.SystemTime) {
		hasChanges = true
	}
	if !hasChanges {
		return nil
	}
	return tableDiff
}

// periodsEqual compares two tables' PERIOD FOR SYSTEM_TIME columns.
func periodsEqual(a, b *metadata.SystemTimeMetadata) bool {
	if a == nil || b == nil {
		return a == b
	}
	return strings.EqualFold(a.StartColumn, b.StartColumn) && strings.EqualFold(a.EndColumn, b.EndColumn)
}

// versioningEqual compares two tables' SYSTEM_VERSIONING. A history table
// left unnamed, which the server names itself, matches any.
func versioningEqual(a, b *metadata.SystemTimeMetadata) bool {
	if a.GetSystemVersioning() != b.GetSystemVersioning() {
		return false
	}
	if !a.GetSystemVersioning() {
		return true
	}
	if a.HistoryTable != "" && b.HistoryTable != "" &&
		(!strings.EqualFold(a.HistorySchema, b.HistorySchema) || !strings.EqualFold(a.HistoryTable, b.HistoryTable)) {
		return false
	}
	return strings.EqualFold(a.HistoryRetentionPeriod, b.HistoryRetentionPeriod)
}

func compareColumns(oldTable, newTable *metadata.TableMetadata, collation string) []*ColumnDiffEntry {
	var changes []*ColumnDiffEntry
	for _, oldColumn := range statedColumns(oldTable) {
		if columnByName(newTable, oldColumn.Name) == nil {
			changes = append(changes, &ColumnDiffEntry{Action: DiffDrop, OldColumn: oldColumn})
		}
	}
	for _, newColumn := range statedColumns(newTable) {
		oldColumn := columnByName(oldTable, newColumn.Name)
		if oldColumn == nil {
			changes = append(changes, &ColumnDiffEntry{Action: DiffCreate, NewColumn: newColumn})
			continue
		}
		if !columnsEqual(oldColumn, newColumn, collation) {
			changes = append(changes, &ColumnDiffEntry{
				Action:           DiffAlter,
				OldColumn:        oldColumn,
				NewColumn:        newColumn,
				collationChanged: collationChanged(oldColumn, newColumn, columnCollationDefault(oldColumn, newColumn, collation)),
			})
		}
	}
	return changes
}

// effectiveCollation is the collation SQL Server stores for a column: its own,
// or the database's default when it was written without COLLATE. Empty when
// neither is known.
func effectiveCollation(column *metadata.ColumnMetadata, collation string) string {
	if column.Collation != "" {
		return column.Collation
	}
	return collation
}

// collationsDiffer reports a collation difference the diff can prove. An
// omitted COLLATE against an explicit one is no difference while the
// database's default is unknown.
func collationsDiffer(a, b *metadata.ColumnMetadata, collation string) bool {
	ac, bc := effectiveCollation(a, collation), effectiveCollation(b, collation)
	return ac != "" && bc != "" && !strings.EqualFold(ac, bc)
}

// collationChanged reports whether the migration must treat an altered
// column's collation as changing, which rebuilds the indexes and keys on it.
// While the database's default is unknown, an omitted COLLATE against an
// explicit one may be a change, so it counts as one.
func collationChanged(a, b *metadata.ColumnMetadata, collation string) bool {
	ac, bc := effectiveCollation(a, collation), effectiveCollation(b, collation)
	if ac != "" && bc != "" {
		return !strings.EqualFold(ac, bc)
	}
	return a.Collation != b.Collation
}

// columnCollationDefault is the collation an omitted COLLATE resolves to for
// the pair: the database's default, or none for a computed column, which
// takes its expression's collation.
func columnCollationDefault(a, b *metadata.ColumnMetadata, collation string) string {
	if isComputedColumnType(a.Type) || isComputedColumnType(b.Type) {
		return ""
	}
	return collation
}

func columnsEqual(a, b *metadata.ColumnMetadata, collation string) bool {
	collation = columnCollationDefault(a, b, collation)
	if isComputedColumnType(a.Type) || isComputedColumnType(b.Type) {
		if !computedTypesEqual(a.Type, b.Type) {
			return false
		}
	} else if !typesEqual(a.Type, b.Type) {
		return false
	}
	if a.Nullable != b.Nullable {
		return false
	}
	if !expressionsEqual(a.Default, b.Default) {
		return false
	}
	if a.Comment != b.Comment || a.CharacterSet != b.CharacterSet {
		return false
	}
	if collationsDiffer(a, b, collation) {
		return false
	}
	if a.OnUpdate != b.OnUpdate || a.DefaultOnNull != b.DefaultOnNull {
		return false
	}
	if !generationEqual(a.Generation, b.Generation) {
		return false
	}
	if a.IsIdentity != b.IsIdentity || a.IdentityGeneration != b.IdentityGeneration ||
		a.IdentitySeed != b.IdentitySeed || a.IdentityIncrement != b.IdentityIncrement {
		return false
	}
	if (a.Srid == nil) != (b.Srid == nil) || a.GetSrid() != b.GetSrid() {
		return false
	}
	return a.IsInvisible == b.IsInvisible && a.IsSparse == b.IsSparse && a.IsRowguidcol == b.IsRowguidcol && !maskChanged(a, b)
}

// columnMask is the MASKED clause of a column, or "".
func columnMask(column *metadata.ColumnMetadata) string {
	for _, clause := range column.GetClauses() {
		if strings.HasPrefix(clause, "MASKED ") {
			return clause
		}
	}
	return ""
}

// maskChanged reports whether to states another mask than from. A column that
// states none can come from SQL or an older sync, where its mask is unknown, so
// it never drops one.
func maskChanged(from, to *metadata.ColumnMetadata) bool {
	return columnMask(to) != "" && columnMask(from) != columnMask(to)
}

func typesEqual(a, b string) bool {
	return normalizeType(a) == normalizeType(b)
}

// normalizeType canonicalizes SQL Server built-in type names, synonyms, and
// implicit default parameters (for example datetime2 -> datetime2(7),
// decimal -> decimal(18,0), decimal(10) -> decimal(10,0), float -> float(53),
// real -> real(24), varchar -> varchar(1)).
func normalizeType(value string) string {
	value = strings.Join(strings.Fields(strings.ToLower(value)), "")
	if value == "" {
		return ""
	}
	base, params := value, ""
	if open := strings.IndexByte(value, '('); open >= 0 && strings.HasSuffix(value, ")") {
		base = value[:open]
		params = value[open:]
	}
	if len(base) >= 2 && base[0] == '[' && base[len(base)-1] == ']' && !strings.Contains(base, ".") {
		unbracketed := base[1 : len(base)-1]
		if isBuiltinSQLServerType(unbracketed) {
			base = unbracketed
		}
	}
	switch base {
	case "integer":
		base = "int"
	case "dec":
		base = "decimal"
	case "character":
		base = "char"
	case "charactervarying", "charvarying":
		base = "varchar"
	case "nationalchar", "nationalcharacter":
		base = "nchar"
	case "nationalcharvarying", "nationalcharactervarying":
		base = "nvarchar"
	case "binaryvarying":
		base = "varbinary"
	case "doubleprecision":
		if params == "" {
			return "float(53)"
		}
	}

	switch base {
	case "datetime2", "datetimeoffset", "time":
		if params == "" {
			return base + "(7)"
		}
	case "decimal", "numeric":
		if params == "" {
			return base + "(18,0)"
		}
		inner := params[1 : len(params)-1]
		if !strings.Contains(inner, ",") && inner != "" {
			return base + "(" + inner + ",0)"
		}
	case "float":
		if params == "" {
			return "float(53)"
		}
		inner := params[1 : len(params)-1]
		if n, err := strconv.Atoi(inner); err == nil {
			if n >= 1 && n <= 24 {
				return "real(24)"
			}
			if n >= 25 && n <= 53 {
				return "float(53)"
			}
		}
	case "real":
		if params == "" {
			return "real(24)"
		}
	case "char", "nchar", "varchar", "nvarchar", "binary", "varbinary":
		if params == "" {
			return base + "(1)"
		}
	}
	return base + params
}

// isAliasType reports whether a column type names a user-defined type. The
// type carries its own collation, and SQL Server refuses COLLATE on it (Msg 452).
func isAliasType(columnType string) bool {
	base, _, _ := strings.Cut(strings.ToLower(columnType), "(")
	base = strings.Trim(strings.Join(strings.Fields(base), ""), "[]")
	return base != "" && !isComputedColumnType(columnType) && !isBuiltinSQLServerType(base)
}

func isBuiltinSQLServerType(name string) bool {
	switch name {
	case "bigint", "int", "integer", "smallint", "tinyint", "bit",
		"decimal", "dec", "numeric", "money", "smallmoney",
		"float", "real", "doubleprecision",
		"date", "time", "datetime", "datetime2", "smalldatetime", "datetimeoffset",
		"char", "character", "varchar", "charactervarying", "charvarying", "text",
		"nchar", "nationalchar", "nationalcharacter", "nvarchar", "nationalcharvarying", "nationalcharactervarying", "ntext",
		"binary", "varbinary", "binaryvarying", "image",
		"uniqueidentifier", "xml", "sql_variant", "timestamp", "rowversion",
		"hierarchyid", "geometry", "geography", "sysname":
		return true
	default:
		return false
	}
}

func generationEqual(a, b *metadata.GenerationMetadata) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Type == b.Type && expressionsEqual(a.Expression, b.Expression)
}

func compareIndexes(oldTable, newTable *metadata.TableMetadata) []*IndexDiffEntry {
	var changes []*IndexDiffEntry
	oldIndexes := oldTable.GetIndexes()
	newIndexes := newTable.GetIndexes()
	for _, oldIndex := range oldIndexes {
		if indexByName(newTable, oldIndex.Name) == nil {
			changes = append(changes, &IndexDiffEntry{Action: DiffDrop, OldIndex: oldIndex})
		}
	}
	for _, newIndex := range newIndexes {
		oldIndex := indexByName(oldTable, newIndex.Name)
		if oldIndex == nil {
			changes = append(changes, &IndexDiffEntry{Action: DiffCreate, NewIndex: newIndex})
			continue
		}
		if !indexesEqual(oldIndex, newIndex) {
			changes = append(changes,
				&IndexDiffEntry{Action: DiffDrop, OldIndex: oldIndex},
				&IndexDiffEntry{Action: DiffCreate, NewIndex: newIndex},
			)
		} else if !strings.EqualFold(oldIndex.DataCompression, newIndex.DataCompression) || oldIndex.Comment != newIndex.Comment || newIndex.Disabled && !oldIndex.Disabled {
			// A rebuild changes the compression in place, and a comment and
			// disabling the index change by themselves. One the target does not
			// disable may come from an older sync, which does not say.
			changes = append(changes, &IndexDiffEntry{Action: DiffAlter, OldIndex: oldIndex, NewIndex: newIndex})
		}
	}
	return changes
}

// viewIndexListsEqual matches two views' indexes by name.
func viewIndexListsEqual(a, b []*metadata.IndexMetadata) bool {
	if len(a) != len(b) {
		return false
	}
	byName := make(map[string]*metadata.IndexMetadata, len(a))
	for _, index := range a {
		byName[strings.ToLower(index.Name)] = index
	}
	for _, index := range b {
		old, ok := byName[strings.ToLower(index.Name)]
		if !ok || !indexesEqual(old, index) || !strings.EqualFold(old.DataCompression, index.DataCompression) || old.Comment != index.Comment || index.Disabled && !old.Disabled {
			return false
		}
	}
	return true
}

// indexesEqual reports whether an index, from a to b, needs no recreation.
func indexesEqual(a, b *metadata.IndexMetadata) bool {
	// SQL and an older sync state no options, which says nothing of them. Those
	// of a key or an XML index are not worth recreating it, since other indexes
	// can depend on it.
	if len(b.Options) > 0 && !b.IsConstraint && !isXMLIndex(b) && !slices.Equal(a.Options, b.Options) {
		return false
	}
	if !indexTypesEqual(a, b) || a.Unique != b.Unique || a.Primary != b.Primary || a.IsConstraint != b.IsConstraint {
		return false
	}
	// A clustered columnstore index names no columns; a sync lists them all.
	if strings.EqualFold(a.Type, "CLUSTERED COLUMNSTORE") {
		return true
	}
	if len(a.Expressions) != len(b.Expressions) {
		return false
	}
	for i := range a.Expressions {
		if !expressionsEqual(a.Expressions[i], b.Expressions[i]) {
			return false
		}
	}
	if len(a.KeyLength) != len(b.KeyLength) {
		return false
	}
	for i := range a.KeyLength {
		if a.KeyLength[i] != b.KeyLength[i] {
			return false
		}
	}
	if !descendingArraysEqual(a.Descending, b.Descending) {
		return false
	}
	if a.Visible != b.Visible {
		return false
	}
	if isXMLIndex(a) && strings.Join(xmlIndexClauses(a), " ") != strings.Join(xmlIndexClauses(b), " ") {
		return false
	}
	if !slices.Equal(includedColumns(a), includedColumns(b)) {
		return false
	}
	if !spatialConfigsEqual(a.SpatialConfig, b.SpatialConfig) {
		return false
	}
	return indexPredicate(a) == indexPredicate(b)
}

func indexTypesEqual(a, b *metadata.IndexMetadata) bool {
	if a.Type == b.Type {
		return true
	}
	// An omitted keyword takes SQL Server's default. A key constraint defaults
	// to CLUSTERED, every other index to NONCLUSTERED.
	effective := func(index *metadata.IndexMetadata) string {
		if index.Type != "" {
			return index.Type
		}
		if index.IsConstraint && index.Primary {
			return "CLUSTERED"
		}
		return "NONCLUSTERED"
	}
	return effective(a) == effective(b)
}

func descendingArraysEqual(a, b []bool) bool {
	allFalse := func(values []bool) bool {
		for _, value := range values {
			if value {
				return false
			}
		}
		return true
	}
	if allFalse(a) && allFalse(b) {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	return slices.Equal(a, b)
}

func spatialConfigsEqual(a, b *metadata.SpatialIndexConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Method != b.Method {
		return false
	}
	if !tessellationConfigsEqual(a.Tessellation, b.Tessellation) || !storageConfigsEqual(a.Storage, b.Storage) {
		return false
	}
	return dimensionalConfigsEqual(a.Dimensional, b.Dimensional)
}

func tessellationConfigsEqual(a, b *metadata.TessellationConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Scheme != b.Scheme || a.CellsPerObject != b.CellsPerObject {
		return false
	}
	if (a.BoundingBox == nil) != (b.BoundingBox == nil) {
		return false
	}
	if a.BoundingBox != nil {
		if a.BoundingBox.Xmin != b.BoundingBox.Xmin || a.BoundingBox.Ymin != b.BoundingBox.Ymin ||
			a.BoundingBox.Xmax != b.BoundingBox.Xmax || a.BoundingBox.Ymax != b.BoundingBox.Ymax {
			return false
		}
	}
	if len(a.GridLevels) != len(b.GridLevels) {
		return false
	}
	for i := range a.GridLevels {
		if a.GridLevels[i].Level != b.GridLevels[i].Level || a.GridLevels[i].Density != b.GridLevels[i].Density {
			return false
		}
	}
	return true
}

func storageConfigsEqual(a, b *metadata.StorageConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Fillfactor == b.Fillfactor &&
		a.PadIndex == b.PadIndex &&
		a.SortInTempdb == b.SortInTempdb &&
		a.Online == b.Online &&
		a.AllowRowLocks == b.AllowRowLocks &&
		a.AllowPageLocks == b.AllowPageLocks &&
		a.Maxdop == b.Maxdop &&
		a.DataCompression == b.DataCompression
}

func dimensionalConfigsEqual(a, b *metadata.DimensionalConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Dimensions == b.Dimensions &&
		a.DataType == b.DataType
}

func compareForeignKeys(oldFKs, newFKs []*metadata.ForeignKeyMetadata) []*ForeignKeyDiffEntry {
	var changes []*ForeignKeyDiffEntry
	oldMap := make(map[string]*metadata.ForeignKeyMetadata)
	for _, fk := range oldFKs {
		oldMap[fk.Name] = fk
	}
	newMap := make(map[string]*metadata.ForeignKeyMetadata)
	for _, fk := range newFKs {
		newMap[fk.Name] = fk
	}
	for name, oldFK := range oldMap {
		if _, ok := newMap[name]; !ok {
			changes = append(changes, &ForeignKeyDiffEntry{Action: DiffDrop, OldForeignKey: oldFK})
		}
	}
	for name, newFK := range newMap {
		oldFK, ok := oldMap[name]
		if !ok {
			changes = append(changes, &ForeignKeyDiffEntry{Action: DiffCreate, NewForeignKey: newFK})
			continue
		}
		switch {
		case !foreignKeysEqual(oldFK, newFK):
			changes = append(changes,
				&ForeignKeyDiffEntry{Action: DiffDrop, OldForeignKey: oldFK},
				&ForeignKeyDiffEntry{Action: DiffCreate, NewForeignKey: newFK},
			)
		case oldFK.NotEnforced != newFK.NotEnforced || oldFK.NotValidated != newFK.NotValidated || oldFK.Comment != newFK.Comment:
			changes = append(changes, &ForeignKeyDiffEntry{Action: DiffAlter, OldForeignKey: oldFK, NewForeignKey: newFK})
		}
	}
	return changes
}

func foreignKeysEqual(a, b *metadata.ForeignKeyMetadata) bool {
	return a.ReferencedSchema == b.ReferencedSchema &&
		a.ReferencedTable == b.ReferencedTable &&
		a.OnDelete == b.OnDelete &&
		a.OnUpdate == b.OnUpdate &&
		a.MatchType == b.MatchType &&
		a.NotForReplication == b.NotForReplication &&
		slices.Equal(a.Columns, b.Columns) &&
		slices.Equal(a.ReferencedColumns, b.ReferencedColumns)
}

func compareCheckConstraints(oldChecks, newChecks []*metadata.CheckConstraintMetadata) []*CheckConstraintDiffEntry {
	var changes []*CheckConstraintDiffEntry
	oldMap := make(map[string]*metadata.CheckConstraintMetadata)
	for _, check := range oldChecks {
		oldMap[check.Name] = check
	}
	newMap := make(map[string]*metadata.CheckConstraintMetadata)
	for _, check := range newChecks {
		newMap[check.Name] = check
	}
	for name, oldCheck := range oldMap {
		if _, ok := newMap[name]; !ok {
			changes = append(changes, &CheckConstraintDiffEntry{Action: DiffDrop, OldCheckConstraint: oldCheck})
		}
	}
	for name, newCheck := range newMap {
		oldCheck, ok := oldMap[name]
		if !ok {
			changes = append(changes, &CheckConstraintDiffEntry{Action: DiffCreate, NewCheckConstraint: newCheck})
			continue
		}
		switch {
		case !checkExpressionsEqual(oldCheck.Expression, newCheck.Expression) || oldCheck.NotForReplication != newCheck.NotForReplication:
			changes = append(changes,
				&CheckConstraintDiffEntry{Action: DiffDrop, OldCheckConstraint: oldCheck},
				&CheckConstraintDiffEntry{Action: DiffCreate, NewCheckConstraint: newCheck},
			)
		case oldCheck.NotEnforced != newCheck.NotEnforced || oldCheck.NotValidated != newCheck.NotValidated || oldCheck.Comment != newCheck.Comment:
			changes = append(changes, &CheckConstraintDiffEntry{Action: DiffAlter, OldCheckConstraint: oldCheck, NewCheckConstraint: newCheck})
		}
	}
	return changes
}

func compareTriggers(oldTriggers, newTriggers []*metadata.TriggerMetadata) []*TriggerDiffEntry {
	var changes []*TriggerDiffEntry
	oldMap := make(map[string]*metadata.TriggerMetadata)
	for _, trigger := range oldTriggers {
		if trigger.GetSkipDump() {
			continue
		}
		oldMap[trigger.Name] = trigger
	}
	newMap := make(map[string]*metadata.TriggerMetadata)
	for _, trigger := range newTriggers {
		if trigger.GetSkipDump() {
			continue
		}
		newMap[trigger.Name] = trigger
	}
	for name, oldTrigger := range oldMap {
		if _, ok := newMap[name]; !ok {
			changes = append(changes, &TriggerDiffEntry{Action: DiffDrop, OldTrigger: oldTrigger})
		}
	}
	for name, newTrigger := range newMap {
		oldTrigger, ok := oldMap[name]
		if !ok {
			changes = append(changes, &TriggerDiffEntry{Action: DiffCreate, NewTrigger: newTrigger})
			continue
		}
		switch {
		case !triggersEqual(oldTrigger, newTrigger):
			changes = append(changes,
				&TriggerDiffEntry{Action: DiffDrop, OldTrigger: oldTrigger},
				&TriggerDiffEntry{Action: DiffCreate, NewTrigger: newTrigger},
			)
		case !triggerStatesEqual(oldTrigger, newTrigger) || firingOrderChanged(oldTrigger, newTrigger, newTriggers):
			// Enabling, disabling, ordering or commenting a trigger keeps it.
			changes = append(changes, &TriggerDiffEntry{Action: DiffAlter, OldTrigger: oldTrigger, NewTrigger: newTrigger})
		}
	}
	return changes
}

func triggersEqual(a, b *metadata.TriggerMetadata) bool {
	if a == nil || b == nil {
		return a == b
	}
	return normalizeExpression(triggerStatement("", "", a)) == normalizeExpression(triggerStatement("", "", b))
}

func triggerStatesEqual(a, b *metadata.TriggerMetadata) bool {
	return a.GetDisabled() == b.GetDisabled() && a.GetComment() == b.GetComment()
}

// firingOrderChanged reports whether the target, whose triggers of the table are
// triggers, orders a trigger differently. SQL and an older sync state no order,
// so it is compared only where one of the triggers has one.
func firingOrderChanged(from, to *metadata.TriggerMetadata, triggers []*metadata.TriggerMetadata) bool {
	return !slices.Equal(from.FiringOrder, to.FiringOrder) &&
		slices.ContainsFunc(triggers, func(trigger *metadata.TriggerMetadata) bool { return len(trigger.FiringOrder) > 0 })
}

func compareViews(diff *SchemaDiff, schemaName string, oldSchema, newSchema *metadata.SchemaMetadata) {
	for _, name := range sortedViewNames(oldSchema) {
		oldView := viewByName(oldSchema, name)
		if viewByName(newSchema, name) == nil {
			if oldView != nil && !oldView.GetSkipDump() {
				diff.Views = append(diff.Views, &ViewDiffEntry{Action: DiffDrop, SchemaName: schemaName, ViewName: name, OldView: oldView})
			}
		}
	}
	for _, name := range sortedViewNames(newSchema) {
		newView := viewByName(newSchema, name)
		if newView == nil || newView.GetSkipDump() {
			continue
		}
		oldView := viewByName(oldSchema, name)
		if oldView == nil {
			diff.Views = append(diff.Views, &ViewDiffEntry{Action: DiffCreate, SchemaName: schemaName, ViewName: name, NewView: newView})
			continue
		}
		// A view's indexes change with it: the migration drops and recreates
		// the view, then its indexes.
		if !oldView.GetSkipDump() && (analysis.ViewStatement(schemaName, oldView) != analysis.ViewStatement(schemaName, newView) || oldView.Comment != newView.Comment || !triggerListsEqual(oldView.Triggers, newView.Triggers) || !viewIndexListsEqual(oldView.Indexes, newView.Indexes)) {
			diff.Views = append(diff.Views, &ViewDiffEntry{Action: DiffAlter, SchemaName: schemaName, ViewName: name, OldView: oldView, NewView: newView})
		}
	}
}

func triggerListsEqual(a, b []*metadata.TriggerMetadata) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !triggersEqual(a[i], b[i]) || !triggerStatesEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func compareSynonyms(diff *SchemaDiff, schemaName string, oldSchema, newSchema *metadata.SchemaMetadata) {
	oldMap := make(map[string]*metadata.SynonymMetadata)
	for _, synonym := range oldSchema.Synonyms {
		oldMap[synonym.Name] = synonym
	}
	newMap := make(map[string]*metadata.SynonymMetadata)
	for _, synonym := range newSchema.Synonyms {
		newMap[synonym.Name] = synonym
	}
	for name, oldSynonym := range oldMap {
		if _, ok := newMap[name]; !ok {
			diff.Synonyms = append(diff.Synonyms, &SynonymDiffEntry{Action: DiffDrop, SchemaName: schemaName, SynonymName: name, OldSynonym: oldSynonym})
		}
	}
	for name, newSynonym := range newMap {
		oldSynonym, ok := oldMap[name]
		if !ok {
			diff.Synonyms = append(diff.Synonyms, &SynonymDiffEntry{Action: DiffCreate, SchemaName: schemaName, SynonymName: name, NewSynonym: newSynonym})
			continue
		}
		if oldSynonym.TargetServer != newSynonym.TargetServer ||
			oldSynonym.TargetDatabase != newSynonym.TargetDatabase ||
			oldSynonym.TargetSchema != newSynonym.TargetSchema ||
			oldSynonym.TargetName != newSynonym.TargetName {
			diff.Synonyms = append(diff.Synonyms,
				&SynonymDiffEntry{Action: DiffDrop, SchemaName: schemaName, SynonymName: name, OldSynonym: oldSynonym},
				&SynonymDiffEntry{Action: DiffCreate, SchemaName: schemaName, SynonymName: name, NewSynonym: newSynonym},
			)
		}
	}
}

func compareFunctions(diff *SchemaDiff, schemaName string, oldSchema, newSchema *metadata.SchemaMetadata) {
	oldFunctions := functionsBySignature(oldSchema)
	newFunctions := functionsBySignature(newSchema)
	for signature, oldFunction := range oldFunctions {
		if _, ok := newFunctions[signature]; !ok {
			diff.Functions = append(diff.Functions, &FunctionDiffEntry{
				Action:       DiffDrop,
				SchemaName:   schemaName,
				FunctionName: signature,
				OldFunction:  oldFunction,
			})
		}
	}
	for signature, newFunction := range newFunctions {
		oldFunction, ok := oldFunctions[signature]
		if !ok {
			diff.Functions = append(diff.Functions, &FunctionDiffEntry{
				Action:       DiffCreate,
				SchemaName:   schemaName,
				FunctionName: signature,
				NewFunction:  newFunction,
			})
			continue
		}
		if functionsEqual(oldFunction, newFunction) {
			continue
		}
		diff.Functions = append(diff.Functions,
			&FunctionDiffEntry{Action: DiffDrop, SchemaName: schemaName, FunctionName: signature, OldFunction: oldFunction},
			&FunctionDiffEntry{Action: DiffCreate, SchemaName: schemaName, FunctionName: signature, NewFunction: newFunction},
		)
	}
}

func functionsBySignature(schema *metadata.SchemaMetadata) map[string]*metadata.FunctionMetadata {
	result := make(map[string]*metadata.FunctionMetadata)
	for _, function := range schema.GetFunctions() {
		if function.GetSkipDump() {
			continue
		}
		signature := function.Signature
		if signature == "" {
			signature = function.Name
		}
		result[signature] = function
	}
	return result
}

func functionsEqual(a, b *metadata.FunctionMetadata) bool {
	if a.Definition != b.Definition && normalizeFunctionDefinition(a.Definition) != normalizeFunctionDefinition(b.Definition) {
		return false
	}
	return a.CharacterSetClient == b.CharacterSetClient &&
		a.CollationConnection == b.CollationConnection &&
		a.DatabaseCollation == b.DatabaseCollation &&
		// SQL and an older sync state no session, which says nothing of it.
		(b.SqlMode == "" || a.SqlMode == b.SqlMode) &&
		a.Comment == b.Comment
}

func compareProcedures(diff *SchemaDiff, schemaName string, oldSchema, newSchema *metadata.SchemaMetadata) {
	for _, name := range sortedProcedureNames(oldSchema) {
		oldProcedure := procedureByName(oldSchema, name)
		if procedureByName(newSchema, name) == nil {
			if oldProcedure != nil && !oldProcedure.SkipDump {
				diff.Procedures = append(diff.Procedures, &ProcedureDiffEntry{
					Action:        DiffDrop,
					SchemaName:    schemaName,
					ProcedureName: name,
					OldProcedure:  oldProcedure,
				})
			}
		}
	}
	for _, name := range sortedProcedureNames(newSchema) {
		newProcedure := procedureByName(newSchema, name)
		if newProcedure == nil || newProcedure.SkipDump {
			continue
		}
		oldProcedure := procedureByName(oldSchema, name)
		if oldProcedure == nil {
			diff.Procedures = append(diff.Procedures, &ProcedureDiffEntry{
				Action:        DiffCreate,
				SchemaName:    schemaName,
				ProcedureName: name,
				NewProcedure:  newProcedure,
			})
			continue
		}
		if !oldProcedure.SkipDump && (!procedureDefinitionsEqual(oldProcedure.Definition, newProcedure.Definition) || oldProcedure.Comment != newProcedure.Comment) {
			diff.Procedures = append(diff.Procedures, &ProcedureDiffEntry{
				Action:        DiffAlter,
				SchemaName:    schemaName,
				ProcedureName: name,
				OldProcedure:  oldProcedure,
				NewProcedure:  newProcedure,
			})
		}
	}
}

func compareSequences(diff *SchemaDiff, schemaName string, oldSchema, newSchema *metadata.SchemaMetadata, from, to *Catalog) {
	oldSequences := sequencesByName(oldSchema)
	newSequences := sequencesByName(newSchema)
	for name, oldSequence := range oldSequences {
		if _, ok := newSequences[name]; !ok {
			diff.Sequences = append(diff.Sequences, &SequenceDiffEntry{
				Action:       DiffDrop,
				SchemaName:   schemaName,
				SequenceName: name,
				OldSequence:  oldSequence,
			})
		}
	}
	for name, newSequence := range newSequences {
		oldSequence, ok := oldSequences[name]
		if !ok {
			diff.Sequences = append(diff.Sequences, &SequenceDiffEntry{
				Action:       DiffCreate,
				SchemaName:   schemaName,
				SequenceName: name,
				NewSequence:  newSequence,
			})
			continue
		}
		if !sequencesEqual(oldSequence, newSequence, from.sequenceBoundsType(oldSequence.DataType), to.sequenceBoundsType(newSequence.DataType)) {
			diff.Sequences = append(diff.Sequences, &SequenceDiffEntry{
				Action:       DiffAlter,
				SchemaName:   schemaName,
				SequenceName: name,
				OldSequence:  oldSequence,
				NewSequence:  newSequence,
			})
		}
	}
}

type normalizedSequence struct {
	dataType    string
	start       string
	minValue    string
	maxValue    string
	increment   string
	cycle       bool
	cacheSize   string
	ownerTable  string
	ownerColumn string
	comment     string
}

// sequencesEqual compares two sequences, each defaulting its range to its
// bounds type's.
func sequencesEqual(a, b *metadata.SequenceMetadata, boundsA, boundsB string) bool {
	na := normalizeSequenceMetadata(a, boundsA)
	nb := normalizeSequenceMetadata(b, boundsB)
	return typesEqual(na.dataType, nb.dataType) &&
		na.start == nb.start &&
		na.minValue == nb.minValue &&
		na.maxValue == nb.maxValue &&
		na.increment == nb.increment &&
		na.cycle == nb.cycle &&
		na.cacheSize == nb.cacheSize &&
		na.ownerTable == nb.ownerTable &&
		na.ownerColumn == nb.ownerColumn &&
		na.comment == nb.comment
}

// normalizeSequenceMetadata fills SQL Server's implicit defaults for omitted
// CREATE SEQUENCE options (AS bigint, INCREMENT BY 1, type min/max bounds,
// and START WITH min/max) so an explicit SQL Server readout compares equal to
// a terse CREATE SEQUENCE.
func normalizeSequenceMetadata(s *metadata.SequenceMetadata, boundsType string) normalizedSequence {
	if s == nil {
		return normalizedSequence{}
	}
	out := normalizedSequence{
		dataType:    s.DataType,
		start:       s.Start,
		minValue:    s.MinValue,
		maxValue:    s.MaxValue,
		increment:   s.Increment,
		cycle:       s.Cycle,
		cacheSize:   s.CacheSize,
		ownerTable:  s.OwnerTable,
		ownerColumn: s.OwnerColumn,
		comment:     s.Comment,
	}
	if strings.TrimSpace(out.dataType) == "" {
		out.dataType = "bigint"
	}
	if strings.TrimSpace(out.increment) == "" {
		out.increment = "1"
	}
	if strings.TrimSpace(boundsType) == "" {
		boundsType = out.dataType
	}
	defMin, defMax := sequenceTypeBounds(boundsType)
	if strings.TrimSpace(out.minValue) == "" {
		out.minValue = defMin
	}
	if strings.TrimSpace(out.maxValue) == "" {
		out.maxValue = defMax
	}
	if strings.TrimSpace(out.start) == "" {
		if strings.HasPrefix(strings.TrimSpace(out.increment), "-") {
			out.start = out.maxValue
		} else {
			out.start = out.minValue
		}
	}
	return out
}

func sequenceTypeBounds(dataType string) (string, string) {
	norm := normalizeType(dataType)
	switch norm {
	case "tinyint":
		return "0", "255"
	case "smallint":
		return "-32768", "32767"
	case "int":
		return "-2147483648", "2147483647"
	case "bigint":
		return "-9223372036854775808", "9223372036854775807"
	}
	if p, ok := decimalSequencePrecision(norm); ok {
		maxStr := strings.Repeat("9", p)
		return "-" + maxStr, maxStr
	}
	return "", ""
}

func decimalSequencePrecision(norm string) (int, bool) {
	if norm == "decimal" || norm == "numeric" || norm == "dec" {
		return 18, true
	}
	var inner string
	switch {
	case strings.HasPrefix(norm, "decimal(") && strings.HasSuffix(norm, ")"):
		inner = norm[len("decimal(") : len(norm)-1]
	case strings.HasPrefix(norm, "numeric(") && strings.HasSuffix(norm, ")"):
		inner = norm[len("numeric(") : len(norm)-1]
	case strings.HasPrefix(norm, "dec(") && strings.HasSuffix(norm, ")"):
		inner = norm[len("dec(") : len(norm)-1]
	default:
		return 0, false
	}
	parts := strings.Split(inner, ",")
	if len(parts) < 1 || len(parts) > 2 {
		return 0, false
	}
	if len(parts) == 2 {
		scale, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || scale != 0 {
			return 0, false
		}
	}
	p, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || p < 1 || p > 38 {
		return 0, false
	}
	return p, true
}

// checkExpressionsEqual compares two CHECK expressions ignoring outer
// parenthesization, whitespace, and non-literal case.
func checkExpressionsEqual(a, b string) bool {
	return expressionsEqual(a, b)
}

// normalizeFunctionDefinition is Bytebase's function comparison normalization,
// ported because Bytebase applies it to every engine, SQL Server included.
func normalizeFunctionDefinition(definition string) string {
	return normalizeExpression(definition)
}

func procedureDefinitionsEqual(a, b string) bool {
	if a == b {
		return true
	}
	return normalizeFunctionDefinition(a) == normalizeFunctionDefinition(b)
}

// stripOuterParens removes redundant balanced outer parentheses around an
// expression without touching grouping parentheses inside binary expressions
// such as "(1 + 2) * 3".
func stripOuterParens(expression string) string {
	expression = strings.TrimSpace(expression)
	for strings.HasPrefix(expression, "(") && strings.HasSuffix(expression, ")") && balancedOuterParens(expression) {
		expression = strings.TrimSpace(expression[1 : len(expression)-1])
	}
	return expression
}

func expressionsEqual(a, b string) bool {
	if a == b {
		return true
	}
	if strings.TrimSpace(a) == "" && strings.TrimSpace(b) == "" {
		return true
	}
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return false
	}
	na := normalizeExpression(stripOuterParens(a))
	nb := normalizeExpression(stripOuterParens(b))
	if na == nb || canonicalizeSQLExpr(na) == canonicalizeSQLExpr(nb) {
		return true
	}
	return sameParsedExpression(a, b)
}

// canonicalizeSQLExpr normalizes SQL Server's stored expression formatting
// (such as "([d]>(0))" vs "[d] > 0" and "((1)=(1))" vs "1 = 1") by stripping
// redundant spaces around operators/parentheses and redundant parentheses
// around simple numeric literals or bracketed identifiers, while leaving
// string literals byte-for-byte intact.
func canonicalizeSQLExpr(expr string) string {
	// Tokenize preserving string literals and bracketed identifiers verbatim.
	var toks []string
	for i := 0; i < len(expr); {
		ch := expr[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			i++
			continue
		}
		if ch == '-' && i+1 < len(expr) && expr[i+1] == '-' {
			i = mssqlparser.LineCommentEnd(expr, i)
			continue
		}
		if ch == '/' && i+1 < len(expr) && expr[i+1] == '*' {
			depth := 1
			i += 2
			for i < len(expr) && depth > 0 {
				if expr[i] == '/' && i+1 < len(expr) && expr[i+1] == '*' {
					depth++
					i += 2
				} else if expr[i] == '*' && i+1 < len(expr) && expr[i+1] == '/' {
					depth--
					i += 2
				} else {
					i++
				}
			}
			continue
		}
		// A Unicode string literal, N'...', is one token, so SQL Server's
		// (N'x') collapses as ('x') does.
		if ch == '\'' || ((ch == 'N' || ch == 'n') && i+1 < len(expr) && expr[i+1] == '\'' && (i == 0 || !isExprWordByte(expr[i-1]))) {
			start := i
			if ch != '\'' {
				i++
			}
			i++
			for i < len(expr) {
				if expr[i] == '\'' {
					i++
					if i < len(expr) && expr[i] == '\'' {
						i++
						continue
					}
					break
				}
				i++
			}
			toks = append(toks, expr[start:i])
			continue
		}
		if ch == '[' {
			start := i
			i++
			for i < len(expr) {
				if expr[i] == ']' {
					i++
					if i < len(expr) && expr[i] == ']' {
						i++
						continue
					}
					break
				}
				i++
			}
			toks = append(toks, expr[start:i])
			continue
		}
		if ch == '"' {
			start := i
			i++
			for i < len(expr) {
				if expr[i] == '"' {
					i++
					if i < len(expr) && expr[i] == '"' {
						i++
						continue
					}
					break
				}
				i++
			}
			toks = append(toks, expr[start:i])
			continue
		}
		if (ch == '<' || ch == '>' || ch == '!') && i+1 < len(expr) && (expr[i+1] == '=' || (ch == '<' && expr[i+1] == '>')) {
			toks = append(toks, expr[i:i+2])
			i += 2
			continue
		}
		if strings.ContainsRune("(),=<>+-*/", rune(ch)) {
			toks = append(toks, string(ch))
			i++
			continue
		}
		start := i
		for i < len(expr) && !strings.ContainsRune(" \t\r\n'\"[(),=<>!+-*/", rune(expr[i])) {
			i++
		}
		if i == start {
			i++
		}
		toks = append(toks, expr[start:i])
	}
	// Collapse "( atom )" where atom is a single number, literal, or bracketed
	// identifier and is not immediately preceded by a function/keyword name.
	isSimpleAtom := func(tok string) bool {
		if tok == "" || tok == "(" || tok == ")" || tok == "," {
			return false
		}
		if tok[0] == '\'' || tok[0] == '[' || tok[0] == '"' || len(tok) > 1 && (tok[0] == 'N' || tok[0] == 'n') && tok[1] == '\'' {
			return true
		}
		for i := 0; i < len(tok); i++ {
			c := tok[i]
			if !((c >= '0' && c <= '9') || c == '.') {
				return false
			}
		}
		return true
	}
	isIdentStart := func(tok string) bool {
		if tok == "" {
			return false
		}
		c := tok[0]
		return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_' || c == '[' || c == '"'
	}
	changed := true
	for changed {
		changed = false
		var out []string
		for i := 0; i < len(toks); i++ {
			if i+2 < len(toks) && toks[i] == "(" && isSimpleAtom(toks[i+1]) && toks[i+2] == ")" {
				if len(out) == 0 || !isIdentStart(out[len(out)-1]) {
					out = append(out, toks[i+1])
					i += 2
					changed = true
					continue
				}
			}
			out = append(out, toks[i])
		}
		toks = out
	}
	// Strip outer parens over the whole token slice.
	for len(toks) >= 2 && toks[0] == "(" && toks[len(toks)-1] == ")" {
		depth := 0
		balanced := true
		for i := 0; i < len(toks)-1; i++ {
			if toks[i] == "(" {
				depth++
			} else if toks[i] == ")" {
				depth--
				if depth == 0 {
					balanced = false
					break
				}
			}
		}
		if !balanced {
			break
		}
		toks = toks[1 : len(toks)-1]
	}
	var b strings.Builder
	for i, tok := range toks {
		if i > 0 && needsExprSpace(toks[i-1], tok) {
			b.WriteByte(' ')
		}
		b.WriteString(tok)
	}
	return b.String()
}

func isExprWordByte(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '@' || c == '#' || c == '$'
}

func needsExprSpace(prev, cur string) bool {
	if prev == "" || cur == "" {
		return false
	}
	isWord := func(s string) bool {
		c := s[0]
		return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_'
	}
	return isWord(prev) && isWord(cur)
}

// normalizeExpression collapses whitespace and folds case outside string
// literals only, so two defaults that differ inside quotes stay different.
func normalizeExpression(expression string) string {
	var out strings.Builder
	inLiteral := false
	space := false
	for i := 0; i < len(expression); i++ {
		ch := expression[i]
		if inLiteral {
			out.WriteByte(ch)
			if ch == '\'' {
				if i+1 < len(expression) && expression[i+1] == '\'' {
					out.WriteByte('\'')
					i++
					continue
				}
				inLiteral = false
			}
			continue
		}
		if ch == '-' && i+1 < len(expression) && expression[i+1] == '-' {
			end := mssqlparser.LineCommentEnd(expression, i)
			out.WriteString(expression[i:end])
			i = end - 1
			space = false
			continue
		}
		if ch == '/' && i+1 < len(expression) && expression[i+1] == '*' {
			for i < len(expression) {
				out.WriteByte(expression[i])
				if expression[i] == '*' && i+1 < len(expression) && expression[i+1] == '/' {
					out.WriteByte('/')
					i++
					break
				}
				i++
			}
			space = false
			continue
		}
		switch {
		case ch == '[':
			if space {
				out.WriteByte(' ')
				space = false
			}
			for i < len(expression) {
				out.WriteByte(expression[i])
				if expression[i] == ']' {
					if i+1 < len(expression) && expression[i+1] == ']' {
						out.WriteByte(']')
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			i--
		case ch == '"':
			if space {
				out.WriteByte(' ')
				space = false
			}
			out.WriteByte(ch)
			for i++; i < len(expression); i++ {
				out.WriteByte(expression[i])
				if expression[i] == '"' {
					if i+1 < len(expression) && expression[i+1] == '"' {
						out.WriteByte('"')
						i++
						continue
					}
					break
				}
			}
		case ch == '\'':
			if space {
				out.WriteByte(' ')
				space = false
			}
			inLiteral = true
			out.WriteByte(ch)
		case ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n':
			space = true
		default:
			if space {
				out.WriteByte(' ')
				space = false
			}
			if ch >= 'a' && ch <= 'z' {
				ch -= 'a' - 'A'
			}
			out.WriteByte(ch)
		}
	}
	return strings.TrimSpace(out.String())
}

func sortDiff(diff *SchemaDiff) {
	slices.SortFunc(diff.Schemas, func(a, b *SchemaDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(diff.Tables, func(a, b *TableDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		if a.TableName != b.TableName {
			return strings.Compare(a.TableName, b.TableName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(diff.Synonyms, func(a, b *SynonymDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		if a.SynonymName != b.SynonymName {
			return strings.Compare(a.SynonymName, b.SynonymName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(diff.Views, func(a, b *ViewDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		if a.ViewName != b.ViewName {
			return strings.Compare(a.ViewName, b.ViewName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(diff.Functions, func(a, b *FunctionDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		if a.FunctionName != b.FunctionName {
			return strings.Compare(a.FunctionName, b.FunctionName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(diff.Procedures, func(a, b *ProcedureDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		if a.ProcedureName != b.ProcedureName {
			return strings.Compare(a.ProcedureName, b.ProcedureName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(diff.Sequences, func(a, b *SequenceDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		if a.SequenceName != b.SequenceName {
			return strings.Compare(a.SequenceName, b.SequenceName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(diff.UserDefinedTypes, func(a, b *UserDefinedTypeDiffEntry) int {
		if a.SchemaName != b.SchemaName {
			return strings.Compare(a.SchemaName, b.SchemaName)
		}
		if a.TypeName != b.TypeName {
			return strings.Compare(a.TypeName, b.TypeName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	for _, table := range diff.Tables {
		sortTableDiff(table)
	}
}

func sortTableDiff(table *TableDiffEntry) {
	slices.SortFunc(table.Columns, func(a, b *ColumnDiffEntry) int {
		aPos, aName := columnPositionName(a)
		bPos, bName := columnPositionName(b)
		if aPos > 0 && bPos > 0 && aPos != bPos {
			return int(aPos - bPos)
		}
		if aName != bName {
			return strings.Compare(aName, bName)
		}
		return strings.Compare(string(a.Action), string(b.Action))
	})
	slices.SortFunc(table.Indexes, func(a, b *IndexDiffEntry) int {
		return compareNamed(string(a.Action), indexDiffName(a), string(b.Action), indexDiffName(b))
	})
	slices.SortFunc(table.ForeignKeys, func(a, b *ForeignKeyDiffEntry) int {
		return compareNamed(string(a.Action), fkDiffName(a), string(b.Action), fkDiffName(b))
	})
	slices.SortFunc(table.Checks, func(a, b *CheckConstraintDiffEntry) int {
		return compareNamed(string(a.Action), checkDiffName(a), string(b.Action), checkDiffName(b))
	})
	slices.SortFunc(table.Triggers, func(a, b *TriggerDiffEntry) int {
		return compareNamed(string(a.Action), triggerDiffName(a), string(b.Action), triggerDiffName(b))
	})
}

func compareNamed(aAction, aName, bAction, bName string) int {
	if aName != bName {
		return strings.Compare(aName, bName)
	}
	return strings.Compare(aAction, bAction)
}

func columnPositionName(diff *ColumnDiffEntry) (int32, string) {
	if diff.NewColumn != nil {
		return diff.NewColumn.Position, diff.NewColumn.Name
	}
	if diff.OldColumn != nil {
		return diff.OldColumn.Position, diff.OldColumn.Name
	}
	return 0, ""
}

func indexDiffName(diff *IndexDiffEntry) string {
	if diff.NewIndex != nil {
		return diff.NewIndex.Name
	}
	if diff.OldIndex != nil {
		return diff.OldIndex.Name
	}
	return ""
}

func fkDiffName(diff *ForeignKeyDiffEntry) string {
	if diff.NewForeignKey != nil {
		return diff.NewForeignKey.Name
	}
	if diff.OldForeignKey != nil {
		return diff.OldForeignKey.Name
	}
	return ""
}

func checkDiffName(diff *CheckConstraintDiffEntry) string {
	if diff.NewCheckConstraint != nil {
		return diff.NewCheckConstraint.Name
	}
	if diff.OldCheckConstraint != nil {
		return diff.OldCheckConstraint.Name
	}
	return ""
}

func triggerDiffName(diff *TriggerDiffEntry) string {
	if diff.NewTrigger != nil {
		return diff.NewTrigger.Name
	}
	if diff.OldTrigger != nil {
		return diff.OldTrigger.Name
	}
	return ""
}

func sortedSchemaNames(schemas []*metadata.SchemaMetadata) []string {
	names := make([]string, 0, len(schemas))
	for _, schema := range schemas {
		names = append(names, schema.Name)
	}
	slices.Sort(names)
	return names
}

func sortedTableNames(schema *metadata.SchemaMetadata) []string {
	names := make([]string, 0, len(schema.Tables))
	for _, table := range schema.Tables {
		names = append(names, table.Name)
	}
	slices.Sort(names)
	return names
}

func sortedViewNames(schema *metadata.SchemaMetadata) []string {
	names := make([]string, 0, len(schema.Views))
	for _, view := range schema.Views {
		names = append(names, view.Name)
	}
	slices.Sort(names)
	return names
}

func sortedProcedureNames(schema *metadata.SchemaMetadata) []string {
	names := make([]string, 0, len(schema.Procedures))
	for _, procedure := range schema.Procedures {
		names = append(names, procedure.Name)
	}
	slices.Sort(names)
	return names
}

func tableByName(schema *metadata.SchemaMetadata, name string) *metadata.TableMetadata {
	for _, table := range schema.Tables {
		if table.Name == name {
			return table
		}
	}
	for _, table := range schema.Tables {
		if strings.EqualFold(table.Name, name) {
			return table
		}
	}
	return nil
}

func viewByName(schema *metadata.SchemaMetadata, name string) *metadata.ViewMetadata {
	for _, view := range schema.Views {
		if view.Name == name {
			return view
		}
	}
	for _, view := range schema.Views {
		if strings.EqualFold(view.Name, name) {
			return view
		}
	}
	return nil
}

func procedureByName(schema *metadata.SchemaMetadata, name string) *metadata.ProcedureMetadata {
	for _, procedure := range schema.Procedures {
		if strings.EqualFold(procedure.Name, name) {
			return procedure
		}
	}
	return nil
}

func columnByName(table *metadata.TableMetadata, name string) *metadata.ColumnMetadata {
	for _, column := range table.Columns {
		if column.Name == name {
			return column
		}
	}
	for _, column := range table.Columns {
		if strings.EqualFold(column.Name, name) {
			return column
		}
	}
	return nil
}

func indexByName(table *metadata.TableMetadata, name string) *metadata.IndexMetadata {
	for _, index := range table.Indexes {
		if strings.EqualFold(index.Name, name) {
			return index
		}
	}
	return nil
}

func sequencesByName(schema *metadata.SchemaMetadata) map[string]*metadata.SequenceMetadata {
	result := make(map[string]*metadata.SequenceMetadata)
	for _, sequence := range schema.Sequences {
		if sequence.GetSkipDump() {
			continue
		}
		result[sequence.Name] = sequence
	}
	return result
}
