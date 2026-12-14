package catalog

import (
	"strings"
	"testing"
)

func TestEventTriggerFunctionDefinitionValidation(t *testing.T) {
	tests := []struct {
		name    string
		sql     string
		wantErr string
	}{
		{
			name:    "sql functions cannot return event_trigger",
			sql:     `CREATE FUNCTION evt_sql_fn() RETURNS event_trigger LANGUAGE sql AS $$ SELECT 1 $$;`,
			wantErr: `SQL functions cannot return type event_trigger`,
		},
		{
			name:    "event trigger functions cannot have arguments",
			sql:     `CREATE FUNCTION evt_arg_fn(name text) RETURNS event_trigger LANGUAGE plpgsql AS $$ BEGIN END $$;`,
			wantErr: `event trigger functions cannot have declared arguments`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadSQL(tt.sql)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
