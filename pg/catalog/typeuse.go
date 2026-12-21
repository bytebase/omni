package catalog

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

// typeUses indexes what holds a value of each user-defined type: the types
// built over it (arrays, domains, ranges and multiranges), the relation
// columns of it, each in the order of its OID, the indexes whose expressions
// name a user-defined type, and the tables partitioned by an expression.
type typeUses struct {
	containers map[uint32][]uint32
	columns    map[uint32][]columnUse
	indexes    []indexUse
	keyed      []*Relation
}

// columnUse is a relation's column of a type.
type columnUse struct {
	rel *Relation
	col *Column
}

// indexUse is an index whose expressions or predicate record a dependency on
// the user-defined types in refs, with the name and type of each of its
// expression columns.
type indexUse struct {
	idx      *Index
	refs     map[uint32]bool
	colNames []string
	colTypes []uint32
}

// buildTypeUses reads the catalog's types and relations into a typeUses,
// standing in for the pg_depend entries find_composite_type_dependencies
// scans.
func (c *Catalog) buildTypeUses() *typeUses {
	u := &typeUses{containers: map[uint32][]uint32{}, columns: map[uint32][]columnUse{}}
	for _, oid := range slices.Sorted(maps.Keys(c.typeByOID)) {
		if oid < FirstNormalObjectId {
			continue
		}
		t := c.typeByOID[oid]
		switch {
		case t.Type == 'd':
			if dt := c.domainTypes[oid]; dt != nil {
				u.containers[dt.BaseTypeOID] = append(u.containers[dt.BaseTypeOID], oid)
			}
		case t.Type == 'r':
			if rt := c.rangeTypes[oid]; rt != nil {
				u.containers[rt.SubTypeOID] = append(u.containers[rt.SubTypeOID], oid)
				if rt.MultirangeOID != 0 {
					u.containers[oid] = append(u.containers[oid], rt.MultirangeOID)
				}
			}
		case t.Elem != 0 && t.Category == 'A':
			u.containers[t.Elem] = append(u.containers[t.Elem], oid)
		}
	}
	rels := slices.SortedFunc(maps.Values(c.relationByOID), func(a, b *Relation) int { return cmp.Compare(a.OID, b.OID) })
	for _, rel := range rels {
		for _, col := range rel.Columns {
			u.columns[col.TypeOID] = append(u.columns[col.TypeOID], columnUse{rel, col})
		}
		if rel.PartitionInfo != nil && len(rel.PartitionInfo.keyExprTypes) > 0 {
			u.keyed = append(u.keyed, rel)
		}
	}
	for _, oid := range slices.Sorted(maps.Keys(c.indexes)) {
		idx := c.indexes[oid]
		refs := map[uint32]bool{}
		for _, e := range idx.AnalyzedExprs {
			exprTypeRefs(e, refs)
		}
		exprTypeRefs(idx.AnalyzedWhere, refs)
		if len(refs) == 0 {
			continue
		}
		use := indexUse{idx: idx, refs: refs}
		next := 0
		for i, attnum := range idx.Columns {
			if attnum != 0 || next >= len(idx.AnalyzedExprs) {
				continue
			}
			if e := idx.AnalyzedExprs[next]; e != nil && i < len(idx.ColumnNames) {
				use.colNames = append(use.colNames, idx.ColumnNames[i])
				use.colTypes = append(use.colTypes, e.exprType())
			}
			next++
		}
		u.indexes = append(u.indexes, use)
	}
	return u
}

// exprTypeRefs adds to refs the user-defined types the expression records a
// dependency on: those of its constants, parameters, row constructors and
// relabeling or I/O coercions. A function call records only the function,
// not its result type.
//
// pg: src/backend/catalog/dependency.c — find_expr_references_walker
func exprTypeRefs(expr AnalyzedExpr, refs map[uint32]bool) {
	if expr == nil {
		return
	}
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		var oid uint32
		switch v := e.(type) {
		case *ConstExpr:
			oid = v.TypeOID
		case *ParamExpr:
			oid = v.ParamType
		case *RowExprQ:
			oid = v.ResultType
		case *RelabelExpr:
			oid = v.ResultType
		case *CoerceViaIOExpr:
			oid = v.ResultType
		}
		if oid >= FirstNormalObjectId {
			refs[oid] = true
		}
		return true
	})
}

// findCompositeTypeDependencies refuses to change typeOID, a relation's row
// type or a domain, while a relation that stores values stores one of it in
// a column, directly or inside an array, domain, range or another row type.
// A view's, composite type's or (before 14) foreign table's column of it
// only passes the question on to that relation's row type. orig is the
// relation whose row type changes, or nil when origTypeName names the
// domain that does.
//
// pg: src/backend/commands/tablecmds.c — find_composite_type_dependencies
func (c *Catalog) findCompositeTypeDependencies(typeOID uint32, orig *Relation, origTypeName string) error {
	return c.findCompositeTypeDependenciesWith(c.buildTypeUses(), typeOID, orig, origTypeName)
}

// findCompositeTypeDependenciesWith is findCompositeTypeDependencies over
// u. From 14 a partition key or index expression that yields any type the
// search passed through refuses the change too, as the partition bounds or
// the index store its values.
//
// pg: src/backend/commands/tablecmds.c — find_composite_type_dependencies, find_missing_composite_type_dependencies (14)
func (c *Catalog) findCompositeTypeDependenciesWith(u *typeUses, typeOID uint32, orig *Relation, origTypeName string) error {
	if typeOID == 0 {
		return nil
	}
	visited := map[uint32]bool{}
	if err := c.findCompositeTypeDependenciesIn(u, typeOID, orig, origTypeName, visited); err != nil {
		return err
	}
	if !c.release.rowTypeUsesWidened {
		return nil
	}
	for _, rel := range u.keyed {
		for _, t := range rel.PartitionInfo.keyExprTypes {
			if visited[t] {
				return typeUsedInExpr("table "+rel.Name, orig, origTypeName)
			}
		}
	}
	for _, oid := range slices.Sorted(maps.Keys(c.indexes)) {
		idx := c.indexes[oid]
		for _, e := range idx.AnalyzedExprs {
			if e != nil && visited[e.exprType()] {
				return typeUsedInExpr("index "+idx.Name, orig, origTypeName)
			}
		}
	}
	return nil
}

func (c *Catalog) findCompositeTypeDependenciesIn(u *typeUses, typeOID uint32, orig *Relation, origTypeName string, visited map[uint32]bool) error {
	if visited[typeOID] {
		return nil
	}
	visited[typeOID] = true
	for _, container := range u.containers[typeOID] {
		if err := c.findCompositeTypeDependenciesIn(u, container, orig, origTypeName, visited); err != nil {
			return err
		}
		// From 14 a domain's default that holds a value of the type refuses
		// the change.
		if dt := c.domainTypes[container]; dt != nil && dt.defaultTypeRefs[typeOID] && c.release.rowTypeUsesWidened {
			return typeUsedInExpr("type "+c.formatType(container, -1), orig, origTypeName)
		}
	}
	for _, use := range u.columns[typeOID] {
		rel := use.rel
		switch {
		case relKindHasStorage(rel.RelKind) || rel.RelKind == 'p' || rel.RelKind == 'f' && c.release.rowTypeUsesWidened:
			return typeUsedInColumn(rel.Name, use.col.Name, orig, origTypeName)
		case rel.RowTypeOID != 0 && rel.RowTypeOID != typeOID:
			if err := c.findCompositeTypeDependenciesIn(u, rel.RowTypeOID, orig, origTypeName, visited); err != nil {
				return err
			}
		}
	}
	// An index that records a dependency on the type as a whole stores it
	// when one of its expression columns is of the type; from 14 any use of
	// the type in its expressions or predicate refuses the change too.
	for _, use := range u.indexes {
		if !use.refs[typeOID] {
			continue
		}
		if i := slices.Index(use.colTypes, typeOID); i >= 0 {
			return typeUsedInColumn(use.idx.Name, use.colNames[i], orig, origTypeName)
		}
		if c.release.rowTypeUsesWidened {
			return typeUsedInExpr("index "+use.idx.Name, orig, origTypeName)
		}
	}
	// From 14 a partition key expression that names the type refuses it.
	if c.release.rowTypeUsesWidened {
		for _, rel := range u.keyed {
			if rel.PartitionInfo.keyTypeRefs[typeOID] {
				return typeUsedInExpr("table "+rel.Name, orig, origTypeName)
			}
		}
	}
	return nil
}

// relKindHasStorage reports whether a relation of the kind keeps rows of
// its own: a table, materialized view, TOAST table or sequence.
//
// pg: src/include/catalog/pg_class.h — RELKIND_HAS_STORAGE
func relKindHasStorage(relkind byte) bool {
	switch relkind {
	case 'r', 'm', 't', 'S', 'i':
		return true
	}
	return false
}

// typeUsedInColumn is the refusal find_composite_type_dependencies gives
// for a stored column of the type being changed.
//
// pg: src/backend/commands/tablecmds.c — report_type_used_in_column
func typeUsedInColumn(relName, colName string, orig *Relation, origTypeName string) error {
	var msg string
	switch {
	case origTypeName != "":
		msg = fmt.Sprintf("cannot alter type %q because column \"%s.%s\" uses it", origTypeName, relName, colName)
	case orig.RelKind == 'c':
		msg = fmt.Sprintf("cannot alter type %q because column \"%s.%s\" uses it", orig.Name, relName, colName)
	case orig.RelKind == 'f':
		msg = fmt.Sprintf("cannot alter foreign table %q because column \"%s.%s\" uses its row type", orig.Name, relName, colName)
	default:
		msg = fmt.Sprintf("cannot alter table %q because column \"%s.%s\" uses its row type", orig.Name, relName, colName)
	}
	return &Error{Code: CodeFeatureNotSupported, Message: msg}
}

// typeUsedInExpr is the refusal find_composite_type_dependencies gives for
// an object, described as obj, that holds a value of the type being changed
// in an expression.
//
// pg: src/backend/commands/tablecmds.c — report_type_used_in_expr
func typeUsedInExpr(obj string, orig *Relation, origTypeName string) error {
	var msg string
	switch {
	case origTypeName != "":
		msg = fmt.Sprintf("cannot alter type %q because %s uses it", origTypeName, obj)
	case orig.RelKind == 'c':
		msg = fmt.Sprintf("cannot alter type %q because %s uses it", orig.Name, obj)
	case orig.RelKind == 'f':
		msg = fmt.Sprintf("cannot alter foreign table %q because %s uses its row type", orig.Name, obj)
	default:
		msg = fmt.Sprintf("cannot alter table %q because %s uses its row type", orig.Name, obj)
	}
	return &Error{Code: CodeFeatureNotSupported, Message: msg}
}

// checkDomainRowsUnused refuses to check a domain's new constraint against
// the rows that hold it while one of them lies where no check reaches: in an
// array, range or other container column, or in a row type stored as
// another relation's column. A domain over the domain is looked through.
//
// pg: src/backend/commands/typecmds.c — get_rels_with_domain
func (c *Catalog) checkDomainRowsUnused(domainOID uint32) error {
	u := c.buildTypeUses()
	name := c.formatType(domainOID, -1)
	seen := map[uint32]bool{}
	var walk func(oid uint32) error
	walk = func(oid uint32) error {
		if seen[oid] {
			return nil
		}
		seen[oid] = true
		for _, container := range u.containers[oid] {
			if t := c.typeByOID[container]; t != nil && t.Type == 'd' {
				if err := walk(container); err != nil {
					return err
				}
				continue
			}
			if err := c.findCompositeTypeDependenciesWith(u, container, nil, name); err != nil {
				return err
			}
		}
		checked := map[uint32]bool{}
		for _, use := range u.columns[oid] {
			if checked[use.rel.OID] {
				continue
			}
			checked[use.rel.OID] = true
			if err := c.findCompositeTypeDependenciesWith(u, use.rel.RowTypeOID, nil, name); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(domainOID)
}
