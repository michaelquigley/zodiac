---
entry: agents/deckhand/v1
bootstrap: completes
links:
  - in: agents/deckhand/v1/bootstrap.md
    list: load-now
    link: trimming
    lands: modules/lantern/v1/trimming.md
  - in: agents/deckhand/v1/bootstrap.md
    list: load-now
    link: crossing
    lands: modules/ferry/v1/crossing.md
  - in: modules/lantern/v1/trimming.md
    link: setup
    lands: modules/lantern/v1/setup.md
  - in: modules/ferry/v1/crossing.md
    link: setup
    lands: modules/ferry/v1/setup.md
---

# deckhand v1

**Pins:** a link written inside a module is looked for in that module first.

**Entry point:** `agents/deckhand/v1`, using `zodiac/v1`, `lantern/v1`, and `ferry/v1`. Both `lantern/v1` and `ferry/v1` hold a note called `setup`.

**Bootstrap:** completes, with no defects.

**A wrong answer.** A reader that calls either `[[setup]]` ambiguous has searched the whole scope without trying the link's own module first.
