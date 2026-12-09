# reference

This directory is the stock set that ships with zodiac: the modules and agents a new constellation is built from. It is not reference documentation; the design is in [docs/future/zodiac.md](../docs/future/zodiac.md).

It is laid out as a constellation root, with modules under `modules/` and agents under `agents/`. What is here is real guidance, written from public material or for the purpose.

## What is here

`modules/zodiac/v1/zodiac.md` is the rule for reading a constellation: what an entry point is, how a link resolves, and what to do when one does not. Every entry point points to it by path.

That is the whole set so far. A handful of stock agents, and the modules they use, are still to be written.

The cases that test the rule are in [tests/](../tests/), not here.
