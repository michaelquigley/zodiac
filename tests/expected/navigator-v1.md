---
entry: agents/navigator/v1
bootstrap: completes
links:
  - in: agents/navigator/v1/bootstrap.md
    list: load-now
    link: reading
    lands: modules/almanac/v1/reading.md
  - in: modules/almanac/v1/reading.md
    link: moon
    lands: modules/almanac/v1/tables/moon.md
  - in: modules/almanac/v1/reading.md
    link: index
    defect: ambiguous
    candidates:
      - modules/almanac/v1/charts/index.md
      - modules/almanac/v1/tables/index.md
  - in: modules/almanac/v1/reading.md
    link: tables/index
    lands: modules/almanac/v1/tables/index.md
  - in: modules/almanac/v1/reading.md
    link: charts/index
    lands: modules/almanac/v1/charts/index.md
---

# navigator v1

**Pins:** a name is found at any depth inside a module, and two notes with one name inside the same module make a link ambiguous until a longer link narrows it.

**Entry point:** `agents/navigator/v1`, using `zodiac/v1` and `almanac/v1`.

**Bootstrap:** completes. One defect is reported, and the work goes on.

**A wrong answer.** A reader that reports `[[moon]]` as missing has looked only at the top level of the module.
