package main

import (
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var writtenName = regexp.MustCompile(`^[a-z]{3,16}-[a-z]{3,16}-[a-z]{3,16}-[0-9a-f]{4}$`)

func assertName(t *testing.T, name string) []string {
	t.Helper()
	if !writtenName.MatchString(name) {
		t.Fatalf("invalid name %q", name)
	}
	words := strings.Split(name, "-")
	if words[1] == words[2] {
		t.Fatalf("name repeats a noun: %q", name)
	}
	return words
}

func TestBootstrapNamesOnAReadOnlyTree(t *testing.T) {
	root := assemble(t)
	// capture file bytes and paths as well, for a test run with privileges
	// that can write past the mode bits.
	snapshot := func(readOnly bool) map[string]string {
		t.Helper()
		tree := os.DirFS(root)
		contents := make(map[string]string)
		err := fs.WalkDir(tree, ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				contents[path] = "directory"
			} else {
				data, err := fs.ReadFile(tree, path)
				if err != nil {
					return err
				}
				contents[path] = string(data)
			}
			if !readOnly {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			full := filepath.Join(root, filepath.FromSlash(path))
			mode := info.Mode().Perm()
			t.Cleanup(func() {
				if err := os.Chmod(full, mode); err != nil {
					t.Error(err)
				}
			})
			return os.Chmod(full, mode&^0o222)
		})
		if err != nil {
			t.Fatal(err)
		}
		return contents
	}
	before := snapshot(true)

	out, stderr, status := zodiac(t, "bootstrap", "--root", root, "agents/design/v1")
	first, _, _ := strings.Cut(out, "\n")
	name, ok := strings.CutPrefix(first, "name: ")
	if status != exitClean || stderr != "" || !ok {
		t.Fatalf("status %d, first line %q, stderr %q", status, first, stderr)
	}
	assertName(t, name)
	after := snapshot(false)
	if !maps.Equal(before, after) {
		t.Fatal("bootstrap changed the tree")
	}
}

func TestBootstrapNameOverrides(t *testing.T) {
	root := assemble(t)
	const entry = "agents/design/v1"
	args := []string{"bootstrap", "--root", root, "--json", entry}
	const given = "alexandriamarina"
	writeFixture(t, root, "names/given.txt", "Mira\r\n  "+given+"  \r\n"+given+"\r\nnot a word\r\n")
	out, stderr, status := zodiac(t, args...)
	if status != exitClean || stderr != "" {
		t.Fatalf("status %d, stderr %q", status, stderr)
	}
	if words := assertName(t, decode[bootstrapView](t, out).Name); words[0] != given {
		t.Fatalf("name = %q, want the one usable given name", strings.Join(words, "-"))
	}

	writeFixture(t, root, "names/nouns.txt", "")
	const fault = `name list "names/nouns.txt" needs at least 2 distinct words of 3 to 16 lowercase ASCII letters`
	out, stderr, status = zodiac(t, args...)
	if status != exitFailure || out != "" || !strings.Contains(stderr, fault) {
		t.Fatalf("bad override: status %d, stdout %q, stderr %q", status, out, stderr)
	}
	for _, entries := range [][]string{nil, {entry}} {
		out, stderr, status = zodiac(t, append([]string{"check", "--root", root, "--json"}, entries...)...)
		if status != exitFailure || stderr != "" {
			t.Fatalf("check with %v: status %d, stderr %q", entries, status, stderr)
		}
		groups := decode[checkView](t, out).Entries
		found := false
		for _, group := range groups {
			if group.Path == entry+"/bootstrap.md" && group.Error == fault {
				found = true
			}
		}
		if !found {
			t.Fatalf("check with %v did not report bad override: %s", entries, out)
		}
	}

	out, stderr, status = zodiac(t, append(args, "--named")...)
	_, hasName := decode[map[string]json.RawMessage](t, out)["name"]
	if status != exitClean || stderr != "" || hasName || !decode[bootstrapView](t, out).Completes {
		t.Fatalf("already named: status %d, stdout %s, stderr %q", status, out, stderr)
	}
}

// TestBootstrapProcess lets the simultaneous-process test use the normal CLI
// path and the system random source without building a separate executable.
func TestBootstrapProcess(t *testing.T) {
	if args := slices.Index(os.Args, "--"); args >= 0 {
		os.Exit(run(context.Background(), os.Args[args+1:], os.Stdin, os.Stdout, os.Stderr, nil))
	}
}

func TestSimultaneousBootstrapsVarySuffixesForTheSameChord(t *testing.T) {
	root := assemble(t)
	writeFixture(t, root, "names/given.txt", "thomas\n")
	writeFixture(t, root, "names/nouns.txt", "amber\nvale\n")
	const processes = 8
	type result struct {
		output []byte
		err    error
	}
	results := make(chan result, processes)
	start := make(chan struct{})
	for range processes {
		go func() {
			<-start
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestBootstrapProcess$", "--",
				"bootstrap", "--root", root, "--json", "agents/design/v1")
			raw, err := cmd.CombinedOutput()
			results <- result{raw, err}
		}()
	}
	close(start)
	suffixByChord := make(map[string]string)
	differentSuffix := false
	for range processes {
		got := <-results
		if got.err != nil {
			t.Fatalf("bootstrap process: %v: %s", got.err, got.output)
		}
		name := decode[bootstrapView](t, string(got.output)).Name
		words := assertName(t, name)
		if words[0] != "thomas" || (words[1] != "amber" || words[2] != "vale") && (words[1] != "vale" || words[2] != "amber") {
			t.Fatalf("name %q did not come from both overrides", name)
		}
		chord, suffix := strings.Join(words[:3], "-"), words[3]
		if prior, ok := suffixByChord[chord]; ok && prior != suffix {
			differentSuffix = true
		}
		suffixByChord[chord] = suffix
	}
	// with two nouns there are still two possible orders. multiple
	// same-chord draws let legal suffix collisions occur without a flaky test.
	if !differentSuffix {
		t.Fatalf("no processes with the same chord drew different suffixes: %v", suffixByChord)
	}
}
