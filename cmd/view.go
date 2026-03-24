package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var viewCmd = &cobra.Command{
	Use:   "view <reference>",
	Short: "View issue details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		issue, err := issueStore.GetIssue(args[0])
		if err != nil {
			return err
		}

		if jsonOutput {
			out, err := json.MarshalIndent(issue, "", "  ")
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return nil
		}

		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Reference:   %s\n", issue.Reference)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Summary:     %s\n", issue.Summary)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Description: %s\n", issue.Description)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "State:       %s\n", issue.State)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Priority:    %s\n", issue.Priority)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Due Date:    %s\n", issue.DueDate)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Created:     %s\n", issue.CreatedAt.Format("2006-01-02 15:04:05"))
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Modified:    %s\n", issue.LastModified.Format("2006-01-02 15:04:05"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(viewCmd)
}
