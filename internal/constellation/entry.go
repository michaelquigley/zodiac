package constellation

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/michaelquigley/df/dd"
)

// EntryPoint is the text and scope of an agent's bootstrap.md.
type EntryPoint struct {
	Path        string
	Conventions string
	Uses        []string
	Text        string
	Body        string
	Links       []EntryLink
}

type LoadList string

const (
	LoadNow  LoadList = "load-now"
	LoadWhen LoadList = "load-when"
)

// EntryLink records a link in its authored order and carries the description
// that follows it when it appears in a list item.
type EntryLink struct {
	Link        Link
	List        LoadList
	Description string
}

type entryFrontmatter struct {
	Conventions string
	Uses        []string // nil when the file does not declare the field
}

// entryFile is a bootstrap.md whose frontmatter is read but not yet checked.
type entryFile struct {
	text, body string
	metadata   entryFrontmatter
}

// ReadEntry reads an entry point by the path to its directory.
func (c *Constellation) ReadEntry(dir string) (*EntryPoint, error) {
	entry, err := c.readEntry(dir)
	if err != nil {
		return nil, err
	}
	entry.Links = entryLinks(entry.Path, entry.Body)
	return entry, nil
}

func (c *Constellation) readEntry(dir string) (*EntryPoint, error) {
	if !validPath(dir) {
		return nil, fmt.Errorf("invalid entry point path %q", dir)
	}
	name := path.Join(dir, "bootstrap.md")
	entry, err := c.readEntryFile(name)
	if err != nil {
		return nil, fmt.Errorf("read entry point %q: %w", name, err)
	}
	return entry, nil
}

func (c *Constellation) readFrontmatter(name string) (*entryFile, error) {
	text, err := c.readFile(name)
	if err != nil {
		return nil, err
	}
	header, body, err := splitFrontmatter(text)
	if err != nil {
		return nil, err
	}
	file := &entryFile{text: text, body: body}
	if err := dd.BindYAML(&file.metadata, []byte(header)); err != nil {
		return nil, fmt.Errorf("read frontmatter: %w", err)
	}
	return file, nil
}

func (c *Constellation) readEntryFile(name string) (*EntryPoint, error) {
	file, err := c.readFrontmatter(name)
	if err != nil {
		return nil, err
	}
	metadata := file.metadata
	uses, err := c.validateUses(metadata.Uses)
	if err != nil {
		return nil, err
	}
	if !validPath(metadata.Conventions) || containingModule(uses, metadata.Conventions) == "" {
		return nil, fmt.Errorf("conventions path %q must name a file inside a used module", metadata.Conventions)
	}
	if c.isNameList(metadata.Conventions) {
		return nil, fmt.Errorf("conventions %q is a name list", metadata.Conventions)
	}
	if err := c.requireFile(metadata.Conventions); err != nil {
		return nil, fmt.Errorf("conventions %q: %w", metadata.Conventions, err)
	}
	return &EntryPoint{
		Path: name, Conventions: metadata.Conventions, Uses: uses,
		Text: file.text, Body: file.body,
	}, nil
}

func (c *Constellation) validateUses(paths []string) ([]string, error) {
	var uses []string
	for _, written := range paths {
		if path.IsAbs(written) || slices.Contains(strings.Split(written, "/"), "..") {
			return nil, fmt.Errorf("invalid uses path %q", written)
		}
		dir := path.Clean(written)
		if err := c.requireDir(dir); err != nil {
			return nil, fmt.Errorf("uses %q: %w", written, err)
		}
		for _, other := range uses {
			switch {
			case dir == other:
				return nil, fmt.Errorf("duplicate uses path %q", written)
			case within(other, dir), within(dir, other):
				return nil, fmt.Errorf("uses path %q overlaps %q", written, other)
			}
		}
		uses = append(uses, dir)
	}
	return uses, nil
}

func splitFrontmatter(text string) (header, body string, err error) {
	first, rest, _ := strings.Cut(text, "\n")
	if strings.TrimSuffix(first, "\r") != "---" {
		return "", "", fmt.Errorf("missing frontmatter")
	}
	offset := len(first) + 1
	for raw := range strings.SplitAfterSeq(rest, "\n") {
		line := strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r")
		if line == "---" {
			return text[len(first)+1 : offset], text[offset+len(raw):], nil
		}
		offset += len(raw)
	}
	return "", "", fmt.Errorf("unterminated frontmatter")
}

func containingModule(uses []string, source string) string {
	for _, dir := range uses {
		if within(dir, source) {
			return dir
		}
	}
	return ""
}

func entryLinks(source, body string) []EntryLink {
	structure := parseMarkdown(body)
	matches := scanLinks(body, structure.code)
	seenItems := make([]bool, len(structure.items))
	var links []EntryLink
	var list LoadList
	var listLevel int
	nextHeading := 0

	for _, match := range matches {
		for nextHeading < len(structure.headings) && structure.headings[nextHeading].start <= match.start {
			heading := structure.headings[nextHeading]
			switch heading.text(body) {
			case "Load now":
				list, listLevel = LoadNow, heading.level
			case "Load when":
				list, listLevel = LoadWhen, heading.level
			default:
				if heading.level <= listLevel {
					list = ""
				}
			}
			nextHeading++
		}

		link := EntryLink{Link: match.link(source, body)}
		if item := containingItem(structure.items, match); item >= 0 && !seenItems[item] {
			seenItems[item] = true
			if list != "" {
				link.List = list
				link.Description = body[match.end:structure.items[item].end]
			}
		}
		links = append(links, link)
	}
	return links
}

func containingItem(items []sourceSpan, match linkMatch) int {
	// reverse parse order gives a nested item precedence over its parent.
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].start <= match.start && match.end <= items[i].end {
			return i
		}
	}
	return -1
}
