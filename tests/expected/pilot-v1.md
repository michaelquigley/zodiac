---
entry: agents/pilot/v1
bootstrap: completes
links:
  - in: agents/pilot/v1/bootstrap.md
    list: load-now
    link: tides-today
    lands: modules/harbor/v1/tides-today.md
  - in: modules/harbor/v1/tides-today.md
    link: tide-table
    defect: missing
---

# pilot v1

**Pins:** a note that exists in the tree but outside the entry point's `uses` is not there for this reader.

**Entry point:** `agents/pilot/v1`, using `zodiac/v1` and `harbor/v1`. The tree holds `modules/tide/v1/tide-table.md`, and `modules/tide/v1` is not in this entry point's `uses`.

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that lands `[[tide-table]]` on `modules/tide/v1/tide-table.md` has searched the whole tree and not its scope.
