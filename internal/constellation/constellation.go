// package constellation reads guidance from a constellation tree.
package constellation

import (
	"crypto/rand"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Constellation is a read-only handle to the configured root directory.
type Constellation struct {
	root   *os.Root
	random io.Reader
}

// New opens the configured constellation root for the caller to close.
// a nil random source uses the system's cryptographic random source.
func New(root string, random io.Reader) (*Constellation, error) {
	if err := checkRootPath(root); err != nil {
		return nil, fmt.Errorf("open constellation root: %w", err)
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open constellation root: %w", err)
	}
	if random == nil {
		random = rand.Reader
	}
	return &Constellation{root: dir, random: random}, nil
}

func checkRootPath(root string) error {
	name := filepath.ToSlash(root)
	part := filepath.VolumeName(name)
	remainder := name[len(part):]
	if strings.HasPrefix(remainder, "/") {
		part += string(filepath.Separator)
	}
	for segment := range strings.SplitSeq(remainder, "/") {
		switch segment {
		case "":
			continue
		case "..":
			return fmt.Errorf("parent segment in root path %q", root)
		}
		part = filepath.Join(part, segment)
		if _, err := lstatWithoutSymlink(part, os.Lstat); err != nil {
			return err
		}
	}
	return nil
}

func (c *Constellation) Close() error {
	return c.root.Close()
}

// root-relative paths use slash-separated names as written in the tree.
func validPath(name string) bool {
	_, err := filepath.Localize(name)
	return err == nil && name != "."
}

func within(dir, name string) bool {
	dirParts := strings.Split(dir, "/")
	nameParts := strings.Split(name, "/")
	return len(nameParts) > len(dirParts) && slices.Equal(dirParts, nameParts[:len(dirParts)])
}

// check every component before opening a path. os.Root also keeps the
// filesystem operation beneath the configured root.
func (c *Constellation) stat(name string) (fs.FileInfo, error) {
	if !validPath(name) {
		return nil, fmt.Errorf("invalid constellation path %q", name)
	}
	var info fs.FileInfo
	var part string
	for segment := range strings.SplitSeq(name, "/") {
		if part != "" {
			part += "/"
		}
		part += segment
		var err error
		info, err = lstatWithoutSymlink(filepath.FromSlash(part), c.root.Lstat)
		if err != nil {
			return nil, err
		}
	}
	return info, nil
}

func lstatWithoutSymlink(name string, lstat func(string) (fs.FileInfo, error)) (fs.FileInfo, error) {
	info, err := lstat(name)
	if err != nil {
		return nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil, fmt.Errorf("symbolic link %q is not allowed", name)
	}
	return info, nil
}

func (c *Constellation) requireFile(name string) error {
	info, err := c.stat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%q is not a regular file", name)
	}
	return nil
}

func (c *Constellation) readFile(name string) (string, error) {
	if err := c.requireFile(name); err != nil {
		return "", err
	}
	data, err := c.root.ReadFile(filepath.FromSlash(name))
	return string(data), err
}

func (c *Constellation) requireDir(name string) error {
	info, err := c.stat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", name)
	}
	return nil
}

func (c *Constellation) walkNotes(dir string, visit func(string)) error {
	if err := c.requireDir(dir); err != nil {
		return err
	}
	return fs.WalkDir(c.root.FS(), dir, func(name string, info fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info.Type().IsRegular() && strings.HasSuffix(name, ".md") {
			visit(name)
		}
		return nil
	})
}
