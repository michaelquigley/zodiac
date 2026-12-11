# The reading core

## What this is

This is the specification for the first slice of zodiac's framework: the part that reads. It covers reading an entry point, resolving a link, assembling a bootstrap, and checking an entry point for defects. It is a specification and not a work order.

The model it implements is in [zodiac.md](zodiac.md), and the rule it implements is the stock note `reference/modules/zodiac/v1/zodiac.md`. This document does not restate either. It says what the software does with them. Every specific choice in it was put to Michael as a proposal and decided by him, one at a time, and none is left unweighed.

## What is already settled

These come from the design and are not reopened here.

- There is one framework, and the tools are built on it, so there is one answer to what a link means.
- The framework reads the tree directly on every call. There is no database and no index.
- An agent works in a project repository and reaches the constellation through zodiac's tooling server. The server is configured with the constellation's root path on its host. The agent gives paths as written and never needs the host path.
- The entry point alone sets scope, and no link reaches outside it.
- A defect belongs to a link. A defect in what the entry point loads stops the bootstrap. Any other defect is reported and the work goes on.
- Loading is not transitive.
- An agent reading by hand and the framework are held to the same expected answers.
- The server keeps no session. An agent names its entry point on every call.

## Decided for this slice

These were decided while this document was being written.

- It is written in Go, to the same recipe as terminus, mercurius, and ranger: cobra for the command line, `df` for logging and configuration, and the Go MCP SDK for the server.
- Names wait. A bootstrap through this slice issues none.
- One binary, `zodiac`, with the same three verbs on the command line and on the server: `bootstrap`, `follow`, and `check`. `follow` returns the note or section a link lands on, or the defect, and takes the file the link is written in. On the command line, `zodiac check` with no entry point named sweeps every `bootstrap.md` under the root that declares `uses`. A `bootstrap.md` whose frontmatter cannot be read is reported as an error under its path and never skipped silently; a file is passed over only when its frontmatter reads cleanly and declares no `uses`. The server's `check` tool always takes an entry point, like its other two tools. `zodiac serve` runs the server on stdio. A fourth verb, reading a file by its path, was considered and dropped: once `bootstrap` returns the conventions note nothing needs it, and it would be the one way into the tree that does not go through a link.
- The root comes from a `--root` flag, then the `ZODIAC_ROOT` environment variable, then the user's configuration file at `~/.config/zodiac/config.yaml`. If none names a root, the software stops and says so. There is no project-level configuration file, because a project repository does not say where the constellation is.
- A link opens and closes outside code on the same line. Brackets in an inline code span or a code block (fenced or indented) are literal. A section link can therefore name a heading that contains inline code, matching the heading as written, backticks included. Standard markdown determines what counts as code. There is no escape syntax.
- A bootstrap resolves every link in the entry point, including those under "Load when", without reading the listed notes. A defect under "Load now" fails the bootstrap. A defect anywhere else in the entry point, under "Load when" or in its prose, is returned with the bootstrap as a warning.
- The first link in a list item is what the item lists. A link later in the same item is an ordinary link in the entry point's prose: it is not loaded, and a defect in it is a warning.
- A link in either list can name a section. Under "Load now", `bootstrap` returns that section's text and nothing more of the note. Under "Load when", resolving a link without reading it means the note's text is not returned to the agent; the software may open the note to confirm the heading is there, and a missing or repeated heading is a warning like any other defect.
- An entry point names its conventions note in its frontmatter, in a `conventions` field beside `uses`. `bootstrap` returns that note first, ahead of the entry point's own text and what it loads, so the rule for reading arrives in the same answer and cannot be skipped. The path has to name a file inside a module the entry point uses, and that is checked whenever an entry point is read, for `bootstrap` and for `check` alike. The line of prose that names the note stays, for a reader by hand.
- Each file under `tests/expected/` carries its answers as structured frontmatter: the entry point, whether the bootstrap completes, and each link with where it is written and what it must give. The table is removed, and the prose about what the case pins stays below. The software's tests and a judge by hand read the same file, so each answer has one source.

## What the slice does

Four operations, all read-only.

**Read an entry point.** Given an entry point's path from the root, return its `conventions` path, its `uses`, its prose, and its two lists.

**Resolve a link.** Given an entry point, a link, and the file the link is written in, return the note it lands on, with its path from the root, or the defect. For a link to a section, return the section's bounds and text.

**Assemble a bootstrap.** Given an entry point, return what an agent needs to start: its conventions note, the entry point's own text, the text of each note under "Load now" in order, and the "Load when" list. Every piece is authored text returned as written, with the path from the root of the file it came from. Nothing is summarized. The path matters because a link inside a loaded note is tried in that note's own module first: to follow such a link, the agent tells `follow` which file it is written in, and it can only know that if `bootstrap` and `follow` say where each note they return lives.

**Check.** Given an entry point, resolve every link in it and in every note of every module it uses, and report each defect. A defect is always reported under the entry point it was found for, because one link can land for one agent and be a defect for another.

## How an agent uses it

```mermaid
sequenceDiagram
    participant O as Operator
    participant A as Agent in a project repo
    participant Z as zodiac server
    participant T as Constellation tree
    O->>A: bootstrap from agents/design/v1
    A->>Z: bootstrap(agents/design/v1)
    Z->>T: read the conventions note, the entry point, and its Load now notes
    Z-->>A: conventions note, entry point, loaded notes, Load when list, warnings
    Note over A: works
    A->>Z: follow(agents/design/v1, design-review)
    Z->>T: resolve inside the entry point's scope
    Z-->>A: the note, or the defect
```

The server keeps no session. The agent names its entry point on every call, and the server reads the tree fresh each time. A restarted server therefore loses nothing, and the agent carries on with its next call. A subagent names its own entry point through the same server. The steward and the operator can read as any entry point by naming it. And a change to guidance reaches an agent at its next read.

## Every answer is scoped

The server answers each call inside the scope of the entry point that call names: the entry point's own directory and the modules in its `uses`. It returns nothing from outside that scope. A link that would land elsewhere is missing, and a path that points elsewhere is refused. That includes the file a link is said to be written in: `follow` refuses a source file that is not in the named entry point's scope. This is the one contract in the slice that review should check every change against.

The server does not police which entry point a caller names. An agent names its own because that is its assignment, not because the tool stops it naming another. That is a deliberate limit, and it is also the limit of what any server could promise: an agent with file access to the constellation's directory can read it without the server at all.

## Defects are results

A missing or ambiguous link is not an error in the software. It is an answer, and it is returned as data: the file the link is written in, the link, the kind of defect, and the candidates. A defect in a section link also names the note that was found, so a missing heading can be told from a missing note. When a heading is repeated, each candidate is the note's path with the line that heading is on. The software's own errors are a different thing: a root that does not exist, an entry point that cannot be read, a `uses` entry that names no directory or sits inside another, a `conventions` path that names no file or one outside the entry point's modules. `check` reports such an error under the entry point it belongs to and carries on with the others, so a sweep is never clean while an entry point could not bootstrap.

## The cases

The fifteen cases under `tests/` become the slice's fixtures, assembled with the stock set as `tests/README.md` describes. The slice is done when it gives the expected answer for every link in every case. The conversation trials under `tests/conversations/` stay as they are; they test readers, not this software.

## Out of this slice

- **Writing**, including the fingerprint check on a replacement.
- **Names and the roster.** Names wait. A bootstrap through this slice issues none, and nobody hands out names in the meantime.
- **The constellation's journal.**
- **The steward.** The check is the one piece of its work that is here, and it is run by hand.
- **Search.** An agent that reaches the constellation only through the server cannot search it any other way, so plain text search inside scope is the likely next addition.
- **More than one constellation per server.**

## Boundary decisions

| Boundary | Call | Why, and what would reopen it |
| --- | --- | --- |
| Framework / command line and server | Separate | Settled in the design. Both call one resolver and hold no rule of their own. |
| Resolver / how a result is sent | Separate | The resolver returns its own types. Turning them into text or JSON happens at the edge. |
| Defect / error | Separate | A defect is an answer about the constellation. An error is a fault in the call or the host. |
| An answer / the tree outside the named scope | Hard edge | Nothing outside the scope of the entry point a call names is returned. Reopen only with a decision that something besides the entry point sets scope. |
| Server / which entry point a caller names | Not policed | The tool scopes each answer and does not decide who may ask as whom. Reopen when an agent has to be held to one entry point; the deferred plan for that is a pin set when the server is started. |
| Server / session state | None kept | The entry point comes with every call and the tree is read on every call, so a restart loses nothing. Reopen if an ordinary scope stops being small enough to walk. |
| This software / the rule's text | Separate | The rule is the stock note. The software implements it and does not carry a second statement of it. |

## Scenarios

1. **A design agent in a project repository.** The operator gives the bootstrap sentence. The agent calls `bootstrap`, gets the conventions note with it, and works. When the design is ready for outside scrutiny it calls `follow` for `design-review` and gets the mercurius note.
2. **Two agents, two versions.** Agents on `design/v1` and `design/v2` each call `follow` for `roadmap-management`, naming their own entry point, and get different notes. Each is answered from its own scope.
3. **A broken "Load now" link.** `bootstrap` for the first chandler case fails and names the missing link. For the second chandler case it succeeds and carries the missing "Load when" link as a warning.
4. **Before changing a module.** The operator runs `zodiac check` and gets every defect in every entry point, before any agent meets one.
5. **By hand and by tool.** For each of the fifteen cases, the software's answers match the expected file, which is the same file a reader by hand is judged against.

## Deferred (and why)

- **Writing, names, the journal, and the steward.** Each is its own slice. Reading comes first because everything else resolves links.
- **A server pinned to one entry point.** `zodiac serve` could take an entry point when it is started and refuse any call that names a different one. Whoever launches the server would set it, and because it is launch configuration and not a session, a restart keeps it. It waits until an agent has to be held to one scope, such as in a container where the server is its only way to the constellation.
- **Search.** Plain search inside scope is small and probably next. Ranked search is an extension, as the design says.
- **Caching.** The design gives up an index on purpose. Nothing is cached until walking a scope is shown to be slow.
- **Checking coherence.** The check finds links that do not resolve. Whether two notes in a scope disagree is judgment and stays with the steward.
- **A browsable view for the operator.** Already deferred in the design.
