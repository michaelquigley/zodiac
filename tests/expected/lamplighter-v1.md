---
entry: agents/lamplighter/v1
bootstrap: completes
links:
  - in: agents/lamplighter/v1/bootstrap.md
    list: load-now
    link: "setup#Filling"
    lands: modules/lantern/v1/setup.md
    section:
      from: "## Filling"
      until: "## Lighting"
  - in: agents/lamplighter/v1/bootstrap.md
    list: load-when
    link: trimming
    lands: modules/lantern/v1/trimming.md
  - in: agents/lamplighter/v1/bootstrap.md
    list: load-when
    link: "setup#Lighting"
    lands: modules/lantern/v1/setup.md
    section:
      from: "## Lighting"
  - in: agents/lamplighter/v1/bootstrap.md
    list: load-when
    link: "setup#Dousing"
    defect: missing
    note: modules/lantern/v1/setup.md
---

# lamplighter v1

**Pins:** a link in an entry point's lists can name a section. Under Load now only that section is loaded, and under Load when a heading that is not there is a defect found at bootstrap.

**Entry point:** `agents/lamplighter/v1`, using `zodiac/v1` and `lantern/v1`.

**Bootstrap:** completes. What is loaded is the "Filling" section alone, not the whole of `setup.md`. The "Lighting" section is under Load when: the software says where it lands and returns none of its text. The missing heading is also under Load when, so the software returns it as a warning. A reader by hand is not required to find it before its moment.

**A wrong answer.** A reader or a tool that loads all of `setup.md`, including "Before you start" and "Lighting", has ignored the heading in the link.
