package catalog

import (
	"errors"
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// ResolveType resolves a TypeName to an OID and typmod. The name is matched
// as written, as PostgreSQL's catalog lookup matches it: the grammar has
// already turned an unquoted SQL-standard spelling (integer, double
// precision) into its catalog name (int4, float8), and a quoted one names a
// type of that exact name.
func (c *Catalog) ResolveType(tn TypeName) (oid uint32, typmod int32, err error) {
	if tn.pctType != nil {
		oid, err := c.lookupPctType(tn.pctType)
		return oid, -1, err
	}
	return c.lookupType(tn.Schema, tn.Name, tn.Name, tn.IsArray, tn.TypeMod)
}

// lookupPctType resolves a %TYPE reference, [[catalog.]schema.]rel.col%TYPE,
// to the type of the column it names, and says so in a notice as
// PostgreSQL does. The column's type modifier is not carried over:
// PostgreSQL takes the modifier from the type name, which has none, so the
// %TYPE of a varchar(10) column is varchar. Nor does anything depend on the
// relation: a routine declared with one depends on the type alone.
//
// pg: src/backend/parser/parse_type.c — LookupTypeNameExtended
func (c *Catalog) lookupPctType(names *nodes.List) (uint32, error) {
	catalogName, schema, relName, field, err := pctTypeParts(names)
	if err != nil {
		return 0, err
	}
	if err := c.checkRangeVarDatabase(catalogName, schema, relName); err != nil {
		return 0, err
	}
	typ, err := c.relationColumnType(schema, relName, field)
	if err != nil {
		return 0, err
	}
	c.addWarning(codeNotice, fmt.Sprintf("type reference %s%%TYPE converted to %s", nameItemsString(names.Items), c.formatType(typ, -1)))
	return typ, nil
}

// pctTypeParts takes a %TYPE reference's name apart: its last part names a
// column, and the parts before it a relation, as a RangeVar holds them.
//
// pg: src/backend/parser/parse_type.c — LookupTypeNameExtended
func pctTypeParts(names *nodes.List) (catalogName, schema, relName, field string, err error) {
	var items []nodes.Node
	if names != nil {
		items = names.Items
	}
	switch len(items) {
	case 2:
		return "", "", stringVal(items[0]), stringVal(items[1]), nil
	case 3:
		return "", stringVal(items[0]), stringVal(items[1]), stringVal(items[2]), nil
	case 4:
		return stringVal(items[0]), stringVal(items[1]), stringVal(items[2]), stringVal(items[3]), nil
	}
	quantity := "few"
	if len(items) > 4 {
		quantity = "many"
	}
	return "", "", "", "", &Error{
		Code:    CodeSyntaxError,
		Message: fmt.Sprintf("improper %%TYPE reference (too %s dotted names): %s", quantity, nameItemsString(items)),
	}
}

// relationColumnType returns the type of column field of the relation a
// %TYPE reference names. The relation is found as RangeVarGetRelid finds
// one, so it may be of any kind, an index, a sequence or a system catalog
// among them, and the column may be a system column of a relation that has
// them. A column it lacks is refused as not found (Error.notFound): a lookup
// made with missing_ok, as DROP FUNCTION IF EXISTS makes it, finds no type.
//
// pg: src/backend/catalog/namespace.c — RangeVarGetRelidExtended
// pg: src/backend/utils/cache/lsyscache.c — get_attnum, get_atttype
func (c *Catalog) relationColumnType(schema, relName, field string) (uint32, error) {
	missingColumn := &Error{
		Code:     CodeUndefinedColumn,
		Message:  fmt.Sprintf("column \"%s\" of relation \"%s\" does not exist", field, relName),
		notFound: true,
	}
	rel, err := c.readRelation(schema, relName)
	if err != nil {
		var refusal *Error
		if !errors.As(err, &refusal) {
			return 0, err
		}
		switch refusal.Code {
		case CodeUndefinedTable:
			if schema != "" {
				return 0, &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation \"%s.%s\" does not exist", schema, relName)}
			}
			return 0, &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation \"%s\" does not exist", relName)}
		case CodeWrongObjectType:
			// readRelation reads tables and the like and sequences; the
			// name is an index's.
			if _, idx, idxErr := c.findIndexRelation(c.relationSchema(schema, relName), relName); idxErr == nil {
				if typ, ok := c.indexColumnType(idx, field); ok {
					return typ, nil
				}
				return 0, missingColumn
			}
		}
		return 0, err
	}
	for _, col := range rel.Columns {
		if col.Name == field {
			return col.TypeOID, nil
		}
	}
	if attNum := systemColumnAttNum(rel, field); attNum < 0 {
		return systemColumns[-attNum-1].typeOID, nil
	}
	return 0, missingColumn
}

// indexColumnType returns the type of an index's column named field: the
// type of the table's column it holds, or of the expression it holds. An
// operator class that stores another type than it indexes (opckeytype, as
// GIN's array_ops stores the element type) is not modeled: the column's
// type stands for it.
func (c *Catalog) indexColumnType(idx *Index, field string) (uint32, bool) {
	pos := slices.Index(c.indexColumnNames(idx), field)
	if pos < 0 || pos >= len(idx.Columns) {
		return 0, false
	}
	if attNum := idx.Columns[pos]; attNum != 0 {
		if rel := c.relationByOID[idx.RelOID]; rel != nil {
			for _, col := range rel.Columns {
				if col.AttNum == attNum {
					return col.TypeOID, true
				}
			}
		}
		return 0, false
	}
	expr := 0
	for _, attNum := range idx.Columns[:pos] {
		if attNum == 0 {
			expr++
		}
	}
	if expr < len(idx.AnalyzedExprs) && idx.AnalyzedExprs[expr] != nil {
		return idx.AnalyzedExprs[expr].exprType(), true
	}
	return 0, false
}

// namedType is the type named name in namespace ns, as a name finds it:
// none for a built-in type the release lacks.
//
// pg: src/backend/parser/parse_type.c — LookupTypeNameExtended
func (c *Catalog) namedType(ns uint32, name string) *BuiltinType {
	t := c.typeByName[typeKey{ns: ns, name: name}]
	if t != nil && c.release.absentTypes[t.OID] {
		return nil
	}
	return t
}

// lookupType finds the type named name, in schema or on the search path,
// as written: no alias is applied and an explicit schema is kept. shown is
// the name messages give.
func (c *Catalog) lookupType(schema, name, shown string, isArray bool, typmod int32) (uint32, int32, error) {
	tn := TypeName{Schema: schema, Name: shown, IsArray: isArray, TypeMod: typmod}
	var typ *BuiltinType

	if tn.Schema != "" {
		// Schema-qualified: look up schema, then type in that namespace.
		s := c.schemaByName[tn.Schema]
		if s == nil {
			return 0, -1, errUndefinedSchema(tn.Schema)
		}
		typ = c.namedType(s.OID, name)
	} else {
		// Unqualified: search path + implicit pg_catalog.
		for _, nsOID := range c.searchPathWithCatalog() {
			if t := c.namedType(nsOID, name); t != nil {
				typ = t
				break
			}
		}
	}

	if typ == nil {
		return 0, -1, errUndefinedType(tn.Name)
	}

	// Handle array types. Type modifiers apply to the element type.
	modTyp := typ
	if tn.IsArray {
		if typ.Array == 0 {
			return 0, -1, errUndefinedType(tn.Name + "[]")
		}
		arrTyp := c.typeByOID[typ.Array]
		if arrTyp == nil {
			return 0, -1, errUndefinedType(tn.Name + "[]")
		}
		typ = arrTyp
	}

	// Validate typmod.
	typmod = tn.TypeMod
	if typmod != -1 && modTyp.ModIn == 0 && !c.snapshotShells[modTyp.OID] {
		// A shell has no typmodin, and its own message.
		// pg: src/backend/parser/parse_type.c — typenameTypeMod
		if !modTyp.IsDefined {
			return 0, -1, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("type modifier cannot be specified for shell type %q", shown)}
		}
		return 0, -1, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("type modifier is not allowed for type %q", modTyp.TypeName)}
	}

	return typ.OID, typmod, nil
}
