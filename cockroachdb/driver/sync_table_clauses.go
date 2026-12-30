package driver

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/lexbase"
	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// listUniqueConstraintQuery reads the unique constraints no index backs, whose
// conindid is 0, and the comments on the primary keys and unique constraints
// an index backs.
var listUniqueConstraintQuery = `
SELECT nsp.nspname, rel.relname, con.conname, con.conindid = 0 AS without_index, pg_get_constraintdef(con.oid), con.convalidated, obj_description(con.oid, 'pg_constraint')
FROM pg_catalog.pg_constraint con
JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
JOIN pg_catalog.pg_namespace nsp ON nsp.oid = con.connamespace` + fmt.Sprintf(`
WHERE con.contype IN ('p', 'u') AND rel.relkind = 'r'
	AND (con.conindid = 0 OR obj_description(con.oid, 'pg_constraint') IS NOT NULL)
	AND nsp.nspname NOT IN (%s)
ORDER BY nsp.nspname, rel.relname, con.conname;`, crrawanalysis.SystemSchemaWhereClause)

// listUniqueConstraintColumnQuery reads the columns of the tables' unique
// constraints. pg_constraint.conkey is NULL for one no index backs, and the
// definitions the server writes name its columns unquoted: (a b) for "a b".
var listUniqueConstraintColumnQuery = fmt.Sprintf(`
SELECT table_schema, table_name, constraint_name, column_name
FROM information_schema.key_column_usage
WHERE table_schema NOT IN (%s)
ORDER BY table_schema, table_name, constraint_name, ordinal_position;`, crrawanalysis.SystemSchemaWhereClause)

// getUniqueConstraints sets the comment of the constraint each index backs, and
// returns each table's unique constraints that no index backs.
func getUniqueConstraints(txn *sql.Tx, indexMap map[tableKey][]*metadatapb.IndexMetadata) (map[tableKey][]*metadatapb.UniqueConstraintMetadata, error) {
	rows, err := txn.Query(listUniqueConstraintQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	uniques := make(map[tableKey][]*metadatapb.UniqueConstraintMetadata)
	definitions := make(map[*metadatapb.UniqueConstraintMetadata]string)
	for rows.Next() {
		var key tableKey
		var name, definition string
		var withoutIndex, validated bool
		var comment sql.NullString
		if err := rows.Scan(&key.Schema, &key.Table, &name, &withoutIndex, &definition, &validated, &comment); err != nil {
			return nil, err
		}
		if !withoutIndex {
			for _, index := range indexMap[key] {
				if index.Name == name {
					index.ConstraintComment = comment.String
				}
			}
			continue
		}
		unique := &metadatapb.UniqueConstraintMetadata{Name: name, NotValidated: !validated, Comment: comment.String}
		uniques[key] = append(uniques[key], unique)
		definitions[unique] = definition
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(uniques) == 0 {
		return uniques, nil
	}

	columnRows, err := txn.Query(listUniqueConstraintColumnQuery)
	if err != nil {
		return nil, err
	}
	defer columnRows.Close()
	for columnRows.Next() {
		var key tableKey
		var name, column string
		if err := columnRows.Scan(&key.Schema, &key.Table, &name, &column); err != nil {
			return nil, err
		}
		for _, unique := range uniques[key] {
			if unique.Name == name {
				unique.Columns = append(unique.Columns, column)
			}
		}
	}
	if err := columnRows.Err(); err != nil {
		return nil, err
	}
	for key, constraints := range uniques {
		for _, unique := range constraints {
			rest, ok := strings.CutPrefix(definitions[unique], uniqueWithoutIndex(unique.Columns))
			if !ok || len(unique.Columns) == 0 {
				return nil, fmt.Errorf("table %s.%s: unique constraint %q is stated as %q", key.Schema, key.Table, unique.Name, definitions[unique])
			}
			rest = strings.TrimSuffix(rest, " NOT VALID")
			if predicate, ok := strings.CutPrefix(rest, " WHERE "); ok {
				unique.Predicate = strings.TrimSuffix(strings.TrimPrefix(predicate, "("), ")")
			}
		}
	}
	return uniques, nil
}

// uniqueWithoutIndex is the clause the server writes for a unique constraint
// no index backs, its columns unquoted.
func uniqueWithoutIndex(columns []string) string {
	return "UNIQUE WITHOUT INDEX (" + strings.Join(columns, ", ") + ")"
}

// quoteUniqueColumns quotes the columns of the unique constraints no index
// backs in a SHOW CREATE TABLE answer, which does not parse without.
func quoteUniqueColumns(statement string, uniques []*metadatapb.UniqueConstraintMetadata) string {
	for _, unique := range uniques {
		quoted := make([]string, len(unique.Columns))
		for i, column := range unique.Columns {
			quoted[i] = tree.NameString(column)
		}
		constraint := ",\n\tCONSTRAINT " + tree.NameString(unique.Name) + " "
		stated, fixed := constraint+uniqueWithoutIndex(unique.Columns), constraint+uniqueWithoutIndex(quoted)
		if i := strings.Index(statement, stated); i >= 0 && stated != fixed && unquoted(statement, i) {
			statement = statement[:i] + fixed + statement[i+len(stated):]
		}
	}
	return statement
}

// listPolicyQuery reads the row-level security policies. 24.1 has the view and
// no policies.
var listPolicyQuery = fmt.Sprintf(`
SELECT schemaname, tablename, policyname, permissive = 'restrictive', array_to_json(roles)::STRING, cmd, qual, with_check
FROM pg_catalog.pg_policies
WHERE schemaname NOT IN (%s)
ORDER BY schemaname, tablename, policyname;`, crrawanalysis.SystemSchemaWhereClause)

func getPolicies(txn *sql.Tx) (map[tableKey][]*metadatapb.PolicyMetadata, error) {
	rows, err := txn.Query(listPolicyQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	policies := make(map[tableKey][]*metadatapb.PolicyMetadata)
	for rows.Next() {
		var key tableKey
		var roles string
		var using, check sql.NullString
		policy := &metadatapb.PolicyMetadata{}
		if err := rows.Scan(&key.Schema, &key.Table, &policy.Name, &policy.Restrictive, &roles, &policy.Command, &using, &check); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(roles), &policy.Roles); err != nil {
			return nil, fmt.Errorf("policy %q on %s.%s: %w", policy.Name, key.Schema, key.Table, err)
		}
		policy.UsingExpression, policy.CheckExpression = using.String, check.String
		policies[key] = append(policies[key], policy)
	}
	return policies, rows.Err()
}

// listTriggerTableQuery reads the tables, and whether the login may read their
// triggers: SHOW TRIGGERS fails on a table it has no privilege on.
var listTriggerTableQuery = fmt.Sprintf(`
SELECT n.nspname, c.relname, has_table_privilege(c.oid, 'SELECT, INSERT, UPDATE, DELETE')
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind = 'r' AND n.nspname NOT IN (%s)
ORDER BY n.nspname, c.relname;`, crrawanalysis.SystemSchemaWhereClause)

// showBatch is how many SHOW statements one query unites.
const showBatch = 50

// getTriggers reads each table's triggers. No catalog table lists them
// (pg_trigger and information_schema.triggers are empty), only SHOW TRIGGERS,
// one table at a time, and SHOW CREATE TRIGGER, for all but the names that need
// quotes. Those are read from crdb_internal, unless blocked.
func getTriggers(txn *sql.Tx, blocked bool) (map[tableKey][]*metadatapb.TriggerMetadata, error) {
	rows, err := txn.Query(listTriggerTableQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tables []tableKey
	unreadable := 0
	for rows.Next() {
		var key tableKey
		var readable bool
		if err := rows.Scan(&key.Schema, &key.Table, &readable); err != nil {
			return nil, err
		}
		if !readable {
			unreadable++
			continue
		}
		tables = append(tables, key)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if unreadable > 0 {
		slog.Warn("cannot read the triggers of tables the login has no privilege on", slog.Int("tables", unreadable))
	}

	type trigger struct {
		table tableKey
		name  string
	}
	var triggers []trigger
	quoted := 0
	shows := make([]string, len(tables))
	for i, table := range tables {
		shows[i] = "SELECT trigger_name FROM [SHOW TRIGGERS FROM " + qualifiedName(table) + "]"
	}
	if err := showAll(txn, shows, func(i int, name string) {
		// SHOW TRIGGERS quotes a name that needs it.
		if tree.NameString(name) != name {
			quoted++
			return
		}
		triggers = append(triggers, trigger{tables[i], name})
	}); err != nil {
		return nil, err
	}

	triggerMap := make(map[tableKey][]*metadatapb.TriggerMetadata)
	shows = make([]string, len(triggers))
	for i, t := range triggers {
		shows[i] = "SELECT create_statement FROM [SHOW CREATE TRIGGER " + t.name + " ON " + qualifiedName(t.table) + "]"
	}
	if err := showAll(txn, shows, func(i int, statement string) {
		key := triggers[i].table
		triggerMap[key] = append(triggerMap[key], triggerMetadata(triggers[i].name, statement))
	}); err != nil {
		return nil, err
	}
	if quoted > 0 {
		read := 0
		if !blocked {
			if read, err = getQuotedTriggers(txn, triggerMap); err != nil {
				return nil, err
			}
		}
		if read < quoted {
			slog.Warn("cannot read triggers whose names need quotes", slog.Int("triggers", quoted-read))
		}
	}
	return triggerMap, nil
}

// listQuotedTriggerQuery reads the triggers from the tables' descriptors, with
// the function each executes, whose OID is its descriptor's id plus 100000. The
// table is empty to a login that is no admin.
var listQuotedTriggerQuery = fmt.Sprintf(`
SELECT n.nspname, c.relname, t.trigger::STRING, fn.nspname, f.proname
FROM (
	SELECT id, jsonb_array_elements(descriptor->'table'->'triggers') AS trigger
	FROM crdb_internal.kv_catalog_descriptor
	WHERE descriptor->'table'->'triggers' IS NOT NULL
) t
JOIN pg_catalog.pg_class c ON c.oid::INT8 = t.id
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
JOIN pg_catalog.pg_proc f ON f.oid::INT8 = (t.trigger->>'funcId')::INT8 + 100000
JOIN pg_catalog.pg_namespace fn ON fn.oid = f.pronamespace
WHERE n.nspname NOT IN (%s)
ORDER BY n.nspname, c.relname, (t.trigger->>'id')::INT8;`, crrawanalysis.SystemSchemaWhereClause)

// triggerDescriptor is a trigger as its table's descriptor holds it.
type triggerDescriptor struct {
	Name       string `json:"name"`
	ActionTime string `json:"actionTime"`
	Events     []struct {
		Type string `json:"type"`
		// Columns are the ids of an UPDATE OF, which 25.2 does not support.
		Columns []int64 `json:"columnIds"`
	} `json:"events"`
	ForEachRow bool     `json:"forEachRow"`
	When       string   `json:"whenExpr"`
	Args       []string `json:"funcArgs"`
	// Old and New name the transition tables, which 25.2 does not support.
	Old string `json:"oldTransitionAlias"`
	New string `json:"newTransitionAlias"`
}

// typeByID matches a type a descriptor's expression names by its id.
var typeByID = regexp.MustCompile(`@\d{6}`)

// getQuotedTriggers adds to triggers those whose names need quotes, which SHOW
// CREATE TRIGGER does not find: v25.2.3 looks for the quoted name. It returns
// how many it read, leaving out one its table's descriptor does not state in
// SQL.
func getQuotedTriggers(txn *sql.Tx, triggers map[tableKey][]*metadatapb.TriggerMetadata) (int, error) {
	rows, err := txn.Query(listQuotedTriggerQuery)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	read := 0
	for rows.Next() {
		var key, function tableKey
		var text string
		if err := rows.Scan(&key.Schema, &key.Table, &text, &function.Schema, &function.Table); err != nil {
			return 0, err
		}
		var trigger triggerDescriptor
		if err := json.Unmarshal([]byte(text), &trigger); err != nil {
			return 0, fmt.Errorf("trigger on %s.%s: %w", key.Schema, key.Table, err)
		}
		if tree.NameString(trigger.Name) == trigger.Name {
			continue
		}
		stated := trigger.Old == "" && trigger.New == "" && !typeByID.MatchString(quotedString.ReplaceAllString(trigger.When, ""))
		events := make([]string, len(trigger.Events))
		for i, event := range trigger.Events {
			events[i] = event.Type
			stated = stated && len(event.Columns) == 0
		}
		if !stated {
			continue
		}
		var statement strings.Builder
		fmt.Fprintf(&statement, "CREATE TRIGGER %s %s %s ON %s FOR EACH ", tree.NameString(trigger.Name), strings.ReplaceAll(trigger.ActionTime, "_", " "), strings.Join(events, " OR "), qualifiedName(key))
		if trigger.ForEachRow {
			statement.WriteString("ROW")
		} else {
			statement.WriteString("STATEMENT")
		}
		if trigger.When != "" {
			fmt.Fprintf(&statement, " WHEN %s", trigger.When)
		}
		args := make([]string, len(trigger.Args))
		for i, arg := range trigger.Args {
			args[i] = lexbase.EscapeSQLString(arg)
		}
		fmt.Fprintf(&statement, " EXECUTE FUNCTION %s(%s)", qualifiedName(function), strings.Join(args, ", "))
		triggers[key] = append(triggers[key], triggerMetadata(trigger.Name, statement.String()))
		read++
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, list := range triggers {
		slices.SortFunc(list, func(a, b *metadatapb.TriggerMetadata) int { return strings.Compare(a.Name, b.Name) })
	}
	return read, nil
}

// quotedString matches a string constant.
var quotedString = regexp.MustCompile(`'(?:[^'\\]|''|\\.)*'`)

// triggerMetadata states a trigger by its CREATE statement. A server newer than
// the parser may state one it does not read, which keeps its text.
func triggerMetadata(name, statement string) *metadatapb.TriggerMetadata {
	trigger := &metadatapb.TriggerMetadata{Name: name, Body: statement}
	stmt, err := crparser.ParseOne(statement)
	if err != nil {
		return trigger
	}
	create, ok := stmt.AST.(*tree.CreateTrigger)
	if !ok {
		return trigger
	}
	trigger.Name = string(create.Name)
	trigger.Timing = tree.AsString(&create.ActionTime)
	events := make([]string, len(create.Events))
	for i, event := range create.Events {
		events[i] = tree.AsString(event)
	}
	trigger.Event = strings.Join(events, " OR ")
	return trigger
}

// showAll runs queries of one string column each, united by the batch, and
// calls row with each answer's query and value, in order.
func showAll(txn *sql.Tx, queries []string, row func(i int, value string)) error {
	for start := 0; start < len(queries); start += showBatch {
		batch := queries[start:min(start+showBatch, len(queries))]
		numbered := make([]string, len(batch))
		for i, query := range batch {
			numbered[i] = strings.Replace(query, "SELECT ", fmt.Sprintf("SELECT %d, ", start+i), 1)
		}
		if err := func() error {
			rows, err := txn.Query("SELECT * FROM (" + strings.Join(numbered, " UNION ALL ") + ") AS shown (i, value) ORDER BY i, value;")
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var i int
				var value string
				if err := rows.Scan(&i, &value); err != nil {
					return err
				}
				row(i, value)
			}
			return rows.Err()
		}(); err != nil {
			return err
		}
	}
	return nil
}

func qualifiedName(table tableKey) string {
	return tree.NameString(table.Schema) + "." + tree.NameString(table.Table)
}
