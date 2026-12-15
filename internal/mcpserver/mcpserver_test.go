package mcpserver

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/michaelquigley/df/dd"
	"github.com/michaelquigley/zodiac/internal/answer"
	"github.com/michaelquigley/zodiac/internal/constellation"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const expectedDir = "../../tests/expected"

type readingCase struct {
	Entry     string
	Bootstrap string
	Links     []expectedLink
}

type expectedLink struct {
	In     string
	List   string
	Link   string
	Lands  string
	Defect string
}

// assemble builds the tree as tests/README.md describes, in a temporary
// directory: the fixtures, then the stock modules and agents on top.
func assemble(t *testing.T) string {
	t.Helper()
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

type zeroRandom struct{}

func (zeroRandom) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// dial starts one server on root and connects a client to it. the session
// stays open for the whole test, so every call in a test reaches the same
// running server.
func dial(t *testing.T, root string) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	server, err := New(func() (*constellation.Constellation, error) {
		return constellation.New(root, zeroRandom{})
	})
	if err != nil {
		t.Fatal(err)
	}
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = session.Close()
		_ = serverSession.Wait()
	})
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s %v: %v", name, args, err)
	}
	return res
}

// answerText is the text of an answer, which has to agree with its structured
// content.
func answerText(t *testing.T, name string, args map[string]any, res *mcp.CallToolResult) string {
	t.Helper()
	if res.IsError || len(res.Content) != 1 {
		t.Fatalf("%s %v: not an answer: %+v", name, args, res.Content)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	var fromText any
	if err := json.Unmarshal([]byte(text), &fromText); err != nil {
		t.Fatalf("%s %v: text is not JSON: %v", name, args, err)
	}
	structured, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var fromStructured any
	if err := json.Unmarshal(structured, &fromStructured); err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(fromText, fromStructured) {
		t.Fatalf("%s %v: structured content differs from text", name, args)
	}
	return text
}

func faultText(t *testing.T, name string, args map[string]any, res *mcp.CallToolResult) string {
	t.Helper()
	if !res.IsError || len(res.Content) != 1 || res.StructuredContent != nil {
		t.Fatalf("%s %v: want a fault, got %+v", name, args, res)
	}
	return res.Content[0].(*mcp.TextContent).Text
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func encode(t *testing.T, v any) string {
	t.Helper()
	raw, err := answer.JSON(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func decode[T any](t *testing.T, raw string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
	return v
}

type followView struct {
	Path   string
	Text   *string
	Defect *struct{ Defect string }
}

func TestToolsAreTheThreeVerbsAndEachNeedsAnEntryPoint(t *testing.T) {
	session := dial(t, assemble(t))
	list, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		schema := decode[struct{ Required []string }](t, mustMarshal(t, tool.InputSchema))
		if !slices.Contains(schema.Required, "entry") {
			t.Errorf("%s does not require entry: %v", tool.Name, schema.Required)
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not marked read-only", tool.Name)
		} else if tool.Annotations.IdempotentHint != (tool.Name != "bootstrap") {
			t.Errorf("%s has idempotent hint %t", tool.Name, tool.Annotations.IdempotentHint)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"bootstrap", "check", "follow"}) {
		t.Errorf("tools = %v", names)
	}
}

func mustMarshal(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// every tool, called through one running server for every case, gives the
// framework's answer in the shared JSON shape, and that answer is the one the
// expected file names.
func TestToolsGiveTheFrameworksAnswers(t *testing.T) {
	root := assemble(t)
	c, err := constellation.New(root, zeroRandom{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	session := dial(t, root)

	for _, expected := range readCases(t) {
		t.Run(expected.Entry, func(t *testing.T) {
			args := map[string]any{"entry": expected.Entry}
			got := answerText(t, "bootstrap", args, call(t, session, "bootstrap", args))
			b, err := c.Bootstrap(expected.Entry, false)
			if err != nil {
				t.Fatal(err)
			}
			if want := encode(t, answer.FromBootstrap(expected.Entry, b)); got != want {
				t.Errorf("bootstrap = %s\nwant %s", got, want)
			}
			if completes := decode[struct{ Completes bool }](t, got).Completes; completes != (expected.Bootstrap == "completes") {
				t.Errorf("completes = %v, want %s", completes, expected.Bootstrap)
			}

			got = answerText(t, "check", args, call(t, session, "check", args))
			if want := encode(t, answer.FromCheck([]constellation.EntryCheck{c.Check(expected.Entry)})); got != want {
				t.Errorf("check = %s\nwant %s", got, want)
			}
			checked := decode[struct {
				Entries []struct {
					Path    string
					Defects []struct{ In, Link, Defect string }
					Error   string
				}
			}](t, got)
			if len(checked.Entries) != 1 || checked.Entries[0].Path != expected.Entry+"/bootstrap.md" || checked.Entries[0].Error != "" {
				t.Fatalf("check = %s", got)
			}
			for _, row := range expected.Links {
				found := slices.ContainsFunc(checked.Entries[0].Defects, func(d struct{ In, Link, Defect string }) bool {
					return d.In == row.In && d.Link == row.Link && d.Defect == row.Defect
				})
				if found != (row.Defect != "") {
					t.Errorf("check: %+v reported = %v", row, found)
				}
			}

			for _, row := range expected.Links {
				calls := []map[string]any{{"entry": expected.Entry, "link": row.Link, "from": row.In}}
				if row.In == expected.Entry+"/bootstrap.md" {
					// left out, from defaults as it does on the command line.
					calls = append(calls, map[string]any{"entry": expected.Entry, "link": row.Link})
				}
				for _, args := range calls {
					got := answerText(t, "follow", args, call(t, session, "follow", args))
					from, _ := args["from"].(string)
					res, err := c.Follow(expected.Entry, row.Link, from)
					if err != nil {
						t.Fatal(err)
					}
					if want := encode(t, answer.FromFollow(expected.Entry, row.Link, res)); got != want {
						t.Errorf("follow %v = %s\nwant %s", args, got, want)
					}
					followed := decode[followView](t, got)
					switch {
					case row.Defect != "":
						if followed.Defect == nil || followed.Defect.Defect != row.Defect || followed.Text != nil {
							t.Errorf("follow %v = %s, want %s", args, got, row.Defect)
						}
					case followed.Defect != nil || followed.Path != row.Lands || followed.Text == nil:
						t.Errorf("follow %v = %s, want %s", args, got, row.Lands)
					}
				}
			}
		})
	}
}

// one running server answers each call in the scope that call names, however
// the calls alternate.
func TestOneServerAnswersEachCallInItsOwnScope(t *testing.T) {
	root := assemble(t)
	session := dial(t, root)
	for _, version := range []string{"v1", "v2", "v1", "v2", "v1"} {
		args := map[string]any{"entry": "agents/design/" + version, "link": "roadmap-management"}
		got := decode[followView](t, answerText(t, "follow", args, call(t, session, "follow", args)))
		want := "modules/ranger/" + version + "/roadmap-management.md"
		text, err := os.ReadFile(filepath.Join(root, want))
		if err != nil {
			t.Fatal(err)
		}
		if got.Path != want || got.Text == nil || *got.Text != string(text) {
			t.Errorf("design/%s: path %q, want %q and its text", version, got.Path, want)
		}
	}
}

// one running server reads the tree on every call, so an edit between two
// calls is in the second answer.
func TestOneServerReadsTheTreeOnEveryCall(t *testing.T) {
	root := assemble(t)
	session := dial(t, root)
	const note = "modules/ranger/v1/roadmap-management.md"
	follow := map[string]any{"entry": "agents/design/v1", "link": "roadmap-management"}
	bootstrap := map[string]any{"entry": "agents/deckhand/v1"}
	const loaded = "modules/lantern/v1/trimming.md"

	before := decode[followView](t, answerText(t, "follow", follow, call(t, session, "follow", follow)))
	if before.Text == nil || before.Path != note {
		t.Fatalf("before the edit: %+v", before)
	}
	if !strings.Contains(answerText(t, "bootstrap", bootstrap, call(t, session, "bootstrap", bootstrap)), "# Trimming") {
		t.Fatalf("bootstrap before the edit does not carry %s", loaded)
	}

	edited := *before.Text + "\nA line added between two calls.\n"
	writeFixture(t, root, note, edited)
	writeFixture(t, root, loaded, "# Trimming, edited\n")

	after := decode[followView](t, answerText(t, "follow", follow, call(t, session, "follow", follow)))
	if after.Text == nil || *after.Text != edited {
		t.Errorf("after the edit: %+v, want the edited text", after)
	}
	type loadedView struct{ Path, Text string }
	got := decode[struct {
		LoadNow []loadedView `json:"load_now"`
	}](t, answerText(t, "bootstrap", bootstrap, call(t, session, "bootstrap", bootstrap)))
	if !slices.Contains(got.LoadNow, loadedView{Path: loaded, Text: "# Trimming, edited\n"}) {
		t.Errorf("bootstrap after the edit = %+v", got.LoadNow)
	}
}

// a fault in the call or the host is an error result carrying the message the
// command line prints; a defect or an incomplete check is an answer.
func TestFaultsAreErrorResults(t *testing.T) {
	root := assemble(t)
	writeFixture(t, root, "agents/test/v1/bootstrap.md",
		"---\nconventions: modules/zodiac/v1/missing.md\nuses: [modules/zodiac/v1]\n---\n# Test\n")
	session := dial(t, root)

	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"bootstrap", map[string]any{"entry": "agents/nowhere/v1"}, "agents/nowhere/v1"},
		{"bootstrap", map[string]any{"entry": "agents/test/v1"}, "conventions"},
		{"bootstrap", map[string]any{}, "entry"},
		{"bootstrap", map[string]any{"entry": "agents/design/v1", "root": "/"}, "root"},
		{"bootstrap", map[string]any{"entry": 1}, "entry"},
		{"bootstrap", map[string]any{"entry": "agents/design/v1", "named": "true"}, "named"},
		{"follow", map[string]any{"entry": "agents/pilot/v1", "link": "tides-today", "from": "modules/tide/v1/tide-table.md"}, "outside the scope"},
		{"follow", map[string]any{"entry": "agents/design/v1"}, "link"},
		{"follow", map[string]any{"link": "conduct"}, "entry"},
		{"check", map[string]any{}, "entry"},
	} {
		got := faultText(t, tc.tool, tc.args, call(t, session, tc.tool, tc.args))
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s %v: %q does not mention %q", tc.tool, tc.args, got, tc.want)
		}
	}

	// an entry point that cannot be read is an incomplete check, reported as
	// data, as the command line reports it.
	for entry, want := range map[string]struct{ path, error string }{
		"agents/test/v1": {"agents/test/v1/bootstrap.md", "conventions"},
		"":               {"bootstrap.md", "invalid entry point path"},
	} {
		args := map[string]any{"entry": entry}
		got := decode[struct {
			Entries []struct{ Path, Error string }
		}](t, answerText(t, "check", args, call(t, session, "check", args)))
		if len(got.Entries) != 1 || got.Entries[0].Path != want.path || !strings.Contains(got.Entries[0].Error, want.error) {
			t.Errorf("check of %q = %+v", entry, got)
		}
	}

	// an empty link is the framework's to judge, and it is a missing link.
	args := map[string]any{"entry": "agents/design/v1", "link": ""}
	got := decode[followView](t, answerText(t, "follow", args, call(t, session, "follow", args)))
	if got.Defect == nil || got.Defect.Defect != "missing" {
		t.Errorf("follow of an empty link = %+v", got)
	}
}

// a root that is gone by the time of a call is a fault for that call, and the
// server answers again once it is back.
func TestEachCallOpensTheRoot(t *testing.T) {
	root := assemble(t)
	session := dial(t, root)
	args := map[string]any{"entry": "agents/design/v1"}
	answerText(t, "check", args, call(t, session, "check", args))

	moved := root + ".moved"
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	faultText(t, "check", args, call(t, session, "check", args))
	if err := os.Rename(moved, root); err != nil {
		t.Fatal(err)
	}
	answerText(t, "check", args, call(t, session, "check", args))
}
