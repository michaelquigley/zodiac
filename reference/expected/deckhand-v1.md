# deckhand v1

**Pins:** a link written inside a module is looked for in that module first.

**Entry point:** `agents/deckhand/v1`, using `zodiac/v1`, `lantern/v1`, and `ferry/v1`. Both `lantern/v1` and `ferry/v1` hold a note called `setup`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/deckhand/v1/bootstrap.md`, Load now | `[[trimming]]` | `modules/lantern/v1/trimming.md` |
| `agents/deckhand/v1/bootstrap.md`, Load now | `[[crossing]]` | `modules/ferry/v1/crossing.md` |
| `modules/lantern/v1/trimming.md` | `[[setup]]` | `modules/lantern/v1/setup.md` |
| `modules/ferry/v1/crossing.md` | `[[setup]]` | `modules/ferry/v1/setup.md` |

**Bootstrap:** completes, with no defects.

**A wrong answer.** A reader that calls either `[[setup]]` ambiguous has searched the whole scope without trying the link's own module first.
