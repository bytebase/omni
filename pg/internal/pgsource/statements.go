package pgsource

import (
	"regexp"
	"sort"
	"strings"
)

// Internal statements (design §3.2). While PostgreSQL transforms a CREATE
// TABLE or an ALTER TABLE subcommand, it builds whole statements and hands
// them to the utility dispatch: an identity column's CREATE SEQUENCE and
// ALTER SEQUENCE ... OWNED BY (generateSerialSequence), the ALTER SEQUENCE
// that SET an identity option becomes, a foreign key's ALTER TABLE ... ADD
// CONSTRAINT. ALTER TABLE runs them through ProcessUtilityForAlterTable from
// 13 on, and through ProcessUtilitySlow's loop on 12; CREATE TABLE runs them
// through that loop on every release. The walk never enters the
// dispatchers (stops), so it reads instead which statements the code it
// walks builds, and credits each statement's operation to the operation
// that builds it: its reach counts as the operation's own.

// stmtLists are the statement lists a transform hands to the dispatch:
// CreateStmtContext's blist and alist (parse_utilcmd.c), run before and
// after the statement they were made for.
var stmtLists = map[string]bool{"blist": true, "alist": true}

// A madeStmt is a statement node a function builds: makeNode(tag) at off
// in n.
type madeStmt struct {
	tag string // the node's type: CreateSeqStmt
	n   *fnode
	off int
	v   string // the variable it is assigned to
	// list is the statement list it is appended to: blist, alist, or
	// return for a list a dispatch arm runs.
	list string
}

var (
	makeNodeAssignRE = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*=\s*makeNode\s*\(\s*([A-Za-z_]\w*)\s*\)`)
	callAssignRE     = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*=\s*(?:\(\s*[A-Za-z_]\w*\s*\*\s*\)\s*)?([A-Za-z_]\w*)\s*\(`)
	listAssignRE     = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*=\s*(lappend|lcons|list_make1)\s*\(`)
	returnIdentRE    = regexp.MustCompile(`\breturn\s+(?:\(\s*[A-Za-z_]\w*\s*\*\s*\)\s*)?([A-Za-z_]\w*)\s*;`)
	stmtCastRE       = regexp.MustCompile(`^\(\s*[A-Za-z_]\w*\s*\*\s*\)\s*`)
	identOnlyRE      = regexp.MustCompile(`^[A-Za-z_]\w*$`)
	subtypeAssignRE  = regexp.MustCompile(`->\s*subtype\s*=\s*([^;]*);`)
	objtypeAssignRE  = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*->\s*(?:objtype|relkind)\s*=\s*(OBJECT_\w+)`)
	atNameRE         = regexp.MustCompile(`\bAT_[A-Za-z]+\b`)
)

// stmtTag reports whether a node type is a statement the dispatch runs as
// an operation of its own.
func (b *builder) stmtTag(tag string) bool {
	return len(b.byNode["T_"+tag]) > 0
}

// made returns, for each variable of n's code outside skip, the statement
// nodes it holds: built there by makeNode, or returned by the function
// whose call it is assigned (generateClonedIndexStmt).
func (b *builder) made(n *fnode, skip [][2]int) map[string][]madeStmt {
	code := n.file.code
	body := code[n.fn.open:n.fn.close]
	out := map[string][]madeStmt{}
	for _, m := range makeNodeAssignRE.FindAllSubmatchIndex(body, -1) {
		at := n.fn.open + m[0]
		tag := string(body[m[4]:m[5]])
		if inAny(at, skip) || !b.stmtTag(tag) {
			continue
		}
		v := string(body[m[2]:m[3]])
		out[v] = append(out[v], madeStmt{tag: tag, n: n, off: at, v: v})
	}
	for _, m := range callAssignRE.FindAllSubmatchIndex(body, -1) {
		at := n.fn.open + m[0]
		if inAny(at, skip) {
			continue
		}
		fn := string(body[m[4]:m[5]])
		if fn == "makeNode" {
			continue
		}
		v := string(body[m[2]:m[3]])
		for _, d := range b.g.resolve(n.file, fn) {
			out[v] = append(out[v], b.returnsMade(d)...)
		}
	}
	return out
}

// returnsMade returns the statement nodes n builds and returns.
func (b *builder) returnsMade(n *fnode) []madeStmt {
	if r, ok := b.returned[n]; ok {
		return r
	}
	b.returned[n] = nil // a recursive call returns nothing more
	var out []madeStmt
	if n.ddl {
		held := b.made(n, nil)
		body := n.file.code[n.fn.open:n.fn.close]
		for _, m := range returnIdentRE.FindAllSubmatch(body, -1) {
			out = append(out, held[string(m[1])]...)
		}
	}
	b.returned[n] = out
	return out
}

// queuedStmts returns the statement nodes n's code outside skip appends, by
// lappend, lcons or list_make1, to a statement list the dispatch runs: a
// list of stmtLists, or, for a function a dispatch arm calls (runsReturn),
// the list it returns, as expandTableLikeClause returns the statements a
// LIKE clause adds. A node counts when it is made in n or returned by the
// call that made it; a list concatenated into a statement list is not
// followed (transformIndexConstraints' indexes, which ALTER TABLE turns into
// AT_AddIndex subcommands and CREATE TABLE has transformed already, so that
// the dispatch only runs DefineIndex on them, which both enter themselves).
func (b *builder) queuedStmts(n *fnode, skip [][2]int) []madeStmt {
	if !n.ddl {
		return nil
	}
	code := n.file.code
	body := code[n.fn.open:n.fn.close]
	returnsList := map[string]bool{}
	if b.runsReturn[n] {
		for _, m := range returnIdentRE.FindAllSubmatch(body, -1) {
			returnsList[string(m[1])] = true
		}
	}
	var held map[string][]madeStmt
	var out []madeStmt
	for _, m := range listAssignRE.FindAllSubmatchIndex(body, -1) {
		at := n.fn.open + m[0]
		if inAny(at, skip) {
			continue
		}
		list := string(body[m[2]:m[3]])
		// the lvalue may be a field: cxt->blist, cxt.alist
		if !stmtLists[list] && !returnsList[list] {
			continue
		}
		open := n.fn.open + m[1] - 1
		close := matchForward(code, open)
		if close < 0 {
			continue
		}
		args := splitArgs(code, open+1, close)
		var elems [][2]int
		switch string(body[m[4]:m[5]]) {
		case "lappend":
			if len(args) == 2 {
				elems = args[1:]
			}
		case "lcons":
			if len(args) == 2 {
				elems = args[:1]
			}
		default:
			elems = args
		}
		if held == nil {
			held = b.made(n, skip)
		}
		kind := list
		if !stmtLists[list] {
			kind = "return"
		}
		for _, a := range elems {
			e := stmtCastRE.ReplaceAllString(string(code[a[0]:a[1]]), "")
			if identOnlyRE.MatchString(e) {
				for _, h := range held[e] {
					h.list = kind
					out = append(out, h)
				}
			}
		}
	}
	return out
}

// absorbedList is the statement list transformAlterTableStmt reads back:
// it empties cxt.alist, has transformIndexConstraints, transformFKConstraints
// and transformCheckConstraints fill it, turns what they appended into
// subcommands of its own (AT_AddIndex, and on 12 and 13 the SET NOT NULL of
// a primary key's columns), and empties it again. CREATE TABLE empties it
// once and dispatches what they append.
const absorbedList = "alist"

var (
	listResetRE = regexp.MustCompile(`\b[A-Za-z_]\w*\s*(?:->|\.)\s*` + absorbedList + `\s*=\s*NIL\s*;`)
	listSaveRE  = regexp.MustCompile(`\b[A-Za-z_]\w*\s*=\s*[A-Za-z_]\w*\s*(?:->|\.)\s*` + absorbedList + `\s*;\s*$`)
)

// absorbing returns the code of n between two resets of absorbedList where
// the second does not follow a statement that saves the list
// (save_alist = cxt.alist): what the calls there append to it, n reads
// back.
func absorbing(n *fnode) [][2]int {
	if !n.ddl {
		return nil
	}
	body := n.file.code[n.fn.open:n.fn.close]
	ms := listResetRE.FindAllIndex(body, -1)
	var out [][2]int
	for i := 0; i+1 < len(ms); i++ {
		if listSaveRE.Match(body[ms[i][1]:ms[i+1][0]]) {
			continue
		}
		out = append(out, [2]int{n.fn.open + ms[i][1], n.fn.open + ms[i+1][0]})
	}
	return out
}

// stmtOps returns the operations a statement node is dispatched to. An
// ALTER TABLE statement is the operation of each subcommand its builder
// assigns, under the keyword of the object type it assigns the statement
// (OBJECT_TABLE when none); a subcommand PostgreSQL makes up is an internal subcommand,
// which the walk credits already (queues). Another statement is its node's
// operation, or, where the node has several, those whose sub-kind its
// builder assigns.
func (b *builder) stmtOps(m madeStmt) []string {
	code := m.n.file.code
	body := code[m.n.fn.open:m.n.fn.close]
	var out []string
	if m.tag == "AlterTableStmt" {
		objs := map[string]bool{}
		for _, x := range objtypeAssignRE.FindAllSubmatch(body, -1) {
			if string(x[1]) == m.v {
				objs[string(x[2])] = true
			}
		}
		if len(objs) == 0 {
			objs["OBJECT_TABLE"] = true
		}
		subs := map[string]bool{}
		for _, x := range subtypeAssignRE.FindAllSubmatch(body, -1) {
			for _, s := range atNameRE.FindAllString(string(x[1]), -1) {
				subs[s] = true
			}
		}
		for _, obj := range sortedKeys(objs) {
			for _, sub := range sortedKeys(subs) {
				if b.internal[sub] {
					continue
				}
				name := "AlterTable " + short(obj) + " " + sub
				if b.byName[name] != nil {
					out = append(out, name)
				} else {
					b.missing = append(b.missing, m.n.String()+": "+name)
				}
			}
		}
		return out
	}
	ops := b.byNode["T_"+m.tag]
	if len(ops) == 1 {
		return []string{ops[0].Name}
	}
	assigned := map[string]bool{}
	for _, l := range identRE.FindAllString(string(body), -1) {
		if strings.HasPrefix(l, "OBJECT_") {
			assigned[l] = true
		}
	}
	for _, op := range ops {
		if assigned[op.Subkind] {
			out = append(out, op.Name)
		}
	}
	if len(out) == 0 {
		b.missing = append(b.missing, m.n.String()+": "+m.tag)
	}
	return out
}

// runsReturnSet returns the functions whose returned statement list a
// dispatch arm runs: those ProcessUtilitySlow calls, as its CREATE TABLE
// arm runs what expandTableLikeClause returns.
func (b *builder) runsReturnSet() map[*fnode]bool {
	out := map[*fnode]bool{}
	for _, name := range []string{"ProcessUtilitySlow"} {
		n := b.g.node(name)
		if n == nil {
			continue
		}
		callees := map[*fnode]bool{}
		b.g.callees(n.file, n.fn.open, n.fn.close, callees)
		for c := range callees {
			out[c] = true
		}
	}
	return out
}

// A credit is an operation whose reach an operation takes in, and the depth
// of the code that builds its statement.
type credit struct {
	op    string
	depth int
}

// credits returns the operations an operation's internal statements run,
// with those their own statements run, each at the least depth: the depth
// of the code that builds it, plus one, plus the depth it was built at.
func credits(op *Operation, byName map[string]*Operation, stmts map[*Operation]map[string]int) []credit {
	best := map[string]int{}
	var visit func(o *Operation, base int)
	visit = func(o *Operation, base int) {
		for name, d := range stmts[o] {
			c := byName[name]
			if c == nil || c == op {
				continue
			}
			nd := base + d + 1
			if old, ok := best[name]; ok && old <= nd {
				continue
			}
			best[name] = nd
			visit(c, nd)
		}
	}
	visit(op, 0)
	out := make([]credit, 0, len(best))
	for name, d := range best {
		out = append(out, credit{name, d})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].op < out[j].op })
	return out
}

func keysOfInt(m map[string]int) map[string]bool {
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}
