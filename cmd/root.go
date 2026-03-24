package cmd

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bosbaber/cli-kanban/internal/db"
	"github.com/bosbaber/cli-kanban/internal/store"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var (
	jsonOutput bool
	issueStore *store.Store
	database   *sql.DB
	dbPath     string
	testMode   bool
)

var rootCmd = &cobra.Command{
	Use:   "kanban",
	Short: "A CLI kanban board for managing issues",
	Long:  "cli-kanban is a personal kanban board that uses SQLite for persistence.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip DB init if store was injected (e.g. in tests)
		if issueStore != nil {
			return nil
		}

		dbPath = os.Getenv("CLI_KANBAN_DB")
		if dbPath == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("finding home directory: %w", err)
			}
			dbPath = filepath.Join(home, ".cli-kanban", "kanban.db")
		}

		var err error
		database, err = db.Open(dbPath)
		if err != nil {
			return fmt.Errorf("opening database: %w", err)
		}

		issueStore = store.New(database)
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if database != nil && !testMode {
			_ = database.Close()
		}
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// SetStore allows overriding the store (used for testing).
func SetStore(s *store.Store) {
	issueStore = s
	testMode = true
}

// ResetStore clears the store so it can be re-injected.
func ResetStore() {
	issueStore = nil
	database = nil
	dbPath = ""
	testMode = false
}

// GetDBPath returns the current database file path.
func GetDBPath() string {
	return dbPath
}

// SetDBPath sets the database file path (used for testing).
func SetDBPath(p string) {
	dbPath = p
}

// ResetFlags resets all command flags to their defaults (needed for test re-runs).
func ResetFlags() {
	jsonOutput = false
	listStateFilter = ""
	listPriorityFilter = ""
	createDescription = ""
	createPriority = "medium"
	createDueDate = ""
	createState = "backlog"
	editSummary = ""
	editDescription = ""
	editPriority = ""
	editDueDate = ""

	// Reset pflag Changed state for all commands
	rootCmd.Flags().VisitAll(resetFlag)
	rootCmd.PersistentFlags().VisitAll(resetFlag)
	for _, c := range rootCmd.Commands() {
		c.Flags().VisitAll(resetFlag)
	}
}

func resetFlag(f *pflag.Flag) {
	_ = f.Value.Set(f.DefValue)
	f.Changed = false
}

// RegisterFlags is a no-op kept for compatibility. Flag reset is handled by ResetFlags.
func RegisterFlags() {}

// SetDB allows overriding the database (used for testing).
func SetDB(d *sql.DB) {
	database = d
}

// GetRootCmd returns the root command for testing.
func GetRootCmd() *cobra.Command {
	return rootCmd
}
