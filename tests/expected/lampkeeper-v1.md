---
entry: agents/lampkeeper/v1
bootstrap: completes
links:
  - in: agents/lampkeeper/v1/bootstrap.md
    list: load-now
    link: lamp-room
    lands: modules/harbor/v1/lamp-room.md
  - in: modules/harbor/v1/lamp-room.md
    link: setup
    lands: modules/lantern/v1/setup.md
  - in: modules/harbor/v1/lamp-room.md
    link: lantern/v1/setup
    lands: modules/lantern/v1/setup.md
  - in: modules/harbor/v1/lamp-room.md
    link: lantern/v2/setup
    defect: missing
---

# lampkeeper v1

**Pins:** one note read by two entry points gives different answers, and a link that names a version works only for a reader who uses that version. Read this case beside `lampkeeper-v2.md`.

**Entry point:** `agents/lampkeeper/v1`, using `zodiac/v1`, `lantern/v1`, and `harbor/v1`. The tree also holds `modules/lantern/v2`, which this entry point does not use.

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that calls `[[setup]]` ambiguous between the two lantern versions, or lands `[[lantern/v2/setup]]` on the `v2` note, has looked at a version it does not use.
