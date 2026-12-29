package catalog

import (
	"math"
	"math/big"
	"slices"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
)

// The checks in this file are what SQL Server 2022 answers for the clauses of
// a column and a key that the parser reads and no name decides (measured on
// the pinned server).

// identityValueError is Msg 2752 for a seed and Msg 2753 for an increment that
// an IDENTITY column does not take, or nil: either with a fraction, 1.0 among
// them, though not 1. alone, an increment of 0, and a seed outside the range of
// an integer type. A DECIMAL's range is not checked.
func identityValueError(column *ast.ColumnDef) error {
	if column.Identity == nil || column.DataType == nil {
		return nil
	}
	low, high := "", ""
	switch strings.ToLower(column.DataType.Name) {
	case "tinyint":
		low, high = "0", "255"
	case "smallint":
		low, high = "-32768", "32767"
	case "int", "integer":
		low, high = "-2147483648", "2147483647"
	case "bigint":
		low, high = "-9223372036854775808", "9223372036854775807"
	}
	seed, ok := identityWhole(column.Identity.Seed)
	if !ok || low != "" && (seed.Cmp(bigInt(low)) < 0 || seed.Cmp(bigInt(high)) > 0) {
		return mssqlErr(ErrIdentitySeed, "Identity column '%s' contains invalid SEED.", column.Name)
	}
	if increment, ok := identityWhole(column.Identity.Increment); !ok || increment.Sign() == 0 {
		return mssqlErr(ErrIdentityIncrement, "Identity column '%s' contains invalid INCREMENT.", column.Name)
	}
	return nil
}

// identityWhole is the seed or the increment n of an IDENTITY, and whether it
// is a whole number.
func identityWhole(n ast.ExprNode) (*big.Int, bool) {
	whole, fraction, _ := strings.Cut(identityText(n), ".")
	return bigInt(whole), fraction == ""
}

// bigInt is the integer s writes, 0 for the empty whole part of .5 and -.5.
func bigInt(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return new(big.Int)
	}
	return n
}

// identityNumber is the seed or the increment of an IDENTITY as metadata
// holds it. One beyond 64 bits, which only a decimal column takes, is the
// nearest metadata has.
func identityNumber(n ast.ExprNode) int64 {
	whole, _ := identityWhole(n)
	switch {
	case whole.IsInt64():
		return whole.Int64()
	case whole.Sign() < 0:
		return math.MinInt64
	default:
		return math.MaxInt64
	}
}

// identityText is the decimal a seed or an increment is written as, its sign
// before it, and 1 where the column gives none.
func identityText(n ast.ExprNode) string {
	switch n := n.(type) {
	case *ast.UnaryExpr:
		if n.Op == ast.UnaryMinus {
			return "-" + identityText(n.Operand)
		}
		return identityText(n.Operand)
	case *ast.Literal:
		return n.Str
	}
	return "1"
}

// computedColumns says of each computed column of a table, or of a CREATE
// TABLE's or an ADD's column definitions, whether it is PERSISTED.
func computedColumns(table *metadata.TableMetadata, defs ...ast.Node) map[string]bool {
	computed := map[string]bool{}
	for _, column := range table.GetColumns() {
		if isComputedColumnType(column.Type) {
			computed[strings.ToLower(column.Name)] = strings.HasSuffix(strings.ToUpper(strings.TrimSpace(column.Type)), " PERSISTED")
		}
	}
	for _, def := range defs {
		if column, ok := def.(*ast.ColumnDef); ok && column.Computed != nil {
			computed[strings.ToLower(column.Name)] = column.Computed.Persisted
		}
	}
	return computed
}

// computedForeignKeyError is the error of a foreign key on a computed column,
// or nil: the column is PERSISTED (Msg 1764), an UPDATE takes NO ACTION (Msg
// 1715) and a DELETE NO ACTION or CASCADE (Msg 1765).
func computedForeignKeyError(tableName string, columns []string, key *ast.ConstraintDef, computed map[string]bool) error {
	for _, name := range columns {
		persisted, ok := computed[strings.ToLower(name)]
		switch {
		case !ok:
		case !persisted:
			return mssqlErr(ErrFKComputedNotPersisted, "Computed Column '%s' in table '%s' is invalid for use in 'FOREIGN KEY CONSTRAINT' because it is not persisted.", name, tableName)
		case key.OnUpdate != ast.RefActNone && key.OnUpdate != ast.RefActNoAction:
			return mssqlErr(ErrFKComputedOnUpdate, "Foreign key '%s' creation failed. Only NO ACTION referential update action is allowed for referencing computed column '%s'.", key.Name, name)
		case key.OnDelete == ast.RefActSetNull || key.OnDelete == ast.RefActSetDefault:
			return mssqlErr(ErrFKComputedOnDelete, "Foreign key '%s' creation failed. Only NO ACTION and CASCADE referential delete actions are allowed for referencing computed column '%s'.", key.Name, name)
		}
	}
	return nil
}

// keyFilestreamError is Msg 1727 for the FILESTREAM_ON of a nonclustered
// PRIMARY KEY or UNIQUE, or nil. A clustered one takes any name there.
// hasClustered says whether the table has a clustered index beside the key,
// which leaves a PRIMARY KEY that names no kind nonclustered.
func keyFilestreamError(tableName string, key *ast.ConstraintDef, hasClustered bool) error {
	clustered := key.Type == ast.ConstraintPrimaryKey && !hasClustered
	if key.Clustered != nil {
		clustered = *key.Clustered
	}
	if key.FilestreamOn == "" || clustered {
		return nil
	}
	return errFilestreamOnNonclustered(key.Name, tableName)
}

// dropConstraintOptionError is the error of an option DROP CONSTRAINT ... WITH
// gives the index of a table's key, or nil: only a clustered one takes ONLINE =
// ON (Msg 3745), MAXDOP and MOVE TO (Msg 3748), and FILESTREAM_ON needs a
// FILESTREAM column (Msg 1716) unless MOVE TO is there too. Metadata does not
// say that a column is FILESTREAM: any VARBINARY(MAX) may be.
func dropConstraintOptionError(options *ast.List, table *metadata.TableMetadata, index *metadata.IndexMetadata) error {
	if options == nil {
		return nil
	}
	var names []string
	for i := 0; i < len(options.Items); i += 2 { // each a name and its value
		if name, ok := options.Items[i].(*ast.String); ok {
			names = append(names, name.Str)
		}
	}
	if index != clusteredIndex(table) {
		if hasOptionOn(options, "ONLINE") {
			return mssqlErr(ErrOnlineDropNonClustered, "Only a clustered index can be dropped online.")
		}
		if slices.Contains(names, "MAXDOP") || slices.Contains(names, "MOVE") {
			return mssqlErr(ErrDropIndexClusteredOpt, "Cannot drop non-clustered index '%s' using drop clustered index clause.", index.Name)
		}
	}
	if slices.Contains(names, "FILESTREAM_ON") && !slices.Contains(names, "MOVE") &&
		!slices.ContainsFunc(table.Columns, func(column *metadata.ColumnMetadata) bool {
			return normalizeType(column.Type) == "varbinary(max)"
		}) {
		return mssqlErr(ErrDropIndexFilestreamOn, "FILESTREAM_ON cannot be specified when a table has no FILESTREAM columns.")
	}
	return nil
}

// bodyKey is a constraint of a table's body with the columns it is on.
type bodyKey struct {
	*ast.ConstraintDef
	columns []string
}

// bodyKeys lists the constraints in the items of a table's body, a column's
// among them.
func bodyKeys(items ...ast.Node) []bodyKey {
	var keys []bodyKey
	add := func(item ast.Node, columns ...string) {
		if constraint, ok := item.(*ast.ConstraintDef); ok {
			if constraint.Columns != nil {
				columns = stringNodeList(constraint.Columns)
			}
			keys = append(keys, bodyKey{constraint, columns})
		}
	}
	for _, item := range items {
		if column, ok := item.(*ast.ColumnDef); ok {
			for _, constraint := range listItems(column.Constraints) {
				add(constraint, column.Name)
			}
			continue
		}
		add(item)
	}
	return keys
}

func listItems(list *ast.List) []ast.Node {
	if list == nil {
		return nil
	}
	return list.Items
}

// bodyIndexes lists the INDEXes in the items of a table's body, a column's
// among them.
func bodyIndexes(items ...ast.Node) []*ast.InlineIndexDef {
	var indexes []*ast.InlineIndexDef
	for _, item := range items {
		switch item := item.(type) {
		case *ast.ColumnDef:
			indexes = append(indexes, bodyIndexes(listItems(item.Indexes)...)...)
		case *ast.InlineIndexDef:
			indexes = append(indexes, item)
		}
	}
	return indexes
}

// bodyFilestreamError is keyFilestreamError of the keys and the INDEXes in the
// items of a table's body, where any other item may be the clustered one.
func bodyFilestreamError(tableName string, items []ast.Node) error {
	hasClustered := slices.ContainsFunc(items, bodyItemClustered)
	for _, k := range bodyKeys(items...) {
		if k.Type != ast.ConstraintPrimaryKey && k.Type != ast.ConstraintUnique {
			continue
		}
		if err := keyFilestreamError(tableName, k.ConstraintDef, hasClustered); err != nil {
			return err
		}
	}
	for _, index := range bodyIndexes(items...) {
		if index.FilestreamOn != "" && !index.Columnstore && (index.Clustered == nil || !*index.Clustered) {
			return errFilestreamOnNonclustered(index.Name, tableName)
		}
	}
	return nil
}

func errFilestreamOnNonclustered(index, table string) error {
	return mssqlErr(ErrFilestreamOnNonclustered, "Cannot create non-clustered index '%s' on table '%s' with the FILESTREAM_ON clause.", index, table)
}

// bodyItemClustered reports whether an item of a table's body states a
// CLUSTERED key or index, a column's among them.
func bodyItemClustered(item ast.Node) bool {
	switch item := item.(type) {
	case *ast.ColumnDef:
		return slices.ContainsFunc(listItems(item.Constraints), bodyItemClustered) ||
			slices.ContainsFunc(listItems(item.Indexes), bodyItemClustered)
	case *ast.ConstraintDef:
		return item.Clustered != nil && *item.Clustered
	case *ast.InlineIndexDef:
		return item.Clustered != nil && *item.Clustered
	}
	return false
}

// bodyIndexError is the error of a key or an INDEX in the items of the body of
// table name, or nil: one written as the table's, not a column's, names its
// columns (Msg 8135), an INDEX with IGNORE_DUP_KEY is UNIQUE (Msg 1916), and a
// HASH one is a memory-optimized table's (Msg 10791).
func bodyIndexError(name string, items []ast.Node, inMemory bool) error {
	for _, item := range items {
		bare := false
		switch item := item.(type) {
		case *ast.ConstraintDef:
			bare = (item.Type == ast.ConstraintPrimaryKey || item.Type == ast.ConstraintUnique) && item.Columns == nil
		case *ast.InlineIndexDef:
			bare = !item.Columnstore && item.Columns == nil
		}
		if bare {
			return mssqlErr(ErrAlterTableAddIndexSyntax, "Table level constraint or index does not specify column list, table '%s'.", name)
		}
	}
	for _, index := range bodyIndexes(items...) {
		if !index.Unique && hasOptionOn(index.Options, "IGNORE_DUP_KEY") {
			return mssqlErr(ErrIgnoreDupKeyNonunique, "CREATE INDEX options nonunique and ignore_dup_key are mutually exclusive.")
		}
	}
	if !inMemory && slices.ContainsFunc(items, bodyItemHash) {
		return errHashIndexOnDisk()
	}
	return nil
}

func errHashIndexOnDisk() error {
	return mssqlErr(ErrHashIndexDiskTable, "Hash indexes are permitted only in memory optimized tables.")
}

// bodyItemHash reports whether an item of a table's body states a HASH key or
// index, a column's among them.
func bodyItemHash(item ast.Node) bool {
	switch item := item.(type) {
	case *ast.ColumnDef:
		return slices.ContainsFunc(listItems(item.Constraints), bodyItemHash) || slices.ContainsFunc(listItems(item.Indexes), bodyItemHash)
	case *ast.ConstraintDef:
		return item.Hash
	case *ast.InlineIndexDef:
		return item.Hash
	}
	return false
}

// surelyOnDisk reports whether a table is no memory-optimized one, which
// metadata does not say: such a table has an index, and no clustered one but a
// columnstore.
func surelyOnDisk(table *metadata.TableMetadata) bool {
	clustered := clusteredIndex(table)
	return len(table.Indexes) == 0 || clustered != nil && clustered.Type != "CLUSTERED COLUMNSTORE"
}

// tableOptionSet is a CREATE TABLE's option of a name, or nil.
func tableOptionSet(n *ast.CreateTableStmt, name string) *ast.TableOption {
	for _, item := range listItems(n.TableOptions) {
		if option, ok := item.(*ast.TableOption); ok && option.Name == name {
			return option
		}
	}
	return nil
}

func tableOptionOn(n *ast.CreateTableStmt, name string) bool {
	option := tableOptionSet(n, name)
	return option != nil && option.Value == "ON"
}

// ledgerError is Msg 37349 for a LEDGER = ON table that is neither
// system-versioned nor APPEND_ONLY, Msg 37350 for one that is both, Msg 37402
// for a LEDGER_VIEW without its schema, or nil.
func ledgerError(n *ast.CreateTableStmt) error {
	if !tableOptionOn(n, "LEDGER") {
		return nil
	}
	ledger := tableOptionSet(n, "LEDGER")
	versioned, appendOnly := tableOptionOn(n, "SYSTEM_VERSIONING"), ledger.AppendOnly == "ON"
	switch {
	case versioned && appendOnly:
		return mssqlErr(ErrLedgerAppendOnlyVersioned, "LEDGER = ON cannot be specified with SYSTEM_VERSIONING = ON and APPEND_ONLY = ON.")
	case !versioned && !appendOnly:
		return mssqlErr(ErrLedgerNoVersioning, "LEDGER = ON cannot be specified with SYSTEM_VERSIONING = OFF and APPEND_ONLY = OFF.")
	case ledger.LedgerView != nil && ledger.LedgerView.Name.Schema == "":
		return mssqlErr(ErrLedgerViewOnePart, "Setting LEDGER to ON failed because ledger view '%s' is not specified in two-part name format.", ledger.LedgerView.Name.Object)
	}
	return nil
}

// tableCompressionError is the error of the DATA_COMPRESSIONs and the
// XML_COMPRESSIONs CREATE TABLE's WITH gives a table, or nil: ON PARTITIONS
// needs a table ON a partition scheme (Msg 7729) and its ranges run upwards
// (Msg 7728 and 7742), and no partition is given one twice, by its number or by an
// option for them all (Msg 7711 and 7741). How many partitions there are is
// not checked (Msg 7722): the catalog holds no partition function.
func tableCompressionError(n *ast.CreateTableStmt, tableName string) error {
	partitioned := strings.Contains(n.OnFilegroup, "(")
	given := map[string][][2]int64{}
	for _, item := range listItems(n.TableOptions) {
		option, ok := item.(*ast.TableOption)
		if !ok || option.Name != "DATA_COMPRESSION" && option.Name != "XML_COMPRESSION" {
			continue
		}
		ranges := [][2]int64{{1, math.MaxInt64}}
		if option.Partitions != nil {
			if !partitioned {
				return mssqlErr(ErrRebuildPartitionInvalid, "Cannot specify partition number in the create table statement as the table '%s' is not partitioned.", tableName)
			}
			ranges = nil
			for _, item := range option.Partitions.Items {
				r := item.(*ast.PartitionRange)
				from, known := partitionNumber(r.From)
				to := from
				if r.To != nil && known {
					to, known = partitionNumber(r.To)
				}
				if !known {
					continue
				}
				switch {
				case from <= to:
				case option.Name == "XML_COMPRESSION":
					return mssqlErr(ErrXMLPartitionRangeReversed, "Invalid partition range (%d to %d). Upper bound must be greater than lower bound.", from, to)
				default:
					return mssqlErr(ErrPartitionRangeReversed, "Invalid partition range: %d TO %d. Lower bound must not be greater than upper bound.", from, to)
				}
				ranges = append(ranges, [2]int64{from, to})
			}
		}
		for _, r := range ranges {
			for _, seen := range given[option.Name] {
				if r[0] > seen[1] || seen[0] > r[1] {
					continue
				}
				if option.Name == "XML_COMPRESSION" {
					return mssqlErr(ErrXMLCompressionTwice, "The XML_COMPRESSION option can only be specified once for the table or partition.")
				}
				return mssqlErr(ErrCompressionTwice, "The DATA_COMPRESSION option was specified more than once for the table, or for at least one of its partitions if the table is partitioned.")
			}
			given[option.Name] = append(given[option.Name], r)
		}
	}
	return nil
}

// partitionNumber is the number an ON PARTITIONS writes as a literal.
func partitionNumber(n ast.ExprNode) (int64, bool) {
	literal, ok := n.(*ast.Literal)
	if !ok || literal.Type != ast.LitInteger {
		return 0, false
	}
	return literal.Ival, true
}

// createTableCheckError is the first error these checks find in a CREATE
// TABLE, or nil.
func createTableCheckError(n *ast.CreateTableStmt, tableName string) error {
	columns := listItems(n.Columns)
	filestream := false
	for _, item := range columns {
		if column, ok := item.(*ast.ColumnDef); ok {
			if err := identityValueError(column); err != nil {
				return err
			}
			filestream = filestream || column.Filestream
		}
	}
	if n.FilestreamOn != "" && !filestream {
		return mssqlErr(ErrDropIndexFilestreamOn, "FILESTREAM_ON cannot be specified when a table has no FILESTREAM columns.")
	}
	items := slices.Concat(columns, listItems(n.Constraints), listItems(n.Indexes))
	if err := bodyFilestreamError(tableName, items); err != nil {
		return err
	}
	if err := tableCompressionError(n, tableName); err != nil {
		return err
	}
	computed := computedColumns(nil, columns...)
	for _, k := range bodyKeys(items...) {
		if k.Type != ast.ConstraintForeignKey {
			continue
		}
		if err := computedForeignKeyError(tableName, k.columns, k.ConstraintDef, computed); err != nil {
			return err
		}
	}
	return nil
}
