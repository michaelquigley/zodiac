// package config finds the constellation root a command reads.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/michaelquigley/df/dd"
)

// EnvRoot names the environment variable that supplies a root.
const EnvRoot = "ZODIAC_ROOT"

// UserConfigPath is the user's configuration file. there is no project-level
// file, because a project repository does not say where the constellation is.
const UserConfigPath = "~/.config/zodiac/config.yaml"

// ErrNoRoot is returned when no source names a root.
var ErrNoRoot = errors.New("no constellation root: pass --root, set " + EnvRoot + ", or set root in " + UserConfigPath)

// Config is the user's configuration file.
type Config struct {
	Root string `dd:"root"`
}

// Root is the constellation root and the source that named it.
type Root struct {
	Path   string
	Source string
}

// FindRoot takes the root from the --root flag, then ZODIAC_ROOT, then the
// user's configuration file, and stops at the first that names one. an empty
// value names nothing. paths from the flag and the environment are used as
// written; a relative root in the configuration file is taken from the file's
// directory.
func FindRoot(flag string) (Root, error) {
	if flag != "" {
		return Root{Path: flag, Source: "--root"}, nil
	}
	if env := os.Getenv(EnvRoot); env != "" {
		return Root{Path: env, Source: EnvRoot}, nil
	}

	name, err := expandHome(UserConfigPath)
	if err != nil {
		return Root{}, fmt.Errorf("find %s: %w", UserConfigPath, err)
	}
	raw, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return Root{}, ErrNoRoot
	}
	if err != nil {
		return Root{}, fmt.Errorf("read %s: %w", name, err)
	}
	var cfg Config
	if err := dd.BindYAML(&cfg, raw); err != nil {
		return Root{}, fmt.Errorf("read %s: %w", name, err)
	}
	if cfg.Root == "" {
		return Root{}, ErrNoRoot
	}
	root, err := expandHome(cfg.Root)
	if err != nil {
		return Root{}, fmt.Errorf("root in %s: %w", name, err)
	}
	if !filepath.IsAbs(root) {
		// joined without cleaning, so the framework still sees and refuses a
		// parent segment in the root path.
		root = filepath.Dir(name) + string(filepath.Separator) + root
	}
	return Root{Path: root, Source: name}, nil
}

func expandHome(name string) (string, error) {
	if name != "~" && !strings.HasPrefix(name, "~/") {
		return name, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return home + name[1:], nil
}
