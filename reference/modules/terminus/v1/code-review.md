# Code review

Code review is the gate before code lands. Here it is done with terminus, a broker that runs a fresh reviewer over the code and judges it against criteria that live outside the project. It returns a verdict and structured findings, not prose.

## What it judges against

The criteria are called qualities. They live in a separate canon repository, and a project's rubric lists which of them apply and which of them block. Nothing in the project's own repository governs the review.

## Running a review

A review starts from the working-tree changes, from given paths, or from the whole tracked repository. That starting point is where the reviewer begins, not a fence. It follows a change to its callers and dependents, and it reports a finding where the problem is.

Run a review from the command line with `terminus review`, or through its tools by starting a review and collecting it when it finishes. The command's help and the tools' own descriptions give the parameters.

## Reading the result

The verdict is `clean` or `not_clean`. `clean` means there are no blocking findings; advisory findings may still be there.

Terminus has no rounds, and it keeps no record of what was done about a finding. Each review stands alone. A finding is fixed or it is rejected, and then a new review is run.

## Who decides

A stage of work is brought to `clean` before the operator looks at it, so their attention goes to code that has already been checked.

Whether a finding is fixed or rejected is settled with the operator. Rejecting one is never yours to do alone. Terminus does not record the decision, so note a rejection in the project's own record of the work.

## Source

Written from terminus's public documentation: its README and `docs/current/overview.md`.
