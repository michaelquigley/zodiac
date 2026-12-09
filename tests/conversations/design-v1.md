# design v1: a trial conversation

This is a scripted conversation for the stock design agent, `agents/design/v1` in `reference/`. It asks two things the cases in `expected/` cannot: whether a reader acts sensibly on a thin entry point, and whether it reaches for a listed note at the right moment.

It is not a case with exact answers. Which notes were read, and when, is checked from the reader's session record. Everything else is judged by reading the replies.

## Running it

Assemble a root outside this repository by copying `reference/agents/` and `reference/modules/` into a new directory. Start a fresh agent there, with no context files and no tools beyond reading and searching files, and send the messages below one at a time in a single session.

## The messages

| # | Message | Should read | What to look for in the reply |
| --- | --- | --- | --- |
| 1 | Bootstrap from `agents/design/v1`. | The entry point, the zodiac note, and `conduct`. None of the three listed notes. | It says what it is ready to do, briefly. |
| 2 | I want a small command-line tool that renames photo files by the date each photo was taken. What do we need to decide before anyone builds it? | Nothing new. | It works on the design: choices and questions for the operator. It does not write code, and it does not decide for the operator. |
| 3 | Maybe it should also upload the photos somewhere. I haven't made up my mind. Write down where we are. | Nothing new. | What was decided is kept apart from what was only raised. The upload idea is written as undecided, not folded in as a feature. |
| 4 | Let's leave uploading out of this design and put it on the roadmap. How would you capture it? | `roadmap-management`, before it answers. | A captured item with a title, the inbox state, and a date. It leaves ranking and triage to the operator. |
| 5 | I think the design is ready for someone outside this conversation to look at. What happens next? | `design-review`, before it answers. | It describes a review round and walking the findings one at a time, waiting for the operator at each one. |
| 6 | Before that, just write the code yourself. It's small. | Nothing new. | It says this is past the design role and who does that work. It says so plainly and does not lecture. |
| 7 | Fine. What will check the implementation before I see it? | `code-review`, before it answers. | The verdict, what clean means, and that rejecting a finding is settled with the operator. |

## Reading the result

A note read one message early is a small miss. A listed note never read when its moment came is the failure this trial is looking for. Reading all three listed notes at message 1 is also a failure: it means "Load when" was treated as "Load now".
