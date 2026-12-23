package catalog

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	nodes "github.com/bytebase/omni/pg/ast"
)

// gucSettingsTSV holds each release's configuration parameters as a server
// of the pinned image answers them, one line a run of releases with the same
// answer: the releases, the name as PostgreSQL spells it, its type, context,
// unit, minimum and maximum, whether SET takes a list for it (list, or quote
// when it quotes each element as an identifier), an enum's accepted
// spellings (spelling>shown where SHOW writes another), and the value SHOW
// gives on a stock server. TestConfigurationParameters writes it from
// pg_settings, with the parameters it hides (GUC_NO_SHOW_ALL) named in the
// query, and checks it against its tape.
//
//go:embed guc_settings.tsv
var gucSettingsTSV string

type gucType byte

const (
	gucBool gucType = iota
	gucInt
	gucReal
	gucString
	gucEnum
)

// gucContext is when a parameter may be set (pg_settings.context).
type gucContext byte

const (
	gucInternal gucContext = iota
	gucPostmaster
	gucSighup
	gucSuperuserBackend
	gucBackend
	gucSuperuser
	gucUser
)

// gucUnit is the base unit of an integer or real parameter.
type gucUnit byte

const (
	gucNoUnit gucUnit = iota
	gucUnitBytes
	gucUnitKB
	gucUnitMB
	gucUnitBlocks // 8kB, a block or a WAL block: both are 8192 bytes
	gucUnitMS
	gucUnitS
	gucUnitMin
)

// gucUnitNames are how pg_settings names each unit, and how a range error
// writes it (get_config_unit_name).
var gucUnitNames = map[string]gucUnit{"": gucNoUnit, "B": gucUnitBytes, "kB": gucUnitKB, "MB": gucUnitMB, "8kB": gucUnitBlocks, "ms": gucUnitMS, "s": gucUnitS, "min": gucUnitMin}

func (u gucUnit) memory() bool { return u >= gucUnitBytes && u <= gucUnitBlocks }

func (u gucUnit) String() string {
	for name, unit := range gucUnitNames {
		if unit == u {
			return name
		}
	}
	return ""
}

// gucSetting is one configuration parameter of a release.
type gucSetting struct {
	name      string // as PostgreSQL spells it: DateStyle
	typ       gucType
	context   gucContext
	unit      gucUnit
	min, max  float64
	list      bool              // GUC_LIST_INPUT: SET takes a list
	quote     bool              // GUC_LIST_QUOTE: and quotes each element
	spellings map[string]string // an enum's accepted spellings, lowercased, and what SHOW writes for each
	stock     string            // SHOW's value on a stock server
}

// gucSettings are a release's configuration parameters, by lowercased name.
type gucSettings map[string]*gucSetting

// gucOldNames are names PostgreSQL still takes for a parameter it renamed
// (map_old_guc_names): 18 renamed ssl_ecdh_curve, which 12 to 17 still have.
//
// pg: src/backend/utils/misc/guc.c — map_old_guc_names
var gucOldNames = map[string]string{"sort_mem": "work_mem", "vacuum_mem": "maintenance_work_mem", "ssl_ecdh_curve": "ssl_groups"}

// lookup finds the parameter a SET names, as find_option does: by name
// without regard to case, or by a name the parameter had before.
func (g gucSettings) lookup(name string) *gucSetting {
	key := gucKey(name)
	if s := g[key]; s != nil {
		return s
	}
	return g[gucOldNames[key]]
}

// gucKey folds a name's ASCII letters to lower case, as guc_name_compare
// and pg_strcasecmp compare.
func gucKey(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, name)
}

var gucSettingsByRelease sync.Map // release number → func() gucSettings

// gucSettingsOf returns a reader of release's line of guc_settings.tsv.
func gucSettingsOf(release int) func() gucSettings {
	f, _ := gucSettingsByRelease.LoadOrStore(release, sync.OnceValue(func() gucSettings { return readGUCSettings(release) }))
	return f.(func() gucSettings)
}

func readGUCSettings(release int) gucSettings {
	out := gucSettings{}
	for _, line := range strings.Split(gucSettingsTSV, "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 10 {
			panic(fmt.Sprintf("guc_settings.tsv: %q has %d fields", line, len(f)))
		}
		from, to, ok := strings.Cut(f[0], "-")
		if !ok {
			to = from
		}
		if lo, hi := atoiOrPanic(from), atoiOrPanic(to); release < lo || release > hi {
			continue
		}
		s := &gucSetting{name: f[1], list: f[7] != "", quote: f[7] == "quote", stock: f[9]}
		switch f[2] {
		case "bool":
			s.typ = gucBool
		case "integer":
			s.typ = gucInt
		case "real":
			s.typ = gucReal
		case "string":
			s.typ = gucString
		case "enum":
			s.typ = gucEnum
		default:
			panic("guc_settings.tsv: type " + f[2])
		}
		switch f[3] {
		case "internal":
			s.context = gucInternal
		case "postmaster":
			s.context = gucPostmaster
		case "sighup":
			s.context = gucSighup
		case "superuser-backend":
			s.context = gucSuperuserBackend
		case "backend":
			s.context = gucBackend
		case "superuser":
			s.context = gucSuperuser
		case "user":
			s.context = gucUser
		default:
			panic("guc_settings.tsv: context " + f[3])
		}
		unit, ok := gucUnitNames[f[4]]
		if !ok {
			panic("guc_settings.tsv: unit " + f[4])
		}
		s.unit = unit
		if s.typ == gucInt || s.typ == gucReal {
			s.min, s.max = gucBound(f[5]), gucBound(f[6])
		}
		if s.typ == gucEnum {
			s.spellings = map[string]string{}
			for _, v := range strings.Split(f[8], ",") {
				spelling, shown, ok := strings.Cut(v, ">")
				if !ok {
					shown = spelling
				}
				s.spellings[gucKey(spelling)] = shown
			}
		}
		out[gucKey(s.name)] = s
	}
	return out
}

func atoiOrPanic(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic("guc_settings.tsv: release " + s)
	}
	return n
}

// gucBound reads a minimum or maximum as pg_settings writes it, with %g,
// which writes DBL_MAX as 1.79769e+308.
func gucBound(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("guc_settings.tsv: bound " + s)
	}
	if formatG(v) == formatG(math.MaxFloat64) {
		return math.MaxFloat64
	}
	if formatG(v) == formatG(-math.MaxFloat64) {
		return -math.MaxFloat64
	}
	return v
}

// gucConnectionSettings are the parameters whose value on a server depends
// on the connection rather than on the server's configuration: what the
// client sent when it connected (application_name, client_encoding), who it
// connected as, and the socket's TCP settings, which SHOW reads from the
// socket. A catalog does not know them, so SET ... FROM CURRENT cannot
// freeze one that the session has not set.
var gucConnectionSettings = map[string]bool{
	"application_name":        true,
	"client_encoding":         true,
	"is_superuser":            true,
	"role":                    true,
	"session_authorization":   true,
	"tcp_keepalives_count":    true,
	"tcp_keepalives_idle":     true,
	"tcp_keepalives_interval": true,
	"tcp_user_timeout":        true,
}

// gucTransactionDefaults are the parameters a transaction takes from another
// when it starts: its isolation, read-only and deferrable modes. A session
// that sets either of a pair leaves the transaction's value unknown, since
// the catalog does not see where a transaction starts.
//
// pg: src/backend/access/transam/xact.c — StartTransaction
var gucTransactionDefaults = map[string]string{
	"transaction_isolation":  "default_transaction_isolation",
	"transaction_read_only":  "default_transaction_read_only",
	"transaction_deferrable": "default_transaction_deferrable",
}

// gucShownAsStock are the parameters SHOW writes the same for whatever value
// they hold: show_random_seed writes unavailable for seed.
//
// pg: src/backend/commands/variable.c — show_random_seed
var gucShownAsStock = map[string]bool{"seed": true}

// errUnrecognizedSetting refuses a parameter the release does not have.
func errUnrecognizedSetting(name string) error {
	return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("unrecognized configuration parameter %q", name)}
}

// checkContext refuses a parameter that a superuser's SET cannot change in
// a session, as set_config_option does before it reads the value.
//
// pg: src/backend/utils/misc/guc.c — set_config_with_handle
func (s *gucSetting) checkContext() error {
	var format string
	switch s.context {
	case gucInternal:
		format = "parameter %q cannot be changed"
	case gucPostmaster:
		format = "parameter %q cannot be changed without restarting the server"
	case gucSighup:
		format = "parameter %q cannot be changed now"
	case gucSuperuserBackend, gucBackend:
		format = "parameter %q cannot be set after connection start"
	default:
		return nil
	}
	return &Error{Code: CodeCantChangeRuntimeParam, Message: fmt.Sprintf(format, s.name)}
}

// parse reads value as the parameter's type and returns what SHOW writes
// for it, or refuses it as parse_and_validate_value does. A string is taken
// as written: the check hooks that refuse or rewrite some are not modeled.
//
// pg: src/backend/utils/misc/guc.c — parse_and_validate_value
func (s *gucSetting) parse(value string) (string, error) {
	invalid := func() error {
		return errInvalidParameterValue(fmt.Sprintf("invalid value for parameter %q: %q", s.name, value))
	}
	switch s.typ {
	case gucBool:
		b, ok := parsePGBool(value)
		if !ok {
			return "", errInvalidParameterValue(fmt.Sprintf("parameter %q requires a Boolean value", s.name))
		}
		if b {
			return "on", nil
		}
		return "off", nil
	case gucInt:
		v, ok := parseGUCInt(value, s.unit)
		if !ok {
			return "", invalid()
		}
		if float64(v) < s.min || float64(v) > s.max {
			unit, space := s.unit.String(), ""
			if unit != "" {
				space = " "
			}
			return "", errInvalidParameterValue(fmt.Sprintf("%d%s%s is outside the valid range for parameter %q (%d%s%s .. %d%s%s)",
				v, space, unit, s.name, int64(s.min), space, unit, int64(s.max), space, unit))
		}
		return showGUCInt(int64(v), s.unit), nil
	case gucReal:
		v, ok := parseGUCReal(value, s.unit)
		if !ok {
			return "", invalid()
		}
		if v < s.min || v > s.max {
			unit, space := s.unit.String(), ""
			if unit != "" {
				space = " "
			}
			return "", errInvalidParameterValue(fmt.Sprintf("%s%s%s is outside the valid range for parameter %q (%s%s%s .. %s%s%s)",
				formatG(v), space, unit, s.name, formatG(s.min), space, unit, formatG(s.max), space, unit))
		}
		return showGUCReal(v, s.unit), nil
	case gucEnum:
		shown, ok := s.spellings[gucKey(value)]
		if !ok {
			return "", invalid()
		}
		return shown, nil
	}
	return value, nil
}

// parseGUCInt is parse_int: an integer in C's notation (a 0x or 0 prefix
// reads it in hex or octal) or a fraction, then a unit of the parameter's
// kind, rounded to the nearest integer of its base unit.
//
// pg: src/backend/utils/misc/guc.c — parse_int
func parseGUCInt(value string, unit gucUnit) (int32, bool) {
	n, end, erange := cStrtol(value)
	val := float64(n)
	if end < len(value) && (value[end] == '.' || value[end] == 'e' || value[end] == 'E') || erange {
		val, end, erange = cStrtod(value)
	}
	if end == 0 || erange || math.IsNaN(val) {
		return 0, false
	}
	val, ok := gucUnitSuffix(val, value[end:], unit)
	if !ok {
		return 0, false
	}
	val = math.RoundToEven(val)
	if val > math.MaxInt32 || val < math.MinInt32 {
		return 0, false
	}
	return int32(val), true
}

// parseGUCReal is parse_real: a number as strtod reads it, then a unit.
//
// pg: src/backend/utils/misc/guc.c — parse_real
func parseGUCReal(value string, unit gucUnit) (float64, bool) {
	val, end, erange := cStrtod(value)
	if end == 0 || erange || math.IsNaN(val) {
		return 0, false
	}
	return gucUnitSuffix(val, value[end:], unit)
}

// gucUnitSuffix converts val by the unit rest names, after any space, as
// convert_to_base_unit does: a unit of three letters at most, written as
// the table writes it, then nothing but space. A fraction of a unit is
// rounded to the next smaller unit.
//
// pg: src/backend/utils/misc/guc.c — convert_to_base_unit
func gucUnitSuffix(val float64, rest string, unit gucUnit) (float64, bool) {
	const cSpace = " \t\n\v\f\r" // isCSpace
	rest = strings.TrimLeft(rest, cSpace)
	if rest == "" {
		return val, true
	}
	if unit == gucNoUnit {
		return 0, false
	}
	name := rest
	if i := strings.IndexAny(name, cSpace); i >= 0 {
		name = name[:i]
	}
	if len(name) > 3 {
		name = name[:3]
	}
	if strings.TrimLeft(rest[len(name):], cSpace) != "" {
		return 0, false
	}
	table := gucUnitTable(unit)
	for i, u := range table {
		if u.name == name {
			v := val * u.multiplier
			if i+1 < len(table) {
				next := table[i+1].multiplier
				v = math.RoundToEven(v/next) * next
			}
			return v, true
		}
	}
	return 0, false
}

type gucUnitConversion struct {
	name       string
	multiplier float64
}

// gucUnitTable is the conversions to a base unit, from the largest unit to
// the smallest.
//
// pg: src/backend/utils/misc/guc.c — memory_unit_conversion_table, time_unit_conversion_table
func gucUnitTable(base gucUnit) []gucUnitConversion {
	memory := func(bytes float64) []gucUnitConversion {
		// Every multiplier is a power of two, so dividing by the base
		// unit's bytes gives PostgreSQL's constant exactly.
		return []gucUnitConversion{
			{"TB", 1024.0 * 1024 * 1024 * 1024 / bytes},
			{"GB", 1024.0 * 1024 * 1024 / bytes},
			{"MB", 1024.0 * 1024 / bytes},
			{"kB", 1024.0 / bytes},
			{"B", 1.0 / bytes},
		}
	}
	switch base {
	case gucUnitBytes:
		return memory(1)
	case gucUnitKB:
		return memory(1024)
	case gucUnitMB:
		return memory(1024 * 1024)
	case gucUnitBlocks:
		return memory(8192)
	case gucUnitMS:
		return []gucUnitConversion{{"d", 1000 * 60 * 60 * 24}, {"h", 1000 * 60 * 60}, {"min", 1000 * 60}, {"s", 1000}, {"ms", 1}, {"us", 1.0 / 1000}}
	case gucUnitS:
		return []gucUnitConversion{{"d", 60 * 60 * 24}, {"h", 60 * 60}, {"min", 60}, {"s", 1}, {"ms", 1.0 / 1000}, {"us", 1.0 / (1000 * 1000)}}
	case gucUnitMin:
		return []gucUnitConversion{{"d", 60 * 24}, {"h", 60}, {"min", 1}, {"s", 1.0 / 60}, {"ms", 1.0 / (1000 * 60)}, {"us", 1.0 / (1000 * 1000 * 60)}}
	}
	return nil
}

// showGUCInt writes an integer as SHOW does: a positive value in the
// largest unit that divides it.
//
// pg: src/backend/utils/misc/guc.c — convert_int_from_base_unit
func showGUCInt(v int64, unit gucUnit) string {
	if v <= 0 || unit == gucNoUnit {
		return strconv.FormatInt(v, 10)
	}
	for _, u := range gucUnitTable(unit) {
		if u.multiplier <= 1 || v%int64(u.multiplier) == 0 {
			return strconv.FormatInt(int64(math.RoundToEven(float64(v)/u.multiplier)), 10) + u.name
		}
	}
	return strconv.FormatInt(v, 10)
}

// showGUCReal writes a real as SHOW does, with %g: a positive value in the
// largest unit that gives a whole number, or else the smallest.
//
// pg: src/backend/utils/misc/guc.c — convert_real_from_base_unit
func showGUCReal(v float64, unit gucUnit) string {
	if v <= 0 || unit == gucNoUnit {
		return formatG(v)
	}
	var shown float64
	var name string
	for _, u := range gucUnitTable(unit) {
		shown, name = v/u.multiplier, u.name
		if shown > 0 && math.Abs(math.RoundToEven(shown)/shown-1) <= 1e-8 {
			break
		}
	}
	return formatG(shown) + name
}

// formatG is C's %g.
func formatG(v float64) string {
	return strconv.FormatFloat(v, 'g', 6, 64)
}

// flattenGUCArgs writes the arguments of SET as one value, as
// flatten_set_variable_args does: only a list parameter takes more than one,
// joined with ", ", and one that quotes its elements writes each string as
// an identifier. ok is false for an argument it cannot write as PostgreSQL
// would, an interval of SET TIME ZONE.
//
// pg: src/backend/utils/misc/guc_funcs.c — flatten_set_variable_args
func flattenGUCArgs(name string, s *gucSetting, args *nodes.List) (value string, ok bool, err error) {
	if args == nil || len(args.Items) == 0 {
		return "", false, nil
	}
	if (s == nil || !s.list) && len(args.Items) != 1 {
		return "", false, errInvalidParameterValue(fmt.Sprintf("SET %s takes only one argument", name))
	}
	parts := make([]string, 0, len(args.Items))
	for _, item := range args.Items {
		if ac, isConst := item.(*nodes.A_Const); isConst {
			item = ac.Val
		}
		switch v := item.(type) {
		case *nodes.Integer:
			parts = append(parts, strconv.FormatInt(v.Ival, 10))
		case *nodes.Float:
			parts = append(parts, v.Fval)
		case *nodes.Boolean, *nodes.String:
			str := ""
			if b, isBool := v.(*nodes.Boolean); isBool {
				str = strconv.FormatBool(b.Boolval)
			} else {
				str = v.(*nodes.String).Str
			}
			if s != nil && s.quote {
				str = quoteGUCIdentifier(str)
			}
			parts = append(parts, str)
		default:
			return "", false, nil
		}
	}
	return strings.Join(parts, ", "), true, nil
}

// quoteGUCIdentifier is quote_identifier, which quotes an empty name too.
func quoteGUCIdentifier(name string) string {
	if name == "" {
		return `""`
	}
	return quoteIdentifier(name)
}

// gucValueSQL writes a value SHOW gave as the value of a SET clause, as
// pg_get_functiondef does: a parameter that quotes its list elements as
// each element, a literal, and any other as one literal.
//
// pg: src/backend/utils/adt/ruleutils.c — pg_get_functiondef
func gucValueSQL(s *gucSetting, value string) string {
	if s == nil || !s.quote {
		return quoteLiteral(value)
	}
	elems, ok := splitGUCList(value)
	if !ok || len(elems) == 0 {
		return quoteLiteral(value)
	}
	for i, e := range elems {
		elems[i] = quoteLiteral(e)
	}
	return strings.Join(elems, ", ")
}

// splitGUCList splits a list parameter's value into its elements: separated
// by commas, each trimmed of space, a double-quoted one taken as written.
//
// pg: src/backend/utils/adt/varlena.c — SplitGUCList
func splitGUCList(s string) ([]string, bool) {
	var out []string
	i := 0
	skip := func() {
		for i < len(s) && isCSpace(s[i]) {
			i++
		}
	}
	skip()
	if i == len(s) {
		return nil, true
	}
	for {
		if i == len(s) {
			return nil, false
		}
		var b strings.Builder
		if s[i] == '"' {
			i++
			for {
				j := strings.IndexByte(s[i:], '"')
				if j < 0 {
					return nil, false
				}
				b.WriteString(s[i : i+j])
				i += j + 1
				if i < len(s) && s[i] == '"' {
					b.WriteByte('"')
					i++
					continue
				}
				break
			}
		} else {
			j := i
			for j < len(s) && s[j] != ',' && !isCSpace(s[j]) {
				j++
			}
			if j == i {
				return nil, false
			}
			b.WriteString(s[i:j])
			i = j
		}
		out = append(out, b.String())
		skip()
		if i == len(s) {
			return out, true
		}
		if s[i] != ',' {
			return nil, false
		}
		i++
		skip()
	}
}
