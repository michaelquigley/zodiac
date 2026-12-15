package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/michaelquigley/df/dd"
	"github.com/michaelquigley/zodiac/internal/config"
)

const expectedDir = "../../tests/expected"

type readingCase struct {
	Entry     string
	Bootstrap string
	Links     []expectedLink
}

type expectedLink struct {
	In         string
	List       string
	Link       string
	Lands      string
	Defect     string
	Note       string
	Candidates []string
	Section    *struct{ From, Until string }
}

// assemble builds the tree as tests/README.md describes, in a temporary
// directory, and points HOME away from the user's own configuration.
func assemble(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv(config.EnvRoot, "")
	root := t.TempDir()
	for source, dest := range map[string]string{
		"../../tests/constellation": root,
		"../../reference/modules":   filepath.Join(root, "modules"),
		"../../reference/agents":    filepath.Join(root, "agents"),
	} {
		if err := os.CopyFS(dest, os.DirFS(source)); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func writeFixture(t *testing.T, root, name, text string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readCases(t *testing.T) []readingCase {
	t.Helper()
	files, err := fs.Glob(os.DirFS(expectedDir), "*.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 15 {
		t.Fatalf("found %d reading cases, want 15", len(files))
	}
	var cases []readingCase
	for _, name := range files {
		raw, err := os.ReadFile(filepath.Join(expectedDir, name))
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.SplitN(string(raw), "---\n", 3)
		if len(parts) != 3 || parts[0] != "" {
			t.Fatalf("%s: no frontmatter", name)
		}
		var expected readingCase
		if err := dd.BindYAML(&expected, []byte(parts[1])); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		cases = append(cases, expected)
	}
	return cases
}

func zodiac(t *testing.T, args ...string) (stdout, stderr string, status int) {
	t.Helper()
	var out, errOut bytes.Buffer
	status = run(context.Background(), args, strings.NewReader(""), &out, &errOut, nil)
	return out.String(), errOut.String(), status
}

func decode[T any](t *testing.T, raw string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
	return v
}

// the JSON as a consumer reads it, decoded independently of the output types.

type defectView struct {
	In         string
	Link       string
	Defect     string
	Note       string
	Candidates []struct {
		Path string
		Line int
	}
}

type headingView struct {
	Text string
	Line int
}

type sectionView struct {
	From  headingView
	Until *headingView
}

type bootstrapView struct {
	Name        string
	Entry       string
	Completes   bool
	Conventions *struct{ Path, Text string }
	EntryPoint  *struct{ Path, Text string } `json:"entry_point"`
	LoadNow     *[]struct {
		Link, Path, Text string
		Section          *sectionView
	} `json:"load_now"`
	LoadWhen *[]struct {
		Link, Description, Path string
		Section                 *sectionView
		Defect                  *defectView
	} `json:"load_when"`
	Defects  []defectView
	Warnings []defectView
}

type followView struct {
	Entry, Link, Path string
	Text              *string
	Section           *sectionView
	Defect            *defectView
}

type checkView struct {
	Entries []struct {
		Path    string
		Defects []defectView
		Error   string
	}
}

// asRow puts a defect in the shape of an expected file's row.
func (d defectView) asRow() expectedLink {
	row := expectedLink{In: d.In, Link: d.Link, Defect: d.Defect, Note: d.Note}
	for _, candidate := range d.Candidates {
		name := candidate.Path
		if candidate.Line != 0 {
			name += fmt.Sprintf(":%d", candidate.Line)
		}
		row.Candidates = append(row.Candidates, name)
	}
	return row
}

func sameDefect(got defectView, want expectedLink) bool {
	row := got.asRow()
	return row.In == want.In && row.Link == want.Link && row.Defect == want.Defect &&
		row.Note == want.Note && slices.Equal(row.Candidates, want.Candidates)
}

func TestBootstrapCases(t *testing.T) {
	root := assemble(t)
	for _, expected := range readCases(t) {
		t.Run(expected.Entry, func(t *testing.T) {
			stdout, stderr, status := zodiac(t, "bootstrap", "--root", root, "--json", expected.Entry)
			wantStatus := map[string]int{"completes": exitClean, "stops": exitDefect}[expected.Bootstrap]
			if status != wantStatus || stderr != "" {
				t.Fatalf("status = %d, stderr = %q, want %d", status, stderr, wantStatus)
			}
			got := decode[bootstrapView](t, stdout)
			if got.Entry != expected.Entry || got.Completes != (expected.Bootstrap == "completes") {
				t.Fatalf("entry = %q, completes = %v, want %+v", got.Entry, got.Completes, expected)
			}

			var loadNow, loadWhen, defects, warnings []expectedLink
			for _, row := range expected.Links {
				if row.In != expected.Entry+"/bootstrap.md" {
					continue
				}
				switch {
				case row.List == "load-now" && row.Defect != "":
					defects = append(defects, row)
				case row.Defect != "":
					warnings = append(warnings, row)
				}
				switch row.List {
				case "load-now":
					loadNow = append(loadNow, row)
				case "load-when":
					loadWhen = append(loadWhen, row)
				}
			}
			assertDefects(t, "defects", got.Defects, defects)
			assertDefects(t, "warnings", got.Warnings, warnings)

			if !got.Completes {
				if _, exists := decode[map[string]json.RawMessage](t, stdout)["name"]; exists {
					t.Fatalf("a stopped bootstrap returned a name: %s", stdout)
				}
				if got.Conventions != nil || got.EntryPoint != nil || got.LoadNow != nil || got.LoadWhen != nil {
					t.Fatalf("a stopped bootstrap returned guidance: %s", stdout)
				}
				return
			}
			assertName(t, got.Name)
			if got.Conventions == nil || got.Conventions.Path != "modules/zodiac/v1/zodiac.md" || got.Conventions.Text == "" {
				t.Errorf("conventions = %+v", got.Conventions)
			}
			if got.EntryPoint == nil || got.EntryPoint.Path != expected.Entry+"/bootstrap.md" {
				t.Errorf("entry point = %+v", got.EntryPoint)
			}
			if got.LoadNow == nil || len(*got.LoadNow) != len(loadNow) {
				t.Fatalf("load now = %+v, want %+v", got.LoadNow, loadNow)
			}
			for i, loaded := range *got.LoadNow {
				want := loadNow[i]
				if loaded.Link != want.Link || loaded.Path != want.Lands || !sameSection(loaded.Section, want) || loaded.Text == "" {
					t.Errorf("load now %d = %+v, want %+v", i, loaded, want)
				}
			}
			if got.LoadWhen == nil || len(*got.LoadWhen) != len(loadWhen) {
				t.Fatalf("load when = %+v, want %+v", got.LoadWhen, loadWhen)
			}
			for i, listed := range *got.LoadWhen {
				want := loadWhen[i]
				ok := listed.Link == want.Link && listed.Path == want.Lands && sameSection(listed.Section, want)
				if want.Defect != "" {
					ok = ok && listed.Defect != nil && sameDefect(*listed.Defect, want)
				} else {
					ok = ok && listed.Defect == nil
				}
				if !ok {
					t.Errorf("load when %d = %+v, want %+v", i, listed, want)
				}
			}

			// a person gets the same outcome and the same status.
			human, _, humanStatus := zodiac(t, "bootstrap", "--root", root, expected.Entry)
			if humanStatus != status {
				t.Errorf("status without --json = %d, want %d", humanStatus, status)
			}
			for _, row := range append(defects, warnings...) {
				if !strings.Contains(human, "[["+row.Link+"]] in "+row.In+" is "+row.Defect) {
					t.Errorf("printed bootstrap does not name defect %+v:\n%s", row, human)
				}
			}
		})
	}
}

func assertDefects(t *testing.T, what string, got []defectView, want []expectedLink) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %+v, want %+v", what, got, want)
	}
	for i := range got {
		if !sameDefect(got[i], want[i]) {
			t.Errorf("%s %d = %+v, want %+v", what, i, got[i], want[i])
		}
	}
}

func sameSection(got *sectionView, want expectedLink) bool {
	if want.Section == nil || want.Defect != "" {
		return got == nil
	}
	if got == nil || got.From.Text != want.Section.From {
		return false
	}
	if want.Section.Until == "" {
		return got.Until == nil
	}
	return got.Until != nil && got.Until.Text == want.Section.Until
}

func TestChandlerCasesAreDistinguishableAtTheShell(t *testing.T) {
	root := assemble(t)

	stopped, _, status := zodiac(t, "bootstrap", "--root", root, "agents/chandler/v1")
	if status != exitDefect || !strings.HasPrefix(stopped, "bootstrap of agents/chandler/v1 stopped") ||
		!strings.Contains(stopped, "[[wick-chart]] in agents/chandler/v1/bootstrap.md is missing") ||
		strings.Contains(stopped, "# Trimming") {
		t.Errorf("chandler v1: status %d, output:\n%s", status, stopped)
	}

	warned, _, status := zodiac(t, "bootstrap", "--root", root, "agents/chandler/v2")
	if status != exitClean || strings.HasPrefix(warned, "bootstrap of") ||
		!strings.Contains(warned, "warnings:\n- [[wick-chart]] in agents/chandler/v2/bootstrap.md is missing") ||
		!strings.Contains(warned, "# Trimming") {
		t.Errorf("chandler v2: status %d, output:\n%s", status, warned)
	}
}

// the printed "Load when" list keeps each description's authored bytes,
// trailing whitespace included. the entry point is printed in full above the
// list, so the assertion is made on the list alone.
func TestBootstrapPrintsLoadWhenDescriptionsAsWritten(t *testing.T) {
	root := assemble(t)
	writeFixture(t, root, "agents/test/v1/bootstrap.md", "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1, modules/lantern/v1]\n---\n# Test\n\n"+
		"## Load now\n\n- [[trimming]]: how the lamps are kept\n\n"+
		"## Load when\n\n- [[setup]]: when a lamp is set up  \t\n- [[setup#Dousing]]: when the lamps are put out \n")

	stdout, stderr, status := zodiac(t, "bootstrap", "--root", root, "agents/test/v1")
	if status != exitClean || stderr != "" {
		t.Fatalf("status = %d, stderr = %q", status, stderr)
	}
	_, list, found := strings.Cut(stdout, "\n==> load when\n\n")
	list, _, _ = strings.Cut(list, "\nwarnings:\n")
	want := "- [[setup]]: when a lamp is set up  \t\n" +
		"  lands on modules/lantern/v1/setup.md\n" +
		"- [[setup#Dousing]]: when the lamps are put out \n" +
		"  [[setup#Dousing]] in agents/test/v1/bootstrap.md is missing: modules/lantern/v1/setup.md has no such heading\n"
	if !found || list != want {
		t.Fatalf("load when list = %q, want %q", list, want)
	}
}

// every link every case lists, followed from the file it is written in,
// gives the expected answer; a link in an entry point is also followed with
// --from left out.
func TestFollowCases(t *testing.T) {
	root := assemble(t)
	for _, expected := range readCases(t) {
		for _, row := range expected.Links {
			calls := [][]string{{"--from", row.In}}
			if row.In == expected.Entry+"/bootstrap.md" {
				calls = append(calls, nil)
			}
			for _, from := range calls {
				args := append([]string{"follow", "--root", root, "--json", expected.Entry, row.Link}, from...)
				stdout, stderr, status := zodiac(t, args...)
				got := decode[followView](t, stdout)
				if got.Entry != expected.Entry || got.Link != row.Link || stderr != "" {
					t.Errorf("%q: entry = %q, link = %q, stderr = %q", args, got.Entry, got.Link, stderr)
				}
				if row.Defect != "" {
					if status != exitDefect || got.Defect == nil || !sameDefect(*got.Defect, row) || got.Path != "" || got.Text != nil {
						t.Errorf("%q: status %d, got %s, want %+v", args, status, stdout, row)
					}
					continue
				}
				if status != exitClean || got.Defect != nil || got.Path != row.Lands || got.Text == nil || !sameSection(got.Section, row) {
					t.Errorf("%q: status %d, got %s, want %+v", args, status, stdout, row)
				}
			}
		}
	}
}

func TestFollowSource(t *testing.T) {
	root := assemble(t)
	t.Setenv(config.EnvRoot, root)
	// written in the deckhand entry point, [[setup]] starts across every
	// module and is ambiguous; written in a note, it is tried in that note's
	// own module first.
	ambiguous := "[[setup]] in agents/deckhand/v1/bootstrap.md is ambiguous: modules/ferry/v1/setup.md, modules/lantern/v1/setup.md\n"
	for _, tc := range []struct {
		from   []string
		status int
		want   string
	}{
		{nil, exitDefect, ambiguous},
		{[]string{"--from", "agents/deckhand/v1/bootstrap.md"}, exitDefect, ambiguous},
		{[]string{"--from", "modules/lantern/v1/trimming.md"}, exitClean, "==> modules/lantern/v1/setup.md\n"},
		{[]string{"--from", "modules/ferry/v1/crossing.md"}, exitClean, "==> modules/ferry/v1/setup.md\n"},
	} {
		args := append([]string{"follow", "agents/deckhand/v1", "setup"}, tc.from...)
		stdout, stderr, status := zodiac(t, args...)
		if status != tc.status || !strings.HasPrefix(stdout, tc.want) || stderr != "" {
			t.Errorf("%q: status %d, stdout %q, stderr %q, want %d and prefix %q", args, status, stdout, stderr, tc.status, tc.want)
		}
	}

	stdout, stderr, status := zodiac(t, "follow", "agents/pilot/v1", "tides-today", "--from", "modules/tide/v1/tide-table.md")
	if status != exitFailure || stdout != "" || !strings.Contains(stderr, "outside the scope") {
		t.Errorf("out-of-scope source: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

func TestCheckSweep(t *testing.T) {
	root := assemble(t)
	stdout, stderr, status := zodiac(t, "check", "--root", root, "--json")
	if status != exitDefect || stderr != "" {
		t.Fatalf("status = %d, stderr = %q, want %d", status, stderr, exitDefect)
	}
	got := decode[checkView](t, stdout)
	groups := map[string]int{}
	for i, entry := range got.Entries {
		groups[entry.Path] = i
		if entry.Error != "" {
			t.Errorf("%s: %s", entry.Path, entry.Error)
		}
	}
	for _, name := range []string{"design/v1", "design/v2", "implementation/v1", "implementation/v1.local", "planning/v1", "steward/v1"} {
		i, ok := groups["agents/"+name+"/bootstrap.md"]
		if !ok || len(got.Entries[i].Defects) != 0 {
			t.Errorf("stock entry point %s: present %v, want no defects", name, ok)
		}
	}
	cases := readCases(t)
	if len(got.Entries) != len(cases)+6 {
		t.Errorf("sweep has %d entry points, want %d", len(got.Entries), len(cases)+6)
	}
	for _, expected := range cases {
		i, ok := groups[expected.Entry+"/bootstrap.md"]
		if !ok {
			t.Errorf("%s missing from the sweep", expected.Entry)
			continue
		}
		for _, row := range expected.Links {
			found := slices.ContainsFunc(got.Entries[i].Defects, func(d defectView) bool { return sameDefect(d, row) })
			if found != (row.Defect != "") {
				t.Errorf("%s: %+v reported = %v", expected.Entry, row, found)
			}
		}
	}

	human, _, humanStatus := zodiac(t, "check", "--root", root)
	if humanStatus != exitDefect || !strings.Contains(human, "agents/design/v1/bootstrap.md: clean\n") ||
		!strings.Contains(human, "agents/chandler/v1/bootstrap.md: 3 defects\n- [[wick-chart]] in agents/chandler/v1/bootstrap.md is missing\n") {
		t.Errorf("printed sweep: status %d\n%s", humanStatus, human)
	}

	stdout, _, status = zodiac(t, "check", "--root", root, "agents/design/v1", "agents/planning/v1")
	if status != exitClean || stdout != "agents/design/v1/bootstrap.md: clean\n\nagents/planning/v1/bootstrap.md: clean\n" {
		t.Errorf("named clean entry points: status %d\n%s", status, stdout)
	}
}

// a check with confirmed defects and a read error exits 2, and both are shown
// under the entry point they belong to, named or swept.
func TestCheckMixedResult(t *testing.T) {
	root := assemble(t)
	const source = "agents/test/v1/bootstrap.md"
	const unreadable = "modules/lantern/v1/trimming.md"
	writeFixture(t, root, source, "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1, modules/lantern/v1]\n---\n# Test\n\n[[missing]]\n")
	if err := os.Chmod(filepath.Join(root, unreadable), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(filepath.Join(root, unreadable)); err == nil {
		t.Skip("file permissions do not stop this user reading the note")
	}

	for _, args := range [][]string{
		{"check", "--root", root, "agents/chandler/v1", "agents/test/v1", "agents/tide-clerk/v1"},
		{"check", "--root", root},
	} {
		t.Run(strings.Join(args[3:], " "), func(t *testing.T) {
			// the read errors are part of the answer, so nothing is repeated
			// on stderr.
			stdout, stderr, status := zodiac(t, append(args, "--json")...)
			if status != exitFailure || stderr != "" {
				t.Errorf("status = %d, stderr = %q, want %d and nothing", status, stderr, exitFailure)
			}
			got := decode[checkView](t, stdout)
			var mixed, chandler, tideClerk int = -1, -1, -1
			for i, entry := range got.Entries {
				switch entry.Path {
				case source:
					mixed = i
				case "agents/chandler/v1/bootstrap.md":
					chandler = i
				case "agents/tide-clerk/v1/bootstrap.md":
					tideClerk = i
				}
			}
			if mixed < 0 || chandler < 0 || tideClerk < 0 {
				t.Fatalf("entry points missing from %s", stdout)
			}
			// chandler uses the lantern too, so its check is also cut short,
			// after the defect in its own entry point.
			for i, want := range map[int]expectedLink{
				mixed:    {In: source, Link: "missing", Defect: "missing"},
				chandler: {In: "agents/chandler/v1/bootstrap.md", Link: "wick-chart", Defect: "missing"},
			} {
				entry := got.Entries[i]
				if len(entry.Defects) == 0 || !sameDefect(entry.Defects[0], want) || !strings.Contains(entry.Error, unreadable) {
					t.Errorf("%s = %+v, want %+v first and the read error", entry.Path, entry, want)
				}
			}
			if entry := got.Entries[tideClerk]; entry.Error != "" || len(entry.Defects) != 0 {
				t.Errorf("tide clerk = %+v", entry)
			}

			human, humanErr, humanStatus := zodiac(t, args...)
			if humanStatus != exitFailure || humanErr != "" {
				t.Errorf("printed status = %d, stderr = %q, want %d and nothing", humanStatus, humanErr, exitFailure)
			}
			groups := map[string]string{}
			for _, group := range strings.Split(strings.TrimSuffix(human, "\n"), "\n\n") {
				name, _, _ := strings.Cut(group, ":")
				groups[name] = group
			}
			for name, want := range map[string]string{
				source:                            "- [[missing]] in " + source + " is missing\n",
				"agents/chandler/v1/bootstrap.md": "- [[wick-chart]] in agents/chandler/v1/bootstrap.md is missing\n",
			} {
				group := groups[name]
				if !strings.Contains(group, ": incomplete, ") || !strings.Contains(group, want) || !strings.Contains(group, "- error: read note \""+unreadable+"\"") {
					t.Errorf("printed group for %s:\n%s", name, group)
				}
			}
			if groups["agents/tide-clerk/v1/bootstrap.md"] != "agents/tide-clerk/v1/bootstrap.md: clean" {
				t.Errorf("printed check:\n%s", human)
			}
		})
	}
}

// failingWriter accepts the first few bytes and then fails, so part of an
// answer is written before the fault.
type failingWriter struct{ room int }

var errWrite = errors.New("no space left on device")

func (w *failingWriter) Write(p []byte) (int, error) {
	if len(p) <= w.room {
		w.room -= len(p)
		return len(p), nil
	}
	n := w.room
	w.room = 0
	return n, errWrite
}

// an answer for a person that could not be written is a fault, whatever the
// answer would have exited with.
func TestHumanOutputWriteFailureIsAFault(t *testing.T) {
	root := assemble(t)
	for _, tc := range []struct {
		name   string
		args   []string
		answer int // the status had the answer been written
	}{
		{"bootstrap completes", []string{"bootstrap", "agents/chandler/v2"}, exitClean},
		{"bootstrap stops", []string{"bootstrap", "agents/chandler/v1"}, exitDefect},
		{"follow lands", []string{"follow", "agents/deckhand/v1", "trimming"}, exitClean},
		{"follow defect", []string{"follow", "agents/deckhand/v1", "setup"}, exitDefect},
		{"check clean", []string{"check", "agents/design/v1"}, exitClean},
		{"check defects", []string{"check", "agents/chandler/v1"}, exitDefect},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"--root", root}, tc.args...)
			if _, _, status := zodiac(t, args...); status != tc.answer {
				t.Fatalf("written answer exits %d, want %d", status, tc.answer)
			}
			var errOut bytes.Buffer
			status := run(context.Background(), args, strings.NewReader(""), &failingWriter{room: 8}, &errOut, nil)
			if status != exitFailure || errOut.String() != "zodiac: "+errWrite.Error()+"\n" {
				t.Errorf("status = %d, stderr = %q, want %d and the write error", status, errOut.String(), exitFailure)
			}
		})
	}
}

func TestRootPrecedence(t *testing.T) {
	root := assemble(t)
	elsewhere := filepath.Join(t.TempDir(), "no-constellation")
	home := os.Getenv("HOME")
	writeConfig := func(root string) {
		writeFixture(t, home, ".config/zodiac/config.yaml", "root: "+root+"\n")
	}
	clean := func(t *testing.T, args ...string) {
		t.Helper()
		stdout, stderr, status := zodiac(t, append([]string{"check"}, args...)...)
		if status != exitClean || stdout != "agents/design/v1/bootstrap.md: clean\n" {
			t.Errorf("status %d, stdout %q, stderr %q", status, stdout, stderr)
		}
	}
	failsOn := func(t *testing.T, source string, args ...string) {
		t.Helper()
		stdout, stderr, status := zodiac(t, append([]string{"check"}, args...)...)
		if status != exitFailure || stdout != "" || !strings.Contains(stderr, "no-constellation") || !strings.Contains(stderr, source) {
			t.Errorf("status %d, stdout %q, stderr %q, want a failure naming %s", status, stdout, stderr, source)
		}
	}

	t.Run("no root", func(t *testing.T) {
		stdout, stderr, status := zodiac(t, "check", "agents/design/v1")
		if status != exitFailure || stdout != "" || stderr != "zodiac: "+config.ErrNoRoot.Error()+"\n" {
			t.Errorf("status %d, stdout %q, stderr %q", status, stdout, stderr)
		}
	})
	t.Run("config", func(t *testing.T) {
		writeConfig(root)
		clean(t, "agents/design/v1")
		writeConfig(elsewhere)
		failsOn(t, "config.yaml", "agents/design/v1")
	})
	t.Run("environment over config", func(t *testing.T) {
		writeConfig(elsewhere)
		t.Setenv(config.EnvRoot, root)
		clean(t, "agents/design/v1")
		writeConfig(root)
		t.Setenv(config.EnvRoot, elsewhere)
		failsOn(t, config.EnvRoot, "agents/design/v1")
	})
	t.Run("flag over environment", func(t *testing.T) {
		writeConfig(elsewhere)
		t.Setenv(config.EnvRoot, elsewhere)
		clean(t, "--root", root, "agents/design/v1")
		writeConfig(root)
		t.Setenv(config.EnvRoot, root)
		failsOn(t, "--root", "--root", elsewhere, "agents/design/v1")
	})
}

func TestVersion(t *testing.T) {
	// the house version command prints to the process's stdout.
	if _, _, status := zodiac(t, "version"); status != exitClean {
		t.Errorf("status %d", status)
	}
}
