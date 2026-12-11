package constellation

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func mustCheckAll(t *testing.T, c *Constellation) []EntryCheck {
	t.Helper()
	checks, err := c.CheckAll()
	if err != nil {
		t.Fatal(err)
	}
	return checks
}

// checkFor returns an entry point's only group in a sweep.
func checkFor(t *testing.T, checks []EntryCheck, name string) EntryCheck {
	t.Helper()
	var found []EntryCheck
	for _, check := range checks {
		if check.Path == name {
			found = append(found, check)
		}
	}
	if len(found) != 1 {
		t.Fatalf("found %d groups for %q, want 1", len(found), name)
	}
	return found[0]
}

func TestCheckAllCases(t *testing.T) {
	_, c := assemble(t)
	checks := mustCheckAll(t, c)

	nonCaseEntries := []string{
		"agents/design/v1/bootstrap.md", "agents/design/v2/bootstrap.md",
		"agents/implementation/v1/bootstrap.md", "agents/implementation/v1.local/bootstrap.md",
		"agents/planning/v1/bootstrap.md", "agents/steward/v1/bootstrap.md",
	}
	want := slices.Clone(nonCaseEntries)
	cases := readCases(t)
	for _, expected := range cases {
		want = append(want, expected.Entry+"/bootstrap.md")
	}
	var got []string
	for _, check := range checks {
		got = append(got, check.Path)
		if check.Err != nil {
			t.Errorf("%s: %v", check.Path, check.Err)
		}
		if alone := c.Check(strings.TrimSuffix(check.Path, "/bootstrap.md")); !reflect.DeepEqual(check, alone) {
			t.Errorf("%s: sweep = %+v, checked alone = %+v", check.Path, check, alone)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("entry points = %q, want %q", got, want)
	}

	for _, name := range nonCaseEntries {
		if check := checkFor(t, checks, name); len(check.Defects) != 0 {
			t.Errorf("%s: want no defects, got %+v", name, check.Defects)
		}
	}
	for _, expected := range cases {
		rows := expectedDefects(checkFor(t, checks, expected.Entry+"/bootstrap.md").Defects)
		for _, row := range expected.Links {
			row.List = ""
			reported := slices.ContainsFunc(rows, func(got expectedLink) bool { return got.In == row.In && got.Link == row.Link })
			switch {
			case row.Defect == "" && reported:
				t.Errorf("%s: [[%s]] in %q lands and was reported as a defect", expected.Entry, row.Link, row.In)
			case row.Defect != "" && !slices.ContainsFunc(rows, func(got expectedLink) bool { return reflect.DeepEqual(got, row) }):
				t.Errorf("%s: missing defect %+v in %+v", expected.Entry, row, rows)
			}
		}
	}
}

func TestCheckReachesNotesThatAreNeverLoaded(t *testing.T) {
	_, c := assemble(t)
	const departures = "modules/harbor/v1/departures.md"
	for _, tc := range []struct {
		dir  string
		want expectedLink
	}{
		{"agents/dispatcher/v1", expectedLink{
			In: departures, Link: "v1/setup", Defect: Ambiguous,
			Candidates: []string{"modules/ferry/v1/setup.md", "modules/lantern/v1/setup.md"},
		}},
		{"agents/lampkeeper/v2", expectedLink{In: departures, Link: "v1/setup", Defect: Missing}},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			check := c.Check(tc.dir)
			if check.Err != nil {
				t.Fatal(check.Err)
			}
			var found []expectedLink
			for _, row := range expectedDefects(check.Defects) {
				if row.In == departures && row.Link == "v1/setup" {
					found = append(found, row)
				}
			}
			if !reflect.DeepEqual(found, []expectedLink{tc.want}) {
				t.Fatalf("defects = %+v, want %+v", found, tc.want)
			}
		})
	}
}

func TestCheckReadsNestedNotes(t *testing.T) {
	root, c := assemble(t)
	const moon = "modules/almanac/v1/tables/moon.md"
	writeFixture(t, root, moon, readTestFile(t, root, moon)+"\nSee [[no-such-note]].\n")
	want := Defect{Link: Link{Source: moon, Text: "no-such-note"}, Kind: Missing}

	for _, check := range mustCheckAll(t, c) {
		var found []Defect
		for _, defect := range check.Defects {
			if defect.Link == want.Link {
				found = append(found, defect)
			}
		}
		if check.Path != "agents/navigator/v1/bootstrap.md" {
			if len(found) != 0 {
				t.Errorf("%s does not use the almanac and reports %+v", check.Path, found)
			}
		} else if !reflect.DeepEqual(found, []Defect{want}) {
			t.Errorf("navigator defects = %+v, want %+v", found, want)
		}
	}
}

func TestCheckCountsLinksInAnEntryPointInsideItsOwnUsesOnce(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	writeFixture(t, root, source, "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1, "+dir+"]\n---\n# Test\n\n[[no-such-note]]\n")
	want := EntryCheck{Path: source, Defects: []Defect{{Link: Link{Source: source, Text: "no-such-note"}, Kind: Missing}}}
	if got := c.Check(dir); !reflect.DeepEqual(got, want) {
		t.Fatalf("check = %+v, want %+v", got, want)
	}
}

func TestCheckKeepsDefectsFoundBeforeAFault(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const unrelated = "modules/lantern/v1/trimming.md"
	writeFixture(t, root, source, "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: [modules/zodiac/v1, modules/lantern/v1]\n---\n# Test\n\n[[missing]]\n")
	if err := os.Chmod(filepath.Join(root, unrelated), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(filepath.Join(root, unrelated)); err == nil {
		t.Skip("file permissions do not stop this user reading the note")
	}

	check := c.Check(dir)
	missing := Defect{Link: Link{Source: source, Text: "missing"}, Kind: Missing}
	if !slices.ContainsFunc(check.Defects, func(d Defect) bool { return reflect.DeepEqual(d, missing) }) {
		t.Errorf("defects = %+v, want %+v among them", check.Defects, missing)
	}
	if check.Err == nil || !strings.Contains(check.Err.Error(), unrelated) {
		t.Errorf("error = %v, want the read error for %q", check.Err, unrelated)
	}
}

func TestCheckReportsUnreadableConventions(t *testing.T) {
	root, c := assemble(t)
	const dir = "agents/test/v1"
	const source = dir + "/bootstrap.md"
	const conventions = "modules/zodiac/v1/rules"
	writeFixture(t, root, source, "---\nconventions: "+conventions+"\nuses: [modules/zodiac/v1]\n---\n# Test\n\n[[missing]]\n")
	writeFixture(t, root, conventions, "# Rules\n")
	if err := os.Chmod(filepath.Join(root, conventions), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(filepath.Join(root, conventions)); err == nil {
		t.Skip("file permissions do not stop this user reading the file")
	}

	check := c.Check(dir)
	missing := Defect{Link: Link{Source: source, Text: "missing"}, Kind: Missing}
	if !reflect.DeepEqual(check.Defects, []Defect{missing}) {
		t.Errorf("defects = %+v, want %+v", check.Defects, missing)
	}
	if check.Err == nil || !strings.Contains(check.Err.Error(), conventions) {
		t.Errorf("error = %v, want the read error for %q", check.Err, conventions)
	}
}

func TestCheckAllReportsUnreadableEntryPointsAndCarriesOn(t *testing.T) {
	root, c := assemble(t)
	before := mustCheckAll(t, c)

	const pilot = "agents/pilot/v1"
	breakConventions(t, root, pilot)
	unreadable := map[string]string{
		pilot + "/bootstrap.md":             "conventions",
		"agents/aaa/v1/bootstrap.md":        "frontmatter",
		"agents/no-block/v1/bootstrap.md":   "missing frontmatter",
		"agents/empty-uses/v1/bootstrap.md": "conventions",
		"agents/linked/v1/bootstrap.md":     "symbolic link",
	}
	writeFixture(t, root, "agents/aaa/v1/bootstrap.md", "---\nuses: [\n---\n# Broken\n")
	writeFixture(t, root, "agents/no-block/v1/bootstrap.md", "# No frontmatter\n")
	writeFixture(t, root, "agents/empty-uses/v1/bootstrap.md", "---\nconventions: modules/zodiac/v1/zodiac.md\nuses: []\n---\n# Empty\n")
	writeFixture(t, root, "agents/linked/v1/note.md", "# Linked\n")
	if err := os.Symlink("note.md", filepath.Join(root, "agents/linked/v1/bootstrap.md")); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "modules/ferry/v1/bootstrap.md", "---\ntitle: starting the ferry\n---\n# Starting\n")

	after := mustCheckAll(t, c)
	for name, message := range unreadable {
		check := checkFor(t, after, name)
		if check.Err == nil || !strings.Contains(check.Err.Error(), message) || len(check.Defects) != 0 {
			t.Errorf("%s: check = %+v, want only an error containing %q", name, check, message)
		}
	}
	if alone := c.Check(pilot); alone.Err == nil {
		t.Errorf("%s was checked as clean", pilot)
	}

	// every other entry point answers as it did, and the file with no uses
	// is passed over.
	unaffected := func(checks []EntryCheck) []EntryCheck {
		return slices.DeleteFunc(checks, func(check EntryCheck) bool { return unreadable[check.Path] != "" })
	}
	if got, want := unaffected(after), unaffected(before); !reflect.DeepEqual(got, want) {
		t.Fatalf("other entry points = %+v, want %+v", got, want)
	}
}
