package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/michaelquigley/df/dd"
	"github.com/michaelquigley/zodiac/internal/constellation"
)

// the JSON shapes carry the framework's answers unchanged: every path is from
// the root, every text is the author's bytes, and candidates keep their order.

type noteJSON struct {
	Path string `dd:"path"`
	Text string `dd:"text"`
}

type headingJSON struct {
	Text string `dd:"text"`
	Line int    `dd:"line"`
}

type sectionJSON struct {
	From  headingJSON  `dd:"from"`
	Until *headingJSON `dd:"until"` // absent when the section runs to the end of the note
}

type candidateJSON struct {
	Path string `dd:"path"`
	Line int    `dd:"line,+omitempty"` // present for a repeated heading
}

type defectJSON struct {
	In         string          `dd:"in"`
	Link       string          `dd:"link"`
	Defect     string          `dd:"defect"`
	Note       string          `dd:"note,+omitempty"` // the note found when its heading did not resolve
	Candidates []candidateJSON `dd:"candidates,+omitempty"`
}

type loadedJSON struct {
	Link    string       `dd:"link"`
	Path    string       `dd:"path"`
	Section *sectionJSON `dd:"section"`
	Text    string       `dd:"text"`
}

type listedJSON struct {
	Link        string       `dd:"link"`
	Description string       `dd:"description"`
	Path        string       `dd:"path,+omitempty"`
	Section     *sectionJSON `dd:"section"`
	Defect      *defectJSON  `dd:"defect"`
}

// bootstrapJSON leaves out the guidance when the bootstrap stops.
type bootstrapJSON struct {
	Entry       string        `dd:"entry"`
	Completes   bool          `dd:"completes"`
	Conventions *noteJSON     `dd:"conventions"`
	EntryPoint  *noteJSON     `dd:"entry_point"`
	LoadNow     *[]loadedJSON `dd:"load_now"`
	LoadWhen    *[]listedJSON `dd:"load_when"`
	Defects     []defectJSON  `dd:"defects"`
	Warnings    []defectJSON  `dd:"warnings"`
}

type followJSON struct {
	Entry   string       `dd:"entry"`
	Link    string       `dd:"link"`
	Path    string       `dd:"path,+omitempty"`
	Section *sectionJSON `dd:"section"`
	Text    *string      `dd:"text"`
	Defect  *defectJSON  `dd:"defect"`
}

type entryCheckJSON struct {
	Path    string       `dd:"path"`
	Defects []defectJSON `dd:"defects"`
	Error   string       `dd:"error,+omitempty"` // the check of this entry point is incomplete
}

type checkJSON struct {
	Entries []entryCheckJSON `dd:"entries"`
}

func writeJSON(out io.Writer, v any) error {
	raw, err := dd.UnbindJSON(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s\n", raw)
	return err
}

func sectionOutput(s *constellation.Section) *sectionJSON {
	if s == nil {
		return nil
	}
	out := &sectionJSON{From: headingJSON{Text: s.From.Text, Line: s.From.Line}}
	if s.Until != nil {
		out.Until = &headingJSON{Text: s.Until.Text, Line: s.Until.Line}
	}
	return out
}

func defectOutput(d constellation.Defect) defectJSON {
	out := defectJSON{In: d.Link.Source, Link: d.Link.Text, Defect: string(d.Kind), Note: d.Note}
	for _, candidate := range d.Candidates {
		out.Candidates = append(out.Candidates, candidateJSON{Path: candidate.Path, Line: candidate.Line})
	}
	return out
}

func defectsOutput(defects []constellation.Defect) []defectJSON {
	out := []defectJSON{}
	for _, d := range defects {
		out = append(out, defectOutput(d))
	}
	return out
}

func bootstrapOutput(entry string, b *constellation.Bootstrap) bootstrapJSON {
	out := bootstrapJSON{
		Entry:     entry,
		Completes: len(b.Defects) == 0,
		Defects:   defectsOutput(b.Defects),
		Warnings:  defectsOutput(b.Warnings),
	}
	if !out.Completes {
		return out
	}
	out.Conventions = &noteJSON{Path: b.Conventions.Path, Text: b.Conventions.Text}
	out.EntryPoint = &noteJSON{Path: b.Entry.Path, Text: b.Entry.Text}
	loadNow := []loadedJSON{}
	for _, loaded := range b.LoadNow {
		loadNow = append(loadNow, loadedJSON{
			Link: loaded.Link.Text, Path: loaded.Note.Path,
			Section: sectionOutput(loaded.Section), Text: loaded.Note.Text,
		})
	}
	loadWhen := []listedJSON{}
	for _, listed := range b.LoadWhen {
		item := listedJSON{
			Link: listed.Link.Text, Description: listed.Description,
			Path: listed.Path, Section: sectionOutput(listed.Section),
		}
		if listed.Defect != nil {
			defect := defectOutput(*listed.Defect)
			item.Defect = &defect
		}
		loadWhen = append(loadWhen, item)
	}
	out.LoadNow, out.LoadWhen = &loadNow, &loadWhen
	return out
}

func followOutput(entry, link string, res constellation.Resolution) followJSON {
	out := followJSON{Entry: entry, Link: link}
	if res.Defect != nil {
		defect := defectOutput(*res.Defect)
		out.Defect = &defect
		return out
	}
	out.Path = res.Note.Path
	out.Section = sectionOutput(res.Section)
	out.Text = &res.Note.Text
	return out
}

func checkOutput(checks []constellation.EntryCheck) checkJSON {
	out := checkJSON{Entries: []entryCheckJSON{}}
	for _, check := range checks {
		entry := entryCheckJSON{Path: check.Path, Defects: defectsOutput(check.Defects)}
		if check.Err != nil {
			entry.Error = check.Err.Error()
		}
		out.Entries = append(out.Entries, entry)
	}
	return out
}

// for a person

// answerWriter keeps the first write error of one printed answer, so an answer
// that did not reach the caller is reported as a fault and not as a result.
type answerWriter struct {
	out io.Writer
	err error
}

func (w *answerWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.out.Write(p)
	if err != nil {
		w.err = err
	}
	return n, err
}

// printAnswer prints one answer for a person and returns the first write
// error, even when part of the answer was written.
func printAnswer(out io.Writer, print func(io.Writer)) error {
	w := &answerWriter{out: out}
	print(w)
	return w.err
}

func describeSection(s *constellation.Section) string {
	from := fmt.Sprintf("from %q (line %d)", s.From.Text, s.From.Line)
	if s.Until == nil {
		return from + " to the end of the note"
	}
	return from + fmt.Sprintf(" until %q (line %d)", s.Until.Text, s.Until.Line)
}

func describeDefect(d constellation.Defect) string {
	line := fmt.Sprintf("[[%s]] in %s is %s", d.Link.Text, d.Link.Source, d.Kind)
	var candidates []string
	for _, candidate := range d.Candidates {
		name := candidate.Path
		if candidate.Line != 0 {
			name += fmt.Sprintf(":%d", candidate.Line)
		}
		candidates = append(candidates, name)
	}
	switch {
	case d.Note != "" && d.Kind == constellation.Missing:
		return line + ": " + d.Note + " has no such heading"
	case d.Note != "":
		return line + ": the heading is repeated at " + strings.Join(candidates, ", ")
	case len(candidates) > 0:
		return line + ": " + strings.Join(candidates, ", ")
	}
	return line
}

func printText(out io.Writer, text string) {
	fmt.Fprint(out, text)
	if !strings.HasSuffix(text, "\n") {
		fmt.Fprintln(out)
	}
}

func printDefects(out io.Writer, title string, defects []constellation.Defect) {
	if len(defects) == 0 {
		return
	}
	fmt.Fprintf(out, "%s:\n", title)
	for _, d := range defects {
		fmt.Fprintf(out, "- %s\n", describeDefect(d))
	}
}

func printBootstrap(out io.Writer, entry string, b *constellation.Bootstrap) {
	if len(b.Defects) > 0 {
		fmt.Fprintf(out, "bootstrap of %s stopped: a link under \"Load now\" did not resolve\n\n", entry)
		printDefects(out, "defects", b.Defects)
		if len(b.Warnings) > 0 {
			fmt.Fprintln(out)
			printDefects(out, "warnings", b.Warnings)
		}
		return
	}

	fmt.Fprintf(out, "==> conventions: %s\n\n", b.Conventions.Path)
	printText(out, b.Conventions.Text)
	fmt.Fprintf(out, "\n==> entry point: %s\n\n", b.Entry.Path)
	printText(out, b.Entry.Text)
	for _, loaded := range b.LoadNow {
		fmt.Fprintf(out, "\n==> load now [[%s]]: %s", loaded.Link.Text, loaded.Note.Path)
		if loaded.Section != nil {
			fmt.Fprintf(out, ", %s", describeSection(loaded.Section))
		}
		fmt.Fprint(out, "\n\n")
		printText(out, loaded.Note.Text)
	}
	if len(b.LoadWhen) > 0 {
		fmt.Fprint(out, "\n==> load when\n\n")
		for _, listed := range b.LoadWhen {
			// the description is authored text and is printed as written.
			fmt.Fprintf(out, "- [[%s]]", listed.Link.Text)
			printText(out, listed.Description)
			switch {
			case listed.Defect != nil:
				fmt.Fprintf(out, "  %s\n", describeDefect(*listed.Defect))
			case listed.Section != nil:
				fmt.Fprintf(out, "  lands on %s, %s\n", listed.Path, describeSection(listed.Section))
			default:
				fmt.Fprintf(out, "  lands on %s\n", listed.Path)
			}
		}
	}
	if len(b.Warnings) > 0 {
		fmt.Fprintln(out)
		printDefects(out, "warnings", b.Warnings)
	}
}

func printFollow(out io.Writer, res constellation.Resolution) {
	if res.Defect != nil {
		fmt.Fprintln(out, describeDefect(*res.Defect))
		return
	}
	fmt.Fprintf(out, "==> %s", res.Note.Path)
	if res.Section != nil {
		fmt.Fprintf(out, ", %s", describeSection(res.Section))
	}
	fmt.Fprint(out, "\n\n")
	printText(out, res.Note.Text)
}

func printCheck(out io.Writer, checks []constellation.EntryCheck) {
	for i, check := range checks {
		if i > 0 {
			fmt.Fprintln(out)
		}
		count := "1 defect"
		if len(check.Defects) != 1 {
			count = fmt.Sprintf("%d defects", len(check.Defects))
		}
		switch {
		case check.Err != nil:
			fmt.Fprintf(out, "%s: incomplete, %s found before an error\n", check.Path, count)
		case len(check.Defects) == 0:
			fmt.Fprintf(out, "%s: clean\n", check.Path)
		default:
			fmt.Fprintf(out, "%s: %s\n", check.Path, count)
		}
		for _, d := range check.Defects {
			fmt.Fprintf(out, "- %s\n", describeDefect(d))
		}
		if check.Err != nil {
			fmt.Fprintf(out, "- error: %v\n", check.Err)
		}
	}
}
