package analysis

import "strings"

// WithSearchPath returns statement preceded by the SET LOCAL search_path
// statement that gives a PostgreSQL-compatible session schemas.
func WithSearchPath(statement string, schemas []string) string {
	quoted := make([]string, len(schemas))
	for i, schema := range schemas {
		quoted[i] = `"` + strings.ReplaceAll(schema, `"`, `""`) + `"`
	}
	return "SET LOCAL search_path TO " + strings.Join(quoted, ", ") + ";\n" + statement
}

// SearchPath returns the schemas a PostgreSQL-compatible search_path setting
// names, in order, as SearchPathEntries reads them, with $user and system
// schemas left out.
func SearchPath(setting string) []string {
	return ResolveSearchPath(setting, "", nil)
}

// ConfiguredSearchPath returns the entries of a PostgreSQL-compatible
// search_path setting, as SearchPathEntries reads them, with system schemas
// left out; $user stays for the session to resolve.
func ConfiguredSearchPath(setting string) []string {
	var configured []string
	for _, schema := range SearchPathEntries(setting) {
		if !isSystemSearchPathSchema(schema) {
			configured = append(configured, schema)
		}
	}
	return configured
}

// ResolveSearchPath returns the schemas ConfiguredSearchPath names for user,
// in order: $user becomes user, or is left out when user is blank, and a
// schema exists rejects is left out; a nil exists keeps every schema.
func ResolveSearchPath(setting, user string, exists func(string) bool) []string {
	configured := ConfiguredSearchPath(setting)
	// A setting with no entry is an empty path; one whose entries all name a
	// missing schema or the unset $user is no path at all.
	if len(configured) == 0 {
		return []string{}
	}
	user = strings.TrimSpace(user)
	var resolved []string
	for _, schema := range configured {
		if schema == "$user" {
			if user == "" {
				continue
			}
			schema = user
		}
		if exists != nil && !exists(schema) {
			continue
		}
		resolved = append(resolved, schema)
	}
	return resolved
}

// SearchPathEntries returns the entries of a PostgreSQL-compatible
// search_path setting, in order: each unquoted (a doubled quote undone) or
// lower-cased, with empty entries left out. It returns nil when none remain.
func SearchPathEntries(setting string) []string {
	var entries []string
	for _, token := range splitSearchPath(setting) {
		token = strings.TrimSpace(token)
		schema := strings.ToLower(token)
		switch {
		case len(token) >= 2 && token[0] == '"' && token[len(token)-1] == '"':
			schema = strings.ReplaceAll(token[1:len(token)-1], `""`, `"`)
		case len(token) >= 2 && token[0] == '\'' && token[len(token)-1] == '\'':
			schema = strings.ReplaceAll(token[1:len(token)-1], `''`, `'`)
		default:
		}
		if schema != "" {
			entries = append(entries, schema)
		}
	}
	return entries
}

// splitSearchPath splits a search_path setting at the commas outside quotes.
func splitSearchPath(setting string) []string {
	var parts []string
	start := 0
	var quote byte
	for i := 0; i < len(setting); i++ {
		switch {
		case quote != 0:
			if setting[i] != quote {
				continue
			}
			if i+1 < len(setting) && setting[i+1] == quote {
				i++
				continue
			}
			quote = 0
		case setting[i] == '"' || setting[i] == '\'':
			quote = setting[i]
		case setting[i] == ',':
			parts = append(parts, setting[start:i])
			start = i + 1
		default:
		}
	}
	return append(parts, setting[start:])
}

func isSystemSearchPathSchema(schema string) bool {
	for _, system := range []string{"pg_catalog", "information_schema", "pg_toast", "pg_temp_1", "pg_temp_2", "pg_global"} {
		if strings.EqualFold(schema, system) {
			return true
		}
	}
	return false
}
