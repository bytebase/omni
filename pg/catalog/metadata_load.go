package catalog

import (
	"cmp"
	"container/heap"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/metadata"
	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// LoadMetadataOptions selects what LoadMetadata installs.
type LoadMetadataOptions struct {
	// Full also installs extensions, sequences, procedures, column defaults,
	// identity and generated columns, indexes, constraints, and comments: what
	// DDL simulation and Diff check against. Query analysis needs only
	// schemas, types, relations, and functions, and loads faster without the
	// rest.
	Full bool
}

// LoadMetadataReport lists the snapshot objects LoadMetadata could not install
// as the snapshot defines them. Keys are "schema:<schema>", "ext:<name>",
// "type:<schema>.<name>", "seq:<schema>.<name>", "rel:<schema>.<name>",
// "func:<schema>.<name>|<signature>", "idx:<schema>.<relation>.<name>", and
// "con:<schema>.<table>.<name>".
type LoadMetadataReport struct {
	// Degraded maps each object replaced by a text-typed stand-in to the error
	// its definition failed with.
	Degraded map[string]error
	// Missing maps each object the catalog has nothing for to the error that
	// left it out.
	Missing map[string]error
}

// LoadMetadata installs the objects of a Bytebase schema snapshot into c in
// dependency order. An object the snapshot marks skip_dump belongs to an
// extension, and Diff leaves it out. An object that fails to install does not
// stop the load: an enum, composite type, table, view, or materialized view is
// replaced by a stand-in with the same name and column names, all typed text,
// and a function by one with its declared parameters, result and attributes
// (or, when those do not install, one built from its signature that returns
// text), so the objects that depend on it still install as defined. Other
// kinds are left out.
//
// View bodies are analyzed as they install, so set the search path and session
// user before loading. The error is non-nil only when ctx is done.
func (c *Catalog) LoadMetadata(ctx context.Context, meta *metadata.DatabaseSchemaMetadata, opts LoadMetadataOptions) (*LoadMetadataReport, error) {
	report := &LoadMetadataReport{
		Degraded: make(map[string]error),
		Missing:  make(map[string]error),
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	c.snapshot = true
	c.installingSnapshot = true
	defer func() { c.installingSnapshot = false }()
	if meta.GetName() != "" {
		c.databaseName = meta.GetName()
	}
	if dbOwner := meta.GetOwner(); dbOwner != "" {
		dbKey := c.databaseName
		if dbKey == "" {
			dbKey = "\x00current"
		}
		c.databaseOwners[dbKey] = dbOwner
		c.roles[dbOwner] = true
	}
	if opts.Full {
		c.installForeignWrappersAndServers(meta)
	}
	for _, group := range orderMetadataObjects(collectMetadataObjects(meta, opts.Full), c.searchPath...) {
		if err := c.installGroup(ctx, group, opts.Full, report); err != nil {
			return report, err
		}
	}
	if opts.Full {
		c.linkForeignWrapperFuncDeps()
		c.validateInheritedChecks(meta)
		c.restoreDomainExpressions(meta)
		c.installMetadataPolicies(meta, report)
		c.installMetadataComments(meta)
	}
	return report, nil
}

// installMetadataPolicies creates the tables' policies once every object their
// expressions can read exists, and reports each it cannot create as missing.
func (c *Catalog) installMetadataPolicies(meta *metadata.DatabaseSchemaMetadata, report *LoadMetadataReport) {
	for _, s := range meta.GetSchemas() {
		for _, t := range s.GetTables() {
			for _, p := range t.GetPolicies() {
				key := "pol:" + s.GetName() + "." + t.GetName() + "." + p.GetName()
				stmt, err := parseStatement[*nodes.CreatePolicyStmt](policyDefinition(s.GetName(), t.GetName(), p))
				if err == nil {
					err = c.CreatePolicy(stmt)
				}
				if err != nil {
					report.Missing[key] = err
					continue
				}
				if p.GetComment() == "" {
					continue
				}
				if rel := c.GetRelation(s.GetName(), t.GetName()); rel != nil {
					for _, installed := range c.policiesByRel[rel.OID] {
						if installed.Name == p.GetName() {
							c.comments[commentKey{ObjType: 'p', ObjOID: installed.OID}] = p.GetComment()
						}
					}
				}
			}
		}
	}
}

func (c *Catalog) installForeignWrappersAndServers(meta *metadata.DatabaseSchemaMetadata) {
	for _, fdw := range meta.GetForeignDataWrappers() {
		if fdw.GetName() == "" || c.fdws[fdw.GetName()] != nil {
			continue
		}
		c.fdws[fdw.GetName()] = &ForeignDataWrapper{
			OID:       c.oidGen.Next(),
			Name:      fdw.GetName(),
			Handler:   fdw.GetHandler(),
			Validator: fdw.GetValidator(),
			Options:   slices.Clone(fdw.GetOptions()),
		}
	}
	for _, srv := range meta.GetForeignServers() {
		if srv.GetName() == "" || c.foreignServers[srv.GetName()] != nil {
			continue
		}
		fs := &ForeignServer{
			OID:     c.oidGen.Next(),
			Name:    srv.GetName(),
			FdwName: srv.GetFdw(),
			Options: slices.Clone(srv.GetOptions()),
		}
		if srv.Type != nil {
			t := *srv.Type
			fs.Type = &t
		}
		if srv.Version != nil {
			v := *srv.Version
			fs.Version = &v
		}
		c.foreignServers[srv.GetName()] = fs
	}
}

// --- Objects ---

// metadataObjectKind lists the kinds in the order they install where
// dependencies leave it open. Functions come before relations because
// CreateFunctionStmt does not analyze a body, while a default, an index
// expression, or a view body is analyzed as it installs and needs every
// function it calls. Sequences come before the defaults that draw from them,
// and constraints after the indexes an FK can reference.
type metadataObjectKind int

const (
	metadataSchema metadataObjectKind = iota
	metadataExtension
	metadataEnum
	metadataComposite
	metadataDomain
	metadataSequence
	metadataFunction
	metadataTable
	metadataView
	metadataMatView
	metadataIndex
	metadataConstraint
	metadataTrigger
)

// metadataObject is one install step. Every kind but a schema sets the metadata
// pointer matching it; a constraint sets one of fk, check, or exclude.
type metadataObject struct {
	kind   metadataObjectKind
	schema string
	name   string
	// parent is the relation an index or constraint belongs to.
	parent string

	schemaMeta *metadata.SchemaMetadata
	extension  *metadata.ExtensionMetadata
	enum       *metadata.EnumTypeMetadata
	composite  *metadata.CompositeTypeMetadata
	domain     *metadata.DomainMetadata
	sequence   *metadata.SequenceMetadata
	table      *metadata.TableMetadata
	external   *metadata.ExternalTableMetadata
	view       *metadata.ViewMetadata
	matView    *metadata.MaterializedViewMetadata
	function   *metadata.FunctionMetadata
	index      *metadata.IndexMetadata
	fk         *metadata.ForeignKeyMetadata
	check      *metadata.CheckConstraintMetadata
	exclude    *metadata.ExcludeConstraintMetadata
	trigger    *metadata.TriggerMetadata

	// procedure marks a function that is a procedure.
	procedure bool
	// skipDump marks an object that belongs to an extension.
	skipDump bool
	// createStmt is a function's parsed definition, or nil when the snapshot
	// has none that parses.
	createStmt *nodes.CreateFunctionStmt
	// domainStmt is a domain's CREATE DOMAIN, or nil with bodyErr saying why.
	domainStmt *nodes.CreateDomainStmt
	// triggerStmt is a trigger's parsed CREATE TRIGGER AST, or nil when bodyErr explains why.
	triggerStmt    *nodes.CreateTrigStmt
	triggerBodyErr error
	// body is a view's parsed query, or nil with bodyErr saying why.
	body    *nodes.SelectStmt
	bodyErr error
	// ownedSequences maps a table's columns to the sequences they own, which
	// install only with Full.
	ownedSequences map[string]*metadata.SequenceMetadata
	// partitionKey is a partitioned table's PARTITION BY clause, without the
	// keywords, as sync reports it: "RANGE (created_at)".
	partitionKey string
	// partitionOf names the table a partition belongs to, partitionParentSchema
	// is the schema that table lives in, and partitionBound is its FOR VALUES
	// or DEFAULT clause.
	partitionOf           string
	partitionParentSchema string
	partitionBound        string
	// parentIndexKey is the key of the partitioned table's index a
	// partition's index is attached to.
	parentIndexKey string
	// partition is the snapshot's entry for a partition, whose NOT NULL
	// constraints it records (setSnapshotPartitionNotNullConstraints).
	partition *metadata.TablePartitionMetadata
}

// key names the object in the dependency graph and the report.
func (o *metadataObject) key() string {
	switch o.kind {
	case metadataSchema:
		return "schema:" + o.schema
	case metadataExtension:
		return "ext:" + o.name
	case metadataEnum, metadataComposite, metadataDomain:
		return metadataTypeKey(o.schema, o.name)
	case metadataSequence:
		return metadataSequenceKey(o.schema, o.name)
	case metadataTable, metadataView, metadataMatView:
		return metadataRelationKey(o.schema, o.name)
	case metadataFunction:
		return "func:" + o.schema + "." + o.name + "|" + metadataFunctionIdentity(o.function)
	case metadataIndex:
		return "idx:" + o.schema + "." + o.parent + "." + o.name
	case metadataTrigger:
		return "trg:" + o.schema + "." + o.parent + "." + o.name
	default:
		return "con:" + o.schema + "." + o.parent + "." + o.name
	}
}

func metadataTypeKey(schema, name string) string     { return "type:" + schema + "." + name }
func metadataSequenceKey(schema, name string) string { return "seq:" + schema + "." + name }
func metadataRelationKey(schema, name string) string { return "rel:" + schema + "." + name }

// metadataFunctionIdentity distinguishes overloads. A snapshot synced before
// sync recorded signatures has none, so the definition stands in.
func metadataFunctionIdentity(fn *metadata.FunctionMetadata) string {
	if fn.GetSignature() != "" {
		return fn.GetSignature()
	}
	return fn.GetDefinition()
}

// compareMetadataObjects orders the objects dependencies leave unordered, by
// kind and then by name.
func compareMetadataObjects(a, b *metadataObject) int {
	return cmp.Or(
		cmp.Compare(a.kind, b.kind),
		cmp.Compare(a.schema, b.schema),
		cmp.Compare(a.name, b.name),
		cmp.Compare(a.parent, b.parent),
		cmp.Compare(metadataFunctionIdentity(a.function), metadataFunctionIdentity(b.function)),
	)
}

func isViewObject(o *metadataObject) bool {
	return o.kind == metadataView || o.kind == metadataMatView
}

// --- Collecting ---

func collectMetadataObjects(meta *metadata.DatabaseSchemaMetadata, full bool) []*metadataObject {
	var out []*metadataObject
	if full {
		for _, ext := range meta.GetExtensions() {
			if ext.GetName() != "" {
				out = append(out, &metadataObject{kind: metadataExtension, schema: ext.GetSchema(), name: ext.GetName(), extension: ext})
			}
		}
	}
	for _, s := range meta.GetSchemas() {
		if s.GetName() == "" {
			continue
		}
		schema := s.GetName()
		out = append(out, &metadataObject{kind: metadataSchema, schema: schema, name: schema, schemaMeta: s})
		owned, identity := sequenceOwners(s)
		for _, e := range s.GetEnumTypes() {
			out = append(out, &metadataObject{kind: metadataEnum, schema: schema, name: e.GetName(), enum: e, skipDump: e.GetSkipDump()})
		}
		for _, ct := range s.GetCompositeTypes() {
			out = append(out, &metadataObject{kind: metadataComposite, schema: schema, name: ct.GetName(), composite: ct, skipDump: ct.GetSkipDump()})
		}
		for _, d := range s.GetDomains() {
			stmt, err := metadataDomainStmt(schema, d)
			out = append(out, &metadataObject{kind: metadataDomain, schema: schema, name: d.GetName(), domain: d, domainStmt: stmt, bodyErr: err, skipDump: d.GetSkipDump()})
		}
		for _, t := range s.GetTables() {
			o := &metadataObject{kind: metadataTable, schema: schema, name: t.GetName(), table: t, skipDump: t.GetSkipDump()}
			if full {
				o.ownedSequences = owned[t.GetName()]
			}
			if len(t.GetPartitions()) > 0 {
				o.partitionKey = t.GetPartitions()[0].GetExpression()
			}
			out = append(out, o)
			out = appendPartitionTables(out, schema, t)
		}
		// Foreign tables install with relkind 'f' so ALTER FOREIGN TABLE and
		// walk-through option updates operate on their foreign metadata.
		for _, et := range s.GetExternalTables() {
			out = append(out, &metadataObject{
				kind:     metadataTable,
				schema:   schema,
				name:     et.GetName(),
				external: et,
				skipDump: et.GetSkipDump(),
				table: &metadata.TableMetadata{
					Name:             et.GetName(),
					Columns:          et.GetColumns(),
					CheckConstraints: et.GetCheckConstraints(),
				},
			})
		}
		for _, v := range s.GetViews() {
			body, err := parseSelect(v.GetDefinition())
			out = append(out, &metadataObject{kind: metadataView, schema: schema, name: v.GetName(), view: v, body: body, bodyErr: err, skipDump: v.GetSkipDump()})
		}
		for _, mv := range s.GetMaterializedViews() {
			body, err := parseSelect(mv.GetDefinition())
			out = append(out, &metadataObject{kind: metadataMatView, schema: schema, name: mv.GetName(), matView: mv, body: body, bodyErr: err, skipDump: mv.GetSkipDump()})
		}
		for _, fn := range s.GetFunctions() {
			// Procedures listed here wait for full, as the snapshot's own do.
			if o := functionObject(schema, fn, false); full || !o.procedure {
				o.skipDump = fn.GetSkipDump()
				out = append(out, o)
			}
		}
		if !full {
			continue
		}
		for _, seq := range s.GetSequences() {
			// An identity column creates its own sequence.
			if identity[seq.GetOwnerTable()+"\x00"+seq.GetOwnerColumn()] {
				continue
			}
			out = append(out, &metadataObject{kind: metadataSequence, schema: schema, name: seq.GetName(), sequence: seq, skipDump: seq.GetSkipDump()})
		}
		for _, p := range s.GetProcedures() {
			o := functionObject(schema, &metadata.FunctionMetadata{
				Name:       p.GetName(),
				Definition: p.GetDefinition(),
				Signature:  p.GetSignature(),
			}, true)
			o.skipDump = p.GetSkipDump()
			out = append(out, o)
		}
		for _, t := range s.GetTables() {
			// A table takes the checks it inherits with INHERITS.
			out = appendConstraintObjects(out, schema, t.GetName(), t.GetIndexes(), localChecks(t.GetCheckConstraints()), t.GetExcludeConstraints())
			for _, fk := range t.GetForeignKeys() {
				out = append(out, &metadataObject{kind: metadataConstraint, schema: schema, name: fk.GetName(), parent: t.GetName(), fk: fk})
			}
			out = appendPartitionConstraintObjects(out, schema, t.GetName(), t.GetPartitions())
		}
		for _, et := range s.GetExternalTables() {
			out = appendConstraintObjects(out, schema, et.GetName(), nil, et.GetCheckConstraints(), nil)
			for _, tr := range et.GetTriggers() {
				var trigStmt *nodes.CreateTrigStmt
				var bodyErr error
				if strings.TrimSpace(tr.GetBody()) == "" {
					bodyErr = errors.New("trigger has no body")
				} else {
					trigStmt, bodyErr = parseStatement[*nodes.CreateTrigStmt](TriggerStatement(schema, et.GetName(), tr))
				}
				out = append(out, &metadataObject{
					kind:           metadataTrigger,
					schema:         schema,
					name:           tr.GetName(),
					parent:         et.GetName(),
					trigger:        tr,
					triggerStmt:    trigStmt,
					triggerBodyErr: bodyErr,
					skipDump:       tr.GetSkipDump(),
				})
			}
		}
		for _, mv := range s.GetMaterializedViews() {
			out = appendIndexObjects(out, schema, mv.GetName(), mv.GetIndexes())
		}
	}
	return out
}

// appendPartitionTables adds t's partitions and their subpartitions. Each
// installs as PARTITION OF its parent, which gives it the parent's columns;
// the columns recorded here serve its stand-in. A partition's own partition
// key is the expression its subpartitions report. A snapshot without the key
// or the bound leaves the partition a plain table.
func appendPartitionTables(out []*metadataObject, schema string, t *metadata.TableMetadata) []*metadataObject {
	if len(t.GetPartitions()) == 0 {
		return out
	}
	columns := make([]*metadata.ColumnMetadata, 0, len(t.GetColumns()))
	for _, col := range t.GetColumns() {
		columns = append(columns, &metadata.ColumnMetadata{Name: col.GetName(), Type: col.GetType(), Nullable: col.GetNullable(), Collation: col.GetCollation()})
	}
	var walk func(parentSchema, parent string, partitions []*metadata.TablePartitionMetadata)
	walk = func(parentSchema, parent string, partitions []*metadata.TablePartitionMetadata) {
		for _, p := range partitions {
			partitionSchema := partitionSchemaName(parentSchema, p)
			o := &metadataObject{
				kind:      metadataTable,
				schema:    partitionSchema,
				name:      p.GetName(),
				table:     &metadata.TableMetadata{Name: p.GetName(), Owner: t.GetOwner(), Columns: columns, StorageParameters: p.GetStorageParameters()},
				partition: p,
			}
			if p.GetExpression() != "" && p.GetValue() != "" {
				o.partitionOf, o.partitionParentSchema, o.partitionBound = parent, parentSchema, p.GetValue()
				if len(p.GetSubpartitions()) > 0 {
					o.partitionKey = p.GetSubpartitions()[0].GetExpression()
				}
			}
			out = append(out, o)
			walk(partitionSchema, p.GetName(), p.GetSubpartitions())
		}
	}
	walk(schema, t.GetName(), t.GetPartitions())
	return out
}

// partitionSchemaName is the schema a partition lives in. A snapshot that
// predates the field leaves it empty, and the partition then lives beside its
// parent.
func partitionSchemaName(parent string, p *metadata.TablePartitionMetadata) string {
	return cmp.Or(p.GetSchema(), parent)
}

// forEachPartition calls f for each of t's partitions and their subpartitions,
// with the schema each one resolves to: a partition that names no schema lives
// beside its immediate parent.
func forEachPartition(schema string, t *metadata.TableMetadata, f func(schema string, p *metadata.TablePartitionMetadata)) {
	var walk func(parent string, partitions []*metadata.TablePartitionMetadata)
	walk = func(parent string, partitions []*metadata.TablePartitionMetadata) {
		for _, p := range partitions {
			partitionSchema := partitionSchemaName(parent, p)
			f(partitionSchema, p)
			walk(partitionSchema, p.GetSubpartitions())
		}
	}
	walk(schema, t.GetPartitions())
}

// appendPartitionConstraintObjects adds the indexes and constraints of the
// partitions of parent and of their subpartitions. An index attached to its
// parent's waits for that index.
func appendPartitionConstraintObjects(out []*metadataObject, parentSchema, parent string, partitions []*metadata.TablePartitionMetadata) []*metadataObject {
	for _, p := range partitions {
		schema := partitionSchemaName(parentSchema, p)
		first := len(out)
		out = appendConstraintObjects(out, schema, p.GetName(), p.GetIndexes(), p.GetCheckConstraints(), p.GetExcludeConstraints())
		for _, o := range out[first:] {
			if o.index != nil && o.index.GetParentIndexName() != "" {
				o.parentIndexKey = "idx:" + cmp.Or(o.index.GetParentIndexSchema(), parentSchema) + "." + parent + "." + o.index.GetParentIndexName()
			}
		}
		out = appendPartitionConstraintObjects(out, schema, p.GetName(), p.GetSubpartitions())
	}
	return out
}

// appendConstraintObjects adds a table's indexes and its CHECK and EXCLUDE
// constraints.
func appendConstraintObjects(out []*metadataObject, schema, table string, indexes []*metadata.IndexMetadata, checks []*metadata.CheckConstraintMetadata, excludes []*metadata.ExcludeConstraintMetadata) []*metadataObject {
	out = appendIndexObjects(out, schema, table, indexes)
	for _, check := range checks {
		out = append(out, &metadataObject{kind: metadataConstraint, schema: schema, name: check.GetName(), parent: table, check: check})
	}
	for _, exclude := range excludes {
		out = append(out, &metadataObject{kind: metadataConstraint, schema: schema, name: exclude.GetName(), parent: table, exclude: exclude})
	}
	return out
}

func appendIndexObjects(out []*metadataObject, schema, relation string, indexes []*metadata.IndexMetadata) []*metadataObject {
	for _, idx := range indexes {
		// The index behind an EXCLUDE constraint installs with the constraint.
		if idx.GetIsConstraint() && !isKeyIndex(idx) {
			continue
		}
		out = append(out, &metadataObject{kind: metadataIndex, schema: schema, name: idx.GetName(), parent: relation, index: idx})
	}
	return out
}

// isKeyIndex reports whether an index backs a PRIMARY KEY or UNIQUE
// constraint, which installs as the constraint rather than a bare index.
func isKeyIndex(idx *metadata.IndexMetadata) bool {
	return idx.GetPrimary() || (idx.GetIsConstraint() && idx.GetUnique())
}

// functionObject collects a function or procedure. PostgreSQL sync lists
// procedures among the functions, so the definition says which.
func functionObject(schema string, fn *metadata.FunctionMetadata, procedure bool) *metadataObject {
	stmt, _ := parseStatement[*nodes.CreateFunctionStmt](fn.GetDefinition())
	procedure = procedure || isProcedureDefinition(fn.GetDefinition())
	return &metadataObject{kind: metadataFunction, schema: schema, name: fn.GetName(), function: fn, procedure: procedure, createStmt: stmt}
}

// sequenceOwners maps each table in s to the sequences its columns own, and
// returns the identity columns, keyed "table\x00column".
func sequenceOwners(s *metadata.SchemaMetadata) (owned map[string]map[string]*metadata.SequenceMetadata, identity map[string]bool) {
	identity = make(map[string]bool)
	for _, t := range s.GetTables() {
		for _, col := range t.GetColumns() {
			if col.GetIsIdentity() {
				identity[t.GetName()+"\x00"+col.GetName()] = true
			}
		}
	}
	owned = make(map[string]map[string]*metadata.SequenceMetadata)
	for _, seq := range s.GetSequences() {
		if seq.GetOwnerTable() == "" || seq.GetOwnerColumn() == "" {
			continue
		}
		if owned[seq.GetOwnerTable()] == nil {
			owned[seq.GetOwnerTable()] = make(map[string]*metadata.SequenceMetadata)
		}
		owned[seq.GetOwnerTable()][seq.GetOwnerColumn()] = seq
	}
	return owned, identity
}

// --- Ordering ---

// orderMetadataObjects groups objects into the strongly connected components
// of their dependencies, each sorted by compareMetadataObjects, and orders the
// groups so each one follows the groups it depends on.
func orderMetadataObjects(objects []*metadataObject, searchPath ...string) [][]*metadataObject {
	if len(objects) == 0 {
		return nil
	}
	byKey := make(map[string]*metadataObject, len(objects))
	for _, o := range objects {
		byKey[o.key()] = o
	}
	edges := metadataDependencies(objects, byKey, searchPath)
	sccs := stronglyConnectedObjects(objects, byKey, edges)

	sccOf := make(map[string]int, len(objects))
	for i, scc := range sccs {
		for _, o := range scc {
			sccOf[o.key()] = i
		}
	}
	// Kahn's algorithm over the condensed graph, taking ready components in
	// order of their first member.
	dependents := make([][]int, len(sccs))
	inDegree := make([]int, len(sccs))
	seen := make(map[[2]int]bool)
	for from, deps := range edges {
		fromSCC := sccOf[from]
		for _, dep := range deps {
			depSCC := sccOf[dep]
			if depSCC == fromSCC || seen[[2]int{depSCC, fromSCC}] {
				continue
			}
			seen[[2]int{depSCC, fromSCC}] = true
			dependents[depSCC] = append(dependents[depSCC], fromSCC)
			inDegree[fromSCC]++
		}
	}
	ready := &componentQueue{first: make([]*metadataObject, len(sccs))}
	for i, scc := range sccs {
		slices.SortFunc(scc, compareMetadataObjects)
		ready.first[i] = scc[0]
		if inDegree[i] == 0 {
			ready.components = append(ready.components, i)
		}
	}
	heap.Init(ready)
	ordered := make([][]*metadataObject, 0, len(sccs))
	for ready.Len() > 0 {
		next := heap.Pop(ready).(int)
		ordered = append(ordered, sccs[next])
		for _, d := range dependents[next] {
			inDegree[d]--
			if inDegree[d] == 0 {
				heap.Push(ready, d)
			}
		}
	}
	return ordered
}

// componentQueue is a min-heap of strongly connected components, keyed by
// their first member.
type componentQueue struct {
	components []int
	first      []*metadataObject
}

func (q *componentQueue) Len() int { return len(q.components) }
func (q *componentQueue) Less(i, j int) bool {
	return compareMetadataObjects(q.first[q.components[i]], q.first[q.components[j]]) < 0
}
func (q *componentQueue) Swap(i, j int) {
	q.components[i], q.components[j] = q.components[j], q.components[i]
}
func (q *componentQueue) Push(x any) { q.components = append(q.components, x.(int)) }
func (q *componentQueue) Pop() any {
	last := q.components[len(q.components)-1]
	q.components = q.components[:len(q.components)-1]
	return last
}

// metadataDependencies maps each object's key to the keys of the objects it
// needs installed first. It records only dependencies the snapshot contains.
func metadataDependencies(objects []*metadataObject, byKey map[string]*metadataObject, searchPath []string) map[string][]string {
	// functionKeys maps "schema.name" to the keys of the function's overloads.
	functionKeys := make(map[string][]string)
	for _, o := range objects {
		if o.kind == metadataFunction {
			functionKeys[o.schema+"."+o.name] = append(functionKeys[o.schema+"."+o.name], o.key())
		}
	}

	edges := make(map[string][]string, len(objects))
	for _, o := range objects {
		if deps := o.dependencies(byKey, functionKeys, searchPath); len(deps) > 0 {
			edges[o.key()] = deps
		}
	}
	return edges
}

func (o *metadataObject) dependencies(byKey map[string]*metadataObject, functionKeys map[string][]string, searchPath []string) []string {
	self := o.key()
	var deps []string
	add := func(key string) {
		if byKey[key] != nil && key != self && !slices.Contains(deps, key) {
			deps = append(deps, key)
		}
	}
	addRef := func(schema, name string) {
		add(metadataTypeKey(schema, name))
		// A column, attribute, or parameter may use a relation's row type.
		add(metadataRelationKey(schema, name))
	}
	addType := func(typeStr string) {
		if schema, name, ok := userTypeRef(typeStr); ok {
			addRef(schema, name)
		}
	}
	addTypeName := func(tn *nodes.TypeName) {
		if tn == nil || tn.Names == nil || len(tn.Names.Items) != 2 {
			return
		}
		schema, schemaOK := tn.Names.Items[0].(*nodes.String)
		name, nameOK := tn.Names.Items[1].(*nodes.String)
		if schemaOK && nameOK {
			addRef(schema.Str, name.Str)
		}
	}
	addRoutineRef := func(funcSchema, funcName string) {
		if funcSchema != "" {
			for _, key := range functionKeys[funcSchema+"."+funcName] {
				add(key)
			}
			return
		}
		var cands []string
		for _, sp := range searchPath {
			if sp != "" && sp != "$user" && sp != "pg_catalog" && sp != "pg_temp" && !slices.Contains(cands, sp) {
				cands = append(cands, sp)
			}
		}
		for _, fallback := range []string{o.schema, "public"} {
			if fallback != "" && !slices.Contains(cands, fallback) {
				cands = append(cands, fallback)
			}
		}
		for _, cand := range cands {
			if keys := functionKeys[cand+"."+funcName]; len(keys) > 0 {
				for _, key := range keys {
					add(key)
				}
				return
			}
		}
	}
	if o.kind != metadataSchema {
		add("schema:" + o.schema)
	}
	switch o.kind {
	case metadataExtension:
		// An extension installs after those its control file requires.
		for _, req := range extensionRequires[o.name] {
			add("ext:" + req)
		}
	case metadataComposite:
		for _, a := range o.composite.GetAttributes() {
			addType(a.GetType())
		}
	case metadataDomain:
		if o.domainStmt == nil {
			break
		}
		addTypeName(o.domainStmt.Typname)
		// The NOT VALID checks the statement leaves out install with it too.
		depStmt := o.domainStmt
		var b strings.Builder
		writeCreateDomain(&b, quoteIdent(o.schema)+"."+quoteIdent(o.name), o.domain, true)
		if stmt, err := parseStatement[*nodes.CreateDomainStmt](b.String()); err == nil {
			depStmt = stmt
		}
		funcRefs, relRefs, typeRefs := collectExprDepsFromDomainStmt(depStmt)
		for _, ref := range relRefs {
			add("rel:" + ref)
		}
		for _, ref := range typeRefs {
			add("type:" + ref)
		}
		for _, ref := range funcRefs {
			for _, key := range functionKeys[ref] {
				add(key)
			}
		}
	case metadataTable:
		for _, col := range o.table.GetColumns() {
			addType(col.GetType())
		}
		for _, parent := range o.table.GetInherits() {
			add(metadataRelationKey(parent.GetSchema(), parent.GetTable()))
		}
		if o.partitionOf != "" {
			add(metadataRelationKey(o.partitionParentSchema, o.partitionOf))
		}
	case metadataView, metadataMatView:
		// A view whose body does not parse installs as a stand-in, which needs nothing.
		if o.body == nil {
			break
		}
		// Sync qualifies every name in a view's body, which reads as "schema.name".
		funcRefs, relRefs, typeRefs := collectExprDeps(o.body)
		for _, ref := range relRefs {
			add("rel:" + ref)
		}
		for _, ref := range typeRefs {
			add("type:" + ref)
			add("rel:" + ref)
		}
		// A call does not say which overload it uses, so the view waits for
		// all of them; installGroup retries the cycles that can close.
		for _, ref := range funcRefs {
			for _, key := range functionKeys[ref] {
				add(key)
			}
		}
	case metadataFunction:
		if o.createStmt == nil {
			argTypes, _ := signatureArgTypes(o.function.GetName(), o.function.GetSignature())
			for _, t := range argTypes {
				addType(t)
			}
			break
		}
		// Every parameter, including OUT and TABLE ones, and the result.
		if params := o.createStmt.Parameters; params != nil {
			for _, item := range params.Items {
				if p, ok := item.(*nodes.FunctionParameter); ok {
					addTypeName(p.ArgType)
				}
			}
		}
		addTypeName(o.createStmt.ReturnType)
		if opts := o.createStmt.Options; opts != nil {
			for _, item := range opts.Items {
				de, ok := item.(*nodes.DefElem)
				if !ok || !strings.EqualFold(de.Defname, "support") {
					continue
				}
				if formatted := formatCatalogOptionName(de); formatted != "" {
					s, fn := parseRoutineRefName(formatted)
					addRoutineRef(s, fn)
				}
			}
		}
		if o.createStmt.SqlBody != nil {
			_, relRefs, typeRefs := collectExprDeps(o.createStmt.SqlBody)
			for _, ref := range relRefs {
				add("rel:" + ref)
			}
			for _, ref := range typeRefs {
				add("type:" + ref)
				add("rel:" + ref)
			}
			nodes.Inspect(o.createStmt.SqlBody, func(n nodes.Node) bool {
				if fc, ok := n.(*nodes.FuncCall); ok && fc.Funcname != nil {
					s, fn := qualifiedName(fc.Funcname)
					addRoutineRef(s, fn)
				}
				return true
			})
		}
	case metadataIndex:
		add(metadataRelationKey(o.schema, o.parent))
		add(o.parentIndexKey)
	case metadataConstraint:
		add(metadataRelationKey(o.schema, o.parent))
		if o.fk != nil {
			refSchema := o.fk.GetReferencedSchema()
			if refSchema == "" {
				refSchema = o.schema
			}
			add(metadataRelationKey(refSchema, o.fk.GetReferencedTable()))
		}
	case metadataTrigger:
		add(metadataRelationKey(o.schema, o.parent))
		if o.triggerStmt != nil && o.triggerStmt.Funcname != nil {
			funcSchema, funcName := qualifiedName(o.triggerStmt.Funcname)
			addRoutineRef(funcSchema, funcName)
		}
	default:
	}
	return deps
}

// stronglyConnectedObjects runs Tarjan's algorithm, visiting keys in sorted
// order so the result is deterministic.
func stronglyConnectedObjects(objects []*metadataObject, byKey map[string]*metadataObject, edges map[string][]string) [][]*metadataObject {
	type state struct {
		index, low int
		onStack    bool
	}
	states := make(map[string]*state, len(objects))
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var (
		next   int
		stack  []string
		result [][]*metadataObject
	)
	var visit func(v string)
	visit = func(v string) {
		states[v] = &state{index: next, low: next, onStack: true}
		next++
		stack = append(stack, v)
		for _, w := range edges[v] {
			if ws, ok := states[w]; !ok {
				visit(w)
				states[v].low = min(states[v].low, states[w].low)
			} else if ws.onStack {
				states[v].low = min(states[v].low, ws.index)
			}
		}
		if states[v].low != states[v].index {
			return
		}
		var scc []*metadataObject
		for {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			states[w].onStack = false
			scc = append(scc, byKey[w])
			if w == v {
				break
			}
		}
		result = append(result, scc)
	}
	for _, k := range keys {
		if _, ok := states[k]; !ok {
			visit(k)
		}
	}
	return result
}

// --- Installing ---

// installGroup installs one object, or the members of a dependency cycle,
// which can be false: a view waits for every overload of a function it calls.
// Each pass retries the members that failed, since they may be waiting on one
// another. When a pass installs nothing, one member is replaced by its
// stand-in: the first view, whose stand-in needs nothing, if the group has one.
func (c *Catalog) installGroup(ctx context.Context, group []*metadataObject, full bool, report *LoadMetadataReport) error {
	for len(group) > 0 {
		var failed []*metadataObject
		var errs []error
		for _, o := range group {
			if err := ctx.Err(); err != nil {
				return err
			}
			first := c.oidGen.next
			err := c.installMetadataObject(o, full)
			switch {
			case err == nil:
				if o.skipDump {
					c.markExtensionMembers(first, c.oidGen.next, "")
				}
			case o.skipDump && isDuplicateObject(err):
				// The extension's script made it already.
			default:
				failed = append(failed, o)
				errs = append(errs, err)
			}
		}
		if len(failed) == len(group) {
			i := max(slices.IndexFunc(failed, isViewObject), 0)
			first := c.oidGen.next
			c.replaceWithStandIn(failed[i], errs[i], report)
			if failed[i].skipDump {
				c.markExtensionMembers(first, c.oidGen.next, "")
			}
			failed = slices.Delete(failed, i, i+1)
		}
		group = failed
	}
	return nil
}

func (c *Catalog) installMetadataObject(o *metadataObject, full bool) error {
	switch o.kind {
	case metadataSchema:
		err := c.CreateSchemaCommand(&nodes.CreateSchemaStmt{Schemaname: o.schema})
		// New() already created public, pg_catalog, and the other built-in schemas.
		var catErr *Error
		if err != nil && !(errors.As(err, &catErr) && catErr.Code == CodeDuplicateSchema) {
			return err
		}
		c.setSnapshotSchemaOwner(o)
		return nil
	case metadataExtension:
		sql := "CREATE EXTENSION " + quoteIdent(o.name)
		if o.schema != "" {
			sql += " WITH SCHEMA " + quoteIdent(o.schema)
		}
		if v := o.extension.GetVersion(); v != "" {
			sql += " VERSION " + quoteLiteral(v)
		}
		stmt, err := parseStatement[*nodes.CreateExtensionStmt](sql)
		if err != nil {
			return err
		}
		return c.CreateExtension(stmt)
	case metadataEnum:
		return c.DefineEnum(metadataEnumStmt(o.schema, o.enum))
	case metadataComposite:
		stmt, err := metadataCompositeTypeStmt(o.schema, o.composite)
		if err != nil {
			return err
		}
		return c.DefineCompositeType(stmt)
	case metadataDomain:
		if o.domainStmt == nil {
			return fmt.Errorf("domain %q: %w", o.name, o.bodyErr)
		}
		if err := c.DefineDomain(o.domainStmt); err != nil {
			return err
		}
		return c.addNotValidDomainChecks(o)
	case metadataSequence:
		return c.DefineSequence(metadataSequenceStmt(o.schema, o.sequence))
	case metadataTable:
		stmt, err := metadataTableStmt(o, full, c.conflictingInheritedColumns(o))
		if err != nil {
			return err
		}
		relKind := byte('r')
		if o.external != nil {
			relKind = 'f'
		}
		if err := c.DefineRelation(stmt, relKind); err != nil {
			return err
		}
		c.keepSnapshotColumnOrder(o)
		if full {
			if err := c.setInheritedColumnChanges(o); err != nil {
				return err
			}
		}
		c.setSnapshotNotNullConstraints(o)
		c.setSnapshotPartitionNotNullConstraints(o)
		c.hideColumns(o)
		if rel := c.GetRelation(o.schema, o.name); rel != nil {
			rel.RowSecurity = o.table.GetRowLevelSecurity()
			rel.ForceRowSecurity = o.table.GetForceRowLevelSecurity()
			if rel.RelKind == 'r' {
				rel.Options = slices.Clone(o.table.GetStorageParameters())
			}
		}
		if o.external != nil {
			if rel := c.GetRelation(o.schema, o.name); rel != nil && rel.RelKind == 'f' {
				rel.ForeignServer = o.external.GetExternalServerName()
				rel.ForeignOptions = slices.Clone(o.external.GetOptions())
			}
		}
		c.ownSerialSequences(o)
		c.setSnapshotTableOwner(o)
		return nil
	case metadataView:
		if o.body == nil {
			return fmt.Errorf("view %q: %w", o.name, o.bodyErr)
		}
		stmt := &nodes.ViewStmt{
			View:  &nodes.RangeVar{Schemaname: o.schema, Relname: o.name, Relpersistence: 'p'},
			Query: o.body,
		}
		switch strings.ToUpper(o.view.GetCheckOption()) {
		case "LOCAL":
			stmt.WithCheckOption = 1
		case "CASCADED":
			stmt.WithCheckOption = 2
		}
		for _, option := range viewSecurity(o.view) {
			if stmt.Options == nil {
				stmt.Options = &nodes.List{}
			}
			name, _, _ := strings.Cut(option, "=")
			stmt.Options.Items = append(stmt.Options.Items, &nodes.DefElem{Defname: name})
		}
		// The view's columns take the names the sync read, as a column list
		// gives them: CockroachDB stores CREATE VIEW v (a, b) AS SELECT x, y
		// with the definition alone, which names x and y. A list that does
		// not fit the definition is left out.
		if columns := o.view.GetColumns(); len(columns) > 0 {
			aliases := &nodes.List{}
			for _, col := range columns {
				aliases.Items = append(aliases.Items, &nodes.String{Str: col.GetName()})
			}
			stmt.Aliases = aliases
			if err := c.DefineView(stmt); err == nil {
				return nil
			}
			stmt.Aliases = nil
		}
		return c.DefineView(stmt)
	case metadataMatView:
		if o.body == nil {
			return fmt.Errorf("materialized view %q: %w", o.name, o.bodyErr)
		}
		if err := c.ExecCreateTableAs(matViewStmt(o.schema, o.name, o.body)); err != nil {
			return err
		}
		if rel := c.GetRelation(o.schema, o.name); rel != nil {
			rel.Options = slices.Clone(o.matView.GetStorageParameters())
		}
		return nil
	case metadataFunction:
		if o.createStmt == nil {
			return errors.New("no definition that parses")
		}
		defer c.setSource(o.function.GetDefinition())()
		return c.CreateFunctionStmt(o.createStmt)
	case metadataIndex:
		if isKeyIndex(o.index) {
			if err := c.AddConstraint(o.schema, o.parent, metadataKeyConstraint(o.index)); err != nil {
				return err
			}
			c.linkParentIndex(o)
			return nil
		}
		if o.parentIndexKey != "" {
			return c.installAttachedIndex(o)
		}
		stmt, err := metadataIndexStmt(o.schema, o.parent, o.index)
		if err != nil {
			return err
		}
		return c.DefineIndex(stmt)
	case metadataConstraint:
		if o.fk != nil {
			return c.AddConstraint(o.schema, o.parent, metadataForeignKey(o.schema, o.fk))
		}
		stmt, err := metadataConstraintStmt(o)
		if err != nil {
			return err
		}
		return c.AlterTableStmt(stmt)
	case metadataTrigger:
		if o.triggerBodyErr != nil {
			return o.triggerBodyErr
		}
		if o.triggerStmt == nil {
			return errors.New("trigger has no body")
		}
		stmt := o.triggerStmt
		if stmt.Relation == nil {
			stmt.Relation = &nodes.RangeVar{Schemaname: o.schema, Relname: o.parent}
		} else if stmt.Relation.Schemaname == "" {
			stmt.Relation.Schemaname = o.schema
		}
		if o.name != "" && stmt.Trigname == "" {
			stmt.Trigname = o.name
		}
		if err := c.CreateTriggerStmt(stmt); err != nil {
			return err
		}
		if code := firingCode(!o.trigger.GetDisabled(), o.trigger.GetEnableMode()); code != 'O' || o.trigger.GetComment() != "" {
			if rel := c.GetRelation(o.schema, o.parent); rel != nil {
				trigName := cmp.Or(stmt.Trigname, o.name)
				for _, installed := range c.TriggersOf(rel.OID) {
					if installed.Name == trigName && installed.ParentTriggerOID == 0 {
						installed.Enabled = code
						if o.trigger.GetComment() != "" {
							c.comments[commentKey{ObjType: 'g', ObjOID: installed.OID}] = o.trigger.GetComment()
						}
						break
					}
				}
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown metadata object kind %d", o.kind)
	}
}

// linkParentIndex attaches a partition's key index to the parent's index the
// snapshot names, when there is one.
func (c *Catalog) linkParentIndex(o *metadataObject) {
	if o.parentIndexKey == "" {
		return
	}
	schema := c.schemaByName[o.schema]
	parentSchema := c.schemaByName[cmp.Or(o.index.GetParentIndexSchema(), o.schema)]
	if schema == nil || parentSchema == nil {
		return
	}
	if idx, parent := schema.Indexes[o.name], parentSchema.Indexes[o.index.GetParentIndexName()]; idx != nil && parent != nil {
		idx.ParentIndexOID = parent.OID
	}
}

// installAttachedIndex installs a partition's index attached to its parent's.
// The partition holds a copy of the parent's index already when the parent's
// index was there before the partition, and then that copy takes the
// snapshot's name; otherwise the index is created and attached.
func (c *Catalog) installAttachedIndex(o *metadataObject) error {
	schema := c.schemaByName[o.schema]
	parentSchema := c.schemaByName[cmp.Or(o.index.GetParentIndexSchema(), o.schema)]
	rel := c.GetRelation(o.schema, o.parent)
	if schema == nil || parentSchema == nil || rel == nil {
		return fmt.Errorf("index %q: relation %q not installed", o.name, o.parent)
	}
	parent := parentSchema.Indexes[o.index.GetParentIndexName()]
	if parent == nil {
		return fmt.Errorf("index %q: parent index %q not installed", o.name, o.index.GetParentIndexName())
	}
	for _, idx := range c.IndexesOf(rel.OID) {
		if idx.ParentIndexOID == parent.OID {
			idx.Options = slices.Clone(upgradedIndex(o.index).GetOptions())
			return c.renameAttachedIndex(schema, idx, o.name)
		}
	}
	stmt, err := metadataIndexStmt(o.schema, o.parent, o.index)
	if err != nil {
		return err
	}
	if err := c.DefineIndex(stmt); err != nil {
		return err
	}
	schema.Indexes[o.name].ParentIndexOID = parent.OID
	return nil
}

// isDuplicateObject reports whether err says the object exists already.
func isDuplicateObject(err error) bool {
	var catErr *Error
	if !errors.As(err, &catErr) {
		return false
	}
	switch catErr.Code {
	case CodeDuplicateTable, CodeDuplicateObject, CodeDuplicateFunction:
		return true
	}
	return false
}

// ownSerialSequences gives the sequences the table's non-identity columns own
// their owner, as SERIAL does, so dropping the table, or its stand-in, drops
// them. Errors are ignored: the table itself installed.
func (c *Catalog) ownSerialSequences(o *metadataObject) {
	for _, col := range o.table.GetColumns() {
		seq := o.ownedSequences[col.GetName()]
		if seq == nil || col.GetIsIdentity() {
			continue
		}
		stmt, err := parseStatement[*nodes.AlterSeqStmt](fmt.Sprintf("ALTER SEQUENCE %s.%s OWNED BY %s.%s.%s",
			quoteIdent(o.schema), quoteIdent(seq.GetName()), quoteIdent(o.schema), quoteIdent(o.name), quoteIdent(col.GetName())))
		if err == nil {
			_ = c.AlterSequenceStmt(stmt)
		}
	}
}

// --- Statements ---

// The snapshot carries types, defaults, and bodies as the text PostgreSQL
// reports for them. These builders turn that text into the statement ASTs the
// Define* functions take.

func metadataEnumStmt(schema string, e *metadata.EnumTypeMetadata) *nodes.CreateEnumStmt {
	vals := make([]nodes.Node, 0, len(e.GetValues()))
	for _, v := range e.GetValues() {
		vals = append(vals, &nodes.String{Str: v})
	}
	return &nodes.CreateEnumStmt{TypeName: metadataNameList(schema, e.GetName()), Vals: &nodes.List{Items: vals}}
}

func metadataCompositeTypeStmt(schema string, ct *metadata.CompositeTypeMetadata) (*nodes.CompositeTypeStmt, error) {
	cols := make([]nodes.Node, 0, len(ct.GetAttributes()))
	for _, a := range ct.GetAttributes() {
		if a.GetName() == "" {
			continue
		}
		tn, err := parseTypeName(a.GetType())
		if err != nil {
			return nil, fmt.Errorf("attribute %q: %w", a.GetName(), err)
		}
		cols = append(cols, &nodes.ColumnDef{
			Colname:    a.GetName(),
			TypeName:   tn,
			CollClause: collateClause(a.GetCollation()),
		})
	}
	return &nodes.CompositeTypeStmt{
		Typevar:    &nodes.RangeVar{Schemaname: schema, Relname: ct.GetName()},
		Coldeflist: &nodes.List{Items: cols},
	}, nil
}

// metadataDomainStmt parses the CREATE DOMAIN a dump writes for d, which
// leaves out its NOT VALID checks.
func metadataDomainStmt(schema string, d *metadata.DomainMetadata) (*nodes.CreateDomainStmt, error) {
	var b strings.Builder
	writeCreateDomain(&b, quoteIdent(schema)+"."+quoteIdent(d.GetName()), d, false)
	return parseStatement[*nodes.CreateDomainStmt](b.String())
}

// addNotValidDomainChecks adds the domain's NOT VALID checks, which CREATE
// DOMAIN cannot declare.
func (c *Catalog) addNotValidDomainChecks(o *metadataObject) error {
	for _, check := range o.domain.GetCheckConstraints() {
		if !isNotValidCheck(check) {
			continue
		}
		stmt, err := parseStatement[*nodes.AlterDomainStmt](fmt.Sprintf("ALTER DOMAIN %s.%s ADD CONSTRAINT %s CHECK %s",
			quoteIdent(o.schema), quoteIdent(o.name), quoteIdent(check.GetName()), check.GetExpression()))
		if err != nil {
			return err
		}
		if err := c.AlterDomainStmt(stmt); err != nil {
			return err
		}
	}
	return nil
}

// conflictingInheritedColumns names the columns o's table inherits from
// parents that have come to give them different defaults.
func (c *Catalog) conflictingInheritedColumns(o *metadataObject) map[string]bool {
	if o.table == nil || len(o.table.GetInherits()) < 2 {
		return nil
	}
	defaults := make(map[string]string)
	conflicting := make(map[string]bool)
	for _, parent := range o.table.GetInherits() {
		rel := c.GetRelation(parent.GetSchema(), parent.GetTable())
		if rel == nil {
			continue
		}
		for _, col := range rel.Columns {
			if d, seen := defaults[col.Name]; seen && d != col.Default {
				conflicting[col.Name] = true
			}
			defaults[col.Name] = col.Default
		}
	}
	return conflicting
}

// keepSnapshotColumnOrder puts a new inheritance child's columns in the order
// the snapshot holds them. INHERITS puts inherited columns first, but a column
// a parent added later follows the child's own.
func (c *Catalog) keepSnapshotColumnOrder(o *metadataObject) {
	rel := c.GetRelation(o.schema, o.name)
	if rel == nil || len(o.table.GetInherits()) == 0 {
		return
	}
	var ordered []*Column
	for _, col := range o.table.GetColumns() {
		if idx, ok := rel.colByName[col.GetName()]; ok {
			ordered = append(ordered, rel.Columns[idx])
		}
	}
	if len(ordered) != len(rel.Columns) {
		return
	}
	moved := make(map[int32]int32)
	for i, col := range ordered {
		if int(col.AttNum) != i+1 {
			moved[int32(col.AttNum)] = int32(i + 1)
		}
	}
	if len(moved) == 0 {
		return
	}
	remap := func(n int32) int32 {
		if to, ok := moved[n]; ok {
			return to
		}
		return n
	}
	for i := range c.deps {
		if c.deps[i].ObjType == 'r' && c.deps[i].ObjOID == rel.OID {
			c.deps[i].ObjSubID = remap(c.deps[i].ObjSubID)
		}
		if c.deps[i].RefType == 'r' && c.deps[i].RefOID == rel.OID {
			c.deps[i].RefSubID = remap(c.deps[i].RefSubID)
		}
	}
	remapVars := func(expr AnalyzedExpr) {
		WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
			if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 {
				v.AttNum = int16(remap(int32(v.AttNum)))
			}
			return true
		})
	}
	for _, col := range rel.Columns {
		remapVars(col.DefaultAnalyzed)
	}
	for _, con := range c.consByRel[rel.OID] {
		for i, attnum := range con.Columns {
			con.Columns[i] = int16(remap(int32(attnum)))
		}
		remapVars(con.CheckAnalyzed)
	}
	for _, seq := range c.sequenceByOID {
		if seq.OwnerRelOID == rel.OID {
			seq.OwnerAttNum = int16(remap(int32(seq.OwnerAttNum)))
		}
	}
	rel.Columns = ordered
	for i, col := range ordered {
		col.AttNum = int16(i + 1)
		rel.colByName[col.Name] = i
	}
}

// restoreDomainExpressions sets the snapshot's default and CHECKs on a domain
// that installed without them: an expression calling a function whose
// signature names the domain cannot be analyzed before that function exists.
func (c *Catalog) restoreDomainExpressions(meta *metadata.DatabaseSchemaMetadata) {
	for _, s := range meta.GetSchemas() {
		schema := c.GetSchema(s.GetName())
		if schema == nil {
			continue
		}
		for _, d := range s.GetDomains() {
			bt := c.typeByName[typeKey{ns: schema.OID, name: d.GetName()}]
			if bt == nil || c.domainTypes[bt.OID] == nil {
				continue
			}
			dt := c.domainTypes[bt.OID]
			name := quoteIdent(s.GetName()) + "." + quoteIdent(d.GetName())
			var cmds []string
			if d.GetDefault() != "" && dt.Default == "" {
				cmds = append(cmds, "SET DEFAULT "+d.GetDefault())
			}
			for _, check := range d.GetCheckConstraints() {
				i := slices.IndexFunc(dt.Constraints, func(dc *DomainConstraint) bool { return dc.Name == check.GetName() })
				if i >= 0 && dt.Constraints[i].CheckExpr != "" {
					continue
				}
				if i >= 0 {
					dt.Constraints = slices.Delete(dt.Constraints, i, i+1)
				}
				cmds = append(cmds, fmt.Sprintf("ADD CONSTRAINT %s CHECK %s", quoteIdent(check.GetName()), check.GetExpression()))
			}
			for _, cmd := range cmds {
				if stmt, err := parseStatement[*nodes.AlterDomainStmt]("ALTER DOMAIN " + name + " " + cmd); err == nil {
					_ = c.AlterDomainStmt(stmt)
				}
			}
		}
	}
}

// validateInheritedChecks marks valid the inherited CHECKs the snapshot holds
// valid: a table can validate a CHECK its parent holds NOT VALID, which the
// parent's ALTER TABLE gave it NOT VALID.
func (c *Catalog) validateInheritedChecks(meta *metadata.DatabaseSchemaMetadata) {
	for _, s := range meta.GetSchemas() {
		for _, t := range s.GetTables() {
			rel := c.GetRelation(s.GetName(), t.GetName())
			if rel == nil {
				continue
			}
			for _, check := range t.GetCheckConstraints() {
				if !check.GetInherited() || isNotValidCheck(check) || isNotEnforcedCheck(check) {
					continue
				}
				if con := c.checkConstraintNamed(rel, check.GetName()); con != nil {
					con.Validated = true
				}
			}
		}
	}
}

// bareExpression is an expression without the enclosing parentheses sync
// adds and the catalog's deparser leaves out.
func bareExpression(expr string) string {
	expr = strings.TrimSpace(expr)
	for strings.HasPrefix(expr, "(") && strings.HasSuffix(expr, ")") {
		expr = strings.TrimSpace(expr[1 : len(expr)-1])
	}
	return expr
}

// setInheritedColumnChanges gives each column the table only inherits the
// default and NOT NULL the snapshot holds, where INHERITS gave it its
// parents'.
func (c *Catalog) setInheritedColumnChanges(o *metadataObject) error {
	rel := c.GetRelation(o.schema, o.name)
	if rel == nil || len(o.table.GetInherits()) == 0 {
		return nil
	}
	for _, col := range o.table.GetColumns() {
		if col.GetIsIdentity() {
			continue
		}
		idx, ok := rel.colByName[col.GetName()]
		if !ok || rel.Columns[idx].InhCount == 0 {
			continue
		}
		installed := rel.Columns[idx]
		alter := fmt.Sprintf("ALTER TABLE ONLY %s.%s ALTER COLUMN %s ", quoteIdent(o.schema), quoteIdent(o.name), quoteIdent(col.GetName()))
		var cmds []string
		switch {
		case col.GetGeneration() != nil:
			// PostgreSQL 17's SET EXPRESSION gives the table its own.
			if expr := col.GetGeneration().GetExpression(); installed.Generated != 0 && bareExpression(expr) != bareExpression(installed.GenerationExpr) {
				cmds = append(cmds, "SET EXPRESSION AS ("+expr+")")
			}
		case col.GetDefault() != "":
			cmds = append(cmds, "SET DEFAULT "+col.GetDefault())
		case installed.HasDefault:
			cmds = append(cmds, "DROP DEFAULT")
		default:
		}
		if !col.GetNullable() && !installed.NotNull {
			cmds = append(cmds, "SET NOT NULL")
		}
		for _, cmd := range cmds {
			stmt, err := parseStatement[*nodes.AlterTableStmt](alter + cmd)
			if err != nil {
				return err
			}
			if err := c.AlterTableStmt(stmt); err != nil {
				return err
			}
		}
	}
	return nil
}

// setSnapshotNotNullConstraints gives each NOT NULL constraint of o's table
// the name, NO INHERIT, validity and locality the snapshot records for its
// column (PostgreSQL 18 and later), in place of what the catalog chose. It
// runs before the tables inheriting from o's exist, so INHERITS passes on no
// NO INHERIT constraint and the inherited copies take the real name. A
// snapshot that records no name, synced before PostgreSQL 18 or carried by
// Bytebase's API, keeps the names the catalog guessed (yieldGuessedName).
func (c *Catalog) setSnapshotNotNullConstraints(o *metadataObject) {
	if !c.release.notNullConstraints {
		return
	}
	rel := c.GetRelation(o.schema, o.name)
	if rel == nil {
		return
	}
	for _, col := range o.table.GetColumns() {
		name := col.GetNotNullConstraintName()
		if name == "" || col.GetNullable() {
			continue
		}
		idx, ok := rel.colByName[col.GetName()]
		if !ok {
			continue
		}
		nn := c.findNotNullConstraint(rel, rel.Columns[idx].AttNum)
		if nn == nil {
			continue
		}
		if nn.Name != name {
			c.yieldGuessedName(rel.OID, name)
		}
		c.nameConstraint(nn, name)
		nn.nameGuessed, nn.nameChosen = false, false
		nn.ConNoInherit = col.GetNotNullNoInherit()
		nn.Validated = !col.GetNotNullNotValidated()
		// The sync reads locality for an ordinary table alone, as it does a
		// column's; a constraint the table inherits from nowhere is its own.
		if rel.RelKind == 'r' && rel.PartitionOf == 0 {
			nn.ConIsLocal = !col.GetNotNullInherited() || nn.ConInhCount == 0
		}
		if nn.ConNoInherit {
			nn.ConIsLocal = true
		}
	}
}

// setSnapshotPartitionNotNullConstraints gives partition o the NOT NULL
// constraints the snapshot records for it (PostgreSQL 18 and later): PARTITION
// OF gave it its parent's, under its parent's names, and the partition may
// hold them under names of its own, validated apart from its parent's, and
// hold others on columns its parent leaves nullable, NO INHERIT or NOT VALID
// among them. It runs before o's own partitions exist, so they take what it
// holds as PARTITION OF passes it on. A catalog before PostgreSQL 18 takes
// only the columns the partition makes NOT NULL. A snapshot that records
// none, synced before PostgreSQL 18 or carried by Bytebase's API, leaves what
// PARTITION OF gave. A constraint the catalog refuses to add, which no
// server's snapshot holds, is left out.
func (c *Catalog) setSnapshotPartitionNotNullConstraints(o *metadataObject) {
	if len(o.partition.GetNotNullConstraints()) == 0 {
		return
	}
	rel := c.GetRelation(o.schema, o.name)
	if rel == nil {
		return
	}
	table := quoteIdent(o.schema) + "." + quoteIdent(o.name)
	for _, m := range o.partition.GetNotNullConstraints() {
		idx, ok := rel.colByName[m.GetColumn()]
		if !ok || m.GetName() == "" {
			continue
		}
		if !c.release.notNullConstraints {
			if !rel.Columns[idx].NotNull {
				c.alterSnapshotTable("ALTER TABLE " + table + " ALTER COLUMN " + quoteIdent(m.GetColumn()) + " SET NOT NULL")
			}
			continue
		}
		nn := c.findNotNullConstraint(rel, rel.Columns[idx].AttNum)
		if nn == nil {
			sql := "ALTER TABLE " + table + " ADD CONSTRAINT " + quoteIdent(m.GetName()) + " NOT NULL " + quoteIdent(m.GetColumn())
			if m.GetNoInherit() {
				sql += " NO INHERIT"
			}
			c.yieldGuessedName(rel.OID, m.GetName())
			c.alterSnapshotTable(sql)
			if nn = c.findNotNullConstraint(rel, rel.Columns[idx].AttNum); nn == nil {
				continue
			}
		}
		if nn.Name != m.GetName() {
			c.yieldGuessedName(rel.OID, m.GetName())
		}
		c.nameConstraint(nn, m.GetName())
		nn.nameGuessed, nn.nameChosen = false, false
		nn.ConNoInherit = m.GetNoInherit()
		nn.Validated = !m.GetNotValidated()
	}
}

// alterSnapshotTable runs an ALTER TABLE a snapshot's facts call for, and
// leaves out one the catalog refuses.
func (c *Catalog) alterSnapshotTable(sql string) {
	if stmt, err := parseStatement[*nodes.AlterTableStmt](sql); err == nil {
		_ = c.AlterTableStmt(stmt)
	}
}

func metadataSequenceStmt(schema string, seq *metadata.SequenceMetadata) *nodes.CreateSeqStmt {
	var opts []nodes.Node
	if tn, err := parseTypeName(seq.GetDataType()); err == nil {
		opts = append(opts, &nodes.DefElem{Defname: "as", Arg: tn})
	}
	opts = append(opts, sequenceOptions(seq)...)
	persistence := byte('p')
	if seq.GetUnlogged() {
		persistence = 'u'
	}
	stmt := &nodes.CreateSeqStmt{
		Sequence: &nodes.RangeVar{Schemaname: schema, Relname: seq.GetName(), Relpersistence: persistence},
	}
	if len(opts) > 0 {
		stmt.Options = &nodes.List{Items: opts}
	}
	return stmt
}

// sequenceOptions returns a sequence's settings other than its type.
func sequenceOptions(seq *metadata.SequenceMetadata) []nodes.Node {
	var opts []nodes.Node
	for _, o := range []struct{ name, value string }{
		{"increment", seq.GetIncrement()},
		{"minvalue", seq.GetMinValue()},
		{"maxvalue", seq.GetMaxValue()},
		{"start", seq.GetStart()},
		{"cache", seq.GetCacheSize()},
	} {
		if o.value == "" {
			continue
		}
		v, _ := strconv.ParseInt(o.value, 10, 64)
		opts = append(opts, &nodes.DefElem{Defname: o.name, Arg: &nodes.Integer{Ival: v}})
	}
	if seq.GetCycle() {
		opts = append(opts, &nodes.DefElem{Defname: "cycle", Arg: &nodes.Boolean{Boolval: true}})
	}
	return opts
}

// metadataTableStmt fails on any column whose type does not parse, so the
// table gets a stand-in rather than a partial definition. With full, a default
// or generation expression that does not parse is dropped instead.
// declare names the inherited columns the statement declares, as INHERITS
// cannot merge them itself.
func metadataTableStmt(o *metadataObject, full bool, declare map[string]bool) (*nodes.CreateStmt, error) {
	schema, t := o.schema, o.table
	if o.partitionOf != "" {
		return metadataPartitionStmt(o)
	}
	items := make([]nodes.Node, 0, len(t.GetColumns()))
	for _, col := range hiddenLast(t.GetColumns()) {
		// A table installs the columns it inherits with INHERITS.
		if col.GetName() == "" || col.GetInherited() && len(t.GetInherits()) > 0 && !declare[col.GetName()] {
			continue
		}
		if col.GetType() == "" {
			return nil, fmt.Errorf("column %q: empty type", col.GetName())
		}
		tn, err := parseTypeName(col.GetType())
		if err != nil {
			return nil, fmt.Errorf("column %q: %w", col.GetName(), err)
		}
		def := &nodes.ColumnDef{Colname: col.GetName(), TypeName: tn, IsNotNull: !col.GetNullable()}
		if col.GetCollation() != "" {
			def.CollClause = &nodes.CollateClause{Collname: metadataNameList(col.GetCollationSchema(), unquoteIdent(col.GetCollation()))}
		}
		if opts := col.GetOptions(); len(opts) > 0 {
			fdwItems := make([]nodes.Node, 0, len(opts))
			for _, opt := range opts {
				if k, v, ok := strings.Cut(opt, "="); ok {
					fdwItems = append(fdwItems, &nodes.DefElem{Defname: k, Arg: &nodes.String{Str: v}})
				}
			}
			if len(fdwItems) > 0 {
				def.Fdwoptions = &nodes.List{Items: fdwItems}
			}
		}
		if full {
			setColumnValueProperties(schema, def, col, o.ownedSequences[col.GetName()])
		}
		items = append(items, def)
	}
	persistence := byte('p')
	if t.GetUnlogged() {
		persistence = 'u'
	}
	stmt := &nodes.CreateStmt{
		Relation:  &nodes.RangeVar{Schemaname: schema, Relname: t.GetName(), Relpersistence: persistence},
		TableElts: &nodes.List{Items: items},
	}
	if parents := t.GetInherits(); len(parents) > 0 {
		stmt.InhRelations = &nodes.List{}
		for _, parent := range parents {
			stmt.InhRelations.Items = append(stmt.InhRelations.Items, &nodes.RangeVar{Schemaname: parent.GetSchema(), Relname: parent.GetTable(), Inh: true})
		}
	}
	if o.partitionKey != "" {
		keyed, err := parseStatement[*nodes.CreateStmt]("CREATE TABLE t () PARTITION BY " + o.partitionKey)
		if err != nil {
			return nil, fmt.Errorf("partition key: %w", err)
		}
		stmt.Partspec = keyed.Partspec
	}
	return stmt, nil
}

// metadataPartitionStmt builds a partition's CREATE TABLE ... PARTITION OF,
// which also partitions it when it has subpartitions.
func metadataPartitionStmt(o *metadataObject) (*nodes.CreateStmt, error) {
	sql := fmt.Sprintf("CREATE TABLE %s.%s PARTITION OF %s.%s %s",
		quoteIdent(o.schema), quoteIdent(o.name), quoteIdent(o.partitionParentSchema), quoteIdent(o.partitionOf), o.partitionBound)
	if o.partitionKey != "" {
		sql += " PARTITION BY " + o.partitionKey
	}
	stmt, err := parseStatement[*nodes.CreateStmt](sql)
	if err != nil {
		return nil, fmt.Errorf("partition of %q: %w", o.partitionOf, err)
	}
	return stmt, nil
}

// setColumnValueProperties sets a column's default, generation, and identity;
// seq is the sequence the column owns, when the snapshot has one.
func setColumnValueProperties(schema string, def *nodes.ColumnDef, col *metadata.ColumnMetadata, seq *metadata.SequenceMetadata) {
	if col.GetDefault() != "" && col.GetGeneration() == nil {
		if expr, err := parseScalar("SELECT " + col.GetDefault()); err == nil {
			def.RawDefault = expr
		}
	}
	// A synced virtual column (PostgreSQL 18) loads as one whatever release
	// the catalog simulates: the server that synced it holds it.
	if gen := col.GetGeneration(); gen.GetExpression() != "" {
		var kind byte
		switch gen.GetType() {
		case metadata.GenerationMetadata_TYPE_STORED:
			kind = 's'
		case metadata.GenerationMetadata_TYPE_VIRTUAL:
			kind = 'v'
		}
		if kind != 0 {
			if expr, err := parseScalar("SELECT (" + gen.GetExpression() + ")"); err == nil {
				def.Generated = kind
				def.Constraints = &nodes.List{Items: []nodes.Node{
					&nodes.Constraint{Contype: nodes.CONSTR_GENERATED, GeneratedKind: kind, RawExpr: expr},
				}}
			}
		}
	}
	if col.GetIsIdentity() {
		identity := &nodes.Constraint{Contype: nodes.CONSTR_IDENTITY, GeneratedWhen: 'd'}
		if col.GetIdentityGeneration() == metadata.ColumnMetadata_ALWAYS {
			identity.GeneratedWhen = 'a'
		}
		if seq != nil {
			opts := append([]nodes.Node{&nodes.DefElem{Defname: "sequence_name", Arg: metadataNameList(schema, seq.GetName())}}, sequenceOptions(seq)...)
			identity.Options = &nodes.List{Items: opts}
		}
		if def.Constraints == nil {
			def.Constraints = &nodes.List{}
		}
		def.Constraints.Items = append(def.Constraints.Items, identity)
	}
}

// hiddenLast returns columns with the invisible ones moved after the rest,
// where a relation keeps its hidden columns.
func hiddenLast(columns []*metadata.ColumnMetadata) []*metadata.ColumnMetadata {
	if !slices.ContainsFunc(columns, (*metadata.ColumnMetadata).GetIsInvisible) {
		return columns
	}
	out := slices.Clone(columns)
	slices.SortStableFunc(out, func(a, b *metadata.ColumnMetadata) int {
		switch {
		case a.GetIsInvisible() == b.GetIsInvisible():
			return 0
		case b.GetIsInvisible():
			return -1
		}
		return 1
	})
	return out
}

// hideColumns marks the table's invisible columns hidden, as CockroachDB's
// sync reports the rowid of a table with no primary key: * leaves them out.
func (c *Catalog) hideColumns(o *metadataObject) {
	rel := c.GetRelation(o.schema, o.name)
	if rel == nil {
		return
	}
	for _, col := range o.table.GetColumns() {
		if !col.GetIsInvisible() {
			continue
		}
		for _, rc := range rel.Columns {
			if rc.Name == col.GetName() {
				rc.Hidden = true
			}
		}
	}
}

func matViewStmt(schema, name string, sel *nodes.SelectStmt) *nodes.CreateTableAsStmt {
	return &nodes.CreateTableAsStmt{
		Query:   sel,
		Objtype: nodes.OBJECT_MATVIEW,
		Into: &nodes.IntoClause{
			Rel: &nodes.RangeVar{Schemaname: schema, Relname: name, Relpersistence: 'p'},
		},
	}
}

func metadataKeyConstraint(idx *metadata.IndexMetadata) ConstraintDef {
	def := ConstraintDef{Name: idx.GetName(), Type: ConstraintUnique, Deferrable: idx.GetDeferrable(), Deferred: idx.GetInitiallyDeferred(), WithoutOverlaps: metadataTemporalKey(idx)}
	if idx.GetPrimary() {
		def.Type = ConstraintPK
	}
	for _, expr := range idx.GetExpressions() {
		def.Columns = append(def.Columns, unquoteIdent(expr))
	}
	idx = upgradedIndex(idx)
	def.IncludeColumns = idx.GetStoringColumns()
	def.NullsNotDistinct = slices.Contains(idx.GetClauses(), nullsNotDistinct) && !idx.GetPrimary()
	if len(idx.GetOptions()) > 0 {
		if stmt, err := parseStatement[*nodes.IndexStmt]("CREATE INDEX ON t (c)" + formatWithClause(idx.GetOptions())); err == nil {
			def.Options = stmt.Options
		}
	}
	return def
}

// metadataIndexStmt parses the index's CREATE INDEX. When that does not parse,
// it takes the index's keys alone: a quoted identifier is a column, and so is a bare key unless it looks
// like an expression in pg_get_indexdef's shape, a function call or a
// parenthesized, cast, or spaced expression.
func metadataIndexStmt(schema, relation string, idx *metadata.IndexMetadata) (*nodes.IndexStmt, error) {
	if idx.GetName() == "" {
		return nil, errors.New("index has no name")
	}
	if stmt, err := parseStatement[*nodes.IndexStmt](IndexStatement(schema, relation, idx)); err == nil {
		// The table's partitions state their own indexes.
		stmt.Relation.Inh = false
		return stmt, nil
	}
	params := make([]nodes.Node, 0, len(idx.GetExpressions()))
	for i, expr := range idx.GetExpressions() {
		if expr == "" {
			continue
		}
		elem := &nodes.IndexElem{}
		if i < len(idx.GetDescending()) && idx.GetDescending()[i] {
			elem.Ordering = nodes.SORTBY_DESC
		}
		name := unquoteIdent(expr)
		if name == expr && (strings.ContainsAny(name, "( ") || strings.Contains(name, "::")) {
			if parsed, err := parseScalar("SELECT (" + expr + ")"); err == nil {
				elem.Expr = parsed
			} else {
				elem.Name = name
			}
		} else {
			elem.Name = name
		}
		params = append(params, elem)
	}
	return &nodes.IndexStmt{
		Idxname:      idx.GetName(),
		Relation:     &nodes.RangeVar{Schemaname: schema, Relname: relation},
		AccessMethod: idx.GetType(),
		IndexParams:  &nodes.List{Items: params},
		Unique:       idx.GetUnique(),
		Primary:      idx.GetPrimary(),
	}, nil
}

func metadataForeignKey(schema string, fk *metadata.ForeignKeyMetadata) ConstraintDef {
	refSchema := fk.GetReferencedSchema()
	if refSchema == "" {
		refSchema = schema
	}
	action, columns := deleteSetColumns(fk.GetOnDelete())
	return ConstraintDef{
		Name:             fk.GetName(),
		Type:             ConstraintFK,
		Columns:          fk.GetColumns(),
		RefSchema:        refSchema,
		RefTable:         fk.GetReferencedTable(),
		RefColumns:       fk.GetReferencedColumns(),
		FKUpdAction:      fkActionCode(fk.GetOnUpdate()),
		FKDelAction:      fkActionCode(action),
		DeleteSetColumns: columns,
		FKMatchType:      fkMatchCode(fk.GetMatchType()),
		Deferrable:       fk.GetDeferrable(),
		Deferred:         fk.GetInitiallyDeferred(),
		NotEnforced:      fk.GetNotEnforced(),
		SkipValidation:   fk.GetNotValidated(),
		// A key that does not state PERIOD may still use it; AddConstraint
		// infers it from the key it references (snapshotPeriodFK).
		FKWithPeriod: fk.GetPeriod(),
		PKWithPeriod: fk.GetPeriod(),
	}
}

// metadataConstraintStmt parses a CHECK or EXCLUDE constraint from its
// pg_get_constraintdef text; sync strips the CHECK keyword from checks.
func metadataConstraintStmt(o *metadataObject) (*nodes.AlterTableStmt, error) {
	def := o.exclude.GetExpression()
	if o.check != nil {
		def = "CHECK " + o.check.GetExpression()
	}
	return parseStatement[*nodes.AlterTableStmt](fmt.Sprintf("ALTER TABLE %s.%s ADD CONSTRAINT %s %s",
		quoteIdent(o.schema), quoteIdent(o.parent), quoteIdent(o.name), def))
}

// deleteSetColumns splits the columns off SET NULL ("a", "b"), which are
// empty when the action sets the whole key.
func deleteSetColumns(onDelete string) (action string, columns []string) {
	action, list, ok := strings.Cut(onDelete, " (")
	if !ok {
		return onDelete, nil
	}
	names, _ := splitIdentifierString(strings.TrimSuffix(list, ")"), ',')
	return action, names
}

func fkActionCode(action string) byte {
	switch strings.ToUpper(action) {
	case "RESTRICT":
		return 'r'
	case "CASCADE":
		return 'c'
	case "SET NULL":
		return 'n'
	case "SET DEFAULT":
		return 'd'
	default:
		return 'a'
	}
}

func fkMatchCode(match string) byte {
	switch strings.ToUpper(match) {
	case "FULL":
		return 'f'
	case "PARTIAL":
		return 'p'
	default:
		return 's'
	}
}

// --- Comments ---

// installMetadataComments sets the snapshot's comments. A comment whose
// object did not install is left out; the object is already in the report.
func (c *Catalog) installMetadataComments(meta *metadata.DatabaseSchemaMetadata) {
	for _, s := range meta.GetSchemas() {
		if s.GetName() == "" {
			continue
		}
		schema := quoteIdent(s.GetName())
		comment := func(target, text string) {
			if text == "" {
				return
			}
			if stmt, err := parseStatement[*nodes.CommentStmt]("COMMENT ON " + target + " IS " + quoteLiteral(text)); err == nil {
				_ = c.CommentObject(stmt)
			}
		}
		qualified := func(name string) string { return schema + "." + quoteIdent(name) }
		columns := func(relation string, cols []*metadata.ColumnMetadata) {
			for _, col := range cols {
				comment("COLUMN "+qualified(relation)+"."+quoteIdent(col.GetName()), col.GetComment())
				if name := col.GetNotNullConstraintName(); name != "" && !col.GetNullable() {
					comment("CONSTRAINT "+quoteIdent(name)+" ON "+qualified(relation), col.GetNotNullConstraintComment())
				}
			}
		}
		indexes := func(schemaName, relation string, idxs []*metadata.IndexMetadata) {
			qualified := func(name string) string { return quoteIdent(schemaName) + "." + quoteIdent(name) }
			for _, idx := range idxs {
				if isKeyIndex(idx) {
					comment("CONSTRAINT "+quoteIdent(idx.GetName())+" ON "+qualified(relation), idx.GetComment())
				} else {
					comment("INDEX "+qualified(idx.GetName()), idx.GetComment())
				}
			}
		}

		comment("SCHEMA "+schema, s.GetComment())
		for _, e := range s.GetEnumTypes() {
			comment("TYPE "+qualified(e.GetName()), e.GetComment())
		}
		for _, ct := range s.GetCompositeTypes() {
			comment("TYPE "+qualified(ct.GetName()), ct.GetComment())
			for _, a := range ct.GetAttributes() {
				comment("COLUMN "+qualified(ct.GetName())+"."+quoteIdent(a.GetName()), a.GetComment())
			}
		}
		for _, d := range s.GetDomains() {
			comment("DOMAIN "+qualified(d.GetName()), d.GetComment())
			for _, chk := range d.GetCheckConstraints() {
				comment("CONSTRAINT "+quoteIdent(chk.GetName())+" ON DOMAIN "+qualified(d.GetName()), chk.GetComment())
			}
		}
		for _, seq := range s.GetSequences() {
			comment("SEQUENCE "+qualified(seq.GetName()), seq.GetComment())
		}
		for _, t := range s.GetTables() {
			comment("TABLE "+qualified(t.GetName()), t.GetComment())
			columns(t.GetName(), t.GetColumns())
			indexes(s.GetName(), t.GetName(), t.GetIndexes())
			for _, fk := range t.GetForeignKeys() {
				comment("CONSTRAINT "+quoteIdent(fk.GetName())+" ON "+qualified(t.GetName()), fk.GetComment())
			}
			for _, chk := range t.GetCheckConstraints() {
				comment("CONSTRAINT "+quoteIdent(chk.GetName())+" ON "+qualified(t.GetName()), chk.GetComment())
			}
			for _, ex := range t.GetExcludeConstraints() {
				comment("CONSTRAINT "+quoteIdent(ex.GetName())+" ON "+qualified(t.GetName()), ex.GetComment())
			}
			forEachPartition(s.GetName(), t, func(partitionSchema string, p *metadata.TablePartitionMetadata) {
				partQualified := quoteIdent(partitionSchema) + "." + quoteIdent(p.GetName())
				comment("TABLE "+partQualified, p.GetComment())
				indexes(partitionSchema, p.GetName(), p.GetIndexes())
				for _, chk := range p.GetCheckConstraints() {
					comment("CONSTRAINT "+quoteIdent(chk.GetName())+" ON "+partQualified, chk.GetComment())
				}
				for _, ex := range p.GetExcludeConstraints() {
					comment("CONSTRAINT "+quoteIdent(ex.GetName())+" ON "+partQualified, ex.GetComment())
				}
				for _, nn := range p.GetNotNullConstraints() {
					if nn.GetName() != "" {
						comment("CONSTRAINT "+quoteIdent(nn.GetName())+" ON "+partQualified, nn.GetComment())
					}
				}
			})
		}
		for _, v := range s.GetViews() {
			comment("VIEW "+qualified(v.GetName()), v.GetComment())
			columns(v.GetName(), v.GetColumns())
		}
		for _, mv := range s.GetMaterializedViews() {
			comment("MATERIALIZED VIEW "+qualified(mv.GetName()), mv.GetComment())
			columns(mv.GetName(), mv.GetColumns())
			indexes(s.GetName(), mv.GetName(), mv.GetIndexes())
		}
		for _, et := range s.GetExternalTables() {
			comment("FOREIGN TABLE "+qualified(et.GetName()), et.GetComment())
			columns(et.GetName(), et.GetColumns())
			for _, chk := range et.GetCheckConstraints() {
				comment("CONSTRAINT "+quoteIdent(chk.GetName())+" ON "+qualified(et.GetName()), chk.GetComment())
			}
		}
		for _, fn := range s.GetFunctions() {
			if fn.GetSignature() == "" {
				continue
			}
			kind := "FUNCTION "
			if isProcedureDefinition(fn.GetDefinition()) {
				kind = "PROCEDURE "
			}
			comment(kind+routineCommentTarget(qualified, fn.GetName(), fn.GetSignature()), fn.GetComment())
		}
		for _, p := range s.GetProcedures() {
			if p.GetSignature() != "" {
				comment("PROCEDURE "+routineCommentTarget(qualified, p.GetName(), p.GetSignature()), p.GetComment())
			}
		}
	}
}

// --- Stand-ins ---

// A stand-in keeps an object's name and column names and types every column
// text, so it depends on no user object and the objects that use it resolve.

// replaceWithStandIn installs the stand-in of o, whose definition failed with
// err, and records the outcome in report. An extension's object that exists
// already, made by the extension's script, needs neither.
func (c *Catalog) replaceWithStandIn(o *metadataObject, err error, report *LoadMetadataReport) {
	switch standInErr := c.installStandIn(o); {
	case o.skipDump && isDuplicateObject(standInErr):
	case standInErr == nil:
		report.Degraded[o.key()] = err
	case errors.Is(standInErr, errNoStandIn):
		report.Missing[o.key()] = err
	default:
		report.Missing[o.key()] = standInErr
	}
}

var errNoStandIn = errors.New("no stand-in for this kind of object")

// setSnapshotSchemaOwner records the owner a snapshot reports for a schema,
// or clears the session-derived owner when the snapshot left it unspecified.
func (c *Catalog) setSnapshotSchemaOwner(o *metadataObject) {
	sch := c.schemaByName[o.schema]
	if sch == nil || sch.OID == PGCatalogNamespace || sch.OID == PGToastNamespace {
		return
	}
	owner := ""
	if o.schemaMeta != nil {
		owner = o.schemaMeta.GetOwner()
	}
	sch.OwnerName = owner
	if owner != "" {
		c.roles[owner] = true
	}
}

// setSnapshotTableOwner records the owner a snapshot reports for a table,
// on the table and its indexes. A snapshot is installed as the session user,
// which is not the owner the server reported.
func (c *Catalog) setSnapshotTableOwner(o *metadataObject) {
	if o.table == nil {
		return
	}
	owner := o.table.GetOwner()
	if owner != "" {
		c.roles[owner] = true
	}
	rel := c.GetRelation(o.schema, o.name)
	if rel == nil {
		return
	}
	rel.OwnerName = owner
	rel.OwnerExplicit = owner != ""
	for _, idx := range c.indexesByRel[rel.OID] {
		idx.OwnerName = owner
	}
	for _, seq := range c.sequenceByOID {
		if seq.OwnerRelOID == rel.OID {
			seq.OwnerName = owner
		}
	}
}

// installStandIn installs o's stand-in, or returns errNoStandIn for a kind
// without one. A function's stand-in keeps its argument types, so it cannot
// win calls meant for another overload.
func (c *Catalog) installStandIn(o *metadataObject) error {
	switch o.kind {
	case metadataEnum:
		return c.DefineEnum(&nodes.CreateEnumStmt{TypeName: metadataNameList(o.schema, o.name), Vals: &nodes.List{}})
	case metadataComposite:
		return c.DefineCompositeType(standInCompositeTypeStmt(o.schema, o.name, o.composite))
	case metadataDomain:
		return c.DefineDomain(&nodes.CreateDomainStmt{Domainname: metadataNameList(o.schema, o.name), Typname: textTypeName()})
	case metadataFunction:
		if stmt, sqlFunction := c.declaredStandInFunctionStmt(o); stmt != nil {
			first := c.oidGen.next
			if c.CreateFunctionStmt(stmt) == nil {
				for oid := first; sqlFunction && oid < c.oidGen.next; oid++ {
					if up := c.userProcs[oid]; up != nil {
						up.sqlStandIn = true
					}
				}
				return nil
			}
		}
		stmt, err := standInFunctionStmt(o.schema, o.function, o.procedure)
		if err != nil {
			return err
		}
		first := c.oidGen.next
		if err := c.CreateFunctionStmt(stmt); err != nil {
			return err
		}
		for oid := first; oid < c.oidGen.next; oid++ {
			if up := c.userProcs[oid]; up != nil {
				up.signatureStandIn = true
			}
		}
		return nil
	case metadataTable:
		if err := c.DefineRelation(standInTableStmt(o.schema, o.name, tableColumnNames(o.table)), 'r'); err != nil {
			return err
		}
		c.ownSerialSequences(o)
		c.setSnapshotTableOwner(o)
		return nil
	case metadataView:
		stmt, err := standInViewStmt(o.schema, o.name, standInColumnNames(o))
		if err != nil {
			return err
		}
		return c.DefineView(stmt)
	case metadataMatView:
		stmt, err := standInMatViewStmt(o.schema, o.name, standInColumnNames(o))
		if err != nil {
			return err
		}
		return c.ExecCreateTableAs(stmt)
	default:
		return errNoStandIn
	}
}

// declaredStandInFunctionStmt builds the stand-in of a function whose
// definition parses but does not install, in a language the catalog does
// not know (plv8) or with a body it cannot analyze: the definition with its
// body replaced. The function keeps its parameters, result and attributes as
// declared, so what reads its result type (an operator, a cast, a trigger, an
// operator class, an aggregate, an expression calling it) or its volatility
// sees what PostgreSQL holds. The body is an internal function's, which is
// never read during a load and which no expression inlines, and it has no
// planner support function, which only plans its calls. sqlFunction reports
// a SQL function, whose stand-in is marked (UserProc.sqlStandIn): the
// planner may inline the server's body, which the stand-in lacks. It
// returns nil when there is no definition or its result type is not in the
// catalog, where an internal function would make it a shell type; the
// stand-in built from the signature then returns text.
func (c *Catalog) declaredStandInFunctionStmt(o *metadataObject) (stmt *nodes.CreateFunctionStmt, sqlFunction bool) {
	def := o.createStmt
	if def == nil {
		return nil, false
	}
	if def.ReturnType != nil {
		if _, _, err := c.ResolveType(convertTypeNameToInternal(def.ReturnType)); err != nil {
			return nil, false
		}
	}
	var items []nodes.Node
	if def.Options != nil {
		items = def.Options.Items
	}
	sqlFunction = def.SqlBody != nil
	options := &nodes.List{}
	for _, item := range items {
		if de, ok := item.(*nodes.DefElem); ok {
			switch strings.ToLower(de.Defname) {
			case "language":
				sqlFunction = strings.EqualFold(defElemString(de), "sql")
				continue
			case "as", "support":
				continue
			}
		}
		options.Items = append(options.Items, item)
	}
	options.Items = append(options.Items,
		&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "internal"}},
		&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: o.name}}}},
	)
	return &nodes.CreateFunctionStmt{
		Funcname:   metadataNameList(o.schema, o.name),
		Parameters: def.Parameters,
		ReturnType: def.ReturnType,
		Options:    options,
	}, sqlFunction
}

// standInFunctionStmt builds a function's stand-in from its signature: the
// argument types and, unless it is a procedure, a text result, so calls by
// name still resolve. It is an internal function, as the declared stand-in
// is, which may take any argument type a SQL function may not (internal,
// cstring) and whose body no expression inlines. It stands in for a function whose definition does not
// parse (sync reports an internal function's definition as its prosrc alone)
// or whose declared form does not install. Its result and attributes are not
// the server's, so installStandIn marks it (UserProc.signatureStandIn), and
// what would refuse a statement for them takes it instead.
func standInFunctionStmt(schema string, fn *metadata.FunctionMetadata, procedure bool) (*nodes.CreateFunctionStmt, error) {
	argTypes, err := signatureArgTypes(fn.GetName(), fn.GetSignature())
	if err != nil {
		return nil, fmt.Errorf("function %q: %w", fn.GetName(), err)
	}
	stmt := &nodes.CreateFunctionStmt{
		Funcname:   metadataNameList(schema, fn.GetName()),
		ReturnType: textTypeName(),
		Options: &nodes.List{Items: []nodes.Node{
			&nodes.DefElem{Defname: "language", Arg: &nodes.String{Str: "internal"}},
			&nodes.DefElem{Defname: "as", Arg: &nodes.List{Items: []nodes.Node{&nodes.String{Str: fn.GetName()}}}},
		}},
	}
	if procedure {
		stmt.ReturnType = nil
		stmt.Options.Items = append(stmt.Options.Items, &nodes.DefElem{Defname: "isProcedure", Arg: &nodes.Boolean{Boolval: true}})
	}
	if len(argTypes) > 0 {
		params := make([]nodes.Node, 0, len(argTypes))
		for i, t := range argTypes {
			tn, err := parseTypeName(t)
			if err != nil {
				return nil, fmt.Errorf("function %q argument %d: %w", fn.GetName(), i+1, err)
			}
			params = append(params, &nodes.FunctionParameter{ArgType: tn, Mode: nodes.FUNC_PARAM_IN})
		}
		stmt.Parameters = &nodes.List{Items: params}
	}
	return stmt, nil
}

func standInCompositeTypeStmt(schema, name string, ct *metadata.CompositeTypeMetadata) *nodes.CompositeTypeStmt {
	var cols []nodes.Node
	for _, a := range ct.GetAttributes() {
		if a.GetName() != "" {
			cols = append(cols, &nodes.ColumnDef{Colname: a.GetName(), TypeName: textTypeName()})
		}
	}
	return &nodes.CompositeTypeStmt{
		Typevar:    &nodes.RangeVar{Schemaname: schema, Relname: name},
		Coldeflist: &nodes.List{Items: cols},
	}
}

func standInTableStmt(schema, name string, columns []string) *nodes.CreateStmt {
	items := make([]nodes.Node, 0, len(columns))
	for _, col := range columns {
		items = append(items, &nodes.ColumnDef{Colname: col, TypeName: textTypeName()})
	}
	return &nodes.CreateStmt{
		Relation:  &nodes.RangeVar{Schemaname: schema, Relname: name, Relpersistence: 'p'},
		TableElts: &nodes.List{Items: items},
	}
}

func standInViewStmt(schema, name string, columns []string) (*nodes.ViewStmt, error) {
	sel, err := standInSelect(columns)
	if err != nil {
		return nil, err
	}
	return &nodes.ViewStmt{
		View:  &nodes.RangeVar{Schemaname: schema, Relname: name, Relpersistence: 'p'},
		Query: sel,
	}, nil
}

func standInMatViewStmt(schema, name string, columns []string) (*nodes.CreateTableAsStmt, error) {
	sel, err := standInSelect(columns)
	if err != nil {
		return nil, err
	}
	return matViewStmt(schema, name, sel), nil
}

// standInSelect returns SELECT NULL::text AS <column>, ... with one unnamed
// column when there are no names.
func standInSelect(columns []string) (*nodes.SelectStmt, error) {
	targets := make([]string, 0, len(columns))
	for _, col := range columns {
		targets = append(targets, "NULL::text AS "+quoteIdent(col))
	}
	if len(targets) == 0 {
		targets = []string{"NULL::text"}
	}
	return parseSelect("SELECT " + strings.Join(targets, ", "))
}

func tableColumnNames(t *metadata.TableMetadata) []string {
	names := make([]string, 0, len(t.GetColumns()))
	for _, col := range t.GetColumns() {
		names = appendUniqueName(names, col.GetName())
	}
	return names
}

// standInColumnNames returns the columns a view's or materialized view's
// stand-in exposes: the view's own columns when sync reports them, else the
// ones its body outputs, else, when the body does not parse, the ones it reads.
func standInColumnNames(o *metadataObject) []string {
	var names []string
	columns := o.view.GetColumns()
	if o.kind == metadataMatView {
		columns = o.matView.GetColumns()
	}
	for _, col := range columns {
		names = appendUniqueName(names, col.GetName())
	}
	if len(names) > 0 {
		return names
	}
	if o.body != nil {
		return targetColumnNames(o.body)
	}
	deps := o.view.GetDependencyColumns()
	if o.kind == metadataMatView {
		deps = o.matView.GetDependencyColumns()
	}
	for _, dep := range deps {
		names = appendUniqueName(names, dep.GetColumn())
	}
	return names
}

// targetColumnNames returns the names of the columns a query outputs; a set
// operation takes them from its first branch.
func targetColumnNames(sel *nodes.SelectStmt) []string {
	for sel.Larg != nil {
		sel = sel.Larg
	}
	if sel.TargetList == nil {
		return nil
	}
	var names []string
	for _, item := range sel.TargetList.Items {
		if rt, ok := item.(*nodes.ResTarget); ok {
			name := rt.Name
			if name == "" {
				name = figureColName(rt.Val)
			}
			names = appendUniqueName(names, name)
		}
	}
	return names
}

func appendUniqueName(names []string, name string) []string {
	if name == "" || slices.Contains(names, name) {
		return names
	}
	return append(names, name)
}

// --- Parsing snapshot text ---

// parseTypeName parses a type as PostgreSQL formats it, such as
// "character varying(255)" or "public.status[]".
func parseTypeName(typ string) (*nodes.TypeName, error) {
	expr, err := parseScalar("SELECT NULL::" + typ)
	if err != nil {
		return nil, fmt.Errorf("type %q: %w", typ, err)
	}
	cast, ok := expr.(*nodes.TypeCast)
	if !ok {
		return nil, fmt.Errorf("type %q: parsed as %T", typ, expr)
	}
	return cast.TypeName, nil
}

// parseScalar parses a single-target SELECT and returns its expression.
func parseScalar(sql string) (nodes.Node, error) {
	sel, err := parseSelect(sql)
	if err != nil {
		return nil, err
	}
	if sel.TargetList == nil || len(sel.TargetList.Items) != 1 {
		return nil, errors.New("expected one target")
	}
	rt, ok := sel.TargetList.Items[0].(*nodes.ResTarget)
	if !ok {
		return nil, fmt.Errorf("expected a target, got %T", sel.TargetList.Items[0])
	}
	return rt.Val, nil
}

func parseSelect(sql string) (*nodes.SelectStmt, error) {
	return parseStatement[*nodes.SelectStmt](sql)
}

// parseStatement parses sql as exactly one statement of type T.
func parseStatement[T nodes.Node](sql string) (T, error) {
	var zero T
	list, err := pgparser.Parse(sql)
	if err != nil {
		return zero, err
	}
	if list == nil || len(list.Items) != 1 {
		n := 0
		if list != nil {
			n = len(list.Items)
		}
		return zero, fmt.Errorf("expected one statement, got %d", n)
	}
	stmt, ok := unwrapRawStmt(list.Items[0]).(T)
	if !ok {
		return zero, fmt.Errorf("expected %T, got %T", zero, unwrapRawStmt(list.Items[0]))
	}
	return stmt, nil
}

// userTypeRef returns the schema and name a type string refers to when it is
// schema-qualified, as sync reports user-defined types: "public.status",
// "public.status[]", or `"My Schema"."My Type"`.
func userTypeRef(typ string) (schema, name string, ok bool) {
	s := strings.TrimSpace(typ)
	for strings.HasSuffix(s, "[]") {
		s = strings.TrimSpace(strings.TrimSuffix(s, "[]"))
	}
	// Drop type modifiers, which start at the first parenthesis outside quotes.
	quoted := false
	for i := 0; i < len(s); i++ {
		if s[i] == '"' {
			quoted = !quoted
		} else if s[i] == '(' && !quoted {
			s = strings.TrimSpace(s[:i])
			break
		}
	}
	return splitQualifiedIdent(s)
}

// isProcedureDefinition reports whether a definition creates a procedure, even
// one that does not parse; pg_get_functiondef starts it CREATE OR REPLACE
// PROCEDURE.
func isProcedureDefinition(def string) bool {
	head := strings.Join(strings.Fields(strings.ToUpper(def[:min(len(def), 64)])), " ")
	return strings.HasPrefix(head, "CREATE PROCEDURE ") || strings.HasPrefix(head, "CREATE OR REPLACE PROCEDURE ")
}

// signatureArgTypes splits the argument types out of a signature, which sync
// writes as the function's name followed by its arguments in parentheses, as
// in "fn(integer, numeric(10,2))". The name can itself contain parentheses.
func signatureArgTypes(name, signature string) ([]string, error) {
	signature = strings.TrimPrefix(signature, name)
	open := strings.Index(signature, "(")
	if open < 0 {
		return nil, nil
	}
	closing := strings.LastIndex(signature, ")")
	if closing < open {
		return nil, fmt.Errorf("signature %q: unbalanced parentheses", signature)
	}
	inner := strings.TrimSpace(signature[open+1 : closing])
	if inner == "" {
		return nil, nil
	}
	var args []string
	depth, start, quoted := 0, 0, false
	for i := 0; i < len(inner); i++ {
		if inner[i] == '"' {
			quoted = !quoted
		}
		if quoted {
			continue
		}
		switch inner[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				args = append(args, strings.TrimSpace(inner[start:i]))
				start = i + 1
			}
		default:
		}
	}
	return append(args, strings.TrimSpace(inner[start:])), nil
}

// splitQualifiedIdent splits "schema.name", where either part may be a quoted
// identifier with doubled quotes inside.
func splitQualifiedIdent(s string) (schema, name string, ok bool) {
	var parts []string
	for i := 0; ; {
		var part strings.Builder
		if i < len(s) && s[i] == '"' {
			closed := false
			for i++; i < len(s); i++ {
				if s[i] == '"' {
					if i+1 < len(s) && s[i+1] == '"' {
						part.WriteByte('"')
						i++
						continue
					}
					i++
					closed = true
					break
				}
				part.WriteByte(s[i])
			}
			if !closed {
				return "", "", false
			}
		} else {
			start := i
			for i < len(s) && s[i] != '.' {
				i++
			}
			part.WriteString(s[start:i])
		}
		parts = append(parts, part.String())
		if i >= len(s) {
			break
		}
		if s[i] != '.' {
			return "", "", false
		}
		i++
	}
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// collateClause turns a collation as sync stores it, quoted as needed and
// schema-qualified outside pg_catalog, into a COLLATE clause.
func collateClause(collation string) *nodes.CollateClause {
	if collation == "" {
		return nil
	}
	if schema, name, ok := splitQualifiedIdent(collation); ok {
		return &nodes.CollateClause{Collname: metadataNameList(schema, name)}
	}
	return &nodes.CollateClause{Collname: metadataNameList("", unquoteIdent(collation))}
}

func metadataNameList(schema, name string) *nodes.List {
	if schema == "" {
		return &nodes.List{Items: []nodes.Node{&nodes.String{Str: name}}}
	}
	return &nodes.List{Items: []nodes.Node{&nodes.String{Str: schema}, &nodes.String{Str: name}}}
}

func textTypeName() *nodes.TypeName {
	return &nodes.TypeName{Names: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "text"}}}, Typemod: -1}
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func unquoteIdent(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return strings.ReplaceAll(s[1:len(s)-1], `""`, `"`)
	}
	return s
}

func routineCommentTarget(qualified func(string) string, name, sig string) string {
	var rawArgs string
	var hasParen bool
	if name != "" {
		for _, prefix := range []string{name, quoteIdent(name), quoteIdentifier(name)} {
			if rest, ok := strings.CutPrefix(sig, prefix); ok {
				if rest == "" {
					return qualified(name)
				}
				if strings.HasPrefix(rest, "(") {
					rawArgs = rest[1:]
					hasParen = true
					break
				}
			}
		}
	}
	if !hasParen {
		sigName, args, ok := splitRoutineIdentityNameAndArgs(sig)
		if !ok {
			if name != "" {
				return qualified(name)
			}
			return qualified(unquoteIdent(sig))
		}
		if name == "" {
			name = unquoteIdent(sigName)
		}
		rawArgs = args
	}
	_, strippedArgs, ok := strings.Cut(signatureTypesOnly("fn("+rawArgs), "(")
	if !ok {
		strippedArgs = rawArgs
	}
	return qualified(name) + "(" + strippedArgs
}
