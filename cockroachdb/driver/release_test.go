package driver

import "testing"

func TestReleaseAtLeast(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    bool
	}{
		{"25.4", false},
		{"26.1", true},
		{"26.10", true},
		{"27.1", true},
		{"24.3", false},
		// An upgrade not yet finalized.
		{"25.4-upgrading-to-26.1-step-012", false},
		{"26.1-upgrading-to-26.2-step-003", true},
		{"", false},
		{"unknown", false},
	} {
		if got := releaseAtLeast(tc.version, 26, 1); got != tc.want {
			t.Errorf("releaseAtLeast(%q, 26, 1) = %v, want %v", tc.version, got, tc.want)
		}
	}
}

func TestCreatedRelation(t *testing.T) {
	for _, tc := range []struct{ statement, kind, name string }{
		{"CREATE TABLE public.a (\n\tid INT8", "TABLE", "public.a"},
		{`CREATE TABLE "S x"."T "" (.t" (`, "TABLE", `"S x"."T "" (.t"`},
		{`CREATE SEQUENCE app."Self Seq" MINVALUE 1`, "SEQUENCE", `app."Self Seq"`},
		{"CREATE VIEW public.v (\n\tid", "", ""},
		{"ALTER TABLE public.a ADD CONSTRAINT", "", ""},
	} {
		var kind, name string
		if m := createdRelation.FindStringSubmatch(tc.statement); m != nil {
			kind, name = m[1], m[2]
		}
		if kind != tc.kind || name != tc.name {
			t.Errorf("%s: read %s %s, want %s %s", tc.statement, kind, name, tc.kind, tc.name)
		}
	}
}
