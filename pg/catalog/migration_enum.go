package catalog

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// generateEnumDDL produces CREATE TYPE, DROP TYPE, and ALTER TYPE ADD VALUE
// operations for enum type changes.
func generateEnumDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp

	for _, entry := range diff.Enums {
		switch entry.Action {
		case DiffAdd:
			qn := migrationQualifiedName(entry.SchemaName, entry.Name)
			quotedVals := make([]string, len(entry.ToValues))
			for i, v := range entry.ToValues {
				quotedVals[i] = singleQuote(v)
			}
			sql := fmt.Sprintf("CREATE TYPE %s AS ENUM (%s)", qn, strings.Join(quotedVals, ", "))
			ops = append(ops, MigrationOp{
				Type:          OpCreateType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           sql,
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       't',
				ObjOID:        resolveTypeOIDByName(to, entry.SchemaName, entry.Name),
				Priority:      PriorityType,
			})

		case DiffDrop:
			qn := migrationQualifiedName(entry.SchemaName, entry.Name)
			ops = append(ops, MigrationOp{
				Type:          OpDropType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("DROP TYPE %s", qn),
				Transactional: true,
				Phase:         PhasePre,
				ObjType:       't',
				ObjOID:        resolveTypeOIDByName(from, entry.SchemaName, entry.Name),
				Priority:      PriorityType,
			})

		case DiffModify:
			ops = append(ops, generateEnumModifyOps(to, entry)...)
		}
	}

	// Deterministic ordering: drops first, then creates, then alters.
	sort.Slice(ops, func(i, j int) bool {
		oi, oj := enumOpOrder(ops[i].Type), enumOpOrder(ops[j].Type)
		if oi != oj {
			return oi < oj
		}
		if ops[i].SchemaName != ops[j].SchemaName {
			return ops[i].SchemaName < ops[j].SchemaName
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return ops
}

// refuseEnumValueRemoval refuses a diff that removes or reorders an enum
// type's values. ALTER TYPE only adds and renames values; removing one means
// moving every column of the type to a new type and deciding what becomes of
// the rows that hold the value, a migration the user writes.
func refuseEnumValueRemoval(diff *SchemaDiff, skipSchemas map[string]bool) error {
	for _, entry := range diff.Enums {
		if entry.Action != DiffModify || skipSchemas[entry.SchemaName] {
			continue
		}
		qn := migrationQualifiedName(entry.SchemaName, entry.Name)
		var kept []string
		for _, v := range entry.ToValues {
			if slices.Contains(entry.FromValues, v) {
				kept = append(kept, v)
			}
		}
		for _, v := range entry.FromValues {
			if !slices.Contains(kept, v) {
				return fmt.Errorf("cannot generate a migration: PostgreSQL cannot remove value %s from enum type %s; write this change as a migration that creates the new type, converts each column of %s with USING and drops the old type", singleQuote(v), qn, qn)
			}
		}
		if !slices.Equal(kept, entry.FromValues) {
			return fmt.Errorf("cannot generate a migration: PostgreSQL cannot reorder the values of enum type %s", qn)
		}
	}
	return nil
}

// enumOpOrder returns a sort key for enum operation ordering.
func enumOpOrder(t MigrationOpType) int {
	switch t {
	case OpDropType:
		return 0
	case OpCreateType:
		return 1
	default:
		return 2
	}
}

// generateEnumModifyOps produces ALTER TYPE ADD VALUE ops for new enum values
// and warning ops for removed values.
func generateEnumModifyOps(cat *Catalog, entry EnumDiffEntry) []MigrationOp {
	var ops []MigrationOp
	qn := migrationQualifiedName(entry.SchemaName, entry.Name)
	typeOID := resolveTypeOIDByName(cat, entry.SchemaName, entry.Name)

	// Build set of old values for quick lookup.
	fromSet := make(map[string]bool, len(entry.FromValues))
	for _, v := range entry.FromValues {
		fromSet[v] = true
	}

	// Build set of new values for quick lookup.
	toSet := make(map[string]bool, len(entry.ToValues))
	for _, v := range entry.ToValues {
		toSet[v] = true
	}

	// Values removed from the enum → warning (PG cannot remove enum values).
	for _, v := range entry.FromValues {
		if !toSet[v] {
			ops = append(ops, MigrationOp{
				Type:          OpAlterType,
				SchemaName:    entry.SchemaName,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("-- cannot remove enum value %s from %s", singleQuote(v), qn),
				Warning:       fmt.Sprintf("PostgreSQL does not support removing enum value %s from type %s", singleQuote(v), qn),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       't',
				ObjOID:        typeOID,
				Priority:      PriorityType,
			})
		}
	}

	// New values not in FromValues → ADD VALUE with position.
	// We need to figure out the position relative to existing values in ToValues.
	for i, v := range entry.ToValues {
		if fromSet[v] {
			continue // already exists
		}

		// Determine position clause.
		posClause := enumPositionClause(entry.ToValues, i, fromSet)
		sql := fmt.Sprintf("ALTER TYPE %s ADD VALUE %s%s", qn, singleQuote(v), posClause)

		ops = append(ops, MigrationOp{
			Type:          OpAlterType,
			SchemaName:    entry.SchemaName,
			ObjectName:    entry.Name,
			SQL:           sql,
			Transactional: false,
			Phase:         PhaseMain,
			ObjType:       't',
			ObjOID:        typeOID,
			Priority:      PriorityType,
		})
	}

	return ops
}

// enumPositionClause determines the BEFORE/AFTER clause for an ADD VALUE statement.
// idx is the index of the new value in ToValues. fromSet contains the existing values.
func enumPositionClause(toValues []string, idx int, fromSet map[string]bool) string {
	// Find the previous existing value (scanning left from idx).
	prevExisting := ""
	for j := idx - 1; j >= 0; j-- {
		if fromSet[toValues[j]] {
			prevExisting = toValues[j]
			break
		}
	}

	// Find the next existing value (scanning right from idx).
	nextExisting := ""
	for j := idx + 1; j < len(toValues); j++ {
		if fromSet[toValues[j]] {
			nextExisting = toValues[j]
			break
		}
	}

	// If there's no previous existing value, use BEFORE the next existing value.
	if prevExisting == "" && nextExisting != "" {
		return " BEFORE " + singleQuote(nextExisting)
	}

	// If there's a previous existing value, use AFTER it.
	if prevExisting != "" {
		return " AFTER " + singleQuote(prevExisting)
	}

	// No existing neighbors (all values are new or only new values) — no position clause needed.
	return ""
}

// singleQuote wraps a string in single quotes, escaping embedded single quotes.
func singleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
