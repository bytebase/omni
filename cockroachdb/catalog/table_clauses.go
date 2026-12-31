package catalog

import (
	"fmt"
	"slices"
	"strings"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/lexbase"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	metadatapb "github.com/bytebase/omni/metadata"
)

// The settings a session needs before CockroachDB creates what they name.
const (
	uniqueWithoutIndexSetting   = "SET experimental_enable_unique_without_index_constraints = true"
	implicitPartitioningSetting = "SET experimental_enable_implicit_column_partitioning = true"
)

// sessionSettings returns the settings schemas' tables and materialized views
// need to be created.
func sessionSettings(schemas []*metadatapb.SchemaMetadata) []string {
	unique, partitioned := false, false
	for _, schema := range schemas {
		if schema.SkipDump {
			continue
		}
		for _, table := range schema.Tables {
			if table.SkipDump {
				continue
			}
			unique = unique || len(table.UniqueConstraints) > 0
			partitioned = partitioned || table.PartitionAllBy != "" || slices.ContainsFunc(table.Indexes, implicitlyPartitioned)
		}
		for _, view := range schema.MaterializedViews {
			partitioned = partitioned || !view.SkipDump && slices.ContainsFunc(view.Indexes, implicitlyPartitioned)
		}
	}
	var settings []string
	if unique {
		settings = append(settings, uniqueWithoutIndexSetting)
	}
	if partitioned {
		settings = append(settings, implicitPartitioningSetting)
	}
	return settings
}

func writeSessionSettings(buf *strings.Builder, schemas []*metadatapb.SchemaMetadata) {
	for _, setting := range sessionSettings(schemas) {
		buf.WriteString(setting + ";\n\n")
	}
}

// implicitlyPartitioned reports whether an index is partitioned by columns that
// do not begin its key, which CockroachDB then adds to it.
func implicitlyPartitioned(index *metadataIndex) bool {
	parsed, ok := parseIndex(index.Definition)
	if !ok || !parsed.PartitionByIndex.ContainsPartitions() {
		return false
	}
	fields := parsed.PartitionByIndex.Fields
	if len(fields) > len(parsed.Columns) {
		return true
	}
	for i, field := range fields {
		if parsed.Columns[i].Column != field {
			return true
		}
	}
	return false
}

// tablePartitions renders a table's partitions: its PARTITION ALL BY, or those
// of its primary key, the hidden rowid's included.
func tablePartitions(table *metadatapb.TableMetadata) string {
	if table.PartitionAllBy != "" {
		return " " + table.PartitionAllBy
	}
	for _, index := range table.Indexes {
		if index.Primary {
			return partitionClause(index)
		}
	}
	return ""
}

// defaultLocality is the locality of a table of a multi-region database that
// states none.
const defaultLocality = "REGIONAL BY TABLE IN PRIMARY REGION"

// regionColumn is the hidden column CockroachDB gives a table REGIONAL BY ROW
// that has none of the name.
const regionColumn = "crdb_region"

func writeLocality(buf *strings.Builder, table *metadatapb.TableMetadata) {
	if table.Locality != "" {
		buf.WriteString(" LOCALITY " + table.Locality)
	}
}

// localityText is a locality as TableMetadata holds it.
func localityText(locality *tree.Locality) string {
	if locality == nil {
		return ""
	}
	text := strings.TrimPrefix(tree.AsString(locality), "LOCALITY ")
	if text == defaultLocality {
		return ""
	}
	return text
}

// rowRegionColumn returns the column that holds each row's region in a locality
// REGIONAL BY ROW, or "" in any other.
func rowRegionColumn(locality string) string {
	stmt, err := parseOne("CREATE TABLE t () LOCALITY " + locality)
	if err != nil {
		return ""
	}
	create, ok := stmt.(*tree.CreateTable)
	if !ok || create.Locality == nil || create.Locality.LocalityLevel != tree.LocalityLevelRow {
		return ""
	}
	if create.Locality.RegionalByRowColumn == "" {
		return regionColumn
	}
	return string(create.Locality.RegionalByRowColumn)
}

// uniqueClause renders a unique constraint no index backs as the constraint
// CREATE TABLE declares.
func uniqueClause(unique *metadatapb.UniqueConstraintMetadata) string {
	clause := fmt.Sprintf("CONSTRAINT %s UNIQUE WITHOUT INDEX (%s)", quoteIdent(unique.Name), quoteList(unique.Columns))
	if unique.Predicate != "" {
		clause += " WHERE " + unique.Predicate
	}
	return clause
}

// addUniqueClause is uniqueClause as ALTER TABLE adds it.
func addUniqueClause(unique *metadatapb.UniqueConstraintMetadata) string {
	if unique.NotValidated {
		return uniqueClause(unique) + " NOT VALID"
	}
	return uniqueClause(unique)
}

// uniqueKey is a unique constraint for comparison, without whether it is
// validated, which SDL does not declare.
func uniqueKey(unique *metadatapb.UniqueConstraintMetadata, columns map[string]string) string {
	return quoteList(unique.Columns) + objectIDSeparator + exprKey(unique.Predicate, columns)
}

func findUnique(table *metadatapb.TableMetadata, name string) *metadatapb.UniqueConstraintMetadata {
	for _, unique := range table.GetUniqueConstraints() {
		if unique.Name == name {
			return unique
		}
	}
	return nil
}

// hiddenKey returns the hidden rowid column of a table created without a
// primary key, and the key on it, where the table's metadata holds them.
func hiddenKey(table *metadatapb.TableMetadata) (*metadatapb.ColumnMetadata, *metadataIndex) {
	for _, index := range table.Indexes {
		if !index.Primary || len(index.Expressions) != 1 {
			continue
		}
		if column := findColumn(table, index.Expressions[0]); column != nil && isImplicitRowID(column) {
			return column, index
		}
	}
	return nil, nil
}

// securityModes returns the ROW LEVEL SECURITY clauses that take a table from
// one state to another: those that lift it, and those that set it.
func securityModes(oldEnabled, oldForced, enabled, forced bool) (lift, set []string) {
	if oldEnabled && !enabled {
		lift = append(lift, "DISABLE ROW LEVEL SECURITY")
	}
	if oldForced && !forced {
		lift = append(lift, "NO FORCE ROW LEVEL SECURITY")
	}
	if enabled && !oldEnabled {
		set = append(set, "ENABLE ROW LEVEL SECURITY")
	}
	if forced && !oldForced {
		set = append(set, "FORCE ROW LEVEL SECURITY")
	}
	return lift, set
}

// policyStatement renders a row-level security policy.
func policyStatement(schema, table string, policy *metadatapb.PolicyMetadata) string {
	var buf strings.Builder
	fmt.Fprintf(&buf, "CREATE POLICY %s ON %s.%s", quoteIdent(policy.Name), quoteIdent(schema), quoteIdent(table))
	if policy.Restrictive {
		buf.WriteString(" AS RESTRICTIVE")
	}
	if policy.Command != "" {
		buf.WriteString(" FOR " + policy.Command)
	}
	if len(policy.Roles) > 0 {
		roles := make([]string, len(policy.Roles))
		for i, role := range policy.Roles {
			roles[i] = tree.NameString(role)
		}
		buf.WriteString(" TO " + strings.Join(roles, ", "))
	}
	if policy.UsingExpression != "" {
		fmt.Fprintf(&buf, " USING (%s)", policy.UsingExpression)
	}
	if policy.CheckExpression != "" {
		fmt.Fprintf(&buf, " WITH CHECK (%s)", policy.CheckExpression)
	}
	return buf.String()
}

// policyKey is a policy for comparison: a policy FOR no command is FOR ALL,
// and one TO no role is TO public.
func policyKey(policy *metadatapb.PolicyMetadata, columns map[string]string) string {
	command, roles := policy.Command, slices.Clone(policy.Roles)
	if command == "" {
		command = "ALL"
	}
	if len(roles) == 0 {
		roles = []string{"public"}
	}
	slices.Sort(roles)
	return strings.Join([]string{fmt.Sprint(policy.Restrictive), command, strings.Join(roles, ","), exprKey(policy.UsingExpression, columns), exprKey(policy.CheckExpression, columns)}, objectIDSeparator)
}

func findPolicy(table *metadatapb.TableMetadata, name string) *metadatapb.PolicyMetadata {
	for _, policy := range table.GetPolicies() {
		if policy.Name == name {
			return policy
		}
	}
	return nil
}

// TriggerParts returns the parts a CREATE TRIGGER states.
func TriggerParts(n *tree.CreateTrigger) *metadatapb.TriggerMetadata {
	trigger := &metadatapb.TriggerMetadata{Name: string(n.Name), Timing: tree.AsString(&n.ActionTime), Level: "STATEMENT"}
	if n.ForEach == tree.TriggerForEachRow {
		trigger.Level = "ROW"
	}
	events := make([]string, len(n.Events))
	for i, event := range n.Events {
		events[i] = tree.AsString(event)
	}
	trigger.Event = strings.Join(events, " OR ")
	transitions := make([]string, len(n.Transitions))
	for i, transition := range n.Transitions {
		transitions[i] = tree.AsString(transition)
	}
	trigger.Referencing = strings.Join(transitions, " ")
	if n.When != nil {
		trigger.Condition = tree.AsString(tree.StripParens(n.When))
	}
	function := *n.FuncName
	if function.NumParts == 3 {
		function.NumParts = 2
		function.Parts[2] = ""
	}
	args := make([]string, len(n.FuncArgs))
	for i, arg := range n.FuncArgs {
		args[i] = lexbase.EscapeSQLString(arg)
	}
	trigger.Body = fmt.Sprintf("EXECUTE FUNCTION %s(%s)", tree.AsString(&function), strings.Join(args, ", "))
	return trigger
}

// parseTrigger returns the CREATE statement of a trigger, on a table t. An older
// sync stored the statement as the body, with the name of the database on the
// table and the function.
func parseTrigger(trigger *metadatapb.TriggerMetadata) (*tree.CreateTrigger, bool) {
	text := trigger.Body
	if trigger.Level != "" {
		text = fmt.Sprintf("CREATE TRIGGER %s %s %s ON t", quoteIdent(trigger.Name), trigger.Timing, trigger.Event)
		if trigger.Referencing != "" {
			text += " REFERENCING " + trigger.Referencing
		}
		text += " FOR EACH " + trigger.Level
		if trigger.Condition != "" {
			text += " WHEN (" + trigger.Condition + ")"
		}
		text += " " + trigger.Body
	}
	stmt, err := parseOne(text)
	if err != nil {
		return nil, false
	}
	create, ok := stmt.(*tree.CreateTrigger)
	if !ok {
		return nil, false
	}
	if create.FuncName.NumParts == 3 {
		create.FuncName.NumParts = 2
		create.FuncName.Parts[2] = ""
	}
	return create, true
}

// triggerStatement renders a trigger on schema.table. One that does not parse,
// of a server newer than the parser, is rendered as stored.
func triggerStatement(schema, table string, trigger *metadatapb.TriggerMetadata) string {
	parsed, ok := parseTrigger(trigger)
	if !ok {
		return statement(trigger.Body)
	}
	parsed.Name = tree.Name(trigger.Name)
	name, err := tree.NewUnresolvedObjectName(2, [3]string{table, schema}, tree.NoAnnotation)
	if err != nil {
		return statement(trigger.Body)
	}
	parsed.TableName = name
	return tree.AsString(parsed)
}

// triggerKey is a trigger's statement for comparison.
func triggerKey(trigger *metadatapb.TriggerMetadata) string {
	parsed, ok := parseTrigger(trigger)
	if !ok {
		return trigger.Body
	}
	parsed.Replace = false
	parsed.TableName = &tree.UnresolvedObjectName{NumParts: 1}
	if parsed.FuncName.NumParts == 1 {
		parsed.FuncName.NumParts = 2
		parsed.FuncName.Parts[1] = "public"
	}
	if parsed.When != nil {
		parsed.When, _ = tree.WalkExpr(literalCastStripper{}, parsed.When)
	}
	return groupedKey(parsed)
}

// triggerFunction returns the schema and name of the function a trigger
// executes.
func triggerFunction(trigger *metadatapb.TriggerMetadata) (string, string, bool) {
	parsed, ok := parseTrigger(trigger)
	if !ok {
		return "", "", false
	}
	if parsed.FuncName.NumParts == 1 {
		return "public", parsed.FuncName.Parts[0], true
	}
	return parsed.FuncName.Parts[1], parsed.FuncName.Parts[0], true
}

func findTrigger(table *metadatapb.TableMetadata, name string) *metadatapb.TriggerMetadata {
	for _, trigger := range table.GetTriggers() {
		if trigger.Name == name {
			return trigger
		}
	}
	return nil
}

// writeGuards writes a table's row-level security and triggers, which name
// functions, so every object exists before them.
func writeGuards(buf *strings.Builder, schema string, table *metadatapb.TableMetadata) {
	for _, policy := range table.Policies {
		buf.WriteString(policyStatement(schema, table.Name, policy) + ";\n\n")
	}
	if _, set := securityModes(false, false, table.RowLevelSecurity, table.ForceRowLevelSecurity); len(set) > 0 {
		fmt.Fprintf(buf, "ALTER TABLE %s.%s %s;\n\n", quoteIdent(schema), quoteIdent(table.Name), strings.Join(set, ", "))
	}
	for _, trigger := range table.Triggers {
		if !trigger.SkipDump {
			buf.WriteString(triggerStatement(schema, table.Name, trigger) + ";\n\n")
		}
	}
}

func writeSchemaGuards(buf *strings.Builder, schema *metadatapb.SchemaMetadata) {
	for _, table := range schema.Tables {
		if !table.SkipDump {
			writeGuards(buf, schema.Name, table)
		}
	}
}
