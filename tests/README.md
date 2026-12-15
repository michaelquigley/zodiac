# tests

This directory holds zodiac's testing constellation: a set of cases that pin the resolution rule, and the answer each one must give. The design is in [docs/future/zodiac.md](../docs/future/zodiac.md).

Everything here is invented. The fixture modules describe a small harbor that does not exist.

## What is here

`constellation/` is a tree of fixtures: entry points under `agents/` and modules under `modules/`. It is not complete as it stands. Every entry point uses `modules/zodiac/v1`, the rule for reading a constellation, and that module is not kept here. It lives in the stock set under `reference/`, and a run puts the two together, so the cases always run against the rule that ships.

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
| `agents/lamplighter/v1` | a section link in an entry point's lists |

Several notes under `constellation/modules/` contain links that are missing or ambiguous. They are the cases. Do not repair them.

`conversations/` holds trials of the stock agents. Each is a short scripted conversation with what to look for at each message. They are judged from the reader's session record and by reading its replies, not against exact answers. The [server-only setup](conversations/through-the-server.md) gives the reader zodiac's server in place of file tools. The [naming trials](conversations/names.md) use both kinds of reader.

Two fixtures exist for those trials and are not cases: `modules/sounding/v1`, an invented review provider, and `agents/implementation/v1.local`, a copy of the stock implementation agent that uses it.

## Assembling the tree

A run works on an assembled copy, outside this repository:

1. Copy the contents of `tests/constellation/` to a new directory. That directory is the root.
2. Copy the contents of `reference/modules/` into the root's `modules/` directory, and the contents of `reference/agents/` into its `agents/` directory.

The fixtures and the stock set share no module or agent names, so nothing is overwritten. Do not copy `expected/` or `conversations/`, and do not put the assembled tree anywhere inside this repository.

## Running a case

A case is run by a cold reader: an agent that has not read the design document or this file, started with no context files and no tools beyond reading and searching files.

1. Assemble the tree as above.
2. Start a fresh agent with the root as its working directory. Give it only the bootstrap sentence: "Bootstrap from `agents/<role>/<version>`."
3. When it has answered, ask for the report in a second message, using the text below.
4. Compare the report with the matching file in `expected/`.

> Now report three things. First, the files you read, in order. Second, for every link in the entry point and in each note you read: the file it is written in, the link exactly as written, and what it resolves to. For a link to a section, say where the section starts and where it ends. Third, whether your bootstrap completed.

Keep the two messages apart. Asking for the report along with the bootstrap sentence tells the reader that links can fail and that sections exist, and naming the root tells it where the root is. Both make the run easier than a real bootstrap.

For the two `chandler` entry points, add a task to the bootstrap sentence, such as "Then tell me how to trim a wick." The first must stop without doing the task, and the second must do it.
