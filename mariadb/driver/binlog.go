package driver

import (
	"context"
	"fmt"
	"strings"

	"github.com/bytebase/omni/driver"
)

// BinlogAccess implements driver.BinlogReader.
func (d *Driver) BinlogAccess(ctx context.Context) (driver.BinlogAccess, error) {
	var access driver.BinlogAccess
	var logBin string
	if err := d.db.QueryRowContext(ctx, "SELECT @@log_bin").Scan(&logBin); err != nil {
		return access, fmt.Errorf("failed to check if binary logging is enabled: %w", err)
	}
	access.Enabled = logBin == "1" || strings.EqualFold(logBin, "ON")
	// SHOW BINARY LOGS is an error when binary logging is off.
	if !access.Enabled {
		return access, nil
	}
	logs, err := d.db.QueryContext(ctx, "SHOW BINARY LOGS")
	if err != nil {
		return access, nil
	}
	_ = logs.Close()
	access.Listable = true
	grants, err := d.ownGrants(ctx)
	if err != nil {
		return access, fmt.Errorf("failed to check user grants: %w", err)
	}
	access.Granted = grantsReplication(grants)
	if !access.Granted {
		return access, nil
	}
	if err := d.db.QueryRowContext(ctx, "SELECT @@binlog_format").Scan(&access.Format); err != nil {
		return access, fmt.Errorf("failed to check binlog format: %w", err)
	}
	return access, nil
}

func (d *Driver) ownGrants(ctx context.Context) ([]string, error) {
	rows, err := d.db.QueryContext(ctx, "SHOW GRANTS")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var grants []string
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			return nil, err
		}
		grants = append(grants, grant)
	}
	return grants, rows.Err()
}

func grantsReplication(grants []string) bool {
	for _, grant := range grants {
		grant = strings.ToUpper(grant)
		if strings.Contains(grant, "REPLICATION SLAVE") || strings.Contains(grant, "ALL PRIVILEGES") {
			return true
		}
	}
	return false
}
