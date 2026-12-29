package markdowntext

import (
	"strings"

	"webtyp.com/dom"
)

const (
	tagParagraph     = "p"
	tagHeading2      = "h2"
	tagHeading3      = "h3"
	tagUnorderedList = "ul"
	tagOrderedList   = "ol"
	tagListItem      = "li"
	tagLineBreak     = "br"

	prefixHeading2 = "## "
	prefixHeading3 = "### "
	prefixBullet1  = "- "
	prefixBullet2  = "* "
	hardBreakSpace = "  "
)

// Elements parses a safe Markdown subset and returns the resulting block elements.
//
// Supported blocks: paragraphs (with optional hard line breaks via two trailing
// spaces or a trailing backslash), headings (## and ###), unordered lists (- or *),
// and ordered lists (1., 2., ...).
//
// Supported inline spans: **bold**, *italic*, [label](url), and backslash escapes.
//
// Every text node is attached via dom.Element.Text (never raw HTML), and links
// are emitted only for safe URL schemes (https, http, mailto, tel, /, #).
func Elements(source string) []*dom.Element {
	if strings.TrimSpace(source) == "" {
		return nil
	}

	normalized := strings.ReplaceAll(source, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var blocks []*dom.Element
	for i := 0; i < len(lines); {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			i++
			continue
		}

		if tag, text, ok := parseHeading(trimmed); ok {
			el := dom.NewElement(tag)
			appendInline(el, text, false)
			blocks = append(blocks, el)
			i++
			continue
		}

		if _, ok := parseUnorderedItem(trimmed); ok {
			ul := dom.NewElement(tagUnorderedList)
			for i < len(lines) {
				itemText, ok := parseUnorderedItem(strings.TrimSpace(lines[i]))
				if !ok {
					break
				}
				li := dom.NewElement(tagListItem)
				appendInline(li, itemText, false)
				ul.Child(li)
				i++
			}
			blocks = append(blocks, ul)
			continue
		}

		if _, ok := parseOrderedItem(trimmed); ok {
			ol := dom.NewElement(tagOrderedList)
			for i < len(lines) {
				itemText, ok := parseOrderedItem(strings.TrimSpace(lines[i]))
				if !ok {
					break
				}
				li := dom.NewElement(tagListItem)
				appendInline(li, itemText, false)
				ol.Child(li)
				i++
			}
			blocks = append(blocks, ol)
			continue
		}

		var paraLines []string
		for i < len(lines) {
			cur := lines[i]
			curTrimmed := strings.TrimSpace(cur)
			if curTrimmed == "" || isBlockStart(curTrimmed) {
				break
			}
			paraLines = append(paraLines, cur)
			i++
		}
		blocks = append(blocks, buildParagraph(paraLines))
	}

	return blocks
}

func isBlockStart(trimmed string) bool {
	if _, _, ok := parseHeading(trimmed); ok {
		return true
	}
	if _, ok := parseUnorderedItem(trimmed); ok {
		return true
	}
	if _, ok := parseOrderedItem(trimmed); ok {
		return true
	}
	return false
}

func parseHeading(trimmed string) (tag, text string, ok bool) {
	if strings.HasPrefix(trimmed, prefixHeading3) {
		return tagHeading3, strings.TrimSpace(trimmed[len(prefixHeading3):]), true
	}
	if strings.HasPrefix(trimmed, prefixHeading2) {
		return tagHeading2, strings.TrimSpace(trimmed[len(prefixHeading2):]), true
	}
	return "", "", false
}

func parseUnorderedItem(trimmed string) (string, bool) {
	if strings.HasPrefix(trimmed, prefixBullet1) {
		return strings.TrimSpace(trimmed[len(prefixBullet1):]), true
	}
	if strings.HasPrefix(trimmed, prefixBullet2) {
		return strings.TrimSpace(trimmed[len(prefixBullet2):]), true
	}
	return "", false
}

func parseOrderedItem(trimmed string) (string, bool) {
	j := 0
	for j < len(trimmed) && trimmed[j] >= '0' && trimmed[j] <= '9' {
		j++
	}
	if j == 0 || j+1 >= len(trimmed) {
		return "", false
	}
	if trimmed[j] != '.' || trimmed[j+1] != ' ' {
		return "", false
	}
	return strings.TrimSpace(trimmed[j+2:]), true
}

func buildParagraph(lines []string) *dom.Element {
	p := dom.NewElement(tagParagraph)
	var seg strings.Builder

	for idx, raw := range lines {
		isLast := idx == len(lines)-1
		hardBreak := false
		line := strings.TrimLeft(raw, " \t")

		if !isLast {
			if strings.HasSuffix(line, hardBreakSpace) {
				hardBreak = true
				line = strings.TrimRight(line, " ")
			} else if strings.HasSuffix(line, `\`) && !strings.HasSuffix(line, `\\`) {
				hardBreak = true
				line = strings.TrimRight(line[:len(line)-1], " ")
			} else {
				line = strings.TrimRight(line, " \t")
			}
		} else {
			line = strings.TrimRight(line, " \t")
		}

		if seg.Len() > 0 {
			seg.WriteByte(' ')
		}
		seg.WriteString(line)

		if hardBreak {
			appendInline(p, seg.String(), false)
			p.Child(dom.NewElement(tagLineBreak).NoCloseTag())
			seg.Reset()
		}
	}

	if seg.Len() > 0 {
		appendInline(p, seg.String(), false)
	}
	return p
}
