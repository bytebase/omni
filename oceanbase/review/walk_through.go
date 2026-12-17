package review

import (
	"context"
	"strconv"
	"strings"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/parser"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// checkWalkThrough reports the first statement of the change that
// certainly fails on the target, given that the statements before it
// succeeded. The walk follows the change on review/walk's ledger, seeded
// with the synced schema as oceanBaseSnapshot trusts it; the scope is
// docs/specs/2026-10-22-walk-through-mysql.md, with OceanBase's deltas in
// docs/specs/2026-10-27-walk-through-oceanbase.md.
func checkWalkThrough(ctx context.Context, sql string, stmts []statement, t review.Target, r *reporter) error {
	v, err := walkThrough(ctx, sql, stmts, t)
	if err != nil || v == nil {
		return err
	}
	note, ok := v.Check.Note.(*walkNote)
	if !ok {
		return nil
	}
	r.report(note.code(v), stmts[v.Statement].index, note.rng, escapeLines(note.message(v)))
	return nil
}

// walkThrough walks the change on one target and returns the first
// violation, or nil. The walk judges the names a statement uses; what
// OceanBase refuses of a statement's form, the catalog judges, as far as the
// walk goes.
func walkThrough(ctx context.Context, sql string, stmts []statement, t review.Target) (*walk.Violation, error) {
	if t.Schema == nil {
		return nil, nil
	}
	w := newWalker(sql, stmts, t)
	var snap walk.Snapshot = w.snap
	if t.OtherSpecs {
		// Another spec of the plan may have changed anything first, and
		// added triggers and functions the sync does not show.
		snap = nil
		w.anyTrigger = true
		w.anyFunction = true
	}
	// The walk ends at a statement whose effect it cannot follow, which the
	// catalog does not follow either. The catalog also ends where a temporary
	// table may hide another, and where a setting is no longer known. What either
	// refuses of that statement it refuses before it runs.
	end, settingsLost := 0, false
	v, err := walk.Run(ctx, len(stmts), snap, func(i int, l *walk.Ledger) *walk.Step {
		settingsLost = settingsLost || losesSettings(stmts[i])
		if !w.temporaryLost && !settingsLost {
			end = i + 1
		}
		return w.lower(i, l)
	})
	if err != nil {
		return nil, err
	}
	if v != nil {
		end = min(end, v.Statement)
	}
	if refusal := catalogRefusal(ctx, sql, stmts[:end], w.snap, t); refusal != nil {
		return refusal, nil
	}
	return v, nil
}

// namesOutsideASCII reports whether a statement's text holds a name with a
// character outside ASCII, which the walk does not follow: OceanBase
// compares names by utf8mb4_general_ci, where é is e and É (verified on 4.3.5).
// A token that is no string literal and holds such a byte counts, which
// takes in a little more than names.
func namesOutsideASCII(sql string, loc ast.Loc) bool {
	if loc.Start < 0 || loc.End > len(sql) || loc.Start >= loc.End {
		return false
	}
	text := sql[loc.Start:loc.End]
	if !outsideASCII(text) {
		return false
	}
	for _, tok := range parser.Tokenize(text) {
		t := tokenText(text, tok)
		if t != "" && t[0] != '\'' && t[0] != '"' && outsideASCII(t) {
			return true
		}
	}
	return false
}

func outsideASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return true
		}
	}
	return false
}

// walkNote is a check's finding: where it anchors, and what it says and
// the condition it reports when the object is certainly absent or
// certainly present. kinded, when set, writes the text for a relation
// present from the kind the ledger gives it.
type walkNote struct {
	rng         review.Range
	absent      string
	present     string
	kinded      func(kind string) string
	absentCode  review.FindingCode
	presentCode review.FindingCode
}

func (n *walkNote) message(v *walk.Violation) string {
	switch {
	case v.Got == walk.Absent:
		return n.absent
	case n.kinded != nil:
		return n.kinded(v.Kind)
	}
	return n.present
}

func (n *walkNote) code(v *walk.Violation) review.FindingCode {
	if v.Got == walk.Absent {
		return n.absentCode
	}
	return n.presentCode
}

// A WALK_THROUGH finding is one sentence, shaped for the finding's code as
// the finding message standard gives it
// (docs/specs/2026-11-02-review-finding-messages.md, Appendix E). A name
// is passed as the engine reads it back (ident, table) and written as a
// code span.

// notFound reads "Table `t` doesn't exist.", with an owner "Column `c`
// doesn't exist in `t`.", and with no kind "`t` doesn't exist.".
func notFound(kind, name, owner string) string {
	return named(kind, name) + " doesn't exist" + ownedBy(owner) + "."
}

// alreadyExists reads "Table `t` already exists.", with an owner "Column
// `c` already exists in `t`.".
func alreadyExists(kind, name, owner string) string {
	return named(kind, name) + " already exists" + ownedBy(owner) + "."
}

// nameTaken is the text for a relation name another kind of relation
// holds, or one of a kind the walk does not know.
func nameTaken(name string) string {
	return "The name " + review.Code(name) + " is already taken."
}

// wrongKind reads "`v` is a view, not a table.", and "`v` isn't a table."
// when the kind it is is not known.
func wrongKind(name, kind, need string) string {
	article := "a "
	if need != "" && strings.ContainsRune("aeiou", rune(need[0])) {
		article = "an "
	}
	if kind == "" {
		return review.Code(name) + " isn't " + article + need + "."
	}
	return review.Code(name) + " is a " + kind + ", not " + article + need + "."
}

// hasPrimaryKey and noPrimaryKey are the texts for a table that has a
// primary key, or has none, where the statement needs the other.
func hasPrimaryKey(table string) string {
	return review.Code(table) + " already has a primary key."
}

func noPrimaryKey(table string) string {
	return review.Code(table) + " has no primary key."
}

// named writes a kind and a name, "Table `t`", or the name alone.
func named(kind, name string) string {
	if kind == "" {
		return review.Code(name)
	}
	return strings.ToUpper(kind[:1]) + kind[1:] + " " + review.Code(name)
}

// ownedBy writes " in `t`" for an owner, nothing for none.
func ownedBy(owner string) string {
	if owner == "" {
		return ""
	}
	return " in " + review.Code(owner)
}

// walker is the session the change runs in, as far as the walk follows
// it.
type walker struct {
	sql        string
	stmts      []statement
	snap       *oceanBaseSnapshot
	foldTables bool
	// current is the current database's key. noDatabase is set once the
	// change drops it, and lost once a USE names one the walk cannot read.
	current    string
	noDatabase bool
	lost       bool
	fkChecks   review.Switch
	// triggered lists the relations with a trigger, synced or created;
	// anyTrigger is set when any table may have one the walk does not
	// know. anyFunction is set when a call may run a stored function the
	// ledger does not show. A trigger or stored function can create or
	// drop a temporary table, and nothing else (verified: a trigger's DDL
	// fails with 1422).
	triggered   map[walk.Key]bool
	anyTrigger  bool
	anyFunction bool
	// materialized lists the relations the walk holds as materialized views.
	// Their ledger kind is empty, as an external table's is.
	materialized map[walk.Key]bool
	// external lists the relations that are external tables, whose kind is
	// empty: a DROP TABLE takes one, where a materialized view's kind is empty
	// too and stays.
	external map[walk.Key]bool
	// materializedLogs holds each table's materialized view log state, as
	// materializedLogUnknown, materializedLogPresent, or materializedLogAbsent.
	materializedLogs map[walk.Key]int
	// temporaryLost is set once a temporary table may hide another table: the
	// change made one, or a trigger or stored function may have
	// (forgetTemporary).
	temporaryLost bool
}

func newWalker(sql string, stmts []statement, t review.Target) *walker {
	fold := t.LowerCaseTableNames != 0
	snap := newOceanBaseSnapshot(t.Schema, fold)
	w := &walker{
		sql:              sql,
		stmts:            stmts,
		snap:             snap,
		foldTables:       fold,
		current:          snap.db,
		fkChecks:         t.ForeignKeyChecks,
		triggered:        make(map[walk.Key]bool),
		materialized:     make(map[walk.Key]bool),
		materializedLogs: make(map[walk.Key]int),
		external:         make(map[walk.Key]bool),
	}
	for name := range snap.triggered {
		w.triggered[relKey(snap.db, name)] = true
	}
	for name := range snap.materialized {
		w.materialized[relKey(snap.db, name)] = true
	}
	for name := range snap.external {
		w.external[relKey(snap.db, name)] = true
	}
	return w
}

// lower implements walk.Lower.
func (w *walker) lower(i int, l *walk.Ledger) *walk.Step {
	if namesOutsideASCII(w.sql, w.stmts[i].loc) {
		return nil
	}
	b := &builder{w: w, l: l, s: &w.stmts[i]}
	if !b.statement(w.stmts[i].node) {
		return nil
	}
	return b.Step()
}

// builder lowers one statement into a walk.Step.
type builder struct {
	walk.Builder
	w *walker
	l *walk.Ledger
	s *statement
	// early is set while ALTER TABLE lowers its key drops and renames, which
	// run together against the table as it was; arrived holds the column
	// and index names they bring in (leave, arrive).
	early   bool
	arrived map[walk.Key]bool
}

// leave records that an ALTER TABLE subcommand takes a column or index
// name away. Among the early subcommands, a name another of them brings
// in stays, whatever their order: a swap of two columns or indexes keeps
// both, and RENAME INDEX i TO j, DROP INDEX j leaves j (verified). It is
// still an effect on the name, so the touched rule leaves out the other
// subcommand's check of it.
func (b *builder) leave(k walk.Key) {
	if b.early && b.arrived[k] {
		b.Set(k, walk.Present, "")
		return
	}
	b.Set(k, walk.Absent, "")
}

// arrive records that an ALTER TABLE subcommand renames a column or index
// to a name.
func (b *builder) arrive(k walk.Key) {
	b.Set(k, walk.Present, "")
	if b.early {
		if b.arrived == nil {
			b.arrived = make(map[walk.Key]bool)
		}
		b.arrived[k] = true
	}
}

func (b *builder) anchor() review.Range { return rangeOf(b.s.loc) }

// need adds a check, with the messages for a key certainly absent and
// certainly present (or of another kind). The check's want gives the
// condition: a key wanted present and absent is an object not found, and
// present of another kind a wrong kind; one wanted absent and present is
// a name taken.
func (b *builder) need(k walk.Key, want walk.Fact, kinds []string, rng review.Range, absent, present string) {
	note := &walkNote{rng: rng, absent: absent, present: present, absentCode: review.ObjectNotFound, presentCode: review.WrongObjectKind}
	if want == walk.Absent {
		note.presentCode = review.NameTaken
	}
	b.Need(k, want, kinds, note)
}

// needKind adds the check that a relation exists as one of kinds: absent
// is the text for a missing one, and one of another kind reads as
// wrongKind of the name and need, the kind wanted.
func (b *builder) needKind(k walk.Key, kinds []string, rng review.Range, absent, name, need string) {
	b.Need(k, walk.Present, kinds, &walkNote{
		rng:         rng,
		absent:      absent,
		kinded:      func(kind string) string { return wrongKind(name, relWord(k, kind), need) },
		absentCode:  review.ObjectNotFound,
		presentCode: review.WrongObjectKind,
	})
}

// needFree adds the check that a relation name is free for a relation of
// kind, "" when that is not known: one of that kind already exists, and
// any other takes the name.
func (b *builder) needFree(k walk.Key, rng review.Range, name, kind string) {
	b.Need(k, walk.Absent, nil, &walkNote{
		rng: rng,
		kinded: func(held string) string {
			if held != "" && held == kind {
				return alreadyExists(relWord(k, kind), name, "")
			}
			return nameTaken(name)
		},
		absentCode:  review.ObjectNotFound,
		presentCode: review.NameTaken,
	})
}

// relWord is the word for a relation of a kind under a key: a temporary
// one's is "temporary table".
func relWord(k walk.Key, kind string) string {
	if k.Space == spaceTemporary && kind != "" {
		return "temporary " + kind
	}
	return kind
}

// fail records that the statement certainly fails, established from the
// keys it read; with no keys, from its text. code is the condition.
func (b *builder) fail(rng review.Range, keys []walk.Key, code review.FindingCode, message string) {
	b.Fail(keys, walk.Absent, &walkNote{rng: rng, absent: message, present: message, absentCode: code, presentCode: code})
}

func dbKey(db string) walk.Key { return walk.Key{Space: spaceDatabase, Name: db} }

func relKey(db, name string) walk.Key {
	return walk.Key{Space: spaceRelation, Parent: walk.Path(db), Name: name}
}

func tempKey(db, name string) walk.Key {
	return walk.Key{Space: spaceTemporary, Parent: walk.Path(db), Name: name}
}

// tablePath is the parent path of a table's columns and indexes.
func tablePath(db, name string) string { return walk.Path(db, name) }

func colKey(db, table, name string) walk.Key {
	return walk.Key{Space: spaceColumn, Parent: tablePath(db, table), Name: name}
}

func idxKey(db, table, name string) walk.Key {
	return walk.Key{Space: spaceIndex, Parent: tablePath(db, table), Name: name}
}

// objKey keys a foreign key, trigger, routine, or event of a database.
func objKey(space, db, name string) walk.Key {
	return walk.Key{Space: space, Parent: walk.Path(db), Name: name}
}

// fkKeys returns a table's foreign key's two keys: its name in the
// database, and on the table.
func fkKeys(r tableRef, name string) (walk.Key, walk.Key) {
	return objKey(spaceForeignKey, r.db, name), walk.Key{Space: spaceTableForeignKey, Parent: tablePath(r.db, r.name), Name: name}
}

// generatedFKs returns the prefix of the foreign key names OceanBase
// generates for a table, <table>_OBFK_<16 digits>, which a rename keeps
// (verified on 4.3.5). For a name outside ASCII it returns "", which takes in
// every name: such a foreign key's key is its exact spelling, which the
// table's key need not be.
func generatedFKs(table string) string {
	if strings.HasPrefix(table, nonASCII) {
		return ""
	}
	return strings.ToLower(table) + "_obfk_"
}

func (b *builder) key(space, name string) (string, bool) {
	return nameKey(space, name, b.w.foldTables)
}

// tableRef is a table reference as the walk resolves it: the keys of its
// database and name, and how the SQL wrote it.
type tableRef struct {
	db, name string
	written  string
	rng      review.Range
}

// noDatabase is the text for a name, or a statement that names none, with
// no database selected (1046).
func noDatabase(name string) string {
	return "No database is selected for " + review.Code(name) + "."
}

// refState is how ref resolved a reference.
type refState uint8

const (
	refOK refState = iota
	// refFailed: the statement certainly fails for want of a selected
	// database (1046), which ref recorded.
	refFailed
	// refUnknown: the walk cannot tell what the reference names, an
	// unreadable name or an unqualified one after a USE it cannot follow.
	refUnknown
)

// ref resolves a table reference's database and name.
func (b *builder) ref(tr *ast.TableRef) (tableRef, refState) {
	if tr == nil || tr.Catalog != "" || tr.Dblink != "" {
		return tableRef{}, refUnknown
	}
	r := tableRef{written: table(tr), rng: rangeOf(tr.Loc)}
	name, ok := b.key(spaceRelation, tr.Name)
	if !ok {
		return r, refUnknown
	}
	r.name = name
	if tr.Schema != "" {
		db, ok := b.key(spaceDatabase, tr.Schema)
		if !ok {
			return r, refUnknown
		}
		r.db = db
		return r, refOK
	}
	switch {
	case b.w.lost:
		return r, refUnknown
	case b.w.noDatabase:
		b.fail(r.rng, []walk.Key{dbKey(b.w.current)}, review.NoCurrentSchema, noDatabase(r.written))
		return r, refFailed
	}
	r.db = b.w.current
	return r, refOK
}

// resolve returns what a statement that uses an existing table meets
// under the reference: a temporary table of the name shadows a base
// relation (verified). kind is the relation's kind when Present.
func (b *builder) resolve(r tableRef) (f walk.Fact, temp bool, kind string) {
	switch tf, _ := b.l.Lookup(tempKey(r.db, r.name)); tf {
	case walk.Present:
		return walk.Present, true, relTable
	case walk.Unknown:
		return walk.Unknown, false, ""
	}
	f, kind = b.l.Lookup(relKey(r.db, r.name))
	return f, false, kind
}

// tooLong fails a statement that names an identifier longer than
// OceanBase's limit: 128 characters for a database, column, or foreign key, 64
// for anything else (1059, verified on 4.3.5). A name outside ASCII, whose
// characters are not its bytes, is let pass.
func (b *builder) tooLong(space, name string, rng review.Range) bool {
	limit := 64
	switch space {
	case spaceDatabase, spaceColumn, spaceForeignKey:
		limit = 128
	}
	if len(name) <= limit || strings.ContainsFunc(name, func(r rune) bool { return r >= 0x80 }) {
		return false
	}
	b.fail(rng, nil, review.NameTooLong, "The name "+review.Code(ident(name))+" is longer than OceanBase's "+strconv.Itoa(limit)+"-character limit.")
	return true
}

// callsStoredFunction reports whether the statement may call a stored
// function, which the walk lets create or drop a temporary table: a qualified
// call, an unqualified one to a function the current database may hold, which
// after a USE of a database the change did not create the walk does not know,
// and a read of a relation that may be a view, whose query may call one.
func (b *builder) callsStoredFunction(n ast.Node) bool {
	calls := false
	ast.Inspect(n, func(m ast.Node) bool {
		// Inspect visits the siblings of a node whose children it skips,
		// so a call once found stays found.
		if calls {
			return false
		}
		switch v := m.(type) {
		case *ast.FuncCallExpr:
			calls = b.w.anyFunction || v.Schema != "" || b.w.lost
			if !calls {
				k, ok := b.key(spaceFunction, v.Name)
				f, _ := b.l.Lookup(objKey(spaceFunction, b.w.current, k))
				calls = !ok || f != walk.Absent
			}
		case *ast.TableRef:
			calls = b.mayBeView(v)
		}
		return !calls
	})
	return calls
}

// mayBeView reports whether a table reference may name a view: anything
// but a temporary table or a base table the walk knows.
func (b *builder) mayBeView(tr *ast.TableRef) bool {
	if tr == nil || tr.Catalog != "" || tr.Dblink != "" {
		return true
	}
	name, ok := b.key(spaceRelation, tr.Name)
	if !ok {
		return true
	}
	r := tableRef{name: name, db: b.w.current}
	switch {
	case tr.Schema != "":
		if r.db, ok = b.key(spaceDatabase, tr.Schema); !ok {
			return true
		}
	case b.w.lost || b.w.noDatabase:
		return true
	}
	f, temp, kind := b.resolve(r)
	return !temp && (f != walk.Present || kind != relTable)
}

// forgetTemporary records that a trigger or stored function may have
// created or dropped temporary tables of any name.
func (b *builder) forgetTemporary() {
	b.Forget(walk.Scope{Space: spaceTemporary, Deep: true})
	b.Session(func() { b.w.temporaryLost = true })
}
