package tables

import (
	"database/sql"
	"fmt"
)

func init() {
	MigrationClient.AddMigration("Add a pending deletion flag to policies", Up_20261202191603, Down_20261202191603)
}

// A deleted policy keeps its row until the policy_membership_cleanup schedule has removed its per-host rows in
// batches, because deleting the row cascades through all of them in one statement.
func Up_20261202191603(tx *sql.Tx) error {
	if columnExists(tx, "policies", "pending_deletion") {
		return nil
	}
	if _, err := tx.Exec(`ALTER TABLE policies ADD COLUMN pending_deletion TINYINT(1) NOT NULL DEFAULT 0`); err != nil {
		return fmt.Errorf("adding pending_deletion to policies: %w", err)
	}
	return nil
}

func Down_20261202191603(tx *sql.Tx) error {
	return nil
}
