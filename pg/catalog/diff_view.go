package catalog

import "sort"

// diffViews compares views (RelKind='v') and materialized views (RelKind='m')
// between two catalogs. Returns RelationDiffEntry entries (same type as tables).
func diffViews(from, to *Catalog) []RelationDiffEntry {
	skipFrom, skipTo := diffMemberFilters(from, to)
	fromMap := buildViewMap(from, skipFrom)
	toMap := buildViewMap(to, skipTo)

	var result []RelationDiffEntry

	// Dropped: in from but not in to.
	for key, fromRel := range fromMap {
		if _, ok := toMap[key]; !ok {
			result = append(result, RelationDiffEntry{
				Action:     DiffDrop,
				SchemaName: key.schema,
				Name:       key.name,
				From:       fromRel,
			})
		}
	}

	// Added or modified: in to.
	for key, toRel := range toMap {
		fromRel, ok := fromMap[key]
		if !ok {
			result = append(result, RelationDiffEntry{
				Action:     DiffAdd,
				SchemaName: key.schema,
				Name:       key.name,
				To:         toRel,
			})
			continue
		}

		// Both exist — check for modifications.
		if entry, changed := compareView(from, to, key, fromRel, toRel); changed {
			result = append(result, entry)
		}
	}

	// Sort for determinism.
	sort.Slice(result, func(i, j int) bool {
		if result[i].SchemaName != result[j].SchemaName {
			return result[i].SchemaName < result[j].SchemaName
		}
		if result[i].Name != result[j].Name {
			return result[i].Name < result[j].Name
		}
		return result[i].Action < result[j].Action
	})

	return result
}

// buildViewMap builds a map of (schema, name) -> *Relation for views and
// matviews, leaving out those skip names.
func buildViewMap(c *Catalog, skip func(uint32) bool) map[relKey]*Relation {
	m := make(map[relKey]*Relation)
	for _, s := range c.UserSchemas() {
		for _, rel := range s.Relations {
			if rel.RelKind != 'v' && rel.RelKind != 'm' || skip(rel.OID) {
				continue
			}
			m[relKey{schema: s.Name, name: rel.Name}] = rel
		}
	}
	return m
}

// compareView checks whether two views/matviews with the same identity differ.
func compareView(fromCat, toCat *Catalog, key relKey, from, to *Relation) (RelationDiffEntry, bool) {
	changed := false

	// RelKind changed (e.g., view → materialized view or vice versa).
	if from.RelKind != to.RelKind {
		changed = true
	}

	// Compare view definition using deparse.
	fromDef := getViewDef(fromCat, key, from)
	toDef := getViewDef(toCat, key, to)
	if fromDef != toDef {
		changed = true
	}

	// Compare CheckOption (views only), persistence, and populated state (matviews).
	if from.CheckOption != to.CheckOption || from.SecurityBarrier != to.SecurityBarrier || from.SecurityInvoker != to.SecurityInvoker {
		changed = true
	}
	if normalizeRelPersistence(from.Persistence) != normalizeRelPersistence(to.Persistence) {
		changed = true
	}
	if from.RelKind == 'm' && to.RelKind == 'm' && (from.IsPopulated != to.IsPopulated || !relOptionsEqual(from.Options, to.Options)) {
		changed = true
	}
	if normalizeRelationAccessMethod(from) != normalizeRelationAccessMethod(to) {
		changed = true
	}

	// Column sub-diff (views are relations too).
	cols := diffColumns(fromCat, toCat, from, to)
	if len(cols) > 0 {
		changed = true
	}

	// Index sub-diff (materialized views can have indexes).
	var idxs []IndexDiffEntry
	if from.RelKind == 'm' {
		idxs = diffIndexes(fromCat, toCat, from.OID, to.OID)
		if len(idxs) > 0 {
			changed = true
		}
	}

	// Trigger sub-diff (views can have INSTEAD OF triggers).
	trigs := diffTriggers(fromCat, toCat, from.OID, to.OID)
	if len(trigs) > 0 {
		changed = true
	}

	// Rule sub-diff (views can have user-defined rewrite rules).
	rules := diffRules(fromCat, toCat, from, to)
	if len(rules) > 0 {
		changed = true
	}

	if !changed {
		return RelationDiffEntry{}, false
	}

	return RelationDiffEntry{
		Action:     DiffModify,
		SchemaName: key.schema,
		Name:       key.name,
		From:       from,
		To:         to,
		Columns:    cols,
		Indexes:    idxs,
		Triggers:   trigs,
		Rules:      rules,
	}, true
}

// getViewDef returns the deparsed definition of a view or matview.
func getViewDef(c *Catalog, key relKey, rel *Relation) string {
	var def string
	var err error
	if rel.RelKind == 'm' {
		def, err = c.GetMatViewDefinition(key.schema, key.name)
	} else {
		def, err = c.GetViewDefinition(key.schema, key.name)
	}
	if err != nil {
		return ""
	}
	return def
}
