package driver

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/known/structpb"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/deparse"
)

// informationSchema reads the tables of INFORMATION_SCHEMA. A server does not
// have every table and column its reference documents, and the emulator lacks
// many, so a read leaves out what the server does not have.
type informationSchema struct {
	tx Reader
	// types holds the type of each column by table.
	types map[string]map[string]string
}

func openInformationSchema(ctx context.Context, tx Reader) (*informationSchema, error) {
	s := &informationSchema{tx: tx, types: make(map[string]map[string]string)}
	rows, err := s.query(ctx, `SELECT TABLE_NAME, COLUMN_NAME, SPANNER_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE UPPER(TABLE_SCHEMA) = 'INFORMATION_SCHEMA' ORDER BY TABLE_NAME, COLUMN_NAME`)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		table := strings.ToUpper(row[0])
		if s.types[table] == nil {
			s.types[table] = make(map[string]string)
		}
		s.types[table][strings.ToUpper(row[1])] = row[2]
	}
	if s.types["TABLES"] == nil {
		return nil, errors.New("INFORMATION_SCHEMA.COLUMNS does not describe INFORMATION_SCHEMA")
	}
	return s, nil
}

// has reports whether the server has a column.
func (s *informationSchema) has(table, column string) bool { return s.types[table][column] != "" }

// read reads columns of a table as text, ordered by the first ones. A NULL, and
// a column the server does not have, is empty. The first column names a schema
// or an object, and the rows of the schemas Spanner owns are left out by it.
func (s *informationSchema) read(ctx context.Context, table string, ordered int, columns ...string) ([][]string, error) {
	if !s.has(table, columns[0]) {
		return nil, nil
	}
	var selected, order []string
	for i, column := range columns {
		if !s.has(table, column) {
			selected = append(selected, "''")
			continue
		}
		// A name can be a keyword, as ALL is.
		quoted := "`" + column + "`"
		text := "CAST(" + quoted + " AS STRING)"
		switch columnType := s.types[table][column]; {
		case columnType == "JSON":
			text = "TO_JSON_STRING(" + quoted + ")"
		case strings.HasPrefix(columnType, "ARRAY<STRING"):
			text = "ARRAY_TO_STRING(" + quoted + `, '\x00')`
		}
		selected = append(selected, "IFNULL("+text+", '')")
		if i < ordered {
			order = append(order, quoted)
		}
	}
	rows, err := s.query(ctx, fmt.Sprintf("SELECT %s FROM INFORMATION_SCHEMA.%s WHERE UPPER(%s) NOT IN ('INFORMATION_SCHEMA', 'SPANNER_SYS') ORDER BY %s",
		strings.Join(selected, ", "), table, columns[0], strings.Join(order, ", ")))
	if err != nil {
		return nil, fmt.Errorf("failed to read INFORMATION_SCHEMA.%s: %w", table, err)
	}
	return rows, nil
}

func (s *informationSchema) query(ctx context.Context, statement string) ([][]string, error) {
	iter, err := s.tx.Query(ctx, statement)
	if err != nil {
		return nil, err
	}
	defer iter.Stop()
	var rows [][]string
	for {
		cells, err := iter.Next()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		row := make([]string, len(cells))
		for i, cell := range cells {
			value, ok := cell.Value.GetKind().(*structpb.Value_StringValue)
			if !ok {
				return nil, fmt.Errorf("column %d is not text", i)
			}
			row[i] = value.StringValue
		}
		rows = append(rows, row)
	}
}

// options reads a table of options, by the columns that name what an option is
// on. An option is "name=value", with the value a SQL literal, and one the
// object inherits is left out.
func (s *informationSchema) options(ctx context.Context, table string, on ...string) (map[string][]string, error) {
	n := len(on)
	rows, err := s.read(ctx, table, n+1, append(slices.Clone(on), "OPTION_NAME", "OPTION_TYPE", "OPTION_VALUE", "IS_INHERITED")...)
	if err != nil {
		return nil, err
	}
	options := make(map[string][]string)
	for _, row := range rows {
		if name, optionType, value := row[n], row[n+1], row[n+2]; !isTrue(row[n+3]) {
			options[key(row[:n]...)] = append(options[key(row[:n]...)], name+"="+optionLiteral(optionType, value))
		}
	}
	return options, nil
}

// optionLiteral returns the value of an option as SQL. The reference says that a
// value is a SQL literal, and the emulator states a string bare.
func optionLiteral(optionType, value string) string {
	if !strings.HasPrefix(optionType, "STRING") || strings.HasPrefix(value, `"`) || strings.HasPrefix(value, "'") {
		return value
	}
	return "'" + strings.NewReplacer(`\`, `\\`, "'", `\'`, "\n", `\n`).Replace(value) + "'"
}

// key joins the parts of a name.
func key(parts ...string) string { return strings.Join(parts, "\x00") }

// isTrue reads a flag, which is a BOOL or text by the table.
func isTrue(value string) bool { return strings.EqualFold(value, "true") || value == "YES" }

// syncDatabase reads a database's schema.
func syncDatabase(ctx context.Context, tx Reader, name string) (*metadatapb.DatabaseSchemaMetadata, error) {
	s, err := openInformationSchema(ctx, tx)
	if err != nil {
		return nil, err
	}
	b := &builder{informationSchema: s, database: &metadatapb.DatabaseSchemaMetadata{Name: name}, schemas: make(map[string]*metadatapb.SchemaMetadata)}
	for _, step := range []func(context.Context) error{
		b.readDatabase, b.readSequences, b.readTables, b.readIndexes, b.readForeignKeys, b.readChangeStreams,
		b.readFunctions, b.readModels, b.readPropertyGraphs, b.readGrants,
	} {
		if err := step(ctx); err != nil {
			return nil, err
		}
	}
	// A schema is reported once, sorted by name, so two syncs of one database
	// write the same metadata.
	for _, schema := range b.schemas {
		b.database.Schemas = append(b.database.Schemas, schema)
	}
	slices.SortFunc(b.database.Schemas, func(a, b *metadatapb.SchemaMetadata) int { return cmp.Compare(a.Name, b.Name) })
	return b.database, nil
}

// builder builds a database's metadata, one kind of object at a time.
type builder struct {
	*informationSchema
	database *metadatapb.DatabaseSchemaMetadata
	schemas  map[string]*metadatapb.SchemaMetadata
	// tables holds the tables by schema and name, and views the names of the
	// views.
	tables map[string]*metadatapb.TableMetadata
	views  map[string]bool
}

func (b *builder) schema(name string) *metadatapb.SchemaMetadata {
	schema := b.schemas[name]
	if schema == nil {
		schema = &metadatapb.SchemaMetadata{Name: name}
		b.schemas[name] = schema
	}
	return schema
}

func (b *builder) addObject(schema string, object *metadatapb.ObjectMetadata) {
	in := b.schema(schema)
	in.OtherObjects = append(in.OtherObjects, object)
}

// clausesOf lists the clauses that are not empty.
func clausesOf(clauses ...string) []string {
	return slices.DeleteFunc(clauses, func(clause string) bool { return clause == "" })
}

// readDatabase reads the schemas and what belongs to no schema.
func (b *builder) readDatabase(ctx context.Context) error {
	schemas, err := b.read(ctx, "SCHEMATA", 1, "SCHEMA_NAME")
	if err != nil {
		return err
	}
	for _, row := range schemas {
		// The default schema is reported when it holds something.
		if row[0] != "" {
			b.schema(row[0])
		}
	}
	options, err := b.options(ctx, "DATABASE_OPTIONS", "SCHEMA_NAME")
	if err != nil {
		return err
	}
	// The dialect is set when a database is created, and not by DDL.
	set := slices.DeleteFunc(options[""], func(option string) bool { return strings.HasPrefix(option, "database_dialect=") })
	if len(set) > 0 {
		b.database.Alters = []string{"SET " + deparse.Options(set)}
	}
	placements, err := b.read(ctx, "PLACEMENTS", 1, "PLACEMENT_NAME", "IS_DEFAULT")
	if err != nil {
		return err
	}
	placementOptions, err := b.options(ctx, "PLACEMENT_OPTIONS", "PLACEMENT_NAME")
	if err != nil {
		return err
	}
	for _, row := range placements {
		if !isTrue(row[1]) {
			b.database.OtherObjects = append(b.database.OtherObjects, &metadatapb.ObjectMetadata{
				Type: deparse.Placement, Name: row[0], Clauses: clausesOf(deparse.Options(placementOptions[row[0]])),
			})
		}
	}
	groups, err := b.read(ctx, "LOCALITY_GROUP_OPTIONS", 2, "LOCALITY_GROUP_NAME", "OPTION_NAME", "OPTION_VALUE", "IS_INHERITED")
	if err != nil {
		return err
	}
	var names []string
	groupOptions := make(map[string][]string)
	for _, row := range groups {
		if !slices.Contains(names, row[0]) {
			names = append(names, row[0])
		}
		// The emulator states its own names for the options, with their types
		// for values.
		if name := row[1]; (name == "storage" || name == "ssd_to_hdd_spill_timespan") && row[2] != "" && !isTrue(row[3]) {
			groupOptions[row[0]] = append(groupOptions[row[0]], name+"="+optionLiteral("STRING", row[2]))
		}
	}
	for _, name := range names {
		group := &metadatapb.ObjectMetadata{Type: deparse.LocalityGroup, Name: name}
		switch options := deparse.Options(groupOptions[name]); {
		case name != deparse.DefaultLocalityGroup:
			group.Clauses = clausesOf(options)
		case options != "":
			group.Alters = []string{"SET " + options}
		default:
			// Every database has it so.
			continue
		}
		b.database.OtherObjects = append(b.database.OtherObjects, group)
	}
	return nil
}

func (b *builder) readSequences(ctx context.Context) error {
	sequences, err := b.read(ctx, "SEQUENCES", 2, "SCHEMA", "NAME", "DATA_TYPE")
	if err != nil {
		return err
	}
	options, err := b.options(ctx, "SEQUENCE_OPTIONS", "SCHEMA", "NAME")
	if err != nil {
		return err
	}
	for _, row := range sequences {
		schema := b.schema(row[0])
		schema.Sequences = append(schema.Sequences, &metadatapb.SequenceMetadata{Name: row[1], DataType: row[2], Clauses: clausesOf(deparse.Options(options[key(row[0], row[1])]))})
	}
	return nil
}

// readTables reads the tables and views with their columns, and the tables'
// check constraints and synonyms.
func (b *builder) readTables(ctx context.Context) error {
	columns, err := b.readColumns(ctx)
	if err != nil {
		return err
	}
	tables, err := b.read(ctx, "TABLES", 2, "TABLE_SCHEMA", "TABLE_NAME", "TABLE_TYPE", "PARENT_TABLE_NAME", "INTERLEAVE_TYPE", "ON_DELETE_ACTION", "ROW_DELETION_POLICY_EXPRESSION")
	if err != nil {
		return err
	}
	options, err := b.options(ctx, "TABLE_OPTIONS", "TABLE_SCHEMA", "TABLE_NAME")
	if err != nil {
		return err
	}
	b.tables = make(map[string]*metadatapb.TableMetadata)
	for _, row := range tables {
		if row[2] != "BASE TABLE" {
			continue
		}
		name := key(row[0], row[1])
		var interleave, deletion string
		if row[3] != "" {
			// The parent is in the same schema.
			interleave = "INTERLEAVE IN PARENT " + deparse.Path(row[0], row[3])
			if row[4] == "IN" {
				interleave = "INTERLEAVE IN " + deparse.Path(row[0], row[3])
			} else if row[5] != "" {
				interleave += " ON DELETE " + row[5]
			}
		}
		if row[6] != "" {
			deletion = "ROW DELETION POLICY (" + row[6] + ")"
		}
		table := &metadatapb.TableMetadata{Name: row[1], Columns: columns[name], Clauses: clausesOf(interleave, deletion, deparse.Options(options[name]))}
		b.tables[name] = table
		schema := b.schema(row[0])
		schema.Tables = append(schema.Tables, table)
	}

	views, err := b.read(ctx, "VIEWS", 2, "TABLE_SCHEMA", "TABLE_NAME", "VIEW_DEFINITION", "SECURITY_TYPE")
	if err != nil {
		return err
	}
	b.views = make(map[string]bool)
	for _, row := range views {
		name := key(row[0], row[1])
		b.views[name] = true
		schema := b.schema(row[0])
		schema.Views = append(schema.Views, &metadatapb.ViewMetadata{Name: row[1], Definition: row[2], SqlSecurity: row[3], Columns: columns[name]})
	}

	synonyms, err := b.read(ctx, "TABLE_SYNONYMS", 4, "SYNONYM_SCHEMA", "TABLE_SCHEMA", "TABLE_NAME", "SYNONYM_TABLE_NAME")
	if err != nil {
		return err
	}
	for _, row := range synonyms {
		schema := b.schema(row[0])
		schema.Synonyms = append(schema.Synonyms, &metadatapb.SynonymMetadata{Name: row[3], TargetSchema: row[1], TargetName: row[2]})
	}
	return b.readCheckConstraints(ctx)
}

func (b *builder) readColumns(ctx context.Context) (map[string][]*metadatapb.ColumnMetadata, error) {
	options, err := b.options(ctx, "COLUMN_OPTIONS", "TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME")
	if err != nil {
		return nil, err
	}
	rows, err := b.read(ctx, "COLUMNS", 3, "TABLE_SCHEMA", "TABLE_NAME", "ORDINAL_POSITION", "COLUMN_NAME", "COLUMN_DEFAULT", "IS_NULLABLE", "SPANNER_TYPE",
		"GENERATION_EXPRESSION", "IS_STORED", "IS_HIDDEN", "ON_UPDATE_EXPRESSION",
		"IS_IDENTITY", "IDENTITY_GENERATION", "IDENTITY_KIND", "IDENTITY_SKIP_RANGE_MIN", "IDENTITY_SKIP_RANGE_MAX", "IDENTITY_START_WITH_COUNTER")
	if err != nil {
		return nil, err
	}
	columns := make(map[string][]*metadatapb.ColumnMetadata)
	for _, row := range rows {
		position, err := strconv.ParseInt(row[2], 10, 32)
		if err != nil {
			return nil, err
		}
		column := &metadatapb.ColumnMetadata{
			Name:        row[3],
			Position:    int32(position),
			Default:     row[4],
			Nullable:    isTrue(row[5]),
			Type:        row[6],
			IsInvisible: isTrue(row[9]),
			OnUpdate:    row[10],
			Options:     options[key(row[0], row[1], row[3])],
		}
		if row[7] != "" {
			column.Generation = &metadatapb.GenerationMetadata{Type: metadatapb.GenerationMetadata_TYPE_VIRTUAL, Expression: row[7]}
			if isTrue(row[8]) {
				column.Generation.Type = metadatapb.GenerationMetadata_TYPE_STORED
			}
		}
		if isTrue(row[11]) {
			column.IsIdentity = true
			column.IdentityGeneration = metadatapb.ColumnMetadata_BY_DEFAULT
			if row[12] == "ALWAYS" {
				column.IdentityGeneration = metadatapb.ColumnMetadata_ALWAYS
			}
			column.IdentityOptions = identitySequence(row[13], row[14], row[15], row[16])
		}
		name := key(row[0], row[1])
		columns[name] = append(columns[name], column)
	}
	return columns, nil
}

// identitySequence renders the sequence of an identity column. Spanner has one
// kind.
func identitySequence(kind, skipMin, skipMax, start string) string {
	var clauses []string
	if kind != "" {
		clauses = append(clauses, "BIT_REVERSED_POSITIVE")
	}
	if skipMin != "" && skipMax != "" {
		clauses = append(clauses, "SKIP RANGE "+skipMin+", "+skipMax)
	}
	if start != "" {
		clauses = append(clauses, "START COUNTER WITH "+start)
	}
	return strings.Join(clauses, " ")
}

func (b *builder) readCheckConstraints(ctx context.Context) error {
	clauses, err := b.read(ctx, "CHECK_CONSTRAINTS", 2, "CONSTRAINT_SCHEMA", "CONSTRAINT_NAME", "CHECK_CLAUSE")
	if err != nil {
		return err
	}
	clause := make(map[string]string)
	for _, row := range clauses {
		clause[key(row[0], row[1])] = row[2]
	}
	constraints, err := b.read(ctx, "TABLE_CONSTRAINTS", 3, "TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "CONSTRAINT_SCHEMA", "CONSTRAINT_TYPE")
	if err != nil {
		return err
	}
	for _, row := range constraints {
		table := b.tables[key(row[0], row[1])]
		if row[4] != "CHECK" || table == nil {
			continue
		}
		// Spanner states a NOT NULL column as a check constraint too.
		if slices.ContainsFunc(table.Columns, func(column *metadatapb.ColumnMetadata) bool {
			return !column.Nullable && row[2] == "CK_IS_NOT_NULL_"+table.Name+"_"+column.Name
		}) {
			continue
		}
		table.CheckConstraints = append(table.CheckConstraints, &metadatapb.CheckConstraintMetadata{Name: row[2], Expression: clause[key(row[3], row[2])]})
	}
	return nil
}

func (b *builder) readIndexes(ctx context.Context) error {
	columns, err := b.read(ctx, "INDEX_COLUMNS", 5, "TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "ORDINAL_POSITION", "COLUMN_NAME", "COLUMN_ORDERING", "SPANNER_TYPE")
	if err != nil {
		return err
	}
	columnsOf := make(map[string][][]string)
	for _, row := range columns {
		columnsOf[key(row[:3]...)] = append(columnsOf[key(row[:3]...)], row[3:])
	}
	options, err := b.options(ctx, "INDEX_OPTIONS", "TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME")
	if err != nil {
		return err
	}
	indexes, err := b.read(ctx, "INDEXES", 3, "TABLE_SCHEMA", "TABLE_NAME", "INDEX_NAME", "INDEX_TYPE", "IS_UNIQUE", "IS_NULL_FILTERED", "PARENT_TABLE_NAME", "FILTER", "SPANNER_IS_MANAGED", "SEARCH_PARTITION_BY")
	if err != nil {
		return err
	}
	for _, row := range indexes {
		table := b.tables[key(row[0], row[1])]
		// Spanner makes and drops a managed index with the foreign key it backs.
		if table == nil || isTrue(row[8]) {
			continue
		}
		name := key(row[:3]...)
		// The server also states the values it chose for a vector index, which
		// DDL does not take.
		indexOptions := slices.DeleteFunc(options[name], func(option string) bool { return strings.HasPrefix(option, "system_optimized_") })
		index := &metadatapb.IndexMetadata{
			Name:      row[2],
			Type:      row[3],
			Unique:    isTrue(row[4]),
			Primary:   row[3] == "PRIMARY_KEY",
			Predicate: row[7],
			Options:   indexOptions,
		}
		if isTrue(row[5]) {
			index.Clauses = append(index.Clauses, deparse.NullFiltered)
		}
		partitionBy := strings.Split(row[9], "\x00")
		var searchPartitionBy, searchOrderBy []string
		for _, column := range columnsOf[name] {
			position, name, ordering, columnType := column[0], column[1], column[2], column[3]
			// The keys of a search index are its TOKENLIST columns, which come
			// first and which no other index takes. The emulator does not state
			// the type of one.
			if columnType == "TOKENLIST" && position != "" {
				index.Type = deparse.SearchIndex
			}
			switch {
			case position == "":
				index.StoringColumns = append(index.StoringColumns, name)
			case index.Type != deparse.SearchIndex || columnType == "TOKENLIST":
				index.Expressions = append(index.Expressions, name)
				index.Descending = append(index.Descending, ordering == "DESC")
			case slices.Contains(partitionBy, name):
				searchPartitionBy = append(searchPartitionBy, deparse.QuoteIdentifier(name))
			default:
				column := deparse.QuoteIdentifier(name)
				if ordering == "DESC" {
					column += " DESC"
				}
				searchOrderBy = append(searchOrderBy, column)
			}
		}
		if len(searchPartitionBy) > 0 {
			index.Clauses = append(index.Clauses, "PARTITION BY "+strings.Join(searchPartitionBy, ", "))
		}
		if len(searchOrderBy) > 0 {
			index.Clauses = append(index.Clauses, "ORDER BY "+strings.Join(searchOrderBy, ", "))
		}
		if row[6] != "" {
			index.Clauses = append(index.Clauses, "INTERLEAVE IN "+deparse.Path(row[0], row[6]))
		}
		table.Indexes = append(table.Indexes, index)
	}
	return nil
}

func (b *builder) readForeignKeys(ctx context.Context) error {
	usage, err := b.read(ctx, "KEY_COLUMN_USAGE", 3, "CONSTRAINT_SCHEMA", "CONSTRAINT_NAME", "ORDINAL_POSITION", "TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME", "POSITION_IN_UNIQUE_CONSTRAINT")
	if err != nil {
		return err
	}
	// A constraint's columns, in order. The unique index behind a foreign key to
	// other columns than a primary key's has the empty constraint schema in
	// KEY_COLUMN_USAGE and its table's in REFERENTIAL_CONSTRAINTS on the
	// emulator, so it is found by its table's schema too. The emulator also
	// repeats it for each foreign key.
	columnsOf := make(map[string][][]string)
	for _, row := range slices.CompactFunc(usage, slices.Equal) {
		columnsOf[key(row[0], row[1])] = append(columnsOf[key(row[0], row[1])], row[3:])
		if row[0] != row[3] {
			columnsOf[key(row[3], row[1])] = append(columnsOf[key(row[3], row[1])], row[3:])
		}
	}
	rules, err := b.read(ctx, "REFERENTIAL_CONSTRAINTS", 2, "CONSTRAINT_SCHEMA", "CONSTRAINT_NAME", "UNIQUE_CONSTRAINT_SCHEMA", "UNIQUE_CONSTRAINT_NAME", "DELETE_RULE", "UPDATE_RULE", "MATCH_OPTION")
	if err != nil {
		return err
	}
	rule := make(map[string][]string)
	for _, row := range rules {
		rule[key(row[0], row[1])] = row[2:]
	}
	constraints, err := b.read(ctx, "TABLE_CONSTRAINTS", 3, "TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "CONSTRAINT_SCHEMA", "CONSTRAINT_TYPE", "ENFORCED")
	if err != nil {
		return err
	}
	for _, row := range constraints {
		table, name := b.tables[key(row[0], row[1])], key(row[3], row[2])
		if row[4] != "FOREIGN KEY" || table == nil || rule[name] == nil {
			continue
		}
		foreignKey := &metadatapb.ForeignKeyMetadata{
			Name:        row[2],
			OnDelete:    rule[name][2],
			OnUpdate:    rule[name][3],
			MatchType:   rule[name][4],
			NotEnforced: row[5] == "NO",
		}
		referenced := columnsOf[key(rule[name][0], rule[name][1])]
		for _, column := range columnsOf[name] {
			position, err := strconv.Atoi(column[3])
			if err != nil || position < 1 || position > len(referenced) {
				return fmt.Errorf("foreign key %s: column %s has no referenced column", row[2], column[2])
			}
			to := referenced[position-1]
			foreignKey.ReferencedSchema, foreignKey.ReferencedTable = to[0], to[1]
			foreignKey.Columns = append(foreignKey.Columns, column[2])
			foreignKey.ReferencedColumns = append(foreignKey.ReferencedColumns, to[2])
		}
		table.ForeignKeys = append(table.ForeignKeys, foreignKey)
	}
	return nil
}

func (b *builder) readChangeStreams(ctx context.Context) error {
	columns, err := b.read(ctx, "CHANGE_STREAM_COLUMNS", 5, "CHANGE_STREAM_SCHEMA", "CHANGE_STREAM_NAME", "TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME")
	if err != nil {
		return err
	}
	columnsOf := make(map[string][]string)
	for _, row := range columns {
		columnsOf[key(row[:4]...)] = append(columnsOf[key(row[:4]...)], row[4])
	}
	tables, err := b.read(ctx, "CHANGE_STREAM_TABLES", 4, "CHANGE_STREAM_SCHEMA", "CHANGE_STREAM_NAME", "TABLE_SCHEMA", "TABLE_NAME", "ALL_COLUMNS")
	if err != nil {
		return err
	}
	tablesOf := make(map[string][]string)
	for _, row := range tables {
		table := deparse.Path(row[2], row[3])
		if !isTrue(row[4]) {
			// One that lists no column watches the primary key alone.
			table += "(" + deparse.NameList(columnsOf[key(row[:4]...)]) + ")"
		}
		tablesOf[key(row[:2]...)] = append(tablesOf[key(row[:2]...)], table)
	}
	options, err := b.options(ctx, "CHANGE_STREAM_OPTIONS", "CHANGE_STREAM_SCHEMA", "CHANGE_STREAM_NAME")
	if err != nil {
		return err
	}
	streams, err := b.read(ctx, "CHANGE_STREAMS", 2, "CHANGE_STREAM_SCHEMA", "CHANGE_STREAM_NAME", "ALL")
	if err != nil {
		return err
	}
	for _, row := range streams {
		name := key(row[:2]...)
		var watched string
		if isTrue(row[2]) {
			watched = "FOR ALL"
		} else if len(tablesOf[name]) > 0 {
			watched = "FOR " + strings.Join(tablesOf[name], ", ")
		}
		b.addObject(row[0], &metadatapb.ObjectMetadata{Type: deparse.ChangeStream, Name: row[1], Clauses: clausesOf(watched, deparse.Options(options[name]))})
	}
	return nil
}

func (b *builder) readFunctions(ctx context.Context) error {
	parameters, err := b.read(ctx, "PARAMETERS", 3, "SPECIFIC_SCHEMA", "SPECIFIC_NAME", "ORDINAL_POSITION", "PARAMETER_NAME", "SPANNER_TYPE", "PARAMETER_DEFAULT", "DATA_TYPE")
	if err != nil {
		return err
	}
	parametersOf := make(map[string][]deparse.Parameter)
	for _, row := range parameters {
		parametersOf[key(row[:2]...)] = append(parametersOf[key(row[:2]...)], deparse.Parameter{Name: row[3], Type: cmp.Or(row[4], row[6]), Default: row[5]})
	}
	options, err := b.options(ctx, "ROUTINE_OPTIONS", "SPECIFIC_SCHEMA", "SPECIFIC_NAME")
	if err != nil {
		return err
	}
	routines, err := b.read(ctx, "ROUTINES", 2, "SPECIFIC_SCHEMA", "SPECIFIC_NAME", "ROUTINE_NAME", "ROUTINE_BODY", "ROUTINE_DEFINITION", "SPANNER_TYPE", "DATA_TYPE")
	if err != nil {
		return err
	}
	for _, row := range routines {
		if b.isReadFunction(row[0], row[2]) {
			continue
		}
		name := key(row[:2]...)
		function := deparse.Function{Schema: row[0], Name: row[2], Parameters: parametersOf[name], ReturnType: cmp.Or(row[5], row[6])}
		if row[3] == "SQL" {
			function.Body = row[4]
		} else {
			function.Options = options[name]
		}
		schema := b.schema(row[0])
		schema.Functions = append(schema.Functions, &metadatapb.FunctionMetadata{Name: row[2], Definition: function.Statement()})
	}
	return nil
}

// isReadFunction reports whether a function is the one Spanner makes to read a
// change stream.
func (b *builder) isReadFunction(schema, name string) bool {
	stream, ok := strings.CutPrefix(name, "READ_")
	return ok && b.schemas[schema] != nil && slices.ContainsFunc(b.schemas[schema].OtherObjects, func(o *metadatapb.ObjectMetadata) bool {
		return o.Type == deparse.ChangeStream && o.Name == stream
	})
}

func (b *builder) readModels(ctx context.Context) error {
	columnOptions, err := b.options(ctx, "MODEL_COLUMN_OPTIONS", "MODEL_SCHEMA", "MODEL_NAME", "COLUMN_KIND", "COLUMN_NAME")
	if err != nil {
		return err
	}
	columns, err := b.read(ctx, "MODEL_COLUMNS", 4, "MODEL_SCHEMA", "MODEL_NAME", "COLUMN_KIND", "ORDINAL_POSITION", "COLUMN_NAME", "DATA_TYPE", "IS_EXPLICIT")
	if err != nil {
		return err
	}
	columnsOf := make(map[string][]string)
	for _, row := range columns {
		// Spanner finds a column that is not explicit at the endpoint.
		if isTrue(row[6]) {
			column := append([]string{deparse.QuoteIdentifier(row[4]), row[5]}, clausesOf(deparse.Options(columnOptions[key(row[0], row[1], row[2], row[4])]))...)
			columnsOf[key(row[:3]...)] = append(columnsOf[key(row[:3]...)], strings.Join(column, " "))
		}
	}
	options, err := b.options(ctx, "MODEL_OPTIONS", "MODEL_SCHEMA", "MODEL_NAME")
	if err != nil {
		return err
	}
	models, err := b.read(ctx, "MODELS", 2, "MODEL_SCHEMA", "MODEL_NAME")
	if err != nil {
		return err
	}
	for _, row := range models {
		var input, output string
		if in, out := columnsOf[key(row[0], row[1], "INPUT")], columnsOf[key(row[0], row[1], "OUTPUT")]; len(in) > 0 || len(out) > 0 {
			input, output = "INPUT ("+strings.Join(in, ", ")+")", "OUTPUT ("+strings.Join(out, ", ")+")"
		}
		b.addObject(row[0], &metadatapb.ObjectMetadata{Type: deparse.Model, Name: row[1], Clauses: clausesOf(input, output, "REMOTE", deparse.Options(options[key(row...)]))})
	}
	return nil
}

func (b *builder) readGrants(ctx context.Context) error {
	roles, err := b.read(ctx, "ROLES", 1, "ROLE_NAME", "IS_SYSTEM")
	if err != nil {
		return err
	}
	for _, row := range roles {
		if !isTrue(row[1]) {
			b.database.OtherObjects = append(b.database.OtherObjects, &metadatapb.ObjectMetadata{Type: deparse.Role, Name: row[0]})
		}
	}
	members, err := b.read(ctx, "ROLE_GRANTEES", 2, "ROLE_NAME", "GRANTEE")
	if err != nil {
		return err
	}
	for _, row := range members {
		b.grant("ROLE "+deparse.QuoteIdentifier(row[0]), row[1])
	}
	for _, of := range []struct {
		table, schema, name string
		objectType          func(schema, name string) string
	}{
		{"TABLE_PRIVILEGES", "TABLE_SCHEMA", "TABLE_NAME", b.relationType},
		{"CHANGE_STREAM_PRIVILEGES", "CHANGE_STREAM_SCHEMA", "CHANGE_STREAM_NAME", func(string, string) string { return "CHANGE STREAM" }},
		{"MODEL_PRIVILEGES", "MODEL_SCHEMA", "MODEL_NAME", func(string, string) string { return "MODEL" }},
		{"ROUTINE_PRIVILEGES", "SPECIFIC_SCHEMA", "SPECIFIC_NAME", func(schema, name string) string {
			if b.isReadFunction(schema, name) {
				return "TABLE FUNCTION"
			}
			return "FUNCTION"
		}},
	} {
		rows, err := b.read(ctx, of.table, 4, of.schema, of.name, "GRANTEE", "PRIVILEGE_TYPE")
		if err != nil {
			return err
		}
		for _, row := range rows {
			b.grant(row[3]+" ON "+of.objectType(row[0], row[1])+" "+deparse.Path(row[0], row[1]), row[2])
		}
	}
	columns, err := b.read(ctx, "COLUMN_PRIVILEGES", 5, "TABLE_SCHEMA", "TABLE_NAME", "GRANTEE", "PRIVILEGE_TYPE", "COLUMN_NAME")
	if err != nil {
		return err
	}
	var granted []string
	for i, row := range columns {
		granted = append(granted, row[4])
		// The rows of one grant are together.
		if i+1 < len(columns) && slices.Equal(columns[i+1][:4], row[:4]) {
			continue
		}
		b.grant(row[3]+"("+deparse.NameList(granted)+") ON "+b.relationType(row[0], row[1])+" "+deparse.Path(row[0], row[1]), row[2])
		granted = nil
	}
	return nil
}

// grant adds the grant of a role, or of a privilege on an object, to a role.
func (b *builder) grant(what, role string) {
	b.database.GrantStatements = append(b.database.GrantStatements, "GRANT "+what+" TO ROLE "+deparse.QuoteIdentifier(role))
}

func (b *builder) relationType(schema, name string) string {
	if b.views[key(schema, name)] {
		return "VIEW"
	}
	return "TABLE"
}
