package catalog

import (
	"encoding/hex"
	nodes "github.com/bytebase/omni/pg/ast"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The values the change readout writes of each row, as the recording writes
// them: an OID as the object's type and identity, "-" for none; a vector of
// OIDs as one object, or a list of them in brackets; an array of another
// type as its text ("{a,b}"); NULL as "∅"; a boolean as true or false; a
// "char" as its character, nothing for none. Only the columns of
// comparedColumns are written; the README says what each catalog leaves out
// and why.

// comparedColumns are, of each catalog the readout covers, the columns it
// compares: the ones the catalog holds, or derives without doubt from what
// it holds.
var comparedColumns = map[string][]string{
	"pg_ts_parser":         {"prsname", "prsnamespace", "prsstart", "prstoken", "prsend", "prsheadline", "prslextype"},
	"pg_ts_template":       {"tmplname", "tmplnamespace", "tmplinit", "tmpllexize"},
	"pg_ts_dict":           {"dictname", "dictnamespace", "dictowner", "dicttemplate", "dictinitoption"},
	"pg_ts_config":         {"cfgname", "cfgnamespace", "cfgowner", "cfgparser"},
	"pg_ts_config_map":     nil,
	"pg_conversion":        {"conname", "connamespace", "conowner", "conforencoding", "contoencoding", "conproc", "condefault"},
	"pg_enum":              {"enumlabel", "enumsortorder", "enumtypid"},
	"pg_range":             {"rngsubtype", "rngcollation", "rngcanonical", "rngsubdiff", "rngmultitypid"},
	"pg_aggregate":         {"aggkind", "aggnumdirectargs"},
	"pg_partitioned_table": {"partstrat", "partnatts", "partattrs", "partcollation", "partdefid"},
	"pg_namespace":         {"nspname", "nspowner", "nspacl"},
	"pg_description":       {"description"},
	"pg_class": {"relname", "relnamespace", "relkind", "relpersistence", "reloptions", "reltoastoptions", "relnatts", "relchecks", "relispartition",
		"relrowsecurity", "relforcerowsecurity", "reloftype", "reltype", "relam", "relreplident", "relowner", "relacl", "relpartbound_text"},
	"pg_attribute": {"attname", "atttypid", "atttypmod", "attnotnull", "atthasdef", "attidentity", "attgenerated",
		"attislocal", "attinhcount", "attcollation", "attndims", "attnum", "attlen", "attbyval", "attalign",
		"attstorage", "attcompression", "attfdwoptions", "attacl"},
	"pg_type": {"typname", "typnamespace", "typtype", "typcategory", "typlen", "typbyval", "typalign", "typstorage", "typdelim",
		"typelem", "typarray", "typrelid", "typinput", "typoutput", "typreceive", "typsend", "typmodin",
		"typmodout", "typanalyze", "typsubscript", "typbasetype", "typtypmod", "typndims", "typnotnull",
		"typcollation", "typisdefined", "typispreferred", "typowner", "typacl", "typdefault"},
	"pg_proc": {"proname", "pronamespace", "prokind", "provolatile", "proisstrict", "proretset", "prorettype", "proargtypes",
		"proallargtypes", "proargmodes", "proargnames", "prosecdef", "proparallel", "proleakproof",
		"prolang", "pronargs", "pronargdefaults", "proconfig", "provariadic", "procost", "prorows", "prosupport", "proowner", "proacl", "prosrc", "probin", "proargdefaults_text"},
	"pg_constraint": {"conname", "connamespace", "contype", "condeferrable", "condeferred", "convalidated", "conrelid", "contypid",
		"conindid", "conparentid", "confrelid", "confupdtype", "confdeltype", "confmatchtype", "conislocal",
		"coninhcount", "connoinherit", "conkey", "confkey", "conbin_text", "confdelsetcols", "conenforced", "conperiod"},
	"pg_index": {"indrelid", "indnatts", "indnkeyatts", "indisunique", "indnullsnotdistinct", "indisprimary",
		"indisexclusion", "indisclustered", "indisreplident", "indkey", "indoption", "indimmediate", "indisvalid", "indexdef_text"},
	"pg_attrdef":  {"adrelid", "adnum", "adbin_text"},
	"pg_sequence": {"seqtypid", "seqstart", "seqincrement", "seqmax", "seqmin", "seqcache", "seqcycle"},
	"pg_trigger": {"tgname", "tgrelid", "tgfoid", "tgtype", "tgenabled", "tgisinternal", "tgconstrrelid",
		"tgconstrindid", "tgconstraint", "tgdeferrable", "tginitdeferred", "tgnargs", "tgattr", "tgargs",
		"tgoldtable", "tgnewtable", "tgparentid"},
	"pg_rewrite":   {"rulename", "ruledef_text", "ev_class", "ev_type", "ev_enabled", "is_instead"},
	"pg_policy":    {"polname", "polrelid", "polcmd", "polpermissive", "polqual_text", "polwithcheck_text", "polroles"},
	"pg_inherits":  {"inhrelid", "inhparent", "inhseqno"},
	"pg_language":  {"lanname", "lanispl", "lanpltrusted", "lanplcallfoid", "laninline", "lanvalidator", "lanowner"},
	"pg_extension": {"extname", "extnamespace", "extrelocatable", "extversion", "extowner"},
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func charText(b byte) string {
	if b == 0 {
		return ""
	}
	return string(b)
}

func intText[I ~int | ~int16 | ~int32 | ~int64 | ~uint32](i I) string {
	return strconv.FormatInt(int64(i), 10)
}

// textArray is a text[] as PostgreSQL writes it, "∅" for none.
func textArray(xs []string) string {
	if len(xs) == 0 {
		return "∅"
	}
	out := make([]string, len(xs))
	for i, x := range xs {
		// pg: src/backend/utils/adt/arrayfuncs.c — array_out (array_isspace)
		if x == "" || strings.ContainsAny(x, "{},\"\\ \t\n\r\f\v") || strings.EqualFold(x, "null") {
			x = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(x) + `"`
		}
		out[i] = x
	}
	return "{" + strings.Join(out, ",") + "}"
}

// intArray is an int2[] as PostgreSQL writes it, "∅" for none.
func intArray(xs []int16) string {
	if len(xs) == 0 {
		return "∅"
	}
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = intText(x)
	}
	return "{" + strings.Join(out, ",") + "}"
}

// intVector is an int2vector: its numbers, a space between.
func intVector(xs []int16) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = intText(x)
	}
	return strings.Join(out, " ")
}

// oidList is an oidvector or oid[] of named objects, as the readout writes
// one: the object alone, or a list in brackets.
func oidList(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return "[" + strings.Join(names, ", ") + "]"
}

// schemaRef names a schema OID column's value.
func (n *namer) schemaRefName(s *Schema) string {
	if s == nil {
		return "-"
	}
	return "schema " + quoteIdentifier(normalTempSchema(s.Name))
}

// refTo writes a reference to an object: its name, as the answers write
// it, and the object's own key, which a rename leaves as it is, so that a
// row whose reference only reads otherwise is not one changed in place
// (refDisplay, refsMoved). None is "-".
func refTo(name string, kind byte, oid uint32) string {
	if name == "-" || name == "" {
		return name
	}
	return "\x1e" + name + "\x1f" + string(kind) + strconv.FormatUint(uint64(oid), 10) + "\x1d"
}

var refPart = regexp.MustCompile("\x1e([^\x1f]*)\x1f([^\x1d]*)\x1d")

// refDisplay is a value as the answers write it, its references' keys
// taken out.
func refDisplay(v string) string { return refPart.ReplaceAllString(v, "$1") }

// refsMoved reports whether a value changed in place changed what it
// stores, and not only how a reference in it reads.
func refsMoved(old, new string) bool {
	if !strings.Contains(old, "\x1e") && !strings.Contains(new, "\x1e") {
		return old != new
	}
	return refPart.ReplaceAllString(old, "$2") != refPart.ReplaceAllString(new, "$2")
}

func (n *namer) schemaRef(sch *Schema) string {
	if sch == nil {
		return "-"
	}
	return refTo(n.schemaRefName(sch), 'n', sch.OID)
}
func (n *namer) typeRef(oid uint32) string      { return refTo(n.typeRefName(oid), 't', oid) }
func (n *namer) relRef(oid uint32) string       { return refTo(n.relRefName(oid), 'r', oid) }
func (n *namer) procRef(oid uint32) string      { return refTo(n.procRefName(oid), 'p', oid) }
func (n *namer) collationRef(oid uint32) string { return refTo(n.collationRefName(oid), 'L', oid) }
func (n *namer) conRef(oid uint32) string       { return refTo(n.conRefName(oid), 'c', oid) }
func (n *namer) triggerRef(oid uint32) string   { return refTo(n.triggerRefName(oid), 'g', oid) }

// typeRefName names a type OID column's value.
func (n *namer) typeRefName(oid uint32) string {
	if oid == 0 {
		return "-"
	}
	return "type " + n.typ(oid)
}

// relRef names a relation OID column's value.
func (n *namer) relRefName(oid uint32) string {
	if oid == 0 {
		return "-"
	}
	if s := n.object('r', oid, 0, false); s != "" {
		return s
	}
	return "#" + strconv.FormatUint(uint64(oid), 10)
}

// procRef names a routine OID column's value: a user's routine, or a
// built-in one in pg_catalog.
func (n *namer) procRefName(oid uint32) string {
	if oid == 0 {
		return "-"
	}
	if s := n.proc(oid); s != "" {
		return s
	}
	for name, r := range plpgsqlRoutines {
		if r.oid == oid {
			return "function pg_catalog." + name + "(" + n.typeList(r.args) + ")"
		}
	}
	if bp := n.c.procByOID[oid]; bp != nil {
		kind := "function"
		switch bp.Kind {
		case 'a':
			kind = "aggregate"
		case 'p':
			kind = "procedure"
		}
		return kind + " pg_catalog." + quoteIdentifier(bp.Name) + "(" + n.typeList(bp.ArgTypes) + ")"
	}
	return "#" + strconv.FormatUint(uint64(oid), 10)
}

func (n *namer) typeList(oids []uint32) string {
	out := make([]string, len(oids))
	for i, t := range oids {
		out[i] = n.typ(t)
	}
	return strings.Join(out, ",")
}

// collationRef names a collation OID column's value.
func (n *namer) collationRefName(oid uint32) string {
	switch oid {
	case 0:
		return "-"
	case DEFAULT_COLLATION_OID, C_COLLATION_OID, 951:
		return "collation pg_catalog." + quoteIdentifier(n.c.collationName(oid))
	}
	for _, sc := range n.c.schemas {
		for _, uc := range sc.Collations {
			if uc != nil && uc.OID == oid {
				return "collation " + qualified(sc, uc.Name)
			}
		}
	}
	return "#" + strconv.FormatUint(uint64(oid), 10)
}

// classValues are a relation's pg_class row's values.
//
// pg: src/backend/catalog/heap.c — InsertPgClassTuple
func (n *namer) classValues(rel *Relation) map[string]string {
	c := n.c
	persistence := rel.Persistence
	if persistence == 0 {
		persistence = 'p'
	}
	natts, checks := 0, 0
	for _, col := range rel.Columns {
		natts = max(natts, int(col.AttNum))
	}
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintCheck {
			checks++
		}
	}
	// A partitioned table has an access method only when one is given (17).
	am := "-"
	switch rel.RelKind {
	case 'r', 'm', 't':
		am = "access method heap"
		if rel.AccessMethod != "" {
			am = "access method " + quoteIdentifier(rel.AccessMethod)
		}
	case 'p':
		if rel.AccessMethod != "" {
			am = "access method " + quoteIdentifier(rel.AccessMethod)
		}
	}
	// A table's toast.* options are its TOAST table's, and a view's check
	// option is one of its options.
	//
	// pg: src/backend/access/common/reloptions.c — transformRelOptions (validnsps); src/backend/commands/view.c — DefineView
	var options, toast []string
	for _, o := range rel.Options {
		if t, ok := strings.CutPrefix(o, "toast."); ok {
			toast = append(toast, t)
			continue
		}
		options = append(options, o)
	}
	if rel.SecurityBarrier {
		options = append(options, "security_barrier=true")
	}
	if rel.SecurityInvoker {
		options = append(options, "security_invoker=true")
	}
	switch rel.CheckOption {
	case 'l':
		options = append(options, "check_option=local")
	case 'c':
		options = append(options, "check_option=cascaded")
	}
	return map[string]string{
		"relname":             rel.Name,
		"relnamespace":        n.schemaRef(rel.Schema),
		"relkind":             charText(rel.RelKind),
		"relpersistence":      charText(persistence),
		"reloptions":          textArray(options),
		"reltoastoptions":     textArray(toast),
		"relnatts":            intText(natts),
		"relchecks":           intText(checks),
		"relispartition":      boolText(rel.PartitionOf != 0),
		"relrowsecurity":      boolText(rel.RowSecurity),
		"relforcerowsecurity": boolText(rel.ForceRowSecurity),
		"reloftype":           n.typeRef(rel.OfTypeOID),
		"reltype":             n.typeRef(rel.RowTypeOID),
		"relam":               am,
		"relreplident":        charText(replicaIdentity(rel.ReplicaIdentity, rel.RelKind)),
		"relowner":            ownerRef(rel.OwnerName),
		"relacl":              n.aclText('r', rel.OID, "", rel.OwnerName),
		"relpartbound_text":   n.boundText(rel),
	}
}

// replicaIdentity is a relation's relreplident: what the catalog holds, or
// the default, which is nothing for a relation that holds no rows a
// replica could take.
//
// pg: src/backend/catalog/heap.c — InsertPgClassTuple's caller, heap_create_with_catalog
func replicaIdentity(ri, kind byte) byte {
	if ri != 0 {
		return ri
	}
	switch kind {
	case 'r', 'p', 'm', 't':
		return 'd'
	}
	return 'n'
}

// indexClassValues are an index's pg_class row's values.
func (n *namer) indexClassValues(idx *Index) map[string]string {
	kind := byte('i')
	if rel := n.c.relationByOID[idx.RelOID]; rel != nil && rel.RelKind == 'p' {
		kind = 'I'
	}
	persistence := byte('p')
	if rel := n.c.relationByOID[idx.RelOID]; rel != nil && rel.Persistence != 0 {
		persistence = rel.Persistence
	}
	am := idx.AccessMethod
	if am == "" {
		am = "btree"
	}
	return map[string]string{
		"relname":             idx.Name,
		"relnamespace":        n.schemaRef(idx.Schema),
		"relkind":             charText(kind),
		"relpersistence":      charText(persistence),
		"reloptions":          textArray(idx.Options),
		"reltoastoptions":     "∅",
		"relnatts":            intText(len(idx.Columns)),
		"relchecks":           "0",
		"relispartition":      boolText(idx.ParentIndexOID != 0),
		"relrowsecurity":      "false",
		"relforcerowsecurity": "false",
		"reloftype":           "-",
		"reltype":             "-",
		"relam":               "access method " + quoteIdentifier(am),
		"relreplident":        "n",
		"relowner":            ownerRef(idx.OwnerName),
		"relacl":              "∅",
		"relpartbound_text":   "∅",
	}
}

// sequenceClassValues are a sequence's pg_class row's values.
func (n *namer) sequenceClassValues(seq *Sequence) map[string]string {
	persistence := seq.Persistence
	if persistence == 0 {
		persistence = 'p'
	}
	return map[string]string{
		"relname":             seq.Name,
		"relnamespace":        n.schemaRef(seq.Schema),
		"relkind":             "S",
		"relpersistence":      charText(persistence),
		"reloptions":          "∅",
		"reltoastoptions":     "∅",
		"relnatts":            "3",
		"relchecks":           "0",
		"relispartition":      "false",
		"relrowsecurity":      "false",
		"relforcerowsecurity": "false",
		"reloftype":           "-",
		"reltype":             n.sequenceRowTypeRef(seq),
		"relam":               "-",
		"relreplident":        "n",
		"relowner":            ownerRef(seq.OwnerName),
		"relacl":              n.aclText('s', seq.OID, "", seq.OwnerName),
		"relpartbound_text":   "∅",
	}
}

// sequenceRowTypeValues are the pg_type row's values of a sequence's row
// type, which it has before 14: a composite type of no array, owned as the
// sequence is.
//
// pg: src/backend/catalog/heap.c (REL_13_23) — AddNewRelationType
func (n *namer) sequenceRowTypeValues(seq *Sequence) map[string]string {
	return map[string]string{
		"typname":        seq.Name,
		"typnamespace":   n.schemaRef(seq.Schema),
		"typtype":        "c",
		"typcategory":    "C",
		"typlen":         "-1",
		"typbyval":       "false",
		"typalign":       "d",
		"typstorage":     "x",
		"typdelim":       ",",
		"typelem":        "-",
		"typarray":       "-",
		"typrelid":       n.relRef(seq.OID),
		"typinput":       n.procRef(n.builtinProc("record_in", 3)),
		"typoutput":      n.procRef(n.builtinProc("record_out", 1)),
		"typreceive":     n.procRef(n.builtinProc("record_recv", 3)),
		"typsend":        n.procRef(n.builtinProc("record_send", 1)),
		"typmodin":       "-",
		"typmodout":      "-",
		"typanalyze":     "-",
		"typbasetype":    "-",
		"typtypmod":      "-1",
		"typndims":       "0",
		"typnotnull":     "false",
		"typcollation":   "-",
		"typisdefined":   "true",
		"typispreferred": "false",
		"typowner":       ownerRef(seq.OwnerName),
		"typacl":         "∅",
		"typdefault":     "∅",
	}
}

// sequenceRowTypeRef is a sequence's row type, which it has before 14.
func (n *namer) sequenceRowTypeRef(seq *Sequence) string {
	if n.c.Version() >= 14 {
		return "-"
	}
	return refTo("type "+n.rel(seq.OID), 's', seq.OID)
}

// attributeValues are a column's pg_attribute row's values.
//
// pg: src/backend/catalog/heap.c — InsertPgAttributeTuples
func (n *namer) attributeValues(rel *Relation, col *Column) map[string]string {
	v := map[string]string{
		"attname":       col.Name,
		"atttypid":      n.typeRef(col.TypeOID),
		"atttypmod":     intText(col.TypeMod),
		"attnotnull":    boolText(col.NotNull),
		"atthasdef":     boolText(hasAttrdef(col)),
		"attidentity":   charText(col.Identity),
		"attgenerated":  charText(col.Generated),
		"attislocal":    boolText(col.IsLocal),
		"attinhcount":   intText(col.InhCount),
		"attcollation":  n.collationRef(col.Collation),
		"attndims":      intText(col.Ndims),
		"attnum":        intText(col.AttNum),
		"attlen":        intText(col.Len),
		"attbyval":      boolText(col.ByVal),
		"attalign":      charText(col.Align),
		"attstorage":    charText(col.Storage),
		"attfdwoptions": textArray(col.ForeignOptions),
		"attacl":        n.aclText('r', rel.OID, col.Name, rel.OwnerName),
	}
	if n.c.Version() >= 14 {
		v["attcompression"] = charText(col.Compression)
	}
	return v
}

// builtinProc is the OID of the built-in routine of a name with nargs
// arguments, 0 for none.
func (n *namer) builtinProc(name string, nargs int) uint32 {
	for _, bp := range n.c.procByName[name] {
		if len(bp.ArgTypes) == nargs {
			return bp.OID
		}
	}
	return 0
}

// typeRoutines are the routines a type the catalog makes reads and writes
// itself with, which the catalog does not keep: an array's, a row type's,
// an enum's, a range's or multirange's and a domain's are the server's own,
// and a shell's are shell_in and shell_out.
//
// pg: src/backend/commands/typecmds.c — DefineEnum, DefineRange, DefineDomain; src/backend/catalog/heap.c — AddNewRelationType; src/backend/catalog/pg_type.c — TypeShellMake
func (n *namer) typeRoutines(bt *BuiltinType) (in, out, recv, send, analyze, subscript uint32) {
	in, out, recv, send, analyze, subscript = bt.Input, bt.Output, bt.Receive, bt.Send, bt.Analyze, bt.Subscript
	if in != 0 {
		return
	}
	io := func(prefix string, nargsIn, nargsRecv int) {
		in, out = n.builtinProc(prefix+"_in", nargsIn), n.builtinProc(prefix+"_out", 1)
		recv, send = n.builtinProc(prefix+"_recv", nargsRecv), n.builtinProc(prefix+"_send", 1)
	}
	switch {
	case bt.Elem != 0 && bt.Category == 'A' && bt.Len == -1:
		io("array", 3, 3)
		analyze = n.builtinProc("array_typanalyze", 1)
		if n.c.Version() >= 14 {
			subscript = n.builtinProc("array_subscript_handler", 1)
		}
	case !bt.IsDefined:
		in, out = n.builtinProc("shell_in", 1), n.builtinProc("shell_out", 1)
	case bt.Type == 'c':
		io("record", 3, 3)
	case bt.Type == 'e':
		io("enum", 2, 2)
	case bt.Type == 'r':
		io("range", 3, 3)
		analyze = n.builtinProc("range_typanalyze", 1)
	case bt.Type == 'm':
		io("multirange", 3, 3)
		analyze = n.builtinProc("multirange_typanalyze", 1)
	case bt.Type == 'd':
		in, recv = n.builtinProc("domain_in", 3), n.builtinProc("domain_recv", 3)
		if base := n.c.typeByOID[bt.BaseType]; base != nil {
			_, out, _, send, analyze, _ = n.typeRoutines(base)
		}
	}
	return
}

// typeAttributeValues are the values of a pg_attribute row of a type's
// storage, for a column the catalog does not keep: an index's, a
// sequence's.
func (n *namer) typeAttributeValues(name string, typ uint32, typmod int32, collation uint32, attnum int, notNull bool) map[string]string {
	bt := n.c.typeByOID[typ]
	var length int16
	var byVal bool
	var align, storage byte
	if bt != nil {
		length, byVal, align, storage = bt.Len, bt.ByVal, bt.Align, bt.Storage
	}
	v := map[string]string{
		"attname":  name,
		"atttypid": n.typeRef(typ), "atttypmod": intText(typmod), "attnotnull": boolText(notNull),
		"atthasdef": "false", "attidentity": "", "attgenerated": "", "attislocal": "true",
		"attinhcount": "0", "attcollation": n.collationRef(collation), "attndims": "0",
		"attnum": intText(attnum), "attlen": intText(length), "attbyval": boolText(byVal),
		"attalign": charText(align), "attstorage": charText(storage), "attfdwoptions": "∅", "attacl": "∅",
	}
	if n.c.Version() >= 14 {
		v["attcompression"] = ""
	}
	return v
}

// indexAttributeValues are an index column's pg_attribute row's values: a
// table column's, as an index copies them, or an expression's.
//
// pg: src/backend/catalog/index.c — ConstructTupleDescriptor
func (n *namer) indexAttributeValues(idx *Index, i int) map[string]string {
	rel := n.c.relationByOID[idx.RelOID]
	// An INCLUDE column has no collation.
	nkey := idx.NKeyColumns
	if nkey == 0 {
		nkey = len(idx.Columns)
	}
	included := i >= nkey
	var collation uint32
	if i < len(idx.UserCollationOIDs) && !included {
		collation = idx.UserCollationOIDs[i]
	}
	// A built-in collation a key names is kept by its name.
	if collation == 0 && !included && i < len(idx.Collations) && len(idx.Collations[i]) > 0 {
		switch name := idx.Collations[i][len(idx.Collations[i])-1]; name {
		case "default":
			collation = DEFAULT_COLLATION_OID
		case "C":
			collation = C_COLLATION_OID
		case "POSIX":
			collation = 951
		}
	}
	if a := idx.Columns[i]; a > 0 && rel != nil {
		for _, col := range rel.Columns {
			if col.AttNum != a {
				continue
			}
			if collation == 0 && !included {
				collation = col.Collation
			}
			v := n.typeAttributeValues(idx.ColumnNames[i], col.TypeOID, col.TypeMod, collation, i+1, false)
			v["attlen"], v["attbyval"], v["attalign"], v["attstorage"] = intText(col.Len), boolText(col.ByVal), charText(col.Align), charText(col.Storage)
			v["attndims"] = intText(col.Ndims)
			return v
		}
		return nil
	}
	k := 0
	for _, a := range idx.Columns[:i] {
		if a == 0 {
			k++
		}
	}
	if k >= len(idx.AnalyzedExprs) || idx.AnalyzedExprs[k] == nil {
		return nil
	}
	e := idx.AnalyzedExprs[k]
	if collation == 0 && !included {
		collation = e.exprCollation()
	}
	return n.typeAttributeValues(idx.ColumnNames[i], e.exprType(), e.exprTypMod(), collation, i+1, false)
}

// sequenceAttributeValues are a sequence column's pg_attribute row's values.
//
// pg: src/backend/commands/sequence.c — DefineSequence
func (n *namer) sequenceAttributeValues(i int) map[string]string {
	name := [...]string{"last_value", "log_cnt", "is_called"}[i]
	if i == 2 {
		return n.typeAttributeValues(name, BOOLOID, -1, 0, 3, true)
	}
	return n.typeAttributeValues(name, INT8OID, -1, 0, i+1, true)
}

// typeValues are a type's pg_type row's values.
//
// pg: src/backend/catalog/pg_type.c — TypeCreate
func (n *namer) typeValues(bt *BuiltinType) map[string]string {
	in, out, recv, send, analyze, subscript := n.typeRoutines(bt)
	v := map[string]string{
		"typname":        bt.TypeName,
		"typnamespace":   n.schemaRef(n.c.schemas[bt.Namespace]),
		"typtype":        charText(bt.Type),
		"typcategory":    charText(bt.Category),
		"typlen":         intText(bt.Len),
		"typbyval":       boolText(bt.ByVal),
		"typalign":       charText(bt.Align),
		"typstorage":     charText(bt.Storage),
		"typdelim":       charText(bt.Delim),
		"typelem":        n.typeRef(bt.Elem),
		"typarray":       n.typeRef(bt.Array),
		"typrelid":       n.relRef(bt.RelID),
		"typinput":       n.procRef(in),
		"typoutput":      n.procRef(out),
		"typreceive":     n.procRef(recv),
		"typsend":        n.procRef(send),
		"typmodin":       n.procRef(bt.ModIn),
		"typmodout":      n.procRef(bt.ModOut),
		"typanalyze":     n.procRef(analyze),
		"typbasetype":    n.typeRef(bt.BaseType),
		"typtypmod":      intText(bt.TypeMod),
		"typndims":       intText(bt.NDims),
		"typnotnull":     boolText(bt.NotNull),
		"typcollation":   n.collationRef(bt.Collation),
		"typisdefined":   boolText(bt.IsDefined),
		"typispreferred": boolText(bt.IsPreferred),
		"typdefault":     n.typeDefault(bt),
		"typowner":       ownerRef(n.typeOwner(bt)),
		"typacl":         n.aclText('T', bt.OID, "", n.typeOwner(bt)),
	}
	if n.c.Version() >= 14 {
		v["typsubscript"] = n.procRef(subscript)
	}
	return v
}

// procValues are a routine's pg_proc row's values.
//
// pg: src/backend/catalog/pg_proc.c — ProcedureCreate
func (n *namer) procValues(up *UserProc) map[string]string {
	kind := up.Kind
	if kind == 0 {
		kind = 'f'
	}
	if up.IsWindow {
		kind = 'w'
	}
	args := make([]string, len(up.ArgTypes))
	for i, t := range up.ArgTypes {
		args[i] = n.typeRef(t)
	}
	var all []string
	if len(up.ArgModes) > 0 {
		for _, t := range up.AllArgTypes {
			all = append(all, n.typeRef(t))
		}
	}
	modes := "∅"
	if len(up.ArgModes) > 0 {
		ms := make([]string, len(up.ArgModes))
		for i, m := range up.ArgModes {
			ms[i] = string(m)
		}
		modes = "{" + strings.Join(ms, ",") + "}"
	}
	names := "∅"
	for _, a := range up.ArgNames {
		if a != "" {
			names = textArray(up.ArgNames)
			break
		}
	}
	lang := "-"
	var langOID uint32
	if l := n.c.languages[up.Language]; l != nil {
		lang, langOID = refTo("language "+quoteIdentifier(l.Name), 'l', l.OID), l.OID
	}
	// A routine's estimated cost is 1 in C or internal, 100 otherwise; a
	// set-returning one's rows 1000, others' 0.
	//
	// pg: src/backend/commands/functioncmds.c — compute_function_attributes, interpret_function_parameter_list
	cost := float4Text(up.Cost)
	if cost == "" {
		cost = "100"
		if langOID == cLanguageOID || langOID == internalLanguageOID {
			cost = "1"
		}
	}
	rows := "0"
	if up.RetSet {
		rows = float4Text(up.Rows)
		if rows == "" {
			rows = "1000"
		}
	}
	src, bin := procSource(up)
	variadic := "-"
	for i, m := range up.ArgModes {
		if m == 'v' && i < len(up.AllArgTypes) {
			if bt := n.c.typeByOID[up.AllArgTypes[i]]; bt != nil && bt.Elem != 0 {
				variadic = n.typeRef(bt.Elem)
			} else {
				variadic = n.typeRef(up.AllArgTypes[i])
			}
		}
	}
	return map[string]string{
		"proname":             up.Name,
		"pronamespace":        n.schemaRef(up.Schema),
		"prokind":             charText(kind),
		"provolatile":         charText(up.Volatile),
		"proisstrict":         boolText(up.IsStrict),
		"proretset":           boolText(up.RetSet),
		"prorettype":          n.typeRef(up.RetType),
		"proargtypes":         oidList(args),
		"proallargtypes":      "[" + strings.Join(all, ", ") + "]",
		"proargmodes":         modes,
		"proargnames":         names,
		"prosecdef":           boolText(up.SecDef),
		"proparallel":         charText(up.Parallel),
		"proleakproof":        boolText(up.LeakProof),
		"prolang":             lang,
		"pronargs":            intText(len(up.ArgTypes)),
		"pronargdefaults":     intText(up.NArgDefaults),
		"proconfig":           textArray(n.procConfig(up.SetConfig)),
		"provariadic":         variadic,
		"procost":             cost,
		"prorows":             rows,
		"prosupport":          n.procRef(up.SupportOID),
		"proowner":            ownerRef(up.OwnerName),
		"proacl":              n.aclText('f', up.OID, "", up.OwnerName),
		"prosrc":              src,
		"probin":              bin,
		"proargdefaults_text": n.functionArgumentsText(up),
	}
}

// constraintValues are a table constraint's pg_constraint row's values.
//
// pg: src/backend/catalog/pg_constraint.c — CreateConstraintEntry
func (n *namer) constraintValues(con *Constraint) map[string]string {
	fk := con.Type == ConstraintFK
	upd, del, match := " ", " ", " "
	if fk {
		upd, del, match = charText(con.FKUpdAction), charText(con.FKDelAction), charText(con.FKMatchType)
	}
	rel := n.c.relationByOID[con.RelOID]
	conbin := "∅"
	if con.Type == ConstraintCheck && rel != nil {
		conbin = "CHECK (" + con.CheckExpr + ")"
		if con.CheckAnalyzed != nil {
			conbin = "CHECK (" + n.c.DeparseExpr(con.CheckAnalyzed, []*RangeTableEntry{n.c.buildRelationRTE(rel)}, false) + ")"
		}
		if con.ConNoInherit {
			conbin += " NO INHERIT"
		}
		// pg: src/backend/utils/adt/ruleutils.c — pg_get_constraintdef_worker
		switch {
		case con.NotEnforced:
			conbin += " NOT ENFORCED"
		case !con.Validated:
			conbin += " NOT VALID"
		}
	}
	// A key or an exclusion is no one's to inherit but a partition's clone
	// of one; a foreign key the same, and a partitioned table's too; a
	// constraint trigger's no one's.
	//
	// pg: src/backend/catalog/index.c — index_constraint_create; src/backend/commands/tablecmds.c — addFkConstraint; src/backend/commands/trigger.c — CreateTriggerFiringOn
	noInherit := con.ConNoInherit
	switch con.Type {
	case ConstraintPK, ConstraintUnique, ConstraintExclude:
		noInherit = con.ConParentID == 0
	case ConstraintFK:
		noInherit = con.ConParentID == 0 && rel != nil && rel.RelKind != 'p'
	case ConstraintTrigger:
		noInherit = true
	}
	index := con.IndexOID
	if fk && index == 0 {
		for _, d := range n.c.deps {
			if d.ObjType == 'c' && d.ObjOID == con.OID && (d.RefType == 'i' || d.RefType == 'r') && n.c.indexes[d.RefOID] != nil {
				index = d.RefOID
				break
			}
		}
	}
	confkey := "∅"
	if fk {
		confkey = intArray(con.FColumns)
	}
	conkey := intArray(con.Columns)
	var ns *Schema
	if rel != nil {
		ns = rel.Schema
	}
	v := map[string]string{
		"conname":       con.Name,
		"connamespace":  n.schemaRef(ns),
		"contype":       charText(byte(con.Type)),
		"condeferrable": boolText(con.Deferrable),
		"condeferred":   boolText(con.Deferred),
		"convalidated":  boolText(con.Validated),
		"conrelid":      n.relRef(con.RelOID),
		"contypid":      "-",
		"conindid":      n.relRef(index),
		"conparentid":   n.conRef(con.ConParentID),
		"confrelid":     n.relRef(con.FRelOID),
		"confupdtype":   upd,
		"confdeltype":   del,
		"confmatchtype": match,
		"conislocal":    boolText(con.ConIsLocal),
		"coninhcount":   intText(con.ConInhCount),
		"connoinherit":  boolText(noInherit),
		"conkey":        conkey,
		"confkey":       confkey,
		"conbin_text":   conbin,
	}
	if n.c.Version() >= 15 {
		v["confdelsetcols"] = "∅"
		if fk && len(con.FKDelSetCols) > 0 {
			v["confdelsetcols"] = intArray(con.FKDelSetCols)
		}
	}
	if n.c.Version() >= 18 {
		v["conenforced"], v["conperiod"] = boolText(!con.NotEnforced), boolText(con.Period)
	}
	return v
}

// domainConstraintValues are a domain constraint's pg_constraint row's
// values.
func (n *namer) domainConstraintValues(dc *DomainConstraint, domain uint32) map[string]string {
	typ := byte(ConstraintCheck)
	conbin := "∅"
	switch {
	case dc.CheckAnalyzed != nil:
		conbin = "CHECK (" + n.c.DeparseExpr(dc.CheckAnalyzed, nil, false) + ")"
	case dc.CheckExpr != "":
		conbin = "CHECK (" + dc.CheckExpr + ")"
	default:
		typ = byte(ConstraintNotNull)
	}
	if typ == byte(ConstraintCheck) && !dc.ConValidated {
		conbin += " NOT VALID"
	}
	var ns *Schema
	if bt := n.c.typeByOID[domain]; bt != nil {
		ns = n.c.schemas[bt.Namespace]
	}
	v := map[string]string{
		"conname": dc.Name, "connamespace": n.schemaRef(ns),
		"contype": charText(typ), "condeferrable": "false", "condeferred": "false",
		"convalidated": boolText(dc.ConValidated), "conrelid": "-", "contypid": n.typeRef(domain),
		"conindid": "-", "conparentid": "-", "confrelid": "-", "confupdtype": " ", "confdeltype": " ",
		"confmatchtype": " ", "conislocal": "true", "coninhcount": "0", "connoinherit": "false",
		"conkey": "∅", "confkey": "∅", "conbin_text": conbin,
	}
	if n.c.Version() >= 15 {
		v["confdelsetcols"] = "∅"
	}
	if n.c.Version() >= 18 {
		v["conenforced"], v["conperiod"] = "true", "false"
	}
	return v
}

func (n *namer) conRefName(oid uint32) string {
	if oid == 0 {
		return "-"
	}
	if s := n.con(oid); s != "" {
		return s
	}
	return "#" + strconv.FormatUint(uint64(oid), 10)
}

// indexValues are an index's pg_index row's values.
//
// pg: src/backend/catalog/index.c — UpdateIndexRelation
func (n *namer) indexValues(idx *Index) map[string]string {
	nkey := idx.NKeyColumns
	if nkey == 0 {
		nkey = len(idx.Columns)
	}
	con := n.c.constraints[idx.ConstraintOID]
	option := make([]int16, nkey)
	copy(option, idx.IndOption)
	v := map[string]string{
		"indrelid":       n.relRef(idx.RelOID),
		"indnatts":       intText(len(idx.Columns)),
		"indnkeyatts":    intText(nkey),
		"indisunique":    boolText(idx.IsUnique),
		"indisprimary":   boolText(idx.IsPrimary),
		"indisexclusion": boolText(con != nil && (con.Type == ConstraintExclude || con.Period && (con.Type == ConstraintPK || con.Type == ConstraintUnique))),
		"indisclustered": boolText(idx.IsClustered),
		"indisreplident": boolText(idx.IsReplicaIdent),
		"indkey":         intVector(idx.Columns),
		"indoption":      intVector(option),
		"indimmediate":   boolText(con == nil || !con.Deferrable),
		"indisvalid":     boolText(!idx.Invalid),
		"indexdef_text":  n.indexDefText(idx),
	}
	if n.c.Version() >= 15 {
		v["indnullsnotdistinct"] = boolText(idx.NullsNotDistinct)
	}
	return v
}

// sequenceValues are a sequence's pg_sequence row's values.
func (n *namer) sequenceValues(seq *Sequence) map[string]string {
	return map[string]string{
		"seqtypid": n.typeRef(seq.TypeOID), "seqstart": intText(seq.Start), "seqincrement": intText(seq.Increment),
		"seqmax": intText(seq.MaxValue), "seqmin": intText(seq.MinValue), "seqcache": intText(seq.CacheValue),
		"seqcycle": boolText(seq.Cycle),
	}
}

// triggerValues are a trigger's pg_trigger row's values.
//
// pg: src/backend/commands/trigger.c — CreateTriggerFiringOn
func (n *namer) triggerValues(trg *Trigger) map[string]string {
	enabled := trg.Enabled
	if enabled == 0 {
		enabled = 'O'
	}
	// Before 15 a trigger cloned to a partition is internal.
	internal := trg.ParentTriggerOID != 0 && n.c.Version() < 15
	var args strings.Builder
	for _, a := range trg.Args {
		args.WriteString(a)
		args.WriteByte(0)
	}
	transition := func(name string) string {
		if name == "" {
			return "∅"
		}
		return name
	}
	conRel, con := "-", "-"
	if trg.IsConstraint {
		conRel = n.relRef(trg.ConstraintRelOID)
		con = refTo("table constraint "+quoteIdentifier(trg.Name)+" on "+n.rel(trg.RelOID), 'g', trg.OID)
	}
	v := map[string]string{
		"tgname":         trg.Name,
		"tgrelid":        n.relRef(trg.RelOID),
		"tgfoid":         n.procRef(trg.FuncOID),
		"tgtype":         intText(triggerType(trg)),
		"tgenabled":      charText(enabled),
		"tgisinternal":   boolText(internal),
		"tgconstrrelid":  conRel,
		"tgconstrindid":  "-",
		"tgconstraint":   con,
		"tgdeferrable":   boolText(trg.Deferrable),
		"tginitdeferred": boolText(trg.Initdeferred),
		"tgnargs":        intText(len(trg.Args)),
		"tgattr":         intVector(trg.Columns),
		"tgargs":         `\x` + hex.EncodeToString([]byte(args.String())),
		"tgoldtable":     transition(trg.OldTransitionName),
		"tgnewtable":     transition(trg.NewTransitionName),
	}
	if n.c.Version() >= 13 {
		v["tgparentid"] = n.triggerRef(trg.ParentTriggerOID)
	}
	return v
}

func (n *namer) triggerRefName(oid uint32) string {
	if oid == 0 {
		return "-"
	}
	if s := n.object('g', oid, 0, true); s != "" {
		return s
	}
	return "#" + strconv.FormatUint(uint64(oid), 10)
}

// deferrableTriggerValues are the pg_trigger row's values of the internal
// trigger that checks a deferrable constraint.
func (n *namer) deferrableTriggerValues(con *Constraint) map[string]string {
	enabled := con.TriggerEnabled
	if enabled == 0 {
		enabled = 'O'
	}
	v := map[string]string{
		"tgname":  "Unique_ConstraintTrigger_#",
		"tgrelid": n.relRef(con.RelOID), "tgfoid": "function pg_catalog.unique_key_recheck()", "tgtype": "21",
		"tgenabled": charText(enabled), "tgisinternal": "true", "tgconstrrelid": "-", "tgconstrindid": n.relRef(con.IndexOID),
		"tgconstraint": n.conRef(con.OID), "tgdeferrable": "true", "tginitdeferred": boolText(con.Deferred),
		"tgnargs": "0", "tgattr": "", "tgargs": `\x`, "tgoldtable": "∅", "tgnewtable": "∅",
	}
	if n.c.Version() >= 13 {
		v["tgparentid"] = "-"
	}
	return v
}

// ruleValues are a rule's pg_rewrite row's values.
func (n *namer) ruleValues(name, def string, rel uint32, event byte, instead bool, mode byte) map[string]string {
	if mode == 0 {
		mode = 'O'
	}
	return map[string]string{"rulename": name, "ruledef_text": def, "ev_class": n.relRef(rel), "ev_type": charText(event), "ev_enabled": charText(mode), "is_instead": boolText(instead)}
}

// policyValues are a policy's pg_policy row's values.
func (n *namer) policyValues(pol *Policy) map[string]string {
	cmd := "*"
	switch strings.ToUpper(pol.CmdType) {
	case "SELECT":
		cmd = "r"
	case "INSERT":
		cmd = "a"
	case "UPDATE":
		cmd = "w"
	case "DELETE":
		cmd = "d"
	}
	text := func(e AnalyzedExpr, raw string) string {
		rel := n.c.relationByOID[pol.RelOID]
		switch {
		case e != nil && rel != nil:
			return n.c.DeparseExpr(e, []*RangeTableEntry{n.c.buildRelationRTE(rel)}, false)
		case raw != "":
			return raw
		}
		return "∅"
	}
	return map[string]string{"polname": pol.Name, "polrelid": n.relRef(pol.RelOID), "polcmd": cmd, "polpermissive": boolText(pol.Permissive),
		"polqual_text": text(pol.UsingAnalyzed, pol.UsingExpr), "polwithcheck_text": text(pol.CheckAnalyzed, pol.CheckExpr),
		"polroles": policyRoles(pol.Roles)}
}

// languageValues are a language's pg_language row's values.
func (n *namer) languageValues(l *procLanguage) map[string]string {
	return map[string]string{
		"lanname": l.Name, "lanispl": boolText(!l.pinned()), "lanowner": ownerRef(l.OwnerName), "lanpltrusted": boolText(l.Trusted),
		"lanplcallfoid": n.procRef(l.Handler), "laninline": n.procRef(l.Inline), "lanvalidator": n.procRef(l.Validator),
	}
}

// extensionValues are an extension's pg_extension row's values.
func (n *namer) extensionValues(ext *Extension) map[string]string {
	ns := n.schemaRef(n.c.schemas[ext.SchemaOID])
	return map[string]string{"extname": ext.Name, "extnamespace": ns, "extowner": ownerRef(ext.OwnerName), "extrelocatable": boolText(ext.Relocatable), "extversion": ext.Version}
}

// procConfig is a routine's SET clauses as pg_proc.proconfig holds them:
// name=value, a list's items joined by ", ", a quoted item unquoted.
//
// pg: src/backend/utils/misc/guc.c — flatten_set_variable_args
func (n *namer) procConfig(sets []string) []string {
	var out []string
	for _, set := range sets {
		rest := strings.TrimPrefix(set, "SET ")
		name, value, ok := strings.Cut(rest, " = ")
		if !ok {
			name, value, ok = strings.Cut(rest, " TO ")
		}
		if !ok {
			out = append(out, set)
			continue
		}
		if strings.HasPrefix(name, `"`) && strings.HasSuffix(name, `"`) && len(name) > 1 {
			name = strings.ReplaceAll(name[1:len(name)-1], `""`, `"`)
		}
		// A setting that quotes its list elements writes each string as an
		// identifier.
		g := n.c.release.gucSettings().lookup(name)
		var items []string
		for _, item := range splitOutsideQuotes(value) {
			if len(item) > 1 && item[0] == '\'' && item[len(item)-1] == '\'' {
				item = strings.ReplaceAll(item[1:len(item)-1], "''", "'")
				if g != nil && g.quote {
					item = quoteGUCIdentifier(item)
				}
			}
			items = append(items, item)
		}
		out = append(out, name+"="+strings.Join(items, ", "))
	}
	return out
}

// defaultText is a column's pg_attrdef.adbin as pg_get_expr writes it.
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_expr
func (n *namer) defaultText(rel *Relation, col *Column) string {
	if col.DefaultAnalyzed != nil {
		return n.c.DeparseExpr(col.DefaultAnalyzed, []*RangeTableEntry{n.c.buildRelationRTE(rel)}, false)
	}
	if col.Generated != 0 && col.GenerationExpr != "" {
		return col.GenerationExpr
	}
	return col.Default
}

// splitOutsideQuotes splits a SET clause's value at each ", " outside a
// quoted literal.
func splitOutsideQuotes(v string) []string {
	var out []string
	start, quoted := 0, false
	for i := 0; i < len(v); i++ {
		switch {
		case v[i] == '\'':
			quoted = !quoted
		case !quoted && strings.HasPrefix(v[i:], ", "):
			out = append(out, v[start:i])
			start = i + 2
			i++
		}
	}
	return append(out, v[start:])
}

// float4Text is an estimate as a float4 column holds it, "" for none.
//
// pg: src/backend/utils/adt/float.c — float4out
func float4Text(v string) string {
	if v == "" {
		return ""
	}
	f, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return v
	}
	return strconv.FormatFloat(f, 'g', -1, 32)
}

// commentObject is pg_identify_object's type and identity for the object a
// comment the catalog keeps is on, by the catalog's comment codes; "" for a
// kind the readout does not name yet (event triggers, collations, operators
// and their classes and families).
func (n *namer) commentObject(k commentKey) string {
	switch k.ObjType {
	case 'r':
		return n.object('r', k.ObjOID, int32(k.SubID), false)
	case 'i', 's', 't', 'n', 'p', 'g', 'R', 'l':
		return n.object(k.ObjType, k.ObjOID, 0, false)
	case 'f':
		return n.procRefName(k.ObjOID)
	case 'c', 'd':
		return n.con(k.ObjOID)
	}
	return ""
}

// ownerRef names an owner column's value: the role, the bootstrap superuser
// for one the catalog leaves unnamed.
func ownerRef(owner string) string {
	if owner == "" {
		owner = "postgres"
	}
	return "role " + quoteIdentifier(owner)
}

// aclKind is what acldefault and ALL grant an object of a kind.
type aclKind struct {
	world, owner string // the default privileges of PUBLIC and of the owner
	all          string // what ALL grants
}

// aclKindOf is the aclKind of a grant code; ok is false for a code whose
// ACL the readout does not write.
//
// pg: src/backend/utils/adt/acl.c — acldefault
func (n *namer) aclKindOf(code byte) (aclKind, bool) {
	table := "arwdDxt"
	if n.c.Version() >= 17 {
		table += "m"
	}
	switch code {
	case 'r':
		return aclKind{owner: table, all: table}, true
	case 's':
		return aclKind{owner: "rwU", all: "rwU"}, true
	case 'f':
		return aclKind{world: "X", owner: "X", all: "X"}, true
	case 'T':
		return aclKind{world: "U", owner: "U", all: "U"}, true
	case 'n':
		return aclKind{owner: "UC", all: "UC"}, true
	}
	return aclKind{}, false
}

// privilegeLetters are the letters aclitemout writes for a privilege.
var privilegeLetters = map[string]string{
	"SELECT": "r", "INSERT": "a", "UPDATE": "w", "DELETE": "d", "TRUNCATE": "D", "REFERENCES": "x",
	"TRIGGER": "t", "MAINTAIN": "m", "EXECUTE": "X", "USAGE": "U", "CREATE": "C",
}

// aclRightsOrder is the order aclitemout writes privileges in.
//
// pg: src/include/utils/acl.h — ACL_ALL_RIGHTS_STR
const aclRightsOrder = "arwdDxtXUCTcsAm"

type aclEntry struct {
	grantee, grantor string
	rights, options  map[byte]bool
}

// aclText is an object's ACL, or a column's, as aclitemout writes it: none
// while no grant was made; else the default privileges (none of a
// column's), then each grantee's, in the order the grants came, a grant to
// a grantee from a grantor that already has an entry added to it.
//
// pg: src/backend/utils/adt/acl.c — aclupdate, aclitemout
func (n *namer) aclText(code byte, oid uint32, column string, owner string) string {
	kind, ok := n.aclKindOf(code)
	if !ok {
		return "∅"
	}
	if owner == "" {
		owner = "postgres"
	}
	var entries []*aclEntry
	entry := func(grantee, grantor string) *aclEntry {
		for _, e := range entries {
			if e.grantee == grantee && e.grantor == grantor {
				return e
			}
		}
		e := &aclEntry{grantee: grantee, grantor: grantor, rights: map[byte]bool{}, options: map[byte]bool{}}
		entries = append(entries, e)
		return e
	}
	granted := false
	for _, g := range n.c.grants {
		if g.ObjType != code || g.ObjOID != oid {
			continue
		}
		if column == "" && len(g.Columns) > 0 || column != "" && !slices.Contains(g.Columns, column) {
			continue
		}
		if !granted && column == "" {
			if kind.world != "" {
				e := entry("", owner)
				for i := range len(kind.world) {
					e.rights[kind.world[i]] = true
				}
			}
			e := entry(owner, owner)
			for i := range len(kind.owner) {
				e.rights[kind.owner[i]] = true
			}
		}
		granted = true
		letters := privilegeLetters[strings.ToUpper(g.Privilege)]
		if strings.EqualFold(g.Privilege, "ALL") || strings.EqualFold(g.Privilege, "ALL PRIVILEGES") {
			letters = kind.all
			// ALL on columns grants a column's privileges alone.
			//
			// pg: src/include/utils/acl.h — ACL_ALL_RIGHTS_COLUMN
			if column != "" {
				letters = "arwx"
			}
		}
		grantor := g.Grantor
		if grantor == "" {
			grantor = owner
		}
		e := entry(g.Grantee, grantor)
		for i := range len(letters) {
			e.rights[letters[i]] = true
			if g.WithGrant {
				e.options[letters[i]] = true
			}
		}
	}
	if !granted {
		return "∅"
	}
	var items []string
	for _, e := range entries {
		var b strings.Builder
		if e.grantee != "" {
			b.WriteString(quoteIdentifier(e.grantee))
		}
		b.WriteByte('=')
		for i := range len(aclRightsOrder) {
			r := aclRightsOrder[i]
			if e.rights[r] {
				b.WriteByte(r)
				if e.options[r] {
					b.WriteByte('*')
				}
			}
		}
		b.WriteByte('/')
		b.WriteString(quoteIdentifier(e.grantor))
		items = append(items, b.String())
	}
	return "{" + strings.Join(items, ",") + "}"
}

// aclRoles are the roles an ACL names other than its owner and PUBLIC, each
// of which PostgreSQL records a shared dependency on.
//
// pg: src/backend/catalog/pg_shdepend.c — updateAclDependencies
func (n *namer) aclRoles(code byte, oid uint32, column string, owner string) []string {
	if owner == "" {
		owner = "postgres"
	}
	seen := map[string]bool{}
	var out []string
	for _, g := range n.c.grants {
		if g.ObjType != code || g.ObjOID != oid || column == "" && len(g.Columns) > 0 || column != "" && !slices.Contains(g.Columns, column) {
			continue
		}
		for _, r := range []string{g.Grantee, g.Grantor} {
			if r != "" && r != owner && r != "postgres" && !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	return out
}

// typeOwner is a type's owner: its own, or its relation's for a row type,
// or its element's for an array.
func (n *namer) typeOwner(bt *BuiltinType) string {
	if owner := n.c.objectOwnerName('T', bt.OID); owner != "" {
		return owner
	}
	if bt.Elem != 0 && bt.Category == 'A' {
		if elem := n.c.typeByOID[bt.Elem]; elem != nil && elem.OID != bt.OID {
			return n.typeOwner(elem)
		}
	}
	return ""
}

// policyRoles is pg_policy.polroles: its roles, "-" for PUBLIC.
func policyRoles(roles []string) string {
	if len(roles) == 0 {
		return "[-]"
	}
	out := make([]string, len(roles))
	for i, r := range roles {
		if r == "" || strings.EqualFold(r, "public") {
			out[i] = "-"
			continue
		}
		out[i] = "role " + quoteIdentifier(r)
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// rangeCollation is a range type's rngcollation: the collation it names,
// else its subtype's, none for a subtype without one.
//
// pg: src/backend/commands/typecmds.c — DefineRange
func (n *namer) rangeCollation(rt *RangeType) string {
	if rt.UserCollationOID != 0 {
		return n.collationRef(rt.UserCollationOID)
	}
	switch rt.CollationName {
	case "default":
		return n.collationRef(DEFAULT_COLLATION_OID)
	case "C":
		return n.collationRef(C_COLLATION_OID)
	case "POSIX":
		return n.collationRef(951)
	}
	if bt := n.c.typeByOID[rt.SubTypeOID]; bt != nil {
		return n.collationRef(bt.Collation)
	}
	return "-"
}

// partitionValues are a partitioned table's pg_partitioned_table row's
// values: its strategy, its keys' columns (0 for an expression), each key's
// collation, and its default partition.
//
// pg: src/backend/catalog/heap.c — StorePartitionKey
func (n *namer) partitionValues(rel *Relation) map[string]string {
	pi := rel.PartitionInfo
	var colls []string
	k := 0
	for i, a := range pi.KeyAttNums {
		var coll uint32
		if i < len(pi.keyCollations) {
			coll = pi.keyCollations[i]
		}
		if coll == 0 {
			if a > 0 {
				for _, col := range rel.Columns {
					if col.AttNum == a {
						coll = col.Collation
					}
				}
			} else {
				if k < len(pi.keyExprTypes) {
					if bt := n.c.typeByOID[pi.keyExprTypes[k]]; bt != nil {
						coll = bt.Collation
					}
				}
				k++
			}
		} else if a == 0 {
			k++
		}
		colls = append(colls, n.collationRef(coll))
	}
	def := "-"
	for _, p := range n.c.relationByOID {
		if p.PartitionOf == rel.OID && p.PartitionBound != nil && p.PartitionBound.IsDefault {
			def = n.relRef(p.OID)
		}
	}
	return map[string]string{
		"partstrat": charText(pi.Strategy), "partnatts": intText(len(pi.KeyAttNums)),
		"partattrs": intVector(pi.KeyAttNums), "partcollation": oidList(colls), "partdefid": def,
	}
}

// funcCallLike matches an index expression pg_get_indexdef writes without
// parentheses: a plain function call.
var funcCallLike = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.$"]*\(.*\)$`)

// indexDefText is an index as pg_get_indexdef writes it, built from the
// catalog's own expression deparse.
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_indexdef_worker
func (n *namer) indexDefText(idx *Index) string {
	rel := n.c.relationByOID[idx.RelOID]
	if rel == nil {
		return "∅"
	}
	rte := []*RangeTableEntry{n.c.buildRelationRTE(rel)}
	nkey := idx.NKeyColumns
	if nkey == 0 {
		nkey = len(idx.Columns)
	}
	am := idx.AccessMethod
	if am == "" {
		am = "btree"
	}
	col := func(i int, k *int) string {
		if a := idx.Columns[i]; a > 0 {
			for _, c := range rel.Columns {
				if c.AttNum == a {
					return quoteIdentifier(c.Name)
				}
			}
			return "?"
		}
		e := ""
		if *k < len(idx.AnalyzedExprs) && idx.AnalyzedExprs[*k] != nil {
			e = n.c.DeparseExpr(idx.AnalyzedExprs[*k], rte, false)
		} else if *k < len(idx.Exprs) {
			e = idx.Exprs[*k]
		}
		*k++
		if funcCallLike.MatchString(e) {
			return e
		}
		return "(" + e + ")"
	}
	k := 0
	var keys, include []string
	for i := range idx.Columns {
		item := col(i, &k)
		if i >= nkey {
			include = append(include, item)
			continue
		}
		// A collation of pg_catalog's is visible, so written unqualified.
		//
		// pg: src/backend/utils/adt/ruleutils.c — generate_collation_name
		if i < len(idx.Collations) && len(idx.Collations[i]) > 0 {
			parts := idx.Collations[i]
			if len(parts) == 2 && parts[0] == "pg_catalog" {
				parts = parts[1:]
			}
			item += " COLLATE " + strings.Join(quoteAll(parts), ".")
		}
		// An operator class is written unless it is the default, and
		// always when it has options.
		//
		// pg: src/backend/utils/adt/ruleutils.c — pg_get_indexdef_worker (get_opclass_name, has_options)
		options := i < len(idx.OpClassOptions) && idx.OpClassOptions[i] != ""
		switch {
		case i < len(idx.OpClasses) && idx.OpClasses[i] != "" && (options || !n.defaultOpClass(idx, i)):
			item += " " + idx.OpClasses[i]
		case options:
			if ref, m := n.indexKeyRef(idx, i); m != nil && ref.typeOID != 0 {
				item += " " + n.c.builtinDefaultOpClassName(m, ref.typeOID)
			}
		}
		if options {
			item += " (" + idx.OpClassOptions[i] + ")"
		}
		if i < len(idx.IndOption) {
			desc, nullsFirst := idx.IndOption[i]&1 != 0, idx.IndOption[i]&2 != 0
			switch {
			case desc && !nullsFirst:
				item += " DESC NULLS LAST"
			case desc:
				item += " DESC"
			case nullsFirst:
				item += " NULLS FIRST"
			}
		}
		keys = append(keys, item)
	}
	uniq := ""
	if idx.IsUnique {
		uniq = "UNIQUE "
	}
	// pg_get_indexdef writes every partitioned index as ON ONLY, whatever
	// partitions it has.
	//
	// pg: src/backend/utils/adt/ruleutils.c — pg_get_indexdef (inherits = false), pg_get_indexdef_worker
	only := ""
	if rel.RelKind == 'p' {
		only = "ONLY "
	}
	s := "CREATE " + uniq + "INDEX " + quoteIdentifier(idx.Name) + " ON " + only + n.rel(rel.OID) + " USING " + am + " (" + strings.Join(keys, ", ") + ")"
	if len(include) > 0 {
		s += " INCLUDE (" + strings.Join(include, ", ") + ")"
	}
	if idx.NullsNotDistinct {
		s += " NULLS NOT DISTINCT"
	}
	if len(idx.Options) > 0 {
		s += " WITH (" + formatRelOptions(idx.Options) + ")"
	}
	if idx.AnalyzedWhere != nil {
		s += " WHERE " + n.c.DeparseExpr(idx.AnalyzedWhere, rte, false)
	} else if idx.WhereClause != "" {
		s += " WHERE (" + idx.WhereClause + ")"
	}
	return s
}

func quoteAll(names []string) []string {
	out := make([]string, len(names))
	for i, s := range names {
		out[i] = quoteIdentifier(s)
	}
	return out
}

// viewRuleText is a view's "_RETURN" rule as pg_get_ruledef writes it.
//
// pg: src/backend/utils/adt/ruleutils.c — make_ruledef
func (n *namer) viewRuleText(rel *Relation) string {
	def, err := n.c.deparseRelationQuery(rel, false)
	if err != nil || rel.AnalyzedQuery == nil {
		return "∅"
	}
	return "CREATE RULE \"_RETURN\" AS\n    ON SELECT TO " + n.rel(rel.OID) + " DO INSTEAD " + def
}

// boundText is a partition's bound as pg_get_expr writes relpartbound: a
// key's datum quoted unless the key's type is a number or a boolean.
//
// pg: src/backend/utils/adt/ruleutils.c — get_rule_expr (PartitionBoundSpec)
func (n *namer) boundText(rel *Relation) string {
	b := rel.PartitionBound
	if b == nil {
		return "∅"
	}
	if b.IsDefault {
		return "DEFAULT"
	}
	parent := n.c.relationByOID[rel.PartitionOf]
	keyType := func(i int) *BuiltinType {
		if parent == nil || parent.PartitionInfo == nil || i >= len(parent.PartitionInfo.KeyAttNums) {
			return nil
		}
		pi := parent.PartitionInfo
		if a := pi.KeyAttNums[i]; a > 0 {
			for _, c := range parent.Columns {
				if c.AttNum == a {
					return n.c.typeByOID[c.TypeOID]
				}
			}
			return nil
		}
		k := 0
		for _, a := range pi.KeyAttNums[:i] {
			if a == 0 {
				k++
			}
		}
		if k < len(pi.keyExprTypes) {
			return n.c.typeByOID[pi.keyExprTypes[k]]
		}
		return nil
	}
	datum := func(v string, keyword bool, key int) string {
		// A datum the catalog kept as a Go value, not a text (a COLLATE'd
		// or computed bound), is written as one unknown.
		if strings.HasPrefix(v, "&{") || strings.HasPrefix(v, "{") && strings.Contains(v, "0x") {
			return "?"
		}
		if keyword {
			return v
		}
		if bt := keyType(key); bt != nil && (bt.Category == 'N' || bt.Category == 'B') {
			return v
		}
		return "'" + strings.ReplaceAll(v, "'", "''") + "'"
	}
	list := func(vs []string, kws []bool, fixedKey bool) string {
		out := make([]string, len(vs))
		for i, v := range vs {
			key := i
			if fixedKey {
				key = 0
			}
			out[i] = datum(v, i < len(kws) && kws[i], key)
		}
		return strings.Join(out, ", ")
	}
	switch b.Strategy {
	case 'l':
		return "FOR VALUES IN (" + list(b.ListValues, b.ListKeywords, true) + ")"
	case 'r':
		return "FOR VALUES FROM (" + list(b.LowerBound, b.LowerKeywords, false) + ") TO (" + list(b.UpperBound, b.UpperKeywords, false) + ")"
	case 'h':
		return "FOR VALUES WITH (modulus " + strconv.Itoa(b.Modulus) + ", remainder " + strconv.Itoa(b.Remainder) + ")"
	}
	return "∅"
}

// functionArgumentsText is pg_get_function_arguments: each argument's mode
// but IN, name and type, and the defaults of the last inputs; a routine
// with no defaults has none (the readout shows it for proargdefaults).
//
// pg: src/backend/utils/adt/ruleutils.c — print_function_arguments
func (n *namer) functionArgumentsText(up *UserProc) string {
	if up.NArgDefaults == 0 {
		return "∅"
	}
	types, modes := up.AllArgTypes, up.ArgModes
	if len(types) == 0 {
		types = up.ArgTypes
	}
	var out []string
	input := 0
	for i, t := range types {
		mode := byte('i')
		if i < len(modes) {
			mode = modes[i]
		}
		if mode == 't' {
			continue
		}
		var b strings.Builder
		switch mode {
		case 'o':
			b.WriteString("OUT ")
		case 'b':
			b.WriteString("INOUT ")
		case 'v':
			b.WriteString("VARIADIC ")
		}
		if i < len(up.ArgNames) && up.ArgNames[i] != "" {
			b.WriteString(quoteIdentifier(up.ArgNames[i]) + " ")
		}
		b.WriteString(n.c.FormatType(t, -1))
		if mode == 'i' || mode == 'b' || mode == 'v' {
			if input >= len(up.ArgTypes)-int(up.NArgDefaults) {
				if d := n.c.paramDefault(up, input); d != nil {
					b.WriteString(" DEFAULT " + n.c.DeparseExpr(d, nil, false))
				}
			}
			input++
		}
		out = append(out, b.String())
	}
	return strings.Join(out, ", ")
}

// procSource is pg_proc.prosrc and probin: a C routine's symbol and
// library, another's body; a body in SQL-standard form has an empty source.
func procSource(up *UserProc) (string, string) {
	if up.HasSqlBody {
		return "", "∅"
	}
	if strings.EqualFold(up.Language, "c") {
		// An extension script's routine keeps its symbol alone, the
		// library (MODULE_PATHNAME) not.
		if up.LinkSymbol == "" && !strings.Contains(up.Body, "/") {
			return up.Body, "∅"
		}
		sym := up.LinkSymbol
		if sym == "" {
			sym = up.Name
		}
		return sym, up.Body
	}
	return up.Body, "∅"
}

// typeDefault is a domain's default as pg_type.typdefault holds it.
func (n *namer) typeDefault(bt *BuiltinType) string {
	if dt := n.c.domainTypes[bt.OID]; dt != nil && dt.Default != "" {
		return dt.Default
	}
	return "∅"
}

// defaultOpClass reports whether an index key's operator class is the
// default one of its access method for the key's type.
func (n *namer) defaultOpClass(idx *Index, i int) bool {
	am := idx.AccessMethod
	if am == "" {
		am = "btree"
	}
	m := n.c.accessMethodByName[am]
	rel := n.c.relationByOID[idx.RelOID]
	if m == nil || rel == nil || idx.Columns[i] <= 0 {
		return false
	}
	for _, col := range rel.Columns {
		if col.AttNum == idx.Columns[i] {
			name := idx.OpClasses[i]
			if j := strings.LastIndexByte(name, '.'); j >= 0 {
				name = name[j+1:]
			}
			return n.c.builtinDefaultOpClassName(m, col.TypeOID) == name
		}
	}
	return false
}

// indexKeyRef is an index key's operator class as the statement named it,
// with the key's type, and the index's access method.
func (n *namer) indexKeyRef(idx *Index, i int) (opClassRef, *AccessMethod) {
	c := n.c
	amName := idx.AccessMethod
	if amName == "" {
		amName = "btree"
	}
	ref := opClassRef{}
	if i < len(idx.OpClasses) && idx.OpClasses[i] != "" {
		ref.name = idx.OpClasses[i]
		if dot := strings.LastIndexByte(ref.name, '.'); dot >= 0 {
			ref.schema, ref.name = ref.name[:dot], ref.name[dot+1:]
		}
	}
	switch {
	case i >= len(idx.Columns):
	case idx.Columns[i] > 0:
		if rel := c.relationByOID[idx.RelOID]; rel != nil {
			if ci := indexOfAttNum(rel, idx.Columns[i]); ci >= 0 {
				ref.typeOID = rel.Columns[ci].TypeOID
			}
		}
	default:
		k := 0
		for j := 0; j < i; j++ {
			if idx.Columns[j] == 0 {
				k++
			}
		}
		if k < len(idx.AnalyzedExprs) && idx.AnalyzedExprs[k] != nil {
			ref.typeOID = idx.AnalyzedExprs[k].exprType()
		}
	}
	return ref, c.accessMethodByName[amName]
}

// pgEncodings are PostgreSQL's encodings by number, as pg_conversion keeps
// them.
//
// pg: src/include/mb/pg_wchar.h — pg_enc
var pgEncodings = []string{"SQL_ASCII", "EUC_JP", "EUC_CN", "EUC_KR", "EUC_TW", "EUC_JIS_2004", "UTF8",
	"MULE_INTERNAL", "LATIN1", "LATIN2", "LATIN3", "LATIN4", "LATIN5", "LATIN6", "LATIN7", "LATIN8", "LATIN9",
	"LATIN10", "WIN1256", "WIN1258", "WIN866", "WIN874", "KOI8R", "WIN1251", "WIN1252", "ISO_8859_5",
	"ISO_8859_6", "ISO_8859_7", "ISO_8859_8", "WIN1250", "WIN1253", "WIN1254", "WIN1255", "WIN1257", "KOI8U",
	"SJIS", "BIG5", "GBK", "UHC", "GB18030", "JOHAB", "SHIFT_JIS_2004"}

func encodingNumber(name string) string {
	if i := slices.Index(pgEncodings, name); i >= 0 {
		return strconv.Itoa(i)
	}
	return name
}

// nsName is a text search object's or a conversion's type and identity.
func (n *namer) nsName(o *nsObject) string {
	return o.desc() + " " + qualified(n.c.schemas[o.Namespace], o.Name)
}

func (n *namer) nsRef(oid uint32) string {
	if o := n.c.namedObjects().byOID[oid]; o != nil {
		return refTo(n.nsName(o), o.dep(), oid)
	}
	if oid == 0 {
		return "-"
	}
	return "#" + strconv.FormatUint(uint64(oid), 10)
}

// dictOptionText is pg_ts_dict.dictinitoption: name = value, a number bare,
// any other value quoted.
//
// pg: src/backend/commands/tsearchcmds.c — serialize_deflist
func dictOptionText(opts []tsOption) string {
	if len(opts) == 0 {
		return "∅"
	}
	var parts []string
	for _, o := range opts {
		v := ""
		switch a := o.arg.(type) {
		case *nodes.Integer:
			v = strconv.FormatInt(a.Ival, 10)
		case *nodes.Float:
			v = a.Fval
		case *nodes.String:
			v = "'" + strings.ReplaceAll(a.Str, "'", "''") + "'"
			if strings.Contains(a.Str, `\`) {
				v = "E" + strings.ReplaceAll(v, `\`, `\\`)
			}
		default:
			v = "'?'"
		}
		parts = append(parts, quoteIdentifier(o.name)+" = "+v)
	}
	return strings.Join(parts, ", ")
}

// nsValues are a text search object's or a conversion's row's values.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSParser and the rest; src/backend/catalog/pg_conversion.c — ConversionCreate
func (n *namer) nsValues(o *nsObject) map[string]string {
	ns := n.schemaRef(n.c.schemas[o.Namespace])
	fn := func(i int) string {
		if i < len(o.funcs) && o.funcs[i] != 0 {
			return n.procRef(o.funcs[i])
		}
		return "-"
	}
	switch o.kind {
	case nodes.OBJECT_TSPARSER:
		return map[string]string{"prsname": o.Name, "prsnamespace": ns, "prsstart": fn(0), "prstoken": fn(1),
			"prsend": fn(2), "prsheadline": fn(3), "prslextype": n.procRef(o.lextype)}
	case nodes.OBJECT_TSTEMPLATE:
		init := "-"
		if o.hasInit && o.initFunc != 0 {
			init = n.procRef(o.initFunc)
		}
		return map[string]string{"tmplname": o.Name, "tmplnamespace": ns, "tmplinit": init, "tmpllexize": fn(1)}
	case nodes.OBJECT_TSDICTIONARY:
		return map[string]string{"dictname": o.Name, "dictnamespace": ns, "dictowner": ownerRef(o.OwnerName),
			"dicttemplate": n.nsRef(o.template), "dictinitoption": dictOptionText(o.options)}
	case nodes.OBJECT_TSCONFIGURATION:
		return map[string]string{"cfgname": o.Name, "cfgnamespace": ns, "cfgowner": ownerRef(o.OwnerName), "cfgparser": n.nsRef(o.parser)}
	case nodes.OBJECT_CONVERSION:
		return map[string]string{"conname": o.Name, "connamespace": ns, "conowner": ownerRef(o.OwnerName),
			"conforencoding": encodingNumber(o.from), "contoencoding": encodingNumber(o.to), "conproc": fn(0),
			"condefault": boolText(o.isDefault)}
	}
	return nil
}

// tokenNumber is the number a configuration's parser gives a token type.
func (n *namer) tokenNumber(cfg *nsObject, alias string) (int32, bool) {
	if p := n.c.namedObjects().byOID[cfg.parser]; p != nil {
		for _, t := range p.tokens {
			if t.alias == alias {
				return t.id, true
			}
		}
	}
	return 0, false
}
