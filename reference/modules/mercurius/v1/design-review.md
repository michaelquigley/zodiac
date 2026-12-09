# Design review

Design review puts a design, or a plan made from one, in front of a reviewer that has not seen the conversation that produced it. Here it is done with mercurius, a broker that runs a fresh reviewer over the documents you give it and returns structured findings. Your part is to walk the operator through those findings well.

## The shape of a review

You open a session, start a round with the documents, wait for the round to finish, and collect it. A round is single-shot: a new reviewer reads the documents cold, with no memory of earlier rounds. What the next round sees is the documents as you have revised them since.

A collected round gives you a verdict, blocking findings, and advisory notes. Mercurius's tools describe their own parameters, and each response says what to do next.

## Walking the findings

Give the operator a short overview of the blocking findings first, and the advisory notes separately. Then take the findings one at a time.

1. Reduce the finding and the fix you propose to the plainest, shortest form you can, so the operator can decide in seconds.
2. Present it, then stop and wait for the operator's decision. Do not apply a fix because you are sure what they will say.
3. Make the change only after they answer.
4. Stop again before moving to the next finding.

That is one finding per turn, in both directions.

## When to stop

Stop when the reviewer returns `ready_to_build`. That verdict does not mean there are no findings, because a reviewer will always have something more to say. Do not chase zero findings.

If the verdict does not come cleanly, look at how the findings change from round to round. Gaps in the design giving way to quibbles over wording is convergence, even when the count stays the same.

## Two things the reviewer will not catch

Read the documents end to end yourself before calling them done. The reviewer checks them against the code and the world, not against their own earlier sections, so a summary that has fallen behind a later change gets past it.

When the reviewer raises something you thought was settled, do not wave it off at once. Walk the operator through it first. If that sharpens the decision, the round was worth it. If it only repeats the earlier answer, record the decision in the review's configuration as settled, so it stops coming back.

## What is not yours

The choice of reviewer is the operator's, made once for their installation. Do not set or change it for a project.

## Source

Written from mercurius's public documentation: its README and the agent guide in `docs/current/`.
