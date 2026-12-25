package catalog

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// DefineRelation creates a new relation (table).
//
// pg: src/backend/commands/tablecmds.c — DefineRelation
func (c *Catalog) DefineRelation(stmt *nodes.CreateStmt, relkind byte) error {
	rv := stmt.Relation
	schema, err := c.relationCreationSchema(rv)
	if err != nil {
		return err
	}
	relName := rv.Relname

	// A typed table resolves its type before the target name is checked:
	// CREATE TABLE a OF a on table a is 42809 ("a" is not a composite type),
	// not a duplicate. IF NOT EXISTS skips the whole statement instead.
	if stmt.OfTypename != nil && !stmt.IfNotExists {
		oid, err := c.ofTypeID(stmt.OfTypename)
		if err != nil {
			return err
		}
		if _, err := c.checkOfType(oid); err != nil {
			return err
		}
	}

	// IF NOT EXISTS skips an existing relation before column definitions and
	// parents are resolved; a non-relation type (e.g. enum/domain) does NOT
	// satisfy IF NOT EXISTS and instead fails later with 42710. Without IF NOT
	// EXISTS, PostgreSQL runs MergeAttributes and BuildDescForRelation (checking
	// duplicate column names and column types) before heap_create_with_catalog
	// rejects a duplicate relation name.
	if stmt.IfNotExists {
		if _, exists := schema.Relations[relName]; exists {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", relName))
			return nil
		}
	}

	// If PARTITION BY is specified, this is a partitioned table.
	// pg: src/backend/commands/tablecmds.c — DefineRelation (partitioned table handling)
	if stmt.Partspec != nil {
		relkind = 'p'
	}

	// Parse analysis gathers the not-null constraints the statement writes,
	// refusing the ones that conflict, before anything the elements name is
	// looked up.
	var notNulls []notNullSpec
	if c.release.notNullConstraints && relkind != 'c' {
		var err error
		if notNulls, err = c.collectNotNullSpecs(stmt); err != nil {
			return err
		}
	}

	// transformCreateStmt resolves the OF type after its IF NOT EXISTS skip
	// and before it reads a column.
	// pg: src/backend/parser/parse_utilcmd.c:258 (REL_18_7) — transformCreateStmt
	if stmt.OfTypename != nil && stmt.IfNotExists {
		if _, held := relationNamespaceKind(schema, relName); !held {
			oid, err := c.ofTypeID(stmt.OfTypename)
			if err != nil {
				return err
			}
			if _, err := c.checkOfType(oid); err != nil {
				return err
			}
		}
	}

	// A partitioned table cannot be an inheritance child.
	// pg: src/backend/parser/parse_utilcmd.c:260 (REL_18_7) — transformCreateStmt
	if stmt.Partspec != nil && stmt.InhRelations != nil && len(stmt.InhRelations.Items) > 0 && stmt.Partbound == nil {
		return errInvalidObjectDefinition("cannot create partitioned table as inheritance child")
	}

	// Collect column definitions and inline constraints from TableElts.
	var colDefs []ColumnDef
	var constraintDefs []ConstraintDef
	var likeSources []likeSource

	if stmt.TableElts != nil {
		for _, elt := range stmt.TableElts.Items {
			switch n := elt.(type) {
			case *nodes.ColumnDef:
				// A composite type's attributes are no column definitions
				// parse analysis reads.
				if relkind != 'c' {
					cxt := columnDefinitionContext{relName: relName, partitioned: stmt.Partspec != nil,
						ofType: stmt.OfTypename != nil, partition: stmt.Partbound != nil}
					if _, err := c.transformColumnDefinition(n, cxt); err != nil {
						return err
					}
				}
				cd, inlineCons, err := c.convertColumnDef(n, relName, schema)
				if err != nil {
					return err
				}
				colDefs = append(colDefs, cd)
				constraintDefs = append(constraintDefs, inlineCons...)
			case *nodes.Constraint:
				if err := c.checkPartitionedTableConstraint(n, stmt); err != nil {
					return err
				}
				if cdef, ok := convertConstraintNode(n); ok {
					constraintDefs = append(constraintDefs, c.createdValid(cdef, relkind))
				}
			case *nodes.TableLikeClause:
				// pg: src/backend/parser/parse_utilcmd.c:968 (REL_12_22) — transformTableLikeClause
				if relkind == 'f' && !c.release.foreignTableLike {
					return &Error{Code: CodeFeatureNotSupported, Message: "LIKE is not supported for creating foreign tables"}
				}
				// LIKE clause: copy columns (and optionally constraints/indexes/defaults)
				// from the source table.
				// pg: src/backend/commands/tablecmds.c — expandTableLikeClause
				likeDefs, likeCons, likeSrc, likeOpts, err := c.expandTableLikeClause(n, relkind == 'f')
				if err != nil {
					return err
				}
				colDefs = append(colDefs, likeDefs...)
				constraintDefs = append(constraintDefs, likeCons...)
				if likeSrc != nil {
					likeSources = append(likeSources, likeSource{rel: likeSrc, opts: likeOpts})
				}
			}
		}
	}

	// Table-level constraints from Constraints list.
	if stmt.Constraints != nil {
		for _, con := range stmt.Constraints.Items {
			if n, ok := con.(*nodes.Constraint); ok {
				if err := c.checkPartitionedTableConstraint(n, stmt); err != nil {
					return err
				}
				if cdef, ok := convertConstraintNode(n); ok {
					constraintDefs = append(constraintDefs, c.createdValid(cdef, relkind))
				}
			}
		}
	}
	if relkind == 'f' {
		for _, cdef := range constraintDefs {
			if err := validateForeignTableConstraintType(cdef.Type); err != nil {
				return err
			}
		}
	}
	// A key or unique constraint may name an existing index only in ALTER
	// TABLE; parse analysis refuses it once the elements are read, reading
	// the key constraints in order, where a second primary key is refused
	// first.
	// pg: src/backend/parser/parse_utilcmd.c — transformIndexConstraints, transformIndexConstraint (!cxt->isalter)
	if slices.ContainsFunc(constraintDefs, func(d ConstraintDef) bool { return d.IndexName != "" }) {
		sawPK := false
		for _, cdef := range constraintDefs {
			if cdef.Type == ConstraintPK {
				if sawPK {
					return errDuplicatePKey(relName)
				}
				sawPK = true
			}
			if cdef.IndexName != "" {
				return &Error{Code: CodeFeatureNotSupported, Message: "cannot use an existing index in CREATE TABLE"}
			}
		}
	}

	// Build a name→index map for the child column defs (used by merge).
	// Mark all columns from the CREATE statement as locally defined. A name
	// the statement gives twice is refused, but a typed table's column
	// options merge.
	// pg: src/backend/commands/tablecmds.c:2651 (REL_18_7) — MergeAttributes
	childColMap := make(map[string]int, len(colDefs))
	for i := range colDefs {
		colDefs[i].IsLocal = true
		if _, dup := childColMap[colDefs[i].Name]; dup && stmt.OfTypename == nil && relkind != 'c' {
			// transformCreateStmt has looked up every column's type first.
			// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition (transformColumnType)
			for _, cd := range colDefs {
				if cd.Type.Name != "" {
					if _, _, err := c.ResolveType(cd.Type); err != nil {
						return err
					}
				}
			}
			return errDuplicateColumn(colDefs[i].Name)
		}
		childColMap[colDefs[i].Name] = i
	}

	// IF NOT EXISTS skips a name an index or sequence holds before the
	// parents are resolved, as PostgreSQL does for a partition target.
	if stmt.IfNotExists {
		if _, ok := relationNamespaceKind(schema, relName); ok {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", relName))
			return nil
		}
	}

	// DefineRelation refuses ON COMMIT on a table that is not temporary
	// before it reads anything else: after transformCreateStmt's IF NOT
	// EXISTS skip and its OF type lookup, before parents, columns and the
	// relation name.
	// pg: src/backend/commands/tablecmds.c — DefineRelation (oncommit validation)
	if stmt.OnCommit != nodes.ONCOMMIT_NOOP && rv.Relpersistence != 't' {
		if stmt.OfTypename != nil && stmt.IfNotExists {
			oid, err := c.ofTypeID(stmt.OfTypename)
			if err != nil {
				return err
			}
			if _, err := c.checkOfType(oid); err != nil {
				return err
			}
		}
		return &Error{Code: CodeInvalidTableDefinition,
			Message: "ON COMMIT can only be used on temporary tables"}
	}
	// pg: src/backend/commands/tablecmds.c:830 (REL_18_7) — DefineRelation
	if relkind == 'p' && rv.Relpersistence == 'u' && c.release.unloggedPartitionedRefused {
		return &Error{Code: CodeFeatureNotSupported, Message: "partitioned tables cannot be unlogged"}
	}

	// Handle OF TYPE (typed tables).
	// pg: src/backend/parser/parse_utilcmd.c — transformOfType
	// pg: src/backend/commands/tablecmds.c — MergeAttributes (is_from_type handling)
	var ofTypeOID uint32
	if stmt.OfTypename != nil {
		oid, err := c.ofTypeID(stmt.OfTypename)
		if err != nil {
			return err
		}
		typeRel, err := c.checkOfType(oid)
		if err != nil {
			return err
		}

		// In PG, type columns come first (with is_from_type=true), then user columns.
		// MergeAttributes merges user columns with matching type columns.
		userColDefs := colDefs
		userConstraints := constraintDefs
		colDefs = nil
		constraintDefs = nil
		childColMap = make(map[string]int)

		// First, add all columns from the type. A typed table's columns
		// are its own, as transformOfType makes them: attislocal is true.
		// pg: src/backend/parser/parse_utilcmd.c — transformOfType (n->is_local = true)
		for _, pcol := range typeRel.Columns {
			childColMap[pcol.Name] = len(colDefs)
			colDefs = append(colDefs, ColumnDef{
				Name:       pcol.Name,
				Type:       c.typeNameForOID(pcol.TypeOID, pcol.TypeMod),
				IsLocal:    true,
				IsFromType: true,
			})
		}

		// Now merge user-specified columns.
		seenUserCols := make(map[string]bool, len(userColDefs))
		for _, ucd := range userColDefs {
			if seenUserCols[ucd.Name] {
				return errDuplicateColumn(ucd.Name)
			}
			seenUserCols[ucd.Name] = true
			typeIdx, exists := childColMap[ucd.Name]
			if !exists {
				// User specified a column that doesn't exist in the type.
				// pg: src/backend/commands/tablecmds.c — MergeAttributes (line 2516-2527)
				return &Error{Code: CodeUndefinedColumn,
					Message: fmt.Sprintf("column %q does not exist", ucd.Name)}
			}
			// Merge user's NOT NULL, default, and constraints into the type column.
			// pg: src/backend/commands/tablecmds.c — MergeAttributes (line 2537-2547)
			tcd := &colDefs[typeIdx]
			tcd.NotNull = ucd.NotNull
			tcd.NotNullConName = ucd.NotNullConName
			tcd.NotNullNoInherit = ucd.NotNullNoInherit
			tcd.Default = ucd.Default
			tcd.RawDefault = ucd.RawDefault
			tcd.defaultText = ucd.defaultText
			tcd.Generated = ucd.Generated
			tcd.GenerationExpr = ucd.GenerationExpr
			tcd.RawGenExpr = ucd.RawGenExpr
			tcd.IsFromType = false
		}
		// Restore user-level constraints.
		constraintDefs = userConstraints

		ofTypeOID = oid
	}

	// Mark locally-declared NOT NULL before merging inherited columns so
	// PG 18 cataloged NOT NULL constraints preserve ConIsLocal vs ConInhCount.
	for i := range colDefs {
		if colDefs[i].NotNull || colDefs[i].Identity != 0 || colDefs[i].IsSerial != 0 {
			colDefs[i].NotNullLocal = true
		}
	}

	// The sequences of serial and identity columns are created before the
	// table, in the default tablespace, with the table's persistence; an
	// identity sequence named elsewhere is checked as it is created.
	// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts
	// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (the statements before CREATE TABLE)
	if relkind != 'c' {
		for _, cd := range colDefs {
			if cd.IsSerial != 0 || cd.Identity != 0 && !identityNamesSequence(cd.IdentityOptions) {
				if err := c.checkDefaultRelationTablespace(rv.Relpersistence); err != nil {
					return err
				}
				break
			}
		}
	}

	isPartition := (stmt.Partbound != nil)
	effectiveTablespace, err := c.checkRelationPlacement(stmt, relkind, isPartition)
	if err != nil {
		return err
	}

	// Merge inherited columns (INHERITS clause).
	// pg: src/backend/commands/tablecmds.c — MergeAttributes
	var parentOIDs []uint32
	var conflictDefaults map[string]bool // column name → has conflicting defaults
	// What the parents give each column, apart from what the statement
	// declares: the first parent's default or generation expression that is
	// not empty, and the generated kind they all must share. ownDefault holds
	// the declared columns that give a default or generation expression of
	// their own, which replaces the parents'.
	inhDefault := make(map[string]string)
	inhGenerated := make(map[string]byte)
	inhGenerationExpr := make(map[string]string)
	inhGenerationFrom := make(map[string]columnRef)
	ownDefault := make(map[string]bool)
	// The collation and storage the first parent gives each column, which
	// every other parent's must equal.
	inhCollation := make(map[string]uint32)
	inhStorage := make(map[string]byte)
	for _, cd := range colDefs {
		if cd.RawDefault != nil || cd.Default != "" || cd.RawGenExpr != nil || cd.GenerationExpr != "" {
			ownDefault[cd.Name] = true
		}
	}
	if stmt.InhRelations != nil {
		for _, item := range stmt.InhRelations.Items {
			rv, ok := item.(*nodes.RangeVar)
			if !ok {
				continue
			}
			// A system catalog has no partition key.
			// pg: src/backend/commands/tablecmds.c — DefineRelation ("is not partitioned")
			if isPartition && c.isSystemRelationName(rv.Schemaname, rv.Relname) {
				return errInvalidObjectDefinition(fmt.Sprintf("%q is not partitioned", rv.Relname))
			}
			// A system catalog may be a parent, as any table: its columns
			// are inherited, and its own row says nothing of the child.
			// pg: src/backend/commands/tablecmds.c — MergeAttributes
			parent := c.systemRelationNamed(rv.Schemaname, rv.Relname)
			if parent == nil {
				var err error
				if _, parent, err = c.findRelation(rv.Schemaname, rv.Relname); err != nil {
					return err
				}
			}
			if parent.RelKind != 'r' && parent.RelKind != 'p' && parent.RelKind != 'f' {
				return errWrongObjectType(rv.Relname, "a table")
			}

			// Prevent inheriting from a partition (must use PARTITION OF instead).
			// pg: src/backend/commands/tablecmds.c — MergeAttributes (relispartition check)
			if !isPartition && parent.PartitionOf != 0 {
				return &Error{Code: CodeWrongObjectType,
					Message: fmt.Sprintf("cannot inherit from partition %q", parent.Name)}
			}

			// Cannot use regular INHERITS on a partitioned table (use PARTITION OF).
			// pg: src/backend/commands/tablecmds.c — MergeAttributes
			if !isPartition && parent.RelKind == 'p' {
				return &Error{Code: CodeWrongObjectType,
					Message: fmt.Sprintf("cannot inherit from partitioned table %q", parent.Name)}
			}

			// Check persistence conflicts.
			// pg: src/backend/commands/tablecmds.c — MergeAttributes (persistence checks)
			parentPersistence := parent.Persistence
			if parentPersistence == 0 {
				parentPersistence = 'p'
			}
			childPersistence := byte('p')
			if stmt.Relation != nil && stmt.Relation.Relpersistence != 0 {
				childPersistence = stmt.Relation.Relpersistence
			}
			// A temporary partition of a permanent parent is not allowed; a
			// temporary inheritance child of one is.
			// pg: src/backend/commands/tablecmds.c — MergeAttributes (persistence checks)
			if isPartition && childPersistence == 't' && parentPersistence != 't' {
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot create a temporary relation as partition of permanent relation %q", parent.Name)}
			}
			// Permanent child of temp parent is not allowed.
			if childPersistence != 't' && parentPersistence == 't' {
				msg := fmt.Sprintf("cannot inherit from temporary relation %q", parent.Name)
				if isPartition {
					msg = fmt.Sprintf("cannot create a permanent relation as partition of temporary relation %q", parent.Name)
				}
				return &Error{Code: CodeWrongObjectType, Message: msg}
			}

			parentOIDs = append(parentOIDs, parent.OID)

			// Copy parent columns, merging if child has same-name column.
			// pgddl never has dropped columns (columns are physically removed), so no
			// attisdropped check is needed here — already correct by construction.
			for _, pcol := range parent.Columns {
				// The parent's default is its pg_attrdef row, which an
				// identity column has none of: the sequence it draws on is
				// not the child's default.
				// pg: src/backend/commands/tablecmds.c — MergeAttributes (attribute->atthasdef)
				parentDefault := columnAttrDefault(pcol)
				if existIdx, exists := childColMap[pcol.Name]; exists {
					existCD := &colDefs[existIdx]
					// A partition's column list gives its parent's columns
					// options, with no type: the column keeps the parent's
					// type and collation, and a generated column stays one.
					// pg: src/backend/commands/tablecmds.c:3051 (REL_18_7) — MergeAttributes
					if isPartition {
						if err := c.mergePartitionColumnOptions(existCD, parent, pcol); err != nil {
							return err
						}
					}
					// Column exists in child — types must match.
					childOID, _, err := c.ResolveType(existCD.Type)
					if err != nil {
						return err
					}
					if childOID != pcol.TypeOID {
						return errDatatypeMismatch(fmt.Sprintf(
							"column %q has a type conflict: inherited as %s, declared as %s",
							pcol.Name, c.typeByOID[pcol.TypeOID].TypeName, c.typeByOID[childOID].TypeName,
						))
					}
					// TypeMod must match.
					// pg: src/backend/commands/tablecmds.c — MergeAttributes (typmod check)
					childTypMod := existCD.Type.TypeMod
					if childTypMod != pcol.TypeMod && childTypMod != -1 && pcol.TypeMod != -1 {
						return errDatatypeMismatch(fmt.Sprintf(
							"column %q has a type modifier conflict", pcol.Name,
						))
					}
					// Collation must match: every parent's the first's, and
					// a declared column's, its COLLATE or its type's, the
					// parents'.
					// pg: src/backend/commands/tablecmds.c:3474 (REL_18_7) — MergeInheritedAttribute
					// pg: src/backend/commands/tablecmds.c:3308 (REL_18_7) — MergeChildAttribute
					if !isPartition && !c.installingSnapshot {
						if existCD.InhCount > 0 {
							if inhCollation[pcol.Name] != pcol.Collation {
								return &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("inherited column %q has a collation conflict", pcol.Name)}
							}
						} else {
							inhCollation[pcol.Name] = pcol.Collation
						}
						if existCD.IsLocal {
							own, err := c.columnDefCollation(existCD, childOID)
							if err != nil {
								return err
							}
							if own != pcol.Collation {
								return &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("column %q has a collation conflict", pcol.Name)}
							}
						}
					}
					if existCD.CollationName != "" && pcol.CollationName != "" {
						childCollSchema := existCD.CollationSchema
						if existCD.CollClause != nil {
							if _, cid, cerr := c.resolveCollationList(existCD.CollClause.Collname); cerr == nil {
								childCollSchema = c.resolvedCollationSchema(existCD.CollClause.Collname, existCD.CollationName, cid)
							}
						}
						parentCollSchema := columnCollationSchema(c, pcol)
						if existCD.CollationName != pcol.CollationName || childCollSchema != parentCollSchema {
							return &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf(
								"column %q has a collation conflict", pcol.Name,
							)}
						}
					} else if existCD.CollationName == "" && pcol.CollationName != "" {
						existCD.CollationSchema = columnCollationSchema(c, pcol)
						existCD.CollationName = pcol.CollationName
						existCD.UserCollationOID = pcol.UserCollationOID
					}
					// Every parent's storage is the first's, and the storage
					// LIKE ... INCLUDING STORAGE gives a declared column the
					// parents'; the column takes the parents'. The merged
					// column is the inherited definition, so a STORAGE the
					// declared column writes (from 16) is dropped.
					// pg: src/backend/commands/tablecmds.c:3486 (REL_18_7) — MergeInheritedAttribute
					// pg: src/backend/commands/tablecmds.c:3322 (REL_18_7) — MergeChildAttribute
					if !isPartition && !c.installingSnapshot {
						if existCD.InhCount > 0 {
							if inhStorage[pcol.Name] != pcol.Storage {
								return errDatatypeMismatch(fmt.Sprintf("inherited column %q has a storage parameter conflict", pcol.Name))
							}
						} else {
							inhStorage[pcol.Name] = pcol.Storage
							if existCD.storage != 0 && existCD.storage != pcol.Storage {
								return errDatatypeMismatch(fmt.Sprintf("column %q has a storage parameter conflict", pcol.Name))
							}
						}
						existCD.storage, existCD.StorageName = pcol.Storage, ""
					}
					// A compression method the column is given, by a parent or
					// as declared, is the one every other must give.
					// pg: src/backend/commands/tablecmds.c:3343 (REL_18_7) — MergeChildAttribute
					// pg: src/backend/commands/tablecmds.c:3503 (REL_18_7) — MergeInheritedAttribute
					if comp := columnExplicitCompression(pcol); comp != "" {
						if existCD.Compression == "" {
							existCD.Compression = comp
						} else if existCD.Compression != comp {
							return errDatatypeMismatch(fmt.Sprintf("column %q has a compression method conflict", pcol.Name))
						}
					}
					// Every parent's column is generated, of one kind, or none is.
					// pg: src/backend/commands/tablecmds.c:3515 (REL_18_7) — MergeInheritedAttribute
					if existCD.InhCount > 0 && inhGenerated[pcol.Name] != pcol.Generated && !c.installingSnapshot {
						return errDatatypeMismatch(fmt.Sprintf("inherited column %q has a generation conflict", pcol.Name))
					}
					if existCD.InhCount == 0 {
						inhGenerated[pcol.Name], inhGenerationExpr[pcol.Name] = pcol.Generated, pcol.GenerationExpr
						inhGenerationFrom[pcol.Name] = generationSource(parent, pcol)
					}
					// Merge NOT NULL from parent (skip NO INHERIT NOT NULL constraints).
					if pcol.NotNull && !c.isNotNullNoInherit(parent, pcol.AttNum) {
						existCD.NotNull = true
						existCD.NotNullInhCount++
						if existCD.InheritedNNName == "" {
							existCD.InheritedNNName = c.notNullConstraintName(parent, pcol.AttNum)
						}
					}
					// Merge default from parent if child has no default. Two
					// parents' defaults that differ conflict, unless the child
					// gives its own; that is checked below.
					// pg: src/backend/commands/tablecmds.c:2912 (REL_18_7) — MergeAttributes
					if existCD.Default == "" && parentDefault != "" {
						existCD.Default = parentDefault
					}
					if inh := inhDefault[pcol.Name]; inh == "" {
						inhDefault[pcol.Name] = parentDefault
					} else if parentDefault != "" && parentDefault != inh {
						if conflictDefaults == nil {
							conflictDefaults = make(map[string]bool)
						}
						conflictDefaults[pcol.Name] = true
					}
					// Partitions inherit identity from parent, from 17.
					// pg: src/backend/commands/tablecmds.c — MergeAttributes (identity merge)
					if isPartition && pcol.Identity != 0 && c.release.partitionedIdentity {
						existCD.Identity = pcol.Identity
					}
					existCD.InhCount++
				} else {
					// New inherited column — not locally defined.
					inheritNN := pcol.NotNull && !c.isNotNullNoInherit(parent, pcol.AttNum)
					var nnInh int16
					var inheritedNNName string
					if inheritNN {
						nnInh = 1
						inheritedNNName = c.notNullConstraintName(parent, pcol.AttNum)
					}
					newCD := ColumnDef{
						Name:            pcol.Name,
						Type:            c.typeNameForOID(pcol.TypeOID, pcol.TypeMod),
						NotNull:         inheritNN,
						InheritedNNName: inheritedNNName,
						NotNullLocal:    false,
						NotNullInhCount: nnInh,
						Default:         parentDefault,
						IsLocal:         false,
						InhCount:        1,
						// pg: src/backend/commands/tablecmds.c — MergeAttributes
						// copies attgenerated with the expression.
						Generated:        pcol.Generated,
						GenerationExpr:   pcol.GenerationExpr,
						CollationSchema:  columnCollationSchema(c, pcol),
						CollationName:    pcol.CollationName,
						UserCollationOID: pcol.UserCollationOID,
						// pg: src/backend/commands/tablecmds.c:2807 (REL_18_7) — MergeAttributes
						Compression: columnExplicitCompression(pcol),
						// The parent's storage too.
						// pg: src/backend/commands/tablecmds.c — MergeAttributes (def->storage = attribute->attstorage)
						storage: pcol.Storage,
					}
					inhCollation[pcol.Name] = pcol.Collation
					inhStorage[pcol.Name] = pcol.Storage
					// Partitions inherit identity from 17; regular inheritance
					// does not.
					// pg: src/backend/commands/tablecmds.c:2727 (REL_17_12) — MergeAttributes
					if isPartition && c.release.partitionedIdentity {
						newCD.Identity = pcol.Identity
					}
					inhDefault[pcol.Name] = parentDefault
					inhGenerated[pcol.Name], inhGenerationExpr[pcol.Name] = pcol.Generated, pcol.GenerationExpr
					inhGenerationFrom[pcol.Name] = generationSource(parent, pcol)
					newCD.generationFrom = inhGenerationFrom[pcol.Name]
					childColMap[pcol.Name] = len(colDefs)
					colDefs = append(colDefs, newCD)
				}
			}

			// Copy CHECK constraints from parent (skip NO INHERIT constraints).
			// pg: src/backend/commands/tablecmds.c — MergeAttributes (constraint copy)
			for _, con := range c.consByRel[parent.OID] {
				if con.Type == ConstraintCheck && !con.ConNoInherit {
					// A whole-row reference does not map onto the child's
					// row type, which has no OID yet.
					// pg: src/backend/commands/tablecmds.c — MergeAttributes (map_variable_attnos, found_whole_row)
					if hasWholeRowVar(con.CheckAnalyzed) && !c.installingSnapshot {
						return errWholeRowConstraint(con.Name, parent.Name)
					}
					// pg: src/backend/commands/tablecmds.c — MergeCheckConstraint
					// copies the parent's enforceability.
					constraintDefs = append(constraintDefs, ConstraintDef{
						Name:        con.Name,
						Type:        ConstraintCheck,
						CheckExpr:   con.CheckExpr,
						Inherited:   true,
						NotEnforced: con.NotEnforced,
					})
				}
			}

			// The inheritance entry is recorded only once the relation is
			// registered, so a later error leaves no row for a child that
			// does not exist.
		}
	}

	// A partition's column list names only its parent's columns.
	// pg: src/backend/commands/tablecmds.c:3129 (REL_18_7) — MergeAttributes
	if isPartition {
		for _, cd := range colDefs {
			if cd.IsLocal && cd.InhCount == 0 {
				return errUndefinedColumn(cd.Name)
			}
		}
	}

	// Inherited columns come first, in the order the parents give them, and
	// a declared column that merges with one takes its place.
	// pg: src/backend/commands/tablecmds.c — MergeAttributes
	if len(parentOIDs) > 0 {
		var inherited, local []ColumnDef
		for _, cd := range colDefs {
			if cd.InhCount > 0 {
				inherited = append(inherited, cd)
			} else {
				local = append(local, cd)
			}
		}
		position := make(map[string]int)
		for _, oid := range parentOIDs {
			for _, pcol := range c.relationOrSystem(oid).Columns {
				if _, seen := position[pcol.Name]; !seen {
					position[pcol.Name] = len(position)
				}
			}
		}
		slices.SortStableFunc(inherited, func(a, b ColumnDef) int { return position[a.Name] - position[b.Name] })
		colDefs = append(inherited, local...)
		for i, cd := range colDefs {
			childColMap[cd.Name] = i
		}
	}

	// A column the statement declares and a parent gives too is generated as
	// the parent's is. A partition's column options were merged above. A
	// synced snapshot keeps the columns as the server holds them: ALTER TABLE
	// ADD COLUMN leaves a child's own column as it was, and a release before
	// PostgreSQL 16 let a child's column be generated alone.
	// pg: src/backend/commands/tablecmds.c:3359 (REL_18_7) — MergeChildAttribute
	if !isPartition && !c.installingSnapshot {
		for i := range colDefs {
			cd := &colDefs[i]
			if !cd.IsLocal || cd.InhCount == 0 {
				continue
			}
			if cd.likeExpr && inhGenerated[cd.Name] != 0 {
				if err := c.mergeLikeExprIntoGenerated(cd, schema, relName, inhGenerated[cd.Name], inhGenerationExpr[cd.Name], inhGenerationFrom[cd.Name]); err != nil {
					return err
				}
				continue
			}
			plainDefault := ownDefault[cd.Name] && cd.Generated == 0
			if err := c.mergeChildGeneration(cd, inhGenerated[cd.Name], inhGenerationExpr[cd.Name], inhGenerationFrom[cd.Name], plainDefault); err != nil {
				return err
			}
		}
	}

	// Validate no conflicting defaults from multiple parents: a child column
	// that gives its own default or generation expression resolves it.
	// pg: src/backend/commands/tablecmds.c:3142 (REL_18_7) — MergeAttributes
	for name := range conflictDefaults {
		idx := childColMap[name]
		cd := colDefs[idx]
		if cd.IsLocal && (ownDefault[name] || c.installingSnapshot) {
			continue // child overrides, OK
		}
		if cd.Generated != 0 {
			return &Error{Code: CodeInvalidColumnDefinition,
				Message: fmt.Sprintf("column %q inherits conflicting generation expressions", name)}
		}
		return &Error{Code: CodeInvalidColumnDefinition,
			Message: fmt.Sprintf("column %q inherits conflicting default values", name)}
	}

	// For partitions, validate user-specified column options against inherited columns.
	// pg: src/backend/commands/tablecmds.c — MergeAttributes (saved_columns validation, line 2927-3000)
	if isPartition {
		for i := range colDefs {
			cd := &colDefs[i]
			if !cd.IsLocal {
				continue // only check user-specified columns
			}
			// Inherited column must exist (already merged during the loop above).
			// Check generated/default/identity conflicts.
			if cd.Generated != 0 {
				// Parent column is generated — partition column cannot specify default or identity.
				if cd.Default != "" && cd.Generated == 0 {
					return &Error{Code: CodeInvalidColumnDefinition,
						Message: fmt.Sprintf("column %q inherits from generated column but specifies default", cd.Name)}
				}
				if cd.Identity != 0 {
					return &Error{Code: CodeInvalidColumnDefinition,
						Message: fmt.Sprintf("column %q inherits from generated column but specifies identity", cd.Name)}
				}
			}
		}
	}

	// Merge the not-null constraints the statement writes into the columns,
	// as AddRelationNotNullConstraints does once the relation exists; its
	// refusals wait for that point below.
	var notNullErr error
	var notNullOrder []int
	if notNulls != nil {
		notNullOrder, notNullErr = mergeNotNullSpecs(notNulls, colDefs, childColMap, relName)
	}

	// Expand SERIAL columns (not applicable to composite types).
	type serialInfo struct {
		colIdx     int
		seqName    string
		typeOID    uint32
		isIdentity bool
	}
	var serials []serialInfo
	if relkind != 'c' {
		for i := range colDefs {
			cd := &colDefs[i]
			if cd.IsSerial != 0 {
				seqTypeOID, colTypeName := serialType(cd.IsSerial)
				// Parse analysis names the sequence before any of the
				// statement's is created, so two serials whose names
				// truncate alike collide below.
				// pg: src/backend/parser/parse_utilcmd.c — generateSerialExtraStmts
				seqName := c.chooseRelationName(schema, relName, cd.Name, "seq")
				cd.Type = TypeName{Name: colTypeName, TypeMod: -1}
				cd.NotNull = true
				seqRef := quoteIdentifier(seqName)
				if !slices.Contains(c.searchPathWithCatalog(), schema.OID) {
					seqRef = quoteIdentifier(schema.Name) + "." + seqRef
				}
				cd.Default = fmt.Sprintf("nextval('%s'::regclass)", strings.ReplaceAll(seqRef, "'", "''"))
				serials = append(serials, serialInfo{colIdx: i, seqName: seqName, typeOID: seqTypeOID})
			}
		}
	}

	// Expand identity columns as implicit sequences (like SERIAL).
	if relkind != 'c' {
		for i := range colDefs {
			cd := &colDefs[i]
			if cd.Identity == 'a' || cd.Identity == 'd' {
				seqName := fmt.Sprintf("%s_%s_seq", relName, cd.Name)
				colTypeOID, _, err := c.ResolveType(cd.Type)
				if err != nil {
					return err
				}
				seqTypeOID, err := identitySequenceTypeOID(colTypeOID)
				if err != nil {
					return err
				}
				// A sequence LIKE copies takes its source's options but not
				// its type, which generateSerialExtraStmts is given none of:
				// it is bigint, DefineSequence's default.
				// pg: src/backend/parser/parse_utilcmd.c:1229 (REL_18_7) — transformTableLikeClause (sequence_options, InvalidOid)
				if src := cd.likeIdentitySequence; src != nil {
					seqTypeOID = INT8OID
					cd.IdentityOptions = likeSequenceOptions(src)
				}
				serials = append(serials, serialInfo{colIdx: i, seqName: seqName, typeOID: seqTypeOID, isIdentity: true})
			}
		}
	}

	// Resolve column types and check for duplicates.
	colByName := make(map[string]int, len(colDefs))
	columns := make([]*Column, len(colDefs))
	colUserCollOIDs := make([]uint32, len(colDefs))

	for i, cd := range colDefs {
		if _, dup := colByName[cd.Name]; dup {
			return errDuplicateColumn(cd.Name)
		}
		colByName[cd.Name] = i

		// pg: src/backend/commands/tablecmds.c — BuildDescForRelation (typenameTypeIdAndMod)
		typeOID, typmod, err := c.ResolveType(cd.Type)
		if err != nil {
			return err
		}
		if err := c.checkTypeDefined(typeOID); err != nil {
			return err
		}

		typ := c.typeByOID[typeOID]
		collSchema := cd.CollationSchema
		colUserCollOIDs[i] = cd.UserCollationOID
		if cd.CollClause != nil {
			_, collOID, cerr := c.resolveColumnCollation(cd.CollClause.Collname, typeOID)
			if cerr != nil {
				return cerr
			}
			colUserCollOIDs[i] = collOID
			collSchema = c.resolvedCollationSchema(cd.CollClause.Collname, cd.CollationName, collOID)
		}
		stor, err := c.resolveColumnStorage(typ, cd.StorageName)
		if err != nil {
			return err
		}
		// A parent's or LIKE's storage, unless the column writes its own.
		// pg: src/backend/commands/tablecmds.c — BuildDescForRelation (storage, storage_name)
		if cd.StorageName == "" && cd.storage != 0 {
			stor = cd.storage
		}
		comp, err := c.resolveColumnCompression(typ, cd.Compression)
		if err != nil {
			return err
		}
		// pg: src/backend/catalog/heap.c — InsertPgAttributeTuples
		// attcollation uses the explicit COLLATE OID when specified, else the type's collation.
		coll := c.effectiveColumnCollation(typeOID, cd.CollationName, colUserCollOIDs[i])
		// A partition's columns are all its parent's, none its own.
		// pg: src/backend/commands/tablecmds.c:3051 (REL_18_7) — MergeAttributes
		columns[i] = &Column{
			AttNum:           int16(i + 1),
			Name:             cd.Name,
			TypeOID:          typeOID,
			TypeMod:          typmod,
			NotNull:          cd.NotNull,
			Len:              typ.Len,
			ByVal:            typ.ByVal,
			Align:            typ.Align,
			Storage:          stor,
			Compression:      comp,
			Collation:        coll,
			IsLocal:          cd.IsLocal && !isPartition,
			InhCount:         cd.InhCount,
			CollationSchema:  collSchema,
			CollationName:    cd.CollationName,
			UserCollationOID: colUserCollOIDs[i],
			ForeignOptions:   slices.Clone(cd.ForeignOptions),
		}
		// An inherited column is its parent's, made from the type's OID,
		// which writes no array bounds, even where the statement declares it
		// too: MergeAttributes keeps the inherited definition.
		// pg: src/backend/commands/tablecmds.c — MergeAttributes, BuildDescForRelation
		if cd.InhCount == 0 {
			columns[i].Ndims = cd.Ndims
		}
	}

	// DefineRelation picks the access method after MergeAttributes and
	// BuildDescForRelation, and before heap_create_with_catalog finds the
	// name taken: CREATE TABLE a() USING a on a table a is 42704.
	// pg: src/backend/commands/tablecmds.c:992 (REL_17_12) — DefineRelation
	// pg: src/backend/commands/tablecmds.c:993 (REL_16_16) — DefineRelation
	if stmt.AccessMethod != "" && relkind == 'p' && !c.release.partitionedAccessMethod {
		return &Error{Code: CodeFeatureNotSupported, Message: "specifying a table access method is not supported on a partitioned table"}
	}
	tableAccessMethod := stmt.AccessMethod
	if tableAccessMethod == "" && isPartition && len(parentOIDs) > 0 {
		if parent := c.relationByOID[parentOIDs[0]]; parent != nil && parent.AccessMethod != "" {
			tableAccessMethod = parent.AccessMethod
		}
	}
	if tableAccessMethod == "" && (relkind == 'r' || relkind == 'm') {
		tableAccessMethod = c.defaultTableAccessMethod
	}
	if err := c.checkTableAccessMethod(tableAccessMethod); err != nil {
		return err
	}

	// heap_create_with_catalog checks each column's name and type before it
	// finds the name taken; a virtual generated column's type is checked
	// further.
	// pg: src/backend/catalog/heap.c:1479 (REL_18_7) — heap_create_with_catalog
	if err := c.checkAttributeNamesTypes(columns, relkind, func(i int) bool {
		return colDefs[i].Generated == 'v' && !c.installingSnapshot
	}); err != nil {
		return err
	}

	// PostgreSQL keeps indexes and sequences in the relation namespace, so a
	// name one holds is not free. heap_create_with_catalog finds the name
	// taken only after everything above: CREATE TABLE a(a a) on an index a is
	// 42704 for the type, CREATE TABLE a(a a, a a) on a table a is 42701 for
	// the duplicate column, PARTITION OF an index is 42809, and TABLESPACE a,
	// WITH (a) and USING a fail their lookups first.
	// pg: src/backend/commands/tablecmds.c:1011 (REL_17_12) — DefineRelation
	if !stmt.IfNotExists {
		if _, ok := relationNamespaceKind(schema, relName); ok {
			return errDuplicateTable(relName)
		}
	}
	// A type of the same name conflicts with the table's row type (42710),
	// even with IF NOT EXISTS, unless it is an array type its element made,
	// which moves out of the way, or a shell, which the row type fills.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (moveArrayTypeName)
	shell, err := c.claimTypeName(schema.OID, relName)
	if err != nil {
		return err
	}
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (heap_create)
	if err := c.checkRelationCreatable(schema, relName); err != nil {
		return err
	}
	if err := c.checkShellOwner(shell); err != nil {
		return err
	}

	// Constraint indexes and cloned partition indexes may take a tablespace;
	// refuse one the catalog cannot place before any implicit sequence is made.
	for _, def := range constraintDefs {
		if (def.Type != ConstraintPK && def.Type != ConstraintUnique && def.Type != ConstraintExclude) || def.IndexName != "" {
			continue
		}
		idxSpace := def.IndexSpace
		if idxSpace == "" && rv.Relpersistence != 't' {
			idxSpace = c.effectiveTablespace("")
		}
		if stmt.Partspec != nil && idxSpace == "pg_default" {
			return &Error{Code: CodeFeatureNotSupported,
				Message: "cannot specify default tablespace for partitioned relations"}
		}
		if idxSpace != "" {
			if err := c.checkRelationTablespace(idxSpace); err != nil {
				return err
			}
		}
	}
	if isPartition && len(parentOIDs) > 0 && rv.Relpersistence != 't' {
		for _, idx := range c.indexesByRel[parentOIDs[0]] {
			if idx.Tablespace == "" {
				partIdxSpace := c.effectiveTablespace("")
				if stmt.Partspec != nil && partIdxSpace == "pg_default" {
					return &Error{Code: CodeFeatureNotSupported,
						Message: "cannot specify default tablespace for partitioned relations"}
				}
				if err := c.checkRelationTablespace(partIdxSpace); err != nil {
					return err
				}
			}
		}
	}
	if rv.Relpersistence != 't' {
		for _, ls := range likeSources {
			if ls.opts&tableLikeIndexes == 0 {
				continue
			}
			for _, idx := range c.indexesByRel[ls.rel.OID] {
				if idx.Tablespace == "" {
					likeIdxSpace := c.effectiveTablespace("")
					if stmt.Partspec != nil && likeIdxSpace == "pg_default" {
						return &Error{Code: CodeFeatureNotSupported,
							Message: "cannot specify default tablespace for partitioned relations"}
					}
					if err := c.checkRelationTablespace(likeIdxSpace); err != nil {
						return err
					}
				}
			}
		}
	}

	// Check the column count limit before creating implicit sequences.
	// pg: src/backend/commands/tablecmds.c — DefineRelation
	if len(columns) > MaxHeapAttributeNumber {
		return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("tables can have at most %d columns", MaxHeapAttributeNumber)}
	}

	// Validate partition key specification before creating implicit sequences
	// or registering the relation.
	// pg: src/backend/commands/tablecmds.c — DefineRelation (StorePartitionKey)
	var partInfo *PartitionInfo
	var keyExprs []nodes.Node
	// keyExprElems are the expression keys' elements, and keyExprPositions
	// their positions in the key, from 1.
	var keyExprElems []*nodes.PartitionElem
	var keyExprPositions []int
	if stmt.Partspec != nil {
		ps := stmt.Partspec
		strategy := byte(0)
		if len(ps.Strategy) > 0 {
			strategy = ps.Strategy[0] // 'l', 'r', 'h'
		}
		// LIST partitioning supports only a single column.
		// pg: src/backend/parser/parse_utilcmd.c — transformPartitionSpec
		if strategy == 'l' && ps.PartParams != nil && len(ps.PartParams.Items) > 1 {
			return &Error{Code: CodeInvalidObjectDefinition,
				Message: "cannot use \"list\" partition strategy with more than one column"}
		}

		// Check PARTITION_MAX_KEYS limit.
		// pg: src/backend/commands/tablecmds.c:1248 (REL_18_7) — DefineRelation
		if ps.PartParams != nil && len(ps.PartParams.Items) > PARTITION_MAX_KEYS {
			return &Error{Code: CodeTooManyColumns,
				Message: fmt.Sprintf("cannot partition using more than %d columns", PARTITION_MAX_KEYS)}
		}

		var keyAttNums []int16
		var keyCollations []uint32
		if ps.PartParams != nil {
			for _, p := range ps.PartParams.Items {
				pe, ok := p.(*nodes.PartitionElem)
				if !ok {
					continue
				}
				keyCollations = append(keyCollations, partitionKeyCollation(pe.Collation))
				if pe.Name == "" {
					if pe.Expr == nil {
						return &Error{Code: CodeSyntaxError,
							Message: "syntax error at or near \")\""}
					}
					// A parenthesized column, (a), is a column key. The catalog
					// records no key collation, so (a COLLATE c) stays an
					// expression.
					// pg: src/backend/commands/tablecmds.c:20676 (REL_18_7) — ComputePartitionAttrs
					if ref, ok := pe.Expr.(*nodes.ColumnRef); ok && ref.Fields != nil && len(ref.Fields.Items) == 1 {
						if name, ok := ref.Fields.Items[0].(*nodes.String); ok {
							if idx, exists := colByName[name.Str]; exists {
								if err := checkPartitionKeyColumn(colDefs[idx]); err != nil {
									return err
								}
								if err := c.checkPartitionKeyType(pe, columns[idx].TypeOID, strategy); err != nil {
									return err
								}
								keyAttNums = append(keyAttNums, int16(idx+1))
								continue
							}
						}
					}
					// Expression partition key — store attnum=0 (PG convention).
					keyAttNums = append(keyAttNums, 0)
					keyExprs = append(keyExprs, pe.Expr)
					keyExprElems = append(keyExprElems, pe)
					keyExprPositions = append(keyExprPositions, len(keyAttNums))
					continue
				}
				// pg: src/backend/commands/tablecmds.c:20569 (REL_18_7) — ComputePartitionAttrs
				if isSystemColumnName(pe.Name) {
					return errInvalidObjectDefinition(fmt.Sprintf("cannot use system column %q in partition key", pe.Name))
				}
				idx, exists := colByName[pe.Name]
				if !exists {
					return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q named in partition key does not exist", pe.Name)}
				}
				if err := checkPartitionKeyColumn(colDefs[idx]); err != nil {
					return err
				}
				if err := c.checkPartitionKeyType(pe, columns[idx].TypeOID, strategy); err != nil {
					return err
				}
				keyAttNums = append(keyAttNums, int16(idx+1))
			}
		}
		partInfo = &PartitionInfo{
			Strategy:      strategy,
			KeyAttNums:    keyAttNums,
			NKeyAttrs:     int16(len(keyAttNums)),
			keyCollations: keyCollations,
		}
	}

	// Create implicit sequences for SERIAL and identity columns.
	var createdSeqs []*Sequence
	cleanupCreatedSeqs := func() {
		for _, s := range createdSeqs {
			if c.sequenceByOID[s.OID] != nil {
				c.removeSequence(s.Schema, s)
			}
		}
	}
	for _, si := range serials {
		if si.isIdentity {
			cd := &colDefs[si.colIdx]
			seq, seqRV, explicitName, err := c.createIdentitySequence(schema, relName, cd.Name, "", si.typeOID, cd.IdentityOptions, rv.Relpersistence)
			if err != nil {
				cleanupCreatedSeqs()
				return err
			}
			cd.IdentitySequence = seqRV
			cd.Default = identitySequenceDefault(schema, seq.Schema, seq.Name, explicitName)
			createdSeqs = append(createdSeqs, seq)
			continue
		}
		if _, exists := schema.Sequences[si.seqName]; exists {
			cleanupCreatedSeqs()
			return errDuplicateTable(si.seqName)
		}
		seq := c.createSequenceInternal(schema, si.seqName, si.typeOID)
		createdSeqs = append(createdSeqs, seq)
	}
	// The sequences are created before the table, so one whose name
	// truncates to the table's takes the name from it.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog
	if _, held := relationNamespaceKind(schema, relName); held {
		cleanupCreatedSeqs()
		return errDuplicateTable(relName)
	}

	// Allocate OIDs.
	relOID := c.oidGen.Next()
	rowTypeOID := c.newTypeOID(shell)
	arrayOID := c.oidGen.Next()

	storedTablespace := normalizeTablespace(effectiveTablespace)
	if relkind != 'r' && relkind != 'p' && relkind != 'm' {
		storedTablespace = ""
	}
	rel := &Relation{
		OID:           relOID,
		Name:          relName,
		Schema:        schema,
		RelKind:       relkind,
		Columns:       columns,
		colByName:     colByName,
		RowTypeOID:    rowTypeOID,
		ArrayOID:      arrayOID,
		InhParents:    parentOIDs,
		InhCount:      len(parentOIDs),
		OfTypeOID:     ofTypeOID,
		Tablespace:    storedTablespace,
		AccessMethod:  tableAccessMethod,
		OwnerName:     c.currentOwner(),
		OwnerExplicit: !c.installingSnapshot && c.currentUser != "",
	}

	// Parse persistence from RangeVar.
	// pg: src/backend/commands/tablecmds.c — DefineRelation (relpersistence)
	if rv.Relpersistence != 0 {
		rel.Persistence = rv.Relpersistence
	} else {
		rel.Persistence = 'p' // default: permanent
	}
	if relkind == 'r' {
		// WITH (oids = false) stores nothing; checkRelationPlacement
		// refused oids = true.
		opts, _ := withoutOids(stmt.Options)
		rel.Options = setRelOptions(nil, opts, false, columnsNeedToastTable(columns))
	}

	switch stmt.OnCommit {
	case nodes.ONCOMMIT_PRESERVE_ROWS:
		rel.OnCommit = 'p'
	case nodes.ONCOMMIT_DELETE_ROWS:
		rel.OnCommit = 'd'
	case nodes.ONCOMMIT_DROP:
		rel.OnCommit = 'D'
	}

	// Store column defaults, generated expressions, and identity.
	for i, cd := range colDefs {
		if cd.Default != "" || cd.RawDefault != nil {
			columns[i].HasDefault = true
			columns[i].Default = cd.Default
		}
		if cd.Generated != 0 {
			columns[i].Generated = cd.Generated
			columns[i].HasDefault = true
			columns[i].Default = cd.GenerationExpr
			columns[i].GenerationExpr = cd.GenerationExpr
		}
		if cd.Identity == 'a' || cd.Identity == 'd' {
			columns[i].Identity = cd.Identity
			columns[i].NotNull = true // identity implies NOT NULL
		}
	}

	// Register relation.
	schema.Relations[relName] = rel
	c.relationByOID[relOID] = rel
	for i, collOID := range colUserCollOIDs {
		if collOID != 0 {
			c.recordDependency('r', relOID, int32(columns[i].AttNum), 'L', collOID, 0, DepNormal)
		}
	}
	if tableAccessMethod != "" {
		if am := c.accessMethodByName[tableAccessMethod]; am != nil {
			c.recordDependency('r', relOID, 0, 'm', am.OID, 0, DepNormal)
		}
	}
	// A typed table depends on its type, as ALTER TABLE ... OF records.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (reloftypeid)
	if ofTypeOID != 0 {
		c.recordDependency('r', relOID, 0, 't', ofTypeOID, 0, DepNormal)
	}

	// Record inheritance entries and dependencies now that the child exists.
	if len(parentOIDs) > 0 {
		for i, parentOID := range parentOIDs {
			c.inhEntries = append(c.inhEntries, InhEntry{
				InhRelID:  relOID,
				InhParent: parentOID,
				InhSeqNo:  int32(i + 1),
			})
		}
		// For PARTITION OF, use DepAuto (auto-dropped with parent).
		// For regular INHERITS, use DepNormal (requires CASCADE).
		depType := DepNormal
		if stmt.Partbound != nil {
			depType = DepAuto
		}
		for _, parentOID := range parentOIDs {
			// A system catalog is pinned: nothing records a dependency on it.
			// pg: src/backend/catalog/pg_depend.c — recordMultipleDependencies (isObjectPinned)
			if c.relationByOID[parentOID] == nil {
				continue
			}
			c.recordDependency('r', relOID, 0, 'r', parentOID, 0, depType)
			c.recordInheritedDefaultDeps(rel, c.relationByOID[parentOID])
		}
	}
	rel.PartitionInfo = partInfo
	rollbackRelation := func() {
		if shell != nil {
			// The row type fills the shell under its OID; the statement's
			// rollback leaves the shell as it was.
			rel.RowTypeOID = 0
			c.typeByOID[shell.OID] = shell
			c.typeByName[typeKey{ns: schema.OID, name: relName}] = shell
		}
		c.removeRelation(schema, relName, rel)
		cleanupCreatedSeqs()
	}
	// A key expression is analyzed under EXPR_KIND_PARTITION_EXPRESSION. One
	// of an installed snapshot the analyzer cannot read keeps no text, and the
	// PARTITION BY it would print is left out; one naming what a snapshot may
	// not hold keeps its text, of no type the catalog knows.
	// pg: src/backend/parser/parse_utilcmd.c — transformPartitionSpec
	var keyAnalyzed []AnalyzedExpr
	for _, expr := range keyExprs {
		analyzed, err := c.analyzeUtilityExpr(expr, clausePartitionKey, rel, true)
		if err != nil && c.unknownOnSnapshot(err) {
			read, err := c.writtenReads(expr, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.analyzeUtilityExpr(n, clausePartitionKey, rel, true)
			})
			for _, v := range writtenVars(read) {
				if err == nil {
					err = c.checkPartitionKeyExpr(rel, v)
				}
			}
			if err != nil {
				rollbackRelation()
				return err
			}
			partInfo.KeyExprs = append(partInfo.KeyExprs, c.writtenText(expr))
			partInfo.keyExprTypes = append(partInfo.keyExprTypes, 0)
			continue
		}
		if err != nil {
			if !c.installingSnapshot {
				rollbackRelation()
				return err
			}
			partInfo.KeyExprs, partInfo.keyExprTypes, partInfo.keyTypeRefs = nil, nil, nil
			keyAnalyzed = nil
			break
		}
		if err := c.checkPartitionKeyExpr(rel, analyzed); err != nil {
			rollbackRelation()
			return err
		}
		keyAnalyzed = append(keyAnalyzed, analyzed)
		partInfo.KeyExprs = append(partInfo.KeyExprs, c.DeparseExpr(analyzed, []*RangeTableEntry{c.buildRelationRTE(rel)}, true))
		partInfo.keyExprTypes = append(partInfo.keyExprTypes, analyzed.exprType())
		if partInfo.keyTypeRefs == nil {
			partInfo.keyTypeRefs = map[uint32]bool{}
		}
		exprTypeRefs(analyzed, partInfo.keyTypeRefs)
	}
	// An expression key's type must be one a column could have, and take its
	// collation and operator class.
	// pg: src/backend/commands/tablecmds.c:20598 (REL_18_7) — ComputePartitionAttrs
	for i, pe := range keyExprElems {
		analyzed, err := c.analyzeUtilityExpr(pe.Expr, clausePartitionKey, rel, true)
		if err != nil {
			continue
		}
		if err := c.checkPartitionKeyExprType(pe, analyzed, keyExprPositions[i], partInfo.Strategy); err != nil {
			rollbackRelation()
			return err
		}
	}
	// pg: src/backend/catalog/heap.c — StorePartitionKey (recordDependencyOnSingleRelExpr)
	for _, e := range keyAnalyzed {
		if err := c.checkExprReferences(e); err != nil {
			rollbackRelation()
			return err
		}
	}

	// Store partition bound (PARTITION OF ... FOR VALUES clause), which the
	// parent's partition key reads and its other partitions must leave room
	// for.
	// pg: src/backend/commands/tablecmds.c — DefineRelation (StorePartitionBound)
	if stmt.Partbound != nil && len(parentOIDs) > 0 {
		parent := c.relationByOID[parentOIDs[0]]
		if parent != nil && parent.RelKind != 'p' && !c.installingSnapshot {
			rollbackRelation()
			return errInvalidObjectDefinition(fmt.Sprintf("%q is not partitioned", parent.Name))
		}
		if bs, ok := stmt.Partbound.(*nodes.PartitionBoundSpec); ok {
			bound, err := c.newPartitionBound(parent, bs)
			if err != nil {
				rollbackRelation()
				return err
			}
			rel.PartitionBound = bound
		}
		rel.PartitionOf = parentOIDs[0]
		if parent != nil {
			if err := c.checkNewPartitionBound(relName, parent, rel.OID, rel.PartitionBound); err != nil {
				rollbackRelation()
				return err
			}
		}
	}

	// Register composite row type.
	rowType := &BuiltinType{
		OID:       rowTypeOID,
		TypeName:  relName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'c',
		Category:  'C',
		IsDefined: true,
		Delim:     ',',
		RelID:     relOID,
		Array:     arrayOID,
		Align:     'd',
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[rowTypeOID] = rowType
	c.typeByName[typeKey{ns: schema.OID, name: relName}] = rowType

	// Register array type.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (makeArrayTypeName)
	arrayName, err := c.newArrayTypeName(relName, schema.OID, createdTypeName(relName, shell)...)
	if err != nil {
		rollbackRelation()
		return err
	}
	arrayType := &BuiltinType{
		OID:       arrayOID,
		TypeName:  arrayName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      rowTypeOID,
		Align:     'd',
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[arrayOID] = arrayType
	c.typeByName[typeKey{ns: schema.OID, name: arrayType.TypeName}] = arrayType

	// Record column type dependencies for composite types.
	// When a composite type column references another composite type, we need
	// a dep edge so the referenced type is created first during migration.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (type dependencies)
	if relkind == 'c' {
		for _, col := range columns {
			// Skip built-in types (OID < FirstNormalObjectId).
			if col.TypeOID >= FirstNormalObjectId {
				// Record: this relation depends on the type.
				c.recordDependency('r', relOID, int32(col.AttNum), 't', col.TypeOID, 0, DepNormal)
			}
		}
	}

	// Process constraints (composite types have no constraints).
	if relkind != 'c' {
		if notNullErr != nil {
			rollbackRelation()
			return notNullErr
		}
		// transformIndexConstraint finds every key and INCLUDE column of a
		// CREATE TABLE constraint before DefineIndex checks the index's
		// tablespace and storage parameters; only ALTER TABLE leaves the
		// columns to DefineIndex.
		// pg: src/backend/parser/parse_utilcmd.c:2530 (REL_17_12) — transformIndexConstraint
		for _, cd := range constraintDefs {
			if cd.IndexName != "" {
				continue
			}
			var names []string
			switch cd.Type {
			case ConstraintPK, ConstraintUnique:
				if cd.WithoutOverlaps {
					// The key's columns, then what it asks of WITHOUT
					// OVERLAPS, then its INCLUDE columns.
					// pg: src/backend/parser/parse_utilcmd.c:2777 (REL_18_7) — transformIndexConstraint
					if _, err := resolveKeyColumnNames(rel, cd.Columns); err != nil {
						rollbackRelation()
						return err
					}
					if err := c.checkWithoutOverlapsKey(rel, cd); err != nil {
						rollbackRelation()
						return err
					}
					names = cd.IncludeColumns
					break
				}
				names = append(slices.Clone(cd.Columns), cd.IncludeColumns...)
			case ConstraintExclude:
				names = cd.IncludeColumns
			}
			if _, err := resolveKeyColumnNames(rel, names); err != nil {
				rollbackRelation()
				return err
			}
		}

		c.deferImplicitNotNull = true
		// A partition takes its parent's indexes, row triggers and foreign
		// keys before the statement's own constraints: a primary key it
		// declares as well as its parent's is a second one.
		// pg: src/backend/commands/tablecmds.c:1273 (REL_18_7) — DefineRelation
		if parent := c.relationByOID[rel.PartitionOf]; parent != nil {
			if err := c.refuseForeignPartitionOf(parent, rel); err != nil {
				c.deferImplicitNotNull = false
				rollbackRelation()
				return err
			}
			if err := c.cloneIndexesToPartition(parent, rel, false); err != nil {
				c.deferImplicitNotNull = false
				rollbackRelation()
				return err
			}
			if err := c.cloneRowTriggersToPartition(parent, rel); err != nil {
				c.deferImplicitNotNull = false
				rollbackRelation()
				return err
			}
			if err := c.cloneForeignKeysToPartition(parent, rel); err != nil {
				c.deferImplicitNotNull = false
				rollbackRelation()
				return err
			}
		}
		// DefineRelation stores the CHECK constraints, then
		// AddRelationNotNullConstraints the not-null ones; the key, unique
		// and exclusion constraints follow as indexes, the primary key's
		// first, and the foreign keys last. Each takes its name in that
		// order.
		// pg: src/backend/commands/tablecmds.c:1357 (REL_18_7) — DefineRelation
		// pg: src/backend/parser/parse_utilcmd.c — transformIndexConstraints, transformFKConstraints
		ordered := createTableConstraintOrder(constraintDefs)
		addConstraints := func(defs []ConstraintDef) error {
			for _, cd := range defs {
				if err := c.addConstraint(schema, rel, cd); err != nil {
					c.deferImplicitNotNull = false
					rollbackRelation()
					return err
				}
			}
			return nil
		}
		checks := 0
		for checks < len(ordered) && ordered[checks].Type == ConstraintCheck {
			checks++
		}
		if err := addConstraints(ordered[:checks]); err != nil {
			return err
		}
		if err := c.addCreateTableNotNulls(schema, rel, columns, colDefs, notNullOrder); err != nil {
			c.deferImplicitNotNull = false
			rollbackRelation()
			return err
		}
		if err := addConstraints(ordered[checks:]); err != nil {
			return err
		}
		c.deferImplicitNotNull = false

		// A key a LIKE copies makes its columns not-null too.
		for i, col := range columns {
			if !col.NotNull || c.findNotNullConstraint(rel, col.AttNum) != nil {
				continue
			}
			isLocal := col.IsLocal
			var inhCount int16
			if i < len(colDefs) {
				isLocal = colDefs[i].NotNullLocal || colDefs[i].IsLocal
				inhCount = colDefs[i].NotNullInhCount
			}
			if err := c.ensureNotNullConstraintWithInh(schema, rel, col, "", isLocal, inhCount); err != nil {
				rollbackRelation()
				return err
			}
		}

		// Mark implicit sequences as column-owned in the catalog model so
		// diff/drop logic treats SERIAL and IDENTITY sequences as managed objects.
		// From 15 a serial's sequence takes the table's persistence; before,
		// it keeps the one createSequenceInternal gave it, temporary only in
		// the temporary schema. createIdentitySequence chose an identity
		// sequence's.
		for i, si := range serials {
			seq := createdSeqs[i]
			if !si.isIdentity && c.release.unloggedSequences {
				seq.Persistence = c.serialSequencePersistence(rel.Persistence)
			}
			if si.isIdentity {
				c.linkIdentitySequence(seq, rel, rel.Columns[si.colIdx].AttNum)
				continue
			}
			seq.OwnerRelOID = rel.OID
			seq.OwnerAttNum = rel.Columns[si.colIdx].AttNum
			c.recordDependency('s', seq.OID, 0, 'r', rel.OID, int32(rel.Columns[si.colIdx].AttNum), DepAuto)
			// A serial's default draws on the sequence, as a nextval default does.
			c.recordDependency('r', rel.OID, int32(rel.Columns[si.colIdx].AttNum), 's', seq.OID, 0, DepNormal)
		}
	}

	// Analyze column defaults and generated expressions using Tier 2 pipeline.
	// Coerce to column type to match PG's cookDefault behavior.
	//
	// pg: src/backend/commands/tablecmds.c — cookDefault / cookConstraint
	for i, cd := range colDefs {
		if cd.RawDefault != nil && columns[i].HasDefault {
			analyzed, err := c.AnalyzeColumnDefaultExpr(cd.RawDefault, rel)
			if err != nil {
				if c.unknownOnSnapshot(err) {
					read, err := c.writtenReads(cd.RawDefault, func(n nodes.Node) (AnalyzedExpr, error) {
						return c.AnalyzeColumnDefaultExpr(n, rel)
					})
					if err != nil {
						rollbackRelation()
						return err
					}
					c.recordWrittenColumnDeps(rel, columns[i].AttNum, read)
					columns[i].Default = cd.defaultText
					continue
				}
				rollbackRelation()
				return err
			}
			if analyzed == nil {
				continue
			}
			// pg: cookDefault uses COERCE_IMPLICIT_CAST ('i') as display format
			coerced, cerr := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), columns[i].TypeOID, 'a', 'i')
			if cerr != nil {
				rollbackRelation()
				return cerr
			}
			if coerced != nil {
				analyzed = coerced
			}
			if err := c.checkExprReferences(analyzed); err != nil {
				rollbackRelation()
				return err
			}
			columns[i].DefaultAnalyzed = analyzed
			c.recordDependencyOnSingleRelExprForObject('r', rel.OID, int32(columns[i].AttNum), analyzed, rel.OID,
				DepNormal, DepNormal)
			rte := c.buildRelationRTE(rel)
			columns[i].Default = c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, false)
		}
		if cd.RawGenExpr != nil && columns[i].Generated != 0 {
			if rawExprContainsSubLink(cd.RawGenExpr) {
				rollbackRelation()
				return &Error{Code: CodeFeatureNotSupported,
					Message: "cannot use subquery in column generation expression"}
			}
			// cookDefault's refusals of the expression stand, as ADD COLUMN's
			// do; a synced snapshot keeps a column whose expression the
			// analyzer cannot read.
			// pg: src/backend/catalog/heap.c:3717 (REL_18_7) — cookDefault
			analyzed, err := c.analyzeGenerationExpr(cd.RawGenExpr, rel)
			if err != nil && c.unknownOnSnapshot(err) && columns[i].Generated != 'v' {
				read, err := c.checkWrittenGenerationExpr(cd.RawGenExpr, rel)
				if err != nil {
					rollbackRelation()
					return err
				}
				c.recordGenerationDeps(rel, columns[i].AttNum, read...)
				columns[i].GenerationExpr = c.writtenText(cd.RawGenExpr)
				columns[i].Default = columns[i].GenerationExpr
			} else if err != nil && !c.installingSnapshot {
				rollbackRelation()
				return err
			}
			if err == nil && analyzed != nil {
				if !c.installingSnapshot {
					if err := c.checkGenerationExpr(rel, analyzed); err != nil {
						rollbackRelation()
						return err
					}
				}
				if columns[i].Generated == 'v' && !c.installingSnapshot {
					if err := c.checkVirtualGeneratedSecurity(analyzed); err != nil {
						rollbackRelation()
						return err
					}
				}
				coerced, cerr := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), columns[i].TypeOID, 'a', 'i')
				if cerr != nil && !c.installingSnapshot {
					rollbackRelation()
					return cerr
				}
				if cerr == nil && coerced != nil {
					analyzed = coerced
				}
				if err := c.checkExprReferences(analyzed); err != nil {
					rollbackRelation()
					return err
				}
				columns[i].DefaultAnalyzed = analyzed
				c.recordGenerationDeps(rel, columns[i].AttNum, analyzed)
				rte := c.buildRelationRTE(rel)
				genExpr := c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, false)
				columns[i].GenerationExpr = genExpr
				columns[i].Default = genExpr
			}
		} else if columns[i].Generated != 0 && columns[i].GenerationExpr != "" {
			c.recordCopiedGenerationDeps(rel, columns[i], cd.generationFrom)
		}
	}

	if err := c.checkLikePartitionIndexes(rel, likeSources); err != nil {
		rollbackRelation()
		return err
	}
	// A column's OPTIONS are set by an ALTER FOREIGN TABLE that runs once
	// the table, its indexes, its LIKE clauses and its foreign keys are
	// made, which only a foreign table takes.
	// pg: src/backend/parser/parse_utilcmd.c — transformCreateStmt, transformColumnDefinition (fdwoptions)
	// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForAlterRelation
	if relkind != 'f' && stmt.TableElts != nil && slices.ContainsFunc(stmt.TableElts.Items, func(n nodes.Node) bool {
		cd, ok := n.(*nodes.ColumnDef)
		return ok && cd.Fdwoptions != nil && len(cd.Fdwoptions.Items) > 0
	}) {
		rollbackRelation()
		return errWrongObjectType(relName, "a foreign table")
	}
	// Clone indexes and comments from LIKE sources.
	// pg: src/backend/commands/tablecmds.c — DefineRelation (like_defined indexes)
	for _, ls := range likeSources {
		// A foreign table takes no index.
		// pg: src/backend/parser/parse_utilcmd.c:1556 (REL_18_7) — expandTableLikeClause (RELKIND_FOREIGN_TABLE)
		if ls.opts&tableLikeIndexes != 0 && relkind != 'f' {
			c.cloneLikeIndexes(schema, ls.rel, rel)
		}
		if ls.opts&tableLikeComments != 0 {
			c.cloneLikeComments(ls.rel, rel, ls.opts)
		}
	}

	return nil
}

// checkRelationPlacement runs the checks DefineRelation makes between
// resolving the parents' names and MergeAttributes: a parent named twice, the
// tablespace, and the storage parameters. A name clash and a parent of the
// wrong kind are found only later, so CREATE TABLE a() TABLESPACE a and
// CREATE TABLE a() WITH (a) on a table a are 42704 and 22023, not 42P07, and
// PARTITION OF an index with TABLESPACE a is 42704, not 42809. It returns
// the tablespace the relation lands in: the TABLESPACE clause, else a
// partition parent's, else GetDefaultTablespace ("" for a temporary
// relation, else the session's effective default_tablespace).
func (c *Catalog) checkRelationPlacement(stmt *nodes.CreateStmt, relkind byte, isPartition bool) (string, error) {
	// pg: src/backend/commands/tablecmds.c:808 (REL_17_12) — DefineRelation
	// resolves each parent with RangeVarGetRelid, which takes an index or a
	// sequence too; MergeAttributes refuses one of those afterwards.
	var parents []*Relation
	if stmt.InhRelations != nil {
		for _, item := range stmt.InhRelations.Items {
			rv, ok := item.(*nodes.RangeVar)
			if !ok {
				continue
			}
			parent := c.systemRelationNamed(rv.Schemaname, rv.Relname)
			if isPartition && parent != nil {
				parents = append(parents, nil)
				continue
			}
			if parent == nil {
				var err error
				if _, parent, err = c.findRelation(rv.Schemaname, rv.Relname); err != nil {
					var refusal *Error
					if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType {
						parents = append(parents, nil)
						continue
					}
					return "", err
				}
			}
			for _, prev := range parents {
				if prev == parent {
					return "", &Error{Code: CodeDuplicateTable,
						Message: fmt.Sprintf("relation %q would be inherited from more than once", parent.Name)}
				}
			}
			parents = append(parents, parent)
		}
	}

	// pg: src/backend/commands/tablecmds.c:828 (REL_17_12) — DefineRelation
	tablespace := stmt.Tablespacename
	if tablespace == "" && isPartition && len(parents) > 0 && parents[0] != nil {
		tablespace = parents[0].Tablespace
	}
	if tablespace == "" && stmt.Relation.Relpersistence != 't' {
		tablespace = c.effectiveTablespace("")
	}
	if stmt.Partspec != nil && tablespace == "pg_default" {
		return "", &Error{Code: CodeFeatureNotSupported,
			Message: "cannot specify default tablespace for partitioned relations"}
	}
	// Every relation kind is refused pg_global; only a table, a partitioned
	// table and a materialized view write a TABLESPACE clause.
	// pg: src/backend/commands/tablecmds.c — DefineRelation
	if err := c.checkRelationTablespace(tablespace); err != nil {
		return "", err
	}

	// DefineRelation calls toast_reloptions(toastOptions, true) unconditionally
	// before NewRelationCreateToastTable checks whether a TOAST table is needed.
	// pg: src/backend/commands/tablecmds.c:873 (REL_17_12) — DefineRelation
	opts, err := withoutOids(stmt.Options)
	if err != nil {
		return "", err
	}
	if err := c.validateRelOptions(opts, relkind, ""); err != nil {
		return "", err
	}
	return tablespace, nil
}

// dropKindRefusal returns DROP's refusal (42809) of a relation of kind
// relkind under the object type the statement drops, or nil when they
// agree.
//
// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForDropRelation, DropErrorMsgWrongType
func dropKindRefusal(name string, relkind byte, removeType nodes.ObjectType) error {
	var kinds, want string
	switch removeType {
	case nodes.OBJECT_VIEW:
		kinds, want = "v", "a view"
	case nodes.OBJECT_MATVIEW:
		kinds, want = "m", "a materialized view"
	case nodes.OBJECT_FOREIGN_TABLE:
		kinds, want = "f", "a foreign table"
	case nodes.OBJECT_INDEX:
		kinds, want = "iI", "an index"
	case nodes.OBJECT_SEQUENCE:
		kinds, want = "S", "a sequence"
	default: // OBJECT_TABLE
		kinds, want = "rp", "a table"
	}
	if strings.IndexByte(kinds, relkind) >= 0 {
		return nil
	}
	return errWrongObjectType(name, want)
}

// columnDefCollation is the collation a column definition gives its column:
// its COLLATE clause's, else the one it carries (a LIKE column's), else its
// type's.
//
// pg: src/backend/parser/parse_type.c — GetColumnDefCollation
func (c *Catalog) columnDefCollation(cd *ColumnDef, typeOID uint32) (uint32, error) {
	if cd.CollClause != nil {
		_, oid, err := c.resolveColumnCollation(cd.CollClause.Collname, typeOID)
		if err != nil || oid != 0 {
			return oid, err
		}
	}
	return c.effectiveColumnCollation(typeOID, cd.CollationName, cd.UserCollationOID), nil
}

// RemoveRelations handles DROP TABLE/VIEW/MATERIALIZED VIEW for one or more objects.
//
// pg: src/backend/commands/tablecmds.c — RemoveRelations
func (c *Catalog) RemoveRelations(stmt *nodes.DropStmt) error {
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	removeType := nodes.ObjectType(stmt.RemoveType)

	if stmt.Objects == nil {
		return nil
	}

	// Resolve and validate every target before removing any, so a wrong kind
	// later in the list leaves the catalog as PostgreSQL's rollback would.
	type target struct {
		schema *Schema
		rel    *Relation
		name   string
	}
	var targets []target
	for _, obj := range stmt.Objects.Items {
		// Objects are represented as a List of String nodes (schema-qualified name).
		schemaName, relName := extractDropObjectName(obj)

		// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForDropRelation
		if removeType == nodes.OBJECT_TABLE && c.protectedSystemCatalog(schemaName, relName) {
			return errSystemCatalog(relName)
		}
		schema, rel, err := c.findRelation(schemaName, relName)
		if err != nil {
			// A relation PostgreSQL defines is found, and refused when it
			// is of another kind, even with IF EXISTS.
			if sys := c.systemRelationNamed(schemaName, relName); sys != nil && missingObject(err) {
				if kindErr := dropKindRefusal(relName, sys.RelKind, removeType); kindErr != nil {
					return kindErr
				}
			}
			if stmt.Missing_ok && missingObject(err) {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q does not exist, skipping", relName))
				continue
			}
			// A foreign table that does not exist is an undefined object.
			// pg: src/backend/commands/tablecmds.c — DropErrorMsgNonExistent (dropmsgstringarray)
			var missing *Error
			if removeType == nodes.OBJECT_FOREIGN_TABLE && errors.As(err, &missing) && missing.Code == CodeUndefinedTable {
				return errUndefinedObject("foreign table", relName)
			}
			return err
		}

		// Validate relkind matches the drop type.
		if err := dropKindRefusal(relName, rel.RelKind, removeType); err != nil {
			return err
		}
		if c.isExtensionMember(rel.OID) {
			return errDependentObjects("extension", c.extensionMembers[rel.OID])
		}
		targets = append(targets, target{schema: schema, rel: rel, name: relName})
	}

	dropRelOIDs := map[uint32]bool{}
	dropTypeOIDs := map[uint32]bool{}
	var autoDropParts []target
	addDropRel := func(r *Relation) {
		dropRelOIDs[r.OID] = true
		if r.RowTypeOID != 0 {
			dropTypeOIDs[r.RowTypeOID] = true
		}
		if r.ArrayOID != 0 {
			dropTypeOIDs[r.ArrayOID] = true
		}
	}
	var collectPartitions func(parent *Relation)
	collectPartitions = func(parent *Relation) {
		for _, childOID := range c.findPartitionChildRelations(parent.OID) {
			child := c.relationByOID[childOID]
			if child == nil || dropRelOIDs[child.OID] {
				continue
			}
			addDropRel(child)
			autoDropParts = append(autoDropParts, target{schema: child.Schema, rel: child, name: child.Name})
			collectPartitions(child)
		}
	}
	for _, t := range targets {
		addDropRel(t.rel)
	}
	for _, t := range targets {
		if t.rel.RelKind == 'p' {
			collectPartitions(t.rel)
		}
	}
	if !cascade {
		kind := "table"
		if removeType == nodes.OBJECT_VIEW {
			kind = "view"
		} else if removeType == nodes.OBJECT_MATVIEW {
			kind = "materialized view"
		}
		allToCheck := make([]target, 0, len(targets)+len(autoDropParts))
		allToCheck = append(allToCheck, targets...)
		allToCheck = append(allToCheck, autoDropParts...)
		for _, t := range allToCheck {
			for _, dep := range c.relationDependents(t.rel.OID, 0) {
				if !dep.Normal {
					continue
				}
				if (dep.ObjType == 'r' && dropRelOIDs[dep.ObjOID]) ||
					(dep.ObjType == 'c' && c.constraints[dep.ObjOID] != nil && dropRelOIDs[c.constraints[dep.ObjOID].RelOID]) {
					continue
				}
				return errDependentObjects(kind, t.name)
			}
			for _, con := range c.partitionForeignKeys(t.rel) {
				if !dropRelOIDs[con.RelOID] {
					return errDependentObjects(kind, t.name)
				}
			}
			if t.rel.RowTypeOID != 0 {
				if bt := c.typeByOID[t.rel.RowTypeOID]; bt != nil {
					for _, depRelOID := range c.typeRelationDependents(bt) {
						if !dropRelOIDs[depRelOID] && !c.typeColumnsTakenAlong(depRelOID, bt) {
							return errDependentObjects(kind, t.name)
						}
					}
					for _, dep := range c.typeNormalDependents(bt) {
						if (dep.ObjType == 'r' && dropRelOIDs[dep.ObjOID]) ||
							(dep.ObjType == 't' && dropTypeOIDs[dep.ObjOID]) ||
							(dep.ObjType == 'c' && c.constraints[dep.ObjOID] != nil && dropRelOIDs[c.constraints[dep.ObjOID].RelOID]) ||
							c.takenAlong(dep, 't', c.typeFamilyOIDs(bt)...) {
							continue
						}
						return errDependentObjects(kind, t.name)
					}
				}
			}
			if c.relationAutoDependentsNeedCascade(t.rel, func(objType byte, oid uint32) bool { return objType == 'r' && dropRelOIDs[oid] }) {
				return errDependentObjects(kind, t.name)
			}
			for _, cast := range c.castIndex {
				if (t.rel.RowTypeOID != 0 && (cast.Source == t.rel.RowTypeOID || cast.Target == t.rel.RowTypeOID)) ||
					(t.rel.ArrayOID != 0 && (cast.Source == t.rel.ArrayOID || cast.Target == t.rel.ArrayOID)) {
					return errDependentObjects(kind, t.name)
				}
			}
		}
	}

	if !cascade {
		// Drop descendant partitions bottom-up (DepAuto on their partitioned parent).
		for i := len(autoDropParts) - 1; i >= 0; i-- {
			p := autoDropParts[i]
			if c.relationByOID[p.rel.OID] != nil {
				c.removeRelation(p.schema, p.name, p.rel)
			}
		}
	}
	for _, t := range targets {
		if c.relationByOID[t.rel.OID] == nil {
			continue
		}
		if cascade {
			c.cascadeDropRelation(t.rel)
			continue
		}
		c.removeRelation(t.schema, t.name, t.rel)
	}
	return nil
}

// columnAttrDefault is col's default as pg_attrdef holds it: none for an
// identity column, whose Default is the nextval of its sequence, which
// pg_attrdef does not hold.
func columnAttrDefault(col *Column) string {
	if col.Identity != 0 {
		return ""
	}
	return col.Default
}

// createdValid is a table constraint of CREATE TABLE as parse analysis
// leaves it: a new table holds no rows, so its foreign keys, and the CHECK
// constraints of a table that is not foreign, are valid, whatever NOT VALID
// says; from 18 a NOT ENFORCED one is not valid all the same. An SDL keeps a
// CHECK it declares NOT VALID so (sdlKeepsNotValid).
//
// pg: src/backend/parser/parse_utilcmd.c — transformCreateStmt, transformCheckConstraints, transformFKConstraints (skipValidation)
func (c *Catalog) createdValid(def ConstraintDef, relkind byte) ConstraintDef {
	if def.Type == ConstraintFK || def.Type == ConstraintCheck && relkind != 'f' && !c.sdlKeepsNotValid {
		def.SkipValidation = false
	}
	return def
}

// convertColumnDef converts a pgparser ColumnDef to a catalog ColumnDef and
// any inline constraints.
//
// (pgddl helper — PG processes ColumnDef inline in DefineRelation)
func (c *Catalog) convertColumnDef(cd *nodes.ColumnDef, relName string, schema *Schema) (ColumnDef, []ConstraintDef, error) {
	result := ColumnDef{
		Name:    cd.Colname,
		NotNull: cd.IsNotNull,
	}

	// Reject SETOF columns.
	// pg: src/backend/commands/tablecmds.c — BuildDescForRelation
	if cd.TypeName != nil && cd.TypeName.Setof {
		return ColumnDef{}, nil, &Error{
			Code:    CodeInvalidTableDefinition,
			Message: fmt.Sprintf("column %q cannot be declared SETOF", cd.Colname),
		}
	}

	// Check for SERIAL types.
	serialWidth := isSerialType(cd.TypeName)
	if serialWidth != 0 {
		result.IsSerial = serialWidth
	} else if cd.TypeName != nil {
		// Resolve type name.
		typSchema, name := typeNameParts(cd.TypeName)
		if typSchema == "pg_catalog" {
			typSchema = ""
		}

		rawMods := extractRawTypmods(cd.TypeName.Typmods)
		typmod := int32(-1)
		if len(rawMods) > 0 {
			typmod = encodeTypModByName(name, rawMods)
		}
		// pgparser sets Typemod=0 (Go zero value) when no modifier is specified,
		// while PG uses -1. Accept both as "no modifier".
		if cd.TypeName.Typemod > 0 {
			typmod = cd.TypeName.Typemod
		}

		isArray := cd.TypeName.ArrayBounds != nil && len(cd.TypeName.ArrayBounds.Items) > 0

		// A column's array bounds are only recorded, in an int16; the
		// limit of six dimensions holds for array values, not types.
		// pg: src/backend/commands/tablecmds.c — BuildDescForRelation
		if c.release.arrayDimensionsLimited && cd.TypeName.ArrayBounds != nil && len(cd.TypeName.ArrayBounds.Items) > math.MaxInt16 {
			return ColumnDef{}, nil, &Error{Code: CodeProgramLimitExceeded, Message: "too many array dimensions"}
		}

		result.Type = TypeName{
			Schema:  typSchema,
			Name:    name,
			TypeMod: typmod,
			IsArray: isArray,
		}
		result.Ndims = typeNameNdims(cd.TypeName)
	}

	// Handle explicit COLLATE, STORAGE, and COMPRESSION clauses.
	// pg: src/backend/commands/tablecmds.c — DefineRelation (COLLATE / STORAGE / COMPRESSION)
	if cd.CollClause != nil && cd.CollClause.Collname != nil && len(cd.CollClause.Collname.Items) > 0 {
		result.CollClause = cd.CollClause
		sc, nm := qualifiedName(cd.CollClause.Collname)
		if sc != "" {
			result.CollationSchema = sc
		}
		result.CollationName = nm
	}
	result.StorageName = cd.StorageName
	result.Compression = cd.Compression

	// Handle DEFAULT expression — raw text will be overwritten by DeparseExpr
	// after analyzeUtilityExpr in DefineRelation.
	if cd.RawDefault != nil {
		result.RawDefault = cd.RawDefault
		result.defaultText = c.writtenText(cd.RawDefault)
	}
	if cd.CookedDefault != nil {
		result.RawDefault = cd.CookedDefault
		result.defaultText = c.writtenText(cd.CookedDefault)
	}

	// Handle identity column (ColumnDef.Identity field).
	if cd.Identity == 'a' || cd.Identity == 'd' {
		result.Identity = cd.Identity
		result.IdentitySequence = cd.IdentitySequence
	}

	// Handle generated column (ColumnDef.Generated field).
	if cd.Generated != 0 {
		result.Generated = cd.Generated
	}
	if cd.Fdwoptions != nil && len(cd.Fdwoptions.Items) > 0 {
		fdwOpts, err := c.transformGenericOptions(nil, cd.Fdwoptions)
		if err != nil {
			return ColumnDef{}, nil, err
		}
		result.ForeignOptions = fdwOpts
	}

	// Process inline column constraints. A DEFERRABLE or INITIALLY clause
	// applies to the key or foreign key before it, cons[last]; an ENFORCED
	// or NOT ENFORCED one to the check or foreign key before it,
	// cons[lastEnforceable].
	var cons []ConstraintDef
	last, sawDeferrability, sawInitially := -1, false, false
	lastEnforceable, sawEnforced := -1, false
	if cd.Constraints != nil {
		for _, item := range cd.Constraints.Items {
			con, ok := item.(*nodes.Constraint)
			if !ok {
				continue
			}
			switch con.Contype {
			case nodes.CONSTR_ATTR_DEFERRABLE, nodes.CONSTR_ATTR_NOT_DEFERRABLE, nodes.CONSTR_ATTR_DEFERRED, nodes.CONSTR_ATTR_IMMEDIATE:
				var target *ConstraintDef
				if last >= 0 {
					target = &cons[last]
				}
				if err := applyConstraintAttr(target, con.Contype, &sawDeferrability, &sawInitially); err != nil {
					return ColumnDef{}, nil, err
				}
				continue
			case nodes.CONSTR_ATTR_ENFORCED, nodes.CONSTR_ATTR_NOT_ENFORCED:
				var target *ConstraintDef
				if lastEnforceable >= 0 {
					target = &cons[lastEnforceable]
				}
				if err := applyEnforcedAttr(target, con.Contype, &sawEnforced); err != nil {
					return ColumnDef{}, nil, err
				}
				continue
			}
			last, sawDeferrability, sawInitially = -1, false, false
			lastEnforceable, sawEnforced = -1, false
			switch con.Contype {
			case nodes.CONSTR_NOTNULL:
				result.NotNull = true
				if con.Conname != "" {
					result.NotNullConName = con.Conname
				}
				result.NotNullNoInherit = con.IsNoInherit
			case nodes.CONSTR_DEFAULT:
				if con.RawExpr != nil {
					result.RawDefault = con.RawExpr
					result.defaultText = c.defaultText(con)
				}
				if con.CookedExpr != "" {
					result.Default = con.CookedExpr
				}
			case nodes.CONSTR_IDENTITY:
				result.Identity = con.GeneratedWhen
				result.IdentityOptions = con.Options
			case nodes.CONSTR_GENERATED:
				// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition
				// takes attgenerated from the constraint's generated_kind. A
				// constraint built with no kind is the STORED one every
				// release before PostgreSQL 18 meant.
				result.Generated = con.GeneratedKind
				if result.Generated == 0 {
					result.Generated = 's'
				}
				if con.RawExpr != nil {
					result.RawGenExpr = con.RawExpr
				}
				if con.CookedExpr != "" {
					result.GenerationExpr = con.CookedExpr
				}
			case nodes.CONSTR_PRIMARY, nodes.CONSTR_UNIQUE:
				def := ConstraintDef{
					Name:             con.Conname,
					Type:             ConstraintPK,
					Columns:          []string{cd.Colname},
					NullsNotDistinct: con.NullsNotDistinct,
					IndexSpace:       con.Indexspace,
					Options:          con.Options,
				}
				if con.Contype == nodes.CONSTR_UNIQUE {
					def.Type = ConstraintUnique
				}
				cons = append(cons, def)
				last = len(cons) - 1
			case nodes.CONSTR_CHECK:
				checkExpr := con.CookedExpr
				// Raw check expression text will be filled from analyzeUtilityExpr + DeparseExpr
				// in addCheckConstraint.
				cons = append(cons, ConstraintDef{
					Name:         con.Conname,
					Type:         ConstraintCheck,
					Columns:      []string{cd.Colname},
					CheckExpr:    checkExpr,
					RawCheckExpr: con.RawExpr,
					NoInherit:    con.IsNoInherit,
				})
				lastEnforceable = len(cons) - 1
			case nodes.CONSTR_FOREIGN:
				def := ConstraintDef{
					Name:        con.Conname,
					Type:        ConstraintFK,
					Columns:     []string{cd.Colname},
					FKUpdAction: normalizeFKAction(con.FkUpdaction),
					FKDelAction: normalizeFKAction(con.FkDelaction),
					FKMatchType: normalizeFKMatch(con.FkMatchtype),
					Deferrable:  con.Deferrable,
					Deferred:    con.Initdeferred,
				}
				if con.Pktable != nil {
					def.RefSchema = con.Pktable.Schemaname
					def.RefTable = con.Pktable.Relname
				}
				def.RefColumns = stringListItems(con.PkAttrs)
				def.DeleteSetColumns = stringListItems(con.FkDelsetcols)
				cons = append(cons, def)
				last = len(cons) - 1
				lastEnforceable = last
			}
		}
	}

	return result, cons, nil
}

// applyConstraintAttr applies a column constraint's DEFERRABLE, NOT
// DEFERRABLE or INITIALLY clause to con, the key or foreign key before it, or
// refuses it when there is none.
//
// pg: src/backend/parser/parse_utilcmd.c — transformConstraintAttrs
func applyConstraintAttr(con *ConstraintDef, attr nodes.ConstrType, sawDeferrability, sawInitially *bool) error {
	clause := map[nodes.ConstrType]string{
		nodes.CONSTR_ATTR_DEFERRABLE:     "DEFERRABLE",
		nodes.CONSTR_ATTR_NOT_DEFERRABLE: "NOT DEFERRABLE",
		nodes.CONSTR_ATTR_DEFERRED:       "INITIALLY DEFERRED",
		nodes.CONSTR_ATTR_IMMEDIATE:      "INITIALLY IMMEDIATE",
	}[attr]
	if con == nil {
		return &Error{Code: CodeSyntaxError, Message: "misplaced " + clause + " clause"}
	}
	mustBeDeferrable := &Error{Code: CodeSyntaxError, Message: "constraint declared INITIALLY DEFERRED must be DEFERRABLE"}
	switch attr {
	case nodes.CONSTR_ATTR_DEFERRABLE, nodes.CONSTR_ATTR_NOT_DEFERRABLE:
		if *sawDeferrability {
			return &Error{Code: CodeSyntaxError, Message: "multiple DEFERRABLE/NOT DEFERRABLE clauses not allowed"}
		}
		*sawDeferrability = true
		con.Deferrable = attr == nodes.CONSTR_ATTR_DEFERRABLE
		if !con.Deferrable && *sawInitially && con.Deferred {
			return mustBeDeferrable
		}
	default:
		if *sawInitially {
			return &Error{Code: CodeSyntaxError, Message: "multiple INITIALLY IMMEDIATE/DEFERRED clauses not allowed"}
		}
		*sawInitially = true
		con.Deferred = attr == nodes.CONSTR_ATTR_DEFERRED
		if con.Deferred {
			if !*sawDeferrability {
				con.Deferrable = true
			} else if !con.Deferrable {
				return mustBeDeferrable
			}
		}
	}
	return nil
}

// applyEnforcedAttr applies a column constraint's ENFORCED or NOT ENFORCED
// clause to con, the check or foreign key before it, or refuses it when there
// is none or when the constraint already has one. A NOT ENFORCED constraint is
// not valid either.
//
// pg: src/backend/parser/parse_utilcmd.c — transformConstraintAttrs
func applyEnforcedAttr(con *ConstraintDef, attr nodes.ConstrType, sawEnforced *bool) error {
	notEnforced := attr == nodes.CONSTR_ATTR_NOT_ENFORCED
	if con == nil {
		clause := "ENFORCED"
		if notEnforced {
			clause = "NOT ENFORCED"
		}
		return &Error{Code: CodeSyntaxError, Message: "misplaced " + clause + " clause"}
	}
	if *sawEnforced {
		return &Error{Code: CodeSyntaxError, Message: "multiple ENFORCED/NOT ENFORCED clauses not allowed"}
	}
	*sawEnforced = true
	con.NotEnforced = notEnforced
	if notEnforced {
		con.SkipValidation = true
	}
	return nil
}

// extractDropObjectName extracts schema and name from a DropStmt object.
// Objects in DropStmt.Objects can be:
// - *nodes.List containing String nodes (for tables, views, indexes, etc.)
// - *nodes.String (for schemas, simple names)
func extractDropObjectName(obj nodes.Node) (schema, name string) {
	switch n := obj.(type) {
	case *nodes.List:
		return qualifiedName(n)
	case *nodes.String:
		return "", n.Str
	case *nodes.RangeVar:
		return n.Schemaname, n.Relname
	default:
		return "", ""
	}
}

// LIKE option bitmask constants.
// pg: src/include/nodes/parsenodes.h — CreateStmtLikeOption
const (
	tableLikeComments    uint32 = 1 << 0
	tableLikeCompression uint32 = 1 << 1
	tableLikeConstraints uint32 = 1 << 2
	tableLikeDefaults    uint32 = 1 << 3
	tableLikeGenerated   uint32 = 1 << 4
	tableLikeIdentity    uint32 = 1 << 5
	tableLikeIndexes     uint32 = 1 << 6
	tableLikeStatistics  uint32 = 1 << 7
	tableLikeStorage     uint32 = 1 << 8
)

// likeSource tracks a LIKE source relation and its options for deferred index/comment cloning.
type likeSource struct {
	rel  *Relation
	opts uint32
}

// typeNameForOID constructs a catalog TypeName from a resolved type OID and typmod,
// preserving non-pg_catalog schema qualification and array-element mapping so
// cross-schema inherited/typed/LIKE columns resolve regardless of search_path.
func (c *Catalog) typeNameForOID(typeOID uint32, typmod int32) TypeName {
	typ := c.typeByOID[typeOID]
	if typ == nil {
		return TypeName{TypeMod: typmod}
	}
	schemaName := ""
	if typ.Namespace != 0 && typ.Namespace != PGCatalogNamespace {
		if ns := c.schemas[typ.Namespace]; ns != nil {
			schemaName = ns.Name
		}
	}
	if typ.Elem != 0 {
		if elem := c.typeByOID[typ.Elem]; elem != nil && elem.Array == typ.OID {
			return TypeName{Schema: schemaName, Name: elem.TypeName, TypeMod: typmod, IsArray: true}
		}
	}
	return TypeName{Schema: schemaName, Name: typ.TypeName, TypeMod: typmod}
}

// expandTableLikeClause copies columns and optionally constraints from a source table
// into a new table, a foreign one when foreign is set.
// Returns the source relation and options for deferred index/comment cloning.
//
// pg: src/backend/commands/tablecmds.c — expandTableLikeClause
func (c *Catalog) expandTableLikeClause(clause *nodes.TableLikeClause, foreign bool) ([]ColumnDef, []ConstraintDef, *Relation, uint32, error) {
	if clause.Relation == nil {
		return nil, nil, nil, 0, errInvalidParameterValue("LIKE requires a table name")
	}

	// A system catalog or view, which no schema of the catalog holds, is
	// copied as any table is: its columns, their types and collations, and
	// those that are not null, as the release has them.
	// pg: src/backend/parser/parse_utilcmd.c — transformTableLikeClause
	srcRel := c.systemRelationNamed(clause.Relation.Schemaname, clause.Relation.Relname)
	// The catalog holds no system catalog's indexes, which INCLUDING
	// INDEXES copies, so that LIKE is refused as before rather than copying
	// none.
	if srcRel != nil && uint32(clause.Options)&tableLikeIndexes != 0 {
		srcRel = nil
	}
	if srcRel == nil {
		var err error
		if _, srcRel, err = c.findRelation(clause.Relation.Schemaname, clause.Relation.Relname); err != nil {
			return nil, nil, nil, 0, err
		}
	}

	opts := uint32(clause.Options)

	// Always copy column names and types.
	var colDefs []ColumnDef
	for _, col := range srcRel.Columns {
		// LIKE copies each not-null constraint, NO INHERIT ones too.
		// pg: src/backend/parser/parse_utilcmd.c — transformTableLikeClause (RelationGetNotNullConstraints, include_noinh)
		// LIKE copies each column's collation, whatever the options.
		// pg: src/backend/parser/parse_utilcmd.c — transformTableLikeClause (def->collOid = attribute->attcollation)
		cd := ColumnDef{
			Name:             col.Name,
			Type:             c.typeNameForOID(col.TypeOID, col.TypeMod),
			NotNull:          col.NotNull,
			NotNullNoInherit: col.NotNull && c.release.notNullConstraints && c.isNotNullNoInherit(srcRel, col.AttNum),
			IsLocal:          true,
			CollationSchema:  columnCollationSchema(c, col),
			CollationName:    col.CollationName,
			UserCollationOID: col.UserCollationOID,
		}

		// Copy defaults if INCLUDING DEFAULTS or INCLUDING ALL: the
		// column's pg_attrdef row, which an identity column has none of.
		// pg: src/backend/parser/parse_utilcmd.c — transformTableLikeClause (attribute->atthasdef)
		if opts&tableLikeDefaults != 0 && col.HasDefault && col.Generated == 0 && col.Identity == 0 {
			cd.Default = col.Default
			cd.likeExpr = true
		}

		// Copy generated column expression if INCLUDING GENERATED or INCLUDING ALL.
		if opts&tableLikeGenerated != 0 && col.Generated != 0 {
			cd.Generated = col.Generated
			cd.GenerationExpr = col.GenerationExpr
			cd.generationFrom = generationSource(srcRel, col)
			cd.likeExpr = true
		}

		// Copy identity if INCLUDING IDENTITY or INCLUDING ALL, into a
		// table that is not foreign.
		// pg: src/backend/parser/parse_utilcmd.c:1078 (REL_12_22) — transformTableLikeClause (getOwnedSequence)
		// pg: src/backend/parser/parse_utilcmd.c:1219 (REL_18_7) — transformTableLikeClause (!cxt->isforeign)
		if opts&tableLikeIdentity != 0 && col.Identity != 0 && !foreign {
			if err := c.checkOneOwnedSequence(srcRel, col.AttNum); err != nil {
				return nil, nil, nil, 0, err
			}
			cd.Identity = col.Identity
			cd.likeIdentitySequence = c.identitySequenceOf(srcRel, col.AttNum)
		}

		// The storage too, into a table that is not foreign.
		// pg: src/backend/parser/parse_utilcmd.c:1239 (REL_18_7) — transformTableLikeClause (CREATE_TABLE_LIKE_STORAGE, !cxt->isforeign)
		if opts&tableLikeStorage != 0 && !foreign {
			cd.storage = col.Storage
		}

		// INCLUDING COMPRESSION copies the column's compression method,
		// which a release before 14 has none of, into a table that is not
		// foreign.
		// pg: src/backend/parser/parse_utilcmd.c:1094 (REL_14_25) — transformTableLikeClause (CREATE_TABLE_LIKE_COMPRESSION)
		// pg: src/backend/parser/parse_utilcmd.c:1243 (REL_18_7) — transformTableLikeClause (!cxt->isforeign)
		if opts&tableLikeCompression != 0 && !foreign {
			cd.Compression = columnExplicitCompression(col)
		}

		colDefs = append(colDefs, cd)
	}

	// Copy CHECK constraints if INCLUDING CONSTRAINTS or INCLUDING ALL.
	var constraintDefs []ConstraintDef
	if opts&tableLikeConstraints != 0 {
		for _, con := range c.consByRel[srcRel.OID] {
			if con.Type == ConstraintCheck {
				// pg: src/backend/parser/parse_utilcmd.c — expandTableLikeClause (map_variable_attnos, found_whole_row)
				if hasWholeRowVar(con.CheckAnalyzed) && !c.installingSnapshot {
					return nil, nil, nil, 0, errWholeRowConstraint(con.Name, srcRel.Name)
				}
				// pg: src/backend/parser/parse_utilcmd.c —
				// expandTableLikeClause copies ccenforced. It copies the
				// stored tree, with the columns mapped, and looks no name up
				// again, so the copy is not analyzed from its text, which
				// the search path the statement runs with may read otherwise.
				constraintDefs = append(constraintDefs, ConstraintDef{
					Name:        con.Name,
					Type:        ConstraintCheck,
					CheckExpr:   con.CheckExpr,
					NotEnforced: con.NotEnforced,
				})
			}
		}
	}

	// Indexes and comments are handled after the relation is created (deferred).
	// Return the source relation and options for post-creation cloning.
	// pg: src/backend/commands/tablecmds.c — expandTableLikeClause (indexes/comments)
	return colDefs, constraintDefs, srcRel, opts, nil
}

// parseCheckExpr parses a CHECK expression's text, as the catalog stores it,
// into a raw AST node, or returns nil when it does not parse.
func parseCheckExpr(exprText string) nodes.Node {
	if exprText == "" {
		return nil
	}
	list, err := pgparser.Parse("SELECT 1 WHERE " + exprText)
	if err != nil || list == nil || len(list.Items) == 0 {
		return nil
	}
	stmt := list.Items[0]
	if raw, ok := stmt.(*nodes.RawStmt); ok {
		stmt = raw.Stmt
	}
	sel, ok := stmt.(*nodes.SelectStmt)
	if !ok || sel.WhereClause == nil {
		return nil
	}
	return sel.WhereClause
}

// checkOfType validates that the given type OID refers to a composite type
// and returns its backing relation.
//
// pg: src/backend/commands/tablecmds.c — check_of_type
// ofTypeID looks up the type OF names. Before 14 a sequence's row type is
// one, and check_of_type refuses it as no composite type of its own.
//
// pg: src/backend/commands/tablecmds.c — check_of_type
func (c *Catalog) ofTypeID(tn *nodes.TypeName) (uint32, error) {
	oid, err := c.typenameTypeID(tn)
	var e *Error
	if err != nil && errors.As(err, &e) && e.Code == CodeUndefinedObject {
		if schema, name := typeNameParts(tn); name != "" && c.sequenceRowType(schema, name) != nil {
			return 0, errWrongObjectType(name, "a composite type")
		}
	}
	return oid, err
}

func (c *Catalog) checkOfType(typeOID uint32) (*Relation, error) {
	typ := c.typeByOID[typeOID]
	if typ == nil || typ.Type != 'c' {
		name := "unknown"
		if typ != nil {
			name = typ.TypeName
		}
		return nil, errWrongObjectType(name, "a composite type")
	}
	rel := c.relationByOID[typ.RelID]
	if rel == nil || rel.RelKind != 'c' {
		return nil, errWrongObjectType(typ.TypeName, "a composite type")
	}
	return rel, nil
}

// ExecuteTruncate handles TRUNCATE TABLE.
// For pgddl (no physical data), this validates the targets and optionally
// resets owned sequence values for RESTART IDENTITY.
//
// pg: src/backend/commands/tablecmds.c — ExecuteTruncate
func (c *Catalog) ExecuteTruncate(stmt *nodes.TruncateStmt) error {
	if stmt.Relations == nil {
		return nil
	}

	for _, item := range stmt.Relations.Items {
		rv, ok := item.(*nodes.RangeVar)
		if !ok {
			continue
		}
		_, rel, err := c.findRelation(rv.Schemaname, rv.Relname)
		if err != nil {
			return err
		}
		// TRUNCATE is only valid on tables (not views, sequences, etc.).
		if rel.RelKind != 'r' && rel.RelKind != 'p' {
			return errWrongObjectType(rv.Relname, "a table")
		}

		// Cannot truncate ONLY a partitioned table.
		// pg: src/backend/commands/tablecmds.c — ExecuteTruncateGuts
		if !rv.Inh && rel.RelKind == 'p' {
			return &Error{
				Code:    CodeWrongObjectType,
				Message: fmt.Sprintf("cannot truncate only a partitioned table\nHint: Do not specify the ONLY keyword, or use TRUNCATE ONLY on the partitions directly."),
			}
		}

		// RESTART IDENTITY: reset owned sequences to their start values.
		if stmt.RestartSeqs {
			for _, seq := range c.sequenceByOID {
				if seq.OwnerRelOID == rel.OID {
					// Reset to start value (pgddl doesn't track current value,
					// but this ensures the semantics are recorded).
					_ = seq // no-op: we don't track current value
				}
			}
		}
	}

	// A table that a foreign key from outside the tables TRUNCATE empties
	// references is refused, without CASCADE. Unless ONLY, TRUNCATE empties
	// a named table's partitions and inheritance children too.
	// pg: src/backend/commands/tablecmds.c:1883 (REL_18_7) — ExecuteTruncate
	// pg: src/backend/catalog/heap.c — heap_truncate_check_FKs
	if stmt.Behavior == nodes.DROP_CASCADE {
		return nil
	}
	var rels []*Relation
	var inh []bool
	for _, item := range stmt.Relations.Items {
		rv, ok := item.(*nodes.RangeVar)
		if !ok {
			continue
		}
		if _, rel, err := c.findRelation(rv.Schemaname, rv.Relname); err == nil {
			rels = append(rels, rel)
			inh = append(inh, rv.Inh)
		}
	}
	if referencing, referenced, found := c.truncateReferencedBy(c.truncateTargets(rels, inh)); found {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: fmt.Sprintf("cannot truncate a table referenced in a foreign key constraint\nDetail: Table %q references %q.", referencing, referenced),
		}
	}
	return nil
}

// cloneIndexesToPartition gives a partition an index for each of its
// partitioned parent's: one of its own that matches, attached, or a copy.
// ATTACH PARTITION attaches only a match that backs a constraint of the type
// the parent's index backs (sameConstraintType).
//
// pg: src/backend/commands/tablecmds.c:1273 (REL_18_7) — DefineRelation
// pg: src/backend/commands/tablecmds.c:21323 (REL_18_7) — AttachPartitionEnsureIndexes
func (c *Catalog) cloneIndexesToPartition(parent, partition *Relation, sameConstraintType bool) error {
	for _, idx := range slices.Clone(c.indexesByRel[parent.OID]) {
		if err := c.ensurePartitionIndex(parent, idx, partition, sameConstraintType, false); err != nil {
			return err
		}
	}
	return nil
}

// cloneIndexToPartitionTree gives each partition of parent an index for
// parent's new index idx, and so on down the partition tree.
//
// pg: src/backend/commands/indexcmds.c:1380 (REL_18_7) — DefineIndex
func (c *Catalog) cloneIndexToPartitionTree(parent *Relation, idx *Index) error {
	if parent == nil || idx == nil {
		return nil
	}
	for _, childOID := range c.findPartitionChildRelations(parent.OID) {
		if child := c.relationByOID[childOID]; child != nil {
			if err := c.ensurePartitionIndex(parent, idx, child, false, !c.release.indexClonedOntoPartitions); err != nil {
				return err
			}
		}
	}
	return nil
}

// clonedIndexName is the name a partition's copy of idx takes before any
// suffix that keeps it unique: an index nobody named, from its column names.
//
// pg: src/backend/parser/parse_utilcmd.c — generateClonedIndexStmt
// pg: src/backend/commands/indexcmds.c — ChooseIndexName
func (c *Catalog) clonedIndexName(partition *Relation, idx *Index) string {
	con := c.constraints[idx.ConstraintOID]
	switch {
	case idx.IsPrimary:
		return makePGObjectName(partition.Name, "", "pkey")
	case con != nil && con.Type == ConstraintExclude:
		return makePGObjectName(partition.Name, strings.Join(idx.ColumnNames, "_"), "excl")
	case con != nil:
		return makePGObjectName(partition.Name, strings.Join(idx.ColumnNames, "_"), "key")
	default:
		return makePGObjectName(partition.Name, strings.Join(idx.ColumnNames, "_"), "idx")
	}
}

func (c *Catalog) cloneIndexToPartition(schema *Schema, parent, partition *Relation, idx *Index, copiesStatement bool) (*Index, error) {
	// The copy's COLLATE clauses: the index's own when CREATE INDEX copies
	// its statement, else generateClonedIndexStmt's.
	collations, userCollOIDs := idx.Collations, idx.UserCollationOIDs
	if !copiesStatement {
		collations, userCollOIDs = c.clonedKeyCollations(parent, idx.Columns, idx.Collations, idx.UserCollationOIDs)
	}

	// Map parent attnums to partition attnums by column name.
	partAttnums := c.mapColumnAttnums(parent, partition, idx.Columns)
	if partAttnums == nil {
		return nil, nil // column not found in partition (shouldn't happen for valid partition)
	}

	// DefineIndex refuses the copy as it would the index: a second primary
	// key, and on a partitioned partition, a unique one that leaves out a
	// column of its partition key.
	// pg: src/backend/commands/indexcmds.c:970 (REL_18_7) — DefineIndex
	parentCon := c.constraints[idx.ConstraintOID]
	if idx.IsPrimary && c.findPKConstraint(partition.OID) != nil {
		return nil, errDuplicatePKey(partition.Name)
	}
	if exclusion := c.isExclusionIndex(idx); idx.IsUnique || exclusion {
		excludeCon := parentCon != nil && parentCon.Type == ConstraintExclude
		kind := partitionKeyConstraintType(idx.IsPrimary, excludeCon)
		ix := partitionIndexKeys{attnums: indexKeyAttnums(idx, partAttnums), ops: partitionKeyOps(parentCon)}
		if !excludeCon {
			ix.colls = keyCollations(len(ix.attnums), collations, userCollOIDs)
		}
		if err := c.checkPartitionIndexKeys(partition, kind, ix); err != nil {
			return nil, err
		}
	}

	if err := c.checkCopyPatternCollations(partition, idx, partAttnums, collations, userCollOIDs); err != nil {
		return nil, err
	}

	partIdxName := c.clonedIndexName(partition, idx)
	con := c.constraints[idx.ConstraintOID]
	// Ensure uniqueness against schema relation/index/sequence names and
	// partition constraint names (for constraint indexes that name theirs).
	nameInUse := func(name string) bool {
		if _, exists := schema.Indexes[name]; exists {
			return true
		}
		if _, exists := schema.Relations[name]; exists {
			return true
		}
		if _, exists := schema.Sequences[name]; exists {
			return true
		}
		if con != nil {
			for _, other := range c.consByRel[partition.OID] {
				if other.Name == name {
					return true
				}
			}
		}
		return false
	}
	if nameInUse(partIdxName) {
		base := partIdxName
		for suffix := 1; ; suffix++ {
			suf := fmt.Sprintf("%d", suffix)
			cand := base
			for len(cand)+len(suf) > 63 {
				cand = trimOneRune(cand)
			}
			cand += suf
			if !nameInUse(cand) {
				partIdxName = cand
				break
			}
		}
	}

	// Clone IndOption.
	var partIndOption []int16
	if idx.IndOption != nil {
		partIndOption = make([]int16, len(idx.IndOption))
		copy(partIndOption, idx.IndOption)
	}

	partIdxSpace := idx.Tablespace
	if partIdxSpace == "" {
		partIdxSpace = normalizeTablespace(c.effectiveIndexTablespace("", partition))
	}
	partIdx := &Index{
		OID:               c.oidGen.Next(),
		Name:              partIdxName,
		Schema:            schema,
		RelOID:            partition.OID,
		Tablespace:        partIdxSpace,
		OwnerName:         partition.OwnerName,
		Columns:           partAttnums,
		ColumnNames:       slices.Clone(idx.ColumnNames),
		IsUnique:          idx.IsUnique,
		IsPrimary:         idx.IsPrimary,
		AccessMethod:      idx.AccessMethod,
		NKeyColumns:       idx.NKeyColumns,
		WhereClause:       idx.WhereClause,
		IndOption:         partIndOption,
		NullsNotDistinct:  idx.NullsNotDistinct,
		Exprs:             slices.Clone(idx.Exprs),
		OpClasses:         slices.Clone(idx.OpClasses),
		OpClassOptions:    slices.Clone(idx.OpClassOptions),
		Options:           slices.Clone(idx.Options),
		Collations:        cloneStringSlices(collations),
		UserCollationOIDs: slices.Clone(userCollOIDs),
		AnalyzedExprs:     slices.Clone(idx.AnalyzedExprs),
		AnalyzedWhere:     idx.AnalyzedWhere,
		writtenWholeRow:   idx.writtenWholeRow,
		ParentIndexOID:    idx.OID,
	}

	// If the parent index backs a constraint, clone the constraint too.
	if idx.ConstraintOID != 0 {
		if parentCon != nil {
			conOID := c.oidGen.Next()
			partConAttnums := c.mapColumnAttnums(parent, partition, parentCon.Columns)
			if partConAttnums == nil {
				partConAttnums = partAttnums
			}

			// The constraint takes its index's name.
			partCon := &Constraint{
				OID:            conOID,
				Name:           partIdxName,
				Type:           parentCon.Type,
				RelOID:         partition.OID,
				Namespace:      schema.OID,
				Columns:        partConAttnums,
				IncludeColumns: c.mapColumnAttnums(parent, partition, parentCon.IncludeColumns),
				IndexOID:       partIdx.OID,
				Deferrable:     parentCon.Deferrable,
				Deferred:       parentCon.Deferred,
				Validated:      true,
				ExclOps:        slices.Clone(parentCon.ExclOps),
				ExclOpSchemas:  slices.Clone(parentCon.ExclOpSchemas),
				Period:         parentCon.Period,
			}
			setParentConstraint(partCon, parentCon)

			partIdx.ConstraintOID = conOID
			c.registerConstraint(partition.OID, partCon)
			c.recordDependency('c', conOID, 0, 'r', partition.OID, 0, DepAuto)
			c.recordColumnDependencies('c', conOID, partition.OID, partConAttnums, DepAuto)
			var parentConExtDeps []DepEntry
			for _, d := range c.deps {
				if d.ObjType == 'c' && d.ObjOID == parentCon.OID && d.DepType == DepNormal &&
					!(d.RefType == 'r' && d.RefOID == parent.OID) {
					parentConExtDeps = append(parentConExtDeps, d)
				}
			}
			for _, d := range parentConExtDeps {
				c.recordDependency('c', conOID, 0, d.RefType, d.RefOID, d.RefSubID, DepNormal)
			}
		}
	}

	c.registerIndex(schema, partIdx)
	c.recordDependency('i', partIdx.OID, 0, 'r', partition.OID, 0, DepAuto)
	c.recordColumnDependencies('i', partIdx.OID, partition.OID, partAttnums, DepAuto)
	if am := c.accessMethodByName[partIdx.AccessMethod]; am != nil {
		c.recordDependency('i', partIdx.OID, 0, 'm', am.OID, 0, DepNormal)
	}
	c.recordOpClassDependencies('i', partIdx.OID, c.indexOpClassRefs(partition, partAttnums, partIdx.NKeyColumns, partIdx.OpClasses), partIdx.AccessMethod)
	var parentIdxExtDeps []DepEntry
	for _, d := range c.deps {
		if d.ObjType == 'i' && d.ObjOID == idx.OID && d.DepType == DepNormal &&
			!(d.RefType == 'r' && d.RefOID == parent.OID) {
			parentIdxExtDeps = append(parentIdxExtDeps, d)
		}
	}
	for _, d := range parentIdxExtDeps {
		c.recordDependency('i', partIdx.OID, 0, d.RefType, d.RefOID, d.RefSubID, DepNormal)
	}

	// Force NOT NULL on PK key columns; INCLUDE columns keep their nullability.
	if idx.IsPrimary {
		c.forcePartitionKeyNotNull(schema, parent, partition, indexKeyAttnums(idx, partAttnums))
	}
	return partIdx, nil
}

// refuseWholeRowIndex refuses to copy idx onto a partition when it reads
// the whole row, which does not map onto the partition's row type; such an
// index matches none of the partition's either.
//
// pg: src/backend/parser/parse_utilcmd.c — generateClonedIndexStmt
// pg: src/backend/commands/indexcmds.c — CompareIndexInfo, DefineIndex
func refuseWholeRowIndex(idx *Index) error {
	if idx.writtenWholeRow || hasWholeRowVar(idx.AnalyzedWhere) || slices.ContainsFunc(idx.AnalyzedExprs, hasWholeRowVar) {
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
			"cannot convert whole-row table reference\nDetail: Index %q contains a whole-row table reference.", idx.Name)}
	}
	return nil
}

// errWholeRowConstraint refuses to copy a CHECK constraint that reads the
// whole row of its table onto another.
func errWholeRowConstraint(con, table string) error {
	return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
		"cannot convert whole-row table reference\nDetail: Constraint %q contains a whole-row reference to table %q.", con, table)}
}

// hasWholeRowVar reports whether e reads the whole row of its relation.
func hasWholeRowVar(e AnalyzedExpr) bool {
	if e == nil {
		return false
	}
	found := false
	WalkAnalyzedExpr(e, func(e AnalyzedExpr) bool {
		if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 && v.AttNum == 0 {
			found = true
		}
		return !found
	})
	return found
}

// cloneRowTriggersToPartition clones FOR EACH ROW triggers from parent to
// partition. Statement-level triggers and constraint triggers are skipped,
// but a constraint trigger refuses a foreign table it would reach.
//
// pg: src/backend/commands/trigger.c — CloneRowTriggersToPartition
// (pgddl helper)
func (c *Catalog) cloneRowTriggersToPartition(parent, partition *Relation) error {
	for _, trig := range c.triggersByRel[parent.OID] {
		if !trig.ForEachRow {
			continue
		}
		// pg: src/backend/commands/tablecmds.c — CloneRowTriggersToPartition (12: found_whole_row)
		if !c.release.wholeRowTriggerWhenCloned && trig.whenWholeRow {
			return &Error{Code: CodeInternalError, Message: "unexpected whole-row reference found in trigger WHEN clause"}
		}
		if trig.IsConstraint {
			if err := c.refuseForeignConstraintTrigger(partition); err != nil {
				return err
			}
		}
	}
	for _, trig := range c.triggersByRel[parent.OID] {
		// Only clone FOR EACH ROW triggers.
		if !trig.ForEachRow {
			continue
		}
		// Skip constraint triggers (cloned via FK cloning path).
		if trig.IsConstraint {
			continue
		}

		// Map columns (UPDATE OF columns).
		var partCols []int16
		if trig.Columns != nil {
			partCols = c.mapColumnAttnums(parent, partition, trig.Columns)
		}

		// Clone trigger arguments.
		var partArgs []string
		if trig.Args != nil {
			partArgs = make([]string, len(trig.Args))
			copy(partArgs, trig.Args)
		}

		partTrig := &Trigger{
			OID:               c.oidGen.Next(),
			Name:              trig.Name,
			RelOID:            partition.OID,
			FuncOID:           trig.FuncOID,
			Timing:            trig.Timing,
			Events:            trig.Events,
			ForEachRow:        true,
			WhenExpr:          trig.WhenExpr,
			Columns:           partCols,
			Enabled:           trig.Enabled,
			OldTransitionName: trig.OldTransitionName,
			NewTransitionName: trig.NewTransitionName,
			Args:              partArgs,
			ParentTriggerOID:  trig.OID,
			whenWholeRow:      trig.whenWholeRow,
		}

		c.triggers[partTrig.OID] = partTrig
		c.triggersByRel[partition.OID] = append(c.triggersByRel[partition.OID], partTrig)
		c.recordDependency('g', partTrig.OID, 0, 'r', partition.OID, 0, DepAuto)
		// The clone depends on the columns its source does: those it is
		// UPDATE OF and those its WHEN condition reads, plus any external
		// normal dependencies (trigger function and WHEN functions/operators/types).
		var colDeps, extDeps []DepEntry
		for _, d := range c.deps {
			if d.ObjType != 'g' || d.ObjOID != trig.OID {
				continue
			}
			if d.RefType == 'r' && d.RefOID == parent.OID && d.RefSubID > 0 {
				colDeps = append(colDeps, d)
			} else if d.DepType == DepNormal && !(d.RefType == 'r' && d.RefOID == parent.OID) {
				extDeps = append(extDeps, d)
			}
		}
		for _, d := range colDeps {
			if m := c.mapColumnAttnums(parent, partition, []int16{int16(d.RefSubID)}); len(m) == 1 && m[0] != 0 {
				c.recordDependency('g', partTrig.OID, 0, 'r', partition.OID, int32(m[0]), d.DepType)
			}
		}
		if partTrig.FuncOID != 0 {
			c.recordDependency('g', partTrig.OID, 0, 'f', partTrig.FuncOID, 0, DepNormal)
		}
		for _, d := range extDeps {
			c.recordDependency('g', partTrig.OID, 0, d.RefType, d.RefOID, d.RefSubID, DepNormal)
		}
	}
	return nil
}

// mapColumnAttnums maps parent column attnums to partition column attnums by name.
//
// (pgddl helper — PG uses map_partition_varattnos)
func (c *Catalog) mapColumnAttnums(parent, partition *Relation, parentAttnums []int16) []int16 {
	result := make([]int16, len(parentAttnums))
	for i, parentAttnum := range parentAttnums {
		if parentAttnum == 0 {
			result[i] = 0 // expression column
			continue
		}
		if int(parentAttnum) > len(parent.Columns) {
			return nil
		}
		colName := parent.Columns[parentAttnum-1].Name
		partIdx, ok := partition.colByName[colName]
		if !ok {
			return nil // column not found
		}
		result[i] = partition.Columns[partIdx].AttNum
	}
	return result
}

// checkLikePartitionIndexes refuses, before LIKE ... INCLUDING INDEXES
// copies them, what DefineIndex refuses of the indexes it copies onto rel:
// one ordering with a pattern operator class under a nondeterministic
// collation, and on a partitioned rel, before 17 an exclusion constraint,
// and a unique index, primary key or exclusion constraint that does not
// hold rel's partition key.
//
// pg: src/backend/catalog/index.c:822 (REL_18_7) — index_create
// pg: src/backend/parser/parse_utilcmd.c — expandTableLikeClause (generateClonedIndexStmt)
// pg: src/backend/commands/indexcmds.c:725 (REL_16_16) — DefineIndex
// pg: src/backend/commands/indexcmds.c:982 (REL_18_7) — DefineIndex
func (c *Catalog) checkLikePartitionIndexes(rel *Relation, likeSources []likeSource) error {
	if c.installingSnapshot {
		return nil
	}
	// The table's own primary key is made first; a second, one a LIKE
	// copies, is refused.
	// pg: src/backend/catalog/index.c — index_check_primary_key
	hasPK := slices.ContainsFunc(c.consByRel[rel.OID], func(con *Constraint) bool { return con.Type == ConstraintPK })
	for _, ls := range likeSources {
		// A foreign table takes no index, so none is read.
		// pg: src/backend/parser/parse_utilcmd.c:1556 (REL_18_7) — expandTableLikeClause (RELKIND_FOREIGN_TABLE)
		if ls.opts&tableLikeIndexes == 0 || rel.RelKind == 'f' {
			continue
		}
		for _, idx := range c.indexesByRel[ls.rel.OID] {
			// generateClonedIndexStmt refuses an expression or predicate
			// that reads the whole row.
			// pg: src/backend/parser/parse_utilcmd.c — generateClonedIndexStmt
			if err := refuseWholeRowIndex(idx); err != nil {
				return err
			}
			if idx.IsPrimary {
				if hasPK {
					return errDuplicatePKey(rel.Name)
				}
				hasPK = true
			}
			// LIKE copies the index through generateClonedIndexStmt.
			// pg: src/backend/parser/parse_utilcmd.c — expandTableLikeClause
			if attnums := c.mapColumnAttnums(ls.rel, rel, idx.Columns); attnums != nil {
				colls, userOIDs := c.clonedKeyCollations(ls.rel, idx.Columns, idx.Collations, idx.UserCollationOIDs)
				if err := c.checkCopyPatternCollations(rel, idx, attnums, colls, userOIDs); err != nil {
					return err
				}
			}
			if rel.RelKind != 'p' {
				continue
			}
			con := c.constraints[idx.ConstraintOID]
			exclusion := con != nil && con.Type == ConstraintExclude
			if !idx.IsUnique && !exclusion {
				continue
			}
			if exclusion && !c.release.partitionedExclusion {
				return &Error{Code: CodeFeatureNotSupported,
					Message: fmt.Sprintf("cannot create exclusion constraints on partitioned table %q", rel.Name)}
			}
			attnums := c.mapColumnAttnums(ls.rel, rel, idx.Columns)
			if attnums == nil {
				continue
			}
			ix := partitionIndexKeys{
				attnums: indexKeyAttnums(idx, attnums),
				ops:     partitionKeyOps(con),
				am:      c.accessMethodByName[idx.AccessMethod],
			}
			if !exclusion {
				colls, userOIDs := c.clonedKeyCollations(ls.rel, idx.Columns, idx.Collations, idx.UserCollationOIDs)
				ix.colls = keyCollations(len(ix.attnums), colls, userOIDs)
			}
			if err := c.checkPartitionIndexKeys(rel, partitionKeyConstraintType(idx.IsPrimary, exclusion), ix); err != nil {
				return err
			}
		}
	}
	return nil
}

// cloneLikeIndexes clones indexes from a LIKE source relation to the new relation.
// PG names the cloned indexes using ChooseRelationName (which calls generateIndexName-like logic).
//
// pg: src/backend/commands/tablecmds.c — expandTableLikeClause (index cloning path)
// (pgddl helper — PG generates IndexStmt and calls DefineIndex; we clone directly)
func (c *Catalog) cloneLikeIndexes(schema *Schema, src, dst *Relation) {
	for _, idx := range c.indexesByRel[src.OID] {
		// Map source attnums to destination attnums by column name.
		dstAttnums := c.mapColumnAttnums(src, dst, idx.Columns)
		if dstAttnums == nil {
			continue
		}

		// Generate index (and backing constraint) name based on new table name
		// and column names, checking both relation/index and constraint namespaces.
		var colNames []string
		for _, attnum := range dstAttnums {
			if int(attnum) > 0 && int(attnum) <= len(dst.Columns) {
				colNames = append(colNames, dst.Columns[attnum-1].Name)
			}
		}
		var srcCon *Constraint
		if idx.ConstraintOID != 0 {
			srcCon = c.constraints[idx.ConstraintOID]
		}
		var idxName string
		if srcCon != nil {
			idxName = c.chooseConstraintAndIndexName(schema, dst, colNames, srcCon.Type)
		} else {
			idxName = generateIndexName(dst.Name, colNames, idx.IsPrimary)
			// Ensure uniqueness.
			for _, exists := schema.Indexes[idxName]; exists; _, exists = schema.Indexes[idxName] {
				idxName = idxName + "1"
			}
		}

		// Clone IndOption.
		var dstIndOption []int16
		if idx.IndOption != nil {
			dstIndOption = make([]int16, len(idx.IndOption))
			copy(dstIndOption, idx.IndOption)
		}

		// generateClonedIndexStmt leaves out a key column's collation that
		// is its type's default.
		likeCollations, likeUserCollOIDs := c.clonedKeyCollations(src, idx.Columns, cloneStringSlices(idx.Collations), slices.Clone(idx.UserCollationOIDs))

		cloneTablespace := idx.Tablespace
		if cloneTablespace == "" {
			cloneTablespace = normalizeTablespace(c.effectiveIndexTablespace("", dst))
		}
		newIdx := &Index{
			OID:               c.oidGen.Next(),
			Name:              idxName,
			Schema:            schema,
			RelOID:            dst.OID,
			Tablespace:        cloneTablespace,
			OwnerName:         dst.OwnerName,
			Columns:           dstAttnums,
			ColumnNames:       slices.Clone(idx.ColumnNames),
			IsUnique:          idx.IsUnique,
			IsPrimary:         idx.IsPrimary,
			AccessMethod:      idx.AccessMethod,
			NKeyColumns:       idx.NKeyColumns,
			WhereClause:       idx.WhereClause,
			IndOption:         dstIndOption,
			NullsNotDistinct:  idx.NullsNotDistinct,
			Exprs:             slices.Clone(idx.Exprs),
			OpClasses:         slices.Clone(idx.OpClasses),
			OpClassOptions:    slices.Clone(idx.OpClassOptions),
			Options:           slices.Clone(idx.Options),
			Collations:        likeCollations,
			UserCollationOIDs: likeUserCollOIDs,
			AnalyzedExprs:     slices.Clone(idx.AnalyzedExprs),
			AnalyzedWhere:     idx.AnalyzedWhere,
			writtenWholeRow:   idx.writtenWholeRow,
		}

		// If the source index backs a constraint, clone the constraint too.
		// pg: same logic as cloneIndexesToPartition — PK/UNIQUE/EXCLUDE constraints
		// are backed by indexes and must be cloned together.
		if am := c.accessMethodByName[newIdx.AccessMethod]; am != nil {
			c.recordDependency('i', newIdx.OID, 0, 'm', am.OID, 0, DepNormal)
		}
		c.recordOpClassDependencies('i', newIdx.OID, c.indexOpClassRefs(dst, dstAttnums, newIdx.NKeyColumns, newIdx.OpClasses), newIdx.AccessMethod)
		var srcIdxExtDeps []DepEntry
		for _, d := range c.deps {
			if d.ObjType == 'i' && d.ObjOID == idx.OID && d.DepType == DepNormal &&
				!(d.RefType == 'r' && d.RefOID == src.OID) {
				srcIdxExtDeps = append(srcIdxExtDeps, d)
			}
		}
		for _, d := range srcIdxExtDeps {
			c.recordDependency('i', newIdx.OID, 0, d.RefType, d.RefOID, d.RefSubID, DepNormal)
		}
		if srcCon != nil {
			conOID := c.oidGen.Next()
			conAttnums := c.mapColumnAttnums(src, dst, srcCon.Columns)
			if conAttnums == nil {
				conAttnums = dstAttnums
			}

			// PG generates a fresh index/constraint name via ChooseRelationName
			// when cloning LIKE indexes (avoiding collisions with existing
			// constraints such as PG 18 NOT NULL or copied CHECK constraints).
			conName := idxName

			newCon := &Constraint{
				OID:            conOID,
				Name:           conName,
				Type:           srcCon.Type,
				RelOID:         dst.OID,
				Namespace:      schema.OID,
				Columns:        conAttnums,
				IncludeColumns: c.mapColumnAttnums(src, dst, srcCon.IncludeColumns),
				IndexOID:       newIdx.OID,
				Deferrable:     srcCon.Deferrable,
				Deferred:       srcCon.Deferred,
				Validated:      true,
				ConIsLocal:     true,
				ExclOps:        slices.Clone(srcCon.ExclOps),
				ExclOpSchemas:  slices.Clone(srcCon.ExclOpSchemas),
				Period:         srcCon.Period,
			}

			newIdx.ConstraintOID = conOID
			c.registerConstraint(dst.OID, newCon)
			c.recordDependency('c', conOID, 0, 'r', dst.OID, 0, DepAuto)
			c.recordColumnDependencies('c', conOID, dst.OID, conAttnums, DepAuto)
			var srcConExtDeps []DepEntry
			for _, d := range c.deps {
				if d.ObjType == 'c' && d.ObjOID == srcCon.OID && d.DepType == DepNormal &&
					!(d.RefType == 'r' && d.RefOID == src.OID) {
					srcConExtDeps = append(srcConExtDeps, d)
				}
			}
			for _, d := range srcConExtDeps {
				c.recordDependency('c', conOID, 0, d.RefType, d.RefOID, d.RefSubID, DepNormal)
			}
		}

		c.registerIndex(schema, newIdx)
		c.recordDependency('i', newIdx.OID, 0, 'r', dst.OID, 0, DepAuto)
		c.recordColumnDependencies('i', newIdx.OID, dst.OID, dstAttnums, DepAuto)

		// Force NOT NULL on PK key columns; INCLUDE columns keep their nullability.
		if idx.IsPrimary {
			for _, attnum := range indexKeyAttnums(idx, dstAttnums) {
				if int(attnum) > 0 && int(attnum) <= len(dst.Columns) {
					dst.Columns[attnum-1].NotNull = true
					_ = c.ensureNotNullConstraint(schema, dst, dst.Columns[attnum-1], "")
				}
			}
		}
	}
}

// cloneLikeComments clones comments from a LIKE source relation to the new relation:
// its columns', its indexes' and the constraints LIKE copies under their names.
//
// pg: src/backend/commands/tablecmds.c — expandTableLikeClause (comment cloning)
// (pgddl helper)
func (c *Catalog) cloneLikeComments(src, dst *Relation, opts uint32) {
	// Note: PG does NOT clone the table-level comment — only column and index comments.

	// Clone column comments by matching column names.
	for _, srcCol := range src.Columns {
		comment, ok := c.comments[commentKey{ObjType: 'r', ObjOID: src.OID, SubID: srcCol.AttNum}]
		if !ok {
			continue
		}
		// Find corresponding column in dst by name.
		if dstIdx, ok := dst.colByName[srcCol.Name]; ok {
			dstAttNum := dst.Columns[dstIdx].AttNum
			c.comments[commentKey{ObjType: 'r', ObjOID: dst.OID, SubID: dstAttNum}] = comment
		}
	}

	// Clone index comments.
	for _, srcIdx := range c.indexesByRel[src.OID] {
		srcComment, ok := c.comments[commentKey{ObjType: 'i', ObjOID: srcIdx.OID, SubID: 0}]
		if !ok {
			continue
		}
		// Find corresponding cloned index in dst by matching column pattern.
		for _, dstIdx := range c.indexesByRel[dst.OID] {
			if len(dstIdx.Columns) == len(srcIdx.Columns) {
				match := true
				for i, srcAttnum := range srcIdx.Columns {
					if int(srcAttnum) > 0 && int(srcAttnum) <= len(src.Columns) {
						srcColName := src.Columns[srcAttnum-1].Name
						dstAttnum := dstIdx.Columns[i]
						if int(dstAttnum) <= 0 || int(dstAttnum) > len(dst.Columns) || dst.Columns[dstAttnum-1].Name != srcColName {
							match = false
							break
						}
					}
				}
				if match {
					c.comments[commentKey{ObjType: 'i', ObjOID: dstIdx.OID, SubID: 0}] = srcComment
					break
				}
			}
		}
	}

	// A constraint LIKE copies under its name takes its comment: a CHECK
	// constraint INCLUDING CONSTRAINTS copies, and from 18 a not-null
	// constraint, which LIKE always copies.
	// pg: src/backend/parser/parse_utilcmd.c:1149 (REL_12_22) — expandTableLikeClause (CHECK constraints' comments)
	// pg: src/backend/parser/parse_utilcmd.c:1284 (REL_18_7) — transformTableLikeClause (not-null constraints' comments)
	for _, srcCon := range c.consByRel[src.OID] {
		if srcCon.Type == ConstraintCheck && opts&tableLikeConstraints == 0 || srcCon.Type != ConstraintCheck && srcCon.Type != ConstraintNotNull {
			continue
		}
		comment, ok := c.comments[commentKey{ObjType: 'c', ObjOID: srcCon.OID}]
		if !ok {
			continue
		}
		for _, dstCon := range c.consByRel[dst.OID] {
			if dstCon.Type == srcCon.Type && dstCon.Name == srcCon.Name {
				c.comments[commentKey{ObjType: 'c', ObjOID: dstCon.OID}] = comment
				break
			}
		}
	}
}

func rawExprContainsSubLink(expr nodes.Node) bool {
	found := false
	nodes.Inspect(expr, func(n nodes.Node) bool {
		if found || n == nil {
			return false
		}
		if _, ok := n.(*nodes.SubLink); ok {
			found = true
			return false
		}
		return true
	})
	return found
}

// indexKeyAttnums returns the key part of attnums, a copy of idx's columns
// mapped to another relation: the included columns follow the keys.
func indexKeyAttnums(idx *Index, attnums []int16) []int16 {
	if idx.NKeyColumns > 0 && idx.NKeyColumns < len(attnums) {
		return attnums[:idx.NKeyColumns]
	}
	return attnums
}

// recordInheritedDefaultDeps records what the defaults rel's columns copied
// from parent depend on: PostgreSQL stores each copy as the child's own
// default, which a DROP ... CASCADE of a function it calls takes.
//
// pg: src/backend/commands/tablecmds.c — MergeAttributes, StoreAttrDefault
func (c *Catalog) recordInheritedDefaultDeps(rel, parent *Relation) {
	if parent == nil {
		return
	}
	for _, pcol := range parent.Columns {
		idx, ok := rel.colByName[pcol.Name]
		if !ok || pcol.Generated != 0 || pcol.DefaultAnalyzed == nil {
			continue
		}
		col := rel.Columns[idx]
		if col.HasDefault && col.Generated == 0 && col.DefaultAnalyzed == nil && col.Default == pcol.Default {
			col.DefaultAnalyzed = pcol.DefaultAnalyzed
			c.recordDependencyOnSingleRelExprForObject('r', rel.OID, int32(col.AttNum), pcol.DefaultAnalyzed, rel.OID, DepNormal, DepNormal)
		}
	}
}

// createTableConstraintOrder orders a CREATE TABLE's constraints as
// PostgreSQL makes them: the CHECK constraints its parents pass on, its own,
// then its primary key, its other key, unique and exclusion constraints in
// the order written, and its foreign keys.
//
// pg: src/backend/commands/tablecmds.c — DefineRelation
// pg: src/backend/parser/parse_utilcmd.c — transformIndexConstraints
func createTableConstraintOrder(defs []ConstraintDef) []ConstraintDef {
	rank := func(d ConstraintDef) int {
		switch d.Type {
		case ConstraintCheck:
			if d.Inherited {
				return 0
			}
			return 1
		case ConstraintPK:
			return 2
		case ConstraintUnique, ConstraintExclude:
			return 3
		case ConstraintFK:
			return 4
		}
		return 5
	}
	ordered := slices.Clone(defs)
	slices.SortStableFunc(ordered, func(a, b ConstraintDef) int { return rank(a) - rank(b) })
	return ordered
}

// addCreateTableNotNulls makes a new table's PostgreSQL 18 not-null
// constraints once its CHECK constraints exist: first those the statement
// writes, in order, a primary key column's last, then those only its
// parents pass on. A name the statement gives that a constraint of the
// table holds already is refused when the constraint is stored, as
// pg_constraint's unique index refuses it (23505); one only a parent gives
// is kept unless taken.
//
// pg: src/backend/catalog/heap.c — AddRelationNotNullConstraints
func (c *Catalog) addCreateTableNotNulls(schema *Schema, rel *Relation, columns []*Column, colDefs []ColumnDef, order []int) error {
	if !c.release.notNullConstraints {
		return nil
	}
	made := make(map[int]bool, len(columns))
	make1 := func(i int) error {
		col, cd := columns[i], colDefs[i]
		made[i] = true
		// A primary key's column becomes not-null with it.
		col.NotNull = true
		name := cd.NotNullConName
		if name != "" {
			c.yieldGuessedName(rel.OID, name)
			if c.constraintNamed(rel, name) != nil {
				return &Error{Code: CodeUniqueViolation,
					Message: `duplicate key value violates unique constraint "pg_constraint_conrelid_contypid_conname_index"`}
			}
		} else if !cd.NotNullLocal && cd.InheritedNNName != "" && c.checkConstraintNameFree(rel.OID, cd.InheritedNNName) == nil {
			name = cd.InheritedNNName
		}
		// pg: src/backend/catalog/heap.c:2617 (REL_18_7) — StoreRelNotNull
		if cd.NotNullNoInherit && rel.RelKind == 'p' && !c.installingSnapshot {
			return errPartitionedNoInheritNotNull()
		}
		if err := c.ensureNotNullConstraintWithInh(schema, rel, col, name, cd.NotNullLocal, cd.NotNullInhCount); err != nil {
			return err
		}
		c.setNotNullNoInherit(rel, col.AttNum, cd.NotNullNoInherit)
		return nil
	}
	for _, i := range order {
		if i < len(columns) && i < len(colDefs) && !made[i] {
			if err := make1(i); err != nil {
				return err
			}
		}
	}
	for i, col := range columns {
		if i < len(colDefs) && col.NotNull && !made[i] {
			if err := make1(i); err != nil {
				return err
			}
		}
	}
	return nil
}
