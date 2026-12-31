package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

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
	alters       *[]string
}

// attach adds what an ALTER sets on an object.
func attach(alters *[]string, set string) {
	if !slices.Contains(*alters, set) {
		*alters = append(*alters, set)
		slices.Sort(*alters)
	}
}

// attachToColumn is attach for a column of the target.
func (s *databaseSync) attachToColumn(t target, name, set string) {
	for _, column := range t.columns {
		if column.Name == name {
			alters := s.columnAlters[column]
			attach(&alters, set)
			s.columnAlters[column] = alters
		}
	}
}

// alterColumns adds what is set on the columns of each table and view to what is
// set on it.
func (s *databaseSync) alterColumns() {
	relations, _ := s.relations()
	for _, t := range relations {
		for _, column := range t.columns {
			for _, set := range s.columnAlters[column] {
				*t.alters = append(*t.alters, "modify column "+deparse.QuoteIdentifier(column.Name)+" "+set)
			}
		}
	}
}

// relations are the database's tables and views, by name.
func (s *databaseSync) relations() ([]target, map[tableKey]target) {
	var targets []target
	named := map[tableKey]target{}
	for _, schema := range s.db.Schemas {
		add := func(name string, columns []*metadatapb.ColumnMetadata, alters *[]string) {
			t := target{domain: "table", name: s.qualified(schema.Name, name), columns: columns, alters: alters}
			targets = append(targets, t)
			named[tableKey{schema: schema.Name, table: name}] = t
		}
		for _, o := range schema.Tables {
			add(o.Name, o.Columns, &o.Alters)
		}
		for _, o := range schema.ExternalTables {
			add(o.Name, o.Columns, &o.Alters)
		}
		for _, o := range schema.Views {
			add(o.Name, o.Columns, &o.Alters)
		}
		for _, o := range schema.MaterializedViews {
			add(o.Name, o.Columns, &o.Alters)
		}
	}
	return targets, named
}

// readTags reads the tags set on the database and what it holds. Snowflake
// states them for one object at a time, a few in a second, so a sync does not ask
// in an account that has no tag but Snowflake's own, and reads ACCOUNT_USAGE,
// which can be two hours behind, for the tables past the ones it can ask about.
func (s *databaseSync) readTags(ctx context.Context) error {
	tags, err := s.rows(ctx, "SHOW TAGS IN ACCOUNT")
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(tags, func(r row) bool { return r["database_name"] != "SNOWFLAKE" }) {
		return nil
	}
	targets := []target{{domain: "database", name: s.qualified(), alters: &s.db.Alters}}
	for _, schema := range s.db.Schemas {
		add := func(domain, name, arguments string, alters *[]string) {
			targets = append(targets, target{domain: domain, name: s.qualified(schema.Name, name) + arguments, alters: alters})
		}
		targets = append(targets, target{domain: "schema", name: s.qualified(schema.Name), alters: &schema.Alters})
		for _, o := range schema.Functions {
			add("function", o.Name, strings.TrimPrefix(o.Signature, o.Name), &o.Alters)
		}
		for _, o := range schema.Procedures {
			add("procedure", o.Name, strings.TrimPrefix(o.Signature, o.Name), &o.Alters)
		}
		for _, o := range schema.Streams {
			add("stream", o.Name, "", &o.Alters)
		}
		for _, o := range schema.OtherObjects {
			if slices.Contains([]string{"STAGE", "PIPE", "ALERT", "TYPE"}, o.Type) {
				add(strings.ToLower(o.Type), o.Name, "", &o.Alters)
			}
		}
	}
	// One call states the tags of a table and of each of its columns.
	relations, named := s.relations()
	if len(relations) > maxAsked {
		asked := map[string]bool{}
		for _, t := range relations[:maxAsked] {
			asked[t.name] = true
		}
		maps.DeleteFunc(named, func(_ tableKey, t target) bool { return asked[t.name] })
		if err := s.readTagUsage(ctx, named); err != nil {
			return err
		}
	}
	err = s.tagReferences(ctx, "TAG_REFERENCES_ALL_COLUMNS", relations, func(t target, rows []row) {
		tagged := map[string]int{}
		for _, r := range rows {
			tag, set := setTag(r)
			switch r["level"] {
			case "COLUMN":
				tagged[tag]++
				s.attachToColumn(t, r["column_name"], set)
			case "TABLE":
				attach(t.alters, set)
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
				attach(t.alters, set)
			}
		}
	})
}

// readTagUsage reads the tags set on tables, views and their columns from
// ACCOUNT_USAGE, where the role may read it. Snowflake documents the tags of
// columns there too, but a live account still listed none of them three hours after
// they were set.
//
// https://docs.snowflake.com/en/sql-reference/account-usage/tag_references
func (s *databaseSync) readTagUsage(ctx context.Context, relations map[tableKey]target) error {
	err := s.eachRows(ctx, fmt.Sprintf(`SELECT TAG_DATABASE, TAG_SCHEMA, TAG_NAME, TAG_VALUE, OBJECT_SCHEMA, OBJECT_NAME, COLUMN_NAME FROM SNOWFLAKE.ACCOUNT_USAGE.TAG_REFERENCES WHERE OBJECT_DATABASE = %s AND OBJECT_DELETED IS NULL AND DOMAIN IN ('TABLE', 'VIEW', 'COLUMN')`,
		sqlLiteral(s.databaseName)), func(rows []row, _ bool) error {
		for _, r := range rows {
			t, ok := relations[tableKey{schema: r["object_schema"], table: r["object_name"]}]
			if !ok {
				continue
			}
			if _, set := setTag(r); r["column_name"] != "" {
				s.attachToColumn(t, r["column_name"], set)
			} else {
				attach(t.alters, set)
			}
		}
		return nil
	})
	if refused(err, notVisible...) {
		return nil
	}
	return err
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
	var reading sync.Mutex
	return inBatches(ctx, atMost(ctx, "tags", targets), func(ctx context.Context, batch []target) error {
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
		reading.Lock()
		defer reading.Unlock()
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
				tags[tableKey{schema: schema.Name, table: o.Name}] = target{alters: &o.Alters}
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
		var attaching sync.Mutex
		if err := inBatches(ctx, policies, func(ctx context.Context, batch []row) error {
			calls := make([]string, 0, len(batch))
			for _, r := range batch {
				name := quoteIdent(r["database_name"]) + "." + quoteIdent(r["schema_name"]) + "." + quoteIdent(r["name"])
				calls = append(calls, fmt.Sprintf("SELECT * FROM TABLE(%s.POLICY_REFERENCES(POLICY_NAME => %s))", informationSchema(s.databaseName), sqlLiteral(name)))
			}
			rows, err := s.rows(ctx, strings.Join(calls, " UNION ALL "))
			if err != nil {
				return err
			}
			attaching.Lock()
			defer attaching.Unlock()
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
	read := map[tableKey]bool{}
	var keys []tableKey
	var objects []definedObject
	for _, r := range rows {
		key := tableKey{schema: r["ref_schema_name"], table: r["ref_entity_name"]}
		t, ok := relations[key]
		if !ok || r["ref_database_name"] != s.databaseName || r["ref_column_name"] == "" || read[key] {
			continue
		}
		read[key], keys = true, append(keys, key)
		// GET_DDL reads a view as a table too.
		objects = append(objects, definedObject{kind: "TABLE", name: t.name, definition: new(string)})
	}
	if err := s.getDDL(ctx, objects); err != nil {
		return err
	}
	masked := map[tableKey]map[string][]string{}
	for i, key := range keys {
		masked[key] = maskingColumns(*objects[i].definition)
	}
	for _, r := range rows {
		if columns := masked[tableKey{schema: r["ref_schema_name"], table: r["ref_entity_name"]}][r["ref_column_name"]]; len(columns) > 0 {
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
	case *ast.CreateDynamicTableStmt:
		for _, column := range stmt.Columns {
			add(column.Name, column.MaskingUsing)
		}
	case *ast.CreateViewStmt:
		columns = stmt.Columns
	case *ast.CreateMaterializedViewStmt:
		columns = stmt.Columns
	default:
	}
	for _, column := range columns {
		add(column.Name, column.MaskingUsing)
	}
	return masked
}

// attachPolicy attaches the policy a row of POLICY_REFERENCES states to the
// relation or the tag it is set on.
func (s *databaseSync) attachPolicy(relations, tags map[tableKey]target, set, columns string, r row) error {
	named := relations
	if r["ref_entity_domain"] == "TAG" {
		named = tags
	}
	t, ok := named[tableKey{schema: r["ref_schema_name"], table: r["ref_entity_name"]}]
	if !ok || r["ref_database_name"] != s.databaseName {
		return nil
	}
	set, err := setPolicy(set, columns, r)
	if err != nil {
		return err
	}
	if r["ref_column_name"] != "" {
		s.attachToColumn(t, r["ref_column_name"], set)
	} else {
		attach(t.alters, set)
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
