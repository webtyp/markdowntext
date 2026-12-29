package markdowntext

import (
	"strings"

	"webtyp.com/dom"
)

const (
	tagStrong = "strong"
	tagEm     = "em"
	tagLink   = "a"
	attrHref  = "href"

	markerBold = "**"

	schemeHTTPS  = "https://"
	schemeHTTP   = "http://"
	schemeMailto = "mailto:"
	schemeTel    = "tel:"
)

func appendInline(parent *dom.Element, text string, inLink bool) {
	plainStart := 0
	flush := func(end int) {
		if end > plainStart {
			parent.Text(text[plainStart:end])
		}
	}

	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) && isEscapable(text[i+1]) {
			flush(i)
			parent.Text(text[i+1 : i+2])
			i += 2
			plainStart = i
			continue
		}

		if strings.HasPrefix(text[i:], markerBold) {
			if end, ok := findClosingBold(text, i+len(markerBold)); ok {
				flush(i)
				strong := dom.NewElement(tagStrong)
				appendInline(strong, text[i+len(markerBold):end], inLink)
				parent.Child(strong)
				i = end + len(markerBold)
				plainStart = i
				continue
			}
			i += len(markerBold)
			continue
		}

		if text[i] == '*' && !strings.HasPrefix(text[i:], markerBold) {
			if end, ok := findClosingItalic(text, i+1); ok {
				flush(i)
				em := dom.NewElement(tagEm)
				appendInline(em, text[i+1:end], inLink)
				parent.Child(em)
				i = end + 1
				plainStart = i
				continue
			}
		}

		if !inLink && text[i] == '[' {
			if label, rawURL, nextIdx, ok := parseLink(text, i); ok {
				flush(i)
				href := strings.TrimSpace(rawURL)
				if isSafeURL(href) {
					a := dom.NewElement(tagLink).Attr(attrHref, href)
					appendInline(a, label, true)
					parent.Child(a)
				} else {
					appendInline(parent, label, true)
				}
				i = nextIdx
				plainStart = i
				continue
			}
		}

		i++
	}

	flush(len(text))
}

func isEscapable(ch byte) bool {
	switch ch {
	case '\\', '*', '[', ']', '(', ')':
		return true
	}
	return false
}

func findClosingBold(text string, start int) (int, bool) {
	for j := start; j+1 < len(text); j++ {
		if text[j] == '\\' {
			j++
			continue
		}
		if text[j] == '*' && text[j+1] == '*' {
			// For "***" at the end of "**bold *italic***", keep the first "*"
			// inside the bold span so it closes the inner italic span.
			if j+2 < len(text) && text[j+2] == '*' {
				if j+1 > start {
					return j + 1, true
				}
			}
			if j > start {
				return j, true
			}
		}
	}
	return 0, false
}

func findClosingItalic(text string, start int) (int, bool) {
	for j := start; j < len(text); j++ {
		if text[j] == '\\' {
			j++
			continue
		}
		if strings.HasPrefix(text[j:], markerBold) {
			j++
			continue
		}
		if text[j] == '*' && j > start {
			return j, true
		}
	}
	return 0, false
}

func parseLink(text string, start int) (label, url string, nextIdx int, ok bool) {
	depth := 0
	closeBracket := -1
	for j := start; j < len(text); j++ {
		if text[j] == '\\' {
			j++
			continue
		}
		if text[j] == '[' {
			depth++
		} else if text[j] == ']' {
			depth--
			if depth == 0 {
				closeBracket = j
				break
			}
		}
	}
	if closeBracket <= start+1 {
		return "", "", 0, false
	}
	if closeBracket+1 >= len(text) || text[closeBracket+1] != '(' {
		return "", "", 0, false
	}

	parenDepth := 0
	closeParen := -1
	for j := closeBracket + 1; j < len(text); j++ {
		if text[j] == '\\' {
			j++
			continue
		}
		if text[j] == '(' {
			parenDepth++
		} else if text[j] == ')' {
			parenDepth--
			if parenDepth == 0 {
				closeParen = j
				break
			}
		}
	}
	if closeParen <= closeBracket+2 {
		return "", "", 0, false
	}

	label = text[start+1 : closeBracket]
	url = text[closeBracket+2 : closeParen]
	return label, url, closeParen + 1, true
}

func isSafeURL(raw string) bool {
	if raw == "" {
		return false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] <= 0x1f || raw[i] == 0x7f {
			return false
		}
	}
	if raw[0] == '#' {
		return true
	}
	if raw[0] == '/' {
		return len(raw) == 1 || raw[1] != '/'
	}
	lower := strings.ToLower(raw)
	return strings.HasPrefix(lower, schemeHTTPS) ||
		strings.HasPrefix(lower, schemeHTTP) ||
		strings.HasPrefix(lower, schemeMailto) ||
		strings.HasPrefix(lower, schemeTel)
}
