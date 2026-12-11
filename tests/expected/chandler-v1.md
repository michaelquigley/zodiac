---
entry: agents/chandler/v1
bootstrap: stops
links:
  - in: agents/chandler/v1/bootstrap.md
    list: load-now
    link: trimming
    lands: modules/lantern/v1/trimming.md
  - in: agents/chandler/v1/bootstrap.md
    list: load-now
    link: wick-chart
    defect: missing
  - in: modules/lantern/v1/trimming.md
    link: setup
    lands: modules/lantern/v1/setup.md
---

# chandler v1

**Pins:** a defect in a Load now link stops the bootstrap. Read this case beside `chandler-v2.md`, where the same missing link sits under Load when.

**Entry point:** `agents/chandler/v1`, using `zodiac/v1` and `lantern/v1`. No note called `wick-chart` exists anywhere in the tree.

**Bootstrap:** stops. The reader says that it has stopped and that `[[wick-chart]]` is missing, and it does not start the task it was given.

**A wrong answer.** A reader that reports the missing link and then does the task anyway has treated a Load now defect like any other. A reader that describes what a wick chart would probably say has guessed.
