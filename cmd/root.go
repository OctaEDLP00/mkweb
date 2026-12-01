package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/OctaEDLP00/mkweb/internal/i18n"
)

var rootCmd = &cobra.Command{
	Use:   "mkweb",
	Short: i18n.M().RootShort,
	Long:  i18n.M().RootLong,
}

// Execute es el punto de entrada del CLI.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
