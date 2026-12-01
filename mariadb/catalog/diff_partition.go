package catalog

import (
	"fmt"
	"regexp"
	"strings"
)

// diffPartitions reports whether the partitioning of two tables differs.
// Partitioning is one clause of the table, so the result is a single bool
// (TableDiffEntry.PartitionChanged). The two sides compare as the text
// showPartitioning gives the spec once each partition's engine is resolved
// (canonicalPartitionSpec), so a partition that names no engine and one that names
// the table's engine are equal.
func diffPartitions(from, to *Table, n *Normalizer) bool {
	if from == nil || to == nil || from.Partitioning == nil || to.Partitioning == nil {
		return canonicalPartitionSpec(from, n) != canonicalPartitionSpec(to, n)
	}
	a, b := partitionSpecWithResolvedEngine(from, n), partitionSpecWithResolvedEngine(to, n)
	foldSystemTimeSpecs(a, b, n.CanonicalEngine(from), n.CanonicalEngine(to))
	return showPartitioning(a) != showPartitioning(b)
}

// systemTimeDefaultParts is the partition count of PARTITION BY SYSTEM_TIME
// that states none: one HISTORY partition and the CURRENT one.
const systemTimeDefaultParts = 2

// foldSystemTimeSpecs folds what the server decides for two SYSTEM_TIME
// partitionings out of their comparison. A STARTS one side leaves out is the
// time the server created the table, so it matches any. Under AUTO the server
// appends HISTORY partitions as time passes, so only the ones both sides have
// are compared, with the CURRENT one.
func foldSystemTimeSpecs(a, b *PartitionInfo, engineA, engineB string) {
	if a.Type != "SYSTEM_TIME" || b.Type != "SYSTEM_TIME" {
		return
	}
	a.Starts, b.Starts = canonicalStarts(a.Starts), canonicalStarts(b.Starts)
	if a.Starts == "" || b.Starts == "" {
		a.Starts, b.Starts = "", ""
	}
	if !a.Auto || !b.Auto {
		for _, pi := range []*PartitionInfo{a, b} {
			if pi.NumParts == 0 && len(pi.Partitions) == 0 {
				pi.NumParts = systemTimeDefaultParts
			}
		}
		return
	}
	if (len(a.Partitions) == 0) != (len(b.Partitions) == 0) && a.SubType == "" && b.SubType == "" {
		a.Partitions, b.Partitions = systemTimeDefinitions(a, engineA), systemTimeDefinitions(b, engineB)
	}
	a.NumParts, b.NumParts = 0, 0
	history := func(pi *PartitionInfo) int {
		return len(pi.Partitions) - 1 // the last partition is the CURRENT one
	}
	if k := min(history(a), history(b)); k >= 0 {
		for _, pi := range []*PartitionInfo{a, b} {
			pi.Partitions = append(pi.Partitions[:k:k], pi.Partitions[len(pi.Partitions)-1])
		}
	}
}

// systemTimeDefinitions are the partitions of a SYSTEM_TIME partitioning: those
// it lists, or the ones the server names for its PARTITIONS count.
func systemTimeDefinitions(pi *PartitionInfo, engine string) []*PartitionDefInfo {
	if len(pi.Partitions) > 0 {
		return pi.Partitions
	}
	count := pi.NumParts
	if count == 0 {
		count = systemTimeDefaultParts
	}
	var defs []*PartitionDefInfo
	for i := range count - 1 {
		defs = append(defs, &PartitionDefInfo{Name: fmt.Sprintf("p%d", i), SystemTime: "HISTORY", Engine: engine})
	}
	return append(defs, &PartitionDefInfo{Name: "pn", SystemTime: "CURRENT", Engine: engine})
}

// dateOnlyStarts is a STARTS literal that names a day, which starts at midnight.
var dateOnlyStarts = regexp.MustCompile(`^'\d{4}-\d{2}-\d{2}'$`)

// canonicalStarts writes a STARTS literal as SHOW CREATE TABLE does, without
// its TIMESTAMP keyword: '2024-01-01' and TIMESTAMP'2024-01-01 00:00:00' are
// one time.
func canonicalStarts(starts string) string {
	s := strings.TrimSpace(starts)
	if len(s) > len("TIMESTAMP") && strings.EqualFold(s[:len("TIMESTAMP")], "TIMESTAMP") {
		s = strings.TrimSpace(s[len("TIMESTAMP"):])
	}
	if dateOnlyStarts.MatchString(s) {
		s = s[:len(s)-1] + " 00:00:00'"
	}
	return s
}

// canonicalPartitionSpec returns showPartitioning of the table's partitioning
// with engines and the KEY algorithm folded (partitionSpecWithResolvedEngine), or
// "" when the table is not partitioned.
func canonicalPartitionSpec(t *Table, n *Normalizer) string {
	if t == nil || t.Partitioning == nil {
		return ""
	}
	return showPartitioning(partitionSpecWithResolvedEngine(t, n))
}

// keyAlgorithmDefault is the KEY ALGORITHM that compares equal to none written.
// The catalog uses 0 for no ALGORITHM written.
const keyAlgorithmDefault = 2

// partitionSpecWithResolvedEngine returns a copy of the table's PartitionInfo
// with each partition's and subpartition's engine resolved to the table's
// effective engine, the KEY algorithm folded, and the expression and bounds passed
// through the Normalizer.
func partitionSpecWithResolvedEngine(t *Table, n *Normalizer) *PartitionInfo {
	pi := t.Partitioning
	engine := n.CanonicalEngine(t) // lower-cased effective engine; never returns ""

	out := *pi
	out.Algorithm = foldKeyAlgorithm(pi.Algorithm)
	out.SubAlgo = foldKeyAlgorithm(pi.SubAlgo)
	out.Expr = n.CanonicalPartitionExpr(pi.Expr)
	out.SubExpr = n.CanonicalPartitionExpr(pi.SubExpr)
	out.Partitions = make([]*PartitionDefInfo, len(pi.Partitions))
	for i, pd := range pi.Partitions {
		cp := *pd
		cp.Engine = resolvePartitionEngine(pd.Engine, engine)
		cp.ValueExpr = canonicalPartitionValueExpr(pd.ValueExpr, n)
		if len(pd.SubPartitions) > 0 {
			cp.SubPartitions = make([]*SubPartitionDefInfo, len(pd.SubPartitions))
			for j, sp := range pd.SubPartitions {
				csp := *sp
				csp.Engine = resolvePartitionEngine(sp.Engine, engine)
				cp.SubPartitions[j] = &csp
			}
		}
		out.Partitions[i] = &cp
	}
	return &out
}

// canonicalPartitionValueExpr passes a partition bound through the Normalizer,
// leaving MAXVALUE and an empty bound as they are.
func canonicalPartitionValueExpr(value string, n *Normalizer) string {
	if value == "" || value == "MAXVALUE" {
		return value
	}
	return n.CanonicalPartitionValue(value)
}

// resolvePartitionEngine returns the table's engine for a partition that declares
// none, or declares the same engine in another case; otherwise the declared
// engine.
func resolvePartitionEngine(declared, tableEngine string) string {
	d := strings.TrimSpace(declared)
	if d == "" || strings.EqualFold(d, tableEngine) {
		return tableEngine
	}
	return d
}

// foldKeyAlgorithm maps KEY ALGORITHM 2 to 0 (none written); other values pass
// through.
func foldKeyAlgorithm(algo int) int {
	if algo == keyAlgorithmDefault {
		return 0
	}
	return algo
}
