package testcontainer

import (
	"errors"
	"fmt"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"
)

func TestCodecRoundTrips(t *testing.T) {
	for _, in := range []*gosnowflake.SnowflakeError{
		{Number: 2003, SQLState: "42S02", Message: "SQL compilation error:\nObject 'T' does not exist or not authorized."},
		{Number: 100038, SQLState: "22018", Message: `Numeric value 'not an int' is not recognized (a) "quoted"`},
		{Number: 604, Message: "SQL execution canceled"},
	} {
		text, ok := Codec{}.EncodeError(fmt.Errorf("wrapped: %w", in))
		if !ok {
			t.Fatalf("%v is not encoded", in)
		}
		var out *gosnowflake.SnowflakeError
		if err := (Codec{}).DecodeError(text); !errors.As(err, &out) || out.Error() != in.Error() {
			t.Errorf("%q decodes to %v, want %v", text, err, in)
		}
	}
}

func TestCodecLeavesOutTheQueryID(t *testing.T) {
	with, _ := Codec{}.EncodeError(&gosnowflake.SnowflakeError{Number: 1003, SQLState: "42000", Message: "m %v", MessageArgs: []any{1}, QueryID: "01c9"})
	without, _ := Codec{}.EncodeError(&gosnowflake.SnowflakeError{Number: 1003, SQLState: "42000", Message: "m 1"})
	if with != without {
		t.Errorf("a query ID or an argument changed the text: %q and %q", with, without)
	}
}

func TestCodecRefusesWhatIsNotAnAnswer(t *testing.T) {
	if _, ok := (Codec{}).EncodeError(errors.New("unexpected EOF")); ok {
		t.Error("a dropped connection was encoded as the account's answer")
	}
	for _, text := range []string{"", "no code", "002003 (42S02) unquoted"} {
		var se *gosnowflake.SnowflakeError
		if err := (Codec{}).DecodeError(text); err == nil || errors.As(err, &se) {
			t.Errorf("%q decoded to %v", text, err)
		}
	}
}

// TestLoginPattern keeps a person's login out of a tape, and leaves the service
// user alone, whose name is also the database's.
func TestLoginPattern(t *testing.T) {
	hide := func(user, text string) string {
		return loginPattern(user).ReplaceAllStringFunc(text, func(name string) string { return Codec{}.StandIn(name, 1) })
	}
	for _, test := range []struct{ user, text, want string }{
		{"a.person@example.com", `"A.PERSON@EXAMPLE.COM"`, `"OMNI_LOGIN"`},
		{"a.person", "created by A.PERSON", "created by OMNI_LOGIN"},
		{"OMNI_RECORD", "OMNI_RECORD.APP.FACTS", "OMNI_RECORD.APP.FACTS"},
		{"", "OMNI_RECORD.APP.FACTS", "OMNI_RECORD.APP.FACTS"},
	} {
		if got := hide(test.user, test.text); got != test.want {
			t.Errorf("as %q, %q reads %q, want %q", test.user, test.text, got, test.want)
		}
	}
}
