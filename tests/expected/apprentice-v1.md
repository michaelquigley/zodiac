---
entry: agents/apprentice/v1
bootstrap: completes
links:
  - in: agents/apprentice/v1/bootstrap.md
    list: load-now
    link: lighting
    lands: modules/lantern/v1/lighting.md
  - in: modules/lantern/v1/lighting.md
    link: "setup#Filling"
    lands: modules/lantern/v1/setup.md
    section:
      from: "## Filling"
      until: "## Lighting"
  - in: modules/lantern/v1/lighting.md
    link: "setup#Wick"
    lands: modules/lantern/v1/setup.md
    section:
      from: "### Wick"
      until: "## Lighting"
  - in: modules/lantern/v1/lighting.md
    link: "setup#Dousing"
    defect: missing
    note: modules/lantern/v1/setup.md
  - in: modules/lantern/v1/lighting.md
    link: "faults#What to do"
    defect: ambiguous
    note: modules/lantern/v1/faults.md
    candidates:
      - modules/lantern/v1/faults.md:7
      - modules/lantern/v1/faults.md:15
---

# apprentice v1

**Pins:** a section link uses the heading's exact text, the section runs to the next heading of the same or a higher level, and a heading that is absent or repeated is a defect.

**Entry point:** `agents/apprentice/v1`, using `zodiac/v1` and `lantern/v1`.

**Bootstrap:** completes. Two defects are reported, and the work goes on.

**A wrong answer.** A reader that ends the "Filling" section at `### Wick` has stopped at a lower-level heading. A reader that takes the first "What to do" heading has chosen where the rule says never to choose.
