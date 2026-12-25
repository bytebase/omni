package ddlcorpus

import (
	"fmt"
	"slices"
	"sort"
	"strings"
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

// intentProblem says how an answer misses an intent: "success", "crash", or
// "error <number>", and a warning.
func intentProblem(want string, a *Answer) string {
	got := "success"
	switch {
	case a.Code == Crash:
		got = "crash (" + a.Message + ")"
	case !a.OK():
		got = "error " + a.Code + " (" + a.Message + ")"
	}
	outcome, code, words := splitIntent(want)
	met := false
	switch {
	case outcome == "success":
		met = a.OK()
	case outcome == Crash:
		// A release whose server dies on the case.
		met = a.Code == Crash
	case strings.HasPrefix(outcome, "error "):
		met = !a.OK() && a.Code == strings.TrimPrefix(outcome, "error ")
	default:
		return fmt.Sprintf("intent %q is none of success, crash and error <number>, each with or without warning <number> <words>", want)
	}
	if !met {
		return fmt.Sprintf("means %s, answered %s", want, got)
	}
	if code == "" || slices.ContainsFunc(a.Notes, func(n string) bool {
		text, ok := strings.CutPrefix(n, warningPrefix+code)
		return ok && (text == "" || text[0] == ' ') && strings.Contains(text, words)
	}) {
		return ""
	}
	return fmt.Sprintf("means %s, answered %s without the warning", want, got)
}

// warningPrefix starts a warning among an answer's notes: its code follows,
// then its text.
const warningPrefix = "warning: "

// splitIntent splits an intent on a target into its outcome and the code
// and words of the warning it names, "" for none.
func splitIntent(want string) (outcome, code, words string) {
	outcome, warning, _ := strings.Cut(want, " warning ")
	code, words, _ = strings.Cut(warning, " ")
	return outcome, code, words
}

// TargetCases writes every case a target runs from its committed objects,
// as its answers answer them.
func (c *Corpus) TargetCases(t Target) ([]Generated, error) {
	name := t.String()
	text := ReadTargetFile(c.Dir, "objects", name)
	if text == "" {
		return nil, fmt.Errorf("no objects/%s.txt; record it", strings.ReplaceAll(name, "/", "-"))
	}
	objs, err := ParseObjects(c.Dialect(t), text)
	if err != nil {
		return nil, fmt.Errorf("objects: %w", err)
	}
	return c.Generate(t, objs)
}

// CheckCases holds the committed answers to the cases: on every target, the
// committed objects write exactly the cases its answers answer, each
// answer starting with what its case runs.
func CheckCases(c *Corpus, ans *Answers) []string {
	var out []string
	for _, t := range c.Targets {
		name := t.String()
		cases, err := c.TargetCases(t)
		if err != nil {
			out = append(out, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		want := map[string]bool{}
		for _, g := range cases {
			want[g.ID] = true
			a, ok := ans.Answer(g.ID, name)
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("%s: %s has no answer; record it", name, g.ID))
			case !strings.HasPrefix(a, Head(g.Setup, g.Statement)):
				out = append(out, fmt.Sprintf("%s: %s answers another statement than the case writes; record it", name, g.ID))
			case g.Intent != "":
				if p := intentProblem(g.Intent, answerOf(a)); p != "" {
					out = append(out, fmt.Sprintf("%s: %s: %s", name, g.ID, p))
				}
			}
		}
		var stale []string
		for id := range ans.Family {
			if _, ok := ans.Answer(id, name); ok && !want[id] {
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

// VerifyRecording holds a recording that writes nothing (OMNI_RECORD=verify)
// to the committed files it would have written: each case's answer and
// each setup's changes, no answer or setup the target no longer runs, and
// the target's baseline, objects and forms. A recording of some cases
// (asked) is held to the answers of those cases alone.
func VerifyRecording(dir string, old *Answers, rec *Recording, asked func(id string) bool) []string {
	var out []string
	name := rec.Target.String()
	ran := map[string]bool{}
	setups := map[string]bool{} // family + setup key
	for _, g := range rec.Cases {
		ran[g.ID] = true
		ans := rec.Answers[g.ID]
		if want, ok := old.Answer(g.ID, name); !ok {
			out = append(out, fmt.Sprintf("%s: %s is answered, but the answer files hold no answer of it", name, g.ID))
		} else if got := ans.Text(); got != want && !(old.Same[g.ID][name] && WithoutSite(got) == want) {
			out = append(out, fmt.Sprintf("%s: %s is answered otherwise than the answer files hold:\n%s", name, g.ID, LineDiff(want, got)))
		}
		if len(g.Setup) == 0 {
			continue
		}
		key := SetupKey(g.Setup)
		if setups[g.Family+key] {
			continue
		}
		setups[g.Family+key] = true
		at := name
		if old.Same[g.ID][name] {
			at = old.Against[name]
		}
		if want, ok := old.Setups[g.Family][key][at]; !ok {
			out = append(out, fmt.Sprintf("%s: the setup of %s runs, but setups/%s.txt does not hold it", name, g.ID, g.Family))
		} else if got := ans.SetupText(); got != want {
			out = append(out, fmt.Sprintf("%s: the setup of %s changes the schema otherwise than setups/%s.txt holds:\n%s", name, g.ID, g.Family, LineDiff(want, got)))
		}
	}
	if asked != nil {
		return out
	}
	var stale []string
	for id := range old.Family {
		if _, ok := old.Answer(id, name); ok && !ran[id] {
			stale = append(stale, fmt.Sprintf("%s: the answer files hold an answer of %s, which the target no longer runs", name, id))
		}
	}
	for fam, bySetup := range old.Setups {
		for key, byTarget := range bySetup {
			if _, ok := byTarget[name]; ok && !setups[fam+key] {
				first, _, _ := strings.Cut(strings.TrimSpace(key), "\n")
				stale = append(stale, fmt.Sprintf("%s: setups/%s.txt holds a setup the target no longer runs: %s", name, fam, first))
			}
		}
	}
	sort.Strings(stale)
	out = append(out, stale...)
	forms := ""
	if len(rec.Forms) > 0 {
		forms = FormsText(rec)
	}
	for _, f := range []struct{ kind, text string }{
		{"baseline", rec.Baseline},
		{"objects", rec.Objects.Text()},
		{"forms", forms},
	} {
		if want := ReadTargetFile(dir, f.kind, name); want != f.text {
			out = append(out, fmt.Sprintf("%s: %s/%s.txt differs from the recording:\n%s", name, f.kind, strings.ReplaceAll(name, "/", "-"), LineDiff(want, f.text)))
		}
	}
	return out
}

// answerOf reads back what an intent asks of an answer's text: its result,
// message and warnings.
func answerOf(text string) *Answer {
	a := &Answer{}
	warning := false // in the lines of one
	for _, l := range strings.Split(text, "\n") {
		if r, ok := strings.CutPrefix(l, "result: ERROR "); ok {
			a.Code = r
		}
		if l == "result: crash" {
			a.Code = Crash
		}
		if m, ok := strings.CutPrefix(l, "message: "); ok {
			a.Message = m
		}
		switch {
		case strings.HasPrefix(l, warningPrefix):
			a.Notes = append(a.Notes, l)
			warning = true
		case warning && strings.HasPrefix(l, " "):
			a.Notes[len(a.Notes)-1] += "\n" + l
		default:
			warning = false
		}
	}
	return a
}
