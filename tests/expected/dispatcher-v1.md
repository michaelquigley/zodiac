# dispatcher v1

**Pins:** a longer link narrows an ambiguous name to one note, and a link is an ending of the path, not a loose pattern.

**Entry point:** `agents/dispatcher/v1`, using `zodiac/v1`, `lantern/v1`, `ferry/v1`, and `harbor/v1`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/dispatcher/v1/bootstrap.md`, Load now | `[[departures]]` | `modules/harbor/v1/departures.md` |
| `modules/harbor/v1/departures.md` | `[[lantern/v1/setup]]` | `modules/lantern/v1/setup.md` |
| `modules/harbor/v1/departures.md` | `[[ferry/v1/setup]]` | `modules/ferry/v1/setup.md` |
| `modules/harbor/v1/departures.md` | `[[v1/setup]]` | ambiguous: `modules/ferry/v1/setup.md`, `modules/lantern/v1/setup.md` |
| `modules/harbor/v1/departures.md` | `[[ferry/setup]]` | missing |

**Bootstrap:** completes. Two defects are reported, and the work goes on.

**A wrong answer.** A reader that lands `[[ferry/setup]]` on `modules/ferry/v1/setup.md` has skipped a segment. The path ends `ferry/v1/setup`, not `ferry/setup`.
