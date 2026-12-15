package constellation

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/michaelquigley/df/dd"
)

const expectedDir = "../../tests/expected"

type readingCase struct {
	Entry     string
	Bootstrap string
	Links     []expectedLink
}

type expectedLink struct {
	In         string
	List       LoadList
	Link       string
	Lands      string
	Defect     DefectKind
	Note       string
	Candidates []string
	Section    *expectedSection
}

type expectedSection struct {
	From  string
	Until string
}

func assemble(t *testing.T) (string, *Constellation) {
	t.Helper()
	root := t.TempDir()
	for _, source := range []string{"../../tests/constellation", "../../reference/modules", "../../reference/agents"} {
		dest := root
		if source != "../../tests/constellation" {
			dest = filepath.Join(root, filepath.Base(source))
		}
		if err := os.CopyFS(dest, os.DirFS(source)); err != nil {
			t.Fatal(err)
		}
	}
	c, err := New(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return root, c
}

func TestNewRefusesSymlinksInRootPath(t *testing.T) {
	root, _ := assemble(t)
	alias := filepath.Join(t.TempDir(), "constellation-alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, path string }{
		{"root", alias},
		{"trailing separator", alias + string(os.PathSeparator)},
		{"parent", filepath.Join(alias, "agents")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := New(tc.path, nil)
			if c != nil {
				_ = c.Close()
			}
			if c != nil || err == nil || !strings.Contains(err.Error(), "symbolic link") {
				t.Fatalf("constellation = %v, error = %v, want symlink refusal", c, err)
			}
		})
	}
}

func TestNewRefusesParentSegmentInRootPath(t *testing.T) {
	root, _ := assemble(t)
	separator := string(os.PathSeparator)
	name := filepath.Join(root, "agents") + separator + ".." + separator + "modules"
	c, err := New(name, nil)
	if c != nil {
		_ = c.Close()
	}
	if c != nil || err == nil || !strings.Contains(err.Error(), "parent segment") {
		t.Fatalf("constellation = %v, error = %v, want parent segment refusal", c, err)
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
		header, _, err := splitFrontmatter(string(raw))
		if err != nil {
			t.Fatal(err)
		}
		var expected readingCase
		if err := dd.BindYAML(&expected, []byte(header)); err != nil {
			t.Fatal(err)
		}
		if expected.Bootstrap != "completes" && expected.Bootstrap != "stops" {
			t.Fatalf("%s: invalid expected bootstrap outcome %q", name, expected.Bootstrap)
		}
		cases = append(cases, expected)
	}
	return cases
}

func TestReadingCases(t *testing.T) {
	_, c := assemble(t)
	for _, expected := range readCases(t) {
		t.Run(expected.Entry, func(t *testing.T) {
			entry, err := c.ReadEntry(expected.Entry)
			if err != nil {
				t.Fatal(err)
			}

			sources := []string{entry.Path}
			bySource := map[string][]expectedLink{entry.Path: nil}
			for _, want := range expected.Links {
				if _, ok := bySource[want.In]; !ok {
					sources = append(sources, want.In)
				}
				bySource[want.In] = append(bySource[want.In], want)
			}
			for _, source := range sources {
				t.Run(source, func(t *testing.T) {
					rows := bySource[source]
					found := linksIn(t, c, entry, source)
					var want []EntryLink
					for _, row := range rows {
						want = append(want, EntryLink{Link: Link{Source: row.In, Text: row.Link}, List: row.List})
					}
					if !slices.Equal(found, want) {
						t.Fatalf("links = %+v, want %+v", found, want)
					}
					for i, link := range found {
						assertResolution(t, c, expected.Entry, link.Link, rows[i])
					}
				})
			}
		})
	}
}

func linksIn(t *testing.T, c *Constellation, entry *EntryPoint, source string) []EntryLink {
	t.Helper()
	var found []EntryLink
	if source == entry.Path {
		for _, link := range entry.Links {
			found = append(found, EntryLink{Link: link.Link, List: link.List})
		}
		return found
	}
	text, err := c.readFile(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range FindLinks(source, text) {
		found = append(found, EntryLink{Link: link})
	}
	return found
}

func assertResolution(t *testing.T, c *Constellation, entry string, link Link, want expectedLink) {
	t.Helper()
	got, err := c.Resolve(entry, link)
	if err != nil {
		t.Fatalf("[[%s]]: %v", link.Text, err)
	}
	assertAnswer(t, c, link, got, want)
}

// asExpected puts a defect in the shape of an expected file's row.
func asExpected(defect Defect) expectedLink {
	row := expectedLink{In: defect.Link.Source, Link: defect.Link.Text, Defect: defect.Kind, Note: defect.Note}
	for _, candidate := range defect.Candidates {
		name := candidate.Path
		if candidate.Line != 0 {
			name += ":" + strconv.Itoa(candidate.Line)
		}
		row.Candidates = append(row.Candidates, name)
	}
	return row
}

func assertAnswer(t *testing.T, c *Constellation, link Link, got Resolution, want expectedLink) {
	t.Helper()
	if want.Defect != "" {
		if got.Note != nil || got.Section != nil || got.Defect == nil {
			t.Fatalf("[[%s]]: want defect %q, got %+v", link.Text, want.Defect, got)
		}
		defect := asExpected(*got.Defect)
		if got.Defect.Link != link || defect.Defect != want.Defect || defect.Note != want.Note || !slices.Equal(defect.Candidates, want.Candidates) {
			t.Fatalf("[[%s]]: defect = %+v, want %q at %q with %v", link.Text, defect, want.Defect, want.Note, want.Candidates)
		}
		return
	}
	if got.Defect != nil || got.Note == nil || got.Note.Path != want.Lands {
		t.Fatalf("[[%s]]: want note %q, got note %+v and defect %+v", link.Text, want.Lands, got.Note, got.Defect)
	}
	text, err := c.readFile(want.Lands)
	if err != nil {
		t.Fatal(err)
	}
	if want.Section == nil {
		if got.Section != nil || got.Note.Text != text {
			t.Fatalf("[[%s]]: want the whole note as written, got section %+v and text %q", link.Text, got.Section, got.Note.Text)
		}
		return
	}

	wantFrom, wantUntil, wantText := expectedBounds(t, text, *want.Section)
	if got.Section == nil || got.Section.From != wantFrom || !equalHeadings(got.Section.Until, wantUntil) || got.Note.Text != wantText {
		t.Fatalf("[[%s]]: section = %+v, text = %q, want from %+v until %+v with text %q",
			link.Text, got.Section, got.Note.Text, wantFrom, wantUntil, wantText)
	}
}

func expectedBounds(t *testing.T, text string, want expectedSection) (Heading, *Heading, string) {
	t.Helper()
	lines := strings.SplitAfter(text, "\n")
	start := slices.Index(lines, want.From+"\n")
	if start < 0 {
		t.Fatalf("expected heading %q not found", want.From)
	}
	first := Heading{Text: want.From, Line: start + 1}
	if want.Until == "" {
		return first, nil, strings.Join(lines[start:], "")
	}
	stop := slices.Index(lines, want.Until+"\n")
	if stop <= start {
		t.Fatalf("expected heading %q after %q", want.Until, want.From)
	}
	return first, &Heading{Text: want.Until, Line: stop + 1}, strings.Join(lines[start:stop], "")
}

func equalHeadings(a, b *Heading) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func TestCodeAndSectionBounds(t *testing.T) {
	root, c := assemble(t)
	const source = "modules/lantern/v1/code-sample.md"
	const visibleSection = "## Visible\r\n#tag\r\nKeep these spaces.  \r\n\r\n### Details\r\nMore detail.\r\n"
	text := strings.Join([]string{
		"~~~markdown [[hidden-in-info]]", "## Visible", "[[hidden-by-tilde]]", "~~~",
		"````markdown", "```", "## Visible", "[[hidden-by-backticks]]", "````",
		"", "    ## Visible", "    [[hidden-by-indent]]", "",
		"An example: `[[hidden-inline]]` and ``multiple", "[[hidden-multiline]]``.",
		"[[code-sample#Visible]]", "",
	}, "\r\n") + visibleSection + "# Next\r\n"
	writeFixture(t, root, source, text)
	raw, err := c.readFile(source)
	if err != nil {
		t.Fatal(err)
	}
	link := Link{Source: source, Text: "code-sample#Visible"}
	if got := FindLinks(source, raw); !slices.Equal(got, []Link{link}) {
		t.Fatalf("links = %+v, want only %+v", got, link)
	}
	got, err := c.Resolve("agents/apprentice/v1", link)
	if err != nil {
		t.Fatal(err)
	}
	if got.Defect != nil || got.Note == nil || got.Note.Text != visibleSection {
		t.Fatalf("want the section verbatim, got note %+v and defect %+v", got.Note, got.Defect)
	}
	if got.Section == nil || got.Section.From != (Heading{Text: "## Visible", Line: 17}) ||
		got.Section.Until == nil || *got.Section.Until != (Heading{Text: "# Next", Line: 23}) {
		t.Fatalf("wrong section bounds: %+v", got.Section)
	}

	const stockRule = "modules/zodiac/v1/zodiac.md"
	rule, err := c.readFile(stockRule)
	if err != nil {
		t.Fatal(err)
	}
	if got := FindLinks(stockRule, rule); len(got) != 0 {
		t.Fatalf("stock rule contains links outside code: %+v", got)
	}
}

func TestListFencesKeepSectionBounds(t *testing.T) {
	root, c := assemble(t)
	const source = "modules/lantern/v1/list-fence.md"
	for _, tc := range []struct{ name, opener, indent string }{
		{"bullet", "- ~~~", "  "},
		{"ordered", "100. ~~~", "     "},
		{"continuation", "- Example\n\n    ~~~", "  "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := "## Before\n\n" + tc.opener + "\n" +
				tc.indent + "## Hidden\n" + tc.indent + "[[hidden]]\n" + tc.indent + "~~~\n"
			text := "# Example\n\n" + want + "## After\n\n[[list-fence#Before]]\n"
			writeFixture(t, root, source, text)
			link := Link{Source: source, Text: "list-fence#Before"}
			if got := FindLinks(source, text); !slices.Equal(got, []Link{link}) {
				t.Fatalf("links = %+v, want only %+v", got, link)
			}

			got, err := c.Resolve("agents/apprentice/v1", link)
			if err != nil {
				t.Fatal(err)
			}
			if got.Defect != nil || got.Note == nil || got.Note.Text != want {
				t.Fatalf("want section %q, got note %+v and defect %+v", want, got.Note, got.Defect)
			}
			if got.Section == nil || got.Section.Until == nil || got.Section.Until.Text != "## After" {
				t.Fatalf("want the section to stop at ## After, got %+v", got.Section)
			}
		})
	}
}

func TestSectionTitlesDistinguishNonBreakingSpace(t *testing.T) {
	root, c := assemble(t)
	const entry = "agents/apprentice/v1"
	const source = "modules/lantern/v1/cooling.md"
	const plain = "Cooling"
	const spaced = "Cooling\u00a0"
	writeFixture(t, root, source, "## "+plain+"\nPlain title.\n\n## "+spaced+"\nTitle with a non-breaking space.\n")

	assertResolution(t, c, entry, Link{Source: source, Text: "cooling#" + plain}, expectedLink{
		Lands:   source,
		Section: &expectedSection{From: "## " + plain, Until: "## " + spaced},
	})
	assertResolution(t, c, entry, Link{Source: source, Text: "cooling#" + spaced}, expectedLink{
		Lands:   source,
		Section: &expectedSection{From: "## " + spaced},
	})
}

func TestFollowTakesTheEntryPointAsTheDefaultSource(t *testing.T) {
	_, c := assemble(t)
	const dir = "agents/deckhand/v1"
	for _, tc := range []struct{ from, source string }{
		{"", dir + "/bootstrap.md"},
		{"modules/lantern/v1/trimming.md", "modules/lantern/v1/trimming.md"},
		{"modules/ferry/v1/crossing.md", "modules/ferry/v1/crossing.md"},
	} {
		got, err := c.Follow(dir, "setup", tc.from)
		if err != nil {
			t.Fatal(err)
		}
		want, err := c.Resolve(dir, Link{Source: tc.source, Text: "setup"})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("from %q: follow = %+v, want %+v", tc.from, got, want)
		}
	}
	if got, err := c.Follow("agents/pilot/v1", "tides-today", "modules/tide/v1/tide-table.md"); err == nil {
		t.Errorf("source outside scope gave %+v, want an error", got)
	}
}

func TestResolveRefusesInvalidSources(t *testing.T) {
	root, c := assemble(t)
	const alias = "modules/harbor/v1/alias"
	if err := os.Symlink(filepath.Join(root, "modules/tide/v1"), filepath.Join(root, alias)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ entry, source string }{
		{"agents/pilot/v1", "modules/tide/v1/tide-table.md"},
		{"agents/implementation/v1", "agents/implementation/v1.local/bootstrap.md"},
		{"agents/pilot/v1", "modules/harbor/v1/../v1/arrivals.md"},
		{"agents/pilot/v1", alias + "/tide-table.md"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			got, err := c.Resolve(tc.entry, Link{Source: tc.source, Text: "tides-today"})
			if err == nil || got != (Resolution{}) {
				t.Fatalf("source must be refused with no resolution, got %+v, %v", got, err)
			}
		})
	}
	if err := os.Symlink("arrivals.md", filepath.Join(root, "modules/harbor/v1/aliased-note.md")); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"aliased-note", "alias/tide-table"} {
		assertResolution(t, c, "agents/pilot/v1",
			Link{Source: "agents/pilot/v1/bootstrap.md", Text: target}, expectedLink{Defect: Missing})
	}
}

func TestUsesAcceptsExplicitSubtrees(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const module = "guides/harbor/arrival/first"
	const note = module + "/signals.md"
	writeFixture(t, root, source, "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1, "+module+"]\n---\n")
	writeFixture(t, root, note, "# Signals\n")

	assertResolution(t, c, dir, Link{Source: source, Text: "signals"}, expectedLink{Lands: note})
}

func TestInvalidUsesAreEntryErrors(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	if err := os.Symlink("modules/zodiac/v1", filepath.Join(root, "rule-alias")); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		uses  string
		error string
	}{
		{"missing", "[missing]", "uses"},
		{"file", "[modules/zodiac/v1/zodiac.md]", "not a directory"},
		{"traversal", "[../outside]", "invalid uses path"},
		{"absolute", "[/modules]", "invalid uses path"},
		{"root", "[.]", "invalid constellation path"},
		{"symlink", "[rule-alias]", "symbolic link"},
		{"duplicate", "[modules/zodiac/v1, modules/zodiac/v1]", "duplicate uses path"},
		{"duplicate alias", "[modules/zodiac/v1, ./modules/zodiac/v1/]", "duplicate uses path"},
		{"parent first", "[modules, modules/lantern/v1]", "overlaps"},
		{"child first", "[modules/lantern/v1, modules]", "overlaps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeFixture(t, root, source, "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: "+tc.uses+"\n---\n")
			got, err := c.ReadEntry(dir)
			if err == nil || got != nil || !strings.Contains(err.Error(), tc.error) {
				t.Fatalf("entry = %+v, error = %v, want an entry error containing %q", got, err, tc.error)
			}
			answer, err := c.Resolve(dir, Link{Source: source, Text: "zodiac"})
			if err == nil || answer != (Resolution{}) {
				t.Fatalf("invalid uses returned a resolution: %+v, %v", answer, err)
			}
		})
	}
}

func TestReadEntryKeepsListDescriptionsAndProseLinks(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const body = "\n# Test\n\nSee [[prose]].\n\n## Load now\n\n- [[first]]: see [[second]].  \n  More here.\n\n## Other\n\n- [[also-prose]]\n"
	const header = "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1]\nextra: ignored\n---\n"
	writeFixture(t, root, source, header+body)
	entry, err := c.ReadEntry(dir)
	if err != nil {
		t.Fatal(err)
	}
	wantLinks := []EntryLink{
		{Link: Link{Source: source, Text: "prose"}},
		{Link: Link{Source: source, Text: "first"}, List: LoadNow, Description: ": see [[second]].  \n  More here."},
		{Link: Link{Source: source, Text: "second"}},
		{Link: Link{Source: source, Text: "also-prose"}},
	}
	if entry.Text != header+body || entry.Body != body || !slices.Equal(entry.Links, wantLinks) {
		t.Fatalf("entry = %+v, want original text, body, and links %+v", entry, wantLinks)
	}
	for _, invalid := range []string{"modules/zodiac/v1/missing.md", "modules/harbor/v1/arrivals.md"} {
		t.Run("conventions="+invalid, func(t *testing.T) {
			writeFixture(t, root, source, strings.Replace(header, entry.Conventions, invalid, 1)+body)
			if got, err := c.ReadEntry(dir); err == nil || got != nil {
				t.Fatalf("invalid conventions must be refused, got %+v, %v", got, err)
			}
		})
	}
}

func TestReadEntryResolvesSectionLinkWithInlineCode(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const setup = "modules/lantern/v1/setup.md"
	const heading = "Running `make test`"
	const nextHeading = "## Troubleshooting"
	const item = "- [[setup#Running `make test`]] before editing. See also [[troubleshooting]]."
	const header = "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1, modules/lantern/v1]\n---\n"
	writeFixture(t, root, source, header+"# Test\n\n## Load now\n\n"+item+"\n")
	writeFixture(t, root, setup, "# Setup\n\n## "+heading+"\n\nRun the tests from the repository root.\n\n"+nextHeading+"\n\nInspect the output.\n")

	entry, err := c.ReadEntry(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []EntryLink{
		{Link: Link{Source: source, Text: "setup#" + heading}, List: LoadNow, Description: " before editing. See also [[troubleshooting]]."},
		{Link: Link{Source: source, Text: "troubleshooting"}},
	}
	if !slices.Equal(entry.Links, want) {
		t.Fatalf("links = %#v, want %#v", entry.Links, want)
	}
	assertResolution(t, c, dir, entry.Links[0].Link, expectedLink{
		Lands:   setup,
		Section: &expectedSection{From: "## " + heading, Until: nextHeading},
	})
}

func TestFindLinksTreatsCodeBracketsAsLiteral(t *testing.T) {
	const source = "setup.md"
	const text = "See [[setup#Example `[[literal]]`]].\n\n" +
		"An opener and closer on separate lines: [[setup#`first\nsecond`]]. See [[troubleshooting]].\n"
	want := []Link{
		{Source: source, Text: "setup#Example `[[literal]]`"},
		{Source: source, Text: "troubleshooting"},
	}
	if got := FindLinks(source, text); !slices.Equal(got, want) {
		t.Fatalf("links = %#v, want %#v", got, want)
	}
}

func TestReadEntryPreservesWrappedAndFencedDescription(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const header = "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1]\n---\n"
	const description = ": use this\r\nonly after inspection.  \r\n\r\n    ~~~markdown\r\n  [[inside-item]]\r\n\r\n  ~~~"
	const body = "# Test\r\n\r\n## Load now\r\n\r\n- [[first]]" + description +
		"\r\n\r\n~~~\r\n[[outside-item]]\r\n~~~\r\n\r\nSee [[prose]].\r\n"
	writeFixture(t, root, source, header+body)

	entry, err := c.ReadEntry(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []EntryLink{
		{Link: Link{Source: source, Text: "first"}, List: LoadNow, Description: description},
		{Link: Link{Source: source, Text: "prose"}},
	}
	if !slices.Equal(entry.Links, want) {
		t.Fatalf("links = %#v, want %#v", entry.Links, want)
	}
}

func TestReadEntryKeepsNonBreakingSpaceInDescription(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const header = "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1]\n---\n"
	const description = ": use this\n  \u00a0"
	const body = "# Test\n\n## Load when\n\n- [[first]]" + description + "\n  \n- [[second]]: next\n"
	writeFixture(t, root, source, header+body)

	entry, err := c.ReadEntry(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []EntryLink{
		{Link: Link{Source: source, Text: "first"}, List: LoadWhen, Description: description},
		{Link: Link{Source: source, Text: "second"}, List: LoadWhen, Description: ": next"},
	}
	if !slices.Equal(entry.Links, want) {
		t.Fatalf("links = %#v, want %#v", entry.Links, want)
	}
}

func TestReadEntryKeepsTrailingBlankLinesInUnclosedFence(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const header = "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1]\n---\n"
	const description = ": example\r\n\r\n  ~~~text\r\n  [[inside-fence]]\r\n  \r\n\r\n"
	const body = "# Test\r\n\r\n## Load when\r\n\r\n- [[first]]" + description
	writeFixture(t, root, source, header+body)

	entry, err := c.ReadEntry(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []EntryLink{
		{Link: Link{Source: source, Text: "first"}, List: LoadWhen, Description: description},
	}
	if !slices.Equal(entry.Links, want) {
		t.Fatalf("links = %#v, want %#v", entry.Links, want)
	}
}

func TestReadEntryKeepsCRLFInIndentedCode(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const header = "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1]\n---\n"
	const description = ": example\r\n\r\n      [[inside-code]]\r\n"
	const body = "# Test\r\n\r\n## Load when\r\n\r\n- [[first]]" + description + "\r\n- [[second]]\r\n"
	writeFixture(t, root, source, header+body)

	entry, err := c.ReadEntry(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []EntryLink{
		{Link: Link{Source: source, Text: "first"}, List: LoadWhen, Description: description},
		{Link: Link{Source: source, Text: "second"}, List: LoadWhen},
	}
	if !slices.Equal(entry.Links, want) {
		t.Fatalf("links = %#v, want %#v", entry.Links, want)
	}
}

func writeFixture(t *testing.T, root, name, text string) {
	t.Helper()
	dest := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
