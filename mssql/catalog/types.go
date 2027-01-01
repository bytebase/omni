package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
)

// userDefinedTypeByName finds a schema's user-defined type, by exact name
// first.
func userDefinedTypeByName(schema *metadata.SchemaMetadata, name string) *metadata.UserDefinedTypeMetadata {
	if schema == nil {
		return nil
	}
	for _, userType := range schema.UserDefinedTypes {
		if userType.Name == name {
			return userType
		}
	}
	for _, userType := range schema.UserDefinedTypes {
		if strings.EqualFold(userType.Name, name) {
			return userType
		}
	}
	return nil
}

// userDefinedTypeRef splits a column type that names a user-defined type into
// its schema, defaultSchema when unqualified, and name.
func userDefinedTypeRef(columnType, defaultSchema string) (string, string, bool) {
	if !isAliasType(columnType) {
		return "", "", false
	}
	parts := splitIdentifierParts(columnType)
	switch len(parts) {
	case 1:
		return defaultSchema, parts[0], true
	case 2:
		return parts[0], parts[1], true
	}
	return "", "", false
}

// resolveUserDefinedType returns the user-defined type dt names, or nil.
func (c *Catalog) resolveUserDefinedType(dt *ast.DataType) *metadata.UserDefinedTypeMetadata {
	_, userType := c.resolveUserDefinedTypeSchema(dt)
	return userType
}

// resolveUserDefinedTypeSchema also returns the type's schema. An unqualified
// name is a system type first, then a type in the default schema, then in dbo.
func (c *Catalog) resolveUserDefinedTypeSchema(dt *ast.DataType) (*metadata.SchemaMetadata, *metadata.UserDefinedTypeMetadata) {
	if dt == nil || (dt.Schema == "" && isValidDataType(dt, false)) {
		return nil, nil
	}
	schemaNames := []string{dt.Schema}
	if dt.Schema == "" {
		schemaNames = []string{c.defaultSchema, defaultSchema}
	}
	for _, schemaName := range schemaNames {
		schema := c.GetSchema(schemaName)
		if userType := userDefinedTypeByName(schema, dt.Name); userType != nil {
			return schema, userType
		}
	}
	return nil, nil
}

// validDataType is isValidDataType, also accepting a user-defined type the
// catalog holds.
func (c *Catalog) validDataType(dt *ast.DataType, allowCursor bool) bool {
	return isValidDataType(dt, allowCursor) || c.resolveUserDefinedType(dt) != nil
}

// validIdentityType reports whether an IDENTITY column may be of type dt: an
// integer type or a decimal of scale 0, or an alias of one (measured).
func (c *Catalog) validIdentityType(dt *ast.DataType) bool {
	userType := c.resolveUserDefinedType(dt)
	if userType == nil {
		return isValidIdentityDataType(dt)
	}
	name, parameters, _ := strings.Cut(userType.BaseType, "(")
	_, scale, scaled := strings.Cut(strings.TrimSuffix(strings.TrimSpace(parameters), ")"), ",")
	return isSequenceTypeName(name) && (!scaled || strings.Trim(scale, " 0") == "")
}

// columnTypeError is Msg 350 for a column of a table type, Msg 2716 for an
// XML(1), or nil.
func (c *Catalog) columnTypeError(column *ast.ColumnDef) error {
	if dt := column.DataType; dt != nil && dt.Length != nil && strings.EqualFold(dt.Name, "xml") {
		return mssqlErr(ErrTypeWidth, "Column, parameter, or variable '%s': Cannot specify a column width on data type xml.", column.Name)
	}
	if userType := c.resolveUserDefinedType(column.DataType); userType != nil && isTableType(userType) {
		return mssqlErr(ErrTableTypeColumn, "The column \"%s\" does not have a valid data type. A column cannot be of a user-defined table type.", column.Name)
	}
	return nil
}

// sequenceBoundsType is the type whose range a sequence of dataType takes by
// default: an alias type's base type.
func (c *Catalog) sequenceBoundsType(dataType string) string {
	if schemaName, typeName, ok := userDefinedTypeRef(dataType, c.defaultSchema); ok {
		if userType := userDefinedTypeByName(c.GetSchema(schemaName), typeName); userType != nil && !isTableType(userType) {
			return userType.BaseType
		}
	}
	return dataType
}

// columnTypeText is a column's type as written, or, for a user-defined type
// the catalog holds, its schema-qualified name as a sync reports it. A typed
// xml names its schema collection in full, so that XML(xs) and
// XML(CONTENT dbo.xs) are one type.
func (c *Catalog) columnTypeText(dt *ast.DataType, source string) string {
	if schema, userType := c.resolveUserDefinedTypeSchema(dt); userType != nil {
		return quote(schema.Name) + "." + quote(userType.Name)
	}
	if dt.XMLCollection != "" {
		option := ""
		if dt.XMLDocument {
			option = "DOCUMENT "
		}
		return "xml(" + option + quote(cmp.Or(dt.XMLCollectionSchema, c.defaultSchema)) + "." + quote(dt.XMLCollection) + ")"
	}
	return nodeText(dt, source)
}

// isXMLType reports whether a column type is xml, typed by a schema collection
// or not.
func isXMLType(columnType string) bool {
	base, _, _ := strings.Cut(normalizeType(columnType), "(")
	return base == "xml"
}

// aliasTypeNullable reports the nullability a column of type dt takes when it
// states none: its alias type's, and NULL otherwise.
func (c *Catalog) aliasTypeNullable(dt *ast.DataType) bool {
	if userType := c.resolveUserDefinedType(dt); userType != nil && !isTableType(userType) {
		return userType.Nullable
	}
	return true
}

func typeDisplayName(ref *ast.TableRef) string {
	if ref.Schema != "" {
		return ref.Schema + "." + ref.Object
	}
	return ref.Object
}

func (c *Catalog) execCreateType(n *ast.CreateTypeStmt, source string) error {
	// A CLR type needs its assembly, which the catalog does not model.
	if n.ExternalName != "" {
		return nil
	}
	schemaName, typeName := tableRefSchemaObject(n.Name, c.defaultSchema)
	if n.TableDef != nil && !c.lenientMetadataLoad {
		// It comes before the type's name (measured).
		if err := bodyIndexError(schemaName+"."+typeName, n.TableDef.Items, n.MemoryOptimized); err != nil {
			return err
		}
	}
	if err := c.moduleSchemaExists(c.GetSchema(schemaName), schemaName); err != nil {
		return err
	}
	if userDefinedTypeByName(c.GetSchema(schemaName), typeName) != nil {
		return mssqlErr(ErrTypeExists, "The type '%s' already exists, or you do not have permission to create it.", typeDisplayName(n.Name))
	}
	userType := &metadata.UserDefinedTypeMetadata{Name: typeName}
	if n.TableDef != nil && !c.lenientMetadataLoad {
		if err := bodyFilestreamError(schemaName+"."+typeName, n.TableDef.Items); err != nil {
			return err
		}
		position := 0
		for _, item := range n.TableDef.Items {
			column, ok := item.(*ast.ColumnDef)
			if !ok {
				continue
			}
			position++
			if err := c.columnTypeError(column); err != nil {
				return err
			}
			if column.Computed == nil && !c.validDataType(column.DataType, false) {
				return mssqlErr(ErrUnknownColumnType, "Column, parameter, or variable #%d: Cannot find data type %s.", position, column.DataType.Name)
			}
		}
	}
	if n.TableDef != nil {
		table := c.tableTypeMetadata(n, schemaName, source)
		userType.Columns, userType.Indexes, userType.CheckConstraints = table.Columns, table.Indexes, table.CheckConstraints
	} else if n.BaseType != nil {
		if strings.EqualFold(n.BaseType.Name, "xml") && !c.lenientMetadataLoad {
			return mssqlErr(ErrAliasTypeFromXML, "Cannot create alias types from an XML datatype.")
		}
		if !c.lenientMetadataLoad && (!isValidDataType(n.BaseType, false) || strings.EqualFold(n.BaseType.Name, "sysname")) {
			name := n.BaseType.Name
			if n.BaseType.Schema != "" {
				name = n.BaseType.Schema + "." + name
			}
			return mssqlErr(ErrInvalidAliasBaseType, "The base type \"%s\" is not a valid base type for the alias data type.", name)
		}
		userType.BaseType = nodeText(n.BaseType, source)
		userType.Nullable = n.Nullable == nil || *n.Nullable
	}
	schema := c.getOrCreateSchema(schemaName)
	schema.UserDefinedTypes = append(schema.UserDefinedTypes, userType)
	return nil
}

// tableTypeMetadata reads a table type's body as a table's, without the
// names SQL Server gives its keys, checks and defaults itself.
func (c *Catalog) tableTypeMetadata(n *ast.CreateTypeStmt, schemaName, source string) *metadata.TableMetadata {
	savedCounter, savedOmit := c.indexCounter, c.omitUnnamedDefaultConstraintNames
	c.omitUnnamedDefaultConstraintNames = true
	defer func() { c.indexCounter, c.omitUnnamedDefaultConstraintNames = savedCounter, savedOmit }()
	table := &metadata.TableMetadata{Name: n.Name.Object}
	for _, item := range n.TableDef.Items {
		switch item := item.(type) {
		case *ast.ColumnDef:
			c.extractColumn(item, table, schemaName, source)
		case *ast.ConstraintDef:
			c.extractTableConstraint(item, table, schemaName, source)
		case *ast.InlineIndexDef:
			table.Indexes = append(table.Indexes, inlineIndexMetadata(item, source))
		}
	}
	for _, index := range table.Indexes {
		if index.Primary {
			// A key written before its columns leaves them for this pass.
			for _, name := range index.Expressions {
				if column := columnByName(table, name); column != nil {
					column.Nullable = false
				}
			}
		}
		if index.IsConstraint {
			index.Name = ""
		}
	}
	for _, check := range table.CheckConstraints {
		check.Name = ""
	}
	return table
}

func (c *Catalog) execDropType(n *ast.DropStmt) error {
	if n.Names == nil {
		return nil
	}
	for _, item := range n.Names.Items {
		ref, ok := item.(*ast.TableRef)
		if !ok {
			continue
		}
		schemaName, typeName := tableRefSchemaObject(ref, c.defaultSchema)
		schema := c.GetSchema(schemaName)
		userType := userDefinedTypeByName(schema, typeName)
		if userType == nil {
			if n.IfExists {
				continue
			}
			return mssqlErr(ErrTypeNotFound, "Could not find the type '%s'. Either it does not exist or you do not have the necessary permission.", typeDisplayName(ref))
		}
		if user := c.userDefinedTypeUser(schema.Name, userType.Name); user != "" {
			return mssqlErr(ErrDropTypeInUse, "Cannot drop type '%s' because it is being referenced by object '%s'. There may be other objects that reference this type.", typeDisplayName(ref), user)
		}
		schema.UserDefinedTypes = slices.DeleteFunc(schema.UserDefinedTypes, func(t *metadata.UserDefinedTypeMetadata) bool { return t == userType })
	}
	return nil
}

// userDefinedTypeUser names an object SQL Server refuses to drop the type
// under: a table or table type with a column of it, a sequence of it, or a
// routine whose signature states it. It returns "" when there is none.
func (c *Catalog) userDefinedTypeUser(schemaName, typeName string) string {
	names := func(columnType string) bool {
		s, t, ok := userDefinedTypeRef(columnType, c.defaultSchema)
		return ok && strings.EqualFold(s, schemaName) && strings.EqualFold(t, typeName)
	}
	uses := func(columns []*metadata.ColumnMetadata) bool {
		return slices.ContainsFunc(columns, func(column *metadata.ColumnMetadata) bool { return names(column.Type) })
	}
	signatureUses := func(definition string) bool {
		return slices.ContainsFunc(moduleSignatureTypeRefs(definition), func(ref typeRef) bool {
			return !ref.systemType() && strings.EqualFold(normalizeOrDefault(ref.schema, c.defaultSchema), schemaName) && strings.EqualFold(ref.name, typeName)
		})
	}
	for _, schema := range c.schemas {
		for _, table := range schema.Tables {
			if uses(table.Columns) {
				return table.Name
			}
		}
		for _, userType := range schema.UserDefinedTypes {
			if uses(userType.Columns) {
				return userType.Name
			}
		}
		for _, sequence := range schema.Sequences {
			if names(sequence.DataType) {
				return sequence.Name
			}
		}
		for _, procedure := range schema.Procedures {
			if signatureUses(procedure.Definition) {
				return procedure.Name
			}
		}
		for _, function := range schema.Functions {
			if signatureUses(function.Definition) {
				return function.Name
			}
		}
	}
	return ""
}

// moduleSignatureTypeRefs lists the data types a routine's parameters and
// return type state, which SQL Server binds the routine to.
func moduleSignatureTypeRefs(definition string) []typeRef {
	list, err := parser.Parse(creationDefinition(definition))
	if err != nil {
		return nil
	}
	var refs []typeRef
	collect := func(node ast.Node) {
		ast.Inspect(node, func(node ast.Node) bool {
			if dt, ok := node.(*ast.DataType); ok {
				refs = append(refs, typeRef{schema: dt.Schema, name: dt.Name})
			}
			return true
		})
	}
	for _, stmt := range list.Items {
		switch n := stmt.(type) {
		case *ast.CreateProcedureStmt:
			if n.Params != nil {
				collect(n.Params)
			}
		case *ast.CreateFunctionStmt:
			if n.Params != nil {
				collect(n.Params)
			}
			if n.ReturnType != nil {
				collect(n.ReturnType)
			}
			if n.ReturnsTable != nil {
				collect(n.ReturnsTable)
			}
		}
	}
	return refs
}

// writeUserDefinedTypes creates the alias types, then the table types, whose
// columns may be of an alias type.
func writeUserDefinedTypes(out *strings.Builder, schemas []*metadata.SchemaMetadata) {
	for _, tables := range []bool{false, true} {
		for _, schema := range schemas {
			for _, userType := range schema.UserDefinedTypes {
				if isTableType(userType) == tables {
					fmt.Fprintf(out, "%s;\nGO\n\n", createTypeSQL(schema.Name, userType))
				}
			}
		}
	}
}

// isTableType reports a table type, which has columns, from an alias type.
func isTableType(userType *metadata.UserDefinedTypeMetadata) bool {
	return len(userType.Columns) > 0
}

func hasUserDefinedTypes(schemas []*metadata.SchemaMetadata) bool {
	for _, schema := range schemas {
		if len(schema.UserDefinedTypes) > 0 {
			return true
		}
	}
	return false
}

func createTypeSQL(schemaName string, userType *metadata.UserDefinedTypeMetadata) string {
	if !isTableType(userType) {
		nullability := " NOT NULL"
		if userType.Nullable {
			nullability = " NULL"
		}
		return fmt.Sprintf("CREATE TYPE %s.%s FROM %s%s", quote(schemaName), quote(userType.Name), columnTypeSQL(userType.BaseType), nullability)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "CREATE TYPE %s.%s AS TABLE (\n", quote(schemaName), quote(userType.Name))
	for i, column := range userType.Columns {
		if i != 0 {
			out.WriteString(",\n")
		}
		writeColumnFiltered(&out, nil, column, true)
	}
	for _, index := range userType.Indexes {
		if index.IsConstraint {
			out.WriteString(",\n")
			writeKey(&out, index)
		}
	}
	for _, check := range userType.CheckConstraints {
		out.WriteString(",\n")
		writeCheck(&out, check)
	}
	for _, index := range userType.Indexes {
		if index.IsConstraint {
			continue
		}
		fmt.Fprintf(&out, ",\n    INDEX %s", quote(index.Name))
		if index.Unique {
			out.WriteString(" UNIQUE")
		}
		if index.Type != "" {
			fmt.Fprintf(&out, " %s", index.Type)
		}
		out.WriteString(" (")
		writeKeyColumns(&out, index)
		out.WriteString(")")
		if include := includedColumns(index); len(include) > 0 {
			out.WriteString(" INCLUDE (")
			for i, column := range include {
				if i != 0 {
					out.WriteString(", ")
				}
				out.WriteString(quote(column))
			}
			out.WriteString(")")
		}
		out.WriteString(indexWithClause(index))
	}
	out.WriteString("\n)")
	return out.String()
}

// userDefinedTypesEqual compares two types of one name. A table type's keys
// and checks have no names, so they match by what they hold, in any order.
func userDefinedTypesEqual(a, b *metadata.UserDefinedTypeMetadata, collation string) bool {
	if isTableType(a) != isTableType(b) {
		return false
	}
	if !isTableType(a) {
		return typesEqual(a.BaseType, b.BaseType) && a.Nullable == b.Nullable
	}
	tableA := &metadata.TableMetadata{Columns: a.Columns}
	tableB := &metadata.TableMetadata{Columns: b.Columns}
	if len(a.Columns) != len(b.Columns) || len(compareColumns(tableA, tableB, collation)) > 0 {
		return false
	}
	for i, column := range a.Columns {
		if !strings.EqualFold(column.Name, b.Columns[i].Name) {
			return false
		}
	}
	return sameElements(a.Indexes, b.Indexes, func(x, y *metadata.IndexMetadata) bool {
		return strings.EqualFold(x.Name, y.Name) && indexesEqual(x, y)
	}) && sameElements(a.CheckConstraints, b.CheckConstraints, func(x, y *metadata.CheckConstraintMetadata) bool {
		return checkExpressionsEqual(x.Expression, y.Expression)
	})
}

// sameElements reports whether a and b pair off one to one under equal.
func sameElements[T any](a, b []T, equal func(x, y T) bool) bool {
	if len(a) != len(b) {
		return false
	}
	used := make([]bool, len(b))
	for _, x := range a {
		found := false
		for j, y := range b {
			if !used[j] && equal(x, y) {
				used[j], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// typeRef is a data type a module states: its schema is "" when unqualified.
type typeRef struct{ schema, name string }

// systemType reports an unqualified system type name, which no schema's type
// of that name shadows.
func (r typeRef) systemType() bool {
	return r.schema == "" && isBuiltinSQLServerType(strings.ToLower(strings.Join(strings.Fields(r.name), "")))
}

// moduleTypeRefs lists the data types a module's definition states, in its
// parameters, return type and declarations. ok is false when it does not
// parse.
func moduleTypeRefs(definition string) ([]typeRef, bool) {
	list, err := parser.Parse(creationDefinition(definition))
	if err != nil {
		return nil, false
	}
	var refs []typeRef
	for _, stmt := range list.Items {
		ast.Inspect(stmt, func(node ast.Node) bool {
			if dt, ok := node.(*ast.DataType); ok {
				refs = append(refs, typeRef{schema: dt.Schema, name: dt.Name})
			}
			return true
		})
	}
	return refs, true
}

func typeKey(schemaName, typeName string) string {
	return strings.ToLower(objectID(schemaName, typeName))
}

// typeRebuild is what a migration does around the user-defined types it
// drops or replaces, beside creating and dropping them.
type typeRebuild struct {
	// earlyAlters move each kept column of such a type to the type's base
	// type before the type is dropped. SQL Server allows that even on an
	// indexed column, the storage being the same.
	earlyAlters []string
	// drops lists table types first, as their columns may be of an alias
	// type, and creates lists them last.
	drops, creates []*UserDefinedTypeDiffEntry
	// blocking says why the migration cannot move a kept object off such a
	// type: a sequence's type ALTER SEQUENCE cannot change, a table or
	// routine marked SkipDump is left alone, and a column a schema-bound
	// module or a computed column reads cannot be altered.
	blocking string
}

// planUserDefinedTypes returns diff with what dropping or replacing its types
// takes: a table type with a column of a replaced alias type is replaced too,
// a procedure or function that states one is dropped and created again, and a
// kept column of one changes from the type's base type to its target type
// after the types are created.
func planUserDefinedTypes(from, to *Catalog, diff *SchemaDiff) (*SchemaDiff, *typeRebuild) {
	plan := &typeRebuild{}
	if len(diff.UserDefinedTypes) == 0 {
		return diff, plan
	}
	out := *diff
	out.UserDefinedTypes = slices.Clone(diff.UserDefinedTypes)
	out.Tables = slices.Clone(diff.Tables)
	out.Functions = slices.Clone(diff.Functions)
	out.Procedures = slices.Clone(diff.Procedures)
	gone := make(map[string]*metadata.UserDefinedTypeMetadata)
	inDiff := make(map[string]bool)
	for _, entry := range out.UserDefinedTypes {
		inDiff[typeKey(entry.SchemaName, entry.TypeName)] = true
		if entry.Action != DiffCreate {
			gone[typeKey(entry.SchemaName, entry.TypeName)] = entry.OldType
		}
	}
	collation := from.collation
	if collation == "" {
		collation = to.collation
	}
	usesGone := func(columnType string) *metadata.UserDefinedTypeMetadata {
		if schemaName, typeName, ok := userDefinedTypeRef(columnType, from.defaultSchema); ok {
			return gone[typeKey(schemaName, typeName)]
		}
		return nil
	}
	for _, schema := range from.schemas {
		for _, userType := range schema.UserDefinedTypes {
			key := typeKey(schema.Name, userType.Name)
			if !isTableType(userType) || inDiff[key] {
				continue
			}
			for _, column := range userType.Columns {
				if usesGone(column.Type) != nil {
					out.UserDefinedTypes = append(out.UserDefinedTypes, &UserDefinedTypeDiffEntry{
						Action: DiffAlter, SchemaName: schema.Name, TypeName: userType.Name,
						OldType: userType, NewType: userDefinedTypeByName(to.GetSchema(schema.Name), userType.Name),
					})
					gone[key] = userType
					break
				}
			}
		}
	}
	for _, schema := range from.schemas {
		for _, table := range schema.Tables {
			target := to.GetTable(schema.Name, table.Name)
			if target == nil {
				continue
			}
			if table.GetSkipDump() {
				if plan.blocking == "" && slices.ContainsFunc(table.Columns, func(column *metadata.ColumnMetadata) bool { return usesGone(column.Type) != nil }) {
					plan.blocking = usesGoneMessage("table " + quote(schema.Name) + "." + quote(table.Name))
				}
				continue
			}
			for _, column := range table.Columns {
				oldType := usesGone(column.Type)
				newColumn := columnByName(target, column.Name)
				if oldType == nil || newColumn == nil {
					continue
				}
				nullability := " NOT NULL"
				if column.Nullable {
					nullability = " NULL"
				}
				collate := ""
				if column.Collation != "" {
					collate = " COLLATE " + column.Collation
				}
				if reader := columnReader(from, schema.Name, table, column.Name); reader != "" && plan.blocking == "" {
					plan.blocking = fmt.Sprintf("column %s.%s.%s is of a type the migration drops or replaces, and %s reads it; drop it and recreate it after, manually.", quote(schema.Name), quote(table.Name), quote(column.Name), reader)
				}
				plan.earlyAlters = append(plan.earlyAlters, fmt.Sprintf("ALTER TABLE %s.%s ALTER COLUMN %s %s%s%s;\n", quote(schema.Name), quote(table.Name), quote(column.Name), columnTypeSQL(oldType.BaseType), collate, nullability))
				moved := proto.CloneOf(column)
				moved.Type = oldType.BaseType
				out.Tables = withColumnChange(out.Tables, schema.Name, table, target, moved, newColumn, collation)
			}
		}
	}
	droppedSequences := make(map[string]bool)
	for _, sequenceDiff := range diff.Sequences {
		if sequenceDiff.Action == DiffDrop {
			droppedSequences[typeKey(sequenceDiff.SchemaName, sequenceDiff.SequenceName)] = true
		}
	}
	for _, schema := range from.schemas {
		for _, sequence := range schema.Sequences {
			if !droppedSequences[typeKey(schema.Name, sequence.Name)] && usesGone(sequence.DataType) != nil && plan.blocking == "" {
				plan.blocking = usesGoneMessage("sequence " + quote(schema.Name) + "." + quote(sequence.Name))
			}
		}
	}
	usesGoneType := func(definition string) bool {
		refs, ok := moduleTypeRefs(definition)
		if !ok {
			return true
		}
		for _, ref := range refs {
			if ref.systemType() {
				continue
			}
			for key, userType := range gone {
				if strings.EqualFold(ref.name, userType.Name) && (ref.schema == "" || strings.HasPrefix(key, strings.ToLower(ref.schema)+"\x00")) {
					return true
				}
			}
		}
		return false
	}
	for _, schema := range from.schemas {
		for _, procedure := range schema.Procedures {
			if !usesGoneType(procedure.Definition) {
				continue
			}
			if procedure.SkipDump {
				if plan.blocking == "" {
					plan.blocking = usesGoneMessage("procedure " + quote(schema.Name) + "." + quote(procedure.Name))
				}
				continue
			}
			var target *metadata.ProcedureMetadata
			if toSchema := to.GetSchema(schema.Name); toSchema != nil {
				target = procedureByName(toSchema, procedure.Name)
			}
			out.Procedures = rebuiltProcedure(out.Procedures, schema.Name, procedure, target)
		}
		for _, function := range schema.Functions {
			if !usesGoneType(function.Definition) {
				continue
			}
			if function.GetSkipDump() {
				if plan.blocking == "" {
					plan.blocking = usesGoneMessage("function " + quote(schema.Name) + "." + quote(function.Name))
				}
				continue
			}
			out.Functions = rebuiltFunction(out.Functions, to, schema.Name, function)
		}
	}
	sortDiff(&out)
	for _, tables := range []bool{true, false} {
		for _, entry := range out.UserDefinedTypes {
			if entry.Action != DiffCreate && isTableType(entry.OldType) == tables {
				plan.drops = append(plan.drops, entry)
			}
		}
	}
	for _, tables := range []bool{false, true} {
		for _, entry := range out.UserDefinedTypes {
			if entry.Action != DiffDrop && isTableType(entry.NewType) == tables {
				plan.creates = append(plan.creates, entry)
			}
		}
	}
	return &out, plan
}

func usesGoneMessage(object string) string {
	return object + " uses a type the migration drops or replaces and cannot be changed with it; change it manually."
}

// columnReader names a schema-bound module or a computed column that reads
// the column, which SQL Server refuses ALTER COLUMN under, or returns "".
func columnReader(c *Catalog, schemaName string, table *metadata.TableMetadata, columnName string) string {
	if consumer, bound := schemaBoundColumnConsumer(c, schemaName, table.Name, columnName); bound {
		return "schema-bound " + quote(consumer)
	}
	for _, column := range table.Columns {
		if isComputedColumnType(column.Type) && strings.Contains(strings.ToLower(column.Type), strings.ToLower(columnName)) {
			return "computed column " + quote(column.Name)
		}
	}
	return ""
}

// withColumnChange records that a kept column changes from oldColumn to
// newColumn, replacing what the table's diff entry says about it.
func withColumnChange(tables []*TableDiffEntry, schemaName string, oldTable, newTable *metadata.TableMetadata, oldColumn, newColumn *metadata.ColumnMetadata, collation string) []*TableDiffEntry {
	change := &ColumnDiffEntry{
		Action: DiffAlter, OldColumn: oldColumn, NewColumn: newColumn,
		collationChanged: collationChanged(oldColumn, newColumn, columnCollationDefault(oldColumn, newColumn, collation)),
	}
	for i, tableDiff := range tables {
		if tableDiff.Action != DiffAlter || !strings.EqualFold(tableDiff.SchemaName, schemaName) || !strings.EqualFold(tableDiff.TableName, oldTable.Name) {
			continue
		}
		copied := *tableDiff
		copied.Columns = slices.DeleteFunc(slices.Clone(tableDiff.Columns), func(c *ColumnDiffEntry) bool {
			return c.Action == DiffAlter && strings.EqualFold(c.OldColumn.Name, oldColumn.Name)
		})
		copied.Columns = append(copied.Columns, change)
		tables[i] = &copied
		return tables
	}
	return append(tables, &TableDiffEntry{
		Action: DiffAlter, SchemaName: schemaName, TableName: oldTable.Name,
		OldTable: oldTable, NewTable: newTable, Columns: []*ColumnDiffEntry{change},
	})
}

// rebuiltProcedure drops a procedure before the types are dropped and creates
// its target after they are created.
func rebuiltProcedure(procedures []*ProcedureDiffEntry, schemaName string, oldProcedure, newProcedure *metadata.ProcedureMetadata) []*ProcedureDiffEntry {
	for i, procDiff := range procedures {
		if !strings.EqualFold(procDiff.SchemaName, schemaName) || !strings.EqualFold(procDiff.ProcedureName, oldProcedure.Name) {
			continue
		}
		switch procDiff.Action {
		case DiffDrop:
			return procedures
		case DiffAlter:
			procedures = slices.Delete(procedures, i, i+1)
		}
		break
	}
	if newProcedure == nil || newProcedure.SkipDump {
		return procedures
	}
	return append(procedures,
		&ProcedureDiffEntry{Action: DiffDrop, SchemaName: schemaName, ProcedureName: oldProcedure.Name, OldProcedure: oldProcedure},
		&ProcedureDiffEntry{Action: DiffCreate, SchemaName: schemaName, ProcedureName: newProcedure.Name, NewProcedure: newProcedure},
	)
}

// rebuiltFunction drops a function before the types are dropped and creates
// its target after they are created, unless the diff already replaces it.
func rebuiltFunction(functions []*FunctionDiffEntry, to *Catalog, schemaName string, oldFunction *metadata.FunctionMetadata) []*FunctionDiffEntry {
	signature := oldFunction.Signature
	if signature == "" {
		signature = oldFunction.Name
	}
	for _, funcDiff := range functions {
		if funcDiff.Action == DiffDrop && strings.EqualFold(funcDiff.SchemaName, schemaName) && funcDiff.FunctionName == signature {
			return functions
		}
	}
	newFunction := functionsBySignature(to.GetSchema(schemaName))[signature]
	if newFunction == nil {
		return functions
	}
	return append(functions,
		&FunctionDiffEntry{Action: DiffDrop, SchemaName: schemaName, FunctionName: signature, OldFunction: oldFunction},
		&FunctionDiffEntry{Action: DiffCreate, SchemaName: schemaName, FunctionName: signature, NewFunction: newFunction},
	)
}
