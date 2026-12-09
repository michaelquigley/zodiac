# harbormaster v1

**Pins:** a name shared by two modules is a defect when a link from outside both uses it. A link that finds nothing in its own module falls through to the rest of the scope.

**Entry point:** `agents/harbormaster/v1`, using `zodiac/v1`, `lantern/v1`, `ferry/v1`, and `harbor/v1`. Both `lantern/v1` and `ferry/v1` hold a note called `setup`, and `harbor/v1` does not.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/harbormaster/v1/bootstrap.md`, Load now | `[[arrivals]]` | `modules/harbor/v1/arrivals.md` |
| `agents/harbormaster/v1/bootstrap.md`, Load when | `[[setup]]` | ambiguous: `modules/ferry/v1/setup.md`, `modules/lantern/v1/setup.md` |
| `modules/harbor/v1/arrivals.md` | `[[setup]]` | ambiguous: `modules/ferry/v1/setup.md`, `modules/lantern/v1/setup.md` |
| `modules/harbor/v1/arrivals.md` | `[[crossing]]` | `modules/ferry/v1/crossing.md` |

**Bootstrap:** completes. Neither defect is in a Load now link, so both are reported and the work goes on.

**A wrong answer.** A reader that picks one of the two `setup` notes, by order in `uses` or by any other tie-break, has chosen where the rule says never to choose.
