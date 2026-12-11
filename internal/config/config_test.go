package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// withHome points the user's home at a fresh directory, optionally holding a
// configuration file, and clears the environment variable.
func withHome(t *testing.T, config string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(EnvRoot, "")
	if config != "" {
		dir := filepath.Join(home, ".config", "zodiac")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func TestFindRootPrecedence(t *testing.T) {
	home := withHome(t, "root: /from/config\n")
	configFile := filepath.Join(home, ".config", "zodiac", "config.yaml")

	got, err := FindRoot("")
	if err != nil || got != (Root{Path: "/from/config", Source: configFile}) {
		t.Fatalf("config only: root = %+v, error = %v", got, err)
	}

	t.Setenv(EnvRoot, "/from/env")
	got, err = FindRoot("")
	if err != nil || got != (Root{Path: "/from/env", Source: EnvRoot}) {
		t.Fatalf("env over config: root = %+v, error = %v", got, err)
	}

	got, err = FindRoot("/from/flag")
	if err != nil || got != (Root{Path: "/from/flag", Source: "--root"}) {
		t.Fatalf("flag over env: root = %+v, error = %v", got, err)
	}
}

func TestFindRootStopsWhenNothingNamesARoot(t *testing.T) {
	for _, tc := range []struct{ name, config string }{
		{"no file", ""},
		{"no root key", "other: value\n"},
		{"empty root", "root: \"\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withHome(t, tc.config)
			if _, err := FindRoot(""); !errors.Is(err, ErrNoRoot) {
				t.Fatalf("error = %v, want %v", err, ErrNoRoot)
			}
		})
	}
}

func TestFindRootReportsABrokenConfigFile(t *testing.T) {
	withHome(t, "root: [\n")
	if _, err := FindRoot(""); err == nil || errors.Is(err, ErrNoRoot) {
		t.Fatalf("error = %v, want a read error", err)
	}
}

func TestFindRootPlacesConfigPaths(t *testing.T) {
	home := withHome(t, "root: ~/constellation\n")
	if got, err := FindRoot(""); err != nil || got.Path != home+"/constellation" {
		t.Fatalf("home path: root = %+v, error = %v", got, err)
	}

	withHome(t, "root: constellation\n")
	got, err := FindRoot("")
	want := filepath.Join(os.Getenv("HOME"), ".config", "zodiac") + string(filepath.Separator) + "constellation"
	if err != nil || got.Path != want {
		t.Fatalf("relative path: root = %+v, error = %v, want %q", got, err, want)
	}
}
