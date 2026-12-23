package ddlcorpus

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// CheckRecording lists the cases whose answer misses what the case means
// to show, and where the recording does not hold.
func CheckRecording(rec *Recording) []string {
	out := append([]string(nil), rec.Problems...)
	for _, g := range rec.Cases {
		if g.Intent == "" {
			continue
		}
		if p := intentProblem(g.Intent, rec.Answers[g.ID]); p != "" {
			out = append(out, fmt.Sprintf("%s: %s (%s:%s): %s", rec.Target, g.ID, g.Family, g.Op, p))
		}
	}
	return out
}

// intentProblem says how an answer misses an intent: "success", "crash",
// or "error <number>".
func intentProblem(want string, a *ddlcorpus.Answer) string {
	got := "success"
	switch {
	case a.Code == ddlcorpus.Crash:
		got = "crash (" + a.Message + ")"
	case !a.OK():
		got = "error " + a.Code + " (" + a.Message + ")"
	}
	switch {
	case want == "success":
		if a.OK() {
			return ""
		}
	case want == ddlcorpus.Crash:
		// A release whose server dies on the case.
		if a.Code == ddlcorpus.Crash {
			return ""
		}
	case strings.HasPrefix(want, "error "):
		if !a.OK() && a.Code == strings.TrimPrefix(want, "error ") {
			return ""
		}
	default:
		return fmt.Sprintf("intent %q is none of success, crash and error <number>", want)
	}
	return fmt.Sprintf("means %s, answered %s", want, got)
}

// CheckCases holds the committed answers to the cases: on every target, the
// committed objects write exactly the cases its answers answer, each
// answer starting with what its case runs.
func CheckCases(c *Corpus, dir string, ans *ddlcorpus.Answers) []string {
	var out []string
	for _, t := range Targets {
		name := t.String()
		text := ddlcorpus.ReadTargetFile(dir, "objects", name)
		if text == "" {
			out = append(out, fmt.Sprintf("%s: no objects/%s.txt; record it", name, strings.ReplaceAll(name, "/", "-")))
			continue
		}
		objs, err := parseObjects(text)
		if err != nil {
			out = append(out, fmt.Sprintf("%s: objects: %v", name, err))
			continue
		}
		cases, err := c.Generate(t, objs)
		if err != nil {
			out = append(out, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		want := map[string]bool{}
		for _, g := range cases {
			want[g.ID] = true
			a, ok := ans.Text[g.ID][name]
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("%s: %s has no answer; record it", name, g.ID))
			case !strings.HasPrefix(a, ddlcorpus.Head(g.Setup, g.Statement)):
				out = append(out, fmt.Sprintf("%s: %s answers another statement than the case writes; record it", name, g.ID))
			case g.Intent != "":
				if p := intentProblem(g.Intent, answerOf(a)); p != "" {
					out = append(out, fmt.Sprintf("%s: %s: %s", name, g.ID, p))
				}
			}
		}
		var stale []string
		for id, byTarget := range ans.Text {
			if _, ok := byTarget[name]; ok && !want[id] {
				stale = append(stale, id)
			}
		}
		sort.Strings(stale)
		for _, id := range stale {
			out = append(out, fmt.Sprintf("%s: %s is answered but no case writes it; record the target", name, id))
		}
	}
	return out
}

// answerOf reads back what an intent asks of an answer's text: its result
// and message.
func answerOf(text string) *ddlcorpus.Answer {
	a := &ddlcorpus.Answer{}
	for _, l := range strings.Split(text, "\n") {
		if r, ok := strings.CutPrefix(l, "result: ERROR "); ok {
			a.Code = r
		}
		if l == "result: crash" {
			a.Code = ddlcorpus.Crash
		}
		if m, ok := strings.CutPrefix(l, "message: "); ok {
			a.Message = m
		}
	}
	return a
}
