package catalog

import (
	"slices"
	"sort"
)

// relKey is the identity key for a relation: qualified name.
type relKey struct {
	schema string
	name   string
}

// diffRelations compares relations (tables only, RelKind='r' or 'p') between two catalogs.
// Views and materialized views are handled separately.
func diffRelations(from, to *Catalog) []RelationDiffEntry {
	skipFrom, skipTo := diffMemberFilters(from, to)
	return diffRelationMaps(from, to, buildRelationMap(from, skipFrom), buildRelationMap(to, skipTo))
}

// diffForeignTables compares foreign tables (RelKind='f') between two catalogs.
func diffForeignTables(from, to *Catalog) []RelationDiffEntry {
	skipFrom, skipTo := diffMemberFilters(from, to)
	return diffRelationMaps(from, to, buildForeignTableMap(from, skipFrom), buildForeignTableMap(to, skipTo))
}

func diffRelationMaps(from, to *Catalog, fromMap, toMap map[relKey]*Relation) []RelationDiffEntry {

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
			// Added.
			result = append(result, RelationDiffEntry{
				Action:     DiffAdd,
				SchemaName: key.schema,
				Name:       key.name,
				To:         toRel,
			})
			continue
		}

		// Both exist — check for modifications.
		if entry, changed := compareRelation(from, to, key, fromRel, toRel); changed {
			result = append(result, entry)
		}
	}

	// Sort for determinism: by schema name, then relation name, then action.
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

// buildRelationMap builds a map of (schema, name) -> *Relation for tables (RelKind='r')
// and partitioned tables (RelKind='p'), leaving out those skip names.
func buildRelationMap(c *Catalog, skip func(uint32) bool) map[relKey]*Relation {
	m := make(map[relKey]*Relation)
	for _, s := range c.UserSchemas() {
		for _, rel := range s.Relations {
			if rel.RelKind != 'r' && rel.RelKind != 'p' || skip(rel.OID) {
				continue
			}
			m[relKey{schema: s.Name, name: rel.Name}] = rel
		}
	}
	return m
}

// buildForeignTableMap builds a map of (schema, name) -> *Relation for foreign
// tables (RelKind='f'), leaving out those skip names.
func buildForeignTableMap(c *Catalog, skip func(uint32) bool) map[relKey]*Relation {
	m := make(map[relKey]*Relation)
	for _, s := range c.UserSchemas() {
		for _, rel := range s.Relations {
			if rel.RelKind != 'f' || skip(rel.OID) {
				continue
			}
			m[relKey{schema: s.Name, name: rel.Name}] = rel
		}
	}
	return m
}

// compareRelation checks whether two relations with the same identity differ
// in table-level properties or sub-objects (columns).
func compareRelation(fromCat, toCat *Catalog, key relKey, from, to *Relation) (RelationDiffEntry, bool) {
	changed := false

	if from.Persistence != to.Persistence {
		changed = true
	}
	if normalizeReplicaIdentity(from.ReplicaIdentity) != normalizeReplicaIdentity(to.ReplicaIdentity) ||
		replicaIdentityIndexName(fromCat, from) != replicaIdentityIndexName(toCat, to) {
		changed = true
	}
	if from.RowSecurity != to.RowSecurity {
		changed = true
	}
	if !relOptionsEqual(from.Options, to.Options) {
		changed = true
	}
	if from.ForceRowSecurity != to.ForceRowSecurity {
		changed = true
	}
	if from.Owner != to.Owner || effectiveTableOwner(from) != effectiveTableOwner(to) {
		changed = true
	}
	if from.RelKind != to.RelKind {
		changed = true
	}
	if from.ForeignServer != to.ForeignServer || !foreignOptionsEqual(from.ForeignOptions, to.ForeignOptions) {
		changed = true
	}
	if normalizeRelationAccessMethod(from) != normalizeRelationAccessMethod(to) {
		changed = true
	}

	// Partition info comparison.
	if !partitionInfoEqual(from.PartitionInfo, to.PartitionInfo) {
		changed = true
	}

	// Partition bound comparison.
	if !partitionBoundEqual(from.PartitionBound, to.PartitionBound) {
		changed = true
	}

	// Inheritance parents comparison.
	if !inhParentsEqual(fromCat, toCat, from.InhParents, to.InhParents) {
		changed = true
	}

	// Column sub-diff.
	cols := diffColumns(fromCat, toCat, from, to)
	if len(cols) > 0 {
		changed = true
	}

	// Constraint sub-diff.
	conDiffs := diffConstraints(fromCat, toCat, from.OID, to.OID)
	if len(conDiffs) > 0 {
		changed = true
	}

	// Index sub-diff.
	idxDiffs := diffIndexes(fromCat, toCat, from.OID, to.OID)
	if len(idxDiffs) > 0 {
		changed = true
	}

	// Trigger sub-diff.
	trigDiffs := diffTriggers(fromCat, toCat, from.OID, to.OID)
	if len(trigDiffs) > 0 {
		changed = true
	}

	// Policy sub-diff.
	polDiffs := diffPolicies(fromCat, toCat, from.OID, to.OID)
	if len(polDiffs) > 0 {
		changed = true
	}

	// Rule sub-diff.
	ruleDiffs := diffRules(fromCat, toCat, from, to)
	if len(ruleDiffs) > 0 {
		changed = true
	}

	// RLS flag changes.
	var rlsChanged bool
	if from.RowSecurity != to.RowSecurity || from.ForceRowSecurity != to.ForceRowSecurity {
		rlsChanged = true
		changed = true
	}

	if !changed {
		return RelationDiffEntry{}, false
	}

	entry := RelationDiffEntry{
		Action:      DiffModify,
		SchemaName:  key.schema,
		Name:        key.name,
		From:        from,
		To:          to,
		Columns:     cols,
		Constraints: conDiffs,
		Indexes:     idxDiffs,
		Triggers:    trigDiffs,
		Policies:    polDiffs,
		Rules:       ruleDiffs,
	}
	if rlsChanged {
		entry.RLSChanged = true
		entry.RLSEnabled = to.RowSecurity
		entry.ForceRLSEnabled = to.ForceRowSecurity
	}
	return entry, true
}

// replicaIdentityIndexName returns the name of the index a table uses as its
// replica identity, or "" when it uses none.
func replicaIdentityIndexName(c *Catalog, rel *Relation) string {
	if c == nil || rel == nil || normalizeReplicaIdentity(rel.ReplicaIdentity) != 'i' {
		return ""
	}
	for _, idx := range c.IndexesOf(rel.OID) {
		if idx.IsReplicaIdent {
			return idx.Name
		}
	}
	return ""
}

// normalizeReplicaIdentity maps zero (unset on newly created tables) to 'd'
// (DEFAULT), PostgreSQL's initial relreplident for tables.
func normalizeReplicaIdentity(ri byte) byte {
	if ri == 0 {
		return 'd'
	}
	return ri
}

func normalizeRelationAccessMethod(rel *Relation) string {
	if rel == nil {
		return ""
	}
	if (rel.RelKind == 'r' || rel.RelKind == 'm') && rel.AccessMethod == "" {
		return "heap"
	}
	return rel.AccessMethod
}

// partitionInfoEqual returns true if two PartitionInfo values are equivalent.
func partitionInfoEqual(a, b *PartitionInfo) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Strategy != b.Strategy || a.NKeyAttrs != b.NKeyAttrs {
		return false
	}
	if len(a.KeyAttNums) != len(b.KeyAttNums) {
		return false
	}
	for i := range a.KeyAttNums {
		if a.KeyAttNums[i] != b.KeyAttNums[i] {
			return false
		}
	}
	return slices.Equal(a.KeyExprs, b.KeyExprs)
}

// partitionBoundEqual returns true if two PartitionBound values are equivalent.
func partitionBoundEqual(a, b *PartitionBound) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Strategy != b.Strategy || a.IsDefault != b.IsDefault {
		return false
	}
	if !stringSliceEqual(a.ListValues, b.ListValues) || !slices.Equal(a.ListKeywords, b.ListKeywords) {
		return false
	}
	if !stringSliceEqual(a.LowerBound, b.LowerBound) || !slices.Equal(a.LowerKeywords, b.LowerKeywords) {
		return false
	}
	if !stringSliceEqual(a.UpperBound, b.UpperBound) || !slices.Equal(a.UpperKeywords, b.UpperKeywords) {
		return false
	}
	if a.Modulus != b.Modulus || a.Remainder != b.Remainder {
		return false
	}
	return true
}

// inhParentsEqual compares inheritance parent lists by resolving OIDs to names.
func inhParentsEqual(fromCat, toCat *Catalog, fromOIDs, toOIDs []uint32) bool {
	fromNames := resolveRelNames(fromCat, fromOIDs)
	toNames := resolveRelNames(toCat, toOIDs)
	return stringSliceEqual(fromNames, toNames)
}

// effectiveTableOwner normalizes unset snapshot ownership to "postgres" so
// DDL catalogs (where currentOwner() defaults to "postgres") and metadata
// snapshots without an explicit owner match without spurious OWNER TO diffs.
func effectiveTableOwner(rel *Relation) string {
	if rel == nil || rel.OwnerName == "" {
		return "postgres"
	}
	return rel.OwnerName
}

// resolveRelNames resolves a list of relation OIDs to qualified names, a
// system catalog's among them.
func resolveRelNames(c *Catalog, oids []uint32) []string {
	names := make([]string, 0, len(oids))
	for _, oid := range oids {
		if rel := c.relationOrSystem(oid); rel != nil && rel.Schema != nil {
			names = append(names, rel.Schema.Name+"."+rel.Name)
		}
	}
	return names
}
