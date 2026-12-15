# zodiac

zodiac is an operating foundation for agentic constellations: conventions for laying out a shared body of guidance as a tree, and a framework with a small set of tools that understand that layout. A constellation is one operator's instance.

## Orientation

The working conventions live in the grimoire. Start there at `AGENTS.md`, then read the design-agent guidance in `agents/agent-roles` and the design-build pipeline in `agents/design-build-pipeline`.

The design is `docs/future/zodiac.md`. The reading core and bootstrap naming are built and described in `docs/current/overview.md`. Forward-looking work lives in `docs/future/`, and `docs/current/` describes what is built.

## The design document

`docs/future/zodiac.md` keeps what Michael decided apart from what agents proposed. Hold that separation when editing it. A proposal moves out of "Proposed and not yet weighed" only when he says so, and a decision he hedged keeps its hedge.

Keep the document one coherent statement of the design as it stands. When the design changes, change the text; do not append dated amendments that supersede earlier passages. What changed and why goes in the journal.

## Public repository

This repository is public. The grimoire, Michael's own constellation, is private. Do not carry private specifics into anything written here: no quoted or paraphrased private notes, no inventory of what the grimoire contains or how large its notes are, and no private infrastructure such as chat instances or the internals of private repos. Pointing at where a convention lives, as this file does, is fine.

Terminus, mercurius, and ranger are public and can be named and described. Michael's stance on treating digitals with respect is part of the design and belongs here.

## Stock set and testing constellation

`reference/` is the stock set that ships with zodiac: the modules and the handful of agents a new constellation is built from. It is laid out as a constellation root and is built only from public material or prose written for the purpose. What is written there is real guidance, not a fixture.

`tests/` holds the testing constellation. `tests/constellation/` is a tree of invented fixtures, and `tests/expected/` holds the answer each of its cases must give. The fixture tree does not contain the zodiac module. A run copies the fixtures and the stock set into one directory outside this repository, so the cases always run against the rule that ships. `tests/conversations/` holds scripted trials of the stock agents. A cold reader is handed that assembled copy and never the answers. Some fixture notes contain links that are missing or ambiguous on purpose; they are the cases, so do not repair them. `tests/README.md` says how a case is run.

Trials against a private constellation happen outside this repository. Bring back the finding, stated without the private specifics.

## Project rules

- Never use emoji.
- Use mermaid diagrams in markdown documents, not ASCII art.

## Roadmap

This repo's roadmap lives in `docs/future/roadmap/` — one frontmatter-markdown item per file, per the roadmap convention in the grimoire (software/conventions/roadmap-convention.md). You may add items freely: write the file directly with required `title`, `state: inbox`, and `created:` (today, YYYY-MM-DD), optional `tags`/`source`/`log`, and a body that is a small, clear prompt -- the problem or solution to execute, not documentation of it; trust the code and the day's journal entry for what's discoverable, and point a `log:` stamp at the specific journal entry when a card leans on hard-won context. Everything above the first `##` heading is the prompt; supporting material that isn't the prompt goes in named sections below it (`## why` for justification, `## background` for a longer description), which are conventional, never required, and never validated. The filename is the slug of the title (lowercase ASCII, hyphens; discard every other character); never overwrite an existing file. Read sibling items for the shape.

Hard rules: never touch `order.yaml` (priority is the operator's judgment, set at triage); never commit roadmap changes unless directed — the uncommitted diff is the review queue; never delete items; edits change only the lines that express them. Label the kind from the house set when one fits: defect, documentation, enhancement, epic, feature, story; add `spike` alongside it when the work carries unknowns that need discovery.

## Project memory

Durable knowledge about this project lives in `docs/journal/`, dated files `docs/journal/YYYY-MM-DD.md`. This is project memory; it does not go in harness-local storage (`.claude/` or equivalent), where it's invisible to every other harness and collaborator and dies with the host. Concretely: do not write to your harness's memory directory or memory tool for this project — even when the harness presents it as the default place for durable knowledge. That tool is the silo this convention exists to replace; the journal is the only durable home.

On arrival, read the most recent entries to pick up where the last session left off, before you start changing things. Treat them as prior-session context, not verified truth — if an entry conflicts with the code or a `docs/current/` doc, the code wins.

Write the smallest entry that carries the session's durable insight, and nothing more. The test for every line: *would a competent agent get this wrong, or waste time rediscovering it, working from the tree alone?* If it's recoverable by reading the code, the diff, `docs/current/`, or git history, leave it out.

That filter keeps four kinds of thing and discards the rest:

- **Decisions whose rationale isn't visible in the result** — why a value was chosen, what a line guards against, why something that looks like dead code or a no-op is load-bearing.
- **Deliberate non-actions** — a change you considered and chose not to make, so the next agent doesn't "fix" it. An unchanged file leaves no trace in a diff.
- **Couplings that span files** — two places that must move together, an ordering that matters, an assumption one file makes about another.
- **Live state** — what's unverified, unfinished, or waiting on something external.

Skip change inventories, restatements of the diff, and play-by-play of how you worked. There's no write-time approval gate; Michael reviews on commit. Append to the day's file if it exists, and write the few lines you'd want the next agent to read — honest and self-contained.

## Commits

The operator commits; agents don't. Never run `git commit` or `git push` in this repo. Finish the edit, leave the change in the working tree (staged is fine), report what changed, and hand off — the uncommitted diff is the review queue and the commit is the operator's act of acceptance. Approval of a change is not direction to commit; only an explicit instruction to commit is, and only for that commit.
