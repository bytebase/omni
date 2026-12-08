package catalog

import "fmt"

// FirstUnpinnedObjectId is the first OID initdb gives an object it does not
// pin. PostgreSQL 18 reads an OID at or above it as user-defined when it
// checks a virtual generated column.
//
// pg: src/include/access/transam.h — FirstUnpinnedObjectId
const FirstUnpinnedObjectId uint32 = 12000

// checkVirtualColumnType refuses a type a virtual generated column cannot
// have: a domain, whose constraints the column's values would escape, or any
// other user-defined type. It is the part of CheckAttributeType that
// CHKATYPE_IS_VIRTUAL turns on; an array is checked through its element, as
// CheckAttributeType recurses into it.
//
// pg: src/backend/catalog/heap.c:606 and :705 (REL_18_7) — CheckAttributeType
func (c *Catalog) checkVirtualColumnType(colName string, typeOID uint32) error {
	bt := c.typeByOID[typeOID]
	if bt != nil && bt.Type == 'd' {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("virtual generated column %q cannot have a domain type", colName)}
	}
	if bt != nil && bt.Category == 'A' && bt.Elem != 0 {
		if err := c.checkVirtualColumnType(colName, bt.Elem); err != nil {
			return err
		}
	}
	if typeOID >= FirstUnpinnedObjectId {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("virtual generated column %q cannot have a user-defined type", colName)}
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
