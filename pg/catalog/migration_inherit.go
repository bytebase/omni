package catalog

import "fmt"

// A table that inherits with INHERITS takes its parents' columns and CHECKs,
// and PostgreSQL carries a change to them from the parent down: ADD and DROP
// COLUMN, ALTER COLUMN TYPE, and ADD and DROP CONSTRAINT recurse. The table's
// own copy of such a change is left to the parent's, since running it on the
// child too fails or adds a second copy.

// inheritsFrom returns the regular inheritance parents of rel, a system
// catalog among them: a partition's parent is not one.
func inheritsFrom(c *Catalog, rel *Relation) []*Relation {
	if rel == nil || isPartitionRelation(rel) {
		return nil
	}
	var parents []*Relation
	for _, oid := range rel.InhParents {
		if parent := c.relationOrSystem(oid); parent != nil && parent.Schema != nil {
			parents = append(parents, parent)
		}
	}
	return parents
}

// keptParents returns the to-catalog relations of the parents a table
// inherits from in both catalogs.
func keptParents(from, to *Catalog, fromRel, toRel *Relation) []*Relation {
	fromParents := make(map[string]bool)
	for _, parent := range inheritsFrom(from, fromRel) {
		fromParents[parent.Schema.Name+"\x00"+parent.Name] = true
	}
	var kept []*Relation
	for _, parent := range inheritsFrom(to, toRel) {
		if fromParents[parent.Schema.Name+"\x00"+parent.Name] {
			kept = append(kept, parent)
		}
	}
	return kept
}

// inheritorRelations returns every descendant of rel, inheritance children
// and partitions alike, breadth first.
func inheritorRelations(c *Catalog, rel *Relation) []*Relation {
	var out []*Relation
	for _, in := range c.findAllInheritors(rel) {
		out = append(out, in.rel)
	}
	return out
}

func inheritedOnlyColumn(col *Column) bool {
	return col != nil && !col.IsLocal && col.InhCount > 0
}

func inheritedOnlyConstraint(con *Constraint) bool {
	return con != nil && !con.ConIsLocal && con.ConInhCount > 0
}

func relationHasColumn(rel *Relation, name string) bool {
	_, ok := rel.colByName[name]
	return ok
}

// columnChangeFromParent reports whether a kept parent's statement makes the
// change to col: it adds, drops or retypes a column the table only inherits.
func columnChangeFromParent(from, to *Catalog, entry RelationDiffEntry, col ColumnDiffEntry) bool {
	if entry.From == nil || entry.To == nil {
		return false
	}
	switch col.Action {
	case DiffAdd:
		// A column the table declares too (SDL can only state a changed
		// inherited column so) still arrives through the parent.
		if col.To == nil || col.To.InhCount == 0 {
			return false
		}
		for _, parent := range keptParents(from, to, entry.From, entry.To) {
			if relationHasColumn(parent, col.Name) {
				return true
			}
		}
	case DiffDrop:
		if col.From == nil || col.From.InhCount == 0 {
			return false
		}
		for _, parent := range keptParents(from, to, entry.From, entry.To) {
			if fromParent := from.GetRelation(parent.Schema.Name, parent.Name); fromParent != nil && relationHasColumn(fromParent, col.Name) && !relationHasColumn(parent, col.Name) {
				return true
			}
		}
	case DiffModify:
		if !inheritedOnlyColumn(col.From) || !inheritedOnlyColumn(col.To) {
			return false
		}
		for _, parent := range keptParents(from, to, entry.From, entry.To) {
			fromParent := from.GetRelation(parent.Schema.Name, parent.Name)
			if fromParent == nil || !relationHasColumn(fromParent, col.Name) || !relationHasColumn(parent, col.Name) {
				continue
			}
			was, now := fromParent.Columns[fromParent.colByName[col.Name]], parent.Columns[parent.colByName[col.Name]]
			if from.FormatType(was.TypeOID, was.TypeMod) != to.FormatType(now.TypeOID, now.TypeMod) || columnCollationKey(from, was) != columnCollationKey(to, now) {
				return true
			}
		}
	}
	return false
}

// constraintChangeFromParent reports whether a kept parent's statement adds,
// drops or replaces a CHECK the table only inherits: the parent has the CHECK
// on the side the change comes from.
func constraintChangeFromParent(from, to *Catalog, entry RelationDiffEntry, ce ConstraintDiffEntry) bool {
	if entry.From == nil || entry.To == nil {
		return false
	}
	if (ce.From != nil && !inheritedOnlyConstraint(ce.From)) || (ce.To != nil && !inheritedOnlyConstraint(ce.To)) {
		return false
	}
	for _, parent := range keptParents(from, to, entry.From, entry.To) {
		holder, c := parent, to
		if ce.Action == DiffDrop {
			holder, c = from.GetRelation(parent.Schema.Name, parent.Name), from
		}
		if holder != nil && c.checkConstraintNamed(holder, ce.Name) != nil {
			return true
		}
	}
	return false
}

// parentDefaultsDiffer reports whether rel's parents give the column different
// defaults, which CREATE TABLE ... INHERITS refuses unless the table declares
// the column.
func parentDefaultsDiffer(c *Catalog, rel *Relation, name string) bool {
	seen := false
	var first string
	for _, parent := range inheritsFrom(c, rel) {
		idx, ok := parent.colByName[name]
		if !ok {
			continue
		}
		d := parent.Columns[idx].Default
		if seen && d != first {
			return true
		}
		seen, first = true, d
	}
	return false
}

// columnOrigins returns the nearest ancestors of rel that have the column
// from no parent: the migration adds it there, and the ADD COLUMN reaches rel
// with their default and NOT NULL, whatever the tables between them change
// with ONLY.
func columnOrigins(c *Catalog, rel *Relation, name string) []*Relation {
	var origins []*Relation
	visited := make(map[uint32]bool)
	var walk func(r *Relation)
	walk = func(r *Relation) {
		for _, parent := range inheritsFrom(c, r) {
			if visited[parent.OID] {
				continue
			}
			visited[parent.OID] = true
			idx, ok := parent.colByName[name]
			if !ok {
				continue
			}
			if parent.Columns[idx].InhCount == 0 {
				origins = append(origins, parent)
				continue
			}
			walk(parent)
		}
	}
	walk(rel)
	return origins
}

// parentHoldsNotValid reports whether a parent of rel holds the CHECK of the
// name NOT VALID.
func parentHoldsNotValid(c *Catalog, rel *Relation, name string) bool {
	for _, parent := range inheritsFrom(c, rel) {
		if con := c.checkConstraintNamed(parent, name); con != nil && !con.Validated {
			return true
		}
	}
	return false
}

// hasInheritanceChildren reports whether a table inherits from rel with
// INHERITS. ALTER COLUMN SET and DROP DEFAULT on rel then name ONLY rel, since
// they would otherwise overwrite the children's own defaults.
func hasInheritanceChildren(c *Catalog, rel *Relation) bool {
	if c == nil || rel == nil {
		return false
	}
	for _, oid := range c.findChildRelations(rel.OID) {
		if child := c.relationByOID[oid]; child != nil && !isPartitionRelation(child) {
			return true
		}
	}
	return false
}

// inheritedColumnOverrideOps sets what a new table changed on the columns it
// only inherits, which CREATE TABLE ... INHERITS gives their parents' default
// and NOT NULL.
func inheritedColumnOverrideOps(from, c *Catalog, schemaName string, rel *Relation) []MigrationOp {
	if len(inheritsFrom(c, rel)) == 0 {
		return nil
	}
	var ops []MigrationOp
	for _, col := range rel.Columns {
		if inheritedOnlyColumn(col) && !parentDefaultsDiffer(c, rel, col.Name) {
			ops = append(ops, inheritedColumnOverride(from, c, schemaName, rel, col, inheritsFrom(c, rel))...)
		}
	}
	return ops
}

// inheritedColumnOverride sets the default and NOT NULL of a column rel
// inherits where they are not what it takes from sources.
func inheritedColumnOverride(from, c *Catalog, schemaName string, rel *Relation, col *Column, sources []*Relation) []MigrationOp {
	if col.InhCount == 0 || col.Identity != 0 {
		return nil
	}
	var parentDefault, parentGeneration string
	var parentHasDefault, parentNotNull, defaultsDiffer bool
	seen := false
	for _, parent := range sources {
		idx, ok := parent.colByName[col.Name]
		if !ok {
			continue
		}
		pc := parent.Columns[idx]
		// Which of several sources' defaults reaches the table depends on the
		// order their statements run in, so differing ones are restated.
		if seen && (pc.HasDefault != parentHasDefault || pc.Default != parentDefault) {
			defaultsDiffer = true
		}
		if !seen {
			seen, parentHasDefault, parentDefault = true, pc.HasDefault, pc.Default
		}
		if parentGeneration == "" {
			parentGeneration = pc.GenerationExpr
		}
		parentNotNull = parentNotNull || pc.NotNull && !c.isNotNullNoInherit(parent, pc.AttNum)
	}
	colRef := fmt.Sprintf("ALTER TABLE ONLY %s ALTER COLUMN %s", formatRelationTargetName(schemaName, rel), quoteIdentifier(col.Name))
	var sqls []string
	switch {
	case col.Generated != 0:
		// PostgreSQL 17's SET EXPRESSION gives the table its own.
		if parentGeneration != "" && bareExpression(col.GenerationExpr) != bareExpression(parentGeneration) {
			sqls = append(sqls, colRef+" SET EXPRESSION AS ("+col.GenerationExpr+")")
		}
	case col.HasDefault && col.Default != "" && (defaultsDiffer || !parentHasDefault || parentDefault != col.Default):
		sqls = append(sqls, colRef+" SET DEFAULT "+col.Default)
	case !col.HasDefault && (defaultsDiffer || parentHasDefault):
		sqls = append(sqls, colRef+" DROP DEFAULT")
	}
	nn := c.findNotNullConstraint(rel, col.AttNum)
	ownNotNull := c.release.notNullConstraints && nn != nil && nn.ConIsLocal
	switch {
	case !col.NotNull:
	case !parentNotNull && ownNotNull && (!notNullSetMakes(nn, makePGObjectName(rel.Name, col.Name, "not_null")) || !notNullSetNameFree(from, c, rel, col.Name, nn.Name, false)):
		// In PostgreSQL 18, SET NOT NULL makes a valid inheritable
		// constraint under the default name, where no other constraint of
		// the schema holds it; any other the table holds is added as it is.
		sqls = append(sqls, notNullAddConstraintSQL("ALTER TABLE", formatRelationTargetName(schemaName, rel), nn, col.Name))
	case !parentNotNull && ownNotNull && hasInheritanceChildren(c, rel):
		// Under ONLY it would be NO INHERIT where the table has children.
		sqls = append(sqls, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL", formatRelationTargetName(schemaName, rel), quoteIdentifier(col.Name)))
	case !parentNotNull:
		sqls = append(sqls, colRef+" SET NOT NULL")
	case ownNotNull:
		// The table holds the constraint it inherits as its own too: SET
		// NOT NULL makes the copy it takes its own, under the name it has.
		// Under another name, CREATE TABLE declares it
		// (ownNotNullOverInherited); a column the parent's ADD COLUMN gives
		// the table cannot take one.
		if p := inheritedNotNull(c, sources, col.Name); p != nil && p.Validated && notNullSetMakes(nn, p.Name) {
			sqls = append(sqls, colRef+" SET NOT NULL")
		}
	}
	var ops []MigrationOp
	for _, sql := range sqls {
		ops = append(ops, MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    schemaName,
			ObjectName:    rel.Name,
			SQL:           sql,
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'r',
			ObjOID:        rel.OID,
			Priority:      PriorityColumn,
		})
	}
	return ops
}

// inheritedColumnRestore is a table that only inherits a column its
// parent's DROP and ADD COLUMN rebuild, with that parent and its column, in
// to.
type inheritedColumnRestore struct {
	rel          *Relation
	col          *Column
	parent       *Relation
	parentColumn *Column
}

// inheritedNotNull returns the not-null constraint a table that only
// inherits the column takes on it from the first of parents that holds an
// inheritable one, nil for none.
//
// pg: src/backend/commands/tablecmds.c — MergeAttributes
func inheritedNotNull(c *Catalog, parents []*Relation, name string) *Constraint {
	for _, parent := range parents {
		idx, ok := parent.colByName[name]
		if !ok || !parent.Columns[idx].NotNull {
			continue
		}
		if nn := c.findNotNullConstraint(parent, parent.Columns[idx].AttNum); nn != nil && !nn.ConNoInherit {
			return nn
		}
	}
	return nil
}

// ownNotNullOverInherited returns the not-null constraint a new table holds
// as its own on a column it only inherits, under another name than the one
// it inherits: CREATE TABLE declares it ([CONSTRAINT name] NOT NULL col,
// syntax PostgreSQL 18 added), since an inherited constraint cannot be
// renamed (42P16). It returns nil otherwise, and inheritedColumnOverride
// sets the rest.
func ownNotNullOverInherited(c *Catalog, rel *Relation, col *Column) *Constraint {
	if !c.release.notNullConstraints || !col.NotNull {
		return nil
	}
	nn := c.findNotNullConstraint(rel, col.AttNum)
	if nn == nil || !nn.ConIsLocal || !nn.Validated || nn.ConNoInherit {
		return nil
	}
	if p := inheritedNotNull(c, inheritsFrom(c, rel), col.Name); p != nil && p.Validated && p.Name != nn.Name {
		return nn
	}
	return nil
}

// deferredRootNotNull returns the not-null constraint a rebuilt column's ADD
// COLUMN would give its descendants when one of them holds a constraint of
// its own on the column under another name: the copy cannot be renamed
// (42P16) and a second constraint is refused (55000), so the parent's is
// added after the descendants' (PostgreSQL 18). It returns nil otherwise.
func deferredRootNotNull(to *Catalog, rel *Relation, col *Column, restores []inheritedColumnRestore) *Constraint {
	if !to.release.notNullConstraints || !col.NotNull {
		return nil
	}
	root := to.findNotNullConstraint(rel, col.AttNum)
	if root == nil || root.ConNoInherit {
		return nil
	}
	for _, r := range restores {
		if nn := to.findNotNullConstraint(r.rel, r.col.AttNum); nn != nil && nn.ConIsLocal && nn.Name != root.Name {
			return root
		}
	}
	return nil
}

// inheritedColumnRestoreOps sets again what a table sets on a column it only
// inherits, once its parent's ADD COLUMN has given the column back as the
// parent has it: its own generation expression, storage, compression and,
// for a foreign table, column options, and apart from them its NOT NULL. Each runs on the table alone where
// PostgreSQL takes ONLY; a not-null constraint reaches its children, which
// inherit it from the table in the target too. In PostgreSQL 18, SET NOT NULL
// makes the copy the parent gives the table its own, or one SET NOT NULL
// makes (notNullSetMakes), and ADD CONSTRAINT adds any other under the
// target's name where parentGives is false: the parent gives none, or gives
// it only after (deferredRootNotNull). A copy the table only
// inherits and validated on its own is validated again, after the parent's
// constraint is back.
func inheritedColumnRestoreOps(from, to *Catalog, r inheritedColumnRestore, parentGives bool) (other, notNull, validate []MigrationOp) {
	rel, col, parent, parentCol := r.rel, r.col, r.parent, r.parentColumn
	tableName := migrationTableName(rel)
	colRef := fmt.Sprintf("ALTER TABLE ONLY %s ALTER COLUMN %s", tableName, quoteIdentifier(col.Name))
	op := func(sql string) MigrationOp {
		return MigrationOp{
			Type:          OpAlterColumn,
			SchemaName:    rel.Schema.Name,
			ObjectName:    rel.Name,
			SQL:           sql,
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'r',
			ObjOID:        rel.OID,
			Priority:      PriorityColumn,
		}
	}
	if col.Generated != 0 && col.GenerationExpr != parentCol.GenerationExpr {
		other = append(other, op(fmt.Sprintf("%s SET EXPRESSION AS (%s)", colRef, col.GenerationExpr)))
	}
	if col.NotNull {
		if to.release.notNullConstraints {
			pnn := to.findNotNullConstraint(parent, parentCol.AttNum)
			given := parentGives && pnn != nil && !pnn.ConNoInherit
			switch nn := to.findNotNullConstraint(rel, col.AttNum); {
			case nn == nil:
			case !nn.ConIsLocal:
				// A copy the table validated on its own comes back NOT VALID
				// from a parent that holds it so.
				if nn.Validated && pnn != nil && !pnn.Validated {
					validate = append(validate, op(fmt.Sprintf("ALTER TABLE %s VALIDATE CONSTRAINT %s", tableName, quoteIdentifier(nn.Name))))
				}
			case given, notNullSetMakes(nn, makePGObjectName(rel.Name, col.Name, "not_null")) && notNullSetNameFree(from, to, rel, col.Name, nn.Name, false):
				notNull = append(notNull, op(fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL", tableName, quoteIdentifier(col.Name))))
			default:
				notNull = append(notNull, op(notNullAddConstraintSQL("ALTER TABLE", tableName, nn, col.Name)))
			}
		} else if !parentCol.NotNull {
			notNull = append(notNull, op(fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL", tableName, quoteIdentifier(col.Name))))
		}
	}
	if storage := columnExplicitStorage(to, col); storage != columnExplicitStorage(to, parentCol) {
		if storage == "" {
			storage = "DEFAULT"
		}
		other = append(other, op(fmt.Sprintf("%s SET STORAGE %s", colRef, storage)))
	}
	if col.Compression != parentCol.Compression {
		compression := columnExplicitCompression(col)
		if compression == "" {
			compression = "DEFAULT"
		}
		other = append(other, op(fmt.Sprintf("%s SET COMPRESSION %s", colRef, compression)))
	}
	if rel.RelKind == 'f' {
		if clause := formatForeignOptionsAlterClause(nil, col.ForeignOptions); clause != "" {
			other = append(other, op(fmt.Sprintf("ALTER FOREIGN TABLE %s ALTER COLUMN %s %s", tableName, quoteIdentifier(col.Name), clause)))
		}
	}
	return other, notNull, validate
}
