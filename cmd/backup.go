package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup the database",
	RunE: func(cmd *cobra.Command, args []string) error {
		if dbPath == "" {
			return fmt.Errorf("no database path configured")
		}

		backupDir := filepath.Join(filepath.Dir(dbPath), "backups")
		if err := os.MkdirAll(backupDir, 0750); err != nil {
			return fmt.Errorf("creating backup directory: %w", err)
		}

		// Checkpoint WAL to ensure all data is flushed to the main DB file
		if database != nil {
			_, _ = database.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
		}

		name := time.Now().Format("2006-01-02_150405") + ".db"
		dest := filepath.Join(backupDir, name)

		if err := copyFile(dbPath, dest); err != nil {
			return fmt.Errorf("creating backup: %w", err)
		}

		if jsonOutput {
			out, _ := json.Marshal(map[string]string{"backup": name})
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
		} else {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Backup created: %s\n", name)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(backupCmd)
}

func copyFile(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer func() {
		cerr := out.Close()
		if err == nil {
			err = cerr
		}
	}()

	_, err = io.Copy(out, in)
	return err
}
