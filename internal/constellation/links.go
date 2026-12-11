package constellation

import "strings"

// Link preserves the text inside the brackets and the path where it appears.
type Link struct {
	Source string
	Text   string
}

// FindLinks finds the links in authored text in their original order.
func FindLinks(source, text string) []Link {
	return linksOutsideCode(source, text, parseMarkdown(text).code)
}

func linksOutsideCode(source, text string, code []sourceSpan) []Link {
	var links []Link
	for _, match := range scanLinks(text, code) {
		links = append(links, match.link(source, text))
	}
	return links
}

type linkMatch struct {
	start, end int
}

func (m linkMatch) link(source, text string) Link {
	return Link{Source: source, Text: text[m.start+2 : m.end-2]}
}

func scanLinks(text string, code []sourceSpan) []linkMatch {
	var matches []linkMatch
	open := -1
	scanRange := func(start, end int) {
		for i := start; i < end; {
			switch {
			case strings.HasPrefix(text[i:end], "[["):
				open = i
				i += 2
			case open >= 0 && strings.HasPrefix(text[i:end], "]]"):
				if i > open+2 {
					matches = append(matches, linkMatch{start: open, end: i + 2})
				}
				open = -1
				i += 2
			default:
				if text[i] == '\n' || text[i] == '\r' {
					open = -1
				}
				i++
			}
		}
	}

	start := 0
	for _, span := range code {
		if span.end <= start {
			continue
		}
		scanRange(start, span.start)
		// code brackets are literal, but a line ending still ends a pending link.
		if open >= 0 && strings.ContainsAny(text[max(start, span.start):span.end], "\r\n") {
			open = -1
		}
		start = span.end
	}
	scanRange(start, len(text))
	return matches
}
