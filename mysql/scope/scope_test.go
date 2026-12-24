package scope

import (
	"math/rand"
	"strings"
	"testing"
)

// TestLookupsMatchScans checks FirstEqualFold and FirstWithColumn against the
// scans over AllEntries they replace, on names spelled with runes whose case
// folding is not ASCII's: the Kelvin sign folds with k, the long s with s,
// and invalid bytes compare as U+FFFD.
func TestLookupsMatchScans(t *testing.T) {
	alphabet := []string{"a", "A", "k", "K", "K", "s", "S", "ſ", "ß", "ẞ", "σ", "ς", "Σ", "é", "É", "\xff", "\xfe", "�", "_", "1"}
	r := rand.New(rand.NewSource(1))
	word := func() string {
		var b strings.Builder
		for i := 0; i < 1+r.Intn(3); i++ {
			b.WriteString(alphabet[r.Intn(len(alphabet))])
		}
		return b.String()
	}
	for round := 0; round < 200; round++ {
		s := New()
		for i := 0; i < 1+r.Intn(12); i++ {
			var cols []Column
			for j := 0; j < r.Intn(4); j++ {
				cols = append(cols, Column{Name: word(), Position: j + 1})
			}
			s.Add(word(), &Table{Columns: cols})
			for probe := 0; probe < 20; probe++ {
				name := word()
				wantName, wantFound := "", false
				for _, e := range s.AllEntries() {
					if strings.EqualFold(e.Name, name) {
						wantName, wantFound = e.Name, true
						break
					}
				}
				if e, found := s.FirstEqualFold(name); found != wantFound || e.Name != wantName {
					t.Fatalf("FirstEqualFold(%q) = %q, %v; scan finds %q, %v", name, e.Name, found, wantName, wantFound)
				}
				wantName, wantFound = "", false
				for _, e := range s.AllEntries() {
					if e.Table.GetColumn(name) != nil {
						wantName, wantFound = e.Name, true
						break
					}
				}
				if e, found := s.FirstWithColumn(name); found != wantFound || e.Name != wantName {
					t.Fatalf("FirstWithColumn(%q) = %q, %v; scan finds %q, %v", name, e.Name, found, wantName, wantFound)
				}
			}
		}
	}
}

// TestExactNames holds a scope NewExact made to telling entry names apart by
// case, and one New made to folding them; column names fold in both.
func TestExactNames(t *testing.T) {
	lower := &Table{Name: "t", Columns: []Column{{Name: "a", Position: 1}}}
	upper := &Table{Name: "T", Columns: []Column{{Name: "b", Position: 1}}}

	exact := NewExact()
	exact.Add("t", lower)
	exact.Add("T", upper)
	if exact.GetTable("t") != lower || exact.GetTable("T") != upper {
		t.Errorf("GetTable does not tell t and T apart")
	}
	if e, ok := exact.First("T"); !ok || e.Table != upper {
		t.Errorf("First(T) = %v, %v; want T", e, ok)
	}
	if _, _, err := exact.ResolveQualifiedColumn("t", "A"); err != nil {
		t.Errorf("t.A: %v", err)
	}
	if _, _, err := exact.ResolveQualifiedColumn("T", "a"); err == nil {
		t.Errorf("T.a resolved; want T's own columns only")
	}

	folded := New()
	folded.Add("t", lower)
	if folded.GetTable("T") != lower {
		t.Errorf("GetTable(T) in a folding scope does not find t")
	}
	if e, ok := folded.First("T"); !ok || e.Table != lower {
		t.Errorf("First(T) in a folding scope = %v, %v; want t", e, ok)
	}
}
