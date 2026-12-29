package parser

import (
	"strings"
	"testing"
)

func TestExecutableComments(t *testing.T) {
	const prefix = "SELECT 'é /*! fake */', `/*! fake */` /* /*! fake */ # /*! fake */\n"
	const active = "/*!50000 + LENGTH('*/') */"
	const ignored = "/*M!110809 + 2 */"
	sql := prefix + active + " " + ignored
	mode := LexOptions{ServerVersion: 110808}
	comments, err := mode.ExecutableComments(sql)
	if err != nil || len(comments) != 2 {
		t.Fatalf("comments=%+v, error=%v", comments, err)
	}
	for i, want := range []string{active, ignored} {
		c := comments[i]
		if sql[c.Start:c.End] != want || c.Skipped != (i == 1) {
			t.Errorf("comment %d: %+v", i, c)
		}
	}
	if got, err := ExecutableComments(prefix + "/*m! lowercase */"); err != nil || len(got) != 0 {
		t.Errorf("false positive: %+v, %v", got, err)
	}
	if got, err := ExecutableComments(active + " /*! unclosed"); err == nil || got != nil {
		t.Errorf("partial result: %+v, %v", got, err)
	}
	got, err := ExecutableComments("SELECT 1 /*! + 1 /*! + 2 */")
	if err != nil || len(got) != 1 || got[0].Start != len("SELECT 1 ") {
		t.Errorf("nested opener: %+v, %v", got, err)
	}
	const literal = "SELECT 'a\\' /*! + 1 */ -- '"
	got, err = (LexOptions{NoBackslashEscapes: true}).ExecutableComments(literal)
	if err != nil || len(got) != 1 || got[0].Start != strings.Index(literal, "/*!") {
		t.Errorf("mode: %+v, %v", got, err)
	}
}
