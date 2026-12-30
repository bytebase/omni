// Package deparse renders ClickHouse schema metadata back into SQL DDL.
package deparse

import (
	"fmt"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
)

// DatabaseDefinition renders a ClickHouse database schema snapshot as DDL
// statements that replay on an empty database: its tables, dictionaries, views
// and materialized views, each after what it reads (orderObjects), and then its
// row policies. A statement names its object in the database, as the queries,
// targets and dictionary sources in it do, so the statements restore into a
// database of that name, which the caller creates.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	if metadata == nil {
		return "", nil
	}
	var sb strings.Builder
	for _, o := range orderObjects(metadata) {
		text, err := o.definition()
		if err != nil {
			return "", err
		}
		sb.WriteString(text)
	}
	for _, schema := range metadata.Schemas {
		for _, policy := range schema.GetRowPolicies() {
			if policy != nil {
				sb.WriteString(rowPolicyDefinition(metadata.Name, policy))
			}
		}
	}

	// Trim leading newlines so YAML/block-scalar consumers receive clean DDL.
	return strings.TrimLeft(sb.String(), "\n"), nil
}

// GetTableDefinition renders one ClickHouse table as its section banner and
// CREATE TABLE statement.
func GetTableDefinition(_ string, table *metadatapb.TableMetadata) (string, error) {
	return tableDefinition("", table)
}

func tableDefinition(database string, table *metadatapb.TableMetadata) (string, error) {
	if table == nil {
		return "", nil
	}
	statement, err := tableStatement(database, table)
	if err != nil {
		return "", err
	}
	return announcement(tableKind(table), quoteIdentifier(table.Name)) + statement + ";\n", nil
}

// GetViewDefinition renders one ClickHouse view as its section banner and
// CREATE VIEW statement.
func GetViewDefinition(_ string, view *metadatapb.ViewMetadata) (string, error) {
	return viewDefinition("", view)
}

func viewDefinition(database string, view *metadatapb.ViewMetadata) (string, error) {
	if view == nil {
		return "", nil
	}
	statement, err := viewStatement(database, view)
	if err != nil {
		return "", err
	}
	return announcement("View", quoteIdentifier(view.Name)) + statement + ";\n", nil
}

// rowPolicyDefinition renders a row policy of database as its section banner
// and statement. A row policy is an access entity: it outlives the table and
// the database it names, so a restore meets the policy it was read from, and
// the statement replaces it. The users and roles it names are the server's, and
// a restore needs them there.
func rowPolicyDefinition(database string, policy *metadatapb.RowPolicyMetadata) string {
	target := "*"
	if policy.Table != "" {
		target = quoteIdentifier(policy.Table)
	}
	if database != "" {
		target = quoteIdentifier(database) + "." + target
	}
	target = quoteIdentifier(policy.Name) + " ON " + target

	var b strings.Builder
	b.WriteString(announcement("Row policy", target))
	b.WriteString("CREATE ROW POLICY OR REPLACE " + target)
	if policy.Restrictive {
		b.WriteString(" AS RESTRICTIVE")
	}
	if policy.UsingExpression != "" {
		b.WriteString(" FOR SELECT USING " + policy.UsingExpression)
	}
	switch {
	case policy.ApplyToAll && len(policy.ExceptRoles) > 0:
		b.WriteString(" TO ALL EXCEPT " + quoteIdentifiers(policy.ExceptRoles))
	case policy.ApplyToAll:
		b.WriteString(" TO ALL")
	case len(policy.Roles) > 0:
		b.WriteString(" TO " + quoteIdentifiers(policy.Roles))
	}
	b.WriteString(";\n")
	return b.String()
}

// announcement is the banner above an object's statement: its kind, and its
// name as SQL writes it.
func announcement(kind, name string) string {
	return fmt.Sprintf("\n--\n-- %s structure for %s\n--\n", kind, name)
}

// tableKind names what a synced table is for its banner: a sync lists a
// dictionary and a materialized view with the tables.
func tableKind(table *metadatapb.TableMetadata) string {
	switch {
	case isMaterializedView(table):
		return "Materialized view"
	case isDictionary(table):
		return "Dictionary"
	default:
		return "Table"
	}
}

// isDictionary reports whether a synced table is a dictionary, rather than a
// table on the Dictionary engine, which reads one.
func isDictionary(table *metadatapb.TableMetadata) bool {
	return table.GetClickhouse().GetDictionary() != nil
}

// isMaterializedView reports whether a synced table is a materialized or window
// view.
func isMaterializedView(table *metadatapb.TableMetadata) bool {
	return table.GetClickhouse().GetMaterializedView() != nil
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

// quoteIdentifier writes name in ClickHouse backquotes, escaping backslashes,
// backquotes, and control characters so identifiers with spaces, keywords,
// punctuation, or line breaks produce valid ClickHouse SQL and safe comments.
func quoteIdentifier(name string) string {
	var b strings.Builder
	b.WriteByte('`')
	for i := 0; i < len(name); i++ {
		switch c := name[i]; c {
		case '\\', '`':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case 0:
			b.WriteString(`\0`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('`')
	return b.String()
}

// quoteStringLiteral writes s as a ClickHouse single-quoted string literal,
// escaping single quotes, backslashes, and control characters.
func quoteStringLiteral(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\\', '\'':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case 0:
			b.WriteString(`\0`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('\'')
	return b.String()
}
