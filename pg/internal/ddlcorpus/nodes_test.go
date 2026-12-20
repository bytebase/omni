package ddlcorpus

import (
	"slices"
	"testing"
)

// treeSample is how PostgreSQL 18.7 logs the tree of
// ALTER TABLE t ADD COLUMN b int NOT NULL REFERENCES t(a) ON DELETE CASCADE,
// trimmed, wrapped as format_node_dump wraps it.
const treeSample = `{QUERY :commandType 6 :querySource 0 :canSetTag true :utilityStmt
{ALTERTABLESTMT :relation {RANGEVAR :catalogname <> :schemaname <> :relname t
:inh true :relpersistence p :alias <> :location 12} :cmds ({ALTERTABLECMD
:subtype 0 :name <> :num 0 :newowner <> :def {COLUMNDEF :colname b :typeName
{TYPENAME :names ("pg_catalog" "int4") :typeOid 0 :setof false :pct_type false
:typmods <> :typemod -1 :arrayBounds <> :location 27} :raw_default <> :constraints
({CONSTRAINT :contype 1 :conname <> :location 31} {CONSTRAINT :contype 2
:raw_expr {A_CONST :val 1 :location 48} :location 40} {CONSTRAINT :contype 9
:pktable {RANGEVAR :relname t :location 61} :pk_attrs ("a") :fk_matchtype s
:fk_del_action c :location 50}) :fdwoptions <> :location 25} :behavior 0
:missing_ok false :recurse false}) :objtype 41 :missing_ok false} :resultRelation 0
:constvalue 4 [ 1 0 0 0 ] :hasAggs false}`

func TestFormFacts(t *testing.T) {
	tree, err := ParseNodeTree(treeSample)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range FormFacts(tree) {
		got[f] = true
	}
	for _, f := range []string{
		"ALTERTABLECMD.def",
		"ALTERTABLECMD.subtype=0", // AT_AddColumn
		"ALTERTABLESTMT.objtype=41",
		"ALTERTABLESTMT.objtype",
		"COLUMNDEF.constraints",
		"CONSTRAINT.contype=9",
		"CONSTRAINT.fk_del_action=c",
		"CONSTRAINT.pktable",
		"CONSTRAINT.raw_expr",
		"RANGEVAR.inh=true",
		"TYPENAME.typemod=-1",
		"ALTERTABLECMD.missing_ok=false",
	} {
		if !got[f] {
			t.Errorf("FormFacts has no %s", f)
		}
	}
	for _, f := range []string{
		"ALTERTABLECMD.subtype",      // zero: set to nothing
		"ALTERTABLECMD.missing_ok",   // false
		"ALTERTABLECMD.name",         // <>
		"COLUMNDEF.raw_default",      // <>
		"A_CONST.val=1",              // an expression
		"ALTERTABLESTMT.location=12", // a position
		"QUERY.commandType=6",        // the wrapper
	} {
		if got[f] {
			t.Errorf("FormFacts has %s", f)
		}
	}
}

// foreignTreeSample is how PostgreSQL 18.7 logs the tree of CREATE FOREIGN
// TABLE ft PARTITION OF t FOR VALUES IN (1) SERVER s, trimmed: the fields of
// its CreateStmt supertype are written base.<field>.
const foreignTreeSample = `{QUERY :commandType 6 :utilityStmt {CREATEFOREIGNTABLESTMT
:base.relation {RANGEVAR :relname ft :inh true :relpersistence p :location 21}
:base.tableElts <> :base.inhRelations ({RANGEVAR :relname t :location 37})
:base.partbound {PARTITIONBOUNDSPEC :strategy l :is_default false :modulus 0
:remainder 0 :listdatums ({A_CONST :val 1 :location 55}) :lowerdatums <>
:upperdatums <> :location 46} :base.oncommit 0 :base.if_not_exists false
:servername s :options <>}}`

func TestFormFactsSupertype(t *testing.T) {
	tree, err := ParseNodeTree(foreignTreeSample)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range FormFacts(tree) {
		got[f] = true
	}
	for _, f := range []string{"CREATEFOREIGNTABLESTMT.servername", "PARTITIONBOUNDSPEC.strategy=l", "PARTITIONBOUNDSPEC.listdatums"} {
		if !got[f] {
			t.Errorf("FormFacts has no %s", f)
		}
	}
}

// PostgreSQL 16 writes a Constraint's contype by name (_outConstraint).
func TestFormFactsConstraintType16(t *testing.T) {
	tree, err := ParseNodeTree(`{QUERY :commandType 6 :utilityStmt {CREATESTMT :tableElts ({COLUMNDEF :colname a :constraints ({CONSTRAINT :conname <> :deferrable false :initdeferred false :location 30 :contype NOT_NULL})})}}`)
	if err != nil {
		t.Fatal(err)
	}
	if facts := FormFacts(tree); !slices.Contains(facts, "CONSTRAINT.contype=1") {
		t.Errorf("FormFacts gives %v, without CONSTRAINT.contype=1", facts)
	}
}
