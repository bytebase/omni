package catalog

import (
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	pgparser "github.com/bytebase/omni/pg/parser"
	"google.golang.org/protobuf/proto"
)

// SetIndexClauses sets the parts of index that its CREATE INDEX states beside
// its name, method and key expressions, statement being what pg_get_indexdef
// writes. The statement is split at its keywords and not parsed, so that one of
// a release newer than the parser reads too.
func SetIndexClauses(index *metadatapb.IndexMetadata, statement string) {
	tokens := pgparser.Tokenize(strings.TrimRight(statement, "; \n"))
	text := func(from, to int) string {
		if from >= to {
			return ""
		}
		return statement[tokens[from].Loc:tokens[to-1].End]
	}
	// closing returns the index past the parenthesis that closes the one at i.
	closing := func(i int) int {
		for depth := 0; i < len(tokens); i++ {
			switch tokens[i].Type {
			case '(':
				depth++
			case ')':
				if depth--; depth == 0 {
					return i + 1
				}
			default:
			}
		}
		return i
	}
	is := func(i int, types ...int) bool {
		return i < len(tokens) && slices.Contains(types, tokens[i].Type)
	}
	// name returns the index past the possibly qualified name at i.
	name := func(i int) int {
		for i++; is(i, '.'); i += 2 {
		}
		return min(i, len(tokens))
	}
	// items calls f with the bounds of each item of the list whose opening
	// parenthesis is at i, and returns the index past the list.
	items := func(i int, f func(from, to int)) int {
		end := closing(i)
		from := i + 1
		for j := from; j < end; j++ {
			switch {
			case is(j, '('):
				j = closing(j) - 1
			case is(j, ',') || j == end-1:
				f(from, j)
				from = j + 1
			}
		}
		return end
	}

	keys := slices.IndexFunc(tokens, func(t pgparser.Token) bool { return t.Type == '(' })
	if keys < 0 {
		return
	}
	var collations []string
	var nullsFirst []bool
	i := items(keys, func(from, to int) {
		key := len(collations)
		var collation string
		// A key is a column, a function call or a parenthesized expression.
		j := from
		if !is(j, '(') {
			j = name(j)
		}
		if is(j, '(') {
			j = closing(j)
		}
		if j < to && is(j, pgparser.COLLATE) {
			end := name(j + 1)
			collation, j = text(j+1, end), end
		}
		if j < to && !is(j, pgparser.ASC, pgparser.DESC, pgparser.NULLS_P) {
			end := name(j)
			if end < to && is(end, '(') {
				end = closing(end)
			}
			// The sync names the class without its schema and parameters.
			if key < len(index.OpclassNames) {
				index.OpclassNames[key] = text(j, end)
			}
			j = end
		}
		descending := j < to && is(j, pgparser.DESC)
		nulls := descending
		if to-from >= 2 && is(to-2, pgparser.NULLS_P) {
			nulls = is(to-1, pgparser.FIRST_P)
		}
		collations = append(collations, collation)
		nullsFirst = append(nullsFirst, nulls)
	})
	if slices.ContainsFunc(collations, func(s string) bool { return s != "" }) {
		index.Collations = collations
	}
	index.NullsFirst = statedNulls(nullsFirst, index.GetDescending())

	if is(i, pgparser.INCLUDE) {
		i = items(i+1, func(from, to int) {
			index.StoringColumns = append(index.StoringColumns, unquoteIdent(text(from, to)))
		})
	}
	from := i
	for i < len(tokens) && !is(i, pgparser.WHERE) {
		i++
	}
	index.Clauses = text(from, i)
	if is(i, pgparser.WHERE) {
		index.Predicate = text(i+1, len(tokens))
	}
}

// statedNulls returns whether each key sorts nulls first, or nil when each has
// its direction's default.
func statedNulls(nullsFirst, descending []bool) []bool {
	for i, first := range nullsFirst {
		if first != (i < len(descending) && descending[i]) {
			return nullsFirst
		}
	}
	return nil
}

// upgradedIndex returns an index by its parts: index itself, or with the parts
// of the CREATE INDEX that an older sync stored.
func upgradedIndex(index *metadatapb.IndexMetadata) *metadatapb.IndexMetadata {
	if index.GetDefinition() == "" {
		return index
	}
	upgraded := proto.CloneOf(index)
	upgraded.Definition = ""
	SetIndexClauses(upgraded, index.GetDefinition())
	return upgraded
}

// IndexPredicate returns the condition of the rows a partial index holds, or
// "", also from the CREATE INDEX that an older sync stored.
func IndexPredicate(index *metadatapb.IndexMetadata) string {
	return upgradedIndex(index).GetPredicate()
}

// IndexStatement returns the CREATE INDEX that makes index, as pg_get_indexdef
// writes it. An older sync stored it.
func IndexStatement(schema, relation string, index *metadatapb.IndexMetadata) string {
	return indexStatement(schema, relation, index, false)
}

// indexStatement is IndexStatement, of a table alone and not its partitions
// when only is set, as pg_get_indexdef writes a partitioned table's.
func indexStatement(schema, relation string, index *metadatapb.IndexMetadata, only bool) string {
	if index.GetDefinition() != "" {
		return strings.TrimRight(strings.TrimSpace(index.GetDefinition()), ";")
	}
	statement := "CREATE INDEX "
	if index.GetUnique() {
		statement = "CREATE UNIQUE INDEX "
	}
	statement += quoteIdentifier(index.GetName()) + " ON "
	if only {
		statement += "ONLY "
	}
	method := index.GetType()
	if method == "" {
		method = "btree"
	}
	statement += quoteIdentifier(schema) + "." + quoteIdentifier(relation) +
		" USING " + quoteIdentifier(method) + " " + indexKeyList(index) + indexClauses(index)
	if index.GetPredicate() != "" {
		statement += " WHERE " + index.GetPredicate()
	}
	return statement
}

// indexKeyList renders the keys of an index held by its parts.
func indexKeyList(index *metadatapb.IndexMetadata) string {
	keys := make([]string, len(index.GetExpressions()))
	for i, expression := range index.GetExpressions() {
		key := canonicalIndexKeyExpression(expression)
		if i < len(index.GetCollations()) && index.GetCollations()[i] != "" {
			key += " COLLATE " + index.GetCollations()[i]
		}
		if i < len(index.GetOpclassNames()) && i < len(index.GetOpclassDefaults()) {
			// A default class is stated only for its parameters.
			class := index.GetOpclassNames()[i]
			if class != "" && (!index.GetOpclassDefaults()[i] || strings.HasSuffix(class, ")")) {
				key += " " + class
			}
		}
		descending := i < len(index.GetDescending()) && index.GetDescending()[i]
		if descending {
			key += " DESC"
		}
		if i < len(index.GetNullsFirst()) && index.GetNullsFirst()[i] != descending {
			if descending {
				key += " NULLS LAST"
			} else {
				key += " NULLS FIRST"
			}
		}
		keys[i] = key
	}
	return "(" + strings.Join(keys, ", ") + ")"
}

// indexClauses renders what an index held by its parts states between its keys
// and its predicate.
func indexClauses(index *metadatapb.IndexMetadata) string {
	clauses := includeClause(index)
	if index.GetClauses() != "" {
		clauses += " " + index.GetClauses()
	}
	return clauses
}

const nullsNotDistinct = "NULLS NOT DISTINCT"

// indexWithClause returns the WITH clause of an index held by its parts, or "".
func indexWithClause(index *metadatapb.IndexMetadata) string {
	if with := strings.TrimSpace(strings.TrimPrefix(index.GetClauses(), nullsNotDistinct)); with != "" {
		return " " + with
	}
	return ""
}

func includeClause(index *metadatapb.IndexMetadata) string {
	if len(index.GetStoringColumns()) == 0 {
		return ""
	}
	columns := make([]string, len(index.GetStoringColumns()))
	for i, column := range index.GetStoringColumns() {
		columns[i] = quoteIdentifier(column)
	}
	return " INCLUDE (" + strings.Join(columns, ", ") + ")"
}
