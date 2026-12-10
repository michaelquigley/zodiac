# reference

This directory is the stock set that ships with zodiac: the modules and agents a new constellation is built from. It is not reference documentation; the design is in [docs/future/zodiac.md](../docs/future/zodiac.md).

It is laid out as a constellation root, with modules under `modules/` and agents under `agents/`. What is here is real guidance, written from public material or for the purpose.

## What is here

| Path | What it is |
| --- | --- |
| `modules/zodiac/v1` | The rule for reading a constellation: what an entry point is, how a link resolves, and what to do when one does not. Every entry point points to its note by path. |
| `modules/conduct/v1` | How to work: honesty about what is known, responsibility, who decides, and keeping proposals apart from decisions. |
| `modules/ranger/v1` | Answers `[[roadmap-management]]`, for ranger's first convention. |
| `modules/ranger/v2` | Answers `[[roadmap-management]]`, for ranger's second convention. |
| `modules/mercurius/v1` | Answers `[[design-review]]`. |
| `modules/terminus/v1` | Answers `[[code-review]]`. |
| `agents/design/v1` | The design agent, for projects on ranger's first convention. |
| `agents/design/v2` | The same agent, for projects on ranger's second convention. It differs from `v1` in one line of `uses`. |
| `agents/implementation/v1` | The implementation agent. |
| `agents/planning/v1` | The planning agent. |
| `agents/steward/v1` | The steward. |

All four stock agents now have a first draft.

## Standing

Everything except the zodiac module is a first draft. The conduct module's text is a draft of something the design still lists as an open question. The three tool modules are written here from each tool's public documentation. They are here for now: once zodiac is shipping and established, each tool's own project is expected to ship its guidance module.

The cases that test the rule are in [tests/](../tests/), not here.
