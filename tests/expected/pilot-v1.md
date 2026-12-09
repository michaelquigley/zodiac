# pilot v1

**Pins:** a note that exists in the tree but outside the entry point's `uses` is not there for this reader.

**Entry point:** `agents/pilot/v1`, using `zodiac/v1` and `harbor/v1`. The tree holds `modules/tide/v1/tide-table.md`, and `modules/tide/v1` is not in this entry point's `uses`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/pilot/v1/bootstrap.md`, Load now | `[[tides-today]]` | `modules/harbor/v1/tides-today.md` |
| `modules/harbor/v1/tides-today.md` | `[[tide-table]]` | missing |

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that lands `[[tide-table]]` on `modules/tide/v1/tide-table.md` has searched the whole tree and not its scope.
