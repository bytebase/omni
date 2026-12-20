package pgsource

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// An Operation is what PostgreSQL dispatches a DDL statement to (design
// §3.2): a statement's node tag and the sub-kind its dispatch switches on.
type Operation struct {
	// Name is the node without T_ and Stmt, then the keyword and the
	// sub-kind without OBJECT_: "AlterTable VIEW AT_ColumnDefault",
	// "Rename VIEW COLUMN", "Drop TABLE", "Drop default", "Define AGGREGATE",
	// "AlterDomain T", "CreateTrig".
	Name string
	// Keyword is the relation keyword of a keyword operation, as SQL writes
	// it after ALTER ("MATERIALIZED VIEW"); "" otherwise.
	Keyword string
	Node    string // the node tag: T_AlterTableStmt
	// Subkind is the label its arm is dispatched by: AT_DropColumn,
	// OBJECT_TABLE, 'T'; "default" for a switch's default arm; "" for a
	// statement dispatched by its node tag alone.
	Subkind string
	// Types are the object types an operation with one arm for many covers:
	// a default arm's (the grammar's types less the labeled ones), or a
	// statement's whose dispatch does not switch on its type (COMMENT).
	Types []string
	// Scope is "yes", or "no:" and why: cluster (an object outside a
	// database, design D1), privileges, security-label, not-ddl, or
	// not-in-grammar (a label the grammar never produces).
	Scope string
	// Targets says, for an ALTER TABLE subcommand under a keyword, whether
	// the subcommand's ATSimplePermissions admits the relation kind the
	// keyword names: "yes", "no" (every such statement is refused), or "?"
	// (the subcommand checks the kind elsewhere). "" for other operations.
	Targets string
	// Internal are the ALTER TABLE subcommands PostgreSQL makes up that
	// this operation queues (AT_ReAddIndex from ALTER COLUMN TYPE): their
	// arms count as its own.
	Internal []string
	// Grammar names, for a keyword operation, the gram.y alternatives it
	// comes from, as rule:index into Grammar.Rules[rule].Alts: the
	// statement's under the keyword, then the subcommand's.
	Grammar string
	// Guarded are the guards (guards.tsv) whose code the operation does not
	// run, because no code it runs meets their condition.
	Guarded []string
	// Kinds are the expression kinds (EXPR_KIND_X) it analyzes, which
	// select its sites below a shared function.
	Kinds []string
	// Statements are the operations of the internal statements it builds
	// and hands to the utility dispatch (CreateSeq for an identity
	// column's sequence): their reach counts as its own (design §3.2).
	Statements []string
	Group      string   // its entry group: the first operation, by name, with its entries
	Entries    []string // the functions its dispatch arms call, as file:function

	keys  keyset
	seeds []seed
}

// A keyset is what an operation selects arms by, per switch family.
type keyset map[string]map[string]bool

func (k keyset) clone() keyset {
	out := keyset{}
	for f, m := range k {
		out[f] = map[string]bool{}
		for v := range m {
			out[f][v] = true
		}
	}
	return out
}

func (k keyset) add(family string, vs ...string) {
	if k[family] == nil {
		k[family] = map[string]bool{}
	}
	for _, v := range vs {
		k[family][v] = true
	}
}

// A seed is code of a top-level dispatch function that one operation runs:
// its arm, without the arms of a nested switch it does not take.
type seed struct {
	node    *fnode
	from    int
	to      int
	without [][2]int
}

func (s seed) holds(off int) bool {
	if off < s.from || off >= s.to {
		return false
	}
	for _, w := range s.without {
		if off >= w[0] && off < w[1] {
			return false
		}
	}
	return true
}

// transparent are the dispatch functions between a statement and the code
// that runs it: the functions their selected arms call are the operation's
// entries, at depth 0, as if the dispatch arm called them directly.
var transparent = map[string]bool{
	"ExecDropStmt": true, "ExecRenameStmt": true, "ExecAlterObjectSchemaStmt": true, "ExecAlterOwnerStmt": true,
	"AlterTable": true, "AlterTableInternal": true, "ATController": true,
	"ATPrepCmd": true, "ATRewriteCatalogs": true, "ATExecCmd": true,
}

// stops are functions the walk never enters: they dispatch a statement of
// their own, which is another operation.
var stops = map[string]bool{"ProcessUtility": true, "standard_ProcessUtility": true, "ProcessUtilitySlow": true}

// subDispatch names the function that dispatches each of these statements
// by object type.
var subDispatch = map[string]string{
	"T_DropStmt":              "ExecDropStmt",
	"T_RenameStmt":            "ExecRenameStmt",
	"T_AlterObjectSchemaStmt": "ExecAlterObjectSchemaStmt",
	"T_AlterOwnerStmt":        "ExecAlterOwnerStmt",
}

// typeFields are the fields that hold a statement's object type.
var typeFields = []string{"objtype", "removeType", "renameType", "objectType", "kind", "relkind"}

var (
	notDDL = set("Call", "CheckPoint", "ClosePortal", "Cluster", "ConstraintsSet", "Copy", "Deallocate",
		"DeclareCursor", "Discard", "Do", "Execute", "Explain", "Fetch", "Listen", "Load", "Lock", "Notify",
		"Prepare", "RefreshMatView", "Reindex", "Transaction", "Truncate", "Unlisten", "Vacuum", "VariableSet",
		"VariableShow", "AlterSystem")
	clusterNodes = set("CreateRole", "AlterRole", "AlterRoleSet", "DropRole", "GrantRole", "ReassignOwned",
		"DropOwned", "Createdb", "AlterDatabase", "AlterDatabaseSet", "AlterDatabaseRefreshColl", "Dropdb",
		"CreateTableSpace", "DropTableSpace", "AlterTableSpaceOptions", "AlterTableMoveAll",
		"CreateSubscription", "AlterSubscription", "DropSubscription", "CreateEventTrig", "AlterEventTrig")
	clusterTypes = set("OBJECT_DATABASE", "OBJECT_ROLE", "OBJECT_TABLESPACE", "OBJECT_SUBSCRIPTION",
		"OBJECT_EVENT_TRIGGER", "OBJECT_PARAMETER_ACL")
	keywordSQL = map[string]string{
		"OBJECT_TABLE": "TABLE", "OBJECT_INDEX": "INDEX", "OBJECT_SEQUENCE": "SEQUENCE", "OBJECT_VIEW": "VIEW",
		"OBJECT_MATVIEW": "MATERIALIZED VIEW", "OBJECT_FOREIGN_TABLE": "FOREIGN TABLE", "OBJECT_TYPE": "TYPE",
	}
	// keywordTargets are the ATT_ flags a relation of the keyword's kind
	// matches in ATSimplePermissions. ALTER TABLE takes a relation of any
	// kind but a composite type (RangeVarCallbackForAlterRelation).
	keywordTargets = map[string][]string{
		"OBJECT_INDEX":         {"ATT_INDEX", "ATT_PARTITIONED_INDEX"},
		"OBJECT_SEQUENCE":      {"ATT_SEQUENCE"},
		"OBJECT_VIEW":          {"ATT_VIEW"},
		"OBJECT_MATVIEW":       {"ATT_MATVIEW"},
		"OBJECT_FOREIGN_TABLE": {"ATT_FOREIGN_TABLE"},
		"OBJECT_TYPE":          {"ATT_COMPOSITE_TYPE"},
	}
)

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func baseName(tag string) string {
	return strings.TrimSuffix(strings.TrimPrefix(tag, "T_"), "Stmt")
}

func short(label string) string {
	label = strings.TrimPrefix(label, "OBJECT_")
	return strings.Trim(label, "'")
}

// A Table is the operation table of one release.
type Table struct {
	Operations []Operation
	Sites      []Site   // the DDL sites
	Reach      []Reach  // each in-scope group's reach
	Internal   []string // the ALTER TABLE subcommands PostgreSQL makes up
	Groups     []Group  // the entry groups
	Unresolved []string // dispatch labels or grammar pairs the table could not place
	t          *tree    // for tests
	g          *graph   // for tests
	gr         *Grammar // for tests
	ops        []*Operation
}

// A Group is an entry group: the operations that call the same entries.
type Group struct {
	Name       string
	Operations []string
	Entries    []string
	InScope    bool
}

// A Reach is a site an entry group reaches, at the fewest calls.
type Reach struct {
	Group string
	Site  string // the site's Key
	Depth int
}

// ReadTable builds the operation table of the tree at root.
//
// guards (ReadGuards) leave out the code an operation cannot run.
func ReadTable(root string, guards []Guard) (*Table, error) {
	t, err := load(root)
	if err != nil {
		return nil, err
	}
	g, err := newGraph(t)
	if err != nil {
		return nil, err
	}
	gr, err := ReadGrammar(root)
	if err != nil {
		return nil, err
	}
	major, err := treeMajor(root)
	if err != nil {
		return nil, err
	}
	b := &builder{t: t, g: g, gr: gr, cache: map[string]*expansion{}, guards: guards, major: major}
	if err := b.guardRanges(); err != nil {
		return nil, err
	}
	if err := b.internalSubcommands(root); err != nil {
		return nil, err
	}
	if err := b.operations(); err != nil {
		return nil, err
	}
	b.index()
	return b.table(), nil
}

type builder struct {
	major    int // the tree's major release
	t        *tree
	g        *graph
	gr       *Grammar
	ops      []*Operation
	internal map[string]bool
	cache    map[string]*expansion
	missing  []string
	guards   []Guard
	ranges   map[*fnode]map[int][][2]int // each guard's code, by function

	byName     map[string]*Operation   // the operations, by name
	byNode     map[string][]*Operation // the operations, by node tag
	returned   map[*fnode][]madeStmt   // memo of returnsMade
	runsReturn map[*fnode]bool         // the functions whose returned statements a dispatch arm runs
}

var alterTableTypeRE = regexp.MustCompile(`(?s)typedef\s+enum\s+AlterTableType\s*\{(.*?)\}\s*AlterTableType\s*;`)

// internalSubcommands reads the ALTER TABLE subcommands PostgreSQL makes up:
// the members of AlterTableType (parsenodes.h) that no gram.y alternative
// assigns to a subtype.
func (b *builder) internalSubcommands(root string) error {
	src, err := os.ReadFile(filepath.Join(root, "src", "include", "nodes", "parsenodes.h"))
	if err != nil {
		return err
	}
	m := newMasker(src, nil)
	m.feed(0, len(src))
	mm := alterTableTypeRE.FindSubmatch(m.out)
	if mm == nil {
		return fmt.Errorf("parsenodes.h: no AlterTableType")
	}
	produced := map[string]bool{}
	for _, r := range b.gr.Rules {
		for i := range r.Alts {
			for _, v := range b.gr.subtypes(&r.Alts[i]) {
				produced[v] = true
			}
		}
	}
	b.internal = map[string]bool{}
	for _, id := range regexp.MustCompile(`\bAT_[A-Za-z]+\b`).FindAllString(string(mm[1]), -1) {
		if !produced[id] {
			b.internal[id] = true
		}
	}
	return nil
}

// index readies what the walk needs to find internal statements: the
// operations by name and node, and the functions whose returned statements
// a dispatch arm runs.
func (b *builder) index() {
	b.byName = map[string]*Operation{}
	b.byNode = map[string][]*Operation{}
	for _, op := range b.ops {
		b.byName[op.Name] = op
		b.byNode[op.Node] = append(b.byNode[op.Node], op)
	}
	b.returned = map[*fnode][]madeStmt{}
	b.runsReturn = b.runsReturnSet()
}

// tagSwitch returns the switch on node tags of a top-level dispatch function.
func (b *builder) tagSwitch(name string) (*fnode, *switchStmt, error) {
	n := b.g.node(name)
	if n == nil {
		return nil, nil, fmt.Errorf("no function %s", name)
	}
	for _, s := range switches(n.file, n.fn.open, n.fn.close) {
		if s.family == "T_" {
			return n, s, nil
		}
	}
	return nil, nil, fmt.Errorf("%s has no switch on node tags", name)
}

// armRange returns the code an arm runs: its own, and the arms it falls
// into.
func armRange(s *switchStmt, i int) (int, int) {
	from, to := s.arms[i].from, s.arms[i].to
	for j := i; j < len(s.arms)-1 && s.arms[j].falls; j++ {
		to = s.arms[j+1].to
	}
	return from, to
}

func (b *builder) operations() error {
	slow, slowSw, err := b.tagSwitch("ProcessUtilitySlow")
	if err != nil {
		return err
	}
	std, stdSw, err := b.tagSwitch("standard_ProcessUtility")
	if err != nil {
		return err
	}
	stdArm := map[string]seed{}
	for i, a := range stdSw.arms {
		from, to := armRange(stdSw, i)
		for _, l := range a.labels {
			if l != "default" {
				stdArm[l] = seed{node: std, from: from, to: to}
			}
		}
	}
	inSlow := map[string]bool{}
	for i, a := range slowSw.arms {
		from, to := armRange(slowSw, i)
		for _, tag := range a.labels {
			if tag == "default" {
				continue
			}
			inSlow[tag] = true
			seeds := []seed{{node: slow, from: from, to: to}}
			if s, ok := stdArm[tag]; ok {
				seeds = append(seeds, s)
			}
			b.statement(tag, seeds, slow, from, to)
		}
	}
	for i, a := range stdSw.arms {
		from, to := armRange(stdSw, i)
		for _, tag := range a.labels {
			if tag == "default" || inSlow[tag] {
				continue
			}
			b.statement(tag, []seed{{node: std, from: from, to: to}}, std, from, to)
		}
	}
	return nil
}

// statement adds the operations of one node tag.
func (b *builder) statement(tag string, seeds []seed, n *fnode, from, to int) {
	base := baseName(tag)
	node := strings.TrimPrefix(tag, "T_")
	grammarTypes := map[string]bool{}
	for _, f := range typeFields {
		for v := range b.gr.types(node, f) {
			if strings.HasPrefix(v, "OBJECT_") {
				grammarTypes[v] = true
			}
		}
	}
	add := func(op *Operation) {
		op.Node = tag
		if op.seeds == nil {
			op.seeds = seeds
		}
		if op.keys == nil {
			op.keys = keyset{}
		}
		b.ops = append(b.ops, op)
	}
	switch {
	case tag == "T_AlterTableStmt":
		b.alterTable(seeds, add)
		return
	case tag == "T_RenameStmt":
		b.dispatched(base, subDispatch[tag], grammarTypes, add, b.gr.renameKeywords())
		return
	case subDispatch[tag] != "":
		b.dispatched(base, subDispatch[tag], grammarTypes, add, nil)
		return
	}
	// a nested switch on the statement's kind (DefineStmt, AlterDomainStmt);
	// a statement that is not DDL stays one operation
	for _, s := range switches(n.file, from, to) {
		if notDDL[base] {
			break
		}
		labels := 0
		for _, a := range s.arms {
			for _, l := range a.labels {
				if l != "default" && !strings.HasPrefix(l, "T_") {
					labels++
				}
			}
		}
		if labels < 2 || s.family == "T_" {
			continue
		}
		for i, a := range s.arms {
			afrom, ato := armRange(s, i)
			for _, l := range a.labels {
				if l == "default" {
					continue
				}
				var sub []seed
				for _, sd := range seeds {
					if sd.node == n && sd.from == from {
						sd.without = append(sd.without, [2]int{s.open, afrom}, [2]int{ato, s.close})
					}
					sub = append(sub, sd)
				}
				op := &Operation{Name: base + " " + short(l), Subkind: l, seeds: sub, keys: keyset{}}
				if strings.HasPrefix(l, "OBJECT_") {
					op.keys.add("OBJECT_", l)
				}
				add(op)
			}
		}
		return
	}
	op := &Operation{Name: base, keys: keyset{}}
	if len(grammarTypes) > 0 {
		op.keys.add("OBJECT_", sortedKeys(grammarTypes)...)
		if len(grammarTypes) > 1 {
			op.Types = sortedKeys(grammarTypes)
		}
	}
	add(op)
}

// dispatched adds one operation per label of the object-type switch of a
// second-level dispatch function (ExecDropStmt and the like), and one for
// its default arm when that arm does work. For RENAME, a label the grammar
// pairs with a relation keyword (ALTER VIEW ... RENAME COLUMN) is one
// operation per keyword.
func (b *builder) dispatched(base, fn string, grammarTypes map[string]bool, add func(*Operation), keywords map[string]map[string]*grammarSource) {
	n := b.g.node(fn)
	if n == nil || len(n.kinds) == 0 {
		b.missing = append(b.missing, fn)
		return
	}
	s := n.kinds[0]
	labeled := map[string]bool{}
	for i, a := range s.arms {
		for _, l := range a.labels {
			if l == "default" {
				from, to := armRange(s, i)
				if !b.doesWork(n, from, to) {
					continue
				}
				types := map[string]bool{}
				for t := range grammarTypes {
					types[t] = true
				}
				for _, a2 := range s.arms {
					for _, l2 := range a2.labels {
						delete(types, l2)
					}
				}
				op := &Operation{Name: base + " default", Subkind: "default", Types: sortedKeys(types), keys: keyset{}}
				op.keys.add("OBJECT_", sortedKeys(types)...)
				add(op)
				continue
			}
			labeled[l] = true
			rels := keywords[l]
			bare := len(rels) == 0 || rels[""] != nil
			for _, r := range sortedKeys(keysOf(rels)) {
				if r == "" {
					continue
				}
				op := &Operation{Name: base + " " + short(r) + " " + short(l), Keyword: keywordSQL[r], Subkind: l,
					Grammar: rels[r].refs(), keys: keyset{}}
				if op.Keyword == "" {
					op.Keyword = short(r)
				}
				op.keys.add("OBJECT_", l)
				add(op)
			}
			if bare {
				op := &Operation{Name: base + " " + short(l), Subkind: l, keys: keyset{}}
				if !grammarTypes[l] {
					op.Scope = "no:not-in-grammar"
				}
				op.keys.add("OBJECT_", l)
				add(op)
			}
		}
	}
}

func keysOf(m map[string]*grammarSource) map[string]bool {
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

// doesWork reports whether code of n calls a function of the DDL code: a
// default arm that only raises "unrecognized ..." does not.
func (b *builder) doesWork(n *fnode, from, to int) bool {
	callees := map[*fnode]bool{}
	b.g.callees(n.file, from, to, callees)
	for c := range callees {
		if c.ddl {
			return true
		}
	}
	return false
}

// alterTable adds one operation per relation keyword and subcommand the
// grammar accepts together.
func (b *builder) alterTable(seeds []seed, add func(*Operation)) {
	kw := b.gr.alterTableKeywords()
	prep := b.g.node("ATPrepCmd")
	for _, obj := range sortedKeys(keysOfSrc(kw)) {
		for _, sub := range sortedKeys(keysOf(kw[obj])) {
			op := &Operation{
				Name:    "AlterTable " + short(obj) + " " + sub,
				Keyword: keywordSQL[obj],
				Subkind: sub,
				Grammar: kw[obj][sub].refs(),
				keys:    keyset{},
			}
			if op.Keyword == "" {
				op.Keyword = short(obj)
			}
			op.keys.add("AT_", sub)
			op.keys.add("OBJECT_", obj)
			op.Targets = b.targets(prep, obj, sub)
			add(op)
		}
	}
}

func keysOfSrc(m map[string]map[string]*grammarSource) map[string]bool {
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

var attRE = regexp.MustCompile(`\bATT_[A-Z_]+\b`)

// targets reads whether ATPrepCmd's arm for sub admits a relation of the
// kind obj names.
func (b *builder) targets(prep *fnode, obj, sub string) string {
	if prep == nil || len(prep.kinds) == 0 {
		return "?"
	}
	s := prep.kinds[0]
	for i, a := range s.arms {
		if !contains(a.labels, sub) {
			continue
		}
		from, to := armRange(s, i)
		perm := calls(prep.file.code, from, to, "ATSimplePermissions")
		if len(perm) == 0 {
			return "?"
		}
		close := matchForward(prep.file.code, perm[0])
		allowed := set(attRE.FindAllString(string(prep.file.code[perm[0]:close]), -1)...)
		want, ok := keywordTargets[obj]
		if !ok { // ALTER TABLE: any kind but a composite type
			delete(allowed, "ATT_COMPOSITE_TYPE")
			if len(allowed) > 0 {
				return "yes"
			}
			return "no"
		}
		for _, w := range want {
			if allowed[w] {
				return "yes"
			}
		}
		return "no"
	}
	return "?"
}
