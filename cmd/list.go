package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var (
	listStateFilter    string
	listPriorityFilter string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues",
	RunE: func(cmd *cobra.Command, args []string) error {
		issues, err := issueStore.ListIssues(listStateFilter, listPriorityFilter)
		if err != nil {
			return err
		}

		if len(issues) == 0 {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No issues found")
			return nil
		}

		if jsonOutput {
			out, err := json.MarshalIndent(issues, "", "  ")
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return nil
		}

		table := tablewriter.NewWriter(cmd.OutOrStdout())
		table.SetHeader([]string{"Reference", "Summary", "State", "Priority", "Due Date"})
		table.SetBorder(false)
		for _, issue := range issues {
			table.Append([]string{
				issue.Reference,
				issue.Summary,
				issue.State,
				issue.Priority,
				issue.DueDate,
			})
		}
		table.Render()
		return nil
	},
}

func init() {
	listCmd.Flags().StringVar(&listStateFilter, "state", "", "Filter by state")
	listCmd.Flags().StringVar(&listPriorityFilter, "priority", "", "Filter by priority")
	rootCmd.AddCommand(listCmd)
}
