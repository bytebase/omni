package catalog

import (
	"fmt"
	"sort"
	"strings"
)

// quoteIdentAlways unconditionally double-quotes an identifier.
// Migration DDL always quotes identifiers to avoid keyword collisions.
func quoteIdentAlways(name string) string {
	return "\"" + strings.ReplaceAll(name, "\"", "\"\"") + "\""
}

// migrationQualifiedName returns a schema-qualified, always-quoted identifier for migration DDL.
func migrationQualifiedName(schema, name string) string {
	return quoteIdentAlways(schema) + "." + quoteIdentAlways(name)
}

func formatRelationTargetName(schemaName string, rel *Relation) string {
	if rel != nil {
		return formatRelationName(schemaName, rel.Name, rel)
	}
	return formatRelationName(schemaName, "", nil)
}

func formatRelationName(schemaName, relName string, rel *Relation) string {
	if (rel != nil && rel.Persistence == 't') || isTempSchemaName(schemaName) {
		return quoteIdentAlways(relName)
	}
	return migrationQualifiedName(schemaName, relName)
}

func buildTableOwnerOp(schemaName, tableName string, rel *Relation) (MigrationOp, bool) {
	if rel == nil || rel.OwnerName == "" || (!rel.OwnerExplicit && rel.OwnerName == "postgres") {
		return MigrationOp{}, false
	}
	qn := formatRelationTargetName(schemaName, rel)
	return MigrationOp{
		Type:          OpAlterTable,
		SchemaName:    schemaName,
		ObjectName:    tableName,
		SQL:           fmt.Sprintf("ALTER TABLE %s OWNER TO %s", qn, quoteIdentifier(rel.OwnerName)),
		Transactional: true,
		Phase:         PhaseMain,
		ObjType:       'r',
		ObjOID:        rel.OID,
		Priority:      PriorityMetadata,
	}, true
}

// generateTableDDL produces CREATE TABLE and DROP TABLE operations from the diff.
func generateTableDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp
	var persistence []RelationDiffEntry

	for _, entry := range diff.Relations {
		switch entry.Action {
		case DiffAdd:
			if entry.To == nil {
				continue
			}
			rk := entry.To.RelKind
			if rk != 'r' && rk != 'p' {
				continue
			}
			// Skip partition children — handled by generatePartitionDDL.
			if entry.To.PartitionBound != nil && entry.To.PartitionOf != 0 {
				continue
			}
			ddl := formatCreateTable(from, to, entry.SchemaName, entry.From, entry.To, false)
			ops = append(ops, MigrationOp{
				Type:          OpCreateTable,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           ddl,
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       'r',
				ObjOID:        entry.To.OID,
				Priority:      PriorityTable,
			})
			if ownerOp, ok := buildTableOwnerOp(entry.SchemaName, entry.Name, entry.To); ok {
				ops = append(ops, ownerOp)
			}
			ops = append(ops, inheritedColumnOverrideOps(from, to, entry.SchemaName, entry.To)...)
			ops = append(ops, serialSequenceOptionOps(to, entry.SchemaName, entry.To)...)

		case DiffModify:
			if entry.From == nil || entry.To == nil {
				continue
			}
			rk := entry.To.RelKind
			if rk != 'r' && rk != 'p' {
				continue
			}
			if effectiveTableOwner(entry.From) != effectiveTableOwner(entry.To) || tableRebuilt(from, to, entry.From, entry.To) {
				if ownerOp, ok := buildTableOwnerOp(entry.SchemaName, entry.Name, entry.To); ok {
					ops = append(ops, ownerOp)
				}
			}
			if persistenceChanged(from, to, entry) {
				persistence = append(persistence, entry)
			}
			// After the column changes, one of which may create the TOAST
			// table that toast.* options are set on.
			if !tableRebuilt(from, to, entry.From, entry.To) {
				ops = append(ops, relOptionOps("TABLE", formatRelationTargetName(entry.SchemaName, entry.To), entry.SchemaName, entry.Name, 'r', entry.To.OID, PriorityConstraint, entry.From.Options, entry.To.Options)...)
			}

		case DiffDrop:
			if entry.From == nil {
				continue
			}
			rk := entry.From.RelKind
			if rk != 'r' && rk != 'p' {
				continue
			}
			qn := formatRelationTargetName(entry.SchemaName, entry.From)
			ops = append(ops, MigrationOp{
				Type:          OpDropTable,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("DROP TABLE %s CASCADE", qn),
				Transactional: true,
				Phase:         PhasePre,
				ObjType:       'r',
				ObjOID:        entry.From.OID,
				Priority:      PriorityTable,
			})
		}
	}

	// Deterministic ordering: drops first (sorted), then creates (sorted).
	sort.Slice(ops, func(i, j int) bool {
		if ops[i].Type != ops[j].Type {
			// Drops before creates.
			if ops[i].Type == OpDropTable {
				return true
			}
			if ops[j].Type == OpDropTable {
				return false
			}
		}
		if ops[i].SchemaName != ops[j].SchemaName {
			return ops[i].SchemaName < ops[j].SchemaName
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return append(ops, persistenceOps(to, persistence)...)
}

func persistenceChanged(from, to *Catalog, entry RelationDiffEntry) bool {
	fromPers, toPers := normalizeRelPersistence(entry.From.Persistence), normalizeRelPersistence(entry.To.Persistence)
	return fromPers != toPers && fromPers != 't' && toPers != 't' && !tableRebuilt(from, to, entry.From, entry.To)
}

// persistenceOps sets each table's new persistence in an order the server
// accepts across foreign keys between them: a table turns unlogged after the
// tables that reference it, and logged after the tables it references.
func persistenceOps(to *Catalog, entries []RelationDiffEntry) []MigrationOp {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].SchemaName != entries[j].SchemaName {
			return entries[i].SchemaName < entries[j].SchemaName
		}
		return entries[i].Name < entries[j].Name
	})
	byOID := make(map[uint32]int, len(entries))
	for i, e := range entries {
		byOID[e.To.OID] = i
	}
	// before[i] lists the entries that must change ahead of entry i.
	before := make([][]int, len(entries))
	for i, e := range entries {
		for _, con := range to.consByRel[e.To.OID] {
			j, ok := byOID[con.FRelOID]
			if con.Type != ConstraintFK || !ok || j == i || normalizeRelPersistence(entries[j].To.Persistence) != normalizeRelPersistence(e.To.Persistence) {
				continue
			}
			if e.To.Persistence == 'u' {
				before[j] = append(before[j], i)
			} else {
				before[i] = append(before[i], j)
			}
		}
	}
	var ops []MigrationOp
	visited := make([]bool, len(entries))
	var visit func(i int)
	visit = func(i int) {
		if visited[i] {
			return
		}
		visited[i] = true
		for _, j := range before[i] {
			visit(j)
		}
		e := entries[i]
		mode := "LOGGED"
		if e.To.Persistence == 'u' {
			mode = "UNLOGGED"
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterTable,
			SchemaName:    e.SchemaName,
			ObjectName:    e.Name,
			SQL:           fmt.Sprintf("ALTER TABLE %s SET %s", formatRelationTargetName(e.SchemaName, e.To), mode),
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'r',
			ObjOID:        e.To.OID,
			Priority:      PriorityTable,
		})
	}
	for i := range entries {
		visit(i)
	}
	return ops
}

func formatCreateTable(from, c *Catalog, schemaName string, fromRel, rel *Relation, forceExplicitHeap bool) string {
	var b strings.Builder

	// Persistence prefix.
	persistence := rel.Persistence
	if persistence == 0 {
		persistence = 'p'
	}
	switch persistence {
	case 'u':
		b.WriteString("CREATE UNLOGGED TABLE ")
	case 't':
		b.WriteString("CREATE TEMP TABLE ")
	default:
		b.WriteString("CREATE TABLE ")
	}

	if persistence == 't' && !isTempSchemaName(schemaName) {
		b.WriteString(quoteIdentAlways(rel.Name))
	} else {
		b.WriteString(migrationQualifiedName(schemaName, rel.Name))
	}
	b.WriteString(" (\n")

	// Column definitions. INHERITS creates the columns the table only
	// inherits, and the CHECKs.
	inherits := len(inheritsFrom(c, rel)) > 0
	var items []string
	var inlineConstraints []string
	for _, col := range rel.Columns {
		if inherits && inheritedOnlyColumn(col) && !parentDefaultsDiffer(c, rel, col.Name) {
			if nn := ownNotNullOverInherited(c, rel, col); nn != nil {
				inlineConstraints = append(inlineConstraints, fmt.Sprintf("CONSTRAINT %s NOT NULL %s", quoteIdentifier(nn.Name), quoteIdentifier(col.Name)))
			}
			continue
		}
		items = append(items, formatColumnDef(from, c, rel, col))
	}

	// Inline constraints: PK, UNIQUE, CHECK (not FK).
	constraints := c.ConstraintsOf(rel.OID)
	for _, con := range constraints {
		switch con.Type {
		case ConstraintPK:
			inlineConstraints = append(inlineConstraints, formatPKConstraint(c, rel, con))
		case ConstraintUnique:
			inlineConstraints = append(inlineConstraints, formatUniqueConstraint(c, rel, con))
		case ConstraintCheck:
			// CREATE TABLE validates what it declares; generateConstraintDDL
			// adds a NOT VALID check after the table.
			if con.Validated && !(inherits && inheritedOnlyConstraint(con)) {
				inlineConstraints = append(inlineConstraints, formatCheckConstraint(con))
			}
		}
	}

	// Sort inline constraints for determinism.
	sort.Strings(inlineConstraints)
	items = append(items, inlineConstraints...)

	for i, item := range items {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString("    ")
		b.WriteString(item)
	}

	b.WriteString("\n)")

	// Append PARTITION BY clause for partitioned tables.
	b.WriteString(formatPartitionByClause(rel))

	// Append INHERITS clause for table inheritance.
	b.WriteString(formatInheritsClause(c, rel))

	// Append USING clause for explicit or non-default table access method.
	b.WriteString(formatRelationUsingClause(from, c, fromRel, rel, forceExplicitHeap))
	b.WriteString(formatWithClause(rel.Options))

	return b.String()
}

// formatWithClause renders storage parameters as a WITH clause, or "" for
// none.
func formatWithClause(opts []string) string {
	if len(opts) == 0 {
		return ""
	}
	return " WITH (" + formatRelOptions(opts) + ")"
}

// formatConstraintIndexClauses renders what a key or exclusion constraint
// states about its backing index after the key list: INCLUDE and WITH.
func formatConstraintIndexClauses(c *Catalog, con *Constraint, include []string) string {
	clause := ""
	if len(include) > 0 {
		clause += fmt.Sprintf(" INCLUDE (%s)", strings.Join(include, ", "))
	}
	if idx := c.GetIndexByOID(con.IndexOID); idx != nil {
		clause += formatWithClause(idx.Options)
	}
	return clause
}

func formatRelationUsingClause(from, to *Catalog, fromRel, toRel *Relation, forceExplicitHeap bool) string {
	if toRel == nil {
		return ""
	}
	if toRel.RelKind == 'p' {
		if toRel.AccessMethod != "" {
			return " USING " + quoteIdentifier(toRel.AccessMethod)
		}
		return ""
	}
	am := normalizeRelationAccessMethod(toRel)
	if am == "" {
		return ""
	}
	if am != "heap" ||
		toRel.AccessMethod != "" ||
		(fromRel != nil && fromRel.AccessMethod != "") ||
		catalogHasNonDefaultTableAM(from) ||
		catalogHasNonDefaultTableAM(to) ||
		forceExplicitHeap {
		return " USING " + quoteIdentifier(am)
	}
	return ""
}

func catalogHasNonDefaultTableAM(c *Catalog) bool {
	if c == nil {
		return false
	}
	if c.defaultTableAccessMethod != "" {
		return true
	}
	for _, am := range c.accessMethods {
		if am != nil && am.Type == 't' && am.OID >= FirstNormalObjectId {
			return true
		}
	}
	return false
}

// formatColumnNotNullClause formats the NOT NULL clause for a column, preserving
// a non-default PG 18 cataloged NOT NULL constraint name when present, and its
// NO INHERIT. It returns "" for a NOT VALID one, which no column clause
// declares: notNullAddedAfter adds it once the column exists.
func formatColumnNotNullClause(c *Catalog, rel *Relation, col *Column) string {
	if c != nil && c.release.notNullConstraints && rel != nil {
		if nn := c.findNotNullConstraint(rel, col.AttNum); nn != nil {
			if !nn.Validated {
				return ""
			}
			clause := "NOT NULL"
			if nn.Name != makePGObjectName(rel.Name, col.Name, "not_null") {
				clause = "CONSTRAINT " + quoteIdentifier(nn.Name) + " NOT NULL"
			}
			if nn.ConNoInherit && !notNullNoInheritAfter(c, rel, col) {
				clause += " NO INHERIT"
			}
			return clause
		}
	}
	return "NOT NULL"
}

// formatAddedColumnNotNullClause is formatColumnNotNullClause for a column
// ADD COLUMN adds to a table the server holds as from does. A name the
// catalog chose, or guessed for a synced snapshot, which records none, is
// left to the server when the table holds another constraint with the
// default name: the server passes over it, and over a name the sync lost,
// which the catalog's choice may take. That clause is returned with the
// named one and the default name it relies on, for a plan that frees the
// name first (nameNotNullWhereDefaultDropped). Otherwise the default is free
// on the server, and a constraint the migration adds after the column may
// need it, so the catalog's choice is written.
func formatAddedColumnNotNullClause(from, to *Catalog, schemaName, relName string, col *Column) (clause, named, held string) {
	var toRel *Relation
	if to != nil {
		toRel = to.GetRelation(schemaName, relName)
	}
	clause = formatColumnNotNullClause(to, toRel, col)
	if to == nil || !to.release.notNullConstraints || from == nil {
		return clause, "", ""
	}
	nn := to.findNotNullConstraint(toRel, col.AttNum)
	defaultName := makePGObjectName(relName, col.Name, "not_null")
	if nn == nil || !nn.Validated || !(nn.nameGuessed || nn.nameChosen) || nn.Name == defaultName {
		return clause, "", ""
	}
	if fromRel := from.GetRelation(schemaName, relName); fromRel != nil {
		for _, other := range from.ConstraintsOf(fromRel.OID) {
			if other.Name == defaultName && other.Type != ConstraintNotNull {
				return strings.TrimPrefix(clause, "CONSTRAINT "+quoteIdentifier(nn.Name)+" "), clause, defaultName
			}
		}
	}
	return clause, "", ""
}

// formatCreatedColumnNotNullClause is formatColumnNotNullClause for a column
// CREATE TABLE declares in a migration from from. The server chooses a
// default name no constraint of the schema holds (ChooseConstraintName), so
// one another table of from's schema holds, as a partition the migration
// detaches keeps its rebuilt parent's, is written: an explicit name need only be
// unused on the table. A name LoadMetadata guessed is left to the server.
func formatCreatedColumnNotNullClause(from, c *Catalog, rel *Relation, col *Column) string {
	clause := formatColumnNotNullClause(c, rel, col)
	if from == nil || c == nil || !c.release.notNullConstraints || rel == nil || rel.Schema == nil || !strings.HasPrefix(clause, "NOT NULL") {
		return clause
	}
	nn := c.findNotNullConstraint(rel, col.AttNum)
	if nn == nil || nn.nameGuessed {
		return clause
	}
	for _, other := range c.ConstraintsOf(rel.OID) {
		if other != nn && other.Name == nn.Name {
			return clause
		}
	}
	schema := from.schemaByName[rel.Schema.Name]
	if schema == nil {
		return clause
	}
	// A table the migration rebuilds drops its constraints first.
	var rebuilt uint32
	if fromRel := from.GetRelation(rel.Schema.Name, rel.Name); fromRel != nil {
		rebuilt = fromRel.OID
	}
	for _, con := range from.constraints {
		if con != nil && con.Namespace == schema.OID && con.Name == nn.Name && con.RelOID != rebuilt {
			return "CONSTRAINT " + quoteIdentifier(nn.Name) + " " + clause
		}
	}
	return clause
}

// formatColumnDef formats a single column definition for CREATE TABLE in a
// migration from from (nil for none).
func formatColumnDef(from, c *Catalog, rel *Relation, col *Column) string {
	var parts []string
	parts = append(parts, quoteIdentAlways(col.Name))

	// Detect serial pattern: integer/bigint/smallint with nextval default owned by this column.
	// Output "serial"/"bigserial"/"smallserial" instead of "integer DEFAULT nextval(...)".
	if serialType := detectSerialType(c, rel, col); serialType != "" {
		parts = append(parts, serialType)
		if clause := formatCreatedColumnNotNullClause(from, c, rel, col); col.NotNull && clause != "" {
			parts = append(parts, clause)
		}
		return strings.Join(parts, " ")
	}

	parts = append(parts, c.FormatType(col.TypeOID, col.TypeMod)+formatColumnCollate(c, col))

	if stor := columnExplicitStorage(c, col); stor != "" {
		parts = append(parts, "STORAGE "+stor)
	}
	if comp := columnExplicitCompression(col); comp != "" {
		parts = append(parts, "COMPRESSION "+comp)
	}

	if clause := formatCreatedColumnNotNullClause(from, c, rel, col); col.NotNull && clause != "" {
		parts = append(parts, clause)
	}

	if col.HasDefault && col.Default != "" && col.Identity == 0 && col.Generated == 0 {
		parts = append(parts, "DEFAULT "+col.Default)
	}

	if col.Identity == 'a' {
		parts = append(parts, "GENERATED ALWAYS AS IDENTITY"+identitySequenceOptions(c, rel, col))
	} else if col.Identity == 'd' {
		parts = append(parts, "GENERATED BY DEFAULT AS IDENTITY"+identitySequenceOptions(c, rel, col))
	}

	if clause := generatedColumnClause(col); clause != "" {
		parts = append(parts, clause)
	}

	return strings.Join(parts, " ")
}

// identitySequenceOptions writes the options of col's identity sequence that
// differ from the ones PostgreSQL derives, as " (START WITH 7 CYCLE)".
//
// pg: src/backend/commands/sequence.c — init_params
func identitySequenceOptions(c *Catalog, rel *Relation, col *Column) string {
	if c == nil || rel == nil {
		return ""
	}
	seq := c.identitySequenceOf(rel, col.AttNum)
	if seq == nil {
		return ""
	}
	bounds, ok := seqBounds[seq.TypeOID]
	if !ok {
		return ""
	}
	minValue, maxValue := int64(1), bounds[1]
	if seq.Increment < 0 {
		minValue, maxValue = bounds[0], -1
	}
	start := seq.MinValue
	if seq.Increment < 0 {
		start = seq.MaxValue
	}
	var opts []string
	if seq.Start != start {
		opts = append(opts, fmt.Sprintf("START WITH %d", seq.Start))
	}
	if seq.Increment != 1 {
		opts = append(opts, fmt.Sprintf("INCREMENT BY %d", seq.Increment))
	}
	if seq.MinValue != minValue {
		opts = append(opts, fmt.Sprintf("MINVALUE %d", seq.MinValue))
	}
	if seq.MaxValue != maxValue {
		opts = append(opts, fmt.Sprintf("MAXVALUE %d", seq.MaxValue))
	}
	if seq.CacheValue > 1 {
		opts = append(opts, fmt.Sprintf("CACHE %d", seq.CacheValue))
	}
	if seq.Cycle {
		opts = append(opts, "CYCLE")
	}
	if len(opts) == 0 {
		return ""
	}
	return " (" + strings.Join(opts, " ") + ")"
}

// identitySequenceAlterations returns the SET clauses that give one identity
// column's sequence the other's options, or "" when they agree.
func identitySequenceAlterations(x, y *Sequence) string {
	var sets []string
	if x.Increment != y.Increment {
		sets = append(sets, fmt.Sprintf("SET INCREMENT BY %d", y.Increment))
	}
	if x.MinValue != y.MinValue {
		sets = append(sets, fmt.Sprintf("SET MINVALUE %d", y.MinValue))
	}
	if x.MaxValue != y.MaxValue {
		sets = append(sets, fmt.Sprintf("SET MAXVALUE %d", y.MaxValue))
	}
	if x.Start != y.Start {
		sets = append(sets, fmt.Sprintf("SET START WITH %d", y.Start))
	}
	if x.CacheValue != y.CacheValue {
		sets = append(sets, fmt.Sprintf("SET CACHE %d", y.CacheValue))
	}
	if x.Cycle != y.Cycle {
		if y.Cycle {
			sets = append(sets, "SET CYCLE")
		} else {
			sets = append(sets, "SET NO CYCLE")
		}
	}
	return strings.Join(sets, " ")
}

// detectSerialType checks if a column should be output as serial/bigserial/smallserial.
// A serial column has a nextval default on the sequence it owns, named as
// serial would name it (sequenceManagedByColumn).
func detectSerialType(c *Catalog, rel *Relation, col *Column) string {
	if col.Identity != 0 || col.Generated != 0 {
		return ""
	}
	if !col.HasDefault || col.Default == "" {
		return ""
	}
	if !strings.Contains(col.Default, "nextval(") {
		return ""
	}

	// Check the type: serial = int4, bigserial = int8, smallserial = int2
	typeName := c.FormatType(col.TypeOID, col.TypeMod)
	var serialType string
	switch typeName {
	case "integer":
		serialType = "serial"
	case "bigint":
		serialType = "bigserial"
	case "smallint":
		serialType = "smallserial"
	default:
		return ""
	}

	// Extract sequence name from nextval('seqname'::regclass) and check if it's owned
	seqName := extractSeqNameFromDefault(col.Default)
	if seqName == "" {
		return ""
	}

	if rel.Schema == nil {
		return ""
	}
	seq := rel.Schema.Sequences[seqName]
	if seq == nil || seq.OwnerRelOID != rel.OID || seq.OwnerAttNum != col.AttNum || !sequenceManagedByColumn(c, seq) {
		return ""
	}
	return serialType
}

// serialSequenceOptionOps sets the options of the sequences that rel's serial
// columns own, which CREATE TABLE makes with serial's.
func serialSequenceOptionOps(to *Catalog, schemaName string, rel *Relation) []MigrationOp {
	var ops []MigrationOp
	for _, col := range rel.Columns {
		if detectSerialType(to, rel, col) == "" {
			continue
		}
		seq := rel.Schema.Sequences[extractSeqNameFromDefault(col.Default)]
		ops = append(ops, columnSequenceOptionOps(to, schemaName, rel, col, seq)...)
	}
	return ops
}

// extractSeqNameFromDefault extracts a sequence name from "nextval('seqname'::regclass)".
func extractSeqNameFromDefault(def string) string {
	_, name, _ := nextvalSequence(def)
	return name
}

// nextvalSequence reads the sequence a nextval('...') default names.
func nextvalSequence(def string) (schema, name string, ok bool) {
	start := strings.Index(strings.ToLower(def), "nextval(")
	if start < 0 {
		return "", "", false
	}
	rest := strings.TrimLeft(def[start+len("nextval("):], " \t")
	if !strings.HasPrefix(rest, "'") {
		return "", "", false
	}
	rest = rest[1:]
	var lit strings.Builder
	for i := 0; ; i++ {
		if i >= len(rest) {
			return "", "", false
		}
		if rest[i] == '\'' {
			if i+1 < len(rest) && rest[i+1] == '\'' {
				lit.WriteByte('\'')
				i++
				continue
			}
			break
		}
		lit.WriteByte(rest[i])
	}
	return regclassName(lit.String())
}

// regclassName returns the schema and name a regclass literal's text gives.
func regclassName(s string) (schema, name string, ok bool) {
	switch parts := regclassParts(s); len(parts) {
	case 1:
		return "", parts[0], true
	case 2, 3:
		return parts[len(parts)-2], parts[len(parts)-1], true
	}
	return "", "", false
}

// regclassParts splits a regclass literal's text at its dots: a quoted part as
// written, any other with its ASCII letters in lower case, with space allowed around each. It
// returns nil for text that is not a name.
//
// pg: src/backend/utils/adt/varlena.c — SplitIdentifierString
func regclassParts(s string) []string {
	const space = " \t\n\r\f\v"
	var parts []string
	for {
		s = strings.TrimLeft(s, space)
		var part string
		if quoted, ok := strings.CutPrefix(s, `"`); ok {
			end := 0
			for {
				n := strings.IndexByte(quoted[end:], '"')
				if n < 0 {
					return nil
				}
				end += n
				if !strings.HasPrefix(quoted[end+1:], `"`) {
					break
				}
				end += 2
			}
			part, s = strings.ReplaceAll(quoted[:end], `""`, `"`), quoted[end+1:]
		} else {
			end := strings.IndexAny(s, "."+space)
			if end < 0 {
				end = len(s)
			}
			if end == 0 {
				return nil
			}
			part, s = strings.Map(func(r rune) rune {
				if 'A' <= r && r <= 'Z' {
					return r + 'a' - 'A'
				}
				return r
			}, s[:end]), s[end:]
		}
		parts = append(parts, part)
		s = strings.TrimLeft(s, space)
		if s == "" {
			return parts
		}
		var more bool
		if s, more = strings.CutPrefix(s, "."); !more {
			return nil
		}
	}
}

// formatCollate returns the COLLATE clause for a column or attribute with an
// explicit collation, or "" for the type's default.
func formatCollate(collation string) string {
	if collation == "" {
		return ""
	}
	return " COLLATE " + quoteIdentAlways(collation)
}

func columnCollationResolvedNamespace(c *Catalog, col *Column) string {
	if col == nil || col.CollationName == "" {
		return ""
	}
	if c != nil && col.UserCollationOID != 0 {
		for _, s := range c.schemas {
			if s != nil {
				if uc := s.Collations[col.CollationName]; uc != nil && uc.OID == col.UserCollationOID {
					return s.Name
				}
			}
		}
	}
	if col.CollationSchema != "" {
		return col.CollationSchema
	}
	if isBuiltinCollationName(col.CollationName) {
		return "pg_catalog"
	}
	return "public"
}

func columnCollationSchema(c *Catalog, col *Column) string {
	if col == nil || col.CollationName == "" {
		return ""
	}
	ns := columnCollationResolvedNamespace(c, col)
	switch ns {
	case "", "pg_catalog":
		if col.CollationSchema == "pg_catalog" {
			return "pg_catalog"
		}
		if c != nil {
			for _, s := range c.schemas {
				if s != nil && s.OID != PGCatalogNamespace && s.Collations[col.CollationName] != nil {
					return "pg_catalog"
				}
			}
		}
		return ""
	case "public":
		if col.UserCollationOID != 0 && (isBuiltinCollationName(col.CollationName) || col.CollationSchema == "public") {
			return "public"
		}
		if col.CollationSchema == "public" {
			return "public"
		}
		return ""
	default:
		return ns
	}
}

func columnCollationKey(c *Catalog, col *Column) string {
	if col == nil || col.CollationName == "" {
		return ""
	}
	if ns := columnCollationResolvedNamespace(c, col); ns != "" {
		return migrationQualifiedName(ns, col.CollationName)
	}
	return quoteIdentAlways(col.CollationName)
}

func formatColumnCollate(c *Catalog, col *Column) string {
	if col == nil || col.CollationName == "" {
		return ""
	}
	if sc := columnCollationSchema(c, col); sc != "" {
		return " COLLATE " + migrationQualifiedName(sc, col.CollationName)
	}
	return formatCollate(col.CollationName)
}

func columnExplicitStorage(c *Catalog, col *Column) string {
	if col == nil || col.Storage == 0 {
		return ""
	}
	if c != nil {
		if typ := c.typeByOID[col.TypeOID]; typ != nil && col.Storage == typ.Storage {
			return ""
		}
	}
	return storageModeKeyword(col.Storage)
}

func storageModeKeyword(stor byte) string {
	switch stor {
	case 'p':
		return "PLAIN"
	case 'e':
		return "EXTERNAL"
	case 'x':
		return "EXTENDED"
	case 'm':
		return "MAIN"
	}
	return ""
}

func columnExplicitCompression(col *Column) string {
	if col == nil {
		return ""
	}
	switch col.Compression {
	case 'p':
		return "pglz"
	case 'l':
		return "lz4"
	}
	return ""
}

// formatPKConstraint formats a PRIMARY KEY constraint clause.
func formatPKConstraint(c *Catalog, rel *Relation, con *Constraint) string {
	cols := columnAttnumsToQuotedNames(rel, con.Columns)
	clause := fmt.Sprintf("CONSTRAINT %s PRIMARY KEY (%s)",
		quoteIdentAlways(con.Name), keyColumnList(cols, con.Period))
	return clause + formatConstraintIndexClauses(c, con, columnAttnumsToQuotedNames(rel, con.IncludeColumns)) + deferrableClause(con.Deferrable, con.Deferred)
}

// formatUniqueConstraint formats a UNIQUE constraint clause.
func formatUniqueConstraint(c *Catalog, rel *Relation, con *Constraint) string {
	cols := columnAttnumsToQuotedNames(rel, con.Columns)
	nulls := ""
	if constraintNullsNotDistinct(c, con) {
		nulls = " NULLS NOT DISTINCT"
	}
	clause := fmt.Sprintf("CONSTRAINT %s UNIQUE%s (%s)",
		quoteIdentAlways(con.Name), nulls, keyColumnList(cols, con.Period))
	return clause + formatConstraintIndexClauses(c, con, columnAttnumsToQuotedNames(rel, con.IncludeColumns)) + deferrableClause(con.Deferrable, con.Deferred)
}

// formatCheckConstraint formats a CHECK constraint clause.
func formatCheckConstraint(con *Constraint) string {
	clause := fmt.Sprintf("CONSTRAINT %s CHECK (%s)",
		quoteIdentAlways(con.Name), con.CheckExpr)
	if con.ConNoInherit {
		clause += " NO INHERIT"
	}
	return clause
}

// resolveAttnumsToNames converts attnums to quoted column names.
func columnAttnumsToQuotedNames(rel *Relation, attnums []int16) []string {
	names := make([]string, 0, len(attnums))
	for _, attnum := range attnums {
		for _, col := range rel.Columns {
			if col.AttNum == attnum {
				names = append(names, quoteIdentAlways(col.Name))
				break
			}
		}
	}
	return names
}
