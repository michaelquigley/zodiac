package constellation

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

type Note struct {
	Path string
	Text string
}

// Heading identifies a heading by its authored line and 1-based line number.
type Heading struct {
	Text string
	Line int
}

// Section starts at From and ends just before Until, or at EOF if Until is nil.
type Section struct {
	From  Heading
	Until *Heading
}

type Candidate struct {
	Path string
	Line int // zero for a note candidate
}

type DefectKind string

const (
	Missing   DefectKind = "missing"
	Ambiguous DefectKind = "ambiguous"
)

type Defect struct {
	Link       Link
	Kind       DefectKind
	Note       string // populated when the note was found but the heading did not resolve
	Candidates []Candidate
}

// Resolution carries a note or a link defect, with Note.Text limited to the
// section's text when Section is present.
type Resolution struct {
	Note    *Note
	Section *Section
	Defect  *Defect
}

// Resolve looks up a link in the named entry point's fresh scope.
func (c *Constellation) Resolve(entryDir string, link Link) (Resolution, error) {
	entry, err := c.readEntry(entryDir)
	if err != nil {
		return Resolution{}, err
	}
	return c.resolve(entry, link)
}

func (c *Constellation) resolve(entry *EntryPoint, link Link) (Resolution, error) {
	own := containingModule(entry.Uses, link.Source)
	if !validPath(link.Source) || (own == "" && !within(path.Dir(entry.Path), link.Source)) {
		return Resolution{}, fmt.Errorf("source %q is outside the scope of %q", link.Source, entry.Path)
	}
	if err := c.requireFile(link.Source); err != nil {
		return Resolution{}, fmt.Errorf("read link source %q: %w", link.Source, err)
	}
	if link.Source == entry.Path {
		own = ""
	}

	ending, heading, hasHeading := strings.Cut(link.Text, "#")
	matches, err := c.matchingNotes(entry.Uses, own, ending)
	if err != nil {
		return Resolution{}, err
	}
	switch len(matches) {
	case 0:
		return Resolution{Defect: &Defect{Link: link, Kind: Missing}}, nil
	case 1:
		text, err := c.readFile(matches[0])
		if err != nil {
			return Resolution{}, fmt.Errorf("read note %q: %w", matches[0], err)
		}
		note := Note{Path: matches[0], Text: text}
		if hasHeading {
			return resolveSection(note, link, heading), nil
		}
		return Resolution{Note: &note}, nil
	default:
		candidates := make([]Candidate, 0, len(matches))
		for _, name := range matches {
			candidates = append(candidates, Candidate{Path: name})
		}
		return Resolution{Defect: &Defect{Link: link, Kind: Ambiguous, Candidates: candidates}}, nil
	}
}

func (c *Constellation) matchingNotes(uses []string, own, ending string) ([]string, error) {
	if !validPath(ending) {
		return nil, nil
	}
	endingParts := strings.Split(ending, "/")
	var matches []string
	addMatches := func(dir string) error {
		err := c.walkNotes(dir, func(name string) {
			parts := strings.Split(strings.TrimSuffix(name, ".md"), "/")
			if len(endingParts) <= len(parts) && slices.Equal(endingParts, parts[len(parts)-len(endingParts):]) {
				matches = append(matches, name)
			}
		})
		if err != nil {
			return fmt.Errorf("walk module %q: %w", dir, err)
		}
		return nil
	}

	if own != "" {
		if err := addMatches(own); err != nil {
			return nil, err
		}
	}
	if len(matches) == 0 {
		for _, dir := range uses {
			if dir != own {
				if err := addMatches(dir); err != nil {
					return nil, err
				}
			}
		}
	}
	slices.Sort(matches)
	return matches, nil
}

func resolveSection(note Note, link Link, title string) Resolution {
	headings := parseMarkdown(note.Text).headings
	var candidates []Candidate
	var start int
	for i, heading := range headings {
		if heading.text(note.Text) == title {
			start = i
			candidates = append(candidates, Candidate{Path: note.Path, Line: heading.line.Line})
		}
	}
	switch len(candidates) {
	case 0:
		return Resolution{Defect: &Defect{Link: link, Kind: Missing, Note: note.Path}}
	case 1:
		first := headings[start]
		section := Section{From: first.line}
		end := len(note.Text)
		for _, heading := range headings[start+1:] {
			if heading.level <= first.level {
				section.Until = &heading.line
				end = heading.start
				break
			}
		}
		note.Text = note.Text[first.start:end]
		return Resolution{Note: &note, Section: &section}
	default:
		return Resolution{Defect: &Defect{Link: link, Kind: Ambiguous, Note: note.Path, Candidates: candidates}}
	}
}
