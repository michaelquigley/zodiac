---
title: the steward
state: researching
created: 2026-12-14
tags: [epic, spike]
---

Design the steward and its tooling: a persistent agent that watches the constellation, runs the checks, and proposes a plan that it carries out only after permission. Start from "The steward" in `docs/future/zodiac.md`. Three proposals under "Proposed and not yet weighed" bear on it: who sweeps ahead of time, whether the tooling runs without the steward, and which roadmap state carries the go-ahead.

## why

Mechanical checks show where a link lands. Whether two notes in one scope disagree is a judgment, and the design gives it to the steward. Scenario 7 waits for it.

## depends on

Nothing built. A persistent steward's name is allocated by hand, and `zodiac check` already sweeps a whole root from the command line.
