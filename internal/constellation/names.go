package constellation

import (
	"os"
	"strings"

	"github.com/michaelquigley/zodiac/internal/names"
)

func (c *Constellation) isNameList(path string) bool {
	for _, list := range []string{names.GivenPath, names.NounsPath} {
		if path == list {
			return true
		}
		if !strings.EqualFold(path, list) {
			continue
		}
		// a differently cased spelling can name the same file.
		info, err := c.stat(path)
		if err != nil {
			return false
		}
		override, err := c.stat(list)
		return err == nil && os.SameFile(info, override)
	}
	return false
}

func (c *Constellation) nameLists() (names.Lists, error) {
	return names.Load(c.readFile)
}
