package catalog

import (
	"cmp"
	"slices"
	"sort"
	"strings"
)

// MySQL SDL diff — triggers (the full BEFORE/AFTER × INSERT/UPDATE/DELETE surface).
//
// Triggers are DATABASE-level objects in MySQL (keyed by (database, name), each bound to a
// table via Trigger.Table), unlike PG where a trigger hangs off a relation. So diffTriggers
// mirrors diffTables' whole-catalog shape — build a (database, name) map from each side and
// report Add / Drop / Modify — rather than PG's per-relation diffTriggers. It is wired into
// DiffWithNormalizer (diff.go) and reported via SchemaDiff.Triggers.
//
// IDEMPOTENCE is the point of this node. A trigger has no ALTER form in MySQL, and the synced
// (stored) schema is read back from information_schema.triggers / SHOW CREATE TRIGGER. The
// canonical key the diff compares is the set of fields that survive that round-trip identically:
//
//   - Timing (BEFORE/AFTER)     — the parser upper-cases it on both the user and the readback
//     side, so it compares directly.
//   - Event (INSERT/UPDATE/DELETE) — likewise upper-cased by the parser.
//   - Table (the owning table)  — compared case-insensitively (MySQL identifier folding).
//   - Body (the trigger action statement) — MySQL stores the body VERBATIM (byte-for-byte the
//     text the user wrote: whitespace, newlines, case, and any BEGIN…END block are preserved in
//     both information_schema.triggers.ACTION_STATEMENT and SHOW CREATE TRIGGER). Verified on
//     live 5.7.25 + 8.0.32. So body equality is an exact compare after trimming surrounding
//     whitespace (the loader already TrimSpaces it in createTrigger).
//
// DELIBERATELY NOT COMPARED (each would phantom-diff a no-op trigger against its own readback —
// see the normalization flags in the PR body):
//
//   - Definer — the user form usually omits DEFINER (the loader defaults it to `root`@`%`),
//     while the readback always carries the server's DEFINER; the two spellings also differ
//     (the SHOW-CREATE backtick form vs the parser's bare form). DEFINER is an ownership/security
//     attribute, not schema shape, and is conventionally ignored in a declarative schema diff.
//   - Order (FOLLOWS/PRECEDES) — compared only for a (table, timing, event) group whose order
//     both catalogs state (triggerOrderStated, reorderedTriggers). An SDL group with no
//     FOLLOWS or PRECEDES states none: its statement order is not the order it fires in.
//   - CharacterSetClient / CollationConnection / DatabaseCollation — session/connection charset
//     metadata captured at create time, not part of the trigger's declarative shape; the user
//     SDL form carries the loader's session defaults, the readback carries the creating
//     session's. Ignored, same rationale as DEFINER.
//
// implemented by omni:triggers breadth node
func diffTriggers(from, to *Catalog, n *Normalizer) []TriggerDiffEntry {
	fromMap := buildTriggerMap(from)
	toMap := buildTriggerMap(to)

	var result []TriggerDiffEntry

	// Dropped: in from but not in to.
	for key, fromTrig := range fromMap {
		if _, ok := toMap[key]; !ok {
			result = append(result, TriggerDiffEntry{
				Action:   DiffDrop,
				Database: key.db,
				Name:     key.name,
				From:     fromTrig,
			})
		}
	}

	// Added or modified: in to.
	for key, toTrig := range toMap {
		fromTrig, ok := fromMap[key]
		if !ok {
			result = append(result, TriggerDiffEntry{
				Action:   DiffAdd,
				Database: key.db,
				Name:     key.name,
				To:       toTrig,
			})
			continue
		}
		// Both exist — a change is rendered as DROP + CREATE (no ALTER TRIGGER in MySQL).
		if triggersChanged(fromTrig, toTrig, n) {
			result = append(result, TriggerDiffEntry{
				Action:   DiffModify,
				Database: key.db,
				Name:     key.name,
				From:     fromTrig,
				To:       toTrig,
			})
		}
	}

	result = append(result, reorderedTriggers(from, to, fromMap, toMap, result)...)

	// Determinism: sort by (database, name, action) so the diff — and the DDL generate-core
	// derives from it — is stable across runs.
	sort.Slice(result, func(i, j int) bool {
		if result[i].Database != result[j].Database {
			return result[i].Database < result[j].Database
		}
		if result[i].Name != result[j].Name {
			return result[i].Name < result[j].Name
		}
		return result[i].Action < result[j].Action
	})

	return result
}

// buildTriggerMap indexes every trigger in a catalog by (database, name), both lower-cased.
// MySQL has no schemas/namespaces, so the database is the qualifying scope.
func buildTriggerMap(c *Catalog) map[triggerKey]*Trigger {
	m := make(map[triggerKey]*Trigger)
	if c == nil {
		return m
	}
	for _, db := range c.Databases() {
		for name, trig := range db.Triggers {
			if trig == nil {
				continue // defensive; the loader never stores nil
			}
			m[triggerKey{db: toLower(db.Name), name: name}] = trig
		}
	}
	return m
}

// triggerKey is the identity key for a trigger: (database, name) lower-cased.
type triggerKey struct {
	db   string
	name string
}

// triggersChanged reports whether two same-identity triggers differ in any compared field.
// The compared set is Timing, Event, Table, and canonical Body (see the diffTriggers doc for
// what is deliberately excluded and why). Any difference means DROP + CREATE.
func triggersChanged(from, to *Trigger, n *Normalizer) bool {
	if !strings.EqualFold(from.Timing, to.Timing) {
		return true
	}
	if !strings.EqualFold(from.Event, to.Event) {
		return true
	}
	if !strings.EqualFold(from.Table, to.Table) {
		return true
	}
	// A body written under an sql_mode that reads as text means another thing under another mode.
	if (textTrigger(from) || textTrigger(to)) && !(textTrigger(from) && textTrigger(to) && sameSQLMode(from.SQLMode, to.SQLMode)) {
		return true
	}
	return canonicalTriggerBody(from.Body, n) != canonicalTriggerBody(to.Body, n)
}

// canonicalTriggerBody reduces a trigger action statement to its canonical comparison form.
// MySQL preserves the body verbatim on storage (verified on live 5.7.25 + 8.0.32), so the
// user form and the engine readback are already byte-identical for the body; the only
// canonicalization needed is trimming surrounding whitespace (which the loader's createTrigger
// already applies, so this is belt-and-suspenders for any caller that builds a Trigger directly).
// The Normalizer is threaded for signature symmetry with the other Canonical* helpers and to
// leave a single seam should a future version diverge in stored-body form.
func canonicalTriggerBody(body string, _ *Normalizer) string {
	return strings.TrimSpace(body)
}

// triggerOrderStated reports whether c states the order tr's (table, timing, event) group fires
// in: synced metadata lists every group in ACTION_ORDER, and an SDL states a group's order with
// FOLLOWS or PRECEDES on one of its triggers, as the SDL dump writes them.
func triggerOrderStated(c *Catalog, tr *Trigger) bool {
	if c == nil || tr == nil || tr.Database == nil {
		return false
	}
	return c.triggerOrderSynced || slices.ContainsFunc(triggerGroupPeers(tr.Database, tr.Table, tr.Timing, tr.Event),
		func(peer *Trigger) bool { return peer.Order != nil })
}

// reorderedTriggers returns a DiffModify for each trigger that is otherwise unchanged but must
// be recreated so its (table, timing, event) group fires in to's order, where both catalogs
// state that order. It recreates the fewest: every kept trigger outside the longest run
// already in that order.
func reorderedTriggers(from, to *Catalog, fromMap, toMap map[triggerKey]*Trigger, entries []TriggerDiffEntry) []TriggerDiffEntry {
	recreated := make(map[triggerKey]bool, len(entries))
	for _, e := range entries {
		recreated[triggerKey{db: e.Database, name: e.Name}] = true
	}
	type groupKey struct{ db, table, timing, event string }
	groups := make(map[groupKey][]triggerKey)
	for key, tr := range toMap {
		if _, ok := fromMap[key]; ok && !recreated[key] {
			g := groupKey{key.db, toLower(tr.Table), strings.ToUpper(tr.Timing), strings.ToUpper(tr.Event)}
			groups[g] = append(groups[g], key)
		}
	}
	var result []TriggerDiffEntry
	for _, kept := range groups {
		if !triggerOrderStated(from, fromMap[kept[0]]) || !triggerOrderStated(to, toMap[kept[0]]) {
			continue
		}
		slices.SortFunc(kept, func(a, b triggerKey) int { return cmp.Compare(toMap[a].ActionOrder, toMap[b].ActionOrder) })
		fromOrders := make([]int, len(kept))
		for i, key := range kept {
			fromOrders[i] = fromMap[key].ActionOrder
		}
		inOrder := longestIncreasing(fromOrders)
		for i, key := range kept {
			if !inOrder[i] {
				result = append(result, TriggerDiffEntry{Action: DiffModify, Database: key.db, Name: key.name, From: fromMap[key], To: toMap[key]})
			}
		}
	}
	return result
}

// longestIncreasing marks the members of a longest strictly increasing subsequence of values.
func longestIncreasing(values []int) []bool {
	length, prev := make([]int, len(values)), make([]int, len(values))
	best := -1
	for i := range values {
		length[i], prev[i] = 1, -1
		for j := 0; j < i; j++ {
			if values[j] < values[i] && length[j]+1 > length[i] {
				length[i], prev[i] = length[j]+1, j
			}
		}
		if best < 0 || length[i] > length[best] {
			best = i
		}
	}
	keep := make([]bool, len(values))
	for i := best; i >= 0; i = prev[i] {
		keep[i] = true
	}
	return keep
}
