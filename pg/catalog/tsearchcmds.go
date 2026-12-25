package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/pg/ast"
)

// alterTSConfiguration checks ALTER TEXT SEARCH CONFIGURATION ... MAPPING.
// The catalog keeps no text search configuration or dictionary, so it
// checks the schemas the names give. The configuration is looked up
// allowing it to be missing, then refused as not existing, so a missing
// schema there is 42704; each dictionary is looked up strictly, so a
// missing schema there is 3F000. IF EXISTS of DROP MAPPING lets a mapping
// be missing, not the configuration.
//
// pg: src/backend/commands/tsearchcmds.c — AlterTSConfiguration, GetTSConfigTuple, MakeConfigurationMapping
// pg: src/backend/catalog/namespace.c — get_ts_config_oid, get_ts_dict_oid
func (c *Catalog) alterTSConfiguration(stmt *nodes.AlterTSConfigurationStmt) error {
	if err := c.checkUnkeptObjectSchema(stmt.Cfgname); err != nil {
		if missingObject(err) {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("text search configuration \"%s\" does not exist", nameListToString(stmt.Cfgname))}
		}
		return err
	}
	if stmt.Dicts != nil {
		for _, dict := range stmt.Dicts.Items {
			if err := c.checkUnkeptObjectSchema(dict); err != nil {
				return err
			}
		}
	}
	return nil
}

// defineTextSearchObject checks CREATE TEXT SEARCH PARSER, TEMPLATE,
// DICTIONARY or CONFIGURATION. The catalog keeps none of these objects, so
// it makes PostgreSQL's checks of what the statement gives and of what the
// catalog does keep: the schema it creates in, each parameter's name and
// value, the support functions it names, the parameters required, and the
// schema of a template, parser or configuration it names. Whether the
// object exists already, and whether a template, parser or configuration
// it names exists, it cannot tell; nor, the template being unknown, whether
// a dictionary's options suit it.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSParser, DefineTSTemplate, DefineTSDictionary, DefineTSConfiguration
func (c *Catalog) defineTextSearchObject(stmt *nodes.DefineStmt) error {
	schemaName, _ := qualifiedName(stmt.Defnames)
	if _, err := c.creationSchema(schemaName); err != nil {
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
	switch stmt.Kind {
	case nodes.OBJECT_TSPARSER:
		return c.defineTSParser(params)
	case nodes.OBJECT_TSTEMPLATE:
		return c.defineTSTemplate(params)
	case nodes.OBJECT_TSDICTIONARY:
		return c.defineTSDictionary(params)
	case nodes.OBJECT_TSCONFIGURATION:
		return c.defineTSConfiguration(params)
	}
	return nil
}

// defineTSParser checks a parser's parameters: each names its support
// function, which must take the arguments and return the type its method
// does, and start, gettoken, end and lextypes are required.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSParser, get_ts_parser_func
func (c *Catalog) defineTSParser(params []*nodes.DefElem) error {
	seen := make(map[string]bool)
	for _, de := range params {
		var args []uint32
		ret := INTERNALOID
		switch de.Defname {
		case "start":
			args = []uint32{INTERNALOID, INT4OID}
		case "gettoken":
			args = []uint32{INTERNALOID, INTERNALOID, INTERNALOID}
		case "end":
			args, ret = []uint32{INTERNALOID}, VOIDOID
		case "headline":
			args = []uint32{INTERNALOID, INTERNALOID, TSQUERYOID}
		case "lextypes":
			args = []uint32{INTERNALOID}
		default:
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("text search parser parameter \"%s\" not recognized", de.Defname)}
		}
		if err := c.checkTSSupportFunc(de, args, ret); err != nil {
			return err
		}
		seen[de.Defname] = true
	}
	for _, method := range []string{"start", "gettoken", "end", "lextypes"} {
		if !seen[method] {
			return errInvalidObjectDefinition(fmt.Sprintf("text search parser %s method is required", method))
		}
	}
	return nil
}

// defineTSTemplate checks a template's parameters: init, a function of
// one internal argument, and lexize, of four, each returning internal;
// lexize is required.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSTemplate, get_ts_template_func
func (c *Catalog) defineTSTemplate(params []*nodes.DefElem) error {
	hasLexize := false
	for _, de := range params {
		var args []uint32
		switch de.Defname {
		case "init":
			args = []uint32{INTERNALOID}
		case "lexize":
			args = []uint32{INTERNALOID, INTERNALOID, INTERNALOID, INTERNALOID}
			hasLexize = true
		default:
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("text search template parameter \"%s\" not recognized", de.Defname)}
		}
		if err := c.checkTSSupportFunc(de, args, INTERNALOID); err != nil {
			return err
		}
	}
	if !hasLexize {
		return errInvalidObjectDefinition("text search template lexize method is required")
	}
	return nil
}

// checkTSSupportFunc looks up the support function a parser's or a
// template's parameter names, by the arguments its method takes, and checks
// what it returns.
//
// pg: src/backend/commands/tsearchcmds.c — get_ts_parser_func, get_ts_template_func
func (c *Catalog) checkTSSupportFunc(de *nodes.DefElem, args []uint32, ret uint32) error {
	names, err := defGetQualifiedName(de)
	if err != nil {
		return err
	}
	proc, err := c.lookupFuncName(names, args, false)
	if err != nil {
		return err
	}
	if !c.mayReturn(proc, ret) {
		return errInvalidObjectDefinition(fmt.Sprintf("function %s should return type %s",
			c.funcSignatureString(names, nil, args), c.FormatType(ret, -1)))
	}
	return nil
}

// defineTSDictionary checks a dictionary's parameters: the template, a
// name whose schema must exist, is required; any other parameter is an
// option for the template's init method, which the catalog, not knowing
// the template, does not judge.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSDictionary
// pg: src/backend/catalog/namespace.c — get_ts_template_oid
func (c *Catalog) defineTSDictionary(params []*nodes.DefElem) error {
	hasTemplate := false
	for _, de := range params {
		if de.Defname != "template" {
			continue
		}
		names, err := defGetQualifiedName(de)
		if err != nil {
			return err
		}
		if err := c.checkUnkeptObjectSchema(names); err != nil {
			return err
		}
		hasTemplate = true
	}
	if !hasTemplate {
		return errInvalidObjectDefinition("text search template is required")
	}
	return nil
}

// defineTSConfiguration checks a configuration's parameters: a parser or
// a configuration to copy, names whose schemas must exist, one of which is
// required and not both.
//
// pg: src/backend/commands/tsearchcmds.c — DefineTSConfiguration
// pg: src/backend/catalog/namespace.c — get_ts_parser_oid, get_ts_config_oid
func (c *Catalog) defineTSConfiguration(params []*nodes.DefElem) error {
	hasParser, hasCopy := false, false
	for _, de := range params {
		switch de.Defname {
		case "parser":
			hasParser = true
		case "copy":
			hasCopy = true
		default:
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("text search configuration parameter \"%s\" not recognized", de.Defname)}
		}
		names, err := defGetQualifiedName(de)
		if err != nil {
			return err
		}
		if err := c.checkUnkeptObjectSchema(names); err != nil {
			return err
		}
	}
	if hasParser && hasCopy {
		return &Error{Code: CodeSyntaxError, Message: "cannot specify both PARSER and COPY options"}
	}
	if !hasParser && !hasCopy {
		return errInvalidObjectDefinition("text search parser is required")
	}
	return nil
}
