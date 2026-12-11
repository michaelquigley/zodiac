# The reading core: work order

## What this is

This is the plan for building the slice specified in [reading-core.md](reading-core.md). The specification says what the slice does and why. This document says how it is built: the layout of the code, the shape of the test data, and the stages in the order they are to be built.

There is no code in this repository yet, so the plan is grounded in two things: the conventions of terminus, mercurius, and ranger, which the specification says to follow, and the fixtures that already exist under `tests/`.

The rule the code implements is the stock note `reference/modules/zodiac/v1/zodiac.md`. Where this document and that note seem to disagree, the note is right and this document has a defect.

## Layout

The module path is `github.com/michaelquigley/zodiac`, and the layout follows terminus.

| Path | What it holds |
| --- | --- |
| `cmd/zodiac/` | The cobra commands: `bootstrap`, `follow`, `check`, `serve`, and the version command from `push/build`. Logging through `df/dl`. |
| `internal/config/` | Where the root comes from: the `--root` flag, then `ZODIAC_ROOT`, then `~/.config/zodiac/config.yaml` read with `df/dd`. No project-level file. |
| `internal/constellation/` | The framework: reading an entry point, finding links, resolving them, assembling a bootstrap, and checking. Everything else calls this and holds no rule of its own. |
| `internal/mcpserver/` | The stdio server and its three tools, on the Go MCP SDK. |
| `Makefile` | `build`, `test`, and `clean`, as in terminus. `make test` runs the tests and `go vet`. |

Beyond the house recipe the framework has one dependency, `github.com/yuin/goldmark`, for the structure of a markdown note. Several sibling projects already use it.

The framework is one package to begin with. It is cut into files by job (entry point, links, resolution, bootstrap, check), not into packages, because the pieces share the same few types and nothing outside this repository imports them yet.

## The framework's types

These are named here so the stages can refer to them. Their exact fields are the implementer's to settle.

- **Constellation.** A root directory. Everything is read through it, and it refuses any path that leaves the root.
- **Entry point.** Parsed from a `bootstrap.md`: the `conventions` path, the `uses` list, the body, the link that begins each item under "Load now" and "Load when" with the text that follows it, and the links in its prose. A link later in a list item counts as prose.
- **Link.** The text inside the brackets, split into a path ending and an optional heading, with the file it was written in.
- **Resolution.** The result of resolving one link: the note it lands on, or a defect. For a section, the heading it starts at and where it stops.
- **Defect.** The file the link is written in, the link, whether it is missing or ambiguous, and the candidates. For a section link whose note was found, it also carries that note, and the candidates for a repeated heading are the note's path with each heading's line. A defect is a value that is returned. It is never a Go error.

## Reading the tree

Six details that the fixtures will exercise and the rule fixes:

- **A note is a file ending in `.md`** under a module's directory, at any depth. Its path from the root, with `.md` removed, is what a link is matched against, on whole segments and exactly.
- **The structure of a note comes from goldmark, not from a hand-written scanner.** Each note is parsed once per call, and the parse is asked three things: where the code is (inline spans, fenced blocks, and indented blocks), where the headings are and at what level, and where each list item begins and ends. The framework's own work starts there: it finds opening and closing link brackets outside code on the same line, takes the target from the source between them (including any inline code), decides where a section ends, and takes the description of a listed link from its list item. What counts as code or as a heading is whatever standard markdown says, which is also what a reader by hand assumes.
- **Text is always sliced from the file by position.** The parse supplies positions and nothing else. Whatever is returned, a whole note, a section, or a description, is the author's bytes cut from the source, never text rebuilt from the parsed tree.
- **A section runs from its heading to the next heading of the same level or higher, or to the end of the note.** Headings come from the parse, so a line such as `#tag`, or a `#` line inside code, is not one.
- **A `uses` entry is an explicit path, and it is checked when an entry point is read.** Each entry has to be a relative path from the root with no `..`, naming an existing directory that is not a symbolic link and is not the root itself. No entry may sit inside another, and none may appear twice, because a note's module is the `uses` entry its path sits under and that has to be one entry. Nothing requires the name `modules/` or a fixed depth: the layout is the operator's, and the software cannot tell a version directory from any other. A bad entry is an error in the entry point, not a link defect.
- **Own module first.** The module of a note is the `uses` entry its path sits under. A link is tried there, and only when nothing matches is it tried across every module in `uses`. A link written in the entry point starts across every module.

## The test data

Each file under `tests/expected/` gets its answers as frontmatter, in the shape below, and loses its table. The prose stays.

```yaml
---
entry: agents/harbormaster/v1
bootstrap: completes        # or: stops
links:
  - in: agents/harbormaster/v1/bootstrap.md
    list: load-now          # load-now or load-when; left out for a link in the entry point's prose or inside a note
    link: arrivals
    lands: modules/harbor/v1/arrivals.md
  - in: modules/harbor/v1/arrivals.md
    link: setup
    defect: ambiguous       # or: missing
    candidates:
      - modules/ferry/v1/setup.md
      - modules/lantern/v1/setup.md
---
```

A link to a section adds where the section starts and stops:

```yaml
  - in: modules/lantern/v1/lighting.md
    link: setup#Filling
    lands: modules/lantern/v1/setup.md
    section:
      from: "## Filling"
      until: "## Lighting"   # left out when the section runs to the end of the note
```

A defect in a section link names the note that was found. A repeated heading lists each occurrence by line:

```yaml
  - in: modules/lantern/v1/lighting.md
    link: setup#Dousing
    defect: missing
    note: modules/lantern/v1/setup.md     # the note was found; the heading was not
  - in: modules/lantern/v1/lighting.md
    link: "faults#What to do"
    defect: ambiguous
    note: modules/lantern/v1/faults.md
    candidates:
      - modules/lantern/v1/faults.md:7
      - modules/lantern/v1/faults.md:15
```

A test helper assembles the tree the way `tests/README.md` describes, into a temporary directory: the fixtures, then the stock modules and agents on top. Every test that resolves anything runs against that assembled tree, so the tests exercise the stock zodiac module that ships.

## Stages

Each stage is built, brought through code review, and accepted before the next begins.

### Stage 1: the resolver, against the cases

Set up the module, the `Makefile`, and the framework package. Convert the fifteen expected files to the data shape above. Build entry-point reading, link finding, and resolution, including sections.

It is done when:

- A test walks all fifteen cases. For each source file an expected file names, it first finds the links in that file's text and compares them, and the list each one is in, with the expected rows, so a link that vanished from a fixture or moved between lists fails the test. Then, for every link listed, the resolver gives the expected result: the note, the section bounds, or the defect with its candidates in order.
- A separate test covers code and structure that no case in the tree exercises. A link and a heading inside a fenced block do not count, and a real link and a real heading after it do. The same holds for a fence opened on a list-item line and for a fence indented inside a list item. A line beginning `#tag` inside a section does not end it. A listed link's description includes a fenced block that belongs to its list item and a second line that continues the item's paragraph without indentation.
- In the assembled test copy, put ``- [[setup#Running `make test`]] before editing. See also [[troubleshooting]].`` under "Load now" and give the setup note a matching heading. Read the entry point and resolve its first link. The first link is the load item and resolves to that exact section, including its authored heading. The troubleshooting link is prose.
- A bad `uses` list is an error. Test entry points cover an entry that names no directory, one that leaves the root with `..`, a duplicate, and one entry inside another, such as `modules` beside `modules/lantern/v1`. An entry at a different depth, such as a module grouped one level deeper, is accepted.
- A source file outside the named scope is refused. Resolving a link for `agents/pilot/v1` as written in `modules/tide/v1/tide-table.md`, which exists in the tree and is not in that entry point's `uses`, is an error and not an answer. So is `agents/implementation/v1.local/bootstrap.md` as a source when the named entry point is `agents/implementation/v1`: the two paths begin the same way, and scope is decided on whole directory names, not on the start of a path.

### Stage 2: bootstrap and check

Build the two operations that sit on the resolver.

`bootstrap` returns, in order: the conventions note, the entry point's text, each "Load now" note, and the "Load when" list with what each link resolves to. Each piece of text comes with the path from the root of the file it was read from, and `follow` returns the same for the note it lands on. Where a "Load now" link names a section, only that section's text is returned. A "Load when" note is opened to confirm a named heading and none of its text is returned. A defect under "Load now" fails it and names every such defect. A defect in any other link in the entry point, under "Load when" or in the prose, is returned with it as a warning.

`check` resolves every link in an entry point and in every note of every module it uses, and returns the defects. With no entry point named, which only the command line allows, it looks at every `bootstrap.md` under the root. A file whose frontmatter cannot be read is reported as an error under its path, and the sweep carries on. A file is passed over only when its frontmatter reads cleanly and declares no `uses`. Its result is grouped by entry point, each with its own list of defects, so a sweep of the whole root never mixes one agent's answers with another's. An entry point that cannot be read is reported in its group as an error, and the sweep carries on. That covers a `conventions` path that names no file or lies outside the entry point's modules, which reading an entry point always checks.

It is done when all of these hold.

For `bootstrap`:

- The expected `bootstrap` field holds for all fifteen cases, and the two chandler cases fail and warn as the specification says.
- For the deckhand, the paths it returns are, in order: the conventions note, the entry point, the lantern's trimming note, and the ferry's crossing note.
- The two note paths from that answer, given back to the resolver as the source of `[[setup]]`, give the lantern's note for one and the ferry's for the other.
- The lamplighter case returns exactly its one loaded section, says where its listed "Lighting" section lands without returning any of that section's text, and warns about its missing heading.
- A test entry point with a broken link in its prose, and a second broken link in the text of a "Load now" item, bootstraps with both defects as warnings and loads neither.
- A test entry point whose `conventions` path names no file fails.

For `check`:

- Over the assembled tree it reports every defect the expected files list, and no defect in the stock set.
- It reaches notes a reader would never load. `[[v1/setup]]` in `modules/harbor/v1/departures.md` is reported as ambiguous under `agents/dispatcher/v1` and as missing under `agents/lampkeeper/v2`, which uses the harbor module and never loads that note.
- It reads notes below the top of a module. The test adds a broken link to `modules/almanac/v1/tables/moon.md` in its temporary copy of the tree, not in the fixture, and that defect is reported under `agents/navigator/v1` and under no entry point that does not use the almanac.
- An entry point whose `conventions` path names no file is reported as an error and not as clean.
- A `bootstrap.md` with broken frontmatter is reported by the whole-root sweep as an error under its path, and the rest of the sweep completes.

### Stage 3: the command line

Build `cmd/zodiac` and `internal/config`. `zodiac bootstrap <entry>`, `zodiac follow <entry> <link> --from <file>`, and `zodiac check [<entry>...]` print for a person by default and print JSON with `--json`. When `--from` is left out, the link is taken as written in the entry point itself.

It is done when each command gives the same answers as the framework for the cases, the root is found in the specified order, and the command stops with a clear message when no root is named.

### Stage 4: the server

Build `internal/mcpserver` and `zodiac serve`. The three tools take the entry point on every call, `check` included, and return the same results as the command line's JSON. The server holds nothing between calls.

Write `docs/current/` for the first time, describing what is built, and add a `CHANGELOG.md` in the form terminus uses. Update the README's status.

It is done when a test drives each tool through the server against the assembled tree and gets the framework's answers, and two more tests hold on one running server. The first alternates calls between `agents/design/v1` and `agents/design/v2` and gets each one's own answer for `roadmap-management` every time. The second edits a note in the assembled tree between two calls and sees the new text on the second, which a server that cached its reads would fail.

## Hazards

- **The path edge.** The specification's one contract is that nothing outside the named entry point's scope is returned. Every read goes through the constellation type, which rejects a path with `..` in it or one that resolves outside the root. A symbolic link is not followed. Whether a path is inside a directory is decided on whole segments, because a local copy such as `v1.local` sits beside `v1` with a name that begins the same way.
- **Three statements of one rule.** The stock note, the expected files, and this code have to agree. A test that fails after a change to the note is doing its job.
- **Candidate order.** Candidates for an ambiguous link are returned sorted by path, so results are stable across filesystems. Candidates for a repeated heading share a path and are ordered by line number, as numbers and not as text, so line 7 comes before line 15.
- **Frontmatter is tolerant.** An entry point may carry fields the framework does not know. They are ignored, not rejected.
- **The fixtures carry defects on purpose.** `check` over the test tree is supposed to find them. Do not repair a fixture to make a test pass.

## Before stage 1 is reviewed

Each stage is reviewed with terminus, and its criteria live in the canon, not in this repository. This project has no rubric yet. The first one is built by the operator and the design agent together, before stage 1 goes to review.

## Planning choices

These were made in this document and accepted by Michael.

- **The framework stays under `internal/` for this slice.** The design says tools, extensions, and agents build on one framework, which points at an importable package. Keeping it internal until something outside this repository needs it avoids fixing an interface before it has been used.
- **Exit status.** `check` and `follow` exit 0 when there is no defect, 1 when there is one, and 2 when the software itself failed. `bootstrap` exits 1 when a "Load now" defect stops it.
- **Symbolic links are not followed at all**, inside the root or out of it, as ranger's second convention does.
- **Four stages, in this order.** Folding the command line and the server into one stage was the alternative, and it was not taken.
