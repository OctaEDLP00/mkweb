// Package i18n resuelve el idioma del CLI (sistema o configurado por el
// usuario) y expone los mensajes traducidos. Idiomas: inglés y español.
package i18n

import (
	"fmt"
	"os"
	"strings"

	"github.com/OctaEDLP00/mkweb/internal/config"
)

const (
	English = "en"
	Spanish = "es"
)

// Languages son los idiomas soportados, en el orden en que se listan.
var Languages = []string{English, Spanish}

// current es el idioma activo; "" hasta que se resuelva por primera vez.
var current string

// Current devuelve el idioma activo, resolviéndolo si hace falta.
func Current() string {
	if current == "" {
		resolve()
	}
	return current
}

// M devuelve los mensajes del idioma activo.
func M() Messages {
	return catalog[Current()]
}

// Set valida lang, lo persiste en la configuración del usuario y lo deja
// activo para el resto del proceso.
func Set(lang string) error {
	l, err := Normalize(lang)
	if err != nil {
		return err
	}
	if err := config.SaveLanguage(l); err != nil {
		return err
	}
	current = l
	return nil
}

// resolve decide el idioma: primero el override del usuario (config) y
// si no hay, el locale del sistema.
func resolve() {
	if saved, ok := config.LoadLanguage(); ok {
		if l, err := Normalize(saved); err == nil {
			current = l
			return
		}
	}
	current = Detect()
}

// Detect deduce el idioma desde el locale del sistema. Revisa LC_ALL,
// LC_MESSAGES, LANG y LANGUAGE en ese orden; si ninguno está soportado
// cae a inglés.
func Detect() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		value := os.Getenv(key)
		if value == "" {
			continue
		}
		// LANGUAGE puede ser una lista de prioridad separada por ":".
		for _, part := range strings.Split(value, ":") {
			if l, err := Normalize(part); err == nil {
				return l
			}
		}
	}
	return English
}

// Normalize convierte un locale ("es_ES.UTF-8", "es-AR", "ES", "en_US")
// al código soportado. Devuelve error si el idioma no está soportado.
func Normalize(tag string) (string, error) {
	switch primary(tag) {
	case English:
		return English, nil
	case Spanish:
		return Spanish, nil
	default:
		return "", fmt.Errorf("unsupported language: %q", tag)
	}
}

// primary extrae el código primario en minúsculas: "es_ES.UTF-8" -> "es".
func primary(tag string) string {
	t := strings.ToLower(strings.TrimSpace(tag))
	t = strings.SplitN(t, ".", 2)[0] // quita ".UTF-8"
	t = strings.SplitN(t, "@", 2)[0] // quita "@euro"
	t = strings.ReplaceAll(t, "-", "_")
	return strings.SplitN(t, "_", 2)[0]
}
