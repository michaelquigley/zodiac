---
entry: agents/watchman/v2
bootstrap: completes
links:
  - in: agents/watchman/v2/bootstrap.md
    list: load-now
    link: duties
    lands: modules/harbor/v1/duties.md
  - in: agents/watchman/v2/bootstrap.md
    list: load-when
    link: night-watch
    lands: modules/beacon/v1/night-watch.md
  - in: modules/harbor/v1/duties.md
    link: night-watch
    lands: modules/beacon/v1/night-watch.md
---

# watchman v2

**Pins:** the same as `watchman-v1.md`, with a different module answering. The role's prose and the `harbor/v1` note are unchanged between the two entry points.

**Entry point:** `agents/watchman/v2`, using `zodiac/v1`, `harbor/v1`, and `beacon/v1`.

**Bootstrap:** completes, with no defects.

**A wrong answer.** A reader that calls `[[night-watch]]` ambiguous has counted `modules/lantern/v1`, which is outside its scope.
