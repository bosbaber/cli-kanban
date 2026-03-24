package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore <backup-name>",
	Short: "Restore the database from a backup",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if dbPath == "" {
			return fmt.Errorf("no database path configured")
		}

		backupDir := filepath.Join(filepath.Dir(dbPath), "backups")
		backupPath := filepath.Join(backupDir, args[0])

		if _, err := os.Stat(backupPath); os.IsNotExist(err) {
			return fmt.Errorf("backup %q not found", args[0])
		}

		// Close current connection before overwriting the DB file
		if database != nil {
			_ = database.Close()
			database = nil
		}

		if err := copyFile(backupPath, dbPath); err != nil {
			return fmt.Errorf("restoring backup: %w", err)
		}

		if jsonOutput {
			out, _ := json.Marshal(map[string]string{"restored": args[0]})
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
		} else {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Restored from backup: %s\n", args[0])
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(restoreCmd)
}
