package i18n

// Messages contiene todos los textos visibles del CLI. Los campos con
// verbos de formato se aplican con fmt.Sprintf/fmt.Printf (o fmt.Errorf
// cuando el formato lleva %w).
type Messages struct {
	// Banner y comandos
	BannerTagline      string
	RootShort          string
	RootLong           string
	CreateShort        string
	CreateLong         string
	CreateFlagTemplate string
	CreateFlagName     string
	CreateFlagPM       string
	CreateFlagInstall  string
	ListShort          string
	ListTitle          string
	VersionShort       string
	LangShort          string
	LangLong           string
	LangSetShort       string
	LangSetLong        string
	LangGetShort       string
	LangGetLong        string
	SetLangShort       string
	SetLangLong        string
	LangSetSuccess     string // %s
	LangGetCurrent     string // %s
	LangUnsupported    string // %s (idioma), %s (disponibles)

	// Prompts y selectores
	PromptTemplate        string // %s (nombres)
	TemplateLabel         string
	AvailableTemplates    string
	TemplateRequired      string
	UnknownTemplate       string // %s
	UnknownTemplateChoose string // %s (nombre), %s (opciones)
	PromptPM              string // %s (nombres)
	PMLabel               string
	AvailablePMs          string
	PMRequired            string
	UnknownPM             string // %s
	UnknownPMChoose       string // %s (nombre), %s (opciones)
	PromptInstall         string // %s (gestor)
	PromptProjectName     string
	ProjectNameRequired   string
	NoTemplates           string
	SelectorHeader        string // %s (label)
	NoOptions             string
	SelectionCancelled    string

	// Errores y salida del generador / gestores de paquetes
	TemplateError    string // %s (plantilla), %w
	WriteError       string // %s (archivo), %w
	PMVersionError   string // %q (salida)
	PMNotInstalled   string // %s (gestor), %w
	PMInstallError   string // %s (gestor), %w
	TemplateSelected string // %s
	ProjectFolder    string // %s
	ProjectCreated   string // %s (proyecto), %s (plantilla)
	PMFallback       string // %s (gestor)
	InstallingDeps   string // %s (gestor)
	DepsInstalled    string
}

// catalog guarda los mensajes por idioma. Agregar un idioma nuevo es
// sumar una entrada acá y a Languages (internal/i18n/i18n.go).
var catalog = map[string]Messages{
	English: english,
	Spanish: spanish,
}

var english = Messages{
	BannerTagline: "mkweb is a web project scaffolder",
	RootShort:     "mkweb is a web project scaffolder",
	RootLong:      "mkweb is a web project scaffolder (vanilla and phaser, in JavaScript or TypeScript).",
	CreateShort:   "Generate a project",
	CreateLong: `Generate a project with the given template.

Examples:
  mkweb create my-game --template phaser-ts --pm pnpm
  mkweb create my-game --template phaser
  mkweb create my-app --template vanilla-ts --pm bun --install
  mkweb create                        (interactive mode)`,
	CreateFlagTemplate: "Project template (vanilla, vanilla-ts, phaser, phaser-ts)",
	CreateFlagName:     "Project name",
	CreateFlagPM:       "Package manager (pnpm, npm, yarn, bun, nube, nub, utoo, upm)",
	CreateFlagInstall:  "Install dependencies after creating the project",
	ListShort:          "List available templates",
	ListTitle:          "Templates:",
	VersionShort:       "Show the CLI version",
	LangShort:          "Manage the CLI language",
	LangLong: `Manage the CLI language.

Examples:
  mkweb lang set en
  mkweb lang get`,
	LangSetShort: "Set the language for the CLI",
	LangSetLong: `Set the language for the CLI.

Examples:
  mkweb lang set en
  mkweb lang set es`,
	LangGetShort: "Get the current language for the CLI",
	LangGetLong: `Get the current language for the CLI.

Examples:
  mkweb lang get`,
	SetLangShort:    "Set the language for the CLI (alias of `lang set`)",
	SetLangLong:     "Set the language for the CLI.\n\nExamples:\n  mkweb setlang en\n  mkweb setlang es",
	LangSetSuccess:  "Language set to: %s",
	LangGetCurrent:  "Current language: %s",
	LangUnsupported: "Unsupported language: %s. Available: %s",

	PromptTemplate:        "◇ Template [%s]: ",
	TemplateLabel:         "Template",
	AvailableTemplates:    "Available templates:",
	TemplateRequired:      "Template is required",
	UnknownTemplate:       "Unknown template: %s",
	UnknownTemplateChoose: "Unknown template: %s. Choose one of: %s",
	PromptPM:              "◇ Package manager [%s]: ",
	PMLabel:               "Package manager",
	AvailablePMs:          "Available package managers:",
	PMRequired:            "Package manager is required",
	UnknownPM:             "Unknown package manager: %s",
	UnknownPMChoose:       "Unknown package manager: %s. Choose one of: %s",
	PromptInstall:         "◇ Install dependencies with %s now? [y/N]: ",
	PromptProjectName:     "◇ Project name: ",
	ProjectNameRequired:   "Project name is required",
	NoTemplates:           "no templates registered",
	SelectorHeader:        "◇ %s (↑/↓ + Enter, q to exit):",
	NoOptions:             "no options to choose from",
	SelectionCancelled:    "selection cancelled",

	TemplateError:    "template %s: %w",
	WriteError:       "write %s: %w",
	PMVersionError:   "could not parse a version from %q",
	PMNotInstalled:   "%s is not installed or did not respond: %w",
	PMInstallError:   "%s install: %w",
	TemplateSelected: "%s template selected",
	ProjectFolder:    "project folder: %s",
	ProjectCreated:   "Project '%s' created with template '%s'",
	PMFallback:       "%s is not installed: generating without the packageManager field",
	InstallingDeps:   "Installing dependencies with %s...",
	DepsInstalled:    "Dependencies installed",
}

var spanish = Messages{
	BannerTagline: "mkweb es un creador de proyectos para web",
	RootShort:     "mkweb es un creador de proyectos para web",
	RootLong:      "mkweb es un creador de proyectos para web (vanilla y phaser, en JavaScript o TypeScript).",
	CreateShort:   "Generar un proyecto",
	CreateLong: `Genera un proyecto con la plantilla indicada.

Ejemplos:
  mkweb create my-game --template phaser-ts --pm pnpm
  mkweb create my-game --template phaser
  mkweb create mi-app --template vanilla-ts --pm bun --install
  mkweb create                        (modo interactivo)`,
	CreateFlagTemplate: "Plantilla del proyecto (vanilla, vanilla-ts, phaser, phaser-ts)",
	CreateFlagName:     "Nombre del proyecto",
	CreateFlagPM:       "Gestor de paquetes (pnpm, npm, yarn, bun, nube, nub, utoo, upm)",
	CreateFlagInstall:  "Instalar dependencias tras crear el proyecto",
	ListShort:          "Mostrar las plantillas disponibles",
	ListTitle:          "Plantillas:",
	VersionShort:       "Mostrar la versión del CLI",
	LangShort:          "Gestionar el idioma del CLI",
	LangLong: `Gestiona el idioma del CLI.

Ejemplos:
  mkweb lang set en
  mkweb lang get`,
	LangSetShort: "Establecer el idioma del CLI",
	LangSetLong: `Establece el idioma del CLI.

Ejemplos:
  mkweb lang set en
  mkweb lang set es`,
	LangGetShort: "Mostrar el idioma actual del CLI",
	LangGetLong: `Muestra el idioma actual del CLI.

Ejemplos:
  mkweb lang get`,
	SetLangShort:    "Establecer el idioma del CLI (alias de `lang set`)",
	SetLangLong:     "Establece el idioma del CLI.\n\nEjemplos:\n  mkweb setlang en\n  mkweb setlang es",
	LangSetSuccess:  "Idioma establecido: %s",
	LangGetCurrent:  "Idioma actual: %s",
	LangUnsupported: "Idioma no soportado: %s. Disponibles: %s",

	PromptTemplate:        "◇ Plantilla [%s]: ",
	TemplateLabel:         "Plantilla",
	AvailableTemplates:    "Plantillas disponibles:",
	TemplateRequired:      "La plantilla es obligatoria",
	UnknownTemplate:       "Plantilla desconocida: %s",
	UnknownTemplateChoose: "Plantilla desconocida: %s. Elegí una de: %s",
	PromptPM:              "◇ Gestor de paquetes [%s]: ",
	PMLabel:               "Gestor de paquetes",
	AvailablePMs:          "Gestores de paquetes disponibles:",
	PMRequired:            "El gestor de paquetes es obligatorio",
	UnknownPM:             "Gestor de paquetes desconocido: %s",
	UnknownPMChoose:       "Gestor de paquetes desconocido: %s. Elegí uno de: %s",
	PromptInstall:         "◇ ¿Instalar dependencias con %s ahora? [s/N]: ",
	PromptProjectName:     "◇ Nombre del proyecto: ",
	ProjectNameRequired:   "El nombre del proyecto es obligatorio",
	NoTemplates:           "no hay plantillas registradas",
	SelectorHeader:        "◇ %s (↑/↓ + Enter, q para salir):",
	NoOptions:             "sin opciones para elegir",
	SelectionCancelled:    "selección cancelada",

	TemplateError:    "plantilla %s: %w",
	WriteError:       "escribir %s: %w",
	PMVersionError:   "no se pudo interpretar la versión en %q",
	PMNotInstalled:   "%s no está instalado o no respondió: %w",
	PMInstallError:   "%s install: %w",
	TemplateSelected: "plantilla %s seleccionada",
	ProjectFolder:    "carpeta del proyecto: %s",
	ProjectCreated:   "Proyecto '%s' creado con la plantilla '%s'",
	PMFallback:       "%s no está instalado: se genera sin el campo packageManager",
	InstallingDeps:   "Instalando dependencias con %s...",
	DepsInstalled:    "Dependencias instaladas",
}
