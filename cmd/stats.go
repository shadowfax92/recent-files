package cmd

import (
	"fmt"

	"recent-files/store"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:         "stats",
	Short:       "Show storage stats",
	Annotations: map[string]string{"group": "Maintenance:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		total, unique, size, err := store.Stats()
		if err != nil {
			return err
		}

		label := color.New(color.FgCyan).SprintFunc()
		fmt.Printf("%s  %d\n", label("Log entries:"), total)
		fmt.Printf("%s  %d\n", label("Unique files:"), unique)
		fmt.Printf("%s  %s\n", label("File size:"), humanSize(size))
		fmt.Printf("%s  %s\n", label("Data file:"), store.DataFile)
		return nil
	},
}

func humanSize(b int64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
