package catalog

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// generateCommentDDL produces COMMENT ON operations from the diff.
func generateCommentDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp

	for _, entry := range diff.Comments {
		switch entry.Action {
		case DiffAdd, DiffModify:
			sql := formatCommentSQL(to, entry.ObjType, entry.ObjDescription, entry.SubID, entry.To)
			if sql != "" {
				ops = append(ops, MigrationOp{
					Type:          OpComment,
					ObjectName:    entry.ObjDescription,
					SQL:           sql,
					Transactional: true,
					Phase:         PhaseMain,
					ObjType:       entry.ObjType,
					Priority:      PriorityMetadata,
				})
			}
		case DiffDrop:
			// Dropping an object drops its comment.
			if !commentObjectExists(from, to, entry) {
				continue
			}
			sql := formatCommentSQL(from, entry.ObjType, entry.ObjDescription, entry.SubID, "")
			if sql != "" {
				ops = append(ops, MigrationOp{
					Type:          OpComment,
					ObjectName:    entry.ObjDescription,
					SQL:           sql,
					Transactional: true,
					Phase:         PhaseMain,
					ObjType:       entry.ObjType,
					Priority:      PriorityMetadata,
				})
			}
		}
	}

	// Deterministic ordering.
	sort.Slice(ops, func(i, j int) bool {
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return ops
}

// commentObjectExists reports whether c holds the object a comment entry
// names. A column is matched by its name in from, since entries carry its
// attribute number there.
func commentObjectExists(from, c *Catalog, entry CommentDiffEntry) bool {
	if c == nil {
		return false
	}
	// A sub-object's description has three parts; any other object's has two,
	// the second of which may hold a period.
	n := 2
	if entry.ObjType == 'c' || entry.ObjType == 'g' || entry.ObjType == 'p' {
		n = 3
	}
	parts := strings.SplitN(entry.ObjDescription, ".", n)
	var schema *Schema
	var rel *Relation
	if len(parts) >= 2 {
		schema = c.GetSchema(parts[0])
		rel = c.GetRelation(parts[0], parts[1])
	}
	switch entry.ObjType {
	case 'r':
		if rel == nil || entry.SubID == 0 {
			return rel != nil
		}
		fromRel := from.GetRelation(parts[0], parts[1])
		if fromRel == nil {
			return false
		}
		for _, col := range fromRel.Columns {
			if col.AttNum == entry.SubID {
				_, ok := rel.colByName[col.Name]
				return ok
			}
		}
		return false
	case 'i':
		return schema != nil && schema.Indexes[parts[1]] != nil
	case 's':
		return schema != nil && schema.Sequences[parts[1]] != nil
	case 't':
		return schema != nil && c.typeByName[typeKey{ns: schema.OID, name: parts[1]}] != nil
	case 'n':
		return c.GetSchema(entry.ObjDescription) != nil
	case 'f':
		for _, up := range c.userProcs {
			if up != nil && funcIdentity(c, up) == entry.ObjDescription {
				return true
			}
		}
		return false
	case 'c', 'g', 'p':
		if rel == nil || len(parts) != 3 {
			return false
		}
		var names []string
		switch entry.ObjType {
		case 'c':
			for _, con := range c.consByRel[rel.OID] {
				names = append(names, con.Name)
			}
		case 'g':
			for _, trig := range c.triggersByRel[rel.OID] {
				names = append(names, trig.Name)
			}
		default:
			for _, p := range c.policiesByRel[rel.OID] {
				names = append(names, p.Name)
			}
		}
		return slices.Contains(names, parts[2])
	case 'E':
		for _, evt := range c.eventTriggers {
			if evt.Name == entry.ObjDescription {
				return true
			}
		}
		return false
	}
	return true
}

// formatCommentSQL generates a COMMENT ON ... IS '...' or COMMENT ON ... IS NULL statement.
func formatCommentSQL(c *Catalog, objType byte, objDescription string, subID int16, text string) string {
	objTarget := commentObjectTarget(c, objType, objDescription, subID)
	if objTarget == "" {
		return ""
	}

	if text == "" {
		return fmt.Sprintf("COMMENT ON %s IS NULL", objTarget)
	}
	return fmt.Sprintf("COMMENT ON %s IS %s", objTarget, quoteLiteral(text))
}

// commentObjectTarget returns the COMMENT ON target string (e.g. "TABLE \"public\".\"t\"").
// The catalog c is used to resolve relation kind (view, matview) and function kind (procedure).
func commentObjectTarget(c *Catalog, objType byte, objDescription string, subID int16) string {
	switch objType {
	case 'r': // relation (table, view, matview)
		if subID != 0 {
			// Resolve the column name from the catalog using the attnum (subID).
			colName := ""
			parts := strings.SplitN(objDescription, ".", 2)
			if len(parts) == 2 && c != nil {
				rel := c.GetRelation(parts[0], parts[1])
				if rel != nil {
					for _, col := range rel.Columns {
						if col.AttNum == subID {
							colName = col.Name
							break
						}
					}
				}
			}
			if colName != "" {
				return fmt.Sprintf("COLUMN %s.%s", formatQualifiedDescription(objDescription), quoteIdentAlways(colName))
			}
			return fmt.Sprintf("COLUMN %s", formatQualifiedDescription(objDescription))
		}
		// Determine relation kind from the catalog.
		relKind := resolveRelKindFromDescription(c, objDescription)
		switch relKind {
		case 'v':
			return fmt.Sprintf("VIEW %s", formatQualifiedDescription(objDescription))
		case 'm':
			return fmt.Sprintf("MATERIALIZED VIEW %s", formatQualifiedDescription(objDescription))
		default:
			return fmt.Sprintf("TABLE %s", formatQualifiedDescription(objDescription))
		}
	case 'i': // index
		return fmt.Sprintf("INDEX %s", formatQualifiedDescription(objDescription))
	case 'f': // function/procedure
		// Determine if this is a procedure from the catalog.
		if resolveIsProcedure(c, objDescription) {
			return fmt.Sprintf("PROCEDURE %s", objDescription)
		}
		return fmt.Sprintf("FUNCTION %s", objDescription)
	case 'n': // schema
		return fmt.Sprintf("SCHEMA %s", quoteIdentAlways(objDescription))
	case 't': // type (enum, composite)
		return fmt.Sprintf("TYPE %s", formatQualifiedDescription(objDescription))
	case 's': // sequence
		return fmt.Sprintf("SEQUENCE %s", formatQualifiedDescription(objDescription))
	case 'c': // constraint (schema.table.constraint)
		return formatConstraintCommentTarget(objDescription)
	case 'g': // trigger (schema.table.trigger)
		return formatTriggerCommentTarget(objDescription)
	case 'E': // event trigger
		return fmt.Sprintf("EVENT TRIGGER %s", quoteIdentAlways(objDescription))
	case 'p': // policy (schema.table.policy)
		return formatPolicyCommentTarget(objDescription)
	default:
		return ""
	}
}

// resolveRelKindFromDescription looks up a relation by "schema.name" description
// and returns its RelKind. Returns 0 if not found.
func resolveRelKindFromDescription(c *Catalog, desc string) byte {
	if c == nil {
		return 0
	}
	parts := strings.SplitN(desc, ".", 2)
	if len(parts) != 2 {
		return 0
	}
	rel := c.GetRelation(parts[0], parts[1])
	if rel == nil {
		return 0
	}
	return rel.RelKind
}

// resolveIsProcedure checks if a function identity (e.g. "schema.name(argtypes)")
// refers to a procedure (Kind='p') in the catalog.
func resolveIsProcedure(c *Catalog, identity string) bool {
	if c == nil {
		return false
	}
	for _, up := range c.userProcs {
		if up != nil && up.Kind == 'p' && funcIdentity(c, up) == identity {
			return true
		}
	}
	return false
}

// formatQualifiedDescription formats a "schema.name" description into
// a quoted qualified identifier.
func formatQualifiedDescription(desc string) string {
	parts := strings.SplitN(desc, ".", 2)
	if len(parts) == 2 {
		return migrationQualifiedName(parts[0], parts[1])
	}
	return quoteIdentAlways(desc)
}

// formatConstraintCommentTarget formats "schema.table.constraint" into
// CONSTRAINT "constraint" ON "schema"."table".
func formatConstraintCommentTarget(desc string) string {
	parts := strings.SplitN(desc, ".", 3)
	if len(parts) == 3 {
		return fmt.Sprintf("CONSTRAINT %s ON %s",
			quoteIdentAlways(parts[2]),
			migrationQualifiedName(parts[0], parts[1]))
	}
	return fmt.Sprintf("CONSTRAINT %s", quoteIdentAlways(desc))
}

// formatTriggerCommentTarget formats "schema.table.trigger" into
// TRIGGER "trigger" ON "schema"."table".
func formatTriggerCommentTarget(desc string) string {
	parts := strings.SplitN(desc, ".", 3)
	if len(parts) == 3 {
		return fmt.Sprintf("TRIGGER %s ON %s",
			quoteIdentAlways(parts[2]),
			migrationQualifiedName(parts[0], parts[1]))
	}
	return fmt.Sprintf("TRIGGER %s", quoteIdentAlways(desc))
}

// formatPolicyCommentTarget formats "schema.table.policy" into
// POLICY "policy" ON "schema"."table".
func formatPolicyCommentTarget(desc string) string {
	parts := strings.SplitN(desc, ".", 3)
	if len(parts) == 3 {
		return fmt.Sprintf("POLICY %s ON %s",
			quoteIdentAlways(parts[2]),
			migrationQualifiedName(parts[0], parts[1]))
	}
	return fmt.Sprintf("POLICY %s", quoteIdentAlways(desc))
}

// quoteLiteral returns a single-quoted SQL string literal with proper escaping.
func quoteLiteral(s string) string {
	escaped := strings.ReplaceAll(s, "'", "''")
	return "'" + escaped + "'"
}
