# navigator v1

**Pins:** a name is found at any depth inside a module, and two notes with one name inside the same module make a link ambiguous until a longer link narrows it.

**Entry point:** `agents/navigator/v1`, using `zodiac/v1` and `almanac/v1`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/navigator/v1/bootstrap.md`, Load now | `[[reading]]` | `modules/almanac/v1/reading.md` |
| `modules/almanac/v1/reading.md` | `[[moon]]` | `modules/almanac/v1/tables/moon.md` |
| `modules/almanac/v1/reading.md` | `[[index]]` | ambiguous: `modules/almanac/v1/charts/index.md`, `modules/almanac/v1/tables/index.md` |
| `modules/almanac/v1/reading.md` | `[[tables/index]]` | `modules/almanac/v1/tables/index.md` |
| `modules/almanac/v1/reading.md` | `[[charts/index]]` | `modules/almanac/v1/charts/index.md` |

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that reports `[[moon]]` as missing has looked only at the top level of the module.
