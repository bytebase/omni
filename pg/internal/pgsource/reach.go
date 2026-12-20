package pgsource

import (
	"regexp"
	"sort"
	"strings"
)

// An expansion is what one function does for a walk: the functions and
// sites of the code it runs, and the internal ALTER TABLE subcommands it
// queues.
type expansion struct {
	callees []*fnode
	sites   []int
	queued  []string
	// quiet are the callees called only after a subcommand switch the
	// walk's keys select no labelled arm of (collectors): their queued
	// subcommands are not credited.
	quiet map[*fnode]bool
	// absorbed are the callees called only between two resets of a
	// statement list (absorbing): the statements they append to it are
	// read back before the second, not dispatched.
	absorbed map[*fnode]bool
	// sets are the guards whose setter the code it runs matches.
	sets []int
	// kinds are the expression kinds it assigns or passes (EXPR_KIND_X).
	kinds []string
	// ctx are its sites that run only for some expression kinds: in an arm
	// of a switch on the kind, or under if (p_expr_kind == EXPR_KIND_X).
	ctx map[int]bool
	// targets are the relation kinds it passes as a call's argument
	// (ATT_TABLE | ATT_VIEW), as targetArg reads them.
	targets []string
	// stmts are the statements it hands to the utility dispatch
	// (queuedStmts).
	stmts []madeStmt
}

// shared are the functions whose reach is shared among operations rather
// than asked of each (design §3.4): expression analysis checks an
// expression the same way whatever statement holds it, apart from what it
// checks only for some kinds of expression, and DefineIndex builds an index
// the same way whether CREATE INDEX, a constraint or a rebuild asked for
// it, though most of what it checks (an access method, an expression, a
// predicate, INCLUDE, CONCURRENTLY) only CREATE INDEX can write. An
// operation's walk stops at one, is asked to show that it enters it, and
// keeps the sites below it that depend on the kinds it analyzes; the rest
// form the shared group "@" and the function's name, which any case's
// answers cover. What an operation brings to a shared function (an index
// over a column whose type it changes) is written as cases of the
// operation; the table does not ask for it.
//
// From revision 5, init_params checks sequence options the same way
// whether CREATE SEQUENCE, ALTER SEQUENCE or an identity column, through
// the internal statements it builds, wrote them.
var shared = map[string]bool{"transformExpr": true, "DefineIndex": true, "init_params": true}

// kindArms returns the code of n's expression kind switches: every arm,
// default included, runs only for the kinds that select it.
func kindArms(n *fnode) [][2]int {
	var out [][2]int
	for _, s := range n.kinds {
		if s.family != "EXPR_KIND_" {
			continue
		}
		for _, a := range s.arms {
			out = append(out, [2]int{a.from, a.to})
		}
	}
	for _, r := range n.kindOnly {
		out = append(out, [2]int{r.from, r.to})
	}
	return out
}

// A switch over a catalog class (OCLASS_ values, or the catalogs'
// RelationId OIDs) is read by what it switches on:
//   - classDispatchers describe, delete or reassign an object of any class,
//     each arm with that class's own code, which the walk does not follow
//     from an operation on another object: none of their arms runs;
//   - classOwn switch on the class of the operation's own object, to name
//     it in a message: the arms of the operation's object types run;
//   - any other switches on the class of an object that depends on the
//     operation's (ALTER COLUMN TYPE's dependents, a composite type's
//     users): every arm can run, since the dependent can be of any class.
//
// Until 2026-12-18 no arm of any class switch ran, which left out ALTER
// COLUMN TYPE's checks of the views, triggers and policies that use the
// column, and, from 14, every check of a composite type's users.
var (
	classDispatchers = map[string]bool{"doDeletion": true, "getObjectClass": true, "getObjectDescription": true,
		"getObjectIdentityParts": true, "getObjectTypeDescription": true, "RemoveRoleFromObjectACL": true,
		"shdepReassignOwned": true, "shdepReassignOwned_Owner": true}
	classOwn = map[string]bool{"report_name_conflict": true, "report_namespace_conflict": true, "shdepLockAndCheckObject": true}
)

// objectClasses are the catalog of each object type, as a class switch's
// labels name it.
var objectClasses = map[string]string{
	"OBJECT_TABLE": "Relation", "OBJECT_VIEW": "Relation", "OBJECT_MATVIEW": "Relation", "OBJECT_SEQUENCE": "Relation",
	"OBJECT_INDEX": "Relation", "OBJECT_FOREIGN_TABLE": "Relation", "OBJECT_COLUMN": "Relation",
	"OBJECT_TYPE": "Type", "OBJECT_DOMAIN": "Type",
	"OBJECT_FUNCTION": "Procedure", "OBJECT_PROCEDURE": "Procedure", "OBJECT_ROUTINE": "Procedure", "OBJECT_AGGREGATE": "Procedure",
	"OBJECT_COLLATION": "Collation", "OBJECT_CONVERSION": "Conversion", "OBJECT_OPERATOR": "Operator",
	"OBJECT_OPCLASS": "OperatorClass", "OBJECT_OPFAMILY": "OperatorFamily", "OBJECT_STATISTIC_EXT": "StatisticExt",
	"OBJECT_TSPARSER": "TSParser", "OBJECT_TSDICTIONARY": "TSDictionary", "OBJECT_TSTEMPLATE": "TSTemplate",
	"OBJECT_TSCONFIGURATION": "TSConfig", "OBJECT_SCHEMA": "Namespace", "OBJECT_LANGUAGE": "Language",
	"OBJECT_EXTENSION": "Extension", "OBJECT_FDW": "ForeignDataWrapper", "OBJECT_FOREIGN_SERVER": "ForeignServer",
	"OBJECT_EVENT_TRIGGER": "EventTrigger", "OBJECT_PUBLICATION": "Publication", "OBJECT_SUBSCRIPTION": "Subscription",
	"OBJECT_TRIGGER": "Trigger", "OBJECT_RULE": "Rewrite", "OBJECT_POLICY": "Policy", "OBJECT_ACCESS_METHOD": "AccessMethod",
	"OBJECT_CAST": "Cast", "OBJECT_TRANSFORM": "Transform", "OBJECT_DEFAULT": "AttrDefault",
	"OBJECT_TABCONSTRAINT": "Constraint", "OBJECT_DOMCONSTRAINT": "Constraint", "OBJECT_DATABASE": "Database",
	"OBJECT_TABLESPACE": "TableSpace", "OBJECT_ROLE": "AuthId", "OBJECT_USER_MAPPING": "UserMapping",
	"OBJECT_LARGEOBJECT": "LargeObject",
}

// classesOf are the labels, both spellings, of the catalogs of the object
// types objs names.
func classesOf(objs map[string]bool) map[string]bool {
	out := map[string]bool{}
	for o := range objs {
		if c, ok := objectClasses[o]; ok {
			out[c+"RelationId"] = true
			out["OCLASS_"+strings.ToUpper(c)] = true
		}
	}
	return out
}

// excluded returns the code of n that does not run for keys and passes: the
// arms of its kind switches keys do not select, and the statements of
// passes the operation has none of.
func excluded(n *fnode, keys keyset, passes map[string]bool) [][2]int {
	var out [][2]int
	for _, s := range n.kinds {
		sel := keys[s.family]
		if s.family == "class" {
			switch {
			case classDispatchers[n.fn.name]:
				sel = nil // no arm: each runs another class's code
			case classOwn[n.fn.name]:
				sel = classesOf(keys["OBJECT_"])
				if len(sel) == 0 {
					continue
				}
			default:
				continue // a switch over a dependent's class: every arm can run
			}
		}
		if s.family == "ATT_" && len(sel) == 0 {
			// no call walked passes the flags: every message stays
			continue
		}
		taken := make([]bool, len(s.arms))
		any := false
		for i, a := range s.arms {
			for _, l := range a.labels {
				if sel[l] {
					taken[i] = true
					any = true
				}
			}
		}
		if !any && len(sel) > 0 {
			for i, a := range s.arms {
				if contains(a.labels, "default") {
					taken[i] = true
				}
			}
		}
		for i := range s.arms {
			if taken[i] && s.arms[i].falls && i+1 < len(s.arms) {
				taken[i+1] = true
			}
		}
		for i, a := range s.arms {
			if !taken[i] {
				out = append(out, [2]int{a.from, a.to})
			}
		}
	}
	for _, p := range n.passOnly {
		run := false
		for _, x := range p.passes {
			run = run || passes[x]
		}
		if !run {
			out = append(out, [2]int{p.from, p.to})
		}
	}
	for _, p := range n.kindOnly {
		run := false
		for _, x := range p.passes {
			run = run || keys["EXPR_KIND_"][x]
		}
		if !run {
			out = append(out, [2]int{p.from, p.to})
		}
	}
	return out
}

// collectors returns whether code at an offset follows a subcommand switch
// of n in which keys select no labelled arm. Such code turns what the
// labelled arms collected into internal subcommands (transformAlterTableStmt
// queues AT_AddIndex for the constraints its AT_AddColumn and
// AT_AddConstraint arms gathered), so a subcommand that only reaches the
// default arm does not queue them.
func collectors(n *fnode, keys keyset) func(int) bool {
	var from []int
	for _, s := range n.kinds {
		if s.family != "AT_" {
			continue
		}
		labelled := false
		for _, a := range s.arms {
			for _, l := range a.labels {
				labelled = labelled || keys["AT_"][l]
			}
		}
		if !labelled {
			from = append(from, s.close)
		}
	}
	return func(off int) bool {
		for _, c := range from {
			if off > c {
				return true
			}
		}
		return false
	}
}

func inAny(off int, ranges [][2]int) bool {
	for _, r := range ranges {
		if off >= r[0] && off < r[1] {
			return true
		}
	}
	return false
}

// expand returns what n does for keys and passes, from the cache when the
// keys of the families n switches on and the passes are the same.
func (b *builder) expand(n *fnode, keys keyset, passes map[string]bool, cut map[int]bool) *expansion {
	if !n.ddl || stops[n.fn.name] {
		return &expansion{}
	}
	var k strings.Builder
	k.WriteString(n.String())
	fams := map[string]bool{}
	for _, s := range n.kinds {
		fams[s.family] = true
		if s.family == "class" && classOwn[n.fn.name] {
			fams["OBJECT_"] = true // its arms follow the object types
		}
	}
	if len(n.kindOnly) > 0 {
		fams["EXPR_KIND_"] = true
	}
	for _, f := range sortedKeys(fams) {
		k.WriteString("\x00" + f + ":" + strings.Join(sortedKeys(keys[f]), ","))
	}
	if len(n.passOnly) > 0 {
		k.WriteString("\x00passes:" + strings.Join(sortedKeys(passes), ","))
	}
	guarded, ids := b.cutRanges(n, cut)
	for _, i := range ids {
		k.WriteString("\x00cut:" + b.guards[i].ID)
	}
	if e, ok := b.cache[k.String()]; ok {
		return e
	}
	skip := append(excluded(n, keys, passes), guarded...)
	after := collectors(n, keys)
	absorbing := absorbing(n)
	e := &expansion{}
	callees, late, abs := map[*fnode]bool{}, map[*fnode]bool{}, map[*fnode]bool{}
	f := n.file
	for _, tk := range f.tokensIn(n.fn.open, n.fn.close) {
		if inAny(tk.off, skip) {
			continue
		}
		if after(tk.off) {
			b.g.mention(f, tk.name, late, 0)
			continue
		}
		if inAny(tk.off, absorbing) {
			b.g.mention(f, tk.name, abs, 0)
		} else {
			b.g.mention(f, tk.name, callees, 0)
		}
		if b.internal[tk.name] && queues(f.code, tk.off) {
			e.queued = append(e.queued, tk.name)
		}
		if exprKind(tk.name) && queues(f.code, tk.off) {
			e.kinds = append(e.kinds, tk.name)
		}
		if t, ok := targetArg(f.code, tk.off, tk.name); ok {
			e.targets = append(e.targets, t)
		}
	}
	for c := range late {
		if !callees[c] && !abs[c] {
			callees[c] = true
			if e.quiet == nil {
				e.quiet = map[*fnode]bool{}
			}
			e.quiet[c] = true
		}
	}
	for c := range abs {
		if !callees[c] {
			callees[c] = true
			if e.absorbed == nil {
				e.absorbed = map[*fnode]bool{}
			}
			e.absorbed[c] = true
		}
	}
	delete(callees, n)
	for c := range callees {
		e.callees = append(e.callees, c)
	}
	sort.Slice(e.callees, func(i, j int) bool { return e.callees[i].String() < e.callees[j].String() })
	arms := kindArms(n)
	for _, i := range n.sites {
		if !inAny(b.t.offs[i], skip) {
			e.sites = append(e.sites, i)
			if inAny(b.t.offs[i], arms) {
				if e.ctx == nil {
					e.ctx = map[int]bool{}
				}
				e.ctx[i] = true
			}
		}
	}
	e.sets = b.setters(n, skip)
	e.stmts = b.queuedStmts(n, skip)
	b.cache[k.String()] = e
	return e
}

// SharedGroup names the group of a shared function's pool, and the pair
// of a group that enters it: "@" and the function's name.
func SharedGroup(function string) string { return "@" + function }

func dedupeSorted(xs []string) []string {
	sort.Strings(xs)
	var out []string
	for i, x := range xs {
		if i == 0 || x != xs[i-1] {
			out = append(out, x)
		}
	}
	return out
}

// exprKind reports whether a name is an expression kind an analysis can be
// for.
func exprKind(name string) bool {
	return strings.HasPrefix(name, "EXPR_KIND_") && name != "EXPR_KIND_NONE"
}

// targetArg reads the relation kinds an ALTER TABLE subcommand allows when
// the ATT_ name at off starts a call's argument, as ATPrepCmd passes them to
// ATSimplePermissions: the flags OR-ed, whitespace collapsed as a case label
// reads (readSwitch). An assignment (actual_target = ATT_TABLE) is not one.
func targetArg(code []byte, off int, name string) (string, bool) {
	if !strings.HasPrefix(name, "ATT_") {
		return "", false
	}
	i := off - 1
	for i >= 0 && isSpace(code[i]) {
		i--
	}
	if i < 0 || (code[i] != '(' && code[i] != ',') {
		return "", false
	}
	end := off
	for end < len(code) && (isIdent(code[end]) || isSpace(code[end]) || code[end] == '|') {
		end++
	}
	if end == len(code) || (code[end] != ')' && code[end] != ',') {
		return "", false
	}
	var flags []string
	for _, x := range strings.Split(string(code[off:end]), "|") {
		f := strings.Fields(x)
		if len(f) != 1 || !strings.HasPrefix(f[0], "ATT_") {
			return "", false
		}
		flags = append(flags, f[0])
	}
	return strings.Join(flags, " | "), true
}

// queues reports whether the AT_ name at off is assigned or passed, not
// compared with or used as a case label.
func queues(code []byte, off int) bool {
	i := off - 1
	for i >= 0 && isSpace(code[i]) {
		i--
	}
	if i < 0 {
		return false
	}
	switch code[i] {
	case '(', ',', '?', ':':
		return true
	case '=':
		return i == 0 || !strings.ContainsRune("=!<>", rune(code[i-1]))
	}
	return false
}

var passAssignRE = regexp.MustCompile(`\bpass\s*=[^=][^;]*;`)

// passes returns the ALTER TABLE passes ATPrepCmd queues the subcommands of
// keys in.
func (b *builder) passes(keys keyset) map[string]bool {
	out := map[string]bool{}
	prep := b.g.node("ATPrepCmd")
	if prep == nil || len(keys["AT_"]) == 0 {
		return out
	}
	skip := excluded(prep, keys, nil)
	code := prep.file.code
	for _, m := range passAssignRE.FindAllIndex(code[prep.fn.open:prep.fn.close], -1) {
		if inAny(prep.fn.open+m[0], skip) {
			continue
		}
		for _, p := range passRE.FindAllString(string(code[prep.fn.open+m[0]:prep.fn.open+m[1]]), -1) {
			out[p] = true
		}
	}
	return out
}

// A walked operation: the depth of every function and site it reaches.
type walked struct {
	funcs map[*fnode]int
	sites map[int]int
	// sets are the guards whose setter the code walked matches.
	sets map[int]bool
	// direct are the sites at depth 0 in the dispatch code itself: the
	// seeds and the transparent functions.
	direct map[int]bool
	// kinds are the expression kinds the code walked assigns or passes.
	kinds map[string]bool
	// ctx are the sites walked that run only for some expression kinds.
	ctx map[int]bool
	// targets are the relation kinds the code walked passes (targetArg).
	targets map[string]bool
	// enters holds, for each shared function the walk stopped at, the
	// depth it was called at.
	enters map[*fnode]int
	// pool holds, for each shared function entered, the sites below it
	// that no expression kind selects, at their depth below it.
	pool map[string]map[int]int
	// stmts holds the internal statements the code walked builds, each at
	// the least depth of a function that hands it to the dispatch.
	stmts map[madeStmt]int
}

// walk reaches from an operation's dispatch arms through the call graph:
// a function called by a dispatch arm is at depth 0, and each call deepens
// by one, except through a transparent dispatch function. The walk
// enters DDL code only (ddlFiles), never a function of stops, and of a
// function that switches on a kind only the arms keys select.
func (b *builder) walk(seeds []seed, starts []*fnode, keys keyset, cut map[int]bool, stopShared bool) (walked, []string) {
	passes := b.passes(keys)
	w := walked{funcs: map[*fnode]int{}, sites: map[int]int{}, direct: map[int]bool{}, sets: map[int]bool{},
		kinds: map[string]bool{}, ctx: map[int]bool{}, targets: map[string]bool{}, enters: map[*fnode]int{},
		stmts: map[madeStmt]int{}}
	queued := map[string]bool{}
	type item struct {
		n *fnode
		d int
	}
	var deque []item
	var loud []*fnode
	relax := func(n *fnode, d int, front bool) {
		if old, ok := w.funcs[n]; ok && old <= d {
			return
		}
		w.funcs[n] = d
		if front {
			deque = append([]item{{n, d}}, deque...)
		} else {
			deque = append(deque, item{n, d})
		}
	}
	site := func(i, d int) {
		if old, ok := w.sites[i]; !ok || d < old {
			w.sites[i] = d
		}
	}
	// enter relaxes a callee, or records that the walk stopped at it
	enter := func(c *fnode, d int, front bool) bool {
		if stopShared && shared[c.fn.name] {
			if old, ok := w.enters[c]; !ok || d < old {
				w.enters[c] = d
			}
			return false
		}
		relax(c, d, front)
		return true
	}
	for _, s := range starts {
		relax(s, 0, false)
	}
	for _, sd := range seeds {
		callees := map[*fnode]bool{}
		for _, tk := range sd.node.file.tokensIn(sd.from, sd.to) {
			if sd.holds(tk.off) {
				b.g.mention(sd.node.file, tk.name, callees, 0)
				if b.internal[tk.name] && queues(sd.node.file.code, tk.off) {
					queued[tk.name] = true
				}
				if exprKind(tk.name) && queues(sd.node.file.code, tk.off) {
					w.kinds[tk.name] = true
				}
				if t, ok := targetArg(sd.node.file.code, tk.off, tk.name); ok {
					w.targets[t] = true
				}
			}
		}
		for c := range callees {
			if c != sd.node && enter(c, 0, false) {
				loud = append(loud, c)
			}
		}
		for _, i := range sd.node.sites {
			if sd.holds(b.t.offs[i]) {
				site(i, 0)
				w.direct[i] = true
			}
		}
	}
	// a 0-1 breadth-first walk: a transparent function's callees keep its depth
	for len(deque) > 0 {
		it := deque[0]
		deque = deque[1:]
		if w.funcs[it.n] < it.d {
			continue
		}
		e := b.expand(it.n, keys, passes, cut)
		for _, i := range e.sets {
			w.sets[i] = true
		}
		for _, k := range e.kinds {
			w.kinds[k] = true
		}
		for _, t := range e.targets {
			w.targets[t] = true
		}
		for i := range e.ctx {
			w.ctx[i] = true
		}
		for _, i := range e.sites {
			site(i, it.d)
			if it.d == 0 && transparent[it.n.fn.name] {
				w.direct[i] = true
			}
		}
		nd := it.d + 1
		if transparent[it.n.fn.name] {
			nd = it.d
		}
		if !it.n.ddl || stops[it.n.fn.name] {
			continue
		}
		for _, c := range e.callees {
			enter(c, nd, nd == it.d)
		}
	}
	// the subcommands and statements queued by the functions reached
	// other than through quiet calls
	// a function reached only through absorbed calls queues no statement
	// on the list they absorb
	type visit struct {
		n   *fnode
		abs bool
	}
	var stack []visit
	for _, n := range loud {
		stack = append(stack, visit{n, false})
	}
	seen := map[*fnode]int{} // 1: reached loud, 2: reached absorbed only
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		mask := 1
		if v.abs {
			mask = 2
		}
		if seen[v.n]&1 != 0 || seen[v.n]&mask != 0 {
			continue
		}
		seen[v.n] |= mask
		e := b.expand(v.n, keys, passes, cut)
		for _, q := range e.queued {
			queued[q] = true
		}
		if fd, walked := w.funcs[v.n]; walked {
			for _, m := range e.stmts {
				if v.abs && m.list == absorbedList {
					continue
				}
				if d, ok := w.stmts[m]; !ok || fd < d {
					w.stmts[m] = fd
				}
			}
		}
		for _, c := range e.callees {
			if !e.quiet[c] {
				stack = append(stack, visit{c, v.abs || e.absorbed[c]})
			}
		}
	}
	return w, sortedKeys(queued)
}

// reach walks an operation, crediting it with the internal subcommands it
// queues, the expression kinds it analyzes, the relation kinds it allows
// and the guards it meets, until
// it finds no new one. The walk stops at the shared functions; below each,
// a second walk for the operation's kinds gives the sites that depend on
// them to the operation, and the rest to the shared function's pool.
func (b *builder) reach(op *Operation) walked {
	keys := op.keys.clone()
	met := map[int]bool{}
	for i, g := range b.guards {
		if g.meetsByNode(op) {
			met[i] = true
		}
	}
	for {
		w, queued := b.walk(op.seeds, nil, keys, b.cutSet(met), true)
		var added []string
		for _, q := range queued {
			if !keys["AT_"][q] {
				added = append(added, q)
			}
		}
		more := false
		for k := range w.kinds {
			if !keys["EXPR_KIND_"][k] {
				keys.add("EXPR_KIND_", k)
				more = true
			}
		}
		for t := range w.targets {
			if !keys["ATT_"][t] {
				keys.add("ATT_", t)
				more = true
			}
		}
		below := map[*fnode]walked{}
		for r := range w.enters {
			sw, _ := b.walk(nil, []*fnode{r}, keys, b.cutSet(met), false)
			below[r] = sw
			for i := range sw.sets {
				w.sets[i] = true
			}
		}
		for i := range w.sets {
			if !met[i] {
				met[i] = true
				more = true
			}
		}
		if len(added) == 0 && !more {
			op.keys = keys
			op.Guarded = nil
			for i, g := range b.guards {
				if !met[i] && b.applies(i) {
					op.Guarded = append(op.Guarded, g.ID)
				}
			}
			op.Kinds = sortedKeys(keys["EXPR_KIND_"])
			w.pool = map[string]map[int]int{}
			for r, d := range w.enters {
				pool := map[int]int{}
				for i, sd := range below[r].sites {
					if below[r].ctx[i] {
						if old, ok := w.sites[i]; !ok || d+1+sd < old {
							w.sites[i] = d + 1 + sd
						}
					} else {
						pool[i] = sd
					}
				}
				w.pool[r.fn.name] = pool
			}
			return w
		}
		keys.add("AT_", added...)
		op.Internal = append(op.Internal, added...)
		sort.Strings(op.Internal)
	}
}

// applies reports whether a guard's function is in the tree.
func (b *builder) applies(i int) bool {
	for _, rs := range b.ranges {
		if _, ok := rs[i]; ok {
			return true
		}
	}
	return false
}

// table walks every operation, forms the entry groups and collects their
// reach.
func (b *builder) table() *Table {
	walks := map[*Operation]walked{}
	groups := map[string][]*Operation{}
	for _, op := range b.ops {
		walks[op] = b.reach(op)
	}
	// the operations of the internal statements each one builds
	stmts := map[*Operation]map[string]int{}
	for _, op := range b.ops {
		for m, d := range walks[op].stmts {
			for _, name := range b.stmtOps(m) {
				if stmts[op] == nil {
					stmts[op] = map[string]int{}
				}
				if old, ok := stmts[op][name]; !ok || d < old {
					stmts[op][name] = d
				}
			}
		}
		op.Statements = sortedKeys(keysOfInt(stmts[op]))
	}
	credited := map[*Operation][]credit{}
	for _, op := range b.ops {
		credited[op] = credits(op, b.byName, stmts)
	}
	for _, op := range b.ops {
		w := walks[op]
		var entries []string
		for n, d := range w.funcs {
			if d == 0 && !transparent[n.fn.name] && !stops[n.fn.name] {
				entries = append(entries, n.String())
			}
		}
		sort.Strings(entries)
		op.Entries = entries
		var direct []string
		for i := range w.direct {
			direct = append(direct, b.t.sites[i].Key())
		}
		sort.Strings(direct)
		key := strings.Join(entries, "\n") + "\x00" + strings.Join(direct, "\n") + "\x00" + strings.Join(op.Statements, "\n")
		groups[key] = append(groups[key], op)
		if op.Scope == "" {
			op.Scope = scope(op)
		}
	}
	out := &Table{Internal: sortedKeys(b.internal), Unresolved: b.missing, t: b.t, g: b.g, gr: b.gr}
	for _, i := range ddlSites(b.t) {
		out.Sites = append(out.Sites, b.t.sites[i])
	}
	pools := map[string]map[int]int{} // shared function -> site -> depth below it
	entries := map[string][]string{}  // shared function -> its nodes
	for _, ops := range groups {
		sort.Slice(ops, func(i, j int) bool { return ops[i].Name < ops[j].Name })
		g := Group{Name: ops[0].Name, Entries: ops[0].Entries}
		reach := map[int]int{}
		for _, op := range ops {
			op.Group = g.Name
			g.Operations = append(g.Operations, op.Name)
			if op.Scope == "yes" {
				g.InScope = true
			}
			for i, d := range walks[op].sites {
				if old, ok := reach[i]; !ok || d < old {
					reach[i] = d
				}
			}
			// an internal statement's reach is the operation's own
			for _, c := range credited[op] {
				for i, d := range walks[b.byName[c.op]].sites {
					if old, ok := reach[i]; !ok || c.depth+d < old {
						reach[i] = c.depth + d
					}
				}
			}
		}
		out.Groups = append(out.Groups, g)
		if !g.InScope {
			continue
		}
		for i, d := range reach {
			out.Reach = append(out.Reach, Reach{Group: g.Name, Site: b.t.sites[i].Key(), Depth: d})
		}
		// the shared functions it enters, each a pair its cases show by
		// any site of the function's pool, and the pool itself
		routes := map[string]int{}
		for _, op := range ops {
			from := []walked{walks[op]}
			offset := []int{0}
			for _, c := range credited[op] {
				from = append(from, walks[b.byName[c.op]])
				offset = append(offset, c.depth)
			}
			for k, w := range from {
				for r, d := range w.enters {
					if old, ok := routes[r.fn.name]; !ok || offset[k]+d < old {
						routes[r.fn.name] = offset[k] + d
					}
				}
				b.pool(w, pools, entries)
			}
		}
		for name, d := range routes {
			out.Reach = append(out.Reach, Reach{Group: g.Name, Site: SharedGroup(name) + "\t", Depth: d})
		}
	}
	names := make([]string, 0, len(pools))
	for name := range pools {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		out.Groups = append(out.Groups, Group{Name: SharedGroup(name), InScope: true, Entries: dedupeSorted(entries[name])})
		for i, d := range pools[name] {
			out.Reach = append(out.Reach, Reach{Group: SharedGroup(name), Site: b.t.sites[i].Key(), Depth: d})
		}
	}
	sort.Slice(out.Groups, func(i, j int) bool { return out.Groups[i].Name < out.Groups[j].Name })
	sort.Slice(out.Reach, func(i, j int) bool {
		a, c := out.Reach[i], out.Reach[j]
		if a.Group != c.Group {
			return a.Group < c.Group
		}
		if a.Depth != c.Depth {
			return a.Depth < c.Depth
		}
		return a.Site < c.Site
	})
	sort.Slice(b.ops, func(i, j int) bool { return b.ops[i].Name < b.ops[j].Name })
	for _, op := range b.ops {
		out.Operations = append(out.Operations, *op)
		out.ops = append(out.ops, op)
	}
	return out
}

// pool adds what a walk found below each shared function it entered to
// that function's pool, and the function's nodes to its entries.
func (b *builder) pool(w walked, pools map[string]map[int]int, entries map[string][]string) {
	for name, sites := range w.pool {
		if pools[name] == nil {
			pools[name] = map[int]int{}
		}
		for i, d := range sites {
			if old, ok := pools[name][i]; !ok || d < old {
				pools[name][i] = d
			}
		}
	}
	for r := range w.enters {
		entries[r.fn.name] = append(entries[r.fn.name], r.String())
	}
}

func ddlSites(t *tree) []int {
	var out []int
	for i, s := range t.sites {
		if s.DDL {
			out = append(out, i)
		}
	}
	return out
}

// scope decides whether an operation is in the corpus's scope (design §3.3).
func scope(op *Operation) string {
	base := baseName(op.Node)
	switch {
	case notDDL[base]:
		return "no:not-ddl"
	case clusterNodes[base]:
		return "no:cluster"
	case base == "Grant" || base == "AlterDefaultPrivileges":
		return "no:privileges"
	case base == "SecLabel":
		return "no:security-label"
	case clusterTypes[op.Subkind]:
		return "no:cluster"
	}
	return "yes"
}
