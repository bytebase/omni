package catalog

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// Limits on VACUUM's options.
//
// pg: src/include/commands/vacuum.h, src/include/storage/bufmgr.h
const (
	maxParallelWorkerLimit = 1024
	minBasVacRingSizeKB    = 128
	maxBasVacRingSizeKB    = 16 * 1024 * 1024
)

// execVacuum runs what VACUUM and ANALYZE check before they change
// anything: the options, then the relations named, each of which must exist,
// then, relation by relation, the column list ANALYZE reads. The work itself
// changes nothing the catalog holds.
//
// pg: src/backend/commands/vacuum.c — ExecVacuum, vacuum, expand_vacuum_rel
// pg: src/backend/commands/analyze.c — analyze_rel, do_analyze_rel
func (c *Catalog) execVacuum(stmt *nodes.VacuumStmt) error {
	var analyze, full, disablePageSkipping, onlyDatabaseStats bool
	processToast := true
	nworkers := 0
	ringSize := -1
	otherOptions := false // an option ONLY_DATABASE_STATS may not be given with
	if stmt.Options != nil {
		for _, item := range stmt.Options.Items {
			opt, ok := item.(*nodes.DefElem)
			if !ok {
				continue
			}
			name := opt.Defname
			switch {
			case name == "verbose":
				if _, err := defGetBoolean(opt); err != nil {
					return err
				}
			case name == "skip_locked":
				on, err := defGetBoolean(opt)
				if err != nil {
					return err
				}
				otherOptions = otherOptions || on
			case name == "buffer_usage_limit":
				kb, ok := parseMemoryKB(defGetString(opt))
				if !ok || (kb != 0 && (kb < minBasVacRingSizeKB || kb > maxBasVacRingSizeKB)) {
					return &Error{
						Code:    CodeInvalidParameterValue,
						Message: fmt.Sprintf("BUFFER_USAGE_LIMIT option must be 0 or between %d kB and %d kB", minBasVacRingSizeKB, maxBasVacRingSizeKB),
					}
				}
				ringSize = kb
			case !stmt.IsVacuumCmd:
				return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("unrecognized %s option %q", "ANALYZE", name)}
			case name == "analyze", name == "freeze", name == "full", name == "disable_page_skipping",
				name == "process_main", name == "process_toast", name == "truncate", name == "skip_database_stats",
				name == "only_database_stats":
				on, err := defGetBoolean(opt)
				if err != nil {
					return err
				}
				switch name {
				case "analyze":
					analyze = on
				case "full":
					full = on
				case "disable_page_skipping":
					disablePageSkipping = on
				case "process_toast":
					processToast = on
				case "only_database_stats":
					onlyDatabaseStats = on
				}
				switch name {
				case "analyze", "freeze", "full", "disable_page_skipping", "skip_database_stats":
					otherOptions = otherOptions || on
				}
			case name == "index_cleanup":
				// No value is auto; so is 'auto', and anything else is a
				// Boolean.
				if opt.Arg != nil && !strings.EqualFold(defGetString(opt), "auto") {
					if _, err := defGetBoolean(opt); err != nil {
						return err
					}
				}
			case name == "parallel":
				if opt.Arg == nil {
					return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("parallel option requires a value between 0 and %d", maxParallelWorkerLimit)}
				}
				n, err := defGetInt32(opt)
				if err != nil {
					return err
				}
				if n < 0 || n > maxParallelWorkerLimit {
					return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("parallel workers for vacuum must be between 0 and %d", maxParallelWorkerLimit)}
				}
				nworkers = n
			default:
				return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("unrecognized %s option %q", "VACUUM", name)}
			}
		}
	}
	if !stmt.IsVacuumCmd {
		analyze = true
	}
	if full && nworkers > 0 {
		return &Error{Code: CodeFeatureNotSupported, Message: "VACUUM FULL cannot be performed in parallel"}
	}
	if ringSize != -1 && full && !analyze {
		return &Error{Code: CodeFeatureNotSupported, Message: "BUFFER_USAGE_LIMIT cannot be specified for VACUUM FULL"}
	}
	var rels []*nodes.VacuumRelation
	if stmt.Rels != nil {
		for _, item := range stmt.Rels.Items {
			if vr, ok := item.(*nodes.VacuumRelation); ok && vr.Relation != nil {
				rels = append(rels, vr)
			}
		}
	}
	if !analyze {
		for _, vr := range rels {
			if vr.VaCols != nil && len(vr.VaCols.Items) > 0 {
				return &Error{Code: CodeFeatureNotSupported, Message: "ANALYZE option must be specified when a column list is provided"}
			}
		}
	}
	if full && disablePageSkipping {
		return &Error{Code: CodeFeatureNotSupported, Message: "VACUUM option DISABLE_PAGE_SKIPPING cannot be used with FULL"}
	}
	if full && !processToast {
		return &Error{Code: CodeFeatureNotSupported, Message: "PROCESS_TOAST required with VACUUM FULL"}
	}
	if onlyDatabaseStats {
		if len(rels) > 0 {
			return &Error{Code: CodeFeatureNotSupported, Message: "ONLY_DATABASE_STATS cannot be specified with a list of tables"}
		}
		if otherOptions {
			return &Error{Code: CodeFeatureNotSupported, Message: "ONLY_DATABASE_STATS cannot be specified with other VACUUM options"}
		}
	}

	// Every relation named is looked up before any is processed.
	type target struct {
		rel  *Relation
		kind byte
		cols *nodes.List
	}
	targets := make([]target, 0, len(rels))
	for _, vr := range rels {
		rel, kind, known, err := c.lookupVacuumRelation(vr.Relation)
		if err != nil {
			return err
		}
		if known {
			targets = append(targets, target{rel: rel, kind: kind, cols: vr.VaCols})
		}
	}
	for _, t := range targets {
		// vacuum_rel skips what it cannot vacuum, and ANALYZE with it.
		if stmt.IsVacuumCmd {
			switch t.kind {
			case 'r', 'm', 't', 'p':
			default:
				continue
			}
		}
		if !analyze || t.rel == nil {
			continue
		}
		switch t.kind {
		case 'r', 'm':
		case 'f':
			if err := c.checkForeignTableHandler(t.rel); err != nil {
				return err
			}
		case 'p':
			// A partitioned table is analyzed only through its children.
			if len(c.findChildRelations(t.rel.OID)) == 0 {
				continue
			}
		default:
			continue
		}
		if err := checkAnalyzeColumns(t.rel, t.cols); err != nil {
			return err
		}
	}
	return nil
}

// lookupVacuumRelation finds a relation VACUUM or ANALYZE names, of any
// kind, as RangeVarGetRelidExtended does. known is false for a name the
// catalog cannot answer for: one in a system or temporary schema, whose
// relations it does not hold (or holds only for the session that made
// them), or an unqualified pg_ name, which may be a system catalog's.
//
// pg: src/backend/catalog/namespace.c — RangeVarGetRelidExtended
func (c *Catalog) lookupVacuumRelation(rv *nodes.RangeVar) (rel *Relation, kind byte, known bool, err error) {
	if err := c.checkDatabaseQualifier(rv.Catalogname); err != nil {
		return nil, 0, false, err
	}
	name := rv.Relname
	if rv.Schemaname != "" {
		s := c.schemaByName[rv.Schemaname]
		if k, ok := schemaRelationKind(s, name); ok {
			return s.Relations[name], k, true, nil
		}
		switch {
		case rv.Schemaname == "pg_catalog", rv.Schemaname == "information_schema", rv.Schemaname == "pg_toast",
			isTempSchemaName(rv.Schemaname):
			return nil, 0, false, nil
		}
		if s == nil {
			return nil, 0, false, errUndefinedSchema(rv.Schemaname)
		}
		return nil, 0, false, &Error{Code: CodeUndefinedTable, Message: fmt.Sprintf("relation \"%s.%s\" does not exist", rv.Schemaname, name)}
	}
	for _, nsOID := range c.searchPathWithCatalog() {
		s := c.schemas[nsOID]
		if k, ok := schemaRelationKind(s, name); ok {
			return s.Relations[name], k, true, nil
		}
	}
	if strings.HasPrefix(name, "pg_") {
		return nil, 0, false, nil
	}
	return nil, 0, false, errUndefinedTable(name)
}

// schemaRelationKind is relationNamespaceKind for a schema that may be nil.
func schemaRelationKind(s *Schema, name string) (byte, bool) {
	if s == nil {
		return 0, false
	}
	return relationNamespaceKind(s, name)
}

// checkForeignTableHandler refuses to analyze a foreign table whose
// foreign-data wrapper has no handler, which GetFdwRoutineForRelation asks
// for. A wrapper with one is taken to analyze the table.
//
// pg: src/backend/foreign/foreign.c — GetFdwRoutineByServerId
func (c *Catalog) checkForeignTableHandler(rel *Relation) error {
	srv := c.foreignServers[rel.ForeignServer]
	if srv == nil {
		return nil
	}
	fdw := c.fdws[srv.FdwName]
	if fdw == nil || fdw.Handler != "" || fdw.HandlerOID != 0 {
		return nil
	}
	return &Error{
		Code:    CodeObjectNotInPrerequisiteState,
		Message: fmt.Sprintf("foreign-data wrapper %q has no handler", fdw.Name),
	}
}

// checkAnalyzeColumns checks ANALYZE's column list against the relation:
// each a user column of it, none twice.
//
// pg: src/backend/commands/analyze.c — do_analyze_rel
func checkAnalyzeColumns(rel *Relation, cols *nodes.List) error {
	if cols == nil {
		return nil
	}
	seen := make(map[int]bool, len(cols.Items))
	for _, item := range cols.Items {
		col := stringVal(item)
		idx, ok := rel.colByName[col]
		if !ok {
			return &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q of relation %q does not exist", col, rel.Name)}
		}
		if seen[idx] {
			return &Error{Code: CodeDuplicateColumn, Message: fmt.Sprintf("column %q of relation %q appears more than once", col, rel.Name)}
		}
		seen[idx] = true
	}
	return nil
}

// defGetBoolean reads a Boolean option: no value is true, and otherwise 0,
// 1, true, false, on or off.
//
// pg: src/backend/commands/define.c — defGetBoolean
func defGetBoolean(d *nodes.DefElem) (bool, error) {
	if d.Arg == nil {
		return true, nil
	}
	if i, ok := d.Arg.(*nodes.Integer); ok {
		switch i.Ival {
		case 0:
			return false, nil
		case 1:
			return true, nil
		}
	} else {
		switch strings.ToLower(defGetString(d)) {
		case "true", "on":
			return true, nil
		case "false", "off":
			return false, nil
		}
	}
	return false, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a Boolean value", d.Defname)}
}

// defGetInt32 reads an integer option.
//
// pg: src/backend/commands/define.c — defGetInt32
func defGetInt32(d *nodes.DefElem) (int, error) {
	if i, ok := d.Arg.(*nodes.Integer); ok {
		return int(i.Ival), nil
	}
	return 0, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires an integer value", d.Defname)}
}

// defGetString reads an option's value as text.
//
// pg: src/backend/commands/define.c — defGetString
func defGetString(d *nodes.DefElem) string {
	switch v := d.Arg.(type) {
	case *nodes.Integer:
		return strconv.FormatInt(int64(v.Ival), 10)
	case *nodes.Float:
		return v.Fval
	case *nodes.Boolean:
		if v.Boolval {
			return "true"
		}
		return "false"
	case *nodes.String:
		return v.Str
	case *nodes.TypeName:
		_, name := typeNameParts(v)
		return name
	case *nodes.A_Star:
		return "*"
	}
	return ""
}

// parseMemoryKB reads a memory size in kB, as parse_int does for a
// GUC_UNIT_KB setting: a number, which may have a fraction, followed by an
// optional unit (B, kB, MB, GB or TB) and rounded to whole kB.
//
// pg: src/backend/utils/misc/guc.c — parse_int, convert_to_base_unit
func parseMemoryKB(s string) (int, bool) {
	s = strings.TrimSpace(s)
	end := 0
	for end < len(s) && (s[end] == '.' || s[end] == '-' || s[end] == '+' || (s[end] >= '0' && s[end] <= '9')) {
		end++
	}
	val, err := strconv.ParseFloat(s[:end], 64)
	if err != nil {
		return 0, false
	}
	mult := 1.0
	switch strings.TrimSpace(s[end:]) {
	case "":
	case "B":
		mult = 1.0 / 1024
	case "kB":
	case "MB":
		mult = 1024
	case "GB":
		mult = 1024 * 1024
	case "TB":
		mult = 1024 * 1024 * 1024
	default:
		return 0, false
	}
	kb := math.Round(val * mult)
	if kb > math.MaxInt32 || kb < math.MinInt32 {
		return 0, false
	}
	return int(kb), true
}
