package catalog

import (
	"encoding/binary"
	nodes "github.com/bytebase/omni/pg/ast"
	"regexp"
	"slices"
	"strconv"
	"strings"

	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
)

// The change readout is what TestDDLCorpusExec compares, beside each
// statement's verdict, with the rows the recording says the statement
// changed: the objects it added and removed, and the dependencies it
// recorded and took away. The recording reads every catalog; the readout
// covers the relations of comparedChanges, which the catalog keeps, and names
// each row as the recording does, with pg_identify_object's type and
// identity.
//
// pg: src/backend/catalog/objectaddress.c — pg_identify_object, getObjectIdentityParts

// comparedChanges are the catalogs whose added and removed rows the readout
// compares, and of each the columns whose values it compares
// (comparedColumns): every one of a row that comes, the new values of those
// that change of a row changed in place. A row made again under its name
// is left out (SkipRebuilt).
var comparedChanges = &enginecorpus.Comparison{
	Relations: map[string][]string{
		"pg_namespace": comparedColumns["pg_namespace"], "pg_class": comparedColumns["pg_class"], "pg_type": comparedColumns["pg_type"],
		"pg_proc": comparedColumns["pg_proc"], "pg_constraint": comparedColumns["pg_constraint"],
		"pg_index": comparedColumns["pg_index"], "pg_attrdef": comparedColumns["pg_attrdef"],
		"pg_sequence": comparedColumns["pg_sequence"], "pg_attribute": comparedColumns["pg_attribute"],
		"pg_trigger": comparedColumns["pg_trigger"], "pg_rewrite": comparedColumns["pg_rewrite"],
		"pg_policy": comparedColumns["pg_policy"], "pg_extension": comparedColumns["pg_extension"],
		"pg_inherits": comparedColumns["pg_inherits"], "pg_language": comparedColumns["pg_language"],
		"pg_depend": nil, "pg_description": comparedColumns["pg_description"], "pg_shdepend": nil,
		"pg_enum": comparedColumns["pg_enum"], "pg_range": comparedColumns["pg_range"],
		"pg_aggregate": comparedColumns["pg_aggregate"], "pg_partitioned_table": comparedColumns["pg_partitioned_table"],
		"pg_ts_parser": comparedColumns["pg_ts_parser"], "pg_ts_template": comparedColumns["pg_ts_template"],
		"pg_ts_dict": comparedColumns["pg_ts_dict"], "pg_ts_config": comparedColumns["pg_ts_config"],
		"pg_ts_config_map": nil, "pg_conversion": comparedColumns["pg_conversion"],
	},
	SkipRebuilt: true,
	Rewrite: func(_ enginecorpus.Target, c *enginecorpus.Change) bool {
		c.Name = timesSuffix.ReplaceAllString(c.Name, "")
		if c.Relation == "pg_depend" && !readoutDependency(c.Name) || c.Relation == "pg_description" && !readoutKind(c.Name) ||
			c.Relation == "pg_shdepend" && !readoutSharedDependency(c.Name) {
			return false
		}
		// A comment is compared by the text an object is left with: a
		// built-in object comes with one the catalog does not hold, so a
		// statement that changes it on the server sets one in the catalog.
		if c.Relation == "pg_description" && c.Mark == "~" {
			c.Mark, c.Old = "+", nil
		}
		// A rule's own text is left out: the catalog does not deparse a
		// rule's actions. A view's _RETURN rule is its query's.
		if c.Relation == "pg_rewrite" && !strings.HasPrefix(c.Name, `rule "_RETURN" on `) {
			delete(c.New, "ruledef_text")
			delete(c.Old, "ruledef_text")
		}
		// A row whose stored values did not move, only how its references
		// read, is a rename's echo, which the answers mark ≈ and the
		// comparison leaves out; a row that did move lists every column that
		// reads otherwise, as the answers do.
		if c.Mark == "~" {
			stored := false
			for col, v := range c.New {
				stored = stored || !notComparedInPlace[col] && refsMoved(c.Old[col], v)
			}
			for col := range c.New {
				if notComparedInPlace[col] || !stored {
					delete(c.New, col)
					delete(c.Old, col)
				}
			}
		}
		for col, v := range c.New {
			c.New[col] = refDisplay(v)
		}
		for col, v := range c.Old {
			c.Old[col] = refDisplay(v)
		}
		return true
	},
}

// notComparedInPlace are the columns a row changed in place is not compared
// in: relnatts counts the dropped columns, which the catalog does not keep;
// an expression's text reads otherwise after a rename of what it reads,
// where PostgreSQL's stored tree, which names it by number, did not change;
// and connoinherit, which the readout derives as a constraint is made, and
// which an ATTACH PARTITION that adopts one leaves as it was.
var notComparedInPlace = map[string]bool{
	"relnatts": true, "conbin_text": true, "adbin_text": true, "polqual_text": true, "polwithcheck_text": true,
	"connoinherit": true, "indexdef_text": true, "ruledef_text": true, "relpartbound_text": true,
	"proargdefaults_text": true, "typdefault": true,
}

// An rkey identifies a row of the readout whatever its name: the catalog,
// an object (a code, an OID, a sub-object), and for a pg_depend row the
// referenced object and the dependency's type. A rename leaves it as it is.
type rkey struct {
	cat  byte
	typ  byte
	oid  uint32
	sub  int32
	rtyp byte
	roid uint32
	rsub int32
	dt   DepType
}

// text is the key as a snapshot holds it.
func (k rkey) text() string {
	b := make([]byte, 0, 20)
	b = append(b, k.cat, k.typ, k.rtyp, byte(k.dt))
	for _, n := range [...]uint32{k.oid, uint32(k.sub), k.roid, uint32(k.rsub)} {
		b = binary.BigEndian.AppendUint32(b, n)
	}
	return string(b)
}

// A namer names a catalog's objects for one readout, each once.
type namer struct {
	c      *Catalog
	types  map[uint32]string
	procs  map[uint32]string
	rels   map[uint32]string
	consts map[uint32]string
	dcons  map[uint32]*DomainConstraint
	domOf  map[uint32]uint32
}

// changeReadout reads the catalog's rows.
func (c *Catalog) changeReadout() *enginecorpus.Snapshot {
	n := &namer{c: c, types: map[uint32]string{}, procs: map[uint32]string{}, rels: map[uint32]string{},
		consts: map[uint32]string{}, dcons: map[uint32]*DomainConstraint{}, domOf: map[uint32]uint32{}}
	for _, dt := range c.domainTypes {
		for _, dc := range dt.allConstraints() {
			n.dcons[dc.OID] = dc
			n.domOf[dc.OID] = dt.TypeOID
		}
	}
	s := enginecorpus.NewSnapshot()
	for rel := range comparedChanges.Relations {
		s.Rows[rel] = map[string]*enginecorpus.Row{}
	}
	put := func(cat byte, typ byte, oid uint32, sub int32, catalog, obj string) *enginecorpus.Row {
		r := &enginecorpus.Row{Name: obj}
		s.Rows[catalog][rkey{cat: cat, typ: typ, oid: oid, sub: sub}.text()] = r
		return r
	}
	for _, sch := range c.schemas {
		if sch.OID == PGCatalogNamespace || sch.OID == PGToastNamespace || sch.Name == "information_schema" {
			continue
		}
		put('n', 'n', sch.OID, 0, "pg_namespace", "schema "+quoteIdentifier(normalTempSchema(sch.Name))).Cols = map[string]string{
			"nspname": normalTempSchema(sch.Name), "nspowner": ownerRef(sch.effectiveOwner()), "nspacl": n.aclText('n', sch.OID, "", sch.effectiveOwner())}
		// A session's temporary schema comes with its TOAST schema.
		if tempSchemaNumber.MatchString(sch.Name) || sch.Name == "pg_temp" {
			put('N', 'n', sch.OID, 0, "pg_namespace", "schema pg_toast_temp").Cols = map[string]string{
				"nspname": "pg_toast_temp", "nspowner": ownerRef(""), "nspacl": "∅"}
		}
	}
	for _, rel := range c.relationByOID {
		if rel.OID < FirstNormalObjectId {
			continue
		}
		kind, qn := relKindWord(rel.RelKind), n.rel(rel.OID)
		put('r', 'r', rel.OID, 0, "pg_class", kind+" "+qn).Cols = n.classValues(rel)
		for _, col := range rel.Columns {
			if col.AttNum <= 0 {
				continue
			}
			put('a', 'r', rel.OID, int32(col.AttNum), "pg_attribute", kind+" "+qn+" column "+col.Name).Cols = n.attributeValues(rel, col)
			if hasAttrdef(col) {
				put('d', 'r', rel.OID, int32(col.AttNum), "pg_attrdef", "default value for "+qn+"."+quoteIdentifier(col.Name)).Cols =
					map[string]string{"adrelid": n.relRef(rel.OID), "adnum": intText(col.AttNum), "adbin_text": n.defaultText(rel, col)}
			}
		}
		if rel.RelKind == 'v' || rel.RelKind == 'm' {
			put('W', 'r', rel.OID, 0, "pg_rewrite", `rule "_RETURN" on `+qn).Cols = n.ruleValues("_RETURN", n.viewRuleText(rel), rel.OID, '1', true, 'O')
		}
	}
	for _, idx := range c.indexes {
		qn := n.rel(idx.OID)
		put('r', 'i', idx.OID, 0, "pg_class", "index "+qn).Cols = n.indexClassValues(idx)
		put('x', 'i', idx.OID, 0, "pg_index", "index "+qn).Cols = n.indexValues(idx)
		for i, col := range idx.ColumnNames {
			r := put('a', 'i', idx.OID, int32(i+1), "pg_attribute", "index "+qn+" column "+col)
			if i < len(idx.Columns) {
				r.Cols = n.indexAttributeValues(idx, i)
			}
		}
		// A partition's index inherits from the partitioned table's.
		if idx.ParentIndexOID != 0 {
			put('h', 'i', idx.OID, 1, "pg_inherits", "index "+qn+" 1").Cols =
				map[string]string{"inhrelid": "index " + qn, "inhparent": n.relRef(idx.ParentIndexOID), "inhseqno": "1"}
		}
	}
	for _, seq := range c.sequenceByOID {
		qn := n.rel(seq.OID)
		put('r', 's', seq.OID, 0, "pg_class", "sequence "+qn).Cols = n.sequenceClassValues(seq)
		put('S', 's', seq.OID, 0, "pg_sequence", "sequence "+qn).Cols = n.sequenceValues(seq)
		for i, col := range []string{"last_value", "log_cnt", "is_called"} {
			put('a', 's', seq.OID, int32(i+1), "pg_attribute", "sequence "+qn+" column "+col).Cols = n.sequenceAttributeValues(i)
		}
		// Before 14 a sequence has a row type, which the catalog does not
		// keep as a type.
		if c.release.sequenceRowTypes {
			put('t', 's', seq.OID, 0, "pg_type", "type "+qn).Cols = n.sequenceRowTypeValues(seq)
		}
	}
	for oid := range c.typeByOID {
		if oid >= FirstNormalObjectId {
			put('t', 't', oid, 0, "pg_type", "type "+n.typ(oid)).Cols = n.typeValues(c.typeByOID[oid])
		}
	}
	for oid := range c.userProcs {
		if oid >= FirstNormalObjectId {
			put('p', 'f', oid, 0, "pg_proc", n.proc(oid)).Cols = n.procValues(c.userProcs[oid])
		}
	}
	for oid, con := range c.constraints {
		put('c', 'c', oid, 0, "pg_constraint", n.con(oid)).Cols = n.constraintValues(con)
	}
	for oid, dc := range n.dcons {
		put('c', 'c', oid, 0, "pg_constraint", n.con(oid)).Cols = n.domainConstraintValues(dc, n.domOf[oid])
	}
	for _, trg := range c.triggers {
		rel := c.relationByOID[trg.RelOID]
		if rel == nil {
			continue
		}
		// Before 15 a constraint trigger cloned to a partition is internal,
		// and the recording names an internal trigger by its constraint.
		if trg.IsConstraint && trg.ParentTriggerOID != 0 && c.Version() < 15 {
			put('g', 'g', trg.OID, 0, "pg_trigger", "internal trigger of table constraint "+quoteIdentifier(trg.Name)+" on "+n.rel(rel.OID)+" "+strconv.Itoa(triggerType(trg))).Cols = n.triggerValues(trg)
			continue
		}
		put('g', 'g', trg.OID, 0, "pg_trigger", "trigger "+quoteIdentifier(trg.Name)+" on "+n.rel(rel.OID)).Cols = n.triggerValues(trg)
	}
	// A deferrable unique, primary key or exclusion constraint checks its
	// rows with an internal trigger after each insert and update.
	//
	// pg: src/backend/catalog/index.c — index_constraint_create (CreateTrigger of unique_key_recheck)
	for _, con := range c.constraints {
		if deferrableKeyTrigger(con) && c.relationByOID[con.RelOID] != nil {
			put('G', 'c', con.OID, 0, "pg_trigger", "internal trigger of "+n.con(con.OID)+" 21").Cols = n.deferrableTriggerValues(con)
		}
	}
	for _, rule := range c.rules {
		if c.relationByOID[rule.OwnerRelOID] != nil {
			put('w', 'R', rule.OID, 0, "pg_rewrite", "rule "+quoteIdentifier(rule.Name)+" on "+n.rel(rule.OwnerRelOID)).Cols =
				n.ruleValues(rule.Name, "∅", rule.OwnerRelOID, '0'+byte(rule.Event), rule.Instead, rule.Mode)
		}
	}
	for _, pol := range c.policies {
		if c.relationByOID[pol.RelOID] != nil {
			put('P', 'p', pol.OID, 0, "pg_policy", "policy "+quoteIdentifier(pol.Name)+" on "+n.rel(pol.RelOID)).Cols = n.policyValues(pol)
		}
	}
	for _, ext := range c.extensions {
		if ext.OID >= FirstNormalObjectId {
			put('e', 'e', ext.OID, 0, "pg_extension", "extension "+quoteIdentifier(ext.Name)).Cols = n.extensionValues(ext)
		}
	}
	for _, l := range c.languages {
		if !c.pinnedForReadout('l', l.OID) {
			put('l', 'l', l.OID, 0, "pg_language", "language "+quoteIdentifier(l.Name)).Cols = n.languageValues(l)
		}
	}
	for _, inh := range c.inhEntries {
		if c.relationByOID[inh.InhRelID] != nil {
			put('h', 'r', inh.InhRelID, inh.InhSeqNo, "pg_inherits", n.object('r', inh.InhRelID, 0, false)+" "+strconv.Itoa(int(inh.InhSeqNo))).Cols =
				map[string]string{"inhrelid": n.relRef(inh.InhRelID), "inhparent": n.relRef(inh.InhParent), "inhseqno": intText(inh.InhSeqNo)}
		}
	}
	// pg_description: the comments the catalog keeps, on objects of a kind
	// the readout names.
	for k, text := range c.comments {
		if obj := n.commentObject(k); obj != "" {
			put('C', k.ObjType, k.ObjOID, int32(k.SubID), "pg_description", obj).Cols = map[string]string{"description": text}
		}
	}
	// pg_enum, pg_range, pg_aggregate, pg_partitioned_table: what an enum,
	// a range type, an aggregate and a partitioned table keep besides.
	for _, et := range c.enumTypes {
		for _, v := range et.Values {
			put('U', 't', v.OID, 0, "pg_enum", "type "+n.typ(et.TypeOID)+" "+v.Label).Cols = map[string]string{
				"enumlabel": v.Label, "enumsortorder": strconv.FormatFloat(float64(v.SortOrder), 'g', -1, 32), "enumtypid": n.typeRef(et.TypeOID)}
		}
	}
	for _, rt := range c.rangeTypes {
		v := map[string]string{"rngsubtype": n.typeRef(rt.SubTypeOID), "rngcollation": n.rangeCollation(rt),
			"rngcanonical": n.procRef(rt.CanonicalOID), "rngsubdiff": n.procRef(rt.SubtypeDiffOID)}
		if c.Version() >= 14 {
			v["rngmultitypid"] = n.typeRef(rt.MultirangeOID)
		}
		put('G', 't', rt.OID, 0, "pg_range", "type "+n.typ(rt.OID)).Cols = v
	}
	for oid, up := range c.userProcs {
		if oid >= FirstNormalObjectId && up.Kind == 'a' {
			kind := up.AggKind
			if kind == 0 {
				kind = 'n'
			}
			put('A', 'f', oid, 0, "pg_aggregate", n.proc(oid)).Cols = map[string]string{"aggkind": charText(kind), "aggnumdirectargs": intText(up.AggNumDirectArgs)}
		}
	}
	for _, rel := range c.relationByOID {
		if rel.OID >= FirstNormalObjectId && rel.PartitionInfo != nil {
			put('T', 'r', rel.OID, 0, "pg_partitioned_table", n.object('r', rel.OID, 0, false)).Cols = n.partitionValues(rel)
		}
	}
	// Text search objects and conversions, built-in and made, and each
	// configuration's map, named as pg_ts_config_map's rows are, by every
	// column.
	for _, o := range c.namedObjects().byOID {
		rel := map[nodes.ObjectType]string{nodes.OBJECT_TSPARSER: "pg_ts_parser", nodes.OBJECT_TSTEMPLATE: "pg_ts_template",
			nodes.OBJECT_TSDICTIONARY: "pg_ts_dict", nodes.OBJECT_TSCONFIGURATION: "pg_ts_config", nodes.OBJECT_CONVERSION: "pg_conversion"}[o.kind]
		if rel == "" {
			continue
		}
		put('Z', o.dep(), o.OID, 0, rel, n.nsName(o)).Cols = n.nsValues(o)
		if o.kind != nodes.OBJECT_TSCONFIGURATION {
			continue
		}
		for _, m := range o.mappings {
			tok, ok := n.tokenNumber(o, m.token)
			if !ok || !c.mapKnown(o) && !m.stated {
				continue
			}
			dict := "-"
			if d := c.namedObjects().byOID[m.dict]; d != nil {
				dict = n.nsName(d)
			}
			key := rkey{cat: 'z', typ: 'C', oid: o.OID, sub: tok, roid: m.dict, rsub: int32(m.seq)}.text()
			s.Rows["pg_ts_config_map"][key] = &enginecorpus.Row{Name: "mapcfg=" + n.nsName(o) + " maptokentype=" + strconv.Itoa(int(tok)) +
				" mapseqno=" + strconv.Itoa(m.seq) + " mapdict=" + dict}
		}
	}
	n.sharedDepends(s.Rows["pg_shdepend"])
	n.depends(s.Rows["pg_depend"])
	return s
}

// readoutSharedDependency reports whether a recorded pg_shdepend row,
// "object → role (type)", is on an object of a kind the readout covers.
func readoutSharedDependency(row string) bool {
	obj, rest, ok := strings.Cut(row, " → ")
	return ok && strings.HasPrefix(rest, "role ") && readoutKind(obj)
}

// sharedDepends adds the pg_shdepend rows the catalog implies: an object's
// owner but the bootstrap superuser, which is pinned (o); each role its ACL
// names but its owner (a); a policy's roles (r).
//
// pg: src/backend/catalog/pg_shdepend.c — recordDependencyOnOwner, updateAclDependencies, recordDependencyOnPolicy's caller
func (n *namer) sharedDepends(rows map[string]*enginecorpus.Row) {
	c := n.c
	add := func(typ byte, oid uint32, sub int32, obj, role string, t byte) {
		if obj == "" || role == "" || role == "postgres" {
			return
		}
		key := rkey{cat: 'H', typ: typ, oid: oid, sub: sub, dt: DepType(t)}.text() + "\x00" + role
		rows[key] = &enginecorpus.Row{Name: obj + " → role " + quoteIdentifier(role) + " (" + string(t) + ")"}
	}
	owned := func(typ byte, oid uint32, obj, owner string, code byte) {
		add(typ, oid, 0, obj, owner, 'o')
		if code != 0 {
			for _, r := range n.aclRoles(code, oid, "", owner) {
				add(typ, oid, 0, obj, r, 'a')
			}
		}
	}
	for _, rel := range c.relationByOID {
		if rel.OID < FirstNormalObjectId {
			continue
		}
		// A composite type's owner is its type's, not its relation's.
		if rel.RelKind == 'c' {
			if rel.RowTypeOID != 0 {
				owned('t', rel.RowTypeOID, "type "+n.typ(rel.RowTypeOID), rel.OwnerName, 'T')
			}
			continue
		}
		owned('r', rel.OID, n.object('r', rel.OID, 0, false), rel.OwnerName, 'r')
		for _, col := range rel.Columns {
			if col.AttNum > 0 {
				for _, r := range n.aclRoles('r', rel.OID, col.Name, rel.OwnerName) {
					add('r', rel.OID, int32(col.AttNum), n.object('r', rel.OID, int32(col.AttNum), false), r, 'a')
				}
			}
		}
	}
	for _, seq := range c.sequenceByOID {
		owned('s', seq.OID, "sequence "+n.rel(seq.OID), seq.OwnerName, 's')
	}
	for oid, up := range c.userProcs {
		if oid >= FirstNormalObjectId {
			owned('f', oid, n.proc(oid), up.OwnerName, 'f')
		}
	}
	// An array, a relation's row type and a multirange are owned through
	// the type they go with: a multirange has an owner row of its own only
	// once ALTER TYPE gave it an owner apart from its range's, which 14 to
	// 16 allow.
	//
	// pg: src/backend/catalog/pg_type.c — GenerateTypeDependencies (isDependentType)
	// pg: src/backend/commands/typecmds.c — AlterTypeOwner_oid (hasDependEntry)
	rangeOwner := map[uint32]string{}
	for _, rt := range c.rangeTypes {
		if bt := c.typeByOID[rt.OID]; bt != nil && rt.MultirangeOID != 0 {
			rangeOwner[rt.MultirangeOID] = n.typeOwner(bt)
		}
	}
	for oid, bt := range c.typeByOID {
		if oid < FirstNormalObjectId || bt.RelID != 0 || bt.Elem != 0 && bt.Category == 'A' {
			continue
		}
		if owner, ok := rangeOwner[oid]; ok && owner == n.typeOwner(bt) {
			continue
		}
		owned('t', oid, "type "+n.typ(oid), n.typeOwner(bt), 'T')
	}
	for _, sch := range c.schemas {
		if sch.OID >= FirstNormalObjectId || sch.OID == PublicNamespace {
			owned('n', sch.OID, "schema "+quoteIdentifier(normalTempSchema(sch.Name)), sch.effectiveOwner(), 'n')
		}
	}
	for _, l := range c.languages {
		if !c.pinnedForReadout('l', l.OID) {
			owned('l', l.OID, "language "+quoteIdentifier(l.Name), l.OwnerName, 0)
		}
	}
	for _, ext := range c.extensions {
		if ext.OID >= FirstNormalObjectId {
			owned('e', ext.OID, "extension "+quoteIdentifier(ext.Name), ext.OwnerName, 0)
		}
	}
	for _, o := range c.namedObjects().byOID {
		if o.OID >= FirstNormalObjectId && o.OwnerName != "" {
			owned(o.dep(), o.OID, n.nsName(o), o.OwnerName, 0)
		}
	}
	for _, pol := range c.policies {
		for _, r := range pol.Roles {
			if r != "" && !strings.EqualFold(r, "public") {
				add('p', pol.OID, 0, n.object('p', pol.OID, 0, true), r, 'r')
			}
		}
	}
}

// hasAttrdef reports whether a column has a pg_attrdef row: a default, but
// not an identity column's, or a generation expression.
func hasAttrdef(col *Column) bool {
	return col.HasDefault && col.Identity == 0 || col.Generated != 0
}

// readoutDependency reports whether a recorded pg_depend row, "object →
// referenced (type)", is between objects of kinds the readout covers.
func readoutDependency(row string) bool {
	obj, rest, ok := strings.Cut(row, " → ")
	if !ok {
		return false
	}
	i := strings.LastIndex(rest, " (")
	if i < 0 {
		return false
	}
	return readoutKind(obj) && readoutKind(rest[:i])
}

// readoutKinds are the pg_identify_object types the readout names, longest
// first where one starts another.
var readoutKinds = []string{
	"materialized view column ", "composite type column ", "foreign table column ", "sequence column ",
	"index column ", "table column ", "view column ", "table constraint ", "domain constraint ",
	"default value for ", "materialized view ", "composite type ", "foreign table ", "schema ", "table ",
	"view ", "index ", "sequence ", "type ", "function ", "procedure ", "aggregate ", "trigger ", "rule ",
	"policy ", "extension ", "language ", "text search parser ", "text search template ",
	"text search dictionary ", "text search configuration ", "conversion ",
}

func readoutKind(name string) bool {
	if strings.HasPrefix(name, "function of ") || strings.HasPrefix(name, "operator of ") {
		return false
	}
	for _, k := range readoutKinds {
		if strings.HasPrefix(name, k) {
			return true
		}
	}
	return false
}

// timesSuffix is how an answer counts identical rows of a catalog with no
// key; the readout compares which rows there are, not how many.
var timesSuffix = regexp.MustCompile(` ×[0-9]+$`)

// relKindWord is how pg_identify_object names a relation of a relkind.
func relKindWord(kind byte) string {
	switch kind {
	case 'v':
		return "view"
	case 'm':
		return "materialized view"
	case 'c':
		return "composite type"
	case 'f':
		return "foreign table"
	case 'S':
		return "sequence"
	case 'i', 'I':
		return "index"
	}
	return "table"
}

// normalTempSchema writes a session's temporary schema as the recording
// does, without the number that depends on the session.
func normalTempSchema(name string) string {
	if tempSchemaNumber.MatchString(name) {
		return tempSchemaNumber.ReplaceAllString(name, "pg_${1}temp")
	}
	return name
}

var tempSchemaNumber = regexp.MustCompile(`^pg_(toast_)?temp_[0-9]+$`)

func qualified(s *Schema, name string) string {
	if s == nil {
		return quoteIdentifier(name)
	}
	return quoteIdentifier(normalTempSchema(s.Name)) + "." + quoteIdentifier(name)
}

// rel is a relation's, an index's or a sequence's identity: its schema and
// name, each quoted where it needs it.
func (n *namer) rel(oid uint32) string {
	if s, ok := n.rels[oid]; ok {
		return s
	}
	s := ""
	c := n.c
	switch {
	case c.relationByOID[oid] != nil:
		s = qualified(c.relationByOID[oid].Schema, c.relationByOID[oid].Name)
	case c.indexes[oid] != nil:
		s = qualified(c.indexes[oid].Schema, c.indexes[oid].Name)
	case c.sequenceByOID[oid] != nil:
		s = qualified(c.sequenceByOID[oid].Schema, c.sequenceByOID[oid].Name)
	}
	n.rels[oid] = s
	return s
}

// typ is format_type_be_qualified: a built-in type with a name of the
// standard's spelled so, any other type qualified by its schema.
//
// pg: src/backend/utils/adt/format_type.c — format_type_extended (FORMAT_TYPE_FORCE_QUALIFY)
func (n *namer) typ(oid uint32) string {
	if s, ok := n.types[oid]; ok {
		return s
	}
	s := n.typeName(oid)
	n.types[oid] = s
	return s
}

func (n *namer) typeName(oid uint32) string {
	bt := n.c.typeByOID[oid]
	if bt == nil {
		return "#" + strconv.FormatUint(uint64(oid), 10)
	}
	if bt.Elem != 0 && bt.Category == 'A' && bt.Len == -1 {
		return n.typ(bt.Elem) + "[]"
	}
	switch oid {
	case BITOID:
		return "bit"
	case BOOLOID:
		return "boolean"
	case BPCHAROID:
		return "character"
	case FLOAT4OID:
		return "real"
	case FLOAT8OID:
		return "double precision"
	case INT2OID:
		return "smallint"
	case INT4OID:
		return "integer"
	case INT8OID:
		return "bigint"
	case NUMERICOID:
		return "numeric"
	case INTERVALOID:
		return "interval"
	case TIMEOID:
		return "time without time zone"
	case TIMETZOID:
		return "time with time zone"
	case TIMESTAMPOID:
		return "timestamp without time zone"
	case TIMESTAMPTZOID:
		return "timestamp with time zone"
	case VARBITOID:
		return "bit varying"
	case VARCHAROID:
		return "character varying"
	}
	schema := "pg_catalog"
	if s := n.c.schemas[bt.Namespace]; s != nil {
		schema = normalTempSchema(s.Name)
	}
	return quoteIdentifier(schema) + "." + quoteIdentifier(bt.TypeName)
}

// proc is a routine's type and identity: its kind, then its name qualified
// and its input arguments' types.
//
// pg: src/backend/utils/adt/regproc.c — format_procedure_extended (FORMAT_PROC_FORCE_QUALIFY)
func (n *namer) proc(oid uint32) string {
	if s, ok := n.procs[oid]; ok {
		return s
	}
	up := n.c.userProcs[oid]
	if up == nil {
		return ""
	}
	kind := "function"
	switch up.Kind {
	case 'p':
		kind = "procedure"
	case 'a':
		kind = "aggregate"
	}
	args := make([]string, len(up.ArgTypes))
	for i, t := range up.ArgTypes {
		args[i] = n.typ(t)
	}
	s := kind + " " + qualified(up.Schema, up.Name) + "(" + strings.Join(args, ",") + ")"
	n.procs[oid] = s
	return s
}

// con is a constraint's type and identity: a table's, or a domain's.
func (n *namer) con(oid uint32) string {
	if s, ok := n.consts[oid]; ok {
		return s
	}
	s := ""
	if con := n.c.constraints[oid]; con != nil {
		if n.c.relationByOID[con.RelOID] != nil {
			s = "table constraint " + quoteIdentifier(con.Name) + " on " + n.rel(con.RelOID)
		}
	} else if dc := n.dcons[oid]; dc != nil {
		s = "domain constraint " + quoteIdentifier(dc.Name) + " on " + n.typ(n.domOf[oid])
	}
	n.consts[oid] = s
	return s
}

// object is pg_identify_object's type and identity for an object the
// catalog's dependency entries name, by their codes; "" for a kind the
// readout leaves out. As the dependent of a dependency, a column with a
// default is its default (the catalog keeps a default's dependencies on
// its column), and a view is its rule.
func (n *namer) object(typ byte, oid uint32, sub int32, dependent bool) string {
	c := n.c
	switch typ {
	case 'r', 'i', 's':
		if rel := c.relationByOID[oid]; rel != nil {
			qn := n.rel(oid)
			if sub > 0 {
				for _, col := range rel.Columns {
					if int32(col.AttNum) != sub {
						continue
					}
					if dependent && hasAttrdef(col) {
						return "default value for " + qn + "." + quoteIdentifier(col.Name)
					}
					return relKindWord(rel.RelKind) + " column " + qn + "." + quoteIdentifier(col.Name)
				}
				return ""
			}
			if dependent && (rel.RelKind == 'v' || rel.RelKind == 'm') {
				return `rule "_RETURN" on ` + qn
			}
			return relKindWord(rel.RelKind) + " " + qn
		}
		if idx := c.indexes[oid]; idx != nil {
			if sub > 0 {
				if int(sub) <= len(idx.ColumnNames) {
					return "index column " + n.rel(oid) + "." + quoteIdentifier(idx.ColumnNames[sub-1])
				}
				return ""
			}
			return "index " + n.rel(oid)
		}
		if c.sequenceByOID[oid] != nil {
			return "sequence " + n.rel(oid)
		}
	case 't':
		if c.typeByOID[oid] != nil {
			return "type " + n.typ(oid)
		}
	case 'f':
		return n.proc(oid)
	case 'c':
		return n.con(oid)
	case 'g':
		if trg := c.triggers[oid]; trg != nil && c.relationByOID[trg.RelOID] != nil {
			return "trigger " + quoteIdentifier(trg.Name) + " on " + n.rel(trg.RelOID)
		}
	case 'p':
		if pol := c.policies[oid]; pol != nil && c.relationByOID[pol.RelOID] != nil {
			return "policy " + quoteIdentifier(pol.Name) + " on " + n.rel(pol.RelOID)
		}
	case 'R':
		if rule := c.rules[oid]; rule != nil && c.relationByOID[rule.OwnerRelOID] != nil {
			return "rule " + quoteIdentifier(rule.Name) + " on " + n.rel(rule.OwnerRelOID)
		}
	case 'l':
		if l := c.languageByOID(oid); l != nil {
			return "language " + quoteIdentifier(l.Name)
		}
	case 'n':
		if s := c.schemas[oid]; s != nil {
			return "schema " + quoteIdentifier(normalTempSchema(s.Name))
		}
	case 'e':
		for _, ext := range c.extensions {
			if ext.OID == oid {
				return "extension " + quoteIdentifier(ext.Name)
			}
		}
	case 'P', 'M', 'D', 'C', 'V':
		if o := c.namedObjects().byOID[oid]; o != nil && o.dep() == typ {
			return n.nsName(o)
		}
	}
	return ""
}

// triggerType is pg_trigger.tgtype: row, before, the events, instead of.
//
// pg: src/include/catalog/pg_trigger.h — TRIGGER_TYPE_ROW and the rest
func triggerType(trg *Trigger) int {
	t := 0
	if trg.ForEachRow {
		t |= 1
	}
	switch trg.Timing {
	case TriggerBefore:
		t |= 2
	case TriggerInsteadOf:
		t |= 64
	}
	for _, e := range []struct {
		ev  TriggerEvent
		bit int
	}{{TriggerEventInsert, 4}, {TriggerEventDelete, 8}, {TriggerEventUpdate, 16}, {TriggerEventTruncate, 32}} {
		if trg.Events&e.ev != 0 {
			t |= e.bit
		}
	}
	return t
}

// pinnedForReadout reports whether PostgreSQL pins the object, so that
// nothing records a dependency on it: what initdb made, but the public
// schema and plpgsql's objects, which it made after pinning.
//
// pg: src/backend/catalog/pg_depend.c — recordMultipleDependencies (isObjectPinned)
func (c *Catalog) pinnedForReadout(typ byte, oid uint32) bool {
	if oid >= FirstNormalObjectId {
		return false
	}
	switch oid {
	case PublicNamespace, plpgsqlLanguageOID, plpgsqlCallHandlerOID, plpgsqlInlineHandlerOID, plpgsqlValidatorOID:
		return false
	}
	if ext := c.extByName["plpgsql"]; ext != nil && ext.OID == oid && typ == 'e' {
		return false
	}
	return true
}

// depends adds the pg_depend rows the catalog implies: the ones it records,
// written as PostgreSQL's objects (readoutDeps), and the ones PostgreSQL
// records for what the catalog holds as structure: an object's schema, a
// row type's relation, a column's type. A row naming an object of a kind
// the readout leaves out, or a pinned one, is not among them.
func (n *namer) depends(rows map[string]*enginecorpus.Row) {
	c := n.c
	add := func(typ byte, oid uint32, sub int32, obj string, rtyp byte, roid uint32, rsub int32, ref string, t DepType) {
		if obj == "" || ref == "" {
			return
		}
		rows[rkey{cat: 'D', typ: typ, oid: oid, sub: sub, rtyp: rtyp, roid: roid, rsub: rsub, dt: t}.text()] = &enginecorpus.Row{Name: obj + " → " + ref + " (" + string(t) + ")"}
	}
	for _, d := range c.readoutDeps() {
		if c.pinnedForReadout(d.RefType, d.RefOID) {
			continue
		}
		// ALTER ... DEPENDS ON EXTENSION marks the relation, not its rule;
		// before 15 a generated column itself depends, automatically, on
		// what its expression reads, and from 15 its default does.
		//
		// pg: src/backend/catalog/heap.c — StoreAttrDefault's caller, AddRelationNewConstraints
		dependent := d.DepType != DepAutoExtension && !(d.DepType == DepAuto && c.generatedColumn(d.ObjType, d.ObjOID, d.ObjSubID))
		add(d.ObjType, d.ObjOID, d.ObjSubID, n.object(d.ObjType, d.ObjOID, d.ObjSubID, dependent),
			d.RefType, d.RefOID, d.RefSubID, n.object(d.RefType, d.RefOID, d.RefSubID, false), d.DepType)
	}
	schema := func(s *Schema) (uint32, string) {
		if s == nil || c.pinnedForReadout('n', s.OID) {
			return 0, ""
		}
		return s.OID, "schema " + quoteIdentifier(normalTempSchema(s.Name))
	}
	userType := func(oid uint32) string {
		if oid < FirstNormalObjectId || c.typeByOID[oid] == nil {
			return ""
		}
		return "type " + n.typ(oid)
	}
	// Relations: the schema, the row type, each column's type.
	for _, rel := range c.relationByOID {
		if rel.OID < FirstNormalObjectId {
			continue
		}
		self := n.object('r', rel.OID, 0, false)
		sOID, sName := schema(rel.Schema)
		if rel.RelKind == 'c' {
			// A composite type's relation is the type's, not the other way.
			if rel.RowTypeOID != 0 {
				typ := "type " + n.typ(rel.RowTypeOID)
				add('r', rel.OID, 0, self, 't', rel.RowTypeOID, 0, typ, DepInternal)
				add('t', rel.RowTypeOID, 0, typ, 'n', sOID, 0, sName, DepNormal)
			}
		} else {
			add('r', rel.OID, 0, self, 'n', sOID, 0, sName, DepNormal)
			if rel.RowTypeOID != 0 {
				add('t', rel.RowTypeOID, 0, "type "+n.typ(rel.RowTypeOID), 'r', rel.OID, 0, self, DepInternal)
			}
		}
		if rel.OfTypeOID != 0 {
			add('r', rel.OID, 0, self, 't', rel.OfTypeOID, 0, userType(rel.OfTypeOID), DepNormal)
		}
		// A partition key's columns are the table's own.
		//
		// pg: src/backend/catalog/heap.c — StorePartitionKey
		if rel.PartitionInfo != nil {
			for _, a := range rel.PartitionInfo.KeyAttNums {
				if a > 0 {
					add('r', rel.OID, int32(a), n.object('r', rel.OID, int32(a), false), 'r', rel.OID, 0, self, DepInternal)
				}
			}
		}
		for _, col := range rel.Columns {
			if col.AttNum <= 0 {
				continue
			}
			sub := int32(col.AttNum)
			colName := n.object('r', rel.OID, sub, false)
			if rel.RelKind != 'v' {
				add('r', rel.OID, sub, colName, 't', col.TypeOID, 0, userType(col.TypeOID), DepNormal)
			}
			if hasAttrdef(col) {
				// From 15 a generation expression is internal to its column.
				//
				// pg: src/backend/catalog/pg_attrdef.c — StoreAttrDefault
				t := DepAuto
				if col.Generated != 0 && c.Version() >= 15 {
					t = DepInternal
				}
				add('d', rel.OID, sub, n.object('r', rel.OID, sub, true), 'r', rel.OID, sub, colName, t)
			}
		}
		if rel.RelKind == 'v' || rel.RelKind == 'm' {
			rule := `rule "_RETURN" on ` + n.rel(rel.OID)
			add('W', rel.OID, 0, rule, 'r', rel.OID, 0, self, DepInternal)
			// Before 16 a view's query holds OLD and NEW, which name the view.
			if c.Version() < 16 {
				add('W', rel.OID, 0, rule, 'r', rel.OID, 0, self, DepNormal)
			}
		}
	}
	for _, seq := range c.sequenceByOID {
		self := "sequence " + n.rel(seq.OID)
		sOID, sName := schema(seq.Schema)
		add('s', seq.OID, 0, self, 'n', sOID, 0, sName, DepNormal)
		// Before 14 the sequence's row type is internal to it.
		// pg: src/backend/catalog/heap.c (REL_13_23) — heap_create_with_catalog (AddNewRelationType)
		if c.release.sequenceRowTypes {
			add('q', seq.OID, 0, "type "+n.rel(seq.OID), 's', seq.OID, 0, self, DepInternal)
		}
		if seq.OwnerRelOID != 0 && seq.OwnerAttNum > 0 {
			t := DepAuto
			if seq.Identity {
				t = DepInternal
			}
			add('s', seq.OID, 0, self, 'r', seq.OwnerRelOID, int32(seq.OwnerAttNum), n.object('r', seq.OwnerRelOID, int32(seq.OwnerAttNum), false), t)
		}
	}
	// Types: arrays on their element, a domain on its base, a base type on
	// its support functions, every standalone type on its schema.
	//
	// pg: src/backend/catalog/pg_type.c — GenerateTypeDependencies
	for oid, bt := range c.typeByOID {
		if oid < FirstNormalObjectId {
			continue
		}
		self := "type " + n.typ(oid)
		if bt.Elem != 0 && bt.Category == 'A' && bt.Len == -1 {
			add('t', oid, 0, self, 't', bt.Elem, 0, userType(bt.Elem), DepInternal)
			continue
		}
		if bt.RelID != 0 {
			continue
		}
		sOID, sName := schema(n.c.schemas[bt.Namespace])
		add('t', oid, 0, self, 'n', sOID, 0, sName, DepNormal)
		switch bt.Type {
		case 'd':
			add('t', oid, 0, self, 't', bt.BaseType, 0, userType(bt.BaseType), DepNormal)
		case 'b':
			for _, f := range []uint32{bt.Input, bt.Output, bt.Receive, bt.Send, bt.ModIn, bt.ModOut, bt.Analyze, bt.Subscript} {
				add('t', oid, 0, self, 'f', f, 0, n.proc(f), DepNormal)
			}
		}
	}
	for oid, dc := range n.dcons {
		add('c', oid, 0, n.con(oid), 't', dc.DomainOID, 0, "type "+n.typ(dc.DomainOID), DepAuto)
	}
	// A partition's constraint cloned from the partitioned table's.
	//
	// pg: src/backend/catalog/pg_constraint.c — ConstraintSetParentConstraint
	for _, con := range c.constraints {
		if con.ConParentID == 0 || c.constraints[con.ConParentID] == nil {
			continue
		}
		self := n.con(con.OID)
		add('c', con.OID, 0, self, 'c', con.ConParentID, 0, n.con(con.ConParentID), DepPartitionPri)
		add('c', con.OID, 0, self, 'r', con.RelOID, 0, n.object('r', con.RelOID, 0, false), DepPartitionSec)
	}
	// Routines: the schema, the argument and result types, the language.
	//
	// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
	for oid, up := range c.userProcs {
		if oid < FirstNormalObjectId {
			continue
		}
		self := n.proc(oid)
		sOID, sName := schema(up.Schema)
		add('f', oid, 0, self, 'n', sOID, 0, sName, DepNormal)
		types := up.AllArgTypes
		if len(types) == 0 {
			types = up.ArgTypes
		}
		for _, t := range append(slices.Clone(types), up.RetType) {
			add('f', oid, 0, self, 't', t, 0, userType(t), DepNormal)
		}
		if l := c.languages[up.Language]; l != nil && !c.pinnedForReadout('l', l.OID) {
			add('f', oid, 0, self, 'l', l.OID, 0, "language "+quoteIdentifier(l.Name), DepNormal)
		}
	}
	// Indexes: on their constraint, a partition's on its parent's.
	//
	// pg: src/backend/catalog/index.c — index_create
	for _, idx := range c.indexes {
		self := "index " + n.rel(idx.OID)
		if c.constraints[idx.ConstraintOID] != nil {
			add('i', idx.OID, 0, self, 'c', idx.ConstraintOID, 0, n.con(idx.ConstraintOID), DepInternal)
		}
		if parent := c.indexes[idx.ParentIndexOID]; parent != nil {
			add('i', idx.OID, 0, self, 'i', parent.OID, 0, "index "+n.rel(parent.OID), DepPartitionPri)
			add('i', idx.OID, 0, self, 'r', idx.RelOID, 0, n.object('r', idx.RelOID, 0, false), DepPartitionSec)
		}
	}
	// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
	for _, trg := range c.triggers {
		if c.relationByOID[trg.RelOID] == nil {
			continue
		}
		self := n.object('g', trg.OID, 0, true)
		add('g', trg.OID, 0, self, 'r', trg.RelOID, 0, n.object('r', trg.RelOID, 0, false), DepAuto)
		add('g', trg.OID, 0, self, 'f', trg.FuncOID, 0, n.proc(trg.FuncOID), DepNormal)
	}
	for _, pol := range c.policies {
		add('p', pol.OID, 0, n.object('p', pol.OID, 0, true), 'r', pol.RelOID, 0, n.object('r', pol.RelOID, 0, false), DepAuto)
	}
	// A rule on its table, and, through OLD and NEW in its actions, on the
	// table again.
	//
	// pg: src/backend/rewrite/rewriteDefine.c — InsertRule
	for _, rule := range c.rules {
		self, ref := n.object('R', rule.OID, 0, true), n.object('r', rule.OwnerRelOID, 0, false)
		add('R', rule.OID, 0, self, 'r', rule.OwnerRelOID, 0, ref, DepAuto)
		if len(rule.actions) == 0 && rule.where == nil {
			add('R', rule.OID, 0, self, 'r', rule.OwnerRelOID, 0, ref, DepNormal)
		}
	}
	// Inheritance: a child on its parent, a partition automatically.
	//
	// pg: src/backend/commands/tablecmds.c — StoreCatalogInheritance1
	for _, inh := range c.inhEntries {
		child, parent := c.relationByOID[inh.InhRelID], c.relationByOID[inh.InhParent]
		if child == nil || parent == nil {
			continue
		}
		t := DepNormal
		if child.PartitionOf != 0 {
			t = DepAuto
		}
		add('r', child.OID, 0, n.object('r', child.OID, 0, false), 'r', parent.OID, 0, n.object('r', parent.OID, 0, false), t)
	}
	// Text search objects and conversions: on their schema, a dictionary
	// on its template, a configuration on its parser and on each
	// dictionary its map names. The catalog records their functions. What
	// initdb made by SQL after pinning (the snowball template, its
	// dictionaries and their configurations) is not pinned.
	//
	// pg: src/backend/commands/tsearchcmds.c — makeParserDependencies, makeDictionaryDependencies, makeConfigurationDependencies
	// pg: src/backend/catalog/pg_conversion.c — ConversionCreate
	for _, o := range c.namedObjects().byOID {
		if o.OID < FirstNormalObjectId {
			continue
		}
		obj := n.nsName(o)
		sOID, sName := schema(c.schemas[o.Namespace])
		add(o.dep(), o.OID, 0, obj, 'n', sOID, 0, sName, DepNormal)
		ref := func(oid uint32) {
			if r := c.namedObjects().byOID[oid]; r != nil && (r.OID >= FirstNormalObjectId || !r.pinned) {
				add(o.dep(), o.OID, 0, obj, r.dep(), oid, 0, n.nsName(r), DepNormal)
			}
		}
		switch o.kind {
		case nodes.OBJECT_TSDICTIONARY:
			ref(o.template)
		case nodes.OBJECT_TSCONFIGURATION:
			ref(o.parser)
			if c.mapKnown(o) {
				for _, m := range o.mappings {
					ref(m.dict)
				}
			}
		}
	}
	// Extensions: on their schema, and their members on them.
	//
	// pg: src/backend/commands/extension.c — InsertExtensionTuple, recordDependencyOnCurrentExtension
	for _, ext := range c.extensions {
		if ext.OID < FirstNormalObjectId {
			continue
		}
		sOID, sName := schema(c.schemas[ext.SchemaOID])
		add('e', ext.OID, 0, "extension "+quoteIdentifier(ext.Name), 'n', sOID, 0, sName, DepNormal)
	}
	for oid, extName := range c.extensionMembers {
		ext := c.extByName[extName]
		if ext == nil || ext.OID < FirstNormalObjectId {
			continue
		}
		// An array type goes with its element type, not as a member; from
		// 17 the array of a member type, or of a member relation's row
		// type, is a member too.
		//
		// pg: src/backend/commands/extension.c — ExecAlterExtensionContentsRecurse
		if bt := c.typeByOID[oid]; bt != nil && bt.Elem != 0 && bt.Category == 'A' && bt.Len == -1 {
			continue
		}
		extName := "extension " + quoteIdentifier(ext.Name)
		typ, obj := n.member(oid)
		add(typ, oid, 0, obj, 'e', ext.OID, 0, extName, 'e')
		if c.Version() >= 17 {
			elem := oid
			if rel := c.relationByOID[oid]; rel != nil {
				elem = rel.RowTypeOID
			}
			if bt := c.typeByOID[elem]; bt != nil && bt.Array != 0 && c.typeByOID[bt.Array] != nil {
				add('t', bt.Array, 0, "type "+n.typ(bt.Array), 'e', ext.OID, 0, extName, 'e')
			}
		}
	}
}

// member is the readout's code and name for an extension member.
func (n *namer) member(oid uint32) (byte, string) {
	c := n.c
	switch rel := c.relationByOID[oid]; {
	case rel != nil && rel.RelKind == 'c':
		// A composite type is a member as its type.
		return 't', "type " + n.typ(rel.RowTypeOID)
	case rel != nil:
		return 'r', n.object('r', oid, 0, false)
	case c.userProcs[oid] != nil:
		return 'f', n.proc(oid)
	case c.typeByOID[oid] != nil:
		return 't', "type " + n.typ(oid)
	case c.sequenceByOID[oid] != nil, c.indexes[oid] != nil:
		return 'r', n.object('r', oid, 0, false)
	case c.schemas[oid] != nil:
		return 'n', n.object('n', oid, 0, false)
	}
	if l := c.languageByOID(oid); l != nil {
		return 'l', "language " + quoteIdentifier(l.Name)
	}
	if o := c.namedObjects().byOID[oid]; o != nil {
		return o.dep(), n.nsName(o)
	}
	return 0, ""
}

// readoutDeps is the catalog's dependency entries as PostgreSQL records
// them, where the catalog keeps one fact another way:
//   - a whole-relation reference goes when the same object's same kind of
//     reference names one of its columns (eliminate_duplicate_dependencies);
//   - an index that implements a constraint depends on the constraint
//     alone, and another index on its table only when no key is a plain
//     column (index_create);
//   - an identity sequence's tie to its column is internal, not automatic;
//   - a constraint trigger's constraint depends on the trigger.
//
// pg: src/backend/catalog/dependency.c — eliminate_duplicate_dependencies
// pg: src/backend/catalog/index.c — index_create
func (c *Catalog) readoutDeps() []DepEntry {
	type objKey struct {
		typ byte
		oid uint32
		sub int32
		dt  DepType
		ref uint32
	}
	hasColumnRef := map[objKey]bool{}
	for _, d := range c.deps {
		if d.RefSubID != 0 {
			hasColumnRef[objKey{d.ObjType, d.ObjOID, d.ObjSubID, d.DepType, d.RefOID}] = true
		}
	}
	out := make([]DepEntry, 0, len(c.deps))
	for _, d := range c.deps {
		if d.RefSubID == 0 && hasColumnRef[objKey{d.ObjType, d.ObjOID, d.ObjSubID, d.DepType, d.RefOID}] {
			continue
		}
		if d.ObjType == 'i' && d.RefType == 'r' {
			if idx := c.indexes[d.ObjOID]; idx != nil && idx.RelOID == d.RefOID && d.DepType == DepAuto {
				if idx.ConstraintOID != 0 {
					continue
				}
				if d.RefSubID == 0 && slices.ContainsFunc(idx.Columns, func(a int16) bool { return a > 0 }) {
					continue
				}
			}
		}
		// A partition's index is the parent's partition (P), not internal.
		if d.ObjType == 'i' && d.RefType == 'i' && d.DepType == DepInternal {
			if idx := c.indexes[d.ObjOID]; idx != nil && idx.ParentIndexOID == d.RefOID {
				continue
			}
		}
		if d.ObjType == 's' && d.RefType == 'r' && d.DepType == DepAuto {
			if seq := c.sequenceByOID[d.ObjOID]; seq != nil && seq.Identity {
				continue
			}
		}
		if d.ObjType == 'g' && d.RefType == 'c' && d.DepType == DepInternal {
			d = DepEntry{ObjType: 'c', ObjOID: d.RefOID, RefType: 'g', RefOID: d.ObjOID, DepType: DepInternal}
		}
		out = append(out, d)
	}
	return out
}

// generatedColumn reports whether a dependency entry's object is a
// generated column.
func (c *Catalog) generatedColumn(typ byte, oid uint32, sub int32) bool {
	rel := c.relationByOID[oid]
	if typ != 'r' || sub <= 0 || rel == nil {
		return false
	}
	for _, col := range rel.Columns {
		if int32(col.AttNum) == sub {
			return col.Generated != 0
		}
	}
	return false
}
