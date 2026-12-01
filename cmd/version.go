package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/OctaEDLP00/mkweb/internal/config"
	"github.com/OctaEDLP00/mkweb/internal/i18n"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: i18n.M().VersionShort,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("mkweb %s\n", config.Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
