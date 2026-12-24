package catalog

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

type relOptType int

const (
	relOptBool relOptType = iota
	relOptInt
	relOptReal
	relOptEnum
)

type relOptSpec struct {
	typ      relOptType
	minInt   int64
	maxInt   int64
	minReal  float64
	maxReal  float64
	enumVals []string
}

var heapRelOpts = map[string]relOptSpec{
	"autovacuum_enabled":                    {typ: relOptBool},
	"user_catalog_table":                    {typ: relOptBool},
	"vacuum_truncate":                       {typ: relOptBool},
	"fillfactor":                            {typ: relOptInt, minInt: 10, maxInt: 100},
	"toast_tuple_target":                    {typ: relOptInt, minInt: 128, maxInt: 8160},
	"parallel_workers":                      {typ: relOptInt, minInt: 0, maxInt: 1024},
	"autovacuum_vacuum_threshold":           {typ: relOptInt, minInt: -1, maxInt: math.MaxInt32},
	"autovacuum_vacuum_insert_threshold":    {typ: relOptInt, minInt: -2, maxInt: math.MaxInt32},
	"autovacuum_analyze_threshold":          {typ: relOptInt, minInt: -1, maxInt: math.MaxInt32},
	"autovacuum_vacuum_cost_limit":          {typ: relOptInt, minInt: -1, maxInt: 10000},
	"autovacuum_freeze_min_age":             {typ: relOptInt, minInt: 0, maxInt: 1000000000},
	"autovacuum_freeze_max_age":             {typ: relOptInt, minInt: 100000, maxInt: 2000000000},
	"autovacuum_freeze_table_age":           {typ: relOptInt, minInt: 0, maxInt: 2000000000},
	"autovacuum_multixact_freeze_min_age":   {typ: relOptInt, minInt: 0, maxInt: 1000000000},
	"autovacuum_multixact_freeze_max_age":   {typ: relOptInt, minInt: 10000, maxInt: 2000000000},
	"autovacuum_multixact_freeze_table_age": {typ: relOptInt, minInt: 0, maxInt: 2000000000},
	"log_autovacuum_min_duration":           {typ: relOptInt, minInt: -1, maxInt: math.MaxInt32},
	"autovacuum_vacuum_cost_delay":          {typ: relOptReal, minReal: -1, maxReal: 100},
	"autovacuum_vacuum_scale_factor":        {typ: relOptReal, minReal: 0, maxReal: 100},
	"autovacuum_vacuum_insert_scale_factor": {typ: relOptReal, minReal: 0, maxReal: 100},
	"autovacuum_analyze_scale_factor":       {typ: relOptReal, minReal: 0, maxReal: 100},
	"vacuum_index_cleanup":                  {typ: relOptEnum, enumVals: []string{"auto", "on", "off", "true", "false", "yes", "no", "1", "0"}},
	"autovacuum_vacuum_max_threshold":       {typ: relOptInt, minInt: -1, maxInt: math.MaxInt32},
	"vacuum_max_eager_freeze_failure_rate":  {typ: relOptReal, minReal: 0, maxReal: 1},
}

var toastRelOpts = map[string]relOptSpec{
	"autovacuum_enabled":                    {typ: relOptBool},
	"vacuum_truncate":                       {typ: relOptBool},
	"autovacuum_vacuum_threshold":           {typ: relOptInt, minInt: -1, maxInt: math.MaxInt32},
	"autovacuum_vacuum_insert_threshold":    {typ: relOptInt, minInt: -2, maxInt: math.MaxInt32},
	"autovacuum_vacuum_cost_limit":          {typ: relOptInt, minInt: -1, maxInt: 10000},
	"autovacuum_freeze_min_age":             {typ: relOptInt, minInt: 0, maxInt: 1000000000},
	"autovacuum_freeze_max_age":             {typ: relOptInt, minInt: 100000, maxInt: 2000000000},
	"autovacuum_freeze_table_age":           {typ: relOptInt, minInt: 0, maxInt: 2000000000},
	"autovacuum_multixact_freeze_min_age":   {typ: relOptInt, minInt: 0, maxInt: 1000000000},
	"autovacuum_multixact_freeze_max_age":   {typ: relOptInt, minInt: 10000, maxInt: 2000000000},
	"autovacuum_multixact_freeze_table_age": {typ: relOptInt, minInt: 0, maxInt: 2000000000},
	"log_autovacuum_min_duration":           {typ: relOptInt, minInt: -1, maxInt: math.MaxInt32},
	"autovacuum_vacuum_cost_delay":          {typ: relOptReal, minReal: -1, maxReal: 100},
	"autovacuum_vacuum_scale_factor":        {typ: relOptReal, minReal: 0, maxReal: 100},
	"autovacuum_vacuum_insert_scale_factor": {typ: relOptReal, minReal: 0, maxReal: 100},
	"vacuum_index_cleanup":                  {typ: relOptEnum, enumVals: []string{"auto", "on", "off", "true", "false", "yes", "no", "1", "0"}},
	"autovacuum_vacuum_max_threshold":       {typ: relOptInt, minInt: -1, maxInt: math.MaxInt32},
	"vacuum_max_eager_freeze_failure_rate":  {typ: relOptReal, minReal: 0, maxReal: 1},
}

// The storage parameters each release added, which an earlier release
// does not recognize. 14 made vacuum_index_cleanup an enum taking auto,
// which before is a boolean (release.vacuumIndexCleanupAuto).
//
// pg: src/backend/access/common/reloptions.c (REL_12_22 .. REL_18_7) — boolRelOpts, intRelOpts, realRelOpts
var (
	relOptionsAdded13 = []string{"deduplicate_items", "autovacuum_vacuum_insert_threshold", "autovacuum_vacuum_insert_scale_factor"}
	relOptionsAdded15 = []string{"security_invoker"}
	relOptionsAdded18 = []string{"autovacuum_vacuum_max_threshold", "vacuum_max_eager_freeze_failure_rate"}
)

var viewRelOpts = map[string]relOptSpec{
	"security_barrier": {typ: relOptBool},
	"security_invoker": {typ: relOptBool},
	"check_option":     {typ: relOptEnum, enumVals: []string{"local", "cascaded"}},
}

var indexRelOptsByAM = map[string]map[string]relOptSpec{
	"btree": {
		"fillfactor":                        {typ: relOptInt, minInt: 10, maxInt: 100},
		"deduplicate_items":                 {typ: relOptBool},
		"vacuum_cleanup_index_scale_factor": {typ: relOptReal, minReal: 0, maxReal: 1e10},
	},
	"hash": {
		"fillfactor": {typ: relOptInt, minInt: 10, maxInt: 100},
	},
	"gist": {
		"fillfactor": {typ: relOptInt, minInt: 10, maxInt: 100},
		"buffering":  {typ: relOptEnum, enumVals: []string{"auto", "on", "off"}},
	},
	"spgist": {
		"fillfactor": {typ: relOptInt, minInt: 10, maxInt: 100},
	},
	"gin": {
		"fastupdate":             {typ: relOptBool},
		"gin_pending_list_limit": {typ: relOptInt, minInt: 64, maxInt: math.MaxInt32},
	},
	"brin": {
		"pages_per_range": {typ: relOptInt, minInt: 1, maxInt: 131072},
		"autosummarize":   {typ: relOptBool},
	},
}

var attrRelOpts = map[string]relOptSpec{
	"n_distinct":           {typ: relOptReal, minReal: -1, maxReal: math.MaxFloat64},
	"n_distinct_inherited": {typ: relOptReal, minReal: -1, maxReal: math.MaxFloat64},
}

const (
	// toastTupleThreshold is PostgreSQL's TOAST_TUPLE_THRESHOLD on 8KB pages:
	// MaximumBytesPerTuple(TOAST_TUPPLES_PER_PAGE=4) = 2032.
	toastTupleThreshold   = 2032
	sizeofHeapTupleHeader = 23
	utf8MaxMBLen          = 4
)

// columnsNeedToastTable reports whether a heap relation with cols creates a
// TOAST table in PostgreSQL: at least one column has non-plain storage ('x',
// 'e', or 'm') and the maximum possible tuple width (accounting for bounded
// varlena type modifiers) exceeds TOAST_TUPLE_THRESHOLD.
//
// pg: src/backend/access/heap/heapam_handler.c — heapam_relation_needs_toast_table
func columnsNeedToastTable(cols []*Column) bool {
	var dataLen int64
	hasToastable := false
	unbounded := false
	hasNull := false

	for _, col := range cols {
		if !col.NotNull {
			hasNull = true
		}
		dataLen = alignNominal(dataLen, col.Align)
		if col.Len > 0 {
			dataLen += int64(col.Len)
		} else if col.Len == -1 {
			if col.Storage == 'x' || col.Storage == 'e' || col.Storage == 'm' {
				hasToastable = true
			}
			maxWidth := typeMaximumSize(col.TypeOID, col.TypeMod)
			if maxWidth < 0 {
				unbounded = true
			} else {
				dataLen += maxWidth
			}
		} else {
			// Null-terminated cstring (Len == -2): unbounded.
			unbounded = true
		}
	}
	if !hasToastable {
		return false
	}
	if unbounded {
		return true
	}
	headerLen := int64(sizeofHeapTupleHeader)
	if hasNull {
		headerLen += int64((len(cols) + 7) / 8)
	}
	headerLen = (headerLen + 7) &^ 7
	tupleLen := headerLen + ((dataLen + 7) &^ 7)
	return tupleLen > toastTupleThreshold
}

func alignNominal(offset int64, align byte) int64 {
	switch align {
	case 'd':
		return (offset + 7) &^ 7
	case 'i':
		return (offset + 3) &^ 3
	case 's':
		return (offset + 1) &^ 1
	default:
		return offset
	}
}

// typeMaximumSize mirrors PostgreSQL's type_maximum_size (UTF-8 maxmblen=4),
// returning the maximum on-disk varlena size in bytes or -1 if unbounded.
// Note that PostgreSQL does not unwrap domain types here.
//
// pg: src/backend/utils/adt/format_type.c — type_maximum_size
func typeMaximumSize(typeOID uint32, typemod int32) int64 {
	if typemod < 0 {
		return -1
	}
	switch typeOID {
	case BPCHAROID, VARCHAROID:
		if typemod < 4 {
			return -1
		}
		return int64(typemod-4)*utf8MaxMBLen + 4
	case BITOID, VARBITOID:
		if typemod <= 0 {
			return -1
		}
		return (int64(typemod)+7)/8 + 8
	case NUMERICOID:
		if typemod < 4 {
			return -1
		}
		precision := int64(((typemod - 4) >> 16) & 0xffff)
		return (((precision + 1 + 3) / 4) * 2) + 12
	default:
		return -1
	}
}

// validateRelOptions validates storage parameters (WITH (...) / SET (...)) for
// tables, views, materialized views, and indexes.
//
// pg: src/backend/access/common/reloptions.c — transformRelOptions / parseRelOptions
func (c *Catalog) validateRelOptions(opts *nodes.List, relkind byte, accessMethod string) error {
	return c.validateRelOptionsForCols(opts, relkind, accessMethod, true)
}

func (c *Catalog) validateRelOptionsForCols(opts *nodes.List, relkind byte, accessMethod string, hasToast bool) error {
	if opts == nil || len(opts.Items) == 0 {
		return nil
	}
	switch relkind {
	case 'p':
		// transformRelOptions checks each parameter's namespace. Then a
		// partitioned table takes no parameter of the main namespace: from
		// 16 partitioned_table_reloptions refuses any, and before, it knows
		// none. Its toast.* parameters are checked as a TOAST table's, which
		// it never gets.
		// pg: src/backend/access/common/reloptions.c:2120 (REL_18_7) — partitioned_table_reloptions
		// pg: src/backend/access/common/reloptions.c:2097 (REL_15_20) — partitioned_table_reloptions
		// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (toast_options)
		var main *nodes.DefElem
		for _, item := range opts.Items {
			d, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			ns := strings.ToLower(d.Defnamespace)
			if ns != "" && ns != "toast" {
				return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter namespace %q", d.Defnamespace))
			}
			if ns == "" && main == nil {
				main = d
			}
		}
		switch {
		case main != nil && c.release.partitionedRelOptionsRefused:
			return &Error{Code: CodeWrongObjectType, Message: "cannot specify storage parameters for a partitioned table"}
		case main != nil:
			return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter %q", main.Defname))
		case !hasToast:
			return nil
		}
		return c.validateRelOptionsForCols(opts, 'r', accessMethod, true)
	case 'c', 'f', 'S':
		return &Error{Code: CodeWrongObjectType, Message: "cannot specify storage parameters for this relation"}
	}

	seen := make(map[string]bool, len(opts.Items))
	for _, item := range opts.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		ns := strings.ToLower(d.Defnamespace)
		name := strings.ToLower(d.Defname)
		// A view takes the toast namespace and reads nothing in it: only a
		// table's TOAST parameters are parsed, and a view has none.
		// pg: src/backend/commands/tablecmds.c — DefineRelation (validnsps, view_reloptions)
		if relkind == 'v' && ns == "toast" {
			continue
		}
		key := ns + "\x00" + name
		if seen[key] {
			return errInvalidParameterValue(fmt.Sprintf("parameter %q specified more than once", d.Defname))
		}
		seen[key] = true

		var table map[string]relOptSpec
		switch relkind {
		case 'r', 'm':
			if ns == "" {
				table = heapRelOpts
			} else if ns == "toast" {
				if !hasToast {
					// Relations without a TOAST table ignore toast.* parameters.
					continue
				}
				table = toastRelOpts
			} else {
				return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter namespace %q", d.Defnamespace))
			}
		case 'v':
			if ns != "" {
				return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter namespace %q", d.Defnamespace))
			}
			table = viewRelOpts
		case 'i', 'I':
			if ns != "" {
				return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter namespace %q", d.Defnamespace))
			}
			amName := accessMethod
			if amName == "" {
				amName = "btree"
			}
			if am := c.accessMethodByName[amName]; (am != nil && am.OID >= FirstNormalObjectId) || (am == nil && c.snapshot) {
				continue
			}
			table = indexRelOptsByAM[amName]
		default:
			return &Error{Code: CodeWrongObjectType, Message: "cannot specify storage parameters for this relation"}
		}

		spec, exists := table[name]
		if !exists || c.release.absentRelOptions[name] {
			return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter %q", d.Defname))
		}
		if name == "vacuum_index_cleanup" && !c.release.vacuumIndexCleanupAuto {
			spec = relOptSpec{typ: relOptBool}
		}
		if err := validateRelOptValue(d, spec); err != nil {
			return err
		}
	}
	return nil
}

// withoutOids returns a CREATE statement's storage parameters without
// "oids", which transformRelOptions takes off when it is false and refuses
// when it is true.
//
// pg: src/backend/access/common/reloptions.c:1313 (REL_18_7) — transformRelOptions (acceptOidsOff)
func withoutOids(opts *nodes.List) (*nodes.List, error) {
	if opts == nil {
		return nil, nil
	}
	var kept []nodes.Node
	for _, item := range opts.Items {
		if d, ok := item.(*nodes.DefElem); ok && d.Defnamespace == "" && d.Defname == "oids" {
			on, err := defGetBoolean(d)
			if err != nil {
				return nil, err
			}
			if on {
				return nil, &Error{Code: CodeFeatureNotSupported, Message: "tables declared WITH OIDS are not supported"}
			}
			continue
		}
		kept = append(kept, item)
	}
	return &nodes.List{Items: kept}, nil
}

// validateResetRelOptions validates ALTER ... RESET (...) parameters.
//
// pg: src/backend/access/common/reloptions.c — transformRelOptions (isReset=true)
// Note: In PostgreSQL 17, transformRelOptions with isReset=true only removes matching
// names from existing Datum reloptions and never appends reset entries, so
// parseRelOptionsInternal does not reject unknown option names on RESET
// (verified against PostgreSQL 17 in testdata/simulate.tsv:366,637,908 and
// TestSimulationCausesOracle.tape for ALTER_TABLE_RESET_unknown_reloption_on_index).
func (c *Catalog) validateResetRelOptions(opts *nodes.List, relkind byte) error {
	switch relkind {
	case 'c', 'f', 'S':
		return &Error{Code: CodeWrongObjectType, Message: "cannot reset storage parameters for this relation"}
	}
	if opts == nil {
		return nil
	}
	seen := make(map[string]bool, len(opts.Items))
	for _, item := range opts.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		if d.Arg != nil {
			return &Error{Code: CodeSyntaxError, Message: "RESET must not include values for parameters"}
		}
		ns := strings.ToLower(d.Defnamespace)
		name := strings.ToLower(d.Defname)
		key := ns + "\x00" + name
		if seen[key] {
			return errInvalidParameterValue(fmt.Sprintf("parameter %q specified more than once", d.Defname))
		}
		seen[key] = true
		if ns != "" && !(ns == "toast" && (relkind == 'r' || relkind == 'm' || relkind == 'p' || relkind == 'v')) {
			return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter namespace %q", d.Defnamespace))
		}
	}
	return nil
}

// validateAttributeRelOptions validates ALTER TABLE ... ALTER COLUMN ... SET/RESET (...).
//
// pg: src/backend/commands/tablecmds.c — ATExecSetOptions
func (c *Catalog) validateAttributeRelOptions(opts *nodes.List, isReset bool) error {
	if opts == nil {
		return nil
	}
	seen := make(map[string]bool, len(opts.Items))
	for _, item := range opts.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		if isReset && d.Arg != nil {
			return &Error{Code: CodeSyntaxError, Message: "RESET must not include values for parameters"}
		}
		ns := strings.ToLower(d.Defnamespace)
		name := strings.ToLower(d.Defname)
		key := ns + "\x00" + name
		if seen[key] {
			return errInvalidParameterValue(fmt.Sprintf("parameter %q specified more than once", d.Defname))
		}
		seen[key] = true
		if ns != "" {
			return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter namespace %q", d.Defnamespace))
		}
		if isReset {
			continue
		}
		spec, exists := attrRelOpts[name]
		if !exists {
			return errInvalidParameterValue(fmt.Sprintf("unrecognized parameter %q", d.Defname))
		}
		if err := validateRelOptValue(d, spec); err != nil {
			return err
		}
	}
	return nil
}

// validateRelOptValue checks a storage or operator class parameter's value
// as parse_one_reloption does: the value is read as text, "true" when the
// parameter has none, and an integer or real one is parsed as parse_int and
// parse_real do, then held to its bounds. The messages name the value as
// written.
//
// pg: src/backend/access/common/reloptions.c — parse_one_reloption
func validateRelOptValue(d *nodes.DefElem, spec relOptSpec) error {
	switch spec.typ {
	case relOptBool:
		if d.Arg == nil {
			return nil
		}
		if _, ok := parseDefElemBoolStrict(d); !ok {
			return errInvalidParameterValue(fmt.Sprintf("parameter %q requires a Boolean value", d.Defname))
		}
		return nil
	case relOptInt:
		text := relOptionValueText(d.Arg)
		v, ok := parseRelOptInt(text)
		if !ok {
			return errInvalidParameterValue(fmt.Sprintf("invalid value for integer option %q: %s", d.Defname, text))
		}
		if v < spec.minInt || v > spec.maxInt {
			return errInvalidParameterValue(fmt.Sprintf("value %s out of bounds for option %q", text, d.Defname))
		}
		return nil
	case relOptReal:
		text := relOptionValueText(d.Arg)
		v, ok := parseRelOptReal(text)
		if !ok {
			return errInvalidParameterValue(fmt.Sprintf("invalid value for floating point option %q: %s", d.Defname, text))
		}
		if v < spec.minReal || v > spec.maxReal {
			return errInvalidParameterValue(fmt.Sprintf("value %s out of bounds for option %q", text, d.Defname))
		}
		return nil
	case relOptEnum:
		if d.Arg == nil {
			return errInvalidParameterValue(fmt.Sprintf("parameter %q requires a string value", d.Defname))
		}
		s, ok := parseDefElemStringStrict(d)
		if !ok {
			return errInvalidParameterValue(fmt.Sprintf("invalid value for enum option %q", d.Defname))
		}
		sl := strings.ToLower(s)
		for _, allowed := range spec.enumVals {
			if sl == allowed {
				return nil
			}
		}
		return errInvalidParameterValue(fmt.Sprintf("unrecognized %s value: %q", d.Defname, s))
	}
	return nil
}

func parseDefElemStringStrict(d *nodes.DefElem) (string, bool) {
	if d == nil || d.Arg == nil {
		return "", false
	}
	switch v := d.Arg.(type) {
	case *nodes.String:
		return v.Str, true
	case *nodes.Integer:
		return strconv.FormatInt(v.Ival, 10), true
	case *nodes.Float:
		return v.Fval, true
	case *nodes.Boolean:
		if v.Boolval {
			return "true", true
		}
		return "false", true
	case *nodes.TypeName:
		_, name := typeNameParts(v)
		if name != "" {
			return name, true
		}
	case *nodes.A_Const:
		if v.Isnull {
			return "", false
		}
		return deparseAConst(v), true
	}
	return "", false
}

func parseDefElemBoolStrict(d *nodes.DefElem) (bool, bool) {
	if b, ok := d.Arg.(*nodes.Boolean); ok {
		return b.Boolval, true
	}
	if ac, ok := d.Arg.(*nodes.A_Const); ok && !ac.Isnull {
		if b, ok := ac.Val.(*nodes.Boolean); ok {
			return b.Boolval, true
		}
	}
	s, ok := parseDefElemStringStrict(d)
	if !ok {
		return false, false
	}
	return parsePGBool(s)
}

// parsePGBool reads a Boolean as PostgreSQL's parse_bool does (bool.c): any
// prefix of true, false, yes or no, a prefix of on or off at least two
// characters long, or exactly 1 or 0, case-insensitively and untrimmed.
func parsePGBool(s string) (bool, bool) {
	v := strings.ToLower(s)
	if v == "" {
		return false, false
	}
	switch v[0] {
	case 't':
		return true, strings.HasPrefix("true", v)
	case 'f':
		return false, strings.HasPrefix("false", v)
	case 'y':
		return true, strings.HasPrefix("yes", v)
	case 'n':
		return false, strings.HasPrefix("no", v)
	case 'o':
		if len(v) < 2 {
			return false, false
		}
		if strings.HasPrefix("on", v) {
			return true, true
		}
		return false, strings.HasPrefix("off", v)
	case '1':
		return true, v == "1"
	case '0':
		return false, v == "0"
	}
	return false, false
}

// parseRelOptInt reads an integer parameter's value as parse_int does
// without units: strtol in any base C reads, or strtod when that stops at a
// decimal point or an exponent or overflows, rounded to the nearest integer,
// with only white space around it, inside the range of int.
//
// pg: src/backend/utils/misc/guc.c — parse_int
func parseRelOptInt(s string) (int64, bool) {
	n, end, overflow := cStrtol(s)
	val := float64(n)
	if overflow || end < len(s) && (s[end] == '.' || s[end] == 'e' || s[end] == 'E') {
		val, end, overflow = cStrtod(s)
	}
	if end == 0 || overflow || math.IsNaN(val) || !onlySpaceFrom(s, end) {
		return 0, false
	}
	val = math.RoundToEven(val)
	if val > math.MaxInt32 || val < math.MinInt32 {
		return 0, false
	}
	return int64(val), true
}

// parseRelOptReal reads a real parameter's value as parse_real does without
// units: strtod, with only white space around it, not NaN. An infinity is
// read, and its bounds refuse it.
//
// pg: src/backend/utils/misc/guc.c — parse_real
func parseRelOptReal(s string) (float64, bool) {
	val, end, overflow := cStrtod(s)
	if end == 0 || overflow || math.IsNaN(val) || !onlySpaceFrom(s, end) {
		return 0, false
	}
	return val, true
}

// isCSpace is C's isspace in the C locale.
func isCSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\v' || b == '\f' || b == '\r'
}

func onlySpaceFrom(s string, i int) bool {
	for ; i < len(s); i++ {
		if !isCSpace(s[i]) {
			return false
		}
	}
	return true
}

// cStrtol is C's strtol with base 0: leading white space and a sign, then
// a hexadecimal number after 0x, an octal one after 0, or a decimal one. It
// returns the value, the index where reading stopped (0 when it read no
// digit), and whether the value overflowed a long.
func cStrtol(s string) (int64, int, bool) {
	i := 0
	for i < len(s) && isCSpace(s[i]) {
		i++
	}
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	base := uint64(10)
	switch {
	case i+2 < len(s)+1 && i+1 < len(s) && s[i] == '0' && (s[i+1] == 'x' || s[i+1] == 'X') && i+2 < len(s) && hexDigit(s[i+2]) >= 0:
		base = 16
		i += 2
	case i < len(s) && s[i] == '0':
		base = 8
	}
	start := i
	var v uint64
	overflow := false
	for ; i < len(s); i++ {
		d := hexDigit(s[i])
		if d < 0 || uint64(d) >= base {
			break
		}
		if v > (math.MaxUint64-uint64(d))/base {
			overflow = true
		}
		v = v*base + uint64(d)
	}
	if i == start {
		return 0, 0, false
	}
	if overflow || !neg && v > math.MaxInt64 || neg && v > 1<<63 {
		if neg {
			return math.MinInt64, i, true
		}
		return math.MaxInt64, i, true
	}
	if neg {
		return -int64(v), i, false
	}
	return int64(v), i, false
}

func hexDigit(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'F':
		return int(b-'A') + 10
	}
	return -1
}

// cStrtod is C's strtod: leading white space and a sign, then infinity,
// NaN, a hexadecimal number after 0x with an optional binary exponent, or a
// decimal one with an optional exponent. It returns the value, the index
// where reading stopped (0 when it read no number), and whether the value
// overflowed or underflowed a double, for which strtod sets ERANGE: the
// servers' C library (musl, in the pinned images) sets it for a value that
// rounds to zero or to a subnormal number as well as for one too large.
func cStrtod(s string) (float64, int, bool) {
	i := 0
	for i < len(s) && isCSpace(s[i]) {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	rest := strings.ToLower(s[i:])
	nonzero := false // a digit of the mantissa is not 0
	switch {
	case strings.HasPrefix(rest, "infinity"):
		i += len("infinity")
	case strings.HasPrefix(rest, "inf"):
		i += len("inf")
	case strings.HasPrefix(rest, "nan"):
		i += len("nan")
		if j := strings.IndexByte(s[i:], ')'); i < len(s) && s[i] == '(' && j > 0 {
			i += j + 1
		}
		return math.NaN(), i, false
	default:
		hex := len(rest) > 2 && rest[0] == '0' && rest[1] == 'x' && (hexDigit(rest[2]) >= 0 || rest[2] == '.' && len(rest) > 3 && hexDigit(rest[3]) >= 0)
		digit := func(b byte) bool { return b >= '0' && b <= '9' }
		if hex {
			i += 2
			digit = func(b byte) bool { return hexDigit(b) >= 0 }
		}
		mant := 0
		for i < len(s) && digit(s[i]) {
			nonzero = nonzero || s[i] != '0'
			i++
			mant++
		}
		if i < len(s) && s[i] == '.' {
			j := i + 1
			for j < len(s) && digit(s[j]) {
				nonzero = nonzero || s[j] != '0'
				j++
				mant++
			}
			if mant > 0 {
				i = j
			}
		}
		if mant == 0 {
			return 0, 0, false
		}
		exp := byte('e')
		if hex {
			exp = 'p'
		}
		if i < len(s) && (s[i]|0x20) == exp {
			j := i + 1
			if j < len(s) && (s[j] == '+' || s[j] == '-') {
				j++
			}
			if j < len(s) && s[j] >= '0' && s[j] <= '9' {
				for j < len(s) && s[j] >= '0' && s[j] <= '9' {
					j++
				}
				i = j
			}
		}
	}
	text := s[start:i]
	if strings.Contains(strings.ToLower(text), "0x") && !strings.ContainsAny(text, "pP") {
		text += "p0"
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v, i, true
		}
		return 0, 0, false
	}
	if v != 0 && math.Abs(v) < 0x1p-1022 || v == 0 && nonzero {
		return v, i, true
	}
	return v, i, false
}

// resolveColumnStorage resolves a column STORAGE directive against typ.
//
// pg: src/backend/commands/tablecmds.c — GetAttributeStorage
func (c *Catalog) resolveColumnStorage(typ *BuiltinType, storageName string) (byte, error) {
	defStorage := byte('p')
	typeName := "unknown"
	if typ != nil {
		defStorage = typ.Storage
		typeName = typ.TypeName
	}
	if storageName == "" {
		return defStorage, nil
	}
	var stor byte
	switch strings.ToLower(storageName) {
	case "default":
		stor = defStorage
	case "plain":
		stor = 'p'
	case "external":
		stor = 'e'
	case "extended":
		stor = 'x'
	case "main":
		stor = 'm'
	default:
		return 0, errInvalidParameterValue(fmt.Sprintf("invalid storage type %q", storageName))
	}
	if defStorage == 'p' && stor != 'p' {
		return 0, &Error{
			Code:    CodeFeatureNotSupported,
			Message: fmt.Sprintf("column data type %s can only have storage PLAIN", typeName),
		}
	}
	return stor, nil
}

// resolveColumnCompression resolves a column COMPRESSION directive against typ.
// PostgreSQL checks type compressibility (0A000) before validating the method
// name (22023).
//
// pg: src/backend/commands/tablecmds.c — GetAttributeCompression
func (c *Catalog) resolveColumnCompression(typ *BuiltinType, compName string) (byte, error) {
	if compName == "" {
		return 0, nil
	}
	stor := byte('p')
	typeName := "unknown"
	if typ != nil {
		stor = typ.Storage
		typeName = typ.TypeName
	}
	if stor != 'x' && stor != 'm' {
		return 0, &Error{
			Code:    CodeFeatureNotSupported,
			Message: fmt.Sprintf("column data type %s does not support compression", typeName),
		}
	}
	switch strings.ToLower(compName) {
	case "default":
		return 0, nil
	case "pglz":
		return 'p', nil
	case "lz4":
		return 'l', nil
	default:
		return 0, errInvalidParameterValue(fmt.Sprintf("invalid compression method %q", compName))
	}
}

func (c *Catalog) resolveCollationList(collname *nodes.List) (string, uint32, error) {
	if collname == nil || len(collname.Items) == 0 {
		return "", 0, nil
	}
	schemaName, name := qualifiedName(collname)
	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return "", 0, errUndefinedSchema(schemaName)
		}
		if c.snapshot {
			var uid uint32
			if uc := s.Collations[name]; uc != nil {
				uid = uc.OID
			}
			return name, uid, nil
		}
		if s.OID == PGCatalogNamespace && isBuiltinCollationName(name) {
			return name, 0, nil
		}
		if uc := s.Collations[name]; uc != nil {
			return name, uc.OID, nil
		}
		return "", 0, errUndefinedObject("collation", name)
	}
	if !c.snapshot {
		for _, nsOID := range c.searchPathWithCatalog() {
			s := c.schemas[nsOID]
			if s == nil {
				continue
			}
			if nsOID == PGCatalogNamespace && isBuiltinCollationName(name) {
				return name, 0, nil
			}
			if uc := s.Collations[name]; uc != nil {
				return name, uc.OID, nil
			}
		}
		if isBuiltinCollationName(name) {
			return name, 0, nil
		}
		return "", 0, errUndefinedObject("collation", name)
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		if s := c.schemas[nsOID]; s != nil {
			if uc := s.Collations[name]; uc != nil {
				return name, uc.OID, nil
			}
		}
	}
	return name, 0, nil
}

func isBuiltinCollationName(name string) bool {
	switch name {
	case "default", "C", "POSIX", "ucs_basic", "pg_c_utf8", "unicode", "C.UTF-8", "C.utf8", "en_US", "en_US.utf8", "en_US.UTF-8":
		return true
	}
	return strings.HasSuffix(strings.ToLower(name), "-x-icu")
}

// resolveColumnCollation validates an explicit COLLATE clause on a column or
// index key element: collation existence (42704) is checked before checking
// whether the target type supports collations (42804).
//
// pg: src/backend/commands/tablecmds.c — GetColumnDefCollation
func (c *Catalog) resolveColumnCollation(collname *nodes.List, typeOID uint32) (string, uint32, error) {
	if collname == nil || len(collname.Items) == 0 {
		return "", 0, nil
	}
	name, userOID, err := c.resolveCollationList(collname)
	if err != nil {
		return "", 0, err
	}
	if typeOID != 0 && c.typeCollation(typeOID) == 0 {
		return "", 0, errDatatypeMismatch(fmt.Sprintf("collations are not supported by type %s", c.formatType(typeOID, -1)))
	}
	return name, userOID, nil
}

func (c *Catalog) resolvedCollationSchema(collname *nodes.List, leafName string, userOID uint32) string {
	if userOID != 0 {
		for _, s := range c.schemas {
			if s != nil {
				if uc := s.Collations[leafName]; uc != nil && uc.OID == userOID {
					if s.Name != "public" || isBuiltinCollationName(leafName) {
						return s.Name
					}
					if collname != nil {
						if sc, _ := qualifiedName(collname); sc == "public" {
							return "public"
						}
					}
					return ""
				}
			}
		}
	}
	if collname != nil {
		sc, _ := qualifiedName(collname)
		if sc != "" {
			return sc
		}
	}
	return ""
}

func (c *Catalog) effectiveColumnCollation(typeOID uint32, collName string, userOID uint32) uint32 {
	typeColl := c.typeCollation(typeOID)
	if userOID != 0 {
		return userOID
	}
	if collName != "" && typeColl != 0 {
		if oid := builtinCollationOID(collName); oid != 0 {
			return oid
		}
	}
	return typeColl
}

// relOptionStrings renders storage parameters as pg_class.reloptions states
// them, "name=value"; a TOAST table's are named "toast.name".
func relOptionStrings(opts *nodes.List) []string {
	return setRelOptions(nil, opts, false, true)
}

// setRelOptions applies a SET (or RESET) list to stored storage parameters
// as transformRelOptions does for the heap and then for its TOAST table: the
// stored options the list names go, and a SET appends the list's in its
// order. A relation without a TOAST table ignores toast.* options.
//
// pg: src/backend/access/common/reloptions.c — transformRelOptions
// pg: src/backend/commands/tablecmds.c — ATExecSetRelOptions
func setRelOptions(stored []string, opts *nodes.List, reset, hasToast bool) []string {
	// A table holding toast.* options has a TOAST table, which PostgreSQL
	// keeps after the columns that needed it are dropped.
	hasToast = hasToast || slices.ContainsFunc(stored, func(opt string) bool { return strings.HasPrefix(opt, "toast.") })
	var out []string
	for _, namespace := range []string{"", "toast"} {
		if namespace == "toast" && !hasToast {
			continue
		}
		named := make(map[string]bool)
		var added []string
		if opts != nil {
			for _, item := range opts.Items {
				d, ok := item.(*nodes.DefElem)
				if !ok || !strings.EqualFold(d.Defnamespace, namespace) {
					continue
				}
				name := strings.ToLower(d.Defname)
				if namespace != "" {
					name = namespace + "." + name
				}
				named[name] = true
				if !reset {
					added = append(added, name+"="+relOptionValueText(d.Arg))
				}
			}
		}
		for _, opt := range stored {
			name, _, _ := strings.Cut(opt, "=")
			if ns, _, ok := strings.Cut(name, "."); (ok && ns == namespace || !ok && namespace == "") && !named[name] {
				out = append(out, opt)
			}
		}
		out = append(out, added...)
	}
	return out
}

// formatRelOptions renders stored storage parameters as a WITH or SET list
// the way pg_get_indexdef does: a value is quoted unless it reads as an
// identifier.
//
// pg: src/backend/utils/adt/ruleutils.c — flatten_reloptions
func formatRelOptions(opts []string) string {
	parts := make([]string, 0, len(opts))
	for _, opt := range opts {
		name, value, _ := strings.Cut(opt, "=")
		parts = append(parts, name+"="+relOptionValueSQL(value))
	}
	return strings.Join(parts, ", ")
}

func relOptionValueSQL(value string) string {
	if value != "" && quoteIdentifier(value) == value {
		return value
	}
	return quoteLiteral(value)
}

// relOptionsAlterClauses returns the RESET and SET lists that turn the stored
// options from into to, either empty when nothing changes.
func relOptionsAlterClauses(from, to []string) (reset, set string) {
	values := func(opts []string) map[string]string {
		m := make(map[string]string, len(opts))
		for _, opt := range opts {
			name, value, _ := strings.Cut(opt, "=")
			m[name] = value
		}
		return m
	}
	fromValues, toValues := values(from), values(to)
	var resets, sets []string
	for _, opt := range from {
		name, _, _ := strings.Cut(opt, "=")
		if _, ok := toValues[name]; !ok {
			resets = append(resets, name)
		}
	}
	for _, opt := range to {
		name, value, _ := strings.Cut(opt, "=")
		if old, ok := fromValues[name]; !ok || old != value {
			sets = append(sets, name+"="+relOptionValueSQL(value))
		}
	}
	return strings.Join(resets, ", "), strings.Join(sets, ", ")
}

// relOptionsEqual reports whether two stored option lists set the same
// parameters to the same values, in any order.
func relOptionsEqual(a, b []string) bool {
	reset, set := relOptionsAlterClauses(a, b)
	return reset == "" && set == ""
}
