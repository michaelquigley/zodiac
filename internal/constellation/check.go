package constellation

import (
	"io/fs"
	"path"
)

// EntryCheck is what a check found under one entry point. when Err is set the
// entry point or its scope could not be read, and the check is incomplete.
type EntryCheck struct {
	Path    string
	Defects []Defect
	Err     error
}

// Check resolves every link in the entry point in dir and in every note under
// its uses, whether or not a bootstrap would load the note.
func (c *Constellation) Check(dir string) EntryCheck {
	check := EntryCheck{Path: path.Join(dir, "bootstrap.md")}
	check.Defects, check.Err = c.scopeDefects(dir)
	return check
}

// CheckAll checks every entry point under the root, in path order. a
// bootstrap.md is passed over only when its frontmatter reads cleanly and
// declares no uses.
func (c *Constellation) CheckAll() ([]EntryCheck, error) {
	var checks []EntryCheck
	err := fs.WalkDir(c.root.FS(), ".", func(name string, info fs.DirEntry, err error) error {
		if err != nil {
			if name == "." {
				return err
			}
			// an unreadable directory may hold entry points, so it is reported.
			checks = append(checks, EntryCheck{Path: name, Err: err})
			return nil
		}
		// a symbolic link is not a directory here, and reading it reports why.
		if info.Name() != "bootstrap.md" || info.IsDir() {
			return nil
		}
		file, err := c.readFrontmatter(name)
		switch {
		case err != nil:
			checks = append(checks, EntryCheck{Path: name, Err: err})
		case file.metadata.Uses != nil:
			checks = append(checks, c.Check(path.Dir(name)))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return checks, nil
}

// scopeDefects checks the entry point's links, reads its conventions file and
// the name lists, then checks each note's links as it is read.
// at the first fault it stops and returns the defects confirmed so far.
func (c *Constellation) scopeDefects(dir string) ([]Defect, error) {
	entry, err := c.ReadEntry(dir)
	if err != nil {
		return nil, err
	}
	r := newReading(c, entry)
	var defects []Defect
	placeAll := func(links []Link) error {
		for _, link := range links {
			res, err := r.place(link)
			if err != nil {
				return err
			}
			if res.Defect != nil {
				defects = append(defects, *res.Defect)
			}
		}
		return nil
	}

	var links []Link
	for _, link := range entry.Links {
		links = append(links, link.Link)
	}
	if err := placeAll(links); err != nil {
		return defects, err
	}
	// bootstrap reads the conventions file, which need not be a note the
	// module walk reaches.
	if _, err := r.note(entry.Conventions); err != nil {
		return defects, err
	}
	if _, err := c.nameLists(); err != nil {
		return defects, err
	}
	for _, module := range entry.Uses {
		var names []string
		if err := c.walkNotes(module, func(name string) { names = append(names, name) }); err != nil {
			return defects, err
		}
		for _, name := range names {
			if name == entry.Path {
				continue // its links are already checked
			}
			note, err := r.note(name)
			if err != nil {
				return defects, err
			}
			if err := placeAll(linksOutsideCode(name, note.Text, note.structure.code)); err != nil {
				return defects, err
			}
		}
	}
	return defects, nil
}
