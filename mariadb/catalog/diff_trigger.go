package catalog

import (
	"cmp"
	"slices"
	"sort"
	"strings"
)

// diffTriggers compares the triggers of two catalogs, keyed by (database, name).
// Two triggers are equal when their timing, event, table and body match; the body
// is compared as written, after trimming surrounding whitespace.
//
// Not compared: the definer, an environment's account and not schema; and the
// charset and collation of the session that created the trigger. The order
// triggers fire in is compared only for a (table, timing, event) group whose
// order both catalogs state (triggerOrderStated, reorderedTriggers). An SDL group
// with no FOLLOWS or PRECEDES states none: its statement order is not the order
// it fires in.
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
		// A change is a drop and a create; there is no ALTER TRIGGER.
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

// buildTriggerMap indexes every trigger of a catalog by (database, name),
// lower-cased.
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

// triggersChanged reports whether two same-identity triggers differ in Timing,
// Event, Table, Body or a known sql_mode. Any difference is a drop and a create.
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
	if (from.HasSessionContext && to.HasSessionContext && !sameSQLMode(from.SQLMode, to.SQLMode)) || textTrigger(from) != textTrigger(to) {
		return true
	}
	return canonicalTriggerBody(from.Body, n) != canonicalTriggerBody(to.Body, n)
}

// canonicalTriggerBody trims the surrounding whitespace of a trigger body, which
// is otherwise compared as written.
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
	if c.triggerOrderSynced {
		return true
	}
	for _, peer := range tr.Database.Triggers {
		if peer.Order != nil && eqFoldStr(peer.Table, tr.Table) && eqFoldStr(peer.Timing, tr.Timing) && eqFoldStr(peer.Event, tr.Event) {
			return true
		}
	}
	return false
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
	position := func(tr *Trigger) int {
		if tr.Database == nil {
			return 0
		}
		return effectiveTriggerOrder(tr.Database, tr)[toLower(tr.Name)]
	}
	var result []TriggerDiffEntry
	for _, kept := range groups {
		if !triggerOrderStated(from, fromMap[kept[0]]) || !triggerOrderStated(to, toMap[kept[0]]) {
			continue
		}
		toOrders := make(map[triggerKey]int, len(kept))
		for _, key := range kept {
			toOrders[key] = position(toMap[key])
		}
		slices.SortFunc(kept, func(a, b triggerKey) int { return cmp.Compare(toOrders[a], toOrders[b]) })
		fromOrders := make([]int, len(kept))
		for i, key := range kept {
			fromOrders[i] = position(fromMap[key])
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
