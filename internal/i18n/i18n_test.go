package i18n

import (
	"reflect"
	"runtime"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		tag  string
		want string
		ok   bool
	}{
		{"es", Spanish, true},
		{"ES", Spanish, true},
		{"es_ES.UTF-8", Spanish, true},
		{"es-AR", Spanish, true},
		{"en", English, true},
		{"en_US.UTF-8", English, true},
		{"en-GB", English, true},
		{"de_DE", "", false},
		{"fr", "", false},
		{"", "", false},
		{"C", "", false},
	}

	for _, tt := range tests {
		got, err := Normalize(tt.tag)
		if tt.ok && err != nil {
			t.Errorf("Normalize(%q): error inesperado: %v", tt.tag, err)
		}
		if !tt.ok && err == nil {
			t.Errorf("Normalize(%q): se esperaba error", tt.tag)
		}
		if got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.tag, got, tt.want)
		}
	}
}

func TestDetect(t *testing.T) {
	clearLocale := func(t *testing.T) {
		t.Helper()
		for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
			t.Setenv(key, "")
		}
	}

	t.Run("sin variables cae a inglés", func(t *testing.T) {
		clearLocale(t)
		if got := Detect(); got != English {
			t.Errorf("Detect() = %q, want %q", got, English)
		}
	})

	t.Run("LANG español", func(t *testing.T) {
		clearLocale(t)
		t.Setenv("LANG", "es_ES.UTF-8")
		if got := Detect(); got != Spanish {
			t.Errorf("Detect() = %q, want %q", got, Spanish)
		}
	})

	t.Run("LANG inglés", func(t *testing.T) {
		clearLocale(t)
		t.Setenv("LANG", "en_US.UTF-8")
		if got := Detect(); got != English {
			t.Errorf("Detect() = %q, want %q", got, English)
		}
	})

	t.Run("LC_ALL tiene prioridad sobre LANG", func(t *testing.T) {
		clearLocale(t)
		t.Setenv("LC_ALL", "es_ES.UTF-8")
		t.Setenv("LANG", "en_US.UTF-8")
		if got := Detect(); got != Spanish {
			t.Errorf("Detect() = %q, want %q", got, Spanish)
		}
	})

	t.Run("idioma no soportado cae a inglés", func(t *testing.T) {
		clearLocale(t)
		t.Setenv("LANG", "de_DE.UTF-8")
		if got := Detect(); got != English {
			t.Errorf("Detect() = %q, want %q", got, English)
		}
	})

	t.Run("LANGUAGE es una lista de prioridad", func(t *testing.T) {
		clearLocale(t)
		t.Setenv("LANGUAGE", "de:es")
		if got := Detect(); got != Spanish {
			t.Errorf("Detect() = %q, want %q", got, Spanish)
		}
	})
}

func TestSetAndConfigOverride(t *testing.T) {
	// os.UserConfigDir respeta XDG_CONFIG_HOME solo en Linux; en otros SO
	// el test escribiría en la config real del usuario.
	if runtime.GOOS != "linux" {
		t.Skip("XDG_CONFIG_HOME solo aplica en Linux")
	}
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	// Parte de un locale inglés para comprobar que la config gana.
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "en_US.UTF-8")
	t.Setenv("LANGUAGE", "")
	reset()

	if err := Set("es_ES"); err != nil {
		t.Fatalf("Set(es_ES): %v", err)
	}
	if got := Current(); got != Spanish {
		t.Errorf("Current() = %q, want %q", got, Spanish)
	}

	// Tras reiniciar el estado, la config persiste el override.
	t.Setenv("LANG", "en_US.UTF-8")
	reset()
	if got := Current(); got != Spanish {
		t.Errorf("Current() tras recargar = %q, want %q (override de config)", got, Spanish)
	}

	if err := Set("de"); err == nil {
		t.Error("Set(de): se esperaba error")
	}
	if got := Current(); got != Spanish {
		t.Errorf("Current() tras Set inválido = %q, want %q", got, Spanish)
	}
}

// reset limpia el estado memoizado para que el próximo Current() vuelva
// a resolver desde config/locale.
func reset() {
	current = ""
}

func TestCatalogComplete(t *testing.T) {
	if len(catalog) != len(Languages) {
		t.Fatalf("catalog tiene %d idiomas, Languages %d", len(catalog), len(Languages))
	}
	typ := reflect.TypeOf(Messages{})
	for _, lang := range Languages {
		msgs, ok := catalog[lang]
		if !ok {
			t.Fatalf("falta el catálogo de %q", lang)
		}
		v := reflect.ValueOf(msgs)
		for i := 0; i < typ.NumField(); i++ {
			if v.Field(i).String() == "" {
				t.Errorf("idioma %q: campo %s vacío", lang, typ.Field(i).Name)
			}
		}
	}
}
