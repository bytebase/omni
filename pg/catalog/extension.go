package catalog

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

// Extension represents a registered extension.
//
// pg: src/backend/commands/extension.c — ExtensionControlFile
type Extension struct {
	OID         uint32
	Name        string
	SchemaOID   uint32
	OwnerName   string
	Relocatable bool
	// Version is the VERSION the extension was created with, or "" when the
	// statement named none.
	Version string
	// requires are the extensions its control file requires, which it
	// depends on.
	requires []string
	// membersUnknown is set when the objects the extension made may not be
	// the ones the catalog ran its script for: it has no bundled script, or
	// was installed or updated at a version other than the default.
	membersUnknown bool
}

// CreateExtension loads and executes a bundled extension DDL script, after
// installing the extensions it requires that CASCADE lets it install.
//
// pg: src/backend/commands/extension.c — CreateExtension
func (c *Catalog) CreateExtension(stmt *nodes.CreateExtensionStmt) error {
	if err := checkExtensionFileName("extension name", stmt.Extname); err != nil {
		return err
	}

	// IF NOT EXISTS check.
	if existing := c.extByName[stmt.Extname]; existing != nil {
		if stmt.IfNotExists || (c.installingSnapshot && existing.OID < FirstNormalObjectId) {
			if stmt.IfNotExists {
				c.addWarning(CodeWarningSkip,
					fmt.Sprintf("extension %q already exists, skipping", stmt.Extname))
			}
			return nil
		}
		return errDuplicateObject("extension", stmt.Extname)
	}

	// Each option may be given once. FROM, which a release before 13
	// parses, names the version to update from.
	// pg: src/backend/commands/extension.c — CreateExtension (option parsing)
	var schemaName, version, oldVersion string
	given := map[string]bool{}
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			de, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			if given[de.Defname] {
				return &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
			}
			given[de.Defname] = true
			sv, ok := de.Arg.(*nodes.String)
			if !ok {
				continue
			}
			switch de.Defname {
			case "schema":
				schemaName = sv.Str
			case "new_version":
				version = sv.Str
			case "old_version":
				oldVersion = sv.Str
			}
		}
	}

	// The control file is read first.
	// pg: src/backend/commands/extension.c — CreateExtensionInternal (read_extension_control_file)
	if err := c.checkExtensionControlPath(); err != nil {
		return err
	}

	// The version to install, and one to update from, must name a script
	// file, and differ. One left out is the control file's default, which
	// the catalog does not read.
	// pg: src/backend/commands/extension.c — CreateExtensionInternal
	if given["new_version"] {
		if err := checkExtensionFileName("extension version name", version); err != nil {
			return err
		}
	}
	if given["old_version"] {
		if err := checkExtensionFileName("extension version name", oldVersion); err != nil {
			return err
		}
		if given["new_version"] && oldVersion == version {
			return errInvalidParameterValue(fmt.Sprintf("FROM version must be different from installation target version %q", version))
		}
	}
	// The version to install, the control file's default when none is
	// named, must have an installation script or be reached from one by
	// update scripts.
	// pg: src/backend/commands/extension.c — CreateExtensionInternal (find_install_path)
	if ctl := c.release.extensionControls[stmt.Extname]; ctl != nil && !given["old_version"] && !c.installingSnapshot {
		target := version
		if !given["new_version"] {
			target = ctl.defaultVersion
		}
		if !ctl.canInstall(target) {
			return errInvalidParameterValue(fmt.Sprintf("extension %q has no installation script nor update path for version %q", stmt.Extname, target))
		}
	}

	// The statement installs the extensions it cascades to and the one it
	// names, or none of them.
	saved := c.Clone()
	if err := c.createExtension(stmt.Extname, schemaName, version, given["cascade"]); err != nil {
		warnings := c.warnings
		*c = *saved
		c.warnings = warnings
		return err
	}
	// The catalog runs the script of the default version, whatever version
	// the statement names.
	if ext := c.extByName[stmt.Extname]; ext != nil && (given["old_version"] || given["new_version"] && !c.isDefaultExtensionVersion(ext.Name, version)) {
		ext.membersUnknown = true
	}
	return nil
}

// isDefaultExtensionVersion reports whether version is the default version
// of the extension's control file on the catalog's release; "" stands for
// it.
func (c *Catalog) isDefaultExtensionVersion(name, version string) bool {
	if version == "" {
		return true
	}
	ctl := c.release.extensionControls[name]
	return ctl != nil && ctl.defaultVersion == version
}

// extensionMembersUnknown reports whether ext may have a member the
// catalog does not hold: on a snapshot, in an SDL, when its objects may not
// be the ones its bundled script makes (membersUnknown), and while an
// extension whose script the catalog does not bundle is installed, whose
// objects ALTER EXTENSION ... ADD may have made members of ext. An object
// the catalog does not hold is otherwise a member of no extension the
// catalog does.
func (c *Catalog) extensionMembersUnknown(ext *Extension) bool {
	if c.snapshot || c.allowImplicitForeignServer || ext.membersUnknown {
		return true
	}
	for _, other := range c.extensions {
		if other.OID < FirstNormalObjectId || other.Name == "plpgsql" {
			continue
		}
		if _, bundled := c.extensionScript(other.Name); !bundled {
			return true
		}
	}
	return false
}

// createExtension installs an extension the catalog does not hold, in the
// schema named or the first of the search path. The extensions its control
// file requires must be installed, or are installed first, in that schema
// at their default versions, when cascade is given. Its script runs with
// the extension's schema first on the search path and the required
// extensions' after, and names a required extension's schema where it
// writes @extschema:name@.
//
// pg: src/backend/commands/extension.c — CreateExtensionInternal, get_required_extension, execute_extension_script
func (c *Catalog) createExtension(name, schemaName, version string, cascade bool) error {
	// Resolve target schema.
	// Default: first in search path (typically "public"), or pg_catalog for plpgsql.
	var targetSchema *Schema
	var err error
	if schemaName == "" && name == "plpgsql" {
		targetSchema = c.schemas[PGCatalogNamespace]
	} else {
		targetSchema, err = c.resolveTargetSchema(schemaName)
		if err != nil {
			return err
		}
	}
	// An extension whose control file names its schema goes there, and
	// another named for it is refused but by CASCADE.
	// pg: src/backend/commands/extension.c — CreateExtensionInternal (control->schema)
	if ctl := c.release.extensionControls[name]; ctl != nil && ctl.schema != "" && !c.installingSnapshot {
		if schemaName != "" && schemaName != ctl.schema && !cascade {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("extension %q must be installed in schema %q", name, ctl.schema)}
		}
		if s := c.schemaByName[ctl.schema]; s != nil {
			targetSchema = s
		}
	}

	requires := extensionRequires[name]
	var requiredSchemas []*Schema
	for _, req := range requires {
		ext := c.extByName[req]
		if ext == nil {
			if !cascade {
				return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("required extension %q is not installed", req)}
			}
			c.addWarning(CodeWarningSkip, fmt.Sprintf("installing required extension %q", req))
			if err := c.createExtension(req, schemaName, "", cascade); err != nil {
				return err
			}
			ext = c.extByName[req]
		}
		s := c.schemas[ext.SchemaOID]
		if s == nil {
			return fmt.Errorf("extension %q: the schema of required extension %q is unknown", name, req)
		}
		requiredSchemas = append(requiredSchemas, s)
	}

	// An extension without a bundled script is registered with no objects;
	// plpgsql's are made below (installPLpgSQL).
	sql, ok := c.extensionScript(name)
	if !ok && name != "plpgsql" {
		c.addWarning(CodeWarning,
			fmt.Sprintf("extension %q is not bundled; its objects are unknown", name))
	}

	// The script's search path names the extension's schema, then each
	// required extension's but pg_catalog, which is searched anyway, then
	// pg_temp.
	searchPath := []string{targetSchema.Name}
	for _, s := range append([]*Schema{targetSchema}, requiredSchemas...) {
		if err := c.checkExtensionSchemaName(s.Name); err != nil {
			return err
		}
	}
	for _, s := range requiredSchemas {
		if s.OID != PGCatalogNamespace {
			searchPath = append(searchPath, s.Name)
		}
	}
	searchPath = append(searchPath, "pg_temp")

	// A script names a required extension's schema as @extschema:name@,
	// which takes only a name that cannot quote its way out of the script.
	for i, req := range requires {
		token := "@extschema:" + req + "@"
		if !strings.Contains(sql, token) {
			continue
		}
		if err := checkSubstitutionName(requiredSchemas[i].Name, req); err != nil {
			return err
		}
		sql = strings.ReplaceAll(sql, token, quoteIdent(requiredSchemas[i].Name))
	}

	// Parse the extension DDL script.
	list, err := pgparser.Parse(sql)
	if err != nil {
		return fmt.Errorf("extension %q: parse error: %w", name, err)
	}
	firstMember, firstGrant := c.oidGen.next, len(c.grants)
	commentsBefore := maps.Clone(c.comments)
	castsBefore := make(map[castKey]bool, len(c.castIndex))
	for key := range c.castIndex {
		castsBefore[key] = true
	}

	// pg: src/backend/commands/extension.c — execute_extension_script (search_path)
	origSearchPath := c.searchPath
	if targetSchema.Name != "" {
		c.searchPath = searchPath
	}

	// Execute each statement through ProcessUtility, which reads what it
	// keeps as written from the script.
	defer c.setSource(sql)()
	// An extension's routines are the module's code, which sets no parameter
	// but a dotted one of its own (pg_trgm's set_limit sets
	// pg_trgm.similarity_threshold), whose value is never the stock one, so
	// they are not code that may set one (settingCode).
	defer func(held bool) { c.settingCode = held }(c.settingCode)
	if list != nil {
		for _, item := range list.Items {
			var node nodes.Node
			if raw, ok := item.(*nodes.RawStmt); ok {
				node = raw.Stmt.(nodes.Node)
			} else {
				node = item.(nodes.Node)
			}
			if err := c.ProcessUtility(node); err != nil {
				return fmt.Errorf("extension %q: %w", name, err)
			}
		}
	}
	if name == "plpgsql" {
		if err := c.installPLpgSQL(); err != nil {
			return err
		}
	}

	// Restore original search path.
	c.searchPath = origSearchPath
	c.markExtensionMembers(firstMember, c.oidGen.next, name)
	for i := firstGrant; i < len(c.grants); i++ {
		c.grants[i].FromExtension = true
	}
	for key, text := range c.comments {
		if before, ok := commentsBefore[key]; !ok || before != text {
			c.extensionComments[key] = text
		}
	}
	for key := range c.castIndex {
		if !castsBefore[key] {
			c.extensionCasts[key] = name
		}
	}

	// Register extension metadata.
	ext := &Extension{
		OID:         c.oidGen.Next(),
		Name:        name,
		SchemaOID:   targetSchema.OID,
		OwnerName:   c.currentOwner(),
		Relocatable: name != "plpgsql",
		Version:     version,
		requires:    requires,
		// plpgsql's objects are made below (installPLpgSQL).
		membersUnknown: !ok && name != "plpgsql",
	}
	c.extensions[ext.OID] = ext
	c.extByName[ext.Name] = ext

	return nil
}

// extensionScript returns the script CREATE EXTENSION runs for an
// extension on the catalog's release: a registered one, or the bundled one.
func (c *Catalog) extensionScript(name string) (string, bool) {
	if sql, ok := registeredExtensionScripts[name]; ok {
		return sql, true
	}
	if sql, ok := c.release.extensionScripts[name]; ok {
		return sql, true
	}
	sql, ok := extensionScripts[name]
	return sql, ok
}

// checkExtensionSchemaName refuses, from 14, a schema for an extension's
// script search path that the search path would read as another: "$user",
// pg_temp, or a temporary schema.
//
// pg: src/backend/commands/extension.c — extension_search_path_element_check
func (c *Catalog) checkExtensionSchemaName(name string) error {
	if !c.release.extensionSchemaNamesChecked {
		return nil
	}
	if strings.HasPrefix(name, "pg_temp_") || strings.HasPrefix(name, "pg_toast_temp_") || name == "pg_temp" || name == "$user" {
		return &Error{Code: CodeReservedName, Message: fmt.Sprintf("unacceptable extension schema name %q", name)}
	}
	return nil
}

// checkExtensionControlPath refuses, from 18, an extension_control_path the
// session set whose control file search meets a directory that is not
// absolute (42602) before one that may hold the file: the directories are
// tried in turn, each as written with /extension appended, and $system names
// the installation's. A path the session did not set is the server's, which
// the catalog does not know.
//
// pg: src/backend/commands/extension.c:4169 (REL_18_7) — find_in_paths, get_extension_control_directories
func (c *Catalog) checkExtensionControlPath() error {
	if !c.release.extensionControlPath {
		return nil
	}
	path, ok := c.sessionSettings[gucKey("extension_control_path")]
	if !ok || path == "" || path == untrackedSetting {
		return nil
	}
	// The first directory may hold the file unless it is not absolute.
	if first, _, _ := strings.Cut(path, ":"); first == "$system" || strings.HasPrefix(first+"/extension", "/") {
		return nil
	}
	return &Error{Code: CodeInvalidName, Message: `component in parameter "extension_control_path" is not an absolute path`}
}

// checkSubstitutionName refuses a schema name an extension script cannot
// take in place of @extschema:name@: one holding a quote, a comment
// delimiter or a substitution token, which quoting would not keep inside
// the name.
//
// pg: src/backend/commands/extension.c — check_substitution_name
func checkSubstitutionName(schema, ext string) error {
	const quotingRelevant = "\"$'\\"
	switch {
	case strings.ContainsAny(schema, quotingRelevant):
		return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf(`invalid character in extension %q schema: must not contain any of "%s"`, ext, quotingRelevant)}
	case strings.ContainsAny(schema, "\n\r") || strings.Contains(schema, "--") || strings.Contains(schema, "/*") || strings.Contains(schema, "*/"):
		return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf(`invalid string in extension %q schema: must not contain newline, carriage return, "--", "/*", or "*/"`, ext)}
	case strings.Contains(schema, "@extowner@") || strings.Contains(schema, "@extschema") || strings.Contains(schema, "MODULE_PATHNAME"):
		return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf(`invalid string in extension %q schema: must not contain "@extowner@", "@extschema", or "MODULE_PATHNAME"`, ext)}
	}
	return nil
}

// removeExtensionObjects handles DROP EXTENSION for one or more extensions,
// validating external dependencies across all member objects before removal.
func (c *Catalog) removeExtensionObjects(stmt *nodes.DropStmt) error {
	if stmt.Objects == nil {
		return nil
	}
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	var exts []*Extension
	dropExtNames := map[string]bool{}
	dropExtOIDs := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		_, extName := extractDropObjectName(obj)
		if c.extensionsDropping[extName] {
			continue
		}
		ext := c.extByName[extName]
		if ext == nil {
			if stmt.Missing_ok {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("extension %q does not exist, skipping", extName))
				continue
			}
			if c.snapshot {
				continue
			}
			return errUndefinedObject("extension", extName)
		}
		if !dropExtNames[ext.Name] {
			dropExtNames[ext.Name] = true
			dropExtOIDs[ext.OID] = true
			exts = append(exts, ext)
		}
	}
	if len(exts) == 0 {
		return nil
	}

	autoExtOIDs := map[uint32]bool{}
	for changed := true; changed; {
		changed = false
		for _, d := range c.deps {
			if d.RefType != 'e' || !dropExtOIDs[d.RefOID] || d.DepType != DepAutoExtension {
				continue
			}
			if d.ObjOID < FirstNormalObjectId {
				return &Error{
					Code:    CodeDependentObjects,
					Message: "cannot drop system object because it is required by the database system",
				}
			}
			autoExtOIDs[d.ObjOID] = true
			if ownerExtName := c.extensionMembers[d.ObjOID]; ownerExtName != "" && !dropExtNames[ownerExtName] && !c.extensionsDropping[ownerExtName] {
				if !cascade {
					return errDependentObjects("extension", exts[0].Name)
				}
				if ownerExt := c.extByName[ownerExtName]; ownerExt != nil {
					dropExtNames[ownerExtName] = true
					dropExtOIDs[ownerExt.OID] = true
					exts = append(exts, ownerExt)
					changed = true
				}
			}
		}
		// An extension that requires one the drop removes depends on it.
		// pg: src/backend/commands/extension.c — CreateExtensionInternal (recordDependencyOn the required extensions)
		if requiring := c.extensionsRequiring(dropExtNames); len(requiring) > 0 {
			if !cascade {
				return errDependentObjects("extension", exts[0].Name)
			}
			for _, name := range requiring {
				ext := c.extByName[name]
				dropExtNames[name] = true
				dropExtOIDs[ext.OID] = true
				exts = append(exts, ext)
				changed = true
			}
		}
		if cascade {
			for _, name := range c.extensionsReachedByDrop(dropExtNames) {
				if ext := c.extByName[name]; ext != nil {
					dropExtNames[name] = true
					dropExtOIDs[ext.OID] = true
					exts = append(exts, ext)
					changed = true
				}
			}
		}
	}

	if err := c.checkPinnedExtensionMembers(dropExtNames); err != nil {
		return err
	}
	// A member schema may hold an extension this drop removes, which a
	// schema of that one's may hold in turn: each is dropped once.
	if c.extensionsDropping == nil {
		c.extensionsDropping = map[string]bool{}
	}
	for name := range dropExtNames {
		if c.extensionsDropping[name] {
			continue
		}
		c.extensionsDropping[name] = true
		defer delete(c.extensionsDropping, name)
	}

	inExtDrop := func(oid uint32) bool {
		extName := c.extensionMembers[oid]
		return extName != "" && dropExtNames[extName]
	}
	type memberRel struct {
		schema *Schema
		rel    *Relation
	}
	var rels []memberRel
	relOIDs := map[uint32]bool{}
	type memberIdx struct {
		schema *Schema
		idx    *Index
	}
	var idxs []memberIdx
	idxOIDs := map[uint32]bool{}
	type memberSeq struct {
		schema *Schema
		seq    *Sequence
	}
	var seqs []memberSeq
	seqOIDs := map[uint32]bool{}
	var cascadeIdxs []*Index
	dropIdxOIDs := map[uint32]bool{}
	var extSchemas []*Schema
	extSchemaOIDs := map[uint32]bool{}
	for _, s := range c.schemas {
		if inExtDrop(s.OID) && s.OID != PGCatalogNamespace && s.OID != PGToastNamespace {
			extSchemas = append(extSchemas, s)
			extSchemaOIDs[s.OID] = true
		}
		for _, rel := range s.Relations {
			if inExtDrop(rel.OID) || autoExtOIDs[rel.OID] {
				rels = append(rels, memberRel{schema: s, rel: rel})
				relOIDs[rel.OID] = true
			}
		}
		for _, idx := range s.Indexes {
			if inExtDrop(idx.OID) || autoExtOIDs[idx.OID] {
				idxs = append(idxs, memberIdx{schema: s, idx: idx})
				idxOIDs[idx.OID] = true
			}
		}
		for _, seq := range s.Sequences {
			if inExtDrop(seq.OID) {
				seqs = append(seqs, memberSeq{schema: s, seq: seq})
				seqOIDs[seq.OID] = true
			}
		}
	}
	sort.Slice(rels, func(i, j int) bool { return rels[i].rel.OID < rels[j].rel.OID })
	sort.Slice(idxs, func(i, j int) bool { return idxs[i].idx.OID < idxs[j].idx.OID })
	sort.Slice(seqs, func(i, j int) bool { return seqs[i].seq.OID < seqs[j].seq.OID })
	for changed := true; changed; {
		changed = false
		for oid, child := range c.indexes {
			if child != nil && child.Schema != nil && child.ParentIndexOID != 0 && idxOIDs[child.ParentIndexOID] && !idxOIDs[oid] {
				idxOIDs[oid] = true
				idxs = append(idxs, memberIdx{schema: child.Schema, idx: child})
				changed = true
			}
		}
	}
	sort.Slice(idxs, func(i, j int) bool { return idxs[i].idx.OID < idxs[j].idx.OID })
	var trigs []*Trigger
	trigOIDs := map[uint32]bool{}
	for oid, trig := range c.triggers {
		if trig != nil && (inExtDrop(oid) || autoExtOIDs[oid]) {
			trigs = append(trigs, trig)
			trigOIDs[oid] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for oid, child := range c.triggers {
			if child != nil && child.ParentTriggerOID != 0 && trigOIDs[child.ParentTriggerOID] && !trigOIDs[oid] {
				trigOIDs[oid] = true
				trigs = append(trigs, child)
				changed = true
			}
		}
	}
	sort.Slice(trigs, func(i, j int) bool { return trigs[i].OID < trigs[j].OID })
	for _, x := range idxs {
		if x.idx.ParentIndexOID != 0 && !idxOIDs[x.idx.ParentIndexOID] && !relOIDs[x.idx.RelOID] {
			return &Error{
				Code:    CodeDependentObjects,
				Message: fmt.Sprintf("cannot drop index %q because parent index requires it", x.idx.Name),
			}
		}
	}
	for _, trig := range trigs {
		if trig.ParentTriggerOID != 0 && !trigOIDs[trig.ParentTriggerOID] && !relOIDs[trig.RelOID] {
			return errDependentObjects("trigger", trig.Name)
		}
	}
	var procs []*UserProc
	procOIDs := map[uint32]bool{}
	for _, proc := range c.userProcs {
		if inExtDrop(proc.OID) || autoExtOIDs[proc.OID] {
			procs = append(procs, proc)
			procOIDs[proc.OID] = true
		}
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].OID < procs[j].OID })
	// Foreign-data wrappers, servers and collations, which ALTER EXTENSION
	// ADD makes members, go with the extension too.
	var fdws []*ForeignDataWrapper
	for _, fdw := range c.fdws {
		if inExtDrop(fdw.OID) {
			fdws = append(fdws, fdw)
		}
	}
	sort.Slice(fdws, func(i, j int) bool { return fdws[i].OID < fdws[j].OID })
	var servers []*ForeignServer
	for _, srv := range c.foreignServers {
		if inExtDrop(srv.OID) {
			servers = append(servers, srv)
		}
	}
	sort.Slice(servers, func(i, j int) bool { return servers[i].OID < servers[j].OID })
	type memberColl struct {
		schema *Schema
		coll   *UserCollation
	}
	var colls []memberColl
	for _, s := range c.schemas {
		for _, uc := range s.Collations {
			if uc != nil && inExtDrop(uc.OID) {
				colls = append(colls, memberColl{schema: s, coll: uc})
			}
		}
	}
	sort.Slice(colls, func(i, j int) bool { return colls[i].coll.OID < colls[j].coll.OID })
	var types []*BuiltinType
	typeOIDs := map[uint32]bool{}
	seenPrimary := map[uint32]bool{}
	for _, bt := range c.typeByOID {
		if !inExtDrop(bt.OID) || bt.OID < FirstNormalObjectId {
			continue
		}
		typeOIDs[bt.OID] = true
		if bt.Elem != 0 || bt.Type == 'm' || bt.Type == 'c' {
			continue
		}
		if !seenPrimary[bt.OID] {
			seenPrimary[bt.OID] = true
			types = append(types, bt)
			for _, famOID := range c.typeFamilyOIDs(bt) {
				typeOIDs[famOID] = true
			}
		}
	}
	// A type ADD made a member alone, an implicit array, a multirange or a
	// relation's row type, belongs to the object it was made for, which the
	// drop takes along under CASCADE and is refused for without.
	//
	// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_INTERNAL)
	var ownedTypes bool
	for _, bt := range c.typeByOID {
		if !inExtDrop(bt.OID) || bt.OID < FirstNormalObjectId {
			continue
		}
		ownerType, ownerRel := c.dependentTypeOwner(bt)
		if ownerType != nil && !typeOIDs[ownerType.OID] && !inExtDrop(ownerType.OID) {
			ownedTypes = true
			if cascade {
				types = append(types, ownerType)
				for _, famOID := range c.typeFamilyOIDs(ownerType) {
					typeOIDs[famOID] = true
				}
			}
		}
		if ownerRel != nil && !relOIDs[ownerRel.OID] {
			ownedTypes = true
			if cascade && ownerRel.Schema != nil {
				rels = append(rels, memberRel{schema: ownerRel.Schema, rel: ownerRel})
				relOIDs[ownerRel.OID] = true
			}
		}
	}
	if ownedTypes && !cascade {
		return errDependentObjects("extension", exts[0].Name)
	}
	for _, x := range rels {
		if x.rel.RowTypeOID != 0 {
			typeOIDs[x.rel.RowTypeOID] = true
		}
		if x.rel.ArrayOID != 0 {
			typeOIDs[x.rel.ArrayOID] = true
		}
	}
	domConOIDs := map[uint32]bool{}
	for oid := range typeOIDs {
		if dt := c.domainTypes[oid]; dt != nil {
			for _, dc := range dt.allConstraints() {
				domConOIDs[dc.OID] = true
			}
		}
	}
	// Access methods and operators the extension created can have external
	// users: a table or index built ON a member access method, or a user
	// operator implemented by a member function.
	var extAccessMethodOIDs, extFunctionOIDs []uint32
	for oid, extName := range c.extensionMembers {
		if !dropExtNames[extName] {
			continue
		}
		if c.accessMethods[oid] != nil {
			extAccessMethodOIDs = append(extAccessMethodOIDs, oid)
		}
		if c.userProcs[oid] != nil {
			extFunctionOIDs = append(extFunctionOIDs, oid)
		}
	}
	for oid := range procOIDs {
		if !inExtDrop(oid) {
			extFunctionOIDs = append(extFunctionOIDs, oid)
		}
	}
	var extFamilyOIDs []uint32
	for oid, extName := range c.extensionMembers {
		if dropExtNames[extName] && c.opFamilies[oid] != nil {
			extFamilyOIDs = append(extFamilyOIDs, oid)
		}
	}
	sort.Slice(extFamilyOIDs, func(i, j int) bool { return extFamilyOIDs[i] < extFamilyOIDs[j] })
	sort.Slice(extAccessMethodOIDs, func(i, j int) bool { return extAccessMethodOIDs[i] < extAccessMethodOIDs[j] })
	sort.Slice(extFunctionOIDs, func(i, j int) bool { return extFunctionOIDs[i] < extFunctionOIDs[j] })
	var amRelOIDs, amIdxOIDs []uint32
	var amIdx []*Index
	amRelSeen := map[uint32]bool{}
	amIdxSeen := map[uint32]bool{}
	var opDepOIDs []uint32
	opDepSeen := map[uint32]bool{}
	var extAMUsers []DepEntry
	amUserSeen := map[[2]uint32]bool{}
	for _, famOID := range extFamilyOIDs {
		for _, dep := range c.findNormalDependents('Q', famOID) {
			if dep.ObjType != 'q' || inExtDrop(dep.ObjOID) {
				continue
			}
			key := [2]uint32{uint32(dep.ObjType), dep.ObjOID}
			if !amUserSeen[key] {
				amUserSeen[key] = true
				extAMUsers = append(extAMUsers, dep)
			}
		}
	}
	for _, amOID := range extAccessMethodOIDs {
		for _, dep := range c.findNormalDependents('m', amOID) {
			switch dep.ObjType {
			case 'm', 'q', 'Q':
				if !inExtDrop(dep.ObjOID) {
					key := [2]uint32{uint32(dep.ObjType), dep.ObjOID}
					if !amUserSeen[key] {
						amUserSeen[key] = true
						extAMUsers = append(extAMUsers, dep)
					}
				}
			case 'r':
				if !amRelSeen[dep.ObjOID] {
					amRelSeen[dep.ObjOID] = true
					amRelOIDs = append(amRelOIDs, dep.ObjOID)
				}
			case 'i':
				if idx := c.indexes[dep.ObjOID]; idx != nil && !amIdxSeen[idx.OID] {
					amIdxSeen[idx.OID] = true
					amIdxOIDs = append(amIdxOIDs, idx.OID)
					amIdx = append(amIdx, idx)
				}
			}
		}
	}
	for _, fnOID := range extFunctionOIDs {
		for _, dep := range c.findNormalDependents('f', fnOID) {
			switch dep.ObjType {
			case 'O':
				if !opDepSeen[dep.ObjOID] && !inExtDrop(dep.ObjOID) {
					opDepSeen[dep.ObjOID] = true
					opDepOIDs = append(opDepOIDs, dep.ObjOID)
				}
			case 'm', 'q', 'Q':
				key := [2]uint32{uint32(dep.ObjType), dep.ObjOID}
				if !amUserSeen[key] && !inExtDrop(dep.ObjOID) {
					amUserSeen[key] = true
					extAMUsers = append(extAMUsers, dep)
				}
			}
		}
	}
	sort.Slice(amRelOIDs, func(i, j int) bool { return amRelOIDs[i] < amRelOIDs[j] })
	sort.Slice(amIdxOIDs, func(i, j int) bool { return amIdxOIDs[i] < amIdxOIDs[j] })
	sort.Slice(opDepOIDs, func(i, j int) bool { return opDepOIDs[i] < opDepOIDs[j] })
	sort.Slice(extAMUsers, func(i, j int) bool {
		if extAMUsers[i].ObjType != extAMUsers[j].ObjType {
			return extAMUsers[i].ObjType < extAMUsers[j].ObjType
		}
		return extAMUsers[i].ObjOID < extAMUsers[j].ObjOID
	})
	// A user-created cast that references a member type or function is an
	// external dependent too, though it carries no OID of its own.
	var externalCasts []castKey
	for key, cast := range c.castIndex {
		if owner := c.extensionCasts[key]; owner != "" && dropExtNames[owner] {
			continue // the cast goes with the extension that created it
		}
		if inExtDrop(cast.Source) || typeOIDs[cast.Source] || inExtDrop(cast.Target) || typeOIDs[cast.Target] ||
			(cast.Func != 0 && (inExtDrop(cast.Func) || procOIDs[cast.Func])) {
			externalCasts = append(externalCasts, key)
		}
	}
	sort.Slice(externalCasts, func(i, j int) bool {
		if externalCasts[i].source != externalCasts[j].source {
			return externalCasts[i].source < externalCasts[j].source
		}
		return externalCasts[i].target < externalCasts[j].target
	})

	inDropSet := func(objType byte, objOID uint32) bool {
		if inExtDrop(objOID) {
			return true
		}
		switch objType {
		case 'r':
			return relOIDs[objOID]
		case 'i':
			return idxOIDs[objOID] || (c.indexes[objOID] != nil && relOIDs[c.indexes[objOID].RelOID])
		case 's':
			return seqOIDs[objOID] || (c.sequenceByOID[objOID] != nil && relOIDs[c.sequenceByOID[objOID].OwnerRelOID])
		case 'f':
			return procOIDs[objOID]
		case 't':
			return typeOIDs[objOID]
		case 'c':
			return domConOIDs[objOID] || (c.constraints[objOID] != nil && relOIDs[c.constraints[objOID].RelOID])
		case 'g':
			return trigOIDs[objOID] || (c.triggers[objOID] != nil && relOIDs[c.triggers[objOID].RelOID])
		case 'p':
			return c.policies[objOID] != nil && relOIDs[c.policies[objOID].RelOID]
		case 'R':
			return c.rules[objOID] != nil && relOIDs[c.rules[objOID].OwnerRelOID]
		case 'm':
			return inExtDrop(objOID)
		case 'q':
			return inExtDrop(objOID)
		case 'Q':
			return inExtDrop(objOID)
		case 'O':
			return inExtDrop(objOID)
		case 'n':
			return extSchemaOIDs[objOID]
		case 'l':
			return inExtDrop(objOID)
		}
		return false
	}
	sort.Slice(extSchemas, func(i, j int) bool { return extSchemas[i].OID < extSchemas[j].OID })
	for _, s := range extSchemas {
		if err := c.refusePinnedNsObjectIn(s); err != nil {
			return err
		}
	}
	var memberNs []*nsObject
	if c.nsObjs != nil {
		memberNs = c.nsObjs.sorted(func(o *nsObject) bool { return inExtDrop(o.OID) })
	}

	if !cascade {
		extLabel := exts[0].Name
		for _, fdw := range fdws {
			for _, srv := range c.foreignServers {
				if srv.FdwName == fdw.Name && !inExtDrop(srv.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		for _, srv := range servers {
			for _, rel := range c.foreignTablesOfServer(srv.Name) {
				if !inDropSet('r', rel.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		for _, x := range colls {
			for _, dep := range c.findNormalDependents('L', x.coll.OID) {
				if !inDropSet(dep.ObjType, dep.ObjOID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		for _, x := range rels {
			for _, dep := range c.relationDependents(x.rel.OID, 0) {
				if dep.Normal && !inDropSet(dep.ObjType, dep.ObjOID) {
					return errDependentObjects("extension", extLabel)
				}
			}
			if x.rel.RowTypeOID != 0 {
				if bt := c.typeByOID[x.rel.RowTypeOID]; bt != nil {
					for _, depRelOID := range c.typeRelationDependents(bt) {
						if !relOIDs[depRelOID] {
							return errDependentObjects("extension", extLabel)
						}
					}
					for _, dep := range c.typeNormalDependents(bt) {
						if !inDropSet(dep.ObjType, dep.ObjOID) {
							return errDependentObjects("extension", extLabel)
						}
					}
				}
			}
		}
		for _, x := range idxs {
			if x.idx.ConstraintOID != 0 && !inDropSet('c', x.idx.ConstraintOID) {
				return errDependentObjects("extension", extLabel)
			}
			for _, refClass := range []byte{'r', 'i'} {
				for _, dep := range c.findNormalDependents(refClass, x.idx.OID) {
					if !inDropSet(dep.ObjType, dep.ObjOID) {
						return errDependentObjects("extension", extLabel)
					}
				}
			}
		}
		for _, trig := range trigs {
			for _, dep := range c.findNormalDependents('g', trig.OID) {
				if !inDropSet(dep.ObjType, dep.ObjOID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		for _, x := range seqs {
			for _, dep := range c.findNormalDependents('s', x.seq.OID) {
				if !inDropSet(dep.ObjType, dep.ObjOID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		for _, proc := range procs {
			for _, dep := range c.findNormalDependents('f', proc.OID) {
				if !inDropSet(dep.ObjType, dep.ObjOID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		for _, relOID := range amRelOIDs {
			if !relOIDs[relOID] {
				return errDependentObjects("extension", extLabel)
			}
		}
		for _, idxOID := range amIdxOIDs {
			if !idxOIDs[idxOID] {
				return errDependentObjects("extension", extLabel)
			}
		}
		for _, opOID := range opDepOIDs {
			if !inDropSet('O', opOID) {
				return errDependentObjects("extension", extLabel)
			}
		}
		if len(externalCasts) > 0 {
			return errDependentObjects("extension", extLabel)
		}
		if len(extAMUsers) > 0 {
			return errDependentObjects("extension", extLabel)
		}
		for _, bt := range types {
			for _, depRelOID := range c.typeRelationDependents(bt) {
				if !relOIDs[depRelOID] {
					return errDependentObjects("extension", extLabel)
				}
			}
			for _, dep := range c.typeNormalDependents(bt) {
				if !inDropSet(dep.ObjType, dep.ObjOID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		for oid, extName := range c.extensionMembers {
			if !dropExtNames[extName] {
				continue
			}
			for _, refClass := range []byte{'o', 'q', 'Q', 'O', 'n'} {
				for _, dep := range c.findNormalDependents(refClass, oid) {
					if !inDropSet(dep.ObjType, dep.ObjOID) {
						return errDependentObjects("extension", extLabel)
					}
				}
			}
		}
		for _, s := range extSchemas {
			for _, rel := range s.Relations {
				if !inDropSet('r', rel.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for _, idx := range s.Indexes {
				if !inDropSet('i', idx.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for _, seq := range s.Sequences {
				if !inDropSet('s', seq.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for _, bt := range c.typeByOID {
				if bt.Namespace == s.OID && bt.OID >= FirstNormalObjectId && bt.Elem == 0 && bt.Type != 'c' && !inDropSet('t', bt.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for _, up := range c.userProcs {
				if up.Schema.OID == s.OID && !inDropSet('f', up.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for _, ext2 := range c.extensions {
				if ext2.SchemaOID == s.OID && !dropExtNames[ext2.Name] {
					return errDependentObjects("extension", extLabel)
				}
			}
			for oid, nsOID := range c.operatorSchemas {
				if nsOID == s.OID && !inDropSet('O', oid) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for oid, opc := range c.opClasses {
				if opc.Schema == s.OID && !inDropSet('q', oid) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for oid, fam := range c.opFamilies {
				if fam.Schema == s.OID && !inDropSet('Q', oid) {
					return errDependentObjects("extension", extLabel)
				}
			}
			for _, o := range c.nsObjectsIn(s) {
				if !inDropSet(o.dep(), o.OID) {
					return errDependentObjects("extension", extLabel)
				}
			}
		}
		// A member text search object refuses the drop for an object of
		// another depending on it.
		for _, o := range memberNs {
			if c.nsObjectDependedOn(o, inDropSet) {
				return errDependentObjects("extension", extLabel)
			}
		}
	}

	// A member language takes the routines written in it, and PL/pgSQL's
	// routines, plpgsql's members, the languages that call them, under
	// CASCADE; without, either refuses the drop.
	memberLangs := c.sortedLanguages(func(l *procLanguage) bool { return inExtDrop(l.OID) })
	var callerLangs []*procLanguage
	if dropExtNames["plpgsql"] && !c.plpgsqlRoutinesFree {
		callerLangs = c.sortedLanguages(func(l *procLanguage) bool {
			return !inExtDrop(l.OID) && l.callsPLpgSQLRoutines()
		})
	}
	if !cascade {
		if len(callerLangs) > 0 {
			return errDependentObjects("extension", exts[0].Name)
		}
		for _, l := range memberLangs {
			for _, dep := range c.findNormalDependents('l', l.OID) {
				if !inDropSet(dep.ObjType, dep.ObjOID) {
					return errDependentObjects("extension", exts[0].Name)
				}
			}
		}
	}

	// Operator classes belong to the extension, so an index that references
	// one goes with a CASCADE drop too.
	if cascade {
		for oid, extName := range c.extensionMembers {
			if !dropExtNames[extName] {
				continue
			}
			for _, dep := range c.findNormalDependents('o', oid) {
				if dep.ObjType != 'i' || dropIdxOIDs[dep.ObjOID] {
					continue
				}
				idx := c.indexes[dep.ObjOID]
				if idx == nil {
					continue
				}
				cascadeIdxs = append(cascadeIdxs, idx)
				dropIdxOIDs[idx.OID] = true
			}
		}
	}

	for _, x := range rels {
		if c.relationByOID[x.rel.OID] == nil {
			continue
		}
		if cascade {
			c.cascadeDropRelation(x.rel)
			continue
		}
		c.removeRelation(x.schema, x.rel.Name, x.rel)
	}
	for _, x := range idxs {
		if x.schema.Indexes[x.idx.Name] == x.idx {
			if cascade {
				c.dropDependentObject('i', x.idx.OID)
			} else {
				c.removeIndex(x.schema, x.idx.Name, x.idx)
			}
		}
	}
	if cascade {
		for _, relOID := range amRelOIDs {
			if rel := c.relationByOID[relOID]; rel != nil {
				c.cascadeDropRelation(rel)
			}
		}
		for _, idx := range amIdx {
			if c.indexes[idx.OID] == idx {
				c.dropDependentObject('i', idx.OID)
			}
		}
		for _, opOID := range opDepOIDs {
			c.dropDependents('O', opOID)
			c.removeOperator(opOID)
		}
		for _, key := range externalCasts {
			delete(c.castIndex, key)
			delete(c.extensionCasts, key)
		}
		for _, dep := range extAMUsers {
			switch dep.ObjType {
			case 'm':
				c.cascadeDropAccessMethod(dep.ObjOID)
			case 'q':
				c.cascadeDropOpClass(dep.ObjOID)
			case 'Q':
				c.cascadeDropOpFamily(dep.ObjOID)
			}
		}
		var extOpOIDs []uint32
		for oid, extName := range c.extensionMembers {
			if dropExtNames[extName] && c.operByOID[oid] != nil && oid >= FirstNormalObjectId {
				extOpOIDs = append(extOpOIDs, oid)
			}
		}
		sort.Slice(extOpOIDs, func(i, j int) bool { return extOpOIDs[i] < extOpOIDs[j] })
		for _, opOID := range extOpOIDs {
			c.dropDependents('O', opOID)
		}
	}
	for _, idx := range cascadeIdxs {
		if c.indexes[idx.OID] == idx {
			c.dropDependentObject('i', idx.OID)
		}
	}
	for _, x := range seqs {
		if c.sequenceByOID[x.seq.OID] == nil {
			continue
		}
		if cascade && len(c.findNormalDependents('s', x.seq.OID)) > 0 {
			c.dropDependents('s', x.seq.OID)
		}
		if c.sequenceByOID[x.seq.OID] != nil {
			c.removeSequence(x.schema, x.seq)
		}
	}
	for _, proc := range procs {
		if c.userProcs[proc.OID] == nil {
			continue
		}
		if cascade && len(c.findNormalDependents('f', proc.OID)) > 0 {
			c.dropDependents('f', proc.OID)
		}
		if c.userProcs[proc.OID] != nil {
			c.removeFunction(proc.OID, proc.Name)
		}
	}
	for _, bt := range types {
		if c.typeByOID[bt.OID] == nil {
			continue
		}
		if cascade {
			for _, depRelOID := range c.typeRelationDependents(bt) {
				if depRel := c.relationByOID[depRelOID]; depRel != nil {
					c.cascadeDropRelation(depRel)
				}
			}
			c.dropTypeDependents(bt)
		}
		if c.typeByOID[bt.OID] != nil {
			c.deleteUserType(bt)
		}
	}
	if cascade {
		for _, s := range extSchemas {
			if err := c.cascadeDropSchemaContents(s); err != nil {
				return err
			}
		}
	}
	for _, trig := range trigs {
		if c.triggers[trig.OID] == nil {
			continue
		}
		if cascade {
			c.dropDependents('g', trig.OID)
		}
		c.removeTrigger(trig)
	}
	for _, srv := range servers {
		if c.foreignServers[srv.Name] == srv {
			if err := c.dropForeignServer(srv, cascade); err != nil {
				return err
			}
		}
	}
	for _, fdw := range fdws {
		if c.fdws[fdw.Name] == fdw {
			if err := c.dropFdw(fdw, cascade); err != nil {
				return err
			}
		}
	}
	for _, x := range colls {
		if x.schema.Collations[x.coll.Name] != x.coll {
			continue
		}
		if cascade {
			if err := c.cascadeDropCollation(x.schema, x.coll.Name, x.coll.OID); err != nil {
				return err
			}
		} else {
			delete(x.schema.Collations, x.coll.Name)
			c.removeDepsOn('L', x.coll.OID)
		}
		c.removeComments('L', x.coll.OID)
	}
	if cascade {
		for _, l := range callerLangs {
			c.dropLanguage(l, true)
		}
		for _, l := range memberLangs {
			c.dropDependents('l', l.OID)
		}
		for _, o := range memberNs {
			for _, d := range c.nsDependents(o) {
				if !inExtDrop(d.OID) {
					c.dropNsObject(d, true)
				}
			}
			c.dropDependents(o.dep(), o.OID)
		}
	}
	for _, ext := range exts {
		c.removeExtensionMetadata(ext)
	}
	return nil
}

// removeExtensionMetadata unregisters ext and cleans up its extension-member
// tracking, operator classes/families, access methods, comments, and grants.
func (c *Catalog) removeExtensionMetadata(ext *Extension) {
	if ext == nil {
		return
	}
	delete(c.extensions, ext.OID)
	delete(c.extByName, ext.Name)
	c.removeComments('e', ext.OID)
	c.removeDepsOn('e', ext.OID)
	for key, extName := range c.extensionCasts {
		if extName != ext.Name {
			continue
		}
		if !c.isBuiltinCast(key) {
			delete(c.castIndex, key)
		}
		delete(c.extensionCasts, key)
	}
	memberOIDs := map[uint32]bool{}
	for oid, extName := range c.extensionMembers {
		if extName == ext.Name {
			memberOIDs[oid] = true
			delete(c.extensionMembers, oid)
			if evt := c.eventTriggers[oid]; evt != nil {
				c.removeEventTrigger(evt)
			}
			if trig := c.triggers[oid]; trig != nil {
				c.removeTrigger(trig)
			}
			if pol := c.policies[oid]; pol != nil {
				c.removePolicy(pol)
			}
			if con := c.constraints[oid]; con != nil {
				if ownerRel := c.relationByOID[con.RelOID]; ownerRel != nil {
					c.removeConstraint(ownerRel.Schema, con)
				}
			}
			if c.opClasses[oid] != nil {
				c.removeOpClass(oid)
			}
			if c.opFamilies[oid] != nil {
				c.removeOpFamily(oid)
			}
			if c.operByOID[oid] != nil && oid >= FirstNormalObjectId {
				c.removeOperator(oid)
			}
			if c.accessMethods[oid] != nil && oid >= FirstNormalObjectId {
				c.removeAccessMethod(oid)
			}
			if s := c.schemas[oid]; s != nil && oid != PGCatalogNamespace && oid != PGToastNamespace {
				c.deleteSchemaRecord(s)
			}
			if l := c.languageByOID(oid); l != nil {
				c.removeLanguage(l)
			}
			if c.nsObjs != nil {
				if o := c.nsObjs.byOID[oid]; o != nil {
					c.removeNsObject(o)
				}
			}
		}
	}
	if len(memberOIDs) > 0 {
		for key := range c.extensionComments {
			if memberOIDs[key.ObjOID] {
				delete(c.extensionComments, key)
				delete(c.comments, key)
			}
		}
		kept := c.grants[:0]
		for _, g := range c.grants {
			if g.FromExtension && memberOIDs[g.ObjOID] {
				continue
			}
			kept = append(kept, g)
		}
		c.grants = kept
	}
}

// memberNamespace returns the schema of the object oid, for the kinds an
// extension member may be that live in one.
func (c *Catalog) memberNamespace(oid uint32) (uint32, bool) {
	if rel := c.relationByOID[oid]; rel != nil && rel.Schema != nil {
		return rel.Schema.OID, true
	}
	if seq := c.sequenceByOID[oid]; seq != nil && seq.Schema != nil {
		return seq.Schema.OID, true
	}
	if idx := c.indexes[oid]; idx != nil && idx.Schema != nil {
		return idx.Schema.OID, true
	}
	if bt := c.typeByOID[oid]; bt != nil {
		return bt.Namespace, true
	}
	if c.procByOID[oid] != nil {
		return c.procNamespace(oid), true
	}
	if c.operByOID[oid] != nil {
		if oid < FirstNormalObjectId {
			return PGCatalogNamespace, true
		}
		return c.operatorSchemas[oid], true
	}
	if opc := c.opClasses[oid]; opc != nil {
		return opc.Schema, true
	}
	if fam := c.opFamilies[oid]; fam != nil {
		return fam.Schema, true
	}
	if _, uc := collationByOID(c, oid); uc != nil {
		for _, s := range c.schemas {
			if s.Collations[uc.Name] == uc {
				return s.OID, true
			}
		}
	}
	if o := c.nsObjectByOID(oid); o != nil {
		return o.Namespace, true
	}
	return 0, false
}

// extensionsRequiring returns, sorted, the extensions outside names that
// require one in names.
func (c *Catalog) extensionsRequiring(names map[string]bool) []string {
	var out []string
	for _, ext := range c.extensions {
		if names[ext.Name] || c.extensionsDropping[ext.Name] {
			continue
		}
		for _, req := range ext.requires {
			if names[req] {
				out = append(out, ext.Name)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// extensionsReachedByDrop returns the extensions outside names that a
// CASCADE drop of names removes as well, found before anything is removed
// so that each is checked first: one that lives in a member schema or holds
// an object there, one that holds a server using a member wrapper, a foreign table using such a
// server or a member server, or an object using a member collation, and one
// that holds the type or relation a member array, multirange or row type
// belongs to. A column that uses a member collation is dropped alone.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (DEPENDENCY_EXTENSION)
func (c *Catalog) extensionsReachedByDrop(names map[string]bool) []string {
	inDrop := func(oid uint32) bool {
		name := c.extensionMembers[oid]
		return name != "" && names[name]
	}
	seen := map[string]bool{}
	var out []string
	add := func(name string) {
		if name != "" && !names[name] && !seen[name] && !c.extensionsDropping[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	memberSchemas := map[uint32]bool{}
	for _, s := range c.schemas {
		if !inDrop(s.OID) || s.OID == PGCatalogNamespace || s.OID == PGToastNamespace {
			continue
		}
		memberSchemas[s.OID] = true
		for _, ext := range c.extensions {
			if ext.SchemaOID == s.OID {
				add(ext.Name)
			}
		}
	}
	if len(memberSchemas) > 0 {
		for oid, name := range c.extensionMembers {
			if ns, ok := c.memberNamespace(oid); ok && memberSchemas[ns] {
				add(name)
			}
		}
	}
	for _, srv := range c.foreignServers {
		fdw := c.fdws[srv.FdwName]
		if !inDrop(srv.OID) && (fdw == nil || !inDrop(fdw.OID)) {
			continue
		}
		add(c.extensionMembers[srv.OID])
		for _, rel := range c.foreignTablesOfServer(srv.Name) {
			add(c.extensionMembers[rel.OID])
		}
	}
	for _, s := range c.schemas {
		for _, uc := range s.Collations {
			if uc == nil || !inDrop(uc.OID) {
				continue
			}
			for _, dep := range c.findNormalDependents('L', uc.OID) {
				if dep.ObjSubID == 0 {
					add(c.extensionMembers[dep.ObjOID])
				}
			}
		}
	}
	for _, bt := range c.typeByOID {
		if bt.OID < FirstNormalObjectId || !inDrop(bt.OID) {
			continue
		}
		ownerType, ownerRel := c.dependentTypeOwner(bt)
		if ownerType != nil {
			add(c.extensionMembers[ownerType.OID])
		}
		if ownerRel != nil {
			add(c.extensionMembers[ownerRel.OID])
		}
	}
	sort.Strings(out)
	return out
}

// memberDependentType reports whether bt is the implicit array of a user's
// type or a table's row type, and the relation it belongs to if any.
func (c *Catalog) memberDependentType(bt *BuiltinType) (array, rowType bool, rel *Relation) {
	owner, rel := c.dependentTypeOwner(bt)
	if bt.Elem != 0 && bt.Category == 'A' {
		return owner != nil || rel != nil, false, rel
	}
	if bt.Type == 'c' && rel != nil && rel.RelKind != 'c' {
		return false, true, rel
	}
	return false, false, nil
}

// dependentTypeOwner returns the object a dependent type goes with: the
// user type an implicit array or a multirange belongs to, or the relation of
// a row type or composite type, or of the type an array is of.
func (c *Catalog) dependentTypeOwner(bt *BuiltinType) (*BuiltinType, *Relation) {
	switch {
	case bt.Elem != 0 && bt.Category == 'A':
		elem := c.typeByOID[bt.Elem]
		if elem == nil || elem.OID < FirstNormalObjectId {
			return nil, nil
		}
		if _, rel := c.dependentTypeOwner(elem); rel != nil {
			return nil, rel
		}
		return elem, nil
	case bt.Type == 'm':
		for _, rt := range c.rangeTypes {
			if rt.MultirangeOID == bt.OID {
				return c.typeByOID[rt.OID], nil
			}
		}
	case bt.Type == 'c' && bt.RelID != 0:
		return nil, c.relationByOID[bt.RelID]
	}
	return nil, nil
}

// checkPinnedExtensionMembers refuses to drop the extensions named when one
// holds an object the database system requires, which only ALTER EXTENSION
// ADD makes a member: a built-in object other than the public schema.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects (IsPinnedObject)
func (c *Catalog) checkPinnedExtensionMembers(extNames map[string]bool) error {
	pinned := func(what string) error {
		return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop %s because it is required by the database system", what)}
	}
	for oid, extName := range c.extensionMembers {
		if extNames[extName] && oid < FirstNormalObjectId && oid != PublicNamespace {
			if c.typeByOID[oid] != nil {
				return pinned("type " + c.FormatType(oid, -1))
			}
			// The language plpgsql is initdb's but not pinned.
			if l := c.languageByOID(oid); l != nil {
				if !l.pinned() {
					continue
				}
				return pinned("language " + l.Name)
			}
			// So are the snowball template and its dictionaries and
			// configurations.
			if desc, ok := c.pinnedNsMember(oid); ok {
				if desc == "" {
					continue
				}
				return pinned(desc)
			}
			return pinned("system object")
		}
	}
	for key, extName := range c.extensionCasts {
		if extNames[extName] && c.isBuiltinCast(key) {
			return pinned(fmt.Sprintf("cast from %s to %s", c.FormatType(key.source, -1), c.FormatType(key.target, -1)))
		}
	}
	return nil
}

// isBuiltinCast reports whether the catalog's cast for key is one
// PostgreSQL itself defines: no statement makes another cast between the
// same types while it exists.
func (c *Catalog) isBuiltinCast(key castKey) bool {
	if c.castIndex[key] == nil || key.source >= FirstNormalObjectId || key.target >= FirstNormalObjectId {
		return false
	}
	for i := range BuiltinCasts {
		if BuiltinCasts[i].Source == key.source && BuiltinCasts[i].Target == key.target {
			return true
		}
	}
	return false
}

// markExtensionMembers records the objects whose OIDs fall in [first, end)
// as belonging to the extension ext, "" when unknown, as pg_depend's 'e'
// entries do. Every object an extension script creates takes its OID while
// the script runs.
func (c *Catalog) markExtensionMembers(first, end uint32, ext string) {
	for oid := first; oid < end; oid++ {
		c.extensionMembers[oid] = ext
	}
}

// isExtensionMember reports whether the object with this OID belongs to an
// extension. Such objects come and go with their extension, so Diff leaves
// them out.
func (c *Catalog) isExtensionMember(oid uint32) bool {
	_, ok := c.extensionMembers[oid]
	return ok
}

// diffsMemberSetting reports whether Diff compares a comment or grant on the
// object with this OID in c, the from catalog when isFrom, against other.
// On an extension's object, everything is compared while both catalogs have
// the extension. When only from has it, the settings go with the extension;
// when only the target has it, those beyond the script's baseline are the
// user's and are compared. On an object of an unknown extension, which a
// snapshot marks skip_dump, there is no baseline and nothing is compared.
func (c *Catalog) diffsMemberSetting(oid uint32, other *Catalog, isFrom, baseline bool) bool {
	ext, ok := c.extensionMembers[oid]
	switch {
	case !ok:
		return true
	case ext == "":
		return false
	case other.extByName[ext] != nil:
		return true
	default:
		return !isFrom && !baseline
	}
}

// RegisterExtensionSQL allows external code to register extension DDL scripts.
// Once registered, CREATE EXTENSION <name> will execute the provided SQL, on
// every release, in place of a bundled script.
func RegisterExtensionSQL(name, sql string) {
	registeredExtensionScripts[name] = sql
}

// registeredExtensionScripts are the scripts RegisterExtensionSQL gave.
var registeredExtensionScripts = map[string]string{}

// alterExtensionNamespace moves an extension and its relocatable members to
// another schema.
//
// pg: src/backend/commands/extension.c — AlterExtensionNamespace
func (c *Catalog) alterExtensionNamespace(stmt *nodes.AlterObjectSchemaStmt) error {
	name := extractSimpleObjectName(stmt.Object)
	ext := c.extByName[name]
	if ext == nil {
		if stmt.MissingOk {
			return nil
		}
		return errUndefinedObject("extension", name)
	}
	newSchema, err := c.creationSchema(stmt.Newschema)
	if err != nil {
		return err
	}
	// A schema the extension holds cannot hold the extension.
	if c.extensionMembers[newSchema.OID] == ext.Name {
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("cannot move extension %q into schema %q because the extension contains the schema", ext.Name, newSchema.Name)}
	}
	if !ext.Relocatable {
		return &Error{Code: CodeFeatureNotSupported,
			Message: fmt.Sprintf("extension %q does not support SET SCHEMA", ext.Name)}
	}
	oldOID := ext.SchemaOID
	if oldOID == newSchema.OID {
		return nil
	}
	// The move reads the control file of each extension that requires this
	// one, for its no_relocate list.
	// pg: src/backend/commands/extension.c — AlterExtensionNamespace (read_extension_control_file)
	for _, other := range c.extensions {
		if slices.Contains(extensionRequires[other.Name], ext.Name) {
			if err := c.checkExtensionControlPath(); err != nil {
				return err
			}
			break
		}
	}
	oldSchema := c.schemas[oldOID]
	// Moving the first member checks the move.
	// pg: src/backend/commands/alter.c — AlterObjectNamespace_internal
	if oldSchema != nil {
		if err := c.checkSetNamespace(oldSchema, newSchema); err != nil {
			return err
		}
	}

	// Every member in a schema must be in the extension's: ALTER EXTENSION
	// ADD may have taken one from another, or a built-in one. An implicit
	// array, a multirange or a row type moves with what it belongs to.
	for oid, extName := range c.extensionMembers {
		if extName != ext.Name {
			continue
		}
		if bt := c.typeByOID[oid]; bt != nil {
			if owner, rel := c.dependentTypeOwner(bt); owner != nil || rel != nil && rel.RelKind != 'c' {
				continue
			}
		}
		if ns, ok := c.memberNamespace(oid); ok && ns != oldOID {
			return &Error{Code: CodeFeatureNotSupported,
				Message: fmt.Sprintf("extension %q does not support SET SCHEMA", ext.Name)}
		}
	}
	// An implicit array or a table's row type that ADD made a member is not
	// moved on its own. Before 17 the move refuses it, a row type only where
	// its table is not a member as well; from 17 it is passed over, and moves
	// only with what it belongs to.
	//
	// pg: src/backend/commands/typecmds.c — AlterTypeNamespace_oid, AlterTypeNamespaceInternal
	if !c.release.dependentTypesExtensionMembers {
		for _, oid := range slices.Sorted(maps.Keys(c.extensionMembers)) {
			bt := c.typeByOID[oid]
			if bt == nil || c.extensionMembers[oid] != ext.Name || !c.extensionMembershipMoved[oid] {
				continue
			}
			array, rowType, rel := c.memberDependentType(bt)
			switch {
			case array:
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot alter array type %s", c.FormatType(oid, -1))}
			case rowType && c.extensionMembers[rel.OID] != ext.Name:
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%s is a table's row type", c.FormatType(oid, -1))}
			}
		}
	}

	// Only this extension's members move, each with what moves with it
	// whether or not it is a member itself: a relation's row type, array
	// type, indexes and owned sequences, a type's array, and a composite
	// type's relation. ALTER EXTENSION ADD makes only the object it names a
	// member before 17, and never a table's indexes.
	//
	// pg: src/backend/commands/alter.c — AlterObjectNamespace_oid
	moving := map[uint32]bool{}
	movingRels := map[uint32]bool{}
	for oid, extName := range c.extensionMembers {
		if extName != ext.Name {
			continue
		}
		if bt := c.typeByOID[oid]; bt != nil {
			if array, rowType, _ := c.memberDependentType(bt); array || rowType {
				continue
			}
		}
		moving[oid] = true
		rel := c.relationByOID[oid]
		if bt := c.typeByOID[oid]; bt != nil {
			if bt.Array != 0 {
				moving[bt.Array] = true
			}
			if bt.Type == 'c' && bt.RelID != 0 {
				if r := c.relationByOID[bt.RelID]; r != nil && r.RelKind == 'c' {
					rel = r
				}
			}
		}
		if rel == nil {
			continue
		}
		moving[rel.OID] = true
		movingRels[rel.OID] = true
		for _, dep := range []uint32{rel.RowTypeOID, rel.ArrayOID} {
			if dep != 0 {
				moving[dep] = true
			}
		}
		for _, idx := range c.indexesByRel[rel.OID] {
			moving[idx.OID] = true
		}
	}
	for _, seq := range c.sequenceByOID {
		if movingRels[seq.OwnerRelOID] {
			moving[seq.OID] = true
		}
	}
	members := slices.Sorted(maps.Keys(moving))

	// Preflight the target relation namespace before mutating either schema.
	for _, oid := range members {
		rel := c.relationByOID[oid]
		if rel == nil || oldSchema == nil || rel.Schema != oldSchema {
			continue
		}
		if held := newSchema.Relations[rel.Name]; held != nil && held.OID != rel.OID {
			return errDuplicateTable(rel.Name)
		}
		if newSchema.Indexes[rel.Name] != nil || newSchema.Sequences[rel.Name] != nil {
			return errDuplicateTable(rel.Name)
		}
		if newSchema.Relations[rel.Name] == nil {
			if _, ok := relationNamespaceKind(newSchema, rel.Name); ok {
				return errDuplicateTable(rel.Name)
			}
		}
	}
	for _, oid := range members {
		if idx := c.indexes[oid]; idx != nil && oldSchema != nil && idx.Schema == oldSchema {
			if held := newSchema.Indexes[idx.Name]; held != nil && held.OID != idx.OID {
				return errDuplicateObject("index", idx.Name)
			}
			if _, ok := relationNamespaceKind(newSchema, idx.Name); ok && newSchema.Indexes[idx.Name] == nil {
				return errDuplicateTable(idx.Name)
			}
		}
		if seq := c.sequenceByOID[oid]; seq != nil && oldSchema != nil && seq.Schema == oldSchema {
			if held := newSchema.Sequences[seq.Name]; held != nil && held.OID != seq.OID {
				return errDuplicateObject("sequence", seq.Name)
			}
			if _, ok := relationNamespaceKind(newSchema, seq.Name); ok && newSchema.Sequences[seq.Name] == nil {
				return errDuplicateTable(seq.Name)
			}
		}
		if bt := c.typeByOID[oid]; bt != nil && bt.Namespace == oldOID {
			if held := c.typeByName[typeKey{ns: newSchema.OID, name: bt.TypeName}]; held != nil && held.OID != bt.OID {
				return errDuplicateObject("type", bt.TypeName)
			}
		}
		if up := c.userProcs[oid]; up != nil && oldSchema != nil && up.Schema == oldSchema {
			// pg_proc's uniqueness ignores whether the routine is a function,
			// procedure, or aggregate.
			for _, other := range c.findUserProcsByName(newSchema, up.Name) {
				if other.OID == up.OID {
					continue
				}
				if slices.Equal(c.procByOID[other.OID].ArgTypes, c.procByOID[up.OID].ArgTypes) {
					return errDuplicateFunction(up.Name)
				}
			}
		}
		if opc := c.opClasses[oid]; opc != nil && opc.Schema == oldOID {
			for _, other := range c.opClasses {
				if other.OID == opc.OID || other.Schema != newSchema.OID || other.AMOID != opc.AMOID {
					continue
				}
				if other.Name == opc.Name {
					return errDuplicateObject("operator class", opc.Name)
				}
			}
		}
		if fam := c.opFamilies[oid]; fam != nil && fam.Schema == oldOID {
			for _, other := range c.opFamilies {
				if other.OID == fam.OID || other.Schema != newSchema.OID || other.AMOID != fam.AMOID {
					continue
				}
				if other.Name == fam.Name {
					return errDuplicateObject("operator family", fam.Name)
				}
			}
		}
		if oldSchema != nil {
			if uc := oldSchema.Collations[collationNameByOID(oldSchema, oid)]; uc != nil && uc.OID == oid {
				if newSchema.Collations[uc.Name] != nil || newSchema.OID == PGCatalogNamespace && isBuiltinCollationName(uc.Name) {
					return errDuplicateObject("collation", uc.Name)
				}
			}
		}
		if o := c.nsObjectByOID(oid); o != nil && o.Namespace == oldOID && c.nsCollision(o.kind, newSchema.OID, o.Name, o) != nil {
			return errNamespaceConflict(o.desc(), o.Name, newSchema)
		}
		if op := c.operByOID[oid]; op != nil && c.operatorSchemas[oid] == oldOID {
			for _, other := range c.operByKey[operKey{name: op.Name, left: op.Left, right: op.Right}] {
				otherNS := uint32(PGCatalogNamespace)
				if other.OID >= FirstNormalObjectId {
					otherNS = c.operatorSchemas[other.OID]
				}
				if other.OID != op.OID && otherNS == newSchema.OID {
					return errDuplicateObject("operator", op.Name)
				}
			}
		}
	}

	for _, oid := range members {
		if rel := c.relationByOID[oid]; rel != nil && oldSchema != nil && rel.Schema == oldSchema {
			delete(oldSchema.Relations, rel.Name)
			newSchema.Relations[rel.Name] = rel
			rel.Schema = newSchema
			for _, con := range c.consByRel[rel.OID] {
				con.Namespace = newSchema.OID
			}
		}
		if idx := c.indexes[oid]; idx != nil && oldSchema != nil && idx.Schema == oldSchema {
			delete(oldSchema.Indexes, idx.Name)
			newSchema.Indexes[idx.Name] = idx
			idx.Schema = newSchema
		}
		if seq := c.sequenceByOID[oid]; seq != nil && oldSchema != nil && seq.Schema == oldSchema {
			delete(oldSchema.Sequences, seq.Name)
			newSchema.Sequences[seq.Name] = seq
			seq.Schema = newSchema
		}
		if bt := c.typeByOID[oid]; bt != nil && bt.Namespace == oldOID {
			bt = c.ownType(bt)
			delete(c.typeByName, typeKey{ns: oldOID, name: bt.TypeName})
			bt.Namespace = newSchema.OID
			c.typeByName[typeKey{ns: newSchema.OID, name: bt.TypeName}] = bt
			if rt := c.rangeTypes[oid]; rt != nil {
				rt.Namespace = newSchema.OID
			}
		}
		if up := c.userProcs[oid]; up != nil && oldSchema != nil && up.Schema == oldSchema {
			up.Schema = newSchema
		}
		if c.operatorSchemas[oid] == oldOID {
			c.operatorSchemas[oid] = newSchema.OID
		}
		if opc := c.opClasses[oid]; opc != nil && opc.Schema == oldOID {
			opc.Schema = newSchema.OID
		}
		if fam := c.opFamilies[oid]; fam != nil && fam.Schema == oldOID {
			fam.Schema = newSchema.OID
		}
		if oldSchema != nil {
			if uc := oldSchema.Collations[collationNameByOID(oldSchema, oid)]; uc != nil && uc.OID == oid {
				if newSchema.Collations == nil {
					newSchema.Collations = make(map[string]*UserCollation)
				}
				delete(oldSchema.Collations, uc.Name)
				newSchema.Collations[uc.Name] = uc
				c.syncRenamedUserCollationRefs(uc.OID, newSchema.Name, uc.Name)
			}
		}
		if evt := c.eventTriggers[oid]; evt != nil {
			_ = evt
		}
		if o := c.nsObjectByOID(oid); o != nil && o.Namespace == oldOID {
			r := c.namedObjects()
			r.remove(o)
			o.Namespace = newSchema.OID
			r.add(o)
		}
	}
	ext.SchemaOID = newSchema.OID
	return nil
}

// collationNameByOID returns the name of the collation oid in s, "" when s
// holds none.
func collationNameByOID(s *Schema, oid uint32) string {
	for name, uc := range s.Collations {
		if uc != nil && uc.OID == oid {
			return name
		}
	}
	return ""
}

// ExecAlterObjectDependsStmt handles ALTER ... [NO] DEPENDS ON EXTENSION.
//
// pg: src/backend/commands/alter.c — ExecAlterObjectDependsStmt
func (c *Catalog) ExecAlterObjectDependsStmt(stmt *nodes.AlterObjectDependsStmt) error {
	var objType byte
	var objOID uint32

	switch stmt.ObjectType {
	case nodes.OBJECT_MATVIEW:
		var schemaName, relName string
		if stmt.Relation != nil {
			schemaName = stmt.Relation.Schemaname
			relName = stmt.Relation.Relname
		}
		_, rel, err := c.findRelation(schemaName, relName)
		if err != nil {
			// A relation PostgreSQL defines is found, and is no
			// materialized view.
			// pg: src/backend/catalog/objectaddress.c — get_relation_by_qualified_name
			if c.systemRelationNamed(schemaName, relName) != nil && missingObject(err) {
				return errWrongObjectType(relName, "a materialized view")
			}
			return err
		}
		if rel.RelKind != 'm' {
			return errWrongObjectType(relName, "a materialized view")
		}
		objType, objOID = 'r', rel.OID

	case nodes.OBJECT_INDEX:
		var schemaName, relName string
		if stmt.Relation != nil {
			schemaName = stmt.Relation.Schemaname
			relName = stmt.Relation.Relname
		}
		_, idx, err := c.findIndexRelation(schemaName, relName)
		if err != nil {
			// pg: src/backend/catalog/objectaddress.c — get_relation_by_qualified_name
			if c.systemRelationNamed(schemaName, relName) != nil && missingObject(err) {
				return errWrongObjectType(relName, "an index")
			}
			return err
		}
		objType, objOID = 'i', idx.OID

	case nodes.OBJECT_TRIGGER:
		var schemaName, relName string
		if stmt.Relation != nil {
			schemaName = stmt.Relation.Schemaname
			relName = stmt.Relation.Relname
		}
		rel, err := c.findTriggerTargetRelation(schemaName, relName)
		if err != nil {
			return err
		}
		_, trigName := extractObjectName(stmt.Object)
		var found *Trigger
		if rel != nil {
			for _, trig := range c.triggersByRel[rel.OID] {
				if trig.Name == trigName {
					found = trig
					break
				}
			}
		}
		if found == nil {
			return errUndefinedTrigger(trigName, relName)
		}
		objType, objOID = 'g', found.OID

	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE:
		owa, ok := stmt.Object.(*nodes.ObjectWithArgs)
		if !ok {
			return errInvalidParameterValue("ALTER ... DEPENDS ON EXTENSION requires a routine specification")
		}
		bp, err := c.lookupFuncWithArgs(stmt.ObjectType, owa)
		if err != nil {
			return err
		}
		objType, objOID = 'f', bp.OID

	default:
		return errInvalidParameterValue(fmt.Sprintf("unsupported AlterObjectDependsStmt object type: %d", stmt.ObjectType))
	}

	_, extName := extractObjectName(stmt.Extname)
	ext := c.extByName[extName]
	if ext == nil {
		return errUndefinedObject("extension", extName)
	}

	if stmt.Remove {
		n := 0
		for _, d := range c.deps {
			if d.ObjType == objType && d.ObjOID == objOID && d.ObjSubID == 0 &&
				d.RefType == 'e' && d.RefOID == ext.OID && d.DepType == DepAutoExtension {
				continue
			}
			c.deps[n] = d
			n++
		}
		c.deps = c.deps[:n]
		return nil
	}

	for _, d := range c.deps {
		if d.ObjType == objType && d.ObjOID == objOID && d.ObjSubID == 0 &&
			d.RefType == 'e' && d.RefOID == ext.OID && d.DepType == DepAutoExtension {
			return nil
		}
	}
	c.recordDependency(objType, objOID, 0, 'e', ext.OID, 0, DepAutoExtension)
	return nil
}

// findTriggerTargetRelation implements PostgreSQL's table_openrv check in
// get_object_address_relobject: missing schema is 3F000, missing relation is
// 42P01, indexes and composite types are 42809, and sequences pass table_open
// with nil *Relation so get_trigger_oid reports 42704.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address_relobject
// pg: src/backend/access/table/table.c — validate_relation_kind
func (c *Catalog) findTriggerTargetRelation(schemaName, relName string) (*Relation, error) {
	checkInSchema := func(s *Schema) (*Relation, bool, error) {
		if s.Indexes[relName] != nil {
			return nil, true, errWrongObjectType(relName, "a table")
		}
		if r := s.Relations[relName]; r != nil {
			if r.RelKind == 'c' {
				return nil, true, errWrongObjectType(relName, "a table")
			}
			return r, true, nil
		}
		if s.Sequences[relName] != nil {
			return nil, true, nil
		}
		return nil, false, nil
	}

	if schemaName != "" {
		s := c.schemaByName[schemaName]
		if s == nil {
			return nil, errUndefinedSchema(schemaName)
		}
		rel, found, err := checkInSchema(s)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, errUndefinedTable(relName)
		}
		return rel, nil
	}

	for _, nsOID := range c.searchPathWithCatalog() {
		s := c.schemas[nsOID]
		if s == nil {
			continue
		}
		rel, found, err := checkInSchema(s)
		if err != nil {
			return nil, err
		}
		if found {
			return rel, nil
		}
	}
	return nil, errUndefinedTable(relName)
}

// checkExtensionFileName checks the name of an extension, or of one of its
// versions, what names, which names its script files:
// it may not be empty, hold "--" or a directory separator, or begin or end
// with "-".
//
// pg: src/backend/commands/extension.c — check_valid_extension_name, check_valid_version_name
func checkExtensionFileName(what, name string) error {
	if name == "" || strings.Contains(name, "--") || strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") || strings.Contains(name, "/") {
		return errInvalidParameterValue(fmt.Sprintf("invalid %s: %q", what, name))
	}
	return nil
}
