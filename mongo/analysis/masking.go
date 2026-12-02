package analysis

import "strings"

// Maskable reports whether masking can find every field of the documents a
// read returns by the schemas of the collections it reads: a find or findOne
// whose projection only includes or excludes fields, or an aggregate whose
// stages keep each field where its collection holds it, apart from the
// documents each join adds.
func (a *StatementAnalysis) Maskable() bool {
	switch a.Operation {
	case OpFind, OpFindOne, OpAggregate:
		return a.UnsupportedStage == ""
	default:
		return false
	}
}

// MaskedReads returns, for a maskable read, the reads whose documents its
// result holds where masking finds them: its collection's documents
// themselves, and those of each collection a $lookup or $graphLookup joins,
// an array at the top-level field its "as" names. A join into a dotted "as"
// nests that array, so it is not among them. Each Database is "", the one
// the statement runs in.
func (a *StatementAnalysis) MaskedReads() []Namespace {
	if !a.Maskable() {
		return nil
	}
	reads := []Namespace{{Collection: a.Collection}}
	for _, join := range a.Joins {
		if !strings.Contains(join.AsField, ".") {
			reads = append(reads, Namespace{Collection: join.Collection})
		}
	}
	return reads
}
