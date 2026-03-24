package cmd

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

var dumpCmd = &cobra.Command{
	Use:   "dump",
	Short: "SQL dump of the database (or JSON with --json)",
	RunE: func(cmd *cobra.Command, args []string) error {
		w := cmd.OutOrStdout()

		if jsonOutput {
			issues, err := issueStore.ListIssues("", "")
			if err != nil {
				return fmt.Errorf("listing issues: %w", err)
			}
			out, err := json.MarshalIndent(issues, "", "  ")
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(w, string(out))
			return nil
		}

		// SQL dump: schema then data
		rows, err := database.Query("SELECT sql FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' AND sql IS NOT NULL ORDER BY name")
		if err != nil {
			return fmt.Errorf("reading schema: %w", err)
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			var sqlStr string
			if err := rows.Scan(&sqlStr); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(w, "%s;\n\n", sqlStr)
		}
		if err := rows.Err(); err != nil {
			return err
		}

		for _, table := range []string{"issues", "events"} {
			if err := dumpTable(database, table, w); err != nil {
				return fmt.Errorf("dumping table %s: %w", table, err)
			}
		}

		return nil
	},
}

func dumpTable(db *sql.DB, tableName string, w io.Writer) error {
	// tableName is hardcoded, not user input — safe from injection
	rows, err := db.Query("SELECT * FROM " + tableName) //nolint:gosec
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	cols, err := rows.Columns()
	if err != nil {
		return err
	}

	for rows.Next() {
		values := make([]interface{}, len(cols))
		scanArgs := make([]interface{}, len(cols))
		for i := range values {
			scanArgs[i] = &values[i]
		}
		if err := rows.Scan(scanArgs...); err != nil {
			return err
		}

		var vals []string
		for _, v := range values {
			switch tv := v.(type) {
			case nil:
				vals = append(vals, "NULL")
			case int64:
				vals = append(vals, fmt.Sprintf("%d", tv))
			case float64:
				vals = append(vals, fmt.Sprintf("%g", tv))
			case string:
				vals = append(vals, fmt.Sprintf("'%s'", strings.ReplaceAll(tv, "'", "''")))
			case []byte:
				vals = append(vals, fmt.Sprintf("'%s'", strings.ReplaceAll(string(tv), "'", "''")))
			default:
				vals = append(vals, fmt.Sprintf("'%v'", v))
			}
		}
		_, _ = fmt.Fprintf(w, "INSERT INTO %s (%s) VALUES (%s);\n", tableName, strings.Join(cols, ", "), strings.Join(vals, ", "))
	}
	return rows.Err()
}

func init() {
	rootCmd.AddCommand(dumpCmd)
}
