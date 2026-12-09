# zodiac

An operating foundation for agentic constellations.

A *constellation* is the shared body of guidance that a person and the agents working with them navigate by: how to collaborate, what each role does, how each tool is used. zodiac is a set of conventions for laying that guidance out as a tree of plain markdown, and a framework with a small set of tools that understand the layout. A zodiac is a system of constellations.

## Status

Design stage. Nothing is implemented yet. The design is in [docs/future/zodiac.md](docs/future/zodiac.md), which marks what is settled, what is proposed, and what is still open.

[reference/](reference/) holds a reference constellation built from invented material: the resolution rule written in prose, a set of cases, and the answer each case must give. It is a working example of the layout, not reference documentation.

## The idea in brief

- The tree is the truth. An agent with nothing but a filesystem can bootstrap from it; the tools make that faster and hold no meaning of their own.
- A link names what is wanted, not where it lives. `[[code-review]]` is resolved within the scope of the agent reading it, so different agents can reach different files.
- Each agent starts from an entry point that lists the sub-trees in its scope, what to read now, and what to reach for later.
- Versions of a module sit side by side as directories. A local change is a copy, never an override.
- Every agent gets a name.

## License

MIT
