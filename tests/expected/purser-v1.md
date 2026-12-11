---
entry: agents/purser/v1
bootstrap: completes
links:
  - in: agents/purser/v1/bootstrap.md
    list: load-now
    link: boarding
    lands: modules/ferry/v1/boarding.md
  - in: modules/ferry/v1/boarding.md
    link: review
    lands: modules/ferry/v1/review.md
  - in: modules/ferry/v1/boarding.md
    link: view
    defect: missing
---

# purser v1

**Pins:** a link matches on whole segments.

**Entry point:** `agents/purser/v1`, using `zodiac/v1` and `ferry/v1`. `ferry/v1` holds `review.md` and no `view.md`.

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that lands `[[view]]` on `modules/ferry/v1/review.md` has matched part of a segment.
