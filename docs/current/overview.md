# zodiac: current behavior

zodiac reads a constellation. What is built is the reading core: one binary, `zodiac`, with three verbs, `bootstrap`, `follow`, and `check`, offered on the command line and as tools on an MCP server over stdio. Both interfaces call the same framework in `internal/constellation` and return the same JSON.

zodiac is read-only. A completed bootstrap draws a name for a new agent. The [design](../future/zodiac.md) describes writing, the constellation’s journal, the steward, and search.

The [stock zodiac note](../../reference/modules/zodiac/v1/zodiac.md) gives the rule for reading a constellation. This guide describes how the software applies it.

## Installing

`make build` runs `go install ./...` and puts `zodiac` in `$GOBIN` (or `~/go/bin`). `zodiac version` prints the build. `make test` runs the tests and `go vet`.

## The root

`bootstrap`, `follow`, `check`, and `serve` find the constellation's root in this order and stop at the first that names one:

1. the `--root` flag;
2. the `ZODIAC_ROOT` environment variable;
3. `root` in `~/.config/zodiac/config.yaml`.

```yaml
root: ~/constellation
```

An empty value names nothing. Only the configuration file expands `~`, and a relative `root` there is taken from the file's directory. When none names a root, the command stops with `no constellation root: pass --root, set ZODIAC_ROOT, or set root in ~/.config/zodiac/config.yaml` and exits 2. `version` needs no root.

There is no project-level configuration file. A project repository does not say where the constellation is.

The root path must not contain a `..` segment or a symbolic link. Inside the root, nothing is read through a symbolic link, and a path that leaves the root is refused.

## Paths

Every path given to zodiac and every path it returns is written from the root with forward slashes, such as `agents/design/v1` or `modules/lantern/v1/setup.md`.

- An **entry point** is named by its directory. Its file is `bootstrap.md` in that directory.
- A **link** is the text inside the double brackets, as written, with any `#heading`: `setup`, `v1/setup`, `setup#Filling`.
- The **source** of a link is the file it is written in. `follow` needs it because a link written inside a module is tried in that module first.

## The verbs

### bootstrap

`bootstrap` assembles what an entry point loads, in reading order: the conventions note named by the entry point's `conventions` field, the entry point's own text, each "Load now" note or section, and the "Load when" list with where each link lands. Every piece of text is the author's bytes with the path of the file it came from. A "Load now" link to a section returns that section and nothing else of the note.

A "Load when" link is resolved without returning its note. The note is opened only to confirm a named heading.

A defect under "Load now" stops the bootstrap. The answer then names every such defect and returns no guidance. Any other defect in the entry point, under "Load when" or in its prose, is returned as a warning and the bootstrap completes. Links inside the loaded notes are not followed.

### Names

A completed bootstrap draws a name such as `thomas-amber-vale-3f9a`. The first word is a given name, followed by two distinct nouns and four lowercase hex digits. The draw uses the operating system's random source, so a collision is possible. Use the given name in conversation and the full written name when signing. zodiac records nothing when it draws a name.

If the agent already has a name, pass `--named` on the command line or `"named": true` to the server. The agent keeps its existing name, even if it bootstraps without the flag and receives another. An agent that loses its name in compaction can take the new one and say so. A persistent agent is named by hand. A reader working from files alone receives no name.

The default lists are embedded in the binary. To replace either one for a constellation, put `names/given.txt` or `names/nouns.txt` at the root. Each file replaces only the corresponding list. Put one word on a line, using three to sixteen lowercase ASCII letters. Surrounding whitespace is ignored. Only distinct usable words count. A given-name list needs at least one, and a noun list needs at least two. These files supply naming data across the constellation and cannot serve as a conventions note or a link source.

An unreadable or unusable override is a fault and a first bootstrap returns no guidance. A stopped bootstrap returns its defects without drawing a name. A bootstrap for an already named agent skips the lists, even if an override is faulty.

### follow

`follow` returns the note or section a link lands on in the named entry point's scope, or the link's defect. The source defaults to the entry point's `bootstrap.md`, on the command line and on the server alike. To follow a link inside a returned note, pass that note’s `path` as `--from` on the command line or `from` on the server. The source must be in the entry point’s own directory or a module in its `uses`. A source outside that scope is a fault.

### check

`check` resolves every link in an entry point and in every note of every module it uses, including notes no bootstrap would load, and reports each defect under the entry point it was found for. It also reads the conventions note and validates the name lists without drawing a name. A check that meets a read fault stops there, keeps the defects it had already confirmed, and reports the fault as that entry point's `error`.

Only the command line can check the whole root. `zodiac check` with no entry point named looks at every `bootstrap.md` under the root, in path order. A file is passed over only when its frontmatter reads cleanly and has no `uses` key. Any other file is checked, and one that cannot be read as an entry point, such as a file with no frontmatter, an empty `uses` list, or a symbolic link in its place, is reported as an error under its path. The sweep carries on either way.

## The command line

```sh
zodiac bootstrap <entry> [--named] [--json]
zodiac follow <entry> <link> [--from <file>] [--json]
zodiac check [<entry>...] [--json]
zodiac serve
zodiac version
```

`--root` and `--verbose` are accepted by every command. `bootstrap`, `follow`, and `check` print for a person by default and print the JSON answer with `--json`. `bootstrap` prints a drawn name first in human-readable output. `serve` has no `--json`. Its stdout carries only the protocol.

| Exit | `bootstrap` | `follow` | `check` |
| --- | --- | --- | --- |
| 0 | completes | lands | no defect |
| 1 | a "Load now" defect stopped it | the link is a defect | a completed check found a defect |
| 2 | fault | fault | fault, or any entry point could not be checked completely |

A fault is printed on stderr as `zodiac: <message>`: no root, an entry point that cannot be read, a bad `uses` list, a `conventions` path that names no file in the entry point's modules, an unusable name list, a source outside scope, or an answer that could not be written. The one exception is `check`, which prints an incomplete check as part of its answer under the entry point it belongs to and does not repeat it on stderr.

## The server

`zodiac serve` runs an MCP server on stdin and stdout. stdout carries only the protocol; logging, including `--verbose`, goes to stderr.

The server finds its root as every other command does, once, when it starts, and stops with exit 2 if there is none or it cannot be opened. After that it keeps nothing between calls. Each tool call names its entry point, opens the root afresh, and reads the tree, so an edit to a note shows in the next answer and a restarted server loses nothing. The server does not police which entry point a caller names.

### Starting it from an MCP client

Register `zodiac serve` as a stdio server. With the root in the configuration file or in `ZODIAC_ROOT`, no argument is needed. With Claude Code:

```sh
claude mcp add zodiac -- zodiac serve --root /path/to/constellation
```

In a client that takes a JSON server list:

```json
{
  "mcpServers": {
    "zodiac": {
      "command": "zodiac",
      "args": ["serve", "--root", "/path/to/constellation"]
    }
  }
}
```

To start the stock design agent, call `bootstrap` with `{"entry": "agents/design/v1"}`. Each call names the entry point it should use. Two agents can share a server and work from different entry points.

Keep stdin open until the client receives the answers it is waiting for. Closing it while a call is in flight can drop the answer and cause `serve` to exit 2 with `server is closing: EOF`.

### Tools

| Tool | Arguments | Answer |
| --- | --- | --- |
| `bootstrap` | `entry` and `named` (optional boolean) | the bootstrap |
| `follow` | `entry`, `link`, and `from` (optional) | the note or section, or the defect |
| `check` | `entry` | one group, for that entry point |

`entry` is required on every call, `check` included. Arguments the schema does not name are refused. All three tools are marked read-only. `bootstrap` can draw a fresh name on each call, so it is marked non-idempotent.

An answer's text content is the JSON the command line prints with `--json`, without the trailing newline, and its structured content is the same object. A defect, a stopped bootstrap, and an incomplete check are answers. A fault is an error result (`isError`) whose text is the message the command line prints after `zodiac: `.

## The answers

Keys are sorted. A path is from the root, and a text is the author's bytes.

A defect carries the file the link is written in (`in`), the link, and the kind, `missing` or `ambiguous`. For an ambiguous link, `candidates` lists each note it could mean, sorted by path. A defect in a section link whose note was found also carries `note`, and the candidates for a repeated heading are that note with the `line` of each heading, in line order:

```json
{
  "candidates": [
    { "line": 7, "path": "modules/lantern/v1/faults.md" },
    { "line": 15, "path": "modules/lantern/v1/faults.md" }
  ],
  "defect": "ambiguous",
  "in": "modules/lantern/v1/lighting.md",
  "link": "faults#What to do",
  "note": "modules/lantern/v1/faults.md"
}
```

A section is described by the heading it starts at and the heading it stops before, each with its authored text and line. `until` is left out when the section runs to the end of the note.

**bootstrap.** `entry`, `completes`, `defects` (every "Load now" defect), and `warnings` (every other defect in the entry point). When it completes, it also carries `conventions` and `entry_point`, each a `path` and `text`; `load_now`, each with its `link`, `path`, `text`, and a `section` when the link names one; and `load_when`, each with its `link`, its authored `description`, and either the `path` (with any `section`) it lands on or its `defect`. When it stops, those four keys are absent. `name` is present only when the bootstrap completed and drew a name.

**follow.** `entry`, `link`, and either `path`, `text`, and any `section`, or `defect`:

```json
{
  "entry": "agents/lamplighter/v1",
  "link": "setup#Filling",
  "path": "modules/lantern/v1/setup.md",
  "section": {
    "from": { "line": 7, "text": "## Filling" },
    "until": { "line": 15, "text": "## Lighting" }
  },
  "text": "## Filling\n\n..."
}
```

**check.** `entries`, one group per entry point, each with its `path` (the entry point's `bootstrap.md`), its `defects`, and an `error` when the check could not be completed. The server's `check` always returns one group.

## What the software decides

The stock note is written for a reader by hand. These are the places the software is definite where a reader by hand is not asked to be:

- **Code.** Brackets in an inline code span or a code block, fenced or indented, are literal. A link opens and closes outside code on the same line. A heading inside a section link keeps its inline code, including the backticks. There is no escape syntax. zodiac uses goldmark to identify code, headings, and list items.
- **Lists.** The first link in a "Load now" or "Load when" item is what the item lists. A later link in the same item is prose.
- **Conventions.** An entry point names its conventions note in a `conventions` field beside `uses`. It has to name a file inside a module the entry point uses, and that is checked whenever the entry point is read.
- **`uses`.** Each entry is a relative path from the root with no `..`, naming a directory that is not a symbolic link and not the root. No entry may repeat or sit inside another. Any depth is accepted. A bad entry is a fault in the entry point, not a link defect.
- **Scope.** Whether a path is inside a directory is decided on whole path segments, so `agents/implementation/v1.local` is not inside `agents/implementation/v1`.
- **Order.** Candidates are sorted by path, and heading candidates by line number.
- **Frontmatter.** Fields the framework does not know are ignored.

## Tests

The tests run against the testing constellation assembled as [tests/README.md](../../tests/README.md) describes: the fixtures under `tests/constellation/`, then the stock modules and agents from `reference/` on top, in a temporary directory. Every case under `tests/expected/` is checked through the framework, the command line, and the server. The server's tests hold one server running across calls, to show that each call is answered in its own entry point's scope and that an edit between two calls is in the second answer.
