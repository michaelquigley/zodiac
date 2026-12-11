# Reading this constellation

The line under the title of an entry point sent you here. This note explains how to read an entry point and how to follow the links in it and in everything it leads to. Read all of it, then go back to your entry point.

## What is in the tree

A constellation is a tree of plain files. Two kinds of thing in it matter for reading.

An entry point defines an agent. It is a file called `bootstrap.md` in a directory of its own.

A module holds guidance. It is a directory that ends in a version, such as `modules/kiln/v1`, and every file under that directory belongs to the module.

The tree can also hold records, such as a journal, which agents write as they work. Records are not guidance.

## The root

Paths are written from the constellation's root.

If you are reading through zodiac's tools, they are set up with the root, and you give them paths as written.

If you are reading the files directly, the root is the directory that the path in your bootstrap sentence starts from. If you were told to bootstrap from `agents/potter/v1` and that directory is at `/work/studio/agents/potter/v1`, the root is `/work/studio`.

## Reading an entry point

`uses` is the list at the top of the file, between the `---` lines. Each line names a module directory, written from the root. Those modules are your scope, and your scope is all the guidance you work from. The tree may hold other modules and other versions of your modules. They are not in your `uses`, so you do not read them, follow links into them, or search them.

`conventions`, in the same block, gives the path to this note. zodiac's tools use it to hand you this note along with your bootstrap.

The prose under the title says what the role does.

`Load now` lists links. Read each note they lead to, in order, before you do anything else. These notes are how you are expected to work.

`Load when` lists links you do not read yet. Each has a line saying when you would need it. Remember the list, and read a note when its moment comes.

An entry point may have only one of the two lists.

A link in either list can name a section. Then that section is what you load, not the whole note.

Each item in a list begins with the link it lists. A link later in the same item is an ordinary link, like one in the prose above the lists: it is not loaded with the item, and you follow it when you need it.

A note you read will have links of its own. They are not loaded with it. Follow one when you need what it leads to.

## Following a link

A link is written in double square brackets: `[[firing]]`, or `[[kiln/v1/firing]]`. The text inside is the ending of a path, without the `.md`.

A file matches a link when its path from the root, with the `.md` taken off, ends with the link's text. The match is on whole segments, where a segment is the part between two slashes, and it is exact, letter for letter. Take the file `modules/kiln/v1/firing.md`.

- It matches `[[firing]]`, `[[v1/firing]]`, `[[kiln/v1/firing]]`, and `[[modules/kiln/v1/firing]]`.
- It does not match `[[iring]]`, because that is only part of a segment.
- It does not match `[[kiln/firing]]`, because the path does not end that way.

Names are lowercase, with hyphens between words. The short form is the usual one. A longer link only narrows which file is meant.

Brackets inside a code span or a code block are literal. A link opens and closes outside code on the same line. When a heading contains inline code, copy its text into the section link exactly as written, including the backticks.

Where you look depends on where the link is written.

1. If the link is in a note inside a module, look in that module first. The module is the directory from your `uses` that the note sits under, with everything below it. If any file there matches, the answer comes from that module and you look no further.
2. If nothing in that module matches, or the link is written in the entry point itself, look in every module in your `uses`.

Then count the files that matched.

- One file: that is the note the link means.
- No file: the link is missing.
- More than one file: the link is ambiguous.

A missing link and an ambiguous link are both defects. The section "When a link is a defect" says what to do.

## A link to a section

A link can end with `#` and a heading: `[[firing#Cooling]]`. Find the note first, by the steps above, using the text before the `#`. Then find the heading in that note whose text is exactly the text after the `#`. A heading of any level counts.

The section starts at that heading. It runs to the next heading of the same level or a higher one, or to the end of the note. A section that starts at `## Cooling` includes any `###` headings below it and stops at the next `##` or `#`.

If the note has no such heading, the link is missing. If the heading appears more than once, the link is ambiguous. Both are defects.

## When a link is a defect

Do not choose among the candidates of an ambiguous link. Do not guess what a missing note would have said. A defect is something wrong in the constellation, and the operator settles it.

Tell the operator the file the link is written in, the link, whether it is missing or ambiguous, and the candidates if it is ambiguous. If you have been given a name, and the constellation has a journal you can write to, note the defect there as well.

What happens next depends on where the link is.

- A defect in a `Load now` link stops the bootstrap. Do not start the work. What you were to load is how you are expected to work, and you cannot tell what you are missing. Say that you have stopped, and why.
- Any other defect is reported, and the work goes on without that note.

## Searching

When you search for something by its text, search only the modules in your `uses`.

## If your context is compacted

In a long session your harness may replace the earlier part of the conversation with a summary. What you read at bootstrap can be lost in that summary without your noticing. When you see that this has happened, read your entry point again, and read again what it loads.
