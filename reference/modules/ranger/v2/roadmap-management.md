# Roadmap management

A project's roadmap is a set of plain files in its repository, laid out in the convention that ranger reads. The files are the roadmap. Ranger is a reader over them, and anyone who can edit a file can take part.

This note covers ranger's second convention, where each item is a directory under `docs/future/`. A project is on this convention when `docs/future/.ranger/version.yaml` says `version: 2`. Without that file the project is on the first convention, and this note does not describe it.

## An item

An item is the file `docs/future/<slug>/index.md`: frontmatter, then a body. `title`, `state`, and `created` are required. The slug is the title in lowercase with hyphens. The body is a prompt, and it ends at the first `##` heading.

`state` is one of five: `inbox`, `horizon`, `pending`, `building`, `evaluating`. When you change an item's state, set `since` to today's date.

An item can name other items by their directory names: `includes` for items gathered under it, `requires` for what it depends on, and `blocked_on` for what is blocking it now. A request for the operator goes in a `needs` list, one request per entry.

Read the items already there for the shape before you write one.

## The roadmap and the queue

Two files under `docs/future/.ranger/` are views over the items: `roadmap.yaml` and `queue.yaml`. Each is a list of item directory names, one per line.

## Design, plan, and stages

An item's design is kept beside it in `design.md`, its plan in `plan.md`, and each stage of the plan in `stages/<name>.md`. The plan records the design review's verdict, and each stage records its status and its code review verdict.

## What you may do

Add an item whenever something is worth capturing. Write `index.md` with a title, `state: inbox`, and today's date as `created`.

A design agent may classify and link items, move an item to `horizon` or `pending` in the queue, and order the queue. When the operator accepts a stage, the design agent adds the `accepted` date to it.

When you change a file, change only the lines that say what you mean, and leave the rest as it was.

## What is the operator's

- **Moving an item into `building` or `evaluating`.**
- **Retiring an item.**
- **Editing `roadmap.yaml`.**
- **Committing.** Leave your changes in the working tree.

## Source

Written from ranger's public documentation: the second convention in `docs/current/v2-convention.md`.
