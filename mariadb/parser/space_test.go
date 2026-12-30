package parser

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/astdump"
)

// TestSpaceBytes_Oracle asks MariaDB, for every byte, whether a keyword and a
// number with that byte between them parse. A byte that is whitespace makes
// "SELECT DISTINCT 5" of them; a letter, a digit or an operator is read as
// part of a name or an expression.
func TestSpaceBytes_Oracle(t *testing.T) {
	o := startMariaDB(t)
	for b := 0; b < 256; b++ {
		sql := "SELECT DISTINCT" + string([]byte{byte(b)}) + "5"
		v, _, msg := o.classify(sql)
		if v == vErrored {
			t.Fatalf("%q: MariaDB gave no verdict: %s", sql, msg)
		}
		server := v == vAccepted
		if _, perr := Parse(sql); (perr == nil) != server {
			t.Errorf("%q: omni's error is %v, MariaDB accepts=%v", sql, perr, server)
		}
	}
}

// TestSpaceBytesAreOneKind: a script written with vertical tabs or form feeds
// for its spaces splits where it did and parses to the same tree.
func TestSpaceBytesAreOneKind(t *testing.T) {
	for _, script := range []string{
		" SELECT 1 ; ",
		"SELECT a , b FROM t WHERE a = 1 ORDER BY b LIMIT 1 ; SELECT 2",
		"SELECT CASE a WHEN 1 THEN 2 ELSE 3 END , 4 FROM t ; SELECT 2",
		"BEGIN ; UPDATE t SET a = 1 ; COMMIT ; SELECT 1",
		"XA END 'x' ; SELECT 1",
		"CREATE PROCEDURE p ( ) BEGIN SELECT 1 ; END ; SELECT 2",
		"CREATE DEFINER = root @ localhost PROCEDURE p ( IN a INT ) COMMENT 'c' BEGIN IF a THEN SELECT 1 ; END IF ; END ; SELECT 2",
		"CREATE FUNCTION f ( a INT ) RETURNS INT DETERMINISTIC RETURN CASE a WHEN 1 THEN 2 END ; SELECT 2",
		"CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN l : LOOP LEAVE l ; END LOOP l ; END ; SELECT 2",
		"CREATE PROCEDURE p ( ) BEGIN REPEAT SET @a = 1 ; UNTIL @a END REPEAT ; WHILE 0 DO SELECT 1 ; END WHILE ; END ; SELECT 2",
	} {
		wantSplit := Split(script)
		wantTree, wantErr := Parse(script)
		for _, space := range []string{"\v", "\f"} {
			text := strings.ReplaceAll(script, " ", space)
			got := Split(text)
			if len(got) != len(wantSplit) {
				t.Errorf("%q: Split returned %d segments, want %d", text, len(got), len(wantSplit))
				continue
			}
			for i, seg := range got {
				if want := wantSplit[i]; seg.ByteStart != want.ByteStart || seg.ByteEnd != want.ByteEnd || seg.Empty() != want.Empty() {
					t.Errorf("%q: segment %d is [%d,%d) empty=%v, want [%d,%d) empty=%v", text, i,
						seg.ByteStart, seg.ByteEnd, seg.Empty(), want.ByteStart, want.ByteEnd, want.Empty())
				}
			}
			tree, err := Parse(text)
			if (err == nil) != (wantErr == nil) {
				t.Errorf("%q: Parse error %v, want %v", text, err, wantErr)
				continue
			}
			// A body is kept as it was written.
			plain := strings.NewReplacer("\v", " ", "\f", " ", `\v`, " ", `\f`, " ")
			if got, want := plain.Replace(astdump.String(tree)), astdump.String(wantTree); got != want {
				t.Errorf("%q: the tree is\n%s\nwant\n%s", text, got, want)
			}
		}
	}
}
