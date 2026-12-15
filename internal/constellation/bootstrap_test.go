package constellation

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func mustBootstrap(t *testing.T, c *Constellation, dir string) *Bootstrap {
	t.Helper()
	got, err := c.Bootstrap(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func readTestFile(t *testing.T, root, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func expectedDefects(defects []Defect) []expectedLink {
	var rows []expectedLink
	for _, defect := range defects {
		rows = append(rows, asExpected(defect))
	}
	return rows
}

func TestBootstrapCases(t *testing.T) {
	root, c := assemble(t)
	for _, expected := range readCases(t) {
		t.Run(expected.Entry, func(t *testing.T) {
			entryPath := expected.Entry + "/bootstrap.md"
			var loadNow, loadWhen, stops, warnings []expectedLink
			for _, row := range expected.Links {
				if row.In != entryPath {
					continue
				}
				switch row.List {
				case LoadNow:
					loadNow = append(loadNow, row)
				case LoadWhen:
					loadWhen = append(loadWhen, row)
				}
				if row.Defect != "" {
					defect := row
					defect.List = ""
					if row.List == LoadNow {
						stops = append(stops, defect)
					} else {
						warnings = append(warnings, defect)
					}
				}
			}

			got := mustBootstrap(t, c, expected.Entry)
			if rows := expectedDefects(got.Defects); !reflect.DeepEqual(rows, stops) {
				t.Fatalf("defects = %+v, want %+v", rows, stops)
			}
			if rows := expectedDefects(got.Warnings); !reflect.DeepEqual(rows, warnings) {
				t.Fatalf("warnings = %+v, want %+v", rows, warnings)
			}
			if stopped := len(got.Defects) > 0; stopped != (expected.Bootstrap == "stops") {
				t.Fatalf("stopped = %v, want a bootstrap that %s", stopped, expected.Bootstrap)
			}
			if expected.Bootstrap == "stops" {
				if want := (&Bootstrap{Defects: got.Defects, Warnings: got.Warnings}); !reflect.DeepEqual(got, want) {
					t.Fatalf("a stopped bootstrap returned guidance: %+v", got)
				}
				return
			}

			const rule = "modules/zodiac/v1/zodiac.md"
			if want := (Note{Path: rule, Text: readTestFile(t, root, rule)}); got.Conventions != want {
				t.Fatalf("conventions = %+v, want the stock rule as written", got.Conventions)
			}
			if want := (Note{Path: entryPath, Text: readTestFile(t, root, entryPath)}); got.Entry != want {
				t.Fatalf("entry = %+v, want the entry point as written", got.Entry)
			}
			if len(got.LoadNow) != len(loadNow) || len(got.LoadWhen) != len(loadWhen) {
				t.Fatalf("lists = %+v and %+v, want %+v and %+v", got.LoadNow, got.LoadWhen, loadNow, loadWhen)
			}
			for i, row := range loadNow {
				loaded := got.LoadNow[i]
				if want := (Link{Source: row.In, Text: row.Link}); loaded.Link != want {
					t.Fatalf("load now link = %+v, want %+v", loaded.Link, want)
				}
				assertAnswer(t, c, loaded.Link, Resolution{Note: &loaded.Note, Section: loaded.Section}, row)
			}
			for i, row := range loadWhen {
				listed := got.LoadWhen[i]
				if want := (Link{Source: row.In, Text: row.Link}); listed.Link != want {
					t.Fatalf("load when link = %+v, want %+v", listed.Link, want)
				}
				if row.Defect != "" {
					if listed.Path != "" {
						t.Fatalf("a defect landed at %q", listed.Path)
					}
					assertAnswer(t, c, listed.Link, Resolution{Section: listed.Section, Defect: listed.Defect}, row)
					continue
				}
				if listed.Path != row.Lands || listed.Defect != nil || (listed.Section != nil) != (row.Section != nil) {
					t.Fatalf("listed note = %+v, want it to land at %q", listed, row.Lands)
				}
			}
		})
	}
}

func TestBootstrapSourcesResolveLinksInLoadedNotes(t *testing.T) {
	_, c := assemble(t)
	const dir = "agents/deckhand/v1"
	got := mustBootstrap(t, c, dir)
	paths := []string{got.Conventions.Path, got.Entry.Path}
	for _, loaded := range got.LoadNow {
		paths = append(paths, loaded.Note.Path)
	}
	want := []string{
		"modules/zodiac/v1/zodiac.md", "agents/deckhand/v1/bootstrap.md",
		"modules/lantern/v1/trimming.md", "modules/ferry/v1/crossing.md",
	}
	if !slices.Equal(paths, want) {
		t.Fatalf("paths = %q, want %q", paths, want)
	}
	assertResolution(t, c, dir, Link{Source: paths[2], Text: "setup"}, expectedLink{Lands: "modules/lantern/v1/setup.md"})
	assertResolution(t, c, dir, Link{Source: paths[3], Text: "setup"}, expectedLink{Lands: "modules/ferry/v1/setup.md"})
}

func TestBootstrapLoadsExactSection(t *testing.T) {
	_, c := assemble(t)
	const source = "agents/lamplighter/v1/bootstrap.md"
	const setup = "modules/lantern/v1/setup.md"
	const filling = "## Filling\n\nFill the font to two thirds. Wipe any oil from the outside before lighting.\n\n" +
		"### Wick\n\nUse the flat cotton wick. Leave a finger's width above the burner.\n\n"
	lighting := Heading{Text: "## Lighting", Line: 15}
	dousing := Defect{Link: Link{Source: source, Text: "setup#Dousing"}, Kind: Missing, Note: setup}

	got := mustBootstrap(t, c, "agents/lamplighter/v1")
	wantNow := []LoadedNote{{
		Link:    Link{Source: source, Text: "setup#Filling"},
		Note:    Note{Path: setup, Text: filling},
		Section: &Section{From: Heading{Text: "## Filling", Line: 7}, Until: &lighting},
	}}
	if !reflect.DeepEqual(got.LoadNow, wantNow) {
		t.Fatalf("load now = %+v, want %+v", got.LoadNow, wantNow)
	}
	wantWhen := []ListedNote{
		{Link: Link{Source: source, Text: "trimming"}, Description: ": when a wick needs attention", Path: "modules/lantern/v1/trimming.md"},
		{Link: Link{Source: source, Text: "setup#Lighting"}, Description: ": when a filled lamp is to be lit", Path: setup, Section: &Section{From: lighting}},
		{Link: dousing.Link, Description: ": when the lamps are put out", Defect: &dousing},
	}
	if !reflect.DeepEqual(got.LoadWhen, wantWhen) {
		t.Fatalf("load when = %+v, want %+v", got.LoadWhen, wantWhen)
	}
	if !reflect.DeepEqual(got.Warnings, []Defect{dousing}) {
		t.Fatalf("warnings = %+v, want %+v", got.Warnings, dousing)
	}
}

func TestBootstrapListsWholeNoteWithoutReadingIt(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/lamplighter/v1"
	const trimming = "modules/lantern/v1/trimming.md"
	if err := os.Chmod(filepath.Join(root, trimming), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(filepath.Join(root, trimming)); err == nil {
		t.Skip("file permissions do not stop this user reading the note")
	}
	if _, err := c.Resolve(dir, Link{Source: dir + "/bootstrap.md", Text: "trimming"}); err == nil {
		t.Fatal("following the link read a note that cannot be read")
	}

	got := mustBootstrap(t, c, dir)
	if len(got.LoadWhen) == 0 || got.LoadWhen[0].Path != trimming || got.LoadWhen[0].Defect != nil {
		t.Fatalf("load when = %+v, want the trimming note listed by its path", got.LoadWhen)
	}
}

func TestBootstrapLoadsNoProseLinks(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	writeFixture(t, root, source, "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1, modules/lantern/v1]\n---\n"+
		"# Test\n\nSee [[no-prose]] and [[lighting]].\n\n## Load now\n\n- [[trimming]]: see also [[no-item]] and [[faults]]\n")

	got := mustBootstrap(t, c, dir)
	want := []Defect{
		{Link: Link{Source: source, Text: "no-prose"}, Kind: Missing},
		{Link: Link{Source: source, Text: "no-item"}, Kind: Missing},
	}
	if !reflect.DeepEqual(got.Warnings, want) || len(got.Defects) != 0 {
		t.Fatalf("warnings = %+v, defects = %+v, want only warnings %+v", got.Warnings, got.Defects, want)
	}
	if len(got.LoadNow) != 1 || got.LoadNow[0].Note.Path != "modules/lantern/v1/trimming.md" {
		t.Fatalf("load now = %+v, want only the trimming note", got.LoadNow)
	}
}

func TestBootstrapCollectsEveryLoadNowDefect(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	writeFixture(t, root, source, "---\nconventions: modules/zodiac/v1/zodiac.md\n"+
		"uses: [modules/zodiac/v1, modules/lantern/v1, modules/ferry/v1]\n---\n"+
		"# Test\n\n## Load now\n\n- [[no-first]]\n- [[trimming]]: see [[no-item]]\n- [[setup]]\n- [[faults#No heading]]\n\n"+
		"## Load when\n\n- [[no-when]]: later\n")

	got := mustBootstrap(t, c, dir)
	want := &Bootstrap{
		Defects: []Defect{
			{Link: Link{Source: source, Text: "no-first"}, Kind: Missing},
			{Link: Link{Source: source, Text: "setup"}, Kind: Ambiguous, Candidates: []Candidate{
				{Path: "modules/ferry/v1/setup.md"}, {Path: "modules/lantern/v1/setup.md"},
			}},
			{Link: Link{Source: source, Text: "faults#No heading"}, Kind: Missing, Note: "modules/lantern/v1/faults.md"},
		},
		Warnings: []Defect{
			{Link: Link{Source: source, Text: "no-item"}, Kind: Missing},
			{Link: Link{Source: source, Text: "no-when"}, Kind: Missing},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("bootstrap = %+v, want %+v", got, want)
	}
}

func TestBootstrapRefusesMissingConventions(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/pilot/v1"
	breakConventions(t, root, dir)
	if got, err := c.Bootstrap(dir, false); err == nil || got != nil || !strings.Contains(err.Error(), "conventions") {
		t.Fatalf("bootstrap = %+v, error = %v, want a conventions error", got, err)
	}
}

func breakConventions(t *testing.T, root, dir string) {
	t.Helper()
	const field = "conventions: modules/zodiac/v1/"
	source := dir + "/bootstrap.md"
	text := readTestFile(t, root, source)
	writeFixture(t, root, source, strings.Replace(text, field+"zodiac.md", field+"missing.md", 1))
}
