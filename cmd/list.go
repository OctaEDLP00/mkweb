package cmd

import (
	"github.com/spf13/cobra"

	"github.com/OctaEDLP00/mkweb/internal/i18n"
	"github.com/OctaEDLP00/mkweb/internal/templates"
	"github.com/OctaEDLP00/mkweb/internal/ui"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: i18n.M().ListShort,
	Run: func(cmd *cobra.Command, args []string) {
		ui.Write(ui.White + i18n.M().ListTitle + ui.Reset)
		for _, t := range templates.List() {
			ui.Write("    " + ui.Purple + t.Name + ui.Reset + "   " + ui.Yellow + t.Description + ui.Reset)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
