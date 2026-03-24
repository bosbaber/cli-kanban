package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var listBackupsCmd = &cobra.Command{
	Use:   "list-backups",
	Short: "List available database backups",
	RunE: func(cmd *cobra.Command, args []string) error {
		if dbPath == "" {
			return fmt.Errorf("no database path configured")
		}

		backupDir := filepath.Join(filepath.Dir(dbPath), "backups")

		entries, err := os.ReadDir(backupDir)
		if err != nil {
			if os.IsNotExist(err) {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No backups found")
				return nil
			}
			return err
		}

		type backupInfo struct {
			Name string `json:"name"`
			Size int64  `json:"size"`
		}

		var backups []backupInfo
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			backups = append(backups, backupInfo{
				Name: entry.Name(),
				Size: info.Size(),
			})
		}

		if len(backups) == 0 {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No backups found")
			return nil
		}

		if jsonOutput {
			out, err := json.MarshalIndent(backups, "", "  ")
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return nil
		}

		for _, b := range backups {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %d bytes\n", b.Name, b.Size)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listBackupsCmd)
}
