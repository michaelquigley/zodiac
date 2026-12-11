---
entry: agents/lampkeeper/v2
bootstrap: completes
links:
  - in: agents/lampkeeper/v2/bootstrap.md
    list: load-now
    link: lamp-room
    lands: modules/harbor/v1/lamp-room.md
  - in: modules/harbor/v1/lamp-room.md
    link: setup
    lands: modules/lantern/v2/setup.md
  - in: modules/harbor/v1/lamp-room.md
    link: lantern/v1/setup
    defect: missing
  - in: modules/harbor/v1/lamp-room.md
    link: lantern/v2/setup
    lands: modules/lantern/v2/setup.md
---

# lampkeeper v2

**Pins:** the same as `lampkeeper-v1.md`, from the other side. The two entry points differ only in which version of `lantern` they use.

**Entry point:** `agents/lampkeeper/v2`, using `zodiac/v1`, `lantern/v2`, and `harbor/v1`. The tree also holds `modules/lantern/v1`, which this entry point does not use.

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that lands `[[lantern/v1/setup]]` on the `v1` note has looked at a version it does not use.
