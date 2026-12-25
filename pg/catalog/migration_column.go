package catalog

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// generateColumnDDL produces ALTER TABLE … ADD/DROP/ALTER COLUMN operations
// for every column change within modified relations.
func generateColumnDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp
	var nnTracker *nnMigrationNameTracker
	if to != nil && to.release.notNullConstraints {
		nnTracker = newNNMigrationNameTracker(from, to, diff)
	}
	rebuilds := generatedRebuilds(from, to, diff)

	// Process modified relations in the exact deterministic (SchemaName, Name)
	// order that PhaseMain executes them so nnTracker reflects earlier column
	// ADD / SET NOT NULL / DROP NOT NULL / RENAME CONSTRAINT mutations.
	var modRels []RelationDiffEntry
	for _, rel := range diff.Relations {
		if rel.Action != DiffModify || len(rel.Columns) == 0 {
			continue
		}
		// Skip views and materialized views — column changes are handled by
		// view DDL (CREATE OR REPLACE VIEW / DROP+CREATE MATERIALIZED VIEW).
		if rel.To != nil && (rel.To.RelKind == 'v' || rel.To.RelKind == 'm') {
			continue
		}
		modRels = append(modRels, rel)
	}
	sort.SliceStable(modRels, func(i, j int) bool {
		if modRels[i].SchemaName != modRels[j].SchemaName {
			return modRels[i].SchemaName < modRels[j].SchemaName
		}
		return modRels[i].Name < modRels[j].Name
	})

	for _, rel := range modRels {
		tableName := fmt.Sprintf("%s.%s", quoteIdentifier(rel.SchemaName), quoteIdentifier(rel.Name))
		if (rel.To != nil && rel.To.Persistence == 't') || isTempSchemaName(rel.SchemaName) {
			tableName = quoteIdentifier(rel.Name)
		}

		// Resolve the owning relation OID for column metadata.
		var relOID uint32
		if rel.To != nil {
			relOID = rel.To.OID
		}
		// The table's renames, and the DROP NOT NULLs they wait for, run
		// before its other changes; the name tracker follows them first.
		renames := planNotNullRenames(from, to, rel.From)
		var schemaOID uint32
		if rel.From != nil && rel.From.Schema != nil {
			schemaOID = rel.From.Schema.OID
		}
		ops = append(ops, notNullRenameOps(renames, "ALTER TABLE", tableName, rel.SchemaName, rel.Name, relOID, nnTracker, schemaOID)...)

		for _, col := range rel.Columns {
			if col.Action != DiffModify && columnChangeFromParent(from, to, rel, col) {
				switch col.Action {
				case DiffAdd:
					// The parent's ADD COLUMN gives the column its own default
					// and NOT NULL, which the table may change.
					ops = append(ops, inheritedColumnOverride(from, to, rel.SchemaName, rel.To, col.To, columnOrigins(to, rel.To, col.Name))...)
				case DiffDrop:
					// A column the table declares too outlives the parent's
					// drop, so it is dropped after it, when it still exists.
					if col.From.IsLocal {
						ops = append(ops, MigrationOp{
							Type:          OpDropColumn,
							SchemaName:    rel.SchemaName,
							ObjectName:    rel.Name,
							SQL:           fmt.Sprintf("ALTER TABLE %s DROP COLUMN IF EXISTS %s", tableName, quoteIdentifier(col.Name)),
							Transactional: true,
							Phase:         PhaseMain,
							ObjType:       'r',
							ObjOID:        relOID,
							Priority:      PriorityColumn,
						})
					}
				default:
				}
				continue
			}
			switch col.Action {
			case DiffAdd:
				colOps := columnAddOps(from, to, tableName, rel.SchemaName, rel.Name, col)
				if nnTracker != nil && col.To != nil && col.To.NotNull && rel.From != nil && rel.From.Schema != nil {
					addedNN := ""
					if rel.To != nil {
						addedNN = to.notNullConstraintName(rel.To, col.To.AttNum)
					}
					if addedNN == "" || addedNN == makePGObjectName(rel.Name, col.Name, "not_null") {
						addedNN = nnTracker.chooseName(rel.From, rel.Name, col.Name)
					}
					nnTracker.add(rel.From.Schema.OID, addedNN)
				}
				for i := range colOps {
					colOps[i].Phase = PhaseMain
					if colOps[i].ObjOID == 0 {
						colOps[i].ObjType = 'r'
						colOps[i].ObjOID = relOID
					}
					colOps[i].Priority = PriorityColumn
				}
				ops = append(ops, colOps...)
				if rel.To != nil && col.To != nil && col.To.NotNull && notNullNoInheritAfter(to, rel.To, col.To) {
					ops = append(ops, notNullNoInheritAfterOps(from, to, rel.SchemaName, rel.To, col.To)...)
				}
			case DiffDrop:
				dropRelOID := relOID
				if rel.From != nil {
					dropRelOID = rel.From.OID
				}
				ops = append(ops, MigrationOp{
					Type:          OpDropColumn,
					SchemaName:    rel.SchemaName,
					ObjectName:    rel.Name,
					SQL:           fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", tableName, quoteIdentifier(col.Name)),
					Transactional: true,
					Phase:         PhasePre,
					ObjType:       'r',
					ObjOID:        dropRelOID,
					Priority:      PriorityColumn,
					generatedDrop: col.From.Generated != 0,
				})
			case DiffModify:
				// A column dropped and added again is wrapModifiedCollationDependents':
				// its ADD COLUMN writes what it becomes, but a NO INHERIT its
				// clause cannot write once its key is back.
				if rel.From != nil && rebuilds[rel.From.OID][col.Name] {
					if rel.To != nil && col.To.NotNull && notNullNoInheritAfter(to, rel.To, col.To) {
						ops = append(ops, notNullNoInheritAfterOps(from, to, rel.SchemaName, rel.To, col.To)...)
					}
					continue
				}
				// A parent's recursing TYPE change converts the column but not
				// its default, so the table drops it first; columnModify sets
				// the target default again.
				if col.From.HasDefault && rel.From != nil && rel.To != nil && columnChangeFromParent(from, to, rel, col) {
					ops = append(ops, MigrationOp{
						Type:          OpAlterColumn,
						SchemaName:    rel.SchemaName,
						ObjectName:    rel.Name,
						SQL:           fmt.Sprintf("ALTER TABLE ONLY %s ALTER COLUMN %s DROP DEFAULT", tableName, quoteIdentifier(col.Name)),
						Transactional: true,
						Phase:         PhasePre,
						ObjType:       'r',
						ObjOID:        relOID,
						Priority:      PriorityColumn,
					})
				}
				modOps := withoutFreeingDrops(renames, "ALTER TABLE", tableName, col.Name,
					columnModifyOpsForStmtWithDiff(from, to, diff, nnTracker, "ALTER TABLE", tableName, rel.SchemaName, rel.Name, col, nil))
				// A STORED column that becomes plain keeps its values through
				// DROP EXPRESSION, which goes among the drops when a column it
				// reads is retyped, dropped or rebuilt: PostgreSQL refuses those
				// while it reads it.
				earlyDropExpression := col.From.Generated == 's' && col.To.Generated == 0 && rel.From != nil && rel.To != nil &&
					generatedReadsChanged(from, to, rel.From, rel.To, col.From)
				for i := range modOps {
					modOps[i].Phase = PhaseMain
					if modOps[i].ObjOID == 0 {
						modOps[i].ObjType = 'r'
						modOps[i].ObjOID = relOID
					}
					modOps[i].Priority = PriorityColumn
					if earlyDropExpression && strings.HasSuffix(modOps[i].SQL, " DROP EXPRESSION") {
						modOps[i].Phase, modOps[i].ObjOID, modOps[i].generatedDrop = PhasePre, rel.From.OID, true
					}
				}
				// A constraint's change goes before the column's own: ADD
				// IDENTITY refuses a NOT VALID one, which VALIDATE CONSTRAINT
				// makes valid. Its replacement goes after: DROP IDENTITY
				// must come before the drop.
				changeOps := notNullConstraintChangeOps(from, to, nnTracker, tableName, rel, col, relOID)
				if notNullReplaced(from.findNotNullConstraint(rel.From, col.From.AttNum), to.findNotNullConstraint(rel.To, col.To.AttNum)) {
					ops = append(ops, modOps...)
					ops = append(ops, changeOps...)
				} else {
					ops = append(ops, changeOps...)
					ops = append(ops, modOps...)
				}
				// A column that becomes NOT NULL takes a NO INHERIT its clause
				// cannot write once its key is back.
				if rel.To != nil && col.To.NotNull && !col.From.NotNull && notNullNoInheritAfter(to, rel.To, col.To) {
					ops = append(ops, notNullNoInheritAfterOps(from, to, rel.SchemaName, rel.To, col.To)...)
				}
			}
		}
	}

	// Determinism is ensured by iterating relations (sorted above) and
	// columns (sorted by name in diff). Within a single column's modifications,
	// the insertion order matters (e.g., DROP DEFAULT → ALTER TYPE → SET DEFAULT),
	// so we use stable sort by schema+table only.
	sort.SliceStable(ops, func(i, j int) bool {
		if ops[i].SchemaName != ops[j].SchemaName {
			return ops[i].SchemaName < ops[j].SchemaName
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return ops
}

// columnAddOps generates an ALTER TABLE … ADD COLUMN statement.
func columnAddOps(from, to *Catalog, tableName, schemaName, relName string, col ColumnDiffEntry) []MigrationOp {
	c := col.To
	typeName := to.FormatType(c.TypeOID, c.TypeMod)

	ddl := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s%s", tableName, quoteIdentifier(c.Name), typeName, formatColumnCollate(to, c))
	if stor := columnExplicitStorage(to, c); stor != "" {
		ddl += " STORAGE " + stor
	}
	if comp := columnExplicitCompression(c); comp != "" {
		ddl += " COMPRESSION " + comp
	}

	var toRel *Relation
	if to != nil {
		toRel = to.GetRelation(schemaName, relName)
	}
	var named, held string
	if c.NotNull {
		var clause string
		clause, named, held = formatAddedColumnNotNullClause(from, to, schemaName, relName, c)
		if held != "" {
			named = ddl + " " + named
		}
		if clause != "" {
			ddl += " " + clause
		}
	}
	rest := ""
	if c.Generated != 0 {
		// A generated column takes GENERATED ALWAYS AS, not DEFAULT.
		if clause := generatedColumnClause(c); clause != "" {
			rest += " " + clause
		}
	} else if c.Identity != 0 {
		switch c.Identity {
		case 'a':
			rest += " GENERATED ALWAYS AS IDENTITY" + identitySequenceOptions(to, toRel, c)
		case 'd':
			rest += " GENERATED BY DEFAULT AS IDENTITY" + identitySequenceOptions(to, toRel, c)
		}
	} else if c.HasDefault && c.Default != "" {
		rest += " DEFAULT " + c.Default
	}

	op := MigrationOp{
		Type:          OpAddColumn,
		SchemaName:    schemaName,
		ObjectName:    relName,
		SQL:           ddl + rest,
		Transactional: true,
	}
	if held != "" {
		op.notNullHeld, op.notNullNamedSQL = held, named+rest
	}
	ops := []MigrationOp{op}
	if nn := notNullAddedAfter(to, toRel, c); nn != nil {
		ops = append(ops, notNullAfterChildrenKey(MigrationOp{
			Type:          OpAddConstraint,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           notNullAddConstraintSQL("ALTER TABLE", tableName, nn, c.Name),
			Transactional: true,
		}, nn))
	}
	return ops
}

// notNullAfterChildrenKey keys a kept table's ADD of an inheritable NOT VALID
// not-null constraint to the constraint, not the table, so it sorts after
// the CREATE TABLE of each child the migration makes. ADD CONSTRAINT gives
// the children it reaches a NOT VALID copy, where CREATE TABLE ... INHERITS
// after it would make a valid one; a new child the target holds valid is
// validated after (generateConstraintDDL).
func notNullAfterChildrenKey(op MigrationOp, nn *Constraint) MigrationOp {
	if !nn.Validated && !nn.ConNoInherit {
		op.ObjType, op.ObjOID = 'c', nn.OID
	}
	return op
}

// generatedColumnRebuilt reports whether a column becomes to only by being
// dropped and added again. PostgreSQL alters no column into a generated one,
// nor one kind into the other, and out of being generated only by DROP
// EXPRESSION, which a VIRTUAL column refuses.
func generatedColumnRebuilt(from, to *Column) bool {
	return from.Generated != to.Generated && (from.Generated != 's' || to.Generated != 0)
}

// generatedRebuilds returns, by table OID in from, the generated columns the
// migration drops and adds again (generatedRebuild). A column a table
// inherits is listed too, though its parent's DROP and ADD COLUMN rebuild it.
func generatedRebuilds(from, to *Catalog, diff *SchemaDiff) map[uint32]map[string]bool {
	out := make(map[uint32]map[string]bool)
	for _, rel := range slices.Concat(diff.Relations, diff.ForeignTables) {
		if rel.Action != DiffModify || rel.From == nil || rel.To == nil {
			continue
		}
		for _, col := range rel.From.Columns {
			if generatedRebuild(from, to, rel.From, rel.To, col) {
				if out[rel.From.OID] == nil {
					out[rel.From.OID] = make(map[string]bool)
				}
				out[rel.From.OID][col.Name] = true
			}
		}
	}
	return out
}

// generatedRebuild reports whether the migration drops col, a column of
// fromRel that toRel keeps, and adds it again: generatedColumnRebuilt says so,
// or it is generated and reads a column the migration retypes, drops or
// rebuilds. PostgreSQL refuses ALTER COLUMN TYPE on a column a generated
// column reads (0A000) and DROP COLUMN of one (2BP01), and SET EXPRESSION
// cannot first stop the reading where the new expression reads a column the
// migration adds. A STORED column that becomes plain keeps its values
// through DROP EXPRESSION instead, which runs before (generatedReadsChanged).
//
// pg: src/backend/commands/tablecmds.c — RememberAllDependentForRebuilding
func generatedRebuild(from, to *Catalog, fromRel, toRel *Relation, col *Column) bool {
	idx, ok := toRel.colByName[col.Name]
	if !ok {
		return false
	}
	toCol := toRel.Columns[idx]
	if generatedColumnRebuilt(col, toCol) {
		return true
	}
	return col.Generated != 0 && toCol.Generated != 0 && generatedReadsChanged(from, to, fromRel, toRel, col)
}

// generatedReadsChanged reports whether col, a generated column of fromRel,
// reads a column the migration retypes, gives another collation, drops, or
// rebuilds for its generation.
func generatedReadsChanged(from, to *Catalog, fromRel, toRel *Relation, col *Column) bool {
	for _, d := range from.deps {
		if d.ObjType != 'r' || d.ObjOID != fromRel.OID || d.ObjSubID != int32(col.AttNum) || d.RefType != 'r' || d.RefOID != fromRel.OID || d.RefSubID <= 0 {
			continue
		}
		fi, ok := fromRel.colByName[resolveAttNum(fromRel, int16(d.RefSubID))]
		if !ok {
			continue
		}
		read := fromRel.Columns[fi]
		idx, ok := toRel.colByName[read.Name]
		if !ok {
			return true
		}
		now := toRel.Columns[idx]
		if generatedColumnRebuilt(read, now) || from.FormatType(read.TypeOID, read.TypeMod) != to.FormatType(now.TypeOID, now.TypeMod) ||
			columnCollationKey(from, read) != columnCollationKey(to, now) {
			return true
		}
	}
	return false
}

// virtualExpressionChanges reports whether a VIRTUAL column of the table takes
// a new expression from from to to.
func virtualExpressionChanges(from, to *Relation) bool {
	if from == nil || to == nil {
		return false
	}
	for _, fromCol := range from.Columns {
		if idx, ok := to.colByName[fromCol.Name]; ok {
			toCol := to.Columns[idx]
			if fromCol.Generated == 'v' && toCol.Generated == 'v' && fromCol.GenerationExpr != toCol.GenerationExpr {
				return true
			}
		}
	}
	return false
}

// descendantExpressionOps gives back their own generation expressions to the
// descendants of rel that keep one: SET EXPRESSION recurses and gives every
// descendant the new one, and a descendant's own is set again with ALTER
// TABLE ONLY. A descendant whose own expression changes is left to its own
// SET EXPRESSION, which does the same below it.
func descendantExpressionOps(from, to *Catalog, rel *Relation, col *Column) []MigrationOp {
	if rel == nil {
		return nil
	}
	var ops []MigrationOp
	queue := from.findChildRelations(rel.OID)
	seen := make(map[uint32]bool)
	for len(queue) > 0 {
		child := from.GetRelationByOID(queue[0])
		queue = queue[1:]
		if child == nil || child.Schema == nil || seen[child.OID] {
			continue
		}
		seen[child.OID] = true
		toChild := to.GetRelation(child.Schema.Name, child.Name)
		fi, ok := child.colByName[col.Name]
		if toChild == nil || !ok {
			continue
		}
		ti, ok := toChild.colByName[col.Name]
		if !ok {
			continue
		}
		was, now := child.Columns[fi], toChild.Columns[ti]
		if was.Generated != now.Generated || was.GenerationExpr != now.GenerationExpr {
			continue
		}
		if now.Generated == col.Generated && now.GenerationExpr != col.GenerationExpr {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    child.Schema.Name,
				ObjectName:    child.Name,
				SQL:           fmt.Sprintf("ALTER TABLE ONLY %s ALTER COLUMN %s SET EXPRESSION AS (%s)", migrationTableName(child), quoteIdentifier(now.Name), now.GenerationExpr),
				Transactional: true,
			})
		}
		queue = append(queue, from.findChildRelations(child.OID)...)
	}
	return ops
}

// virtualExpressionReaches reports whether a SET EXPRESSION on a VIRTUAL
// column reaches rel: a column of rel or of a table above it takes a new
// expression, and the ancestor's SET EXPRESSION recurses.
func virtualExpressionReaches(from, to *Catalog, rel *Relation) bool {
	seen := make(map[uint32]bool)
	var walk func(r *Relation) bool
	walk = func(r *Relation) bool {
		if r == nil || r.Schema == nil || seen[r.OID] {
			return false
		}
		seen[r.OID] = true
		if virtualExpressionChanges(r, to.GetRelation(r.Schema.Name, r.Name)) {
			return true
		}
		for _, parentOID := range relationParents(r) {
			if walk(from.GetRelationByOID(parentOID)) {
				return true
			}
		}
		return false
	}
	return walk(rel)
}

// generatedColumnClause writes a generated column's GENERATED ALWAYS AS clause
// with the kind PostgreSQL stores, STORED or VIRTUAL (PostgreSQL 18), or ""
// for a column with no generation expression.
func generatedColumnClause(col *Column) string {
	if col.Generated == 0 {
		return ""
	}
	expr := col.GenerationExpr
	if expr == "" {
		expr = col.Default // catalog sometimes stores it in Default
	}
	if expr == "" {
		return ""
	}
	kind := "STORED"
	if col.Generated == 'v' {
		kind = "VIRTUAL"
	}
	return "GENERATED ALWAYS AS (" + expr + ") " + kind
}

func columnModifyOpsForStmt(from, to *Catalog, alterStmt, tableName, schemaName, relName string, col ColumnDiffEntry, skipCheckNames map[string]bool) []MigrationOp {
	return columnModifyOpsForStmtWithDiff(from, to, nil, nil, alterStmt, tableName, schemaName, relName, col, skipCheckNames)
}

func columnModifyOpsForStmtWithDiff(from, to *Catalog, diff *SchemaDiff, nnTracker *nnMigrationNameTracker, alterStmt, tableName, schemaName, relName string, col ColumnDiffEntry, skipCheckNames map[string]bool) []MigrationOp {
	oldCol := col.From
	newCol := col.To
	var ops []MigrationOp

	colRef := fmt.Sprintf("%s %s ALTER COLUMN %s", alterStmt, tableName, quoteIdentifier(newCol.Name))

	// A column rebuilt for its generation is dropped and added again, with
	// what depends on it, by wrapModifiedCollationDependents.
	if generatedColumnRebuilt(oldCol, newCol) {
		return nil
	}
	generatedChanged := oldCol.Generated != newCol.Generated

	addingIdentity := oldCol.Identity == 0 && newCol.Identity != 0
	droppingIdentity := oldCol.Identity != 0 && newCol.Identity == 0

	typeChanged := from.FormatType(oldCol.TypeOID, oldCol.TypeMod) != to.FormatType(newCol.TypeOID, newCol.TypeMod)
	fromRel, toRel := from.GetRelation(schemaName, relName), to.GetRelation(schemaName, relName)
	// The parent's ALTER COLUMN TYPE retypes a column the table only inherits.
	typeFromParent := fromRel != nil && toRel != nil && columnChangeFromParent(from, to, RelationDiffEntry{From: fromRel, To: toRel}, col)
	if typeFromParent {
		typeChanged = false
	}
	defaultRef := colRef
	if alterStmt == "ALTER TABLE" && hasInheritanceChildren(from, fromRel) {
		defaultRef = fmt.Sprintf("ALTER TABLE ONLY %s ALTER COLUMN %s", tableName, quoteIdentifier(newCol.Name))
	}

	// When type changes and the old column has a default, we must drop the
	// default first, then change the type, then re-set the new default.
	needDefaultSandwich := typeChanged && oldCol.HasDefault && oldCol.Default != "" && oldCol.Generated == 0 && newCol.Generated == 0

	// When type changes, find CHECK constraints on the table that reference
	// the column. PG requires dropping CHECK constraints before ALTER TYPE.
	// While a VIRTUAL column of the table takes a new expression, the table's
	// own CHECK constraints are wrapModifiedCollationDependents', which drops
	// them before every column change and adds them after SET EXPRESSION.
	virtualExpressionChanged := virtualExpressionReaches(from, to, fromRel)
	var checkConstraints []*Constraint
	if typeChanged {
		fromRel := from.GetRelation(schemaName, relName)
		if fromRel != nil {
			for _, con := range from.ConstraintsOf(fromRel.OID) {
				if con.Type != ConstraintCheck || skipCheckNames[con.Name] {
					continue
				}
				if virtualExpressionChanged {
					continue
				}
				// Check if the constraint expression references this column name.
				// A simple heuristic: the CHECK expression text contains the column name.
				// This covers cases like "val > 0" for column "val".
				if containsColumnRef(con.CheckExpr, oldCol.Name) {
					checkConstraints = append(checkConstraints, con)
				}
			}
		}
	}

	// --- DROP CHECK constraints before type change ---
	for _, con := range checkConstraints {
		ops = append(ops, MigrationOp{
			Type:          OpDropConstraint,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s %s DROP CONSTRAINT %s", alterStmt, tableName, quoteIdentifier(con.Name)),
			Transactional: true,
		})
	}

	// --- DROP DEFAULT before type change (if sandwich) ---
	if needDefaultSandwich {
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s DROP DEFAULT", defaultRef),
			Transactional: true,
		})
	}

	// --- Type or collation change ---
	alterTypeEmitted := typeChanged || !typeFromParent && columnCollationKey(from, oldCol) != columnCollationKey(to, newCol)
	if alterTypeEmitted {
		newType := to.FormatType(newCol.TypeOID, newCol.TypeMod)
		alterType := fmt.Sprintf("%s TYPE %s%s", colRef, newType, formatColumnCollate(to, newCol))

		// Check if an implicit (assignment) cast exists.
		pathway, _ := from.FindCoercionPathway(oldCol.TypeOID, newCol.TypeOID, 'a')
		if pathway == CoercionNone {
			// Need explicit USING clause.
			alterType += fmt.Sprintf(" USING %s::%s", quoteIdentifier(newCol.Name), newType)
		}

		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           alterType,
			Transactional: true,
		})
	}

	// --- SET DEFAULT after type change (if sandwich) ---
	if needDefaultSandwich && newCol.HasDefault && newCol.Default != "" {
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s SET DEFAULT %s", defaultRef, newCol.Default),
			Transactional: true,
		})
	}

	// --- Re-add CHECK constraints after type change ---
	// Use the target catalog's constraint expressions (which may reference the new type).
	for _, oldCon := range checkConstraints {
		checkExpr := oldCon.CheckExpr
		shape := *oldCon
		noInherit := oldCon.ConNoInherit
		// Look up the constraint in the target catalog for the updated expression.
		toRel := to.GetRelation(schemaName, relName)
		if toRel != nil {
			for _, newCon := range to.ConstraintsOf(toRel.OID) {
				if newCon.Type == ConstraintCheck && newCon.Name == oldCon.Name {
					checkExpr = newCon.CheckExpr
					shape = *newCon
					noInherit = newCon.ConNoInherit
					break
				}
			}
		}
		sql := fmt.Sprintf("%s %s ADD CONSTRAINT %s CHECK (%s)", alterStmt, tableName, quoteIdentifier(oldCon.Name), checkExpr)
		if noInherit {
			sql += " NO INHERIT"
		}
		sql += constraintValidityClause(&shape)
		ops = append(ops, MigrationOp{
			Type:          OpAddConstraint,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           sql,
			Transactional: true,
		})
	}

	// --- Default after a parent's TYPE change, which dropped it first ---
	if typeFromParent && oldCol.HasDefault {
		if newCol.HasDefault && newCol.Default != "" {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s SET DEFAULT %s", defaultRef, newCol.Default),
				Transactional: true,
			})
		}
	} else if !needDefaultSandwich && !typeChanged && !addingIdentity && !droppingIdentity && oldCol.Generated == 0 && newCol.Generated == 0 {
		// --- Default change (without type change) ---
		// Skip default changes when identity is being added or dropped, because
		// identity manages its own sequence-based default automatically.
		if oldCol.HasDefault && !newCol.HasDefault {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s DROP DEFAULT", defaultRef),
				Transactional: true,
			})
		} else if newCol.HasDefault && newCol.Default != "" && (oldCol.Default != newCol.Default || !oldCol.HasDefault) {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s SET DEFAULT %s", defaultRef, newCol.Default),
				Transactional: true,
			})
		}
	}

	// --- Generation expression: a new one, or a STORED column made plain ---
	switch {
	case oldCol.Generated != 0 && oldCol.Generated == newCol.Generated && oldCol.GenerationExpr != newCol.GenerationExpr:
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s SET EXPRESSION AS (%s)", colRef, newCol.GenerationExpr),
			Transactional: true,
		})
		for _, op := range descendantExpressionOps(from, to, fromRel, newCol) {
			// It runs with the table's own, after its SET EXPRESSION.
			op.SchemaName, op.ObjectName = schemaName, relName
			ops = append(ops, op)
		}
	case generatedChanged:
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s DROP EXPRESSION", colRef),
			Transactional: true,
		})
		if newCol.HasDefault && newCol.Default != "" {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s SET DEFAULT %s", defaultRef, newCol.Default),
				Transactional: true,
			})
		}
	}

	// --- DROP IDENTITY (must come before DROP NOT NULL) ---
	if droppingIdentity && (alterStmt != "ALTER TABLE" || !identityDropMoved(from, to, fromRel, newCol.Name)) {
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s DROP IDENTITY", colRef),
			Transactional: true,
		})
	}

	// --- NOT NULL change (between DROP IDENTITY and ADD IDENTITY) ---
	// SET NOT NULL must come before ADD IDENTITY (PG requires NOT NULL for identity).
	// DROP NOT NULL must come after DROP IDENTITY.
	// A descendant that gains a constraint of its own on the column while
	// the table gains one adds it first, under its name: the table's then
	// merges with it, where the descendant's would find the table's copy and
	// be refused (55000) or merge into it under the table's name.
	descendantAdds := func(inherited string) (before, after []MigrationOp) {
		if alterStmt != "ALTER TABLE" || !to.release.notNullConstraints {
			return nil, nil
		}
		return descendantNotNullAddOps(from, to, nnTracker, fromRel, newCol.Name, inherited)
	}
	if oldCol.NotNull != newCol.NotNull {
		if newCol.NotNull && alterStmt == "ALTER TABLE" && notNullAddedForAncestor(from, to, diff, fromRel, toRel, newCol) {
			// The ancestor's descendantNotNullAddOps add it.
		} else if nn := notNullAddedWithClauses(to, toRel, newCol); newCol.NotNull && nn != nil && (alterStmt == "ALTER TABLE" || alterStmt == "ALTER FOREIGN TABLE") {
			// SET NOT NULL makes a valid constraint every child takes; a
			// NO INHERIT or NOT VALID one is added as such, under its name.
			add := notNullAfterChildrenKey(MigrationOp{
				Type:          OpAddConstraint,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           notNullAddConstraintSQL(alterStmt, tableName, notNullAsAdded(to, toRel, newCol, nn), newCol.Name),
				Transactional: true,
			}, nn)
			before, _ := descendantAdds("")
			for _, d := range before {
				d.SchemaName, d.ObjectName, d.ObjType, d.ObjOID = schemaName, relName, add.ObjType, add.ObjOID
				ops = append(ops, d)
			}
			ops = append(ops, add)
			if alterStmt == "ALTER TABLE" && !nn.Validated && !nn.ConNoInherit {
				for _, v := range descendantNotNullValidateOps(from, to, fromRel, newCol.Name) {
					v.SchemaName, v.ObjectName, v.ObjType, v.ObjOID = schemaName, relName, add.ObjType, add.ObjOID
					ops = append(ops, v)
				}
			}
			if nnTracker != nil && fromRel != nil && fromRel.Schema != nil {
				nnTracker.add(fromRel.Schema.OID, nn.Name)
			}
		} else if newCol.NotNull && alterStmt == "ALTER TABLE" && (ancestorInheritingNotNull(from, to, diff, fromRel, toRel, newCol) ||
			inheritedNotNullOnly(to, toRel, newCol) && ancestorSettingNotNull(from, diff, fromRel, newCol.Name)) {
			// The parent's change gives the column the constraint it only
			// inherits; SET NOT NULL here would make it the table's own. A
			// parent's NOT VALID one reaches it NOT VALID, so one the table
			// holds valid is validated after it.
			if nn := to.findNotNullConstraint(toRel, newCol.AttNum); nn.Validated && parentNotNullNotValid(to, toRel, newCol.Name) &&
				!ancestorAddsNotValidNotNull(from, to, diff, fromRel, newCol.Name) {
				ops = append(ops, MigrationOp{
					Type:          OpAlterTable,
					SchemaName:    schemaName,
					ObjectName:    relName,
					SQL:           fmt.Sprintf("%s %s VALIDATE CONSTRAINT %s", alterStmt, tableName, quoteIdentifier(nn.Name)),
					Transactional: true,
				})
			}
		} else if newCol.NotNull {
			before, after := descendantAdds(notNullSetPassesDown(from, to, diff, nnTracker, fromRel, toRel, newCol))
			for _, d := range before {
				d.SchemaName, d.ObjectName = schemaName, relName
				ops = append(ops, d)
			}
			set := MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s SET NOT NULL", colRef),
				Transactional: true,
			}
			var rename *MigrationOp
			if alterStmt == "ALTER TABLE" && to != nil && to.release.notNullConstraints {
				toRel := to.GetRelation(schemaName, relName)
				var fromRel *Relation
				if from != nil {
					fromRel = from.GetRelation(schemaName, relName)
				}
				if toRel != nil && !ancestorSettingNotNull(from, diff, fromRel, newCol.Name) {
					var toNNCon *Constraint
					for _, con := range to.consByRel[toRel.OID] {
						if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == newCol.AttNum {
							toNNCon = con
							break
						}
					}
					var defaultNN string
					if nnTracker != nil {
						defaultNN = nnTracker.chooseName(fromRel, relName, newCol.Name)
					} else {
						defaultNN = predictedSetNotNullName(from, to, diff, fromRel, relName, newCol.Name)
					}
					finalNN := defaultNN
					if toNNCon != nil && toNNCon.ConIsLocal && toNNCon.Name != "" && toNNCon.Name != defaultNN {
						// SET NOT NULL names the constraint by default, and a
						// RENAME gives it the target's name, unless the RENAME
						// would not reach every copy: a descendant holding or
						// gaining its own keeps its name (42704). ADD CONSTRAINT
						// names it at once then.
						if setNotNullRenameReaches(from, to, fromRel, newCol.Name) {
							rename = &MigrationOp{
								Type:          OpAlterColumn,
								SchemaName:    schemaName,
								ObjectName:    relName,
								SQL:           fmt.Sprintf("%s %s RENAME CONSTRAINT %s TO %s", alterStmt, tableName, quoteIdentifier(defaultNN), quoteIdentifier(toNNCon.Name)),
								Transactional: true,
							}
						} else {
							set.Type = OpAddConstraint
							set.SQL = notNullAddConstraintSQL(alterStmt, tableName, toNNCon, newCol.Name)
						}
						finalNN = toNNCon.Name
					}
					if nnTracker != nil && fromRel != nil && fromRel.Schema != nil {
						nnTracker.add(fromRel.Schema.OID, finalNN)
					}
				}
			}
			ops = append(ops, set)
			if rename != nil {
				ops = append(ops, *rename)
			}
			// The children that hold the constraint the table's passes
			// down as their own make it theirs after it.
			for _, d := range after {
				d.SchemaName, d.ObjectName = schemaName, relName
				ops = append(ops, d)
			}
		} else if alterStmt != "ALTER TABLE" || !noInheritDeferredAbove(from, to, fromRel, newCol.Name) {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s DROP NOT NULL", colRef),
				Transactional: true,
			})
			if nnTracker != nil && from != nil && from.release.notNullConstraints {
				if fromRel := from.GetRelation(schemaName, relName); fromRel != nil && fromRel.Schema != nil {
					if oldNN := from.notNullConstraintName(fromRel, oldCol.AttNum); oldNN != "" {
						nnTracker.remove(fromRel.Schema.OID, oldNN)
					}
				}
			}
		}
	}

	// --- ADD IDENTITY (must come after SET NOT NULL) ---
	if addingIdentity {
		var toRel *Relation
		if to != nil {
			toRel = to.GetRelation(schemaName, relName)
		}
		options := identitySequenceOptions(to, toRel, newCol)
		if newCol.Identity == 'a' {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s ADD GENERATED ALWAYS AS IDENTITY%s", colRef, options),
				Transactional: true,
			})
		} else if newCol.Identity == 'd' {
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s ADD GENERATED BY DEFAULT AS IDENTITY%s", colRef, options),
				Transactional: true,
			})
		}
	}

	// --- SET GENERATED of a kept identity, which a partition takes from its root ---
	if oldCol.Identity != 0 && newCol.Identity != 0 && oldCol.Identity != newCol.Identity && !isPartitionRelation(to.GetRelation(schemaName, relName)) {
		when := "ALWAYS"
		if newCol.Identity == 'd' {
			when = "BY DEFAULT"
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s SET GENERATED %s", colRef, when),
			Transactional: true,
		})
	}

	// --- SET the sequence options of a kept identity ---
	if oldCol.Identity != 0 && newCol.Identity != 0 {
		fromRel, toRel := from.GetRelation(schemaName, relName), to.GetRelation(schemaName, relName)
		if fromRel != nil && toRel != nil && identityOptionsChanged(from, to, fromRel, toRel, oldCol, newCol) {
			x, y := from.identitySequenceOf(fromRel, oldCol.AttNum), to.identitySequenceOf(toRel, newCol.AttNum)
			sets := identitySequenceAlterations(x, y)
			// The lock comes from ALTER TABLE, which locks the table before its sequence as
			// inserts do.
			lock := fmt.Sprintf("%s SET INCREMENT BY %d", colRef, x.Increment)
			advance, restart := sequenceRangeAdvance(lock, formatSequenceTargetName(schemaName, x), x, y)
			if restart != "" {
				sets += " " + restart
			}
			ops = append(ops, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    schemaName,
				ObjectName:    relName,
				SQL:           fmt.Sprintf("%s%s %s", advance, colRef, sets),
				Transactional: true,
			})
		}
	}

	oldStor := columnExplicitStorage(from, oldCol)
	newStor := columnExplicitStorage(to, newCol)
	if oldStor != newStor || (alterTypeEmitted && newStor != "") {
		mode := newStor
		if mode == "" {
			mode = "DEFAULT"
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s SET STORAGE %s", colRef, mode),
			Transactional: true,
		})
	}

	if oldCol.Compression != newCol.Compression || (alterTypeEmitted && newCol.Compression != 0) {
		comp := columnExplicitCompression(newCol)
		if comp == "" {
			comp = "DEFAULT"
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           fmt.Sprintf("%s SET COMPRESSION %s", colRef, comp),
			Transactional: true,
		})
	}

	return ops
}

// notNullAddedForAncestor reports whether a column that becomes NOT NULL
// under a constraint of the table's own takes it from an ancestor's
// descendantNotNullAddOps: an ancestor gains a constraint on the column too,
// and adds the table's before its own (PostgreSQL 18).
func notNullAddedForAncestor(from, to *Catalog, diff *SchemaDiff, fromRel, toRel *Relation, col *Column) bool {
	if !to.release.notNullConstraints {
		return false
	}
	nn := to.findNotNullConstraint(toRel, col.AttNum)
	return nn != nil && nn.ConIsLocal && ancestorSettingNotNull(from, diff, fromRel, col.Name)
}

// descendantNotNullAddOps adds the not-null constraints the descendants of
// rel gain as their own on the column, each under its name, the deepest
// first, so that each table's add merges with those below it. They run in
// rel's sequence, before rel's own, which merges with them too
// (notNullAddedForAncestor). inherited is the name rel's SET NOT NULL gives
// the copies it passes down, "" where rel's does not set one
// (notNullSetPassesDown): a child of rel alone that holds the constraint
// under that name as its own takes it from rel and makes it its own after
// rel's, in after, with ALTER TABLE ONLY ... SET NOT NULL, the syntax
// PostgreSQL 12 to 17 take. Where another descendant's add takes that name,
// rel's would choose another, and every child is added before.
//
// pg: src/backend/catalog/heap.c — AdjustNotNullInheritance
func descendantNotNullAddOps(from, to *Catalog, nnTracker *nnMigrationNameTracker, rel *Relation, colName, inherited string) (before, after []MigrationOp) {
	type add struct {
		child *Relation
		nn    *Constraint
		later bool
	}
	var adds []add
	taken := false
	seen := make(map[uint32]bool)
	var walk func(r *Relation)
	walk = func(r *Relation) {
		for _, childOID := range from.findChildRelations(r.OID) {
			child := from.relationByOID[childOID]
			if child == nil || child.Schema == nil || seen[child.OID] {
				continue
			}
			seen[child.OID] = true
			walk(child)
			fi, ok := child.colByName[colName]
			toChild := to.GetRelation(child.Schema.Name, child.Name)
			if !ok || toChild == nil || child.Columns[fi].NotNull {
				continue
			}
			ti, ok := toChild.colByName[colName]
			if !ok {
				continue
			}
			nn := to.findNotNullConstraint(toChild, toChild.Columns[ti].AttNum)
			if nn == nil || !nn.ConIsLocal {
				continue
			}
			later := inherited != "" && r == rel && len(relationParents(child)) == 1 && notNullSetMakes(nn, inherited)
			taken = taken || !later && nn.Name == inherited
			adds = append(adds, add{child, nn, later})
		}
	}
	walk(rel)
	for _, a := range adds {
		if nnTracker != nil {
			key := fmt.Sprintf("%d.%s", a.child.OID, colName)
			if nnTracker.descendantAdded[key] {
				continue
			}
			nnTracker.descendantAdded[key] = true
		}
		tableName := migrationTableName(a.child)
		if a.later && !taken {
			after = append(after, MigrationOp{
				Type:          OpAlterColumn,
				SchemaName:    a.child.Schema.Name,
				ObjectName:    a.child.Name,
				SQL:           fmt.Sprintf("ALTER TABLE ONLY %s ALTER COLUMN %s SET NOT NULL", tableName, quoteIdentifier(colName)),
				Transactional: true,
			})
			continue
		}
		// SET NOT NULL reaches the child's children as ADD CONSTRAINT does,
		// and states one under the name it chooses in the syntax PostgreSQL
		// 12 to 17 take.
		sql := notNullAddConstraintSQL("ALTER TABLE", tableName, a.nn, colName)
		if notNullSetMakes(a.nn, nnTracker.chooseName(a.child, a.child.Name, colName)) && notNullSetNameFree(from, to, a.child, colName, a.nn.Name, false) {
			sql = fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL", tableName, quoteIdentifier(colName))
		}
		before = append(before, MigrationOp{
			Type:          OpAddConstraint,
			SchemaName:    a.child.Schema.Name,
			ObjectName:    a.child.Name,
			SQL:           sql,
			Transactional: true,
		})
		if nnTracker != nil {
			nnTracker.add(a.child.Schema.OID, a.nn.Name)
		}
	}
	return before, after
}

// notNullSetPassesDown returns the name of the not-null constraint the
// table's SET NOT NULL on col makes and passes down to its children, where
// the target holds it so: valid, inheritable and of the table's own, under
// the name the statement chooses, with no ancestor setting one too. It
// returns "" otherwise.
func notNullSetPassesDown(from, to *Catalog, diff *SchemaDiff, nnTracker *nnMigrationNameTracker, fromRel, toRel *Relation, col *Column) string {
	if to == nil || !to.release.notNullConstraints || fromRel == nil || toRel == nil || ancestorSettingNotNull(from, diff, fromRel, col.Name) {
		return ""
	}
	nn := to.findNotNullConstraint(toRel, col.AttNum)
	if nn == nil || !nn.ConIsLocal {
		return ""
	}
	name := predictedSetNotNullName(from, to, diff, fromRel, fromRel.Name, col.Name)
	if nnTracker != nil {
		name = nnTracker.chooseName(fromRel, fromRel.Name, col.Name)
	}
	if !notNullSetMakes(nn, name) || !notNullSetNameFree(from, to, fromRel, col.Name, name, true) {
		return ""
	}
	return name
}

// descendantNotNullValidateOps validates, after rel's ADD of an inheritable
// NOT VALID not-null constraint, the descendants it reaches that the target
// holds valid: the ADD gives them NOT VALID copies, and their VALIDATE
// validates those below them too. The ADD sorts after the new tables
// (notNullAfterChildrenKey), so the VALIDATEs run in its sequence.
func descendantNotNullValidateOps(from, to *Catalog, rel *Relation, colName string) []MigrationOp {
	var ops []MigrationOp
	seen := make(map[uint32]bool)
	var walk func(r *Relation)
	walk = func(r *Relation) {
		for _, childOID := range from.findChildRelations(r.OID) {
			child := from.relationByOID[childOID]
			if child == nil || child.Schema == nil || seen[child.OID] {
				continue
			}
			seen[child.OID] = true
			cx, cy := notNullConstraintPair(from, to, child, colName)
			if cx != nil || cy == nil || cy.ConIsLocal {
				continue
			}
			if !cy.Validated {
				walk(child)
				continue
			}
			ops = append(ops, MigrationOp{
				Type:          OpAlterTable,
				SQL:           fmt.Sprintf("ALTER TABLE %s VALIDATE CONSTRAINT %s", migrationTableName(child), quoteIdentifier(cy.Name)),
				Transactional: true,
			})
		}
	}
	walk(rel)
	return ops
}

// ancestorAddsNotValidNotNull reports whether a table above rel adds an
// inheritable NOT VALID not-null constraint on the column in the migration,
// whose descendantNotNullValidateOps validate rel's copy.
func ancestorAddsNotValidNotNull(from, to *Catalog, diff *SchemaDiff, rel *Relation, colName string) bool {
	if diff == nil || rel == nil {
		return false
	}
	adding := make(map[uint32]bool)
	for _, entry := range diff.Relations {
		if entry.Action != DiffModify || entry.From == nil || entry.To == nil {
			continue
		}
		for _, c := range entry.Columns {
			if c.Action == DiffModify && c.Name == colName && c.From != nil && c.To != nil && !c.From.NotNull && c.To.NotNull {
				if nn := to.findNotNullConstraint(entry.To, c.To.AttNum); nn != nil && nn.ConIsLocal && !nn.Validated && !nn.ConNoInherit {
					adding[entry.From.OID] = true
				}
			}
		}
	}
	seen := make(map[uint32]bool)
	var walk func(r *Relation) bool
	walk = func(r *Relation) bool {
		for _, parentOID := range relationParents(r) {
			if seen[parentOID] {
				continue
			}
			seen[parentOID] = true
			if adding[parentOID] || walk(from.relationByOID[parentOID]) {
				return true
			}
		}
		return false
	}
	return walk(rel)
}

// ancestorSettingNotNull reports whether any ancestor of fromRel is also
// transitioning colName from nullable to NOT NULL in diff (in which case
// recursive SET NOT NULL from the parent already creates the child's constraint).
func ancestorSettingNotNull(from *Catalog, diff *SchemaDiff, fromRel *Relation, colName string) bool {
	if from == nil || diff == nil || fromRel == nil {
		return false
	}
	setting := make(map[string]bool)
	for _, rel := range diff.Relations {
		if rel.Action != DiffModify {
			continue
		}
		for _, c := range rel.Columns {
			if c.Action == DiffModify && c.Name == colName && c.From != nil && c.To != nil && !c.From.NotNull && c.To.NotNull {
				setting[rel.SchemaName+"\x00"+rel.Name] = true
				break
			}
		}
	}
	if len(setting) == 0 {
		return false
	}
	visited := make(map[uint32]bool)
	var walk func(r *Relation) bool
	walk = func(r *Relation) bool {
		if r == nil || visited[r.OID] {
			return false
		}
		visited[r.OID] = true
		var parents []uint32
		if r.PartitionOf != 0 {
			parents = append(parents, r.PartitionOf)
		}
		parents = append(parents, r.InhParents...)
		for _, poid := range parents {
			p := from.relationByOID[poid]
			if p == nil || p.Schema == nil {
				continue
			}
			if setting[p.Schema.Name+"\x00"+p.Name] || walk(p) {
				return true
			}
		}
		return false
	}
	return walk(fromRel)
}

// nnMigrationNameTracker tracks live constraint-name counts per schema across
// PhaseMain column operations (starting from from's namespace after PhasePre
// drops) so generated SET NOT NULL default names account for earlier ADD COLUMN,
// SET NOT NULL, DROP NOT NULL, and RENAME CONSTRAINT statements.
type nnMigrationNameTracker struct {
	from   *Catalog
	counts map[uint32]map[string]int
	// descendantAdded holds the descendant columns, by table OID in from
	// and name, whose not-null constraint descendantNotNullAddOps has added:
	// a descendant of several parents that gain one is added once.
	descendantAdded map[string]bool
}

func newNNMigrationNameTracker(from, to *Catalog, diff *SchemaDiff) *nnMigrationNameTracker {
	t := &nnMigrationNameTracker{
		from:            from,
		counts:          make(map[uint32]map[string]int),
		descendantAdded: make(map[string]bool),
	}
	if from == nil {
		return t
	}
	droppedCons := make(map[uint32]bool)
	// The domain constraints the migration drops, by OID: two domains of a
	// schema may hold constraints of one name.
	droppedDomainCons := make(map[uint32]bool)
	if diff != nil {
		markRelCons := func(r *Relation) {
			if r == nil {
				return
			}
			for _, con := range from.consByRel[r.OID] {
				droppedCons[con.OID] = true
			}
		}
		markRelEntry := func(entry RelationDiffEntry) {
			if entry.From == nil {
				return
			}
			if entry.Action == DiffDrop {
				markRelCons(entry.From)
				return
			}
			if entry.Action != DiffModify {
				return
			}
			dropNames := make(map[string]bool)
			for _, ce := range entry.Constraints {
				if ce.Action == DiffDrop || ce.Action == DiffModify {
					dropNames[ce.Name] = true
				}
			}
			dropCols := make(map[int16]bool)
			for _, col := range entry.Columns {
				if col.Action == DiffDrop && col.From != nil {
					dropCols[col.From.AttNum] = true
				}
			}
			for _, con := range from.consByRel[entry.From.OID] {
				if dropNames[con.Name] {
					droppedCons[con.OID] = true
					continue
				}
				for _, att := range con.Columns {
					if dropCols[att] {
						droppedCons[con.OID] = true
						break
					}
				}
			}
		}
		for _, re := range diff.Relations {
			markRelEntry(re)
		}
		for _, fe := range diff.ForeignTables {
			markRelEntry(fe)
		}
		for _, de := range diff.Domains {
			if de.From == nil {
				continue
			}
			bt := from.typeByOID[de.From.TypeOID]
			if bt == nil {
				continue
			}
			if de.Action == DiffDrop {
				for _, dc := range de.From.allConstraints() {
					droppedDomainCons[dc.OID] = true
				}
				continue
			}
			if de.Action == DiffModify && de.To != nil {
				kept := make(map[string]bool, len(de.To.Constraints))
				for _, dc := range de.To.Constraints {
					kept[dc.Name] = true
				}
				for _, dc := range de.From.Constraints {
					if !kept[dc.Name] {
						droppedDomainCons[dc.OID] = true
					}
				}
				// A not-null constraint goes with DROP NOT NULL, or by name
				// when a CHECK takes it; the migration renames none for its
				// name alone.
				if !de.To.NotNull || domainNotNullRenamedForCheck(de.From, de.To) {
					for _, dc := range de.From.notNullConstraints {
						droppedDomainCons[dc.OID] = true
					}
				}
			}
		}
	}

	for _, con := range from.constraints {
		if droppedCons[con.OID] {
			continue
		}
		conNS := con.Namespace
		if conNS == 0 {
			if rel := from.relationByOID[con.RelOID]; rel != nil && rel.Schema != nil {
				conNS = rel.Schema.OID
			}
		}
		if conNS != 0 {
			t.add(conNS, con.Name)
		}
	}
	for typeOID, dt := range from.domainTypes {
		bt := from.typeByOID[typeOID]
		if bt == nil {
			continue
		}
		for _, dc := range dt.allConstraints() {
			if droppedDomainCons[dc.OID] {
				continue
			}
			t.add(bt.Namespace, dc.Name)
		}
	}

	// Account for inline constraints created before PriorityColumn (PriorityType
	// domains and PriorityTable new tables / foreign tables).
	if diff != nil && to != nil {
		schemaOID := func(schemaName string) uint32 {
			if s := from.schemaByName[schemaName]; s != nil {
				return s.OID
			}
			return 0
		}
		for _, de := range diff.Domains {
			if de.To == nil {
				continue
			}
			nsOID := schemaOID(de.SchemaName)
			if nsOID == 0 {
				continue
			}
			switch de.Action {
			case DiffAdd:
				for _, dc := range de.To.allConstraints() {
					t.add(nsOID, dc.Name)
				}
			case DiffModify:
				var had map[string]bool
				if de.From != nil {
					had = make(map[string]bool, len(de.From.Constraints))
					for _, dc := range de.From.allConstraints() {
						had[dc.Name] = true
					}
				}
				for _, dc := range de.To.Constraints {
					if !had[dc.Name] {
						t.add(nsOID, dc.Name)
					}
				}
				// A not-null constraint comes in under the target's name
				// only where the migration adds the NOT NULL or renames it
				// for a CHECK; for its name alone it does nothing.
				// A name only a constraint the migration drops held is free
				// for it.
				if de.From != nil && de.To.NotNull && (!de.From.NotNull || domainNotNullRenamedForCheck(de.From, de.To)) {
					held := make(map[string]bool)
					for _, dc := range de.From.allConstraints() {
						if !droppedDomainCons[dc.OID] {
							held[dc.Name] = true
						}
					}
					for _, dc := range de.To.notNullConstraints {
						if !held[dc.Name] {
							t.add(nsOID, dc.Name)
						}
					}
				}
			}
		}
		for _, re := range diff.Relations {
			if re.Action != DiffAdd || re.To == nil {
				continue
			}
			nsOID := schemaOID(re.SchemaName)
			if nsOID == 0 {
				continue
			}
			for _, con := range to.consByRel[re.To.OID] {
				switch con.Type {
				case ConstraintPK, ConstraintUnique, ConstraintCheck, ConstraintNotNull:
					t.add(nsOID, con.Name)
				}
			}
		}
		for _, fe := range diff.ForeignTables {
			if fe.Action != DiffAdd || fe.To == nil {
				continue
			}
			nsOID := schemaOID(fe.SchemaName)
			if nsOID == 0 {
				continue
			}
			for _, con := range to.consByRel[fe.To.OID] {
				if con.Type == ConstraintCheck || con.Type == ConstraintNotNull {
					t.add(nsOID, con.Name)
				}
			}
		}
	}
	return t
}

func (t *nnMigrationNameTracker) add(nsOID uint32, name string) {
	if t == nil || nsOID == 0 || name == "" {
		return
	}
	if t.counts[nsOID] == nil {
		t.counts[nsOID] = make(map[string]int)
	}
	t.counts[nsOID][name]++
}

func (t *nnMigrationNameTracker) remove(nsOID uint32, name string) {
	if t == nil || nsOID == 0 || name == "" {
		return
	}
	if m := t.counts[nsOID]; m != nil && m[name] > 0 {
		m[name]--
	}
}

func (t *nnMigrationNameTracker) chooseName(fromRel *Relation, relName, colName string) string {
	if t == nil || fromRel == nil || fromRel.Schema == nil {
		return makePGObjectName(relName, colName, "not_null")
	}
	// Check fromRel's schema and any descendant schemas whose column will also
	// receive the recursive NOT NULL constraint.
	nsSet := map[uint32]bool{fromRel.Schema.OID: true}
	if t.from != nil {
		visited := make(map[uint32]bool)
		var collect func(r *Relation, isRoot bool)
		collect = func(r *Relation, isRoot bool) {
			if r == nil || visited[r.OID] {
				return
			}
			visited[r.OID] = true
			if !isRoot {
				if ci, ok := r.colByName[colName]; ok && r.Columns[ci].NotNull {
					return
				}
				if r.Schema != nil {
					nsSet[r.Schema.OID] = true
				}
			}
			for _, childOID := range t.from.findChildRelations(r.OID) {
				collect(t.from.relationByOID[childOID], false)
			}
		}
		collect(fromRel, true)
	}
	nameTaken := func(name string) bool {
		for nsOID := range nsSet {
			if t.counts[nsOID][name] > 0 {
				return true
			}
		}
		return false
	}
	name := makePGObjectName(fromRel.Name, colName, "not_null")
	for i := 1; ; i++ {
		if !nameTaken(name) {
			return name
		}
		name = makePGObjectName(fromRel.Name, colName, fmt.Sprintf("not_null%d", i))
	}
}

// predictedSetNotNullName predicts the PG 18 default NOT NULL constraint name
// that ALTER TABLE ... ALTER COLUMN ... SET NOT NULL will choose during
// PhaseMain after PhasePre drops (DROP TABLE/COLUMN/CONSTRAINT/DOMAIN) have run.
func predictedSetNotNullName(from, to *Catalog, diff *SchemaDiff, fromRel *Relation, relName, colName string) string {
	return newNNMigrationNameTracker(from, to, diff).chooseName(fromRel, relName, colName)
}

// containsColumnRef checks whether a CHECK expression text references the
// given column name as a word boundary (not as a substring of another identifier).
func containsColumnRef(expr, colName string) bool {
	lower := strings.ToLower(expr)
	target := strings.ToLower(colName)
	idx := 0
	for {
		pos := strings.Index(lower[idx:], target)
		if pos < 0 {
			return false
		}
		pos += idx
		// Check word boundaries: character before and after must not be alphanumeric/underscore.
		before := pos - 1
		after := pos + len(target)
		leftOK := before < 0 || !isIdentChar(rune(lower[before]))
		rightOK := after >= len(lower) || !isIdentChar(rune(lower[after]))
		if leftOK && rightOK {
			return true
		}
		idx = pos + 1
	}
}

// isIdentChar returns true if the rune can be part of an SQL identifier.
func isIdentChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
