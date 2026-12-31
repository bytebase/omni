package catalog

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	metadatapb "github.com/bytebase/omni/metadata"
	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
	plparser "github.com/bytebase/omni/pg/plpgsql/parser"
	"google.golang.org/protobuf/proto"
)

// MetadataMigrationOptions configures MetadataMigration.
type MetadataMigrationOptions struct {
	// SourceSearchPath is the configured search_path for oldMeta, keeping any
	// explicit system schemas (such as pg_catalog) in position.
	SourceSearchPath []string
	// TargetSearchPath is the configured search_path for newMeta, keeping any
	// explicit system schemas (such as pg_catalog) in position.
	TargetSearchPath []string
	// SkipSchemas lists schema names excluded from migration generation and
	// preflight validation (for example, backup schemas).
	SkipSchemas []string
	// Version is the PostgreSQL release the migration runs on, whose
	// semantics both catalogs simulate. A release refuses a migration that
	// writes syntax a later release added. Zero, an unknown release, builds
	// catalogs of defaultVersion and refuses no syntax.
	Version Version
}

// MetadataMigration generates the migration SQL between two synced metadata
// snapshots using omni's PostgreSQL catalog.
//
// An object omni cannot install as the snapshot defines it (a stand-in, or one
// left out) is safe to leave in place only when it is the same on both sides: the
// two loads then agree on it and the diff skips it. Where it differs, the diff would
// compare stand-ins, so the migration is refused rather than guessed.
//
// Each snapshot installs what its server took, whatever opts.Version is; the
// version decides the DDL the migration may write.
func MetadataMigration(ctx context.Context, oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, opts MetadataMigrationOptions) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if oldMeta == nil {
		oldMeta = &metadatapb.DatabaseSchemaMetadata{}
	}
	if newMeta == nil {
		newMeta = &metadatapb.DatabaseSchemaMetadata{}
	}
	skipSchemas := make(map[string]bool, len(opts.SkipSchemas))
	for _, s := range opts.SkipSchemas {
		if s != "" {
			skipSchemas[s] = true
		}
	}

	oldMeta, newMeta = withKnownNotNullFacts(oldMeta, newMeta)
	from, fromReport, err := loadMetadataForMigration(ctx, oldMeta, opts.SourceSearchPath, opts.Version)
	if err != nil {
		return "", fmt.Errorf("failed to load source schema: %w", err)
	}
	to, toReport, err := loadMetadataForMigration(ctx, newMeta, opts.TargetSearchPath, opts.Version)
	if err != nil {
		return "", fmt.Errorf("failed to load target schema: %w", err)
	}
	// $user expands to the session login, which this layer does not have, so it stays
	// unresolved and rejectAmbiguousUserTypes refuses the migrations it would decide.
	sourceSearchPath := opts.SourceSearchPath
	targetSearchPath := opts.TargetSearchPath
	sourceDrops := sourceOnlyMissingDrops(oldMeta, newMeta, fromReport, toReport)
	if err := unloadableChanges(oldMeta, newMeta, sourceDrops, skipSchemas, fromReport, toReport); err != nil {
		return "", err
	}
	if err := refuseUnsupportedCompositeReordering(oldMeta, newMeta, skipSchemas); err != nil {
		return "", err
	}
	if err := refuseUnsupportedCollationChanges(oldMeta, newMeta, skipSchemas); err != nil {
		return "", err
	}
	if err := refuseUnsupportedExternalTableChanges(oldMeta, newMeta, skipSchemas); err != nil {
		return "", err
	}
	if err := refuseUnsupportedSnapshotObjectChanges(oldMeta, newMeta, skipSchemas); err != nil {
		return "", err
	}
	diff := Diff(from, to)
	if err := refuseEnumValueRemoval(diff, skipSchemas); err != nil {
		return "", err
	}
	extraRoutineOps := routineDefaultAlterOps(oldMeta, newMeta, nil, from, to, skipSchemas)
	extraComments := unloadedCommentOps(oldMeta, newMeta, skipSchemas)
	extraDatabaseOps := databaseOwnerAlterOps(oldMeta, newMeta)
	if diff.IsEmpty() && len(sourceDrops) == 0 && len(extraRoutineOps) == 0 && len(extraComments) == 0 && len(extraDatabaseOps) == 0 {
		return "", nil
	}
	if err := rejectAmbiguousUserTypes(oldMeta, newMeta, sourceSearchPath, targetSearchPath, skipSchemas); err != nil {
		return "", err
	}
	plan := GenerateMigration(from, to, diff)
	orderTypeAndTableCreates(plan, newMeta, targetSearchPath)
	restoreIndexDefinitions(plan, newMeta)
	restoreRoutineDefinitionsForDefaults(plan, oldMeta, newMeta, from, to, skipSchemas)
	restored, releasedRoutines, err := restoreUnloadableDependentViews(plan, from, oldMeta, newMeta, sourceSearchPath, sourceDrops, skipSchemas, fromReport, toReport)
	if err != nil {
		return "", err
	}
	if err := releaseCompositeBeforeTableDrop(plan, oldMeta, newMeta, restored, releasedRoutines, sourceSearchPath, targetSearchPath); err != nil {
		return "", err
	}
	restoreRebuiltMatViewIndexes(plan, newMeta)
	restoreRecreatedViewComments(plan, newMeta)
	appendUnloadedCommentOps(plan, extraComments)
	plan.Ops = append(plan.Ops, extraDatabaseOps...)
	plan.Ops = insertSourceOnlyDrops(plan.Ops, sourceDrops)
	if len(skipSchemas) > 0 {
		plan = plan.Filter(func(op MigrationOp) bool {
			return !opTargetsSkippedSchema(op, skipSchemas)
		})
	}
	if refuse := newRelease(opts.Version).refuseSyntax; opts.Version != 0 && refuse != nil {
		if err := refuseMigrationSyntax(plan, opts.Version, refuse); err != nil {
			return "", err
		}
	}
	return plan.SQL(), nil
}

// withKnownNotNullFacts returns the two snapshots with the NOT NULL
// constraint facts of each column NOT NULL in both (name, NO INHERIT,
// validity, locality, comment) copied to the snapshot that records none from
// the one that does: a snapshot synced before PostgreSQL 18 or before the sync
// read them, or a target that came through Bytebase's API, which does not
// carry them. A partition's NOT NULL constraints are copied the same way, as
// a list (unknownPartitionNotNulls), and so are the comments on the
// constraints both name alike where the target carries no such comment at
// all, as an API that carries the names and not the comments sends. The
// source is a sync, so a source that records no partition's constraint or no
// comment holds none: the migration adds the target's first ones. A target
// that records none anywhere is the API's until it carries them, so the
// migration does not drop the source's last ones. A fact one side does not
// know is no change, so the migration renames, re-validates, re-inherits,
// comments or drops no constraint for its absence. The inputs are not
// modified.
func withKnownNotNullFacts(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata) (*metadatapb.DatabaseSchemaMetadata, *metadatapb.DatabaseSchemaMetadata) {
	type columnKey struct{ schema, table, column string }
	index := func(meta *metadatapb.DatabaseSchemaMetadata) map[columnKey]*metadatapb.ColumnMetadata {
		columns := make(map[columnKey]*metadatapb.ColumnMetadata)
		for _, schema := range meta.GetSchemas() {
			add := func(table string, cols []*metadatapb.ColumnMetadata) {
				for _, col := range cols {
					if !col.GetNullable() {
						columns[columnKey{schema.GetName(), table, col.GetName()}] = col
					}
				}
			}
			for _, table := range schema.GetTables() {
				add(table.GetName(), table.GetColumns())
			}
			for _, table := range schema.GetExternalTables() {
				add(table.GetName(), table.GetColumns())
			}
		}
		return columns
	}
	// fill reports the columns of to whose facts from knows and to does not.
	fill := func(from, to map[columnKey]*metadatapb.ColumnMetadata, comments bool) map[columnKey]*metadatapb.ColumnMetadata {
		missing := make(map[columnKey]*metadatapb.ColumnMetadata)
		for key, col := range to {
			known, ok := from[key]
			switch {
			case !ok || known.GetNotNullConstraintName() == "":
			case col.GetNotNullConstraintName() == "":
				missing[key] = known
			case comments && col.GetNotNullConstraintName() == known.GetNotNullConstraintName() && known.GetNotNullConstraintComment() != "":
				facts := proto.CloneOf(col)
				facts.NotNullConstraintComment = known.GetNotNullConstraintComment()
				missing[key] = facts
			}
		}
		return missing
	}
	// fillPartitions reports the partitions of to whose constraints from
	// knows and to does not; target says to is the target.
	fillPartitions := func(from, to *metadatapb.DatabaseSchemaMetadata, comments, target bool) map[partitionKey][]*metadatapb.NotNullConstraintMetadata {
		known := partitionNotNullLists(from)
		unknown := unknownPartitionNotNulls(to, target)
		missing := make(map[partitionKey][]*metadatapb.NotNullConstraintMetadata)
		for key, list := range partitionNotNullLists(to) {
			if unknown[key] {
				if len(known[key]) > 0 {
					missing[key] = known[key]
				}
				continue
			}
			if !comments || len(known[key]) == 0 {
				continue
			}
			filled := cloneNotNullConstraints(list)
			changed := false
			for _, nn := range filled {
				for _, k := range known[key] {
					if k.GetColumn() == nn.GetColumn() && k.GetName() == nn.GetName() && k.GetComment() != "" {
						nn.Comment, changed = k.GetComment(), true
					}
				}
			}
			if changed {
				missing[key] = filled
			}
		}
		return missing
	}
	apply := func(meta *metadatapb.DatabaseSchemaMetadata, facts map[columnKey]*metadatapb.ColumnMetadata, partitions map[partitionKey][]*metadatapb.NotNullConstraintMetadata) *metadatapb.DatabaseSchemaMetadata {
		if len(facts) == 0 && len(partitions) == 0 {
			return meta
		}
		meta = proto.CloneOf(meta)
		for key, col := range index(meta) {
			if known, ok := facts[key]; ok {
				col.NotNullConstraintName = known.GetNotNullConstraintName()
				col.NotNullNoInherit = known.GetNotNullNoInherit()
				col.NotNullNotValidated = known.GetNotNullNotValidated()
				col.NotNullInherited = known.GetNotNullInherited()
				col.NotNullConstraintComment = known.GetNotNullConstraintComment()
			}
		}
		for _, schema := range meta.GetSchemas() {
			for _, table := range schema.GetTables() {
				forEachPartition(schema.GetName(), table, func(partitionSchema string, p *metadatapb.TablePartitionMetadata) {
					if list, ok := partitions[partitionKey{partitionSchema, p.GetName()}]; ok {
						p.NotNullConstraints = cloneNotNullConstraints(list)
					}
				})
			}
		}
		return meta
	}
	oldColumns, newColumns := index(oldMeta), index(newMeta)
	comments := !carriesNotNullComments(newMeta)
	return apply(oldMeta, fill(newColumns, oldColumns, false), fillPartitions(newMeta, oldMeta, false, false)),
		apply(newMeta, fill(oldColumns, newColumns, comments), fillPartitions(oldMeta, newMeta, comments, true))
}

// carriesNotNullComments reports whether meta records a comment on any NOT
// NULL constraint. One that records none may come from a client that does
// not carry them, and a NOT NULL constraint comment is then unknown.
func carriesNotNullComments(meta *metadatapb.DatabaseSchemaMetadata) bool {
	carries := false
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			for _, col := range table.GetColumns() {
				carries = carries || col.GetNotNullConstraintComment() != ""
			}
			forEachPartition(schema.GetName(), table, func(_ string, p *metadatapb.TablePartitionMetadata) {
				for _, nn := range p.GetNotNullConstraints() {
					carries = carries || nn.GetComment() != ""
				}
			})
		}
		for _, table := range schema.GetExternalTables() {
			for _, col := range table.GetColumns() {
				carries = carries || col.GetNotNullConstraintComment() != ""
			}
		}
	}
	return carries
}

// partitionKey names a partition by its schema and name.
type partitionKey struct{ schema, name string }

// partitionNotNullLists returns the NOT NULL constraints meta records for
// each of its partitions.
func partitionNotNullLists(meta *metadatapb.DatabaseSchemaMetadata) map[partitionKey][]*metadatapb.NotNullConstraintMetadata {
	lists := make(map[partitionKey][]*metadatapb.NotNullConstraintMetadata)
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			forEachPartition(schema.GetName(), table, func(partitionSchema string, p *metadatapb.TablePartitionMetadata) {
				lists[partitionKey{partitionSchema, p.GetName()}] = p.GetNotNullConstraints()
			})
		}
	}
	return lists
}

// unknownPartitionNotNulls returns the partitions of meta whose NOT NULL
// constraints meta does not know. A partition records none when its snapshot
// does not carry them, and when it holds none, which on PostgreSQL 18 it can
// only do while its table has no NOT NULL column. A list is unknown where it
// is empty and either the partition's table has a NOT NULL column or, for a
// target, no partition of meta records one, as a client that does not carry
// them sends.
func unknownPartitionNotNulls(meta *metadatapb.DatabaseSchemaMetadata, target bool) map[partitionKey]bool {
	carries := false
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			forEachPartition(schema.GetName(), table, func(_ string, p *metadatapb.TablePartitionMetadata) {
				carries = carries || len(p.GetNotNullConstraints()) > 0
			})
		}
	}
	unknown := make(map[partitionKey]bool)
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			notNull := slices.ContainsFunc(table.GetColumns(), func(col *metadatapb.ColumnMetadata) bool { return !col.GetNullable() })
			forEachPartition(schema.GetName(), table, func(partitionSchema string, p *metadatapb.TablePartitionMetadata) {
				if len(p.GetNotNullConstraints()) == 0 && (notNull || target && !carries) {
					unknown[partitionKey{partitionSchema, p.GetName()}] = true
				}
			})
		}
	}
	return unknown
}

func cloneNotNullConstraints(list []*metadatapb.NotNullConstraintMetadata) []*metadatapb.NotNullConstraintMetadata {
	out := make([]*metadatapb.NotNullConstraintMetadata, len(list))
	for i, nn := range list {
		out[i] = proto.CloneOf(nn)
	}
	return out
}

// refuseMigrationSyntax refuses a migration for release v whose statements
// write syntax a later release added, which v's grammar refuses (refuse): the
// target snapshot holds an object only a later release defines, such as a
// virtual generated column, a NOT ENFORCED constraint, or a SQL or PL/pgSQL
// routine whose body writes RETURNING WITH.
func refuseMigrationSyntax(plan *MigrationPlan, v Version, refuse func(nodes.Node) error) error {
	for _, op := range plan.Ops {
		list, err := pgparser.ParseRelease(op.SQL, int(v))
		if err != nil || list == nil {
			continue
		}
		for _, item := range list.Items {
			stmt := unwrapRawStmt(item)
			err := refuse(stmt)
			if err == nil {
				err = refuseSQLBodySyntax(stmt, v, refuse)
			}
			if err != nil {
				return fmt.Errorf("PostgreSQL %d cannot run the migration's statement %q: %w", v, op.SQL, err)
			}
		}
	}
	return nil
}

// refuseSQLBodySyntax refuses a LANGUAGE sql or plpgsql routine's string body
// that writes syntax release v lacks (refuse), which v's validator parses at
// CREATE FUNCTION: each statement of a SQL body, and each SQL statement and
// expression of a PL/pgSQL body (plpgsqlSQLTexts).
//
// pg: src/backend/executor/functions.c — fmgr_sql_validator
// pg: src/pl/plpgsql/src/pl_handler.c — plpgsql_validator
func refuseSQLBodySyntax(stmt nodes.Node, v Version, refuse func(nodes.Node) error) error {
	fn, ok := stmt.(*nodes.CreateFunctionStmt)
	if !ok || fn.SqlBody != nil || fn.Options == nil {
		return nil
	}
	var language, body string
	for _, item := range fn.Options.Items {
		de, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		switch strings.ToLower(de.Defname) {
		case "language":
			language = strings.ToLower(defElemString(de))
		case "as":
			if list, ok := de.Arg.(*nodes.List); ok && len(list.Items) > 0 {
				body = stringVal(list.Items[0])
			}
		}
	}
	var texts []string
	switch language {
	case "sql":
		texts = []string{body}
	case "plpgsql":
		block, err := plparser.Parse(body)
		if err != nil {
			return nil
		}
		texts = plpgsqlSQLTexts(block)
	default:
		return nil
	}
	for _, text := range texts {
		list, err := pgparser.ParseRelease(text, int(v))
		if err != nil || list == nil {
			continue
		}
		for _, item := range list.Items {
			if err := refuse(unwrapRawStmt(item)); err != nil {
				return err
			}
		}
	}
	return nil
}

func opTargetsSkippedSchema(op MigrationOp, skipSchemas map[string]bool) bool {
	if op.SchemaName != "" && skipSchemas[op.SchemaName] {
		return true
	}
	if op.secondarySchema != "" && skipSchemas[op.secondarySchema] {
		return true
	}
	if op.SchemaName != "" {
		return false
	}
	switch op.Type {
	case OpCreateSchema, OpDropSchema, OpAlterSchema:
		return skipSchemas[op.ObjectName]
	case OpComment:
		if target, ok := parseCommentTarget(op.SQL); ok && target.kind != "EVENT TRIGGER" && len(target.parts) >= 1 {
			return skipSchemas[target.parts[0]]
		}
		if op.ObjType == 'n' {
			return skipSchemas[op.ObjectName]
		}
		if op.ObjType == 'E' {
			return false
		}
		schemaName, _, _ := strings.Cut(op.ObjectName, ".")
		return skipSchemas[schemaName]
	case OpGrant, OpRevoke:
		if op.ObjType == 'n' {
			return skipSchemas[op.ObjectName]
		}
		schemaName, _, _ := strings.Cut(op.ObjectName, ".")
		return skipSchemas[schemaName]
	default:
		return false
	}
}

func refuseUnsupportedCollationChanges(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, skipSchemas map[string]bool) error {
	return refuseUnsupportedSchemaObjects(
		oldMeta, newMeta, skipSchemas,
		func(s *metadatapb.SchemaMetadata) []namedProtoMessage {
			out := make([]namedProtoMessage, 0, len(s.GetCollations()))
			for _, col := range s.GetCollations() {
				cp := proto.CloneOf(col)
				if cp != nil {
					cp.Comment = ""
				}
				out = append(out, namedProtoMessage{name: col.GetName(), msg: cp})
			}
			return out
		},
		"user-defined collations",
		"collation DDL is not supported",
	)
}

func refuseUnsupportedExternalTableChanges(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, skipSchemas map[string]bool) error {
	return refuseUnsupportedSchemaObjects(
		oldMeta, newMeta, skipSchemas,
		func(s *metadatapb.SchemaMetadata) []namedProtoMessage {
			out := make([]namedProtoMessage, 0, len(s.GetExternalTables()))
			for _, ext := range s.GetExternalTables() {
				cp := proto.CloneOf(ext)
				if cp != nil {
					cp.Comment = ""
					for _, col := range cp.GetColumns() {
						if col != nil {
							col.Comment = ""
						}
					}
					for i, tr := range cp.GetTriggers() {
						if tr == nil {
							continue
						}
						// An older sync stored a trigger as its statement.
						if parts, ok := TriggerParts(tr.GetBody()); ok && tr.GetLevel() == "" {
							parts.Name, parts.SkipDump = tr.GetName(), tr.GetSkipDump()
							tr = parts
							cp.Triggers[i] = parts
						}
						tr.Comment = ""
					}
					for _, chk := range cp.GetCheckConstraints() {
						if chk != nil {
							chk.Comment = ""
						}
					}
				}
				out = append(out, namedProtoMessage{name: ext.GetName(), msg: cp})
			}
			return out
		},
		"external tables",
		"external table DDL is not supported",
	)
}

func refuseUnsupportedSnapshotObjectChanges(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, skipSchemas map[string]bool) error {
	if err := refuseUnsupportedSchemaObjects(
		oldMeta, newMeta, skipSchemas,
		func(s *metadatapb.SchemaMetadata) []namedProtoMessage {
			out := make([]namedProtoMessage, 0, len(s.GetRangeTypes()))
			for _, rt := range s.GetRangeTypes() {
				cp := proto.CloneOf(rt)
				if cp != nil {
					cp.Comment = ""
				}
				out = append(out, namedProtoMessage{name: rt.GetName(), msg: cp})
			}
			return out
		},
		"range types",
		"range type DDL is not supported",
	); err != nil {
		return err
	}
	if err := refuseUnsupportedDatabaseObjects(
		oldMeta, newMeta,
		func(m *metadatapb.DatabaseSchemaMetadata) []namedProtoMessage {
			out := make([]namedProtoMessage, 0, len(m.GetForeignServers()))
			for _, fs := range m.GetForeignServers() {
				out = append(out, namedProtoMessage{name: fs.GetName(), msg: fs})
			}
			return out
		},
		"foreign servers",
		"foreign server DDL is not supported",
	); err != nil {
		return err
	}
	return refuseUnsupportedDatabaseObjects(
		oldMeta, newMeta,
		func(m *metadatapb.DatabaseSchemaMetadata) []namedProtoMessage {
			out := make([]namedProtoMessage, 0, len(m.GetForeignDataWrappers()))
			for _, fdw := range m.GetForeignDataWrappers() {
				out = append(out, namedProtoMessage{name: fdw.GetName(), msg: fdw})
			}
			return out
		},
		"foreign data wrappers",
		"foreign data wrapper DDL is not supported",
	)
}

type namedProtoMessage struct {
	name string
	msg  proto.Message
}

func refuseUnsupportedSchemaObjects(
	oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata,
	skipSchemas map[string]bool,
	items func(*metadatapb.SchemaMetadata) []namedProtoMessage,
	noun, reason string,
) error {
	collect := func(meta *metadatapb.DatabaseSchemaMetadata) map[string]proto.Message {
		out := make(map[string]proto.Message)
		for _, s := range meta.GetSchemas() {
			if skipSchemas[s.GetName()] {
				continue
			}
			for _, item := range items(s) {
				out[objectKey(s.GetName(), item.name)] = item.msg
			}
		}
		return out
	}
	return diffNamedProtoMaps(collect(oldMeta), collect(newMeta), true, noun, reason)
}

func refuseUnsupportedDatabaseObjects(
	oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata,
	items func(*metadatapb.DatabaseSchemaMetadata) []namedProtoMessage,
	noun, reason string,
) error {
	collect := func(meta *metadatapb.DatabaseSchemaMetadata) map[string]proto.Message {
		out := make(map[string]proto.Message)
		for _, item := range items(meta) {
			out[item.name] = item.msg
		}
		return out
	}
	return diffNamedProtoMaps(collect(oldMeta), collect(newMeta), false, noun, reason)
}

func diffNamedProtoMaps(oldMap, newMap map[string]proto.Message, schemaQualified bool, noun, reason string) error {
	formatName := func(key string) string {
		if schemaQualified {
			schemaName, objName := splitObjectKey(key)
			return quoteQualified(schemaName, objName)
		}
		return quoteIdentAlways(key)
	}
	var changed []string
	for key, oldMsg := range oldMap {
		if !proto.Equal(oldMsg, newMap[key]) {
			changed = append(changed, formatName(key))
		}
	}
	for key := range newMap {
		if _, seen := oldMap[key]; !seen {
			changed = append(changed, formatName(key))
		}
	}
	if len(changed) == 0 {
		return nil
	}
	slices.Sort(changed)
	return fmt.Errorf("cannot generate a migration for %s (%s): %s", noun, strings.Join(changed, ", "), reason)
}

type routineDefEntry struct {
	key        string
	schemaName string
	identity   string
	definition string
}

func routineDefIdentity(cat *Catalog, schemaName, routineName, signature, definition string) string {
	if cat != nil && definition != "" {
		if stmt, err := parseStatement[*nodes.CreateFunctionStmt](definition); err == nil {
			argStrs := make([]string, 0)
			resolved := true
			if stmt.Parameters != nil {
				for _, item := range stmt.Parameters.Items {
					fp, ok := item.(*nodes.FunctionParameter)
					if !ok || fp.Mode == nodes.FUNC_PARAM_OUT || fp.Mode == nodes.FUNC_PARAM_TABLE || fp.ArgType == nil {
						continue
					}
					toid, _, err := cat.ResolveType(convertTypeNameToInternal(fp.ArgType))
					if err != nil {
						resolved = false
						break
					}
					argStrs = append(argStrs, cat.FormatType(toid, -1))
				}
			}
			if resolved {
				return fmt.Sprintf("%s.%s(%s)", schemaName, routineName, strings.Join(argStrs, ","))
			}
		}
	}
	return fmt.Sprintf("%s.%s(%s)", schemaName, routineName, normalizeRoutineArgs(routineArgs(signature, definition)))
}

func collectRoutineDefinitions(meta *metadatapb.DatabaseSchemaMetadata, cat *Catalog, skipSchemas map[string]bool) map[string]routineDefEntry {
	out := make(map[string]routineDefEntry)
	for _, s := range meta.GetSchemas() {
		if skipSchemas[s.GetName()] {
			continue
		}
		for _, fn := range s.GetFunctions() {
			if fn.GetDefinition() == "" {
				continue
			}
			key := routineDefIdentity(cat, s.GetName(), fn.GetName(), fn.GetSignature(), fn.GetDefinition())
			out[key] = routineDefEntry{
				key:        key,
				schemaName: s.GetName(),
				identity:   key,
				definition: fn.GetDefinition(),
			}
		}
		for _, proc := range s.GetProcedures() {
			if proc.GetDefinition() == "" {
				continue
			}
			key := routineDefIdentity(cat, s.GetName(), proc.GetName(), proc.GetSignature(), proc.GetDefinition())
			out[key] = routineDefEntry{
				key:        key,
				schemaName: s.GetName(),
				identity:   key,
				definition: proc.GetDefinition(),
			}
		}
	}
	return out
}

func normalizeRoutineDDL(def string, orReplace bool) string {
	trimmed := strings.TrimRight(strings.TrimSpace(def), ";")
	trimmed = strings.TrimSpace(trimmed)
	upper := strings.ToUpper(trimmed)
	if orReplace {
		switch {
		case strings.HasPrefix(upper, "CREATE OR REPLACE "):
			return trimmed
		case strings.HasPrefix(upper, "CREATE FUNCTION "):
			return "CREATE OR REPLACE FUNCTION " + trimmed[len("CREATE FUNCTION "):]
		case strings.HasPrefix(upper, "CREATE PROCEDURE "):
			return "CREATE OR REPLACE PROCEDURE " + trimmed[len("CREATE PROCEDURE "):]
		}
		return trimmed
	}
	if strings.HasPrefix(upper, "CREATE OR REPLACE FUNCTION ") {
		return "CREATE FUNCTION " + trimmed[len("CREATE OR REPLACE FUNCTION "):]
	}
	if strings.HasPrefix(upper, "CREATE OR REPLACE PROCEDURE ") {
		return "CREATE PROCEDURE " + trimmed[len("CREATE OR REPLACE PROCEDURE "):]
	}
	return trimmed
}

func toProcDefaultsByKey(to *Catalog) map[string]bool {
	out := make(map[string]bool)
	if to == nil {
		return out
	}
	for _, up := range to.userProcs {
		if up.NArgDefaults <= 0 || up.Schema == nil {
			continue
		}
		out[funcIdentity(to, up)] = true
	}
	return out
}

func stmtHasUnsupportedRoutineOptions(def string) bool {
	if def == "" {
		return false
	}
	stmt, err := parseStatement[*nodes.CreateFunctionStmt](def)
	if err != nil {
		return false
	}
	if stmt.Parameters != nil {
		for _, item := range stmt.Parameters.Items {
			if fp, ok := item.(*nodes.FunctionParameter); ok && fp.Defexpr != nil {
				return true
			}
		}
	}
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			switch strings.ToLower(de.Defname) {
			case "set", "cost", "rows", "support", "transform", "window":
				return true
			}
		}
	}
	return false
}

func restoreRoutineDefinitionsForDefaults(plan *MigrationPlan, oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, from, to *Catalog, skipSchemas map[string]bool) {
	newDefs := collectRoutineDefinitions(newMeta, to, skipSchemas)
	hasDefaults := toProcDefaultsByKey(to)
	handled := make(map[string]bool)
	for i, op := range plan.Ops {
		if op.Type != OpCreateFunction && op.Type != OpAlterFunction {
			continue
		}
		entry, ok := newDefs[op.ObjectName]
		if !ok {
			continue
		}
		handled[op.ObjectName] = true
		if !hasDefaults[op.ObjectName] && !stmtHasUnsupportedRoutineOptions(entry.definition) {
			continue
		}
		plan.Ops[i].SQL = normalizeRoutineDDL(entry.definition, op.Type == OpAlterFunction)
	}
	extraOps := routineDefaultAlterOps(oldMeta, newMeta, handled, from, to, skipSchemas)
	plan.Ops = append(plan.Ops, extraOps...)
}

func routineDefaultAlterOps(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, handled map[string]bool, from, to *Catalog, skipSchemas map[string]bool) []MigrationOp {
	oldDefs := collectRoutineDefinitions(oldMeta, from, skipSchemas)
	newDefs := collectRoutineDefinitions(newMeta, to, skipSchemas)
	hasDefaults := toProcDefaultsByKey(to)
	keys := make([]string, 0, len(newDefs))
	for k := range newDefs {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var ops []MigrationOp
	for _, key := range keys {
		if handled != nil && handled[key] {
			continue
		}
		newEntry := newDefs[key]
		oldEntry, existed := oldDefs[key]
		if !existed {
			continue
		}
		if !hasDefaults[key] && !stmtHasUnsupportedRoutineOptions(newEntry.definition) && !stmtHasUnsupportedRoutineOptions(oldEntry.definition) {
			continue
		}
		if normalizeRoutineDDL(oldEntry.definition, true) == normalizeRoutineDDL(newEntry.definition, true) {
			continue
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterFunction,
			SchemaName:    newEntry.schemaName,
			ObjectName:    newEntry.identity,
			SQL:           normalizeRoutineDDL(newEntry.definition, true),
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'f',
			Priority:      PriorityFunction,
		})
	}
	return ops
}

// loadMetadataForMigration installs a snapshot under the search path its database
// is configured with, which its view bodies resolve against.
func loadMetadataForMigration(ctx context.Context, meta *metadatapb.DatabaseSchemaMetadata, searchPath []string, v Version) (*Catalog, *LoadMetadataReport, error) {
	c := NewWithVersion(v)
	if len(searchPath) > 0 {
		c.SetSearchPath(searchPath)
	}
	loaded := &metadatapb.DatabaseSchemaMetadata{}
	if meta != nil {
		loaded = withIdentityColumns(meta)
	}
	report, err := c.LoadMetadata(ctx, loaded, LoadMetadataOptions{Full: true})
	if err != nil {
		return nil, nil, err
	}
	c.installMigrationBehaviorObjects(loaded, report)
	return c, report, nil
}

func (c *Catalog) installMigrationBehaviorObjects(meta *metadatapb.DatabaseSchemaMetadata, report *LoadMetadataReport) {
	if meta == nil {
		return
	}
	if report.Missing == nil {
		report.Missing = make(map[string]error)
	}
	installTrigger := func(schemaName, relName string, tr *metadatapb.TriggerMetadata) {
		key := "trg:" + schemaName + "." + relName + "." + tr.GetName()
		if strings.TrimSpace(tr.GetBody()) == "" {
			report.Missing[key] = errors.New("trigger has no body")
			return
		}
		stmt, err := parseStatement[*nodes.CreateTrigStmt](TriggerStatement(schemaName, relName, tr))
		if err != nil {
			report.Missing[key] = err
			return
		}
		if stmt.Relation == nil {
			stmt.Relation = &nodes.RangeVar{Schemaname: schemaName, Relname: relName}
		} else if stmt.Relation.Schemaname == "" {
			stmt.Relation.Schemaname = schemaName
		}
		if tr.GetName() != "" && stmt.Trigname == "" {
			stmt.Trigname = tr.GetName()
		}
		if err := c.CreateTriggerStmt(stmt); err != nil {
			report.Missing[key] = err
			return
		}
		if rel := c.GetRelation(schemaName, relName); rel != nil {
			trigName := cmp.Or(stmt.Trigname, tr.GetName())
			for _, installed := range c.TriggersOf(rel.OID) {
				if installed.Name == trigName && installed.ParentTriggerOID == 0 {
					installed.Enabled = triggerCode(tr)
					if tr.GetSkipDump() {
						c.markExtensionMembers(installed.OID, installed.OID+1, "")
					}
					if tr.GetComment() != "" {
						c.comments[commentKey{ObjType: 'g', ObjOID: installed.OID}] = tr.GetComment()
					}
					break
				}
			}
		}
	}
	installRule := func(schemaName, relName string, rule *metadatapb.RuleMetadata) {
		key := "rule:" + schemaName + "." + relName + "." + rule.GetName()
		statement := ruleStatement(schemaName, relName, rule)
		if statement == "" {
			report.Missing[key] = errors.New("rule has no action")
			return
		}
		stmt, err := parseStatement[*nodes.RuleStmt](statement)
		if err != nil {
			report.Missing[key] = err
			return
		}
		if stmt.Relation == nil {
			stmt.Relation = &nodes.RangeVar{Schemaname: schemaName, Relname: relName}
		} else if stmt.Relation.Schemaname == "" {
			stmt.Relation.Schemaname = schemaName
		}
		defer c.setSource(statement)()
		if err := c.CreateRuleStmt(stmt); err != nil {
			report.Missing[key] = err
			return
		}
		if code := firingCode(rule.GetIsEnabled(), rule.GetEnableMode()); code != 'O' {
			if rel := c.GetRelation(schemaName, relName); rel != nil && rel.Rules != nil {
				if installed := rel.Rules[cmp.Or(stmt.Rulename, rule.GetName())]; installed != nil {
					installed.Mode = code
				}
			}
		}
	}

	for _, s := range meta.GetSchemas() {
		schemaName := s.GetName()
		for _, t := range s.GetTables() {
			for _, tr := range t.GetTriggers() {
				installTrigger(schemaName, t.GetName(), tr)
			}
			for _, r := range t.GetRules() {
				installRule(schemaName, t.GetName(), r)
			}
		}
		for _, v := range s.GetViews() {
			for _, tr := range v.GetTriggers() {
				installTrigger(schemaName, v.GetName(), tr)
			}
			for _, r := range v.GetRules() {
				if isViewReturnRule(r) {
					continue
				}
				installRule(schemaName, v.GetName(), r)
			}
		}
		for _, mv := range s.GetMaterializedViews() {
			for _, tr := range mv.GetTriggers() {
				installTrigger(schemaName, mv.GetName(), tr)
			}
		}
	}
	for _, et := range meta.GetEventTriggers() {
		key := "evtrig:" + et.GetName()
		stmt, err := migrationEventTriggerStmt(et)
		if err != nil {
			report.Missing[key] = err
			continue
		}
		if err := c.CreateEventTriggerStmt(stmt); err != nil {
			report.Missing[key] = err
			continue
		}
		if installed := c.eventTriggerByName[stmt.Trigname]; installed != nil {
			installed.Enabled = firingCode(et.GetEnabled(), et.GetEnableMode())
			if et.GetSkipDump() {
				c.markExtensionMembers(installed.OID, installed.OID+1, "")
			}
			if et.GetComment() != "" {
				c.comments[commentKey{ObjType: 'E', ObjOID: installed.OID}] = et.GetComment()
			}
		}
	}
}

func isViewReturnRule(r *metadatapb.RuleMetadata) bool {
	return r == nil || r.GetName() == "_RETURN" || strings.EqualFold(r.GetEvent(), "SELECT")
}

func migrationEventTriggerStmt(et *metadatapb.EventTriggerMetadata) (*nodes.CreateEventTrigStmt, error) {
	if et.GetName() == "" || et.GetEvent() == "" || et.GetFunctionName() == "" {
		return nil, errors.New("event trigger has no definition")
	}
	stmt := &nodes.CreateEventTrigStmt{
		Trigname:  et.GetName(),
		Eventname: strings.ToLower(et.GetEvent()),
		Funcname:  metadataNameList(et.GetFunctionSchema(), et.GetFunctionName()),
	}
	if tags := et.GetTags(); len(tags) > 0 {
		items := make([]nodes.Node, 0, len(tags))
		for _, tag := range tags {
			items = append(items, &nodes.String{Str: tag})
		}
		stmt.Whenclause = &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "tag", Arg: &nodes.List{Items: items}},
		}}
	}
	return stmt, nil
}

// orderTypeAndTableCreates puts a created type, or a created table whose row type
// a column uses, before the objects that use it, and a created table before a
// composite attribute that uses its row type.
func orderTypeAndTableCreates(plan *MigrationPlan, meta *metadatapb.DatabaseSchemaMetadata, searchPath []string) {
	type createNode struct {
		position int
		key      string
		relation bool // true for a table, false for a type
	}
	var nodes []createNode
	byKey := make(map[string]int)
	created := make(map[string]bool)
	for i, op := range plan.Ops {
		switch op.Type {
		case OpCreateTable:
			key := objectKey(op.SchemaName, op.ObjectName)
			byKey[key] = len(nodes)
			created[key] = true
			nodes = append(nodes, createNode{position: i, key: key, relation: true})
		case OpCreateType:
			key := objectKey(op.SchemaName, op.ObjectName)
			byKey[key] = len(nodes)
			created[key] = true
			nodes = append(nodes, createNode{position: i, key: key})
		default:
		}
	}
	if len(nodes) < 2 {
		return
	}
	indegree := make([]int, len(nodes))
	dependents := make([][]int, len(nodes))
	addEdge := func(prerequisite, dependent int) {
		if prerequisite == dependent {
			return
		}
		indegree[dependent]++
		dependents[prerequisite] = append(dependents[prerequisite], dependent)
	}
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			tableIndex, ok := byKey[objectKey(schema.GetName(), table.GetName())]
			if !ok {
				continue
			}
			for _, column := range table.GetColumns() {
				key, ok := referencedRelation(column.GetType(), created, searchPath)
				if !ok {
					continue
				}
				addEdge(byKey[key], tableIndex)
			}
		}
		for _, composite := range schema.GetCompositeTypes() {
			compositeIndex, ok := byKey[objectKey(schema.GetName(), composite.GetName())]
			if !ok {
				continue
			}
			for _, attribute := range composite.GetAttributes() {
				key, ok := referencedRelation(attribute.GetType(), created, searchPath)
				if !ok {
					continue
				}
				addEdge(byKey[key], compositeIndex)
			}
		}
	}
	order := make([]int, 0, len(nodes))
	ready := make([]int, 0, len(nodes))
	for i := range nodes {
		if indegree[i] == 0 {
			ready = append(ready, i)
		}
	}
	for len(ready) > 0 {
		slices.SortStableFunc(ready, func(a, b int) int { return nodes[a].position - nodes[b].position })
		index := ready[0]
		ready = ready[1:]
		order = append(order, index)
		for _, dependent := range dependents[index] {
			indegree[dependent]--
			if indegree[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
	}
	if len(order) != len(nodes) {
		return
	}
	positions := make([]int, 0, len(nodes))
	for _, node := range nodes {
		positions = append(positions, node.position)
	}
	slices.Sort(positions)
	ops := make([]MigrationOp, len(plan.Ops))
	copy(ops, plan.Ops)
	for i, position := range positions {
		ops[position] = plan.Ops[nodes[order[i]].position]
	}
	plan.Ops = ops
}

func referencesType(typeName, key string) bool {
	reference, end, ok := parseTypeReferenceAt(strings.TrimSpace(typeName), 0)
	if !ok || strings.TrimSpace(trailingModifier(typeName[end:])) != "" {
		return false
	}
	schemaName, objectName := splitObjectKey(key)
	if reference.qualified && !reference.schema.matches(schemaName) {
		return false
	}
	return reference.object.matches(objectName)
}

// identifier is one component of a type name. A quoted component keeps its dots
// (`"a.b"."c"` is not `"a"."b.c"`) and PostgreSQL matches its case exactly; an
// unquoted one folds case.
type identifier struct {
	name   string
	quoted bool
}

func (i identifier) matches(stored string) bool {
	if i.quoted {
		return i.name == stored
	}
	// PostgreSQL folds an unquoted identifier to lower case before resolving it.
	return strings.ToLower(i.name) == stored
}

// typeReference is a parsed type name: object is the whole name unqualified.
type typeReference struct {
	schema, object identifier
	qualified      bool
}

// releaseCompositeBeforeTableDrop releases the composite attributes that hold the
// row type of a relation this migration drops, ahead of that relation's drop. A
// CASCADE drop would otherwise remove the attribute first.
//
// ADD ATTRIBUTE appends, so re-adding a released attribute after an attribute that
// stays in place would reorder the composite. Every target attribute from the first
// released position onward is therefore released and re-added in target order,
// after the creates their types need.
//
// restored holds every selected view whose create the plan defers, whether it is
// recreated or added by the target. A table column or a composite type that holds
// one of their row types cannot be ordered around that, so the migration is
// refused instead.
func releaseCompositeBeforeTableDrop(plan *MigrationPlan, oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, restored map[string]bool, releasedRoutines map[string]bool, sourceSearchPath, targetSearchPath []string) error {
	dropped := relationSet(oldMeta, newMeta)
	if len(dropped) == 0 && len(restored) == 0 {
		return nil
	}
	for key := range restored {
		dropped[key] = true
	}
	if err := refuseRestoredViewRowTypeDependents(oldMeta, newMeta, restored, sourceSearchPath, targetSearchPath); err != nil {
		return err
	}
	if err := refuseRestoredViewRoutines(oldMeta, newMeta, restored, releasedRoutines, sourceSearchPath, targetSearchPath); err != nil {
		return err
	}
	created := relationSet(newMeta, oldMeta)
	for _, schema := range oldMeta.GetSchemas() {
		newSchema := schemaByName(newMeta, schema.GetName())
		for _, composite := range schema.GetCompositeTypes() {
			newComposite := compositeByName(newSchema, composite.GetName())
			if newComposite == nil {
				continue
			}
			releaseCompositeAttributes(plan, schema.GetName(), composite, newComposite, dropped, created, restored, sourceSearchPath, targetSearchPath)
		}
	}
	return nil
}

// releaseCompositeAttributes handles one composite type. An attribute is
// re-added when its released type needs a create, or when its target type is a
// restored view's row type, which the catalog cannot order against the drop. The
// first such target position fixes where the re-added suffix starts.
func releaseCompositeAttributes(plan *MigrationPlan, schemaName string, oldComposite, newComposite *metadatapb.CompositeTypeMetadata, dropped, created, restored map[string]bool, sourceSearchPath, targetSearchPath []string) {
	compositeName := oldComposite.GetName()
	firstTarget := -1
	dropKeys := make(map[string]bool)
	for i, target := range newComposite.GetAttributes() {
		old := attributeByName(oldComposite, target.GetName())
		dropKey := ""
		if old != nil {
			dropKey, _ = referencedRelation(old.GetType(), dropped, sourceSearchPath)
		}
		restoredKey, restoredType := referencedRelation(target.GetType(), restored, targetSearchPath)
		if !restoredType && (dropKey == "" || !typeNeedsCreate(target.GetType(), created, restored, targetSearchPath)) {
			continue
		}
		if firstTarget < 0 {
			firstTarget = i
		}
		if dropKey != "" {
			dropKeys[dropKey] = true
		}
		if restoredType {
			dropKeys[restoredKey] = true
		}
	}
	// An attribute outside the re-added suffix keeps its position, so the
	// catalog's own release only has to move ahead of the relation drop. One the
	// target removes needs no re-add at all.
	for _, attribute := range oldComposite.GetAttributes() {
		dropKey, ok := referencedRelation(attribute.GetType(), dropped, sourceSearchPath)
		if !ok {
			continue
		}
		if position, _, kept := targetAttribute(newComposite, attribute.GetName()); kept && firstTarget >= 0 && position >= firstTarget {
			continue
		}
		releaseCatalogAttribute(plan, schemaName, compositeName, attribute.GetName(), dropKey)
	}
	if firstTarget < 0 {
		return
	}
	suffix := newComposite.GetAttributes()[firstTarget:]
	// A later suffix attribute can be released from a different relation than the
	// one that triggered the re-add, so all their drops bound the releases.
	for _, target := range suffix {
		old := attributeByName(oldComposite, target.GetName())
		if old == nil {
			continue
		}
		if dropKey, ok := referencedRelation(old.GetType(), dropped, sourceSearchPath); ok {
			dropKeys[dropKey] = true
		}
	}
	for _, target := range suffix {
		plan.Ops = removeCompositeAttributeOps(plan.Ops, schemaName, compositeName, target.GetName())
	}
	var releases []MigrationOp
	for _, target := range suffix {
		if attributeByName(oldComposite, target.GetName()) == nil {
			continue
		}
		releases = append(releases, MigrationOp{
			Type:       OpAlterType,
			SchemaName: schemaName,
			ObjectName: compositeName,
			SQL:        "ALTER TYPE " + quoteQualified(schemaName, compositeName) + " DROP ATTRIBUTE " + quoteIdentAlways(target.GetName()),
			Phase:      PhasePre,
			ObjType:    'r',
		})
	}
	if len(releases) > 0 {
		drop := -1
		for key := range dropKeys {
			if index := findDropObject(plan, key); index >= 0 && (drop < 0 || index < drop) {
				drop = index
			}
		}
		// A view the target adds has no drop to precede; the release only has to
		// come before its deferred create.
		if drop < 0 {
			drop = 0
		}
		plan.Ops = slices.Insert(plan.Ops, drop, releases...)
	}
	anchor := -1
	for _, target := range suffix {
		for key := range createKeysFor(target.GetType(), created, restored, targetSearchPath) {
			if index := findCreateOp(plan.Ops, key); index > anchor {
				anchor = index
			}
		}
	}
	if anchor < 0 {
		return
	}
	adds := make([]MigrationOp, 0, len(suffix))
	for _, target := range suffix {
		adds = append(adds, MigrationOp{
			Type:       OpAlterType,
			SchemaName: schemaName,
			ObjectName: compositeName,
			SQL:        addAttributeSQL(schemaName, compositeName, target, target.GetType()),
			Phase:      PhaseMain,
			ObjType:    'r',
		})
	}
	plan.Ops = slices.Insert(plan.Ops, anchor+1, adds...)
	for _, target := range suffix {
		plan.Ops = restoreAttributeComment(plan.Ops, schemaName, compositeName, target)
	}
}

// releaseCatalogAttribute moves the catalog's own release of an attribute ahead of
// the drop of the relation whose row type it holds.
func releaseCatalogAttribute(plan *MigrationPlan, schemaName, compositeName, attributeName, dropKey string) {
	alter := findAlterAttribute(plan, schemaName, compositeName, attributeName)
	drop := findDropObject(plan, dropKey)
	if alter >= 0 && drop >= 0 && alter > drop {
		plan.Ops = moveOp(plan.Ops, alter, drop)
	}
}

// typeNeedsCreate reports whether a type name denotes an object this migration
// creates or recreates, so an attribute of it must be added after that create.
func typeNeedsCreate(typeName string, created, restored map[string]bool, searchPath []string) bool {
	if _, ok := referencedRelation(typeName, created, searchPath); ok {
		return true
	}
	_, ok := referencedRelation(typeName, restored, searchPath)
	return ok
}

// createKeysFor returns the objects whose create an attribute of the type needs to
// follow: a relation created in this migration, including a restored view.
func createKeysFor(typeName string, created, restored map[string]bool, searchPath []string) map[string]bool {
	keys := make(map[string]bool)
	if key, ok := referencedRelation(typeName, created, searchPath); ok {
		keys[key] = true
	}
	if key, ok := referencedRelation(typeName, restored, searchPath); ok {
		keys[key] = true
	}
	return keys
}

// refuseRestoredViewRowTypeDependents rejects an object that holds a restored
// view's row type and cannot be ordered around the view's drop. Releasing a table
// column would discard its data, and a created composite type would need the view
// before its CREATE TYPE. An existing composite's attributes are re-added after
// the recreation instead.
func refuseRestoredViewRowTypeDependents(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, restored map[string]bool, sourceSearchPath, targetSearchPath []string) error {
	if len(restored) == 0 {
		return nil
	}
	for _, meta := range []*metadatapb.DatabaseSchemaMetadata{oldMeta, newMeta} {
		searchPath := sourceSearchPath
		if meta == newMeta {
			searchPath = targetSearchPath
		}
		for _, schema := range meta.GetSchemas() {
			for _, table := range schema.GetTables() {
				for _, column := range table.GetColumns() {
					key, ok := referencedRelation(column.GetType(), restored, searchPath)
					if !ok {
						continue
					}
					return fmt.Errorf("cannot generate a migration: column %s of table %s uses the row type of view %s, which this migration must create", quoteIdentAlways(column.GetName()), quoteQualified(schema.GetName(), table.GetName()), quoteRestoredView(key))
				}
			}
		}
	}
	for _, schema := range newMeta.GetSchemas() {
		oldSchema := schemaByName(oldMeta, schema.GetName())
		for _, composite := range schema.GetCompositeTypes() {
			if compositeByName(oldSchema, composite.GetName()) != nil {
				continue
			}
			for _, attribute := range composite.GetAttributes() {
				key, ok := referencedRelation(attribute.GetType(), restored, targetSearchPath)
				if !ok {
					continue
				}
				return fmt.Errorf("cannot generate a migration: attribute %s of type %s uses the row type of view %s, which this migration must create", quoteIdentAlways(attribute.GetName()), quoteQualified(schema.GetName(), composite.GetName()), quoteRestoredView(key))
			}
		}
	}
	return nil
}

// refuseRestoredViewRoutines rejects a routine whose parameter or return type is a
// restored view's row type: the view cannot be dropped while the routine holds it,
// and the routine's body mentioning the view is not such a dependency.
func refuseRestoredViewRoutines(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, restored, releasedRoutines map[string]bool, sourceSearchPath, targetSearchPath []string) error {
	oldObjects := typeObjects(oldMeta)
	for _, schema := range oldMeta.GetSchemas() {
		for _, function := range schema.GetFunctions() {
			if releasedRoutines[routineKey(schema.GetName(), function.GetName(), routineArgs(function.GetSignature(), function.GetDefinition()))] {
				continue
			}
			if err := refuseRoutine(schema.GetName(), function.GetName(), function.GetSignature(), function.GetDefinition(), restored, oldObjects, sourceSearchPath); err != nil {
				return err
			}
		}
		for _, procedure := range schema.GetProcedures() {
			if releasedRoutines[routineKey(schema.GetName(), procedure.GetName(), routineArgs(procedure.GetSignature(), procedure.GetDefinition()))] {
				continue
			}
			if err := refuseRoutine(schema.GetName(), procedure.GetName(), procedure.GetSignature(), procedure.GetDefinition(), restored, oldObjects, sourceSearchPath); err != nil {
				return err
			}
		}
	}
	newObjects := typeObjects(newMeta)
	for _, schema := range newMeta.GetSchemas() {
		for _, function := range schema.GetFunctions() {
			if err := refuseRoutine(schema.GetName(), function.GetName(), function.GetSignature(), function.GetDefinition(), restored, newObjects, targetSearchPath); err != nil {
				return err
			}
		}
		for _, procedure := range schema.GetProcedures() {
			if err := refuseRoutine(schema.GetName(), procedure.GetName(), procedure.GetSignature(), procedure.GetDefinition(), restored, newObjects, targetSearchPath); err != nil {
				return err
			}
		}
	}
	return nil
}

// typeObjects is every object a type name can resolve to. A sequence does not
// provide a named row type, so it is not here: an unqualified routine type
// follows search_path, and a same-named earlier object shadows a restored view
// instead of standing in for it.
func typeObjects(meta *metadatapb.DatabaseSchemaMetadata) map[string]bool {
	objects := make(map[string]bool)
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			objects[objectKey(schema.GetName(), table.GetName())] = true
			forEachPartitionWithSchema(table.GetPartitions(), schema.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
				objects[objectKey(partitionSchema, partition.GetName())] = true
			})
		}
		for _, view := range schema.GetViews() {
			objects[objectKey(schema.GetName(), view.GetName())] = true
		}
		for _, view := range schema.GetMaterializedViews() {
			objects[objectKey(schema.GetName(), view.GetName())] = true
		}
		for _, enum := range schema.GetEnumTypes() {
			objects[objectKey(schema.GetName(), enum.GetName())] = true
		}
		for _, composite := range schema.GetCompositeTypes() {
			objects[objectKey(schema.GetName(), composite.GetName())] = true
		}
	}
	return objects
}

// viewDependencyObjects is every relation a view can name, including a sequence:
// a sequence has no named row type, but a view can still select from it.
func viewDependencyObjects(meta *metadatapb.DatabaseSchemaMetadata) map[string]bool {
	objects := typeObjects(meta)
	for _, schema := range meta.GetSchemas() {
		for _, sequence := range schema.GetSequences() {
			objects[objectKey(schema.GetName(), sequence.GetName())] = true
		}
	}
	return objects
}

func refuseRoutine(schemaName, name, signature, definition string, restored, objects map[string]bool, searchPath []string) error {
	if key, ok := routineUsesType(signature, definition, restored, objects, searchPath); ok {
		return fmt.Errorf("cannot generate a migration: routine %s uses the row type of view %s, which this migration must create", quoteQualified(schemaName, name), quoteRestoredView(key))
	}
	return nil
}

func routineUsesType(signature, definition string, restored, objects map[string]bool, searchPath []string) (string, bool) {
	for key := range restored {
		if parametersNameType(routineArgumentList(signature), key, objects, searchPath) ||
			parametersNameType(routineArgumentList(definition), key, objects, searchPath) ||
			routineResultNamesType(definition, key, objects, searchPath) {
			return key, true
		}
	}
	return "", false
}

// parametersNameType reports whether an argument list declares the type as a
// parameter's type. A default expression is not a declaration, so it is cut.
func parametersNameType(parameters, key string, objects map[string]bool, searchPath []string) bool {
	depth, start := 0, 0
	for i := 0; i <= len(parameters); i++ {
		atEnd := i == len(parameters)
		if !atEnd {
			switch parameters[i] {
			case '"', '\'':
				i = closingQuote(parameters, i, parameters[i])
				continue
			case '$':
				if end, ok := dollarQuoteEnd(parameters, i); ok {
					i = end
				}
				continue
			case '/':
				if strings.HasPrefix(parameters[i:], "/*") {
					i = blockCommentEnd(parameters, i) - 1
				}
				continue
			case '-':
				if strings.HasPrefix(parameters[i:], "--") {
					if end := strings.IndexByte(parameters[i+2:], '\n'); end >= 0 {
						i += 2 + end
					} else {
						return false
					}
				}
				continue
			case '(':
				depth++
				continue
			case ')':
				depth--
				continue
			case ',':
				if depth != 0 {
					continue
				}
			default:
				continue
			}
		}
		declaration := parameters[start:i]
		if index := indexOutsideQuotesKeyword(declaration, "DEFAULT"); index >= 0 {
			declaration = declaration[:index]
		}
		if index := indexOutsideQuotes(declaration, "="); index >= 0 {
			declaration = declaration[:index]
		}
		if namesType(declaration, key, objects, searchPath) {
			return true
		}
		start = i + 1
	}
	return false
}

// routineArgumentList is the parenthesized parameter list of a routine's
// definition, which also names an OUT parameter's type; the signature carries
// input arguments only.
func routineArgumentList(definition string) string {
	open := indexOutsideQuotes(definition, "(")
	if open < 0 {
		return ""
	}
	depth := 0
	for i := open; i < len(definition); i++ {
		switch definition[i] {
		case '"', '\'':
			i = closingQuote(definition, i, definition[i])
		case '$':
			if end, ok := dollarQuoteEnd(definition, i); ok {
				i = end
			}
		case '/':
			if strings.HasPrefix(definition[i:], "/*") {
				i = blockCommentEnd(definition, i) - 1
			}
		case '-':
			if strings.HasPrefix(definition[i:], "--") {
				if end := strings.IndexByte(definition[i+2:], '\n'); end >= 0 {
					i += 2 + end
				} else {
					return ""
				}
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return definition[open+1 : i]
			}
		default:
		}
	}
	return ""
}

// closingQuote returns the index of the quote closing the identifier or literal
// that starts at start, where a doubled quote is an escape.
func closingQuote(text string, start int, quote byte) int {
	escaped := quote == '\'' && start > 0 && (text[start-1] == 'E' || text[start-1] == 'e') &&
		(start-1 == 0 || !isIdentifierByte(text[start-2]))
	for i := start + 1; i < len(text); i++ {
		if escaped && text[i] == '\\' {
			i++
			continue
		}
		if text[i] != quote {
			continue
		}
		if i+1 < len(text) && text[i+1] == quote {
			i++
			continue
		}
		return i
	}
	return len(text) - 1
}

// dollarQuoteEnd returns the index of the closing tag of the dollar-quoted string
// starting at start. It reports false when start does not begin one, as with a
// $1 parameter placeholder.
func dollarQuoteEnd(text string, start int) (int, bool) {
	if start >= len(text) || text[start] != '$' {
		return 0, false
	}
	i := start + 1
	if i < len(text) && text[i] != '$' {
		if text[i] != '_' && (text[i] < 'a' || text[i] > 'z') && (text[i] < 'A' || text[i] > 'Z') {
			return 0, false
		}
		i++
		for i < len(text) && text[i] != '$' && isIdentifierByte(text[i]) {
			i++
		}
	}
	if i >= len(text) || text[i] != '$' {
		return 0, false
	}
	tag := text[start : i+1]
	closing := strings.Index(text[i+1:], tag)
	if closing < 0 {
		return len(text) - 1, true
	}
	return i + closing + len(tag), true
}

// routineResultNamesType reports whether a routine's result declaration names the
// type: its RETURNS clause, or the columns of RETURNS TABLE.
func routineResultNamesType(definition, key string, objects map[string]bool, searchPath []string) bool {
	clause := routineReturnClause(definition)
	if hasKeywordPrefix(clause, "TABLE") {
		return parametersNameType(routineArgumentList(clause), key, objects, searchPath)
	}
	return namesType(clause, key, objects, searchPath)
}

// routineReturnClause is the text between RETURNS and the first clause after it,
// which is where a routine's result type is declared.
func routineReturnClause(definition string) string {
	index := indexOutsideQuotesKeyword(definition, "RETURNS")
	if index < 0 {
		return ""
	}
	rest := definition[skipSQLWhitespace(definition, index+len("RETURNS")):]
	searchStart := 0
	typeStart := skipSQLWhitespace(rest, 0)
	for _, prefix := range []string{"SETOF", "VARIADIC"} {
		if hasKeywordPrefix(rest[typeStart:], prefix) {
			typeStart = skipSQLWhitespace(rest, typeStart+len(prefix))
			break
		}
	}
	if hasKeywordPrefix(rest[typeStart:], "TABLE") {
		if open := indexOutsideQuotes(rest[typeStart:], "("); open >= 0 {
			if closeIndex, ok := matchingParenOutsideQuotes(rest, typeStart+open); ok {
				searchStart = closeIndex + 1
			} else {
				searchStart = typeStart + len("TABLE")
			}
		} else {
			searchStart = typeStart + len("TABLE")
		}
	} else if _, typeEnd, ok := parseTypeReferenceAt(rest, typeStart); ok {
		searchStart = typeEnd
	}
	tail := rest[searchStart:]
	end := len(rest)
	for _, keyword := range []string{"AS", "LANGUAGE", "IMMUTABLE", "STABLE", "VOLATILE", "STRICT", "SECURITY", "COST", "ROWS", "WINDOW", "PARALLEL", "LEAKPROOF", "SUPPORT", "TRANSFORM", "SET", "CALLED", "RETURNS", "NOT", "EXTERNAL"} {
		if i := indexOutsideQuotesKeyword(tail, keyword); i >= 0 && searchStart+i < end {
			end = searchStart + i
		}
	}
	return stripSQLComments(rest[:end])
}

// namesType reports whether text ends in a declaration of the relation's type.
// The trailing type is parsed, so a partly quoted reference like `public."V"`
// matches as well as a fully quoted, unqualified, or unquoted one. An unqualified
// name is resolved first, so it names only the relation the search path makes
// visible, not every relation that shares its name.
func namesType(text, key string, objects map[string]bool, searchPath []string) bool {
	text = strings.TrimSpace(stripSQLComments(text))
	if builtinMultiwordType(text) {
		return false
	}
	for start := 0; start < len(text); start++ {
		if start > 0 && !startsDeclaration(text[start-1]) {
			continue
		}
		reference, end, ok := parseTypeReferenceAt(text, start)
		if !ok || strings.TrimSpace(trailingModifier(text[end:])) != "" {
			continue
		}
		if resolved, ok := resolveTypeReference(reference, objects, searchPath); ok && resolved == key {
			return true
		}
	}
	return false
}

// builtinMultiwordType reports whether text declares a built-in type spelled with
// several words. Its last word is part of that type, not a reference of its own.
func builtinMultiwordType(text string) bool {
	if strings.ContainsRune(text, '"') {
		return false
	}
	text = strings.Join(strings.Fields(strings.ToLower(text)), " ")
	for _, prefix := range []string{"setof ", "variadic "} {
		text = strings.TrimSpace(strings.TrimPrefix(text, prefix))
	}
	for {
		switch {
		case strings.HasSuffix(text, "[]"):
			text = strings.TrimSpace(strings.TrimSuffix(text, "[]"))
		case strings.HasSuffix(text, "]"):
			if open := strings.LastIndexByte(text, '['); open >= 0 {
				text = strings.TrimSpace(text[:open])
				continue
			}
			return false
		default:
			goto strippedBounds
		}
	}
strippedBounds:
	if text == "array" || strings.HasSuffix(text, " array") {
		text = strings.TrimSpace(strings.TrimSuffix(text, "array"))
	}
	for {
		open := strings.IndexByte(text, '(')
		if open < 0 {
			break
		}
		closeIndex := strings.IndexByte(text[open:], ')')
		if closeIndex < 0 {
			break
		}
		text = strings.Join(strings.Fields(text[:open]+" "+text[open+closeIndex+1:]), " ")
	}
	for _, multiword := range []string{
		"double precision",
		"character varying",
		"char varying",
		"national character varying",
		"national char varying",
		"national character",
		"national char",
		"nchar varying",
		"bit varying",
		"time with time zone",
		"time without time zone",
		"timestamp with time zone",
		"timestamp without time zone",
		"interval year",
		"interval month",
		"interval day",
		"interval hour",
		"interval minute",
		"interval second",
		"interval year to month",
		"interval day to hour",
		"interval day to minute",
		"interval day to second",
		"interval hour to minute",
		"interval hour to second",
		"interval minute to second",
	} {
		if text == multiword || strings.HasSuffix(text, " "+multiword) {
			return true
		}
	}
	return false
}

// trailingModifier drops a type modifier such as `(10,2)` that follows the type.
func trailingModifier(rest string) string {
	rest = strings.TrimSpace(rest)
	if strings.HasPrefix(rest, "(") && strings.HasSuffix(rest, ")") {
		return ""
	}
	return rest
}

// parseTypeReferenceAt parses a type name starting at start and reports where it
// ends, including any array marker.
func parseTypeReferenceAt(text string, start int) (typeReference, int, bool) {
	first, next, firstQuoted, ok := scanIdentifier(text, start)
	if !ok {
		return typeReference{}, start, false
	}
	dot := skipSQLWhitespace(text, next)
	if dot >= len(text) || text[dot] != '.' {
		end := skipTypeArrayMarker(text, next)
		return typeReference{object: identifier{name: first, quoted: firstQuoted}}, end, true
	}
	secondStart := skipSQLWhitespace(text, dot+1)
	second, next, secondQuoted, ok := scanIdentifier(text, secondStart)
	if !ok {
		return typeReference{}, start, false
	}
	end := skipTypeArrayMarker(text, next)
	return typeReference{schema: identifier{name: first, quoted: firstQuoted}, object: identifier{name: second, quoted: secondQuoted}, qualified: true}, end, true
}

func skipTypeArrayMarker(text string, end int) int {
	for {
		bracket := skipSQLWhitespace(text, end)
		if bracket+1 >= len(text) || text[bracket] != '[' {
			return end
		}
		closeBracket := skipSQLWhitespace(text, bracket+1)
		if closeBracket >= len(text) || text[closeBracket] != ']' {
			return end
		}
		end = closeBracket + 1
	}
}

// startsDeclaration reports whether b can precede a type name in a declaration.
func startsDeclaration(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '(', ',', ';', '[':
		return true
	default:
		return false
	}
}

func quoteRestoredView(key string) string {
	schemaName, objectName := splitObjectKey(key)
	return quoteQualified(schemaName, objectName)
}

// removeCompositeAttributeOps drops the catalog's operations on one composite
// attribute, which the release pass rewrites itself.
func removeCompositeAttributeOps(ops []MigrationOp, schemaName, compositeName, attributeName string) []MigrationOp {
	reference := quoteIdentAlways(attributeName)
	return slices.DeleteFunc(ops, func(op MigrationOp) bool {
		switch op.Type {
		case OpAlterType:
			return op.SchemaName == schemaName && op.ObjectName == compositeName && strings.Contains(op.SQL, "ATTRIBUTE "+reference)
		case OpComment:
			target, ok := parseCommentTarget(op.SQL)
			return ok && target.kind == "COLUMN" && len(target.parts) == 3 &&
				target.parts[0] == schemaName && target.parts[1] == compositeName && target.parts[2] == attributeName
		default:
			return false
		}
	})
}

func findCreateOp(ops []MigrationOp, key string) int {
	for i, op := range ops {
		switch op.Type {
		case OpCreateTable, OpCreateView, OpCreateType:
			if objectKey(op.SchemaName, op.ObjectName) == key {
				return i
			}
		default:
		}
	}
	return -1
}

func targetAttribute(composite *metadatapb.CompositeTypeMetadata, name string) (int, *metadatapb.CompositeTypeAttribute, bool) {
	for i, attribute := range composite.GetAttributes() {
		if attribute.GetName() == name {
			return i, attribute, true
		}
	}
	return 0, nil, false
}

func attributeByName(composite *metadatapb.CompositeTypeMetadata, name string) *metadatapb.CompositeTypeAttribute {
	_, attribute, _ := targetAttribute(composite, name)
	return attribute
}

func restoreAttributeComment(ops []MigrationOp, schema, composite string, attribute *metadatapb.CompositeTypeAttribute) []MigrationOp {
	if attribute.GetComment() == "" {
		return ops
	}
	target := quoteQualified(schema, composite) + "." + quoteIdentAlways(attribute.GetName())
	comment := MigrationOp{
		Type:       OpComment,
		SchemaName: schema,
		ObjectName: composite,
		SQL:        "COMMENT ON COLUMN " + target + " IS " + quoteLiteral(attribute.GetComment()),
		Phase:      PhaseMain,
		ObjType:    'r',
	}
	for i, op := range ops {
		if op.Type == OpAlterType && op.SchemaName == schema && op.ObjectName == composite && strings.Contains(op.SQL, "ADD ATTRIBUTE "+quoteIdentAlways(attribute.GetName())) {
			return slices.Insert(ops, i+1, comment)
		}
	}
	return append(ops, comment)
}

// restoreIndexDefinitions writes each index the plan makes as its snapshot
// states it.
func restoreIndexDefinitions(plan *MigrationPlan, meta *metadatapb.DatabaseSchemaMetadata) {
	for i, op := range plan.Ops {
		if op.Type != OpCreateIndex {
			continue
		}
		ownerSchema, ownerObject := indexOwnerFromSQL(op.SQL)
		index := indexByName(meta, op.SchemaName, ownerSchema, ownerObject, op.ObjectName)
		if index == nil || ownerSchema == "" {
			continue
		}
		// Each partition's index is made on its own and attached.
		plan.Ops[i].SQL = indexStatement(ownerSchema, ownerObject, index, hasPartitions(meta, ownerSchema, ownerObject))
	}
}

// hasPartitions reports whether a table, or a partition of one, has partitions.
func hasPartitions(meta *metadatapb.DatabaseSchemaMetadata, schemaName, name string) bool {
	found := false
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			if schema.GetName() == schemaName && table.GetName() == name {
				return len(table.GetPartitions()) > 0
			}
			forEachPartitionWithSchema(table.GetPartitions(), schema.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
				found = found || partitionSchema == schemaName && partition.GetName() == name && len(partition.GetSubpartitions()) > 0
			})
		}
	}
	return found
}

func restoreRebuiltMatViewIndexes(plan *MigrationPlan, meta *metadatapb.DatabaseSchemaMetadata) {
	existingIndexes := make(map[string]bool)
	commentedTargets := make(map[string]bool)
	for _, op := range plan.Ops {
		switch op.Type {
		case OpCreateIndex:
			ownerSchema, ownerObject := indexOwnerFromSQL(op.SQL)
			if ownerSchema != "" && ownerObject != "" {
				existingIndexes[objectKey(ownerSchema, ownerObject)+"\x00"+op.ObjectName] = true
			} else if op.SchemaName != "" && op.ObjectName != "" {
				existingIndexes[op.SchemaName+"\x00"+op.ObjectName] = true
			}
		case OpComment:
			if target, _, ok := strings.Cut(op.SQL, " IS "); ok {
				commentedTargets[target] = true
			}
		default:
		}
	}

	for _, schema := range meta.GetSchemas() {
		schemaName := schema.GetName()
		for _, mv := range schema.GetMaterializedViews() {
			mvKey := objectKey(schemaName, mv.GetName())
			createIdx := findCreateOp(plan.Ops, mvKey)
			if createIdx < 0 {
				continue
			}
			insertAt := createIdx + 1
			for _, idx := range mv.GetIndexes() {
				if strings.Contains(plan.Ops[createIdx].SQL, `INDEX "`+escapeIdentifier(idx.GetName())+`" ON `) {
					// A restored view's own statements make its indexes.
					continue
				}
				ownerKey := mvKey + "\x00" + idx.GetName()
				schemaKey := schemaName + "\x00" + idx.GetName()
				if !existingIndexes[ownerKey] && !existingIndexes[schemaKey] {
					existingIndexes[ownerKey] = true
					existingIndexes[schemaKey] = true
					plan.Ops = slices.Insert(plan.Ops, insertAt, MigrationOp{
						Type:          OpCreateIndex,
						SchemaName:    schemaName,
						ObjectName:    idx.GetName(),
						SQL:           IndexStatement(schemaName, mv.GetName(), idx),
						Transactional: true,
						Phase:         PhaseMain,
						ObjType:       'i',
						Priority:      PriorityIndex,
					})
					insertAt++
				}
				if idx.GetComment() != "" {
					commentSQL := fmt.Sprintf("COMMENT ON INDEX %s IS %s", quoteQualified(schemaName, idx.GetName()), quoteLiteral(idx.GetComment()))
					commentTarget, _, _ := strings.Cut(commentSQL, " IS ")
					if !commentedTargets[commentTarget] {
						commentedTargets[commentTarget] = true
						plan.Ops = slices.Insert(plan.Ops, insertAt, MigrationOp{
							Type:          OpComment,
							SchemaName:    schemaName,
							ObjectName:    objectKey(schemaName, idx.GetName()),
							SQL:           commentSQL,
							Transactional: true,
							Phase:         PhaseMain,
							ObjType:       'i',
							Priority:      PriorityMetadata,
						})
						insertAt++
					}
				}
			}
		}
	}
}

func indexByName(meta *metadatapb.DatabaseSchemaMetadata, fallbackSchema, ownerSchema, ownerObject, name string) *metadatapb.IndexMetadata {
	if ownerSchema != "" {
		schema := schemaByName(meta, ownerSchema)
		if schema == nil {
			return nil
		}
		for _, table := range schema.GetTables() {
			if table.GetName() == ownerObject {
				return indexInTable(table, name)
			}
			if index := partitionIndexByName(table.GetPartitions(), ownerSchema, ownerObject, ownerSchema, name); index != nil {
				return index
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if view.GetName() == ownerObject {
				return findIndex(view.GetIndexes(), name)
			}
		}
		// A partition keeps its metadata under a table that can live in another
		// schema, so the owner's schema alone does not find it.
		for _, parent := range meta.GetSchemas() {
			for _, table := range parent.GetTables() {
				if index := partitionIndexByName(table.GetPartitions(), parent.GetName(), ownerObject, ownerSchema, name); index != nil {
					return index
				}
			}
		}
		return nil
	}
	schema := schemaByName(meta, fallbackSchema)
	if schema == nil {
		return nil
	}
	for _, table := range schema.GetTables() {
		if index := indexInTable(table, name); index != nil {
			return index
		}
	}
	for _, view := range schema.GetMaterializedViews() {
		if index := findIndex(view.GetIndexes(), name); index != nil {
			return index
		}
	}
	// A partition lives under its parent table, which can be in any schema.
	for _, parent := range meta.GetSchemas() {
		for _, table := range parent.GetTables() {
			if index := indexInTable(table, name); index != nil {
				return index
			}
		}
	}
	return nil
}

// indexInTable returns the index of that name on a table or one of its partitions.
func indexInTable(table *metadatapb.TableMetadata, name string) *metadatapb.IndexMetadata {
	if index := findIndex(table.GetIndexes(), name); index != nil {
		return index
	}
	var found *metadatapb.IndexMetadata
	visitPartitionTree(table.GetPartitions(), func(partition *metadatapb.TablePartitionMetadata) {
		if found == nil {
			found = findIndex(partition.GetIndexes(), name)
		}
	})
	return found
}

// partitionExists reports whether a snapshot holds a partition of that name in
// that schema, wherever its parent table lives.
func partitionExists(meta *metadatapb.DatabaseSchemaMetadata, schemaName, partitionName string) bool {
	found := false
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			forEachPartitionWithSchema(table.GetPartitions(), schema.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
				if partitionSchema == schemaName && partition.GetName() == partitionName {
					found = true
				}
			})
		}
	}
	return found
}

// partitionIndexByName returns the index of that name on the partition named
// partitionName or one of its subpartitions. A partition without its own schema
// keeps its parent's. An empty requiredSchema accepts any schema.
func partitionIndexByName(partitions []*metadatapb.TablePartitionMetadata, parentSchema, partitionName, requiredSchema, name string) *metadatapb.IndexMetadata {
	var found *metadatapb.IndexMetadata
	forEachPartitionWithSchema(partitions, parentSchema, func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
		if found != nil || partition.GetName() != partitionName {
			return
		}
		if requiredSchema != "" && partitionSchema != requiredSchema {
			return
		}
		found = findIndex(partition.GetIndexes(), name)
	})
	return found
}

func findIndex(indexes []*metadatapb.IndexMetadata, name string) *metadatapb.IndexMetadata {
	for _, index := range indexes {
		if index.GetName() == name {
			return index
		}
	}
	return nil
}

func addAttributeSQL(schema, composite string, attribute *metadatapb.CompositeTypeAttribute, newType string) string {
	sql := "ALTER TYPE " + quoteQualified(schema, composite) + " ADD ATTRIBUTE " + quoteIdentAlways(attribute.GetName()) + " " + newType
	if attribute.GetCollation() != "" {
		sql += " COLLATE " + attribute.GetCollation()
	}
	return sql
}

func findAlterAttribute(plan *MigrationPlan, schema, composite, attribute string) int {
	operand := "ATTRIBUTE " + quoteIdentAlways(attribute)
	for i, op := range plan.Ops {
		if op.Type == OpAlterType && op.SchemaName == schema && op.ObjectName == composite && strings.Contains(op.SQL, operand) {
			return i
		}
	}
	return -1
}

func findDropObject(plan *MigrationPlan, key string) int {
	for i, op := range plan.Ops {
		if op.Type != OpDropTable && op.Type != OpDropView {
			continue
		}
		if objectKey(op.SchemaName, op.ObjectName) == key {
			return i
		}
	}
	return -1
}

func moveOp(ops []MigrationOp, from, to int) []MigrationOp {
	op := ops[from]
	rest := make([]MigrationOp, 0, len(ops)-1)
	rest = append(rest, ops[:from]...)
	rest = append(rest, ops[from+1:]...)
	result := make([]MigrationOp, 0, len(ops))
	result = append(result, rest[:to]...)
	result = append(result, op)
	result = append(result, rest[to:]...)
	return result
}

func relationSet(left, right *metadatapb.DatabaseSchemaMetadata) map[string]bool {
	result := make(map[string]bool)
	for _, schema := range left.GetSchemas() {
		other := schemaByName(right, schema.GetName())
		for _, table := range schema.GetTables() {
			if other == nil || tableByName(other, table.GetName()) == nil {
				result[objectKey(schema.GetName(), table.GetName())] = true
			}
			forEachPartitionWithSchema(table.GetPartitions(), schema.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
				if !partitionExists(right, partitionSchema, partition.GetName()) {
					result[objectKey(partitionSchema, partition.GetName())] = true
				}
			})
		}
		for _, view := range schema.GetViews() {
			if other == nil || viewByName(other, view.GetName()) == nil {
				result[objectKey(schema.GetName(), view.GetName())] = true
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if other == nil || materializedViewByName(other, view.GetName()) == nil {
				result[objectKey(schema.GetName(), view.GetName())] = true
			}
		}
		for _, enum := range schema.GetEnumTypes() {
			if other == nil || enumByName(other, enum.GetName()) == nil {
				result[objectKey(schema.GetName(), enum.GetName())] = true
			}
		}
		for _, composite := range schema.GetCompositeTypes() {
			if other == nil || compositeByName(other, composite.GetName()) == nil {
				result[objectKey(schema.GetName(), composite.GetName())] = true
			}
		}
	}
	return result
}

func enumByName(schema *metadatapb.SchemaMetadata, name string) *metadatapb.EnumTypeMetadata {
	if schema == nil {
		return nil
	}
	for _, enum := range schema.GetEnumTypes() {
		if enum.GetName() == name {
			return enum
		}
	}
	return nil
}

func startsUnquotedIdentifier(text string, index int) bool {
	if index >= len(text) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[index:])
	return isIdentifierRune(r)
}

func decodeEscapeString(text string) string {
	var result strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' || i+1 >= len(text) {
			result.WriteByte(text[i])
			continue
		}
		i++
		switch text[i] {
		case 'b':
			result.WriteByte('\b')
		case 'f':
			result.WriteByte('\f')
		case 'n':
			result.WriteByte('\n')
		case 'r':
			result.WriteByte('\r')
		case 't':
			result.WriteByte('\t')
		case 'x':
			if i+2 < len(text) {
				if value, ok := hexNumber(text[i+1:i+3], 2); ok {
					result.WriteRune(rune(value))
					i += 2
					continue
				}
			}
			result.WriteByte(text[i])
		case 'u':
			if i+4 < len(text) {
				if value, ok := hexNumber(text[i+1:i+5], 4); ok {
					result.WriteRune(rune(value))
					i += 4
					continue
				}
			}
			result.WriteByte(text[i])
		case 'U':
			if i+8 < len(text) {
				if value, ok := hexNumber(text[i+1:i+9], 8); ok && utf8.ValidRune(rune(value)) {
					result.WriteRune(rune(value))
					i += 8
					continue
				}
			}
			result.WriteByte(text[i])
		case '0', '1', '2', '3', '4', '5', '6', '7':
			value := 0
			for count := 0; count < 3 && i < len(text) && text[i] >= '0' && text[i] <= '7'; count++ {
				value = value*8 + int(text[i]-'0')
				i++
			}
			i--
			result.WriteRune(rune(value))
		default:
			result.WriteByte(text[i])
		}
	}
	return result.String()
}

func hexNumber(text string, length int) (int, bool) {
	if len(text) != length {
		return 0, false
	}
	value := 0
	for i := 0; i < length; i++ {
		digit := hexValue(text[i])
		if digit < 0 {
			return 0, false
		}
		value = value*16 + digit
	}
	return value, true
}

func decodeUnicodeIdentifier(text string, escape rune) (string, bool) {
	var result strings.Builder
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r != escape {
			result.WriteString(text[i : i+size])
			i += size
			continue
		}
		i += size
		if i < len(text) {
			next, nextSize := utf8.DecodeRuneInString(text[i:])
			if next == escape {
				result.WriteRune(escape)
				i += nextSize
				continue
			}
		}
		digits := 4
		if i < len(text) && text[i] == '+' {
			digits = 6
			i++
		}
		if i+digits > len(text) {
			return "", false
		}
		value := 0
		for j := 0; j < digits; j++ {
			digit := hexValue(text[i+j])
			if digit < 0 {
				return "", false
			}
			value = value*16 + digit
		}
		if !utf8.ValidRune(rune(value)) {
			return "", false
		}
		result.WriteRune(rune(value))
		i += digits
	}
	return result.String(), true
}

func hexValue(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'F':
		return int(b-'A') + 10
	default:
		return -1
	}
}

func isIdentifierRune(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func isIdentifierByte(b byte) bool {
	return b == '_' || b == '$' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
}

func referencedRelation(typeName string, relations map[string]bool, searchPath []string) (string, bool) {
	name := strings.TrimSpace(typeName)
	reference, end, ok := parseTypeReferenceAt(name, 0)
	if !ok || strings.TrimSpace(trailingModifier(name[end:])) != "" {
		return "", false
	}
	return resolveTypeReference(reference, relations, searchPath)
}

// rejectAmbiguousUserTypes refuses a migration whose unqualified type depends on
// an unresolved $user entry: no known schema before it names the object, and some
// relation does, so whether the user's schema shadows that relation is unknown.
func rejectAmbiguousUserTypes(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, sourceSearchPath, targetSearchPath []string, skipSchemas map[string]bool) error {
	if !slices.Contains(sourceSearchPath, "$user") && !slices.Contains(targetSearchPath, "$user") {
		return nil
	}
	for _, meta := range []*metadatapb.DatabaseSchemaMetadata{oldMeta, newMeta} {
		searchPath := sourceSearchPath
		if meta == newMeta {
			searchPath = targetSearchPath
		}
		objects := typeObjects(meta)
		for _, schema := range meta.GetSchemas() {
			if skipSchemas[schema.GetName()] {
				continue
			}
			for _, table := range schema.GetTables() {
				for _, column := range table.GetColumns() {
					if ambiguousTypeText(column.GetType(), objects, searchPath) {
						return fmt.Errorf("cannot generate a migration: column %s of table %s has type %s, whose $user search-path resolution is ambiguous", quoteIdentAlways(column.GetName()), quoteQualified(schema.GetName(), table.GetName()), column.GetType())
					}
				}
			}
			for _, composite := range schema.GetCompositeTypes() {
				for _, attribute := range composite.GetAttributes() {
					if ambiguousTypeText(attribute.GetType(), objects, searchPath) {
						return fmt.Errorf("cannot generate a migration: attribute %s of type %s has type %s, whose $user search-path resolution is ambiguous", quoteIdentAlways(attribute.GetName()), quoteQualified(schema.GetName(), composite.GetName()), attribute.GetType())
					}
				}
			}
			for _, function := range schema.GetFunctions() {
				if ambiguousRoutineTypes(function.GetSignature(), function.GetDefinition(), objects, searchPath) {
					return fmt.Errorf("cannot generate a migration: routine %s has a type whose $user search-path resolution is ambiguous", quoteQualified(schema.GetName(), function.GetName()))
				}
			}
			for _, procedure := range schema.GetProcedures() {
				if ambiguousRoutineTypes(procedure.GetSignature(), procedure.GetDefinition(), objects, searchPath) {
					return fmt.Errorf("cannot generate a migration: routine %s has a type whose $user search-path resolution is ambiguous", quoteQualified(schema.GetName(), procedure.GetName()))
				}
			}
		}
		if err := rejectAmbiguousViewReferences(meta, searchPath, skipSchemas); err != nil {
			return err
		}
	}
	return nil
}

func rejectAmbiguousViewReferences(meta *metadatapb.DatabaseSchemaMetadata, searchPath []string, skipSchemas map[string]bool) error {
	if !slices.Contains(searchPath, "$user") {
		return nil
	}
	objects := viewDependencyObjects(meta)
	for _, schema := range meta.GetSchemas() {
		if skipSchemas[schema.GetName()] {
			continue
		}
		for _, view := range schema.GetViews() {
			if err := ambiguousViewDependencies(schema.GetName(), view.GetName(), view.GetDefinition(), view.GetDependencyColumns(), objects, searchPath); err != nil {
				return err
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if err := ambiguousViewDependencies(schema.GetName(), view.GetName(), view.GetDefinition(), view.GetDependencyColumns(), objects, searchPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func ambiguousViewDependencies(viewSchema, viewName, definition string, dependencies []*metadatapb.DependencyColumn, objects map[string]bool, searchPath []string) error {
	userIndex := slices.Index(searchPath, "$user")
	if userIndex < 0 {
		return nil
	}
	for _, dependency := range dependencies {
		actualSchema, actualTable := dependency.GetSchema(), dependency.GetTable()
		if actualSchema == "" || actualTable == "" {
			continue
		}
		actualKey := objectKey(actualSchema, actualTable)
		if !objects[actualKey] {
			continue
		}
		if index := slices.Index(searchPath, actualSchema); index >= 0 && index < userIndex {
			continue
		}
		if definitionQualifies(definition, actualSchema, actualTable, objects, searchPath) {
			continue
		}
		return fmt.Errorf("cannot generate a migration: view %s has an unqualified reference to %s, whose $user search-path resolution is ambiguous", quoteQualified(viewSchema, viewName), quoteQualified(actualSchema, actualTable))
	}
	return nil
}

// definitionQualifies reports whether every relation reference to the object is
// schema-qualified. It scans FROM/JOIN relation lists, skipping aliases and
// literals, so `FROM public.t AS t` is safe while `FROM public.t JOIN t` is not.
func definitionQualifies(definition, schemaName, objectName string, objects map[string]bool, searchPath []string) bool {
	tokens := definitionTokens(definition)
	ctes := definitionCTEs(tokens)
	qualified := false
	inRelations := false
	var relationState, derivedState, functionArgsState []bool
	afterDerivedTable := false
	afterFunctionCall := false
	pendingFunctionArgs := false
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if afterDerivedTable {
			afterDerivedTable = false
			fromFunctionCall := afterFunctionCall
			afterFunctionCall = false
			if token.punct == 0 {
				if !token.quoted && strings.EqualFold(token.text, "WITH") && i+1 < len(tokens) && tokens[i+1].punct == 0 && !tokens[i+1].quoted && strings.EqualFold(tokens[i+1].text, "ORDINALITY") {
					i = skipRelationAlias(tokens, i+1)
					continue
				}
				if !token.quoted && strings.EqualFold(token.text, "AS") {
					if i+1 < len(tokens) && (tokens[i+1].punct == 0 || tokens[i+1].punct == '(') {
						var matched, unqualified bool
						i, matched, unqualified = consumeAliasColumnList(tokens, i+1, fromFunctionCall, schemaName, objectName, objects, searchPath)
						if matched {
							qualified = true
						} else if unqualified {
							return false
						}
						continue
					}
				} else if token.quoted || !relationClauseKeyword(strings.ToUpper(token.text)) {
					var matched, unqualified bool
					i, matched, unqualified = consumeAliasColumnList(tokens, i, fromFunctionCall, schemaName, objectName, objects, searchPath)
					if matched {
						qualified = true
					} else if unqualified {
						return false
					}
					continue
				}
			}
		}
		if token.literal {
			if token.regclass && (token.regclassQualified || builtinTypeWins(typeReference{object: identifier{name: token.regclassName}}, objects, searchPath)) {
				matched, unqualified := literalRelationReference(token.text, schemaName, objectName)
				if unqualified {
					return false
				}
				if matched {
					qualified = true
				}
			}
			continue
		}
		if !token.quoted && strings.EqualFold(token.text, "CAST") && i+1 < len(tokens) && tokens[i+1].punct == '(' {
			castEnd := skipParenthesized(tokens, i+1)
			if asIndex := topLevelCastAS(tokens, i+2, castEnd); asIndex >= 0 {
				if name, relationType, isRelationType := relationTypeAt(tokens, asIndex+1); isRelationType && (relationType || builtinTypeWins(typeReference{object: identifier{name: name}}, objects, searchPath)) {
					matched, unqualified := castExprRelationReference(tokens[i+2:asIndex], schemaName, objectName)
					if unqualified {
						return false
					}
					if matched {
						qualified = true
					}
				} else {
					_, matched, unqualified := typeReferenceAt(tokens, asIndex+1, schemaName, objectName, objects, searchPath)
					if unqualified {
						return false
					}
					if matched {
						qualified = true
					}
				}
			}
		}
		if token.punct == ':' && i+1 < len(tokens) && tokens[i+1].punct == ':' {
			exprEnd := i
			i += 2
			if i < len(tokens) && tokens[i].punct == 0 {
				if name, relationType, isRelationType := relationTypeAt(tokens, i); isRelationType && (relationType || builtinTypeWins(typeReference{object: identifier{name: name}}, objects, searchPath)) {
					if exprStart := castOperandStart(tokens, exprEnd); exprStart < exprEnd {
						matched, unqualified := castExprRelationReference(tokens[exprStart:exprEnd], schemaName, objectName)
						if unqualified {
							return false
						}
						if matched {
							qualified = true
						}
					}
					if i+2 < len(tokens) && tokens[i+1].punct == '.' && tokens[i+2].punct == 0 {
						i += 2
					}
					continue
				}
				end, matched, unqualified := typeReferenceAt(tokens, i, schemaName, objectName, objects, searchPath)
				if unqualified {
					return false
				}
				if matched {
					qualified = true
				}
				i = end
			}
			continue
		}
		if token.punct != 0 {
			switch token.punct {
			case '(':
				parenthesized := false
				functionArgs := pendingFunctionArgs
				if pendingFunctionArgs {
					pendingFunctionArgs = false
				} else {
					parenthesized = parenthesizedRelationGroup(tokens, i+1)
				}
				derived := inRelations
				relationState = append(relationState, inRelations)
				derivedState = append(derivedState, derived)
				functionArgsState = append(functionArgsState, functionArgs)
				inRelations = inRelations && parenthesized
			case ')':
				if len(relationState) > 0 {
					inRelations = relationState[len(relationState)-1]
					relationState = relationState[:len(relationState)-1]
					if len(derivedState) > 0 {
						afterDerivedTable = derivedState[len(derivedState)-1]
						derivedState = derivedState[:len(derivedState)-1]
					}
					if len(functionArgsState) > 0 {
						afterFunctionCall = functionArgsState[len(functionArgsState)-1]
						functionArgsState = functionArgsState[:len(functionArgsState)-1]
					}
				} else {
					inRelations = false
				}
			case ',', '*':
			default:
				inRelations = false
			}
			continue
		}
		if !token.quoted && (strings.EqualFold(token.text, "TABLESAMPLE") || strings.EqualFold(token.text, "REPEATABLE")) {
			if i+1 < len(tokens) && tokens[i+1].punct == 0 {
				i++
			}
			if i+1 < len(tokens) && tokens[i+1].punct == '(' {
				pendingFunctionArgs = true
			}
			continue
		}
		if !token.quoted {
			switch strings.ToUpper(token.text) {
			case "FROM", "JOIN", "UPDATE", "INTO", "TABLE":
				inRelations = true
				continue
			case "ONLY", "LATERAL", "CROSS", "INNER", "LEFT", "RIGHT", "FULL", "OUTER", "NATURAL":
				if inRelations {
					continue
				}
			case "WHERE", "GROUP", "ORDER", "HAVING", "LIMIT", "ON", "USING", "WINDOW", "UNION", "EXCEPT", "INTERSECT", "RETURNING", "SET", "FETCH", "OFFSET", "FOR":
				inRelations = false
				continue
			default:
			}
		}
		if !token.quoted && strings.EqualFold(token.text, "IS") {
			ofIndex := i + 1
			if ofIndex < len(tokens) && tokens[ofIndex].punct == 0 && !tokens[ofIndex].quoted && strings.EqualFold(tokens[ofIndex].text, "NOT") {
				ofIndex++
			}
			if ofIndex+1 < len(tokens) && tokens[ofIndex].punct == 0 && !tokens[ofIndex].quoted && strings.EqualFold(tokens[ofIndex].text, "OF") && tokens[ofIndex+1].punct == '(' {
				ofEnd := skipParenthesized(tokens, ofIndex+1)
				for k := ofIndex + 2; k < ofEnd; k++ {
					if tokens[k].punct != 0 {
						continue
					}
					end, matched, unqualified := typeReferenceAt(tokens, k, schemaName, objectName, objects, searchPath)
					if matched {
						qualified = true
					} else if unqualified {
						return false
					}
					k = end
					for k < ofEnd && tokens[k].punct != ',' {
						k++
					}
				}
				i = ofEnd
			}
		}
		if token.punct == 0 {
			typeEnd := i
			if i+2 < len(tokens) && tokens[i+1].punct == '.' && tokens[i+2].punct == 0 {
				typeEnd = i + 2
			}
			if typeEnd+1 < len(tokens) && (tokens[typeEnd+1].literal || tokens[typeEnd+1].punct == '(') {
				if name, relationType, isRelationType := relationTypeAt(tokens, i); isRelationType && (relationType || builtinTypeWins(typeReference{object: identifier{name: name}}, objects, searchPath)) {
					argEnd := typeEnd + 1
					var argTokens []definitionToken
					if tokens[typeEnd+1].literal {
						argTokens = tokens[typeEnd+1 : typeEnd+2]
					} else {
						argEnd = skipParenthesized(tokens, typeEnd+1)
						if argEnd > typeEnd+1 {
							argTokens = tokens[typeEnd+2 : argEnd]
						}
					}
					matched, unqualified := castExprRelationReference(argTokens, schemaName, objectName)
					if unqualified {
						return false
					}
					if matched {
						qualified = true
					}
					if tokens[typeEnd+1].literal {
						i = argEnd
						continue
					}
				} else if tokens[typeEnd+1].literal {
					end, matched, unqualified := typeReferenceAt(tokens, i, schemaName, objectName, objects, searchPath)
					if matched {
						qualified = true
					} else if unqualified {
						return false
					}
					i = end
					continue
				}
			}
		}
		if !token.quoted && strings.EqualFold(token.text, "ROWS") && i+2 < len(tokens) && tokens[i+1].punct == 0 && !tokens[i+1].quoted && strings.EqualFold(tokens[i+1].text, "FROM") && tokens[i+2].punct == '(' {
			i++
			continue
		}
		if !inRelations {
			continue
		}
		first := identifier{name: token.text, quoted: token.quoted}
		if i+2 < len(tokens) && tokens[i+1].punct == '.' && tokens[i+2].punct == 0 {
			secondIndex := i + 2
			if secondIndex+2 < len(tokens) && tokens[secondIndex+1].punct == '.' && tokens[secondIndex+2].punct == 0 {
				if secondIndex+3 < len(tokens) && tokens[secondIndex+3].punct == '(' {
					pendingFunctionArgs = true
					i = secondIndex + 2
					continue
				}
				schema := identifier{name: tokens[secondIndex].text, quoted: tokens[secondIndex].quoted}
				object := identifier{name: tokens[secondIndex+2].text, quoted: tokens[secondIndex+2].quoted}
				if schema.matches(schemaName) && object.matches(objectName) {
					qualified = true
				}
				i = skipRelationAlias(tokens, secondIndex+2)
				continue
			}
			if secondIndex+1 < len(tokens) && tokens[secondIndex+1].punct == '(' {
				pendingFunctionArgs = true
				i = secondIndex
				continue
			}
			second := identifier{name: tokens[secondIndex].text, quoted: tokens[secondIndex].quoted}
			if first.matches(schemaName) && second.matches(objectName) {
				qualified = true
			}
			i = skipRelationAlias(tokens, secondIndex)
			continue
		}
		if i+1 < len(tokens) && tokens[i+1].punct == '(' {
			pendingFunctionArgs = true
			continue
		}
		if first.matches(objectName) && !isCTEReference(ctes, first, i) {
			return false
		}
		i = skipRelationAlias(tokens, i)
	}
	return qualified
}

func hasKeywordPrefix(text, keyword string) bool {
	if len(text) < len(keyword) || !strings.EqualFold(text[:len(keyword)], keyword) {
		return false
	}
	if len(text) == len(keyword) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(text[len(keyword):])
	return !isIdentifierRune(next)
}

func relationTypeAt(tokens []definitionToken, index int) (string, bool, bool) {
	if index >= len(tokens) || tokens[index].punct != 0 {
		return "", false, false
	}
	first := identifier{name: tokens[index].text, quoted: tokens[index].quoted}
	if index+2 < len(tokens) && tokens[index+1].punct == '.' && tokens[index+2].punct == 0 {
		last := identifier{name: tokens[index+2].text, quoted: tokens[index+2].quoted}
		if first.matches("pg_catalog") && isRelationTypeName(last.name, last.quoted) {
			return last.name, true, true
		}
		return "", false, false
	}
	if isRelationTypeName(first.name, first.quoted) {
		return first.name, false, true
	}
	return "", false, false
}

func topLevelCastAS(tokens []definitionToken, start, end int) int {
	depth := 0
	for i := start; i < end; i++ {
		switch tokens[i].punct {
		case '(':
			depth++
		case ')':
			depth--
		default:
			if depth == 0 && tokens[i].punct == 0 && !tokens[i].quoted && strings.EqualFold(tokens[i].text, "AS") {
				return i
			}
		}
	}
	return -1
}

// castOperandStart finds the start of a parenthesized expression or ARRAY[...]
// constructor immediately preceding `::` at castIndex; bare literals are
// already handled on the literal token itself unless comments intervened.
func castOperandStart(tokens []definitionToken, castIndex int) int {
	if castIndex <= 0 {
		return castIndex
	}
	if tokens[castIndex-1].literal {
		return castIndex - 1
	}
	if tokens[castIndex-1].punct == ']' {
		depth := 0
		for i := castIndex - 1; i >= 0; i-- {
			switch tokens[i].punct {
			case ']':
				depth++
			case '[':
				depth--
				if depth == 0 {
					if i > 0 && tokens[i-1].punct == 0 && !tokens[i-1].quoted && strings.EqualFold(tokens[i-1].text, "ARRAY") {
						return i - 1
					}
					return castIndex
				}
			default:
			}
		}
		return castIndex
	}
	if tokens[castIndex-1].punct != ')' {
		return castIndex
	}
	depth := 0
	for i := castIndex - 1; i >= 0; i-- {
		switch tokens[i].punct {
		case ')':
			depth++
		case '(':
			depth--
			if depth == 0 {
				if i > 0 && tokens[i-1].punct == 0 && (tokens[i-1].quoted || !expressionPrefixKeyword(tokens[i-1].text)) {
					return castIndex
				}
				return i
			}
		default:
		}
	}
	return castIndex
}

func expressionPrefixKeyword(word string) bool {
	switch strings.ToUpper(word) {
	case "SELECT", "DISTINCT", "ON", "FROM", "WHERE", "AND", "OR", "NOT", "IN", "IS", "CASE", "WHEN", "THEN", "ELSE", "AS", "JOIN", "USING", "HAVING", "LIMIT", "OFFSET", "VALUES", "RETURN", "RETURNING", "ARRAY":
		return true
	default:
		return false
	}
}

// castExprRelationReference inspects a literal, parenthesized literal, or
// ARRAY[...] literal list cast to regclass/regtype.
func castExprRelationReference(tokens []definitionToken, schemaName, objectName string) (bool, bool) {
	for len(tokens) >= 2 && tokens[0].punct == '(' && tokens[len(tokens)-1].punct == ')' && skipParenthesized(tokens, 0) == len(tokens)-1 {
		tokens = tokens[1 : len(tokens)-1]
	}
	for len(tokens) >= 3 && tokens[len(tokens)-3].punct == ':' && tokens[len(tokens)-2].punct == ':' && tokens[len(tokens)-1].punct == 0 {
		typeWord := tokens[len(tokens)-1]
		if !typeWord.quoted && (strings.EqualFold(typeWord.text, "text") || strings.EqualFold(typeWord.text, "varchar") || strings.EqualFold(typeWord.text, "bpchar") || strings.EqualFold(typeWord.text, "char") || strings.EqualFold(typeWord.text, "character") || strings.EqualFold(typeWord.text, "name")) {
			tokens = tokens[:len(tokens)-3]
			for len(tokens) >= 2 && tokens[0].punct == '(' && tokens[len(tokens)-1].punct == ')' && skipParenthesized(tokens, 0) == len(tokens)-1 {
				tokens = tokens[1 : len(tokens)-1]
			}
			continue
		}
		break
	}
	if len(tokens) == 1 && tokens[0].literal {
		return literalRelationReference(tokens[0].text, schemaName, objectName)
	}
	if len(tokens) >= 3 && tokens[0].punct == 0 && !tokens[0].quoted && strings.EqualFold(tokens[0].text, "ARRAY") && tokens[1].punct == '[' && tokens[len(tokens)-1].punct == ']' {
		qualified, unqualified := false, false
		inner := tokens[2 : len(tokens)-1]
		start, depth := 0, 0
		for i := 0; i <= len(inner); i++ {
			if i < len(inner) {
				switch inner[i].punct {
				case '(', '[':
					depth++
					continue
				case ')', ']':
					depth--
					continue
				case ',':
					if depth != 0 {
						continue
					}
				default:
					continue
				}
			}
			elemQualified, elemUnqualified := castExprRelationReference(inner[start:i], schemaName, objectName)
			qualified = qualified || elemQualified
			unqualified = unqualified || elemUnqualified
			start = i + 1
		}
		return qualified, unqualified
	}
	return false, false
}

func typeReferenceAt(tokens []definitionToken, index int, schemaName, objectName string, objects map[string]bool, searchPath []string) (int, bool, bool) {
	if index >= len(tokens) || tokens[index].punct != 0 {
		return index, false, false
	}
	first := identifier{name: tokens[index].text, quoted: tokens[index].quoted}
	if index+2 < len(tokens) && tokens[index+1].punct == '.' && tokens[index+2].punct == 0 {
		second := identifier{name: tokens[index+2].text, quoted: tokens[index+2].quoted}
		return index + 2, first.matches(schemaName) && second.matches(objectName), false
	}
	if builtinTypeWins(typeReference{object: first}, objects, searchPath) {
		return index, false, false
	}
	return index, false, first.matches(objectName)
}

func identifierKey(identifier identifier) string {
	if identifier.quoted && identifier.name != strings.ToLower(identifier.name) {
		return "q:" + identifier.name
	}
	return "u:" + strings.ToLower(identifier.name)
}

// cteScope is a CTE name and the token range its query owns. A nested WITH ends
// at the parenthesis that closes its subquery.
type cteScope struct {
	name       identifier
	start, end int
}

func isCTEReference(scopes []cteScope, name identifier, index int) bool {
	for _, scope := range scopes {
		if index >= scope.start && index < scope.end && identifierKey(scope.name) == identifierKey(name) {
			return true
		}
	}
	return false
}

// definitionCTEs collects the scoped names declared by WITH, so a CTE reference
// is not mistaken for a reference to a same-named dependency relation.
func definitionCTEs(tokens []definitionToken) []cteScope {
	return definitionCTEsAt(tokens, 0)
}

func definitionCTEsAt(tokens []definitionToken, offset int) []cteScope {
	depthBefore := make([]int, len(tokens))
	depth := 0
	for i, token := range tokens {
		depthBefore[i] = depth
		switch token.punct {
		case '(':
			depth++
		case ')':
			depth--
		default:
		}
	}
	var scopes []cteScope
	for i := 0; i < len(tokens); i++ {
		if tokens[i].punct != 0 || tokens[i].quoted || !strings.EqualFold(tokens[i].text, "WITH") {
			continue
		}
		baseDepth := depthBefore[i]
		end := len(tokens)
		scanDepth := baseDepth
		for j := i; j < len(tokens); j++ {
			switch tokens[j].punct {
			case '(':
				scanDepth++
			case ')':
				scanDepth--
				if scanDepth < baseDepth {
					end = j
					j = len(tokens)
				}
			default:
			}
		}
		i++
		recursive := false
		if i < len(tokens) && tokens[i].punct == 0 && !tokens[i].quoted && strings.EqualFold(tokens[i].text, "RECURSIVE") {
			recursive = true
			i++
		}
		recursiveStart := -1
		for i < len(tokens) {
			if tokens[i].punct != 0 {
				break
			}
			name := identifier{name: tokens[i].text, quoted: tokens[i].quoted}
			i++
			if i < len(tokens) && tokens[i].punct == '(' {
				i = skipParenthesized(tokens, i) + 1
			}
			if i >= len(tokens) || tokens[i].punct != 0 || tokens[i].quoted || !strings.EqualFold(tokens[i].text, "AS") {
				break
			}
			i++
			if i < len(tokens) && tokens[i].punct == 0 && !tokens[i].quoted && strings.EqualFold(tokens[i].text, "NOT") {
				i++
			}
			if i < len(tokens) && tokens[i].punct == 0 && !tokens[i].quoted && strings.EqualFold(tokens[i].text, "MATERIALIZED") {
				i++
			}
			if i >= len(tokens) || tokens[i].punct != '(' {
				break
			}
			bodyStart := i
			bodyEnd := skipParenthesized(tokens, i)
			i = bodyEnd + 1
			visibleFrom := i
			if recursive {
				if recursiveStart < 0 {
					recursiveStart = bodyStart
				}
				visibleFrom = recursiveStart
			}
			scopes = append(scopes, cteScope{name: name, start: visibleFrom + offset, end: end + offset})
			scopes = append(scopes, definitionCTEsAt(tokens[bodyStart+1:bodyEnd], offset+bodyStart+1)...)
			for i < len(tokens) && tokens[i].punct == 0 && !tokens[i].quoted {
				switch strings.ToUpper(tokens[i].text) {
				case "SEARCH":
					i = skipCTESearch(tokens, i)
					continue
				case "CYCLE":
					i = skipCTECycle(tokens, i)
					continue
				default:
				}
				break
			}
			if i < len(tokens) && tokens[i].punct == ',' {
				i++
				continue
			}
			break
		}
	}
	return scopes
}

func skipCTESearch(tokens []definitionToken, index int) int {
	index++
	if index < len(tokens) && !tokens[index].quoted && (strings.EqualFold(tokens[index].text, "DEPTH") || strings.EqualFold(tokens[index].text, "BREADTH")) {
		index++
	}
	if index < len(tokens) && !tokens[index].quoted && strings.EqualFold(tokens[index].text, "FIRST") {
		index++
	}
	if index < len(tokens) && !tokens[index].quoted && strings.EqualFold(tokens[index].text, "BY") {
		index++
	}
	for index < len(tokens) {
		if tokens[index].punct == 0 && !tokens[index].quoted && strings.EqualFold(tokens[index].text, "SET") {
			index++
			if index < len(tokens) && tokens[index].punct == 0 {
				index++
			}
			return index
		}
		index++
	}
	return index
}

func skipCTECycle(tokens []definitionToken, index int) int {
	index++
	for index < len(tokens) {
		if tokens[index].punct == 0 && !tokens[index].quoted && strings.EqualFold(tokens[index].text, "SET") {
			index++
			if index < len(tokens) && tokens[index].punct == 0 {
				index++
			}
			break
		}
		index++
	}
	for index < len(tokens) {
		if tokens[index].punct == 0 && !tokens[index].quoted && strings.EqualFold(tokens[index].text, "USING") {
			index++
			if index < len(tokens) && tokens[index].punct == 0 {
				index++
			}
			return index
		}
		index++
	}
	return index
}

func skipParenthesized(tokens []definitionToken, index int) int {
	depth := 0
	for i := index; i < len(tokens); i++ {
		switch tokens[i].punct {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		default:
		}
	}
	return len(tokens) - 1
}

func relationTypeToken(text string, index int) (string, bool, bool) {
	index = skipSQLWhitespace(text, index)
	if !strings.HasPrefix(text[index:], "::") {
		return "", false, false
	}
	index = skipSQLWhitespace(text, index+2)
	first, next, firstQuoted, ok := scanIdentifier(text, index)
	if !ok {
		return "", false, false
	}
	dot := skipSQLWhitespace(text, next)
	if dot < len(text) && text[dot] == '.' {
		last, _, lastQuoted, ok := scanIdentifier(text, skipSQLWhitespace(text, dot+1))
		if !ok {
			return "", false, false
		}
		if (identifier{name: first, quoted: firstQuoted}).matches("pg_catalog") && isRelationTypeName(last, lastQuoted) {
			return last, true, true
		}
		return "", false, false
	}
	if isRelationTypeName(first, firstQuoted) {
		return first, false, true
	}
	return "", false, false
}

func newLiteralToken(content, text string, index int) definitionToken {
	name, qualified, ok := relationTypeToken(text, index)
	return definitionToken{text: content, literal: true, regclass: ok, regclassName: name, regclassQualified: qualified}
}

func isRelationTypeName(name string, quoted bool) bool {
	if quoted {
		return name == "regclass" || name == "regtype"
	}
	return strings.EqualFold(name, "regclass") || strings.EqualFold(name, "regtype")
}

func literalRelationReference(text, schemaName, objectName string) (bool, bool) {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "[") {
		if eq := strings.IndexByte(text, '='); eq >= 0 {
			text = strings.TrimSpace(text[eq+1:])
		}
	}
	if strings.HasPrefix(text, "{") && strings.HasSuffix(text, "}") {
		qualified, unqualified := false, false
		for _, element := range splitRelationLiteralElements(text[1 : len(text)-1]) {
			elementQualified, elementUnqualified := literalRelationReference(element, schemaName, objectName)
			qualified = qualified || elementQualified
			unqualified = unqualified || elementUnqualified
		}
		return qualified, unqualified
	}
	first, next, firstQuoted, ok := scanIdentifier(text, 0)
	if !ok {
		return false, false
	}
	dot := skipSQLWhitespace(text, next)
	if dot < len(text) && text[dot] == '.' {
		second, end, secondQuoted, ok := scanIdentifier(text, skipSQLWhitespace(text, dot+1))
		if !ok || skipSQLWhitespace(text, end) != len(text) {
			return false, false
		}
		return (identifier{name: first, quoted: firstQuoted}).matches(schemaName) &&
			(identifier{name: second, quoted: secondQuoted}).matches(objectName), false
	}
	if skipSQLWhitespace(text, next) != len(text) {
		return false, false
	}
	return false, (identifier{name: first, quoted: firstQuoted}).matches(objectName)
}

func splitRelationLiteralElements(text string) []string {
	var elements []string
	start := 0
	inQuote := false
	escaped := false
	braceDepth := 0
	for i := 0; i < len(text); i++ {
		switch {
		case escaped:
			escaped = false
		case text[i] == '\\':
			escaped = true
		case text[i] == '"':
			inQuote = !inQuote
		case !inQuote && text[i] == '{':
			braceDepth++
		case !inQuote && text[i] == '}' && braceDepth > 0:
			braceDepth--
		case text[i] == ',' && !inQuote && braceDepth == 0:
			elements = append(elements, unquoteArrayElement(text[start:i]))
			start = i + 1
		default:
		}
	}
	return append(elements, unquoteArrayElement(text[start:]))
}

func unquoteArrayElement(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var b strings.Builder
		escaped := false
		for i := 1; i < len(s)-1; i++ {
			if escaped {
				b.WriteByte(s[i])
				escaped = false
				continue
			}
			if s[i] == '\\' {
				escaped = true
				continue
			}
			b.WriteByte(s[i])
		}
		return b.String()
	}
	if strings.EqualFold(s, "NULL") {
		return ""
	}
	return s
}

func stripSQLComments(text string) string {
	var result strings.Builder
	for i := 0; i < len(text); {
		switch text[i] {
		case '"', '\'':
			end := closingQuote(text, i, text[i])
			result.WriteString(text[i : end+1])
			i = end + 1
		case '$':
			if end, ok := dollarQuoteEnd(text, i); ok {
				result.WriteString(text[i : end+1])
				i = end + 1
			} else {
				result.WriteByte(text[i])
				i++
			}
		case '/':
			if strings.HasPrefix(text[i:], "/*") {
				result.WriteByte(' ')
				i = blockCommentEnd(text, i)
			} else {
				result.WriteByte(text[i])
				i++
			}
		case '-':
			if strings.HasPrefix(text[i:], "--") {
				result.WriteByte(' ')
				if end := strings.IndexByte(text[i+2:], '\n'); end >= 0 {
					i += 2 + end
				} else {
					return result.String()
				}
			} else {
				result.WriteByte(text[i])
				i++
			}
		default:
			result.WriteByte(text[i])
			i++
		}
	}
	return result.String()
}

func blockCommentEnd(text string, start int) int {
	depth := 0
	for i := start; i < len(text); {
		switch {
		case strings.HasPrefix(text[i:], "/*"):
			depth++
			i += 2
		case strings.HasPrefix(text[i:], "*/"):
			depth--
			i += 2
			if depth == 0 {
				return i
			}
		default:
			i++
		}
	}
	return len(text)
}

// definitionToken is an identifier or a punctuation byte outside literals and
// comments.
type definitionToken struct {
	text              string
	quoted            bool
	literal           bool
	regclass          bool
	regclassName      string
	regclassQualified bool
	punct             byte
}

func definitionTokens(text string) []definitionToken {
	var tokens []definitionToken
	for i := 0; i < len(text); {
		switch {
		case text[i] == '\'':
			end := closingQuote(text, i, '\'')
			tokens = append(tokens, newLiteralToken(strings.ReplaceAll(text[i+1:end], "''", "'"), text, end+1))
			i = end + 1
		case (text[i] == 'E' || text[i] == 'e' || text[i] == 'B' || text[i] == 'b' || text[i] == 'X' || text[i] == 'x' || text[i] == 'N' || text[i] == 'n') && i+1 < len(text) && text[i+1] == '\'':
			end := closingQuote(text, i+1, '\'')
			content := strings.ReplaceAll(text[i+2:end], "''", "'")
			if text[i] == 'E' || text[i] == 'e' {
				content = decodeEscapeString(content)
			}
			tokens = append(tokens, newLiteralToken(content, text, end+1))
			i = end + 1
		case (text[i] == 'U' || text[i] == 'u') && i+2 < len(text) && text[i+1] == '&' && text[i+2] == '"':
			name, next, ok := quotedIdentifier(text, i+2)
			if !ok {
				i++
				continue
			}
			escape := '\\'
			if escapeIndex := skipSQLWhitespace(text, next); hasKeywordPrefix(text[escapeIndex:], "UESCAPE") {
				escapeIndex = skipSQLWhitespace(text, escapeIndex+len("UESCAPE"))
				if escapeIndex < len(text) && text[escapeIndex] == '\'' {
					escapeEnd := closingQuote(text, escapeIndex, '\'')
					content := text[escapeIndex+1 : escapeEnd]
					if runes := []rune(content); len(runes) == 1 {
						escape = runes[0]
					}
					next = escapeEnd + 1
				}
			}
			if decoded, ok := decodeUnicodeIdentifier(name, escape); ok {
				name = decoded
			}
			tokens = append(tokens, definitionToken{text: name, quoted: true})
			i = next
		case (text[i] == 'U' || text[i] == 'u') && i+2 < len(text) && text[i+1] == '&' && text[i+2] == '\'':
			end := closingQuote(text, i+2, '\'')
			content := strings.ReplaceAll(text[i+3:end], "''", "'")
			escape := '\\'
			next := end + 1
			if escapeIndex := skipSQLWhitespace(text, next); hasKeywordPrefix(text[escapeIndex:], "UESCAPE") {
				escapeIndex = skipSQLWhitespace(text, escapeIndex+len("UESCAPE"))
				if escapeIndex < len(text) && text[escapeIndex] == '\'' {
					escapeEnd := closingQuote(text, escapeIndex, '\'')
					if runes := []rune(text[escapeIndex+1 : escapeEnd]); len(runes) == 1 {
						escape = runes[0]
					}
					next = escapeEnd + 1
				}
			}
			if decoded, ok := decodeUnicodeIdentifier(content, escape); ok {
				content = decoded
			}
			tokens = append(tokens, newLiteralToken(content, text, next))
			i = next
		case text[i] == '$':
			if end, ok := dollarQuoteEnd(text, i); ok {
				openEnd := i + 1
				for openEnd < len(text) && text[openEnd] != '$' {
					openEnd++
				}
				openEnd++
				tagLength := openEnd - i
				contentEnd := end - tagLength + 1
				if openEnd <= contentEnd {
					tokens = append(tokens, newLiteralToken(text[openEnd:contentEnd], text, end+1))
				}
				i = end + 1
			} else if isIdentifierByte(text[i]) {
				name, next, quoted, ok := scanIdentifier(text, i)
				if !ok {
					i++
					continue
				}
				tokens = append(tokens, definitionToken{text: name, quoted: quoted})
				i = next
			} else {
				i++
			}
		case strings.HasPrefix(text[i:], "--"):
			end := strings.IndexByte(text[i+2:], '\n')
			if end < 0 {
				return tokens
			}
			i += 2 + end + 1
		case strings.HasPrefix(text[i:], "/*"):
			i = blockCommentEnd(text, i)
			if i >= len(text) {
				return tokens
			}
		case text[i] == '"' || startsUnquotedIdentifier(text, i):
			name, next, quoted, ok := scanIdentifier(text, i)
			if !ok {
				i++
				continue
			}
			tokens = append(tokens, definitionToken{text: name, quoted: quoted})
			i = next
		case strings.ContainsRune(".,()[]:", rune(text[i])):
			tokens = append(tokens, definitionToken{punct: text[i]})
			i++
		default:
			if text[i] == ' ' || text[i] == '\t' || text[i] == '\n' || text[i] == '\r' {
				i++
				continue
			}
			tokens = append(tokens, definitionToken{punct: text[i]})
			i++
		}
	}
	return tokens
}

// parenthesizedRelationGroup reports whether the parenthesis at index starts a
// joined-table group rather than a derived subquery.
func parenthesizedRelationGroup(tokens []definitionToken, index int) bool {
	for index < len(tokens) && tokens[index].punct == '(' {
		index++
	}
	if index >= len(tokens) || tokens[index].punct != 0 {
		return false
	}
	if tokens[index].quoted {
		return true
	}
	switch strings.ToUpper(tokens[index].text) {
	case "SELECT", "WITH", "VALUES":
		return false
	default:
		return true
	}
}

// skipRelationAlias returns the last token index of a relation's alias, if one
// follows the relation token at index.
func skipRelationAlias(tokens []definitionToken, index int) int {
	if index+1 >= len(tokens) || tokens[index+1].punct != 0 {
		return index
	}
	next := tokens[index+1]
	if !next.quoted {
		upper := strings.ToUpper(next.text)
		if upper == "AS" {
			if index+2 < len(tokens) && tokens[index+2].punct == 0 {
				return skipAliasColumnList(tokens, index+2)
			}
			return index + 1
		}
		if relationClauseKeyword(upper) {
			return index
		}
	}
	return skipAliasColumnList(tokens, index+1)
}

func relationClauseKeyword(upper string) bool {
	switch upper {
	case "FROM", "JOIN", "WHERE", "GROUP", "ORDER", "HAVING", "LIMIT", "ON", "USING", "WINDOW", "UNION", "EXCEPT", "INTERSECT", "RETURNING", "SET", "FETCH", "OFFSET", "FOR", "CROSS", "INNER", "LEFT", "RIGHT", "FULL", "OUTER", "NATURAL", "TABLESAMPLE", "REPEATABLE":
		return true
	default:
		return false
	}
}

func consumeAliasColumnList(tokens []definitionToken, alias int, scan bool, schemaName, objectName string, objects map[string]bool, searchPath []string) (int, bool, bool) {
	open := alias + 1
	if alias < len(tokens) && tokens[alias].punct == '(' {
		open = alias
	}
	if open >= len(tokens) || tokens[open].punct != '(' {
		return alias, false, false
	}
	closeIndex := skipParenthesized(tokens, open)
	if !scan {
		return closeIndex, false, false
	}
	qualified, unqualified := scanAliasColumnTypes(tokens, open, closeIndex, schemaName, objectName, objects, searchPath)
	return closeIndex, qualified, unqualified
}

func scanAliasColumnTypes(tokens []definitionToken, open, closeIndex int, schemaName, objectName string, objects map[string]bool, searchPath []string) (bool, bool) {
	qualified := false
	start := open + 1
	depth := 0
	for i := start; i <= closeIndex; i++ {
		atEnd := i == closeIndex
		if !atEnd {
			switch tokens[i].punct {
			case '(':
				depth++
				continue
			case ')':
				depth--
				continue
			case ',':
				if depth != 0 {
					continue
				}
			default:
				continue
			}
		}
		if start < i {
			first := start
			if tokens[first].punct == 0 {
				typeIndex := first + 1
				if typeIndex < i && tokens[typeIndex].punct == 0 {
					if _, matched, unqualified := typeReferenceAt(tokens, typeIndex, schemaName, objectName, objects, searchPath); matched {
						qualified = true
					} else if unqualified {
						return false, true
					}
				}
			}
		}
		start = i + 1
	}
	return qualified, false
}

func skipAliasColumnList(tokens []definitionToken, alias int) int {
	if alias+1 < len(tokens) && tokens[alias+1].punct == '(' {
		return skipParenthesized(tokens, alias+1)
	}
	return alias
}

func ambiguousRoutineTypes(signature, definition string, objects map[string]bool, searchPath []string) bool {
	if ambiguousParameters(routineArgumentList(signature), objects, searchPath) || ambiguousParameters(routineArgumentList(definition), objects, searchPath) {
		return true
	}
	clause := routineReturnClause(definition)
	if hasKeywordPrefix(clause, "TABLE") {
		return ambiguousParameters(routineArgumentList(clause), objects, searchPath)
	}
	return ambiguousTypeText(clause, objects, searchPath)
}

func ambiguousParameters(parameters string, objects map[string]bool, searchPath []string) bool {
	depth, start := 0, 0
	for i := 0; i <= len(parameters); i++ {
		atEnd := i == len(parameters)
		if !atEnd {
			switch parameters[i] {
			case '"', '\'':
				i = closingQuote(parameters, i, parameters[i])
				continue
			case '$':
				if end, ok := dollarQuoteEnd(parameters, i); ok {
					i = end
				}
				continue
			case '/':
				if strings.HasPrefix(parameters[i:], "/*") {
					i = blockCommentEnd(parameters, i) - 1
				}
				continue
			case '-':
				if strings.HasPrefix(parameters[i:], "--") {
					if end := strings.IndexByte(parameters[i+2:], '\n'); end >= 0 {
						i += 2 + end
					} else {
						return false
					}
				}
				continue
			case '(':
				depth++
				continue
			case ')':
				depth--
				continue
			case ',':
				if depth != 0 {
					continue
				}
			default:
				continue
			}
		}
		declaration := parameters[start:i]
		if index := indexOutsideQuotesKeyword(declaration, "DEFAULT"); index >= 0 {
			declaration = declaration[:index]
		}
		if index := indexOutsideQuotes(declaration, "="); index >= 0 {
			declaration = declaration[:index]
		}
		if ambiguousTypeText(declaration, objects, searchPath) {
			return true
		}
		start = i + 1
	}
	return false
}

func ambiguousTypeText(text string, objects map[string]bool, searchPath []string) bool {
	text = strings.TrimSpace(stripSQLComments(text))
	if builtinMultiwordType(text) {
		return false
	}
	for start := 0; start < len(text); start++ {
		if start > 0 && !startsDeclaration(text[start-1]) {
			continue
		}
		reference, end, ok := parseTypeReferenceAt(text, start)
		if !ok || strings.TrimSpace(trailingModifier(text[end:])) != "" {
			continue
		}
		if ambiguousSearchPathType(reference, objects, searchPath) {
			return true
		}
	}
	return false
}

func ambiguousSearchPathType(reference typeReference, relations map[string]bool, searchPath []string) bool {
	if reference.qualified {
		return false
	}
	if builtinTypeWins(reference, relations, searchPath) {
		return false
	}
	userIndex := -1
	for i, schema := range searchPath {
		if schema == "$user" {
			userIndex = i
			break
		}
	}
	if userIndex < 0 {
		return false
	}
	for _, searchSchema := range searchPath[:userIndex] {
		for key := range relations {
			schemaName, objectName := splitObjectKey(key)
			if schemaName == searchSchema && reference.object.matches(objectName) {
				return false
			}
		}
	}
	for key := range relations {
		if _, objectName := splitObjectKey(key); reference.object.matches(objectName) {
			return true
		}
	}
	return false
}

// builtinType reports whether pg_catalog defines a type of that name.
func builtinType(name string) bool {
	_, _, err := builtinCatalog().ResolveType(TypeName{Name: name, TypeMod: -1})
	return err == nil
}

// builtinTypeWins reports whether an unqualified name resolves to the pg_catalog
// type. pg_catalog is implicit first only when the path does not list it; an
// explicit position lets an earlier user schema's same-named relation shadow it.
func builtinTypeWins(reference typeReference, relations map[string]bool, searchPath []string) bool {
	if reference.object.quoted && reference.object.name != strings.ToLower(reference.object.name) {
		return false
	}
	// The grammar spells an unquoted SQL-standard name (integer) by its
	// pg_catalog name (int4); a quoted one names a type of that exact name.
	name := reference.object.name
	if !reference.object.quoted {
		name = resolveAlias(name)
	}
	if !builtinType(name) {
		return false
	}
	pgCatalogIndex := slices.Index(searchPath, "pg_catalog")
	if pgCatalogIndex < 0 {
		return true
	}
	for _, searchSchema := range searchPath[:pgCatalogIndex] {
		if searchSchema == "$user" {
			return false
		}
		for key := range relations {
			schemaName, objectName := splitObjectKey(key)
			if schemaName == searchSchema && reference.object.matches(objectName) {
				return false
			}
		}
	}
	return true
}

var builtinCatalog = sync.OnceValue(New)

// resolveTypeReference resolves a parsed type name to the object it names. An
// unqualified name resolves to the first relation in search-path order; an empty
// path is PostgreSQL's default, which reaches public after any current-user schema.
func resolveTypeReference(reference typeReference, relations map[string]bool, searchPath []string) (string, bool) {
	if reference.qualified {
		for key := range relations {
			schemaName, objectName := splitObjectKey(key)
			if reference.schema.matches(schemaName) && reference.object.matches(objectName) {
				return key, true
			}
		}
		return "", false
	}
	if builtinTypeWins(reference, relations, searchPath) {
		return "", false
	}
	if len(searchPath) == 0 {
		searchPath = []string{"public"}
	}
	for _, searchSchema := range searchPath {
		if searchSchema == "$user" {
			// The caller resolves $user with the database owner. An unresolved
			// placeholder cannot be guessed from schema names, and public is not a
			// safe answer because the user's schema may shadow it.
			return "", false
		}
		for key := range relations {
			schemaName, objectName := splitObjectKey(key)
			if schemaName == searchSchema && reference.object.matches(objectName) {
				return key, true
			}
		}
	}
	return "", false
}

func compositeByName(schema *metadatapb.SchemaMetadata, name string) *metadatapb.CompositeTypeMetadata {
	if schema == nil {
		return nil
	}
	for _, composite := range schema.GetCompositeTypes() {
		if composite.GetName() == name {
			return composite
		}
	}
	return nil
}

// refuseUnsupportedCompositeReordering rejects a middle insert or reorder of a
// composite's attributes. ADD ATTRIBUTE appends, so the catalog cannot place a
// new attribute before an existing one, and PostgreSQL cannot reorder fields.
func refuseUnsupportedCompositeReordering(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, skipSchemas map[string]bool) error {
	for _, schema := range newMeta.GetSchemas() {
		if skipSchemas[schema.GetName()] {
			continue
		}
		oldSchema := schemaByName(oldMeta, schema.GetName())
		if oldSchema == nil {
			continue
		}
		for _, composite := range schema.GetCompositeTypes() {
			oldComposite := compositeByName(oldSchema, composite.GetName())
			if oldComposite == nil {
				continue
			}
			positions := make(map[string]int, len(oldComposite.GetAttributes()))
			for i, attribute := range oldComposite.GetAttributes() {
				positions[attribute.GetName()] = i
			}
			lastPosition := -1
			insertedAttribute := ""
			for _, attribute := range composite.GetAttributes() {
				position, existed := positions[attribute.GetName()]
				if !existed {
					if insertedAttribute == "" {
						insertedAttribute = attribute.GetName()
					}
					continue
				}
				if insertedAttribute != "" {
					return fmt.Errorf("cannot generate a migration: composite type %s inserts attribute %s before existing attribute %s", quoteQualified(schema.GetName(), composite.GetName()), quoteIdentAlways(insertedAttribute), quoteIdentAlways(attribute.GetName()))
				}
				if position <= lastPosition {
					return fmt.Errorf("cannot generate a migration: composite type %s reorders its attributes", quoteQualified(schema.GetName(), composite.GetName()))
				}
				lastPosition = position
			}
		}
	}
	return nil
}

// planChangesRoutines reports whether the plan drops or replaces a routine. An
// unloadable view may depend on it without a catalog edge, so every such view is
// restored around the routine change.
func planChangesRoutines(plan *MigrationPlan, skipSchemas map[string]bool) bool {
	for _, op := range plan.Ops {
		if skipSchemas[op.SchemaName] {
			continue
		}
		switch op.Type {
		case OpDropFunction, OpAlterFunction:
			return true
		default:
		}
	}
	return false
}

// releaseRoutineOps moves routine drops and replacements that hold a dropped
// view's row type ahead of the view drops. Target routines that still hold the
// type are refused elsewhere; a source-only or changed-away routine can be
// dropped first.
func releaseRoutineOps(plan *MigrationPlan, oldMeta *metadatapb.DatabaseSchemaMetadata, views map[string]bool, searchPath []string, sourceDrops map[string]MigrationOp) ([]MigrationOp, map[string]bool) {
	objects := typeObjects(oldMeta)
	released := make(map[string]bool)
	for _, schema := range oldMeta.GetSchemas() {
		for _, function := range schema.GetFunctions() {
			if _, ok := routineUsesType(function.GetSignature(), function.GetDefinition(), views, objects, searchPath); ok {
				released[routineKey(schema.GetName(), function.GetName(), routineArgs(function.GetSignature(), function.GetDefinition()))] = true
			}
		}
		for _, procedure := range schema.GetProcedures() {
			if _, ok := routineUsesType(procedure.GetSignature(), procedure.GetDefinition(), views, objects, searchPath); ok {
				released[routineKey(schema.GetName(), procedure.GetName(), routineArgs(procedure.GetSignature(), procedure.GetDefinition()))] = true
			}
		}
	}
	if len(released) == 0 {
		return nil, nil
	}
	var ops []MigrationOp
	moved := make(map[string]bool)
	plan.Ops = slices.DeleteFunc(plan.Ops, func(op MigrationOp) bool {
		if op.Type != OpDropFunction && op.Type != OpAlterFunction {
			return false
		}
		key := routineKey(op.SchemaName, op.ObjectName, routineArgumentList(op.SQL))
		if !released[key] {
			return false
		}
		ops = append(ops, op)
		moved[key] = true
		return true
	})
	var dropKeys []string
	for dropKey, op := range sourceDrops {
		if op.Type == OpDropFunction && released[routineKey(op.SchemaName, op.ObjectName, routineArgumentList(op.SQL))] {
			dropKeys = append(dropKeys, dropKey)
		}
	}
	slices.Sort(dropKeys)
	for _, dropKey := range dropKeys {
		op := sourceDrops[dropKey]
		ops = append(ops, op)
		moved[routineKey(op.SchemaName, op.ObjectName, routineArgumentList(op.SQL))] = true
		delete(sourceDrops, dropKey)
	}
	return ops, moved
}

// restoreUnloadableDependentViews recreates a view the catalog could not parse
// when a column it depends on is dropped or retyped. The unparsed view is a
// stand-in on both sides, so the catalog has no dependency edge and would alter
// the column under a view that must be dropped first. The snapshot's
// DependencyColumns is the only record of that edge. It returns the views whose
// creation the plan defers, which releaseCompositeBeforeTableDrop treats as
// recreated relations; a view the target adds is one of them.
func restoreUnloadableDependentViews(plan *MigrationPlan, from *Catalog, oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, sourceSearchPath []string, sourceDrops map[string]MigrationOp, skipSchemas map[string]bool, reports ...*LoadMetadataReport) (map[string]bool, map[string]bool, error) {
	routineForced := planChangesRoutines(plan, skipSchemas)
	if !routineForced {
		for _, op := range sourceDrops {
			if !skipSchemas[op.SchemaName] && op.Type == OpDropFunction {
				routineForced = true
				break
			}
		}
	}
	forced := routineForced
	affected := affectedTableColumns(oldMeta, newMeta, skipSchemas)
	for _, op := range plan.Ops {
		if skipSchemas[op.SchemaName] {
			continue
		}
		switch op.Type {
		case OpDropTable, OpDropView, OpDropSequence:
			key := objectKey(op.SchemaName, op.ObjectName)
			if affected[key] == nil {
				affected[key] = make(map[string]bool)
			}
		case OpDropSchema:
			markDroppedSchemaAffected(affected, oldMeta, cmp.Or(op.ObjectName, op.SchemaName))
		default:
		}
	}
	if len(affected) == 0 && !forced {
		return nil, nil, nil
	}
	unloadable := make(map[string]bool)
	for _, report := range reports {
		for _, m := range []map[string]error{report.Degraded, report.Missing} {
			for key := range m {
				unloadable[key] = true
			}
		}
	}
	type candidate struct {
		key, dropSQL, createSQL string
		oldDeps, newDeps        []string
		unloadable, direct      bool
		drop, create            bool
	}
	var candidates []candidate
	for _, schema := range newMeta.GetSchemas() {
		oldSchema := schemaByName(oldMeta, schema.GetName())
		for _, view := range schema.GetViews() {
			key := objectKey(schema.GetName(), view.GetName())
			oldView := viewByName(oldSchema, view.GetName())
			createSQL, err := ViewDefinition(schema.GetName(), view)
			if err != nil {
				continue
			}
			entry := candidate{
				key:        key,
				dropSQL:    "DROP VIEW IF EXISTS " + quoteQualified(schema.GetName(), view.GetName()),
				createSQL:  trimDefinition(createSQL),
				newDeps:    dependencyKeys(view.GetDependencyColumns()),
				unloadable: unloadable[reportedRelKey(key)],
				create:     true,
			}
			if oldView != nil {
				entry.oldDeps = dependencyKeys(oldView.GetDependencyColumns())
				entry.drop = true
				entry.direct = forced || dependsOnAffectedColumn(view.GetDependencyColumns(), affected) || dependsOnAffectedColumn(oldView.GetDependencyColumns(), affected)
			}
			candidates = append(candidates, entry)
		}
		for _, view := range schema.GetMaterializedViews() {
			key := objectKey(schema.GetName(), view.GetName())
			oldView := materializedViewByName(oldSchema, view.GetName())
			createSQL, err := MaterializedViewDefinition(schema.GetName(), view)
			if err != nil {
				continue
			}
			entry := candidate{
				key:        key,
				dropSQL:    "DROP MATERIALIZED VIEW IF EXISTS " + quoteQualified(schema.GetName(), view.GetName()),
				createSQL:  trimDefinition(createSQL),
				newDeps:    dependencyKeys(view.GetDependencyColumns()),
				unloadable: unloadable[reportedRelKey(key)],
				create:     true,
			}
			if oldView != nil {
				entry.oldDeps = dependencyKeys(oldView.GetDependencyColumns())
				entry.drop = true
				entry.direct = forced || dependsOnAffectedColumn(view.GetDependencyColumns(), affected) || dependsOnAffectedColumn(oldView.GetDependencyColumns(), affected)
			}
			candidates = append(candidates, entry)
		}
	}
	for _, oldSchema := range oldMeta.GetSchemas() {
		newSchema := schemaByName(newMeta, oldSchema.GetName())
		for _, view := range oldSchema.GetViews() {
			if viewByName(newSchema, view.GetName()) != nil {
				continue
			}
			candidates = append(candidates, candidate{
				key:        objectKey(oldSchema.GetName(), view.GetName()),
				dropSQL:    "DROP VIEW IF EXISTS " + quoteQualified(oldSchema.GetName(), view.GetName()),
				oldDeps:    dependencyKeys(view.GetDependencyColumns()),
				unloadable: routineForced,
				direct:     routineForced,
				drop:       true,
			})
		}
		for _, view := range oldSchema.GetMaterializedViews() {
			if materializedViewByName(newSchema, view.GetName()) != nil {
				continue
			}
			candidates = append(candidates, candidate{
				key:        objectKey(oldSchema.GetName(), view.GetName()),
				dropSQL:    "DROP MATERIALIZED VIEW IF EXISTS " + quoteQualified(oldSchema.GetName(), view.GetName()),
				oldDeps:    dependencyKeys(view.GetDependencyColumns()),
				unloadable: routineForced,
				direct:     routineForced,
				drop:       true,
			})
		}
	}
	byKey := make(map[string]candidate, len(candidates))
	for _, candidate := range candidates {
		byKey[candidate.key] = candidate
	}
	reachesAffected := func(candidate candidate) bool {
		seen := make(map[string]bool)
		var visit func(key string) bool
		visit = func(key string) bool {
			if seen[key] {
				return false
			}
			seen[key] = true
			if _, ok := affected[key]; ok {
				return true
			}
			dep, ok := byKey[key]
			if !ok {
				return false
			}
			for _, dependency := range unionKeys(dep.oldDeps, dep.newDeps) {
				if visit(dependency) {
					return true
				}
			}
			return false
		}
		for _, dependency := range unionKeys(candidate.oldDeps, candidate.newDeps) {
			if visit(dependency) {
				return true
			}
		}
		return false
	}
	selected := make(map[string]bool)
	for _, candidate := range candidates {
		if candidate.unloadable && (candidate.direct || reachesAffected(candidate)) {
			selected[candidate.key] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, candidate := range candidates {
			if selected[candidate.key] {
				continue
			}
			for _, dependency := range unionKeys(candidate.oldDeps, candidate.newDeps) {
				if selected[dependency] {
					selected[candidate.key] = true
					changed = true
					break
				}
			}
		}
	}
	for key := range selected {
		if schemaName, _ := splitObjectKey(key); skipSchemas[schemaName] {
			return nil, nil, fmt.Errorf("cannot generate a migration: backup-schema view %s depends on an object that must be recreated", key)
		}
	}
	if err := refuseAmbiguousIndexComments(plan.Ops, selected, oldMeta, newMeta); err != nil {
		return nil, nil, err
	}
	var items []restoreItem
	for _, candidate := range candidates {
		if selected[candidate.key] {
			items = append(items, restoreItem{key: candidate.key, dropSQL: candidate.dropSQL, createSQL: candidate.createSQL, oldDeps: candidate.oldDeps, newDeps: candidate.newDeps, drop: candidate.drop, create: candidate.create})
		}
	}
	if len(items) == 0 {
		return nil, nil, nil
	}
	dropOrder := restoreOrder(items, func(item restoreItem) []string { return item.oldDeps })
	createOrder := restoreOrder(items, func(item restoreItem) []string { return item.newDeps })
	dropped := make(map[string]bool, len(items))
	restored := make(map[string]bool, len(items))
	for _, item := range items {
		dropped[item.key] = true
		if item.create {
			restored[item.key] = true
		}
	}
	releasedRoutineOps, releasedRoutines := releaseRoutineOps(plan, oldMeta, dropped, sourceSearchPath, sourceDrops)
	plan.Ops = slices.DeleteFunc(plan.Ops, func(op MigrationOp) bool {
		return opTargetsSelected(op, dropped, oldMeta, newMeta, from)
	})
	ops := make([]MigrationOp, 0, len(plan.Ops)+len(items)*2+len(releasedRoutineOps))
	ops = append(ops, releasedRoutineOps...)
	for i := len(dropOrder) - 1; i >= 0; i-- {
		item := items[dropOrder[i]]
		if !item.drop {
			continue
		}
		schemaName, objectName := splitObjectKey(item.key)
		ops = append(ops, MigrationOp{
			Type:       OpDropView,
			SchemaName: schemaName,
			ObjectName: objectName,
			SQL:        item.dropSQL,
			Phase:      PhasePre,
			ObjType:    'r',
		})
	}
	ops = append(ops, plan.Ops...)
	for _, index := range createOrder {
		item := items[index]
		if !item.create {
			continue
		}
		schemaName, objectName := splitObjectKey(item.key)
		ops = append(ops, MigrationOp{
			Type:       OpCreateView,
			SchemaName: schemaName,
			ObjectName: objectName,
			SQL:        item.createSQL,
			Phase:      PhaseMain,
			ObjType:    'r',
		})
	}
	plan.Ops = ops
	return restored, releasedRoutines, nil
}

// refuseAmbiguousIndexComments rejects a comment on an index name that several of
// a schema's relations own while one of them is selected: the comment cannot be
// attributed, and leaving it in the plan runs it against the wrong index.
func refuseAmbiguousIndexComments(ops []MigrationOp, selected map[string]bool, oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata) error {
	for _, op := range ops {
		if op.Type != OpComment {
			continue
		}
		target, ok := parseCommentTarget(op.SQL)
		if !ok || target.kind != "INDEX" || len(target.parts) != 2 {
			continue
		}
		owners := make(map[string]bool)
		for _, owner := range append(indexNameOwners(oldMeta, target.parts[0], target.parts[1]), indexNameOwners(newMeta, target.parts[0], target.parts[1])...) {
			owners[owner] = true
		}
		if len(owners) < 2 {
			continue
		}
		for owner := range owners {
			if !selected[owner] {
				continue
			}
			schemaName, objectName := splitObjectKey(owner)
			return fmt.Errorf("cannot generate a migration: index %s has a comment but its name is used by more than one relation, and %s must be recreated", quoteQualified(target.parts[0], target.parts[1]), quoteQualified(schemaName, objectName))
		}
	}
	return nil
}

// opTargetsSelected reports whether an operation belongs to a selected restored
// object. Its accessories (comments, indexes, triggers) are omitted because the
// synthesized create from metadata already carries them. An accessory is matched
// through its owner, since a trigger or index name alone can equal a view's.
func opTargetsSelected(op MigrationOp, selected map[string]bool, oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, from *Catalog) bool {
	switch op.Type {
	case OpComment:
		return commentTargetsSelected(op.SQL, selected, oldMeta, newMeta)
	case OpCreateView, OpAlterView, OpDropView:
		return selected[objectKey(op.SchemaName, op.ObjectName)]
	case OpCreateIndex, OpDropIndex:
		if ownerSchema, ownerObject := indexOwnerFromSQL(op.SQL); ownerSchema != "" {
			return selected[objectKey(ownerSchema, ownerObject)]
		}
		// A DROP INDEX statement names only the schema and index, and CockroachDB
		// allows one index name on several of a schema's relations.
		if op.Type == OpDropIndex && from != nil {
			if index := from.GetIndexByOID(op.ObjOID); index != nil {
				if relation := from.GetRelationByOID(index.RelOID); relation != nil && relation.Schema != nil {
					return selected[objectKey(relation.Schema.Name, relation.Name)]
				}
			}
		}
		return indexNameOwner(oldMeta, op.SchemaName, op.ObjectName, selected) != ""
	case OpCreateTrigger, OpDropTrigger:
		// A trigger's owner is its table, which the operation carries; its
		// statement also names the function it calls.
		return selected[objectKey(op.SchemaName, op.ParentObject)]
	default:
	}
	return false
}

// commentTarget is a parsed COMMENT ON target: the object kind, its identifiers,
// and for a trigger or policy the relation after ON.
type commentTarget struct {
	kind  string
	parts []string
	on    []string
}

// parseCommentTarget reads a COMMENT ON statement's target instead of searching
// its text, so a comment's value cannot pass for another object's name.
func parseCommentTarget(sql string) (commentTarget, bool) {
	rest, ok := strings.CutPrefix(sql, "COMMENT ON ")
	if !ok {
		return commentTarget{}, false
	}
	var target commentTarget
	for _, kind := range []string{"MATERIALIZED VIEW", "FOREIGN TABLE", "TABLE", "VIEW", "COLUMN", "INDEX", "TRIGGER"} {
		if after, found := strings.CutPrefix(rest, kind+" "); found {
			target.kind, rest = kind, after
			break
		}
	}
	if target.kind == "" {
		return commentTarget{}, false
	}
	parts, rest, ok := scanIdentifiers(rest)
	if !ok {
		return commentTarget{}, false
	}
	target.parts = parts
	rest, found := strings.CutPrefix(rest, "ON ")
	if !found {
		return target, true
	}
	on, _, ok := scanIdentifiers(rest)
	if !ok {
		return commentTarget{}, false
	}
	target.on = on
	return target, true
}

// scanIdentifiers reads the dotted identifiers at the start of text and returns
// the remainder, which begins at the first space.
func scanIdentifiers(text string) ([]string, string, bool) {
	var parts []string
	for {
		name, next, _, ok := scanIdentifier(text, 0)
		if !ok {
			return nil, "", false
		}
		parts = append(parts, name)
		if next < len(text) && text[next] == '.' {
			text = text[next+1:]
			continue
		}
		return parts, strings.TrimSpace(text[next:]), true
	}
}

// commentTargetsSelected reports whether a COMMENT ON statement belongs to a
// selected relation. Its index and trigger comments do too: the synthesized create
// from metadata carries them.
func commentTargetsSelected(sql string, selected map[string]bool, oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata) bool {
	target, ok := parseCommentTarget(sql)
	if !ok {
		return false
	}
	switch target.kind {
	case "INDEX":
		if len(target.parts) != 2 {
			return false
		}
		// A create-only selected relation has its index only in the target.
		return indexNameOwner(oldMeta, target.parts[0], target.parts[1], selected) != "" ||
			indexNameOwner(newMeta, target.parts[0], target.parts[1], selected) != ""
	case "TRIGGER":
		if len(target.on) != 2 {
			return false
		}
		return selected[objectKey(target.on[0], target.on[1])]
	default:
		if len(target.parts) < 2 {
			return false
		}
		return selected[objectKey(target.parts[0], target.parts[1])]
	}
}

func indexOwnerFromSQL(sql string) (string, string) {
	index := indexOutsideQuotes(sql, " ON ")
	if index < 0 {
		return "", ""
	}
	rest := strings.TrimSpace(sql[index+len(" ON "):])
	if strings.HasPrefix(rest, "ONLY ") {
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "ONLY "))
	}
	schemaName, next, ok := quotedIdentifier(rest, 0)
	if !ok || next >= len(rest) || rest[next] != '.' {
		return "", ""
	}
	objectName, _, ok := quotedIdentifier(rest, next+1)
	if !ok {
		return "", ""
	}
	return schemaName, objectName
}

// scanIdentifier is quotedIdentifier plus whether the identifier was quoted.
func scanIdentifier(text string, start int) (string, int, bool, bool) {
	name, next, ok := quotedIdentifier(text, start)
	if !ok {
		return "", start, false, false
	}
	return name, next, start < len(text) && text[start] == '"', true
}

// indexOutsideQuotes is strings.Index for needle, skipping quoted identifiers, so
// an index named `"x ON y"` does not look like the owner clause.
func indexOutsideQuotes(text, needle string) int {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '"', '\'':
			i = closingQuote(text, i, text[i])
			continue
		case '$':
			if end, ok := dollarQuoteEnd(text, i); ok {
				i = end
				continue
			}
		case '/':
			if strings.HasPrefix(text[i:], "/*") {
				i = blockCommentEnd(text, i) - 1
				continue
			}
		case '-':
			if strings.HasPrefix(text[i:], "--") {
				if end := strings.IndexByte(text[i+2:], '\n'); end >= 0 {
					i += 2 + end
					continue
				}
				return -1
			}
		default:
		}
		if i+len(needle) <= len(text) && strings.EqualFold(text[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

func skipSQLWhitespace(text string, index int) int {
	for index < len(text) && (text[index] == ' ' || text[index] == '\t' || text[index] == '\n' || text[index] == '\r') {
		index++
	}
	return index
}

func matchingParenOutsideQuotes(text string, open int) (int, bool) {
	depth := 0
	for i := open; i < len(text); i++ {
		switch text[i] {
		case '"', '\'':
			i = closingQuote(text, i, text[i])
		case '$':
			if end, ok := dollarQuoteEnd(text, i); ok {
				i = end
			}
		case '/':
			if strings.HasPrefix(text[i:], "/*") {
				i = blockCommentEnd(text, i) - 1
			}
		case '-':
			if strings.HasPrefix(text[i:], "--") {
				if end := strings.IndexByte(text[i+2:], '\n'); end >= 0 {
					i += 2 + end
				} else {
					return 0, false
				}
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i, true
			}
		default:
		}
	}
	return 0, false
}

func indexOutsideQuotesKeyword(text, keyword string) int {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '"', '\'':
			i = closingQuote(text, i, text[i])
			continue
		case '$':
			if end, ok := dollarQuoteEnd(text, i); ok {
				i = end
				continue
			}
		case '/':
			if strings.HasPrefix(text[i:], "/*") {
				i = blockCommentEnd(text, i) - 1
				continue
			}
		case '-':
			if strings.HasPrefix(text[i:], "--") {
				if end := strings.IndexByte(text[i+2:], '\n'); end >= 0 {
					i += 2 + end
					continue
				}
				return -1
			}
		default:
		}
		if i+len(keyword) > len(text) || !strings.EqualFold(text[i:i+len(keyword)], keyword) {
			continue
		}
		if i > 0 {
			previous, _ := utf8.DecodeLastRuneInString(text[:i])
			if isIdentifierRune(previous) || previous == '.' {
				continue
			}
		}
		if i+len(keyword) < len(text) {
			next, _ := utf8.DecodeRuneInString(text[i+len(keyword):])
			if isIdentifierRune(next) {
				continue
			}
		}
		return i
	}
	return -1
}

func quotedIdentifier(text string, start int) (string, int, bool) {
	if start >= len(text) {
		return "", start, false
	}
	if text[start] == '"' {
		var b strings.Builder
		for i := start + 1; i < len(text); i++ {
			if text[i] != '"' {
				b.WriteByte(text[i])
				continue
			}
			if i+1 < len(text) && text[i+1] == '"' {
				b.WriteByte('"')
				i++
				continue
			}
			return b.String(), i + 1, true
		}
		return "", start, false
	}
	end := start
	for end < len(text) {
		r, size := utf8.DecodeRuneInString(text[end:])
		if r == utf8.RuneError && size == 1 {
			break
		}
		if !isIdentifierRune(r) {
			break
		}
		end += size
	}
	if end == start {
		return "", start, false
	}
	return text[start:end], end, true
}

func indexNameOwner(meta *metadatapb.DatabaseSchemaMetadata, schemaName, indexName string, selected map[string]bool) string {
	owners := indexNameOwners(meta, schemaName, indexName)
	if len(owners) != 1 || !selected[owners[0]] {
		return ""
	}
	return owners[0]
}

// indexNameOwners returns the relations of a schema that own an index name.
// CockroachDB allows the same name on several, unlike PostgreSQL.
func indexNameOwners(meta *metadatapb.DatabaseSchemaMetadata, schemaName, indexName string) []string {
	schema := schemaByName(meta, schemaName)
	if schema == nil {
		return nil
	}
	var owners []string
	add := func(name string, indexes []*metadatapb.IndexMetadata) {
		for _, index := range indexes {
			if index.GetName() == indexName {
				owners = append(owners, objectKey(schemaName, name))
				return
			}
		}
	}
	for _, table := range schema.GetTables() {
		add(table.GetName(), table.GetIndexes())
	}
	// A partition keeps its metadata under its parent table, which can live in
	// another schema.
	for _, parent := range meta.GetSchemas() {
		for _, table := range parent.GetTables() {
			forEachPartitionWithSchema(table.GetPartitions(), parent.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
				if partitionSchema != schemaName {
					return
				}
				add(partition.GetName(), partition.GetIndexes())
			})
		}
	}
	for _, view := range schema.GetMaterializedViews() {
		add(view.GetName(), view.GetIndexes())
	}
	return owners
}

func unionKeys(left, right []string) []string {
	seen := make(map[string]bool, len(left)+len(right))
	keys := make([]string, 0, len(left)+len(right))
	for _, key := range append(left, right...) {
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}

func dependencyKeys(dependencies []*metadatapb.DependencyColumn) []string {
	keys := make([]string, 0, len(dependencies))
	for _, dependency := range dependencies {
		keys = append(keys, objectKey(dependency.GetSchema(), dependency.GetTable()))
	}
	return keys
}

func reportKeySchemaName(key string, knownSchemas map[string]bool) string {
	if index := strings.IndexByte(key, ':'); index >= 0 {
		key = key[index+1:]
	}
	if knownSchemas[key] {
		return key
	}
	best := ""
	for schema := range knownSchemas {
		if len(schema) > len(best) && strings.HasPrefix(key, schema+".") {
			best = schema
		}
	}
	if best != "" {
		return best
	}
	schemaName, _, _ := strings.Cut(key, ".")
	return schemaName
}

func isSkippedReportKey(key string, skipSchemas, knownSchemas map[string]bool) bool {
	if len(skipSchemas) == 0 || strings.HasPrefix(key, "ext:") || strings.HasPrefix(key, "evtrig:") {
		return false
	}
	return skipSchemas[reportKeySchemaName(key, knownSchemas)]
}

func reportedRelKey(key string) string {
	schemaName, objectName := splitObjectKey(key)
	return "rel:" + schemaName + "." + objectName
}

func objectKey(schemaName, objectName string) string {
	return schemaName + "\x00" + objectName
}

func splitObjectKey(key string) (string, string) {
	schemaName, objectName, _ := strings.Cut(key, "\x00")
	return schemaName, objectName
}

// restoreOrder puts each restore item after the selected items it depends on,
// so drops run in reverse and creates in dependency order.
type restoreItem struct {
	key, dropSQL, createSQL string
	oldDeps, newDeps        []string
	drop, create            bool
}

func restoreOrder(items []restoreItem, deps func(restoreItem) []string) []int {
	selected := make(map[string]int, len(items))
	for i, item := range items {
		selected[item.key] = i
	}
	indegree := make([]int, len(items))
	dependents := make([][]int, len(items))
	for i, item := range items {
		seen := make(map[int]bool)
		for _, dep := range deps(item) {
			j, ok := selected[dep]
			if !ok || j == i || seen[j] {
				continue
			}
			seen[j] = true
			indegree[i]++
			dependents[j] = append(dependents[j], i)
		}
	}
	var ready []int
	for i := range items {
		if indegree[i] == 0 {
			ready = append(ready, i)
		}
	}
	order := make([]int, 0, len(items))
	for len(ready) > 0 {
		slices.Sort(ready)
		index := ready[0]
		ready = ready[1:]
		order = append(order, index)
		for _, dependent := range dependents[index] {
			indegree[dependent]--
			if indegree[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
	}
	for i := range items {
		if len(order) == len(items) {
			break
		}
		found := false
		for _, placed := range order {
			if placed == i {
				found = true
				break
			}
		}
		if !found {
			order = append(order, i)
		}
	}
	return order
}

func trimDefinition(sql string) string {
	return strings.TrimRight(strings.TrimSpace(sql), "; \t\n\r")
}

type affectedColumnSet map[string]map[string]bool

func affectedTableColumns(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, skipSchemas map[string]bool) affectedColumnSet {
	affected := make(affectedColumnSet)
	for _, schema := range oldMeta.GetSchemas() {
		if skipSchemas[schema.GetName()] {
			continue
		}
		newSchema := schemaByName(newMeta, schema.GetName())
		for _, table := range schema.GetTables() {
			newTable := tableByName(newSchema, table.GetName())
			if newSchema == nil || newTable == nil {
				// A removed table drops every column, so every dependency on it is
				// affected. Partitions inherit the parent's columns.
				markAffected(affected, objectKey(schema.GetName(), table.GetName()))
				forEachPartitionWithSchema(table.GetPartitions(), schema.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
					markAffected(affected, objectKey(partitionSchema, partition.GetName()))
				})
				for _, column := range table.GetColumns() {
					markAffectedColumn(affected, schema.GetName(), table.GetName(), column.GetName())
					markAffectedPartitionColumn(affected, schema.GetName(), table.GetPartitions(), column.GetName())
				}
				continue
			}
			for _, column := range table.GetColumns() {
				newColumn := columnByName(newTable, column.GetName())
				// A dependent view sees a column's type and collation. Its other
				// properties (default, nullability, comment, position, identity and
				// generation) are altered in place without changing the view's
				// definition, so they are deliberately not treated as affecting it.
				if newColumn != nil && newColumn.GetType() == column.GetType() &&
					newColumn.GetCollation() == column.GetCollation() &&
					newColumn.GetCollationSchema() == column.GetCollationSchema() {
					continue
				}
				markAffectedColumn(affected, schema.GetName(), table.GetName(), column.GetName())
				markAffectedPartitionColumn(affected, schema.GetName(), table.GetPartitions(), column.GetName())
			}
		}
	}
	return affected
}

func markAffected(affected affectedColumnSet, key string) {
	if affected[key] == nil {
		affected[key] = make(map[string]bool)
	}
}

func markAffectedColumn(affected affectedColumnSet, schemaName, tableName, columnName string) {
	key := objectKey(schemaName, tableName)
	markAffected(affected, key)
	affected[key][columnName] = true
}

// markAffectedPartitionColumn records an inherited column change on each
// partition's own relation key, which is what DependencyColumns may name.
func markAffectedPartitionColumn(affected affectedColumnSet, parentSchema string, partitions []*metadatapb.TablePartitionMetadata, columnName string) {
	forEachPartitionWithSchema(partitions, parentSchema, func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
		markAffectedColumn(affected, partitionSchema, partition.GetName(), columnName)
	})
}

// markDroppedSchemaAffected marks the dropped schema's own relations and every
// partition whose effective schema is the dropped schema, wherever its parent
// table lives.
func markDroppedSchemaAffected(affected affectedColumnSet, meta *metadatapb.DatabaseSchemaMetadata, schemaName string) {
	markSchemaRelationsAffected(affected, schemaByName(meta, schemaName))
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			forEachPartitionWithSchema(table.GetPartitions(), schema.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
				if partitionSchema == schemaName {
					markAffected(affected, objectKey(partitionSchema, partition.GetName()))
				}
			})
		}
	}
}

// markSchemaRelationsAffected marks every relation in a removed schema, whose
// DROP SCHEMA ... CASCADE can remove retained dependents without an individual
// relation drop op.
func markSchemaRelationsAffected(affected affectedColumnSet, schema *metadatapb.SchemaMetadata) {
	if schema == nil {
		return
	}
	for _, table := range schema.GetTables() {
		markAffected(affected, objectKey(schema.GetName(), table.GetName()))
		forEachPartitionWithSchema(table.GetPartitions(), schema.GetName(), func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
			markAffected(affected, objectKey(partitionSchema, partition.GetName()))
		})
	}
	for _, view := range schema.GetViews() {
		markAffected(affected, objectKey(schema.GetName(), view.GetName()))
	}
	for _, view := range schema.GetMaterializedViews() {
		markAffected(affected, objectKey(schema.GetName(), view.GetName()))
	}
	for _, sequence := range schema.GetSequences() {
		markAffected(affected, objectKey(schema.GetName(), sequence.GetName()))
	}
}

func dependsOnAffectedColumn(dependencies []*metadatapb.DependencyColumn, affected affectedColumnSet) bool {
	for _, dependency := range dependencies {
		columns, ok := affected[objectKey(dependency.GetSchema(), dependency.GetTable())]
		if !ok {
			continue
		}
		if dependency.GetColumn() == "" || len(columns) == 0 || columns[dependency.GetColumn()] {
			return true
		}
	}
	return false
}

func schemaByName(meta *metadatapb.DatabaseSchemaMetadata, name string) *metadatapb.SchemaMetadata {
	for _, schema := range meta.GetSchemas() {
		if schema.GetName() == name {
			return schema
		}
	}
	return nil
}

func tableByName(schema *metadatapb.SchemaMetadata, name string) *metadatapb.TableMetadata {
	for _, table := range schema.GetTables() {
		if table.GetName() == name {
			return table
		}
	}
	return nil
}

func columnByName(table *metadatapb.TableMetadata, name string) *metadatapb.ColumnMetadata {
	for _, column := range table.GetColumns() {
		if column.GetName() == name {
			return column
		}
	}
	return nil
}

func viewByName(schema *metadatapb.SchemaMetadata, name string) *metadatapb.ViewMetadata {
	for _, view := range schema.GetViews() {
		if view.GetName() == name {
			return view
		}
	}
	return nil
}

func materializedViewByName(schema *metadatapb.SchemaMetadata, name string) *metadatapb.MaterializedViewMetadata {
	for _, view := range schema.GetMaterializedViews() {
		if view.GetName() == name {
			return view
		}
	}
	return nil
}

// withIdentityColumns sets the identity flag a CockroachDB snapshot leaves off.
// Its sync records identityGeneration but not isIdentity, while the catalog only
// installs an identity column when isIdentity is set; without this, a migration
// creates an ordinary NOT NULL column and loses generation.
func withIdentityColumns(meta *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	out := proto.CloneOf(meta)
	for _, schema := range out.GetSchemas() {
		for _, table := range schema.GetTables() {
			markIdentityColumns(table.GetColumns())
		}
	}
	return out
}

func markIdentityColumns(columns []*metadatapb.ColumnMetadata) {
	for _, column := range columns {
		if column.GetIdentityGeneration() != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
			column.IsIdentity = true
		}
	}
}

// restoreRecreatedViewComments reapplies a view's stored comment after the plan
// recreates it because a dependency changed. The catalog only diffs comments
// that changed, so the recreation silently dropped an unchanged one.
func restoreRecreatedViewComments(plan *MigrationPlan, meta *metadatapb.DatabaseSchemaMetadata) {
	commented := make(map[string]bool)
	commentedTargets := make(map[string]bool)
	for _, op := range plan.Ops {
		switch {
		case op.Type == OpComment:
			if target, ok := parseCommentTarget(op.SQL); ok {
				if (target.kind == "VIEW" || target.kind == "MATERIALIZED VIEW") && len(target.parts) == 2 {
					commented[objectKey(target.parts[0], target.parts[1])] = true
				}
			} else if op.SchemaName != "" {
				commented[objectKey(op.SchemaName, op.ObjectName)] = true
			} else {
				commented[op.ObjectName] = true
			}
			if target, _, ok := strings.Cut(op.SQL, " IS "); ok {
				commentedTargets[target] = true
			}
		case op.Type == OpCreateView && strings.Contains(op.SQL, "COMMENT ON"):
			commented[objectKey(op.SchemaName, op.ObjectName)] = true
			for _, stmtSQL := range strings.Split(op.SQL, ";\n") {
				stmtSQL = strings.TrimSpace(stmtSQL)
				if strings.HasPrefix(stmtSQL, "COMMENT ON ") {
					if target, _, ok := strings.Cut(stmtSQL, " IS "); ok {
						commentedTargets[target] = true
					}
				}
			}
		default:
		}
	}
	for _, schema := range meta.GetSchemas() {
		for _, view := range schema.GetViews() {
			key := objectKey(schema.GetName(), view.GetName())
			if !planCreatesObject(plan, key) {
				continue
			}
			sql := fmt.Sprintf("COMMENT ON VIEW %s IS %s", quoteQualified(schema.GetName(), view.GetName()), quoteLiteral(view.GetComment()))
			target, _, _ := strings.Cut(sql, " IS ")
			if view.GetComment() != "" && !commented[key] && !commentedTargets[target] {
				plan.Ops = append(plan.Ops, MigrationOp{
					Type:          OpComment,
					SchemaName:    schema.GetName(),
					ObjectName:    key,
					SQL:           sql,
					Transactional: true,
					Phase:         PhaseMain,
					ObjType:       'r',
				})
			}
			for _, col := range view.GetColumns() {
				if col.GetComment() == "" {
					continue
				}
				colSQL := fmt.Sprintf("COMMENT ON COLUMN %s.%s IS %s", quoteQualified(schema.GetName(), view.GetName()), quoteIdentAlways(col.GetName()), quoteLiteral(col.GetComment()))
				colTarget, _, _ := strings.Cut(colSQL, " IS ")
				if commentedTargets[colTarget] {
					continue
				}
				commentedTargets[colTarget] = true
				plan.Ops = append(plan.Ops, MigrationOp{
					Type:          OpComment,
					SchemaName:    schema.GetName(),
					ObjectName:    key,
					SQL:           colSQL,
					Transactional: true,
					Phase:         PhaseMain,
					ObjType:       'r',
				})
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			key := objectKey(schema.GetName(), view.GetName())
			sql := fmt.Sprintf("COMMENT ON MATERIALIZED VIEW %s IS %s", quoteQualified(schema.GetName(), view.GetName()), quoteLiteral(view.GetComment()))
			target, _, _ := strings.Cut(sql, " IS ")
			if view.GetComment() != "" && !commented[key] && !commentedTargets[target] && planCreatesObject(plan, key) {
				plan.Ops = append(plan.Ops, MigrationOp{
					Type:          OpComment,
					SchemaName:    schema.GetName(),
					ObjectName:    key,
					SQL:           sql,
					Transactional: true,
					Phase:         PhaseMain,
					ObjType:       'r',
				})
			}
		}
	}
}

func commentValueSQL(text string) string {
	if text == "" {
		return "NULL"
	}
	return quoteLiteral(text)
}

func unloadedCommentOps(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, skipSchemas map[string]bool) []MigrationOp {
	type unloadedCommentKey struct {
		objType  byte
		schema   string
		relation string
		name     string
	}
	collect := func(meta *metadatapb.DatabaseSchemaMetadata) map[unloadedCommentKey]string {
		out := make(map[unloadedCommentKey]string)
		for _, s := range meta.GetSchemas() {
			schemaName := s.GetName()
			if schemaName == "" || skipSchemas[schemaName] {
				continue
			}
			for _, col := range s.GetCollations() {
				out[unloadedCommentKey{objType: 'c', schema: schemaName, name: col.GetName()}] = col.GetComment()
			}
			for _, rt := range s.GetRangeTypes() {
				out[unloadedCommentKey{objType: 't', schema: schemaName, name: rt.GetName()}] = rt.GetComment()
			}
			collectTriggers := func(relName string, triggers []*metadatapb.TriggerMetadata) {
				for _, tr := range triggers {
					out[unloadedCommentKey{objType: 'g', schema: schemaName, relation: relName, name: tr.GetName()}] = tr.GetComment()
				}
			}
			for _, t := range s.GetTables() {
				collectTriggers(t.GetName(), t.GetTriggers())
			}
			for _, ext := range s.GetExternalTables() {
				collectTriggers(ext.GetName(), ext.GetTriggers())
				for _, chk := range ext.GetCheckConstraints() {
					out[unloadedCommentKey{objType: 'C', schema: schemaName, relation: ext.GetName(), name: chk.GetName()}] = chk.GetComment()
				}
			}
			for _, v := range s.GetViews() {
				collectTriggers(v.GetName(), v.GetTriggers())
			}
			for _, mv := range s.GetMaterializedViews() {
				collectTriggers(mv.GetName(), mv.GetTriggers())
			}
		}
		for _, et := range meta.GetEventTriggers() {
			out[unloadedCommentKey{objType: 'E', name: et.GetName()}] = et.GetComment()
		}
		return out
	}

	oldComments := collect(oldMeta)
	newComments := collect(newMeta)
	var keys []unloadedCommentKey
	for k, newComment := range newComments {
		oldComment, existed := oldComments[k]
		if !existed || oldComment == newComment {
			continue
		}
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b unloadedCommentKey) int {
		if a.objType != b.objType {
			return int(a.objType) - int(b.objType)
		}
		if a.schema != b.schema {
			return strings.Compare(a.schema, b.schema)
		}
		if a.relation != b.relation {
			return strings.Compare(a.relation, b.relation)
		}
		return strings.Compare(a.name, b.name)
	})

	ops := make([]MigrationOp, 0, len(keys))
	for _, k := range keys {
		newComment := newComments[k]
		switch k.objType {
		case 'c':
			ops = append(ops, MigrationOp{
				Type:          OpComment,
				SchemaName:    k.schema,
				ObjectName:    k.schema + "." + k.name,
				SQL:           fmt.Sprintf("COMMENT ON COLLATION %s IS %s", quoteQualified(k.schema, k.name), commentValueSQL(newComment)),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       'c',
				Priority:      PriorityMetadata,
			})
		case 't':
			ops = append(ops, MigrationOp{
				Type:          OpComment,
				SchemaName:    k.schema,
				ObjectName:    k.schema + "." + k.name,
				SQL:           fmt.Sprintf("COMMENT ON TYPE %s IS %s", quoteQualified(k.schema, k.name), commentValueSQL(newComment)),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       't',
				Priority:      PriorityMetadata,
			})
		case 'g':
			ops = append(ops, MigrationOp{
				Type:          OpComment,
				SchemaName:    k.schema,
				ObjectName:    k.schema + "." + k.relation + "." + k.name,
				ParentObject:  k.relation,
				SQL:           fmt.Sprintf("COMMENT ON TRIGGER %s ON %s IS %s", quoteIdentAlways(k.name), quoteQualified(k.schema, k.relation), commentValueSQL(newComment)),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       'g',
				Priority:      PriorityMetadata,
			})
		case 'C':
			ops = append(ops, MigrationOp{
				Type:          OpComment,
				SchemaName:    k.schema,
				ObjectName:    k.schema + "." + k.relation + "." + k.name,
				ParentObject:  k.relation,
				SQL:           fmt.Sprintf("COMMENT ON CONSTRAINT %s ON %s IS %s", quoteIdentAlways(k.name), quoteQualified(k.schema, k.relation), commentValueSQL(newComment)),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       'c',
				Priority:      PriorityMetadata,
			})
		case 'E':
			ops = append(ops, MigrationOp{
				Type:          OpComment,
				ObjectName:    k.name,
				SQL:           fmt.Sprintf("COMMENT ON EVENT TRIGGER %s IS %s", quoteIdentAlways(k.name), commentValueSQL(newComment)),
				Transactional: true,
				Phase:         PhaseMain,
				ObjType:       'E',
				Priority:      PriorityMetadata,
			})
		}
	}
	return ops
}

func databaseOwnerAlterOps(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata) []MigrationOp {
	if oldMeta == nil || newMeta == nil {
		return nil
	}
	dbName := newMeta.GetName()
	if oldMeta.GetName() == "" || dbName == "" || oldMeta.GetName() != dbName {
		return nil
	}
	oldOwner, newOwner := oldMeta.GetOwner(), newMeta.GetOwner()
	if newOwner == "" || oldOwner == newOwner {
		return nil
	}
	return []MigrationOp{{
		Type:          OpAlterDatabase,
		ObjectName:    dbName,
		SQL:           fmt.Sprintf("ALTER DATABASE %s OWNER TO %s", quoteIdentifier(dbName), quoteIdentifier(newOwner)),
		Transactional: true,
		Phase:         PhaseMain,
		ObjType:       'd',
		Priority:      PrioritySchema,
	}}
}

func appendUnloadedCommentOps(plan *MigrationPlan, extraOps []MigrationOp) {
	if len(extraOps) == 0 {
		return
	}
	commentedTargets := make(map[string]bool)
	for _, op := range plan.Ops {
		for _, stmtSQL := range strings.Split(op.SQL, ";\n") {
			stmtSQL = strings.TrimSpace(stmtSQL)
			if strings.HasPrefix(stmtSQL, "COMMENT ON ") {
				if target, _, ok := strings.Cut(stmtSQL, " IS "); ok {
					commentedTargets[target] = true
				}
			}
		}
	}
	for _, op := range extraOps {
		target, _, _ := strings.Cut(op.SQL, " IS ")
		if commentedTargets[target] {
			continue
		}
		if op.ObjType == 'g' && !planCreatesObject(plan, objectKey(op.SchemaName, op.ParentObject)) && planDropsObject(plan, objectKey(op.SchemaName, op.ParentObject)) {
			continue
		}
		commentedTargets[target] = true
		plan.Ops = append(plan.Ops, op)
	}
}

func planDropsObject(plan *MigrationPlan, key string) bool {
	for _, op := range plan.Ops {
		switch op.Type {
		case OpDropTable, OpDropView, OpDropType:
			if objectKey(op.SchemaName, op.ObjectName) == key {
				return true
			}
		default:
		}
	}
	return false
}

func planCreatesObject(plan *MigrationPlan, key string) bool {
	for _, op := range plan.Ops {
		switch op.Type {
		case OpCreateTable, OpCreateView, OpCreateType:
			if objectKey(op.SchemaName, op.ObjectName) == key {
				return true
			}
		default:
		}
	}
	return false
}

func quoteQualified(schema, name string) string {
	return quoteIdentAlways(schema) + "." + quoteIdentAlways(name)
}

// unloadableChanges returns an error naming each object that either load could
// not install as defined and that the migration would have to write. An object
// only the source has is dropped, and a drop needs no parsed definition; that
// covers a stand-in and an object the catalog left out but can still drop from
// metadata (sourceDrops).
func unloadableChanges(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, sourceDrops map[string]MigrationOp, skipSchemas map[string]bool, reports ...*LoadMetadataReport) error {
	reasons := make(map[string]error)
	standIns := make(map[string]bool)
	for _, report := range reports {
		for key, err := range report.Degraded {
			if _, seen := reasons[key]; !seen {
				reasons[key] = err
			}
			standIns[key] = true
		}
		for key, err := range report.Missing {
			if _, seen := reasons[key]; !seen {
				reasons[key] = err
			}
		}
	}
	if len(reasons) == 0 {
		return nil
	}
	oldObjects, oldParents := snapshotObjectsWithParents(oldMeta)
	newObjects, _ := snapshotObjectsWithParents(newMeta)
	knownSchemas := make(map[string]bool, len(skipSchemas))
	for s := range skipSchemas {
		knownSchemas[s] = true
	}
	for _, meta := range []*metadatapb.DatabaseSchemaMetadata{oldMeta, newMeta} {
		for _, s := range meta.GetSchemas() {
			if name := s.GetName(); name != "" {
				knownSchemas[name] = true
			}
		}
	}
	var changed []string
	for key, err := range reasons {
		if isSkippedReportKey(key, skipSchemas, knownSchemas) {
			continue
		}
		if newObjects[key] == nil && (standIns[key] || sourceDrops[key].Type != "" || (oldParents[key] != "" && newObjects[oldParents[key]] == nil)) {
			continue
		}
		// An extension's member changes only with its extension, which the
		// migration creates or drops, so a bundled script's missing member is moot.
		if extensionMember(oldObjects[key], newObjects[key]) {
			continue
		}
		if !proto.Equal(oldObjects[key], newObjects[key]) {
			changed = append(changed, key+": "+err.Error())
		}
	}
	if len(changed) == 0 {
		return nil
	}
	slices.Sort(changed)
	return fmt.Errorf("cannot generate a migration for objects whose definitions could not be loaded: %s", strings.Join(changed, "; "))
}

// extensionMember reports whether each side that has the object marks it as
// an extension's.
func extensionMember(sides ...proto.Message) bool {
	member := false
	for _, m := range sides {
		if m == nil {
			continue
		}
		o, ok := m.(interface{ GetSkipDump() bool })
		if !ok || !o.GetSkipDump() {
			return false
		}
		member = true
	}
	return member
}

func snapshotObjects(meta *metadatapb.DatabaseSchemaMetadata) map[string]proto.Message {
	objects, _ := snapshotObjectsWithParents(meta)
	return objects
}

func triggerStructuralProto(tr *metadatapb.TriggerMetadata) *metadatapb.TriggerMetadata {
	if tr == nil {
		return nil
	}
	cp := proto.CloneOf(tr)
	cp.Comment = ""
	return cp
}

func eventTriggerStructuralProto(et *metadatapb.EventTriggerMetadata) *metadatapb.EventTriggerMetadata {
	if et == nil {
		return nil
	}
	cp := proto.CloneOf(et)
	cp.Comment = ""
	return cp
}

func snapshotObjectsWithParents(meta *metadatapb.DatabaseSchemaMetadata) (map[string]proto.Message, map[string]string) {
	objects := make(map[string]proto.Message)
	parents := make(map[string]string)
	for _, ext := range meta.GetExtensions() {
		objects["ext:"+ext.GetName()] = ext
	}
	for _, et := range meta.GetEventTriggers() {
		objects["evtrig:"+et.GetName()] = eventTriggerStructuralProto(et)
	}
	for _, s := range meta.GetSchemas() {
		schema := s.GetName()
		objects["schema:"+schema] = &metadatapb.SchemaMetadata{Name: schema, Owner: s.GetOwner(), Comment: s.GetComment()}
		qualified := func(name string) string { return schema + "." + name }
		addRelBehavior := func(relName string, triggers []*metadatapb.TriggerMetadata, rules []*metadatapb.RuleMetadata) {
			relKey := "rel:" + qualified(relName)
			for _, tr := range triggers {
				key := "trg:" + qualified(relName) + "." + tr.GetName()
				objects[key] = triggerStructuralProto(tr)
				parents[key] = relKey
			}
			for _, r := range rules {
				key := "rule:" + qualified(relName) + "." + r.GetName()
				objects[key] = r
				parents[key] = relKey
			}
		}
		for _, e := range s.GetEnumTypes() {
			objects["type:"+qualified(e.GetName())] = e
		}
		for _, ct := range s.GetCompositeTypes() {
			objects["type:"+qualified(ct.GetName())] = ct
		}
		for _, seq := range s.GetSequences() {
			objects["seq:"+qualified(seq.GetName())] = seq
		}
		for _, fn := range s.GetFunctions() {
			objects["func:"+qualified(fn.GetName())+"|"+routineIdentity(fn.GetSignature(), fn.GetDefinition())] = fn
		}
		for _, p := range s.GetProcedures() {
			objects["func:"+qualified(p.GetName())+"|"+routineIdentity(p.GetSignature(), p.GetDefinition())] = p
		}
		for _, v := range s.GetViews() {
			objects["rel:"+qualified(v.GetName())] = v
			var viewRules []*metadatapb.RuleMetadata
			for _, r := range v.GetRules() {
				if !isViewReturnRule(r) {
					viewRules = append(viewRules, r)
				}
			}
			addRelBehavior(v.GetName(), v.GetTriggers(), viewRules)
		}
		for _, mv := range s.GetMaterializedViews() {
			relKey := "rel:" + qualified(mv.GetName())
			objects[relKey] = mv
			for _, idx := range mv.GetIndexes() {
				idxKey := "idx:" + qualified(mv.GetName()) + "." + idx.GetName()
				objects[idxKey] = idx
				parents[idxKey] = relKey
			}
			addRelBehavior(mv.GetName(), mv.GetTriggers(), nil)
		}
		for _, t := range s.GetTables() {
			def := tableDefinition(t)
			relKey := "rel:" + qualified(t.GetName())
			objects[relKey] = def
			addTableParts(objects, parents, qualified(t.GetName()), relKey, def)
			addRelBehavior(t.GetName(), t.GetTriggers(), t.GetRules())
			for _, p := range t.GetPolicies() {
				key := "pol:" + qualified(t.GetName()) + "." + p.GetName()
				objects[key] = p
				parents[key] = relKey
			}
			forEachPartitionWithSchema(t.GetPartitions(), schema, func(p *metadatapb.TablePartitionMetadata, partitionSchema string) {
				partition := partitionSchema + "." + p.GetName()
				partKey := "rel:" + partition
				objects[partKey] = p
				for _, idx := range p.GetIndexes() {
					addIndexObjects(objects, parents, partition, partKey, idx)
				}
				for _, check := range p.GetCheckConstraints() {
					key := "con:" + partition + "." + check.GetName()
					objects[key] = check
					parents[key] = partKey
				}
				for _, exclude := range p.GetExcludeConstraints() {
					key := "con:" + partition + "." + exclude.GetName()
					objects[key] = exclude
					parents[key] = partKey
				}
			})
		}
	}
	return objects, parents
}

func routineArgs(signature, definition string) string {
	args := routineArgumentList(signature)
	if strings.TrimSpace(args) == "" {
		args = routineArgumentList(definition)
	}
	return args
}

func routineKey(schemaName, name, args string) string {
	return schemaName + "\x00" + name + "\x00" + normalizeRoutineArgs(args)
}

func normalizeRoutineArgs(args string) string {
	tokens := definitionTokens(args)
	var result strings.Builder
	previousWord := false
	for _, token := range tokens {
		if token.punct != 0 {
			result.WriteByte(token.punct)
			previousWord = false
			continue
		}
		if previousWord {
			result.WriteByte(' ')
		}
		if token.literal {
			result.WriteString(token.text)
			previousWord = true
			continue
		}
		if token.quoted {
			result.WriteByte('"')
			result.WriteString(strings.ReplaceAll(token.text, `"`, `""`))
			result.WriteByte('"')
		} else {
			result.WriteString(strings.ToLower(token.text))
		}
		previousWord = true
	}
	return result.String()
}

// routineIdentity distinguishes routine overloads, the way the load report does.
func routineIdentity(signature, definition string) string {
	if signature != "" {
		return signature
	}
	return definition
}

// sourceOnlyMissingDrops builds the drops for objects only the source snapshot has
// and the load left out entirely. The catalog never installed them, so it cannot
// diff their removal; their metadata still names them, and a drop needs no parsed
// definition.
func sourceOnlyMissingDrops(oldMeta, newMeta *metadatapb.DatabaseSchemaMetadata, reports ...*LoadMetadataReport) map[string]MigrationOp {
	missing := make(map[string]bool)
	for _, report := range reports {
		for key := range report.Missing {
			missing[key] = true
		}
	}
	drops := make(map[string]MigrationOp)
	if len(missing) == 0 {
		return drops
	}
	oldObjects, newObjects := snapshotObjects(oldMeta), snapshotObjects(newMeta)
	add := func(key string, op MigrationOp) {
		// DROP EXTENSION drops its members; the server refuses to drop one alone.
		if !missing[key] || newObjects[key] != nil || extensionMember(oldObjects[key]) {
			return
		}
		op.Phase = PhasePre
		drops[key] = op
	}
	addMissingIndexDrops := func(schemaName, owner string, indexes []*metadatapb.IndexMetadata) {
		if newObjects["rel:"+schemaName+"."+owner] == nil {
			return
		}
		for _, index := range indexes {
			key := "idx:" + schemaName + "." + owner + "." + index.GetName()
			if index.GetIsConstraint() {
				constraintName := index.GetName()
				if constraints := index.GetConstraints(); len(constraints) > 0 {
					constraintName = constraints[0].GetName()
				}
				key = "con:" + schemaName + "." + owner + "." + constraintName
				add(key, MigrationOp{
					Type:         OpDropConstraint,
					SchemaName:   schemaName,
					ObjectName:   constraintName,
					ParentObject: owner,
					SQL:          "ALTER TABLE " + quoteQualified(schemaName, owner) + " DROP CONSTRAINT " + quoteIdentAlways(constraintName),
					ObjType:      'c',
				})
				continue
			}
			add(key, MigrationOp{
				Type:       OpDropIndex,
				SchemaName: schemaName,
				ObjectName: index.GetName(),
				// IF EXISTS: the plan's own DROP COLUMN, which runs earlier,
				// already removes an index on that column.
				SQL:     "DROP INDEX IF EXISTS " + quoteQualified(schemaName, index.GetName()),
				ObjType: 'i',
			})
		}
	}
	addMissingConstraintDrops := func(schemaName, owner string, checks []*metadatapb.CheckConstraintMetadata, excludes []*metadatapb.ExcludeConstraintMetadata, foreignKeys []*metadatapb.ForeignKeyMetadata) {
		if newObjects["rel:"+schemaName+"."+owner] == nil {
			return
		}
		addConstraint := func(name string) {
			add("con:"+schemaName+"."+owner+"."+name, MigrationOp{
				Type:         OpDropConstraint,
				SchemaName:   schemaName,
				ObjectName:   name,
				ParentObject: owner,
				SQL:          "ALTER TABLE " + quoteQualified(schemaName, owner) + " DROP CONSTRAINT " + quoteIdentAlways(name),
				ObjType:      'c',
			})
		}
		for _, check := range checks {
			addConstraint(check.GetName())
		}
		for _, exclude := range excludes {
			addConstraint(exclude.GetName())
		}
		for _, foreignKey := range foreignKeys {
			addConstraint(foreignKey.GetName())
		}
	}
	addMissingTriggerDrops := func(schemaName, owner string, triggers []*metadatapb.TriggerMetadata) {
		if newObjects["rel:"+schemaName+"."+owner] == nil {
			return
		}
		for _, tr := range triggers {
			add("trg:"+schemaName+"."+owner+"."+tr.GetName(), MigrationOp{
				Type:         OpDropTrigger,
				SchemaName:   schemaName,
				ObjectName:   tr.GetName(),
				ParentObject: owner,
				SQL:          "DROP TRIGGER " + quoteIdentAlways(tr.GetName()) + " ON " + quoteQualified(schemaName, owner),
				ObjType:      'T',
			})
		}
	}
	addMissingRuleDrops := func(schemaName, owner string, rules []*metadatapb.RuleMetadata) {
		if newObjects["rel:"+schemaName+"."+owner] == nil {
			return
		}
		for _, r := range rules {
			add("rule:"+schemaName+"."+owner+"."+r.GetName(), MigrationOp{
				Type:         OpDropRule,
				SchemaName:   schemaName,
				ObjectName:   r.GetName(),
				ParentObject: owner,
				SQL:          "DROP RULE " + quoteIdentAlways(r.GetName()) + " ON " + quoteQualified(schemaName, owner),
				ObjType:      'R',
			})
		}
	}

	for _, et := range oldMeta.GetEventTriggers() {
		add("evtrig:"+et.GetName(), MigrationOp{
			Type:       OpDropEventTrigger,
			ObjectName: et.GetName(),
			SQL:        "DROP EVENT TRIGGER " + quoteIdentAlways(et.GetName()),
			ObjType:    'E',
		})
	}
	for _, extension := range oldMeta.GetExtensions() {
		add("ext:"+extension.GetName(), MigrationOp{
			Type:       OpDropExtension,
			ObjectName: extension.GetName(),
			SQL:        "DROP EXTENSION " + quoteIdentAlways(extension.GetName()),
		})
	}
	for _, schema := range oldMeta.GetSchemas() {
		schemaName := schema.GetName()
		qualified := func(name string) string { return schemaName + "." + name }
		for _, enum := range schema.GetEnumTypes() {
			add("type:"+qualified(enum.GetName()), MigrationOp{
				Type:       OpDropType,
				SchemaName: schemaName,
				ObjectName: enum.GetName(),
				SQL:        "DROP TYPE " + quoteQualified(schemaName, enum.GetName()),
			})
		}
		for _, composite := range schema.GetCompositeTypes() {
			add("type:"+qualified(composite.GetName()), MigrationOp{
				Type:       OpDropType,
				SchemaName: schemaName,
				ObjectName: composite.GetName(),
				SQL:        "DROP TYPE " + quoteQualified(schemaName, composite.GetName()),
			})
		}
		for _, sequence := range schema.GetSequences() {
			add("seq:"+qualified(sequence.GetName()), MigrationOp{
				Type:       OpDropSequence,
				SchemaName: schemaName,
				ObjectName: sequence.GetName(),
				SQL:        "DROP SEQUENCE " + quoteQualified(schemaName, sequence.GetName()),
			})
		}
		for _, function := range schema.GetFunctions() {
			key := "func:" + qualified(function.GetName()) + "|" + routineIdentity(function.GetSignature(), function.GetDefinition())
			// Sync can list a procedure among functions; the loader tells them
			// apart by the definition, and so does the drop.
			dropKind := "DROP FUNCTION "
			if isProcedureDefinition(function.GetDefinition()) {
				dropKind = "DROP PROCEDURE "
			}
			add(key, MigrationOp{
				Type:       OpDropFunction,
				SchemaName: schemaName,
				ObjectName: function.GetName(),
				SQL:        dropKind + quoteQualified(schemaName, function.GetName()) + routineDropArguments(function.GetSignature(), function.GetDefinition()),
				ObjType:    'f',
			})
		}
		for _, procedure := range schema.GetProcedures() {
			key := "func:" + qualified(procedure.GetName()) + "|" + routineIdentity(procedure.GetSignature(), procedure.GetDefinition())
			add(key, MigrationOp{
				Type:       OpDropFunction,
				SchemaName: schemaName,
				ObjectName: procedure.GetName(),
				SQL:        "DROP PROCEDURE " + quoteQualified(schemaName, procedure.GetName()) + routineDropArguments(procedure.GetSignature(), procedure.GetDefinition()),
				ObjType:    'f',
			})
		}
		for _, table := range schema.GetTables() {
			addMissingIndexDrops(schemaName, table.GetName(), table.GetIndexes())
			addMissingConstraintDrops(schemaName, table.GetName(), table.GetCheckConstraints(), table.GetExcludeConstraints(), table.GetForeignKeys())
			addMissingTriggerDrops(schemaName, table.GetName(), table.GetTriggers())
			addMissingRuleDrops(schemaName, table.GetName(), table.GetRules())
			forEachPartitionWithSchema(table.GetPartitions(), schemaName, func(partition *metadatapb.TablePartitionMetadata, partitionSchema string) {
				addMissingIndexDrops(partitionSchema, partition.GetName(), partition.GetIndexes())
				addMissingConstraintDrops(partitionSchema, partition.GetName(), partition.GetCheckConstraints(), partition.GetExcludeConstraints(), nil)
			})
		}
		for _, view := range schema.GetViews() {
			addMissingTriggerDrops(schemaName, view.GetName(), view.GetTriggers())
			var viewRules []*metadatapb.RuleMetadata
			for _, r := range view.GetRules() {
				if !isViewReturnRule(r) {
					viewRules = append(viewRules, r)
				}
			}
			addMissingRuleDrops(schemaName, view.GetName(), viewRules)
		}
		for _, view := range schema.GetMaterializedViews() {
			addMissingIndexDrops(schemaName, view.GetName(), view.GetIndexes())
			addMissingTriggerDrops(schemaName, view.GetName(), view.GetTriggers())
		}
	}
	return drops
}

// routineDropArguments is the parenthesized argument list a DROP accepts, which
// names the overload without repeating its name. A routine without one drops by
// name when its name is unique, as PostgreSQL allows.
func routineDropArguments(signature, definition string) string {
	for _, text := range []string{signature, definition} {
		if indexOutsideQuotes(text, "(") >= 0 {
			return "(" + routineArgumentList(text) + ")"
		}
	}
	return ""
}

// insertSourceOnlyDrops puts a routine or constraint drop before the catalog's
// own PhasePre drops, which may drop the type, table or referenced table it
// depends on, and other metadata-derived drops after them, so an index is gone
// before the column it names changes.
func insertSourceOnlyDrops(ops []MigrationOp, drops map[string]MigrationOp) []MigrationOp {
	if len(drops) == 0 {
		return ops
	}
	droppedSchemas := make(map[string]bool)
	for _, op := range ops {
		if op.Type == OpDropSchema {
			droppedSchemas[cmp.Or(op.ObjectName, op.SchemaName)] = true
		}
	}
	for key, drop := range drops {
		if droppedSchemas[drop.SchemaName] {
			delete(drops, key)
		}
	}
	if len(drops) == 0 {
		return ops
	}
	keys := make([]string, 0, len(drops))
	for key := range drops {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	early := make([]MigrationOp, 0, len(drops))
	late := make([]MigrationOp, 0, len(drops))
	for _, key := range keys {
		switch drops[key].Type {
		case OpDropFunction, OpDropConstraint, OpDropTrigger, OpDropRule, OpDropEventTrigger:
			early = append(early, drops[key])
		default:
			late = append(late, drops[key])
		}
	}
	at := 0
	for at < len(ops) && ops[at].Phase == PhasePre {
		at++
	}
	result := make([]MigrationOp, 0, len(ops)+len(early)+len(late))
	result = append(result, early...)
	result = append(result, ops[:at]...)
	result = append(result, late...)
	result = append(result, ops[at:]...)
	return result
}

func addIndexObjects(objects map[string]proto.Message, parents map[string]string, table, relKey string, idx *metadatapb.IndexMetadata) {
	idxKey := "idx:" + table + "." + idx.GetName()
	objects[idxKey] = idx
	conKey := "con:" + table + "." + idx.GetName()
	objects[conKey] = idx
	if parents != nil {
		parents[idxKey] = relKey
		parents[conKey] = relKey
	}
	if idx.GetIsConstraint() {
		constraintName := idx.GetName()
		if constraints := idx.GetConstraints(); len(constraints) > 0 {
			constraintName = constraints[0].GetName()
		}
		namedConKey := "con:" + table + "." + constraintName
		objects[namedConKey] = idx
		if parents != nil {
			parents[namedConKey] = relKey
		}
	}
}

// addTableParts indexes a table's indexes and constraints by their own metadata,
// so an unchanged unloadable object does not refuse an unrelated table change.
func addTableParts(objects map[string]proto.Message, parents map[string]string, table, relKey string, t *metadatapb.TableMetadata) {
	for _, idx := range t.GetIndexes() {
		addIndexObjects(objects, parents, table, relKey, idx)
	}
	for _, c := range t.GetCheckConstraints() {
		key := "con:" + table + "." + c.GetName()
		objects[key] = c
		if parents != nil {
			parents[key] = relKey
		}
	}
	for _, c := range t.GetExcludeConstraints() {
		key := "con:" + table + "." + c.GetName()
		objects[key] = c
		if parents != nil {
			parents[key] = relKey
		}
	}
	for _, fk := range t.GetForeignKeys() {
		key := "con:" + table + "." + fk.GetName()
		objects[key] = fk
		if parents != nil {
			parents[key] = relKey
		}
	}
}

func visitPartitionTree(partitions []*metadatapb.TablePartitionMetadata, f func(*metadatapb.TablePartitionMetadata)) {
	for _, p := range partitions {
		f(p)
		visitPartitionTree(p.GetSubpartitions(), f)
	}
}

// forEachPartitionWithSchema visits each partition and subpartition with its
// effective schema: its own, or its immediate parent's when unset.
func forEachPartitionWithSchema(partitions []*metadatapb.TablePartitionMetadata, parentSchema string, f func(*metadatapb.TablePartitionMetadata, string)) {
	for _, partition := range partitions {
		partitionSchema := partition.GetSchema()
		if partitionSchema == "" {
			partitionSchema = parentSchema
		}
		f(partition, partitionSchema)
		forEachPartitionWithSchema(partition.GetSubpartitions(), partitionSchema, f)
	}
}

// tableDefinition is t without the statistics sync records, which change with
// the data rather than the definition.
func tableDefinition(t *metadatapb.TableMetadata) *metadatapb.TableMetadata {
	t = proto.CloneOf(t)
	t.RowCount, t.DataSize, t.IndexSize, t.DataFree = 0, 0, 0, 0
	return t
}
