package ui

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/OctaEDLP00/mkweb/internal/i18n"
	"github.com/OctaEDLP00/mkweb/internal/pm"
	"github.com/OctaEDLP00/mkweb/internal/templates"
)

// PromptTemplate pregunta la plantilla (equivale a prompt_template() en
// mkweb.sh). En una terminal muestra un selector navegable con ↑/↓;
// sin TTY (pipes) cae al prompt de texto.
func PromptTemplate() (string, error) {
	list := templates.List()
	if len(list) == 0 {
		return "", errors.New(i18n.M().NoTemplates)
	}

	if isTTY() {
		display := make([]string, len(list))
		for i, t := range list {
			display[i] = t.Name + "   " + t.Description
		}
		idx, err := SelectOption(i18n.M().TemplateLabel, display)
		if err == nil {
			return list[idx].Name, nil
		}
		if errors.Is(err, errSelectionAborted) {
			return "", err
		}
		// Si el modo raw no está disponible, se cae al prompt de texto.
		Enter()
	}

	Write(White + i18n.M().AvailableTemplates + Reset)
	for _, t := range list {
		Write("    " + Purple + t.Name + Reset + "   " + Yellow + t.Description + Reset)
	}
	Enter()
	names := make([]string, len(list))
	for i, t := range list {
		names[i] = t.Name
	}
	for {
		fmt.Printf(i18n.M().PromptTemplate, strings.Join(names, "/"))
		template, err := readLine()
		if err != nil {
			return "", errors.New(i18n.M().TemplateRequired)
		}
		if template == "" {
			Error(i18n.M().TemplateRequired)
			return "", errors.New(i18n.M().TemplateRequired)
		}
		if templates.IsValid(template) {
			return template, nil
		}
		Error(fmt.Sprintf(i18n.M().UnknownTemplateChoose, template, strings.Join(names, ", ")))
	}
}

var stdin = bufio.NewReader(os.Stdin)

func readLine() (string, error) {
	line, err := stdin.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// PromptInstall pregunta si se instalan las dependencias con el gestor
// elegido. Devuelve false ante cualquier respuesta que no sea afirmativa.
func PromptInstall(pmName string) (bool, error) {
	fmt.Printf(i18n.M().PromptInstall, pmName)
	ans, err := readLine()
	if err != nil {
		return false, err
	}
	switch strings.ToLower(ans) {
	case "y", "yes", "s", "si", "sí":
		return true, nil
	default:
		return false, nil
	}
}

// PromptPackageManager pregunta el gestor de paquetes. En una terminal
// muestra un selector navegable con ↑/↓; sin TTY (pipes) cae al prompt
// de texto.
func PromptPackageManager() (string, error) {
	if isTTY() {
		idx, err := SelectOption(i18n.M().PMLabel, pm.Managers)
		if err == nil {
			return pm.Managers[idx], nil
		}
		if errors.Is(err, errSelectionAborted) {
			return "", err
		}
		// Si el modo raw no está disponible, se cae al prompt de texto.
		Enter()
	}
	Write(White + i18n.M().AvailablePMs + Reset)
	for _, m := range pm.Managers {
		Write("    " + Purple + m + Reset)
	}
	Enter()
	for {
		fmt.Printf(i18n.M().PromptPM, strings.Join(pm.Managers, "/"))
		name, err := readLine()
		if err != nil {
			return "", errors.New(i18n.M().PMRequired)
		}
		if name == "" {
			Error(i18n.M().PMRequired)
			return "", errors.New(i18n.M().PMRequired)
		}
		if pm.IsValid(name) {
			return name, nil
		}
		Error(fmt.Sprintf(i18n.M().UnknownPMChoose, name, strings.Join(pm.Managers, ", ")))
	}
}

// PromptProjectName pregunta el nombre del proyecto
// (equivale a prompt_project_name() en mkweb.sh).
func PromptProjectName() (string, error) {
	fmt.Print(i18n.M().PromptProjectName)
	name, err := readLine()
	if err != nil {
		Error(i18n.M().ProjectNameRequired)
		return "", errors.New(i18n.M().ProjectNameRequired)
	}
	if strings.TrimSpace(name) == "" {
		Error(i18n.M().ProjectNameRequired)
		return "", errors.New(i18n.M().ProjectNameRequired)
	}
	return name, nil
}
