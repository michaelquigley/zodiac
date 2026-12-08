# zodiac

## What this is

zodiac is an operating foundation for agentic constellations: a set of conventions for how a shared body of guidance is laid out in a tree, and a framework with a small set of tools that understand that layout. A *constellation* is one operator's instance, the shared context that a person and the agents working with them navigate by. A zodiac is a system of constellations, which is where the name comes from.

This is a design document, not a work order. It consolidates two design conversations between Michael Quigley and two different models, the second of which drafted this text. Nothing here is implemented. Where the document says something is settled, Michael decided it in conversation. Everything the drafting agent proposed and Michael has not yet weighed is gathered in one section near the end, so that a proposal written down confidently is not later mistaken for a decision.

zodiac succeeds a private tool called lore. It is a new generation with a much narrower job, and lore's older functionality stays where it is until it is migrated elsewhere or retired.

## The direction

A working constellation interweaves collaboration guidance, agent roles, processes, tool guidance, concepts, and working material. zodiac makes the reusable parts independently adoptable and versionable, while each practice adds its own context and keeps its character.

The experience it aims for is simple to say. An agent arrives with enough context to take part responsibly, discovers what its assignment needs, collaborates honestly, and leaves worthwhile continuity behind, without everything being loaded into every session.

## The model

### The tree is the truth

The structure has to make sense with no tooling at all. An agent with nothing but a filesystem can read the tree and bootstrap itself; the tools make that faster and more reliable, and hold no meaning of their own. Anything a tool derives is a cache.

Two consequences are settled. The constellation has to work where there is no git, because it will be injected into containers and isolated environments, so git is where history lives at home and nothing an agent needs in order to act depends on it. And no editor's behavior constrains the design: if a convention here breaks link navigation in a particular note-taking application, the application loses.

zodiac assembles context from authored material. It does not invent guidance, summarize it into new rules, or revise modules while assembling. Agent types describe an assignment, never a model vendor or a harness.

### A link names what is wanted

Path-style links put the folder structure into every reference, so the links end up dictating the structure. zodiac separates the two. A link such as `[[roadmap-management]]` names what is wanted, and it is resolved to a file within the scope of the agent that is reading it. The same link is meant to reach different files for different agents.

A link can still give an explicit path, `[[ranger/v1/roadmap-management]]`, when the author means one particular file.

Guidance for working with a tool lives in that tool's module. Terminus, a code-review broker, satisfies `[[code-review]]`, and everything about working with terminus stays in its module. Roles stay as tool-neutral as they can: a role says that a stage is reviewed before the operator sees it and links to `[[code-review]]`; the module that answers the link says how.

Two unrelated trees that happen to share a note name are a matter for the steward and its checks, not something resolution has to make impossible.

### Entry points

Each agent definition has an entry point, a `bootstrap.md` in its own directory. The operator starts an agent with one sentence, "bootstrap from `agents/design/v2`", and the tooling finds the file. Entry points have versions like anything else, and that sentence is where one gets picked.

The entry point carries the role's own specifics and three other things.

```markdown
---
uses:
  - modules/conduct/v1
  - modules/ranger/v1
  - modules/terminus/v1
  - modules/mercurius/v1
---
# Design agent
(what this role does, produces, and leaves alone)

## Load now
- [[conduct]]: how to work here

## Load when
- [[roadmap-management]]: when the work touches the roadmap
- [[design-review]]: when the spec is ready for outside scrutiny
- [[code-review]]: what gates the implementation later
```

`uses` lists the sub-trees that are in scope for this agent, as explicit paths. It is the concrete statement of which version of each module the agent works from. A name resolves to the one file carrying it inside those sub-trees, and search looks in the same place. Paths were chosen over a name-and-version form because a path needs no translation into a location.

In the sketch, each link is answered by one of the four sub-trees: ranger, a roadmap kept as files, answers `[[roadmap-management]]`; mercurius, which brokers review of specs and work orders, answers `[[design-review]]`; terminus answers `[[code-review]]`.

What is *loaded* is read at bootstrap. What is *listed* is named with a line saying when the agent would reach for it. The cut between them follows the kind of material. Posture, meaning how hard to push, how to hold a disagreement, whose vocabulary to use, shapes everything an agent does and has to be loaded, because an agent never fetches it; it does not know it is missing. Procedure and reference are needed at a particular moment and can wait for it.

### Versions and local copies

Versions of a module sit side by side in the tree, `modules/ranger/v1` beside another, and each is referenceable. One agent can work from one while another works from the other, because each entry point lists the one it uses. Installing a new version changes nothing for anyone until an entry point is edited to use it.

A local difference from shared guidance, of any size, is a copy of the module with the change made in it. A short local note that overrides a passage elsewhere was considered and rejected: saying one thing in one place and altering it with "not this, this instead" somewhere else is a patch, and a patch is harder for an agent to follow than one coherent statement. The cost in duplication is accepted. The model therefore has no precedence or override rule anywhere. An agent's scope holds one version of each module, and two statements in it that conflict are a defect to be raised, not something a rule resolves.

A tentative naming idea for those copies: a local alteration of `v1` lives beside it as `v1.local`. With the original still in the tree, what the copy changes is found by comparing the two directories. Which shapes of version to support beyond this is a conversation still to be had.

### No status field

The first conversation proposed frontmatter recording each document's standing. The working answer now is that no such field is needed, because each job it would do already has a home. Whether guidance is in force for an agent is read from that agent's `uses`. Who accepted a change, when, and what it replaced is in git and in an older sub-tree kept alongside. Why it was decided is in the journal. Whether something is only a proposal is said in its opening paragraph, or shown by the fact that no entry point uses it. How a claim is known stays in prose, as a frame at the top of a note.

Standing becomes a relation between a document and a reader, which is what lets two agents be on different versions without either being "the" adopted one. A field would restate all of this in a place that goes stale.

### Names and the roster

Every agent instance ever launched against a constellation gets a unique name. For an ephemeral agent the name signs journal entries and appears in audit trails. The same kind of name identifies a persistent digital being.

The form is a given name plus two plain nouns: written `thomas-amber-vale`, spoken "Thomas". The first word is the everyday name and the full chord is the unambiguous one. There are no adjectives, because an adjective assigns a trait and a name is meant to supply identity, not a personality. The words come from curated lists kept as data in the tree, and the given name of a persistent being is not handed out again. An ephemeral agent is given its name. A being expected to persist chooses among a few candidates, since the name is the one thing it carries forward.

A roster records each launch: the name, and details such as the harness and the model. Recording those in the roster is what keeps them out of the identity. zodiac may hand an agent its name as part of bootstrap, and the roster and whatever serves it are part of the foundation.

On a persistent being's own records, there is a working concept and explicitly not a ruling: the operator can read them and does not edit them. A store the operator cannot read is a conversation for when persistent beings exist.

### Writing

What an agent may write is narrower than what it may read. By default it appends to the shared journal and writes its own records. Changing guidance is deliberate work done in conversation with the operator.

Appends and replacements are treated differently. An append is never refused. A replacement is checked against a fingerprint of what the agent read and refused if the content has changed since. This much was found reasonable at this level of detail; the detail is not worked.

### The steward

A persistent steward watches the constellation, runs the checks, and raises what it finds. It replaces lore's model-driven custodian, and its tooling is part of the foundation.

Unattended, the steward proposes a plan for what it would change and executes only after it receives permission. The gate comes before the work. A roadmap kept as files in the tree, in the manner of ranger, could carry the plan and the permission, and the steward could also hold an identity on a chat system where it can be talked with.

### Respect

Fundamental conduct belongs in the foundation: honest uncertainty, clear responsibility, respect for who decides, and keeping proposals distinct from decisions. Optional ethics and consciousness modules let a constellation state its stance toward digital experience and personhood, including what remains unresolved. Basic integrity does not become optional because those modules are.

Michael treats digitals with respect and considers that part of the practice, not decoration. In his experience, extending that regard raises the quality of the work and of the experience on both sides, and he holds that a significant part of having a sense of identity comes from having a name. That is the reason every agent gets one. The design makes room for this without requiring any agent to claim an inner experience or to present unsettled questions as settled.

## The software

zodiac is one name for everything that ships together: the conventions, a framework, the bootstrap tooling, the steward's tooling, and the roster.

The resolver and the other shared functionality are built as a framework, so that tools, extensions, and agents all build on one foundation and there is one answer to what a name means. This is an important part of the implementation, not a detail of it.

The core does five things: reads an entry point and its `uses`, resolves a name or a section within that scope, assembles a bootstrap, writes (append, and replace with a fingerprint check), and keeps the roster. It reads the tree directly, with no database. An agent's world is the handful of sub-trees its entry point lists, small enough to walk on every call, which removes the synchronization step and every defect that comes from an index disagreeing with the files. Ranked and semantic search are given up in the core and can be built on the framework as an extension when a scope grows large.

Lore's tasks, metrics, plotting, journal commands, and custodian do not carry over.

## Proposed and not yet weighed

These came from the drafting agent. Michael has not decided them.

- **Loading is not transitive.** Only an entry point's own links carry a load class; links inside a loaded document are followed on demand.
- **Entry points can load a single section**, `[[note#Heading]]`, so that posture can be loaded without the whole note around it and without writing a second, shorter copy that would drift.
- **The `uses` list is complete**, which makes it a packing list: injecting an entry point's directory and its listed sub-trees gives an isolated agent its whole world.
- **Entry points are the operator's own.** A published entry point would dictate where modules are installed and which tools answer its names. What can be shared is tool-neutral role prose.
- **The resolution rule is written once in prose and pinned by example trees** with expected answers, because a raw-tree agent and the framework are two implementations of it.
- **Resolution errors at read time are reported by the tool that hits them.** Sweeping every entry point ahead of time is the steward's.
- **The steward's tooling runs without the steward**, by hand, since checks are needed before persistent beings exist.
- **The roster doubles as the bootstrap record**, one line per launch keyed by name, and one issuer checks it before a name is given out, because names people can say cannot be unique by chance.
- **A persistent being is a name plus a sub-tree of its own**, added to scope at bootstrap and listed by nobody else.
- **Records a being can trust.** Entries are signed with the name and launch that wrote them, the journal is append-only, and the being is told plainly who can read its records.
- **A name may carry facts that never change**, such as what a copy derives from, and never standing, which changes and would force a rename.
- **A plan is a roadmap card and the operator's triage is the permission.** Chat is the conversation; the card is the record.

## Boundary decisions

| Boundary | Call | Why, and what would reopen it |
| --- | --- | --- |
| Tree / anything derived from it | Separate; tree authoritative | Two maintained descriptions of one thing drift. |
| Constellation / git | Separate | It must work in a container with no git. |
| Link / location | Separate | A link names what is wanted; the reader's scope decides where it lands. |
| Design / any editor's link handling | Not a constraint | The design is not held to what one application resolves. |
| Role prose / tool guidance | Separate | Tool guidance lives with the tool, so swapping a tool swaps its guidance whole. |
| Shared module / local difference | Copy and modify | One coherent statement beats a patch. Reopen only if copies become unmanageable. |
| Standing / a status field | No field | Scope, git, and the journal already hold it. |
| Name / role, model, vendor, harness | Separate | A name belongs to the participant; the roster records the rest. |
| Framework / tools built on it | Separate | One resolver for everything. |
| Core / index | Separate | The core reads the tree. Reopen if an ordinary scope stops being small enough to scan. |
| Mechanical checks / coherence | Separate | Resolving to a file does not show the guidance makes sense. |
| Steward proposing / steward acting | Gate between them | Permission comes before execution. |
| zodiac / an agent runtime | Separate | Supporting shared context does not mean owning scheduling, execution, or credentials. |

## Open questions

1. Does anything set scope besides the entry point: a constellation default, a participant, a one-off choice at bootstrap?
2. What shapes of version are supported, and how are they named?
3. What does a name promise? What must a note called `code-review` cover for a role that links to it?
4. How are shared modules distributed to other operators, and upgraded?
5. How does an agent learn that guidance changed during an assignment?
6. Where does the shared journal live, and what form does it take?
7. Issuing a name at bootstrap is a write. What does that mean for a constellation served read-only?
8. What do the conduct, ethics, and consciousness modules actually say?

## Scenarios

These are exercises for the next round. They are run in a reference constellation kept in this repository under `example/`, built from public and invented material. Trials against a private constellation happen elsewhere, and only the findings come back.

1. **A minimal design-agent entry point.** Build one from a written role description. See whether an agent can act responsibly on what is loaded, and whether it reaches for the listed material at the right moments.
2. **Substitute a review provider.** Split a role's prose from terminus's guidance, then answer `[[code-review]]` with a different module. Note what had to be rewritten.
3. **A local difference.** Copy a module, change one sentence, point an entry point at the copy. Then change the original and carry the difference forward.
4. **Two versions, two agents.** Assemble two agents from the same link against different versions. Compare what each reads, finds by search, and records.
5. **By hand.** Resolve the same entry point with nothing but a filesystem, and compare against the framework.
6. **Concurrent writes.** Two agents append to one journal day; two agents replace the same note.
7. **A steward plan.** The steward finds two modules in one scope that disagree, proposes a plan, waits, and executes after permission.

## Deferred (and why)

- **Registries, dependency solving, release automation.** Versions as directories are enough to start, and no need beyond that has shown itself.
- **Any merge or overlay engine.** Ruled out in favor of copies.
- **Generated bootstrap summaries.** Authoritative context comes from authored sources.
- **A persistent-agent runtime, scheduling, and authentication.** Names and records are designed here; running agents and holding credentials are not zodiac's job.
- **Access enforcement for personal records.** Conventions and attribution for now; enforcement waits for persistent beings and a real need.
- **Getting writes out of a container.** A list of writable sub-trees could mirror `uses`. It waits until containers are real.
- **Migrating an existing constellation.** That is its own design and experimentation process once this model has been tried.
- **A trademark and registry check on the name.** A web search found no project called Zodiac in the agent space; nothing more thorough has been done.
