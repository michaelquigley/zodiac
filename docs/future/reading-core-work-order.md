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

The framework is one package to begin with. It is cut into files by job (entry point, links, resolution, bootstrap, check), not into packages, because the pieces share the same few types and nothing outside this repository imports them yet.

## The framework's types

These are named here so the stages can refer to them. Their exact fields are the implementer's to settle.

- **Constellation.** A root directory. Everything is read through it, and it refuses any path that leaves the root.
- **Entry point.** Parsed from a `bootstrap.md`: the `conventions` path, the `uses` list, the body, and the links under "Load now" and "Load when" with the text that follows each.
- **Link.** The text inside the brackets, split into a path ending and an optional heading, with the file it was written in.
- **Resolution.** The result of resolving one link: the note it lands on, or a defect. For a section, the heading it starts at and where it stops.
- **Defect.** The file the link is written in, the link, whether it is missing or ambiguous, and the candidates. A defect is a value that is returned. It is never a Go error.

## Reading the tree

Four details that the fixtures will exercise and the rule fixes:

- **A note is a file ending in `.md`** under a module's directory, at any depth. Its path from the root, with `.md` removed, is what a link is matched against, on whole segments and exactly.
- **Links are found by scanning the text**, not with a single pattern, because text inside an inline code span or a fenced code block is not a link. The scanner tracks whether it is inside a fence or a span and skips both.
- **A heading is a line that starts with `#` outside a fenced code block.** A section runs to the next heading of the same level or higher, or to the end of the note.
- **Own module first.** The module of a note is the `uses` entry its path sits under. A link is tried there, and only when nothing matches is it tried across every module in `uses`. A link written in the entry point starts across every module.

## The test data

Each file under `tests/expected/` gets its answers as frontmatter, in the shape below, and loses its table. The prose stays.

```yaml
---
entry: agents/harbormaster/v1
bootstrap: completes        # or: stops
links:
  - in: agents/harbormaster/v1/bootstrap.md
    list: load-now          # load-now or load-when; left out for a link inside a note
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

A test helper assembles the tree the way `tests/README.md` describes, into a temporary directory: the fixtures, then the stock modules and agents on top. Every test that resolves anything runs against that assembled tree, so the tests exercise the stock zodiac module that ships.

## Stages

Each stage is built, brought through code review, and accepted before the next begins.

### Stage 1: the resolver, against the cases

Set up the module, the `Makefile`, and the framework package. Convert the fourteen expected files to the data shape above. Build entry-point reading, link finding, and resolution, including sections.

It is done when a test walks all fourteen cases and, for every link listed in every expected file, the resolver gives the expected result: the note, the section bounds, or the defect with its candidates in sorted order.

### Stage 2: bootstrap and check

Build the two operations that sit on the resolver.

`bootstrap` returns, in order: the conventions note, the entry point's text, each "Load now" note, and the "Load when" list with what each link resolves to. A defect under "Load now" fails it and names every such defect. A defect under "Load when" is returned with it as a warning.

`check` resolves every link in an entry point and in every note of every module it uses, and returns the defects. With no entry point named it finds every `bootstrap.md` under the root whose frontmatter declares `uses`.

It is done when the expected `bootstrap` field holds for all fourteen cases, the two chandler cases fail and warn as the specification says, and `check` over the assembled tree reports every defect the expected files list and no defect in the stock set.

### Stage 3: the command line

Build `cmd/zodiac` and `internal/config`. `zodiac bootstrap <entry>`, `zodiac follow <entry> <link> --from <file>`, and `zodiac check [<entry>...]` print for a person by default and print JSON with `--json`.

It is done when each command gives the same answers as the framework for the cases, the root is found in the specified order, and the command stops with a clear message when no root is named.

### Stage 4: the server

Build `internal/mcpserver` and `zodiac serve`. The three tools take the entry point on every call and return the same results as the command line's JSON. The server holds nothing between calls.

Write `docs/current/` for the first time, describing what is built, and add a `CHANGELOG.md` in the form terminus uses. Update the README's status.

It is done when a test drives each tool through the server against the assembled tree and gets the framework's answers, and a second call after a fresh server start gives the same result as the first.

## Hazards

- **The path edge.** The specification's one contract is that nothing outside the named entry point's scope is returned. Every read goes through the constellation type, which rejects a path with `..` in it or one that resolves outside the root. A symbolic link is not followed.
- **Three statements of one rule.** The stock note, the expected files, and this code have to agree. A test that fails after a change to the note is doing its job.
- **Candidate order.** Candidates for an ambiguous link are returned sorted by path, so results are stable across filesystems.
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
