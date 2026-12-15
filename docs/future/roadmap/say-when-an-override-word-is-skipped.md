---
title: say when an override word is skipped
state: inbox
created: 2026-12-15
tags: [enhancement]
---

A word in `names/given.txt` or `names/nouns.txt` that breaks the format is skipped without a word, and `zodiac check` still reports the entry point clean. Make the skip visible to the operator, most likely in what `check` reports.

## why

An operator who writes `River` or `søren` into a list never sees it drawn and is not told why. A list is only a fault when too few usable words are left, so a list that is mostly usable hides its bad lines.
