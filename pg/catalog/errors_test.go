package catalog

import (
	"testing"
)

func TestErrorCodeInvalidTableDefinition(t *testing.T) {
	if CodeInvalidTableDefinition != "42P16" {
		t.Errorf("CodeInvalidTableDefinition: got %q, want %q", CodeInvalidTableDefinition, "42P16")
	}
}

func TestErrorCodeInvalidColumnDefinition(t *testing.T) {
	if CodeInvalidColumnDefinition != "42611" {
		t.Errorf("CodeInvalidColumnDefinition: got %q, want %q", CodeInvalidColumnDefinition, "42611")
	}
}

func TestErrorCodeSyntaxError(t *testing.T) {
	if CodeSyntaxError != "42601" {
		t.Errorf("CodeSyntaxError: got %q, want %q", CodeSyntaxError, "42601")
	}
}

func TestErrorCodeTooManyColumns(t *testing.T) {
	if CodeTooManyColumns != "54011" {
		t.Errorf("CodeTooManyColumns: got %q, want %q", CodeTooManyColumns, "54011")
	}
}
