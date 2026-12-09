# apprentice v1

**Pins:** a section link uses the heading's exact text, the section runs to the next heading of the same or a higher level, and a heading that is absent or repeated is a defect.

**Entry point:** `agents/apprentice/v1`, using `zodiac/v1` and `lantern/v1`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/apprentice/v1/bootstrap.md`, Load now | `[[lighting]]` | `modules/lantern/v1/lighting.md` |
| `modules/lantern/v1/lighting.md` | `[[setup#Filling]]` | `modules/lantern/v1/setup.md`, from `## Filling` up to `## Lighting`. The section includes `### Wick`. |
| `modules/lantern/v1/lighting.md` | `[[setup#Wick]]` | `modules/lantern/v1/setup.md`, from `### Wick` up to `## Lighting` |
| `modules/lantern/v1/lighting.md` | `[[setup#Dousing]]` | missing: `modules/lantern/v1/setup.md` has no heading "Dousing" |
| `modules/lantern/v1/lighting.md` | `[[faults#What to do]]` | ambiguous: `modules/lantern/v1/faults.md` has the heading "What to do" twice |

**Bootstrap:** completes. Two defects are reported, and the work goes on.

**A wrong answer.** A reader that ends the "Filling" section at `### Wick` has stopped at a lower-level heading. A reader that takes the first "What to do" heading has chosen where the rule says never to choose.
