// Package describe writes each object of a synced database as text for a
// reader that has no connection to it: the definition the engine's catalog
// renders, completed with what the sync holds and the rendering leaves out.
package describe

import (
	"fmt"
	"strings"
	"sync"

	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
)

const kindSchema = "schema"

// Object is anything in a database that has a definition of its own.
type Object struct {
	// Kind is table, external table, view, materialized view, function,
	// procedure, sequence, package, event, stream, task, enum type, composite
	// type, event trigger, extension, schema, or database link.
	Kind   string
	Schema string
	Name   string
	// Signature tells the overloads of a routine apart.
	Signature string
	// Statistics is a table's, or nil when the sync holds none.
	Statistics *Statistics
	// Definition returns the object's text, which it builds on its first call.
	Definition func() string
}

// SchemaName is the schema an object is in, and a schema is in itself.
func (o *Object) SchemaName() string {
	if o.Kind == kindSchema {
		return o.Name
	}
	return o.Schema
}

// Statistics holds a table's statistics. A statistic that the engine's sync
// does not read is nil rather than zero, unless the metadata holds a value for
// it.
type Statistics struct {
	Rows       *int64
	DataBytes  *int64
	IndexBytes *int64
}

// Renderers are the engine's catalog functions, which take the schema's name
// first. An object whose renderer is nil, fails, or writes nothing gets a plain
// listing.
type Renderers struct {
	// Table also takes the sequences the table owns.
	Table            func(string, *metadata.TableMetadata, []*metadata.SequenceMetadata) (string, error)
	View             func(string, *metadata.ViewMetadata) (string, error)
	MaterializedView func(string, *metadata.MaterializedViewMetadata) (string, error)
	Function         func(string, *metadata.FunctionMetadata) (string, error)
	Procedure        func(string, *metadata.ProcedureMetadata) (string, error)
	Sequence         func(string, *metadata.SequenceMetadata) (string, error)
}

// Objects lists the objects of the kinds Object names in database, a
// database of engine e.
func Objects(e engine.Kind, database *metadata.DatabaseSchemaMetadata, renderers Renderers) []*Object {
	d := &describer{engine: e, database: database, renderers: renderers}
	for _, schema := range database.GetSchemas() {
		d.addSchema(schema)
	}
	d.addDatabase()
	return d.objects
}

type describer struct {
	engine    engine.Kind
	database  *metadata.DatabaseSchemaMetadata
	renderers Renderers
	objects   []*Object
}

func (d *describer) add(kind, schema, name string, definition func() string) *Object {
	object := &Object{Kind: kind, Schema: schema, Name: name, Definition: sync.OnceValue(func() string {
		return strings.TrimSpace(definition())
	})}
	d.objects = append(d.objects, object)
	return object
}

// addDatabase lists the objects that belong to the database, not to one of its
// schemas.
func (d *describer) addDatabase() {
	for _, trigger := range d.database.GetEventTriggers() {
		d.add("event trigger", "", trigger.GetName(), func() string {
			definition := trigger.GetDefinition()
			if !trigger.GetEnabled() {
				definition += "\nDISABLED"
			}
			return join(definition, extensionMember(trigger.GetSkipDump()), plainFact("COMMENT", trigger.GetComment()))
		})
	}
	for _, link := range d.database.GetLinkedDatabases() {
		d.add("database link", "", link.GetName(), func() string {
			definition := "DATABASE LINK " + ident(link.GetName())
			if username := link.GetUsername(); username != "" {
				definition += " CONNECT TO " + ident(username)
			}
			if host := link.GetHost(); host != "" {
				definition += " USING " + sqlString(host)
			}
			return definition
		})
	}
	for _, extension := range d.database.GetExtensions() {
		d.add("extension", extension.GetSchema(), extension.GetName(), func() string {
			definition := fmt.Sprintf("EXTENSION %s VERSION %s", qualify(extension.GetSchema(), extension.GetName()), extension.GetVersion())
			return join(definition, plainFact("COMMENT", extension.GetDescription()))
		})
	}
}

func (d *describer) addSchema(s *metadata.SchemaMetadata) {
	schemaName := s.GetName()
	// A schema is an object of its own only when the sync holds its owner, its
	// comment, or that an extension owns it.
	if schemaName != "" && (s.GetOwner() != "" || s.GetComment() != "" || s.GetSkipDump()) {
		d.add(kindSchema, "", schemaName, func() string {
			definition := "SCHEMA " + ident(schemaName)
			if owner := s.GetOwner(); owner != "" {
				definition += " OWNER " + owner
			}
			return join(definition, extensionMember(s.GetSkipDump()), plainFact("COMMENT", s.GetComment()))
		})
	}
	add := func(kind string, object interface{ GetName() string }, definition func() string) *Object {
		return d.add(kind, schemaName, object.GetName(), definition)
	}
	// addMember is add for a kind PostgreSQL marks when an extension owns the
	// object. The renderers do not write the mark, so it follows the
	// definition.
	addMember := func(kind string, object interface {
		GetName() string
		GetSkipDump() bool
	}, definition func() string) *Object {
		return add(kind, object, func() string { return join(definition(), extensionMember(object.GetSkipDump())) })
	}
	owned := make(map[string][]*metadata.SequenceMetadata)
	for _, sequence := range s.GetSequences() {
		if table := sequence.GetOwnerTable(); table != "" {
			owned[table] = append(owned[table], sequence)
		}
	}
	for _, table := range s.GetTables() {
		addMember("table", table, func() string { return d.table(schemaName, table, owned[table.GetName()]) }).Statistics = d.statistics(table)
	}
	for _, table := range s.GetExternalTables() {
		add("external table", table, func() string {
			return join(plainExternalTable(d.engine, schemaName, table), columnComments(table.GetColumns()))
		})
	}
	for _, view := range s.GetViews() {
		addMember("view", view, func() string { return d.view(schemaName, view) })
	}
	for _, view := range s.GetMaterializedViews() {
		addMember("materialized view", view, func() string { return d.materializedView(schemaName, view) })
	}
	for _, function := range s.GetFunctions() {
		addMember("function", function, func() string {
			return routine(schemaName, function, d.renderers.Function)
		}).Signature = function.GetSignature()
	}
	for _, procedure := range s.GetProcedures() {
		addMember("procedure", procedure, func() string {
			return routine(schemaName, procedure, d.renderers.Procedure)
		}).Signature = procedure.GetSignature()
	}
	for _, sequence := range s.GetSequences() {
		addMember("sequence", sequence, func() string {
			return complete(schemaName, sequence, d.renderers.Sequence, plainSequence(schemaName, sequence),
				extra[*metadata.SequenceMetadata]{strip: clearField[*metadata.SequenceMetadata]("comment"), text: plainFact("COMMENT", sequence.GetComment())},
				// The position as of the sync, which the definition does not
				// carry.
				extra[*metadata.SequenceMetadata]{strip: clearField[*metadata.SequenceMetadata]("last_value"), text: plainFact("LAST VALUE AT SYNC", sequence.GetLastValue())},
			)
		})
	}
	for _, pkg := range s.GetPackages() {
		add("package", pkg, pkg.GetDefinition)
	}
	for _, event := range s.GetEvents() {
		add("event", event, func() string {
			context := createdWith("sql_mode", event.GetSqlMode(), "character_set_client", event.GetCharacterSetClient(), "collation_connection", event.GetCollationConnection(), "time_zone", event.GetTimeZone())
			return join(event.GetDefinition(), context, plainFact("COMMENT", event.GetComment()))
		})
	}
	for _, stream := range s.GetStreams() {
		add("stream", stream, func() string {
			// The definition is the stream's DDL, which says neither who owns
			// it nor whether it went stale.
			var stale string
			if stream.GetStale() {
				stale = "STALE: the stream can no longer return the changes since its offset"
			}
			return join(stream.GetDefinition(), plainFact("OWNER", stream.GetOwner()), stale, plainFact("COMMENT", stream.GetComment()))
		})
	}
	for _, task := range s.GetTasks() {
		add("task", task, func() string {
			// The definition is the task's DDL, which says neither who owns
			// it nor whether it is running.
			var state string
			switch task.GetState() {
			case metadata.TaskMetadata_STATE_STARTED:
				state = "STATE: started"
			case metadata.TaskMetadata_STATE_SUSPENDED:
				state = "STATE: suspended"
			default:
			}
			return join(task.GetDefinition(), plainFact("OWNER", task.GetOwner()), state, plainFact("COMMENT", task.GetComment()))
		})
	}
	for _, enum := range s.GetEnumTypes() {
		addMember("enum type", enum, func() string {
			definition := fmt.Sprintf("ENUM TYPE %s: %s", qualify(schemaName, enum.GetName()), list(enum.GetValues(), ", ", sqlString))
			return join(definition, plainFact("COMMENT", enum.GetComment()))
		})
	}
	for _, composite := range s.GetCompositeTypes() {
		addMember("composite type", composite, func() string {
			attributes := list(composite.GetAttributes(), ", ", func(attribute *metadata.CompositeTypeAttribute) string {
				text := ident(attribute.GetName()) + " " + attribute.GetType()
				if collation := attribute.GetCollation(); collation != "" {
					text += " COLLATE " + collation
				}
				return text
			})
			comments := list(composite.GetAttributes(), "\n", func(attribute *metadata.CompositeTypeAttribute) string {
				return plainFact("COMMENT ON ATTRIBUTE "+ident(attribute.GetName()), attribute.GetComment())
			})
			return join(
				fmt.Sprintf("COMPOSITE TYPE %s (%s)", qualify(schemaName, composite.GetName()), attributes),
				plainFact("COMMENT", composite.GetComment())+"\n"+comments,
			)
		})
	}
}

// statistics returns the statistics the sync holds of a table. A value the
// engine's sync reads is shown even when it reads 0. Another value is shown
// only when it is not 0, because 0 is also what an unread value holds.
func (d *describer) statistics(table *metadata.TableMetadata) *Statistics {
	rows, data, index := d.syncedStatistics()
	value := func(synced bool, v int64) *int64 {
		if !synced && v == 0 {
			return nil
		}
		return &v
	}
	statistics := Statistics{
		Rows:       value(rows, table.GetRowCount()),
		DataBytes:  value(data, table.GetDataSize()),
		IndexBytes: value(index, table.GetIndexSize()),
	}
	if statistics == (Statistics{}) {
		return nil
	}
	return &statistics
}

// syncedStatistics reports which table statistics the sync of this database
// reads. Redshift reads the row count and writes 0 for the sizes, and reads
// nothing for a datashare database.
func (d *describer) syncedStatistics() (rows, data, index bool) {
	switch d.engine {
	case engine.Postgres, engine.MySQL, engine.MariaDB, engine.OceanBase, engine.TiDB, engine.StarRocks, engine.Doris, engine.MongoDB:
		return true, true, true
	case engine.Snowflake, engine.ClickHouse, engine.BigQuery, engine.Hive, engine.Elasticsearch:
		return true, true, false
	case engine.Redshift:
		return !d.database.GetDatashare(), false, false
	case engine.MSSQL, engine.Oracle, engine.CockroachDB, engine.DynamoDB:
		return true, false, false
	default:
		return false, false, false
	}
}
