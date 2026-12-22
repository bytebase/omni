package catalog

import (
	"fmt"
	"slices"
)

// FirstUnpinnedObjectId is the first OID initdb gives an object it does not
// pin. PostgreSQL 18 reads an OID at or above it as user-defined when it
// checks a virtual generated column.
//
// pg: src/include/access/transam.h — FirstUnpinnedObjectId
const FirstUnpinnedObjectId uint32 = 12000

// checkAttributeType refuses a type a column, a composite type's attribute
// or a stored expression cannot have, as CheckAttributeType does: a
// pseudo-type; a composite type that would contain one of containing, the
// row types the value is made a member of; and, through a domain's base
// type, a composite's attributes, a range's subtype, a multirange's range
// and an array's element, any of those. attname is the column's name, or ""
// for an expression. noCollation says the value derived no collation, which
// a collatable type cannot have; it reaches a domain's base type and an
// array's element, and not a composite's attributes or a range's subtype,
// which have their own. virtual says the column is a virtual generated one,
// which cannot have a domain type or any other user-defined type.
//
// A shell type, which the catalog keeps as an undefined pseudo-type, is
// not refused here: typenameType refuses it with another code. A shell a
// snapshot holds for its server's base type (refusedShell) is checked as
// that type.
//
// pg: src/backend/catalog/heap.c:555 (REL_18_7) — CheckAttributeType
func (c *Catalog) checkAttributeType(attname string, typeOID uint32, noCollation bool, containing []uint32, virtual bool) error {
	w := attributeTypeCheck{c: c, virtual: virtual}
	return w.check(attname, typeOID, noCollation, containing)
}

// attributeTypeCheck is one checkAttributeType call. checked holds the
// composite types whose attributes it has found valid, so a type that
// several attributes share is walked once rather than once per path to it,
// which composites of composites would make exponential. Skipping it again
// answers as walking it would: the walk of its attributes does not depend on
// the path, since containing grows only by the composites on the path, and
// one of those inside its attributes would have been a cycle the first walk
// refused.
type attributeTypeCheck struct {
	c       *Catalog
	virtual bool
	checked map[uint32]bool
}

func (w *attributeTypeCheck) check(attname string, typeOID uint32, noCollation bool, containing []uint32) error {
	c, virtual := w.c, w.virtual
	bt := c.typeByOID[typeOID]
	if bt == nil || c.refusedShell(bt) {
		return nil
	}
	switch elem := c.elementType(typeOID); {
	case bt.Type == 'p':
		if attname == "" {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("expression has pseudo-type %s", c.formatType(typeOID, -1))}
		}
		return &Error{Code: CodeInvalidTableDefinition,
			Message: fmt.Sprintf("column %q has pseudo-type %s", attname, c.formatType(typeOID, -1))}
	case bt.Type == 'd':
		if virtual {
			return &Error{Code: CodeFeatureNotSupported,
				Message: fmt.Sprintf("virtual generated column %q cannot have a domain type", attname)}
		}
		if err := w.check(attname, c.getBaseType(typeOID), noCollation, containing); err != nil {
			return err
		}
	case bt.Type == 'c':
		if slices.Contains(containing, typeOID) {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("composite type %s cannot be made a member of itself", c.formatType(typeOID, -1))}
		}
		if rel := c.relationByOID[bt.RelID]; rel != nil && !w.checked[typeOID] {
			containing = append(slices.Clip(containing), typeOID)
			for _, col := range rel.Columns {
				if err := w.check(col.Name, col.TypeOID, false, containing); err != nil {
					return err
				}
			}
			if w.checked == nil {
				w.checked = make(map[uint32]bool)
			}
			w.checked[typeOID] = true
		}
	case bt.Type == 'r':
		if err := w.check(attname, c.rangeSubtype(typeOID), false, containing); err != nil {
			return err
		}
	case bt.Type == 'm':
		if err := w.check(attname, c.multirangeRange(typeOID), false, containing); err != nil {
			return err
		}
	case elem != 0:
		if err := w.check(attname, elem, noCollation, containing); err != nil {
			return err
		}
	}
	if virtual && typeOID >= FirstUnpinnedObjectId {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("virtual generated column %q cannot have a user-defined type", attname)}
	}
	if noCollation && c.typeCollation(typeOID) != 0 {
		if attname == "" {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("no collation was derived for expression with collatable type %s", c.formatType(typeOID, -1))}
		}
		return &Error{Code: CodeInvalidTableDefinition,
			Message: fmt.Sprintf("no collation was derived for column %q with collatable type %s", attname, c.formatType(typeOID, -1))}
	}
	return nil
}

// checkAttributeNamesTypes refuses the columns a new relation of relkind
// cannot have, as CheckAttributeNamesTypes does once the relation's columns
// are built: one named as a system column, in a relation that has system
// columns, and one whose type checkAttributeType refuses. virtual reports
// whether the column at an index is a virtual generated one.
//
// pg: src/backend/catalog/heap.c:455 (REL_18_7) — CheckAttributeNamesTypes
func (c *Catalog) checkAttributeNamesTypes(columns []*Column, relkind byte, virtual func(int) bool) error {
	if relkind != 'v' && relkind != 'c' {
		for _, col := range columns {
			if isSystemColumnName(col.Name) {
				return &Error{Code: CodeDuplicateColumn,
					Message: fmt.Sprintf("column name %q conflicts with a system column name", col.Name)}
			}
		}
	}
	for i, col := range columns {
		if err := c.checkAttributeType(col.Name, col.TypeOID, false, nil, virtual != nil && virtual(i)); err != nil {
			return err
		}
	}
	return nil
}

// checkVirtualGeneratedSecurity refuses a virtual column's generation
// expression that calls a user-defined function or yields a user-defined
// type anywhere in it: the expression runs with the privileges of whoever
// reads the table, as a view's does. expr is the expression before it is
// coerced to the column's type, as cookDefault checks it.
//
// pg: src/backend/catalog/heap.c:3662 (REL_18_7) — check_virtual_generated_security_walker
func (c *Catalog) checkVirtualGeneratedSecurity(expr AnalyzedExpr) error {
	var err error
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if err != nil {
			return false
		}
		if c.callsUserFunction(e) {
			err = &Error{Code: CodeFeatureNotSupported, Message: "generation expression uses user-defined function"}
			return false
		}
		if e.exprType() >= FirstUnpinnedObjectId {
			err = &Error{Code: CodeFeatureNotSupported, Message: "generation expression uses user-defined type"}
			return false
		}
		return true
	})
	return err
}

// callsUserFunction reports whether the node itself calls a user-defined
// function: the nodes check_functions_in_node reads, with each operator's
// function and an I/O coercion's input and output functions.
//
// pg: src/backend/nodes/nodeFuncs.c — check_functions_in_node
func (c *Catalog) callsUserFunction(e AnalyzedExpr) bool {
	user := func(fn uint32) bool { return fn >= FirstUnpinnedObjectId }
	opUser := func(op uint32) bool {
		o := c.operByOID[op]
		return o != nil && user(o.Code)
	}
	switch v := e.(type) {
	case *FuncCallExpr:
		return user(v.FuncOID)
	case *AggExpr:
		return user(v.AggFuncOID)
	case *WindowFuncExpr:
		return user(v.FuncOID)
	case *OpExpr:
		return opUser(v.OpOID)
	case *DistinctExprQ:
		return opUser(v.OpOID)
	case *NullIfExprQ:
		return opUser(v.OpOID)
	case *ScalarArrayOpExpr:
		return opUser(v.OpOID)
	case *RowCompareExprQ:
		for _, op := range v.OpNos {
			if opUser(op) {
				return true
			}
		}
	case *CoerceViaIOExpr:
		if bt := c.typeByOID[v.ResultType]; bt != nil && user(bt.Input) {
			return true
		}
		if v.Arg != nil {
			if bt := c.typeByOID[v.Arg.exprType()]; bt != nil && user(bt.Output) {
				return true
			}
		}
	}
	return false
}

// virtualIndexRefusal is DefineIndex's refusal of an index, or the index a
// key or exclusion constraint builds, on a virtual generated column of rel:
// one named among the key and INCLUDE columns, or one read by an expression
// or the predicate. exprs holds the analyzed expressions and predicate.
//
// pg: src/backend/commands/indexcmds.c:1139 and :1181 (REL_18_7) — DefineIndex
func virtualIndexRefusal(rel *Relation, attnums []int16, exprs []AnalyzedExpr, primary, isConstraint bool) error {
	isVirtual := func(attnum int16) bool {
		ci := indexOfAttNum(rel, attnum)
		return ci >= 0 && rel.Columns[ci].Generated == 'v'
	}
	for _, attnum := range attnums {
		if attnum > 0 && isVirtual(attnum) {
			switch {
			case primary:
				return &Error{Code: CodeFeatureNotSupported, Message: "primary keys on virtual generated columns are not supported"}
			case isConstraint:
				return &Error{Code: CodeFeatureNotSupported, Message: "unique constraints on virtual generated columns are not supported"}
			}
			return &Error{Code: CodeFeatureNotSupported, Message: "indexes on virtual generated columns are not supported"}
		}
	}
	read := false
	for _, expr := range exprs {
		WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
			if read {
				return false
			}
			if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 && v.AttNum > 0 && isVirtual(v.AttNum) {
				read = true
				return false
			}
			return true
		})
	}
	if read {
		if isConstraint {
			return &Error{Code: CodeFeatureNotSupported, Message: "unique constraints on virtual generated columns are not supported"}
		}
		return &Error{Code: CodeFeatureNotSupported, Message: "indexes on virtual generated columns are not supported"}
	}
	return nil
}
