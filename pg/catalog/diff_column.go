package catalog

import (
	"sort"
	"strings"
)

// diffColumns compares columns between two versions of a relation.
// Identity key is the column Name within the relation.
func diffColumns(from, to *Catalog, fromRel, toRel *Relation) []ColumnDiffEntry {
	// Build name→*Column maps.
	fromMap := make(map[string]*Column, len(fromRel.Columns))
	for _, col := range fromRel.Columns {
		fromMap[col.Name] = col
	}
	toMap := make(map[string]*Column, len(toRel.Columns))
	for _, col := range toRel.Columns {
		toMap[col.Name] = col
	}

	var result []ColumnDiffEntry

	// Dropped: in from but not in to.
	for name, fromCol := range fromMap {
		if _, ok := toMap[name]; !ok {
			result = append(result, ColumnDiffEntry{
				Action: DiffDrop,
				Name:   name,
				From:   fromCol,
			})
		}
	}

	// Added or modified: in to.
	for name, toCol := range toMap {
		fromCol, ok := fromMap[name]
		if !ok {
			result = append(result, ColumnDiffEntry{
				Action: DiffAdd,
				Name:   name,
				To:     toCol,
			})
			continue
		}

		// Both exist — compare fields.
		if columnsChanged(from, to, fromCol, toCol) || identityOptionsChanged(from, to, fromRel, toRel, fromCol, toCol) ||
			notNullConstraintChanged(from, to, fromRel, toRel, fromCol, toCol) {
			result = append(result, ColumnDiffEntry{
				Action: DiffModify,
				Name:   name,
				From:   fromCol,
				To:     toCol,
			})
		}
	}

	// Sort by column name for determinism.
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name != result[j].Name {
			return result[i].Name < result[j].Name
		}
		return result[i].Action < result[j].Action
	})
	// ADD COLUMN appends, so added columns keep the target's order among
	// themselves.
	var added []int
	for i, e := range result {
		if e.Action == DiffAdd {
			added = append(added, i)
		}
	}
	addedCols := make([]ColumnDiffEntry, len(added))
	for k, i := range added {
		addedCols[k] = result[i]
	}
	sort.SliceStable(addedCols, func(i, j int) bool { return addedCols[i].To.AttNum < addedCols[j].To.AttNum })
	for k, i := range added {
		result[i] = addedCols[k]
	}

	return result
}

// nextvalDefaultKey writes a nextval default's sequence qualified and quoted
// only where needed, so 'qs.seq' and '"qs"."seq"' compare equal.
func nextvalDefaultKey(c *Catalog, def string) string {
	const prefix, suffix = "nextval('", "'::regclass)"
	def = qualifyNextvalDefault(c, def)
	lit, ok := strings.CutPrefix(def, prefix)
	if lit, ok = strings.CutSuffix(lit, suffix); !ok || strings.Contains(lit, "'") {
		return def
	}
	schema, name, ok := regclassName(lit)
	if !ok || schema == "" {
		return def
	}
	return prefix + quoteWalkThroughIdent(schema) + "." + quoteWalkThroughIdent(name) + suffix
}

// identityOptionsChanged reports whether a kept identity column's sequence
// options differ. A partition has none of its own: it uses its root's.
func identityOptionsChanged(from, to *Catalog, fromRel, toRel *Relation, a, b *Column) bool {
	if a.Identity == 0 || b.Identity == 0 || fromRel.PartitionOf != 0 || toRel.PartitionOf != 0 {
		return false
	}
	x, y := from.identitySequenceOf(fromRel, a.AttNum), to.identitySequenceOf(toRel, b.AttNum)
	return x != nil && y != nil && identitySequenceAlterations(x, y) != ""
}

// columnsChanged returns true if any compared property differs between two columns.
func columnsChanged(from, to *Catalog, a, b *Column) bool {
	// Type comparison via FormatType (never compare raw OIDs).
	if from.FormatType(a.TypeOID, a.TypeMod) != to.FormatType(b.TypeOID, b.TypeMod) {
		return true
	}
	if a.NotNull != b.NotNull {
		return true
	}
	// An identity column's default is the catalog's nextval stand-in for its
	// sequence, written differently by Exec and by a metadata load; the
	// identity itself, compared below, is what PostgreSQL stores.
	if a.Identity == 0 || b.Identity == 0 {
		if a.HasDefault != b.HasDefault {
			return true
		}
		// A nextval default names its sequence qualified or not depending on
		// how it entered the catalog (sync writes it qualified); compare the
		// sequence it resolves to.
		if a.Default != b.Default && nextvalDefaultKey(from, a.Default) != nextvalDefaultKey(to, b.Default) {
			return true
		}
	}
	if a.Identity != b.Identity {
		return true
	}
	if a.Generated != b.Generated {
		return true
	}
	if a.GenerationExpr != b.GenerationExpr {
		return true
	}
	if columnCollationKey(from, a) != columnCollationKey(to, b) {
		return true
	}
	if columnExplicitStorage(from, a) != columnExplicitStorage(to, b) {
		return true
	}
	if a.Compression != b.Compression {
		return true
	}
	if !foreignOptionsEqual(a.ForeignOptions, b.ForeignOptions) {
		return true
	}
	return false
}
