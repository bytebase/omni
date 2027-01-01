package catalog

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"
	plpgsqlparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/plpgsql/parser"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"

	"google.golang.org/protobuf/proto"

	metadatapb "github.com/bytebase/omni/metadata"
)

// MetadataMigrationOptions configures MetadataMigration.
type MetadataMigrationOptions struct {
	// SkipSchemas lists schema names left out of the migration, such as a
	// backup schema.
	SkipSchemas []string
}

// MigrationOpType classifies one statement of a migration.
type MigrationOpType string

// The statements a migration holds.
const (
	OpSetSession      MigrationOpType = "SetSession"
	OpCreateSchema    MigrationOpType = "CreateSchema"
	OpDropSchema      MigrationOpType = "DropSchema"
	OpCreateExtension MigrationOpType = "CreateExtension"
	OpDropExtension   MigrationOpType = "DropExtension"
	OpCreateType      MigrationOpType = "CreateType"
	OpDropType        MigrationOpType = "DropType"
	OpAlterType       MigrationOpType = "AlterType"
	OpCreateSequence  MigrationOpType = "CreateSequence"
	OpDropSequence    MigrationOpType = "DropSequence"
	OpAlterSequence   MigrationOpType = "AlterSequence"
	OpCreateTable     MigrationOpType = "CreateTable"
	OpDropTable       MigrationOpType = "DropTable"
	OpAddColumn       MigrationOpType = "AddColumn"
	OpDropColumn      MigrationOpType = "DropColumn"
	OpAlterColumn     MigrationOpType = "AlterColumn"
	OpAlterTable      MigrationOpType = "AlterTable"
	OpAddConstraint   MigrationOpType = "AddConstraint"
	OpDropConstraint  MigrationOpType = "DropConstraint"
	OpCreateIndex     MigrationOpType = "CreateIndex"
	OpDropIndex       MigrationOpType = "DropIndex"
	OpCreateView      MigrationOpType = "CreateView"
	OpDropView        MigrationOpType = "DropView"
	OpCreateFunction  MigrationOpType = "CreateFunction"
	OpDropFunction    MigrationOpType = "DropFunction"
	OpAlterFunction   MigrationOpType = "AlterFunction"
	OpCreatePolicy    MigrationOpType = "CreatePolicy"
	OpDropPolicy      MigrationOpType = "DropPolicy"
	OpCreateTrigger   MigrationOpType = "CreateTrigger"
	OpDropTrigger     MigrationOpType = "DropTrigger"
	OpComment         MigrationOpType = "Comment"
)

// MigrationOp is one statement of a migration. ParentObject names the table
// of a column, constraint, index, policy or trigger.
type MigrationOp struct {
	Type         MigrationOpType
	SchemaName   string
	ObjectName   string
	ParentObject string
	SQL          string
}

// MigrationPlan is a migration's statements in the order they run.
type MigrationPlan struct {
	Ops []MigrationOp
}

// SQL returns the statements joined with ";\n".
func (p *MigrationPlan) SQL() string {
	if p == nil || len(p.Ops) == 0 {
		return ""
	}
	parts := make([]string, len(p.Ops))
	for i, op := range p.Ops {
		parts[i] = op.SQL
	}
	return strings.Join(parts, ";\n")
}

// MetadataMigration generates the migration from one synced CockroachDB
// snapshot to another.
func MetadataMigration(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, opts MetadataMigrationOptions) (string, error) {
	plan, err := MetadataMigrationPlan(oldMeta, newMeta, opts)
	if err != nil {
		return "", err
	}
	return plan.SQL(), nil
}

// MetadataMigrationPlan is MetadataMigration's plan. It compares the two
// snapshots object by object, each in the form the definitions render, so
// two databases of different names compare equal where their objects do.
//
// The statements run in phases: the session settings the rest need; triggers,
// policies, foreign keys, the views a change rebuilds and the indexes and
// checks that change are dropped first; then removed tables, columns,
// routines, sequences, types and schemas; then new schemas, types and
// sequences, the columns of kept tables, and new tables, views and routines
// in dependency order; then indexes, checks, foreign keys, policies, triggers
// and comments.
func MetadataMigrationPlan(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, opts MetadataMigrationOptions) (*MigrationPlan, error) {
	skip := make(map[string]bool)
	for _, name := range opts.SkipSchemas {
		skip[name] = true
	}
	d := &differ{
		from: newSnapshot(oldMeta, skip),
		to:   newSnapshot(newMeta, skip),
	}
	if err := d.diff(); err != nil {
		return nil, err
	}
	var ops []MigrationOp
	for _, phase := range d.phases {
		ops = append(ops, phase...)
	}
	return &MigrationPlan{Ops: ops}, nil
}

// snapshot is one side of a migration, its schemas keyed by name.
type snapshot struct {
	meta     *metadatapb.DatabaseSchemaMetadata
	database string
	schemas  []*metadatapb.SchemaMetadata
	byName   map[string]*metadatapb.SchemaMetadata
}

func newSnapshot(meta *metadatapb.DatabaseSchemaMetadata, skip map[string]bool) *snapshot {
	s := &snapshot{meta: meta, byName: make(map[string]*metadatapb.SchemaMetadata)}
	if meta == nil {
		s.meta = &metadatapb.DatabaseSchemaMetadata{}
		return s
	}
	s.database = meta.Name
	for _, schema := range meta.Schemas {
		if skip[schema.Name] || schema.SkipDump {
			continue
		}
		s.schemas = append(s.schemas, schema)
		s.byName[schema.Name] = schema
	}
	return s
}

func (s *snapshot) table(schema, name string) *metadatapb.TableMetadata {
	for _, t := range s.byName[schema].GetTables() {
		if t.Name == name {
			return t
		}
	}
	return nil
}

// phase indexes: the order the statements run in.
const (
	phaseSession = iota
	phaseDropGuards
	phaseDetachDefaults
	phaseDropForeignKeys
	phaseDropIndexes
	phaseDropObjects
	phaseDropColumns
	phaseDropSequences
	phaseDropTypes
	phaseCreateSchemas
	phaseCreateTypes
	phaseCreateSequences
	phaseAlterTables
	phaseCreateObjects
	phaseLateColumns
	phaseRefreshViews
	phaseLateDropTypes
	phaseDropSchemas
	phaseCreateIndexes
	phaseAddForeignKeys
	phaseCreateGuards
	phaseComments
	phaseCount
)

type differ struct {
	from, to *snapshot
	phases   [phaseCount][]MigrationOp
	// rebuilt holds the views and materialized views a change drops and
	// creates again, keyed by object ID.
	rebuilt map[string]bool
	// newRoutines holds the names, bare and schema-qualified, of the routines
	// the target adds.
	newRoutines map[string]bool
	// droppedRoutines holds the names, bare and schema-qualified, of the
	// source routines the migration drops: removed, or recreated.
	droppedRoutines map[string]bool
	// recreated holds the routines, by object ID, that are dropped and
	// created again rather than replaced in place.
	recreated map[string]bool
	// backfilled holds the tables, by object ID, whose new columns an UPDATE
	// fills after views are created.
	backfilled map[string]bool
	// r renders the target's objects; its types are both sides'.
	r renderer
	// drops holds the views, routines and tables the migration drops, by
	// object ID, which orderDrops puts in dependency order.
	drops map[string]*dropNode
	// cascaded holds the foreign keys cascadedForeignKeys returns.
	cascaded map[string]bool
	// droppedSequences holds, by sequenceKey, the sequences
	// the target removes.
	droppedSequences map[string]bool
	// newIdentities holds, by sequenceKey, the sequences of the
	// identities the target adds, which their columns create.
	newIdentities map[string]bool
	// keptRenames holds, by schema, the renames of kept identities'
	// sequences, which renameKeptIdentities orders, and addedIdentities the
	// sequences, by sequenceKey, of the identities added to kept tables so far.
	keptRenames     map[string][][2]string
	addedIdentities map[string]bool
	// settings holds the session settings the statements need, and updated the
	// kept tables, by object ID, an UPDATE fills a column of.
	settings map[string]bool
	updated  map[string]bool
}

func (d *differ) add(phase int, op MigrationOp) {
	d.phases[phase] = append(d.phases[phase], op)
}

func (d *differ) diff() error {
	d.r = newRenderer(d.to.database, append(slices.Clone(d.to.schemas), d.from.schemas...))
	d.diffSchemas()
	d.diffExtensions()
	if err := d.diffTypes(); err != nil {
		return err
	}
	if err := d.diffSequences(); err != nil {
		return err
	}
	d.settings, d.updated = make(map[string]bool), make(map[string]bool)
	d.rebuilt = d.rebuiltViews()
	d.newRoutines = make(map[string]bool)
	for _, schema := range d.to.schemas {
		for _, function := range schema.Functions {
			if findFunction(d.from.byName[schema.Name], metadataFuncIdentity(function)) == nil {
				d.newRoutines[function.Name] = true
				d.newRoutines[schema.Name+"."+function.Name] = true
			}
		}
	}
	d.planRoutines()
	d.keptRenames, d.addedIdentities = make(map[string][][2]string), make(map[string]bool)
	if err := d.diffTables(); err != nil {
		return err
	}
	d.renameKeptIdentities()
	d.diffViews()
	d.diffRoutines()
	d.orderDrops()
	d.createObjects()
	d.diffGuards()
	for _, setting := range slices.Sorted(maps.Keys(d.settings)) {
		d.add(phaseSession, MigrationOp{Type: OpSetSession, SQL: setting})
	}
	return nil
}

func (d *differ) diffSchemas() {
	for _, schema := range d.from.schemas {
		if d.to.byName[schema.Name] == nil && schema.Name != "public" {
			d.add(phaseDropSchemas, MigrationOp{Type: OpDropSchema, ObjectName: schema.Name,
				SQL: "DROP SCHEMA " + quoteIdent(schema.Name)})
		}
	}
	for _, schema := range d.to.schemas {
		old := d.from.byName[schema.Name]
		if old == nil && schema.Name != "public" {
			d.add(phaseCreateSchemas, MigrationOp{Type: OpCreateSchema, ObjectName: schema.Name,
				SQL: "CREATE SCHEMA " + quoteIdent(schema.Name)})
		}
		if old.GetComment() != schema.Comment {
			d.comment(schema.Name, schema.Name, "", "SCHEMA "+quoteIdent(schema.Name), schema.Comment)
		}
	}
}

func (d *differ) diffExtensions() {
	names := func(meta *metadatapb.DatabaseSchemaMetadata) map[string]*metadatapb.ExtensionMetadata {
		m := make(map[string]*metadatapb.ExtensionMetadata)
		for _, extension := range meta.Extensions {
			m[extension.Name] = extension
		}
		return m
	}
	from, to := names(d.from.meta), names(d.to.meta)
	for _, extension := range d.from.meta.Extensions {
		if to[extension.Name] == nil {
			d.add(phaseDropTypes, MigrationOp{Type: OpDropExtension, ObjectName: extension.Name,
				SQL: "DROP EXTENSION " + quoteIdent(extension.Name)})
		}
	}
	for _, extension := range d.to.meta.Extensions {
		if from[extension.Name] == nil {
			var buf strings.Builder
			writeExtension(&buf, extension)
			d.add(phaseCreateSchemas, MigrationOp{Type: OpCreateExtension, ObjectName: extension.Name, SQL: statement(buf.String())})
		}
	}
}

func (d *differ) diffTypes() error {
	// Types drop dependents first: a composite type before the types its
	// attributes use.
	dropped := make(map[string]int)
	for _, schema := range d.from.schemas {
		for _, t := range collectTypes([]*metadatapb.SchemaMetadata{schema}, false) {
			old := d.toType(schema.Name, t)
			switch {
			case old == nil:
				// A removed type goes once the kept columns using it are
				// converted away.
				dropped[getObjectID(schema.Name, t.name())] = phaseLateDropTypes
			case (t.enum == nil || old.enum == nil) && d.typeDefinition(*old) != d.typeDefinition(t):
				// A changed composite goes early, to be created again, which a
				// kept column of the type would stop.
				if column := d.keptColumnOfType(schema.Name, t.name()); column != "" {
					return fmt.Errorf("composite type %s.%s changes while column %s uses it; CockroachDB cannot alter a composite type in place", schema.Name, t.name(), column)
				}
				dropped[getObjectID(schema.Name, t.name())] = phaseDropTypes
			}
		}
	}
	all := collectTypes(d.from.schemas, false)
	for i := len(all) - 1; i >= 0; i-- {
		t := all[i]
		if phase, ok := dropped[getObjectID(t.schema, t.name())]; ok {
			d.add(phase, MigrationOp{Type: OpDropType, SchemaName: t.schema, ObjectName: t.name(),
				SQL: fmt.Sprintf("DROP TYPE %s.%s", quoteIdent(t.schema), quoteIdent(t.name()))})
		}
	}
	var created []qualifiedType
	for _, schema := range d.to.schemas {
		for _, t := range collectTypes([]*metadatapb.SchemaMetadata{schema}, false) {
			old := d.fromType(schema.Name, t)
			switch {
			case old == nil:
				created = append(created, t)
			case t.enum != nil && old.enum != nil:
				if err := d.alterEnum(schema.Name, old.enum, t.enum); err != nil {
					return err
				}
			case d.typeDefinition(*old) != d.typeDefinition(t):
				// A composite type has no ALTER that CockroachDB supports:
				// it was dropped above and is created again.
				created = append(created, t)
			}
			oldComment := ""
			if old != nil {
				oldComment = typeComment(*old)
			}
			if typeComment(t) != oldComment {
				d.comment(schema.Name, t.name(), "", fmt.Sprintf("TYPE %s.%s", quoteIdent(schema.Name), quoteIdent(t.name())), typeComment(t))
			}
		}
	}
	for _, t := range orderTypes(created) {
		d.add(phaseCreateTypes, MigrationOp{Type: OpCreateType, SchemaName: t.schema, ObjectName: t.name(), SQL: d.typeDefinition(t)})
	}
	return nil
}

// keptColumnOfType names a column of a table, or an attribute of a composite
// type, both snapshots hold whose type is schema.name, or returns "".
func (d *differ) keptColumnOfType(schema, name string) string {
	typeName := schema + "." + name
	for _, s := range d.from.schemas {
		for _, table := range s.Tables {
			if d.to.table(s.Name, table.Name) == nil {
				continue
			}
			for _, column := range table.Columns {
				if column.Type == typeName || column.Type == typeName+"[]" {
					return s.Name + "." + table.Name + "." + column.Name
				}
			}
		}
		// A kept composite type over it holds it too, though CockroachDB
		// v25.2 refuses a composite type over a user-defined type.
		for _, composite := range s.CompositeTypes {
			if composite.Name == name && s.Name == schema || findType(d.to.byName[s.Name], qualifiedType{composite: composite}) == nil {
				continue
			}
			for _, attribute := range composite.Attributes {
				if attribute.Type == typeName || attribute.Type == typeName+"[]" {
					return s.Name + "." + composite.Name + "." + attribute.Name
				}
			}
		}
	}
	return ""
}

func (d *differ) fromType(schema string, t qualifiedType) *qualifiedType {
	return findType(d.from.byName[schema], t)
}

func (d *differ) toType(schema string, t qualifiedType) *qualifiedType {
	return findType(d.to.byName[schema], t)
}

func findType(schema *metadatapb.SchemaMetadata, t qualifiedType) *qualifiedType {
	if schema == nil {
		return nil
	}
	for _, candidate := range collectTypes([]*metadatapb.SchemaMetadata{schema}, false) {
		if candidate.name() == t.name() {
			return &candidate
		}
	}
	return nil
}

func (d *differ) typeDefinition(t qualifiedType) string {
	var buf strings.Builder
	if t.enum != nil {
		writeEnum(&buf, t.schema, t.enum)
	} else {
		d.r.writeCompositeType(&buf, t.schema, t.composite)
	}
	return buf.String()
}

func typeComment(t qualifiedType) string {
	if t.enum != nil {
		return t.enum.Comment
	}
	return t.composite.Comment
}

// alterEnum adds and drops an enum's values in place. Values both sides hold
// must keep their order; CockroachDB cannot reorder them.
func (d *differ) alterEnum(schema string, old, new *metadatapb.EnumTypeMetadata) error {
	name := fmt.Sprintf("%s.%s", quoteIdent(schema), quoteIdent(new.Name))
	var kept []string
	for _, value := range old.Values {
		if slices.Contains(new.Values, value) {
			kept = append(kept, value)
		} else {
			// A value goes once kept defaults have stopped using it.
			d.add(phaseLateDropTypes, MigrationOp{Type: OpAlterType, SchemaName: schema, ObjectName: new.Name,
				SQL: fmt.Sprintf("ALTER TYPE %s DROP VALUE '%s'", name, escapeSingleQuote(value))})
		}
	}
	var common []string
	for _, value := range new.Values {
		if slices.Contains(old.Values, value) {
			common = append(common, value)
		}
	}
	if !slices.Equal(kept, common) {
		return fmt.Errorf("enum %s.%s reorders its values, which CockroachDB cannot do in place", schema, new.Name)
	}
	// Each value is placed after the one before it, which is kept or was
	// added just before; leading values go before the first kept value.
	for i, value := range new.Values {
		if slices.Contains(old.Values, value) {
			continue
		}
		position := ""
		if i > 0 {
			position = fmt.Sprintf(" AFTER '%s'", escapeSingleQuote(new.Values[i-1]))
		} else if len(common) > 0 {
			position = fmt.Sprintf(" BEFORE '%s'", escapeSingleQuote(common[0]))
		}
		d.add(phaseCreateTypes, MigrationOp{Type: OpAlterType, SchemaName: schema, ObjectName: new.Name,
			SQL: fmt.Sprintf("ALTER TYPE %s ADD VALUE '%s'%s", name, escapeSingleQuote(value), position)})
	}
	return nil
}

func (d *differ) diffSequences() error {
	// An identity column's sequence comes and goes with its identity, and
	// the column states its options.
	d.droppedSequences = make(map[string]bool)
	d.newIdentities = make(map[string]bool)
	for _, schema := range d.to.schemas {
		for _, sequence := range schema.Sequences {
			if !isIdentitySequence(schema, sequence) {
				continue
			}
			var old *metadatapb.ColumnMetadata
			if table := d.from.table(schema.Name, sequence.OwnerTable); table != nil {
				old = findColumn(table, sequence.OwnerColumn)
			}
			if old == nil || old.IdentityGeneration == metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
				d.newIdentities[sequenceKey(schema.Name, sequence.Name)] = true
			}
		}
	}
	for _, schema := range d.from.schemas {
		for _, sequence := range schema.Sequences {
			if isIdentitySequence(schema, sequence) {
				// It goes with its column or table, after what calls it lets
				// go, unless the target keeps an identity's sequence of its
				// name.
				if target := findSequence(d.to.byName[schema.Name], sequence.Name); target == nil || !isIdentitySequence(d.to.byName[schema.Name], target) ||
					target.OwnerTable != sequence.OwnerTable || target.OwnerColumn != sequence.OwnerColumn {
					d.droppedSequences[sequenceKey(schema.Name, sequence.Name)] = true
				}
				continue
			}
			if target := findSequence(d.to.byName[schema.Name], sequence.Name); target == nil || isIdentitySequence(d.to.byName[schema.Name], target) {
				d.droppedSequences[sequenceKey(schema.Name, sequence.Name)] = true
				// IF EXISTS: dropping the column or table that owns a
				// sequence drops the sequence with it.
				d.add(phaseDropSequences, MigrationOp{Type: OpDropSequence, SchemaName: schema.Name, ObjectName: sequence.Name,
					SQL: fmt.Sprintf("DROP SEQUENCE IF EXISTS %s.%s", quoteIdent(schema.Name), quoteIdent(sequence.Name))})
			}
		}
	}
	for _, schema := range d.to.schemas {
		for _, sequence := range schema.Sequences {
			if isIdentitySequence(schema, sequence) {
				continue
			}
			old := findSequence(d.from.byName[schema.Name], sequence.Name)
			if old != nil && isIdentitySequence(d.from.byName[schema.Name], old) {
				old = nil
			}
			name := quoteIdent(schema.Name) + "." + quoteIdent(sequence.Name)
			oldOwner, newOwner := "", ""
			if old != nil && old.OwnerTable != "" && old.OwnerColumn != "" {
				oldOwner = old.OwnerTable + "." + old.OwnerColumn
			}
			if sequence.OwnerTable != "" && sequence.OwnerColumn != "" {
				newOwner = sequence.OwnerTable + "." + sequence.OwnerColumn
			}
			if oldOwner != newOwner {
				// The old owner lets go first, since dropping it would drop the
				// sequence; the new one takes it once its column exists.
				if oldOwner != "" {
					d.add(phaseDetachDefaults, MigrationOp{Type: OpAlterSequence, SchemaName: schema.Name, ObjectName: sequence.Name,
						SQL: "ALTER SEQUENCE " + name + " OWNED BY NONE"})
				}
				if newOwner != "" {
					d.add(phaseCreateIndexes, MigrationOp{Type: OpAlterSequence, SchemaName: schema.Name, ObjectName: sequence.Name,
						SQL: fmt.Sprintf("ALTER SEQUENCE %s OWNED BY %s.%s.%s", name, quoteIdent(schema.Name), quoteIdent(sequence.OwnerTable), quoteIdent(sequence.OwnerColumn))})
				}
			}
			if old == nil {
				var buf strings.Builder
				writeCreateSequence(&buf, schema.Name, sequence)
				d.add(phaseCreateSequences, MigrationOp{Type: OpCreateSequence, SchemaName: schema.Name, ObjectName: sequence.Name, SQL: statement(buf.String())})
				continue
			}
			if isVirtualSequence(old) && !isVirtualSequence(sequence) {
				return virtualKept(schema.Name, sequence.Name)
			}
			var clauses []string
			for _, c := range [][3]string{
				{"AS", old.DataType, sequence.DataType},
				{"INCREMENT BY", old.Increment, sequence.Increment},
				{"MINVALUE", old.MinValue, sequence.MinValue},
				{"MAXVALUE", old.MaxValue, sequence.MaxValue},
				{"START WITH", old.Start, sequence.Start},
				// CockroachDB states the default cache, 1, by leaving it out.
				{"CACHE", cacheSize(old.CacheSize), cacheSize(sequence.CacheSize)},
			} {
				if c[1] != c[2] && c[2] != "" {
					clauses = append(clauses, c[0]+" "+c[2])
				}
			}
			if old.Cycle != sequence.Cycle {
				if sequence.Cycle {
					clauses = append(clauses, "CYCLE")
				} else {
					clauses = append(clauses, "NO CYCLE")
				}
			}
			clauses = append(clauses, nodeOptions(old, sequence)...)
			if len(clauses) > 0 {
				d.add(phaseCreateSequences, MigrationOp{Type: OpAlterSequence, SchemaName: schema.Name, ObjectName: sequence.Name,
					SQL: fmt.Sprintf("ALTER SEQUENCE %s.%s %s", quoteIdent(schema.Name), quoteIdent(sequence.Name), strings.Join(clauses, " "))})
			}
		}
	}
	return nil
}

// nodeOptions returns the options only ALTER SEQUENCE takes, an identity's
// sequence included, that move a sequence from old to new. A session's cache
// comes before a node's, so a sequence with one states none.
func nodeOptions(old, new *metadatapb.SequenceMetadata) []string {
	var options []string
	if nodeCache(old) != nodeCache(new) && cacheSize(new.CacheSize) == "1" {
		options = append(options, nodeCache(new))
	}
	if isVirtualSequence(new) && !isVirtualSequence(old) {
		options = append(options, virtualClause)
	}
	return options
}

const (
	nodeCachePrefix = "PER NODE CACHE "
	virtualClause   = "VIRTUAL"
)

// nodeCache returns the PER NODE CACHE of a sequence, which is 1 by default.
func nodeCache(sequence *metadatapb.SequenceMetadata) string {
	for _, clause := range sequence.Clauses {
		if strings.HasPrefix(clause, nodeCachePrefix) {
			return clause
		}
	}
	return nodeCachePrefix + "1"
}

// withoutNodeCache returns the clauses of a sequence but for its PER NODE CACHE.
func withoutNodeCache(sequence *metadatapb.SequenceMetadata) []string {
	return slices.DeleteFunc(slices.Clone(sequence.Clauses), func(clause string) bool { return strings.HasPrefix(clause, nodeCachePrefix) })
}

func isVirtualSequence(sequence *metadatapb.SequenceMetadata) bool {
	return slices.Contains(sequence.Clauses, virtualClause)
}

func virtualKept(schema, sequence string) error {
	return fmt.Errorf("sequence %s.%s stops being VIRTUAL, which CockroachDB cannot do", schema, sequence)
}

func cacheSize(size string) string {
	if size == "" {
		return "1"
	}
	return size
}

func findSequence(schema *metadatapb.SchemaMetadata, name string) *metadatapb.SequenceMetadata {
	for _, sequence := range schema.GetSequences() {
		if sequence.Name == name {
			return sequence
		}
	}
	return nil
}

// rebuiltViews returns the source views and materialized views a change drops
// and creates again: those whose definition changes, those reading a column
// that is dropped or changes type (any column, for a dependency that names
// none), and those reading a view rebuilt or dropped.
func (d *differ) rebuiltViews() map[string]bool {
	changedColumns := make(map[string]bool) // schema\x00table\x00column
	changedNames := make(map[string]map[string]bool)
	dropped := make(map[string]bool) // relation IDs dropped
	for _, schema := range d.from.schemas {
		for _, table := range schema.Tables {
			target := d.to.table(schema.Name, table.Name)
			if target == nil {
				dropped[getObjectID(schema.Name, table.Name)] = true
				continue
			}
			for _, column := range table.Columns {
				newColumn := findColumn(target, column.Name)
				if newColumn == nil || columnType(newColumn.Type) != columnType(column.Type) || newColumn.Collation != column.Collation {
					changedColumns[getObjectID(schema.Name, table.Name)+objectIDSeparator+column.Name] = true
					// A dependency loaded from SDL names no column.
					changedColumns[getObjectID(schema.Name, table.Name)+objectIDSeparator] = true
					id := getObjectID(schema.Name, table.Name)
					if changedNames[id] == nil {
						changedNames[id] = make(map[string]bool)
					}
					changedNames[id][column.Name] = true
				}
			}
		}
	}
	type relation struct {
		id    string
		deps  []*metadatapb.DependencyColumn
		same  bool
		query string
	}
	var relations []relation
	for _, schema := range d.from.schemas {
		for _, view := range schema.Views {
			target := findView(d.to.byName[schema.Name], view.Name)
			same := target != nil && queryKey(target.Definition, d.to.database) == queryKey(view.Definition, d.from.database) && sameColumnNames(view.Columns, target.Columns)
			relations = append(relations, relation{getObjectID(schema.Name, view.Name), view.DependencyColumns, same, view.Definition})
			if target == nil {
				dropped[getObjectID(schema.Name, view.Name)] = true
			}
		}
		for _, view := range schema.MaterializedViews {
			target := findMaterializedView(d.to.byName[schema.Name], view.Name)
			same := target != nil && queryKey(target.Definition, d.to.database) == queryKey(view.Definition, d.from.database) && sameColumnNames(view.Columns, target.Columns)
			relations = append(relations, relation{getObjectID(schema.Name, view.Name), view.DependencyColumns, same, view.Definition})
			if target == nil {
				dropped[getObjectID(schema.Name, view.Name)] = true
			}
		}
	}
	rebuilt := make(map[string]bool)
	for changed := true; changed; {
		changed = false
		for _, r := range relations {
			if rebuilt[r.id] || dropped[r.id] {
				continue
			}
			// A view calling a sequence that goes is dropped before it.
			need := !r.same || slices.ContainsFunc(sequenceCalls(r.query), func(name string) bool { return d.droppedSequences[name] })
			// The relations a query reads without naming a column have no
			// dependency row of their own.
			for _, relationID := range queryRelations(r.query) {
				need = need || dropped[relationID] || rebuilt[relationID]
			}
			for _, dep := range r.deps {
				relationID := getObjectID(dep.Schema, dep.Table)
				if dropped[relationID] || rebuilt[relationID] {
					need = true
				}
				if dep.Column != "" {
					need = need || changedColumns[relationID+objectIDSeparator+dep.Column]
					continue
				}
				// A dependency loaded from SDL names no column: the view
				// is rebuilt when a changed column's name is a word of
				// its query, or when it reads every column.
				if changedColumns[relationID+objectIDSeparator] {
					words, star := identifiers(r.query)
					need = need || star
					for column := range changedNames[relationID] {
						need = need || words[column]
					}
				}
			}
			if need {
				rebuilt[r.id] = true
				changed = true
			}
		}
	}
	return rebuilt
}

// sameColumnNames reports whether two views name the same output columns,
// where both state them.
func sameColumnNames(a, b []*metadatapb.ColumnMetadata) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	return slices.EqualFunc(a, b, func(x, y *metadatapb.ColumnMetadata) bool { return x.Name == y.Name })
}

func findColumn(table *metadatapb.TableMetadata, name string) *metadatapb.ColumnMetadata {
	for _, column := range table.GetColumns() {
		if column.Name == name {
			return column
		}
	}
	return nil
}

func findView(schema *metadatapb.SchemaMetadata, name string) *metadatapb.ViewMetadata {
	for _, view := range schema.GetViews() {
		if view.Name == name {
			return view
		}
	}
	return nil
}

func findMaterializedView(schema *metadatapb.SchemaMetadata, name string) *metadatapb.MaterializedViewMetadata {
	for _, view := range schema.GetMaterializedViews() {
		if view.Name == name {
			return view
		}
	}
	return nil
}

// cascadedForeignKeys returns the source foreign keys, by schema, table and
// name, that reference the key columns of a unique index, unique constraint or
// primary key the migration drops.
// The index drops with CASCADE, which takes such a key with it, so the key is
// dropped and added again like a changed one.
func (d *differ) cascadedForeignKeys() map[string]bool {
	dropped := make(map[string]bool) // schema\x00table\x00sorted key columns
	for _, schema := range d.from.schemas {
		for _, table := range schema.Tables {
			target := d.to.table(schema.Name, table.Name)
			if target == nil {
				continue
			}
			// A primary key being replaced is dropped like an index: a foreign
			// key referencing it is detached, then added again once the
			// target's supporting index exists.
			_, oldPrimary, _ := tableShape(table)
			_, newPrimary, _ := tableShape(target)
			if oldPrimary != nil && (newPrimary == nil || primaryKeyClause(oldPrimary) != primaryKeyClause(newPrimary)) {
				dropped[getObjectID(schema.Name, table.Name)+objectIDSeparator+columnSet(oldPrimary.Expressions)] = true
			}
			for _, index := range table.Indexes {
				if !index.Unique || index.Primary {
					continue
				}
				var newIndex *metadatapb.IndexMetadata
				for _, candidate := range target.Indexes {
					if candidate.Name == index.Name {
						newIndex = candidate
					}
				}
				if newIndex == nil || newIndex.Primary || !sameIndex(schema.Name, table.Name, newIndex, index, columnTypes(target.Columns)) || indexReads(index, retypedColumns(table, target)) {
					dropped[getObjectID(schema.Name, table.Name)+objectIDSeparator+columnSet(index.Expressions)] = true
				}
			}
		}
	}
	cascaded := make(map[string]bool)
	for _, schema := range d.from.schemas {
		for _, table := range schema.Tables {
			for _, fk := range table.ForeignKeys {
				// An index states its key quoted, and a foreign key its columns bare.
				keys := make([]string, len(fk.ReferencedColumns))
				for i, column := range fk.ReferencedColumns {
					keys[i] = tree.NameString(column)
				}
				if dropped[getObjectID(fk.ReferencedSchema, fk.ReferencedTable)+objectIDSeparator+columnSet(keys)] {
					cascaded[getObjectID(schema.Name, table.Name)+objectIDSeparator+fk.Name] = true
				}
			}
		}
	}
	return cascaded
}

func columnSet(columns []string) string {
	sorted := slices.Clone(columns)
	slices.Sort(sorted)
	return strings.Join(sorted, objectIDSeparator)
}

func (d *differ) diffTables() error {
	d.cascaded = d.cascadedForeignKeys()
	for _, schema := range d.from.schemas {
		for _, table := range schema.Tables {
			target := d.to.table(schema.Name, table.Name)
			for _, fk := range table.ForeignKeys {
				var newFK *metadatapb.ForeignKeyMetadata
				if target != nil {
					newFK = findForeignKey(target, fk.Name)
				}
				if newFK == nil || foreignKeyClause(newFK) != foreignKeyClause(fk) || d.cascaded[getObjectID(schema.Name, table.Name)+objectIDSeparator+fk.Name] {
					d.add(phaseDropForeignKeys, MigrationOp{Type: OpDropConstraint, SchemaName: schema.Name, ObjectName: fk.Name, ParentObject: table.Name,
						SQL: fmt.Sprintf("ALTER TABLE %s.%s DROP CONSTRAINT %s", quoteIdent(schema.Name), quoteIdent(table.Name), quoteIdent(fk.Name))})
				}
			}
			if target == nil {
				var calls []string
				for _, column := range table.Columns {
					for _, call := range expressionCalls(column.Default) {
						calls = append(calls, fmt.Sprintf("%s%d:%s", callPrefix, call.args, call.name))
					}
				}
				for _, check := range table.CheckConstraints {
					for _, call := range expressionCalls(check.Expression) {
						calls = append(calls, fmt.Sprintf("%s%d:%s", callPrefix, call.args, call.name))
					}
				}
				d.addDrop(getObjectID(schema.Name, table.Name), MigrationOp{Type: OpDropTable, SchemaName: schema.Name, ObjectName: table.Name,
					SQL: fmt.Sprintf("DROP TABLE %s.%s", quoteIdent(schema.Name), quoteIdent(table.Name))}, calls)
			}
		}
	}
	for _, schema := range d.to.schemas {
		for _, table := range schema.Tables {
			old := d.from.table(schema.Name, table.Name)
			if old == nil {
				// New tables are created with the other new objects.
				for _, fk := range table.ForeignKeys {
					d.addForeignKey(schema.Name, table.Name, fk)
				}
				continue
			}
			if err := d.alterTable(schema.Name, old, table); err != nil {
				return err
			}
		}
	}
	return nil
}

func findForeignKey(table *metadatapb.TableMetadata, name string) *metadatapb.ForeignKeyMetadata {
	for _, fk := range table.ForeignKeys {
		if fk.Name == name {
			return fk
		}
	}
	return nil
}

// foreignKeyClause is a foreign key's definition for comparison, without
// whether it is validated, which SDL does not declare.
func foreignKeyClause(fk *metadatapb.ForeignKeyMetadata) string {
	fk = proto.CloneOf(fk)
	fk.NotValidated = false
	var buf strings.Builder
	writeForeignKey(&buf, "", "", fk)
	return buf.String()
}

func (d *differ) addForeignKey(schema, table string, fk *metadatapb.ForeignKeyMetadata) {
	var buf strings.Builder
	writeForeignKey(&buf, schema, table, fk)
	d.add(phaseAddForeignKeys, MigrationOp{Type: OpAddConstraint, SchemaName: schema, ObjectName: fk.Name, ParentObject: table, SQL: statement(buf.String())})
	if fk.Comment != "" {
		d.constraintComment(schema, table, fk.Name, fk.Comment)
	}
}

// alterTable changes a kept table's columns, key, checks, indexes, foreign
// keys and comments from old to new.
func (d *differ) alterTable(schema string, old, new *metadatapb.TableMetadata) error {
	name := fmt.Sprintf("%s.%s", quoteIdent(schema), quoteIdent(new.Name))
	keepKey := holdsFirstFamily(old) || holdsFirstFamily(new)
	oldColumns, oldPrimary, oldChecks := tableShapeKeeping(old, keepKey)
	newColumns, newPrimary, newChecks := tableShapeKeeping(new, keepKey)
	alter := func(phase int, typ MigrationOpType, object, sql string) {
		d.add(phase, MigrationOp{Type: typ, SchemaName: schema, ObjectName: object, ParentObject: new.Name, SQL: "ALTER TABLE " + name + " " + sql})
	}
	// A column of a primary key that changes is dropped after the columns
	// are added, so its family is still there for them.
	late := make(map[string]bool)
	if oldPrimary != nil && (newPrimary == nil || primaryKeyClause(oldPrimary) != primaryKeyClause(newPrimary)) {
		for _, column := range oldPrimary.Expressions {
			late[column] = findColumnIn(newColumns, column) == nil
		}
	}
	families, err := familyChanges(oldColumns, newColumns, late, tableFamilies(old, oldColumns), tableFamilies(new, newColumns))
	if err != nil {
		return fmt.Errorf("table %s.%s: %w", schema, new.Name, err)
	}

	// Checks and indexes that go or change are dropped before the columns
	// they read, and so are those reading a column whose type changes, which
	// CockroachDB cannot convert under them; they are added again after.
	retyped := retypedColumns(old, new)
	for _, check := range oldChecks {
		if c := findCheck(newChecks, check.Name); c == nil || exprKey(c.Expression, columnTypes(newColumns)) != exprKey(check.Expression, columnTypes(oldColumns)) || textReads(check.Expression, retyped) || d.callsDropped(check.Expression) {
			alter(phaseDropIndexes, OpDropConstraint, check.Name, "DROP CONSTRAINT "+quoteIdent(check.Name))
		}
	}
	d.diffIndexes(schema, new.Name, old.Indexes, new.Indexes, retyped, columnTypes(new.Columns))

	oldKey, newKey := "", ""
	if oldPrimary != nil {
		oldKey = primaryKeyClause(oldPrimary)
	}
	if newPrimary != nil {
		newKey = primaryKeyClause(newPrimary)
	}
	// A column of a primary key that changes is dropped once the new key is
	// in place.
	// A computed column goes before the columns its expression reads.
	var afterKey, relaxAfterKey []string
	var backfills []*metadatapb.ColumnMetadata
	keyPhase := phaseAlterTables
	dropOrder := slices.Clone(oldColumns)
	slices.SortStableFunc(dropOrder, func(a, b *metadatapb.ColumnMetadata) int {
		return boolOrder(b.Generation != nil) - boolOrder(a.Generation != nil)
	})
	for _, column := range dropOrder {
		if findColumnIn(newColumns, column.Name) != nil {
			continue
		}
		// A dropped column's default calling a dropped routine or sequence is
		// detached first: routines and sequences may drop before the column,
		// which waits for a key replacement when the key holds it.
		detach := false
		for _, name := range calledFunctions(column.Default) {
			detach = detach || d.droppedRoutines[name]
		}
		for _, name := range usedSequences(column.Default) {
			detach = detach || d.droppedSequences[name]
		}
		if detach {
			alter(phaseDetachDefaults, OpAlterColumn, column.Name, "ALTER COLUMN "+quoteIdent(column.Name)+" DROP DEFAULT")
		}
		if d.callsDroppedSequence(column.OnUpdate) {
			alter(phaseDetachDefaults, OpAlterColumn, column.Name, "ALTER COLUMN "+quoteIdent(column.Name)+" DROP ON UPDATE")
		}
		if oldKey != newKey && slices.Contains(oldPrimary.GetExpressions(), column.Name) {
			// Its identity's sequence goes now, freeing the name before kept
			// identities' sequences are renamed.
			if column.IdentityGeneration != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
				alter(phaseDropColumns, OpAlterColumn, column.Name, "ALTER COLUMN "+quoteIdent(column.Name)+" DROP IDENTITY")
			}
			afterKey = append(afterKey, column.Name)
			continue
		}
		alter(phaseDropColumns, OpDropColumn, column.Name, "DROP COLUMN "+quoteIdent(column.Name))
	}
	for _, column := range newColumns {
		oldColumn := findColumnIn(oldColumns, column.Name)
		// A default that calls a routine or an identity's sequence the target
		// adds waits for it.
		defaultPhase := phaseAlterTables
		for _, name := range calledFunctions(column.Default) {
			if d.newRoutines[name] || d.droppedRoutines[name] {
				defaultPhase = phaseLateColumns
			}
		}
		callsNewIdentity := func(expr string) bool {
			return slices.ContainsFunc(usedSequences(expr), func(name string) bool { return d.newIdentities[name] })
		}
		newIdentity := callsNewIdentity(column.Default)
		if newIdentity {
			defaultPhase = phaseLateColumns
		}
		onUpdatePhase := phaseAlterTables
		if callsNewIdentity(column.OnUpdate) {
			onUpdatePhase = phaseLateColumns
		}
		if oldColumn == nil {
			// v25.2.3 cannot fill an identity for the rows already there
			// (0A000), and the rows have no value of their own to keep.
			if column.IdentityGeneration != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
				return fmt.Errorf("column %s.%s.%s adds an identity to an existing table, which CockroachDB cannot do once the table holds rows", schema, new.Name, column.Name)
			}
			var buf strings.Builder
			added := column
			if onUpdatePhase == phaseLateColumns {
				added = proto.CloneOf(column)
				added.OnUpdate = ""
				alter(phaseLateColumns, OpAlterColumn, column.Name, "ALTER COLUMN "+quoteIdent(column.Name)+" SET ON UPDATE "+defaultExpression(column.OnUpdate))
			}
			if !d.callsRoutine(column.Default) && len(usedSequences(column.Default)) == 0 {
				d.r.writeColumnDefinition(&buf, schema, new.Name, added)
				alter(phaseAlterTables, OpAddColumn, column.Name, "ADD COLUMN "+buf.String()+families[column.Name])
				continue
			}
			// CockroachDB takes no routine in an ADD COLUMN default, and on a
			// table holding rows no sequence call either (0A000 on v25.2.3),
			// so the column is added bare and filled as ADD COLUMN would
			// fill it, before NOT NULL.
			bare := proto.CloneOf(added)
			bare.Default, bare.Nullable = "", true
			d.r.writeColumnDefinition(&buf, schema, new.Name, bare)
			alter(phaseAlterTables, OpAddColumn, column.Name, "ADD COLUMN "+buf.String()+families[column.Name])
			if !d.callsRoutine(column.Default) && !newIdentity {
				// Before views are created, once every column exists.
				backfills = append(backfills, column)
				continue
			}
			// A new routine or identity sequence exists only once objects are
			// created, so the backfill waits for them and runs the target's
			// routine; a primary key on this column waits too.
			if slices.Contains(newPrimary.GetExpressions(), column.Name) {
				keyPhase = phaseLateColumns
			}
			d.backfill(phaseLateColumns, schema, new, newColumns, column, new.StorageParameters)
			if d.backfilled == nil {
				d.backfilled = make(map[string]bool)
			}
			d.backfilled[getObjectID(schema, new.Name)] = true
			continue
		}
		col := "ALTER COLUMN " + quoteIdent(column.Name) + " "
		// A default calling a routine the migration drops is detached first.
		detached := false
		for _, name := range calledFunctions(oldColumn.Default) {
			detached = detached || d.droppedRoutines[name]
		}
		for _, name := range usedSequences(oldColumn.Default) {
			detached = detached || d.droppedSequences[name]
		}
		if detached {
			alter(phaseDetachDefaults, OpAlterColumn, column.Name, col+"DROP DEFAULT")
		}
		if columnType(oldColumn.Type) != columnType(column.Type) || oldColumn.Collation != column.Collation {
			typ := d.r.typeName(column.Type)
			if column.Collation != "" {
				typ += " COLLATE " + quoteIdent(column.Collation)
			}
			alter(phaseAlterTables, OpAlterColumn, column.Name, col+"SET DATA TYPE "+typ)
		}
		if generationText(oldColumn, columnTypes(oldColumns)) != generationText(column, columnTypes(newColumns)) {
			return fmt.Errorf("column %s.%s.%s changes its computed expression, which CockroachDB cannot alter in place", schema, new.Name, column.Name)
		}
		if detached && column.Default != "" {
			alter(defaultPhase, OpAlterColumn, column.Name, col+"SET DEFAULT "+defaultExpression(column.Default))
		} else if !detached && defaultKey(oldColumn.Default, oldColumn.Type) != defaultKey(column.Default, column.Type) {
			if column.Default == "" {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+"DROP DEFAULT")
			} else {
				alter(defaultPhase, OpAlterColumn, column.Name, col+"SET DEFAULT "+defaultExpression(column.Default))
			}
		}
		// An ON UPDATE calling a sequence the migration drops is detached
		// first, and set again once the target's sequence exists.
		if d.callsDroppedSequence(oldColumn.OnUpdate) {
			alter(phaseDetachDefaults, OpAlterColumn, column.Name, col+"DROP ON UPDATE")
			if column.OnUpdate != "" {
				alter(phaseLateColumns, OpAlterColumn, column.Name, col+"SET ON UPDATE "+defaultExpression(column.OnUpdate))
			}
		} else if defaultKey(oldColumn.OnUpdate, oldColumn.Type) != defaultKey(column.OnUpdate, column.Type) {
			if column.OnUpdate == "" {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+"DROP ON UPDATE")
			} else {
				alter(onUpdatePhase, OpAlterColumn, column.Name, col+"SET ON UPDATE "+defaultExpression(column.OnUpdate))
			}
		}
		if oldColumn.Nullable != column.Nullable {
			if column.Nullable && oldKey != newKey && slices.Contains(oldPrimary.GetExpressions(), column.Name) {
				// A column leaving the primary key may be NULL only once the
				// new key is in place.
				relaxAfterKey = append(relaxAfterKey, column.Name)
			} else if column.Nullable {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+"DROP NOT NULL")
			} else {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+"SET NOT NULL")
			}
		}
		if oldColumn.IsInvisible != column.IsInvisible {
			if column.IsInvisible {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+"SET NOT VISIBLE")
			} else {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+"SET VISIBLE")
			}
		}
		// An identity goes before the column takes a default or NULL, and
		// comes after it loses them.
		oldSequence := identitySequence(d.from, schema, new.Name, oldColumn)
		newSequence := identitySequence(d.to, schema, new.Name, column)
		if oldSequence != nil && newSequence != nil {
			oldSequence, newSequence = createdIdentitySequence(oldColumn, oldSequence), createdIdentitySequence(column, newSequence)
		}
		if oldSequence != nil && newSequence != nil && column.IdentityGeneration != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED && oldSequence.Name != newSequence.Name {
			d.keptRenames[schema] = append(d.keptRenames[schema], [2]string{oldSequence.Name, newSequence.Name})
		}
		if oldSequence != nil && newSequence != nil {
			if isVirtualSequence(oldSequence) && !isVirtualSequence(newSequence) {
				return virtualKept(schema, newSequence.Name)
			}
		}
		switch {
		case oldColumn.IdentityGeneration == column.IdentityGeneration:
			if changes := identityChanges(oldSequence, newSequence); changes != "" {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+changes)
			}
		case column.IdentityGeneration == metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED:
			// After the defaults that call its sequence are detached and the
			// tables holding them dropped, before the column takes a default.
			alter(phaseDropColumns, OpAlterColumn, column.Name, col+"DROP IDENTITY")
		case oldColumn.IdentityGeneration == metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED:
			alter(phaseAlterTables, OpAlterColumn, column.Name, fmt.Sprintf("%sADD GENERATED %s AS IDENTITY%s", col, identityGeneration(column), identityOptions(column, newSequence)))
			d.addIdentitySequence(schema, new.Name, column.Name, newSequence)
		default:
			alter(phaseAlterTables, OpAlterColumn, column.Name, col+"SET GENERATED "+identityGeneration(column))
			if changes := identityChanges(oldSequence, newSequence); changes != "" {
				alter(phaseAlterTables, OpAlterColumn, column.Name, col+changes)
			}
		}
		if oldSequence != nil && newSequence != nil {
			if options := nodeOptions(oldSequence, newSequence); len(options) > 0 {
				d.add(phaseAlterTables, MigrationOp{Type: OpAlterSequence, SchemaName: schema, ObjectName: newSequence.Name,
					SQL: fmt.Sprintf("ALTER SEQUENCE %s.%s %s", quoteIdent(schema), quoteIdent(newSequence.Name), strings.Join(options, " "))})
			}
		}
	}

	if len(backfills) > 0 {
		d.updated[getObjectID(schema, new.Name)] = true
	}
	for _, column := range backfills {
		// Storage parameters change after this, so the expiration column is
		// the source's.
		d.backfill(phaseAlterTables, schema, new, newColumns, column, old.StorageParameters)
	}
	if oldKey != newKey {
		switch {
		case newPrimary == nil:
			return fmt.Errorf("table %s.%s drops its primary key, which CockroachDB cannot do", schema, new.Name)
		case oldPrimary == nil:
			alter(keyPhase, OpAddConstraint, newPrimary.Name, "ADD "+newKey)
		default:
			// Dropping and adding the key in one statement keeps CockroachDB
			// from leaving the old key behind as a unique index.
			alter(keyPhase, OpAddConstraint, newPrimary.Name, "DROP CONSTRAINT "+quoteIdent(oldPrimary.Name)+", ADD "+newKey)
		}
	}
	for _, name := range afterKey {
		alter(keyPhase, OpDropColumn, name, "DROP COLUMN "+quoteIdent(name))
	}
	for _, name := range relaxAfterKey {
		alter(keyPhase, OpAlterColumn, name, "ALTER COLUMN "+quoteIdent(name)+" DROP NOT NULL")
	}

	for _, check := range newChecks {
		if c := findCheck(oldChecks, check.Name); c == nil || exprKey(c.Expression, columnTypes(oldColumns)) != exprKey(check.Expression, columnTypes(newColumns)) || textReads(c.Expression, retyped) || d.callsDropped(c.Expression) {
			alter(phaseCreateIndexes, OpAddConstraint, check.Name, "ADD "+checkClause(check))
		}
	}
	for _, fk := range new.ForeignKeys {
		if oldFK := findForeignKey(old, fk.Name); oldFK == nil || foreignKeyClause(oldFK) != foreignKeyClause(fk) || d.cascaded[getObjectID(schema, new.Name)+objectIDSeparator+fk.Name] {
			d.addForeignKey(schema, new.Name, fk)
		} else if oldFK.Comment != fk.Comment {
			d.constraintComment(schema, new.Name, fk.Name, fk.Comment)
		}
	}

	set, reset, err := storageParamChanges(old.StorageParameters, new.StorageParameters)
	if err != nil {
		return fmt.Errorf("table %s.%s: %w", schema, new.Name, err)
	}
	// Setting first lets a TTL move from ttl_expire_after to
	// ttl_expiration_expression without a moment holding neither.
	if len(set) > 0 {
		alter(phaseAlterTables, OpAlterTable, new.Name, "SET ("+strings.Join(storageParameters(set), ", ")+")")
	}
	if len(reset) > 0 {
		alter(phaseAlterTables, OpAlterTable, new.Name, "RESET ("+strings.Join(reset, ", ")+")")
	}

	if oldLocality, newLocality := tableLocality(old), tableLocality(new); oldLocality != newLocality {
		// The column of each row's region goes once no row is placed by it.
		if region := rowRegionColumn(oldLocality); region != "" && findColumn(new, region) == nil {
			alter(phaseDropIndexes, OpAlterTable, new.Name, "SET "+defaultLocality)
		}
		if region := rowRegionColumn(oldLocality); newLocality != defaultLocality || region == "" || findColumn(new, region) != nil {
			alter(phaseAlterTables, OpAlterTable, new.Name, "SET "+newLocality)
		}
	}
	if old.Comment != new.Comment {
		d.comment(schema, new.Name, "", "TABLE "+name, new.Comment)
	}
	for _, column := range newColumns {
		oldComment := ""
		if oldColumn := findColumnIn(oldColumns, column.Name); oldColumn != nil {
			oldComment = oldColumn.Comment
		}
		if oldComment != column.Comment {
			d.comment(schema, column.Name, new.Name, "COLUMN "+name+"."+quoteIdent(column.Name), column.Comment)
		}
	}
	d.hiddenKeyComments(schema, old, new, oldColumns, newColumns)
	for _, check := range newChecks {
		oldComment := ""
		if c := findCheck(oldChecks, check.Name); c != nil && exprKey(c.Expression, columnTypes(oldColumns)) == exprKey(check.Expression, columnTypes(newColumns)) && !textReads(c.Expression, retyped) && !d.callsDropped(c.Expression) {
			oldComment = c.Comment
		}
		if oldComment != check.Comment {
			d.constraintComment(schema, new.Name, check.Name, check.Comment)
		}
	}
	return nil
}

// callsDroppedSequence reports whether expr calls a sequence the migration
// drops.
func (d *differ) callsDroppedSequence(expr string) bool {
	return slices.ContainsFunc(usedSequences(expr), func(name string) bool { return d.droppedSequences[name] })
}

// identitySequence returns the sequence an identity column of a table of side
// owns, or nil.
func identitySequence(side *snapshot, schema, table string, column *metadatapb.ColumnMetadata) *metadatapb.SequenceMetadata {
	if column.IdentityGeneration == metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
		return nil
	}
	for _, sequence := range side.byName[schema].GetSequences() {
		if sequence.OwnerTable == table && sequence.OwnerColumn == column.Name {
			return sequence
		}
	}
	return nil
}

// renameKeptIdentities renames kept identities' sequences, once the dropped
// sequences are gone and before a new sequence or a default takes a name, in
// an order where none takes a name another holds.
func (d *differ) renameKeptIdentities() {
	for _, schema := range slices.Sorted(maps.Keys(d.keptRenames)) {
		taken := func(name string) bool {
			for _, side := range []*snapshot{d.from, d.to} {
				s := side.byName[schema]
				if findSequence(s, name) != nil || side.table(schema, name) != nil || findView(s, name) != nil || findMaterializedView(s, name) != nil {
					return true
				}
			}
			return false
		}
		for _, rename := range orderRenames(d.keptRenames[schema], taken) {
			d.add(phaseDropSequences, MigrationOp{Type: OpAlterSequence, SchemaName: schema, ObjectName: rename[1],
				SQL: fmt.Sprintf("ALTER SEQUENCE %s.%s RENAME TO %s.%s", quoteIdent(schema), quoteIdent(rename[0]), quoteIdent(schema), quoteIdent(rename[1]))})
		}
	}
}

// renameIdentitySequence renames an identity's sequence from the name it has
// to the target's, when they differ.
func (d *differ) renameIdentitySequence(phase int, schema, from string, to *metadatapb.SequenceMetadata) {
	if to == nil || from == to.Name {
		return
	}
	d.add(phase, MigrationOp{Type: OpAlterSequence, SchemaName: schema, ObjectName: to.Name,
		SQL: fmt.Sprintf("ALTER SEQUENCE %s.%s RENAME TO %s.%s", quoteIdent(schema), quoteIdent(from), quoteIdent(schema), quoteIdent(to.Name))})
}

// addIdentitySequence renames the sequence ALTER TABLE creates for an identity
// it adds to a kept table to the target's name, which the identities added
// after it then find taken.
func (d *differ) addIdentitySequence(schema, table, column string, sequence *metadatapb.SequenceMetadata) {
	if sequence == nil {
		return
	}
	d.renameIdentitySequence(phaseAlterTables, schema, d.createdSequenceName(schema, table, column), sequence)
	d.addedIdentities[sequenceKey(schema, sequence.Name)] = true
}

// createdSequenceName is the name ALTER TABLE gives the sequence of an
// identity it adds to a kept table: <table>_<column>_seq, numbered past the
// relations that exist then. Those are the kept tables and views, the
// sequences of the identities added before it, the
// sequences no identity owns that outlive the drops or the target adds, and
// the kept identities' sequences, renamed by then.
func (d *differ) createdSequenceName(schema, table, column string) string {
	taken := func(name string) bool {
		kept := !d.rebuilt[getObjectID(schema, name)] && (findView(d.from.byName[schema], name) != nil && findView(d.to.byName[schema], name) != nil ||
			findMaterializedView(d.from.byName[schema], name) != nil && findMaterializedView(d.to.byName[schema], name) != nil)
		if d.addedIdentities[sequenceKey(schema, name)] || d.from.table(schema, name) != nil && d.to.table(schema, name) != nil || kept {
			return true
		}
		if sequence := findSequence(d.from.byName[schema], name); sequence != nil && !isIdentitySequence(d.from.byName[schema], sequence) && !d.droppedSequences[sequenceKey(schema, name)] {
			return true
		}
		sequence := findSequence(d.to.byName[schema], name)
		if sequence == nil {
			return false
		}
		if !isIdentitySequence(d.to.byName[schema], sequence) {
			return true
		}
		var old *metadatapb.ColumnMetadata
		if owner := d.from.table(schema, sequence.OwnerTable); owner != nil {
			old = findColumn(owner, sequence.OwnerColumn)
		}
		return old != nil && old.IdentityGeneration != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED
	}
	base := table + "_" + column + "_seq"
	name := base
	for n := 1; taken(name); n++ {
		name = base + strconv.Itoa(n)
	}
	return name
}

// identityChanges returns the SET clauses of ALTER COLUMN that move an
// identity's sequence from old to new options, or "" when either is missing
// or none changes.
func identityChanges(old, new *metadatapb.SequenceMetadata) string {
	if old == nil || new == nil {
		return ""
	}
	var clauses []string
	for _, c := range [][3]string{
		{"INCREMENT BY", old.Increment, new.Increment},
		{"MINVALUE", old.MinValue, new.MinValue},
		{"MAXVALUE", old.MaxValue, new.MaxValue},
		{"START WITH", old.Start, new.Start},
		{"CACHE", cacheSize(old.CacheSize), cacheSize(new.CacheSize)},
	} {
		if c[1] != c[2] && c[2] != "" {
			clauses = append(clauses, "SET "+c[0]+" "+c[2])
		}
	}
	if old.Cycle != new.Cycle {
		if new.Cycle {
			clauses = append(clauses, "SET CYCLE")
		} else {
			clauses = append(clauses, "SET NO CYCLE")
		}
	}
	return strings.Join(clauses, " ")
}

// familyChanges returns, for each column the target adds, the FAMILY or
// CREATE FAMILY clause of its ADD COLUMN; none for the first family, which
// takes a column no clause places. CockroachDB cannot move a column to
// another family, rename a family or reorder families, so a target that
// does is refused.
func familyChanges(oldColumns, newColumns []*metadatapb.ColumnMetadata, late map[string]bool, oldFamilies, newFamilies []*metadatapb.ColumnFamilyMetadata) (map[string]string, error) {
	familyOf := func(families []*metadatapb.ColumnFamilyMetadata) map[string]string {
		of := make(map[string]string)
		for _, family := range families {
			for _, column := range family.Columns {
				of[column] = family.Name
			}
		}
		return of
	}
	oldOf, newOf := familyOf(oldFamilies), familyOf(newFamilies)
	// The families there when the columns are added: CockroachDB drops a
	// family other than the first with its last column, and the columns
	// dropped late are still there. kept are the families that stay after.
	var current []string
	kept := make(map[string]bool)
	for i, family := range oldFamilies {
		present := i == 0
		for _, column := range family.Columns {
			if findColumnIn(newColumns, column) != nil {
				kept[family.Name] = true
			}
			present = present || kept[family.Name] || late[column]
		}
		if present {
			current = append(current, family.Name)
		}
		if i == 0 {
			kept[family.Name] = true
		}
	}
	clauses := make(map[string]string)
	for _, column := range newColumns {
		if isVirtual(column) {
			continue
		}
		family := newOf[column.Name]
		if findColumnIn(oldColumns, column.Name) != nil {
			if oldOf[column.Name] != family {
				return nil, fmt.Errorf("column %s moves from family %s to family %s, which CockroachDB cannot do", column.Name, oldOf[column.Name], family)
			}
			continue
		}
		switch i := slices.Index(current, family); {
		case i < 0:
			clauses[column.Name] = " CREATE FAMILY " + quoteIdent(family)
			current = append(current, family)
		case i > 0:
			clauses[column.Name] = " FAMILY " + quoteIdent(family)
		}
		kept[family] = true
	}
	current = slices.DeleteFunc(current, func(family string) bool { return !kept[family] })
	var target []string
	for i, family := range newFamilies {
		if i == 0 || len(family.Columns) > 0 {
			target = append(target, family.Name)
		}
	}
	if !slices.Equal(current, target) {
		return nil, fmt.Errorf("column families change from (%s) to (%s), which CockroachDB cannot do", strings.Join(current, ", "), strings.Join(target, ", "))
	}
	return clauses, nil
}

func boolOrder(b bool) int {
	if b {
		return 1
	}
	return 0
}

// callsRoutine reports whether expr calls a routine of either snapshot.
func (d *differ) callsRoutine(expr string) bool {
	for _, name := range calledFunctions(expr) {
		for _, snapshot := range []*snapshot{d.from, d.to} {
			for _, schema := range snapshot.schemas {
				for _, function := range schema.Functions {
					if name == function.Name || name == schema.Name+"."+function.Name {
						return true
					}
				}
			}
		}
	}
	return false
}

// callsDropped reports whether expr calls a routine the migration drops.
func (d *differ) callsDropped(expr string) bool {
	for _, name := range calledFunctions(expr) {
		if d.droppedRoutines[name] {
			return true
		}
	}
	return false
}

func generationText(column *metadatapb.ColumnMetadata, columns map[string]string) string {
	if column.Generation == nil {
		return ""
	}
	return column.Generation.Type.String() + ":" + generationKey(column.Generation.Expression, columns)
}

func findColumnIn(columns []*metadatapb.ColumnMetadata, name string) *metadatapb.ColumnMetadata {
	for _, column := range columns {
		if column.Name == name {
			return column
		}
	}
	return nil
}

func findCheck(checks []*metadatapb.CheckConstraintMetadata, name string) *metadatapb.CheckConstraintMetadata {
	for _, check := range checks {
		if check.Name == name {
			return check
		}
	}
	return nil
}

// retypedColumns returns the columns of a kept table whose type changes.
// CockroachDB cannot rewrite a column an index reads, so such an index is
// dropped before the change and created again after it.
func retypedColumns(old, new *metadatapb.TableMetadata) map[string]bool {
	retyped := make(map[string]bool)
	for _, column := range old.Columns {
		newColumn := findColumn(new, column.Name)
		if newColumn != nil && (columnType(newColumn.Type) != columnType(column.Type) || newColumn.Collation != column.Collation) {
			retyped[column.Name] = true
		}
	}
	return retyped
}

// indexReads reports whether an index reads any of columns: as a key, a
// stored column, or in an expression or predicate. A word of its statement
// that names a column counts, which may rebuild an index needlessly but never
// leaves one in a column's way.
func indexReads(index *metadatapb.IndexMetadata, columns map[string]bool) bool {
	if len(columns) == 0 || index == nil {
		return false
	}
	for _, expression := range index.Expressions {
		if columns[expression] {
			return true
		}
	}
	return textReads(indexStatement("", "", index), columns)
}

// textReads reports whether a word of a SQL text names one of columns.
func textReads(text string, columns map[string]bool) bool {
	if len(columns) == 0 {
		return false
	}
	tokens, ok := crparser.Tokens(text)
	if !ok {
		return false
	}
	for _, token := range tokens {
		if columns[token.Str] {
			return true
		}
	}
	return false
}

// sameIndex reports whether two indexes of schema.table, whose columns have the
// types columns states, are the same index.
func sameIndex(schema, table string, a, b *metadatapb.IndexMetadata, columns map[string]string) bool {
	return withoutIndex(a) == withoutIndex(b) && indexKey(schema, table, a, columns) == indexKey(schema, table, b, columns)
}

// diffIndexes drops the secondary indexes of a kept table or materialized view
// that go or change, creates those that come or change, and sets index
// comments. A primary key changes through ALTER TABLE.
func (d *differ) diffIndexes(schema, table string, oldIndexes, newIndexes []*metadatapb.IndexMetadata, retyped map[string]bool, columns map[string]string) {
	find := func(indexes []*metadatapb.IndexMetadata, name string) *metadatapb.IndexMetadata {
		for _, index := range indexes {
			if index.Name == name {
				return index
			}
		}
		return nil
	}
	for _, index := range oldIndexes {
		if index.Primary {
			continue
		}
		newIndex := find(newIndexes, index.Name)
		if newIndex == nil || newIndex.Primary || !sameIndex(schema, table, newIndex, index, columns) || indexReads(index, retyped) {
			sql := fmt.Sprintf("DROP INDEX %s.%s@%s", quoteIdent(schema), quoteIdent(table), quoteIdent(index.Name))
			if index.Unique {
				// A unique index may back a UNIQUE constraint, which
				// CockroachDB drops only with CASCADE.
				sql += " CASCADE"
			}
			op := MigrationOp{Type: OpDropIndex, SchemaName: schema, ObjectName: index.Name, ParentObject: table, SQL: sql}
			if withoutIndex(index) {
				op.Type = OpDropConstraint
				op.SQL = fmt.Sprintf("ALTER TABLE %s.%s DROP CONSTRAINT %s", quoteIdent(schema), quoteIdent(table), quoteIdent(index.Name))
			}
			d.add(phaseDropIndexes, op)
		}
	}
	for _, index := range newIndexes {
		oldIndex := find(oldIndexes, index.Name)
		if !index.Primary && (oldIndex == nil || oldIndex.Primary || !sameIndex(schema, table, oldIndex, index, columns) || indexReads(oldIndex, retyped)) {
			if implicitlyPartitioned(index) {
				d.settings[implicitPartitioningSetting] = true
			}
			op := MigrationOp{Type: OpCreateIndex, SchemaName: schema, ObjectName: index.Name, ParentObject: table, SQL: indexStatement(schema, table, index)}
			if withoutIndex(index) {
				d.settings[uniqueWithoutIndexSetting] = true
				op.Type = OpAddConstraint
			}
			d.add(phaseCreateIndexes, op)
			oldIndex = nil
		}
		oldComment := ""
		if oldIndex != nil {
			oldComment = oldIndex.Comment
		}
		if oldComment != index.Comment {
			d.indexComment(schema, table, index.Name, index.Comment)
		}
		if oldIndex.GetConstraintComment() != index.ConstraintComment {
			d.constraintComment(schema, table, index.Name, index.ConstraintComment)
		}
	}
}

func (d *differ) indexComment(schema, table, name, comment string) {
	d.comment(schema, name, table, fmt.Sprintf("INDEX %s.%s@%s", quoteIdent(schema), quoteIdent(table), quoteIdent(name)), comment)
}

// hiddenKeyComments changes the comments on the hidden rowid of a table that
// stays without a primary key, where the columns compared leave it out, and
// removes those on its key when the target, loaded from SDL, holds no key.
func (d *differ) hiddenKeyComments(schema string, old, new *metadatapb.TableMetadata, oldColumns, newColumns []*metadatapb.ColumnMetadata) {
	oldColumn, oldKey := hiddenKey(old)
	newColumn, newKey := hiddenKey(new)
	if newKey == nil && slices.ContainsFunc(new.Indexes, func(index *metadatapb.IndexMetadata) bool { return index.Primary }) {
		return
	}
	column := newColumn
	if column == nil {
		column = oldColumn
	}
	if column == nil {
		return
	}
	if oldColumn.GetComment() != newColumn.GetComment() && findColumnIn(oldColumns, column.Name) == nil && findColumnIn(newColumns, column.Name) == nil {
		d.comment(schema, column.Name, new.Name, fmt.Sprintf("COLUMN %s.%s.%s", quoteIdent(schema), quoteIdent(new.Name), quoteIdent(column.Name)), newColumn.GetComment())
	}
	if newKey == nil && oldKey.Comment != "" {
		d.indexComment(schema, new.Name, oldKey.Name, "")
	}
	if newKey == nil && oldKey.ConstraintComment != "" {
		d.constraintComment(schema, new.Name, oldKey.Name, "")
	}
}

// diffViews drops the views and materialized views that go or are rebuilt,
// dependents first, and alters the indexes of materialized views kept.
func (d *differ) diffViews() {
	for _, schema := range d.from.schemas {
		for _, view := range schema.Views {
			id := getObjectID(schema.Name, view.Name)
			if d.rebuilt[id] || findView(d.to.byName[schema.Name], view.Name) == nil {
				d.addDrop(id, MigrationOp{Type: OpDropView, SchemaName: schema.Name, ObjectName: view.Name,
					SQL: fmt.Sprintf("DROP VIEW %s.%s", quoteIdent(schema.Name), quoteIdent(view.Name))}, append(viewReads(view.Definition, view.DependencyColumns), d.identityOwners(sequenceCalls(view.Definition))...))
			}
		}
		for _, view := range schema.MaterializedViews {
			id := getObjectID(schema.Name, view.Name)
			target := findMaterializedView(d.to.byName[schema.Name], view.Name)
			if d.rebuilt[id] || target == nil {
				d.addDrop(id, MigrationOp{Type: OpDropView, SchemaName: schema.Name, ObjectName: view.Name,
					SQL: fmt.Sprintf("DROP MATERIALIZED VIEW %s.%s", quoteIdent(schema.Name), quoteIdent(view.Name))}, append(viewReads(view.Definition, view.DependencyColumns), d.identityOwners(sequenceCalls(view.Definition))...))
				continue
			}
			d.diffIndexes(schema.Name, target.Name, materializedViewIndexes(view), materializedViewIndexes(target), nil, columnTypes(target.Columns))
		}
	}
}

// identityOwners returns the source tables, by object ID, whose identity
// sequences are among called: a table dropped takes its sequence along, so
// what calls it goes first.
func (d *differ) identityOwners(called []string) []string {
	var owners []string
	for _, schema := range d.from.schemas {
		for _, sequence := range schema.Sequences {
			if slices.Contains(called, sequenceKey(schema.Name, sequence.Name)) && isIdentitySequence(schema, sequence) {
				owners = append(owners, getObjectID(schema.Name, sequence.OwnerTable))
			}
		}
	}
	return owners
}

// viewReads returns the relations a view reads, by object ID.
func viewReads(query string, dependencies []*metadatapb.DependencyColumn) []string {
	reads := queryRelations(query)
	for _, dependency := range dependencies {
		reads = append(reads, getObjectID(dependency.Schema, dependency.Table))
	}
	return reads
}

// dropNode is one view, routine or table the migration drops, with what it
// depends on: relation IDs, and the routines it calls as
// callPrefix+arguments+":"+name (arguments -1 when unknown).
type dropNode struct {
	op    MigrationOp
	reads []string
}

const callPrefix = "\x01call:"

func (d *differ) addDrop(id string, op MigrationOp, reads []string) {
	if d.drops == nil {
		d.drops = make(map[string]*dropNode)
	}
	d.drops[id] = &dropNode{op: op, reads: reads}
}

// orderDrops drops the views, routines and tables the migration drops, each
// before what it depends on: a view before the relations it reads, a routine
// before the relations its body reads and the routines it calls, and a table
// before the routines its defaults and checks call. No fixed order of the
// three kinds holds when a routine reads one dropped table and another
// dropped table's default calls it.
func (d *differ) orderDrops() {
	routines := make(map[string][]string)
	for _, id := range sortedMapIDs(d.drops) {
		node := d.drops[id]
		if node.op.Type == OpDropFunction || node.op.Type == OpAlterFunction {
			routines[node.op.ObjectName] = append(routines[node.op.ObjectName], id)
			routines[node.op.SchemaName+"."+node.op.ObjectName] = append(routines[node.op.SchemaName+"."+node.op.ObjectName], id)
		}
	}
	graph := newDefinitionGraph()
	for _, id := range sortedMapIDs(d.drops) {
		graph.AddNode(id)
		for _, read := range d.drops[id].reads {
			if call, ok := strings.CutPrefix(read, callPrefix); ok {
				count, name, _ := strings.Cut(call, ":")
				args, _ := strconv.Atoi(count)
				called, ambiguous := calledOverloads(routineCall{name: name, args: args}, routines)
				for _, routine := range called {
					if ambiguous {
						graph.AddSoftEdge(id, routine)
					} else {
						graph.AddEdge(id, routine)
					}
				}
			} else if d.drops[read] != nil {
				graph.AddEdge(id, read)
			}
		}
	}
	ordered, err := graph.Sort()
	if err != nil {
		ordered = sortedMapIDs(d.drops)
	}
	for _, id := range ordered {
		if node := d.drops[id]; node != nil {
			d.add(phaseDropObjects, node.op)
		}
	}
}

// planRoutines decides which source routines the migration drops: those the
// target removes, and those it drops and creates again. A routine whose body
// reads a relation the migration drops or rebuilds, or a column whose type
// changes, or whose return type changes, is recreated, so the relation can go
// while nothing reads it, and so is a kept routine calling a routine that
// drops. A kept table's default or check calling a recreated routine is
// detached first and restored after (alterTable). Any other routine whose
// definition changes is replaced in place.
func (d *differ) planRoutines() {
	d.droppedRoutines = make(map[string]bool)
	d.recreated = make(map[string]bool)
	gone := make(map[string]bool)
	for id := range d.rebuilt {
		gone[id] = true
	}
	// A routine reading a column whose type changes is recreated too:
	// CockroachDB cannot convert a column a routine body reads.
	retyped := make(map[string]map[string]bool)
	for _, schema := range d.from.schemas {
		for _, table := range schema.Tables {
			if target := d.to.table(schema.Name, table.Name); target != nil {
				// A removed column counts too: a routine reading it holds the
				// column in place.
				altered := retypedColumns(table, target)
				for _, column := range table.Columns {
					if findColumn(target, column.Name) == nil {
						altered[column.Name] = true
					}
				}
				retyped[getObjectID(schema.Name, table.Name)] = altered
			}
		}
	}
	for _, schema := range d.from.schemas {
		target := d.to.byName[schema.Name]
		for _, table := range schema.Tables {
			if d.to.table(schema.Name, table.Name) == nil {
				gone[getObjectID(schema.Name, table.Name)] = true
			}
		}
		for _, view := range schema.Views {
			if findView(target, view.Name) == nil {
				gone[getObjectID(schema.Name, view.Name)] = true
			}
		}
		for _, view := range schema.MaterializedViews {
			if findMaterializedView(target, view.Name) == nil {
				gone[getObjectID(schema.Name, view.Name)] = true
			}
		}
	}
	for _, schema := range d.from.schemas {
		for _, function := range schema.Functions {
			names := []string{function.Name, schema.Name + "." + function.Name}
			newFunction := findFunction(d.to.byName[schema.Name], metadataFuncIdentity(function))
			if newFunction == nil {
				d.droppedRoutines[names[0]], d.droppedRoutines[names[1]] = true, true
				continue
			}
			// CREATE OR REPLACE keeps a function's return type.
			recreate := returnType(function.Definition) != returnType(newFunction.Definition)
			for _, relation := range routineRelations(function.Definition) {
				recreate = recreate || gone[relation] || textReads(routineBody(function.Definition), retyped[relation])
			}
			// A sequence its parameter defaults or body use holds it too.
			for _, sequence := range routineSequences(function.Definition) {
				recreate = recreate || d.droppedSequences[sequence]
			}
			if recreate {
				d.recreated[getObjectID(schema.Name, metadataFuncIdentity(function))] = true
				d.droppedRoutines[names[0]], d.droppedRoutines[names[1]] = true, true
			}
		}
	}
	// A kept routine calling a routine that drops goes and comes back with
	// it: CockroachDB keeps a called routine while a caller remains.
	for changed := true; changed; {
		changed = false
		for _, schema := range d.from.schemas {
			for _, function := range schema.Functions {
				id := getObjectID(schema.Name, metadataFuncIdentity(function))
				if d.recreated[id] || findFunction(d.to.byName[schema.Name], metadataFuncIdentity(function)) == nil {
					continue
				}
				for _, call := range routineCalls(function.Definition) {
					// Another overload of the routine's own name counts.
					if d.droppedRoutines[call.name] {
						d.recreated[id] = true
						d.droppedRoutines[function.Name], d.droppedRoutines[schema.Name+"."+function.Name] = true, true
						changed = true
						break
					}
				}
			}
		}
	}
}

// routineSequences returns the sequences, by sequenceKey, a routine's
// parameter defaults and body call nextval or currval on.
func routineSequences(definition string) []string {
	stmt, err := parseOne(strings.TrimSuffix(strings.TrimSpace(definition), ";"))
	if err != nil {
		return nil
	}
	routine, ok := stmt.(*tree.CreateRoutine)
	if !ok {
		return nil
	}
	var sequences []string
	for _, param := range routine.Params {
		if param.DefaultVal != nil {
			sequences = append(sequences, usedSequences(tree.AsString(param.DefaultVal))...)
		}
	}
	return append(sequences, sequenceCalls(routineBody(definition))...)
}

// sequenceCalls returns the sequences, by sequenceKey, that the nextval,
// currval and setval calls of SQL text name: from its statements' trees, or
// from its tokens where it does not parse, as a PL/pgSQL body does not.
func sequenceCalls(text string) []string {
	var sequences []string
	if stmts, err := crparser.Parse(text); err == nil {
		for _, stmt := range stmts {
			tree.WalkStmt(&exprVisitor{visit: func(e tree.Expr) {
				if name := sequenceCalled(e); name != nil {
					sequences = append(sequences, sequenceKey(schemaOf(name), string(name.ObjectName)))
				}
			}}, stmt.AST)
		}
		return sequences
	}
	tokens, _ := crparser.Tokens(text)
	for i := 0; i+2 < len(tokens); i++ {
		if (strings.EqualFold(tokens[i].Str, "nextval") || strings.EqualFold(tokens[i].Str, "currval") || strings.EqualFold(tokens[i].Str, "setval")) && tokens[i+1].Str == "(" {
			if name, err := crparser.ParseQualifiedTableName(tokens[i+2].Str); err == nil {
				sequences = append(sequences, sequenceKey(schemaOf(name), string(name.ObjectName)))
			}
		}
	}
	return sequences
}

// exprVisitor calls visit on every expression of a statement.
type exprVisitor struct{ visit func(tree.Expr) }

func (v *exprVisitor) VisitPre(expr tree.Expr) (bool, tree.Expr) {
	v.visit(expr)
	// The walker does not descend into OVER (...).
	if f, ok := expr.(*tree.FuncExpr); ok && f.WindowDef != nil {
		for _, p := range f.WindowDef.Partitions {
			tree.WalkExprConst(v, p)
		}
		for _, o := range f.WindowDef.OrderBy {
			if o.Expr != nil {
				tree.WalkExprConst(v, o.Expr)
			}
		}
	}
	return true, expr
}

func (*exprVisitor) VisitPost(expr tree.Expr) tree.Expr { return expr }

// returnType is a routine's RETURNS clause as CockroachDB formats it.
func returnType(definition string) string {
	stmt, err := parseOne(strings.TrimSuffix(strings.TrimSpace(definition), ";"))
	if err != nil {
		return ""
	}
	routine, ok := stmt.(*tree.CreateRoutine)
	if !ok || routine.ReturnType == nil {
		return ""
	}
	text := routine.ReturnType.Type.SQLString()
	if routine.ReturnType.SetOf {
		text = "SETOF " + text
	}
	return text
}

// diffRoutines drops the routines planRoutines chose, in the order
// orderDrops gives them among the views and tables that go.
func (d *differ) diffRoutines() {
	for _, schema := range d.from.schemas {
		for _, function := range schema.Functions {
			id := getObjectID(schema.Name, metadataFuncIdentity(function))
			if !d.recreated[id] && findFunction(d.to.byName[schema.Name], metadataFuncIdentity(function)) != nil {
				continue
			}
			kind := "FUNCTION"
			if isProcedure(function.Definition) {
				kind = "PROCEDURE"
			}
			typ := OpDropFunction
			if d.recreated[id] {
				typ = OpAlterFunction
			}
			reads := append(routineRelations(function.Definition), d.identityOwners(routineSequences(function.Definition))...)
			// A call to the routine itself resolves to its own node, which
			// orderDrops ignores; one to another overload of its name stays.
			for _, call := range routineCalls(function.Definition) {
				reads = append(reads, fmt.Sprintf("%s%d:%s", callPrefix, call.args, call.name))
			}
			d.addDrop(id, MigrationOp{Type: typ, SchemaName: schema.Name, ObjectName: function.Name,
				SQL: fmt.Sprintf("DROP %s %s.%s", kind, quoteIdent(schema.Name), routineSignature(function))}, reads)
		}
	}
}

// routineBody returns a routine's body, the words a word scan reads.
func routineBody(definition string) string {
	stmt, err := parseOne(strings.TrimSuffix(strings.TrimSpace(definition), ";"))
	if err != nil {
		return ""
	}
	routine, ok := stmt.(*tree.CreateRoutine)
	if !ok {
		return ""
	}
	var bodies []string
	for _, option := range routine.Options {
		if body, ok := option.(tree.RoutineBodyStr); ok {
			bodies = append(bodies, string(body))
		}
	}
	return strings.Join(bodies, "\n")
}

// routineRelations returns the relations a routine's body names, by object ID.
func routineRelations(definition string) []string {
	stmt, err := parseOne(strings.TrimSuffix(strings.TrimSpace(definition), ";"))
	if err != nil {
		return nil
	}
	routine, ok := stmt.(*tree.CreateRoutine)
	if !ok {
		return nil
	}
	ctes := cteNames(routineBody(definition))
	var relations []string
	ctx := tree.NewFmtCtx(tree.FmtSimple, tree.FmtReformatTableNames(func(ctx *tree.FmtCtx, tn *tree.TableName) {
		if tn.ExplicitSchema || !ctes[string(tn.ObjectName)] {
			relations = append(relations, getObjectID(schemaOf(tn), string(tn.ObjectName)))
		}
		ctx.WithReformatTableNames(nil, func() { ctx.FormatNode(tn) })
	}))
	defer ctx.Close()
	language := ""
	for _, option := range routine.Options {
		if l, ok := option.(tree.RoutineLanguage); ok {
			language = strings.ToLower(string(l))
		}
	}
	for _, option := range routine.Options {
		body, ok := option.(tree.RoutineBodyStr)
		if !ok {
			continue
		}
		switch language {
		case "sql":
			if stmts, err := crparser.Parse(string(body)); err == nil {
				for _, s := range stmts {
					ctx.FormatNode(s.AST)
				}
			}
		case "plpgsql":
			if block, err := plpgsqlparser.Parse(string(body)); err == nil {
				ctx.FormatNode(block.AST)
			}
		}
	}
	return relations
}

// schemaOf returns a table name's schema, public when it names none.
func schemaOf(name *tree.TableName) string {
	if name.ExplicitSchema {
		return string(name.SchemaName)
	}
	return "public"
}

// routineSignature is a routine's synced signature with its name quoted.
func routineSignature(function *metadatapb.FunctionMetadata) string {
	if rest, ok := strings.CutPrefix(function.Signature, function.Name); ok && strings.HasPrefix(rest, "(") {
		return quoteIdent(function.Name) + rest
	}
	return quoteIdent(function.Name) + "()"
}

func findFunction(schema *metadatapb.SchemaMetadata, identity string) *metadatapb.FunctionMetadata {
	for _, function := range schema.GetFunctions() {
		if metadataFuncIdentity(function) == identity {
			return function
		}
	}
	return nil
}

// createObjects creates the new tables, the new and rebuilt views and
// materialized views, and the new routines, each after what it depends on,
// and replaces the routines whose definition changes.
func (d *differ) createObjects() {
	r := d.r
	// New tables are created with the target's sequences in place, but for
	// the identities of new tables.
	clear(r.sequences)
	for _, schema := range d.to.schemas {
		for _, table := range schema.Tables {
			if d.from.table(schema.Name, table.Name) != nil {
				r.sequences[schema.Name+"\x00"+table.Name] = true
			}
		}
		for _, view := range schema.Views {
			if findView(d.from.byName[schema.Name], view.Name) != nil && !d.rebuilt[getObjectID(schema.Name, view.Name)] {
				r.sequences[schema.Name+"\x00"+view.Name] = true
			}
		}
		for _, view := range schema.MaterializedViews {
			if findMaterializedView(d.from.byName[schema.Name], view.Name) != nil && !d.rebuilt[getObjectID(schema.Name, view.Name)] {
				r.sequences[schema.Name+"\x00"+view.Name] = true
			}
		}
		for _, sequence := range schema.Sequences {
			if !isIdentitySequence(schema, sequence) || d.from.table(schema.Name, sequence.OwnerTable) != nil {
				r.sequences[schema.Name+"\x00"+sequence.Name] = true
			}
		}
	}
	var schemas []*metadatapb.SchemaMetadata
	for _, schema := range d.to.schemas {
		old := d.from.byName[schema.Name]
		// The sequences let what calls a new table's identity sequence follow
		// the table.
		subset := &metadatapb.SchemaMetadata{Name: schema.Name, Sequences: schema.Sequences}
		for _, table := range schema.Tables {
			if d.from.table(schema.Name, table.Name) == nil {
				subset.Tables = append(subset.Tables, table)
			}
		}
		for _, view := range schema.Views {
			if findView(old, view.Name) == nil || d.rebuilt[getObjectID(schema.Name, view.Name)] {
				subset.Views = append(subset.Views, view)
			}
		}
		for _, view := range schema.MaterializedViews {
			if findMaterializedView(old, view.Name) == nil || d.rebuilt[getObjectID(schema.Name, view.Name)] {
				subset.MaterializedViews = append(subset.MaterializedViews, view)
			}
		}
		for _, function := range schema.Functions {
			oldFunction := findFunction(old, metadataFuncIdentity(function))
			if oldFunction == nil || d.recreated[getObjectID(schema.Name, metadataFuncIdentity(function))] || routineKey(routineDefinition(oldFunction.Definition, d.from.database)) != routineKey(routineDefinition(function.Definition, d.to.database)) {
				subset.Functions = append(subset.Functions, function)
			}
		}
		schemas = append(schemas, subset)
	}
	for _, setting := range sessionSettings(schemas) {
		d.settings[setting] = true
	}
	r.awaitRoutines(schemas)
	stale := d.readsBackfilled()
	for _, object := range orderObjects(schemas) {
		var buf strings.Builder
		switch {
		case object.function != nil:
			delete(r.pendingRoutines, getObjectID(object.schema, metadataFuncIdentity(object.function)))
			typ := OpCreateFunction
			definition := r.routine(object.function)
			switch {
			case d.recreated[getObjectID(object.schema, metadataFuncIdentity(object.function))]:
				typ = OpAlterFunction
			case findFunction(d.from.byName[object.schema], metadataFuncIdentity(object.function)) != nil:
				typ = OpAlterFunction
				definition = replaceRoutine(definition)
			}
			d.add(phaseCreateObjects, MigrationOp{Type: typ, SchemaName: object.schema, ObjectName: object.function.Name, SQL: definition})
		case object.table != nil:
			r.writeTable(&buf, object.schema, object.table)
			d.addScript(phaseCreateObjects, OpCreateTable, object.schema, object.table.Name, buf.String())
		case object.view != nil:
			r.writeView(&buf, object.schema, object.view)
			d.addScript(phaseCreateObjects, OpCreateView, object.schema, object.view.Name, buf.String())
		case object.materializedView != nil:
			r.writeMaterializedView(&buf, object.schema, object.materializedView)
			d.addScript(phaseCreateObjects, OpCreateView, object.schema, object.materializedView.Name, buf.String())
			// It was populated before the backfill of a column it reads.
			if stale[getObjectID(object.schema, object.materializedView.Name)] {
				d.add(phaseRefreshViews, MigrationOp{Type: OpCreateView, SchemaName: object.schema, ObjectName: object.materializedView.Name,
					SQL: fmt.Sprintf("REFRESH MATERIALIZED VIEW %s.%s", quoteIdent(object.schema), quoteIdent(object.materializedView.Name))})
			}
		}
	}
	for _, deferred := range r.flushDefaults() {
		d.add(phaseCreateObjects, MigrationOp{Type: OpAlterColumn, SchemaName: deferred.schema, ObjectName: deferred.column, ParentObject: deferred.table, SQL: deferred.sql})
	}
	for _, lock := range r.flushLocks() {
		d.add(phaseComments, MigrationOp{Type: OpAlterTable, SchemaName: lock.schema, ObjectName: lock.table, ParentObject: lock.table, SQL: lock.sql})
	}
}

// diffGuards drops, creates and sets the policies, row-level security and
// triggers of tables. They go before anything else changes and come back once
// every object exists, so an UPDATE that fills a column fires no trigger.
func (d *differ) diffGuards() {
	// CockroachDB neither drops nor replaces a function a trigger executes.
	replaced := make(map[string]bool)
	for _, schema := range d.to.schemas {
		for _, function := range schema.Functions {
			old := findFunction(d.from.byName[schema.Name], metadataFuncIdentity(function))
			if old != nil && routineKey(routineDefinition(old.Definition, d.from.database)) != routineKey(routineDefinition(function.Definition, d.to.database)) {
				replaced[getObjectID(schema.Name, function.Name)] = true
			}
		}
	}
	executesDropped := func(trigger *metadatapb.TriggerMetadata) bool {
		schema, name, ok := triggerFunction(trigger)
		return ok && d.droppedRoutines[schema+"."+name]
	}
	policyKept := func(old, new *metadatapb.TableMetadata, policy *metadatapb.PolicyMetadata) bool {
		target := findPolicy(new, policy.Name)
		if target == nil || policyKey(target, columnTypes(new.Columns)) != policyKey(policy, columnTypes(old.Columns)) {
			return false
		}
		changed := retypedColumns(old, new)
		for _, column := range old.Columns {
			changed[column.Name] = changed[column.Name] || findColumn(new, column.Name) == nil
		}
		text := policy.UsingExpression + " " + policy.CheckExpression
		return !textReads(text, changed) && !d.policyCallsDropped(policy)
	}
	triggerKept := func(schema string, new *metadatapb.TableMetadata, trigger *metadatapb.TriggerMetadata) bool {
		target := findTrigger(new, trigger.Name)
		id := getObjectID(schema, new.Name)
		functionSchema, function, _ := triggerFunction(trigger)
		return target != nil && triggerKey(target) == triggerKey(trigger) && !executesDropped(trigger) &&
			!replaced[getObjectID(functionSchema, function)] && !d.backfilled[id] && !d.updated[id]
	}
	for _, schema := range d.from.schemas {
		for _, table := range schema.Tables {
			target := d.to.table(schema.Name, table.Name)
			name := quoteIdent(schema.Name) + "." + quoteIdent(table.Name)
			for _, trigger := range table.Triggers {
				// A dropped table takes its triggers and policies with it, but
				// a function they use may drop before it.
				if target == nil && executesDropped(trigger) || target != nil && !triggerKept(schema.Name, target, trigger) {
					d.add(phaseDropGuards, MigrationOp{Type: OpDropTrigger, SchemaName: schema.Name, ObjectName: trigger.Name, ParentObject: table.Name,
						SQL: fmt.Sprintf("DROP TRIGGER %s ON %s", quoteIdent(trigger.Name), name)})
				}
			}
			for _, policy := range table.Policies {
				if target == nil && d.policyCallsDropped(policy) || target != nil && !policyKept(table, target, policy) {
					d.add(phaseDropGuards, MigrationOp{Type: OpDropPolicy, SchemaName: schema.Name, ObjectName: policy.Name, ParentObject: table.Name,
						SQL: fmt.Sprintf("DROP POLICY %s ON %s", quoteIdent(policy.Name), name)})
				}
			}
			if target == nil {
				continue
			}
			if lift, _ := securityModes(table.RowLevelSecurity, table.ForceRowLevelSecurity, target.RowLevelSecurity, target.ForceRowLevelSecurity); len(lift) > 0 {
				d.add(phaseDropGuards, MigrationOp{Type: OpAlterTable, SchemaName: schema.Name, ObjectName: table.Name, ParentObject: table.Name,
					SQL: "ALTER TABLE " + name + " " + strings.Join(lift, ", ")})
			}
		}
	}
	for _, schema := range d.to.schemas {
		for _, table := range schema.Tables {
			old := d.from.table(schema.Name, table.Name)
			for _, policy := range table.Policies {
				if oldPolicy := findPolicy(old, policy.Name); oldPolicy == nil || !policyKept(old, table, oldPolicy) {
					d.add(phaseCreateGuards, MigrationOp{Type: OpCreatePolicy, SchemaName: schema.Name, ObjectName: policy.Name, ParentObject: table.Name,
						SQL: policyStatement(schema.Name, table.Name, policy)})
				}
			}
			if _, set := securityModes(old.GetRowLevelSecurity(), old.GetForceRowLevelSecurity(), table.RowLevelSecurity, table.ForceRowLevelSecurity); len(set) > 0 {
				d.add(phaseCreateGuards, MigrationOp{Type: OpAlterTable, SchemaName: schema.Name, ObjectName: table.Name, ParentObject: table.Name,
					SQL: fmt.Sprintf("ALTER TABLE %s.%s %s", quoteIdent(schema.Name), quoteIdent(table.Name), strings.Join(set, ", "))})
			}
			for _, trigger := range table.Triggers {
				if oldTrigger := findTrigger(old, trigger.Name); oldTrigger == nil || !triggerKept(schema.Name, table, oldTrigger) {
					d.add(phaseCreateGuards, MigrationOp{Type: OpCreateTrigger, SchemaName: schema.Name, ObjectName: trigger.Name, ParentObject: table.Name,
						SQL: triggerStatement(schema.Name, table.Name, trigger)})
				}
			}
		}
	}
}

// policyCallsDropped reports whether a policy calls a routine or a sequence the
// migration drops.
func (d *differ) policyCallsDropped(policy *metadatapb.PolicyMetadata) bool {
	return d.callsDropped(policy.UsingExpression) || d.callsDropped(policy.CheckExpression) ||
		d.callsDroppedSequence(policy.UsingExpression) || d.callsDroppedSequence(policy.CheckExpression)
}

// backfill sets a column's default, fills the rows already there with it and
// sets NOT NULL. Every other column with an ON UPDATE is assigned to itself
// so that it does not fire, and so is row-level TTL's expiration column when
// parameters, the table's when the backfill runs, set ttl_expire_after.
func (d *differ) backfill(phase int, schema string, table *metadatapb.TableMetadata, columns []*metadatapb.ColumnMetadata, column *metadatapb.ColumnMetadata, parameters []string) {
	name := quoteIdent(column.Name)
	add := func(typ MigrationOpType, sql string) {
		d.add(phase, MigrationOp{Type: typ, SchemaName: schema, ObjectName: column.Name, ParentObject: table.Name, SQL: sql})
	}
	tableName := quoteIdent(schema) + "." + quoteIdent(table.Name)
	add(OpAlterColumn, "ALTER TABLE "+tableName+" ALTER COLUMN "+name+" SET DEFAULT "+defaultExpression(column.Default))
	assignments := []string{name + " = " + defaultExpression(column.Default)}
	for _, other := range columns {
		if other.OnUpdate != "" && other.Name != column.Name {
			assignments = append(assignments, quoteIdent(other.Name)+" = "+quoteIdent(other.Name))
		}
	}
	if params, _ := storageParams(parameters); slices.ContainsFunc(params, func(param tree.StorageParam) bool { return param.Key == "ttl_expire_after" }) {
		assignments = append(assignments, "crdb_internal_expiration = crdb_internal_expiration")
	}
	add(OpAlterTable, fmt.Sprintf("UPDATE %s SET %s WHERE %s IS NULL", tableName, strings.Join(assignments, ", "), name))
	if !column.Nullable {
		add(OpAlterColumn, "ALTER TABLE "+tableName+" ALTER COLUMN "+name+" SET NOT NULL")
	}
}

// readsBackfilled returns the target's views and materialized views, by
// object ID, that read a backfilled table, directly or through another view.
func (d *differ) readsBackfilled() map[string]bool {
	stale := maps.Clone(d.backfilled)
	for changed := len(stale) > 0; changed; {
		changed = false
		for _, schema := range d.to.schemas {
			mark := func(name, definition string, dependencies []*metadatapb.DependencyColumn) {
				id := getObjectID(schema.Name, name)
				if !stale[id] && slices.ContainsFunc(viewReads(definition, dependencies), func(read string) bool { return stale[read] }) {
					stale[id], changed = true, true
				}
			}
			for _, view := range schema.Views {
				mark(view.Name, view.Definition, view.DependencyColumns)
			}
			for _, view := range schema.MaterializedViews {
				mark(view.Name, view.Definition, view.DependencyColumns)
			}
		}
	}
	return stale
}

func (r renderer) routine(function *metadatapb.FunctionMetadata) string {
	return routineDefinition(function.Definition, r.database)
}

// replaceRoutine turns a CREATE FUNCTION or CREATE PROCEDURE into CREATE OR
// REPLACE, on CockroachDB's tree.
func replaceRoutine(definition string) string {
	stmt, err := parseOne(definition)
	if err != nil {
		return definition
	}
	routine, ok := stmt.(*tree.CreateRoutine)
	if !ok {
		return definition
	}
	routine.Replace = true
	return tree.AsString(routine)
}

// addScript adds the statements a definition writer wrote, one op each, split
// by CockroachDB's parser so a quoted semicolon stays inside its statement.
// The first is the object's own; the rest (comments, indexes) are typed by
// their leading keywords.
func (d *differ) addScript(phase int, typ MigrationOpType, schema, object, script string) {
	stmts, err := crparser.Parse(script)
	if err != nil {
		// The renderer wrote the script; keep it whole rather than guess.
		d.add(phase, MigrationOp{Type: typ, SchemaName: schema, ObjectName: object, SQL: statement(script)})
		return
	}
	for i, parsed := range stmts {
		stmt := statement(parsed.SQL)
		if stmt == "" {
			continue
		}
		op := MigrationOp{Type: typ, SchemaName: schema, ObjectName: object, SQL: stmt}
		if i > 0 {
			switch {
			case strings.HasPrefix(stmt, "COMMENT ON"):
				op.Type = OpComment
				d.add(phaseComments, op)
				continue
			case strings.HasPrefix(stmt, "CREATE"):
				op.Type = OpCreateIndex
				op.ParentObject = object
			default:
				op.Type = OpAlterTable
			}
		}
		d.add(phase, op)
	}
}

func (d *differ) comment(schema, object, parent, target, comment string) {
	text := "NULL"
	if comment != "" {
		text = "'" + escapeSingleQuote(comment) + "'"
	}
	d.add(phaseComments, MigrationOp{Type: OpComment, SchemaName: schema, ObjectName: object, ParentObject: parent,
		SQL: fmt.Sprintf("COMMENT ON %s IS %s", target, text)})
}

func (d *differ) constraintComment(schema, table, name, comment string) {
	d.comment(schema, name, table, fmt.Sprintf("CONSTRAINT %s ON %s.%s", quoteIdent(name), quoteIdent(schema), quoteIdent(table)), comment)
}

// statement trims a rendered statement of its terminator and spacing.
func statement(s string) string {
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), ";"))
}

// storageParamChanges returns the storage parameters to set and the keys to
// reset to take a table from one list of them to another. Resetting ttl
// resets every row-level TTL parameter, so a table losing TTL resets ttl
// alone.
func storageParamChanges(from, to []string) (tree.StorageParams, []string, error) {
	oldParams, err := storageParams(from)
	if err != nil {
		return nil, nil, err
	}
	newParams, err := storageParams(to)
	if err != nil {
		return nil, nil, err
	}
	value := func(params tree.StorageParams, key string) (string, bool) {
		for _, param := range params {
			if param.Key == key {
				return storageParamKey(param.Value), true
			}
		}
		return "", false
	}
	_, keepsTTL := value(newParams, "ttl")
	var reset []string
	for _, param := range oldParams {
		if _, ok := value(newParams, param.Key); ok {
			continue
		}
		if !keepsTTL && strings.HasPrefix(param.Key, "ttl") && param.Key != "ttl" {
			continue
		}
		reset = append(reset, param.Key)
	}
	var set tree.StorageParams
	for _, param := range newParams {
		if old, ok := value(oldParams, param.Key); !ok || old != storageParamKey(param.Value) {
			set = append(set, param)
		}
	}
	return set, reset, nil
}
