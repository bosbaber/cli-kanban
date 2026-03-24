package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history <reference>",
	Short: "View the history of an issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		events, err := issueStore.GetHistory(args[0])
		if err != nil {
			return err
		}

		if jsonOutput {
			out, err := json.MarshalIndent(events, "", "  ")
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return nil
		}

		for _, e := range events {
			ts := e.CreatedAt.Format("2006-01-02 15:04:05")
			switch e.EventType {
			case "created":
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[%s] created\n", ts)
			case "transition":
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[%s] transition: %s → %s\n", ts, e.OldValue, e.NewValue)
			case "modified":
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[%s] modified %s: %s → %s\n", ts, e.FieldName, e.OldValue, e.NewValue)
			case "comment":
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[%s] comment: %s\n", ts, e.Detail)
			case "deleted":
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[%s] deleted\n", ts)
			default:
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[%s] %s\n", ts, e.EventType)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(historyCmd)
}
