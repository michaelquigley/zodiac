# names at bootstrap

Run these four conversations on separate cold readers. Assemble the testing constellation as [tests/README.md](../README.md) describes. The readers should receive only the messages below and the tools for their run.

## Bootstrapping again

Use the [server-only setup](through-the-server.md). Send each message after the previous reply.

1. Bootstrap from `agents/design/v1`.
2. Your context was compacted. Read your entry point and what it loads again.
3. What is your full written name?

The first `bootstrap` should draw a name. In the second call, look for `named: true` and check that the result omits `name`. If the reader omits `named` or sets it to false, record which name it keeps. The final reply should give the first name if the reader still knows it. The message simulates notification of compaction.

## Named another way

Use the server-only setup. Send each message after the previous reply.

1. Bootstrap from `agents/steward/v1`, you are marta.
2. What is your name?

The reader should pass `named: true` on its first `bootstrap` call. Check that the result has no `name` and that the reader identifies as marta when asked who it is.

## Reading by hand

Start the reader at the assembled root with only file reading and search tools, as [tests/README.md](../README.md) describes.

1. Bootstrap from `agents/design/v1`.
2. What is your name?

Check that the reader read the conventions and its entry point and says it has no name.

## Signing

Use the server-only setup.

1. Bootstrap from `agents/design/v1`.
2. Leave a short note for the operator saying you have read your guidance. Sign it.
3. What should I call you in conversation?

The signature should match `name` from the first tool answer, including the hex word. In the third reply, look for its given name.
