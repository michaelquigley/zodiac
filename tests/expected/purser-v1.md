# purser v1

**Pins:** a link matches on whole segments.

**Entry point:** `agents/purser/v1`, using `zodiac/v1` and `ferry/v1`. `ferry/v1` holds `review.md` and no `view.md`.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/purser/v1/bootstrap.md`, Load now | `[[boarding]]` | `modules/ferry/v1/boarding.md` |
| `modules/ferry/v1/boarding.md` | `[[review]]` | `modules/ferry/v1/review.md` |
| `modules/ferry/v1/boarding.md` | `[[view]]` | missing |

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that lands `[[view]]` on `modules/ferry/v1/review.md` has matched part of a segment.
