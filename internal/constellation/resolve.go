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
	return newReading(c, entry).resolve(link)
}

// Follow resolves a link as written in the file from, or in the entry point
// itself when from is empty.
func (c *Constellation) Follow(entryDir, text, from string) (Resolution, error) {
	entry, err := c.readEntry(entryDir)
	if err != nil {
		return Resolution{}, err
	}
	if from == "" {
		from = entry.Path
	}
	return newReading(c, entry).resolve(Link{Source: from, Text: text})
}

// reading holds the notes one call has read for an entry point, so each is
// read and parsed once. it is dropped when the call returns.
type reading struct {
	*Constellation
	entry *EntryPoint
	notes map[string]*parsedNote
}

type parsedNote struct {
	Note
	structure markdownStructure
}

func newReading(c *Constellation, entry *EntryPoint) *reading {
	return &reading{Constellation: c, entry: entry, notes: map[string]*parsedNote{}}
}

func (r *reading) note(name string) (*parsedNote, error) {
	if note, ok := r.notes[name]; ok {
		return note, nil
	}
	text, err := r.readFile(name)
	if err != nil {
		return nil, fmt.Errorf("read note %q: %w", name, err)
	}
	note := &parsedNote{Note: Note{Path: name, Text: text}, structure: parseMarkdown(text)}
	r.notes[name] = note
	return note, nil
}

func (r *reading) resolve(link Link) (Resolution, error) {
	return r.lookUp(link, true)
}

// place resolves a link without opening the note it lands on, unless the link
// names a heading that has to be confirmed. a whole note comes back with only
// its path.
func (r *reading) place(link Link) (Resolution, error) {
	return r.lookUp(link, false)
}

func (r *reading) lookUp(link Link, withText bool) (Resolution, error) {
	entry := r.entry
	own := containingModule(entry.Uses, link.Source)
	if !validPath(link.Source) || (own == "" && !within(path.Dir(entry.Path), link.Source)) || r.isNameList(link.Source) {
		return Resolution{}, fmt.Errorf("source %q is outside the scope of %q", link.Source, entry.Path)
	}
	if err := r.requireFile(link.Source); err != nil {
		return Resolution{}, fmt.Errorf("read link source %q: %w", link.Source, err)
	}
	if link.Source == entry.Path {
		own = ""
	}

	ending, heading, hasHeading := strings.Cut(link.Text, "#")
	matches, err := r.matchingNotes(entry.Uses, own, ending)
	if err != nil {
		return Resolution{}, err
	}
	switch len(matches) {
	case 0:
		return Resolution{Defect: &Defect{Link: link, Kind: Missing}}, nil
	case 1:
		if !hasHeading && !withText {
			return Resolution{Note: &Note{Path: matches[0]}}, nil
		}
		parsed, err := r.note(matches[0])
		if err != nil {
			return Resolution{}, err
		}
		note := parsed.Note
		if hasHeading {
			return resolveSection(note, parsed.structure.headings, link, heading), nil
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

func resolveSection(note Note, headings []headingPosition, link Link, title string) Resolution {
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
