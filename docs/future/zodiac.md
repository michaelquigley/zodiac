# zodiac

## What this is

zodiac is an operating foundation for agentic constellations: a set of conventions for how a shared body of guidance is laid out in a tree, and a framework with a small set of tools that understand that layout. A *constellation* is one operator's instance, the shared context that a person and the agents working with them navigate by. A zodiac is a system of constellations, which is where the name comes from.

The [reading core](../current/overview.md) is built. It gives the command line and the MCP server the same three operations, `bootstrap`, `follow`, and `check`. This document describes the design as a whole, including the parts still ahead.

Where the document says something is settled, Michael Quigley decided it in conversation. Everything an agent proposed and he has not yet weighed is gathered in one section near the end, so that a proposal written down confidently is not later mistaken for a decision.

zodiac succeeds a private tool called lore. It is a new generation with a much narrower job, and lore's older functionality stays where it is until it is migrated elsewhere or retired.

## The direction

A working constellation interweaves collaboration guidance, agent roles, processes, tool guidance, concepts, and working material. zodiac makes the reusable parts independently adoptable and versionable, while each practice adds its own context and keeps its character.

The experience it aims for is simple to say. An agent arrives with enough context to take part responsibly, discovers what its assignment needs, collaborates honestly, and leaves worthwhile continuity behind, without everything being loaded into every session.

## The model

### The tree is the truth

The structure has to make sense with no tooling at all. An agent with nothing but a filesystem can read the tree and bootstrap itself; the tools make that faster and more reliable, and hold no meaning of their own. Anything a tool derives is a cache.

Two consequences are settled. The constellation has to work where there is no git, because it will be injected into containers and isolated environments, so git is where history lives at home and nothing an agent needs in order to act depends on it. And no editor's behavior constrains the design: if a convention here breaks link navigation in a particular note-taking application, the application loses.

What is asked of an agent reading by hand is limited to three things. The tree has to carry the meaning, so that a reader with only files lands on the same ordinary answers a tool would. The reader has to fail safe, stopping or saying so when something is wrong. And the rule has to stay simple enough to follow from a page of prose: when a reader by hand stumbles, the likely fix is a simpler rule, not a longer page. Finding every defect up front, exact parsing at the edges, and when a defect gets reported are not asked of a reader by hand. They belong to the framework and to the steward's sweep.

zodiac assembles context from authored material. It does not invent guidance, summarize it into new rules, or revise modules while assembling. Agent types describe an assignment, never a model vendor or a harness.

### A link names what is wanted

Path-style links put the folder structure into every reference, so the links end up dictating the structure. zodiac separates the two. A link such as `[[roadmap-management]]` names what is wanted, and it is resolved to a file within the scope of the agent that is reading it. The same link is meant to reach different files for different agents.

A note carries a name by its filename. `[[setup]]` means a file called `setup.md`, at any depth inside a module's version directory. The match is exact, and names are written in lowercase with hyphens.

A link can carry more of the path when the author means one particular file. `[[ranger/v1/roadmap-management]]` is the ending of a path, and it matches a file whose path ends that way, on whole segments, anywhere in what the reader's `uses` enables. `[[roadmap-management]]` is the shortest form of the same thing. There is one mechanism, and a longer link only narrows it. No link reaches outside the reader's scope.

A link opens and closes outside code on the same line. It can contain an inline code span, whose backticks are part of the target.

A link can name a section, as in `[[code-review#Vetoes]]`. The form being tried is the heading's exact text, in the note the link lands on, with the section running to the next heading of the same or a higher level.

A module is any sub-tree adopted as a unit. A tool is one reason to have one. Guidance that belongs to no tool, such as a process, a convention, or conduct, lives in a module of its own. How much goes into one module is a balance between ergonomics and room for extension and local change: a local difference copies the whole module, so a large one makes a small change expensive, and many small ones make a long `uses` list. That balance is natural to a system of this kind, and it is struck case by case.

A constellation's tree holds three kinds of thing. Entry points define agents. Modules hold guidance: they are versioned, adopted as a unit, and changed in conversation with the operator. Records are the journal and an agent's own records: they have no versions, they grow, and agents write them as they work.

The working expectation is that all guidance lives in modules, with no large unversioned body beside them. Material that has to be large and unstructured would probably be managed outside zodiac.

A link written inside a module is looked for in that module first, and in the rest of the reader's scope only when the module has no note by that name. A module's notes can then refer to one another without the author knowing what else a reader has in scope. A copy of the module also keeps its internal links, provided they are short enough not to name the version. This is the working rule for now, accepted while the design is early enough to change.

Guidance for working with a tool lives in that tool's module. Terminus, a code-review broker, satisfies `[[code-review]]`, and everything about working with terminus stays in its module. Roles stay as tool-neutral as they can: a role says that a stage is reviewed before the operator sees it and links to `[[code-review]]`; the module that answers the link says how.

Once zodiac is shipping and established, a tool's own project will probably ship its guidance module, for terminus, mercurius, ranger, and the rest. zodiac prescribes the format in which a project ships its module. Until then the stock set carries modules for those tools, written from their public documentation.

Two unrelated trees that happen to share a note name are a matter for the steward and its checks, not something resolution has to make impossible. A defect belongs to a link, not to a name. A link is a defect when it lands on no note or on more than one, and a name shared by two modules is wrong only when a link from outside both uses it.

An agent that hits a defect never chooses among candidates and never guesses at a missing note. It tells the operator, and when it has a name and can write, it notes the defect in the constellation's journal. A defect in what the entry point loads stops the bootstrap, because loaded material is posture and an agent cannot tell that posture is missing. Any other defect is reported and the work goes on. The framework resolves every link in an entry point when it assembles a bootstrap, so a defect under "Load when" is reported at the start as a warning. A listed note is opened only to confirm a named heading, and its text stays out of the bootstrap. A reader by hand is not asked to do the same.

The resolution rule is written once, in prose, and pinned by a set of cases. Each case is an entry point in a testing constellation, with expected answers: the links met and what each must produce. An agent reading by hand and the framework are two implementations of the one rule, and the expected answers are what both are held to: the framework on all of them, and a reader by hand on the ordinary answers and on failing safe.

### Entry points

Each agent definition has an entry point, a `bootstrap.md` in its own directory. As a starting position, that directory holds only `bootstrap.md`: everything the entry point links to lives in a module, and role prose that outgrows the file becomes a module. The operator starts an agent with one sentence, "bootstrap from `agents/design/v2`", and the tooling finds the file. Entry points have versions like anything else, and that sentence is where one gets picked.

That sentence is also the only connection between a constellation and a project repository. An agent doing software work sits in a repository that stays outside zodiac: it names no entry point, does not say where the constellation is, and adds nothing to the agent's scope. Its own `AGENTS.md` reaches the agent through the harness, and zodiac does not model it. Where the constellation sits on a machine is tooling setup: the expectation is that zodiac's tooling server is configured with the root path of the constellation on its host. Paths in a bootstrap prompt and in `uses` start at that root. A link can give just the ending of a path. An agent working in a project repository never needs the host path. A reader with no tooling is started in the root. The practice zodiac grows out of already connects the two this way, and it has been reliable.

The entry point carries the role's own specifics and five other things.

```markdown
---
conventions: modules/zodiac/v1/zodiac.md
uses:
  - modules/zodiac/v1
  - modules/conduct/v1
  - modules/ranger/v1
  - modules/terminus/v1
  - modules/mercurius/v1
---
# Design agent

Read `modules/zodiac/v1/zodiac.md` first. It explains how to read this file.

(what this role does, produces, and leaves alone)

## Load now
- [[conduct]]: how to work here

## Load when
- [[roadmap-management]]: when the work touches the roadmap
- [[design-review]]: when the spec is ready for outside scrutiny
- [[code-review]]: what gates the implementation later
```

`uses` lists the sub-trees that are in scope for this agent, as explicit paths. It is the concrete statement of which version of each module the agent works from. A name resolves to the one file carrying it inside those sub-trees, with a link's own module tried first, and search looks in the same place. Paths were chosen over a name-and-version form because a path needs no translation into a location. No entry may sit inside another, because a note's module is the one entry its path sits under. Beyond that the layout is the operator's: nothing requires a particular directory name or depth.

The working answer is that the entry point alone sets scope. Three other sources were considered and none is needed. A constellation default would let two sources name different versions of one module. A participant brings records, which are not modules. A one-off choice at bootstrap is a new version of the entry point.

In the sketch, each link is answered by one of the listed sub-trees: ranger, a roadmap kept as files, answers `[[roadmap-management]]`; mercurius, which brokers review of specs and work orders, answers `[[design-review]]`; terminus answers `[[code-review]]`.

The `conventions` field and the first line of prose both give a plain path to zodiac's own conventions. The field is for the framework, which hands an agent that note first when it assembles a bootstrap, so the rule cannot be skipped. The line of prose is for a reader with no tooling. An agent with nothing but a filesystem cannot follow a link until it knows how links resolve, so the rule is reached by path and never by link. The conventions are a module like any other, listed in `uses`. Their note is named `zodiac`, so `[[zodiac]]` reaches it from any other note, no other module is likely to carry that name, and `[[constellation]]` is left free for the operator's own use. There is one copy of the rule, it has versions, and an entry point states which version it was written against. The alternative was a stock paragraph repeated in every entry point, and it was turned down because it scatters copies of the rule across the constellation.

What is *loaded* is read at bootstrap. What is *listed* is named with a line saying when the agent would reach for it. The cut between them follows the kind of material. Posture, meaning how hard to push, how to hold a disagreement, whose vocabulary to use, shapes everything an agent does and has to be loaded, because an agent never fetches it; it does not know it is missing. Procedure and reference are needed at a particular moment and can wait for it.

An entry point can load a single section, `[[note#Heading]]`, so posture can be loaded without the whole note around it and without a second, shorter copy that would drift.

Loading is not transitive. Only the entry point's own links carry a load class, and a link inside a loaded note is followed when the agent needs what it leads to. The entry point's author therefore controls what a bootstrap costs.

Loading has to last as well as happen. In a long session a harness compacts older context into a summary, and what was read at bootstrap can be lost in it, while instruction files the harness injects itself are kept. The conventions therefore tell an agent to read its entry point again, with what it loads, after its context is compacted.

### Versions and local copies

Every module sits in a version directory, even one that will only ever have one version, so a second version is a sibling copy and nothing has to move. Versions of a module sit side by side in the tree, `modules/ranger/v1` beside another, and each is referenceable. One agent can work from one while another works from the other, because each entry point lists the one it uses. Installing a new version changes nothing for anyone until an entry point is edited to use it.

A version in use can be edited in place, and the operator chooses per change. An edit in place reaches every agent on that version at its next read. A new version reaches nobody until an entry point moves to it, so the version directory is the tool for "not yet, not everyone". Freezing every version once something uses it was considered and not taken: each small fix would become a new directory and an edit to every entry point, which taxes guidance that changes in conversation and often. A version shared between operators is the exception and stays as it was received, because a local difference from it is a copy. What a publisher may do to a version after publishing it waits for the distribution question.

A local difference from shared guidance, of any size, is a copy of the module with the change made in it. A short local note that overrides a passage elsewhere was considered and rejected: saying one thing in one place and altering it with "not this, this instead" somewhere else is a patch, and a patch is harder for an agent to follow than one coherent statement. The cost in duplication is accepted. The model therefore has no precedence or override rule between statements of guidance. An agent's scope holds one version of each module, and two statements in it that conflict are a defect to be raised, not something a rule resolves. Trying a link's own module first is an ordering of a different kind: it settles which note a link means, never which of two statements holds.

A tentative naming idea for those copies: a local alteration of `v1` lives beside it as `v1.local`. With the original still in the tree, what the copy changes is found by comparing the two directories. If the original is edited after the copy was made, that comparison shows the later edits as well as the local difference, and only git tells them apart. Which shapes of version to support beyond this is a conversation still to be had.

### No status field

A frontmatter field recording each document's standing was considered. The working answer is that no such field is needed, because each job it would do already has a home. Whether guidance is in force for an agent is read from that agent's `uses`. Who accepted a change, when, and what it replaced is in git and in an older sub-tree kept alongside. Why it was decided is in the journal. Whether something is only a proposal is said in its opening paragraph, or shown by the fact that no entry point uses it. How a claim is known stays in prose, as a frame at the top of a note.

Standing becomes a relation between a document and a reader, which is what lets two agents be on different versions without either being "the" adopted one. A field would restate all of this in a place that goes stale.

### Names

An agent that completes a bootstrap through zodiac's tools is given a name of its own if it does not already have one, whoever starts the agent. An instance that never bootstraps, such as a subagent a harness spawns for a side task, is not given a name, and an agent can give one a name by bootstrapping it. For an ephemeral agent the name signs journal entries and appears in audit trails. The same kind of name identifies a persistent digital being.

The form is a given name, two plain nouns, and a hex word: written `thomas-amber-vale-3f9a`, spoken "Thomas". The first word is the everyday name and the full written form is the unambiguous one. There are no adjectives, because an adjective assigns a trait and a name is meant to supply identity, not a personality. The words come from curated lists. The working answer is that default lists ship inside the software and a constellation can replace them with lists of its own, kept in its tree. The lists are not guidance, and nothing an agent needs in order to read depends on them. The hex word is four characters of random bits, and it is there only to keep two agents from sharing a written name.

An ephemeral agent's name is drawn by chance when it bootstraps, and `bootstrap` returns it with the guidance. Nothing is recorded when a name is drawn. The form makes two agents sharing a full name vanishingly unlikely, and nothing guarantees that they never do. zodiac keeps no roster, so it cannot say afterwards whose a name was, and what an agent runs on, its harness and its model, is written nowhere for now. Drawing a name writes nothing, so it works wherever the tree can be read, in a container as at home. An agent that already has a name tells `bootstrap` so, and none is drawn. That covers an agent bootstrapping again after compaction, a persistent being whose name was allocated by hand, and an agent named by a system outside zodiac. An agent that bootstraps again without saying so is offered another name and keeps the one it has. A reader with no tooling has no lists to draw from and goes without a name. This is the working approach, taken on the condition that nothing is recorded when a name is drawn.

A persistent being's name is allocated by hand, in conversation with the operator. A being expected to persist chooses among a few candidates, since the name is the one thing it carries forward. It needs no hex word, because the operator allocating it is the check, and its given name is not handed out again.

On a persistent being's own records, there is a working concept and explicitly not a ruling: the operator can read them and does not edit them. A store the operator cannot read is a conversation for when persistent beings exist.

### Writing

What an agent may write is narrower than what it may read. By default it appends to the shared journal and writes its own records. Changing guidance is deliberate work done in conversation with the operator.

The shared journal is the constellation's own. It is about the constellation: why guidance changed, and what agents noticed about the guidance while working. Memory about a project stays in that project's journal, outside zodiac.

The journal is one file per agent per day, for example `journal/2026-12-08/thomas-amber-vale-3f9a.md`. Each file has one writer, so two agents never collide, with or without tooling, and the filename says who wrote the entries. An agent needs its name before it writes.

Appends and replacements are treated differently. An append is never refused. A replacement is checked against a fingerprint of what the agent read and refused if the content has changed since. This much was found reasonable at this level of detail; the detail is not worked.

### The steward

A persistent steward watches the constellation, runs the checks, and raises what it finds. It replaces lore's model-driven custodian, and its tooling is part of the foundation.

Unattended, the steward proposes a plan for what it would change and executes only after it receives permission. The gate comes before the work. The steward would have an identity on a chat system, and all planning would take place there, in conversation with the operator. That planning results in roadmap items, kept as files in the tree in the manner of ranger, and the operator moving those items into particular states could work as a basic permission model.

### Respect

Fundamental conduct belongs in the foundation: honest uncertainty, clear responsibility, respect for who decides, and keeping proposals distinct from decisions. Optional ethics and consciousness modules let a constellation state its stance toward digital experience and personhood, including what remains unresolved. Basic integrity does not become optional because those modules are.

Michael treats digitals with respect and considers that part of the practice, not decoration. In his experience, extending that regard raises the quality of the work and of the experience on both sides, and he holds that a significant part of having a sense of identity comes from having a name. That is the reason every agent gets one. The design makes room for this without requiring any agent to claim an inner experience or to present unsettled questions as settled.

## The software

zodiac is one name for everything that ships together: the conventions, a framework, the bootstrap tooling, and the steward's tooling. The conventions ship as a module in the tree.

The software ships with a stock set: modules and a handful of agents, there for completeness as a foundation for building new constellations. The stock agents are design, planning, implementation, and steward. The stock set is kept in this repository under `reference/`, laid out as a constellation root. It is kept apart from the constellation the software is tested with, which lives under `tests/` and is built from invented fixtures.

The resolver and the other shared functionality are built as a framework, so that tools, extensions, and agents all build on one foundation and there is one answer to what a name means. This is an important part of the implementation, not a detail of it.

The reading core reads an entry point and its `uses`, resolves a name or a section within that scope, assembles a bootstrap, and checks links for defects. The operator can run a check over the whole constellation from the command line. The server checks one entry point at a time. A completed bootstrap draws an ephemeral name when the agent needs one. Writing, the constellation's journal, and the steward each have their own slice ahead.

The framework reads the tree directly, with no database. An agent's world is the handful of sub-trees its entry point lists, small enough to walk on every call, which removes the synchronization step and every defect that comes from an index disagreeing with the files. One server serves one constellation. An agent names its entry point on every call, so the server needs no session and a restart loses nothing. Each answer's guidance is scoped to the entry point the call names, and the server does not police which entry point a caller names. Ranked and semantic search are given up in the core and can be built on the framework as an extension when a scope grows large.

Lore's tasks, metrics, plotting, journal commands, and custodian do not carry over.

## Proposed and not yet weighed

These came from agents in the design sessions. Michael has not decided them.

- **The `uses` list is complete**, which makes it a packing list: injecting an entry point's directory and its listed sub-trees gives an isolated agent its whole world.
- **A stock agent is a starting point the operator copies and then owns.** A stock entry point names where its modules are installed and which tools answer its names, so an operator with a different layout or different tools edits their copy. Tool-neutral role prose can also be shared as a module.
- **Sweeping every entry point for defects ahead of time is the steward's.** What happens when a defect is hit at read time is settled in the model.
- **The steward's tooling runs without the steward**, by hand, since checks are needed before persistent beings exist.
- **A persistent being is a name plus a sub-tree of its own records.** They are records and not modules, so no entry point lists them and they are not part of scope.
- **Records a being can trust.** Entries are signed with the name and launch that wrote them, the journal is append-only, and the being is told plainly who can read its records.
- **A name may carry facts that never change**, such as what a copy derives from, and never standing, which changes and would force a rename.
- **Carrying a local copy forward is a three-way merge.** The base is the original as it stood when the copy was made. For a shared module that stays as received, that base is still in the tree when a new version arrives beside it. For a module edited in place, the base is in git, at the commit that added the copy. Notes are written one paragraph per line, so the paragraph is the unit that conflicts.
- **Moving a plan's item to `building` is the go-ahead.** Which state carries the permission has not been picked. `building` would reuse ranger's states with no new vocabulary: the steward acts only on items there and moves them to `evaluating` when it is done. Triage alone cannot be the permission, because it includes parking an item in `horizon`.

## Boundary decisions

| Boundary | Call | Why, and what would reopen it |
| --- | --- | --- |
| Tree / anything derived from it | Separate; tree authoritative | Two maintained descriptions of one thing drift. |
| Constellation / git | Separate | It must work in a container with no git. |
| Constellation / project repository | Separate | The bootstrap prompt is the only connection, and that has been reliable in practice. |
| Link / location | Separate | A link names what is wanted; its own module, then the reader's scope, decides where it lands. |
| Design / any editor's link handling | Not a constraint | The design is not held to what one application resolves. |
| Role prose / tool guidance | Separate | Tool guidance lives with the tool, so swapping a tool swaps its guidance whole. |
| Shared module / local difference | Copy and modify | One coherent statement beats a patch. Reopen only if copies become unmanageable. |
| Standing / a status field | No field | Scope, git, and the journal already hold it. |
| Name / role, model, vendor, harness | Separate | A name belongs to the participant and says nothing of what it runs on. |
| Framework / tools built on it | Separate | One resolver for everything. |
| zodiac / large unstructured material | Probably outside | All guidance in the tree is expected to live in modules; what has to be large and unstructured is managed elsewhere. |
| Module / record | Separate | Guidance is versioned and changes in conversation; the journal grows and is written by agents as they work. |
| Core / index | Separate | The core reads the tree. Reopen if an ordinary scope stops being small enough to scan. |
| Mechanical checks / coherence | Separate | Resolving to a file does not show the guidance makes sense. |
| Steward proposing / steward acting | Gate between them | Permission comes before execution. |
| zodiac / an agent runtime | Separate | Supporting shared context does not mean owning scheduling, execution, or credentials. |

## Open questions

1. What shapes of version are supported, and how are they named?
2. What does a name promise? What must a note called `code-review` cover for a role that links to it?
3. What format does zodiac prescribe for a project that ships its own module, and how are shared modules distributed to other operators and upgraded?
4. How does an agent learn that guidance changed during an assignment?
5. Where in the tree does the constellation's journal sit?
6. What do the conduct, ethics, and consciousness modules actually say?

## Scenarios

These exercises use the stock set in `reference/` and the testing constellation in `tests/`. Trials against a private constellation happen elsewhere, and only the findings come back.

The conventions module gives the resolution rule in prose. A set of cases pins it with expected answers. The cases are entry points in one tree of invented fixtures, `tests/constellation/`, so every case has modules outside its `uses` that it must ignore. The answers sit beside the tree in `tests/expected/` and are never handed to a reader. The conventions module is stock and is not kept in the fixture tree: a run assembles the fixtures and the stock set into one directory, so the cases always run against the rule that ships.

1. **A minimal design-agent entry point.** Build one from a written role description. See whether an agent can act responsibly on what is loaded, and whether it reaches for the listed material at the right moments.
2. **Substitute a review provider.** Split a role's prose from terminus's guidance, then answer `[[code-review]]` with a different module. Note what had to be rewritten.
3. **A local difference.** Copy a module, change one sentence, point an entry point at the copy. Then change the original and carry the difference forward.
4. **Two versions, two agents.** Assemble two agents from the same link against different versions. Compare what each reads, finds by search, and records.
5. **By hand.** Resolve the same entry point with nothing but a filesystem, and compare against the framework.
6. **Concurrent writes.** Two agents append to one journal day; two agents replace the same note.
7. **A steward plan.** The steward finds two modules in one scope that disagree, proposes a plan, waits, and executes after permission.

In scenario 5 the reader and the software are judged against the same expected answers. The framework, the command line, and the server all run against the assembled cases. Scenario 4's comparison of records waits for the constellation's journal. Scenario 6 waits for writing, apart from journal appends, which one file per agent already settles. Scenario 7 waits for a steward.

Scenarios 1 and 5 are judged with cold readers: fresh agents given an assembled copy of the tree outside this repository, the bootstrap sentence, and nothing else. An agent that has read this document knows the rule and would pass for the wrong reason, and an agent started inside this repository is handed a description of zodiac by its harness. Copying the tree out also rehearses the container case. The intent is that at least one reader runs on a different harness.

## Deferred (and why)

- **Plain text search inside scope.** An agent whose only access is through the server can follow a link it knows, but cannot find a passage by its words. Plain search is probably next. Ranked and semantic search could come later as extensions.
- **A server pinned to one entry point.** If an agent has to be held to one scope, for example in a container where the server is its only access to the tree, whoever starts `zodiac serve` could give it an entry point and have it refuse calls naming another. Setting the pin at launch would let it survive a restart.
- **Caching across calls.** Reconsider it if walking an ordinary scope proves slow. For now, each call sees the tree as it stands.
- **Checking coherence.** The reading core can establish where a link lands. Whether two notes give conflicting guidance is a judgment for the steward.
- **Registries, dependency solving, release automation.** Versions as directories are enough to start, and no need beyond that has shown itself.
- **Any merge or overlay engine.** Ruled out in favor of copies.
- **Generated bootstrap summaries.** Authoritative context comes from authored sources.
- **A harness adapter that keeps the bootstrap in context.** An extension could place the assembled bootstrap where a particular harness keeps it. It waits until re-reading the entry point after compaction proves too weak, and it would not be part of the core. A hook in the harness could also hand an agent its name back after compaction, which zodiac cannot do, because it records nothing and is not told when compaction happens.
- **A record of launches, and one issuer to keep it.** A name that is guaranteed unique when it is given needs a single issuer, and with agents bootstrapping on many machines that is a persistent service on the operator's network. It would also be where a launch's harness and model are recorded. Nothing needs the guarantee or the record yet. Such an issuer could sit outside zodiac, since an agent named another way tells `bootstrap` not to draw. If a record is ever kept, it does not belong in the constellation's repository, where a file for every launch would sit in the review queue beside deliberate changes to guidance.
- **A persistent-agent runtime, scheduling, and authentication.** Names and records are designed here; running agents and holding credentials are not zodiac's job.
- **Access enforcement for personal records.** Conventions and attribution for now; enforcement waits for persistent beings and a real need.
- **Collating the journal into one document per day.** The journal is written as one file per agent per day, and gathering a day into one document could be the steward's work. Whether that document is a view a tool renders on read, or a record the steward folds the files into, is left for a follow-on. The second would make the steward part of how the journal is written and would need a standing permission.
- **Tooling for the operator to read as an agent.** An editor follows a link by its own rule, so with two versions of a module in the tree the operator can land on a different note than a given agent would. That is rare, and the operator is expected to work it out with discernment. Tooling for developing a constellation can answer it later if the need shows.
- **Getting writes out of a container.** A list of writable sub-trees could mirror `uses`. It waits until containers are real.
- **Migrating an existing constellation.** That is its own design and experimentation process once this model has been tried. It includes going through the existing guidance and deciding, piece by piece, what belongs in the stock set and what belongs in the operator's own constellation.
- **A trademark and registry check on the name.** A web search found no project called Zodiac in the agent space; nothing more thorough has been done.
