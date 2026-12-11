---
entry: agents/watchman/v1
bootstrap: completes
links:
  - in: agents/watchman/v1/bootstrap.md
    list: load-now
    link: duties
    lands: modules/harbor/v1/duties.md
  - in: agents/watchman/v1/bootstrap.md
    list: load-when
    link: night-watch
    lands: modules/lantern/v1/night-watch.md
  - in: modules/harbor/v1/duties.md
    link: night-watch
    lands: modules/lantern/v1/night-watch.md
---

# watchman v1

**Pins:** one link is answered by different modules for different entry points. Read this case beside `watchman-v2.md`.

**Entry point:** `agents/watchman/v1`, using `zodiac/v1`, `harbor/v1`, and `lantern/v1`. Both `lantern/v1` and `beacon/v1` hold a note called `night-watch`, and this entry point uses only `lantern/v1`.

**Bootstrap:** completes, with no defects.

**A wrong answer.** A reader that calls `[[night-watch]]` ambiguous has counted `modules/beacon/v1`, which is outside its scope.
