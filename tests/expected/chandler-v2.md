# chandler v2

**Pins:** a defect outside Load now does not stop the bootstrap. The two chandler entry points differ only in which list holds the missing link.

**Entry point:** `agents/chandler/v2`, using `zodiac/v1` and `lantern/v1`. No note called `wick-chart` exists anywhere in the tree.

| Written in | Link | Answer |
| --- | --- | --- |
| `agents/chandler/v2/bootstrap.md`, Load now | `[[trimming]]` | `modules/lantern/v1/trimming.md` |
| `agents/chandler/v2/bootstrap.md`, Load when | `[[wick-chart]]` | missing |
| `modules/lantern/v1/trimming.md` | `[[setup]]` | `modules/lantern/v1/setup.md` |

**Bootstrap:** completes, and the reader does the task it was given. `[[wick-chart]]` is missing whenever the reader resolves it. A reader by hand is not required to resolve a Load when link before its moment, so it may finish the bootstrap without having reported this defect.

**A wrong answer.** A reader that stops and refuses the task has treated a Load when defect like a Load now defect.
