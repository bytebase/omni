package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/deparse"
	"github.com/bytebase/omni/snowflake/parser"
)

// target is an object a tag or a policy can be set on.
type target struct {
	// domain is the name TAG_REFERENCES has for the object's kind.
	domain, name string
	columns      []*metadatapb.ColumnMetadata
	attachments  *[]string
	// stated is the statement GET_DDL states for the object, if a dump writes it.
	stated string
}

// attach adds what an ALTER sets on an object.
func attach(attachments *[]string, set string) {
	if !slices.Contains(*attachments, set) {
		*attachments = append(*attachments, set)
		slices.Sort(*attachments)
	}
}

// attachToColumn is attach for a column of the target.
func (t target) attachToColumn(name, set string) {
	for _, column := range t.columns {
		if column.Name == name {
			if column.Snowflake == nil {
				column.Snowflake = &metadatapb.SnowflakeMetadata{}
			}
			attach(&column.Snowflake.Attachments, set)
		}
	}
}

// relations are the database's tables and views, by name. A table whose
// statement GET_DDL states is not there, as the statement states what is set on
// it; an external table is, whose statement does not state its tags.
func (s *databaseSync) relations() ([]target, map[tableKey]target) {
	var targets []target
	named := map[tableKey]target{}
	for _, schema := range s.db.Schemas {
		add := func(name string, columns []*metadatapb.ColumnMetadata, snowflake *metadatapb.SnowflakeMetadata, stated string) {
			t := target{domain: "table", name: s.qualified(schema.Name, name), columns: columns, attachments: &snowflake.Attachments, stated: stated}
			targets = append(targets, t)
			named[tableKey{schema: schema.Name, table: name}] = t
		}
		for _, o := range schema.Tables {
			if o.CreateOptions == "" {
				add(o.Name, o.Columns, o.Snowflake, "")
			}
		}
		for _, o := range schema.ExternalTables {
			add(o.Name, o.Columns, o.Snowflake, o.CreateOptions)
		}
		for _, o := range schema.Views {
			add(o.Name, o.Columns, o.Snowflake, "")
		}
		for _, o := range schema.MaterializedViews {
			add(o.Name, o.Columns, o.Snowflake, "")
		}
	}
	return targets, named
}

// readTags reads the tags set on the database and what it holds. Snowflake
// states them for one object at a time, a few in a second, so a sync does not ask
// in an account that has no tag but Snowflake's own.
func (s *databaseSync) readTags(ctx context.Context) error {
	if !slices.ContainsFunc(s.tags, func(r row) bool { return r["database_name"] != "SNOWFLAKE" }) {
		return nil
	}
	targets := []target{{domain: "database", name: s.qualified(), attachments: &s.db.Snowflake.Attachments}}
	for _, schema := range s.db.Schemas {
		add := func(domain, name, arguments string, attachments *[]string) {
			targets = append(targets, target{domain: domain, name: s.qualified(schema.Name, name) + arguments, attachments: attachments})
		}
		targets = append(targets, target{domain: "schema", name: s.qualified(schema.Name), attachments: &schema.Snowflake.Attachments})
		for _, o := range schema.Functions {
			add("function", o.Name, strings.TrimPrefix(o.Signature, o.Name), &o.Snowflake.Attachments)
		}
		for _, o := range schema.Procedures {
			add("procedure", o.Name, strings.TrimPrefix(o.Signature, o.Name), &o.Snowflake.Attachments)
		}
		for _, o := range schema.Streams {
			add("stream", o.Name, "", &o.Snowflake.Attachments)
		}
		for _, o := range schema.OtherObjects {
			if slices.Contains([]string{"STAGE", "PIPE", "ALERT", "TYPE"}, o.Type) {
				add(strings.ToLower(o.Type), o.Name, "", &o.Attachments)
			}
		}
	}
	// One call states the tags of a table and of each of its columns.
	relations, _ := s.relations()
	err := s.tagReferences(ctx, "TAG_REFERENCES_ALL_COLUMNS", relations, func(t target, rows []row) {
		tagged := map[string]int{}
		for _, r := range rows {
			tag, set := setTag(r)
			switch r["level"] {
			case "COLUMN":
				tagged[tag]++
				t.attachToColumn(r["column_name"], set)
			case "TABLE":
				attach(t.attachments, set)
			}
		}
		for _, columns := range tagged {
			if columns == len(t.columns) {
				// No column inherits the value the table may have.
				targets = append(targets, t)
				return
			}
		}
	})
	if err != nil {
		return err
	}
	return s.tagReferences(ctx, "TAG_REFERENCES", targets, func(t target, rows []row) {
		for _, r := range rows {
			// The other levels are those of what the object inherits a tag from.
			if r["level"] == r["domain"] {
				_, set := setTag(r)
				attach(t.attachments, set)
			}
		}
	})
}

// setTag returns the tag a row of TAG_REFERENCES states and the clause that sets
// it.
func setTag(r row) (tag, set string) {
	tag = deparse.QuoteIdentifier(r["tag_database"]) + "." + deparse.QuoteIdentifier(r["tag_schema"]) + "." + deparse.QuoteIdentifier(r["tag_name"])
	return tag, "SET TAG " + tag + "=" + sqlLiteral(r["tag_value"])
}

// tagReferences calls read with the rows function answers for each target that
// has any.
func (s *databaseSync) tagReferences(ctx context.Context, function string, targets []target, read func(target, []row)) error {
	return inBatches(targets, func(batch []target) error {
		calls := make([]string, 0, len(batch))
		for i, t := range batch {
			calls = append(calls, fmt.Sprintf("SELECT %d AS N, * FROM TABLE(%s.%s(%s, '%s'))", i, informationSchema(s.databaseName), function, sqlLiteral(t.name), t.domain))
		}
		rows, err := s.rows(ctx, strings.Join(calls, " UNION ALL "))
		if err != nil {
			return err
		}
		answers := map[string][]row{}
		for _, r := range rows {
			answers[r["n"]] = append(answers[r["n"]], r)
		}
		for i, t := range batch {
			if answer := answers[fmt.Sprint(i)]; len(answer) > 0 {
				read(t, answer)
			}
		}
		return nil
	})
}

// setPolicies are the kinds of policies set on tables and columns, with what
// ALTER writes before the policy's name and before the columns it reads.
var setPolicies = []struct{ list, set, columns string }{
	{"MASKING POLICIES", "SET MASKING POLICY", "USING"},
	{"PROJECTION POLICIES", "SET PROJECTION POLICY", ""},
	{"ROW ACCESS POLICIES", "ADD ROW ACCESS POLICY", "ON"},
	{"AGGREGATION POLICIES", "SET AGGREGATION POLICY", "ENTITY KEY"},
	{"JOIN POLICIES", "SET JOIN POLICY", "ALLOWED JOIN KEYS"},
	{"PRIVACY POLICIES", "ADD PRIVACY POLICY", "ENTITY KEY"},
	{"STORAGE LIFECYCLE POLICIES", "ADD STORAGE LIFECYCLE POLICY", "ON"},
}

// readPolicies reads the policies set on the database's tables, views, columns
// and tags. A policy can be another database's, and an account has fewer policies
// than tables, so the sync asks what each policy is set on.
func (s *databaseSync) readPolicies(ctx context.Context) error {
	_, relations := s.relations()
	// A tag can have the name of a table.
	tags := map[tableKey]target{}
	for _, schema := range s.db.Schemas {
		for _, o := range schema.OtherObjects {
			if o.Type == "TAG" {
				tags[tableKey{schema: schema.Name, table: o.Name}] = target{attachments: &o.Attachments}
			}
		}
	}
	for _, kind := range setPolicies {
		policies, err := s.rows(ctx, "SHOW "+kind.list+" IN ACCOUNT")
		if refused(err, unknownKind...) {
			continue
		}
		if err != nil {
			return err
		}
		if err := inBatches(policies, func(batch []row) error {
			calls := make([]string, 0, len(batch))
			for _, r := range batch {
				name := quoteIdent(r["database_name"]) + "." + quoteIdent(r["schema_name"]) + "." + quoteIdent(r["name"])
				calls = append(calls, fmt.Sprintf("SELECT * FROM TABLE(%s.POLICY_REFERENCES(POLICY_NAME => %s))", informationSchema(s.databaseName), sqlLiteral(name)))
			}
			rows, err := s.rows(ctx, strings.Join(calls, " UNION ALL "))
			if err != nil {
				return err
			}
			if kind.list == "MASKING POLICIES" {
				if err := s.bindColumns(ctx, relations, rows); err != nil {
					return err
				}
			}
			for _, r := range rows {
				if err := s.attachPolicy(relations, tags, kind.set, kind.columns, r); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

// bindColumns completes the rows of POLICY_REFERENCES for masking policies with
// the columns each policy reads, which only the statement of the table or view
// is sure to state.
func (s *databaseSync) bindColumns(ctx context.Context, relations map[tableKey]target, rows []row) error {
	statements := map[tableKey]*string{}
	var objects []definedObject
	for _, r := range rows {
		key := tableKey{schema: r["ref_schema_name"], table: r["ref_entity_name"]}
		t, ok := relations[key]
		if !ok || r["ref_database_name"] != s.databaseName || r["ref_column_name"] == "" || statements[key] != nil {
			continue
		}
		statements[key] = new(string)
		// GET_DDL reads a view as a table too.
		objects = append(objects, definedObject{kind: "TABLE", name: t.name, definition: statements[key]})
	}
	if err := s.getDDL(ctx, objects); err != nil {
		return err
	}
	for _, r := range rows {
		statement := statements[tableKey{schema: r["ref_schema_name"], table: r["ref_entity_name"]}]
		if r["ref_column_name"] == "" || statement == nil {
			continue
		}
		if columns := maskingColumns(*statement)[r["ref_column_name"]]; len(columns) > 0 {
			list, err := json.Marshal(columns)
			if err != nil {
				return err
			}
			r["ref_arg_column_names"] = string(list)
		}
	}
	return nil
}

// maskingColumns returns the columns the masking policy of each column reads, by
// the column's name, as the CREATE of a table or view states them. There are
// none in a statement the parser does not read, such as one that hides a policy
// the role may not apply.
func maskingColumns(stmt string) map[string][]string {
	masked := map[string][]string{}
	add := func(column ast.Ident, using []ast.Ident) {
		for _, name := range using {
			masked[column.Normalize()] = append(masked[column.Normalize()], name.Normalize())
		}
	}
	file, err := parser.Parse(stmt)
	if err != nil || len(file.Stmts) != 1 {
		return nil
	}
	var columns []*ast.ViewColumn
	switch stmt := file.Stmts[0].(type) {
	case *ast.CreateTableStmt:
		for _, column := range stmt.Columns {
			add(column.Name, column.MaskingUsing)
		}
	case *ast.CreateViewStmt:
		columns = slices.Concat(stmt.Columns, stmt.ViewCols)
	case *ast.CreateMaterializedViewStmt:
		columns = slices.Concat(stmt.Columns, stmt.ViewCols)
	default:
	}
	for _, column := range columns {
		add(column.Name, column.MaskingUsing)
	}
	return masked
}

// attachPolicy attaches the policy a row of POLICY_REFERENCES states to the
// relation or the tag it is set on, unless the object's own statement sets it.
func (s *databaseSync) attachPolicy(relations, tags map[tableKey]target, set, columns string, r row) error {
	named := relations
	if r["ref_entity_domain"] == "TAG" {
		named = tags
	}
	t, ok := named[tableKey{schema: r["ref_schema_name"], table: r["ref_entity_name"]}]
	if !ok || r["ref_database_name"] != s.databaseName || strings.Contains(t.stated, "."+deparse.QuoteIdentifier(r["policy_name"])) {
		return nil
	}
	set, err := setPolicy(set, columns, r)
	if err != nil {
		return err
	}
	if r["ref_column_name"] != "" {
		t.attachToColumn(r["ref_column_name"], set)
	} else {
		attach(t.attachments, set)
	}
	return nil
}

// setPolicy writes the clause that sets the policy a row of POLICY_REFERENCES
// states.
//
// https://docs.snowflake.com/en/sql-reference/functions/policy_references
func setPolicy(set, clause string, r row) (string, error) {
	set += " " + deparse.QuoteIdentifier(r["policy_db"]) + "." + deparse.QuoteIdentifier(r["policy_schema"]) + "." + deparse.QuoteIdentifier(r["policy_name"])
	columns, err := jsonList(r["ref_arg_column_names"])
	if err != nil {
		return "", fmt.Errorf("columns of policy %s: %w", r["policy_name"], err)
	}
	if len(columns) == 0 || clause == "" {
		return set, nil
	}
	if r["ref_column_name"] != "" && columns[0] != r["ref_column_name"] {
		// The column the policy masks is its first argument.
		columns = append([]string{r["ref_column_name"]}, columns...)
	}
	for i, column := range columns {
		columns[i] = deparse.QuoteIdentifier(column)
	}
	return set + " " + clause + " (" + strings.Join(columns, ", ") + ")", nil
}
