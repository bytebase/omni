package driver

import (
	"context"
	"errors"
	"sort"
	"strings"

	clickhouse "github.com/ClickHouse/clickhouse-go/v2"

	chanalysis "github.com/bytebase/omni/clickhouse/analysis"
	"github.com/bytebase/omni/driver"
)

// The ClickHouse error codes the access reads and the sync answer by falling
// back.
const (
	// unknownFunction is UNKNOWN_FUNCTION, which a release answers for a
	// function it does not have yet.
	unknownFunction int32 = 46
	// unknownIdentifier is UNKNOWN_IDENTIFIER, which a release answers for a
	// system table column it does not have yet.
	unknownIdentifier int32 = 47
	// unknownSetting is UNKNOWN_SETTING, which a release answers for a
	// setting it does not have yet.
	unknownSetting int32 = 115
	// accessDenied is ACCESS_DENIED: the login lacks a grant the statement
	// needs, such as SHOW ACCESS for an access entity or SELECT on the system
	// table that lists one.
	accessDenied int32 = 497
)

// isEngineError reports whether err is the server's exception with code.
func isEngineError(err error, code int32) bool {
	var engineError *clickhouse.Exception
	return errors.As(err, &engineError) && engineError.Code == code
}

func isAccessDenied(err error) bool { return isEngineError(err, accessDenied) }

// getInstanceRoles reads the server's users and roles in name order. Each
// carries, as its Attribute, the access statements the server states for it,
// one per line: its CREATE USER or CREATE ROLE, its grants as SHOW GRANTS
// states them, and the CREATE QUOTA and CREATE SETTINGS PROFILE of every quota
// and settings profile assigned to it by name or by ALL. A user's VALID UNTIL is
// its ValidUntil. Row policies are a database's, so its sync reads them.
//
// A login that may read system.users but not every other access entity gets the
// users without their attributes, which is what the sync read before it read
// more; a sync that worked for a login keeps working.
func (d *Driver) getInstanceRoles(ctx context.Context) ([]*driver.Role, error) {
	users, err := d.instanceUsers(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := d.describeAccess(ctx, users)
	if isAccessDenied(err) {
		for _, user := range users {
			user.ValidUntil, user.Attribute = nil, nil
		}
		return users, nil
	}
	if err != nil {
		return nil, err
	}
	return roles, nil
}

// instanceUsers reads every user and its VALID UNTIL. A user with several
// authentication methods holds one per method, and the server zeroes a method
// that does not expire: the user expires when the last method does, and never
// when one of them does not. A release before VALID UNTIL (24.8 and earlier)
// has no valid_until column and answers UNKNOWN_IDENTIFIER, and its users are
// read without one.
func (d *Driver) instanceUsers(ctx context.Context) ([]*driver.Role, error) {
	query := `
		SELECT
			name,
			if(empty(valid_until) OR arrayExists(t -> toUnixTimestamp(t) = 0, valid_until), '', toString(arrayMax(valid_until)))
		FROM system.users
		ORDER BY name`
	rows, err := d.db.QueryContext(ctx, query)
	if isEngineError(err, unknownIdentifier) {
		query = `
		SELECT
			name,
			''
		FROM system.users
		ORDER BY name`
		rows, err = d.db.QueryContext(ctx, query)
	}
	if err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	defer rows.Close()
	var users []*driver.Role
	for rows.Next() {
		var name, validUntil string
		if err := rows.Scan(&name, &validUntil); err != nil {
			return nil, err
		}
		user := &driver.Role{Name: name}
		if validUntil != "" {
			user.ValidUntil = &validUntil
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	return users, nil
}

// accessKind is one kind of access entity a role's attribute states: the
// system table that lists it and the SHOW CREATE that states one.
type accessKind struct {
	table string
	show  string
}

var (
	accessQuotas   = accessKind{table: "system.quotas", show: "SHOW CREATE QUOTA "}
	accessProfiles = accessKind{table: "system.settings_profiles", show: "SHOW CREATE SETTINGS PROFILE "}
)

// describeAccess adds the server's roles to users and states every one's
// attribute. Its reads need the SHOW ACCESS grants, and the first one the login
// lacks is returned as the server's ACCESS_DENIED.
func (d *Driver) describeAccess(ctx context.Context, users []*driver.Role) ([]*driver.Role, error) {
	roleNames, err := d.accessColumn(ctx, "SELECT name FROM system.roles ORDER BY name")
	if err != nil {
		return nil, err
	}
	type entity struct {
		role     *driver.Role
		show     string
		settings string
	}
	var entities []entity
	for _, user := range users {
		// A user's authentication is a secret the server states in full when
		// the session asks for it, and an attribute is stored by the caller:
		// this statement asks it not to, whatever the connection's settings.
		// A release without the setting (23.3 and earlier) answers
		// UNKNOWN_SETTING, and states no secret either.
		entities = append(entities, entity{role: user, show: "SHOW CREATE USER ", settings: " SETTINGS format_display_secrets_in_show_and_select = 0"})
	}
	for _, name := range roleNames {
		entities = append(entities, entity{role: &driver.Role{Name: name}, show: "SHOW CREATE ROLE "})
	}
	// A user and a role may share a name, and the user sorts first.
	sort.SliceStable(entities, func(i, j int) bool { return entities[i].role.Name < entities[j].role.Name })

	quotas, err := d.assignedAccess(ctx, accessQuotas)
	if err != nil {
		return nil, err
	}
	profiles, err := d.assignedAccess(ctx, accessProfiles)
	if err != nil {
		return nil, err
	}
	roles := make([]*driver.Role, 0, len(entities))
	for _, e := range entities {
		name := chanalysis.Engine.QuoteIdentifier(e.role.Name)
		lines, err := d.accessColumn(ctx, e.show+name+e.settings)
		if e.settings != "" && isEngineError(err, unknownSetting) {
			lines, err = d.accessColumn(ctx, e.show+name)
		}
		if err != nil {
			return nil, err
		}
		// SHOW GRANTS names a user before a role of the same name, so a role
		// that shares a user's name states the user's grants; the server has
		// no statement that names the role alone.
		grants, err := d.accessColumn(ctx, "SHOW GRANTS FOR "+name)
		if err != nil {
			return nil, err
		}
		lines = append(lines, grants...)
		lines = append(lines, quotas[e.role.Name]...)
		lines = append(lines, profiles[e.role.Name]...)
		attribute := strings.Join(lines, "\n")
		e.role.Attribute = &attribute
		roles = append(roles, e.role)
	}
	return roles, nil
}

// assignedAccess states every entity of kind assigned to a user or role, keyed
// by the grantee's name, in the entity's name order. An entity is assigned by
// its TO list, or by TO ALL without an EXCEPT that names the grantee; one
// assigned to nobody is stated for nobody. The server tests the membership,
// so one query answers every pair.
func (d *Driver) assignedAccess(ctx context.Context, kind accessKind) (map[string][]string, error) {
	query := `
		SELECT
			grantee.name,
			entity.name
		FROM ` + kind.table + ` AS entity
		CROSS JOIN (SELECT name FROM system.users UNION DISTINCT SELECT name FROM system.roles) AS grantee
		WHERE has(entity.apply_to_list, grantee.name)
			OR (entity.apply_to_all AND NOT has(entity.apply_to_except, grantee.name))
		ORDER BY entity.name, grantee.name`
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	type assignment struct{ grantee, entity string }
	var assignments []assignment
	for rows.Next() {
		var a assignment
		if err := rows.Scan(&a.grantee, &a.entity); err != nil {
			_ = rows.Close()
			return nil, err
		}
		assignments = append(assignments, a)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, formatErrorWithQuery(err, query)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	// Each entity is stated once, in the order the rows name them.
	stated := map[string][]string{}
	assigned := map[string][]string{}
	for _, a := range assignments {
		statement, ok := stated[a.entity]
		if !ok {
			if statement, err = d.accessColumn(ctx, kind.show+chanalysis.Engine.QuoteIdentifier(a.entity)); err != nil {
				return nil, err
			}
			stated[a.entity] = statement
		}
		assigned[a.grantee] = append(assigned[a.grantee], statement...)
	}
	return assigned, nil
}

// accessColumn runs a statement that answers one string column and returns its
// rows.
func (d *Driver) accessColumn(ctx context.Context, query string) ([]string, error) {
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	defer rows.Close()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, formatErrorWithQuery(err, query)
	}
	return values, nil
}
