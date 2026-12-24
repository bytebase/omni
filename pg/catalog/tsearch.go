package catalog

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	nodes "github.com/bytebase/omni/pg/ast"
)

// nsObject is a text search parser, template, dictionary or configuration:
// a row of pg_ts_parser, pg_ts_template, pg_ts_dict or pg_ts_config, which
// a schema holds by name. The catalog keeps them to look them up: Diff,
// SDL and migrations leave them out, as Bytebase's metadata carries none.
//
// pg: src/include/catalog/pg_ts_parser.h, pg_ts_template.h, pg_ts_dict.h, pg_ts_config.h
type nsObject struct {
	kind      nodes.ObjectType
	OID       uint32
	Namespace uint32
	Name      string
	// OwnerName is a dictionary's or configuration's owner, "" for one
	// initdb made. Parsers and templates have no owner.
	OwnerName string
	// builtin marks an object initdb made, and pinned one it pinned, which
	// nothing drops.
	builtin, pinned bool

	// funcs are a parser's or template's support functions that the
	// catalog keeps as routines, which it depends on.
	funcs []uint32
	// tokens are the token types a parser's lextype function lists, nil
	// when the catalog does not know them.
	tokens []tsToken
	// lextype is a parser's lextype function.
	lextype uint32
	// hasInit marks a template with an init method, and initFunc names it,
	// 0 for one the catalog does not keep.
	hasInit  bool
	initFunc uint32
	// template is a dictionary's template, 0 when the catalog does not
	// hold it, and options are its options.
	template uint32
	options  []tsOption
	// parser is a configuration's parser, 0 when unknown, and mappings its
	// map, in pg_ts_config_map's order. mapUnknown marks a map the catalog
	// does not know: one copied from such a map, or one a REPLACE of a
	// dictionary it does not hold changed.
	parser     uint32
	mappings   []tsMapping
	mapUnknown bool
}

// tsOption is a dictionary option, as pg_ts_dict.dictinitoption keeps it.
type tsOption struct {
	name string
	arg  nodes.Node
}

// tsMapping is a row of pg_ts_config_map: a dictionary a token type is
// mapped to, at position seq of its list. dict is 0 for a dictionary the
// catalog does not hold. stated marks a row a statement of the catalog
// made, which a configuration whose map the catalog does not know holds
// all the same.
type tsMapping struct {
	token  string
	seq    int
	dict   uint32
	stated bool
}

// nsKind describes a kind of nsObject: how PostgreSQL names it, the code
// of its pg_depend entries here, and its catalog's unique index on name
// and schema.
type nsKind struct {
	desc  string
	dep   byte
	index string
}

var nsKinds = map[nodes.ObjectType]nsKind{
	nodes.OBJECT_TSPARSER:        {"text search parser", 'P', "pg_ts_parser_prsname_index"},
	nodes.OBJECT_TSTEMPLATE:      {"text search template", 'M', "pg_ts_template_tmplname_index"},
	nodes.OBJECT_TSDICTIONARY:    {"text search dictionary", 'D', "pg_ts_dict_dictname_index"},
	nodes.OBJECT_TSCONFIGURATION: {"text search configuration", 'C', "pg_ts_config_cfgname_index"},
}

// isNsObjectKind reports whether the catalog keeps objects of kind as
// nsObjects.
func isNsObjectKind(kind nodes.ObjectType) bool {
	_, ok := nsKinds[kind]
	return ok
}

// nsKindOfDep returns the kind whose pg_depend code is dep.
func nsKindOfDep(dep byte) (nodes.ObjectType, bool) {
	for kind, k := range nsKinds {
		if k.dep == dep {
			return kind, true
		}
	}
	return 0, false
}

func (o *nsObject) desc() string { return nsKinds[o.kind].desc }
func (o *nsObject) dep() byte    { return nsKinds[o.kind].dep }

// nsKey is an nsObject's key in its catalog's unique index.
type nsKey struct {
	kind nodes.ObjectType
	ns   uint32
	name string
}

// nsObjectSet holds a catalog's nsObjects.
type nsObjectSet struct {
	byOID  map[uint32]*nsObject
	byName map[nsKey]*nsObject
}

func (r *nsObjectSet) add(o *nsObject) {
	r.byOID[o.OID] = o
	r.byName[nsKey{o.kind, o.Namespace, o.Name}] = o
}

func (r *nsObjectSet) remove(o *nsObject) {
	if r.byOID[o.OID] == o {
		delete(r.byOID, o.OID)
	}
	if key := (nsKey{o.kind, o.Namespace, o.Name}); r.byName[key] == o {
		delete(r.byName, key)
	}
}

// sorted returns, by OID, the objects for which keep is true.
func (r *nsObjectSet) sorted(keep func(*nsObject) bool) []*nsObject {
	var out []*nsObject
	for _, o := range r.byOID {
		if keep(o) {
			out = append(out, o)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OID < out[j].OID })
	return out
}

func (r *nsObjectSet) clone() *nsObjectSet {
	out := &nsObjectSet{byOID: make(map[uint32]*nsObject, len(r.byOID)), byName: make(map[nsKey]*nsObject, len(r.byName))}
	for _, o := range r.byOID {
		co := *o
		co.funcs = slices.Clone(o.funcs)
		co.options = slices.Clone(o.options)
		co.mappings = slices.Clone(o.mappings)
		out.add(&co)
	}
	return out
}

// builtinNsObjectBase is the first OID the catalog gives the text search
// objects initdb makes: below FirstNormalObjectId, as a server's are, and
// clear of the OIDs the catalog gives its other built-in objects.
const builtinNsObjectBase uint32 = 14000

// builtinNsOIDs numbers the text search objects the initdb of any release
// makes, in tsearch_builtins.tsv's order, so that one has the same OID in a
// catalog of every release.
var builtinNsOIDs = sync.OnceValue(func() map[nsKey]uint32 {
	kinds := map[string]nodes.ObjectType{"parser": nodes.OBJECT_TSPARSER, "template": nodes.OBJECT_TSTEMPLATE,
		"dictionary": nodes.OBJECT_TSDICTIONARY, "configuration": nodes.OBJECT_TSCONFIGURATION}
	out := map[nsKey]uint32{}
	oid := builtinNsObjectBase
	for _, line := range strings.Split(tsearchBuiltinsTSV, "\n") {
		f := strings.Split(line, "\t")
		if len(f) < 3 {
			continue
		}
		kind, ok := kinds[f[1]]
		if !ok {
			continue
		}
		if key := (nsKey{kind, PGCatalogNamespace, f[2]}); out[key] == 0 {
			out[key] = oid
			oid++
		}
	}
	return out
})

// rebaseNsObjects moves the catalog's objects of these kinds to its
// release, from the one whose built-in objects are old: one the old
// release's initdb made that this release's does not is gone, one this
// release's makes that the old one's did not is added, and any other keeps
// what the catalog holds of it.
func (c *Catalog) rebaseNsObjects(old *nsObjectSet) {
	fresh := c.builtinNsObjects()
	for _, o := range old.sorted(func(o *nsObject) bool { return fresh.byOID[o.OID] == nil }) {
		if held := c.nsObjs.byOID[o.OID]; held != nil {
			c.removeNsObject(held)
		}
	}
	for _, o := range fresh.sorted(func(o *nsObject) bool { return old.byOID[o.OID] == nil }) {
		if c.nsObjs.byName[nsKey{o.kind, o.Namespace, o.Name}] == nil {
			c.nsObjs.add(o)
		}
	}
}

// namedObjects returns the catalog's nsObjects, which it makes on first
// use from the built-in ones of its release.
func (c *Catalog) namedObjects() *nsObjectSet {
	if c.nsObjs == nil {
		c.nsObjs = c.builtinNsObjects()
	}
	return c.nsObjs
}

// builtinNsObjects makes the text search objects initdb makes in the
// catalog's release (tsearch_builtins.tsv).
//
// pg: src/include/catalog/pg_ts_parser.dat, pg_ts_template.dat, pg_ts_dict.dat, pg_ts_config.dat, pg_ts_config_map.dat
// pg: src/backend/snowball/snowball_create.pl
func (c *Catalog) builtinNsObjects() *nsObjectSet {
	r := &nsObjectSet{byOID: map[uint32]*nsObject{}, byName: map[nsKey]*nsObject{}}
	b := c.release.tsBuiltins()
	add := func(o *nsObject) {
		o.OID, o.Namespace, o.builtin = builtinNsOIDs()[nsKey{o.kind, PGCatalogNamespace, o.Name}], PGCatalogNamespace, true
		r.add(o)
	}
	internal := func(n int) []uint32 {
		out := make([]uint32, n)
		for i := range out {
			out[i] = INTERNALOID
		}
		return out
	}
	byName := func(kind nodes.ObjectType, name string) uint32 {
		if o := r.byName[nsKey{kind, PGCatalogNamespace, name}]; o != nil {
			return o.OID
		}
		panic(fmt.Sprintf("tsearch_builtins.tsv: no %s %s", nsKinds[kind].desc, name))
	}
	for _, p := range b.parsers {
		add(&nsObject{kind: nodes.OBJECT_TSPARSER, Name: p.name, pinned: p.pinned,
			lextype: c.builtinProcOID(p.fields[4], internal(1)), tokens: b.tokens[p.name]})
	}
	for _, t := range b.templates {
		o := &nsObject{kind: nodes.OBJECT_TSTEMPLATE, Name: t.name, pinned: t.pinned, hasInit: t.fields[0] != ""}
		if o.hasInit {
			o.initFunc = c.builtinProcOID(t.fields[0], internal(1))
		}
		add(o)
	}
	for _, d := range b.dicts {
		o := &nsObject{kind: nodes.OBJECT_TSDICTIONARY, Name: d.name, pinned: d.pinned,
			template: byName(nodes.OBJECT_TSTEMPLATE, d.fields[0])}
		for _, opt := range parseDictOptions(d.fields[1]) {
			o.options = append(o.options, opt)
		}
		add(o)
	}
	for _, cfg := range b.configs {
		add(&nsObject{kind: nodes.OBJECT_TSCONFIGURATION, Name: cfg.name, pinned: cfg.pinned,
			parser: byName(nodes.OBJECT_TSPARSER, cfg.fields[0])})
	}
	for _, m := range b.mappings {
		cfg := r.byName[nsKey{nodes.OBJECT_TSCONFIGURATION, PGCatalogNamespace, m.config}]
		cfg.mappings = append(cfg.mappings, tsMapping{token: m.token, seq: m.seq, dict: byName(nodes.OBJECT_TSDICTIONARY, m.dict)})
	}
	return r
}

// builtinProcOID returns the OID of pg_catalog's routine of a name taking
// args, 0 when the catalog does not hold it: snowball's, which initdb makes
// by SQL, are not among pg_proc.dat's.
func (c *Catalog) builtinProcOID(name string, args []uint32) uint32 {
	for _, p := range c.procByName[name] {
		if p.OID < FirstNormalObjectId && slices.Equal(p.ArgTypes, args) {
			return p.OID
		}
	}
	return 0
}

// nsObjectsUnknown reports whether an object of these kinds the catalog
// does not hold may exist all the same, where a language may (languagesUnknown):
// on a snapshot, which carries none; while an extension whose script the
// catalog does not bundle is installed, which may have made any; and in an
// SDL, which cannot declare one.
func (c *Catalog) nsObjectsUnknown() bool {
	return c.languagesUnknown()
}

// existenceUncertain reports whether an object the catalog holds may be
// gone from the database all the same: one initdb made but did not pin, on
// a snapshot, which a superuser may have dropped, renamed or moved.
func (c *Catalog) existenceUncertain(o *nsObject) bool {
	return c.snapshot && o.builtin && !o.pinned
}

// stateUncertain reports whether what the catalog holds of an object's
// state, a configuration's map or a dictionary's options, may differ from
// the database's: one initdb made, on a snapshot, which a superuser may
// have altered.
func (c *Catalog) stateUncertain(o *nsObject) bool {
	return c.snapshot && o.builtin
}

// mapKnown reports whether the catalog knows a configuration's map.
func (c *Catalog) mapKnown(cfg *nsObject) bool {
	return !c.stateUncertain(cfg) && !cfg.mapUnknown
}

// nsSearchPath is the search path a text search object or a conversion of
// a name given without a schema is looked for in: the temporary schema is
// left out.
//
// pg: src/backend/catalog/namespace.c — get_ts_parser_oid (namespaceId == myTempNamespace)
func (c *Catalog) nsSearchPath() []uint32 {
	var out []uint32
	for _, oid := range c.routineSearchPathWithCatalog() {
		if s := c.schemas[oid]; s != nil && c.isTempSchema(s) {
			continue
		}
		out = append(out, oid)
	}
	return out
}

// lookupNsObject finds the object of kind a possibly qualified name gives,
// as get_ts_parser_oid and its siblings do: in the schema the name gives,
// which must exist (3F000), or in the first schema of the search path that
// holds one. A missing one is refused (42704); nsObjectMayExist tells
// whether it may exist all the same.
//
// pg: src/backend/catalog/namespace.c — get_ts_parser_oid, get_ts_template_oid, get_ts_dict_oid, get_ts_config_oid
func (c *Catalog) lookupNsObject(kind nodes.ObjectType, names *nodes.List) (*nsObject, error) {
	r := c.namedObjects()
	schemaName, name := qualifiedName(names)
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, errUndefinedSchema(schemaName)
		}
		if o := r.byName[nsKey{kind, s.OID, name}]; o != nil {
			return o, nil
		}
	} else {
		for _, ns := range c.nsSearchPath() {
			if o := r.byName[nsKey{kind, ns, name}]; o != nil {
				return o, nil
			}
		}
	}
	return nil, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("%s %q does not exist", nsKinds[kind].desc, nameListToString(names))}
}

// nsObjectMayExist reports whether err, the refusal of lookupNsObject,
// refuses an object that may exist all the same (nsObjectsUnknown), or one
// in a schema a snapshot leaves out.
func (c *Catalog) nsObjectMayExist(err error) bool {
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	switch e.Code {
	case CodeUndefinedObject:
		return c.nsObjectsUnknown()
	case CodeUndefinedSchema:
		return c.snapshotMayHoldSchema(e.schema)
	}
	return false
}

// lookupNsObjectOrUnknown is lookupNsObject for a statement that goes on
// when the object may exist all the same: it returns nil for one.
func (c *Catalog) lookupNsObjectOrUnknown(kind nodes.ObjectType, names *nodes.List) (*nsObject, error) {
	o, err := c.lookupNsObject(kind, names)
	if err != nil && c.nsObjectMayExist(err) {
		return nil, nil
	}
	return o, err
}

// nsCollision returns the object of o's kind named name in schema ns, nil
// for none or for one that may be gone (existenceUncertain), which the
// catalog then forgets: the statement that collides with it may succeed.
func (c *Catalog) nsCollision(kind nodes.ObjectType, ns uint32, name string, self *nsObject) *nsObject {
	other := c.namedObjects().byName[nsKey{kind, ns, name}]
	if other == nil {
		return nil
	}
	if other != self && c.existenceUncertain(other) {
		c.removeNsObject(other)
		return nil
	}
	return other
}

// storeNsObject records an object a CREATE statement made in its schema,
// which the unique index on name and schema refuses when one of its kind
// holds the name already (23505), with its OID and owner and its
// dependencies on the routines it names.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSParser, DefineTSTemplate, DefineTSDictionary, DefineTSConfiguration (CatalogTupleInsert)
func (c *Catalog) storeNsObject(o *nsObject) error {
	if c.nsCollision(o.kind, o.Namespace, o.Name, nil) != nil {
		k := nsKinds[o.kind]
		return &Error{Code: CodeUniqueViolation, Message: fmt.Sprintf("duplicate key value violates unique constraint %q", k.index)}
	}
	o.OID = c.oidGen.Next()
	if o.kind == nodes.OBJECT_TSDICTIONARY || o.kind == nodes.OBJECT_TSCONFIGURATION {
		o.OwnerName = c.currentOwner()
	}
	c.namedObjects().add(o)
	for _, fn := range o.funcs {
		if fn != 0 && c.userProcs[fn] != nil {
			c.recordDependency(o.dep(), o.OID, 0, 'f', fn, 0, DepNormal)
		}
	}
	return nil
}

// nsDependents returns, by OID, the objects of these kinds that depend on
// o: the configurations of a parser or that map a dictionary, and the
// dictionaries of a template.
//
// pg: src/backend/commands/tsearchcmds.c — makeDictionaryDependencies, makeConfigurationDependencies
func (c *Catalog) nsDependents(o *nsObject) []*nsObject {
	return c.namedObjects().sorted(func(d *nsObject) bool {
		switch o.kind {
		case nodes.OBJECT_TSPARSER:
			return d.kind == nodes.OBJECT_TSCONFIGURATION && d.parser == o.OID
		case nodes.OBJECT_TSTEMPLATE:
			return d.kind == nodes.OBJECT_TSDICTIONARY && d.template == o.OID
		case nodes.OBJECT_TSDICTIONARY:
			return d.kind == nodes.OBJECT_TSCONFIGURATION && slices.ContainsFunc(d.mappings, func(m tsMapping) bool { return m.dict == o.OID })
		}
		return false
	})
}

// nsObjectDependedOn reports whether something outside the drop, which
// inDrop tells, depends on o: an object of these kinds the catalog knows
// to (dependsKnown), or any other object.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects, reportDependentObjects
func (c *Catalog) nsObjectDependedOn(o *nsObject, inDrop func(objType byte, oid uint32) bool) bool {
	for _, d := range c.nsDependents(o) {
		if !inDrop(d.dep(), d.OID) && c.dependsKnown(d, o) {
			return true
		}
	}
	for _, dep := range c.findNormalDependents(o.dep(), o.OID) {
		if !inDrop(dep.ObjType, dep.ObjOID) {
			return true
		}
	}
	return false
}

// dependsKnown reports whether the catalog knows that d, which nsDependents
// finds depending on o, does: d may be gone (existenceUncertain), and a
// configuration whose map it does not know maps o for certain only through
// a row a statement made.
func (c *Catalog) dependsKnown(d, o *nsObject) bool {
	if c.existenceUncertain(d) {
		return false
	}
	if o.kind != nodes.OBJECT_TSDICTIONARY || c.mapKnown(d) {
		return true
	}
	return slices.ContainsFunc(d.mappings, func(m tsMapping) bool { return m.dict == o.OID && m.stated })
}

// dropNsObject drops o, and under cascade what depends on it first.
func (c *Catalog) dropNsObject(o *nsObject, cascade bool) {
	if c.namedObjects().byOID[o.OID] != o {
		return
	}
	if cascade {
		done, ok := c.beginDrop(o.dep(), o.OID)
		if !ok {
			return
		}
		c.dropNsDependents(o)
		done()
	}
	c.removeNsObject(o)
}

// dropNsDependents drops what depends on o, for a cascaded drop of o.
func (c *Catalog) dropNsDependents(o *nsObject) {
	for _, d := range c.nsDependents(o) {
		c.dropNsObject(d, true)
	}
	c.dropDependents(o.dep(), o.OID)
}

// removeNsObject unregisters o.
func (c *Catalog) removeNsObject(o *nsObject) {
	c.namedObjects().remove(o)
	delete(c.extensionMembers, o.OID)
	c.removeDepsOf(o.dep(), o.OID)
	c.removeDepsOn(o.dep(), o.OID)
}

// nsObjectByDep returns the object of a pg_depend code and OID, nil for
// none.
func (c *Catalog) nsObjectByDep(dep byte, oid uint32) *nsObject {
	kind, ok := nsKindOfDep(dep)
	if !ok || c.nsObjs == nil {
		return nil
	}
	if o := c.nsObjs.byOID[oid]; o != nil && o.kind == kind {
		return o
	}
	return nil
}

// searchObjectIn returns the text search configuration a regconfig
// constant names, or the dictionary a regdictionary one does, which
// regconfigin and regdictionaryin look up when the expression is parsed,
// so that what stores the expression depends on it. It returns 0 for an
// OID written as a number and for a name the catalog does not resolve,
// which it leaves for the server to judge.
//
// pg: src/backend/utils/adt/regproc.c — regconfigin, regdictionaryin
func (c *Catalog) searchObjectIn(typ uint32, text string) uint32 {
	parts := regclassParts(text)
	if len(parts) == 0 || len(parts) > 3 || strings.Trim(text, "0123456789") == "" {
		return 0
	}
	names := &nodes.List{}
	for _, p := range parts {
		names.Items = append(names.Items, &nodes.String{Str: p})
	}
	kind := nodes.OBJECT_TSCONFIGURATION
	if typ == REGDICTIONARYOID {
		kind = nodes.OBJECT_TSDICTIONARY
	}
	o, err := c.lookupNsObject(kind, names)
	if err != nil {
		return 0
	}
	return o.OID
}

// nsObjectByOID returns the object of these kinds of an OID, nil for none.
func (c *Catalog) nsObjectByOID(oid uint32) *nsObject {
	if c.nsObjs == nil {
		return nil
	}
	return c.nsObjs.byOID[oid]
}

// nsObjectNames returns the names a DROP, COMMENT or ALTER statement gives
// an object of these kinds.
func nsObjectNames(obj nodes.Node) *nodes.List {
	switch n := obj.(type) {
	case *nodes.List:
		return n
	case *nodes.String:
		return &nodes.List{Items: []nodes.Node{n}}
	}
	return &nodes.List{}
}

// pinnedDropError refuses a drop of an object initdb pinned.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (IsPinnedObject)
func pinnedDropError(desc, name string) error {
	return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s %s because it is required by the database system", desc, name)}
}

// removeNsObjects runs DROP of text search objects: each is looked up, a
// missing one skipped under IF EXISTS; then none may be pinned, belong to
// an extension, or have dependents outside the drop without CASCADE, which
// drops them too.
//
// pg: src/backend/commands/dropcmds.c — RemoveObjects, does_not_exist_skipping
// pg: src/backend/catalog/dependency.c — performMultipleDeletions, findDependentObjects
func (c *Catalog) removeNsObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	kind := nodes.ObjectType(stmt.RemoveType)
	var targets []*nsObject
	inTargets := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		names := nsObjectNames(obj)
		o, err := c.lookupNsObject(kind, names)
		if err != nil {
			if stmt.Missing_ok && missingObject(err) {
				if schemaName, _ := qualifiedName(names); schemaName != "" && c.schemaByName[schemaName] == nil {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("schema %q does not exist, skipping", schemaName))
				} else {
					c.addWarning(CodeWarningSkip, fmt.Sprintf("%s %q does not exist, skipping", nsKinds[kind].desc, nameListToString(names)))
				}
				continue
			}
			if c.nsObjectMayExist(err) {
				continue
			}
			return err
		}
		if !inTargets[o.OID] {
			inTargets[o.OID] = true
			targets = append(targets, o)
		}
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	inDrop := func(objType byte, oid uint32) bool {
		o := c.nsObjectByDep(objType, oid)
		return o != nil && inTargets[o.OID]
	}
	for _, o := range targets {
		if o.pinned {
			return pinnedDropError(o.desc(), quoteIdentifier(o.Name))
		}
		if ext, ok := c.extensionMembers[o.OID]; ok && !c.extensionsDropping[ext] {
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
				"cannot drop %s %s because extension %s requires it\nHint: You can drop extension %s instead.", o.desc(), quoteIdentifier(o.Name), ext, ext)}
		}
		if !cascade && c.nsObjectDependedOn(o, inDrop) {
			return errDependentObjects(o.desc(), o.Name)
		}
	}
	if cascade {
		if err := c.refusePinnedNsReached(targets); err != nil {
			return err
		}
		if err := c.dropReachedExtensions(targets); err != nil {
			return err
		}
	}
	for _, o := range targets {
		c.dropNsObject(o, cascade)
	}
	return nil
}

// extensionsOfNsDependents returns, sorted, the extensions outside names
// that hold an object a cascaded drop of targets reaches: one of targets,
// an object of these kinds that depends on one, in turn, or another object
// depending on one. PostgreSQL drops the extension holding a member it
// reaches instead of the member; a drop refuses a member it names before.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_EXTENSION)
func (c *Catalog) extensionsOfNsDependents(names map[string]bool, targets []*nsObject) []string {
	seen := map[uint32]bool{}
	var out []string
	add := func(oid uint32) {
		if name := c.extensionMembers[oid]; name != "" && !names[name] && !c.extensionsDropping[name] && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	queue := slices.Clone(targets)
	for _, o := range targets {
		seen[o.OID] = true
		add(o.OID)
	}
	for len(queue) > 0 {
		o := queue[0]
		queue = queue[1:]
		for _, d := range c.nsDependents(o) {
			if !seen[d.OID] {
				seen[d.OID] = true
				add(d.OID)
				queue = append(queue, d)
			}
		}
		for _, dep := range c.findNormalDependents(o.dep(), o.OID) {
			add(dep.ObjOID)
		}
	}
	sort.Strings(out)
	return out
}

// nsObjectsDropOwnedTakes returns, by OID, the objects of these kinds a
// DROP OWNED ... CASCADE of owners takes first: those they own, those of
// the extensions it drops (inOwnedExt), and those depending on a routine
// they own.
func (c *Catalog) nsObjectsDropOwnedTakes(owners map[string]bool, inOwnedExt func(uint32) bool) []*nsObject {
	if c.nsObjs == nil {
		return nil
	}
	return c.nsObjs.sorted(func(o *nsObject) bool {
		if o.OwnerName != "" && owners[o.OwnerName] || inOwnedExt(o.OID) {
			return true
		}
		return slices.ContainsFunc(o.funcs, func(fn uint32) bool {
			up := c.userProcs[fn]
			return up != nil && (owners[up.OwnerName] || inOwnedExt(fn))
		})
	})
}

// refusePinnedNsReached refuses a cascaded drop of targets that reaches an
// object of these kinds initdb pinned, as a pinned configuration a user's
// dictionary was mapped in: PostgreSQL checks every object it reaches.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (IsPinnedObject)
func (c *Catalog) refusePinnedNsReached(targets []*nsObject) error {
	seen := map[uint32]bool{}
	queue := slices.Clone(targets)
	for _, o := range targets {
		seen[o.OID] = true
	}
	for len(queue) > 0 {
		o := queue[0]
		queue = queue[1:]
		for _, d := range c.nsDependents(o) {
			if seen[d.OID] || !c.dependsKnown(d, o) {
				continue
			}
			if d.pinned {
				return pinnedDropError(d.desc(), quoteIdentifier(d.Name))
			}
			seen[d.OID] = true
			queue = append(queue, d)
		}
	}
	return nil
}

// dropReachedExtensions drops, with CASCADE, the extensions a cascaded
// drop of targets reaches (extensionsOfNsDependents).
func (c *Catalog) dropReachedExtensions(targets []*nsObject) error {
	exts := c.extensionsOfNsDependents(nil, targets)
	if len(exts) == 0 {
		return nil
	}
	names := &nodes.List{}
	for _, name := range exts {
		names.Items = append(names.Items, &nodes.String{Str: name})
	}
	return c.removeExtensionObjects(&nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_EXTENSION),
		Objects:    names,
		Behavior:   int(nodes.DROP_CASCADE),
	})
}

// renameNsObject runs ALTER ... RENAME TO of a text search object: the new
// name must be free in its schema.
//
// pg: src/backend/commands/alter.c — AlterObjectRename_internal, report_namespace_conflict
func (c *Catalog) renameNsObject(stmt *nodes.RenameStmt) error {
	o, err := c.lookupNsObject(stmt.RenameType, nsObjectNames(stmt.Object))
	if err != nil {
		if c.nsObjectMayExist(err) {
			return nil
		}
		return err
	}
	if c.nsCollision(o.kind, o.Namespace, stmt.Newname, o) != nil {
		return errNamespaceConflict(o.desc(), stmt.Newname, c.schemas[o.Namespace])
	}
	r := c.namedObjects()
	r.remove(o)
	o.Name = stmt.Newname
	r.add(o)
	return nil
}

// errNamespaceConflict refuses a name an object of its kind holds in
// schema s.
//
// pg: src/backend/commands/alter.c — report_namespace_conflict
func errNamespaceConflict(desc, name string, s *Schema) error {
	schemaName := ""
	if s != nil {
		schemaName = s.Name
	}
	return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("%s %q already exists in schema %q", desc, name, schemaName)}
}

// alterNsObjectNamespace runs ALTER ... SET SCHEMA of a text search object,
// which checkSchemaMoveObject found: a move to the schema it is in does
// nothing, one into or out of a temporary schema is refused, and its name
// must be free in the new schema.
//
// pg: src/backend/commands/alter.c — AlterObjectNamespace_internal
// pg: src/backend/catalog/namespace.c — CheckSetNamespace
func (c *Catalog) alterNsObjectNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	o, err := c.lookupNsObjectOrUnknown(stmt.ObjectType, nsObjectNames(stmt.Object))
	if err != nil {
		return err
	}
	if o == nil {
		if c.isTempSchema(newSchema) {
			return &Error{Code: CodeFeatureNotSupported, Message: "cannot move objects into or out of temporary schemas"}
		}
		return nil
	}
	return c.moveNsObject(o, newSchema)
}

// moveNsObject moves o to schema s, as AlterObjectNamespace_internal does.
func (c *Catalog) moveNsObject(o *nsObject, s *Schema) error {
	if o.Namespace == s.OID {
		return nil
	}
	if old := c.schemas[o.Namespace]; c.isTempSchema(s) || old != nil && c.isTempSchema(old) {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot move objects into or out of temporary schemas"}
	}
	if s.OID == PGToastNamespace || o.Namespace == PGToastNamespace {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot move objects into or out of TOAST schema"}
	}
	if c.nsCollision(o.kind, s.OID, o.Name, o) != nil {
		return errNamespaceConflict(o.desc(), o.Name, s)
	}
	r := c.namedObjects()
	r.remove(o)
	o.Namespace = s.OID
	r.add(o)
	return nil
}

// alterNsObjectOwner runs ALTER ... OWNER TO of a text search dictionary or
// configuration, which looks the new owner up first.
//
// pg: src/backend/commands/alter.c — ExecAlterOwnerStmt, AlterObjectOwner_internal
func (c *Catalog) alterNsObjectOwner(stmt *nodes.AlterOwnerStmt) error {
	if err := c.checkNewOwner(stmt); err != nil {
		return err
	}
	o, err := c.lookupNsObjectOrUnknown(stmt.ObjectType, nsObjectNames(stmt.Object))
	if err != nil || o == nil || stmt.Newowner == nil {
		return err
	}
	o.OwnerName = c.ownerRoleName(stmt.Newowner)
	return nil
}

// nsObjectMember returns the extension member address of the text search
// object a statement names, none for one that may exist all the same.
func (c *Catalog) nsObjectMember(kind nodes.ObjectType, object nodes.Node) (memberAddress, error) {
	o, err := c.lookupNsObjectOrUnknown(kind, nsObjectNames(object))
	if err != nil || o == nil {
		return memberAddress{}, err
	}
	return memberAddress{desc: o.desc() + " " + o.Name, oids: []uint32{o.OID}}, nil
}

// nsObjectsIn returns, by OID, the objects of these kinds schema s holds.
func (c *Catalog) nsObjectsIn(s *Schema) []*nsObject {
	if c.nsObjs == nil {
		return nil
	}
	return c.nsObjs.sorted(func(o *nsObject) bool { return o.Namespace == s.OID })
}

// refusePinnedNsObjectIn refuses a drop of schema s, which reaches what it
// holds, when it holds an object initdb pinned that a superuser moved
// there.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (IsPinnedObject)
func (c *Catalog) refusePinnedNsObjectIn(s *Schema) error {
	for _, o := range c.nsObjectsIn(s) {
		if o.pinned {
			return pinnedDropError(o.desc(), quoteIdentifier(s.Name)+"."+quoteIdentifier(o.Name))
		}
	}
	return nil
}

// dropNsObjectsIn drops the objects of these kinds schema s holds, with
// what depends on them, for DROP SCHEMA ... CASCADE.
func (c *Catalog) dropNsObjectsIn(s *Schema) {
	for _, o := range c.nsObjectsIn(s) {
		c.dropNsObject(o, true)
	}
}

// ownedNsObjects returns, by OID, the dictionaries and configurations a
// role in owners owns.
func (c *Catalog) ownedNsObjects(owners map[string]bool) []*nsObject {
	if c.nsObjs == nil {
		return nil
	}
	return c.nsObjs.sorted(func(o *nsObject) bool { return o.OwnerName != "" && owners[o.OwnerName] })
}

// reassignNsObjects gives the objects of these kinds a role in owners owns
// to newOwner.
func (c *Catalog) reassignNsObjects(owners map[string]bool, newOwner string) {
	for _, o := range c.ownedNsObjects(owners) {
		o.OwnerName = newOwner
	}
}

// nsObjectOwnedBy reports whether role owns an object of these kinds.
func (c *Catalog) nsObjectOwnedBy(role string) bool {
	return len(c.ownedNsObjects(map[string]bool{role: true})) > 0
}

// pinnedNsMember describes a pinned object of these kinds that is a member
// of an extension, for the refusal of a drop of the extension, "" when oid
// is not one; ok reports that oid is an object of these kinds.
func (c *Catalog) pinnedNsMember(oid uint32) (desc string, ok bool) {
	if c.nsObjs == nil {
		return "", false
	}
	o := c.nsObjs.byOID[oid]
	if o == nil {
		return "", false
	}
	if !o.pinned {
		return "", true
	}
	return o.desc() + " " + quoteIdentifier(o.Name), true
}

// checkNsObjectName refuses the name a COMMENT names when the catalog
// knows it is missing.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address
func (c *Catalog) checkNsObjectName(kind nodes.ObjectType, object nodes.Node) error {
	_, err := c.lookupNsObjectOrUnknown(kind, nsObjectNames(object))
	return err
}
