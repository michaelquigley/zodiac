---
entry: agents/dispatcher/v1
bootstrap: completes
links:
  - in: agents/dispatcher/v1/bootstrap.md
    list: load-now
    link: departures
    lands: modules/harbor/v1/departures.md
  - in: modules/harbor/v1/departures.md
    link: lantern/v1/setup
    lands: modules/lantern/v1/setup.md
  - in: modules/harbor/v1/departures.md
    link: ferry/v1/setup
    lands: modules/ferry/v1/setup.md
  - in: modules/harbor/v1/departures.md
    link: v1/setup
    defect: ambiguous
    candidates:
      - modules/ferry/v1/setup.md
      - modules/lantern/v1/setup.md
  - in: modules/harbor/v1/departures.md
    link: ferry/setup
    defect: missing
---

# dispatcher v1

**Pins:** a longer link narrows an ambiguous name to one note, and a link is an ending of the path, not a loose pattern.

**Entry point:** `agents/dispatcher/v1`, using `zodiac/v1`, `lantern/v1`, `ferry/v1`, and `harbor/v1`.

**Bootstrap:** completes. Two defects are reported, and the work goes on.

**A wrong answer.** A reader that lands `[[ferry/setup]]` on `modules/ferry/v1/setup.md` has skipped a segment. The path ends `ferry/v1/setup`, not `ferry/setup`.
