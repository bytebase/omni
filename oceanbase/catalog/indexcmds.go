package catalog

import nodes "github.com/bytebase/omni/oceanbase/ast"

// createIndex handles standalone CREATE INDEX statements.
func (c *Catalog) createIndex(stmt *nodes.CreateIndexStmt) error {
	if err := rejectRemoteRef(stmt.Table); err != nil {
		return err
	}
	// Resolve database.
	dbName := ""
	if stmt.Table != nil {
		dbName = stmt.Table.Schema
	}
	db, err := c.resolveDatabase(dbName)
	if err != nil {
		return err
	}

	tableName := stmt.Table.Name
	tbl := db.Tables[toLower(tableName)]
	isView := false
	if tbl == nil {
		if v := db.Views[toLower(tableName)]; v != nil {
			tbl = c.viewAsTable(db, v)
			isView = true
		} else {
			return errNoSuchTable(db.Name, tableName)
		}
	}

	// The name's own database must exist and be the table's: 4.3.5.6 answers 1049 for
	// nosuch.i and 1235 for other.i, whatever the table.
	if stmt.IndexSchema != "" {
		if c.GetDatabase(stmt.IndexSchema) == nil {
			return errUnknownDatabase(stmt.IndexSchema)
		}
		if toLower(stmt.IndexSchema) != toLower(db.Name) {
			return &Error{Code: 1235, SQLState: "42000", Message: "Index name including database name is not supported"}
		}
	}

	kind := keyPlain
	switch {
	case stmt.Fulltext:
		kind = keyFulltext
	case stmt.Spatial:
		kind = keySpatial
	case stmt.Vector:
		kind = keyVector
	}
	if err := checkKeyPartsMode(tbl, createIndexColumns(stmt), kind, stmt.Options, isView); err != nil {
		return err
	}
	if isView {
		return errNotBaseTable(db.Name, tableName)
	}

	if err := validateStoringColumns(tbl, stmt.Options); err != nil {
		return err
	}

	if err := validateNonPrimaryIndexName(stmt.IndexName); err != nil {
		return err
	}

	// Check for duplicate key name.
	if indexNameExists(tbl, stmt.IndexName) {
		if stmt.IfNotExists {
			return nil
		}
		return errDupKeyName(stmt.IndexName)
	}

	idxCols := createIndexColumns(stmt)
	if err := validateIndexColumns(tbl, idxCols, stmt.Fulltext, stmt.Spatial); err != nil {
		return err
	}
	if !stmt.Vector {
		if err := checkIndexOptions(stmt.Options, true); err != nil {
			return err
		}
	}

	// Determine index type: Fulltext/Spatial override IndexType.
	idx := &Index{
		Name:    stmt.IndexName,
		Table:   tbl,
		Columns: idxCols,
		Visible: true,
	}

	switch {
	case stmt.Fulltext:
		idx.Fulltext = true
		idx.IndexType = "FULLTEXT"
	case stmt.Spatial:
		idx.Spatial = true
		idx.IndexType = "SPATIAL"
	case stmt.Vector:
		idx.Vector = true
		idx.IndexType = resolveIndexUsingType(stmt.IndexType, stmt.Options)
	default:
		// `USING {BTREE|HASH}` may appear in either grammar position — before ON
		// (stmt.IndexType) or as a trailing index_option (stmt.Options). Resolve both via the
		// shared helper (same as the constraint paths) so the trailing form is not silently
		// dropped (applyIndexOptions ignores USING).
		idx.IndexType = resolveIndexUsingType(stmt.IndexType, stmt.Options)
		idx.Unique = stmt.Unique
	}
	// Fold a meaningless `USING HASH` on InnoDB to the no-explicit-type form so a HASH index
	// authored via CREATE [UNIQUE] INDEX round-trips empty (Fulltext/Spatial are never HASH, so
	// the fold is a no-op for them). Mirrors the CREATE TABLE / ALTER ADD paths.

	applyIndexOptions(idx, stmt.Options)
	if err := validateNewIndexCoversPartitioning(tbl, idx); err != nil {
		return err
	}
	if err := synthesizeFunctionalIndexColumns(tbl, idx); err != nil {
		return err
	}

	tbl.Indexes = append(tbl.Indexes, idx)

	// If unique, also add a UniqueKey constraint.
	if stmt.Unique {
		cols := make([]string, 0, len(idxCols))
		for _, ic := range idxCols {
			if ic.Name != "" {
				cols = append(cols, ic.Name)
			}
		}
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:      stmt.IndexName,
			Type:      ConUniqueKey,
			Table:     tbl,
			Columns:   cols,
			IndexName: stmt.IndexName,
		})
	}

	return nil
}

// dropIndex handles standalone DROP INDEX statements.
func (c *Catalog) dropIndex(stmt *nodes.DropIndexStmt) error {
	if err := rejectRemoteRef(stmt.Table); err != nil {
		return err
	}
	// Resolve database.
	dbName := ""
	if stmt.Table != nil {
		dbName = stmt.Table.Schema
	}
	db, err := c.resolveDatabase(dbName)
	if err != nil {
		return err
	}

	tableName := stmt.Table.Name
	tbl := db.Tables[toLower(tableName)]
	if tbl == nil {
		if db.Views[toLower(tableName)] != nil {
			// OceanBase 4.3.5.6 checks index existence on a view and answers 1091.
			return errCantDropKey(stmt.Name)
		}
		return errNoSuchTable(db.Name, tableName)
	}

	if indexServesFK(tbl, stmt.Name) {
		return errColumnUsedInFK(stmt.Name)
	}
	// Find and remove index.
	key := toLower(stmt.Name)
	found := false
	var dropped *Index
	for i, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			dropped = idx
			tbl.Indexes = append(tbl.Indexes[:i], tbl.Indexes[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		// OceanBase 4.3.5.6 answers 1146 (Table doesn't exist) for DROP INDEX
		// of a missing index on a table that holds a foreign key constraint.
		if tableHasForeignKey(tbl) {
			return errFKNoRefTable()
		}
		return errCantDropKey(stmt.Name)
	}
	removeFunctionalIndexHiddenColumns(tbl, dropped)

	// Also remove any constraint that references this index.
	for i, con := range tbl.Constraints {
		if constraintOfIndex(con, key) {
			tbl.Constraints = append(tbl.Constraints[:i], tbl.Constraints[i+1:]...)
			break
		}
	}

	return nil
}

// constraintOfIndex reports whether con is what the index named key holds up: its primary or unique
// key. A CHECK or a foreign key may have the same name without being tied to the index, and the
// server keeps it when the index goes.
func constraintOfIndex(con *Constraint, key string) bool {
	switch con.Type {
	case ConPrimaryKey, ConUniqueKey:
		return toLower(con.IndexName) == key || toLower(con.Name) == key
	}
	return false
}

// createIndexColumns builds a CREATE INDEX's key parts.
func createIndexColumns(stmt *nodes.CreateIndexStmt) []*IndexColumn {
	idxCols := make([]*IndexColumn, 0, len(stmt.Columns))
	for _, ic := range stmt.Columns {
		col := &IndexColumn{
			Length:     ic.Length,
			Descending: ic.Desc,
		}
		if cr, ok := ic.Expr.(*nodes.ColumnRef); ok && !ic.Functional {
			col.Name = cr.Column
		} else {
			col.Expr = nodeToSQL(ic.Expr)
			col.ExprNode = ic.Expr
		}
		idxCols = append(idxCols, col)
	}
	return idxCols
}
