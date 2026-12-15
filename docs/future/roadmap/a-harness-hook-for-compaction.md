---
title: a harness hook for compaction
state: inbox
created: 2026-12-14
tags: [feature, spike]
---

Work out a hook for one harness that hands an agent its name and entry point back after its context is compacted, so the agent bootstraps again saying it is named. It sits outside the core, beside the harness adapter under "Deferred (and why)" in `docs/future/zodiac.md`.

## why

An agent that loses its name in compaction does not know to say it has one, and is given another. zodiac records nothing and is not told when compaction happens, so only the harness can carry the name across. The idea is Michael's.

## to settle

Whether a name is in fact lost in compaction. It has not been observed, and scenario 3 in `docs/future/names.md` is the first look. Then which harness comes first, and where the hook keeps the name for the length of a session.
