package mssql

import (
	"reflect"

	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
	"github.com/bytebase/omni/review"
)

// Statement is the result of parsing a single SQL statement.
type Statement struct {
	// Text is the SQL text including trailing semicolon if present.
	Text string
	// AST is the inner statement node. Nil for empty statements.
	AST ast.Node

	// ByteStart is the inclusive start byte offset in the original SQL.
	ByteStart int
	// ByteEnd is the exclusive end byte offset in the original SQL.
	ByteEnd int

	// Start is the start position (line:column) in the original SQL.
	Start Position
	// End is the exclusive end position (line:column) in the original SQL.
	End Position
}

// Position represents a location in source text.
type Position struct {
	// Line is 1-based line number.
	Line int
	// Column is 1-based column in code points.
	Column int
}

// Empty returns true if this statement has no meaningful content.
func (s *Statement) Empty() bool {
	return s.AST == nil
}

// Parse splits and parses a SQL string into statements.
// Each statement includes the text, AST, and byte/line positions.
func Parse(sql string) ([]Statement, error) {
	return statements(sql, parser.Parse)
}

// ParseScript is Parse through parser.ParseScript: it also refuses a
// statement where SQL Server refuses it in its batch.
func ParseScript(sql string) ([]Statement, error) {
	return statements(sql, parser.ParseScript)
}

func statements(sql string, parse func(string) (*ast.List, error)) ([]Statement, error) {
	list, err := parse(sql)
	if err != nil {
		return nil, err
	}
	if list == nil || len(list.Items) == 0 {
		return nil, nil
	}

	idx := review.Index(sql)

	var stmts []Statement
	prevEnd := 0

	for _, item := range list.Items {
		if item == nil {
			continue
		}

		loc := nodeLoc(item)

		// Text starts where the previous statement ended.
		start := prevEnd

		// Text ends after the semicolon following the statement, or at the Loc.End.
		end := loc.End
		if end <= start {
			end = len(sql)
		}
		// Scan past trailing whitespace to find the semicolon.
		j := end
		for j < len(sql) && isSpace(sql[j]) {
			j++
		}
		if j < len(sql) && sql[j] == ';' {
			end = j + 1
		}

		// Start position points to the AST node start, while Text preserves any
		// preceding separators that belong to this statement segment.
		contentStart := loc.Start
		if contentStart < start || contentStart > end {
			contentStart = start
			for contentStart < end && isSpace(sql[contentStart]) {
				contentStart++
			}
		}

		stmts = append(stmts, Statement{
			Text:      sql[start:end],
			AST:       item,
			ByteStart: start,
			ByteEnd:   end,
			Start:     positionAt(idx, contentStart),
			End:       positionAt(idx, end),
		})

		prevEnd = end
	}
	return stmts, nil
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// nodeLoc extracts the Loc field from an AST node using reflection.
func nodeLoc(n ast.Node) ast.Loc {
	v := reflect.ValueOf(n)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() == reflect.Struct {
		f := v.FieldByName("Loc")
		if f.IsValid() && f.Type() == reflect.TypeOf(ast.Loc{}) {
			return f.Interface().(ast.Loc)
		}
	}
	return ast.NoLoc()
}

// positionAt converts a byte offset into a Position through the shared index:
// lines are 1-based, columns are 1-based and counted in code points, the
// units Bytebase's Position uses.
func positionAt(idx *review.Text, offset int) Position {
	line, column := idx.Position(offset)
	return Position{Line: line, Column: column}
}
