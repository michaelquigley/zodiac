package constellation

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNameOverridesUseTheRootReader(t *testing.T) {
	const given = "names/given.txt"
	for _, component := range []string{"names", given} {
		t.Run(component, func(t *testing.T) {
			root, c := assemble(t)
			outside := t.TempDir()
			writeFixture(t, outside, "given.txt", "marta\n")
			target := outside
			if component == given {
				target = filepath.Join(outside, "given.txt")
				if err := os.Mkdir(filepath.Join(root, "names"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(target, filepath.Join(root, component)); err != nil {
				t.Fatal(err)
			}
			const entry = "agents/design/v1"
			b, err := c.Bootstrap(entry, false)
			if b != nil || err == nil || !strings.Contains(err.Error(), "symbolic link") {
				t.Errorf("bootstrap = %+v, %v, want symbolic link fault", b, err)
			}
			if err := c.Check(entry).Err; err == nil || !strings.Contains(err.Error(), "symbolic link") {
				t.Errorf("check fault = %v, want symbolic link fault", err)
			}
		})
	}
}

func TestNameOverridesStayOutsideGuidance(t *testing.T) {
	root, c := assemble(t)
	writeFixture(t, root, "names/given.txt", "marta\n")
	writeFixture(t, root, "names/nouns.txt", "amber\nvale\n")
	// other files in names can still be used as guidance.
	writeFixture(t, root, "names/reading.md", "# Local reading rules\n")
	const valid = "agents/name-lists/v1"
	const invalid = "agents/name-lists/v2"
	writeFixture(t, root, valid+"/bootstrap.md",
		"---\nconventions: names/reading.md\nuses: [names]\n---\n# Reader\n")
	if b, err := c.Bootstrap(valid, false); err != nil || !strings.HasPrefix(b.Name, "marta-") {
		t.Fatalf("bootstrap with valid conventions = %+v, %v", b, err)
	}
	aliases := []string{"names/GIVEN.TXT", "names/NOUNS.TXT"}
	for _, alias := range aliases {
		// a hard link supplies the same identity on case-sensitive filesystems.
		path := filepath.Join(root, alias)
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			if err := os.Link(filepath.Join(root, strings.ToLower(alias)), path); err != nil {
				t.Fatal(err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
	}
	const local = "names/local.md"
	if err := os.Link(filepath.Join(root, "names/given.txt"), filepath.Join(root, local)); err != nil {
		t.Fatal(err)
	}
	if res, err := c.Follow(valid, "local", ""); err != nil || res.Note == nil || res.Note.Path != local {
		t.Fatalf("a distinct scoped note path = %+v, %v", res, err)
	}
	for _, list := range append([]string{"names/given.txt", "names/nouns.txt"}, aliases...) {
		writeFixture(t, root, invalid+"/bootstrap.md",
			"---\nconventions: "+list+"\nuses: [names]\n---\n# Reader\n")
		if b, err := c.Bootstrap(invalid, true); b != nil || err == nil || !strings.Contains(err.Error(), "is a name list") {
			t.Errorf("bootstrap with %s as conventions = %+v, %v", list, b, err)
		}
		if err := c.Check(invalid).Err; err == nil || !strings.Contains(err.Error(), "is a name list") {
			t.Errorf("check with %s as conventions = %v", list, err)
		}
		if res, err := c.Follow(valid, "reading", list); res.Note != nil || err == nil || !strings.Contains(err.Error(), "outside the scope") {
			t.Errorf("follow from %s = %+v, %v", list, res, err)
		}
	}
}

type brokenRandom struct{ err error }

func (r brokenRandom) Read([]byte) (int, error) { return 0, r.err }

func TestBootstrapDrawsOnlyAfterGuidanceCompletes(t *testing.T) {
	root, _ := assemble(t)
	failed := errors.New("random source failed")
	c, err := New(root, brokenRandom{failed})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	const entry = "agents/design/v1"
	if b, err := c.Bootstrap(entry, false); b != nil || !errors.Is(err, failed) {
		t.Errorf("bootstrap = %+v, %v, want random source fault", b, err)
	}
	if b, err := c.Bootstrap(entry, true); err != nil || b.Name != "" {
		t.Errorf("bootstrap for a named agent = %+v, %v", b, err)
	}
	if b, err := c.Bootstrap("agents/chandler/v1", false); err != nil || b.Name != "" || len(b.Defects) == 0 {
		t.Errorf("stopped bootstrap = %+v, %v", b, err)
	}
	if err := c.Check(entry).Err; err != nil {
		t.Errorf("check fault = %v", err)
	}
}
