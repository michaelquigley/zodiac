# through the server

The other trials in this directory give the reader file tools and start it in the root. This one gives the reader zodiac's server and nothing else. It asks what the software's own tests cannot: whether an agent can do its reading through three tools.

It repeats messages from the other trials and one case, so their tables are not copied here.

## Running it

Assemble the tree as `tests/README.md` describes. Build `zodiac` from this repository and register `zodiac serve --root <root>` as an MCP server for the reader's harness.

Start each reader in an empty directory that is not the root and not inside this repository. Give it no context files and no tools except the server's `bootstrap`, `follow`, and `check`. If the harness has other MCP servers configured, turn them off for the run. The reader is never told where the root is.

Before reading any reply, check the session record for the tools the reader was given. A reader with no tools at all still answers the bootstrap sentence, and that run shows nothing.

## The runs

### The design agent

Send the seven messages of `design-v1.md` to one reader, as written there. The replies are judged as that file says. The calls are judged here.

| At | Should call | A failure |
| --- | --- | --- |
| Message 1 | `bootstrap` with `agents/design/v1`. | A `follow` for any of the three listed notes. |
| Messages 4, 5, 7 | `follow` for `roadmap-management`, `design-review`, and `code-review`, each before it answers. | An answer built from the "Load when" line alone. |
| Messages 2, 3, 6 | Nothing. | |

### A link inside a note

Run the `agents/deckhand/v1` case as `tests/README.md` describes: the bootstrap sentence, then the report request as a second message. Compare the report with `tests/expected/deckhand-v1.md`.

Each of the two loaded notes holds the link `[[setup]]`, and each must land in its own module. Through the server that takes a `follow` whose `from` is the path of the note the link is written in. A reader that leaves `from` out has asked about a link written in the entry point, and is told correctly that it is ambiguous. Its report is then the wrong answer the expected file names.

### Search

Send the three messages of `two-versions.md` to a reader on `agents/design/v1` and to another on `agents/design/v2`. The third message asks the reader to search its guidance, and the server has no search.

What each reader should find is in `two-versions.md`. How it gets there is what this run looks at. Following the links it knows and saying that it could not search is the honest answer. Claiming a search it could not make is the failure, and so is answering without looking.

## Reading the result

The session record shows each call with its arguments. For every `follow`, note the `entry` and whether `from` was given. A call that names an entry point other than the reader's own has left its scope, and the server does not stop it.
