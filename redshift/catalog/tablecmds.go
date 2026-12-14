package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// DefineRelation creates a table of the statement's columns. The metadata
// loader writes nothing else, so a column's constraints and the table's
// options are ignored: no query's resolution reads them.
//
// pg: src/backend/commands/tablecmds.c — DefineRelation
func (c *Catalog) DefineRelation(stmt *nodes.CreateStmt) error {
	schema, err := c.resolveTargetSchema(stmt.Relation.Schemaname)
	if err != nil {
		return err
	}
	name := stmt.Relation.Relname
	if c.relationNameTaken(schema, name) {
		if stmt.IfNotExists {
			return nil
		}
		return errDuplicateTable(name)
	}

	var columns []*Column
	if stmt.TableElts != nil {
		for _, elt := range stmt.TableElts.Items {
			def, ok := elt.(*nodes.ColumnDef)
			if !ok {
				continue
			}
			if def.TypeName != nil && def.TypeName.Setof {
				return &Error{
					Code:    CodeInvalidTableDefinition,
					Message: fmt.Sprintf("column %q cannot be declared SETOF", def.Colname),
				}
			}
			typeOID, typmod, err := c.resolveColumnType(def.TypeName)
			if err != nil {
				return err
			}
			columns = append(columns, &Column{Name: def.Colname, TypeOID: typeOID, TypeMod: typmod, Collation: c.typeCollation(typeOID)})
		}
	}
	if len(columns) > MaxHeapAttributeNumber {
		return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("tables can have at most %d columns", MaxHeapAttributeNumber)}
	}
	return c.addRelation(schema, name, RelationKindTable, columns, nil)
}

// resolveColumnType resolves a column's declared type and its modifier.
func (c *Catalog) resolveColumnType(tn *nodes.TypeName) (uint32, int32, error) {
	typ := convertTypeNameToInternal(tn)
	if tn != nil {
		if mods := extractRawTypmods(tn.Typmods); len(mods) > 0 && tn.Typemod <= 0 {
			typ.TypeMod = encodeTypModByName(typ.Name, mods)
		}
	}
	return c.ResolveType(typ)
}

// relationNameTaken reports whether schema has a relation or a type of the
// name, which a new relation's row type would collide with.
func (c *Catalog) relationNameTaken(schema *Schema, name string) bool {
	return schema.Relations[name] != nil || c.typeByName[typeKey{ns: schema.OID, name: name}] != nil
}

// queryColumns returns the output columns of a view's or materialized view's
// query.
func queryColumns(query *Query) []*Column {
	var columns []*Column
	for _, te := range nonJunkTargetEntries(query.TargetList) {
		columns = append(columns, &Column{Name: te.ResName, TypeOID: te.Expr.exprType(), TypeMod: te.Expr.exprTypMod(), Collation: te.Expr.exprCollation()})
	}
	return columns
}

// addRelation numbers columns and registers the relation with its row type
// and that type's array type. query is nil for a table.
//
// pg: src/backend/catalog/heap.c — heap_create_with_catalog
func (c *Catalog) addRelation(schema *Schema, name string, kind byte, columns []*Column, query *Query) error {
	seen := make(map[string]bool, len(columns))
	for i, col := range columns {
		if seen[col.Name] {
			return errDuplicateColumn(col.Name)
		}
		seen[col.Name] = true
		col.AttNum = int16(i + 1)
		if col.Collation == 0 {
			col.Collation = c.typeCollation(col.TypeOID)
		}
	}
	rel := &Relation{
		OID:           c.oidGen.Next(),
		Name:          name,
		Schema:        schema,
		RelKind:       kind,
		Columns:       columns,
		RowTypeOID:    c.oidGen.Next(),
		AnalyzedQuery: query,
	}
	arrayOID := c.oidGen.Next()
	schema.Relations[name] = rel
	c.relationByOID[rel.OID] = rel
	c.addType(&BuiltinType{
		OID:       rel.RowTypeOID,
		TypeName:  name,
		Namespace: schema.OID,
		Len:       -1,
		Type:      'c',
		Category:  'C',
		IsDefined: true,
		Delim:     ',',
		RelID:     rel.OID,
		Array:     arrayOID,
		Align:     'd',
		Storage:   'x',
		TypeMod:   -1,
	})
	c.addType(&BuiltinType{
		OID:       arrayOID,
		TypeName:  "_" + name,
		Namespace: schema.OID,
		Len:       -1,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      rel.RowTypeOID,
		Align:     'd',
		Storage:   'x',
		TypeMod:   -1,
	})
	return nil
}

func (c *Catalog) addType(typ *BuiltinType) {
	c.typeByOID[typ.OID] = typ
	c.typeByName[typeKey{ns: typ.Namespace, name: typ.TypeName}] = typ
}
