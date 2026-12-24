package catalog

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// procLanguage is a procedural language, a row of pg_language. The catalog
// keeps languages to look them up: they are not schema objects, and Diff,
// SDL and migrations leave them out.
//
// pg: src/include/catalog/pg_language.h
type procLanguage struct {
	OID  uint32
	Name string
	// OwnerName is "" for a language initdb made.
	OwnerName string
	Trusted   bool
	// Handler, Inline and Validator are the routines the language calls, 0
	// for none or for one the catalog does not hold: a routine a release
	// before 13 made from pg_pltemplate, or one of an extension whose
	// script the catalog does not bundle. PL/pgSQL's are plpgsqlRoutineOIDs.
	Handler, Inline, Validator uint32
	// HasInline reports that the language runs a DO block: it has an
	// inline handler, which Inline may not name.
	HasInline bool
}

// The languages initdb makes: internal, c and sql are pinned, and plpgsql
// belongs to the extension plpgsql initdb creates.
//
// pg: src/include/catalog/pg_language.dat
const (
	internalLanguageOID uint32 = 12
	cLanguageOID        uint32 = 13
	sqlLanguageOID      uint32 = 14
	plpgsqlLanguageOID  uint32 = 13668
)

// plpgsqlRoutineOIDs stand for pg_catalog's plpgsql_call_handler(),
// plpgsql_inline_handler(internal) and plpgsql_validator(oid), which the
// catalog does not keep as routines: a language names them as its handler,
// inline handler and validator.
const (
	plpgsqlCallHandlerOID   uint32 = 13664
	plpgsqlInlineHandlerOID uint32 = 13665
	plpgsqlValidatorOID     uint32 = 13666
)

// plpgsqlRoutines are PL/pgSQL's routines in pg_catalog, by name: the types
// they take and the type they return.
var plpgsqlRoutines = map[string]struct {
	oid     uint32
	args    []uint32
	retType uint32
}{
	"plpgsql_call_handler":   {plpgsqlCallHandlerOID, nil, LANGUAGEHANDLEROID},
	"plpgsql_inline_handler": {plpgsqlInlineHandlerOID, []uint32{INTERNALOID}, VOIDOID},
	"plpgsql_validator":      {plpgsqlValidatorOID, []uint32{OIDOID}, VOIDOID},
}

// plTemplate is a row of 12's pg_pltemplate: what a CREATE LANGUAGE of its
// name makes, whatever the statement says.
//
// pg: src/include/catalog/pg_pltemplate.dat (REL_12_22)
type plTemplate struct {
	trusted                    bool
	handler, inline, validator string
	library                    string
}

var plTemplates = map[string]plTemplate{
	"plpgsql":    {true, "plpgsql_call_handler", "plpgsql_inline_handler", "plpgsql_validator", "$libdir/plpgsql"},
	"pltcl":      {true, "pltcl_call_handler", "", "", "$libdir/pltcl"},
	"pltclu":     {false, "pltclu_call_handler", "", "", "$libdir/pltcl"},
	"plperl":     {true, "plperl_call_handler", "plperl_inline_handler", "plperl_validator", "$libdir/plperl"},
	"plperlu":    {false, "plperlu_call_handler", "plperlu_inline_handler", "plperlu_validator", "$libdir/plperl"},
	"plpythonu":  {false, "plpython_call_handler", "plpython_inline_handler", "plpython_validator", "$libdir/plpython2"},
	"plpython2u": {false, "plpython2_call_handler", "plpython2_inline_handler", "plpython2_validator", "$libdir/plpython2"},
	"plpython3u": {false, "plpython3_call_handler", "plpython3_inline_handler", "plpython3_validator", "$libdir/plpython3"},
}

// addBuiltinLanguages registers the languages initdb makes, plpgsql as a
// member of the extension plpgsql.
func (c *Catalog) addBuiltinLanguages() {
	c.languages = map[string]*procLanguage{
		"internal": {OID: internalLanguageOID, Name: "internal"},
		"c":        {OID: cLanguageOID, Name: "c"},
		"sql":      {OID: sqlLanguageOID, Name: "sql", Trusted: true},
	}
	c.addPLpgSQL(plpgsqlLanguageOID, "")
	c.extensionMembers[plpgsqlLanguageOID] = "plpgsql"
}

// addPLpgSQL registers the language plpgsql with PL/pgSQL's routines.
func (c *Catalog) addPLpgSQL(oid uint32, owner string) {
	c.languages["plpgsql"] = &procLanguage{
		OID: oid, Name: "plpgsql", OwnerName: owner, Trusted: true,
		Handler: plpgsqlCallHandlerOID, Inline: plpgsqlInlineHandlerOID, Validator: plpgsqlValidatorOID,
		HasInline: true,
	}
}

// pinned reports whether the language is one initdb pins: internal, c or
// sql, which nothing depends on in pg_depend and nothing drops.
func (l *procLanguage) pinned() bool {
	return l.OID == internalLanguageOID || l.OID == cLanguageOID || l.OID == sqlLanguageOID
}

// validatesPLpgSQL reports whether the language's validator is PL/pgSQL's
// own, which compiles a routine's body when it is created, as it does for
// the language plpgsql under any name.
func (l *procLanguage) validatesPLpgSQL() bool {
	return l != nil && l.Validator == plpgsqlValidatorOID
}

// callsPLpgSQLRoutines reports whether the language names one of
// pg_catalog's PL/pgSQL routines.
func (l *procLanguage) callsPLpgSQLRoutines() bool {
	for _, oid := range []uint32{l.Handler, l.Inline, l.Validator} {
		if oid == plpgsqlCallHandlerOID || oid == plpgsqlInlineHandlerOID || oid == plpgsqlValidatorOID {
			return true
		}
	}
	return false
}

// routineLanguageIs reports whether the routine is written in the language
// of oid, under whatever name that language has now. A routine whose
// language the catalog does not hold, as on a snapshot, is judged by the
// name the language has at initdb.
func (c *Catalog) routineLanguageIs(up *UserProc, oid uint32, initdbName string) bool {
	if l := c.languages[up.Language]; l != nil {
		return l.OID == oid
	}
	return strings.EqualFold(up.Language, initdbName)
}

// writtenInSQL reports whether the routine is written in the built-in
// language sql, which PostgreSQL knows by its OID.
//
// pg: src/backend/optimizer/util/clauses.c — inline_function (SQLlanguageId)
func (c *Catalog) writtenInSQL(up *UserProc) bool {
	return c.routineLanguageIs(up, sqlLanguageOID, "sql")
}

// runsPLpgSQL reports whether calling the routine runs PL/pgSQL: its
// language's call handler is PL/pgSQL's, whatever the language is named.
// A routine whose language the catalog does not hold is judged by the
// name plpgsql.
//
// pg: src/backend/utils/fmgr/fmgr.c — fmgr_info_other_lang
func (c *Catalog) runsPLpgSQL(up *UserProc) bool {
	if l := c.languages[up.Language]; l != nil {
		return l.Handler == plpgsqlCallHandlerOID
	}
	return strings.EqualFold(up.Language, "plpgsql")
}

// extensionsOfLanguageDependents returns, sorted, the extensions outside
// names that hold something written in one of langs, a routine or a
// transform. A cascaded drop of the language reaches it, and PostgreSQL
// drops the extension holding a member it reaches instead of the member.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_EXTENSION)
func (c *Catalog) extensionsOfLanguageDependents(names map[string]bool, langs []*procLanguage) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range langs {
		for _, dep := range c.findNormalDependents('l', l.OID) {
			name := c.extensionMembers[dep.ObjOID]
			if name == "" || names[name] || seen[name] || c.extensionsDropping[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// languagesUnknown reports whether a language the catalog does not hold may
// exist all the same: on a snapshot, which carries none; while an extension
// whose script the catalog does not bundle is installed, which may have
// made any; and in an SDL, which cannot declare one.
func (c *Catalog) languagesUnknown() bool {
	if c.snapshot || c.allowImplicitForeignServer {
		return true
	}
	for _, ext := range c.extensions {
		if ext.OID < FirstNormalObjectId || ext.Name == "plpgsql" {
			continue
		}
		if _, bundled := c.extensionScript(ext.Name); !bundled {
			return true
		}
	}
	return false
}

// lookupLanguage finds the language of a name, as get_language_oid does,
// matching the name exactly. A missing one is refused (42704) unless it may
// exist all the same (languagesUnknown), when the result is nil.
//
// pg: src/backend/commands/proclang.c — get_language_oid
func (c *Catalog) lookupLanguage(name string) (*procLanguage, error) {
	if l := c.languages[name]; l != nil {
		return l, nil
	}
	if c.languagesUnknown() {
		return nil, nil
	}
	return nil, errUndefinedObject("language", name)
}

// languageByOID returns the language of an OID, or nil.
func (c *Catalog) languageByOID(oid uint32) *procLanguage {
	for _, l := range c.languages {
		if l.OID == oid {
			return l
		}
	}
	return nil
}

// sortedLanguages returns the languages for which keep is true, by OID.
func (c *Catalog) sortedLanguages(keep func(*procLanguage) bool) []*procLanguage {
	var out []*procLanguage
	for _, l := range c.languages {
		if keep(l) {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OID < out[j].OID })
	return out
}

// hasPLpgSQLRoutines reports whether pg_catalog holds PL/pgSQL's routines:
// the extension plpgsql's, or ones a release before 13 made from
// pg_pltemplate after that extension was dropped.
func (c *Catalog) hasPLpgSQLRoutines() bool {
	return c.extByName["plpgsql"] != nil || c.plpgsqlRoutinesFree
}

// CreateProceduralLanguage runs CREATE LANGUAGE. Before 13, a name
// pg_pltemplate holds makes that template's language whatever the statement
// says, and one it does not hold needs a HANDLER; from 13, the form without
// HANDLER is CREATE EXTENSION, OR REPLACE making it IF NOT EXISTS.
//
// pg: src/backend/commands/proclang.c — CreateProceduralLanguage
// pg: src/backend/parser/gram.y — CreatePLangStmt
func (c *Catalog) CreateProceduralLanguage(stmt *nodes.CreatePLangStmt) error {
	if c.release.languageTemplates {
		if tmpl, ok := plTemplates[stmt.Plname]; ok {
			return c.createTemplateLanguage(stmt, tmpl)
		}
		if stmt.Plhandler == nil {
			return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf(
				"unsupported language %q\nHint: The supported languages are listed in the pg_pltemplate system catalog.", stmt.Plname)}
		}
	} else if stmt.Plhandler == nil {
		return c.CreateExtension(&nodes.CreateExtensionStmt{Extname: stmt.Plname, IfNotExists: stmt.Replace})
	}

	l := &procLanguage{Name: stmt.Plname, Trusted: stmt.Pltrusted}
	handler, retType, err := c.languageRoutine(stmt.Plhandler, nil)
	if err != nil {
		return err
	}
	// Before 13, one that returns opaque is made to return it, once the
	// language is made.
	// pg: src/backend/commands/proclang.c:275 (REL_12_22) — CreateProceduralLanguage
	var retypeHandler func()
	if handler != 0 && retType == OPAQUEOID {
		retypeHandler = c.retypeOpaqueResult(c.procByOID[handler], nameListToString(stmt.Plhandler), LANGUAGEHANDLEROID)
		retType = LANGUAGEHANDLEROID
	}
	if handler != 0 && retType != LANGUAGEHANDLEROID {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("function %s must return type %s",
			nameListToString(stmt.Plhandler), "language_handler")}
	}
	l.Handler = handler
	if stmt.Plinline != nil {
		if l.Inline, _, err = c.languageRoutine(stmt.Plinline, []uint32{INTERNALOID}); err != nil {
			return err
		}
		l.HasInline = true
	}
	if stmt.Plvalidator != nil {
		if l.Validator, _, err = c.languageRoutine(stmt.Plvalidator, []uint32{OIDOID}); err != nil {
			return err
		}
	}
	if err := c.storeLanguage(l, stmt.Replace); err != nil {
		return err
	}
	if retypeHandler != nil {
		retypeHandler()
	}
	return nil
}

// createTemplateLanguage makes, before 13, the language of a pg_pltemplate
// row: pg_catalog's routines of the template's names, a handler that is
// there returning language_handler, made from the library where missing,
// and the template's trust. Of the routines it makes, PL/pgSQL's are kept;
// the library of another may be missing from a server, which then refuses
// the statement (58P01), and is taken to be there.
//
// pg: src/backend/commands/proclang.c:76 (REL_12_22) — CreateProceduralLanguage
func (c *Catalog) createTemplateLanguage(stmt *nodes.CreatePLangStmt, tmpl plTemplate) error {
	if stmt.Plhandler != nil {
		c.addWarning(CodeWarningSkip, "using pg_pltemplate information instead of CREATE LANGUAGE parameters")
	}
	l := &procLanguage{Name: stmt.Plname, Trusted: tmpl.trusted, HasInline: tmpl.inline != ""}
	find := func(name string, argTypes []uint32) (*BuiltinProc, error) {
		if name == "" {
			return nil, nil
		}
		return c.lookupFuncName(&nodes.List{Items: []nodes.Node{&nodes.String{Str: "pg_catalog"}, &nodes.String{Str: name}}}, argTypes, true)
	}
	handler, err := find(tmpl.handler, nil)
	if err != nil {
		return err
	}
	if handler != nil {
		if handler.RetType != LANGUAGEHANDLEROID {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("function pg_catalog.%s must return type %s", tmpl.handler, "language_handler")}
		}
		l.Handler = handler.OID
	}
	inline, err := find(tmpl.inline, []uint32{INTERNALOID})
	if err != nil {
		return err
	}
	if inline != nil {
		l.Inline = inline.OID
	}
	validator, err := find(tmpl.validator, []uint32{OIDOID})
	if err != nil {
		return err
	}
	if validator != nil {
		l.Validator = validator.OID
	}
	if tmpl.library == "$libdir/plpgsql" {
		if l.Handler == 0 {
			l.Handler = plpgsqlCallHandlerOID
		}
		if l.Inline == 0 {
			l.Inline = plpgsqlInlineHandlerOID
		}
		if l.Validator == 0 {
			l.Validator = plpgsqlValidatorOID
		}
	}
	if err := c.storeLanguage(l, stmt.Replace); err != nil {
		return err
	}
	if l.Handler == plpgsqlCallHandlerOID && !c.hasPLpgSQLRoutines() {
		c.plpgsqlRoutinesFree = true
	}
	return nil
}

// languageRoutine finds the routine of a name taking argTypes that a CREATE
// LANGUAGE clause names, as LookupFuncName does, returning its OID and
// result type. pg_catalog's PL/pgSQL routines are among those it finds, in
// pg_catalog's place on the search path. One that is missing is refused
// unless languages are unknown (languagesUnknown), when an extension may
// have made it: the result is 0.
//
// pg: src/backend/commands/proclang.c — CreateProceduralLanguage (LookupFuncName)
func (c *Catalog) languageRoutine(names *nodes.List, argTypes []uint32) (uint32, uint32, error) {
	schemaName, name := qualifiedName(names)
	proc, err := c.lookupFuncName(names, argTypes, true)
	if err != nil {
		return 0, 0, err
	}
	if r, ok := plpgsqlRoutines[name]; ok && slices.Equal(r.args, argTypes) && c.hasPLpgSQLRoutines() &&
		(schemaName == "pg_catalog" || schemaName == "" && (proc == nil || !c.searchedBeforeCatalog(c.procNamespace(proc.OID)))) {
		return r.oid, r.retType, nil
	}
	if proc == nil {
		if _, err = c.lookupFuncName(names, argTypes, false); missingObject(err) && c.languagesUnknown() {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	return proc.OID, proc.RetType, nil
}

// searchedBeforeCatalog reports whether the search path reaches schema ns
// before pg_catalog.
func (c *Catalog) searchedBeforeCatalog(ns uint32) bool {
	for _, oid := range c.routineSearchPathWithCatalog() {
		switch oid {
		case ns:
			return true
		case PGCatalogNamespace:
			return false
		}
	}
	return false
}

// storeLanguage records a language CREATE LANGUAGE made, or with replace
// the new definition of one of its name, which keeps its OID, owner and
// extension, and depends on the routines it names.
//
// pg: src/backend/commands/proclang.c — CreateProceduralLanguage (create_proc_lang before 13)
func (c *Catalog) storeLanguage(l *procLanguage, replace bool) error {
	if old := c.languages[l.Name]; old != nil {
		if !replace {
			return errDuplicateObject("language", l.Name)
		}
		l.OID, l.OwnerName = old.OID, old.OwnerName
		c.removeDepsOf('l', l.OID)
	} else {
		l.OID = c.oidGen.Next()
		l.OwnerName = c.currentOwner()
	}
	c.languages[l.Name] = l
	for _, oid := range []uint32{l.Handler, l.Inline, l.Validator} {
		if oid >= FirstNormalObjectId && c.userProcs[oid] != nil {
			c.recordDependency('l', l.OID, 0, 'f', oid, 0, DepNormal)
		}
	}
	return nil
}

// recordLanguageDependency records that routine procOID is written in the
// language of a name, which it then depends on unless initdb pinned it.
//
// pg: src/backend/catalog/pg_proc.c — ProcedureCreate (dependency on implementation language)
func (c *Catalog) recordLanguageDependency(procOID uint32, language string) {
	if l := c.languages[language]; l != nil && !l.pinned() {
		c.recordDependency('f', procOID, 0, 'l', l.OID, 0, DepNormal)
	}
}

// removeLanguageObjects runs DROP LANGUAGE: the language must not be pinned
// nor an extension's, and what depends on it, its routines, goes with it
// under CASCADE.
//
// pg: src/backend/commands/dropcmds.c — RemoveObjects
// pg: src/backend/catalog/dependency.c — findDependentObjects
func (c *Catalog) removeLanguageObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	var targets []*procLanguage
	for _, obj := range stmt.Objects.Items {
		_, name := extractDropObjectName(obj)
		l := c.languages[name]
		if l == nil {
			if stmt.Missing_ok {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("language %q does not exist, skipping", name))
				continue
			}
			if c.languagesUnknown() {
				continue
			}
			return errUndefinedObject("language", name)
		}
		targets = append(targets, l)
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	for _, l := range targets {
		if l.pinned() {
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop language %s because it is required by the database system", l.Name)}
		}
		if ext, ok := c.extensionMembers[l.OID]; ok {
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf(
				"cannot drop language %s because extension %s requires it\nHint: You can drop extension %s instead.", l.Name, ext, ext)}
		}
		if !cascade && len(c.findNormalDependents('l', l.OID)) > 0 {
			return errDependentObjects("language", l.Name)
		}
	}
	if cascade {
		if exts := c.extensionsOfLanguageDependents(nil, targets); len(exts) > 0 {
			names := &nodes.List{}
			for _, name := range exts {
				names.Items = append(names.Items, &nodes.String{Str: name})
			}
			if err := c.removeExtensionObjects(&nodes.DropStmt{
				RemoveType: int(nodes.OBJECT_EXTENSION),
				Objects:    names,
				Behavior:   int(nodes.DROP_CASCADE),
			}); err != nil {
				return err
			}
		}
	}
	for _, l := range targets {
		c.dropLanguage(l, cascade)
	}
	return nil
}

// dropLanguage drops a language, and under cascade the routines written in
// it first.
func (c *Catalog) dropLanguage(l *procLanguage, cascade bool) {
	if c.languages[l.Name] != l {
		return
	}
	if cascade {
		done, ok := c.beginDrop('l', l.OID)
		if !ok {
			return
		}
		c.dropDependents('l', l.OID)
		done()
	}
	c.removeLanguage(l)
}

// removeLanguage unregisters a language.
func (c *Catalog) removeLanguage(l *procLanguage) {
	if c.languages[l.Name] == l {
		delete(c.languages, l.Name)
	}
	delete(c.extensionMembers, l.OID)
	c.removeDepsOf('l', l.OID)
	c.removeDepsOn('l', l.OID)
}

// renameLanguage runs ALTER LANGUAGE ... RENAME TO. Routines name their
// language by OID in PostgreSQL, so theirs is renamed with it.
//
// pg: src/backend/commands/alter.c — AlterObjectRename_internal
func (c *Catalog) renameLanguage(stmt *nodes.RenameStmt) error {
	name := extractSimpleObjectName(stmt.Object)
	l := c.languages[name]
	if l == nil {
		if c.languagesUnknown() {
			return nil
		}
		return errUndefinedObject("language", name)
	}
	if c.languages[stmt.Newname] != nil {
		return errDuplicateObject("language", stmt.Newname)
	}
	delete(c.languages, name)
	l.Name = stmt.Newname
	c.languages[l.Name] = l
	for _, up := range c.userProcs {
		if up.Language == name {
			up.Language = l.Name
		}
	}
	return nil
}

// alterLanguageOwner runs ALTER LANGUAGE ... OWNER TO, which looks the new
// owner up first.
//
// pg: src/backend/commands/alter.c — ExecAlterOwnerStmt, AlterObjectOwner_internal
func (c *Catalog) alterLanguageOwner(stmt *nodes.AlterOwnerStmt) error {
	if err := c.checkNewOwner(stmt); err != nil {
		return err
	}
	l, err := c.lookupLanguage(extractSimpleObjectName(stmt.Object))
	if err != nil || l == nil || stmt.Newowner == nil {
		return err
	}
	l.OwnerName = c.ownerRoleName(stmt.Newowner)
	return nil
}

// checkTransformObject looks up what the name of a transform gives, in a
// DROP TRANSFORM, COMMENT or ALTER EXTENSION: its type, a shell too, then
// its language. The catalog holds no transform, so one of a type and a
// language it holds is taken to exist. A missing type or language is
// refused unless missingOK; a type a snapshot does not hold is not.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address (OBJECT_TRANSFORM: LookupTypeNameOid, get_language_oid)
func (c *Catalog) checkTransformObject(obj nodes.Node, missingOK bool) error {
	list, ok := obj.(*nodes.List)
	if !ok || len(list.Items) != 2 {
		return nil
	}
	if !missingOK {
		if _, _, err := c.commentTypeOID(list.Items[0]); err != nil {
			tn, ok := list.Items[0].(*nodes.TypeName)
			if !ok {
				return err
			}
			if schema, _ := typeNameParts(tn); !c.snapshotLacks(err, schema) {
				return err
			}
		}
	}
	if _, err := c.lookupLanguage(stringVal(list.Items[1])); err != nil && !missingOK {
		return err
	}
	return nil
}

// installPLpgSQL makes what CREATE EXTENSION plpgsql's script makes, which
// the catalog does not bundle as a script: PL/pgSQL's routines in
// pg_catalog and the language plpgsql. A language of that name refuses it.
//
// pg: src/pl/plpgsql/src/plpgsql--1.0.sql
func (c *Catalog) installPLpgSQL() error {
	if c.languages["plpgsql"] != nil {
		return errDuplicateObject("language", "plpgsql")
	}
	c.addPLpgSQL(c.oidGen.Next(), c.currentOwner())
	return nil
}
