package constellation

import "fmt"

// Bootstrap is what an agent needs to start, in reading order. when Defects is
// not empty the bootstrap has stopped, and no guidance is returned.
type Bootstrap struct {
	Name        string
	Conventions Note
	Entry       Note
	LoadNow     []LoadedNote
	LoadWhen    []ListedNote
	Defects     []Defect // every defect under "Load now"
	Warnings    []Defect // every other defect in the entry point
}

// LoadedNote is the note or section a "Load now" link names, with Note.Text
// limited to the section's text when Section is present.
type LoadedNote struct {
	Link    Link
	Note    Note
	Section *Section
}

// ListedNote says where a "Load when" link lands, without the note's text.
type ListedNote struct {
	Link        Link
	Description string
	Path        string // empty when the link is a defect
	Section     *Section
	Defect      *Defect
}

// Bootstrap assembles what the entry point in dir loads and draws a name for
// an agent that is not already named. links inside loaded notes are not followed.
func (c *Constellation) Bootstrap(dir string, named bool) (*Bootstrap, error) {
	entry, err := c.ReadEntry(dir)
	if err != nil {
		return nil, err
	}
	conventions, err := c.readFile(entry.Conventions)
	if err != nil {
		return nil, fmt.Errorf("read conventions %q: %w", entry.Conventions, err)
	}
	result := &Bootstrap{
		Conventions: Note{Path: entry.Conventions, Text: conventions},
		Entry:       Note{Path: entry.Path, Text: entry.Text},
	}

	r := newReading(c, entry)
	for _, link := range entry.Links {
		// only a "Load now" note's text is returned, so no other note is opened
		// unless a heading has to be confirmed.
		resolve := r.place
		if link.List == LoadNow {
			resolve = r.resolve
		}
		res, err := resolve(link.Link)
		if err != nil {
			return nil, err
		}
		if res.Defect != nil {
			if link.List == LoadNow {
				result.Defects = append(result.Defects, *res.Defect)
			} else {
				result.Warnings = append(result.Warnings, *res.Defect)
			}
		}
		switch link.List {
		case LoadNow:
			if res.Note != nil {
				result.LoadNow = append(result.LoadNow, LoadedNote{Link: link.Link, Note: *res.Note, Section: res.Section})
			}
		case LoadWhen:
			listed := ListedNote{Link: link.Link, Description: link.Description, Section: res.Section, Defect: res.Defect}
			if res.Note != nil {
				listed.Path = res.Note.Path
			}
			result.LoadWhen = append(result.LoadWhen, listed)
		}
	}
	if len(result.Defects) > 0 {
		return &Bootstrap{Defects: result.Defects, Warnings: result.Warnings}, nil
	}
	if !named {
		lists, err := c.nameLists()
		if err != nil {
			return nil, err
		}
		result.Name, err = lists.Draw(c.random)
		if err != nil {
			return nil, fmt.Errorf("draw bootstrap name: %w", err)
		}
	}
	return result, nil
}
