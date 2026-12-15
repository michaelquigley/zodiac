---
title: a server pinned to one entry point
state: researching
created: 2026-12-14
tags: [feature]
---

Let whoever starts `zodiac serve` give it an entry point, and have the server refuse a call that names another. It is listed under "Deferred (and why)" in `docs/future/zodiac.md`.

## why

The server does not police which entry point a caller names. Where an agent has to be held to one scope, such as a container in which the server is its only access to the tree, the pin does that. It is set at launch and is not a session, so a restart keeps it.

## when

It waits until containers are real.
