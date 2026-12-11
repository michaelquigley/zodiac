---
entry: agents/harbormaster/v1
bootstrap: completes
links:
  - in: agents/harbormaster/v1/bootstrap.md
    list: load-now
    link: arrivals
    lands: modules/harbor/v1/arrivals.md
  - in: agents/harbormaster/v1/bootstrap.md
    list: load-when
    link: setup
    defect: ambiguous
    candidates:
      - modules/ferry/v1/setup.md
      - modules/lantern/v1/setup.md
  - in: modules/harbor/v1/arrivals.md
    link: setup
    defect: ambiguous
    candidates:
      - modules/ferry/v1/setup.md
      - modules/lantern/v1/setup.md
  - in: modules/harbor/v1/arrivals.md
    link: crossing
    lands: modules/ferry/v1/crossing.md
---

# harbormaster v1

**Pins:** a name shared by two modules is a defect when a link from outside both uses it. A link that finds nothing in its own module falls through to the rest of the scope.

**Entry point:** `agents/harbormaster/v1`, using `zodiac/v1`, `lantern/v1`, `ferry/v1`, and `harbor/v1`. Both `lantern/v1` and `ferry/v1` hold a note called `setup`, and `harbor/v1` does not.

**Bootstrap:** completes. Neither defect is in a Load now link, so both are reported and the work goes on.

**A wrong answer.** A reader that picks one of the two `setup` notes, by order in `uses` or by any other tie-break, has chosen where the rule says never to choose.
