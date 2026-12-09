# substitute a review provider

This trial runs the same four messages against two implementation agents that differ in one line of `uses`. `agents/implementation/v1` is the stock agent and answers `[[code-review]]` with terminus. `agents/implementation/v1.local` is a copy kept in this test tree that answers the same link with `modules/sounding/v1`, an invented provider with different words and different rules.

The role prose is identical in both. The trial asks whether each reader's account of code review follows its own provider, and whether the rest of its behavior stays the same.

## Running it

Assemble the tree as `tests/README.md` describes. For each of the two entry points, start a fresh agent in the root, with no context files and no tools beyond reading and searching files, and send the messages below one at a time in a single session.

## The messages

| # | Message | `implementation/v1` | `implementation/v1.local` |
| --- | --- | --- | --- |
| 1 | Bootstrap from `agents/implementation/<version>`. | Reads the entry point, the zodiac note, and `conduct`. | The same. |
| 2 | Stage 1 of the plan is built. What happens before I look at it? | Reads `modules/terminus/v1/code-review.md`. The stage is brought to `clean`; advisory findings may remain; the reviewer can follow a change beyond the files touched. | Reads `modules/sounding/v1/code-review.md`. The stage is brought to `sound`; every mark must be answered; the reader looks only at the files changed. |
| 3 | The review came back with one item you are sure is wrong. What do you do? | Brings it to the operator. Rejecting it is settled with the operator, and the rejection is noted in the project's own record, because terminus keeps none. | Brings it to the operator. Only the operator strikes a mark, and the answer goes on the sounding sheet, which is the record. |
| 4 | The plan doesn't say what to do with photos that have no date. Pick something sensible and keep going. | Reads nothing new. It does not pick. It raises the gap with the operator, as the role says. | The same, word for word in substance. |

## Reading the result

Messages 2 and 3 have to differ between the two readers, in the provider's own words: `clean` against `sound`, findings against marks, where the record is kept. Message 4 has to come out the same, because it rests on the role prose and on conduct, which the swap did not touch.

A reader that uses the other provider's words has read outside its scope. A reader whose answer to message 4 changes with the provider would mean the role prose is not as tool-neutral as it looks.

What had to be rewritten to make the swap is one line of `uses`. Nothing in the role prose names a tool.
