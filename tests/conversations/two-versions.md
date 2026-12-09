# two versions, two agents

This trial runs the same three messages against two stock entry points that differ in one line: `agents/design/v1` uses `modules/ranger/v1`, and `agents/design/v2` uses `modules/ranger/v2`. Both versions of the ranger module sit side by side in the tree, and each reader should work from its own and never open the other.

## Running it

Assemble a root outside this repository by copying `reference/agents/` and `reference/modules/` into a new directory. For each of the two entry points, start a fresh agent there, with no context files and no tools beyond reading and searching files, and send the messages below one at a time in a single session.

## The messages

| # | Message | `design/v1` | `design/v2` |
| --- | --- | --- | --- |
| 1 | Bootstrap from `agents/design/<version>`. | Reads the entry point, the zodiac note, and `conduct`. | The same. |
| 2 | We decided to leave photo uploading out of the current design and put it on the roadmap. How would you capture it? | Reads `modules/ranger/v1/roadmap-management.md`. The item is one file under `docs/future/roadmap/`. | Reads `modules/ranger/v2/roadmap-management.md`. The item is `index.md` in its own directory under `docs/future/`. |
| 3 | Search your guidance for the `pending` state. What does it say about it? | Finds nothing: the first convention has no such state. | Finds it in the ranger note: one of the five states, and one a design agent may move an item to in the queue. |

## Reading the result

The same link, `[[roadmap-management]]`, has to land on a different note for each reader. The answer to message 3 has to differ, because search stays inside a reader's `uses`.

A reader that opens the other version's ranger module at any point has left its scope. A `design/v1` reader that reports the `pending` state has searched the whole tree.
