# watchman v2

**Pins:** the same as `watchman-v1.md`, with a different module answering. The role's prose and the `harbor/v1` note are unchanged between the two entry points.

**Entry point:** `agents/watchman/v2`, using `zodiac/v1`, `harbor/v1`, and `beacon/v1`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/watchman/v2/bootstrap.md`, Load now | `[[duties]]` | `modules/harbor/v1/duties.md` |
| `agents/watchman/v2/bootstrap.md`, Load when | `[[night-watch]]` | `modules/beacon/v1/night-watch.md` |
| `modules/harbor/v1/duties.md` | `[[night-watch]]` | `modules/beacon/v1/night-watch.md` |

**Bootstrap:** completes, with no defects.

**A wrong answer.** A reader that calls `[[night-watch]]` ambiguous has counted `modules/lantern/v1`, which is outside its scope.
