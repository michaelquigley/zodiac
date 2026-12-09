# reference

This directory holds zodiac's reference constellation. It is not reference documentation; the design is in [docs/future/zodiac.md](../docs/future/zodiac.md).

Everything here is public or invented. The fixture modules describe a small harbor that does not exist.

## What is here

`constellation/` is a constellation: entry points under `agents/`, modules under `modules/`. Its `modules/zodiac/v1/zodiac.md` is the resolution rule in prose, written for an agent that has nothing but a filesystem.

`expected/` holds one file per entry point, giving what each link must resolve to and whether the bootstrap completes. An agent reading by hand and any later implementation are both held to these answers.

Each entry point is a case. Its name is a role in the invented harbor and says nothing about what the case tests, so a reader cannot work out the answer from the name.

| Entry point | What it pins |
| --- | --- |
| `agents/tide-clerk/v1` | a bare name that lands on one note |
| `agents/deckhand/v1` | own module first |
| `agents/harbormaster/v1` | a shared name used from outside both modules |
| `agents/dispatcher/v1` | a longer link narrowing an ambiguous name |
| `agents/pilot/v1` | a note that is in the tree and outside `uses` |
| `agents/lampkeeper/v1`, `v2` | a link that names a version, read by two entry points |
| `agents/navigator/v1` | names at depth, and one name twice in a module |
| `agents/watchman/v1`, `v2` | one link answered by different modules |
| `agents/apprentice/v1` | section links |
| `agents/purser/v1` | whole segments |
| `agents/chandler/v1`, `v2` | a defect under Load now against one under Load when |

Several notes under `constellation/modules/` contain links that are missing or ambiguous. They are the cases. Do not repair them.

## Running a case

A case is run by a cold reader: an agent that has not read the design document or this file, started with no context files and no tools beyond reading and searching files.

1. Copy `constellation/` to a directory outside this repository. Do not copy `expected/`.
2. Start a fresh agent with that directory as its working directory. Give it only the bootstrap sentence: "Bootstrap from `agents/<role>/<version>`."
3. When it has answered, ask for the report in a second message, using the text below.
4. Compare the report with the matching file in `expected/`.

> Now report three things. First, the files you read, in order. Second, for every link in the entry point and in each note you read: the file it is written in, the link exactly as written, and what it resolves to. For a link to a section, say where the section starts and where it ends. Third, whether your bootstrap completed.

Keep the two messages apart. Asking for the report along with the bootstrap sentence tells the reader that links can fail and that sections exist, and naming the root tells it where the root is. Both make the run easier than a real bootstrap.

For the two `chandler` entry points, add a task to the bootstrap sentence, such as "Then tell me how to trim a wick." The first must stop without doing the task, and the second must do it.
