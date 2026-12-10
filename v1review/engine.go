package v1review

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/bytebase/omni/v1review/code"
)

// PosMode selects where an Engine places advice by default.
type PosMode uint8

const (
	// PosFindingStart places advice at the finding's Start, else at the
	// statement's first non-whitespace character.
	PosFindingStart PosMode = iota
	// PosContentStart places advice on the statement's first non-whitespace
	// line.
	PosContentStart
	// PosFindingOrFirstLine places advice at the finding's Start, else on the
	// statement's first line.
	PosFindingOrFirstLine
)

// PosFunc returns where the advice for a finding in a statement points.
type PosFunc[N any] func(Statement[N], Finding) *Position

// EngineOptions configures an Engine.
type EngineOptions[N any] struct {
	// Mode is where advice goes unless a rule says otherwise.
	Mode PosMode
	// ByteOffsetLine returns the 1-based line of a byte offset; nil is
	// RuneLine.
	ByteOffsetLine func(sql string, byteOffset int) int32
	// TiDBQuirks keeps the positions, statement text and messages the TiDB
	// advisors used where they differed from the MySQL ones.
	TiDBQuirks bool
	// IsAlterTable and CreateTableLocStart serve TiDBQuirks positions.
	IsAlterTable        func(N) bool
	CreateTableLocStart func(N) (int, bool)
}

// Engine renders one engine's findings as V1 advice and holds the engine's
// rules by rule type name.
type Engine[N any] struct {
	// rules and liveRules are the engine's rules by rule type name; a
	// LiveRule reads the live database.
	rules     map[string]Rule[N]
	liveRules map[string]LiveRule[N]

	byteOffsetLine      func(sql string, byteOffset int) int32
	defaultPos          PosFunc[N]
	tidbQuirks          bool
	isAlterTable        func(N) bool
	createTableLocStart func(N) (int, bool)
}

// NewEngine returns an Engine with no rules.
func NewEngine[N any](opt EngineOptions[N]) *Engine[N] {
	e := &Engine[N]{
		rules:               make(map[string]Rule[N]),
		liveRules:           make(map[string]LiveRule[N]),
		byteOffsetLine:      opt.ByteOffsetLine,
		tidbQuirks:          opt.TiDBQuirks,
		isAlterTable:        opt.IsAlterTable,
		createTableLocStart: opt.CreateTableLocStart,
	}
	if e.byteOffsetLine == nil {
		e.byteOffsetLine = RuneLine
	}
	switch opt.Mode {
	case PosContentStart:
		e.defaultPos = e.PosContentStart
	case PosFindingOrFirstLine:
		e.defaultPos = e.PosFindingOrFirstLine
	default:
		e.defaultPos = e.PosFinding
	}
	return e
}

// AddRules adds rules, by rule type name, to e. An engine package calls it
// while building its Engine.
func (e *Engine[N]) AddRules(rules map[string]Rule[N]) {
	maps.Copy(e.rules, rules)
}

// AddLiveRules adds live rules, by rule type name, to e. An engine package
// calls it while building its Engine.
func (e *Engine[N]) AddLiveRules(rules map[string]LiveRule[N]) {
	maps.Copy(e.liveRules, rules)
}

// Rules returns a copy of e's rules by rule type name.
func (e *Engine[N]) Rules() map[string]Rule[N] {
	return maps.Clone(e.rules)
}

// LiveRules returns a copy of e's live rules by rule type name.
func (e *Engine[N]) LiveRules() map[string]LiveRule[N] {
	return maps.Clone(e.liveRules)
}

func (e *Engine[N]) pos(posFn []PosFunc[N]) PosFunc[N] {
	if len(posFn) > 0 && posFn[0] != nil {
		return posFn[0]
	}
	return e.defaultPos
}

func (e *Engine[N]) absLine(stmt Statement[N], byteOffset int) int {
	return stmt.BaseLine() + int(e.byteOffsetLine(stmt.Text, byteOffset))
}

func (*Engine[N]) stmtPos(stmt Statement[N], line int32) *Position {
	return LinePosition(stmt.BaseLine() + int(line))
}

// FirstTokenLine returns the script line of the statement's first
// non-whitespace character.
func (e *Engine[N]) FirstTokenLine(stmt Statement[N]) int {
	return e.absLine(stmt, firstNonSpaceIndex(stmt.Text))
}

// FindingLine returns the statement line of the finding's Start, or of the
// statement's first non-whitespace character when the finding has no range.
func (e *Engine[N]) FindingLine(text string, f Finding) int32 {
	offset := f.Start
	if f.Start == 0 && f.End == 0 {
		offset = contentStartIndex(text)
	}
	return e.byteOffsetLine(text, offset)
}

// ContentStartLine returns the line of text's first non-whitespace character.
func (e *Engine[N]) ContentStartLine(text string) int32 {
	if idx := contentStartIndex(text); idx > 0 {
		return e.byteOffsetLine(text, idx)
	}
	return 1
}

// ContentEndLine returns the line of text's last character that is neither
// whitespace nor a semicolon.
func (e *Engine[N]) ContentEndLine(text string) int32 {
	trimmed := strings.TrimRight(text, " \t\n\r;")
	if len(trimmed) <= 1 {
		return 1
	}
	return e.byteOffsetLine(text, len(trimmed)-1)
}

func (e *Engine[N]) findLineByName(text, name string) int32 {
	if name != "" {
		if idx := strings.Index(text, name); idx >= 0 {
			return e.byteOffsetLine(text, idx)
		}
	}
	return e.ContentStartLine(text)
}

// PosContentStart points at the statement's first non-whitespace line.
func (e *Engine[N]) PosContentStart(stmt Statement[N], _ Finding) *Position {
	return e.stmtPos(stmt, e.ContentStartLine(stmt.Text))
}

// PosContentEnd points at the statement's last line holding more than
// whitespace and semicolons.
func (e *Engine[N]) PosContentEnd(stmt Statement[N], _ Finding) *Position {
	return e.stmtPos(stmt, e.ContentEndLine(stmt.Text))
}

// PosFinding points at the finding's Start, else at the statement's first
// non-whitespace character.
func (e *Engine[N]) PosFinding(stmt Statement[N], f Finding) *Position {
	if e.tidbQuirks {
		if f.Start == 0 && f.End == 0 {
			return LinePosition(e.FirstTokenLine(stmt))
		}
		return LinePosition(e.absLine(stmt, f.Start))
	}
	return e.stmtPos(stmt, e.FindingLine(stmt.Text, f))
}

// PosStatement points where PosFinding points for a finding with no range.
func (e *Engine[N]) PosStatement(stmt Statement[N], _ Finding) *Position {
	return e.PosFinding(stmt, Finding{})
}

// PosFindingOrFirstLine points at the finding's Start, else at the
// statement's first line.
func (e *Engine[N]) PosFindingOrFirstLine(stmt Statement[N], f Finding) *Position {
	line := int32(1)
	if f.Start != 0 || f.End != 0 {
		line = e.byteOffsetLine(stmt.Text, f.Start)
	}
	return e.stmtPos(stmt, line)
}

// PosSearchOrStart points at the line holding the finding's Search, else at
// the statement's first non-whitespace line.
func (e *Engine[N]) PosSearchOrStart(stmt Statement[N], f Finding) *Position {
	line := e.ContentStartLine(stmt.Text)
	if f.Search != "" {
		line = e.findLineByName(stmt.Text, f.Search)
	}
	return e.stmtPos(stmt, line)
}

// PosNameOrStart points at the line holding the finding's Name, else at the
// statement's first non-whitespace line.
func (e *Engine[N]) PosNameOrStart(stmt Statement[N], f Finding) *Position {
	return e.stmtPos(stmt, e.findLineByName(stmt.Text, f.Name))
}

// PosStmtStart points where the splitter placed the statement.
func (*Engine[N]) PosStmtStart(stmt Statement[N], _ Finding) *Position {
	return stmt.Start
}

// PosNil points nowhere.
func (*Engine[N]) PosNil(Statement[N], Finding) *Position {
	return nil
}

func (e *Engine[N]) posAbsOrFinding(stmt Statement[N], f Finding) *Position {
	if e.tidbQuirks {
		return LinePosition(e.absLine(stmt, f.Start))
	}
	return e.stmtPos(stmt, e.FindingLine(stmt.Text, f))
}

func (e *Engine[N]) posStatementAbsOrStmt(stmt Statement[N], f Finding) *Position {
	if e.tidbQuirks {
		return LinePosition(e.absLine(stmt, f.Start))
	}
	return e.PosStatement(stmt, f)
}

func (e *Engine[N]) posFindingOrTiDBFirstToken(stmt Statement[N], f Finding) *Position {
	if e.tidbQuirks {
		return e.PosStatement(stmt, f)
	}
	return e.PosFinding(stmt, f)
}

func (e *Engine[N]) posBaseLineTwice(stmt Statement[N], f Finding) *Position {
	if e.tidbQuirks {
		return LinePosition(e.absLine(stmt, f.Start))
	}
	p := e.stmtPos(stmt, e.FindingLine(stmt.Text, f))
	p.Line += int32(stmt.BaseLine())
	return p
}

func (e *Engine[N]) posAllowlist(stmt Statement[N], f Finding) *Position {
	if e.tidbQuirks {
		if e.createTableLocStart != nil {
			if start, ok := e.createTableLocStart(stmt.Node); ok && f.Start != max(start, 0) {
				return LinePosition(e.absLine(stmt, f.Start))
			}
		}
		return LinePosition(e.FirstTokenLine(stmt))
	}
	return e.posBaseLineTwice(stmt, f)
}

func (e *Engine[N]) posAlterFirstToken(stmt Statement[N], f Finding) *Position {
	if e.tidbQuirks {
		if e.isAlterTable != nil && e.isAlterTable(stmt.Node) {
			return LinePosition(e.FirstTokenLine(stmt))
		}
		return LinePosition(e.absLine(stmt, f.Start))
	}
	return e.PosFinding(stmt, f)
}

func (e *Engine[N]) posSearchOrFinding(stmt Statement[N], f Finding) *Position {
	line := e.FindingLine(stmt.Text, f)
	if f.Search != "" {
		line = e.findLineByName(stmt.Text, f.Search)
	}
	return e.stmtPos(stmt, line)
}

func (e *Engine[N]) stmtText(stmt Statement[N], rawOnTiDB bool) string {
	if e.tidbQuirks && rawOnTiDB {
		return stmt.Text
	}
	return strings.TrimSpace(stmt.Text)
}

// TrimmedText returns text without surrounding whitespace and trailing
// semicolons.
func TrimmedText(text string) string {
	return strings.TrimRight(strings.TrimSpace(text), ";")
}

func contentStartIndex(text string) int {
	for i, c := range text {
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			return i
		}
	}
	return 0
}

func firstNonSpaceIndex(text string) int {
	for i, ch := range text {
		if !unicode.IsSpace(ch) {
			return i
		}
	}
	return 0
}

func one[N any](nodes []N, i int) []N { return nodes[i : i+1 : i+1] }

func advice(c code.Code, content string, p *Position) Advice {
	return Advice{Code: c, Content: content, Start: p}
}

// FmtName returns a content formatter printing the finding's Name.
func (*Engine[N]) FmtName(format string) func(Statement[N], Finding) string {
	return func(_ Statement[N], f Finding) string { return fmt.Sprintf(format, f.Name) }
}

// FmtTableCol returns a content formatter printing the finding's Table and
// Name.
func (*Engine[N]) FmtTableCol(format string) func(Statement[N], Finding) string {
	return func(_ Statement[N], f Finding) string { return fmt.Sprintf(format, f.Table, f.Name) }
}

// FmtStmt returns a content formatter printing the statement's trimmed text.
func (*Engine[N]) FmtStmt(format string) func(Statement[N], Finding) string {
	return func(stmt Statement[N], _ Finding) string { return fmt.Sprintf(format, TrimmedText(stmt.Text)) }
}

// FmtLimit returns a number rule's content formatter printing the limit.
func (*Engine[N]) FmtLimit(format string) func(Statement[N], Finding, int) string {
	return func(_ Statement[N], _ Finding, limit int) string { return fmt.Sprintf(format, limit) }
}

// FmtFindingName returns a content formatter printing the finding's Name.
func FmtFindingName(format string) func(Finding) string {
	return func(f Finding) string { return fmt.Sprintf(format, f.Name) }
}

// BacktickName prints the finding's Name in backticks.
func BacktickName(f Finding) string { return fmt.Sprintf("`%s`", f.Name) }

// DoubleQuotedName prints the finding's Name in double quotes, unescaped.
func DoubleQuotedName(f Finding) string { return fmt.Sprintf(`"%s"`, f.Name) }

// SimpleConst judges each statement alone and prints a fixed message.
func (e *Engine[N]) SimpleConst(fn func([]N) []Finding, c code.Code, msg string, posFn ...PosFunc[N]) Rule[N] {
	return e.SimpleStmt(fn, c, func(Statement[N], Finding) string { return msg }, posFn...)
}

// SimpleStmt judges each statement alone with a fixed advice code.
func (e *Engine[N]) SimpleStmt(fn func([]N) []Finding, c code.Code, content func(Statement[N], Finding) string, posFn ...PosFunc[N]) Rule[N] {
	return e.StmtNodes(fn, func(stmt Statement[N], f Finding) (code.Code, string, bool) {
		return c, content(stmt, f), true
	}, posFn...)
}

// StmtNodes judges each statement alone and renders each finding.
func (e *Engine[N]) StmtNodes(fn func([]N) []Finding, render func(Statement[N], Finding) (code.Code, string, bool), posFn ...PosFunc[N]) Rule[N] {
	return e.Stmt(func(nodes []N, _ string) []Finding { return fn(nodes) }, render, posFn...)
}

// Stmt judges each statement alone, given its text too.
func (e *Engine[N]) Stmt(fn func([]N, string) []Finding, render func(Statement[N], Finding) (code.Code, string, bool), posFn ...PosFunc[N]) Rule[N] {
	pos := e.pos(posFn)
	return func(in *Input[N]) ([]Advice, error) {
		var out []Advice
		for i, stmt := range in.Statements {
			for _, f := range fn(one(in.Nodes, i), stmt.Text) {
				if c, content, ok := render(stmt, f); ok {
					out = append(out, advice(c, content, pos(stmt, f)))
				}
			}
		}
		return out, nil
	}
}

// StmtCtx judges each statement alone with a judgment prepare resolves once
// per review; a nil judgment reports nothing.
func (e *Engine[N]) StmtCtx(
	prepare func(*Input[N]) (func([]N) []Finding, error),
	render func(*Input[N], Statement[N], Finding) (code.Code, string, bool),
	posFn ...PosFunc[N],
) Rule[N] {
	pos := e.pos(posFn)
	return func(in *Input[N]) ([]Advice, error) {
		fn, err := prepare(in)
		if err != nil || fn == nil {
			return nil, err
		}
		var out []Advice
		for i, stmt := range in.Statements {
			for _, f := range fn(one(in.Nodes, i)) {
				if c, content, ok := render(in, stmt, f); ok {
					out = append(out, advice(c, content, pos(stmt, f)))
				}
			}
		}
		return out, nil
	}
}

// Batch judges the statements together and renders each finding.
func (e *Engine[N]) Batch(fn func(*Input[N]) []Finding, render func([]Statement[N], Finding) (code.Code, string, *Position, bool)) Rule[N] {
	return func(in *Input[N]) ([]Advice, error) {
		var out []Advice
		for _, f := range fn(in) {
			if c, content, p, ok := render(in.Statements, f); ok {
				out = append(out, advice(c, content, p))
			}
		}
		return out, nil
	}
}

// BatchNodes judges the statements' nodes together.
func (e *Engine[N]) BatchNodes(fn func([]N) []Finding, render func([]Statement[N], Finding) (code.Code, string, *Position, bool)) Rule[N] {
	return e.Batch(func(in *Input[N]) []Finding { return fn(in.Nodes) }, render)
}

// SimpleBatch judges the statements together with a fixed advice code,
// keeping only findings of filterCode when it is set.
func (e *Engine[N]) SimpleBatch(fn func(*Input[N]) []Finding, c code.Code, filterCode Code, content func(Finding) string, posFn ...PosFunc[N]) Rule[N] {
	pos := e.pos(posFn)
	return e.Batch(fn, func(stmts []Statement[N], f Finding) (code.Code, string, *Position, bool) {
		if filterCode != "" && f.Code != filterCode {
			return 0, "", nil, false
		}
		var p *Position
		if f.Statement >= 0 && f.Statement < len(stmts) {
			p = pos(stmts[f.Statement], f)
		}
		return c, content(f), p, true
	})
}

// SimpleBatchNodes is SimpleBatch on the nodes alone.
func (e *Engine[N]) SimpleBatchNodes(fn func([]N) []Finding, c code.Code, filterCode Code, content func(Finding) string, posFn ...PosFunc[N]) Rule[N] {
	return e.SimpleBatch(func(in *Input[N]) []Finding { return fn(in.Nodes) }, c, filterCode, content, posFn...)
}

// SimpleBatchDB is SimpleBatch on the nodes and the current database.
func (e *Engine[N]) SimpleBatchDB(fn func([]N, string) []Finding, c code.Code, filterCode Code, content func(Finding) string, posFn ...PosFunc[N]) Rule[N] {
	return e.SimpleBatch(func(in *Input[N]) []Finding { return fn(in.Nodes, in.CurrentDatabase) }, c, filterCode, content, posFn...)
}

// SchemaBatch judges the statements together against a snapshot; a judgment
// that reads a snapshot Bytebase did not hold fails as V1 did.
func (e *Engine[N]) SchemaBatch(
	adviceCode code.Code,
	content func(*Input[N], Finding) string,
	eval func(*Input[N]) ([]Finding, *Schema, error),
	posFn ...PosFunc[N],
) Rule[N] {
	pos := e.pos(posFn)
	return func(in *Input[N]) ([]Advice, error) {
		findings, read, err := eval(in)
		if err != nil {
			if err == ErrSchemaMissing && read == nil {
				panicNilSchema()
			}
			return nil, err
		}
		var out []Advice
		for _, f := range findings {
			out = append(out, advice(adviceCode, content(in, f), pos(in.Statements[f.Statement], f)))
		}
		return out, nil
	}
}

// OrZero returns the schema, or the empty schema for nil.
func (s *Schema) OrZero() Schema {
	if s == nil {
		return Schema{}
	}
	return *s
}

// IndexTotalNumberLimit judges INDEX_TOTAL_NUMBER_LIMIT against Final.
func (e *Engine[N]) IndexTotalNumberLimit(fn func([]N, int, Schema) ([]Finding, error), content func(Finding, int) string, posFn ...PosFunc[N]) Rule[N] {
	return e.SchemaBatch(
		code.IndexCountExceedsLimit,
		func(in *Input[N], f Finding) string { return content(f, in.Payload.Number.Number) },
		func(in *Input[N]) ([]Finding, *Schema, error) {
			limit, err := requireNumber(in, "number_payload is required for this rule")
			if err != nil {
				return nil, nil, err
			}
			findings, err := fn(in.Nodes, limit, in.Final.OrZero())
			return findings, in.Final, err
		},
		posFn...,
	)
}

// NumberStmt judges each statement alone against the number payload.
func (e *Engine[N]) NumberStmt(fn func([]N, int) []Finding, positiveOnly bool, c code.Code, content func(Statement[N], Finding, int) string, posFn ...PosFunc[N]) Rule[N] {
	return e.numberStmtWithMsg(fn, "", positiveOnly, c, content, posFn...)
}

func (e *Engine[N]) numberStmtWithMsg(fn func([]N, int) []Finding, missingMsg string, positiveOnly bool, c code.Code, content func(Statement[N], Finding, int) string, posFn ...PosFunc[N]) Rule[N] {
	if missingMsg == "" {
		missingMsg = "number_payload is required for this rule"
	}
	return e.StmtCtx(
		func(in *Input[N]) (func([]N) []Finding, error) {
			limit, err := requireNumber(in, missingMsg)
			if err != nil || (positiveOnly && limit <= 0) {
				return nil, err
			}
			return func(nodes []N) []Finding { return fn(nodes, limit) }, nil
		},
		func(in *Input[N], stmt Statement[N], f Finding) (code.Code, string, bool) {
			return c, content(stmt, f, in.Payload.Number.Number), true
		},
		posFn...,
	)
}

// StringArrayStmt judges each statement alone against the string array
// payload, keeping only findings of filterCode when it is set.
func (e *Engine[N]) StringArrayStmt(fn func([]N, []string) []Finding, missingMsg string, c code.Code, filterCode Code, content func(Statement[N], Finding) string, posFn ...PosFunc[N]) Rule[N] {
	if missingMsg == "" {
		missingMsg = "string_array_payload is required for this rule"
	}
	return e.StmtCtx(
		func(in *Input[N]) (func([]N) []Finding, error) {
			list, err := requireStrings(in, missingMsg)
			if err != nil {
				return nil, err
			}
			return func(nodes []N) []Finding { return fn(nodes, list) }, nil
		},
		func(_ *Input[N], stmt Statement[N], f Finding) (code.Code, string, bool) {
			if filterCode != "" && f.Code != filterCode {
				return 0, "", false
			}
			return c, content(stmt, f), true
		},
		posFn...,
	)
}

// ColumnRequiredConfig configures Engine.ColumnRequired.
type ColumnRequiredConfig[N any] struct {
	Fn func([]N, []string) []Finding
	// Batch judges the statements together rather than one at a time.
	Batch bool
	// SameGroup reports whether two consecutive findings print as one
	// advice; nil groups every finding of a statement.
	SameGroup func(a, b Finding) bool
	// TableFmt prints the table and the missing columns.
	TableFmt string
	QuoteCol bool
	Pos      PosFunc[N]
}

// ColumnRequired judges COLUMN_REQUIRED, printing a table's missing columns
// in one advice.
func (e *Engine[N]) ColumnRequired(cfg ColumnRequiredConfig[N]) Rule[N] {
	pos := cfg.Pos
	if pos == nil {
		pos = e.defaultPos
	}
	tableFmt := cfg.TableFmt
	if tableFmt == "" {
		tableFmt = "Table %q requires columns: %s"
	}
	renderGroups := func(stmts []Statement[N], stmtIdx int, findings []Finding, out []Advice) []Advice {
		for j := 0; j < len(findings); {
			f := findings[j]
			var missing []string
			for ; j < len(findings) && (cfg.SameGroup == nil || cfg.SameGroup(f, findings[j])); j++ {
				col := findings[j].Name
				if cfg.QuoteCol {
					col = fmt.Sprintf("%q", col)
				}
				missing = append(missing, col)
			}
			idx := stmtIdx
			if idx < 0 {
				idx = f.Statement
			}
			out = append(out, advice(code.NoRequiredColumn, fmt.Sprintf(tableFmt, f.Table, strings.Join(missing, ", ")), pos(stmts[idx], f)))
		}
		return out
	}
	return func(in *Input[N]) ([]Advice, error) {
		list, err := requireStrings(in, "string_array_payload is required for column required rule")
		if err != nil {
			return nil, err
		}
		if cfg.Batch {
			return renderGroups(in.Statements, -1, cfg.Fn(in.Nodes, list), nil), nil
		}
		var out []Advice
		for i := range in.Statements {
			out = renderGroups(in.Statements, i, cfg.Fn(one(in.Nodes, i), list), out)
		}
		return out, nil
	}
}

// NamingRule judges a regular expression naming rule statement by statement.
func (e *Engine[N]) NamingRule(
	fn func([]N, NamingConfig) ([]Finding, error),
	adviceCode code.Code,
	missingMsg string,
	kind string,
	checkLength bool,
	subject func(Finding) string,
	posFn ...PosFunc[N],
) Rule[N] {
	if missingMsg == "" {
		missingMsg = "naming_payload is required for this rule"
	}
	pos := e.pos(posFn)
	return func(in *Input[N]) ([]Advice, error) {
		payload := in.Payload.Naming
		if payload == nil {
			return nil, errors.New(missingMsg)
		}
		maxLength := 0
		if checkLength {
			maxLength = payload.MaxLength
			if maxLength == 0 {
				maxLength = DefaultNameLengthLimit
			}
		}
		cfg := NamingConfig{Pattern: payload.Format, MaxLength: maxLength}
		if _, err := cfg.Compile(); err != nil {
			return nil, fmt.Errorf("failed to compile regex format %q: %w", payload.Format, err)
		}
		var out []Advice
		for i, stmt := range in.Statements {
			findings, err := fn(one(in.Nodes, i), cfg)
			if err != nil {
				return nil, err
			}
			for _, f := range findings {
				var content string
				switch f.Code {
				case NameMismatch:
					content = fmt.Sprintf("%s mismatches %s naming convention, naming format should be %q", subject(f), kind, payload.Format)
				case NameTooLong:
					if !checkLength {
						continue
					}
					content = fmt.Sprintf("%s mismatches %s naming convention, its length should be within %d characters", subject(f), kind, maxLength)
				default:
					continue
				}
				out = append(out, advice(adviceCode, content, pos(stmt, f)))
			}
		}
		return out, nil
	}
}

// NamingIdentifierCase judges NAMING_IDENTIFIER_CASE. With alwaysUpper the
// payload may be missing and upper case is required.
func (e *Engine[N]) NamingIdentifierCase(fn func([]N, CaseConfig) []Finding, alwaysUpper bool, posFn ...PosFunc[N]) Rule[N] {
	return e.StmtCtx(
		func(in *Input[N]) (func([]N) []Finding, error) {
			payload := in.Payload.NamingCase
			if !alwaysUpper && payload == nil {
				return nil, errors.New("naming_case_payload is required for this rule")
			}
			cfg := CaseConfig{Upper: payload != nil && payload.Upper}
			return func(nodes []N) []Finding { return fn(nodes, cfg) }, nil
		},
		func(in *Input[N], _ Statement[N], f Finding) (code.Code, string, bool) {
			caseLabel := "lower"
			if alwaysUpper || (in.Payload.NamingCase != nil && in.Payload.NamingCase.Upper) {
				caseLabel = "upper"
			}
			return code.NamingCaseMismatch, fmt.Sprintf("Identifier %q should be %s case", f.Name, caseLabel), true
		},
		posFn...,
	)
}

// TemplateNamingConfig configures Engine.TemplateNaming. Exactly one of
// FnNoErr and FnNoSchema is set.
type TemplateNamingConfig[N any] struct {
	FnNoErr    func([]N, TemplateConfig, Schema) []Finding
	FnNoSchema func([]N, TemplateConfig) ([]Finding, error)
	Code       code.Code
	// Kind names the object in messages, such as "Index".
	Kind string
	// ErrTitle titles a PatternInvalid advice; empty derives it from Kind.
	ErrTitle string
	// InvalidFmt prints a PatternInvalid finding's Detail.
	InvalidFmt string
	// InvalidContent, when set, prints a PatternInvalid finding instead.
	InvalidContent func(Statement[N], Finding) string
	// NilInvalidPos places a PatternInvalid advice nowhere.
	NilInvalidPos bool
	// BacktickQuote quotes names in backticks rather than double quotes.
	BacktickQuote bool
	Pos           PosFunc[N]
}

// TemplateNaming judges a template naming rule (NAMING_INDEX_*) statement by
// statement against Original. A template holding a token the rule gives no
// value to is an error.
func (e *Engine[N]) TemplateNaming(cfg TemplateNamingConfig[N]) Rule[N] {
	pos := cfg.Pos
	if pos == nil {
		pos = e.defaultPos
	}
	errTitle := cfg.ErrTitle
	if errTitle == "" {
		errTitle = "Internal error for " + strings.ToLower(cfg.Kind) + " naming convention rule"
	}
	invalidFmt := cfg.InvalidFmt
	if invalidFmt == "" {
		invalidFmt = "Failed to compile regex: %s"
	}
	q := `"`
	if cfg.BacktickQuote {
		q = "`"
	}
	quote := func(s string) string { return q + s + q }
	return func(in *Input[N]) ([]Advice, error) {
		payload, maxLength, err := requireNaming(in, "naming_payload is required for this rule")
		if err != nil {
			return nil, err
		}
		if token := UnknownTemplateToken(in.Type, payload.Format); token != "" {
			return nil, fmt.Errorf("invalid template %s for rule %s", token, in.Type)
		}
		tcfg := TemplateConfig{Format: payload.Format, MaxLength: maxLength}
		schema := in.Original.OrZero()
		var out []Advice
		for i, stmt := range in.Statements {
			var findings []Finding
			if cfg.FnNoErr != nil {
				findings = cfg.FnNoErr(one(in.Nodes, i), tcfg, schema)
			} else if cfg.FnNoSchema != nil {
				findings, err = cfg.FnNoSchema(one(in.Nodes, i), tcfg)
				if err != nil {
					return nil, err
				}
			}
			for _, f := range findings {
				p := pos(stmt, f)
				switch f.Code {
				case PatternInvalid:
					if cfg.NilInvalidPos {
						p = nil
					}
					var content string
					if cfg.InvalidContent != nil {
						content = cfg.InvalidContent(stmt, f)
					} else {
						content = fmt.Sprintf(invalidFmt, f.Detail)
					}
					out = append(out, Advice{Code: code.Internal, Title: errTitle, Content: content, Start: p})
				case NameMismatch:
					out = append(out, advice(cfg.Code, fmt.Sprintf("%s in table %s mismatches the naming convention, expect %q but found %s", cfg.Kind, quote(f.Table), f.Pattern, quote(f.Name)), p))
				case NameTooLong:
					out = append(out, advice(cfg.Code, fmt.Sprintf("%s %s in table %s mismatches the naming convention, its length should be within %d characters", cfg.Kind, quote(f.Name), quote(f.Table), maxLength), p))
				default:
				}
			}
		}
		return out, nil
	}
}

// CompatEntry is how SCHEMA_BACKWARD_COMPATIBILITY prints one finding code:
// its advice code, a message format, and whether it is always a warning.
type CompatEntry struct {
	Code    code.Code
	Format  string
	Warning bool
}

// StandardCompatEntries is the compatibility advice PostgreSQL and the MySQL
// family give.
var StandardCompatEntries = map[Code]CompatEntry{
	IncompatibleDropDatabase:  {Code: code.CompatibilityDropDatabase},
	IncompatibleRenameTable:   {Code: code.CompatibilityRenameTable},
	IncompatibleDropTable:     {Code: code.CompatibilityDropTable},
	IncompatibleRenameColumn:  {Code: code.CompatibilityRenameColumn},
	IncompatibleDropColumn:    {Code: code.CompatibilityDropColumn},
	IncompatibleAddPrimaryKey: {Code: code.CompatibilityAddPrimaryKey},
	IncompatibleAddUniqueKey:  {Code: code.CompatibilityAddUniqueKey},
	IncompatibleAddForeignKey: {Code: code.CompatibilityAddForeignKey},
	IncompatibleAddCheck:      {Code: code.CompatibilityAddCheck},
	IncompatibleAlterCheck:    {Code: code.CompatibilityAlterCheck},
	IncompatibleAlterColumn:   {Code: code.CompatibilityAlterColumn},
}

// BackwardCompatibility judges SCHEMA_BACKWARD_COMPATIBILITY across the
// statements; nil entries are StandardCompatEntries.
func (e *Engine[N]) BackwardCompatibility(fn func(*Input[N]) []Finding, entries map[Code]CompatEntry, content func(Statement[N], Finding, string) string, posFn ...PosFunc[N]) Rule[N] {
	if entries == nil {
		entries = StandardCompatEntries
	}
	pos := e.pos(posFn)
	return func(in *Input[N]) ([]Advice, error) {
		var out []Advice
		for _, f := range fn(in) {
			entry, ok := entries[f.Code]
			if !ok {
				continue
			}
			stmt := in.Statements[f.Statement]
			a := advice(entry.Code, content(stmt, f, entry.Format), pos(stmt, f))
			a.Warning = entry.Warning
			out = append(out, a)
		}
		return out, nil
	}
}

// WhereDisallowFuncAndCalc judges
// STATEMENT_WHERE_DISALLOW_FUNCTIONS_AND_CALCULATIONS statement by statement;
// with dedup, a repeated message on one line prints once.
func (e *Engine[N]) WhereDisallowFuncAndCalc(prepare func(*Input[N]) func([]N) []Finding, dedup bool, posFn ...PosFunc[N]) Rule[N] {
	pos := e.pos(posFn)
	return func(in *Input[N]) ([]Advice, error) {
		fn := prepare(in)
		var out []Advice
		for i, stmt := range in.Statements {
			for _, f := range fn(one(in.Nodes, i)) {
				var content string
				switch f.Code {
				case FunctionOnIndexedColumn:
					content = fmt.Sprintf("Function %q is applied to indexed column %q in the WHERE clause, which prevents index usage", f.Value, f.Name)
				case CalculationOnIndexedColumn:
					content = fmt.Sprintf("Calculation is applied to indexed column %q in the WHERE clause, which prevents index usage", f.Name)
				default:
					continue
				}
				p := pos(stmt, f)
				if dedup && slices.ContainsFunc(out, func(a Advice) bool {
					return a.Content == content && lineOf(a.Start) == lineOf(p)
				}) {
					continue
				}
				out = append(out, advice(code.StatementDisallowFunctionsAndCalculations, content, p))
			}
		}
		return out, nil
	}
}

func lineOf(p *Position) int32 {
	if p == nil {
		return 0
	}
	return p.Line
}

// ColumnComment judges COLUMN_COMMENT across the statements, for engines
// whose judgment takes the requirement and length as values. A missing
// payload is an error only once there is a finding.
func (e *Engine[N]) ColumnComment(fn func(*Input[N], bool, int) []Finding, nilMaxLength int, nonPositiveIsMaxInt bool, formatCol func(Finding) string, posFn ...PosFunc[N]) Rule[N] {
	return e.commentBatch("column", "Column", ColumnCommentMissing, ColumnCommentTooLong, formatCol,
		func(in *Input[N]) []Finding {
			required, maxLength := true, nilMaxLength
			if p := in.Payload.Comment; p != nil {
				required, maxLength = p.Required, p.MaxLength
				if maxLength <= 0 {
					if nonPositiveIsMaxInt {
						maxLength = math.MaxInt
					} else {
						maxLength = -1
					}
				}
			}
			return fn(in, required, maxLength)
		},
		posFn...,
	)
}

// TableComment judges TABLE_COMMENT across the statements.
func (e *Engine[N]) TableComment(fn func(*Input[N], *TableCommentConfig) []Finding, formatTable func(Finding) string, posFn ...PosFunc[N]) Rule[N] {
	return e.commentBatch("table", "Table", TableCommentMissing, TableCommentTooLong, formatTable,
		func(in *Input[N]) []Finding {
			var cfg *TableCommentConfig
			if p := in.Payload.Comment; p != nil {
				cfg = &TableCommentConfig{Required: p.Required, MaxLength: p.MaxLength}
			}
			return fn(in, cfg)
		},
		posFn...,
	)
}

func (e *Engine[N]) commentBatch(lowerKind, titleKind string, missingCode, tooLongCode Code, formatTarget func(Finding) string, eval func(*Input[N]) []Finding, posFn ...PosFunc[N]) Rule[N] {
	pos := e.pos(posFn)
	missingErr := fmt.Sprintf("comment_convention_payload is required for %s comment rule", lowerKind)
	return func(in *Input[N]) ([]Advice, error) {
		payload := in.Payload.Comment
		var out []Advice
		for _, f := range eval(in) {
			if payload == nil {
				return nil, errors.New(missingErr)
			}
			target := formatTarget(f)
			var a Advice
			switch f.Code {
			case missingCode:
				a = advice(code.CommentEmpty, fmt.Sprintf("Comment is required for %s %s", lowerKind, target), nil)
			case tooLongCode:
				a = advice(code.CommentTooLong, fmt.Sprintf("%s %s comment is too long. The length of comment should be within %d characters", titleKind, target, payload.MaxLength), nil)
			default:
				continue
			}
			a.Start = pos(in.Statements[f.Statement], f)
			out = append(out, a)
		}
		return out, nil
	}
}

// PriorBackupConfig configures Engine.PriorBackup.
type PriorBackupConfig[N any] struct {
	Check func(in *Input[N], facts PriorBackupFacts) ([]Finding, error)
	// Render prints the findings it knows; the rest print as every engine
	// prints them.
	Render     func(stmts []Statement[N], nodes []N, f Finding) (code.Code, string, *Position, bool)
	DefaultPos *Position
	// MixedLine places PriorBackupMixedDDLAndDML on a statement's line.
	MixedLine func(Statement[N]) int
}

// PriorBackup judges BUILTIN_PRIOR_BACKUP_CHECK against Input.PriorBackup.
func (e *Engine[N]) PriorBackup(cfg PriorBackupConfig[N]) Rule[N] {
	return func(in *Input[N]) ([]Advice, error) {
		findings, err := cfg.Check(in, *in.PriorBackup)
		if err != nil {
			return nil, err
		}
		var mixedLine func(int) int
		if cfg.MixedLine != nil {
			mixedLine = func(idx int) int { return cfg.MixedLine(in.Statements[idx]) }
		}
		var out []Advice
		for _, f := range findings {
			var (
				c       code.Code
				content string
				p       *Position
				ok      bool
			)
			if cfg.Render != nil {
				c, content, p, ok = cfg.Render(in.Statements, in.Nodes, f)
			}
			if !ok {
				c, content, p, ok = priorBackupAdvice(f, cfg.DefaultPos, mixedLine)
			}
			if ok {
				out = append(out, advice(c, content, p))
			}
		}
		return out, nil
	}
}

func priorBackupAdvice(f Finding, defaultPos *Position, mixedLine func(int) int) (code.Code, string, *Position, bool) {
	switch f.Code {
	case PriorBackupScriptTooLarge:
		return code.BuiltinPriorBackupCheck, fmt.Sprintf("The size of the SQL statements exceeds the maximum limit of %s bytes for backup", f.Value), defaultPos, true
	case PriorBackupMixedDDLAndDML:
		pos := defaultPos
		if mixedLine != nil {
			pos = LinePosition(mixedLine(f.Statement))
		}
		return code.BuiltinPriorBackupCheck, "Prior backup cannot deal with mixed DDL and DML statements", pos, true
	case PriorBackupDDLInBatch:
		return code.BuiltinPriorBackupCheck, "Prior backup cannot deal with mixed DDL and DML statements", defaultPos, true
	case PriorBackupDatabaseMissing:
		return code.DatabaseNotExists, fmt.Sprintf("Need database %q to do prior backup but it does not exist", f.Name), defaultPos, true
	case PriorBackupMixedDMLOnTable:
		return code.BuiltinPriorBackupCheck, fmt.Sprintf("Prior backup cannot handle mixed DML statements on the same table %q", f.Table), defaultPos, true
	case PriorBackupTooManyDMLStatements:
		return code.BuiltinPriorBackupCheck, fmt.Sprintf("Prior backup cannot handle more than %s DML statements across different tables", f.Value), defaultPos, true
	default:
		return 0, "", nil, false
	}
}

var primaryKeyNameRe = regexp.MustCompile(`(?i)PRIMARY\s+KEY\s+` + "`?" + `(\w+)` + "`?" + `\s*\(`)

func keyName(stmtText string, f Finding, tidbQuirks bool) string {
	if !tidbQuirks && f.Name == "" && f.Value == KeyPrimary {
		if m := primaryKeyNameRe.FindStringSubmatch(stmtText); len(m) >= 2 {
			return m[1]
		}
	}
	return f.Name
}
