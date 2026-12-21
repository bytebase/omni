package catalog

import "sort"

// diffSequences compares standalone sequences between two catalogs.
// Identity key is (schemaName, seqName).
// A sequence its column's DDL creates or drops (sequenceLeftToColumn) is
// skipped.
func diffSequences(from, to *Catalog) []SequenceDiffEntry {
	type seqKey struct {
		schema string
		name   string
	}

	// Build name-based maps from both catalogs, skipping owned sequences.
	skipFrom, skipTo := diffMemberFilters(from, to)
	fromMap := make(map[seqKey]*Sequence)
	for _, s := range from.UserSchemas() {
		for _, seq := range s.Sequences {
			if sequenceLeftToColumn(from, to, seq, from) || skipFrom(seq.OID) {
				continue
			}
			fromMap[seqKey{schema: s.Name, name: seq.Name}] = seq
		}
	}

	toMap := make(map[seqKey]*Sequence)
	for _, s := range to.UserSchemas() {
		for _, seq := range s.Sequences {
			if sequenceLeftToColumn(from, to, seq, to) || skipTo(seq.OID) {
				continue
			}
			toMap[seqKey{schema: s.Name, name: seq.Name}] = seq
		}
	}

	var result []SequenceDiffEntry

	// Dropped: in from but not in to.
	for key, fromSeq := range fromMap {
		if _, ok := toMap[key]; !ok {
			// Check if the sequence exists in `to` as an owned sequence
			// (absorbed into SERIAL/IDENTITY). If so, it wasn't truly dropped.
			if seqIsSerialAbsorbed(to, key.schema, key.name) {
				continue
			}
			result = append(result, SequenceDiffEntry{
				Action:     DiffDrop,
				SchemaName: key.schema,
				Name:       key.name,
				From:       fromSeq,
			})
		}
	}

	// Added or modified: in to.
	for key, toSeq := range toMap {
		fromSeq, ok := fromMap[key]
		if !ok {
			// Check if the sequence exists in `from` as an owned sequence
			// (was SERIAL/IDENTITY, now standalone). If so, it wasn't truly added.
			if seqIsSerialAbsorbed(from, key.schema, key.name) {
				continue
			}
			result = append(result, SequenceDiffEntry{
				Action:     DiffAdd,
				SchemaName: key.schema,
				Name:       key.name,
				To:         toSeq,
			})
			continue
		}

		// Both exist -- compare fields.
		if sequencesChanged(from, to, fromSeq, toSeq) {
			result = append(result, SequenceDiffEntry{
				Action:     DiffModify,
				SchemaName: key.schema,
				Name:       key.name,
				From:       fromSeq,
				To:         toSeq,
			})
		}
	}

	// Sort by (schema, name) for determinism.
	sort.Slice(result, func(i, j int) bool {
		if result[i].SchemaName != result[j].SchemaName {
			return result[i].SchemaName < result[j].SchemaName
		}
		return result[i].Name < result[j].Name
	})

	return result
}

// sequenceManagedByColumn reports whether seq comes and goes with the column
// that owns it: an identity column's sequence, or a serial column's, which
// CREATE TABLE makes under the name serial chooses. Any other sequence, owned
// or not, is created, altered, and dropped on its own.
func sequenceManagedByColumn(c *Catalog, seq *Sequence) bool {
	if seq.OwnerRelOID == 0 {
		return false
	}
	rel := c.GetRelationByOID(seq.OwnerRelOID)
	if rel == nil || rel.Schema != seq.Schema {
		return false
	}
	for _, col := range rel.Columns {
		if col.AttNum != seq.OwnerAttNum {
			continue
		}
		if col.Identity != 0 {
			return true
		}
		return seq.Name == rel.Name+"_"+col.Name+"_seq" && seqIsSerialAbsorbed(c, rel.Schema.Name, seq.Name)
	}
	return false
}

// sequenceLeftToColumn reports whether the migration makes or removes seq, a
// sequence of cat (from or to), through its column: an identity column's
// always, and a serial column's when its table is created or rebuilt (written
// as serial, with serial's options) or dropped with it. A kept serial
// column's sequence, or an added one's (written with its nextval default), is
// diffed on its own.
func sequenceLeftToColumn(from, to *Catalog, seq *Sequence, cat *Catalog) bool {
	if !sequenceManagedByColumn(cat, seq) {
		return false
	}
	rel := cat.GetRelationByOID(seq.OwnerRelOID)
	for _, col := range rel.Columns {
		if col.AttNum == seq.OwnerAttNum && col.Identity != 0 {
			return true
		}
	}
	if cat == from {
		// A sequence to keeps on its own under the name outlives its column:
		// the migration releases it before the drop.
		return ownerDropped(from, to, seq) && !keptStandalone(from, to, seq)
	}
	fromRel := from.GetRelation(rel.Schema.Name, rel.Name)
	return fromRel == nil || tableRebuilt(from, to, fromRel, rel)
}

// keptStandalone reports whether to has a sequence of seq's schema and name
// that no column makes or removes.
func keptStandalone(from, to *Catalog, seq *Sequence) bool {
	if seq.Schema == nil {
		return false
	}
	toSchema := to.GetSchema(seq.Schema.Name)
	if toSchema == nil {
		return false
	}
	toSeq, ok := toSchema.Sequences[seq.Name]
	return ok && !sequenceLeftToColumn(from, to, toSeq, to)
}

// sequenceOwner returns "schema.table.column" for the column that owns seq,
// or "" when none does.
func sequenceOwner(c *Catalog, seq *Sequence) string {
	if seq.OwnerRelOID == 0 {
		return ""
	}
	rel := c.GetRelationByOID(seq.OwnerRelOID)
	if rel == nil || rel.Schema == nil {
		return ""
	}
	return formatRelationName(rel.Schema.Name, rel.Name, rel) + "." + quoteIdentAlways(resolveAttNum(rel, seq.OwnerAttNum))
}

// seqIsSerialAbsorbed checks if a sequence exists in the catalog as a
// SERIAL-absorbed sequence: it's owned by a column AND that column's
// default references this sequence via nextval(). This distinguishes
// true SERIAL absorption from explicit ALTER SEQUENCE OWNED BY.
func seqIsSerialAbsorbed(c *Catalog, schemaName, seqName string) bool {
	s := c.GetSchema(schemaName)
	if s == nil {
		return false
	}
	seq, ok := s.Sequences[seqName]
	if !ok || seq.OwnerRelOID == 0 {
		return false
	}

	// Check that the owning column's default references this sequence
	rel := c.GetRelationByOID(seq.OwnerRelOID)
	if rel == nil {
		return false
	}
	for _, col := range rel.Columns {
		if col.AttNum == seq.OwnerAttNum {
			// Column must have nextval('seqname') default
			_, name, ok := nextvalSequence(col.Default)
			return col.HasDefault && ok && name == seqName
		}
	}
	return false
}

// sequencesChanged returns true if any compared property differs.
// Type is compared via FormatType (never raw OIDs).
func sequencesChanged(fromCat, toCat *Catalog, a, b *Sequence) bool {
	// Compare type via FormatType.
	if fromCat.FormatType(a.TypeOID, -1) != toCat.FormatType(b.TypeOID, -1) {
		return true
	}
	if a.Increment != b.Increment {
		return true
	}
	if a.MinValue != b.MinValue {
		return true
	}
	if a.MaxValue != b.MaxValue {
		return true
	}
	if a.Start != b.Start {
		return true
	}
	if a.CacheValue != b.CacheValue {
		return true
	}
	if a.Cycle != b.Cycle {
		return true
	}
	if normalizeRelPersistence(a.Persistence) != normalizeRelPersistence(b.Persistence) {
		return true
	}
	// A rebuilt owner takes the sequence along unless it is released first.
	return sequenceOwner(fromCat, a) != sequenceOwner(toCat, b) || a.OwnerRelOID != 0 && ownerDropped(fromCat, toCat, a)
}
