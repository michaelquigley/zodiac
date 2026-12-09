# Roadmap management

A project's roadmap is a set of plain files in its repository, laid out in the convention that ranger reads. The files are the roadmap. Ranger is a reader over them, and anyone who can edit a file can take part.

This note covers ranger's first convention, where the roadmap is the directory `docs/future/roadmap/` with one markdown file per item. A project that has `docs/future/.ranger/version.yaml` is on ranger's second convention, which keeps items differently, and this note does not describe it.

## An item

An item is a markdown file: frontmatter, then a body. `title`, `state`, and `created` are required. The body is a prompt, meaning the instruction to carry out, and everything above the first `##` heading is that prompt. Supporting material goes in sections below it. The filename is the title in lowercase with hyphens.

`state` is one of five: `inbox`, `horizon`, `researching`, `building`, `evaluating`. There is no state for done. An item that has been realized is deleted, once what it produced has been written into the project.

Read the items already there for the shape before you write one.

## What you may do

Add an item whenever something is worth capturing. Write the file with a title, `state: inbox`, and today's date as `created`. What you write waits in the working tree for the operator to review.

When you change an item, change only the lines that say what you mean, and leave the rest of the file as it was.

## What is the operator's

- **Triage.** Where an item goes after the inbox, and how it ranks. Do not touch `.ranger/order.yaml`. An item you add is unranked.
- **Deleting an item.**
- **Committing.** Leave your changes in the working tree.

## Source

Written from ranger's public documentation: its README, and the roadmap paragraph that adopting repositories carry in their `AGENTS.md`.
