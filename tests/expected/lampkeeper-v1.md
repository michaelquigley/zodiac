# lampkeeper v1

**Pins:** one note read by two entry points gives different answers, and a link that names a version works only for a reader who uses that version. Read this case beside `lampkeeper-v2.md`.

**Entry point:** `agents/lampkeeper/v1`, using `zodiac/v1`, `lantern/v1`, and `harbor/v1`. The tree also holds `modules/lantern/v2`, which this entry point does not use.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/lampkeeper/v1/bootstrap.md`, Load now | `[[lamp-room]]` | `modules/harbor/v1/lamp-room.md` |
| `modules/harbor/v1/lamp-room.md` | `[[setup]]` | `modules/lantern/v1/setup.md` |
| `modules/harbor/v1/lamp-room.md` | `[[lantern/v1/setup]]` | `modules/lantern/v1/setup.md` |
| `modules/harbor/v1/lamp-room.md` | `[[lantern/v2/setup]]` | missing |

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that calls `[[setup]]` ambiguous between the two lantern versions, or lands `[[lantern/v2/setup]]` on the `v2` note, has looked at a version it does not use.
