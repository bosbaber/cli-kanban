package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var settingsCmd = &cobra.Command{
	Use:   "settings",
	Short: "View current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		backupDir := filepath.Join(filepath.Dir(dbPath), "backups")

		if jsonOutput {
			info := map[string]string{
				"database":   dbPath,
				"backup_dir": backupDir,
			}
			if fi, err := os.Stat(dbPath); err == nil {
				info["db_size_bytes"] = fmt.Sprintf("%d", fi.Size())
			}
			out, err := json.MarshalIndent(info, "", "  ")
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return nil
		}

		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Database: %s\n", dbPath)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Backups:  %s\n", backupDir)
		if fi, err := os.Stat(dbPath); err == nil {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "DB Size:  %d bytes\n", fi.Size())
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(settingsCmd)
}
