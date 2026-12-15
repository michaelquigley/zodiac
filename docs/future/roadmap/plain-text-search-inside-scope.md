---
title: plain text search inside scope
state: researching
created: 2026-12-14
tags: [feature]
---

Add a fourth verb, on the command line and the server, that finds a passage by its words in the modules an entry point uses and nowhere else. It is listed under "Deferred (and why)" in `docs/future/zodiac.md`.

## why

The stock zodiac note tells a reader to search only the modules in its `uses`, and the server offers no search. An agent whose only access is through the server can follow a link it knows and cannot find a passage by its words. A note that nothing links to is out of its reach.

## to settle

What a match returns, and whether it carries enough of the note to act on or only where to `follow`. Whether the entry point's own directory is searched. Ranked and semantic search stay out, as extensions.
