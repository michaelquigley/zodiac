package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/michaelquigley/zodiac/internal/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// syncBuffer collects stderr while the server runs in another goroutine.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// serve runs `zodiac serve` with args on pipes and connects a client to its
// stdin and stdout, so every byte the command writes to stdout has to be
// protocol. finish ends the session and returns the exit status and stderr.
func serve(t *testing.T, random io.Reader, args ...string) (session *mcp.ClientSession, finish func() (int, string)) {
	t.Helper()
	clientIn, serverOut := io.Pipe()
	serverIn, clientOut := io.Pipe()
	stderr := &syncBuffer{}
	done := make(chan int, 1)
	go func() {
		status := run(context.Background(), append([]string{"serve"}, args...), serverIn, serverOut, stderr, random)
		_ = serverOut.Close()
		done <- status
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	session, err := client.Connect(context.Background(), &mcp.IOTransport{Reader: clientIn, Writer: clientOut}, nil)
	if err != nil {
		t.Fatalf("connect: %v (stderr %q)", err, stderr.String())
	}
	return session, func() (int, string) {
		_ = session.Close()
		return <-done, stderr.String()
	}
}

func callText(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s %v: %v", name, args, err)
	}
	if len(res.Content) != 1 {
		t.Fatalf("%s %v: content %+v", name, args, res.Content)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

type zeroRandom struct{}

func (zeroRandom) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// each tool, through `zodiac serve`, answers with the bytes `--json` prints,
// less the newline, for every case.
func TestServeMatchesTheCommandLine(t *testing.T) {
	root := assemble(t)
	t.Setenv(config.EnvRoot, root)
	session, finish := serve(t, zeroRandom{})

	same := func(name string, args map[string]any, cli ...string) {
		t.Helper()
		got, isError := callText(t, session, name, args)
		var stdout, stderr bytes.Buffer
		run(context.Background(), append([]string{name, "--json"}, cli...), strings.NewReader(""), &stdout, &stderr, zeroRandom{})
		if isError || stderr.Len() != 0 || got+"\n" != stdout.String() {
			t.Errorf("%s %v = %s\nthe command line printed stdout %s, stderr %s", name, args, got, &stdout, &stderr)
		}
	}
	entry := "agents/design/v1"
	same("bootstrap", map[string]any{"entry": entry, "named": true}, entry, "--named")
	for _, expected := range readCases(t) {
		same("bootstrap", map[string]any{"entry": expected.Entry}, expected.Entry)
		same("check", map[string]any{"entry": expected.Entry}, expected.Entry)
		for _, row := range expected.Links {
			same("follow", map[string]any{"entry": expected.Entry, "link": row.Link, "from": row.In},
				expected.Entry, row.Link, "--from", row.In)
			if row.In == expected.Entry+"/bootstrap.md" {
				same("follow", map[string]any{"entry": expected.Entry, "link": row.Link}, expected.Entry, row.Link)
			}
		}
	}

	// a fault carries the message the command line prints on stderr.
	got, isError := callText(t, session, "follow", map[string]any{
		"entry": "agents/pilot/v1", "link": "tides-today", "from": "modules/tide/v1/tide-table.md"})
	_, stderr, _ := zodiac(t, "follow", "agents/pilot/v1", "tides-today", "--from", "modules/tide/v1/tide-table.md")
	if !isError || "zodiac: "+got+"\n" != stderr {
		t.Errorf("fault = %q, the command line printed %q", got, stderr)
	}

	// so does a root that is gone by the time of a call, naming where the
	// root came from.
	moved := root + ".moved"
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	got, isError = callText(t, session, "check", map[string]any{"entry": "agents/design/v1"})
	_, stderr, _ = zodiac(t, "check", "agents/design/v1")
	if !isError || "zodiac: "+got+"\n" != stderr || !strings.Contains(got, config.EnvRoot) {
		t.Errorf("fault = %q, the command line printed %q", got, stderr)
	}
	if err := os.Rename(moved, root); err != nil {
		t.Fatal(err)
	}

	if status, stderr := finish(); status != exitClean || stderr != "" {
		t.Errorf("serve ended with status %d, stderr %q", status, stderr)
	}
}

// the server finds its root as every other command does, and stops before it
// answers anything when there is none.
func TestServeNeedsARoot(t *testing.T) {
	assemble(t)
	var out, errOut bytes.Buffer
	status := run(context.Background(), []string{"serve"}, strings.NewReader(""), &out, &errOut, nil)
	if status != exitFailure || out.Len() != 0 || errOut.String() != "zodiac: "+config.ErrNoRoot.Error()+"\n" {
		t.Errorf("status %d, stdout %q, stderr %q", status, out.String(), errOut.String())
	}

	status = run(context.Background(), []string{"serve", "--root", t.TempDir() + "/no-constellation"}, strings.NewReader(""), &out, &errOut, nil)
	if status != exitFailure || out.Len() != 0 || !strings.Contains(errOut.String(), "no-constellation") {
		t.Errorf("status %d, stdout %q, stderr %q", status, out.String(), errOut.String())
	}
}

// --verbose logging goes to stderr and leaves stdout to the protocol.
func TestServeLogsOnStderr(t *testing.T) {
	root := assemble(t)
	session, finish := serve(t, nil, "--root", root, "--verbose")
	if _, isError := callText(t, session, "check", map[string]any{"entry": "agents/design/v1"}); isError {
		t.Fatal("check failed")
	}
	if status, stderr := finish(); status != exitClean || !strings.Contains(stderr, root) {
		t.Errorf("serve ended with status %d, stderr %q", status, stderr)
	}
}
