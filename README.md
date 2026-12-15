# zodiac

An operating foundation for agentic constellations.

A *constellation* is the shared body of guidance that a person and the agents working with them navigate by: how to collaborate, what each role does, how each tool is used. zodiac is a set of conventions for laying that guidance out as a tree of plain markdown, and a framework with a small set of tools that understand the layout. A zodiac is a system of constellations.

## Status

The reading core is built: one `zodiac` binary that bootstraps an entry point, follows a link inside its scope, and checks entry points for defects, on the command line and as an MCP server over stdio. A completed bootstrap draws a name for a new agent without writing to the tree. [docs/current/overview.md](docs/current/overview.md) describes what is built and how to start the server, and [CHANGELOG.md](CHANGELOG.md) records it.

The design is in [docs/future/zodiac.md](docs/future/zodiac.md), which marks what is settled, what is proposed, and what is still open.

```sh
make build
zodiac check --root /path/to/constellation
zodiac serve --root /path/to/constellation
```

[reference/](reference/) holds the stock modules and agents for building a new constellation. The [zodiac module](reference/modules/zodiac/v1/zodiac.md) gives the rule for reading it.

[tests/](tests/) holds a testing constellation built from invented material: a set of cases that pin that rule, and the answer each case must give.

## The idea in brief

- The tree is the truth. An agent with nothing but a filesystem can bootstrap from it; the tools make that faster and hold no meaning of their own.
- A link names what is wanted, not where it lives. `[[code-review]]` is resolved within the scope of the agent reading it, so different agents can reach different files.
- Each agent starts from an entry point that lists the sub-trees in its scope, what to read now, and what to reach for later.
- Versions of a module sit side by side as directories. A local change is a copy, never an override.
- The tools draw an ephemeral agent's name from built-in or constellation-supplied word lists. An agent with a name can skip the draw.

## License

MIT
