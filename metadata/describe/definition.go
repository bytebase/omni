package describe

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
)

// extra is a part of an object that a renderer can leave out, such as its
// triggers or its comment. strip removes the part from the object, and text is
// what the tools write for it.
type extra[T proto.Message] struct {
	strip func(T)
	text  string
}

// complete returns the rendering of an object with the extras the renderer
// leaves out, which are the ones it renders the object the same without. The
// renderers write a schema dump, so they leave out what a dump does not need,
// such as a trigger an extension owns. An engine without a renderer gets the
// plain listing and every extra. The test is a second rendering because the
// text of an extra can stand in the definition for another reason, as a
// comment that repeats a name does.
func complete[T proto.Message](schemaName string, object T, render func(string, T) (string, error), plain string, extras ...extra[T]) string {
	definition := ""
	if render != nil {
		if text, err := render(schemaName, object); err == nil {
			definition = text
		}
	}
	rendered := strings.TrimSpace(definition) != ""
	if !rendered {
		definition = plain
	}
	parts := []string{definition}
	for _, extra := range extras {
		if extra.text == "" {
			continue
		}
		if rendered {
			bare := proto.CloneOf(object)
			extra.strip(bare)
			if without, err := render(schemaName, bare); err != nil || without != definition {
				continue
			}
		}
		parts = append(parts, extra.text)
	}
	return join(parts...)
}

// clearField returns the strip of one field.
func clearField[T proto.Message](field protoreflect.Name) func(T) {
	return func(message T) {
		m := message.ProtoReflect()
		m.Clear(m.Descriptor().Fields().ByName(field))
	}
}

func (d *describer) table(schemaName string, table *metadata.TableMetadata, owned []*metadata.SequenceMetadata) string {
	type tablepb = metadata.TableMetadata
	// The renderer writes the ownership of every sequence it is given, so it
	// gets the ones this table owns.
	var render func(string, *tablepb) (string, error)
	if d.renderers.Table != nil {
		render = func(schemaName string, table *tablepb) (string, error) {
			return d.renderers.Table(schemaName, table, owned)
		}
	}
	parts := []extra[*tablepb]{
		{strip: clearField[*tablepb]("indexes"), text: plainIndexes(table.GetIndexes(), table.GetColumns())},
		{strip: clearField[*tablepb]("foreign_keys"), text: plainForeignKeys(table.GetForeignKeys())},
		{strip: clearField[*tablepb]("check_constraints"), text: plainConstraints("CHECK", table.GetCheckConstraints())},
		{strip: clearField[*tablepb]("exclude_constraints"), text: plainConstraints("EXCLUDE", table.GetExcludeConstraints())},
		{strip: clearField[*tablepb]("partitions"), text: plainPartitions(table.GetPartitions())},
		{strip: clearField[*tablepb]("rules"), text: plainRules(table.GetRules())},
		{strip: func(table *tablepb) { each(table.GetRules(), enableRule) }, text: ruleStates(table.GetRules())},
		{strip: clearField[*tablepb]("comment"), text: plainFact("COMMENT", table.GetComment())},
		{strip: clearField[*tablepb]("owner"), text: plainFact("OWNER", table.GetOwner())},
		{strip: func(table *tablepb) { each(table.GetIndexes(), func(i *metadata.IndexMetadata) { i.Visible = true }) }, text: invisibleIndexes(d.engine, table.GetIndexes())},
		{strip: func(table *tablepb) {
			each(table.GetColumns(), clearField[*metadata.ColumnMetadata]("default_constraint_name"))
		}, text: defaultConstraintNames(table.GetColumns())},
		{strip: func(table *tablepb) { each(table.GetColumns(), clearNotNullConstraint) }, text: notNullConstraints(table.GetName(), table.GetColumns())},
		{strip: func(table *tablepb) { each(table.GetColumns(), clearNotNullConstraintComment) }, text: notNullConstraintComments(table.GetColumns())},
		{strip: clearField[*tablepb]("sorting_keys"), text: plainSortingKeys(table.GetSortingKeys())},
		{strip: clearField[*tablepb]("sharding_info"), text: plainFact("SHARDING", table.GetShardingInfo())},
		{strip: clearField[*tablepb]("snowflake"), text: plainSnowflake(table.GetSnowflake())},
		{strip: clearField[*tablepb]("primary_key_type"), text: plainFact("PRIMARY KEY TYPE", table.GetPrimaryKeyType())},
		{strip: func(table *tablepb) { each(table.GetColumns(), clearColumnComment) }, text: columnComments(table.GetColumns())},
		{strip: func(table *tablepb) { each(table.GetIndexes(), clearIndexComment) }, text: indexComments(table.GetIndexes())},
	}
	parts = append(parts, partitionParts(table.GetPartitions(), table.GetColumns())...)
	parts = append(parts, triggerParts(qualify(schemaName, table.GetName()), table,
		func(table *tablepb, triggers []*metadata.TriggerMetadata) { table.Triggers = triggers })...)
	return complete(schemaName, table, render, plainTable(d.engine, schemaName, table), parts...)
}

func (d *describer) view(schemaName string, view *metadata.ViewMetadata) string {
	type viewpb = metadata.ViewMetadata
	on := qualify(schemaName, view.GetName())
	parts := []extra[*viewpb]{
		{strip: clearField[*viewpb]("rules"), text: plainRules(view.GetRules())},
		{strip: func(view *viewpb) { each(view.GetRules(), enableRule) }, text: ruleStates(view.GetRules())},
		{strip: clearField[*viewpb]("comment"), text: plainFact("COMMENT", view.GetComment())},
		{strip: clearField[*viewpb]("snowflake"), text: plainSnowflake(view.GetSnowflake())},
		// The columns are the only schema left of a view whose definition is
		// hidden, such as an encrypted SQL Server view.
		{strip: clearField[*viewpb]("columns"), text: viewColumns(view.GetColumns())},
		{strip: func(view *viewpb) { each(view.GetColumns(), clearColumnComment) }, text: columnComments(view.GetColumns())},
	}
	parts = append(parts, triggerParts(on, view,
		func(view *viewpb, triggers []*metadata.TriggerMetadata) { view.Triggers = triggers })...)
	plain := join(fmt.Sprintf("VIEW %s AS\n%s", on, view.GetDefinition()), strings.Join(view.GetClauses(), "\n"), plainFact("CHECK OPTION", view.GetCheckOption()), engineFacts(view, "\n"))
	if mongodb := view.GetMongodb(); mongodb != nil {
		plain = join(fmt.Sprintf("VIEW %s ON %s", on, ident(mongodb.GetViewOn())), plainFact("PIPELINE", mongodb.GetPipeline()), plainFact("OPTIONS", mongodb.GetOptions()))
	}
	return complete(schemaName, view, d.renderers.View, plain, parts...)
}

func (d *describer) materializedView(schemaName string, view *metadata.MaterializedViewMetadata) string {
	type viewpb = metadata.MaterializedViewMetadata
	on := qualify(schemaName, view.GetName())
	parts := []extra[*viewpb]{
		{strip: clearField[*viewpb]("indexes"), text: plainIndexes(view.GetIndexes(), nil)},
		{strip: clearField[*viewpb]("foreign_keys"), text: plainForeignKeys(view.GetForeignKeys())},
		{strip: clearField[*viewpb]("sorting_keys"), text: plainSortingKeys(view.GetSortingKeys())},
		{strip: clearField[*viewpb]("snowflake"), text: plainSnowflake(view.GetSnowflake())},
		{strip: clearField[*viewpb]("comment"), text: plainFact("COMMENT", view.GetComment())},
		{strip: func(view *viewpb) { each(view.GetIndexes(), clearIndexComment) }, text: indexComments(view.GetIndexes())},
	}
	parts = append(parts, triggerParts(on, view,
		func(view *viewpb, triggers []*metadata.TriggerMetadata) { view.Triggers = triggers })...)
	return complete(schemaName, view, d.renderers.MaterializedView, join(fmt.Sprintf("MATERIALIZED VIEW %s AS\n%s", on, view.GetDefinition()), plainClauses(view.GetPartitionBy(), view.GetClauses()), engineFacts(view, "\n")), parts...)
}

// program is a routine as its sync holds it.
type program interface {
	proto.Message
	GetDefinition() string
	GetSqlMode() string
	GetCharacterSetClient() string
	GetCollationConnection() string
	GetDatabaseCollation() string
	GetComment() string
}

func routine[T program](schemaName string, object T, render func(string, T) (string, error)) string {
	var parts []extra[T]
	// Each creation setting is its own part, so one a renderer leaves out, such
	// as MySQL's database collation, is still shown.
	for _, setting := range []struct {
		name  protoreflect.Name
		value string
	}{
		{"sql_mode", object.GetSqlMode()},
		{"character_set_client", object.GetCharacterSetClient()},
		{"collation_connection", object.GetCollationConnection()},
		{"database_collation", object.GetDatabaseCollation()},
	} {
		parts = append(parts, extra[T]{strip: clearField[T](setting.name), text: createdWith(string(setting.name), setting.value)})
	}
	parts = append(parts, extra[T]{strip: clearField[T]("comment"), text: plainFact("COMMENT", object.GetComment())})
	return complete(schemaName, object, render, object.GetDefinition(), parts...)
}

// partitionParts returns what hangs on the partitions of a table as extras:
// their indexes, the comments of those, and their constraints.
func partitionParts(partitions []*metadata.TablePartitionMetadata, columns []*metadata.ColumnMetadata) []extra[*metadata.TableMetadata] {
	type partitionpb = metadata.TablePartitionMetadata
	part := func(strip func(*partitionpb), text func(*partitionpb) string) extra[*metadata.TableMetadata] {
		return extra[*metadata.TableMetadata]{
			strip: func(table *metadata.TableMetadata) { each(allPartitions(table.GetPartitions()), strip) },
			text: list(allPartitions(partitions), "\n", func(partition *partitionpb) string {
				text := text(partition)
				if text == "" {
					return ""
				}
				return fmt.Sprintf("ON PARTITION %s:\n  %s", ident(partition.GetName()), strings.ReplaceAll(text, "\n", "\n  "))
			}),
		}
	}
	return []extra[*metadata.TableMetadata]{
		part(clearField[*partitionpb]("indexes"), func(p *partitionpb) string { return plainIndexes(p.GetIndexes(), columns) }),
		part(func(p *partitionpb) { each(p.GetIndexes(), clearIndexComment) }, func(p *partitionpb) string { return indexComments(p.GetIndexes()) }),
		part(clearField[*partitionpb]("check_constraints"), func(p *partitionpb) string { return plainConstraints("CHECK", p.GetCheckConstraints()) }),
		part(clearField[*partitionpb]("exclude_constraints"), func(p *partitionpb) string { return plainConstraints("EXCLUDE", p.GetExcludeConstraints()) }),
		part(func(p *partitionpb) {
			each(p.GetNotNullConstraints(), clearField[*metadata.NotNullConstraintMetadata]("comment"))
		}, func(p *partitionpb) string {
			return partitionNotNullComments(p.GetNotNullConstraints())
		}),
		part(clearField[*partitionpb]("not_null_constraints"), func(p *partitionpb) string {
			return partitionNotNullConstraints(p.GetNotNullConstraints(), columns)
		}),
	}
}

// allPartitions returns the partitions, each followed by the ones inside it.
func allPartitions(partitions []*metadata.TablePartitionMetadata) []*metadata.TablePartitionMetadata {
	var all []*metadata.TablePartitionMetadata
	for _, partition := range partitions {
		all = append(append(all, partition), allPartitions(partition.GetSubpartitions())...)
	}
	return all
}

// triggered is an object that triggers can be set on.
type triggered interface {
	proto.Message
	GetTriggers() []*metadata.TriggerMetadata
}

// triggerParts returns the triggers of an object and their comments as
// extras. The triggers a dump skips are extras of their own, since a renderer
// that writes the others leaves those out.
func triggerParts[T triggered](on string, object T, set func(T, []*metadata.TriggerMetadata)) []extra[T] {
	type triggerpb = metadata.TriggerMetadata
	var parts []extra[T]
	for _, skipped := range []bool{false, true} {
		in := func(trigger *triggerpb) bool { return trigger.GetSkipDump() == skipped }
		out := func(trigger *triggerpb) bool { return !in(trigger) }
		kept := slices.DeleteFunc(slices.Clone(object.GetTriggers()), out)
		parts = append(parts,
			extra[T]{
				strip: func(object T) { set(object, slices.DeleteFunc(object.GetTriggers(), in)) },
				text:  plainTriggers(on, kept),
			},
			extra[T]{
				strip: func(object T) {
					each(slices.DeleteFunc(slices.Clone(object.GetTriggers()), out), clearField[*triggerpb]("comment"))
				},
				text: list(kept, "\n", func(trigger *triggerpb) string {
					return plainFact("COMMENT ON TRIGGER "+ident(trigger.GetName()), trigger.GetComment())
				}),
			},
		)
	}
	return parts
}

func columnComments(columns []*metadata.ColumnMetadata) string {
	return list(columns, "\n", func(column *metadata.ColumnMetadata) string {
		return plainFact("COMMENT ON COLUMN "+ident(column.GetName()), column.GetComment())
	})
}

var clearColumnComment = clearField[*metadata.ColumnMetadata]("comment")

func indexComments(indexes []*metadata.IndexMetadata) string {
	return list(indexes, "\n", func(index *metadata.IndexMetadata) string {
		return plainFact("COMMENT ON INDEX "+ident(index.GetName()), index.GetComment())
	})
}

var clearIndexComment = clearField[*metadata.IndexMetadata]("comment")

func each[T any](items []T, do func(T)) {
	for _, item := range items {
		do(item)
	}
}

// list joins the texts of the items that are not empty.
func list[T any](items []T, separator string, text func(T) string) string {
	texts := make([]string, 0, len(items))
	for _, item := range items {
		if text := text(item); text != "" {
			texts = append(texts, text)
		}
	}
	return strings.Join(texts, separator)
}

// join puts the parts of a definition one blank line apart.
func join(parts ...string) string {
	return list(parts, "\n\n", strings.TrimSpace)
}

func plainTriggers(on string, triggers []*metadata.TriggerMetadata) string {
	return list(triggers, "\n\n", func(trigger *metadata.TriggerMetadata) string {
		body := strings.TrimSpace(trigger.GetBody())
		if body == "" {
			return ""
		}
		// An older sync of some engines stored the whole statement as the body.
		if trigger.GetLevel() != "" || len(body) < 6 || !strings.EqualFold(body[:6], "CREATE") {
			header := fmt.Sprintf("TRIGGER %s %s %s ON %s", ident(trigger.GetName()), trigger.GetTiming(), trigger.GetEvent(), on)
			if trigger.GetReferencing() != "" {
				header += " REFERENCING " + trigger.GetReferencing()
			}
			if trigger.GetLevel() != "" {
				header += " FOR EACH " + trigger.GetLevel()
			}
			for _, clause := range trigger.GetClauses() {
				header += " " + clause
			}
			if trigger.GetCondition() != "" {
				header += " WHEN (" + trigger.GetCondition() + ")"
			}
			body = header + "\n" + body
		}
		if trigger.GetDisabled() {
			body += "\nDISABLED"
		}
		if trigger.GetEnableMode() != "" {
			body += "\nENABLED " + trigger.GetEnableMode()
		}
		context := createdWith("sql_mode", trigger.GetSqlMode(), "character_set_client", trigger.GetCharacterSetClient(), "collation_connection", trigger.GetCollationConnection())
		return join(body, context, extensionMember(trigger.GetSkipDump()))
	})
}

// createdWith names the settings a MySQL-family program was created under,
// given as names and values. They change how its body parses, compares, and
// schedules.
func createdWith(namesAndValues ...string) string {
	var settings []string
	for i := 0; i < len(namesAndValues); i += 2 {
		if value := namesAndValues[i+1]; value != "" {
			settings = append(settings, namesAndValues[i]+"="+value)
		}
	}
	if len(settings) == 0 {
		return ""
	}
	return "-- created with " + strings.Join(settings, ", ")
}

// extensionMember marks an object PostgreSQL says an extension owns.
func extensionMember(skipDump bool) string {
	if !skipDump {
		return ""
	}
	return "MEMBER OF AN EXTENSION: the extension creates and upgrades it"
}

// ident writes a name as it is when it is a plain identifier, and quoted
// otherwise, so a name holding a comma or a space stays one name in a list.
func ident(name string) string {
	plain := name != ""
	for i, r := range name {
		if r != '_' && !unicode.IsLetter(r) && (i == 0 || (!unicode.IsDigit(r) && r != '$')) {
			plain = false
			break
		}
	}
	if plain {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func idents(names []string) string {
	return list(names, ", ", ident)
}

// sqlString writes a value as a SQL string literal, so a value holding a comma
// or a quote stays one value.
func sqlString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// viewColumns lists the synced columns of a view by name and type.
func viewColumns(columns []*metadata.ColumnMetadata) string {
	if len(columns) == 0 {
		return ""
	}
	return "COLUMNS:\n" + list(columns, "\n", func(column *metadata.ColumnMetadata) string {
		return fmt.Sprintf("  %s %s", ident(column.GetName()), column.GetType())
	})
}

// plainFact writes a fact the definition does not carry, such as an owner.
func plainFact(label string, value string) string {
	if value == "" {
		return ""
	}
	return label + ": " + value
}

func plainTable(e engine.Kind, schemaName string, table *metadata.TableMetadata) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s (%s)", cmp.Or(table.GetKind(), "TABLE"), qualify(schemaName, table.GetName()), plainColumns(e, table.GetColumns()))
	storage := table.GetEngine()
	// Hive's sync writes HDFS for every table without reading its storage.
	if e == engine.Hive {
		storage = ""
	}
	for _, option := range []struct{ keyword, value string }{
		{keyword: "ENGINE=", value: storage},
		{keyword: "DEFAULT CHARSET=", value: table.GetCharset()},
		{keyword: "COLLATE=", value: table.GetCollation()},
		{keyword: "", value: table.GetCreateOptions()},
	} {
		if option.value != "" {
			fmt.Fprintf(&b, " %s%s", option.keyword, option.value)
		}
	}
	return join(b.String(), strings.Join(table.GetElements(), "\n"), plainClauses(table.GetPartitionBy(), table.GetClauses()), plainFact("QUERY", table.GetQuery()), engineFacts(table, "\n"))
}

// plainIndexes writes the indexes of an object whose columns are given. An
// expression that is one of those columns is a name and is quoted like one;
// any other expression is SQL and is written as synced.
func plainIndexes(indexes []*metadata.IndexMetadata, columns []*metadata.ColumnMetadata) string {
	columnNames := make(map[string]bool, len(columns))
	for _, column := range columns {
		columnNames[column.GetName()] = true
	}
	return list(indexes, "\n", func(index *metadata.IndexMetadata) string {
		// DynamoDB syncs an empty range index for a table with no range key.
		if index.GetDefinition() == "" && len(index.GetClauses()) == 0 && len(index.GetExpressions()) == 0 {
			return ""
		}
		return plainIndex(index, columnNames)
	})
}

func plainForeignKeys(keys []*metadata.ForeignKeyMetadata) string {
	return list(keys, "\n", func(key *metadata.ForeignKeyMetadata) string {
		definition := fmt.Sprintf("FOREIGN KEY %s (%s) REFERENCES %s (%s)", ident(key.GetName()), keyColumns(key.GetColumns(), key.GetPeriod()), qualify(key.GetReferencedSchema(), key.GetReferencedTable()), keyColumns(key.GetReferencedColumns(), key.GetPeriod()))
		matchType := key.GetMatchType()
		// MySQL and MariaDB report NONE, for a key declared with no MATCH.
		if strings.EqualFold(matchType, "NONE") {
			matchType = ""
		}
		for _, clause := range []struct{ keyword, value string }{
			{keyword: "MATCH", value: matchType},
			{keyword: "ON DELETE", value: key.GetOnDelete()},
			{keyword: "ON UPDATE", value: key.GetOnUpdate()},
		} {
			if clause.value != "" {
				definition += fmt.Sprintf(" %s %s", clause.keyword, clause.value)
			}
		}
		return definition
	})
}

func plainSortingKeys(keys []string) string {
	return plainFact("SORTING KEY", strings.Join(keys, ", "))
}

// keyColumns lists a foreign key's columns, the last after PERIOD when the
// key is a PostgreSQL 18 temporal one.
func keyColumns(names []string, period bool) string {
	if !period || len(names) < 2 {
		return idents(names)
	}
	return idents(names[:len(names)-1]) + ", PERIOD " + ident(names[len(names)-1])
}

func plainConstraints[T interface {
	GetName() string
	GetExpression() string
}](keyword string, constraints []T) string {
	return list(constraints, "\n", func(constraint T) string {
		return fmt.Sprintf("%s %s %s", keyword, ident(constraint.GetName()), constraint.GetExpression())
	})
}

// plainPartitions writes only the parts of a partition the sync holds. Of a
// Hive partition it writes the name, and not where it lives.
func plainPartitions(partitions []*metadata.TablePartitionMetadata) string {
	return list(partitions, "\n", func(partition *metadata.TablePartitionMetadata) string {
		definition := "PARTITION " + ident(partition.GetName())
		if kind := partition.GetType(); kind != metadata.TablePartitionMetadata_TYPE_UNSPECIFIED {
			definition += " BY " + strings.ReplaceAll(kind.String(), "_", " ")
		}
		if expression := partition.GetExpression(); expression != "" {
			definition += fmt.Sprintf(" (%s)", expression)
		}
		if value := partition.GetValue(); value != "" {
			definition += " VALUES " + value
		}
		// MySQL keeps the n of a PARTITIONS n clause here.
		if count := partition.GetUseDefault(); count != "" && count != "0" {
			definition += " PARTITIONS " + count
		}
		for _, clause := range slices.Concat(partition.GetClauses(), partition.GetAlters()) {
			definition += " " + clause
		}
		if subpartitions := plainPartitions(partition.GetSubpartitions()); subpartitions != "" {
			definition += "\n  " + strings.ReplaceAll(subpartitions, "\n", "\n  ")
		}
		return definition
	})
}

// plainRules writes rewrite rules. One that an older sync stored as its
// statement is that statement.
func plainRules(rules []*metadata.RuleMetadata) string {
	return list(rules, "\n", func(rule *metadata.RuleMetadata) string {
		if rule.GetDefinition() != "" {
			return rule.GetDefinition()
		}
		definition := fmt.Sprintf("RULE %s ON %s", ident(rule.GetName()), rule.GetEvent())
		if rule.GetCondition() != "" {
			definition += " WHERE " + rule.GetCondition()
		}
		definition += " DO "
		if rule.GetIsInstead() {
			definition += "INSTEAD "
		}
		return definition + rule.GetAction()
	})
}

// plainEventTrigger writes an event trigger, whose parts every sync stores.
func plainEventTrigger(trigger *metadata.EventTriggerMetadata) string {
	definition := fmt.Sprintf("EVENT TRIGGER %s ON %s", ident(trigger.GetName()), trigger.GetEvent())
	if len(trigger.GetTags()) > 0 {
		definition += " WHEN TAG IN (" + strings.Join(trigger.GetTags(), ", ") + ")"
	}
	definition += " EXECUTE FUNCTION " + qualify(trigger.GetFunctionSchema(), trigger.GetFunctionName()) + "()"
	if !trigger.GetEnabled() {
		definition += "\nDISABLED"
	}
	if trigger.GetEnableMode() != "" {
		definition += "\nENABLED " + trigger.GetEnableMode()
	}
	return definition
}

// invisibleIndexes names the indexes the optimizer ignores. Only the syncs
// below read visibility; another engine's index reads as invisible by default.
func invisibleIndexes(e engine.Kind, indexes []*metadata.IndexMetadata) string {
	switch e {
	case engine.MySQL, engine.MariaDB, engine.OceanBase, engine.Oracle, engine.TiDB:
	default:
		return ""
	}
	return list(indexes, "\n", func(index *metadata.IndexMetadata) string {
		if index.GetVisible() {
			return ""
		}
		return fmt.Sprintf("INDEX %s INVISIBLE", ident(index.GetName()))
	})
}

// defaultConstraintNames names the constraints that hold column defaults,
// which SQL Server syncs and a change to a default has to drop by name.
func defaultConstraintNames(columns []*metadata.ColumnMetadata) string {
	return list(columns, "\n", func(column *metadata.ColumnMetadata) string {
		name := column.GetDefaultConstraintName()
		if name == "" {
			return ""
		}
		return fmt.Sprintf("DEFAULT CONSTRAINT %s ON COLUMN %s", ident(name), ident(column.GetName()))
	})
}

// notNullConstraints states the NOT NULL constraints of a table's columns
// that PostgreSQL 18 syncs and a bare NOT NULL does not say: a name other
// than <table>_<column>_not_null, NO INHERIT and NOT VALID. One the table only
// inherits belongs to its parent's definition.
func notNullConstraints(table string, columns []*metadata.ColumnMetadata) string {
	return list(columns, "\n", func(column *metadata.ColumnMetadata) string {
		name := column.GetNotNullConstraintName()
		if name == "" || column.GetNullable() || column.GetNotNullInherited() {
			return ""
		}
		if name == table+"_"+column.GetName()+"_not_null" && !column.GetNotNullNoInherit() && !column.GetNotNullNotValidated() {
			return ""
		}
		text := fmt.Sprintf("NOT NULL CONSTRAINT %s ON COLUMN %s", ident(name), ident(column.GetName()))
		if column.GetNotNullNoInherit() {
			text += " NO INHERIT"
		}
		if column.GetNotNullNotValidated() {
			text += " NOT VALID"
		}
		return text
	})
}

func clearNotNullConstraint(column *metadata.ColumnMetadata) {
	column.NotNullConstraintName = ""
	column.NotNullNoInherit = false
	column.NotNullNotValidated = false
	column.NotNullInherited = false
	column.NotNullConstraintComment = ""
}

// notNullConstraintComments states the comments on the NOT NULL constraints
// of a table's columns, which PostgreSQL 18 syncs.
func notNullConstraintComments(columns []*metadata.ColumnMetadata) string {
	return list(columns, "\n", func(column *metadata.ColumnMetadata) string {
		if column.GetNotNullConstraintName() == "" || column.GetNullable() {
			return ""
		}
		return plainFact("COMMENT ON CONSTRAINT "+ident(column.GetNotNullConstraintName()), column.GetNotNullConstraintComment())
	})
}

var clearNotNullConstraintComment = clearField[*metadata.ColumnMetadata]("not_null_constraint_comment")

// partitionNotNullConstraints states the NOT NULL constraints PostgreSQL 18
// syncs for a partition that its table's columns do not say: all but the
// table's own under the table's name and as valid as the table's, which a
// partition takes from it. One on a column the table leaves nullable, under
// another name, NO INHERIT, or validated apart from the table's is stated.
func partitionNotNullConstraints(constraints []*metadata.NotNullConstraintMetadata, columns []*metadata.ColumnMetadata) string {
	byName := make(map[string]*metadata.ColumnMetadata, len(columns))
	for _, column := range columns {
		byName[column.GetName()] = column
	}
	return list(constraints, "\n", func(nn *metadata.NotNullConstraintMetadata) string {
		if column := byName[nn.GetColumn()]; column != nil && !column.GetNullable() && nn.GetName() == column.GetNotNullConstraintName() &&
			!nn.GetNoInherit() && nn.GetNotValidated() == column.GetNotNullNotValidated() {
			return ""
		}
		text := fmt.Sprintf("NOT NULL CONSTRAINT %s ON COLUMN %s", ident(nn.GetName()), ident(nn.GetColumn()))
		if nn.GetNoInherit() {
			text += " NO INHERIT"
		}
		if nn.GetNotValidated() {
			text += " NOT VALID"
		}
		return text
	})
}

// partitionNotNullComments states the comments on a partition's NOT NULL
// constraints.
func partitionNotNullComments(constraints []*metadata.NotNullConstraintMetadata) string {
	return list(constraints, "\n", func(nn *metadata.NotNullConstraintMetadata) string {
		return plainFact("COMMENT ON CONSTRAINT "+ident(nn.GetName()), nn.GetComment())
	})
}

// ruleStates names the rules that are switched off or have another state than the
// one a rule is created in. Only PostgreSQL syncs rules, and it reads the state
// of each one.
func ruleStates(rules []*metadata.RuleMetadata) string {
	return list(rules, "\n", func(rule *metadata.RuleMetadata) string {
		switch {
		case !rule.GetIsEnabled():
			return fmt.Sprintf("RULE %s DISABLED", ident(rule.GetName()))
		case rule.GetEnableMode() != "":
			return fmt.Sprintf("RULE %s ENABLED %s", ident(rule.GetName()), rule.GetEnableMode())
		default:
			return ""
		}
	})
}

func enableRule(rule *metadata.RuleMetadata) { rule.IsEnabled, rule.EnableMode = true, "" }

// plainSnowflake states what only Snowflake states of an object.
func plainSnowflake(snowflake *metadata.SnowflakeMetadata) string {
	missing := ""
	switch snowflake.GetMissing() {
	case metadata.SnowflakeMetadata_MISSING_NOT_VISIBLE:
		missing = "INCOMPLETE: Snowflake does not state the definition to the role that synced it"
	case metadata.SnowflakeMetadata_MISSING_NOT_READ:
		missing = "INCOMPLETE: the sync could not read the definition"
	default:
	}
	return join(plainFact("KIND", snowflake.GetKind()), strings.Join(snowflake.GetClauses(), "\n"), strings.Join(snowflake.GetAttachments(), "\n"), plainFact("QUERY", snowflake.GetQuery()), missing)
}

// plainEvent writes a scheduled event. One that an older sync stored as its
// statement is that statement.
func plainEvent(schemaName string, event *metadata.EventMetadata) string {
	if event.GetDefinition() != "" {
		return event.GetDefinition()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "EVENT %s", qualify(schemaName, event.GetName()))
	if event.GetExecuteAt() != "" {
		fmt.Fprintf(&b, " AT %s", event.GetExecuteAt())
	} else if event.GetIntervalValue() != "" {
		fmt.Fprintf(&b, " EVERY %s %s", event.GetIntervalValue(), event.GetIntervalField())
	}
	if event.GetStarts() != "" {
		fmt.Fprintf(&b, " STARTS %s", event.GetStarts())
	}
	if event.GetEnds() != "" {
		fmt.Fprintf(&b, " ENDS %s", event.GetEnds())
	}
	if event.GetOnCompletionPreserve() {
		b.WriteString(" ON COMPLETION PRESERVE")
	}
	switch event.GetStatus() {
	case metadata.EventMetadata_STATUS_DISABLED:
		b.WriteString(" DISABLED")
	case metadata.EventMetadata_STATUS_REPLICA_DISABLED:
		b.WriteString(" DISABLED ON REPLICA")
	default:
	}
	if event.GetBody() != "" {
		fmt.Fprintf(&b, "\n%s", event.GetBody())
	}
	return join(b.String(), plainFact("DEFINER", event.GetDefiner()))
}

// plainStream writes a stream whose sync states its parts and not its DDL.
func plainStream(schemaName string, stream *metadata.StreamMetadata) string {
	if stream.GetDefinition() != "" {
		return stream.GetDefinition()
	}
	definition := "STREAM " + qualify(schemaName, stream.GetName())
	if stream.GetTableName() != "" {
		definition += " ON " + strings.TrimSpace(strings.ToUpper(stream.GetSourceType())+" "+stream.GetTableName())
	}
	switch stream.GetMode() {
	case metadata.StreamMetadata_MODE_APPEND_ONLY:
		definition += " APPEND_ONLY"
	case metadata.StreamMetadata_MODE_INSERT_ONLY:
		definition += " INSERT_ONLY"
	default:
	}
	return join(definition, plainSnowflake(stream.GetSnowflake()))
}

func plainTask(schemaName string, task *metadata.TaskMetadata) string {
	if task.GetBody() == "" && task.GetDefinition() != "" {
		return task.GetDefinition() // An older sync stored the whole statement.
	}
	var body string
	if task.GetBody() != "" {
		body = "AS " + task.GetBody()
	}
	return join(
		"TASK "+qualify(schemaName, task.GetName()),
		plainFact("WAREHOUSE", task.GetWarehouse()),
		plainFact("SCHEDULE", task.GetSchedule()),
		strings.Join(task.GetClauses(), "\n"),
		plainFact("AFTER", strings.Join(task.GetPredecessors(), ", ")),
		plainFact("WHEN", task.GetCondition()),
		body,
	)
}

func plainExternalTable(e engine.Kind, schemaName string, table *metadata.ExternalTableMetadata) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", cmp.Or(table.GetKind(), "EXTERNAL TABLE"), qualify(schemaName, table.GetName()))
	if server := table.GetExternalServerName(); server != "" {
		fmt.Fprintf(&b, " ON SERVER %s", ident(server))
	}
	if database := table.GetExternalDatabaseName(); database != "" {
		fmt.Fprintf(&b, " DATABASE %s", ident(database))
	}
	fmt.Fprintf(&b, " (%s)", plainColumns(e, table.GetColumns()))
	return join(b.String(), plainClauses(table.GetPartitionBy(), table.GetClauses()), engineFacts(table, "\n"))
}

// plainColumns writes the columns of a table on lines of their own.
func plainColumns(e engine.Kind, columns []*metadata.ColumnMetadata) string {
	return "\n" + list(columns, "", func(column *metadata.ColumnMetadata) string { return "  " + plainColumn(e, column) + "\n" })
}

// syncsNullability reports whether the engine's sync reads column
// nullability. Where it does not, every column would read as NOT NULL, so the
// fallback writes no nullability at all.
func syncsNullability(e engine.Kind) bool {
	return e != engine.Hive && e != engine.DynamoDB
}

func plainColumn(e engine.Kind, column *metadata.ColumnMetadata) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", ident(column.GetName()), column.GetType())
	if value := column.GetCharacterSet(); value != "" {
		fmt.Fprintf(&b, " CHARACTER SET %s", value)
	}
	if value := column.GetCollation(); value != "" {
		fmt.Fprintf(&b, " COLLATE %s", value)
	}
	if generation := column.GetGeneration(); generation.GetExpression() != "" {
		fmt.Fprintf(&b, " GENERATED ALWAYS AS (%s)", generation.GetExpression())
		switch generation.GetType() {
		case metadata.GenerationMetadata_TYPE_STORED:
			b.WriteString(" STORED")
		case metadata.GenerationMetadata_TYPE_VIRTUAL:
			b.WriteString(" VIRTUAL")
		default:
		}
	}
	if column.GetIsIdentity() {
		switch column.GetIdentityGeneration() {
		case metadata.ColumnMetadata_ALWAYS:
			b.WriteString(" GENERATED ALWAYS AS IDENTITY")
		case metadata.ColumnMetadata_BY_DEFAULT:
			b.WriteString(" GENERATED BY DEFAULT AS IDENTITY")
		default:
			b.WriteString(" IDENTITY")
		}
	}
	if !column.GetNullable() && syncsNullability(e) {
		b.WriteString(" NOT NULL")
	}
	// The MySQL-family syncs keep AUTO_INCREMENT in the default. NULL is not
	// written: BigQuery stores it for a column with no default, and the
	// MySQL-family syncs cannot tell an explicit DEFAULT NULL from none.
	switch value := column.GetDefault(); {
	case value == "" || strings.EqualFold(value, "NULL"):
	case strings.EqualFold(value, "AUTO_INCREMENT"):
		b.WriteString(" AUTO_INCREMENT")
	default:
		fmt.Fprintf(&b, " DEFAULT %s", value)
	}
	if value := column.GetOnUpdate(); value != "" {
		fmt.Fprintf(&b, " ON UPDATE %s", value)
	}
	if column.GetIsInvisible() {
		b.WriteString(" INVISIBLE")
	}
	for _, clause := range column.GetClauses() {
		b.WriteString(" " + clause)
	}
	if options := column.GetOptions(); len(options) > 0 {
		b.WriteString(" " + plainFact("OPTIONS", strings.Join(options, ", ")))
	}
	if facts := engineFacts(column, ", "); facts != "" {
		b.WriteString(" " + facts)
	}
	return b.String()
}

// plainClauses writes the clauses that follow the columns, each on a line.
func plainClauses(partitionBy string, clauses []string) string {
	return partitionBy + "\n" + strings.Join(clauses, "\n")
}

// engineFacts writes the fields that hold what only some engines state of an
// object, each under its own name, so that an engine without a renderer shows
// all its sync reads.
func engineFacts(object proto.Message, separator string) string {
	return fieldFacts(object, separator, "location", "layout", "databricks", "refresh", "sql_security", "security_barrier", "properties")
}

func fieldFacts(object proto.Message, separator string, names ...protoreflect.Name) string {
	m := object.ProtoReflect()
	var facts []string
	for _, name := range names {
		switch field := m.Descriptor().Fields().ByName(name); {
		case field == nil || !m.Has(field):
		case field.Message() != nil && !field.IsMap():
			facts = append(facts, messageFacts(m.Get(field).Message())...)
		default:
			facts = append(facts, fieldFact(field, m.Get(field)))
		}
	}
	return strings.Join(facts, separator)
}

func messageFacts(m protoreflect.Message) []string {
	var facts []string
	for i := range m.Descriptor().Fields().Len() {
		if field := m.Descriptor().Fields().Get(i); m.Has(field) {
			facts = append(facts, fieldFact(field, m.Get(field)))
		}
	}
	return facts
}

func fieldFact(field protoreflect.FieldDescriptor, value protoreflect.Value) string {
	label := strings.ToUpper(strings.ReplaceAll(string(field.Name()), "_", " "))
	var values []string
	switch {
	case field.IsMap():
		value.Map().Range(func(key protoreflect.MapKey, value protoreflect.Value) bool {
			values = append(values, sqlString(key.String())+"="+sqlString(value.String()))
			return true
		})
		slices.Sort(values)
	case field.IsList():
		for i := range value.List().Len() {
			values = append(values, factValue(field, value.List().Get(i)))
		}
	case field.Kind() == protoreflect.BoolKind:
		return label
	default:
		values = []string{factValue(field, value)}
	}
	return plainFact(label, strings.Join(values, ", "))
}

func factValue(field protoreflect.FieldDescriptor, value protoreflect.Value) string {
	if field.Message() != nil {
		return "(" + strings.Join(messageFacts(value.Message()), ", ") + ")"
	}
	return value.String()
}

// plainIndex leaves visibility out: an engine whose sync never reads it would
// show every index as invisible.
func plainIndex(index *metadata.IndexMetadata, columnNames map[string]bool) string {
	kind := "INDEX"
	method := index.GetType()
	// The MySQL-family syncs keep FULLTEXT and SPATIAL as the type. They are
	// kinds of index, and their parts take no prefix length, though the sync
	// records one for a spatial part.
	keyLength := index.GetKeyLength()
	switch {
	case index.GetPrimary():
		kind = "PRIMARY KEY"
	case strings.EqualFold(method, "FULLTEXT"), strings.EqualFold(method, "SPATIAL"):
		kind = strings.ToUpper(method) + " INDEX"
		method = ""
		keyLength = nil
	case index.GetUnique():
		kind = "UNIQUE INDEX"
	default:
	}
	if definition := index.GetDefinition(); definition != "" {
		// Older syncs of Cassandra and MongoDB kept an index's options here, as JSON.
		if strings.HasPrefix(strings.TrimSpace(definition), "{") {
			named := fmt.Sprintf("%s %s", kind, ident(index.GetName()))
			if method != "" {
				named += " USING " + method
			}
			return named + " OPTIONS " + definition
		}
		return definition
	}
	expressions := make([]string, 0, len(index.GetExpressions()))
	for i, expression := range index.GetExpressions() {
		if columnNames[expression] {
			expression = ident(expression)
		}
		if i < len(keyLength) && keyLength[i] > 0 {
			expression += fmt.Sprintf("(%d)", keyLength[i])
		}
		if i < len(index.GetDescending()) && index.GetDescending()[i] {
			expression += " DESC"
		}
		expressions = append(expressions, expression)
	}
	definition := fmt.Sprintf("%s %s", kind, ident(index.GetName()))
	if method != "" {
		definition += fmt.Sprintf(" USING %s", method)
	}
	// A Doris synchronous materialized view has a query and no keys.
	if len(expressions) > 0 {
		definition += " (" + strings.Join(expressions, ", ") + ")"
	}
	// Only ClickHouse syncs the granularity of a data-skipping index.
	if granularity := index.GetGranularity(); granularity > 0 {
		definition += fmt.Sprintf(" GRANULARITY %d", granularity)
	}
	if facts := fieldFacts(index, ", ", "storing_columns", "clauses", "options", "predicate"); facts != "" {
		definition += " " + facts
	}
	return definition
}

func plainSequence(schemaName string, sequence *metadata.SequenceMetadata) string {
	var b strings.Builder
	fmt.Fprintf(&b, "SEQUENCE %s", qualify(schemaName, sequence.GetName()))
	var missing []string
	for _, attribute := range []struct{ keyword, value, required string }{
		{keyword: "AS", value: sequence.GetDataType()},
		{keyword: "START", value: sequence.GetStart(), required: "start"},
		{keyword: "INCREMENT", value: sequence.GetIncrement(), required: "increment"},
		{keyword: "MINVALUE", value: sequence.GetMinValue()},
		{keyword: "MAXVALUE", value: sequence.GetMaxValue()},
		{keyword: "CACHE", value: sequence.GetCacheSize()},
	} {
		switch {
		case attribute.value != "":
			fmt.Fprintf(&b, " %s %s", attribute.keyword, attribute.value)
		case attribute.required != "":
			missing = append(missing, attribute.required)
		default:
		}
	}
	if sequence.GetCycle() {
		b.WriteString(" CYCLE")
	}
	if table := sequence.GetOwnerTable(); table != "" {
		fmt.Fprintf(&b, " OWNED BY %s.%s", ident(table), ident(sequence.GetOwnerColumn()))
	}
	if len(missing) > 0 {
		fmt.Fprintf(&b, "\n-- not synced: %s", strings.Join(missing, ", "))
	}
	return b.String()
}

func qualify(schemaName string, name string) string {
	if schemaName == "" {
		return ident(name)
	}
	return ident(schemaName) + "." + ident(name)
}
