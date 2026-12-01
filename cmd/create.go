package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/OctaEDLP00/mkweb/internal/generator"
	"github.com/OctaEDLP00/mkweb/internal/i18n"
	"github.com/OctaEDLP00/mkweb/internal/pm"
	"github.com/OctaEDLP00/mkweb/internal/templates"
	"github.com/OctaEDLP00/mkweb/internal/ui"
)

var (
	createTemplate string
	createName     string
	createPM       string
	createInstall  bool
)

var createCmd = &cobra.Command{
	Use:   "create [name]",
	Short: i18n.M().CreateShort,
	Long:  i18n.M().CreateLong,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := createName
		if len(args) > 0 && name == "" {
			name = args[0]
		}
		template := createTemplate
		pmName := createPM

		// Fallback interactivo: preguntar lo que no vino por flags
		// (equivale al bloque "Interactive fallback" de mkweb.sh).
		bannerShown := false
		showBanner := func() {
			if !bannerShown {
				ui.Banner()
				bannerShown = true
			}
		}

		if template == "" {
			showBanner()
			t, err := ui.PromptTemplate()
			if err != nil {
				return err
			}
			template = t
		}

		if !templates.IsValid(template) {
			msg := fmt.Sprintf(i18n.M().UnknownTemplate, template)
			ui.Error(msg)
			return fmt.Errorf("%s", msg)
		}

		if name == "" {
			showBanner()
			n, err := ui.PromptProjectName()
			if err != nil {
				return err
			}
			name = n
		}

		if pmName == "" {
			showBanner()
			p, err := ui.PromptPackageManager()
			if err != nil {
				return err
			}
			pmName = p
		}

		if !pm.IsValid(pmName) {
			msg := fmt.Sprintf(i18n.M().UnknownPM, pmName)
			ui.Error(msg)
			return fmt.Errorf("%s", msg)
		}

		// Resuelve "<pm>@<semver>" con la versión instalada. Para npm,
		// `npm --version` refleja el npm del Node activo. Si el gestor no
		// está instalado se genera sin el campo packageManager.
		spec, err := pm.Resolve(pmName)
		if err != nil {
			ui.Warning(fmt.Sprintf(i18n.M().PMFallback, pmName))
			spec = ""
		}

		if err := generator.Generate(generator.Options{
			ProjectName:    name,
			TemplateName:   template,
			PackageManager: spec,
		}); err != nil {
			return err
		}

		doInstall := createInstall
		if !createInstall && bannerShown {
			doInstall, err = ui.PromptInstall(pmName)
			if err != nil {
				return err
			}
		}

		if doInstall {
			ui.Info(fmt.Sprintf(i18n.M().InstallingDeps, pmName))
			if err := pm.Install(name, pmName); err != nil {
				return err
			}
			ui.Success(i18n.M().DepsInstalled)
			ui.NextStepsInstalled(name, pmName)
			return nil
		}

		ui.NextSteps(name, pmName)
		return nil
	},
}

func init() {
	createCmd.Flags().StringVarP(&createTemplate, "template", "t", "", i18n.M().CreateFlagTemplate)
	createCmd.Flags().StringVarP(&createName, "name", "n", "", i18n.M().CreateFlagName)
	createCmd.Flags().StringVarP(&createPM, "pm", "p", "", i18n.M().CreateFlagPM)
	createCmd.Flags().BoolVar(&createInstall, "install", false, i18n.M().CreateFlagInstall)
	rootCmd.AddCommand(createCmd)
}
