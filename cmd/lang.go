package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/OctaEDLP00/mkweb/internal/i18n"
	"github.com/OctaEDLP00/mkweb/internal/ui"
)

// runSetLang valida el idioma, lo persiste en la configuración del
// usuario y avisa en el idioma recién elegido. Lo comparten
// `mkweb lang set` y `mkweb setlang`.
func runSetLang(args []string) error {
	lang := args[0]
	normalized, err := i18n.Normalize(lang)
	if err != nil {
		msg := fmt.Sprintf(i18n.M().LangUnsupported, lang, strings.Join(i18n.Languages, ", "))
		ui.Error(msg)
		return fmt.Errorf("%s", msg)
	}
	if err := i18n.Set(normalized); err != nil {
		return err
	}
	fmt.Printf(i18n.M().LangSetSuccess+"\n", normalized)
	return nil
}

// initLangCmd arma el grupo `mkweb lang [set|get]`.
func initLangCmd() *cobra.Command {
	langCmd := &cobra.Command{
		Use:   "lang",
		Short: i18n.M().LangShort,
		Long:  i18n.M().LangLong,
	}

	langCmd.AddCommand(&cobra.Command{
		Use:       "set <lang>",
		Short:     i18n.M().LangSetShort,
		Long:      i18n.M().LangSetLong,
		Args:      cobra.ExactArgs(1),
		ValidArgs: i18n.Languages,
		RunE: func(_ *cobra.Command, args []string) error {
			return runSetLang(args)
		},
	})

	langCmd.AddCommand(&cobra.Command{
		Use:   "get",
		Short: i18n.M().LangGetShort,
		Long:  i18n.M().LangGetLong,
		Args:  cobra.NoArgs,
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Printf(i18n.M().LangGetCurrent+"\n", i18n.Current())
		},
	})

	return langCmd
}

func init() {
	rootCmd.AddCommand(initLangCmd())

	// Alias directo: `mkweb setlang <lang>`.
	rootCmd.AddCommand(&cobra.Command{
		Use:       "setlang <lang>",
		Short:     i18n.M().SetLangShort,
		Long:      i18n.M().SetLangLong,
		Args:      cobra.ExactArgs(1),
		ValidArgs: i18n.Languages,
		RunE: func(_ *cobra.Command, args []string) error {
			return runSetLang(args)
		},
	})
}
