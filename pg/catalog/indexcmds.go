package catalog

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Index represents an index on a relation.
type Index struct {
	OID              uint32
	Name             string
	Schema           *Schema
	RelOID           uint32
	Columns          []int16 // attnums (0 = expression column)
	IsUnique         bool
	IsPrimary        bool
	IsClustered      bool     // indisclustered
	IsReplicaIdent   bool     // indisreplident
	ConstraintOID    uint32   // 0 if standalone
	AccessMethod     string   // "btree" (default), "hash", "gist", "gin", "brin"
	Tablespace       string   // tablespace the index was created in, or "" for the default
	OwnerName        string   // role that owns the index
	NKeyColumns      int      // number of key columns (rest are INCLUDE); 0 = all are key
	WhereClause      string   // analyzed WHERE predicate text; empty = no partial index
	IndOption        []int16  // per-column flags: bit0=DESC, bit1=NULLS_FIRST
	NullsNotDistinct bool     // NULLS NOT DISTINCT for unique indexes
	Exprs            []string // deparsed expressions for expression columns (attnum=0)
	ColumnNames      []string // chosen per-column index attribute names (key + INCLUDE)
	// OpClasses holds, per key column, the operator class the statement
	// named, dotted when qualified, or "" for the default.
	OpClasses []string
	// OpClassOptions holds, per key column, the operator class parameters
	// rendered as pg_get_indexdef does (siglen='32'), or "" for none.
	OpClassOptions []string
	// Collations holds, per key column, the explicit COLLATE identifier parts
	// the statement named, or nil when omitted.
	Collations [][]string
	// UserCollationOIDs holds, per key column, the resolved user collation OID
	// (0 when omitted or a built-in collation).
	UserCollationOIDs []uint32
	AnalyzedExprs     []AnalyzedExpr
	AnalyzedWhere     AnalyzedExpr
	// writtenWholeRow marks an expression or predicate a snapshot keeps as
	// written (unknownOnSnapshot) that reads the whole row.
	writtenWholeRow bool
	// ParentIndexOID is the partitioned table's index this partition's index
	// is attached to, or 0. Such an index comes and goes with its parent.
	ParentIndexOID uint32
	// Options holds the index's storage parameters as pg_class.reloptions
	// states them, "name=value".
	Options []string
	// Invalid is indisvalid false: an index made ON ONLY a partitioned table
	// that has partitions, until each partition has a valid index attached
	// to it (validatePartitionedIndex).
	Invalid bool
}

// DefineIndex creates a new index on a relation.
//
// pg: src/backend/commands/indexcmds.c — DefineIndex
func (c *Catalog) DefineIndex(stmt *nodes.IndexStmt) error {
	rv := stmt.Relation
	// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (T_IndexStmt, RangeVarCallbackOwnsRelation)
	if c.protectedSystemCatalog(rv.Schemaname, rv.Relname) {
		return errSystemCatalog(rv.Relname)
	}
	schema, rel, err := c.findRelation(rv.Schemaname, rv.Relname)
	if err != nil {
		return err
	}

	// transformIndexStmt transforms the WHERE predicate, coercing it to
	// boolean, and then the expression elements, all before DefineIndex
	// checks the relation kind, the tablespace, the access method, the
	// storage parameters and the key columns: CREATE INDEX ON a(a) WHERE a,
	// where a is a whole-row reference to a table without a column a, is
	// 42804, not 42703.
	// pg: src/backend/parser/parse_utilcmd.c:2842 (REL_17_12) — transformIndexStmt
	// An expression or predicate naming what a snapshot may not hold is
	// kept as written, of no type the catalog knows; writtenRead holds the
	// columns those read.
	var analyzedWhere AnalyzedExpr
	var unknownWhere string
	var writtenRead []AnalyzedExpr
	if stmt.WhereClause != nil {
		analyzed, aErr := c.analyzeIndexExpr(stmt.WhereClause, clauseIndexWhere, rel)
		if aErr != nil && c.unknownOnSnapshot(aErr) {
			read, err := c.writtenReads(stmt.WhereClause, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.analyzeIndexExpr(n, clauseIndexWhere, rel)
			})
			if err != nil {
				return err
			}
			writtenRead = append(writtenRead, read...)
			unknownWhere = c.writtenText(stmt.WhereClause)
		} else if aErr != nil {
			return aErr
		} else {
			if !c.installingSnapshot {
				coerced, cerr := c.coerceToBoolean(analyzed, "WHERE")
				if cerr != nil {
					return cerr
				}
				analyzed = coerced
			}
			analyzedWhere = analyzed
		}
	}
	analyzedElems := make(map[*nodes.IndexElem]AnalyzedExpr)
	unknownElems := make(map[*nodes.IndexElem]bool)
	if stmt.IndexParams != nil {
		for _, item := range stmt.IndexParams.Items {
			if elem, ok := item.(*nodes.IndexElem); ok && elem.Name == "" && elem.Expr != nil {
				analyzed, aErr := c.analyzeIndexExpr(elem.Expr, clauseIndex, rel)
				if aErr != nil && c.unknownOnSnapshot(aErr) {
					read, err := c.writtenReads(elem.Expr, func(n nodes.Node) (AnalyzedExpr, error) {
						return c.analyzeIndexExpr(n, clauseIndex, rel)
					})
					if err != nil {
						return err
					}
					writtenRead = append(writtenRead, read...)
					unknownElems[elem] = true
					continue
				}
				if aErr != nil {
					return aErr
				}
				analyzedElems[elem] = analyzed
			}
		}
	}

	// The key and INCLUDE columns are counted before the relation's kind
	// is looked at.
	// pg: src/backend/commands/indexcmds.c:663 (REL_18_7) — DefineIndex
	nIndexParams := 0
	if stmt.IndexParams != nil {
		nIndexParams = len(stmt.IndexParams.Items)
	}
	nIncludeParams := 0
	if stmt.IndexIncludingParams != nil {
		nIncludeParams = len(stmt.IndexIncludingParams.Items)
	}
	if err := checkIndexColumnCount(nIndexParams + nIncludeParams); err != nil {
		return err
	}

	// Validate relation kind: indexes allowed on tables, partitioned tables, and matviews.
	// pg: src/backend/commands/indexcmds.c — DefineIndex (relkind check)
	if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'm' {
		return errWrongObjectType(rv.Relname, "a table or materialized view")
	}

	// pg: src/backend/commands/indexcmds.c — DefineIndex (partitioned:
	// stmt->concurrent is refused, even for a temporary table)
	if rel.RelKind == 'p' && stmt.Concurrent {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("cannot create index on partitioned table %q concurrently", rv.Relname)}
	}

	effectiveTablespace := c.effectiveIndexTablespace(stmt.TableSpace, rel)
	if err := c.checkIndexTablespace(effectiveTablespace, rel); err != nil {
		return err
	}

	// The access method, btree when none is named, and what it can build.
	am, err := c.indexAccessMethod(cmp.Or(stmt.AccessMethod, "btree"))
	if err != nil {
		return err
	}
	accessMethod := am.Name
	if err := c.checkIndexAMFeatures(am, stmt.Unique, nIncludeParams > 0, nIndexParams, false); err != nil {
		return err
	}

	// DefineIndex runs CheckPredicate before index_reloptions.
	// pg: src/backend/commands/indexcmds.c:895 (REL_17_12) — DefineIndex
	if analyzedWhere != nil && !c.installingSnapshot {
		if err := c.checkIndexPredicateImmutable(analyzedWhere); err != nil {
			return err
		}
	}
	// pg: src/backend/commands/indexcmds.c:903 (REL_17_12) — DefineIndex
	if err := c.validateRelOptions(stmt.Options, 'i', accessMethod); err != nil {
		return err
	}

	// Extract key column names/expressions and per-column options from IndexParams.
	var rawColNames []string
	var attnums []int16
	var indOption []int16
	var exprTexts []string // deparsed expressions for expression columns
	var analyzedExprs []AnalyzedExpr
	var exprColumns []int // the index column of each of analyzedExprs
	var opClasses []string
	var opClassOptions []string
	var collations [][]string
	var opClassRefs []opClassRef
	var opClassOptLists []*nodes.List // each key column's operator class parameters
	var userCollOIDs []uint32
	var keyUserCollOIDs []uint32
	// keyColls holds the collation each key column is indexed under; 0
	// stands for a built-in one a COLLATE clause names, which is
	// deterministic.
	var keyColls []uint32
	namedOpClass := false
	namedCollation := false
	if stmt.IndexParams != nil {
		for _, item := range stmt.IndexParams.Items {
			elem, ok := item.(*nodes.IndexElem)
			if !ok {
				continue
			}
			var opClassTypeOID uint32
			var elemColl uint32       // the column's collation
			var elemExpr AnalyzedExpr // an expression column's expression
			// collList is the COLLATE clause the key column takes.
			collList := elem.Collation
			if collList == nil {
				collList = &nodes.List{}
			}
			if elem.Name == "" {
				if elem.Expr == nil {
					attnums = append(attnums, 0)
					cname := elem.Indexcolname
					if cname == "" {
						cname = "expr"
					}
					rawColNames = append(rawColNames, cname)
				} else {
					analyzed := analyzedElems[elem]
					// Parenthesized simple column reference ((col)) is treated by
					// PostgreSQL's ComputeIndexAttrs as a plain attribute reference,
					// not an expression column, and so is one under COLLATE
					// clauses, ((col COLLATE x)), which takes the outermost
					// clause unless the element names its own. Whole-row Vars
					// (AttNum == 0) remain expression columns.
					// pg: src/backend/commands/indexcmds.c:2004 (REL_18_7) — ComputeIndexAttrs
					// A system column is resolved as any other, its operator
					// class too, and refused once every column is.
					if v := indexElemColumnVar(analyzed); v != nil && v.AttNum < 0 {
						attnums = append(attnums, v.AttNum)
						rawColNames = append(rawColNames, cmp.Or(elem.Indexcolname, SystemColumnName(v.AttNum)))
						opClassTypeOID = v.exprType()
					} else if v != nil {
						if cc := outermostCollateClause(elem.Expr); cc != nil && len(collList.Items) == 0 {
							collList = cc.Collname
						}
						ci := indexOfAttNum(rel, v.AttNum)
						if ci < 0 {
							return errUndefinedColumn("")
						}
						attnums = append(attnums, v.AttNum)
						cname := elem.Indexcolname
						if cname == "" {
							cname = rel.Columns[ci].Name
						}
						rawColNames = append(rawColNames, cname)
						opClassTypeOID = rel.Columns[ci].TypeOID
						elemColl = rel.Columns[ci].Collation
					} else {
						if !c.installingSnapshot && !unknownElems[elem] {
							if err := c.checkIndexExprImmutable(analyzed); err != nil {
								return err
							}
						}
						attnums = append(attnums, 0)
						cname := elem.Indexcolname
						if cname == "" {
							cname = figureIndexColname(elem.Expr)
						}
						rawColNames = append(rawColNames, cname)
						rte := c.buildRelationRTE(rel)
						if unknownElems[elem] {
							exprTexts = append(exprTexts, c.writtenText(elem.Expr))
						} else {
							exprTexts = append(exprTexts, c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, true))
						}
						analyzedExprs = append(analyzedExprs, analyzed)
						exprColumns = append(exprColumns, len(attnums)-1)
						if analyzed != nil {
							opClassTypeOID = analyzed.exprType()
							elemExpr = analyzed
						}
					}
				}
			} else {
				attnum, typeOID, err := indexColumn(rel, elem.Name)
				if err != nil {
					return err
				}
				attnums = append(attnums, attnum)
				cname := elem.Indexcolname
				if cname == "" {
					cname = elem.Name
				}
				rawColNames = append(rawColNames, cname)
				opClassTypeOID = typeOID
				if ci := indexOfAttNum(rel, attnum); ci >= 0 {
					elemColl = rel.Columns[ci].Collation
				}
			}

			var collParts []string
			var elemUserCollOID uint32
			if len(collList.Items) > 0 {
				_, collOID, err := c.resolveColumnCollation(collList, opClassTypeOID)
				if err != nil {
					return err
				}
				if collOID != 0 {
					userCollOIDs = append(userCollOIDs, collOID)
					elemUserCollOID = collOID
				}
				for _, part := range collList.Items {
					collParts = append(collParts, stringVal(part))
				}
				elemColl = collOID
			} else if elemExpr != nil && !c.installingSnapshot && c.typeCollation(opClassTypeOID) != 0 {
				// An expression of a collatable type whose inputs'
				// collations conflict derives none, and the index column
				// needs one: COLLATE has to name it.
				// pg: src/backend/commands/indexcmds.c:2106 (REL_18_7) — ComputeIndexAttrs
				coll, strength := c.derivedCollation(elemExpr)
				if strength == collateConflict {
					return &Error{Code: CodeIndeterminateCollation,
						Message: "could not determine which collation to use for index expression"}
				}
				elemColl = coll
			}
			keyColls = append(keyColls, elemColl)

			indOption = append(indOption, indexElemOption(elem))

			var opClass []string
			if elem.Opclass != nil {
				for _, part := range elem.Opclass.Items {
					opClass = append(opClass, stringVal(part))
				}
			}
			if len(opClass) > 0 {
				ref := opClassRef{
					schema:  strings.Join(opClass[:len(opClass)-1], "."),
					name:    opClass[len(opClass)-1],
					typeOID: opClassTypeOID,
				}
				if err := c.validateIndexOpClass(ref, am); err != nil {
					return err
				}
				opClassRefs = append(opClassRefs, ref)
			} else {
				// No opclass named: PostgreSQL still picks the default one for
				// the access method and column/expression type, and depends on it.
				if err := c.checkDefaultOpClass(am, opClassTypeOID); err != nil {
					return err
				}
				opClassRefs = append(opClassRefs, opClassRef{typeOID: opClassTypeOID})
			}
			// pg: src/backend/commands/indexcmds.c:2229 (REL_18_7) — ComputeIndexAttrs
			if err := c.checkIndexColumnOrdering(am, elem); err != nil {
				return err
			}
			if err := checkOpClassOptionNamespaces(elem.Opclassopts); err != nil {
				return err
			}
			opClassOptLists = append(opClassOptLists, elem.Opclassopts)
			opClasses = append(opClasses, strings.Join(opClass, "."))
			opClassOptions = append(opClassOptions, formatOpClassOptions(elem.Opclassopts))
			namedOpClass = namedOpClass || len(opClass) > 0
			collations = append(collations, collParts)
			keyUserCollOIDs = append(keyUserCollOIDs, elemUserCollOID)
			namedCollation = namedCollation || len(collParts) > 0
		}
	}
	if !namedOpClass {
		opClasses = nil
		opClassOptions = nil
	} else if !slices.ContainsFunc(opClassOptions, func(s string) bool { return s != "" }) {
		opClassOptions = nil
	}
	if !namedCollation {
		collations = nil
		keyUserCollOIDs = nil
	}

	nKeyColumns := len(attnums)

	// Process INCLUDE columns (IndexIncludingParams).
	// pg: src/backend/commands/indexcmds.c — ComputeIndexAttrs
	if stmt.IndexIncludingParams != nil {
		for _, item := range stmt.IndexIncludingParams.Items {
			elem, ok := item.(*nodes.IndexElem)
			if !ok {
				continue
			}
			if elem.Name == "" {
				return &Error{Code: CodeFeatureNotSupported,
					Message: "expressions are not supported in included columns"}
			}
			if elem.Collation != nil && len(elem.Collation.Items) > 0 {
				return errInvalidObjectDefinition("including column does not support a collation")
			}
			if elem.Opclass != nil && len(elem.Opclass.Items) > 0 {
				return errInvalidObjectDefinition("including column does not support an operator class")
			}
			if elem.Ordering != nodes.SORTBY_DEFAULT {
				return errInvalidObjectDefinition("including column does not support ASC/DESC options")
			}
			if elem.NullsOrdering != nodes.SORTBY_NULLS_DEFAULT {
				return errInvalidObjectDefinition("including column does not support NULLS FIRST/LAST options")
			}
			attnum, _, err := indexColumn(rel, elem.Name)
			if err != nil {
				return err
			}
			attnums = append(attnums, attnum)
			cname := elem.Indexcolname
			if cname == "" {
				cname = elem.Name
			}
			rawColNames = append(rawColNames, cname)
		}
	}

	if len(attnums) == 0 {
		return errInvalidParameterValue("index must specify at least one column")
	}

	// No column, expression or predicate may read a system column, which
	// the index could not keep up to date.
	// pg: src/backend/commands/indexcmds.c — DefineIndex
	if err := refuseSystemKeyColumns(refuseIndexSystemColumn, attnums); err != nil {
		return err
	}
	readsSystem := readsSystemColumn(analyzedWhere)
	for _, e := range analyzedElems {
		readsSystem = readsSystem || readsSystemColumn(e)
	}
	for _, e := range writtenRead {
		readsSystem = readsSystem || readsSystemColumn(e)
	}
	if readsSystem {
		return refuseIndexSystemColumn.error("")
	}

	chosenColNames := chooseIndexColumnNames(rawColNames)

	// A unique index on a partitioned table holds every partition key column,
	// and so do the copies it makes on partitioned partitions, which are
	// checked once the index is made.
	// pg: src/backend/commands/indexcmds.c:982 (REL_18_7) — DefineIndex
	var treeKeys *partitionIndexKeys
	treeKind := ""
	if stmt.Unique && rel.RelKind == 'p' && !c.installingSnapshot {
		kind := partitionKeyConstraintType(stmt.Primary, false)
		ix := partitionIndexKeys{
			attnums:    attnums[:nKeyColumns],
			colls:      keyCollations(nKeyColumns, collations, keyUserCollOIDs),
			noEquality: make([]*OpClass, len(opClassRefs)),
			am:         am,
		}
		for j, ref := range opClassRefs {
			ix.noEquality[j] = c.opClassWithoutEquality(ref, am)
		}
		if err := c.checkPartitionIndexKeys(rel, kind, ix); err != nil {
			return err
		}
		treeKeys, treeKind = &ix, kind
	}

	// A virtual generated column has no stored value to index, in a column
	// or through an expression or the predicate.
	if !c.installingSnapshot {
		exprs := slices.Concat(analyzedExprs, writtenRead)
		if analyzedWhere != nil {
			exprs = append(exprs, analyzedWhere)
		}
		if err := virtualIndexRefusal(rel, attnums, exprs, stmt.Primary, stmt.Isconstraint); err != nil {
			return err
		}
	}

	// Deparse the WHERE clause analyzed above.
	whereClause := unknownWhere
	if analyzedWhere != nil {
		rte := c.buildRelationRTE(rel)
		whereClause = c.DeparseExpr(analyzedWhere, []*RangeTableEntry{rte}, true)
	}

	// Auto-generate name if empty (ChooseRelationName over all chosen column names).
	name := stmt.Idxname
	if name == "" {
		suffix := "idx"
		cols := chosenColNames
		if stmt.Primary {
			suffix = "pkey"
			cols = nil
		}
		name = c.chooseRelationName(schema, rel.Name, strings.Join(cols, "_"), suffix)
	}

	// pg: src/backend/catalog/index.c:822 (REL_18_7) — index_create
	if !c.installingSnapshot {
		if err := c.checkPatternOpClassCollations(am, opClassRefs, keyColls); err != nil {
			return err
		}
	}

	// The name is a relation's of the schema, a table's, a sequence's or
	// an index's alike: index_create refuses it with 42P07, or with IF NOT
	// EXISTS skips the statement.
	// pg: src/backend/catalog/index.c:894 (REL_18_7) — index_create
	if _, held := relationNamespaceKind(schema, name); held {
		if stmt.IfNotExists {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", name))
			return nil
		}
		return errDuplicateTable(name)
	}
	// An expression's type must be one a table column could have: an
	// operator class takes a record, which an index may not store.
	// pg: src/backend/catalog/index.c:410 (REL_18_7) — ConstructTupleDescriptor
	for j, expr := range analyzedExprs {
		if expr == nil {
			continue
		}
		if err := c.checkAttributeType(chosenColNames[exprColumns[j]], expr.exprType(), false, nil, false); err != nil {
			return err
		}
	}
	// pg: src/backend/catalog/index.c — index_create (recordDependencyOnSingleRelExpr)
	for _, e := range append(slices.Clone(analyzedExprs), analyzedWhere) {
		if err := c.checkExprReferences(e); err != nil {
			return err
		}
	}
	if err := c.checkOpClassOptions(am, opClassRefs, opClassOptLists); err != nil {
		return err
	}
	idx := &Index{
		OID:               c.oidGen.Next(),
		Name:              name,
		Schema:            schema,
		RelOID:            rel.OID,
		Columns:           attnums,
		ColumnNames:       chosenColNames,
		IsUnique:          stmt.Unique,
		IsPrimary:         stmt.Primary,
		AccessMethod:      accessMethod,
		Tablespace:        normalizeTablespace(effectiveTablespace),
		OwnerName:         rel.OwnerName,
		NKeyColumns:       nKeyColumns,
		WhereClause:       whereClause,
		IndOption:         indOption,
		NullsNotDistinct:  stmt.Nulls_not_distinct,
		Exprs:             exprTexts,
		OpClasses:         opClasses,
		OpClassOptions:    opClassOptions,
		Options:           relOptionStrings(stmt.Options),
		Collations:        collations,
		UserCollationOIDs: keyUserCollOIDs,
		AnalyzedExprs:     analyzedExprs,
		AnalyzedWhere:     analyzedWhere,
		writtenWholeRow:   slices.ContainsFunc(writtenRead, hasWholeRowVar),
	}

	// The copies on rel's partitions are checked before the index is made:
	// PostgreSQL makes them in the same statement, which a refusal undoes.
	if rel.RelKind == 'p' && alterTableRecurse(rv) {
		if err := c.checkIndexPartitions(rel, idx); err != nil {
			return err
		}
		if err := c.checkPartitionCopies(rel, idx, treeKind, treeKeys, !c.release.indexClonedOntoPartitions); err != nil {
			return err
		}
	}
	c.registerIndex(schema, idx)
	// pg: index_create() — whole-relation dep + per-column deps
	c.recordDependency('i', idx.OID, 0, 'r', rel.OID, 0, DepAuto)
	for _, attnum := range attnums {
		if attnum != 0 { // 0 = expression column, no column dep
			c.recordDependency('i', idx.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
		}
	}
	// pg: index_create() — expressions and predicate depend AUTO on the
	// columns they read and NORMAL on everything else they reference.
	for _, e := range analyzedExprs {
		c.recordDependencyOnSingleRelExpr('i', idx.OID, e, rel.OID, DepNormal, DepAuto)
	}
	if analyzedWhere != nil {
		c.recordDependencyOnSingleRelExpr('i', idx.OID, analyzedWhere, rel.OID, DepNormal, DepAuto)
	}
	for _, e := range writtenRead {
		c.recordDependencyOnSingleRelExpr('i', idx.OID, e, rel.OID, DepNormal, DepAuto)
	}
	c.recordOpClassDependencies('i', idx.OID, opClassRefs, accessMethod)
	for _, collOID := range userCollOIDs {
		c.recordDependency('i', idx.OID, 0, 'L', collOID, 0, DepNormal)
	}
	if am := c.accessMethodByName[accessMethod]; am != nil {
		c.recordDependency('i', idx.OID, 0, 'm', am.OID, 0, DepNormal)
	}

	// Propagate index to existing partitions unless ON ONLY was specified;
	// then, if the table has partitions, the index is invalid.
	// pg: src/backend/commands/indexcmds.c — DefineIndex (partition recursion, INDEX_CREATE_INVALID)
	if rel.RelKind == 'p' && alterTableRecurse(rv) {
		return c.cloneIndexToPartitionTree(rel, idx)
	}
	if rel.RelKind == 'p' && len(c.findPartitionChildRelations(rel.OID)) > 0 {
		idx.Invalid = true
	}

	return nil
}

// checkDefaultOpClass refuses a key column of type typeOID that names no
// operator class when the access method has no default class for the type.
// An access method a statement made has the classes the catalog recorded; an
// extension's may have classes its modeled script leaves out.
//
// pg: src/backend/commands/indexcmds.c — ResolveOpClass (GetDefaultOpClass)
func (c *Catalog) checkDefaultOpClass(am *AccessMethod, typeOID uint32) error {
	if am == nil || typeOID == 0 {
		return nil
	}
	var missing bool
	if am.OID >= FirstNormalObjectId {
		missing = !c.snapshot && !c.installingSnapshot && !c.isExtensionMember(am.OID) && !c.accessMethodHasOpClass(am.OID)
	} else {
		missing = !c.hasDefaultOpClass(typeOID, am)
	}
	if !missing {
		return nil
	}
	return &Error{
		Code:    CodeUndefinedObject,
		Message: fmt.Sprintf("data type %s has no default operator class for access method %q", c.formatType(typeOID, -1), am.Name),
	}
}

// indexElemColumnVar returns the column an index element's analyzed
// expression reads, under any COLLATE clauses, when that is all it is; a
// whole-row reference is an expression.
//
// pg: src/backend/commands/indexcmds.c:2004 (REL_18_7) — ComputeIndexAttrs
func indexElemColumnVar(analyzed AnalyzedExpr) *VarExpr {
	for {
		ce, ok := analyzed.(*CollateExprQ)
		if !ok {
			break
		}
		analyzed = ce.Arg
	}
	if v, ok := analyzed.(*VarExpr); ok && v.LevelsUp == 0 && v.RangeIdx == 0 && v.AttNum != 0 {
		return v
	}
	return nil
}

// outermostCollateClause returns the outermost COLLATE clause of an index
// element's expression, under the casts to its own type that analysis
// drops, or nil when the expression is not one.
//
// pg: src/backend/parser/parse_coerce.c — coerce_type (a cast to the same type is no node)
func outermostCollateClause(expr nodes.Node) *nodes.CollateClause {
	for {
		switch n := expr.(type) {
		case *nodes.CollateClause:
			return n
		case *nodes.TypeCast:
			expr = n.Arg
		default:
			return nil
		}
	}
}

// checkPatternOpClassCollations refuses a key column that btree's
// text_pattern_ops, varchar_pattern_ops or bpchar_pattern_ops orders under a
// nondeterministic collation: their equality operator is text_eq, which
// under such a collation answers otherwise than their comparison function.
// PostgreSQL refuses those three classes alone; refs and colls hold each key
// column's operator class and collation.
//
// pg: src/backend/catalog/index.c:822 (REL_18_7) — index_create
func (c *Catalog) checkPatternOpClassCollations(am *AccessMethod, refs []opClassRef, colls []uint32) error {
	for i, ref := range refs {
		if i >= len(colls) || !c.collationNondeterministic(colls[i]) {
			continue
		}
		if name := c.builtinPatternOpClass(ref, am); name != "" {
			return &Error{Code: CodeFeatureNotSupported,
				Message: fmt.Sprintf("nondeterministic collations are not supported for operator class %q", name)}
		}
	}
	return nil
}

// builtinPatternOpClass returns the name of the operator class ref names
// when it is one of btree's text_pattern_ops, varchar_pattern_ops and
// bpchar_pattern_ops in pg_catalog, and "" for any other, an operator class
// of the same name that comes first on the search path among them.
//
// pg: src/backend/commands/indexcmds.c — ResolveOpClass
func (c *Catalog) builtinPatternOpClass(ref opClassRef, am *AccessMethod) string {
	if am == nil || am.OID != btreeAMOID {
		return ""
	}
	switch ref.name {
	case "text_pattern_ops", "varchar_pattern_ops", "bpchar_pattern_ops":
	default:
		return ""
	}
	switch ref.schema {
	case "pg_catalog":
		return ref.name
	case "":
		for _, nsOID := range c.searchPathWithCatalog() {
			if nsOID == PGCatalogNamespace {
				return ref.name
			}
			for _, opc := range c.opClasses {
				if opc.Schema == nsOID && opc.AMOID == am.OID && opc.Name == ref.name {
					return ""
				}
			}
		}
	}
	return ""
}

// collationNondeterministic reports whether oid is a collation CREATE
// COLLATION made with deterministic = false, itself or through FROM. Every
// collation PostgreSQL ships is deterministic.
//
// pg: src/backend/commands/collationcmds.c — DefineCollation
func (c *Catalog) collationNondeterministic(oid uint32) bool {
	if oid < FirstNormalObjectId {
		return false
	}
	for _, s := range c.schemas {
		for _, uc := range s.Collations {
			if uc == nil || uc.OID != oid {
				continue
			}
			def := strings.TrimSpace(resolveEffectiveCollationDefClause(c, uc.DefClause, 0))
			if !strings.HasPrefix(def, "(") || !strings.HasSuffix(def, ")") {
				return false
			}
			for _, item := range splitCollationDefItems(def[1 : len(def)-1]) {
				k, v, ok := strings.Cut(item, "=")
				if ok && strings.EqualFold(strings.TrimSpace(k), "deterministic") {
					return strings.EqualFold(unquoteCollationValue(strings.TrimSpace(v)), "false")
				}
			}
			return false
		}
	}
	return false
}

// checkIndexColumnCount refuses an index of more than INDEX_MAX_KEYS
// columns, its key and INCLUDE columns together.
//
// pg: src/backend/commands/indexcmds.c:663 (REL_18_7) — DefineIndex
func checkIndexColumnCount(n int) error {
	if n > INDEX_MAX_KEYS {
		return &Error{Code: CodeTooManyColumns,
			Message: fmt.Sprintf("cannot use more than %d columns in an index", INDEX_MAX_KEYS)}
	}
	return nil
}

// indexAccessMethod finds the access method an index is built with, as
// DefineIndex looks it up: rtree, which PostgreSQL no longer has, is gist
// when no access method has the name, and the messages that follow name
// gist.
//
// pg: src/backend/commands/indexcmds.c:843 (REL_18_7) — DefineIndex
func (c *Catalog) indexAccessMethod(name string) (*AccessMethod, error) {
	am := c.accessMethodByName[name]
	if am == nil && name == "rtree" {
		c.addWarning(codeNotice, `substituting access method "gist" for obsolete method "rtree"`)
		name = "gist"
		am = c.accessMethodByName[name]
	}
	if am == nil {
		if !c.snapshot {
			return nil, errUndefinedObject("access method", name)
		}
		am = &AccessMethod{Name: name, Type: 'i', OID: c.oidGen.Next()}
	}
	if am.Type != 'i' {
		return nil, &Error{Code: CodeInternalError,
			Message: fmt.Sprintf("access method %q is not of type INDEX", name)}
	}
	return am, nil
}

// checkIndexAMFeatures refuses an index its access method cannot build, as
// the method's handler answers: a unique index, INCLUDE columns, more than
// one key column, an exclusion constraint. An access method whose handler
// is not one of PostgreSQL's is not asked.
//
// pg: src/backend/commands/indexcmds.c:872 (REL_18_7) — DefineIndex
func (c *Catalog) checkIndexAMFeatures(am *AccessMethod, unique, include bool, keys int, exclusion bool) error {
	r, known := c.indexAMRoutine(am)
	if !known {
		return nil
	}
	refuse := func(what string) error {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("access method %q does not support %s", am.Name, what)}
	}
	switch {
	case unique && !r.canUnique:
		return refuse("unique indexes")
	case include && !r.canInclude:
		return refuse("included columns")
	case keys > 1 && !r.canMulticol:
		return refuse("multicolumn indexes")
	case exclusion && !r.canGetTuple:
		return refuse("exclusion constraints")
	}
	return nil
}

// checkIndexColumnOrdering refuses ASC, DESC, NULLS FIRST and NULLS LAST on
// a key column of an index whose access method does not order. An access
// method whose handler is not one of PostgreSQL's is not asked.
//
// pg: src/backend/commands/indexcmds.c:2229 (REL_18_7) — ComputeIndexAttrs
func (c *Catalog) checkIndexColumnOrdering(am *AccessMethod, elem *nodes.IndexElem) error {
	r, known := c.indexAMRoutine(am)
	if !known || r.canOrder {
		return nil
	}
	if elem.Ordering != nodes.SORTBY_DEFAULT {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("access method %q does not support ASC/DESC options", am.Name)}
	}
	if elem.NullsOrdering != nodes.SORTBY_NULLS_DEFAULT {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("access method %q does not support NULLS FIRST/LAST options", am.Name)}
	}
	return nil
}

// createIndexInternal creates an index internally (shared by CreateIndex and constraint auto-creation).
func (c *Catalog) createIndexInternal(schema *Schema, rel *Relation, name string, attnums []int16, nKeyCols int, accessMethod string, isUnique, isPrimary bool, constraintOID uint32) *Index {
	if nKeyCols <= 0 || nKeyCols > len(attnums) {
		nKeyCols = len(attnums)
	}
	// Default IndOption: all zeros (ASC NULLS LAST for btree) on key columns.
	indOption := make([]int16, nKeyCols)
	rawNames := make([]string, 0, len(attnums))
	for _, attnum := range attnums {
		if ci := indexOfAttNum(rel, attnum); ci >= 0 {
			rawNames = append(rawNames, rel.Columns[ci].Name)
		} else {
			rawNames = append(rawNames, "expr")
		}
	}

	idx := &Index{
		OID:           c.oidGen.Next(),
		Name:          name,
		Schema:        schema,
		RelOID:        rel.OID,
		Columns:       attnums,
		ColumnNames:   chooseIndexColumnNames(rawNames),
		IsUnique:      isUnique,
		IsPrimary:     isPrimary,
		ConstraintOID: constraintOID,
		AccessMethod:  accessMethod,
		OwnerName:     rel.OwnerName,
		NKeyColumns:   nKeyCols,
		IndOption:     indOption,
	}

	c.registerIndex(schema, idx)
	if am := c.accessMethodByName[idx.AccessMethod]; am != nil {
		c.recordDependency('i', idx.OID, 0, 'm', am.OID, 0, DepNormal)
	}
	c.recordOpClassDependencies('i', idx.OID, c.indexOpClassRefs(rel, attnums, nKeyCols, nil), idx.AccessMethod)
	// pg: index_create() — whole-relation dep + per-column deps
	c.recordDependency('i', idx.OID, 0, 'r', rel.OID, 0, DepAuto)
	for _, attnum := range attnums {
		if attnum != 0 {
			c.recordDependency('i', idx.OID, 0, 'r', rel.OID, int32(attnum), DepAuto)
		}
	}

	return idx
}

// indexOpClassRefs builds per-key-column operator-class references (including
// column types for default or overloaded operator-class lookup) for indexes
// constructed from resolved column attnums.
func (c *Catalog) indexOpClassRefs(rel *Relation, attnums []int16, nKeyColumns int, opClasses []string) []opClassRef {
	nKey := nKeyColumns
	if nKey <= 0 || nKey > len(attnums) {
		nKey = len(attnums)
	}
	refs := make([]opClassRef, 0, nKey)
	for i := 0; i < nKey; i++ {
		var ref opClassRef
		if i < len(opClasses) && opClasses[i] != "" {
			ref.schema, ref.name = "", opClasses[i]
			if dot := strings.LastIndexByte(opClasses[i], '.'); dot >= 0 {
				ref.schema, ref.name = opClasses[i][:dot], opClasses[i][dot+1:]
			}
		}
		if rel != nil && attnums[i] > 0 {
			if ci := indexOfAttNum(rel, attnums[i]); ci >= 0 {
				ref.typeOID = rel.Columns[ci].TypeOID
			}
		}
		refs = append(refs, ref)
	}
	return refs
}

// registerIndex adds an index to all catalog maps.
// opClassRef is one operator-class reference an index column made: the schema
// it named (empty when unqualified), its name, and the indexed type it must
// apply to (0 for an expression column).
type opClassRef struct {
	schema  string
	name    string
	typeOID uint32
}

// resolveOpClassOID finds the operator class a column reference names, the way
// PostgreSQL does: by schema (or the first on the search path), access method,
// and indexed type. It returns 0 when nothing matches.
//
// pg: src/backend/commands/opclasscmds.c — GetIndexOpClass
func (c *Catalog) resolveOpClassOID(ref opClassRef, amOID uint32) uint32 {
	// An index with no opclass for a column takes the default one for its
	// access method and type.
	// pg: src/backend/commands/indexcmds.c — GetDefaultOpClass
	if ref.name == "" {
		if ref.typeOID == 0 {
			return 0
		}
		if opc := c.opClassByKey[opClassKey{amOID: amOID, typeOID: ref.typeOID}]; opc != nil {
			return opc.OID
		}
		return 0
	}
	var best, byType uint32
	consider := func(oid uint32, opc *OpClass) {
		if opc.Name != ref.name || opc.AMOID != amOID {
			return
		}
		if ref.typeOID != 0 && opc.TypeOID == ref.typeOID {
			if byType == 0 || oid < byType {
				byType = oid
			}
			return
		}
		if best == 0 || oid < best {
			best = oid
		}
	}
	if ref.schema != "" {
		s := c.schemaByName[ref.schema]
		if s == nil {
			return 0
		}
		for oid, opc := range c.opClasses {
			if opc.Schema == s.OID {
				consider(oid, opc)
			}
		}
	} else {
		// An unqualified name resolves in the first schema on the search path
		// that holds it, as GetIndexOpClass does through OpclassnameGetOpcid.
		// Without a known column type (an expression element), a name match in
		// that schema is enough: it is the visible class.
		for _, nsOID := range c.searchPathWithCatalog() {
			schemaBest, schemaType := uint32(0), uint32(0)
			for oid, opc := range c.opClasses {
				if opc.Schema != nsOID || opc.Name != ref.name || opc.AMOID != amOID {
					continue
				}
				if schemaBest == 0 || oid < schemaBest {
					schemaBest = oid
				}
				if ref.typeOID != 0 && opc.TypeOID == ref.typeOID && (schemaType == 0 || oid < schemaType) {
					schemaType = oid
				}
			}
			if schemaType != 0 {
				return schemaType
			}
			if schemaBest != 0 {
				return schemaBest
			}
		}
	}
	if byType != 0 {
		return byType
	}
	return best
}

// recordOpClassDependencies records a NORMAL dependency of an index on each
// operator class its columns name, so dropping the operator class (or the
// extension that owns it) reports the index as a dependent.
//
// pg: src/backend/catalog/index.c — index_create (opclass dependencies)
func (c *Catalog) recordOpClassDependencies(objType byte, objOID uint32, refs []opClassRef, amName string) {
	am := c.accessMethodByName[amName]
	if am == nil {
		return
	}
	seen := map[uint32]bool{}
	for _, ref := range refs {
		oid := c.resolveOpClassOID(ref, am.OID)
		if oid == 0 || seen[oid] {
			continue
		}
		seen[oid] = true
		c.recordDependency(objType, objOID, 0, 'o', oid, 0, DepNormal)
	}
}

func (c *Catalog) registerIndex(schema *Schema, idx *Index) {
	c.indexes[idx.OID] = idx
	c.indexesByRel[idx.RelOID] = append(c.indexesByRel[idx.RelOID], idx)
	schema.Indexes[idx.Name] = idx
}

// removeIndex removes an index from all catalog maps and cleans up dependencies.
func (c *Catalog) removeIndex(schema *Schema, name string, idx *Index) {
	if idx == nil {
		return
	}
	var children []*Index
	for oid, child := range c.indexes {
		if child != nil && child.ParentIndexOID == idx.OID && oid != idx.OID {
			children = append(children, child)
		}
	}
	sort.Slice(children, func(i, j int) bool { return children[i].OID < children[j].OID })
	for _, child := range children {
		if c.indexes[child.OID] == child && child.Schema != nil {
			c.removeIndex(child.Schema, child.Name, child)
		}
	}

	delete(schema.Indexes, name)
	delete(c.indexes, idx.OID)

	// Remove from indexesByRel.
	list := c.indexesByRel[idx.RelOID]
	for i, x := range list {
		if x.OID == idx.OID {
			c.indexesByRel[idx.RelOID] = append(list[:i], list[i+1:]...)
			break
		}
	}

	c.removeComments('i', idx.OID)
	c.removeDepsOf('i', idx.OID)
	c.removeDepsOn('i', idx.OID)
	c.removeDepsOn('r', idx.OID)
}

// removeIndexesForRelation removes all indexes belonging to a relation.
func (c *Catalog) removeIndexesForRelation(relOID uint32, schema *Schema) {
	for _, idx := range c.indexesByRel[relOID] {
		delete(schema.Indexes, idx.Name)
		delete(c.indexes, idx.OID)
		c.removeComments('i', idx.OID)
		c.removeDepsOf('i', idx.OID)
		c.removeDepsOn('i', idx.OID)
		c.removeDepsOn('r', idx.OID)
	}
	delete(c.indexesByRel, relOID)
}

// indexColumn resolves the name of a key or INCLUDE column of an index on
// rel to its attribute number and type, as ComputeIndexAttrs does: a system
// column to its own, below zero, which refuseSystemKeyColumns refuses once
// every column is resolved.
//
// pg: src/backend/commands/indexcmds.c — ComputeIndexAttrs, DefineIndex
func indexColumn(rel *Relation, name string) (int16, uint32, error) {
	if idx, ok := rel.colByName[name]; ok {
		return rel.Columns[idx].AttNum, rel.Columns[idx].TypeOID, nil
	}
	if n := systemColumnAttNum(rel, name); n < 0 {
		return n, systemColumns[-n-1].typeOID, nil
	}
	return 0, 0, errUndefinedColumn(name)
}

// resolveKeyColumnNames resolves the key or INCLUDE column names of an index
// or of a constraint an index backs, a system column to its own attribute
// number (indexColumn).
func resolveKeyColumnNames(rel *Relation, names []string) ([]int16, error) {
	attnums := make([]int16, len(names))
	for i, name := range names {
		n, _, err := indexColumn(rel, name)
		if err != nil {
			return nil, err
		}
		attnums[i] = n
	}
	return attnums, nil
}

// refuseSystemKeyColumns refuses with refusal the first system column the
// key and INCLUDE columns of lists hold, once all are resolved.
func refuseSystemKeyColumns(refusal systemColumnRefusal, lists ...[]int16) error {
	for _, attnums := range lists {
		for _, n := range attnums {
			if n < 0 {
				return refusal.error(SystemColumnName(n))
			}
		}
	}
	return nil
}

// resolveColumnNames resolves column name strings to attnums. A system
// column, which PostgreSQL's lookup finds, is refused with refusal; with
// none, it is missing as any other name rel lacks.
func (c *Catalog) resolveColumnNames(rel *Relation, names []string, refusal systemColumnRefusal) ([]int16, error) {
	attnums := make([]int16, len(names))
	for i, name := range names {
		idx, ok := rel.colByName[name]
		if !ok {
			return nil, columnNotFound(rel, name, refusal)
		}
		attnums[i] = rel.Columns[idx].AttNum
	}
	return attnums, nil
}

// generateIndexName generates a default index name.
func generateIndexName(tableName string, columns []string, isPrimary bool) string {
	if isPrimary {
		return tableName + "_pkey"
	}
	return tableName + "_" + strings.Join(columns, "_") + "_idx"
}

// chooseIndexColumnNames implements PostgreSQL's ChooseIndexColumnNames,
// appending 1, 2, ... when two index columns (across key and INCLUDE columns)
// share the same base name.
//
// pg: src/backend/commands/indexcmds.c — ChooseIndexColumnNames
func chooseIndexColumnNames(raw []string) []string {
	out := make([]string, 0, len(raw))
	used := make(map[string]bool, len(raw))
	for _, base := range raw {
		if base == "" {
			base = "expr"
		}
		name := base
		for k := 1; used[name]; k++ {
			name = fmt.Sprintf("%s%d", base, k)
		}
		used[name] = true
		out = append(out, name)
	}
	return out
}

// figureIndexColname derives PostgreSQL's default column name for an index
// expression (e.g., whole-row (a) -> "a", lower(x) -> "lower", else "expr").
//
// pg: src/backend/parser/parse_target.c — FigureIndexColname
func figureIndexColname(node nodes.Node) string {
	switch n := node.(type) {
	case *nodes.ColumnRef:
		if n.Fields != nil && len(n.Fields.Items) > 0 {
			last := n.Fields.Items[len(n.Fields.Items)-1]
			if _, isStar := last.(*nodes.A_Star); isStar && len(n.Fields.Items) >= 2 {
				if s := stringVal(n.Fields.Items[len(n.Fields.Items)-2]); s != "" {
					return s
				}
			}
			if s := stringVal(last); s != "" {
				return s
			}
		}
	case *nodes.FuncCall:
		if n.Funcname != nil && len(n.Funcname.Items) > 0 {
			if s := stringVal(n.Funcname.Items[len(n.Funcname.Items)-1]); s != "" {
				return s
			}
		}
	case *nodes.TypeCast:
		return figureIndexColname(n.Arg)
	case *nodes.CollateClause:
		return figureIndexColname(n.Arg)
	}
	return "expr"
}

// chooseRelationName picks a name no relation of schema holds, built from
// name1[_name2]_label as makeObjectName builds it, truncated to 63 bytes, with
// 1, 2, ... appended to the label on collision.
//
// pg: src/backend/commands/indexcmds.c — ChooseRelationName, makeObjectName
func (c *Catalog) chooseRelationName(schema *Schema, name1, name2, label string) string {
	modlabel := label
	for pass := 1; ; pass++ {
		cand := makePGObjectName(name1, name2, modlabel)
		if _, relHeld := relationNamespaceKind(schema, cand); !relHeld {
			return cand
		}
		modlabel = fmt.Sprintf("%s%d", label, pass)
	}
}

// checkIndexExprImmutable refuses an index expression that calls a mutable
// function once the planner has simplified it.
//
// pg: src/backend/commands/indexcmds.c — CheckMutability
func (c *Catalog) checkIndexExprImmutable(expr AnalyzedExpr) error {
	mutable, err := c.indexExprMutable(expr)
	if err != nil {
		return err
	}
	if mutable {
		return errInvalidObjectDefinition("functions in index expression must be marked IMMUTABLE")
	}
	return nil
}

// checkIndexPredicateImmutable refuses an index predicate that calls a
// mutable function once the planner has simplified it.
//
// pg: src/backend/commands/indexcmds.c — CheckPredicate
func (c *Catalog) checkIndexPredicateImmutable(expr AnalyzedExpr) error {
	mutable, err := c.indexExprMutable(expr)
	if err != nil {
		return err
	}
	if mutable {
		return errInvalidObjectDefinition("functions in index predicate must be marked IMMUTABLE")
	}
	return nil
}

// indexExprMutable is plannedMutable as CREATE INDEX asks it, on the search
// path it sets from 17; err is the failure of a SQL function's body there.
//
// pg: src/backend/commands/indexcmds.c — DefineIndex (RestrictSearchPath)
func (c *Catalog) indexExprMutable(expr AnalyzedExpr) (bool, error) {
	m := newMutability(c)
	m.restricted = c.release.restrictedIndexSearchPath
	mutable := m.mutable1(expr)
	return mutable, m.err
}

// isProcMutable reports whether the function procOID is declared other than
// IMMUTABLE. A stand-in built from a signature whose volatility is not the
// server's (volatilityUnknown) is taken as immutable.
func (c *Catalog) isProcMutable(procOID uint32) bool {
	if procOID == 0 || c.volatilityUnknown(procOID) {
		return false
	}
	bp := c.procByOID[procOID]
	return bp != nil && bp.Volatile != 0 && bp.Volatile != 'i'
}

// builtinOpClasses maps (amName, opcName) to the input type OIDs registered in
// PostgreSQL 17's pg_catalog.pg_opclass.
var builtinOpClasses = map[[2]string][]uint32{
	{"brin", "bit_minmax_ops"}:               {1560},
	{"brin", "box_inclusion_ops"}:            {603},
	{"brin", "bpchar_bloom_ops"}:             {1042},
	{"brin", "bpchar_minmax_ops"}:            {1042},
	{"brin", "bytea_bloom_ops"}:              {17},
	{"brin", "bytea_minmax_ops"}:             {17},
	{"brin", "char_bloom_ops"}:               {18},
	{"brin", "char_minmax_ops"}:              {18},
	{"brin", "date_bloom_ops"}:               {1082},
	{"brin", "date_minmax_multi_ops"}:        {1082},
	{"brin", "date_minmax_ops"}:              {1082},
	{"brin", "float4_bloom_ops"}:             {700},
	{"brin", "float4_minmax_multi_ops"}:      {700},
	{"brin", "float4_minmax_ops"}:            {700},
	{"brin", "float8_bloom_ops"}:             {701},
	{"brin", "float8_minmax_multi_ops"}:      {701},
	{"brin", "float8_minmax_ops"}:            {701},
	{"brin", "inet_bloom_ops"}:               {869},
	{"brin", "inet_inclusion_ops"}:           {869},
	{"brin", "inet_minmax_multi_ops"}:        {869},
	{"brin", "inet_minmax_ops"}:              {869},
	{"brin", "int2_bloom_ops"}:               {21},
	{"brin", "int2_minmax_multi_ops"}:        {21},
	{"brin", "int2_minmax_ops"}:              {21},
	{"brin", "int4_bloom_ops"}:               {23},
	{"brin", "int4_minmax_multi_ops"}:        {23},
	{"brin", "int4_minmax_ops"}:              {23},
	{"brin", "int8_bloom_ops"}:               {20},
	{"brin", "int8_minmax_multi_ops"}:        {20},
	{"brin", "int8_minmax_ops"}:              {20},
	{"brin", "interval_bloom_ops"}:           {1186},
	{"brin", "interval_minmax_multi_ops"}:    {1186},
	{"brin", "interval_minmax_ops"}:          {1186},
	{"brin", "macaddr8_bloom_ops"}:           {774},
	{"brin", "macaddr8_minmax_multi_ops"}:    {774},
	{"brin", "macaddr8_minmax_ops"}:          {774},
	{"brin", "macaddr_bloom_ops"}:            {829},
	{"brin", "macaddr_minmax_multi_ops"}:     {829},
	{"brin", "macaddr_minmax_ops"}:           {829},
	{"brin", "name_bloom_ops"}:               {19},
	{"brin", "name_minmax_ops"}:              {19},
	{"brin", "numeric_bloom_ops"}:            {1700},
	{"brin", "numeric_minmax_multi_ops"}:     {1700},
	{"brin", "numeric_minmax_ops"}:           {1700},
	{"brin", "oid_bloom_ops"}:                {26},
	{"brin", "oid_minmax_multi_ops"}:         {26},
	{"brin", "oid_minmax_ops"}:               {26},
	{"brin", "pg_lsn_bloom_ops"}:             {3220},
	{"brin", "pg_lsn_minmax_multi_ops"}:      {3220},
	{"brin", "pg_lsn_minmax_ops"}:            {3220},
	{"brin", "range_inclusion_ops"}:          {3831},
	{"brin", "text_bloom_ops"}:               {25},
	{"brin", "text_minmax_ops"}:              {25},
	{"brin", "tid_bloom_ops"}:                {27},
	{"brin", "tid_minmax_multi_ops"}:         {27},
	{"brin", "tid_minmax_ops"}:               {27},
	{"brin", "time_bloom_ops"}:               {1083},
	{"brin", "time_minmax_multi_ops"}:        {1083},
	{"brin", "time_minmax_ops"}:              {1083},
	{"brin", "timestamp_bloom_ops"}:          {1114},
	{"brin", "timestamp_minmax_multi_ops"}:   {1114},
	{"brin", "timestamp_minmax_ops"}:         {1114},
	{"brin", "timestamptz_bloom_ops"}:        {1184},
	{"brin", "timestamptz_minmax_multi_ops"}: {1184},
	{"brin", "timestamptz_minmax_ops"}:       {1184},
	{"brin", "timetz_bloom_ops"}:             {1266},
	{"brin", "timetz_minmax_multi_ops"}:      {1266},
	{"brin", "timetz_minmax_ops"}:            {1266},
	{"brin", "uuid_bloom_ops"}:               {2950},
	{"brin", "uuid_minmax_multi_ops"}:        {2950},
	{"brin", "uuid_minmax_ops"}:              {2950},
	{"brin", "varbit_minmax_ops"}:            {1562},
	{"btree", "array_ops"}:                   {2277},
	{"btree", "bit_ops"}:                     {1560},
	{"btree", "bool_ops"}:                    {16},
	{"btree", "bpchar_ops"}:                  {1042},
	{"btree", "bpchar_pattern_ops"}:          {1042},
	{"btree", "bytea_ops"}:                   {17},
	{"btree", "char_ops"}:                    {18},
	{"btree", "cidr_ops"}:                    {869},
	{"btree", "date_ops"}:                    {1082},
	{"btree", "enum_ops"}:                    {3500},
	{"btree", "float4_ops"}:                  {700},
	{"btree", "float8_ops"}:                  {701},
	{"btree", "inet_ops"}:                    {869},
	{"btree", "int2_ops"}:                    {21},
	{"btree", "int4_ops"}:                    {23},
	{"btree", "int8_ops"}:                    {20},
	{"btree", "interval_ops"}:                {1186},
	{"btree", "jsonb_ops"}:                   {3802},
	{"btree", "macaddr8_ops"}:                {774},
	{"btree", "macaddr_ops"}:                 {829},
	{"btree", "money_ops"}:                   {790},
	{"btree", "multirange_ops"}:              {4537},
	{"btree", "name_ops"}:                    {19},
	{"btree", "numeric_ops"}:                 {1700},
	{"btree", "oid_ops"}:                     {26},
	{"btree", "oidvector_ops"}:               {30},
	{"btree", "pg_lsn_ops"}:                  {3220},
	{"btree", "range_ops"}:                   {3831},
	{"btree", "record_image_ops"}:            {2249},
	{"btree", "record_ops"}:                  {2249},
	{"btree", "text_ops"}:                    {25},
	{"btree", "text_pattern_ops"}:            {25},
	{"btree", "tid_ops"}:                     {27},
	{"btree", "time_ops"}:                    {1083},
	{"btree", "timestamp_ops"}:               {1114},
	{"btree", "timestamptz_ops"}:             {1184},
	{"btree", "timetz_ops"}:                  {1266},
	{"btree", "tsquery_ops"}:                 {3615},
	{"btree", "tsvector_ops"}:                {3614},
	{"btree", "uuid_ops"}:                    {2950},
	{"btree", "varbit_ops"}:                  {1562},
	{"btree", "varchar_ops"}:                 {25},
	{"btree", "varchar_pattern_ops"}:         {25},
	{"btree", "xid8_ops"}:                    {5069},
	{"gin", "array_ops"}:                     {2277},
	{"gin", "jsonb_ops"}:                     {3802},
	{"gin", "jsonb_path_ops"}:                {3802},
	{"gin", "tsvector_ops"}:                  {3614},
	{"gist", "box_ops"}:                      {603},
	{"gist", "circle_ops"}:                   {718},
	{"gist", "inet_ops"}:                     {869},
	{"gist", "multirange_ops"}:               {4537},
	{"gist", "point_ops"}:                    {600},
	{"gist", "poly_ops"}:                     {604},
	{"gist", "range_ops"}:                    {3831},
	{"gist", "tsquery_ops"}:                  {3615},
	{"gist", "tsvector_ops"}:                 {3614},
	{"hash", "aclitem_ops"}:                  {1033},
	{"hash", "array_ops"}:                    {2277},
	{"hash", "bool_ops"}:                     {16},
	{"hash", "bpchar_ops"}:                   {1042},
	{"hash", "bpchar_pattern_ops"}:           {1042},
	{"hash", "bytea_ops"}:                    {17},
	{"hash", "char_ops"}:                     {18},
	{"hash", "cid_ops"}:                      {29},
	{"hash", "cidr_ops"}:                     {869},
	{"hash", "date_ops"}:                     {1082},
	{"hash", "enum_ops"}:                     {3500},
	{"hash", "float4_ops"}:                   {700},
	{"hash", "float8_ops"}:                   {701},
	{"hash", "inet_ops"}:                     {869},
	{"hash", "int2_ops"}:                     {21},
	{"hash", "int4_ops"}:                     {23},
	{"hash", "int8_ops"}:                     {20},
	{"hash", "interval_ops"}:                 {1186},
	{"hash", "jsonb_ops"}:                    {3802},
	{"hash", "macaddr8_ops"}:                 {774},
	{"hash", "macaddr_ops"}:                  {829},
	{"hash", "multirange_ops"}:               {4537},
	{"hash", "name_ops"}:                     {19},
	{"hash", "numeric_ops"}:                  {1700},
	{"hash", "oid_ops"}:                      {26},
	{"hash", "oidvector_ops"}:                {30},
	{"hash", "pg_lsn_ops"}:                   {3220},
	{"hash", "range_ops"}:                    {3831},
	{"hash", "record_ops"}:                   {2249},
	{"hash", "text_ops"}:                     {25},
	{"hash", "text_pattern_ops"}:             {25},
	{"hash", "tid_ops"}:                      {27},
	{"hash", "time_ops"}:                     {1083},
	{"hash", "timestamp_ops"}:                {1114},
	{"hash", "timestamptz_ops"}:              {1184},
	{"hash", "timetz_ops"}:                   {1266},
	{"hash", "uuid_ops"}:                     {2950},
	{"hash", "varchar_ops"}:                  {25},
	{"hash", "varchar_pattern_ops"}:          {25},
	{"hash", "xid8_ops"}:                     {5069},
	{"hash", "xid_ops"}:                      {28},
	{"spgist", "box_ops"}:                    {603},
	{"spgist", "inet_ops"}:                   {869},
	{"spgist", "kd_point_ops"}:               {600},
	{"spgist", "poly_ops"}:                   {604},
	{"spgist", "quad_point_ops"}:             {600},
	{"spgist", "range_ops"}:                  {3831},
	{"spgist", "text_ops"}:                   {25},
}

func (c *Catalog) opClassAcceptsType(attrTypeOID, opcTypeOID uint32) bool {
	if attrTypeOID == 0 || opcTypeOID == 0 {
		return true
	}
	return c.IsBinaryCoercible(attrTypeOID, opcTypeOID)
}

// builtinOpClassOptions returns the parameters the options support
// function of pg_catalog's operator class opcName of amName defines, with
// their bounds, and whether the class has such a function: gist's
// tsvector_ops (13+) and brin's minmax_multi and bloom classes (14+). No
// other class of pg_catalog's has one.
//
// pg: src/include/catalog/pg_amproc.dat
// pg: src/backend/utils/adt/tsgistidx.c — gtsvector_options (SIGLEN_MAX is GISTMaxIndexKeySize)
// pg: src/backend/access/brin/brin_minmax_multi.c — brin_minmax_multi_options
// pg: src/backend/access/brin/brin_bloom.c — brin_bloom_options
func builtinOpClassOptions(amName, opcName string) (map[string]relOptSpec, bool) {
	switch amName {
	case "brin":
		if strings.HasSuffix(opcName, "_minmax_multi_ops") {
			return map[string]relOptSpec{
				"values_per_range": {typ: relOptInt, minInt: 8, maxInt: 256},
			}, true
		}
		if strings.HasSuffix(opcName, "_bloom_ops") {
			return map[string]relOptSpec{
				"n_distinct_per_range": {typ: relOptReal, minReal: -1, maxReal: math.MaxInt32},
				"false_positive_rate":  {typ: relOptReal, minReal: 0.0001, maxReal: 0.25},
			}, true
		}
	case "gist":
		if opcName == "tsvector_ops" {
			return map[string]relOptSpec{
				"siglen": {typ: relOptInt, minInt: 1, maxInt: 2024},
			}, true
		}
	}
	return nil, false
}

// checkOpClassOptionNamespaces refuses an operator class parameter written
// with a namespace, as transformRelOptions does when ComputeIndexAttrs
// reads an element's parameters, last of all it reads of the element.
//
// pg: src/backend/commands/indexcmds.c:2264 (REL_18_7) — ComputeIndexAttrs
// pg: src/backend/access/common/reloptions.c — transformRelOptions
func checkOpClassOptionNamespaces(opts *nodes.List) error {
	if opts == nil {
		return nil
	}
	for _, item := range opts.Items {
		if d, ok := item.(*nodes.DefElem); ok && d.Defnamespace != "" {
			return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter namespace %q", d.Defnamespace))
		}
	}
	return nil
}

// checkOpClassOptions validates each key column's operator class
// parameters, opts, against the options support function of its class,
// refs, as index_create does once the index is made, after its name is
// found free: a class without one takes none, and each parameter, in the
// order written, has to be one the function defines, given once, with a
// value inside its bounds. A class a statement or an extension made is not
// asked: the catalog does not know its options function.
//
// pg: src/backend/catalog/index.c:1251 (REL_18_7) — index_create
// pg: src/backend/access/index/indexam.c — index_opclass_options
// pg: src/backend/access/common/reloptions.c — parseRelOptionsInternal
func (c *Catalog) checkOpClassOptions(am *AccessMethod, refs []opClassRef, opts []*nodes.List) error {
	if am == nil || am.OID >= FirstNormalObjectId || c.snapshot || c.installingSnapshot {
		return nil
	}
	for i, list := range opts {
		if list == nil || len(list.Items) == 0 || i >= len(refs) || c.resolveOpClassOID(refs[i], am.OID) != 0 {
			continue
		}
		specs, has := builtinOpClassOptions(am.Name, refs[i].name)
		if !has {
			return errInvalidParameterValue(fmt.Sprintf("operator class %s has no options", quoteIdentifier(refs[i].name)))
		}
		seen := make(map[string]bool, len(list.Items))
		for _, item := range list.Items {
			d, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			key := strings.ToLower(d.Defname)
			spec, known := specs[key]
			if !known {
				return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter %q", d.Defname))
			}
			if seen[key] {
				return errInvalidParameterValue(fmt.Sprintf("parameter %q specified more than once", d.Defname))
			}
			seen[key] = true
			if err := validateRelOptValue(d, spec); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateIndexOpClass validates an explicit operator class (and any operator
// class parameters) on an index element.
//
// pg: src/backend/commands/indexcmds.c — ResolveOpClass
func (c *Catalog) validateIndexOpClass(ref opClassRef, am *AccessMethod) error {
	if am == nil {
		return nil
	}
	if ref.schema != "" {
		if c.schemaByName[ref.schema] == nil {
			return errUndefinedSchema(ref.schema)
		}
	}
	if c.snapshot || c.installingSnapshot {
		return nil
	}
	if am.OID >= FirstNormalObjectId && c.isExtensionMember(am.OID) && !c.accessMethodHasOpClass(am.OID) {
		// An extension's operator classes may be missing from its modeled
		// script; an access method created directly has exactly the classes
		// this catalog recorded.
		return nil
	}

	collectInNamespace := func(nsOID uint32) []uint32 {
		var types []uint32
		for _, opc := range c.opClasses {
			if opc.Schema == nsOID && opc.AMOID == am.OID && opc.Name == ref.name {
				types = append(types, opc.TypeOID)
			}
		}
		if nsOID == PGCatalogNamespace && am.OID < FirstNormalObjectId {
			types = append(types, builtinOpClasses[[2]string{am.Name, ref.name}]...)
		}
		return types
	}

	var matchedTypes []uint32
	if ref.schema != "" {
		s := c.schemaByName[ref.schema]
		matchedTypes = collectInNamespace(s.OID)
	} else {
		for _, nsOID := range c.searchPathWithCatalog() {
			matchedTypes = collectInNamespace(nsOID)
			if len(matchedTypes) > 0 {
				break
			}
		}
	}
	if len(matchedTypes) == 0 {
		return errUndefinedObject("operator class", fmt.Sprintf("%s for access method %s", ref.name, am.Name))
	}
	if ref.typeOID != 0 {
		okType := false
		for _, opcType := range matchedTypes {
			if c.opClassAcceptsType(ref.typeOID, opcType) {
				okType = true
				break
			}
		}
		if !okType {
			return errDatatypeMismatch(fmt.Sprintf("operator class %q does not accept data type %s",
				ref.name, c.formatType(ref.typeOID, -1)))
		}
	}
	return nil
}

// formatOpClassOptions renders an index element's operator class parameters
// as pg_get_indexdef does: name='value', comma separated.
func formatOpClassOptions(opts *nodes.List) string {
	if opts == nil || len(opts.Items) == 0 {
		return ""
	}
	parts := make([]string, 0, len(opts.Items))
	for _, item := range opts.Items {
		de, ok := item.(*nodes.DefElem)
		if !ok || de == nil {
			continue
		}
		parts = append(parts, quoteIdentifier(de.Defname)+"="+quoteLiteral(relOptionValueText(de.Arg)))
	}
	return strings.Join(parts, ", ")
}

// relOptionValueText renders an option value as PostgreSQL stores it in
// reloptions; a bare option name stands for true.
func relOptionValueText(arg nodes.Node) string {
	switch v := arg.(type) {
	case nil:
		return "true"
	case *nodes.Integer:
		return strconv.FormatInt(v.Ival, 10)
	case *nodes.Float:
		return v.Fval
	case *nodes.Boolean:
		return strconv.FormatBool(v.Boolval)
	case *nodes.String:
		return v.Str
	case *nodes.TypeName:
		_, n := typeNameParts(v)
		return n
	case *nodes.A_Const:
		return relOptionValueText(v.Val)
	}
	return fmt.Sprintf("%v", arg)
}

// indexElemOption is the indoption of the index column elem makes: DESC,
// which implies NULLS FIRST unless NULLS LAST is written, and NULLS FIRST.
//
// pg: src/backend/commands/indexcmds.c — ComputeIndexAttrs (colOptionP)
func indexElemOption(elem *nodes.IndexElem) int16 {
	var opt int16
	if elem.Ordering == nodes.SORTBY_DESC {
		opt |= 1 // INDOPTION_DESC
		if elem.NullsOrdering != nodes.SORTBY_NULLS_LAST {
			opt |= 2 // INDOPTION_NULLS_FIRST
		}
	} else if elem.NullsOrdering == nodes.SORTBY_NULLS_FIRST {
		opt |= 2 // INDOPTION_NULLS_FIRST
	}
	return opt
}
