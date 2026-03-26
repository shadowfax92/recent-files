package cmd

import (
	"fmt"

	"recent-files/store"

	"github.com/spf13/cobra"
)

var listDays int

var listCmd = &cobra.Command{
	Use:         "list",
	Short:       "List recent files",
	Aliases:     []string{"ls", "l"},
	Annotations: map[string]string{"group": "Core:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		entries, err := store.List(listDays)
		if err != nil {
			return err
		}
		for _, e := range entries {
			fmt.Println(e.Path)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().IntVarP(&listDays, "days", "d", 90, "How far back to look")
	rootCmd.AddCommand(listCmd)
}
