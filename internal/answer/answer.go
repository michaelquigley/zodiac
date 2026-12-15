// package answer gives the framework's answers the one JSON shape that the
// command line and the server both return.
package answer

import (
	"github.com/michaelquigley/df/dd"
	"github.com/michaelquigley/zodiac/internal/constellation"
)

// the shapes carry the framework's answers unchanged: every path is from the
// root, every text is the author's bytes, and candidates keep their order.

type Note struct {
	Path string `dd:"path"`
	Text string `dd:"text"`
}

type Heading struct {
	Text string `dd:"text"`
	Line int    `dd:"line"`
}

type Section struct {
	From  Heading  `dd:"from"`
	Until *Heading `dd:"until"` // absent when the section runs to the end of the note
}

type Candidate struct {
	Path string `dd:"path"`
	Line int    `dd:"line,+omitempty"` // present for a repeated heading
}

type Defect struct {
	In         string      `dd:"in"`
	Link       string      `dd:"link"`
	Defect     string      `dd:"defect"`
	Note       string      `dd:"note,+omitempty"` // the note found when its heading did not resolve
	Candidates []Candidate `dd:"candidates,+omitempty"`
}

type Loaded struct {
	Link    string   `dd:"link"`
	Path    string   `dd:"path"`
	Section *Section `dd:"section"`
	Text    string   `dd:"text"`
}

type Listed struct {
	Link        string   `dd:"link"`
	Description string   `dd:"description"`
	Path        string   `dd:"path,+omitempty"`
	Section     *Section `dd:"section"`
	Defect      *Defect  `dd:"defect"`
}

// Bootstrap leaves out the guidance when the bootstrap stops.
type Bootstrap struct {
	Entry       string    `dd:"entry"`
	Completes   bool      `dd:"completes"`
	Name        string    `dd:"name,+omitempty"`
	Conventions *Note     `dd:"conventions"`
	EntryPoint  *Note     `dd:"entry_point"`
	LoadNow     *[]Loaded `dd:"load_now"`
	LoadWhen    *[]Listed `dd:"load_when"`
	Defects     []Defect  `dd:"defects"`
	Warnings    []Defect  `dd:"warnings"`
}

type Follow struct {
	Entry   string   `dd:"entry"`
	Link    string   `dd:"link"`
	Path    string   `dd:"path,+omitempty"`
	Section *Section `dd:"section"`
	Text    *string  `dd:"text"`
	Defect  *Defect  `dd:"defect"`
}

type EntryCheck struct {
	Path    string   `dd:"path"`
	Defects []Defect `dd:"defects"`
	Error   string   `dd:"error,+omitempty"` // the check of this entry point is incomplete
}

type Check struct {
	Entries []EntryCheck `dd:"entries"`
}

// JSON encodes an answer. it carries no trailing newline.
func JSON(v any) ([]byte, error) {
	return dd.UnbindJSON(v)
}

func sectionOf(s *constellation.Section) *Section {
	if s == nil {
		return nil
	}
	out := &Section{From: Heading{Text: s.From.Text, Line: s.From.Line}}
	if s.Until != nil {
		out.Until = &Heading{Text: s.Until.Text, Line: s.Until.Line}
	}
	return out
}

func defectOf(d constellation.Defect) Defect {
	out := Defect{In: d.Link.Source, Link: d.Link.Text, Defect: string(d.Kind), Note: d.Note}
	for _, candidate := range d.Candidates {
		out.Candidates = append(out.Candidates, Candidate{Path: candidate.Path, Line: candidate.Line})
	}
	return out
}

func defectsOf(defects []constellation.Defect) []Defect {
	out := []Defect{}
	for _, d := range defects {
		out = append(out, defectOf(d))
	}
	return out
}

// FromBootstrap is the answer to a bootstrap of entry.
func FromBootstrap(entry string, b *constellation.Bootstrap) Bootstrap {
	out := Bootstrap{
		Entry:     entry,
		Completes: len(b.Defects) == 0,
		Defects:   defectsOf(b.Defects),
		Warnings:  defectsOf(b.Warnings),
	}
	if !out.Completes {
		return out
	}
	out.Name = b.Name
	out.Conventions = &Note{Path: b.Conventions.Path, Text: b.Conventions.Text}
	out.EntryPoint = &Note{Path: b.Entry.Path, Text: b.Entry.Text}
	loadNow := []Loaded{}
	for _, loaded := range b.LoadNow {
		loadNow = append(loadNow, Loaded{
			Link: loaded.Link.Text, Path: loaded.Note.Path,
			Section: sectionOf(loaded.Section), Text: loaded.Note.Text,
		})
	}
	loadWhen := []Listed{}
	for _, listed := range b.LoadWhen {
		item := Listed{
			Link: listed.Link.Text, Description: listed.Description,
			Path: listed.Path, Section: sectionOf(listed.Section),
		}
		if listed.Defect != nil {
			defect := defectOf(*listed.Defect)
			item.Defect = &defect
		}
		loadWhen = append(loadWhen, item)
	}
	out.LoadNow, out.LoadWhen = &loadNow, &loadWhen
	return out
}

// FromFollow is the answer to following link in entry's scope.
func FromFollow(entry, link string, res constellation.Resolution) Follow {
	out := Follow{Entry: entry, Link: link}
	if res.Defect != nil {
		defect := defectOf(*res.Defect)
		out.Defect = &defect
		return out
	}
	out.Path = res.Note.Path
	out.Section = sectionOf(res.Section)
	out.Text = &res.Note.Text
	return out
}

// FromCheck is the answer to a check, one group per entry point. a check that
// could not be completed carries its error as data under its entry point.
func FromCheck(checks []constellation.EntryCheck) Check {
	out := Check{Entries: []EntryCheck{}}
	for _, check := range checks {
		entry := EntryCheck{Path: check.Path, Defects: defectsOf(check.Defects)}
		if check.Err != nil {
			entry.Error = check.Err.Error()
		}
		out.Entries = append(out.Entries, entry)
	}
	return out
}
