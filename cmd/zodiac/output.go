package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/michaelquigley/zodiac/internal/answer"
	"github.com/michaelquigley/zodiac/internal/constellation"
)

// writeJSON prints an answer as JSON on one line.
func writeJSON(out io.Writer, v any) error {
	raw, err := answer.JSON(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s\n", raw)
	return err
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

	if b.Name != "" {
		fmt.Fprintf(out, "name: %s\n\n", b.Name)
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
