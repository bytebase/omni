package catalog

import "sort"

// diffConstraints compares constraints on two versions of the same relation.
// Identity key is the constraint Name.
func diffConstraints(from, to *Catalog, fromRelOID, toRelOID uint32) []ConstraintDiffEntry {
	fromCons := from.ConstraintsOf(fromRelOID)
	toCons := to.ConstraintsOf(toRelOID)

	// Build name → *Constraint maps, leaving out a partition's constraints
	// that come with its parent's, which PostgreSQL adds and drops along.
	// Cataloged PG 18 NOT NULL constraints (ConstraintNotNull) are excluded
	// here intentionally: column nullability is diffed by diffColumns via
	// ALTER COLUMN SET/DROP NOT NULL (compatible with PG 17 DDL and the
	// PG 17-pinned parser), while comments on NOT NULL constraints are still
	// compared by diffComments.
	fromMap := make(map[string]*Constraint, len(fromCons))
	for _, c := range fromCons {
		if c.Type == ConstraintNotNull {
			continue
		}
		if !from.inheritedFromPartitionedTable(c) {
			fromMap[c.Name] = c
		}
	}
	toMap := make(map[string]*Constraint, len(toCons))
	for _, c := range toCons {
		if c.Type == ConstraintNotNull {
			continue
		}
		if !to.inheritedFromPartitionedTable(c) {
			toMap[c.Name] = c
		}
	}

	var result []ConstraintDiffEntry

	// Dropped: in from but not in to.
	for name, fc := range fromMap {
		if _, ok := toMap[name]; !ok {
			result = append(result, ConstraintDiffEntry{
				Action: DiffDrop,
				Name:   name,
				From:   fc,
			})
		}
	}

	// Added or modified: in to.
	for name, tc := range toMap {
		fc, ok := fromMap[name]
		if !ok {
			result = append(result, ConstraintDiffEntry{
				Action: DiffAdd,
				Name:   name,
				To:     tc,
			})
			continue
		}

		// Both exist — compare fields.
		if constraintsEqual(from, to, fc, tc) {
			continue
		}
		result = append(result, ConstraintDiffEntry{
			Action: DiffModify,
			Name:   name,
			From:   fc,
			To:     tc,
		})
	}

	// Sort by name for determinism.
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result
}

// constraintsEqual returns true if two constraints are semantically identical.
func constraintsEqual(from, to *Catalog, a, b *Constraint) bool {
	if a.Type != b.Type {
		return false
	}
	if !sameColumns(from, a.RelOID, a.Columns, to, b.RelOID, b.Columns) {
		return false
	}
	if !sameColumns(from, a.RelOID, a.IncludeColumns, to, b.RelOID, b.IncludeColumns) {
		return false
	}
	if constraintNullsNotDistinct(from, a) != constraintNullsNotDistinct(to, b) {
		return false
	}
	if a.CheckExpr != b.CheckExpr {
		return false
	}
	if a.Type == ConstraintCheck && a.ConNoInherit != b.ConNoInherit {
		return false
	}
	if a.FKUpdAction != b.FKUpdAction {
		return false
	}
	if a.FKDelAction != b.FKDelAction || !sameColumns(from, a.RelOID, a.FKDelSetCols, to, b.RelOID, b.FKDelSetCols) {
		return false
	}
	if a.FKMatchType != b.FKMatchType {
		return false
	}
	if a.Deferrable != b.Deferrable {
		return false
	}
	if a.Deferred != b.Deferred {
		return false
	}
	// pg_get_constraintdef writes NOT ENFORCED; validity alone is not part
	// of what the constraint is.
	if a.NotEnforced != b.NotEnforced {
		return false
	}
	// pg_get_constraintdef writes a temporal key's WITHOUT OVERLAPS and a
	// temporal foreign key's PERIOD.
	if a.Period != b.Period {
		return false
	}

	// For FK constraints, compare referenced table by resolved name and referenced columns.
	if a.Type == ConstraintFK {
		if !sameColumns(from, a.FRelOID, a.FColumns, to, b.FRelOID, b.FColumns) {
			return false
		}
		// Resolve referenced table names via GetRelationByOID.
		if !fkRefTableEqual(from, to, a, b) {
			return false
		}
	}

	// EXCLUDE: compare operators.
	if a.Type == ConstraintExclude {
		if !stringSliceEqual(a.ExclOps, b.ExclOps) || !stringSliceEqual(exclOpSchemasOrNil(a.ExclOpSchemas), exclOpSchemasOrNil(b.ExclOpSchemas)) {
			return false
		}
		// The backing index carries the operator classes, the COLLATE
		// clauses and the ordering the elements name.
		ai, bi := from.GetIndexByOID(a.IndexOID), to.GetIndexByOID(b.IndexOID)
		if ai == nil {
			ai = &Index{}
		}
		if bi == nil {
			bi = &Index{}
		}
		if !stringSliceEqual(ai.OpClasses, bi.OpClasses) || !stringSlicesEqual(ai.Collations, bi.Collations) ||
			!int16SliceEqual(ai.IndOption, bi.IndOption) {
			return false
		}
	}

	return true
}

// inheritedFromPartitionedTable reports whether con, on a partition, is the
// copy of a constraint of the partitioned table: cloned from it, backed by an
// index attached to the parent's, the partition's primary key under the
// parent's, or a CHECK or FK of the parent's name.
func (c *Catalog) inheritedFromPartitionedTable(con *Constraint) bool {
	rel := c.GetRelationByOID(con.RelOID)
	if rel == nil || rel.PartitionOf == 0 {
		return false
	}
	if con.ConParentID != 0 {
		return true
	}
	if idx := c.indexes[con.IndexOID]; idx != nil && idx.ParentIndexOID != 0 {
		return true
	}
	for _, pc := range c.ConstraintsOf(rel.PartitionOf) {
		if pc.Type == con.Type && (pc.Name == con.Name || con.Type == ConstraintPK) {
			return true
		}
	}
	return false
}

// fkRefTableEqual compares the referenced table of two FK constraints
// by resolving FRelOID to schema.name in their respective catalogs.
func fkRefTableEqual(from, to *Catalog, a, b *Constraint) bool {
	fromRel := from.GetRelationByOID(a.FRelOID)
	toRel := to.GetRelationByOID(b.FRelOID)
	if fromRel == nil && toRel == nil {
		return true
	}
	if fromRel == nil || toRel == nil {
		return false
	}
	if fromRel.Name != toRel.Name {
		return false
	}
	// Compare schema names.
	fromSchema := ""
	if fromRel.Schema != nil {
		fromSchema = fromRel.Schema.Name
	}
	toSchema := ""
	if toRel.Schema != nil {
		toSchema = toRel.Schema.Name
	}
	return fromSchema == toSchema
}

// sameColumns reports whether two attnum lists name the same columns of
// their relations. Attnums alone differ when a column was added in the
// middle of one side's table.
func sameColumns(fromCat *Catalog, fromRelOID uint32, a []int16, toCat *Catalog, toRelOID uint32, b []int16) bool {
	if len(a) != len(b) {
		return false
	}
	fromRel, toRel := fromCat.GetRelationByOID(fromRelOID), toCat.GetRelationByOID(toRelOID)
	if fromRel == nil || toRel == nil {
		return int16SliceEqual(a, b)
	}
	for i := range a {
		// Attnum 0 is an expression, compared on its own.
		if (a[i] == 0) != (b[i] == 0) || a[i] != 0 && resolveAttNum(fromRel, a[i]) != resolveAttNum(toRel, b[i]) {
			return false
		}
	}
	return true
}

// int16SliceEqual returns true if two int16 slices are identical.
func int16SliceEqual(a, b []int16) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// stringSliceEqual returns true if two string slices are identical.
func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// constraintNullsNotDistinct reports whether a key constraint's backing index
// treats nulls as equal (UNIQUE NULLS NOT DISTINCT).
func constraintNullsNotDistinct(c *Catalog, con *Constraint) bool {
	if c == nil || con == nil || con.IndexOID == 0 {
		return false
	}
	idx := c.GetIndexByOID(con.IndexOID)
	return idx != nil && idx.NullsNotDistinct
}
