package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	createDescription string
	createPriority    string
	createDueDate     string
	createState       string
)

var createCmd = &cobra.Command{
	Use:   "create <summary>",
	Short: "Create a new issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		summary := args[0]

		reference, err := issueStore.CreateIssue(summary, createDescription, createPriority, createState, createDueDate)
		if err != nil {
			return err
		}

		if jsonOutput {
			out, _ := json.Marshal(map[string]string{"reference": reference})
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
		} else {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Created new issue with reference %s\n", reference)
		}
		return nil
	},
}

func init() {
	createCmd.Flags().StringVar(&createDescription, "description", "", "Issue description")
	createCmd.Flags().StringVar(&createPriority, "priority", "medium", "Priority: low, medium, high, critical")
	createCmd.Flags().StringVar(&createDueDate, "due", "", "Due date (YYYY-MM-DD)")
	createCmd.Flags().StringVar(&createState, "state", "backlog", "Initial state: backlog, todo, inprogress, done")
	rootCmd.AddCommand(createCmd)
}
