package catalog

import (
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// defineTextSearchObject runs CREATE TEXT SEARCH PARSER, TEMPLATE,
// DICTIONARY or CONFIGURATION: the schema it creates in, then its
// parameters in order, then the object, which the unique index on name and
// schema refuses when the name is taken (23505).
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSParser, DefineTSTemplate, DefineTSDictionary, DefineTSConfiguration
func (c *Catalog) defineTextSearchObject(stmt *nodes.DefineStmt) error {
	schemaName, name := qualifiedName(stmt.Defnames)
	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}
	var params []*nodes.DefElem
	if stmt.Definition != nil {
		for _, item := range stmt.Definition.Items {
			if de, ok := item.(*nodes.DefElem); ok {
				params = append(params, de)
			}
		}
	}
	o := &nsObject{kind: stmt.Kind, Namespace: schema.OID, Name: name}
	switch stmt.Kind {
	case nodes.OBJECT_TSPARSER:
		err = c.defineTSParser(o, params)
	case nodes.OBJECT_TSTEMPLATE:
		err = c.defineTSTemplate(o, params)
	case nodes.OBJECT_TSDICTIONARY:
		err = c.defineTSDictionary(o, params)
	case nodes.OBJECT_TSCONFIGURATION:
		err = c.defineTSConfiguration(o, params)
	}
	if err != nil {
		return err
	}
	return c.storeNsObject(o)
}

// tsParserMethods are a parser's support functions by parameter name: the
// arguments each takes after its first, internal, and the type it returns.
//
// pg: src/backend/commands/tsearchcmds.c — get_ts_parser_func
var tsParserMethods = map[string]struct {
	args []uint32
	ret  uint32
}{
	"start":    {[]uint32{INTERNALOID, INT4OID}, INTERNALOID},
	"gettoken": {[]uint32{INTERNALOID, INTERNALOID, INTERNALOID}, INTERNALOID},
	"end":      {[]uint32{INTERNALOID}, VOIDOID},
	"headline": {[]uint32{INTERNALOID, INTERNALOID, TSQUERYOID}, INTERNALOID},
	"lextypes": {[]uint32{INTERNALOID}, INTERNALOID},
}

// defineTSParser reads a parser's parameters: each names a support
// function, which must take the arguments its method does and return its
// type, and start, gettoken, end and lextypes are required. A parser whose
// lextype function is a built-in parser's lists that parser's token types.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSParser
func (c *Catalog) defineTSParser(o *nsObject, params []*nodes.DefElem) error {
	// A method given twice is the last one's.
	methods := map[string]uint32{}
	for _, de := range params {
		m, ok := tsParserMethods[de.Defname]
		if !ok {
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("text search parser parameter %q not recognized", de.Defname)}
		}
		fn, err := c.tsSupportFunc(de, m.args, m.ret)
		if err != nil {
			return err
		}
		methods[de.Defname] = fn
	}
	for _, method := range []string{"start", "gettoken", "end", "lextypes"} {
		if _, ok := methods[method]; !ok {
			return errInvalidObjectDefinition(fmt.Sprintf("text search parser %s method is required", method))
		}
	}
	for _, method := range []string{"start", "gettoken", "end", "headline", "lextypes"} {
		o.funcs = append(o.funcs, methods[method])
	}
	o.lextype = methods["lextypes"]
	if sym := c.internalSymbol(o.lextype); sym != "" {
		for _, p := range c.namedObjects().byOID {
			if p.kind == nodes.OBJECT_TSPARSER && p.builtin && c.internalSymbol(p.lextype) == sym {
				o.tokens = p.tokens
			}
		}
	}
	return nil
}

// internalSymbol returns the C function a routine of pg_catalog's, or one
// in the language internal, runs: what a parser's lextype or a template's
// init method does is the code's, whatever the routine is named. It
// returns "" for another routine.
func (c *Catalog) internalSymbol(fn uint32) string {
	if fn == 0 {
		return ""
	}
	if up := c.userProcs[fn]; up != nil {
		if c.routineLanguageIs(up, internalLanguageOID, "internal") {
			return up.Body
		}
		return ""
	}
	if p := c.procByOID[fn]; p != nil && fn < FirstNormalObjectId {
		if src, ok := builtinProcSrc[fn]; ok {
			return src
		}
		return p.Name
	}
	return ""
}

// defineTSTemplate reads a template's parameters: init, a function of one
// internal argument, and lexize, of four, each returning internal; lexize
// is required.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSTemplate, get_ts_template_func
func (c *Catalog) defineTSTemplate(o *nsObject, params []*nodes.DefElem) error {
	// A method given twice is the last one's.
	var lexize uint32
	hasLexize := false
	for _, de := range params {
		var args []uint32
		switch de.Defname {
		case "init":
			args = []uint32{INTERNALOID}
		case "lexize":
			args = []uint32{INTERNALOID, INTERNALOID, INTERNALOID, INTERNALOID}
		default:
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("text search template parameter %q not recognized", de.Defname)}
		}
		fn, err := c.tsSupportFunc(de, args, INTERNALOID)
		if err != nil {
			return err
		}
		if de.Defname == "init" {
			o.hasInit, o.initFunc = true, fn
		} else {
			hasLexize, lexize = true, fn
		}
	}
	if !hasLexize {
		return errInvalidObjectDefinition("text search template lexize method is required")
	}
	o.funcs = []uint32{o.initFunc, lexize}
	return nil
}

// snowballRoutines are the routines of the snowball template, which initdb
// makes in pg_catalog by SQL and the catalog does not keep, by name: how
// many internal arguments each takes. Each returns internal.
//
// pg: src/backend/snowball/snowball_func.sql.in
var snowballRoutines = map[string]int{"dsnowball_init": 1, "dsnowball_lexize": 4}

// tsSupportFunc looks up the support function a parser's or template's
// parameter names, by the arguments its method takes, and checks what it
// returns. It returns the function's OID, 0 for one the catalog does not
// keep: snowball's, or one that may exist where the catalog's objects are
// not known (nsObjectsUnknown).
//
// pg: src/backend/commands/tsearchcmds.c — get_ts_parser_func, get_ts_template_func (LookupFuncName)
func (c *Catalog) tsSupportFunc(de *nodes.DefElem, args []uint32, ret uint32) (uint32, error) {
	names, err := defGetQualifiedName(de)
	if err != nil {
		return 0, err
	}
	proc, err := c.lookupFuncName(names, args, false)
	if err != nil {
		schemaName, name := qualifiedName(names)
		if n, ok := snowballRoutines[name]; ok && len(args) == n && ret == INTERNALOID && missingObject(err) &&
			(schemaName == "" || schemaName == "pg_catalog") && !slices.ContainsFunc(args, func(t uint32) bool { return t != INTERNALOID }) {
			return 0, nil
		}
		if missingObject(err) && c.nsObjectsUnknown() {
			return 0, nil
		}
		return 0, err
	}
	if !c.mayReturn(proc, ret) {
		return 0, errInvalidObjectDefinition(fmt.Sprintf("function %s should return type %s",
			c.funcSignatureString(names, nil, args), c.FormatType(ret, -1)))
	}
	return proc.OID, nil
}

// defineTSDictionary reads a dictionary's parameters: TEMPLATE, which is
// required, names its template; any other is an option, which the
// template's init method judges.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSDictionary
func (c *Catalog) defineTSDictionary(o *nsObject, params []*nodes.DefElem) error {
	var tmpl *nsObject
	given := false
	for _, de := range params {
		if de.Defname != "template" {
			o.options = append(o.options, tsOption{name: de.Defname, arg: de.Arg})
			continue
		}
		names, err := defGetQualifiedName(de)
		if err != nil {
			return err
		}
		if tmpl, err = c.lookupNsObjectOrUnknown(nodes.OBJECT_TSTEMPLATE, names); err != nil {
			return err
		}
		given = true
	}
	if !given {
		return errInvalidObjectDefinition("text search template is required")
	}
	if tmpl != nil {
		o.template = tmpl.OID
		if err := c.verifyDictOptions(tmpl, o.options); err != nil {
			return err
		}
	}
	options, err := c.keptDictOptions(o.options)
	if err != nil {
		return err
	}
	o.options = options
	return nil
}

// keptDictOptions returns options as a dictionary keeps them: each value
// written as text, which every option needs (42601), and read back as a
// string, or from 13 as the number it was given as.
//
// pg: src/backend/commands/tsearchcmds.c — serialize_deflist, deserialize_deflist
func (c *Catalog) keptDictOptions(options []tsOption) ([]tsOption, error) {
	out := make([]tsOption, 0, len(options))
	for _, opt := range options {
		switch opt.arg.(type) {
		case *nodes.Integer, *nodes.Float:
			if c.release.dictOptionNumbersKept {
				out = append(out, opt)
				continue
			}
		case *nodes.String:
			out = append(out, opt)
			continue
		}
		text, err := defGetStringValue(&nodes.DefElem{Defname: opt.name, Arg: opt.arg})
		if err != nil {
			return nil, err
		}
		out = append(out, tsOption{name: opt.name, arg: &nodes.String{Str: *text}})
	}
	return out, nil
}

// verifyDictOptions checks a dictionary's options as its template's init
// method does: a template without one takes none. Of the init methods, the
// catalog judges the simple template's, which takes StopWords and Accept,
// a Boolean, once each; it does not look for the stop-word file. It takes
// any options for another, and for a template that may be gone.
//
// pg: src/backend/commands/tsearchcmds.c — verify_dictoptions
// pg: src/backend/tsearch/dict_simple.c — dsimple_init
func (c *Catalog) verifyDictOptions(tmpl *nsObject, options []tsOption) error {
	if c.existenceUncertain(tmpl) {
		return nil
	}
	if !tmpl.hasInit {
		if len(options) > 0 {
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("text search template %q does not accept options", tmpl.Name)}
		}
		return nil
	}
	if c.internalSymbol(tmpl.initFunc) != "dsimple_init" {
		return nil
	}
	seen := map[string]bool{}
	for _, opt := range options {
		de := &nodes.DefElem{Defname: opt.name, Arg: opt.arg}
		switch opt.name {
		case "stopwords":
			if seen[opt.name] {
				return errInvalidParameterValue("multiple StopWords parameters")
			}
			if _, err := defGetStringValue(de); err != nil {
				return err
			}
		case "accept":
			if seen[opt.name] {
				return errInvalidParameterValue("multiple Accept parameters")
			}
			if _, err := defGetBoolean(de); err != nil {
				return err
			}
		default:
			return errInvalidParameterValue(fmt.Sprintf("unrecognized simple dictionary parameter: %q", opt.name))
		}
		seen[opt.name] = true
	}
	return nil
}

// defineTSConfiguration reads a configuration's parameters: PARSER names
// its parser, or COPY a configuration whose parser and map it takes; one
// of them is required, and not both.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSConfiguration
func (c *Catalog) defineTSConfiguration(o *nsObject, params []*nodes.DefElem) error {
	var prs, src *nsObject
	prsGiven, srcGiven := false, false
	for _, de := range params {
		var kind nodes.ObjectType
		switch de.Defname {
		case "parser":
			kind = nodes.OBJECT_TSPARSER
		case "copy":
			kind = nodes.OBJECT_TSCONFIGURATION
		default:
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("text search configuration parameter %q not recognized", de.Defname)}
		}
		names, err := defGetQualifiedName(de)
		if err != nil {
			return err
		}
		found, err := c.lookupNsObjectOrUnknown(kind, names)
		if err != nil {
			return err
		}
		if kind == nodes.OBJECT_TSPARSER {
			prs, prsGiven = found, true
		} else {
			src, srcGiven = found, true
		}
	}
	if prsGiven && srcGiven {
		return &Error{Code: CodeSyntaxError, Message: "cannot specify both PARSER and COPY options"}
	}
	switch {
	case srcGiven:
		// A copy of a configuration that may be gone, or whose map may
		// differ, has a parser and map the catalog does not know.
		if src == nil || c.existenceUncertain(src) {
			o.mapUnknown = true
			return nil
		}
		o.parser = src.parser
		o.mappings = slices.Clone(src.mappings)
		o.mapUnknown = !c.mapKnown(src)
	case prsGiven:
		if prs != nil {
			o.parser = prs.OID
		}
	default:
		return errInvalidObjectDefinition("text search parser is required")
	}
	return nil
}

// alterTSDictionary runs ALTER TEXT SEARCH DICTIONARY: each option given
// replaces the dictionary's of its name, or removes it when given no
// value, and the template's init method then judges the options.
//
// pg: src/backend/commands/tsearchcmds.c — AlterTSDictionary
func (c *Catalog) alterTSDictionary(stmt *nodes.AlterTSDictionaryStmt) error {
	d, err := c.lookupNsObjectOrUnknown(nodes.OBJECT_TSDICTIONARY, stmt.Dictname)
	if err != nil || d == nil {
		return err
	}
	options := slices.Clone(d.options)
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			options = slices.DeleteFunc(options, func(opt tsOption) bool { return opt.name == de.Defname })
			if de.Arg != nil {
				options = append(options, tsOption{name: de.Defname, arg: de.Arg})
			}
		}
	}
	if tmpl := c.namedObjects().byOID[d.template]; tmpl != nil && !c.existenceUncertain(d) {
		if err := c.verifyDictOptions(tmpl, options); err != nil {
			return err
		}
	}
	if d.options, err = c.keptDictOptions(options); err != nil {
		return err
	}
	return nil
}

// alterTSConfiguration runs ALTER TEXT SEARCH CONFIGURATION ... MAPPING.
// The configuration is looked up allowing it to be missing, then refused
// as not existing, so a missing schema there is 42704. The token types
// named must be its parser's (22023), each named once; then each
// dictionary is looked up strictly, so a missing schema there is 3F000.
//
//   - ADD MAPPING maps each token type to the dictionaries in order, which
//     the unique index on configuration, token type and position refuses
//     for one mapped already (23505); ALTER MAPPING FOR replaces their
//     maps.
//   - ALTER MAPPING [FOR ...] REPLACE puts the second dictionary where the
//     first is, in the maps of the token types named or of all.
//   - DROP MAPPING removes the maps of the token types named, refusing one
//     not mapped unless IF EXISTS.
//
// Where the catalog does not know the configuration's parser or map (one
// initdb made, on a snapshot, or a copy of one), it refuses none of these
// for the token types or the map.
//
// pg: src/backend/commands/tsearchcmds.c — AlterTSConfiguration, GetTSConfigTuple, getTokenTypes, MakeConfigurationMapping, DropConfigurationMapping
func (c *Catalog) alterTSConfiguration(stmt *nodes.AlterTSConfigurationStmt) error {
	cfg, err := c.lookupNsObject(nodes.OBJECT_TSCONFIGURATION, stmt.Cfgname)
	if err != nil {
		if !c.nsObjectMayExist(err) {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("text search configuration %q does not exist", nameListToString(stmt.Cfgname))}
		}
		cfg = nil
	}
	tokens, err := c.tsTokenTypes(cfg, stmt.Tokentype)
	if err != nil {
		return err
	}
	if stmt.Dicts != nil {
		var dicts []uint32
		for _, item := range stmt.Dicts.Items {
			names, ok := item.(*nodes.List)
			if !ok {
				continue
			}
			d, err := c.lookupNsObjectOrUnknown(nodes.OBJECT_TSDICTIONARY, names)
			if err != nil {
				return err
			}
			var oid uint32
			if d != nil {
				oid = d.OID
			}
			dicts = append(dicts, oid)
		}
		if cfg == nil {
			return nil
		}
		return c.makeConfigurationMapping(stmt, cfg, tokens, dicts)
	}
	if cfg == nil || stmt.Tokentype == nil {
		return nil
	}
	mappings := cfg.mappings
	for _, tok := range tokens {
		n := len(mappings)
		mappings = slices.DeleteFunc(slices.Clone(mappings), func(m tsMapping) bool { return m.token == tok })
		if len(mappings) == n {
			switch {
			case stmt.MissingOk:
				c.addWarning(CodeWarningSkip, fmt.Sprintf("mapping for token type %q does not exist, skipping", tok))
			case c.mapKnown(cfg):
				return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("mapping for token type %q does not exist", tok)}
			}
		}
	}
	cfg.mappings = mappings
	return nil
}

// tsTokenTypes returns the token types a mapping statement names, each
// once, as a configuration's parser lists them, refusing one it does not
// (22023). Where the catalog does not know the parser's token types it
// takes any.
//
// pg: src/backend/commands/tsearchcmds.c — getTokenTypes
func (c *Catalog) tsTokenTypes(cfg *nsObject, names *nodes.List) ([]string, error) {
	var known []tsToken
	if cfg != nil && !c.existenceUncertain(cfg) {
		if prs := c.namedObjects().byOID[cfg.parser]; prs != nil && !c.existenceUncertain(prs) {
			known = prs.tokens
		}
	}
	var out []string
	if names == nil {
		return out, nil
	}
	for _, item := range names.Items {
		name := stringVal(item)
		if slices.Contains(out, name) {
			continue
		}
		if known != nil && !slices.ContainsFunc(known, func(t tsToken) bool { return t.alias == name }) {
			return nil, errInvalidParameterValue(fmt.Sprintf("token type %q does not exist", name))
		}
		out = append(out, name)
	}
	return out, nil
}

// makeConfigurationMapping runs ADD and ALTER MAPPING on cfg, whose token
// types and dictionaries (0 for one the catalog does not hold) the
// statement named.
//
// pg: src/backend/commands/tsearchcmds.c — MakeConfigurationMapping
func (c *Catalog) makeConfigurationMapping(stmt *nodes.AlterTSConfigurationStmt, cfg *nsObject, tokens []string, dicts []uint32) error {
	mappings := slices.Clone(cfg.mappings)
	if stmt.Replace {
		if len(dicts) != 2 {
			return nil
		}
		for i, m := range mappings {
			if (len(tokens) == 0 || slices.Contains(tokens, m.token)) && m.dict == dicts[0] {
				if dicts[0] == 0 {
					// A dictionary the catalog does not hold may be any.
					cfg.mapUnknown = true
					continue
				}
				mappings[i].dict, mappings[i].stated = dicts[1], true
			}
		}
		cfg.mappings = mappings
		return nil
	}
	if stmt.Override {
		mappings = slices.DeleteFunc(mappings, func(m tsMapping) bool { return slices.Contains(tokens, m.token) })
	}
	for _, tok := range tokens {
		for j, dict := range dicts {
			m := tsMapping{token: tok, seq: j + 1, dict: dict, stated: true}
			if k := slices.IndexFunc(mappings, func(m tsMapping) bool { return m.token == tok && m.seq == j+1 }); k >= 0 {
				if c.mapKnown(cfg) || mappings[k].stated {
					return &Error{Code: CodeUniqueViolation, Message: `duplicate key value violates unique constraint "pg_ts_config_map_index"`}
				}
				// The row the catalog holds was gone, as the statement
				// takes its place.
				mappings[k] = m
				continue
			}
			mappings = append(mappings, m)
		}
	}
	cfg.mappings = mappings
	return nil
}
