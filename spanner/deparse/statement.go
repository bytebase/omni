package deparse

import (
	"cmp"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/parser"
)

// objectTypes maps the word that ends an object's kind in a CREATE or ALTER to
// the kind.
var objectTypes = map[string]string{
	"BUNDLE":    "PROTO BUNDLE",
	"DATABASE":  "DATABASE",
	"FUNCTION":  "FUNCTION",
	"GRAPH":     "PROPERTY GRAPH",
	"GROUP":     "LOCALITY GROUP",
	"INDEX":     "INDEX",
	"MODEL":     "MODEL",
	"PLACEMENT": "PLACEMENT",
	"ROLE":      "ROLE",
	"SCHEMA":    "SCHEMA",
	"SEQUENCE":  "SEQUENCE",
	"STREAM":    "CHANGE STREAM",
	"TABLE":     "TABLE",
	"VIEW":      "VIEW",
}

// inMetadata reports whether the metadata holds objects of a type, each with the
// statement that creates it.
func inMetadata(objectType string) bool {
	switch objectType {
	case "TABLE", "INDEX", "VIEW", "FUNCTION":
		return true
	default:
		return false
	}
}

// objectKey identifies an object. Spanner ignores the case of a name.
type objectKey struct {
	objectType, schema, name string
}

func newKey(objectType, schema, name string) objectKey {
	return objectKey{objectType: objectType, schema: strings.ToLower(schema), name: strings.ToLower(name)}
}

// object is an object the metadata holds and the field its statement is in.
type object struct {
	objectType, schema, name string
	statement                *string
}

func (o object) key() objectKey { return newKey(o.objectType, o.schema, o.name) }

// dumpedObjects lists the objects of the metadata a dump writes a statement for.
// A primary key is part of its table's.
func dumpedObjects(metadata *metadatapb.DatabaseSchemaMetadata) []object {
	var objects []object
	for _, schema := range metadata.GetSchemas() {
		if schema.GetSkipDump() {
			continue
		}
		for _, table := range schema.GetTables() {
			if table.GetSkipDump() {
				continue
			}
			objects = append(objects, object{"TABLE", schema.GetName(), table.GetName(), &table.CreateOptions})
			for _, index := range table.GetIndexes() {
				if !index.GetPrimary() {
					objects = append(objects, object{"INDEX", schema.GetName(), index.GetName(), &index.Definition})
				}
			}
		}
		for _, view := range schema.GetViews() {
			if !view.GetSkipDump() {
				objects = append(objects, object{"VIEW", schema.GetName(), view.GetName(), &view.CreateStatement})
			}
		}
		for _, function := range schema.GetFunctions() {
			if !function.GetSkipDump() {
				objects = append(objects, object{"FUNCTION", schema.GetName(), function.GetName(), &function.Definition})
			}
		}
	}
	return objects
}

// AttachStatements stores the DDL a server states for a synced database in its
// metadata: a statement that creates a table, index, view or function in the
// object, and the order of them all, with the text of the others, in the
// database's statements. It adds the functions, which nothing else syncs, and
// the schemas that hold no table or view.
//
// It reads only the words a statement begins with, not the statement, because
// Spanner states clauses the parser does not know. A statement it cannot place
// is stored without a name, and a dump writes it as it is.
func AttachStatements(metadata *metadatapb.DatabaseSchemaMetadata, ddl []string) {
	schemas := make(map[string]*metadatapb.SchemaMetadata)
	for _, schema := range metadata.GetSchemas() {
		schemas[strings.ToLower(schema.GetName())] = schema
	}
	schemaOf := func(name string) *metadatapb.SchemaMetadata {
		schema := schemas[strings.ToLower(name)]
		if schema == nil {
			schema = &metadatapb.SchemaMetadata{Name: name}
			schemas[strings.ToLower(name)] = schema
			metadata.Schemas = append(metadata.Schemas, schema)
		}
		return schema
	}
	heads := make([]head, len(ddl))
	for i, statement := range ddl {
		heads[i] = readHead(statement)
		switch h := heads[i]; {
		case !h.create:
		case h.objectType == "SCHEMA":
			schemaOf(h.schema)
		case h.objectType == "FUNCTION":
			schema := schemaOf(h.schema)
			schema.Functions = append(schema.Functions, &metadatapb.FunctionMetadata{Name: h.name})
		}
	}
	slices.SortStableFunc(metadata.Schemas, func(a, b *metadatapb.SchemaMetadata) int {
		return cmp.Compare(a.GetName(), b.GetName())
	})
	for _, schema := range metadata.GetSchemas() {
		slices.SortStableFunc(schema.Functions, func(a, b *metadatapb.FunctionMetadata) int {
			return cmp.Compare(a.GetName(), b.GetName())
		})
	}

	fields := make(map[objectKey]*string)
	for _, o := range dumpedObjects(metadata) {
		fields[o.key()] = o.statement
	}
	metadata.Statements = make([]*metadatapb.StatementMetadata, 0, len(ddl))
	for i, statement := range ddl {
		h := heads[i]
		stored := &metadatapb.StatementMetadata{ObjectType: h.objectType, Schema: h.schema, Name: h.name, Statement: statement}
		field := fields[newKey(h.objectType, h.schema, h.name)]
		switch {
		case h.schema != "" && schemas[strings.ToLower(h.schema)] == nil, inMetadata(h.objectType) && field == nil:
			// The sync did not read what the statement is about. Naming it would
			// make a dump leave the statement out.
			stored = &metadatapb.StatementMetadata{Statement: statement}
		case h.create && field != nil && *field == "":
			*field = statement
			stored.Statement = ""
		}
		metadata.Statements = append(metadata.Statements, stored)
	}
}

// head is what the first words of a statement say it creates or alters.
type head struct {
	create                   bool
	objectType, schema, name string
}

// readHead reads the head of a CREATE or ALTER, and returns the zero head for any
// other statement and for an object it does not know.
func readHead(statement string) head {
	s := scan(statement)
	if !s.word(0, "CREATE") && !s.word(0, "ALTER") {
		return head{}
	}
	i := 1
	objectType := ""
	for ; objectType == ""; i++ {
		word := strings.ToUpper(s.text(i))
		// A kind omni does not know is named before what it is on or for.
		if word == "" || word == "ON" || word == "FOR" || !isName(word) {
			return head{}
		}
		objectType = objectTypes[word]
	}
	schema, name, _ := s.path(i)
	if objectType == "SCHEMA" {
		schema, name = name, ""
	}
	return head{create: s.word(0, "CREATE"), objectType: objectType, schema: schema, name: name}
}

// splitForeignKeys cuts the foreign keys out of a CREATE TABLE. It returns the
// statement without them, the statements that add them, and the tables they
// reference other than the table itself. Any other statement is returned whole.
func splitForeignKeys(statement string) (create string, alters []string, references []objectKey) {
	s := scan(statement)
	if !s.word(0, "CREATE") || !s.word(1, "TABLE") {
		return statement, nil, nil
	}
	schema, name, open := s.path(2)
	if name == "" || s.text(open) != "(" {
		return statement, nil, nil
	}
	table := newKey("TABLE", schema, name)
	add := "ALTER TABLE " + statement[s.tokens[2].Loc.Start:s.tokens[open-1].Loc.End] + " ADD "
	var b strings.Builder
	// first is the first token of the element being read, and kept is the end of
	// the text already cut or written.
	depth, first, kept := 0, open+1, 0
	for i := open; i < len(s.tokens); i++ {
		switch s.text(i) {
		case "(":
			depth++
			continue
		case ")":
			depth--
			if depth > 0 {
				continue
			}
		case ",":
			if depth != 1 {
				continue
			}
		default:
			continue
		}
		clause := first
		if s.word(clause, "CONSTRAINT") {
			clause += 2
		}
		if s.word(clause, "FOREIGN") && s.word(clause+1, "KEY") {
			end := s.tokens[i-1].Loc.End
			alters = append(alters, add+statement[s.tokens[first].Loc.Start:end])
			// It goes with the comma before it: the server states a table's
			// columns first.
			b.WriteString(statement[kept:s.tokens[first-1].Loc.Start])
			kept = end
			for j := clause; j < i; j++ {
				if s.word(j, "REFERENCES") {
					schema, name, _ := s.path(j + 1)
					if reference := newKey("TABLE", schema, name); reference != table {
						references = append(references, reference)
					}
					break
				}
			}
		}
		if depth == 0 {
			break
		}
		first = i + 1
	}
	b.WriteString(statement[kept:])
	return b.String(), alters, references
}

// scanned is a statement with its tokens.
type scanned struct {
	statement string
	tokens    []parser.Token
}

func scan(statement string) scanned {
	tokens, _ := parser.Tokenize(statement)
	return scanned{statement: statement, tokens: tokens}
}

// text returns a token as it is written, and "" past the last one.
func (s scanned) text(i int) string {
	if i >= len(s.tokens) {
		return ""
	}
	return s.statement[s.tokens[i].Loc.Start:s.tokens[i].Loc.End]
}

// word reports whether a token is an unquoted word.
func (s scanned) word(i int, want string) bool { return strings.EqualFold(s.text(i), want) }

// path reads a name, with its schema if it has one, and returns the index of the
// token after it. The server leaves out the quotes a keyword needs in a name of
// two parts, so any word is one.
func (s scanned) path(i int) (schema, name string, end int) {
	var parts []string
	for isName(s.text(i)) {
		part := s.text(i)
		if part[0] == '`' {
			part = s.tokens[i].Str
		}
		parts = append(parts, part)
		i++
		if s.text(i) != "." {
			break
		}
		i++
	}
	if len(parts) == 0 {
		return "", "", i
	}
	last := len(parts) - 1
	return strings.Join(parts[:last], "."), parts[last], i
}

// isName reports whether a token's text is a word or a quoted name.
func isName(text string) bool {
	return text != "" && (text[0] == '`' || text[0] == '_' || 'A' <= text[0]&^0x20 && text[0]&^0x20 <= 'Z')
}
