package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	editSummary     string
	editDescription string
	editPriority    string
	editDueDate     string
)

var editCmd = &cobra.Command{
	Use:   "edit <reference>",
	Short: "Edit issue fields",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var summaryPtr, descPtr, prioPtr, duePtr *string

		if cmd.Flags().Changed("summary") {
			summaryPtr = &editSummary
		}
		if cmd.Flags().Changed("description") {
			descPtr = &editDescription
		}
		if cmd.Flags().Changed("priority") {
			prioPtr = &editPriority
		}
		if cmd.Flags().Changed("due") {
			duePtr = &editDueDate
		}

		if err := issueStore.EditIssue(args[0], summaryPtr, descPtr, prioPtr, duePtr); err != nil {
			return err
		}

		// Show updated issue
		issue, err := issueStore.GetIssue(args[0])
		if err != nil {
			// If summary changed, the old ref may be stale — show success message anyway
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Issue updated")
			return nil
		}

		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Updated %s — %s\n", issue.Reference, issue.Summary)
		return nil
	},
}

func init() {
	editCmd.Flags().StringVar(&editSummary, "summary", "", "New summary")
	editCmd.Flags().StringVar(&editDescription, "description", "", "New description")
	editCmd.Flags().StringVar(&editPriority, "priority", "", "New priority: low, medium, high, critical")
	editCmd.Flags().StringVar(&editDueDate, "due", "", "New due date (YYYY-MM-DD)")
	rootCmd.AddCommand(editCmd)
}
