package v1review

import "testing"

func TestNamingConfigCompile(t *testing.T) {
	re, err := NamingConfig{Pattern: "^[a-z]+$"}.Compile()
	if err != nil || re == nil {
		t.Fatalf("Compile = %v, %v", re, err)
	}
	if !re.MatchString("ok") || re.MatchString("NO") {
		t.Errorf("pattern %q compiled wrong", re)
	}
	if re, err := (NamingConfig{MaxLength: 10}).Compile(); re != nil || err != nil {
		t.Errorf("empty Pattern: got %v, %v", re, err)
	}
	if re, err := (NamingConfig{Pattern: "("}).Compile(); re != nil || err == nil {
		t.Errorf("invalid pattern: got %v, %v", re, err)
	}
}

func TestTemplateConfigExpand(t *testing.T) {
	cfg := TemplateConfig{Format: "^fk_{{referencing_table}}_{{referencing_column}}_{{referenced_table}}$"}
	re, err := cfg.Expand(map[string]string{
		ReferencingTableToken:  "book",
		ReferencingColumnToken: "author_id",
		ReferencedTableToken:   "author",
	})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if got, want := re.String(), "^fk_book_author_id_author$"; got != want {
		t.Errorf("pattern = %q, want %q", got, want)
	}

	// A token with no value stays as written; a repeated token is replaced everywhere.
	re, err = (TemplateConfig{Format: "{{table}}_{{table}}_{{column_list}}"}).Expand(map[string]string{TableToken: "t"})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if got, want := re.String(), "t_t_{{column_list}}"; got != want {
		t.Errorf("pattern = %q, want %q", got, want)
	}

	// A value is not quoted: a metacharacter in it changes the pattern.
	re, err = (TemplateConfig{Format: "^idx_{{table}}$"}).Expand(map[string]string{TableToken: "a.b"})
	if err != nil || !re.MatchString("idx_axb") {
		t.Errorf("unquoted value: %v, %v", re, err)
	}
	if _, err := (TemplateConfig{Format: "^idx_{{table}}$"}).Expand(map[string]string{TableToken: "a(b"}); err == nil {
		t.Error("a value that breaks the pattern: no error")
	}

	// An empty format matches every name.
	re, err = (TemplateConfig{}).Expand(nil)
	if err != nil || !re.MatchString("anything") {
		t.Errorf("empty format: %v, %v", re, err)
	}
}

func TestCheckPayload(t *testing.T) {
	number := func(n int) Payload { return Payload{Number: &NumberPayload{Number: n}} }
	naming := func(format string, maxLength int) Payload {
		return Payload{Naming: &NamingPayload{Format: format, MaxLength: maxLength}}
	}
	for _, tc := range []struct {
		ruleType string
		payload  Payload
		want     string
	}{
		{"NAMING_TABLE", naming("^[a-z]+$", 0), ""},
		{"NAMING_TABLE", naming("", 63), ""},
		{"NAMING_TABLE", number(1), "rule NAMING_TABLE requires naming payload"},
		{"NAMING_TABLE", naming("", 0), "naming rule must specify either format or max_length for rule NAMING_TABLE"},
		{"NAMING_TABLE", naming("(", 0), "invalid naming rule format pattern \"(\" for rule NAMING_TABLE: error parsing regexp: missing closing ): `(`"},
		{"NAMING_COLUMN", naming("a", -1), "naming rule max_length cannot be negative for rule NAMING_COLUMN, got -1"},
		{"NAMING_INDEX_FK", naming("^fk_{{referencing_table}}(", 0), ""},
		{"NAMING_INDEX_FK", naming("^fk_{{table}}", 0), "invalid template token {{table}} for rule NAMING_INDEX_FK"},
		{"TABLE_DROP_NAMING_CONVENTION", naming("_{{table}}", 0), "invalid template token {{table}} for rule TABLE_DROP_NAMING_CONVENTION"},
		{"STATEMENT_INSERT_ROW_LIMIT", number(1), ""},
		{"STATEMENT_INSERT_ROW_LIMIT", Payload{}, "rule STATEMENT_INSERT_ROW_LIMIT requires number payload"},
		{"STATEMENT_INSERT_ROW_LIMIT", number(0), "number payload must be positive for rule STATEMENT_INSERT_ROW_LIMIT, got 0"},
		{"COLUMN_REQUIRED", Payload{StringArray: &StringArrayPayload{List: []string{"id"}}}, ""},
		{"COLUMN_REQUIRED", Payload{}, "rule COLUMN_REQUIRED requires string array payload"},
		{"COLUMN_REQUIRED", Payload{StringArray: &StringArrayPayload{}}, "string array payload cannot be empty for rule COLUMN_REQUIRED"},
		{"TABLE_COMMENT", Payload{Comment: &CommentPayload{MaxLength: 1}}, ""},
		{"TABLE_COMMENT", Payload{}, "rule TABLE_COMMENT requires comment convention payload"},
		{"TABLE_COMMENT", Payload{Comment: &CommentPayload{}}, "comment convention max_length must be positive for rule TABLE_COMMENT, got 0"},
		{"NAMING_IDENTIFIER_CASE", Payload{NamingCase: &CaseConfig{}}, ""},
		{"NAMING_IDENTIFIER_CASE", Payload{}, "rule NAMING_IDENTIFIER_CASE requires naming case payload"},
		{"TABLE_REQUIRE_PK", Payload{}, ""},
		{"TABLE_REQUIRE_PK", number(1), "rule TABLE_REQUIRE_PK should not have a payload"},
		{"TABLE_REQUIRE_PK", Payload{Unread: true}, "rule TABLE_REQUIRE_PK should not have a payload"},
	} {
		got := ""
		if err := CheckPayload(tc.ruleType, tc.payload); err != nil {
			got = err.Error()
		}
		if got != tc.want {
			t.Errorf("CheckPayload(%s, %+v) = %q, want %q", tc.ruleType, tc.payload, got, tc.want)
		}
	}
}
