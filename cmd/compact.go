package cmd

import (
	"fmt"

	"recent-files/store"

	"github.com/spf13/cobra"
)

var compactDays int

var compactCmd = &cobra.Command{
	Use:         "compact",
	Short:       "Prune old entries from the log",
	Annotations: map[string]string{"group": "Maintenance:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		count, err := store.Compact(compactDays)
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Compacted to %d entries\n", count)
		return nil
	},
}

func init() {
	compactCmd.Flags().IntVarP(&compactDays, "days", "d", 90, "Keep entries from last N days")
	rootCmd.AddCommand(compactCmd)
}
