package catalog

import (
	"fmt"
	"strings"
	"time"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// createEvent installs the event stmt defines. authored is true for a
// statement a user runs, false for an event a snapshot already holds, whose
// times MySQL judged when it was created.
func (c *Catalog) createEvent(stmt *nodes.CreateEventStmt, authored bool) error {
	// An unqualified name with no database selected is 1046 whatever follows
	// it: the parser answers it at the name, so before the schedule or a
	// status this release does not spell, and before an event whose time has
	// passed is dropped (mysql:8.0.46).
	if stmt.Schema == "" && c.currentDB == "" {
		return errNoDatabaseSelected()
	}
	spelled := stmt.Enable
	if !authored && spelled == "DISABLE ON REPLICA" && c.session.Version < MySQL84 {
		// A snapshot synced from MySQL 8.4, whose SHOW CREATE EVENT spells
		// DISABLE ON SLAVE this way; 8.4 still accepts the 8.0 spelling.
		spelled = "DISABLE ON SLAVE"
	}
	status, err := c.eventStatus(spelled)
	if err != nil {
		return err
	}
	// A one-time event whose time has passed, or one whose ENDS has, is
	// dropped as soon as it is created unless it is ON COMPLETION PRESERVE,
	// and 8.0 drops it before it looks the event's database or name up:
	// mysql:8.0.11 to 9.7.4 take `CREATE EVENT nosuchdb.ev ON SCHEDULE AT
	// '2020-01-01 00:00:00' DO ...`, and one of an existing event's name, with
	// note 1588 (5.7 answers 1049 and 1537).
	loc, knownZone := c.sessionTimeLocation()
	schedule, at, timed := eventScheduleText(stmt.Schedule, loc)
	now := time.Now()
	judged := authored && !c.loadingSDL && knownZone
	passed := judged && timed && at.Before(now)
	ended := false
	if judged && stmt.Schedule != nil && stmt.Schedule.Ends != nil {
		end, ok := eventLiteralTime(stmt.Schedule.Ends, loc)
		ended = ok && end.Before(now)
	}
	dropped := (passed || ended) && !strings.EqualFold(stmt.OnCompletion, "PRESERVE")
	db, err := c.resolveDatabase(stmt.Schema)
	if err != nil && !dropped {
		return err
	}

	// The schedule's expressions are read before the event's name is looked up:
	// over an existing event ev, `CREATE EVENT ev ON SCHEDULE AT nosuchcol DO
	// COMMIT` is 1054 and not the 1537 its name answers (mysql:8.0.46).
	if err := c.validateEventSchedule(stmt.Schedule); err != nil {
		return err
	}
	if authored {
		if err := validateEventTimes(stmt.Schedule, now, loc, knownZone); err != nil {
			return err
		}
	}
	if dropped {
		return nil
	}

	name := stmt.Name
	key := toLower(name)

	if _, exists := db.Events[key]; exists {
		if !stmt.IfNotExists {
			return errDupEvent(name)
		}
		return nil
	}

	definer := c.definer(stmt.Definer)

	enable := status
	// A one-time event whose time has passed and that is ON COMPLETION
	// PRESERVE is kept DISABLE (mysql:8.0.46).
	if passed && (enable == "" || strings.EqualFold(enable, "ENABLE")) {
		enable = "DISABLE"
	}

	event := &Event{
		Name:         name,
		Database:     db,
		Definer:      definer,
		Schedule:     schedule,
		OnCompletion: stmt.OnCompletion,
		Enable:       enable,
		Comment:      stmt.Comment,
		Body:         strings.TrimSpace(stmt.BodyText),
	}

	db.Events[key] = event
	return nil
}

// eventStatus returns the status the server stores for a statement's
// opt_ev_status, "" when it names none. MySQL 8.4 stores a replica-side
// disabled event as DISABLE ON REPLICA whichever spelling made it (SHOW CREATE
// EVENT on mysql:8.4.13), and 8.0 as DISABLE ON SLAVE. 8.0.46's sql_yacc.yy
// has no DISABLE ON REPLICA arm, so at MySQL80 that spelling is a syntax error.
func (c *Catalog) eventStatus(status string) (string, error) {
	if status != "DISABLE ON SLAVE" && status != "DISABLE ON REPLICA" {
		return status, nil
	}
	if c.session.Version >= MySQL84 {
		return "DISABLE ON REPLICA", nil
	}
	if status == "DISABLE ON REPLICA" {
		return "", &Error{
			Code:     1064,
			SQLState: "42000",
			Message:  "You have an error in your SQL syntax; MySQL 8.0 has no DISABLE ON REPLICA, which MySQL 8.4 adds",
		}
	}
	return status, nil
}

// validateEventSchedule refuses a schedule expression that reads a column. An
// event's AT, EVERY, STARTS and ENDS are evaluated on their own, with no table
// in scope, so `AT utf8mb4` names no column and MySQL answers 1054, `Unknown
// column 'utf8mb4' in 'field list'` (mysql:8.0.46). Each expression is read as
// a view body's no-FROM target list is, which is where the code and its message
// come from. CREATE EVENT and ALTER EVENT both answer it, and before the event
// the statement names: `ALTER EVENT nosuchevent ON SCHEDULE AT nosuchcol` is
// 1054 and not the 1537 or 1146 its name would answer.
func (c *Catalog) validateEventSchedule(schedule *nodes.EventSchedule) error {
	if schedule == nil {
		return nil
	}
	for _, expr := range []nodes.ExprNode{schedule.At, schedule.Every, schedule.Starts, schedule.Ends} {
		if expr == nil || !exprNamesColumn(expr) {
			continue
		}
		sel := &nodes.SelectStmt{TargetList: []nodes.ExprNode{&nodes.ResTarget{Val: expr}}}
		if _, err := c.analyzeViewBody(sel, ""); err != nil {
			return err
		}
	}
	return nil
}

func (c *Catalog) alterEvent(stmt *nodes.AlterEventStmt) error {
	status, err := c.eventStatus(stmt.Enable)
	if err != nil {
		return err
	}
	db, err := c.resolveDatabase(stmt.Schema)
	if err != nil {
		return err
	}

	// The schedule is read before the event is looked up, as CREATE EVENT's is.
	if err := c.validateEventSchedule(stmt.Schedule); err != nil {
		return err
	}
	loc, knownZone := c.sessionTimeLocation()
	if err := validateEventTimes(stmt.Schedule, time.Now(), loc, knownZone); err != nil {
		return err
	}

	// MySQL refuses renaming an event to its own (schema, name) with 1551
	// (ER_EVENT_SAME_NAME) before looking up whether the event exists.
	if stmt.RenameTo != "" {
		renameSchema := stmt.RenameSchema
		if renameSchema == "" {
			if cur, curErr := c.resolveDatabase(""); curErr == nil {
				renameSchema = cur.Name
			}
		}
		if c.sameDatabase(db.Name, renameSchema) && toLower(stmt.Name) == toLower(stmt.RenameTo) {
			return errEventSameName()
		}
	}

	name := stmt.Name
	key := toLower(name)

	event, exists := db.Events[key]
	if !exists {
		return errNoSuchEvent(db.Name, name)
	}

	// The new name is checked before anything changes, so a statement that fails leaves the
	// event as it was.
	var target *Database
	if stmt.RenameTo != "" {
		// A new name with no database goes to the current one, whichever database the event was
		// in: with `a` current, ALTER EVENT b.e RENAME TO f makes a.f (mysql:8.0.46, mariadb:11.8.8).
		if target, err = c.resolveDatabase(stmt.RenameSchema); err != nil {
			return err
		}
		if _, taken := target.Events[toLower(stmt.RenameTo)]; taken {
			return errDupEvent(stmt.RenameTo)
		}
	}

	// ALTER EVENT makes the account that runs it the event's definer unless
	// it names one: mysql:8.0.46 gives an event `nobody`@`%` made the
	// definer `root`@`localhost` when root alters its comment.
	if stmt.Definer != "" || c.currentUser != "" {
		event.Definer = c.definer(stmt.Definer)
	}

	// Update schedule if specified.
	if stmt.Schedule != nil {
		event.Schedule, _, _ = eventScheduleText(stmt.Schedule, loc)
	}

	// Update ON COMPLETION if specified.
	if stmt.OnCompletion != "" {
		event.OnCompletion = stmt.OnCompletion
	}

	// Update enable/disable if specified.
	if status != "" {
		event.Enable = status
	}

	// Update comment if specified.
	if stmt.Comment != "" {
		event.Comment = stmt.Comment
	}

	// Update body if specified.
	if stmt.BodyText != "" {
		event.Body = strings.TrimSpace(stmt.BodyText)
	}

	// Handle RENAME TO.
	if target != nil {
		newKey := toLower(stmt.RenameTo)
		delete(db.Events, key)
		event.Name = stmt.RenameTo
		event.Database = target
		target.Events[newKey] = event
	}

	return nil
}

func (c *Catalog) dropEvent(stmt *nodes.DropEventStmt) error {
	db, err := c.resolveDatabase(stmt.Schema)
	if err != nil {
		if stmt.IfExists {
			return nil
		}
		return err
	}

	name := stmt.Name
	key := toLower(name)

	if _, exists := db.Events[key]; !exists {
		if stmt.IfExists {
			return nil
		}
		return errNoSuchEvent(db.Name, name)
	}

	delete(db.Events, key)
	return nil
}

// ShowCreateEvent produces MySQL 8.0-compatible SHOW CREATE EVENT output.
//
// MySQL 8.0 SHOW CREATE EVENT format:
//
//	CREATE DEFINER=`root`@`%` EVENT `event_name` ON SCHEDULE schedule ON COMPLETION [NOT] PRESERVE [ENABLE|DISABLE|DISABLE ON SLAVE|DISABLE ON REPLICA] [COMMENT 'string'] DO event_body
func (c *Catalog) ShowCreateEvent(database, name string) string {
	db := c.GetDatabase(database)
	if db == nil {
		return ""
	}
	event := db.Events[toLower(name)]
	if event == nil {
		return ""
	}
	return showCreateEvent(event)
}

func showCreateEvent(e *Event) string {
	if e.Definition != "" {
		return e.Definition
	}
	var b strings.Builder

	b.WriteString("CREATE")

	// DEFINER
	if e.Definer != "" {
		b.WriteString(fmt.Sprintf(" DEFINER=%s", e.Definer))
	}

	b.WriteString(fmt.Sprintf(" EVENT %s", quoteIdent(e.Name)))

	// ON SCHEDULE
	if e.Schedule != "" {
		b.WriteString(fmt.Sprintf(" ON SCHEDULE %s", e.Schedule))
	}

	// ON COMPLETION
	if e.OnCompletion == "NOT PRESERVE" {
		b.WriteString(" ON COMPLETION NOT PRESERVE")
	} else if e.OnCompletion == "PRESERVE" {
		b.WriteString(" ON COMPLETION PRESERVE")
	} else {
		// MySQL default: NOT PRESERVE, shown explicitly in SHOW CREATE EVENT
		b.WriteString(" ON COMPLETION NOT PRESERVE")
	}

	// ENABLE / DISABLE
	if e.Enable == "DISABLE" {
		b.WriteString(" DISABLE")
	} else if e.Enable == "DISABLE ON SLAVE" || e.Enable == "DISABLE ON REPLICA" {
		b.WriteString(" " + e.Enable)
	} else {
		// MySQL default: ENABLE, shown explicitly in SHOW CREATE EVENT
		b.WriteString(" ENABLE")
	}

	// COMMENT
	if e.Comment != "" {
		b.WriteString(fmt.Sprintf(" COMMENT '%s'", escapeComment(e.Comment)))
	}

	// DO event_body
	if e.Body != "" {
		b.WriteString(fmt.Sprintf(" DO %s", e.Body))
	}

	return b.String()
}
