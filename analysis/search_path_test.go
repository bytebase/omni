package analysis

import (
	"slices"
	"testing"
)

func TestSearchPath(t *testing.T) {
	for _, tc := range []struct {
		setting string
		want    []string
	}{
		{"", []string{}},
		{`"$user", public`, []string{"public"}},
		{`"$user"`, nil},
		{`pg_catalog, "My""Schema" ,  Sales,,information_schema`, []string{`My"Schema`, "sales"}},
		{"pg_temp_1, pg_temp_2, pg_toast, pg_global", []string{}},
	} {
		if got := SearchPath(tc.setting); !slices.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
			t.Errorf("SearchPath(%q) = %#v, want %#v", tc.setting, got, tc.want)
		}
	}
}

func TestConfiguredSearchPath(t *testing.T) {
	got := ConfiguredSearchPath(` "$user" , public, "CamelCase", "schema,with,comma", pg_catalog, 'SingleQuoted', information_schema, $USER, MixedCase `)
	want := []string{"$user", "public", "CamelCase", "schema,with,comma", "SingleQuoted", "$user", "mixedcase"}
	if !slices.Equal(got, want) {
		t.Errorf("ConfiguredSearchPath = %#v, want %#v", got, want)
	}
}

func TestResolveSearchPath(t *testing.T) {
	schemas := map[string]bool{"alice": true, "public": true, "CamelCase": true}
	exists := func(schema string) bool { return schemas[schema] }
	for _, tc := range []struct {
		setting, user string
		exists        func(string) bool
		want          []string
	}{
		{`"$user", public, MissingSchema, "CamelCase"`, " alice ", exists, []string{"alice", "public", "CamelCase"}},
		{`"$user", public, MissingSchema`, "bob", exists, []string{"public"}},
		{`"$user", public, MissingSchema`, "", nil, []string{"public", "missingschema"}},
		{`"$user", MissingSchema`, "", exists, nil},
		{"pg_catalog", "alice", exists, []string{}},
	} {
		if got := ResolveSearchPath(tc.setting, tc.user, tc.exists); !slices.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
			t.Errorf("ResolveSearchPath(%q, %q) = %#v, want %#v", tc.setting, tc.user, got, tc.want)
		}
	}
}
