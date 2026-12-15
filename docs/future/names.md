# names

## What this is

This is the second slice of zodiac: an agent is given a name when it bootstraps. The design is in [zodiac.md](zodiac.md) under "Names". This document works that section out far enough to build from. It keeps what Michael decided in conversation apart from what the design agent proposed. He has read it and called it reasonable.

The slice is small. Nothing is written when a name is drawn, so there is no roster and no service, and `bootstrap` stays the one read-only call the [reading core](../current/overview.md) built. Michael's call is that it is probably reasonable to build straight from this document, with no work order.

## Decided

Michael decided these in conversation. He called the approach reasonable on the condition that nothing is recorded when a name is drawn, and it keeps that standing as the working approach.

- **A name is drawn by chance when an agent bootstraps.**
- **The form is the three-word chord and a hex word**, written `thomas-amber-vale-3f9a` and spoken "Thomas". Keeping the chord and adding a four-character hex word was his proposal.
- **The hex word is random bits.** He left the choice between random bits and a packed timestamp to the design agent's judgment.
- **Nothing is recorded.** zodiac keeps no roster and cannot say afterwards whose a name was.
- **A persistent agent's name is allocated by hand.**
- **Default word lists ship inside the binary, and a constellation can override them.** His words were "I would think", so this is a working answer.
- **A usable word has three to sixteen lowercase ASCII letters.** Both built-in lists and constellation overrides use this rule.
- **The first lists are an agent's draft.** He is open to reasonable starting points and curates from there.
- **The stock zodiac note gains a short section on an agent's name.** He called the outline reasonable, and read the draft below with this document.
- **An agent can tell `bootstrap` not to draw a name.** This is his proposal. It covers an agent that bootstraps again and an agent named another way, whether by hand or by a system outside zodiac.

Three more things were part of the approach as it was described to him. He accepted the whole and did not speak to each.

- `bootstrap` stays one call. The split into an issuing call and a read named `load`, which he had agreed to try earlier the same day, existed to keep a look or a second read from writing a record. With no record it is withdrawn.
- An agent that bootstraps again without saying it has a name is offered another, and keeps the one it has.
- A persistent agent's name needs no hex word.

Two things follow from the lists living in the binary. Every bootstrap that completes carries a name unless the agent says it has one, since no entry point has to ask for one. A reader with no tooling has no lists to draw from and goes without a name.

## Accepted with the document

The design agent proposed these. Michael read the document and said it seems reasonable, which accepts them as a whole and not one by one.

- **A constellation overrides a list with a file at its root**: `names/given.txt` for given names and `names/nouns.txt` for nouns, one word to a line. A file that is present replaces the built-in list of that kind whole, and the other list stays built in. The override is in the tree and not in a machine's configuration, so every machine that reads the constellation draws from the same words.
- **An override file that yields no usable word is a fault in the bootstrap**, not a silent return to the built-in list.
- **A name is drawn unless the agent says it has one.** The operator's sentence stays as it is, and a fresh agent is named without knowing to ask. The other default would leave every agent unnamed until it learned to opt in.
- **The agent says so with `named`**, a true-or-false argument on the server that is left out at a first bootstrap, and `--named` on the command line. It states a fact about the agent and takes no name in, because zodiac could not check one.
- **The two nouns in a name differ.**
- **The answer gains `name`**, and the command line prints it first. The key is absent when the agent said it has a name, and a bootstrap stopped by a defect carries none.
- **The draw uses the operating system's random source and never the clock.** Two machines that bootstrap in the same second must not draw the same name.
- **The draw is handed its source of randomness**, so a test can fix it and an answer can still be checked byte for byte.
- **The stock note is edited in place**, as it was for the reading core's changes, and gets no second version.
- **This slice names ephemeral agents only.** Allocating a persistent agent's name by hand needs nothing built.

## The first lists

These are the criteria for the draft, accepted with the document. What is on the lists is Michael's to curate, and the drafted lists are read by him before they are called settled.

- **Size.** About 300 given names and 700 nouns. That gives about 147 million chords, and the hex word multiplies it by 65,536. At fifty launches a day, the chance that any two agents share a written name is about 1 in 60,000 over the first year.
- **The first lists** are curated to words of three to eight letters.
- **Given names** come from many languages and traditions and are easy to say and spell in English text. None is the name of a virtue or a trait, such as `grace` or `hope`, for the reason the design allows no adjectives. None is the name of an AI model, product, or assistant.
- **Nouns** are plain, concrete things: landforms, weather, plants, stones, materials, tools. None names a person, a role, or a rank, and none passes a verdict on whoever carries it.

## The stock note's new section

This is the prose proposed for `reference/modules/zodiac/v1/zodiac.md`, placed before "If your context is compacted". Michael read it here, and that covers the text as it stands in this document and not a later edit to it. It lands with the software and not before, so the note never promises a name the tools do not give.

> ## Your name
>
> If you bootstrapped through zodiac's tools, they gave you a name with your guidance, such as `thomas-amber-vale-3f9a`. It is yours for as long as you are working.
>
> Go by the first word: you are Thomas. When you sign something, such as a journal entry or a note left for the operator, sign with the whole name as it is written. The last part is there only to keep your written name apart from another agent's.
>
> Your name does not describe you. It was drawn by chance, and nothing was recorded when it was drawn.
>
> If you already have a name when you bootstrap, tell the tools so and they will not draw another. That is the case when you bootstrap again after your context is compacted, and when you were given your name some other way. If the tools offer you a second name anyway, keep the one you have. If you can no longer tell what your name was, take the new one and say that you did.
>
> If you were given no name, as when you read the files directly, you have none. Say so when it matters, and do not make one up.

## Seam census

These are the calls for the boundaries this slice makes live. The first two were Michael's calls in conversation. The rest were proposed and accepted with the document.

| Boundary | Call | Why, and what would reopen it |
| --- | --- | --- |
| Drawing a name / recording it | Nothing is recorded | Michael's condition. Reopen when something needs to know whose a name was, which is the issuer deferred in the design document. |
| Word lists / the binary | Defaults in the binary, overrides in the tree | Michael's working answer. A new constellation gets names with nothing to set up, and the operator can still choose the words. |
| Word lists / guidance | Separate | The lists are not guidance. They are in no module and no entry point's scope, and nothing an agent reads depends on them. |
| zodiac's draw / other ways of being named | Separate | zodiac does not own naming. An agent named by hand or by another system says it has a name, and zodiac draws nothing and takes no name in. |
| Name / what the agent runs on | Separate | Nothing in the name or the answer says harness or model. |
| A bad override / the built-in list | A fault, not a fallback | An operator who wrote a list should hear that it was not used. |
| Randomness / the draw | The draw is handed its source | Tests fix the source. Nothing in the draw reaches for the clock. |

## Scenarios

1. **An ordinary bootstrap.** The agent is given a name with its guidance, and no file under the root is created or changed. Run it against a root that cannot be written.
2. **The same moment.** Two processes started together draw different names. With both lists overridden down to one given name and two nouns, the names differ only in the hex word.
3. **Bootstrapping again.** A cold reader through the server is told its context was compacted and to read its entry point again. The session record shows whether it said it had a name, and whether it kept its first name if it did not.
4. **Named another way.** An agent told "bootstrap from `agents/steward/v1`, you are marta" says it has a name, and the answer carries none.
5. **An override.** A constellation with `names/given.txt` draws its given names from that file and its nouns from the built-in list.
6. **A bad override.** An empty `names/nouns.txt` is a fault. `bootstrap` returns no guidance, and `check` reports the entry point as one it could not check completely.
7. **A stopped bootstrap.** A defect under "Load now" stops it, and no name is given.
8. **A reader by hand.** It bootstraps from the files, has no name, and says so when asked who it is.
9. **Signing.** A cold reader asked to sign a note signs with the full written form and answers to the given name.

Scenarios 3, 4, and 9 are trials with cold readers through the server, run as [tests/conversations/through-the-server.md](../../tests/conversations/through-the-server.md) describes. Scenario 8 is a trial with a reader by hand, run as [tests/README.md](../../tests/README.md) describes. The rest are tests.

## Building it

There is no work order, so this section carries what one would. It is one stage, reviewed to `clean` before Michael sees it.

- **The draw** is a new package under `internal/`, with the two built-in lists embedded from text files beside it. It picks each word and the hex word uniformly from the source it is handed.
- **The framework** gives `Bootstrap` a name when the bootstrap completes. It reads an override through the reader it already uses for the tree, so the rule against symbolic links and paths outside the root holds for `names/` as for everything else. `constellation.New` is where the source of randomness comes in, defaulting to the operating system's.
- **`check` reads the override lists**, for the reason it reads the conventions file: the sweep must not call an entry point clean when it could not bootstrap.
- **The answer** gains `name` in `internal/answer`, present only when a name was drawn, so both interfaces get it from the one shape.
- **The lists are read only when a name is to be drawn.** A bad override therefore does not stop an agent that says it is named. This was added after Michael read the document.
- **`bootstrap` gains one argument**, in the tool's input schema and as a flag on the command line. The schemas refuse arguments they do not name, so the argument has to be added there and not only read.
- **The server's `bootstrap` is no longer idempotent.** Every tool is declared read-only and idempotent in one place, `internal/mcpserver/binding.go`. `bootstrap` stays read-only and must stop claiming to be idempotent, or a client may reuse an earlier answer and hand two agents one name. Its description gains a sentence on the name.
- **`TestServeMatchesTheCommandLine` compares two separate calls byte for byte.** Both have to draw from one fixed source, or the test fails on a name. Comparing the two with no name drawn does not replace a test of the named answer. The way a test fixes the source must not be a flag or an environment variable, since an operator must not be able to reach it.
- **The fixtures do not change.** Every case now answers with a name, and the files under `tests/expected/` hold link rows and are unaffected.
- **The stock note** gets the section above, in place.
- **The trials** for scenarios 3, 4, 8, and 9 are written under `tests/conversations/` with the stage and run before it is called done.
- **`docs/current/overview.md`** gains the name in the bootstrap answer, the override, and the fault. `CHANGELOG.md` gets an entry under `## Unreleased`.
- **The canon** has one line in zodiac's rubric that calls names a later slice. That line changes when this lands, and whether a quality is added for "nothing is recorded" is Michael's calibration.

When the stage is accepted, this document is removed. Its Deferred entries move into the design document's Deferred list first.

## Deferred (and why)

- **A record of launches, and one issuer to keep it.** It is under Deferred in the design document, with the reasons.
- **Holding a persistent agent's given name back from the draw.** It takes a short list in the tree that the draw skips. It waits for the first persistent agent.
- **Taking a name in.** An agent could hand `bootstrap` its name and have it returned in the answer. zodiac could not check it, so the agent only says that it has one. An agent that lost its name in compaction does not know to say so and takes a new one, and nothing is left to reconcile because nothing was recorded.
- **Keeping a name across compaction.** Michael's thought is a hook in the harness. The harness is the one party that knows compaction happened, and zodiac records nothing. It would sit outside the core, beside the harness adapter deferred in the design document. Whether a name is in fact lost in compaction has not been observed, and scenario 3 is the first look.
- **Hex words that spell something**, such as `dead` or `beef`. A list of words to skip is more rule than the problem has earned.
- **Different lists for different agents.** One constellation has one pair of lists. An entry point naming its own would need a field in its frontmatter, and nothing has asked for it.
