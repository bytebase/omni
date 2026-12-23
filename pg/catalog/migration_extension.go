package catalog

import (
	"fmt"
	"sort"
)

// generateExtensionDDL produces CREATE EXTENSION, DROP EXTENSION, and
// ALTER EXTENSION SET SCHEMA operations from the diff.
func generateExtensionDDL(from, to *Catalog, diff *SchemaDiff) []MigrationOp {
	var ops []MigrationOp

	for _, entry := range diff.Extensions {
		switch entry.Action {
		case DiffAdd:
			var extOID uint32
			if entry.To != nil {
				extOID = entry.To.OID
			}
			ops = append(ops, MigrationOp{
				Type:          OpCreateExtension,
				ObjectName:    entry.Name,
				SQL:           formatCreateExtension(to, entry.Name, entry.To),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       'e',
				ObjOID:        extOID,
				Priority:      PriorityExtension,
			})

		case DiffDrop:
			var extOID uint32
			if entry.From != nil {
				extOID = entry.From.OID
			}
			ops = append(ops, MigrationOp{
				Type:          OpDropExtension,
				ObjectName:    entry.Name,
				SQL:           fmt.Sprintf("DROP EXTENSION %s", quoteIdentAlways(entry.Name)),
				Transactional: true,
				Phase:         PhasePre,
				ObjType:       'e',
				ObjOID:        extOID,
				Priority:      PriorityExtension,
			})

		case DiffModify:
			if entry.From != nil && entry.To != nil && entry.From.Version != "" && entry.To.Version != "" && entry.From.Version != entry.To.Version {
				ops = append(ops, MigrationOp{
					Type:          OpAlterExtension,
					ObjectName:    entry.Name,
					SQL:           fmt.Sprintf("ALTER EXTENSION %s UPDATE TO %s", quoteIdentAlways(entry.Name), quoteLiteral(entry.To.Version)),
					Transactional: true,
					Phase:         PhaseMain,
					ObjType:       'e',
					ObjOID:        entry.To.OID,
					Priority:      PriorityExtension,
				})
			}
			// Schema change: resolve SchemaOID from the target catalog.
			if entry.From != nil && entry.To != nil && entry.From.SchemaOID != entry.To.SchemaOID {
				schemaName := ""
				if s := to.schemas[entry.To.SchemaOID]; s != nil {
					schemaName = s.Name
				}
				if schemaName != "" {
					ops = append(ops, MigrationOp{
						Type:          OpAlterExtension,
						ObjectName:    entry.Name,
						SQL:           fmt.Sprintf("ALTER EXTENSION %s SET SCHEMA %s", quoteIdentAlways(entry.Name), quoteIdentAlways(schemaName)),
						Transactional: true,
						Phase:         PhaseMain,
						ObjType:       'e',
						ObjOID:        entry.To.OID,
						Priority:      PriorityExtension,
					})
				}
			}
		}
	}

	// Deterministic ordering: drops first, then creates, then alters. An
	// extension is created after those it requires and dropped before them,
	// as PostgreSQL refuses otherwise; the rest go by name.
	sort.Slice(ops, func(i, j int) bool {
		oi, oj := opTypeOrder(ops[i].Type), opTypeOrder(ops[j].Type)
		if oi != oj {
			return oi < oj
		}
		if di, dj := requiresDepth(ops[i].ObjectName), requiresDepth(ops[j].ObjectName); di != dj {
			if ops[i].Type == OpDropExtension {
				return di > dj
			}
			return di < dj
		}
		return ops[i].ObjectName < ops[j].ObjectName
	})

	return ops
}

// formatCreateExtension writes CREATE EXTENSION with the schema and version
// the target catalog records, when it records them.
func formatCreateExtension(to *Catalog, name string, ext *Extension) string {
	sql := "CREATE EXTENSION " + quoteIdentAlways(name)
	if ext == nil {
		return sql
	}
	if s := to.schemas[ext.SchemaOID]; s != nil {
		sql += " WITH SCHEMA " + quoteIdentAlways(s.Name)
	}
	if ext.Version != "" {
		sql += " VERSION " + quoteLiteral(ext.Version)
	}
	return sql
}

// requiresDepth is the length of the longest chain of bundled extensions
// an extension requires, through extensionRequires: 0 for one requiring
// none.
func requiresDepth(name string) int {
	depth := 0
	for _, req := range extensionRequires[name] {
		depth = max(depth, requiresDepth(req)+1)
	}
	return depth
}

// opTypeOrder returns a sort key for extension op types: drops < creates < alters.
func opTypeOrder(t MigrationOpType) int {
	switch t {
	case OpDropExtension:
		return 0
	case OpCreateExtension:
		return 1
	case OpAlterExtension:
		return 2
	default:
		return 3
	}
}
