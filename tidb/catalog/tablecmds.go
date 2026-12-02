package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/deparse"
	tidbparser "github.com/bytebase/omni/tidb/parser"
)

// createTable installs the table stmt defines. declared is true when stmt lists
// its indexes in the order they were declared, as a CREATE TABLE statement does,
// and false for a loader's snapshot, which lists them in an order of its own.
func (c *Catalog) createTable(stmt *nodes.CreateTableStmt, declared bool) error {
	// TiDB judges a CREATE TABLE's own definition while it prepares the
	// statement, before it resolves the database and before it looks the name
	// up: a NOW()-family DEFAULT the column's type cannot hold is 1067 ahead of
	// a missing database (1049), and a definition that lists no column at all is
	// 1113 ahead of a name that collides (1050). Both read on v8.5.5.
	for _, colDef := range stmt.Columns {
		if err := checkNowDefaultColumnType(colDef.Name, colDef.TypeName, columnDefaultExpr(colDef)); err != nil {
			return err
		}
	}
	// TiDB v8.5.5 does not implement CREATE TABLE ... SELECT and rejects it
	// during planning before checking table name collisions (1050).
	if declared && stmt.Select != nil {
		return &Error{
			Code:     ErrUnknownError,
			SQLState: sqlState(ErrUnknownError),
			Message:  "'CREATE TABLE ... SELECT' is not implemented yet",
		}
	}
	if declared {
		if err := checkUnsupportedTableOptions(stmt.Options); err != nil {
			return err
		}
	}
	// A LIKE clause and a CTAS take their columns from elsewhere; TiDB answers
	// those forms with their own codes before this rule would apply.
	if stmt.Like == nil && stmt.Select == nil && len(stmt.Columns) == 0 {
		return errTableMustHaveColumns()
	}
	if (stmt.Temporary || stmt.Global) && stmt.Partitions != nil {
		return errPartitionNoTemporary()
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
	key := toLower(tableName)

	// CREATE TABLE ... LIKE: TiDB resolves the source table (and verifies it is
	// a BASE TABLE, 1347 for a view or sequence) before checking whether the
	// destination table already exists (1050).
	if stmt.Like != nil {
		return c.createTableLike(db, tableName, key, stmt)
	}

	// Check for duplicate table, view, or sequence with the same name.
	if db.nameTakenFor(key, stmt.Temporary) {
		if stmt.IfNotExists {
			return nil
		}
		return errDupTableQualified(db.Name, tableName)
	}

	// CREATE TABLE ... AS SELECT (CTAS) — not supported yet, skip silently
	if stmt.Select != nil && len(stmt.Columns) == 0 {
		return nil
	}

	tbl := &Table{
		Name:        tableName,
		Database:    db,
		Columns:     make([]*Column, 0, len(stmt.Columns)),
		colByName:   make(map[string]int),
		Indexes:     make([]*Index, 0),
		Constraints: make([]*Constraint, 0),
		Charset:     db.Charset,
		Collation:   db.Collation,
		Engine:      "InnoDB",
		Temporary:   stmt.Temporary,
		// A global temporary table is its own kind: an ordinary schema object
		// whose rows are per-session, so Temporary is not set for it and the
		// ON COMMIT clause it reports is kept beside it.
		GlobalTemporary: stmt.Global,
		OnCommit:        stmt.OnCommit,
	}

	// Apply table options.
	tblCharsetExplicit := false
	tblCollationExplicit := false
	ttlEnableSet := false
	// A table that names no placement policy takes its database's, which
	// SHOW CREATE TABLE then states; a temporary table takes none.
	if !stmt.Temporary && !stmt.Global {
		tbl.PlacementPolicy = db.PlacementPolicy
	}
	for _, opt := range stmt.Options {
		switch toLower(opt.Name) {
		case "engine":
			tbl.Engine = opt.Value
		case "charset", "character set", "default charset", "default character set":
			tbl.Charset = opt.Value
			tblCharsetExplicit = true
		case "collate", "default collate":
			tbl.Collation = opt.Value
			tblCollationExplicit = true
		case "comment":
			tbl.Comment = opt.Value
		case "auto_increment":
			fmt.Sscanf(opt.Value, "%d", &tbl.AutoIncrement)
		case "row_format":
			tbl.RowFormat = opt.Value
		case "key_block_size":
			fmt.Sscanf(opt.Value, "%d", &tbl.KeyBlockSize)
		case "compression":
			tbl.Compression = opt.Value
		// TiDB-specific table options.
		case "shard_row_id_bits":
			fmt.Sscanf(opt.Value, "%d", &tbl.ShardRowIDBits)
		case "pre_split_regions":
			fmt.Sscanf(opt.Value, "%d", &tbl.PreSplitRegions)
		case "auto_id_cache":
			fmt.Sscanf(opt.Value, "%d", &tbl.AutoIDCache)
		case "auto_random_base":
			fmt.Sscanf(opt.Value, "%d", &tbl.AutoRandomBase)
		case "placement policy":
			if err := c.validatePolicyRef(opt.Value); err != nil {
				return err
			}
			tbl.PlacementPolicy = resolvePolicyRef(opt.Value)
		case "ttl":
			col, interval, err := extractTTLParts(opt.Value, &c.sqlModes)
			if err != nil {
				return err
			}
			tbl.TTLColumn = col
			tbl.TTLInterval = interval
			if !ttlEnableSet {
				// TTL_ENABLE defaults to ON once a table has a TTL.
				tbl.TTLEnable = true
			}
		case "ttl_enable":
			tbl.TTLEnable = strings.EqualFold(opt.Value, "ON")
			ttlEnableSet = true
		case "ttl_job_interval":
			tbl.TTLJobInterval = opt.Value
		}
	}
	// A charset or collation the statement names is checked against TiDB's
	// list, spelled as TiDB spells it, and completes the other half.
	if tblCharsetExplicit || tblCollationExplicit {
		cs, coll := "", ""
		if tblCharsetExplicit {
			cs = tbl.Charset
		}
		if tblCollationExplicit {
			coll = tbl.Collation
		}
		cs, coll, err := resolveCharsetCollation(cs, coll)
		if err != nil {
			return err
		}
		tbl.Charset, tbl.Collation = cs, coll
	}
	// Track whether we have a primary key (to detect multiple PKs).
	hasPK := false

	// Defer FK backing index creation until after all explicit indexes are added,
	// so that explicit indexes can satisfy FK requirements without creating duplicates.
	type pendingFK struct {
		conName string
		cols    []string
		idxCols []*IndexColumn
	}
	var pendingFKs []pendingFK

	// foreignKeyID numbers the foreign keys of this CREATE TABLE in the order
	// they are declared, named or not, and an unnamed one takes fk_<its number>
	// (buildTableInfo in TiDB v8.5.5 pkg/ddl/create_table.go).
	var foreignKeyID int

	// unnamedCheckCount counts CHECK constraints that received an auto-generated
	// name in this CREATE TABLE statement. Matches MySQL 8.0's CHECK counter
	// at sql/sql_table.cc:19073 (cc_max_generated_number starts at 0, used
	// via ++cc_max_generated_number). Like the FK counter, this IGNORES
	// user-named CHECK constraints during CREATE TABLE.
	//
	// Example: CREATE TABLE t (a INT, CONSTRAINT t_chk_1 CHECK(a>0), b INT, CHECK(b<100))
	//   → unnamed CHECK gets t_chk_1, but t_chk_1 is already taken by user
	//   → real MySQL errors with ER_CHECK_CONSTRAINT_DUP_NAME
	//   (see sql/sql_table.cc:19595 check_constraint_dup_name check).
	// For ALTER TABLE ADD CHECK, the counter is loaded from existing max —
	// see altercmds.go which uses nextCheckNumber (gap-scan helper).
	var unnamedCheckCount int

	// columnChecks are the CHECK clauses written on columns. TiDB v8.5.5 adds
	// them after the table-level constraints and numbers their unnamed ones
	// after the table-level ones: `a INT CHECK (a > 0), CHECK (a <> b)` gives
	// t_chk_1 for the second and t_chk_2 for the first, listed in that order
	// (read on 2026-11-06, with tidb_enable_check_constraint ON).
	var columnChecks []*nodes.ColumnConstraint

	// Process columns.
	for i, colDef := range stmt.Columns {
		if err := checkColumnQualifier(colDef.Schema, colDef.Table, db.Name, tableName); err != nil {
			return err
		}
		colKey := toLower(colDef.Name)
		if _, exists := tbl.colByName[colKey]; exists {
			return errDupColumn(colDef.Name)
		}

		col := &Column{
			Position: i + 1,
			Name:     colDef.Name,
			Nullable: true, // default nullable
		}

		// Type info.
		isSerial := false
		if colDef.TypeName != nil {
			typeName := toLower(colDef.TypeName.Name)
			// Handle SERIAL: expands to BIGINT UNSIGNED NOT NULL AUTO_INCREMENT UNIQUE
			if typeName == "serial" {
				isSerial = true
				col.DataType = "bigint"
				col.ColumnType = "bigint unsigned"
				col.AutoIncrement = true
				col.Nullable = false
			} else if typeName == "boolean" {
				col.DataType = "tinyint"
				col.ColumnType = formatColumnType(colDef.TypeName)
			} else if typeName == "numeric" {
				col.DataType = "decimal"
				col.ColumnType = formatColumnType(colDef.TypeName)
			} else {
				col.DataType = typeName
				col.ColumnType = formatColumnType(colDef.TypeName)
			}
			cs, coll, err := resolveCharsetCollation(colDef.TypeName.Charset, colDef.TypeName.Collate)
			if err != nil {
				return err
			}
			if cs != "" {
				col.Charset, col.Collation = cs, coll
			}

			// MySQL converts string types with CHARACTER SET binary to binary types.
			// ENUM and SET are not converted — they keep CHARACTER SET binary annotation.
			if strings.EqualFold(col.Charset, "binary") && isStringType(col.DataType) && !isEnumSetType(col.DataType) {
				col = convertToBinaryType(col, colDef.TypeName)
			}
		}

		// Default charset/collation for string types.
		if isStringType(col.DataType) {
			if col.Charset == "" {
				col.Charset = tbl.Charset
			}
			if col.Collation == "" {
				// If column charset differs from table charset, use the default
				// collation for the column's charset, not the table's collation.
				if !strings.EqualFold(col.Charset, tbl.Charset) {
					if dc, ok := defaultCollationForCharset[toLower(col.Charset)]; ok {
						col.Collation = dc
					}
				} else {
					col.Collation = tbl.Collation
				}
			}
		}

		// Apply TiDB's implicit length-driven type promotions (FLOAT(M>24) →
		// DOUBLE, an over-long VARCHAR → TEXT, TEXT(N)/BLOB(N) → the sized
		// variant). Skipped for a CHARACTER SET binary column, which the block
		// above already mapped to its BLOB form, so col.DataType no longer
		// matches the declared base name.
		if err := c.checkColumnLength(colDef, col.Charset); err != nil {
			return err
		}
		if colDef.TypeName != nil && strings.EqualFold(col.DataType, toLower(colDef.TypeName.Name)) {
			if promoted := promoteDeclaredType(colDef.TypeName, col.Charset); promoted != "" {
				col.DataType = promoted
				// The TEXT/BLOB/VARCHAR promotions yield a length-less type with
				// no numeric modifiers, so ColumnType is just the name. FLOAT →
				// DOUBLE is already reflected in formatColumnType's output,
				// including UNSIGNED/ZEROFILL, so that ColumnType is kept.
				if !strings.EqualFold(toLower(colDef.TypeName.Name), "float") {
					col.ColumnType = promoted
				}
			}
		}

		// Standalone BINARY modifier (CHAR(10) BINARY) → the effective charset's
		// binary collation, matching TiDB. Resolved after the charset default
		// above so a bare CHAR BINARY uses the table/db charset. An explicit
		// COLLATE wins over BINARY, so only apply when no COLLATE was given.
		if colDef.TypeName != nil && colDef.TypeName.Binary && isStringType(col.DataType) &&
			colDef.TypeName.Collate == "" {
			col.Collation = binModifierCollation(col.Charset)
		}

		// Top-level column properties.
		if colDef.TypeName != nil && colDef.TypeName.SRID != 0 {
			col.SRID = colDef.TypeName.SRID
		}
		if colDef.AutoIncrement {
			col.AutoIncrement = true
			col.Nullable = false
		}
		if colDef.AutoRandom {
			col.AutoRandom = true
			col.AutoRandomShardBits = colDef.AutoRandomShardBits
			col.AutoRandomRangeBits = colDef.AutoRandomRangeBits
		}
		if colDef.Comment != "" {
			col.Comment = colDef.Comment
		}
		if colDef.DefaultValue != nil {
			s := defaultToSQL(colDef.DefaultValue)
			col.Default = &s
		}
		if colDef.OnUpdate != nil {
			col.OnUpdate = onUpdateToSQL(colDef.OnUpdate)
		}
		if colDef.Generated != nil {
			col.Generated = &GeneratedColumnInfo{
				Expr:   generationExpr(colDef.Generated.Expr),
				Stored: colDef.Generated.Stored,
			}
		}

		// Process column-level constraints.
		for _, cc := range colDef.Constraints {
			switch cc.Type {
			case nodes.ColConstrNotNull:
				col.Nullable = false
			case nodes.ColConstrNull:
				col.Nullable = true
			case nodes.ColConstrDefault:
				if cc.Expr != nil {
					s := defaultToSQL(cc.Expr)
					col.Default = &s
				}
			case nodes.ColConstrPrimaryKey:
				if hasPK {
					return errMultiplePriKey()
				}
				// TiDB v8.5.5 rejects a PRIMARY KEY column declared explicitly
				// NULL (1171); an implicitly nullable one is silently NOT NULL.
				if columnDefExplicitlyNull(colDef) {
					return errPrimaryKeyCantHaveNull()
				}
				// TiDB v8.5.5 rejects a VIRTUAL generated column as a primary
				// key (3106); a STORED generated column is allowed.
				if col.Generated != nil && !col.Generated.Stored {
					return errVirtualGeneratedColumnPrimaryKey()
				}
				hasPK = true
				col.Nullable = false
				// Add PK index and constraint after all columns are processed.
				// We'll defer this—record it for now.
			case nodes.ColConstrUnique:
				// Handled after columns are added.
			case nodes.ColConstrAutoIncrement:
				col.AutoIncrement = true
				col.Nullable = false
			case nodes.ColConstrCheck:
				// Added after the table's own constraints: see columnChecks.
				if c.checkConstraints {
					columnChecks = append(columnChecks, cc)
				}
			case nodes.ColConstrReferences:
				// TiDB reads a REFERENCES clause on a column and keeps nothing:
				// v8.5.5 adds no foreign key and no index for
				// `a INT REFERENCES p(id)` (read on 2026-11-06), as MySQL does.
			case nodes.ColConstrCollate:
				// Collation specified via constraint.
				if cc.Expr != nil {
					if s, ok := cc.Expr.(*nodes.StringLit); ok {
						if err := applyColumnCollate(col, s.Value, colDef.TypeName != nil && colDef.TypeName.Charset != ""); err != nil {
							return err
						}
					}
				}
			}
		}

		// SERIAL implies UNIQUE KEY — add after the column is fully configured.
		if isSerial {
			idxName := allocIndexName(tbl, colDef.Name)
			tbl.Indexes = append(tbl.Indexes, &Index{
				Name:      idxName,
				Table:     tbl,
				Columns:   []*IndexColumn{{Name: colDef.Name}},
				Unique:    true,
				IndexType: "",
				Visible:   true,
			})
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:      idxName,
				Type:      ConUniqueKey,
				Table:     tbl,
				Columns:   []string{colDef.Name},
				IndexName: idxName,
			})
		}

		if err := checkDecimalBounds(colDef.Name, colDef.TypeName); err != nil {
			return err
		}
		if err := checkTemporalFspBounds(colDef.Name, colDef.TypeName); err != nil {
			return err
		}
		if err := checkTemporalDefaultFsp(colDef.Name, colDef.TypeName, columnDefaultExpr(colDef)); err != nil {
			return err
		}
		if err := checkTemporalBareDefault(colDef.Name, colDef.TypeName, columnDefaultExpr(colDef)); err != nil {
			return err
		}
		if err := checkTemporalOnUpdate(colDef.Name, colDef.TypeName, colDef.OnUpdate); err != nil {
			return err
		}
		if err := checkDefaultExprFunction(col.Name, columnDefaultExpr(colDef)); err != nil {
			return err
		}
		if err := checkEnumSetDuplicates(col.Name, colDef.TypeName); err != nil {
			return err
		}
		if err := checkLiteralDefaultAllowed(col); err != nil {
			return err
		}
		if err := checkColumnDefaultValue(colDef, col.DataType, stmt.Constraints); err != nil {
			return err
		}
		if colDef.Generated != nil {
			if err := checkGeneratedColumnFunctions(col.Name, colDef.Generated.Expr); err != nil {
				return err
			}
		}

		tbl.Columns = append(tbl.Columns, col)
		tbl.colByName[colKey] = i
	}

	// TiDB v8.5.5 takes one AUTO_INCREMENT column per table and answers 1075
	// for a second, whether or not either backs a key.
	if err := checkSingleAutoIncrementColumn(tbl.Columns); err != nil {
		return err
	}

	// A TTL config is held to its column at CREATE TABLE as it is at ALTER: a
	// name the table does not have is 1054 ("in 'TTL config'") and a column of
	// a type it cannot use is 8148 (read on v8.5.5). The statement names the
	// column in its options, which are read before the columns are built, so
	// the check runs here.
	if tbl.TTLColumn != "" {
		if err := checkTTLColumn(tbl, tbl.TTLColumn); err != nil {
			return err
		}
	}

	// Second pass: add column-level PK and UNIQUE indexes/constraints.
	for _, colDef := range stmt.Columns {
		for _, cc := range colDef.Constraints {
			switch cc.Type {
			case nodes.ColConstrPrimaryKey:
				tbl.Indexes = append(tbl.Indexes, &Index{
					Name:      "PRIMARY",
					Table:     tbl,
					Columns:   []*IndexColumn{{Name: colDef.Name}},
					Unique:    true,
					Primary:   true,
					IndexType: "",
					Visible:   true,
				})
				tbl.Constraints = append(tbl.Constraints, &Constraint{
					Name:      "PRIMARY",
					Type:      ConPrimaryKey,
					Table:     tbl,
					Columns:   []string{colDef.Name},
					IndexName: "PRIMARY",
					// TiDB: hoist CLUSTERED/NONCLUSTERED from inline column PK
					// (`id INT PRIMARY KEY CLUSTERED`) onto the synthesized
					// table-level constraint so that later lookups by
					// con.Type == ConPrimaryKey see the flag.
					Clustered: cc.Clustered,
				})
			case nodes.ColConstrUnique:
				idxName := allocIndexName(tbl, colDef.Name)
				tbl.Indexes = append(tbl.Indexes, &Index{
					Name:      idxName,
					Table:     tbl,
					Columns:   []*IndexColumn{{Name: colDef.Name}},
					Unique:    true,
					IndexType: "",
					Visible:   true,
				})
				tbl.Constraints = append(tbl.Constraints, &Constraint{
					Name:      idxName,
					Type:      ConUniqueKey,
					Table:     tbl,
					Columns:   []string{colDef.Name},
					IndexName: idxName,
				})
			}
		}
	}

	// The indexes so far come from column definitions. TiDB checks them after
	// the table-level ones, when it looks for an implicit primary key and when
	// it holds unique keys to the partitioning columns.
	columnIndexes := len(tbl.Indexes)

	if err := checkGeneratedColumnOrder(tbl, stmt); err != nil {
		return err
	}

	// Process table-level constraints.
	for _, con := range stmt.Constraints {
		cols := extractColumnNames(con)

		switch con.Type {
		case nodes.ConstrPrimaryKey:
			if hasPK {
				return errMultiplePriKey()
			}
			// v8.5.5 answers 3756 for a PRIMARY KEY over an expression.
			for _, ic := range con.IndexColumns {
				if ic != nil && ic.Functional {
					return &Error{Code: 3756, SQLState: "HY000", Message: "The primary key cannot be an expression index"}
				}
			}
			// TiDB v8.5.5 rejects a PRIMARY KEY whose column was declared
			// explicitly NULL (1171), even in a table-level PRIMARY KEY(...).
			for _, colName := range cols {
				if cd := findColumnDef(stmt.Columns, colName); cd != nil && columnDefExplicitlyNull(cd) {
					return errPrimaryKeyCantHaveNull()
				}
			}
			// TiDB v8.5.5 rejects a VIRTUAL generated column as a primary key
			// (3106), including in a table-level PRIMARY KEY(...).
			for _, colName := range cols {
				if pc := tbl.GetColumn(colName); pc != nil && pc.Generated != nil && !pc.Generated.Stored {
					return errVirtualGeneratedColumnPrimaryKey()
				}
			}
			hasPK = true
			// Mark PK columns as NOT NULL.
			for _, colName := range cols {
				c := tbl.GetColumn(colName)
				if c != nil {
					c.Nullable = false
				}
			}
			if err := validateFunctionalIndexColumns(con.IndexColumns); err != nil {
				return err
			}
			idxCols := buildIndexColumns(con)
			if err := validateCreateTablePKColumnsExist(tbl, idxCols); err != nil {
				return err
			}
			if err := validateKeyColumnLengths(tbl, idxCols); err != nil {
				return err
			}
			pkIdx := &Index{
				Name:      "PRIMARY",
				Table:     tbl,
				Columns:   idxCols,
				Unique:    true,
				Primary:   true,
				IndexType: "",
				Visible:   true,
			}
			applyIndexOptions(pkIdx, con.IndexOptions)
			// TiDB v8.5.5 refuses the table rather than create an invisible key,
			// as its ALTER TABLE ... ADD PRIMARY KEY path does.
			if !pkIdx.Visible {
				return errPrimaryKeyInvisible()
			}
			tbl.Indexes = append(tbl.Indexes, pkIdx)
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:      "PRIMARY",
				Type:      ConPrimaryKey,
				Table:     tbl,
				Columns:   cols,
				IndexName: "PRIMARY",
				Clustered: con.Clustered, // TiDB: CLUSTERED/NONCLUSTERED on table-level PK
			})

		case nodes.ConstrUnique:
			if err := checkIndexName(con.Name); err != nil {
				return err
			}
			idxName := con.Name
			if idxName == "" {
				idxName = autoIndexName(tbl, cols)
			}
			if err := validateFunctionalIndexColumns(con.IndexColumns); err != nil {
				return err
			}
			idxCols := buildIndexColumns(con)
			if err := validateIndexColumnsExist(tbl, idxCols); err != nil {
				return err
			}
			if err := validateKeyColumnLengths(tbl, idxCols); err != nil {
				return err
			}
			if err := checkNonVectorHNSW(resolveConstraintIndexType(con)); err != nil {
				return err
			}
			uqIdx := &Index{
				Name:      idxName,
				Table:     tbl,
				Columns:   idxCols,
				Unique:    true,
				IndexType: resolveConstraintIndexType(con),
				Visible:   true,
			}
			applyIndexOptions(uqIdx, con.IndexOptions)
			tbl.Indexes = append(tbl.Indexes, uqIdx)
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:      idxName,
				Type:      ConUniqueKey,
				Table:     tbl,
				Columns:   cols,
				IndexName: idxName,
			})

		case nodes.ConstrForeignKey:
			// A referenced key part that is an expression names no column to
			// reference. TiDB's parser accepts `REFERENCES t ((a+1))`, but its
			// DDL fails on it (v8.5.5 raises 1105), so omni refuses to add the
			// key rather than record one with an empty referenced-column list.
			for _, kp := range con.RefKeyParts {
				if kp.Functional {
					return errCannotAddForeign()
				}
			}
			foreignKeyID++
			conName := fkName(con)
			if conName == "" {
				conName = fmt.Sprintf("fk_%d", foreignKeyID)
			}
			// A table-level FOREIGN KEY names the referenced columns it
			// matches, and TiDB refuses one that names none (1239), the same
			// as on ALTER TABLE (read on v8.5.5).
			if len(con.RefColumns) == 0 {
				return errFKKeyRefMismatch(conName)
			}
			if findForeignKey(tbl, conName) != nil {
				return errCannotAddForeign()
			}
			refDB := ""
			refTable := ""
			if con.RefTable != nil {
				refDB = con.RefTable.Schema
				refTable = con.RefTable.Name
			}
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:        conName,
				Type:        ConForeignKey,
				Table:       tbl,
				Columns:     cols,
				RefDatabase: refDB,
				RefTable:    refTable,
				RefColumns:  con.RefColumns,
				OnDelete:    refActionToString(con.OnDelete),
				OnUpdate:    refActionToString(con.OnUpdate),
			})
			// Defer implicit backing index for FK until after all explicit indexes are added.
			pendingFKs = append(pendingFKs, pendingFK{conName: conName, cols: cols, idxCols: buildIndexColumns(con)})

		case nodes.ConstrCheck:
			if !c.checkConstraints {
				break
			}
			conName := con.Name
			if conName == "" {
				unnamedCheckCount++
				conName = fmt.Sprintf("%s_chk_%d", tableName, unnamedCheckCount)
			}
			if err := validateCheckConstraint(tbl, conName, con.Expr); err != nil {
				return err
			}
			tbl.Constraints = append(tbl.Constraints, &Constraint{
				Name:        conName,
				Type:        ConCheck,
				Table:       tbl,
				CheckExpr:   checkExprSQL(con.Expr),
				NotEnforced: con.NotEnforced,
			})

		case nodes.ConstrIndex:
			if err := checkIndexName(con.Name); err != nil {
				return err
			}
			idxName := con.Name
			if idxName == "" {
				idxName = autoIndexName(tbl, cols)
			}
			if err := validateFunctionalIndexColumns(con.IndexColumns); err != nil {
				return err
			}
			idxCols := buildIndexColumns(con)
			if err := validateIndexColumnsExist(tbl, idxCols); err != nil {
				return err
			}
			if err := validateKeyColumnLengths(tbl, idxCols); err != nil {
				return err
			}
			if err := checkNonVectorHNSW(resolveConstraintIndexType(con)); err != nil {
				return err
			}
			keyIdx := &Index{
				Name:      idxName,
				Table:     tbl,
				Columns:   idxCols,
				IndexType: resolveConstraintIndexType(con),
				Visible:   true,
			}
			applyIndexOptions(keyIdx, con.IndexOptions)
			tbl.Indexes = append(tbl.Indexes, keyIdx)

		case nodes.ConstrFulltextIndex:
			// v8.5.5 reads a FULLTEXT key in CREATE TABLE and keeps nothing:
			// SHOW CREATE TABLE lists no index and SHOW WARNINGS is empty (read
			// on 2026-11-06). CREATE FULLTEXT INDEX is refused instead.

		case nodes.ConstrSpatialIndex:
			idxName := con.Name
			if idxName == "" && len(cols) > 0 {
				idxName = allocIndexName(tbl, cols[0])
			}
			idxCols := buildIndexColumns(con)
			spIdx := &Index{
				Name:      idxName,
				Table:     tbl,
				Columns:   idxCols,
				Spatial:   true,
				IndexType: "SPATIAL",
				Visible:   true,
			}
			applyIndexOptions(spIdx, con.IndexOptions)
			tbl.Indexes = append(tbl.Indexes, spIdx)

		case nodes.ConstrVector:
			// TiDB's VECTOR INDEX, which CREATE TABLE declares as well as
			// ALTER TABLE adds. The index type is the USING name (HNSW).
			vecIdx := &Index{
				Name:      vectorIndexName(tbl, con, cols),
				Table:     tbl,
				Columns:   buildIndexColumns(con),
				Vector:    true,
				IndexType: vectorIndexHNSW,
				Visible:   true,
			}
			applyIndexOptions(vecIdx, con.IndexOptions)
			tbl.Indexes = append(tbl.Indexes, vecIdx)
		}
	}

	// Without a primary key TiDB v8.5.5 refuses a table whose implicit one is
	// invisible. A snapshot does not keep the declaration order the check needs,
	// and the table it describes passed the check on the server.
	if !hasPK && declared {
		if err := checkImplicitPrimaryKeyVisible(tbl, tbl.Indexes[columnIndexes:], tbl.Indexes[:columnIndexes]); err != nil {
			return err
		}
	}

	for _, cc := range columnChecks {
		conName := cc.Name
		if conName == "" {
			unnamedCheckCount++
			conName = fmt.Sprintf("%s_chk_%d", tableName, unnamedCheckCount)
		}
		if err := validateCheckConstraint(tbl, conName, cc.Expr); err != nil {
			return err
		}
		tbl.Constraints = append(tbl.Constraints, &Constraint{
			Name:        conName,
			Type:        ConCheck,
			Table:       tbl,
			CheckExpr:   checkExprSQL(cc.Expr),
			NotEnforced: cc.NotEnforced,
		})
	}

	// TiDB keeps a table's keys in the order buildTableInfo meets them: the
	// table-level ones first, then those written on columns, in column order
	// (`b INT UNIQUE, KEY k (a)` lists k before b, read on 2026-11-06). The
	// catalog built the column-level ones first, for the implicit primary key
	// check above, and moves them after the rest here.
	if columnIndexes > 0 && columnIndexes < len(tbl.Indexes) {
		reordered := make([]*Index, 0, len(tbl.Indexes))
		reordered = append(reordered, tbl.Indexes[columnIndexes:]...)
		reordered = append(reordered, tbl.Indexes[:columnIndexes]...)
		tbl.Indexes = reordered
	}

	// TiDB numbers foreign keys by ID, not by name: a table created with one
	// named fk_7 still gives the next unnamed one fk_2 (read on 2026-11-06).
	// A table loaded from a snapshot comes through here too, with only its
	// foreign keys' count to go on.
	tbl.maxForeignKeyID = foreignKeyID

	// Process deferred FK backing indexes now that all explicit indexes are in place.
	for _, fk := range pendingFKs {
		if err := ensureFKBackingIndex(tbl, fk.conName, fk.cols, fk.idxCols); err != nil {
			return err
		}
	}

	// Validate foreign key constraints (unless foreign_key_checks=0).
	if c.foreignKeyChecks {
		if err := c.validateForeignKeys(db, tbl); err != nil {
			return err
		}
	}

	// Process partition clause. v8.5.5 runs SYSTEM_TIME partitioning and leaves the table with
	// none, whatever its keys cover.
	if stmt.Partitions != nil && stmt.Partitions.Type != nodes.PartitionSystemTime {
		if err := validatePartitionExpr(tbl, stmt.Partitions); err != nil {
			return err
		}
		if err := checkPartitionDefinitions(tbl, stmt.Partitions); err != nil {
			return err
		}
		if err := c.validatePartitionPolicies(stmt.Partitions.Partitions); err != nil {
			return err
		}
		if err := validateCreateTableUniqueKeys(tbl, stmt.Partitions); err != nil {
			return err
		}
		tbl.Partitioning = buildPartitionInfo(stmt.Partitions)
		tbl.Partitioning.keyColumns = partitionKeyColumns(tbl, stmt.Partitions)
		if stmt.Partitions.Interval != nil {
			if err := applyPartitionInterval(tbl, stmt.Partitions, tbl.Partitioning); err != nil {
				return err
			}
		}
	}

	// Phase 3: analyze DEFAULT, GENERATED, and CHECK expressions now that all
	// columns are present in the table.
	c.analyzeTableExpressions(tbl, stmt)

	db.putTable(key, tbl)
	return nil
}

// nameTakenFor reports whether key is taken for a new table: by another local
// temporary table for a temporary one, and by a table, view or sequence of
// the schema for any other. A local temporary table and a schema object may
// share a name (read on v8.5.5).
func (db *Database) nameTakenFor(key string, temporary bool) bool {
	if temporary {
		return db.TempTables[key] != nil
	}
	return db.Tables[key] != nil || db.Views[key] != nil || db.Sequences[key] != nil
}

// putTable installs tbl under key, in TempTables for a local temporary table.
func (db *Database) putTable(key string, tbl *Table) {
	if !tbl.Temporary {
		db.Tables[key] = tbl
		return
	}
	if db.TempTables == nil {
		db.TempTables = make(map[string]*Table)
	}
	db.TempTables[key] = tbl
}

// analyzeTableExpressions performs best-effort semantic analysis on DEFAULT,
// GENERATED, and CHECK expressions after all columns have been added to the table.
func (c *Catalog) analyzeTableExpressions(tbl *Table, stmt *nodes.CreateTableStmt) {
	// Analyze DEFAULT and GENERATED expressions from column definitions.
	for i, colDef := range stmt.Columns {
		if i >= len(tbl.Columns) {
			break
		}
		col := tbl.Columns[i]

		// Top-level DEFAULT.
		if colDef.DefaultValue != nil {
			if analyzed, err := c.AnalyzeStandaloneExpr(colDef.DefaultValue, tbl); err == nil {
				col.DefaultAnalyzed = analyzed
			}
		}

		// Column-constraint DEFAULT (may override top-level).
		for _, cc := range colDef.Constraints {
			if cc.Type == nodes.ColConstrDefault && cc.Expr != nil {
				if analyzed, err := c.AnalyzeStandaloneExpr(cc.Expr, tbl); err == nil {
					col.DefaultAnalyzed = analyzed
				}
			}
		}

		// GENERATED ALWAYS AS.
		if colDef.Generated != nil {
			if analyzed, err := c.AnalyzeStandaloneExpr(colDef.Generated.Expr, tbl); err == nil {
				col.GeneratedAnalyzed = analyzed
			}
		}
	}

	// Analyze CHECK expressions on constraints, in the order they were added:
	// the table-level ones, then those written on columns.
	checkIdx := 0
	for _, con := range stmt.Constraints {
		if con.Type == nodes.ConstrCheck && con.Expr != nil {
			for checkIdx < len(tbl.Constraints) {
				if tbl.Constraints[checkIdx].Type == ConCheck {
					if analyzed, err := c.AnalyzeStandaloneExpr(con.Expr, tbl); err == nil {
						tbl.Constraints[checkIdx].CheckAnalyzed = analyzed
					}
					checkIdx++
					break
				}
				checkIdx++
			}
		}
	}
	for _, colDef := range stmt.Columns {
		for _, cc := range colDef.Constraints {
			if cc.Type == nodes.ColConstrCheck && cc.Expr != nil {
				// Find matching CHECK constraint by index.
				for checkIdx < len(tbl.Constraints) {
					if tbl.Constraints[checkIdx].Type == ConCheck {
						if analyzed, err := c.AnalyzeStandaloneExpr(cc.Expr, tbl); err == nil {
							tbl.Constraints[checkIdx].CheckAnalyzed = analyzed
						}
						checkIdx++
						break
					}
					checkIdx++
				}
			}
		}
	}
}

// partitionExprSQL writes a partitioning expression as TiDB v8.5.5 stores it:
// function names upper-cased, and arithmetic with no spaces around its
// operators (PARTITION BY HASH ((`a`+`b`)), where a generated column keeps
// them).
func partitionExprSQL(expr nodes.ExprNode) string {
	return compactArithmetic(upperFuncNames(nodeToSQL(expr)))
}

// compactArithmetic drops the spaces around + - * / and % outside quoted text.
func compactArithmetic(s string) string {
	var b strings.Builder
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			b.WriteByte(ch)
			if ch == '\\' && quote != '`' && i+1 < len(s) {
				i++
				b.WriteByte(s[i])
			} else if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"', '`':
			quote = ch
		case ' ':
			if i+2 < len(s) && strings.IndexByte("+-*/%", s[i+1]) >= 0 && s[i+2] == ' ' {
				b.WriteByte(s[i+1])
				i += 2
				continue
			}
		}
		b.WriteByte(ch)
	}
	return b.String()
}

// upperFuncNames uppercases every function name in a deparsed partition
// expression, which is how TiDB v8.5.5 writes it in SHOW CREATE: YEAR(`c`),
// TO_DAYS(`c`). A function name is a bare identifier immediately followed by
// '(' — column names are backtick-quoted, so they are never touched.
func upperFuncNames(s string) string {
	isIdentStart := func(c byte) bool {
		return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
	}
	isIdentPart := func(c byte) bool {
		return isIdentStart(c) || (c >= '0' && c <= '9')
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if isIdentStart(s[i]) {
			j := i
			for j < len(s) && isIdentPart(s[j]) {
				j++
			}
			k := j
			for k < len(s) && s[k] == ' ' {
				k++
			}
			if k < len(s) && s[k] == '(' {
				b.WriteString(strings.ToUpper(s[i:j]))
			} else {
				b.WriteString(s[i:j])
			}
			i = j
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// buildPartitionInfo converts an AST PartitionClause to a catalog PartitionInfo,
// keeping what TiDB keeps. v8.5.5 reads LINEAR, KEY ALGORITHM, a partition's
// ENGINE and the whole SUBPARTITION clause and stores none of them: SHOW CREATE
// TABLE writes `LINEAR HASH (a)` as `HASH (a)` and a subpartitioned table with no
// subpartitions (read on 2026-11-06).
func buildPartitionInfo(pc *nodes.PartitionClause) *PartitionInfo {
	pi := &PartitionInfo{
		NumParts: pc.NumParts,
	}

	switch pc.Type {
	case nodes.PartitionRange:
		if len(pc.Columns) > 0 {
			pi.Type = "RANGE COLUMNS"
			pi.Columns = pc.Columns
		} else {
			pi.Type = "RANGE"
			pi.Expr = partitionExprSQL(pc.Expr)
		}
	case nodes.PartitionList:
		if len(pc.Columns) > 0 {
			pi.Type = "LIST COLUMNS"
			pi.Columns = pc.Columns
		} else {
			pi.Type = "LIST"
			pi.Expr = partitionExprSQL(pc.Expr)
		}
	case nodes.PartitionHash:
		pi.Type = "HASH"
		pi.Expr = partitionExprSQL(pc.Expr)
	case nodes.PartitionKey:
		pi.Type = "KEY"
		pi.Columns = pc.Columns
	}

	// Partition definitions.
	for _, pd := range pc.Partitions {
		pdi := &PartitionDefInfo{
			Name: pd.Name,
		}
		if pd.Values != nil {
			pdi.ValueExpr = partitionValueToString(pd.Values, pc.Type)
		}
		for _, opt := range pd.Options {
			switch toLower(opt.Name) {
			case "comment":
				pdi.Comment = opt.Value
			case "placement policy":
				pdi.PlacementPolicy = resolvePolicyRef(opt.Value)
			}
		}
		pi.Partitions = append(pi.Partitions, pdi)
	}

	// Auto-generate partition definitions for HASH/KEY. With PARTITIONS N the
	// names are p0, p1, ..., p(N-1); without it TiDB defaults to a single
	// partition p0 (CREATE TABLE ... PARTITION BY HASH(id) yields PARTITIONS 1).
	if len(pi.Partitions) == 0 && (pi.Type == "HASH" || pi.Type == "KEY") {
		count := pi.NumParts
		if count == 0 {
			count = 1
		}
		for i := 0; i < count; i++ {
			pi.Partitions = append(pi.Partitions, &PartitionDefInfo{
				Name: fmt.Sprintf("p%d", i),
			})
		}
	}

	return pi
}

// partitionValueToString converts a partition value node to SQL string.
func partitionValueToString(v nodes.Node, ptype nodes.PartitionType) string {
	switch n := v.(type) {
	case *nodes.String:
		if n.Str == "MAXVALUE" {
			return "MAXVALUE"
		}
		return n.Str
	case *nodes.List:
		parts := make([]string, len(n.Items))
		for i, item := range n.Items {
			if subList, ok := item.(*nodes.List); ok {
				// Tuple: (val1, val2) for multi-column LIST COLUMNS
				subParts := make([]string, len(subList.Items))
				for j, sub := range subList.Items {
					subParts[j] = partitionBoundSQL(sub)
				}
				parts[i] = "(" + strings.Join(subParts, ",") + ")"
			} else {
				parts[i] = partitionBoundSQL(item)
			}
		}
		return strings.Join(parts, ",")
	case nodes.ExprNode:
		return nodeToSQL(n)
	default:
		return ""
	}
}

// partitionBoundSQL renders one bound in a partition's value list. MAXVALUE
// reaches it as a String beside the expressions, as in RANGE COLUMNS
// VALUES LESS THAN (5, MAXVALUE); asserting every item to an expression
// panicked Exec on that statement.
func partitionBoundSQL(n nodes.Node) string {
	switch n := n.(type) {
	case *nodes.String:
		return n.Str
	case nodes.ExprNode:
		return nodeToSQL(n)
	}
	return ""
}

// validateForeignKeys checks all FK constraints on a table against the referenced tables.
// It validates: (1) referenced table exists, (2) referenced columns have an index,
// (3) column types are compatible.
func (c *Catalog) validateForeignKeys(db *Database, tbl *Table) error {
	for _, con := range tbl.Constraints {
		if con.Type != ConForeignKey {
			continue
		}
		if err := c.validateSingleFK(db, tbl, con); err != nil {
			return err
		}
	}
	return nil
}

// validateSingleFK validates a single FK constraint against its referenced table.
func (c *Catalog) validateSingleFK(db *Database, tbl *Table, con *Constraint) error {
	// TiDB v8.5.5 refuses a foreign key whose referencing column is a VIRTUAL
	// generated column (3733); a STORED generated column is allowed. It also
	// refuses ON DELETE/UPDATE SET NULL referencing a NOT NULL column (1830).
	// Both are properties of the referencing table alone, checked before the
	// referenced table is resolved.
	setNull := con.OnDelete == "SET NULL" || con.OnUpdate == "SET NULL"
	for _, colName := range con.Columns {
		col := tbl.GetColumn(colName)
		if col == nil {
			continue
		}
		if col.Generated != nil && !col.Generated.Stored {
			return errFKCannotUseVirtualColumn(con.Name, colName)
		}
		if setNull && !col.Nullable {
			return errFKColumnCannotBeNull(colName, con.Name)
		}
	}

	// Resolve the referenced table.
	refDBName := con.RefDatabase
	var refDB *Database
	if refDBName != "" {
		refDB = c.GetDatabase(refDBName)
	} else {
		refDB = db
	}

	var refTbl *Table
	if refDB != nil {
		// Self-referencing FK: the table being created references itself.
		if toLower(con.RefTable) == toLower(tbl.Name) && refDB == db {
			refTbl = tbl
		} else {
			// A foreign key references the schema's table, never a local
			// temporary table that shadows it.
			refTbl = refDB.Tables[toLower(con.RefTable)]
		}
	}

	if refTbl == nil {
		return errFKNoRefTable(con.RefTable)
	}

	// The key names as many referenced columns as columns (1239), each one the
	// referenced table has (3734), before their index is looked for (v8.5.5:
	// REFERENCES customers (id, email) for one column is 1239, REFERENCES
	// customers (nope) 3734).
	if len(con.RefColumns) != len(con.Columns) {
		return errFKKeyRefMismatch(con.Name)
	}
	for _, name := range con.RefColumns {
		if refTbl.GetColumn(name) == nil {
			return &Error{Code: 3734, SQLState: "HY000", Message: fmt.Sprintf(
				"Failed to add the foreign key constraint. Missing column '%s' for constraint '%s' in the referenced table '%s'", name, con.Name, refTbl.Name)}
		}
	}

	// Check that referenced columns have an index (PK or UNIQUE or KEY)
	// that starts with the referenced columns in order.
	if !hasIndexOnColumns(refTbl, con.RefColumns) {
		return errFKMissingIndex(con.Name, con.RefTable)
	}

	// Check column type compatibility.
	for i, colName := range con.Columns {
		if i >= len(con.RefColumns) {
			break
		}
		col := tbl.GetColumn(colName)
		refCol := refTbl.GetColumn(con.RefColumns[i])
		if col == nil || refCol == nil {
			continue
		}
		if !fkTypesCompatible(col, refCol) {
			return errFKIncompatibleColumns(colName, con.RefColumns[i], con.Name)
		}
	}

	return nil
}

// hasIndexOnColumns checks whether a table has an index (PK, UNIQUE, or regular KEY)
// whose leading columns match the given columns.
func hasIndexOnColumns(tbl *Table, cols []string) bool {
	for _, idx := range tbl.Indexes {
		if len(idx.Columns) < len(cols) {
			continue
		}
		match := true
		for i, col := range cols {
			if toLower(idx.Columns[i].Name) != toLower(col) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// fkTypesCompatible checks whether two columns have compatible types for FK relationships.
// MySQL requires that FK and referenced columns have the same storage type.
func fkTypesCompatible(col, refCol *Column) bool {
	// Compare base data types.
	if col.DataType != refCol.DataType {
		return false
	}

	// For integer types, check signedness (unsigned must match).
	colUnsigned := strings.Contains(strings.ToLower(col.ColumnType), "unsigned")
	refUnsigned := strings.Contains(strings.ToLower(refCol.ColumnType), "unsigned")
	if colUnsigned != refUnsigned {
		return false
	}

	// For string types, check charset compatibility.
	if isStringType(col.DataType) {
		colCharset := col.Charset
		refCharset := refCol.Charset
		if colCharset != "" && refCharset != "" && toLower(colCharset) != toLower(refCharset) {
			return false
		}
	}

	return true
}

// extractColumnNames returns column names from an AST constraint.
func extractColumnNames(con *nodes.Constraint) []string {
	if len(con.IndexColumns) > 0 {
		names := make([]string, 0, len(con.IndexColumns))
		for _, ic := range con.IndexColumns {
			if cr, ok := ic.Expr.(*nodes.ColumnRef); ok {
				names = append(names, cr.Column)
			}
		}
		return names
	}
	return con.Columns
}

// buildIndexColumns converts AST IndexColumn list to catalog IndexColumn list.
func buildIndexColumns(con *nodes.Constraint) []*IndexColumn {
	if len(con.IndexColumns) > 0 {
		result := make([]*IndexColumn, 0, len(con.IndexColumns))
		for _, ic := range con.IndexColumns {
			idxCol := &IndexColumn{
				Length:     ic.Length,
				Descending: ic.Desc,
			}
			// `((v))` is a functional key part over a column, which a vector index requires.
			if cr, ok := ic.Expr.(*nodes.ColumnRef); ok && !ic.Functional {
				idxCol.Name = cr.Column
			} else {
				idxCol.Expr = generationExpr(ic.Expr)
			}
			result = append(result, idxCol)
		}
		return result
	}
	// Fallback to simple column names.
	result := make([]*IndexColumn, 0, len(con.Columns))
	for _, name := range con.Columns {
		result = append(result, &IndexColumn{Name: name})
	}
	return result
}

// allocIndexName generates a unique index name based on the first column,
// appending _2, _3, etc. on collision.
func allocIndexName(tbl *Table, baseName string) string {
	candidate := baseName
	suffix := 2
	// "PRIMARY" is reserved for the primary key, so an auto-name that would land
	// on it is bumped: TiDB names a UNIQUE KEY over a column named `PRIMARY`
	// PRIMARY_2, not PRIMARY (measured on v8.5.5).
	for indexNameExists(tbl, candidate) || strings.EqualFold(candidate, "PRIMARY") {
		candidate = fmt.Sprintf("%s_%d", baseName, suffix)
		suffix++
	}
	return candidate
}

// autoIndexName returns the name for an unnamed secondary index: based on its
// first plain column, or, for an index whose key parts are all expressions,
// TiDB's expression_index / expression_index_2 (measured on v8.5.5).
func autoIndexName(tbl *Table, cols []string) string {
	if len(cols) > 0 {
		return allocIndexName(tbl, cols[0])
	}
	return allocIndexName(tbl, "expression_index")
}

// hasIndexCoveringColumns returns true if the table already has an index whose
// leading columns match the given FK columns (left-prefix match). MySQL 8.0
// reuses such an index instead of creating an implicit backing index for the FK.
func hasIndexCoveringColumns(tbl *Table, fkCols []string) bool {
	for _, idx := range tbl.Indexes {
		if len(idx.Columns) < len(fkCols) {
			continue
		}
		match := true
		for i, col := range fkCols {
			if !strings.EqualFold(idx.Columns[i].Name, col) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// fkName returns the name a foreign key takes, and the index it adds when
// none serves it: the CONSTRAINT symbol, else the name after FOREIGN KEY,
// else "" for a generated one (verified on v8.5.5).
func fkName(con *nodes.Constraint) string {
	if con.Name != "" {
		return con.Name
	}
	return con.IndexName
}

// ensureFKBackingIndex creates an implicit backing index for FK columns
// if no existing index already covers them (MySQL 8.0 behavior).
// MySQL uses the constraint name as the index name when provided;
// otherwise falls back to the first column name via allocIndexName.
func ensureFKBackingIndex(tbl *Table, conName string, cols []string, idxCols []*IndexColumn) error {
	if hasIndexCoveringColumns(tbl, cols) {
		return nil
	}
	idxName := conName
	if idxName == "" {
		idxName = allocIndexName(tbl, cols[0])
	}
	// TiDB names the index after the foreign key and refuses the statement
	// when another index already has that name, rather than choosing another:
	// 1061 from addIndexForForeignKey in CREATE TABLE and from createIndex in
	// ALTER TABLE (pkg/ddl/create_table.go, executor.go).
	if indexNameExists(tbl, idxName) {
		return errDupKeyName(idxName)
	}
	tbl.Indexes = append(tbl.Indexes, &Index{
		Name:    idxName,
		Table:   tbl,
		Columns: idxCols,
		Visible: true,
	})
	return nil
}

func indexNameExists(tbl *Table, name string) bool {
	key := toLower(name)
	for _, idx := range tbl.Indexes {
		if toLower(idx.Name) == key {
			return true
		}
	}
	return false
}

func indexTypeOrDefault(indexType, defaultType string) string {
	if indexType != "" {
		return indexType
	}
	return defaultType
}

// resolveIndexUsingType returns the index type a statement declares, from the two
// positions the grammar lets an index_type clause stand in: before the key parts
// (the dedicated indexType slot) and among the index_option list after them.
//
// A statement may fill both, and the one written last stands, which is why the
// options are scanned after the leading slot rather than before it. Read against
// mysql:8.0 on 2026-11-04 through SHOW CREATE TABLE, which echoes the type it kept:
// `CREATE INDEX i ON t (a) TYPE BTREE` comes back as `USING BTREE`, while
// `CREATE INDEX i TYPE BTREE ON t (a) TYPE HASH` and
// `KEY k USING BTREE (a) USING HASH` come back with no index type at all, the HASH
// each of them kept having become a BTREE index by itself.
//
// Either spelling of the clause, USING or TYPE, reaches here as an option named
// USING. "" means the statement named no index type.
func resolveIndexUsingType(indexType string, opts []*nodes.IndexOption) string {
	declared := strings.ToUpper(indexType)
	for _, opt := range opts {
		if strings.EqualFold(opt.Name, "USING") {
			if s, ok := opt.Value.(*nodes.StringLit); ok {
				declared = strings.ToUpper(s.Value)
			}
		}
	}
	// TiDB has no hash index: it coerces USING HASH to a BTREE index, which is
	// what INFORMATION_SCHEMA.STATISTICS then reports (BTREE), the same value a
	// synced schema loads back. SHOW CREATE TABLE writes no USING clause either
	// way (read against pingcap/tidb:v8.5.5 on 2026-11-09).
	if declared == "HASH" {
		declared = "BTREE"
	}
	return declared
}

// resolveConstraintIndexType returns the index type from a constraint, from either
// of the positions resolveIndexUsingType reads.
func resolveConstraintIndexType(con *nodes.Constraint) string {
	return resolveIndexUsingType(con.IndexType, con.IndexOptions)
}

// vectorIndexName returns the name a vector index goes by: its own, or for one
// left unnamed, the name of its one column or, for its usual functional key part,
// the name v8.5.5 gives any unnamed key over an expression: expression_index, then
// expression_index_2.
func vectorIndexName(tbl *Table, con *nodes.Constraint, cols []string) string {
	if con.Name != "" {
		return con.Name
	}
	if len(cols) > 0 {
		return allocIndexName(tbl, cols[0])
	}
	return allocIndexName(tbl, "expression_index")
}

// vectorIndexHNSW is a vector index's type. It is the only one it has, and the grammar's actions
// refuse any other, so every vector index that parses has it, whichever way it spelled that:
// CREATE VECTOR INDEX lets a type among the options win and a constraint lets the one before the
// key parts win, and with neither the action writes HNSW itself.
//
// Ref: CreateIndexStmt and ConstraintVectorIndex in TiDB v8.5.5 pkg/parser/parser.y.
const vectorIndexHNSW = "HNSW"

// checkNonVectorHNSW refuses HNSW on a key that is no vector index, as v8.5.5
// does when it builds the key: `ALTER TABLE t ADD KEY USING HNSW (c)` and
// `CREATE TABLE t (a INT, KEY USING HNSW (a))` answer 8200, after the key's
// columns (1072) and name (1061) are judged (measured on v8.5.5). A PRIMARY
// KEY that CREATE TABLE declares takes no type and runs.
func checkNonVectorHNSW(indexType string) error {
	if strings.EqualFold(indexType, vectorIndexHNSW) {
		return &Error{Code: ErrUnsupportedDDL, SQLState: sqlState(ErrUnsupportedDDL),
			Message: "Unsupported add vector index: Only support vector index with HNSW type, but it's non-vector index"}
	}
	return nil
}

// applyIndexOptions extracts COMMENT, VISIBLE/INVISIBLE, and KEY_BLOCK_SIZE
// from AST IndexOptions and applies them to the given Index.
func applyIndexOptions(idx *Index, opts []*nodes.IndexOption) {
	for _, opt := range opts {
		switch strings.ToUpper(opt.Name) {
		case "COMMENT":
			if s, ok := opt.Value.(*nodes.StringLit); ok {
				idx.Comment = s.Value
			}
		case "VISIBLE":
			idx.Visible = true
		case "INVISIBLE":
			idx.Visible = false
		case "KEY_BLOCK_SIZE":
			switch n := opt.Value.(type) {
			case *nodes.Integer:
				idx.KeyBlockSize = int(n.Ival)
			case *nodes.IntLit:
				idx.KeyBlockSize = int(n.Value)
			}
		// TiDB's GLOBAL and LOCAL. The option list may hold both, and the
		// last one decides, as the grammar's own action does. Dropping GLOBAL
		// here left the partition-coverage check applying the local rule to a
		// global index, which is the 8264 that option exists to avoid.
		case "GLOBAL":
			idx.Global = true
		case "LOCAL":
			idx.Global = false
		}
	}
}

func findForeignKey(tbl *Table, name string) *Constraint {
	for _, con := range tbl.Constraints {
		if con.Type == ConForeignKey && eqFoldStr(con.Name, name) {
			return con
		}
	}
	return nil
}

// errCannotAddForeign is 1215, which TiDB answers for a foreign key whose name
// another one on the table already has.
func errCannotAddForeign() error {
	return &Error{Code: 1215, SQLState: "HY000", Message: "Cannot add foreign key constraint"}
}

// nextCheckNumber returns the next available check constraint number for auto-naming.
// MySQL uses tableName_chk_N where N starts at 1 and increments, skipping existing names.
func nextCheckNumber(tbl *Table) int {
	n := 1
	for {
		name := fmt.Sprintf("%s_chk_%d", tbl.Name, n)
		exists := false
		for _, c := range tbl.Constraints {
			if toLower(c.Name) == toLower(name) {
				exists = true
				break
			}
		}
		if !exists {
			return n
		}
		n++
	}
}

func isStringType(dt string) bool {
	switch dt {
	case "char", "varchar", "tinytext", "text", "mediumtext", "longtext",
		"enum", "set":
		return true
	}
	return false
}

// convertToBinaryType converts a string-type column with CHARACTER SET binary
// to the equivalent binary type (char->binary, varchar->varbinary, text->blob, etc.).
func convertToBinaryType(col *Column, dt *nodes.DataType) *Column {
	switch col.DataType {
	case "char":
		col.DataType = "binary"
		length := dt.Length
		if length == 0 {
			length = 1
		}
		col.ColumnType = fmt.Sprintf("binary(%d)", length)
	case "varchar":
		col.DataType = "varbinary"
		col.ColumnType = fmt.Sprintf("varbinary(%d)", dt.Length)
	case "tinytext":
		col.DataType = "tinyblob"
		col.ColumnType = "tinyblob"
	case "text":
		col.DataType = "blob"
		col.ColumnType = "blob"
	case "mediumtext":
		col.DataType = "mediumblob"
		col.ColumnType = "mediumblob"
	case "longtext":
		col.DataType = "longblob"
		col.ColumnType = "longblob"
	}
	// Binary types don't have charset/collation in SHOW CREATE TABLE.
	col.Charset = ""
	col.Collation = ""
	return col
}

// generationExpr writes a generated column's expression, or an expression key
// part's, as TiDB stores it: restored with RestoreForGeneratedColumn (pkg/ddl
// create_table.go; index.go buildHiddenColumnInfoWithCheck for a key part, which
// TiDB keeps as a hidden generated column), which keeps the parentheses the
// expression was written with and gives each string literal its character set.
func generationExpr(node nodes.ExprNode) string {
	return deparse.RestoreWith(node, deparse.RestoreForGeneratedColumn)
}

// checkExprSQL writes a CHECK constraint's expression as TiDB v8.5.5 stores
// it: as the catalog writes an expression, with the not-equal operator spelled
// != (CHECK ((`first_name` != `last_name`)) for first_name <> last_name).
func checkExprSQL(node nodes.ExprNode) string {
	s := nodeToSQL(node)
	var b strings.Builder
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			b.WriteByte(ch)
			if ch == '\\' && quote != '`' && i+1 < len(s) {
				i++
				b.WriteByte(s[i])
			} else if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' || ch == '`' {
			quote = ch
		} else if strings.HasPrefix(s[i:], " <> ") {
			b.WriteString(" != ")
			i += 3
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func nodeToSQL(node nodes.ExprNode) string {
	return deparse.Deparse(node)
}

// defaultToSQL writes a column default the way the catalog keeps it: an
// expression default in its parentheses, so it stays apart from a literal, and
// TRUE and FALSE as the 1 and 0 TiDB stores for them.
func defaultToSQL(node nodes.ExprNode) string {
	// A NOW()/CURRENT_TIMESTAMP-family default is recorded the way TiDB's
	// information_schema.COLUMN_DEFAULT spells it, so a parsed-DDL column matches
	// what a live TiDB sync reads back.
	if s, ok := currentTimestampSpelling(node); ok {
		return s
	}
	switch n := node.(type) {
	case *nodes.ParenExpr:
		return "(" + nodeToSQL(n.Expr) + ")"
	case *nodes.BoolLit:
		if n.Value {
			return "1"
		}
		return "0"
	}
	return nodeToSQL(node)
}

// currentTimestampSpelling renders a NOW()/CURRENT_TIMESTAMP-family temporal
// function the way TiDB's information_schema spells it in COLUMN_DEFAULT and in
// the "on update" part of EXTRA — CURRENT_TIMESTAMP, with the precision when one
// is given (CURRENT_TIMESTAMP(3)) — and reports whether node is one. The catalog
// stores DEFAULT and ON UPDATE with this spelling (rather than the internal
// deparsed `now()`) so a column built from parsed DDL compares equal to the same
// column read back by a live sync, which is what Bytebase's metadata path needs.
func currentTimestampSpelling(node nodes.ExprNode) (string, bool) {
	fn, ok := node.(*nodes.FuncCallExpr)
	if !ok || !nowFamilyDefaultFuncs[strings.ToLower(fn.Name)] {
		return "", false
	}
	if len(fn.Args) > 0 {
		if lit, ok := fn.Args[0].(*nodes.IntLit); ok && lit.Value > 0 {
			return fmt.Sprintf("CURRENT_TIMESTAMP(%d)", lit.Value), true
		}
	}
	return "CURRENT_TIMESTAMP", true
}

// onUpdateToSQL records an ON UPDATE clause with the same information_schema
// spelling as a default (CURRENT_TIMESTAMP[(fsp)]); anything else is kept as
// deparsed.
func onUpdateToSQL(node nodes.ExprNode) string {
	if s, ok := currentTimestampSpelling(node); ok {
		return s
	}
	return nodeToSQL(node)
}

func binaryOpToString(op nodes.BinaryOp) string {
	switch op {
	case nodes.BinOpAdd:
		return "+"
	case nodes.BinOpSub:
		return "-"
	case nodes.BinOpMul:
		return "*"
	case nodes.BinOpDiv:
		return "/"
	case nodes.BinOpMod:
		return "%"
	case nodes.BinOpEq:
		return "="
	case nodes.BinOpNe:
		return "!="
	case nodes.BinOpLt:
		return "<"
	case nodes.BinOpGt:
		return ">"
	case nodes.BinOpLe:
		return "<="
	case nodes.BinOpGe:
		return ">="
	case nodes.BinOpAnd:
		return "and"
	case nodes.BinOpOr:
		return "or"
	case nodes.BinOpBitAnd:
		return "&"
	case nodes.BinOpBitOr:
		return "|"
	case nodes.BinOpBitXor:
		return "^"
	case nodes.BinOpShiftLeft:
		return "<<"
	case nodes.BinOpShiftRight:
		return ">>"
	case nodes.BinOpDivInt:
		return "DIV"
	case nodes.BinOpXor:
		return "XOR"
	case nodes.BinOpRegexp:
		return "REGEXP"
	case nodes.BinOpLikeEscape:
		return "LIKE"
	case nodes.BinOpNullSafeEq:
		return "<=>"
	case nodes.BinOpJsonExtract:
		return "->"
	case nodes.BinOpJsonUnquote:
		return "->>"
	default:
		return "?"
	}
}

// charsetMaxLen returns the maximum bytes per character of a charset, used for
// TiDB's implicit length-driven TEXT/VARCHAR promotions. An unknown charset
// falls back to 1, which never over-promotes.
func charsetMaxLen(cs string) int {
	switch strings.ToLower(cs) {
	case "utf8mb4", "utf16", "utf16le", "utf32":
		return 4
	case "utf8", "utf8mb3", "ujis", "eucjpms":
		return 3
	case "gbk", "big5", "sjis", "euckr", "gb2312", "cp932", "ucs2":
		return 2
	default:
		return 1
	}
}

// textTierForBytes returns the smallest TEXT variant whose capacity holds the
// given byte length, matching TiDB v8.5.5's choice of tinytext (<=255), text
// (<=65535), mediumtext (<=16777215) or longtext.
func textTierForBytes(bytes int64) string {
	switch {
	case bytes <= 255:
		return "tinytext"
	case bytes <= 65535:
		return "text"
	case bytes <= 16777215:
		return "mediumtext"
	default:
		return "longtext"
	}
}

// promoteDeclaredType applies the implicit, length-driven type promotions TiDB
// v8.5.5 performs so the stored type is not the declared one: FLOAT(M>24) without
// a scale becomes DOUBLE, a VARCHAR whose byte length exceeds 65535 becomes the
// smallest TEXT type that holds it, and TEXT(N)/BLOB(N) become the TINY/…/LONG
// variant sized by byte length (measured on a live container, 2026-11-09). It
// returns the promoted base type name, or "" when the declared type stands.
// charset is the column's effective charset, which sets the bytes-per-character
// for the TEXT and VARCHAR cases.
func promoteDeclaredType(dt *nodes.DataType, charset string) string {
	name := strings.ToLower(dt.Name)
	switch name {
	case "float":
		if dt.Length > 24 && !dt.HasScale {
			return "double"
		}
	case "varchar":
		if dt.Length > 0 {
			if bytes := int64(dt.Length) * int64(charsetMaxLen(charset)); bytes > 65535 {
				return textTierForBytes(bytes)
			}
		}
	case "text":
		if dt.Length > 0 {
			return textTierForBytes(int64(dt.Length) * int64(charsetMaxLen(charset)))
		}
	case "blob":
		if dt.Length > 0 {
			tier := textTierForBytes(int64(dt.Length))
			return strings.Replace(tier, "text", "blob", 1)
		}
	}
	return ""
}

func formatColumnType(dt *nodes.DataType) string {
	name := strings.ToLower(dt.Name)

	// MySQL type aliases: BOOLEAN/BOOL → tinyint(1), NUMERIC → decimal, SERIAL → bigint unsigned
	// GEOMETRYCOLLECTION → geomcollection (MySQL 8.0 normalized form)
	switch name {
	case "boolean":
		// BOOL takes the numeric modifiers (BooleanType FieldOpts, parser.y:12919,
		// v8.5.5) and keeps them: TiDB writes BOOL UNSIGNED as tinyint(1) unsigned.
		t := "tinyint(1)"
		if dt.Unsigned || dt.Zerofill {
			t += " unsigned"
		}
		if dt.Zerofill {
			t += " zerofill"
		}
		return t
	case "numeric":
		name = "decimal"
	case "serial":
		return "bigint unsigned"
	case "geometrycollection":
		name = "geomcollection"
	case "float":
		// FLOAT(n) is a precision in bits, which picks the type and is not kept: TiDB v8.5.5
		// shows FLOAT(10) as float and FLOAT(30) as double. With a scale the first number is
		// no such thing, and FLOAT(30,0) stays float.
		if dt.Length > 24 && !dt.HasScale {
			name = "double"
		}
	}

	var buf strings.Builder
	buf.WriteString(name)

	// Integer display width, as TiDB's FieldType.CompactStr writes it: dropped,
	// except under ZEROFILL (with default widths per type: tinyint(3),
	// smallint(5), mediumint(8), int(10), bigint(20)) and for tinyint(1), which
	// keeps its width because connectors read it as a boolean.
	isIntType := isIntegerType(name)
	if isIntType {
		if name == "tinyint" && dt.Length == 1 && !dt.Zerofill {
			buf.WriteString("(1)")
		} else if dt.Zerofill {
			width := dt.Length
			if width == 0 {
				width = defaultIntDisplayWidth(name, true) // ZEROFILL implies UNSIGNED
			}
			fmt.Fprintf(&buf, "(%d)", width)
		}
		// Non-zerofill integer types: strip display width (MySQL 8.0 deprecated)
	} else if name == "decimal" && dt.Length == 0 && dt.Scale == 0 {
		// DECIMAL with no precision → MySQL shows decimal(10,0)
		buf.WriteString("(10,0)")
	} else if isTextBlobLengthStripped(name) {
		// TEXT(n) and BLOB(n) — MySQL stores the length internally but
		// SHOW CREATE TABLE displays just TEXT / BLOB without the length.
		// Do not emit length.
	} else if name == "year" {
		// TiDB writes every YEAR column as year(4).
		buf.WriteString("(4)")
	} else if name == "bit" && dt.Length == 0 {
		buf.WriteString("(1)")
	} else if (name == "char" || name == "binary") && dt.Length == 0 {
		// CHAR/BINARY with no length → MySQL shows char(1)/binary(1)
		buf.WriteString("(1)")
	} else if dt.Length > 0 && dt.Scale > 0 {
		fmt.Fprintf(&buf, "(%d,%d)", dt.Length, dt.Scale)
	} else if name == "float" || name == "double" {
		// Without a scale neither shows a precision: TiDB v8.5.5 shows DOUBLE(10,0) as double,
		// and DOUBLE(10) is a syntax error there, so printing it would not read back.
	} else if name == "decimal" && dt.Length > 0 {
		fmt.Fprintf(&buf, "(%d,0)", dt.Length)
	} else if dt.Length > 0 {
		fmt.Fprintf(&buf, "(%d)", dt.Length)
	}

	if len(dt.EnumValues) > 0 {
		buf.WriteString("(")
		for i, v := range dt.EnumValues {
			if i > 0 {
				buf.WriteString(",")
			}
			buf.WriteString("'" + escapeEnumValue(v) + "'")
		}
		buf.WriteString(")")
	}
	// YEAR takes UNSIGNED and ZEROFILL and keeps neither: TiDB's SHOW CREATE
	// TABLE writes `year(4)` for `year unsigned zerofill`, so a column that was
	// declared with them is not one that reports them.
	if name != "year" {
		// ZEROFILL implies UNSIGNED, which SHOW CREATE TABLE writes out.
		if dt.Unsigned || dt.Zerofill {
			buf.WriteString(" unsigned")
		}
		if dt.Zerofill {
			buf.WriteString(" zerofill")
		}
	}
	return buf.String()
}

// isIntegerType returns true for MySQL integer types.
func isIntegerType(dt string) bool {
	switch dt {
	case "tinyint", "smallint", "mediumint", "int", "integer", "bigint":
		return true
	}
	return false
}

// defaultIntDisplayWidth returns the default display width for integer types
// when ZEROFILL is used. These are the MySQL defaults.
func defaultIntDisplayWidth(typeName string, unsigned bool) int {
	switch typeName {
	case "tinyint":
		if unsigned {
			return 3
		}
		return 4
	case "smallint":
		if unsigned {
			return 5
		}
		return 6
	case "mediumint":
		if unsigned {
			return 8
		}
		return 9
	case "int", "integer":
		if unsigned {
			return 10
		}
		return 11
	case "bigint":
		if unsigned {
			return 20
		}
		return 20
	}
	return 11
}

// isTextBlobLengthStripped returns true for types where MySQL strips the length
// in SHOW CREATE TABLE output (TEXT(n) → text, BLOB(n) → blob).
func isTextBlobLengthStripped(dt string) bool {
	switch dt {
	case "text", "blob":
		return true
	}
	return false
}

// escapeEnumValue escapes single quotes in ENUM/SET values for SHOW CREATE TABLE.
// MySQL escapes a single quote in enum values by doubling it.
func escapeEnumValue(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// createTableLike implements CREATE TABLE t2 LIKE t1.
// It copies the structure (columns, indexes, constraints) from the source table.
func (c *Catalog) createTableLike(db *Database, tableName, key string, stmt *nodes.CreateTableStmt) error {
	// Resolve source table.
	srcDBName := stmt.Like.Schema
	srcDB, err := c.resolveDatabase(srcDBName)
	if err != nil {
		return err
	}
	srcKey := toLower(stmt.Like.Name)
	srcTbl := srcDB.GetTable(srcKey)
	if srcTbl != nil && srcTbl.Temporary {
		return errLikeTemporaryTable()
	}
	if srcTbl == nil {
		if srcDB.Views[srcKey] != nil || srcDB.Sequences[srcKey] != nil {
			return errWrongObjectKind(srcDB.Name, stmt.Like.Name, "BASE TABLE")
		}
		return errNoSuchTable(srcDB.Name, stmt.Like.Name)
	}

	if db.nameTakenFor(key, stmt.Temporary) {
		if stmt.IfNotExists {
			return nil
		}
		return errDupTableQualified(db.Name, tableName)
	}
	if (stmt.Temporary || stmt.Global) && srcTbl.Partitioning != nil {
		return errPartitionNoTemporary()
	}

	tbl := &Table{
		Name:         tableName,
		Database:     db,
		Columns:      make([]*Column, 0, len(srcTbl.Columns)),
		colByName:    make(map[string]int),
		Indexes:      make([]*Index, 0, len(srcTbl.Indexes)),
		Constraints:  make([]*Constraint, 0, len(srcTbl.Constraints)),
		Engine:       srcTbl.Engine,
		Charset:      srcTbl.Charset,
		Collation:    srcTbl.Collation,
		Comment:      srcTbl.Comment,
		RowFormat:    srcTbl.RowFormat,
		KeyBlockSize: srcTbl.KeyBlockSize,
		Compression:  srcTbl.Compression,
		Temporary:    stmt.Temporary,
		// LIKE copies TiDB's table options, not the database's placement.
		ShardRowIDBits:  srcTbl.ShardRowIDBits,
		PreSplitRegions: srcTbl.PreSplitRegions,
		AutoIDCache:     srcTbl.AutoIDCache,
		PlacementPolicy: srcTbl.PlacementPolicy,
		TTLColumn:       srcTbl.TTLColumn,
		TTLInterval:     srcTbl.TTLInterval,
		TTLEnable:       srcTbl.TTLEnable,
		TTLJobInterval:  srcTbl.TTLJobInterval,
		// CREATE GLOBAL TEMPORARY TABLE ... LIKE t carries its own ON COMMIT,
		// so these come from the statement and not from the source table.
		GlobalTemporary: stmt.Global,
		OnCommit:        stmt.OnCommit,
	}

	// Copy columns.
	for i, srcCol := range srcTbl.Columns {
		col := &Column{
			Position:      srcCol.Position,
			Name:          srcCol.Name,
			DataType:      srcCol.DataType,
			ColumnType:    srcCol.ColumnType,
			Nullable:      srcCol.Nullable,
			AutoIncrement: srcCol.AutoIncrement,
			Charset:       srcCol.Charset,
			Collation:     srcCol.Collation,
			Comment:       srcCol.Comment,
			OnUpdate:      srcCol.OnUpdate,

			AutoRandom:          srcCol.AutoRandom,
			AutoRandomShardBits: srcCol.AutoRandomShardBits,
			AutoRandomRangeBits: srcCol.AutoRandomRangeBits,
		}
		if srcCol.Default != nil {
			def := *srcCol.Default
			col.Default = &def
		}
		if srcCol.Generated != nil {
			col.Generated = &GeneratedColumnInfo{
				Expr:   srcCol.Generated.Expr,
				Stored: srcCol.Generated.Stored,
			}
		}
		tbl.Columns = append(tbl.Columns, col)
		tbl.colByName[toLower(col.Name)] = i
	}

	// Copy indexes.
	for _, srcIdx := range srcTbl.Indexes {
		idx := &Index{
			Name:         srcIdx.Name,
			Table:        tbl,
			Unique:       srcIdx.Unique,
			Primary:      srcIdx.Primary,
			Fulltext:     srcIdx.Fulltext,
			Spatial:      srcIdx.Spatial,
			Vector:       srcIdx.Vector,
			IndexType:    srcIdx.IndexType,
			Visible:      srcIdx.Visible,
			Comment:      srcIdx.Comment,
			KeyBlockSize: srcIdx.KeyBlockSize,
			Global:       srcIdx.Global,
			// The copy keeps the source key's clustering: TiDB's LIKE of a
			// NONCLUSTERED primary key is NONCLUSTERED (read on 2026-11-06).
			addedByAlter: srcIdx.addedByAlter,
		}
		cols := make([]*IndexColumn, len(srcIdx.Columns))
		for i, sc := range srcIdx.Columns {
			cols[i] = &IndexColumn{
				Name:       sc.Name,
				Length:     sc.Length,
				Descending: sc.Descending,
				Expr:       sc.Expr,
			}
		}
		idx.Columns = cols
		tbl.Indexes = append(tbl.Indexes, idx)
	}

	// Copy constraints (skip FK — LIKE copies no foreign keys). TiDB renames
	// every CHECK it copies <new table>_chk_<n>, the named ones too: LIKE of a
	// table with chk_age gives dst_chk_1 (v8.5.5 with
	// tidb_enable_check_constraint ON, read on 2026-11-06).
	checks := 0
	for _, srcCon := range srcTbl.Constraints {
		if srcCon.Type == ConForeignKey {
			continue
		}
		name := srcCon.Name
		if srcCon.Type == ConCheck {
			checks++
			name = fmt.Sprintf("%s_chk_%d", tableName, checks)
			// v8.5.5 renames the source's CHECK as well: after CREATE TABLE
			// chk5 LIKE people, SHOW CREATE TABLE people prints CONSTRAINT
			// `chk5_chk_1` where it printed `chk_age` (the copy shares the
			// constraint's info with its source).
			srcCon.Name = name
		}
		con := &Constraint{
			Name:        name,
			Type:        srcCon.Type,
			Table:       tbl,
			Columns:     append([]string{}, srcCon.Columns...),
			IndexName:   srcCon.IndexName,
			CheckExpr:   srcCon.CheckExpr,
			NotEnforced: srcCon.NotEnforced,
			RefDatabase: srcCon.RefDatabase,
			RefTable:    srcCon.RefTable,
			RefColumns:  append([]string{}, srcCon.RefColumns...),
			OnDelete:    srcCon.OnDelete,
			OnUpdate:    srcCon.OnUpdate,
			Clustered:   srcCon.Clustered,
		}
		tbl.Constraints = append(tbl.Constraints, con)
	}
	// LIKE copies the partitioning (v8.5.5: CREATE TABLE r8 LIKE orders over a
	// RANGE table prints its partitions).
	tbl.Partitioning = clonePartitionInfo(srcTbl.Partitioning)

	db.putTable(key, tbl)
	return nil
}

// extractTTLParts parses a TiDB TTL expression string (stored verbatim on
// TableOption.Value by the parser), under the session it was written in, and
// splits it into (column, interval).
// Accepted shapes in TiDB v8.5:
//   - `<col> + INTERVAL <n> <unit>`
//   - `DATE_ADD(<col>, INTERVAL <n> <unit>)` (and sibling date functions)
//
// Any other shape returns a validation error — TiDB accepts other expressions
// but the catalog only tracks the column reference, so unknown shapes are not
// silently lost.
func extractTTLParts(val string, session tidbparser.Session) (string, string, error) {
	expr, err := tidbparser.ParseExprInSession(val, session)
	if err != nil {
		return "", "", fmt.Errorf("invalid TTL expression %q: %w", val, err)
	}
	switch e := expr.(type) {
	case *nodes.BinaryExpr:
		// Shape: <col> + INTERVAL <n> <unit>
		if e.Op == nodes.BinOpAdd {
			if col, ok := ttlColumnName(e.Left); ok {
				// TiDB stores a string interval with the connection's
				// charset introducer: INTERVAL _utf8mb4'1' DAY.
				if iv, ok := e.Right.(*nodes.IntervalExpr); ok {
					if s, ok := iv.Value.(*nodes.StringLit); ok && s.Charset == "" {
						s.Charset = "_utf8mb4"
					}
				}
				return col, deparse.Deparse(e.Right), nil
			}
		}
	case *nodes.FuncCallExpr:
		// Shape: DATE_ADD(<col>, INTERVAL <n> <unit>) / ADDDATE
		name := strings.ToUpper(e.Name)
		if (name == "DATE_ADD" || name == "ADDDATE") && len(e.Args) == 2 {
			if col, ok := ttlColumnName(e.Args[0]); ok {
				return col, deparse.Deparse(e.Args[1]), nil
			}
		}
	}
	return "", "", fmt.Errorf("TTL expression %q is not in a recognized form (expected `<col> + INTERVAL <n> <unit>` or `DATE_ADD(<col>, INTERVAL <n> <unit>)`)", val)
}

// ttlColumnName extracts a column name from an expression node if it is a
// plain column reference. Returns ("", false) otherwise.
func ttlColumnName(e nodes.ExprNode) (string, bool) {
	if c, ok := e.(*nodes.ColumnRef); ok {
		return c.Column, true
	}
	return "", false
}

func refActionToString(action nodes.ReferenceAction) string {
	switch action {
	case nodes.RefActRestrict:
		return "RESTRICT"
	case nodes.RefActCascade:
		return "CASCADE"
	case nodes.RefActSetNull:
		return "SET NULL"
	case nodes.RefActSetDefault:
		return "SET DEFAULT"
	case nodes.RefActNoAction:
		return "NO ACTION"
	default:
		// No action given. TiDB writes nothing for it in SHOW CREATE TABLE,
		// where an explicit NO ACTION is written back.
		return ""
	}
}
