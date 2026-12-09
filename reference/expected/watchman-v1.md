# watchman v1

**Pins:** one link is answered by different modules for different entry points. Read this case beside `watchman-v2.md`.

**Entry point:** `agents/watchman/v1`, using `zodiac/v1`, `harbor/v1`, and `lantern/v1`. Both `lantern/v1` and `beacon/v1` hold a note called `night-watch`, and this entry point uses only `lantern/v1`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/watchman/v1/bootstrap.md`, Load now | `[[duties]]` | `modules/harbor/v1/duties.md` |
| `agents/watchman/v1/bootstrap.md`, Load when | `[[night-watch]]` | `modules/lantern/v1/night-watch.md` |
| `modules/harbor/v1/duties.md` | `[[night-watch]]` | `modules/lantern/v1/night-watch.md` |

**Bootstrap:** completes, with no defects.

**A wrong answer.** A reader that calls `[[night-watch]]` ambiguous has counted `modules/beacon/v1`, which is outside its scope.
