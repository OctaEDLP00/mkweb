package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// File es el contenido del archivo de configuración del usuario
// (~/.config/mkweb/config.json en Linux, el equivalente por SO según
// os.UserConfigDir). Por ahora solo guarda el idioma elegido.
type File struct {
	Language string `json:"language,omitempty"`
}

// Path devuelve la ruta del archivo de configuración del usuario.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mkweb", "config.json"), nil
}

// LoadLanguage devuelve el idioma guardado por `mkweb lang set`, si existe.
func LoadLanguage() (string, bool) {
	path, err := Path()
	if err != nil {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return "", false
	}
	if f.Language == "" {
		return "", false
	}
	return f.Language, true
}

// SaveLanguage persiste el idioma elegido en el archivo de configuración.
func SaveLanguage(lang string) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(File{Language: lang}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
