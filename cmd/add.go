package cmd

import (
	"recent-files/store"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:         "add <filepath>",
	Short:       "Track a file open",
	Args:        cobra.ExactArgs(1),
	Annotations: map[string]string{"group": "Core:"},
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return store.Add(args[0])
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
