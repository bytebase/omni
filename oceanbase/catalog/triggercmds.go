package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// createTrigger creates a trigger, with check holding its body to OceanBase's PL resolver
// (checkStoredProgram).
func (c *Catalog) createTrigger(stmt *nodes.CreateTriggerStmt, check bool) error {
	// A trigger named with a database lives there, and so must its table. OceanBase
	// 4.3.5.6 answers 1049 for a database that is missing, before it looks for the
	// table, and 1435 where the table is in another one. The table's database is its own
	// or the current one, never the trigger's: with b current, CREATE TRIGGER a.tr ... ON
	// t reads b.t and is a 1435, where MySQL reads a.t.
	var named *Database
	if stmt.Schema != "" {
		if named = c.GetDatabase(stmt.Schema); named == nil {
			return errUnknownDatabase(stmt.Schema)
		}
	}

	if err := rejectRemoteRef(stmt.Table); err != nil {
		return err
	}

	// Resolve database from the table reference. OceanBase 4.3.5.6 answers
	// 1146 (Table '<db>.<table>' doesn't exist) rather than 1049 when the
	// table's own database does not exist (unlike the trigger's own database,
	// checked above, which answers 1049).
	schema := ""
	tableName := ""
	if stmt.Table != nil {
		schema = stmt.Table.Schema
		tableName = stmt.Table.Name
	}
	var db *Database
	var err error
	if schema != "" {
		db = c.GetDatabase(schema)
		if db == nil {
			return errNoSuchTable(schema, tableName)
		}
	} else {
		db, err = c.resolveDatabase("")
		if err != nil {
			return err
		}
	}

	// Verify the table exists.
	if tableName != "" {
		tbl := db.GetTable(tableName)
		if tbl == nil {
			return errNoSuchTable(db.Name, tableName)
		}
	}
	if named != nil && named != db {
		return errTriggerInWrongSchema()
	}

	name := stmt.Name
	key := toLower(name)

	// Verify FOLLOWS/PRECEDES references an existing trigger on the same
	// (table, timing, event). OceanBase 4.3.5.6 answers 3011 otherwise.
	if stmt.Order != nil {
		found := false
		if stmt.Order.Schema == "" || strings.EqualFold(stmt.Order.Schema, db.Name) {
			for _, peer := range triggerGroupPeers(db, tableName, stmt.Timing, stmt.Event) {
				if strings.EqualFold(peer.Name, stmt.Order.TriggerName) {
					found = true
					break
				}
			}
		}
		if !found {
			return errReferencedTriggerNotFound(stmt.Order.TriggerName)
		}
	}

	if check {
		if err := checkStoredProgram(stmt); err != nil {
			return err
		}
	}
	if err := validateTriggerBody(stmt.Timing, stmt.Event, stmt.BodyText); err != nil {
		return err
	}

	// OceanBase looks for a trigger of the name last, after the order and the body.
	if _, exists := db.Triggers[key]; exists {
		if !stmt.IfNotExists {
			return errDupTrigger(name)
		}
		return nil
	}

	// MySQL always sets a definer. Default to `root`@`%` when not specified.
	definer := stmt.Definer
	if definer == "" {
		definer = "`root`@`%`"
	}

	trigger := &Trigger{
		Name:                name,
		Database:            db,
		Table:               tableName,
		Timing:              stmt.Timing,
		Event:               stmt.Event,
		Definer:             definer,
		Body:                strings.TrimSpace(stmt.BodyText),
		CharacterSetClient:  c.charsetClient,
		CollationConnection: c.collationConn,
		DatabaseCollation:   db.Collation,
	}

	if stmt.Order != nil {
		trigger.Order = &TriggerOrderInfo{
			Follows:     stmt.Order.Follows,
			TriggerName: stmt.Order.TriggerName,
		}
	}

	assignTriggerActionOrder(db, trigger)
	db.Triggers[key] = trigger
	return nil
}

func validateTriggerBody(timing, event, body string) error {
	lowerBody := strings.ToLower(strings.TrimSpace(body))
	lowerEvent := strings.ToLower(event)
	lowerTiming := strings.ToLower(timing)
	switch lowerEvent {
	case "insert":
		if strings.Contains(lowerBody, "old.") {
			return &Error{Code: 1363, SQLState: "HY000", Message: "There is no OLD row in on INSERT trigger"}
		}
	case "delete":
		if strings.Contains(lowerBody, "new.") {
			return &Error{Code: 1363, SQLState: "HY000", Message: "There is no NEW row in on DELETE trigger"}
		}
	}
	if lowerTiming == "after" && strings.HasPrefix(lowerBody, "set new.") {
		return &Error{Code: 1362, SQLState: "HY000", Message: "Updating of NEW row is not allowed in after trigger"}
	}
	return nil
}

func (c *Catalog) dropTrigger(stmt *nodes.DropTriggerStmt) error {
	schema := ""
	name := ""
	if stmt.Name != nil {
		schema = stmt.Name.Schema
		name = stmt.Name.Name
	}
	db, err := c.resolveDatabase(schema)
	if err != nil {
		if stmt.IfExists {
			return nil
		}
		// OceanBase 4.3.5.6 answers 1360 (Trigger does not exist) rather than
		// 1049 for a qualified DROP TRIGGER naming an unknown database.
		if schema != "" {
			return errNoSuchTrigger(schema, name)
		}
		return err
	}

	key := toLower(name)

	tr, exists := db.Triggers[key]
	if !exists {
		if stmt.IfExists {
			return nil
		}
		return errNoSuchTrigger(db.Name, name)
	}

	delete(db.Triggers, key)
	if tr != nil {
		renumberTriggerGroup(db, tr.Table, tr.Timing, tr.Event)
	}
	return nil
}

func triggerGroupPeers(db *Database, tableName, timing, event string) []*Trigger {
	var peers []*Trigger
	for _, tr := range db.Triggers {
		if tr == nil {
			continue
		}
		if strings.EqualFold(tr.Table, tableName) && strings.EqualFold(tr.Timing, timing) && strings.EqualFold(tr.Event, event) {
			peers = append(peers, tr)
		}
	}
	slices.SortFunc(peers, func(a, b *Trigger) int {
		return cmp.Or(cmp.Compare(a.ActionOrder, b.ActionOrder), cmp.Compare(a.Name, b.Name))
	})
	return peers
}

func assignTriggerActionOrder(db *Database, trigger *Trigger) {
	peers := triggerGroupPeers(db, trigger.Table, trigger.Timing, trigger.Event)
	insertIdx := len(peers)
	if trigger.Order != nil {
		for i, peer := range peers {
			if strings.EqualFold(peer.Name, trigger.Order.TriggerName) {
				if trigger.Order.Follows {
					insertIdx = i + 1
				} else {
					insertIdx = i
				}
				break
			}
		}
	}
	peers = slices.Insert(peers, insertIdx, trigger)
	for i, peer := range peers {
		peer.ActionOrder = i + 1
	}
}

func renumberTriggerGroup(db *Database, tableName, timing, event string) {
	for i, peer := range triggerGroupPeers(db, tableName, timing, event) {
		peer.ActionOrder = i + 1
	}
}

// ShowCreateTrigger produces MySQL 8.0-compatible SHOW CREATE TRIGGER output.
//
// MySQL 8.0 SHOW CREATE TRIGGER format:
//
//	CREATE DEFINER=`root`@`%` TRIGGER `trigger_name` BEFORE INSERT ON `table_name` FOR EACH ROW trigger_body
func (c *Catalog) ShowCreateTrigger(database, name string) string {
	db := c.GetDatabase(database)
	if db == nil {
		return ""
	}
	trigger := db.Triggers[toLower(name)]
	if trigger == nil {
		return ""
	}
	return showCreateTrigger(trigger)
}

func showCreateTrigger(tr *Trigger) string {
	var b strings.Builder

	b.WriteString("CREATE")

	// DEFINER
	if tr.Definer != "" {
		b.WriteString(fmt.Sprintf(" DEFINER=%s", tr.Definer))
	}

	b.WriteString(fmt.Sprintf(" TRIGGER %s %s %s ON %s FOR EACH ROW",
		quoteIdent(tr.Name), tr.Timing, tr.Event, quoteIdent(tr.Table)))

	// Note: MySQL 8.0 SHOW CREATE TRIGGER does NOT include FOLLOWS/PRECEDES.

	// Body
	if tr.Body != "" {
		b.WriteString(fmt.Sprintf(" %s", tr.Body))
	}

	return b.String()
}
