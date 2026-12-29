package markdowntext_test

import (
	"strings"
	"testing"

	"webtyp.com/dom"
	"webtyp.com/markdowntext"
)

func renderAll(els []*dom.Element) string {
	var b strings.Builder
	for _, el := range els {
		b.WriteString(el.String())
	}
	return b.String()
}

func TestBlocks_EmptyInput(t *testing.T) {
	if got := markdowntext.Elements(""); got != nil {
		t.Fatalf("empty input: got %d elements, want nil", len(got))
	}
	if got := markdowntext.Elements("   \n\t\r\n  "); got != nil {
		t.Fatalf("whitespace input: got %d elements, want nil", len(got))
	}
}

func TestBlocks_ParagraphsAndLineBreaks(t *testing.T) {
	src := "First line\ncontinued on second.\r\n\r\nLine with break  \nnext line\\\nand third."
	got := renderAll(markdowntext.Elements(src))
	want := "<p>First line continued on second.</p><p>Line with break<br>next line<br>and third.</p>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestBlocks_Headings(t *testing.T) {
	src := "## Main **section**\n\n### Sub *section*\n\n# Not a heading\n\n##NoSpace"
	got := renderAll(markdowntext.Elements(src))
	want := "<h2>Main <strong>section</strong></h2><h3>Sub <em>section</em></h3><p># Not a heading</p><p>##NoSpace</p>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestBlocks_UnorderedAndOrderedLists(t *testing.T) {
	src := "- First item\n* Second **bold** item\n\n1. Step one\n2. Step *two*"
	got := renderAll(markdowntext.Elements(src))
	want := "<ul><li>First item</li><li>Second <strong>bold</strong> item</li></ul>" +
		"<ol><li>Step one</li><li>Step <em>two</em></li></ol>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestBlocks_AdjacentWithoutBlankLines(t *testing.T) {
	src := "Intro text\n## Heading\n- Bullet\n1. Numbered\nClosing text"
	got := renderAll(markdowntext.Elements(src))
	want := "<p>Intro text</p><h2>Heading</h2><ul><li>Bullet</li></ul><ol><li>Numbered</li></ol><p>Closing text</p>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestInline_BoldItalicAndNesting(t *testing.T) {
	src := "Plain **bold** and *italic* and **bold *and italic*** and *italic **and bold** end*."
	got := renderAll(markdowntext.Elements(src))
	want := "<p>Plain <strong>bold</strong> and <em>italic</em> and <strong>bold <em>and italic</em></strong> and <em>italic <strong>and bold</strong> end</em>.</p>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestInline_EscapesAndUnclosedMarkers(t *testing.T) {
	src := `Literal \*stars\* and \[brackets\] plus **unclosed and *also unclosed and [broken](url`
	got := renderAll(markdowntext.Elements(src))
	want := "<p>Literal *stars* and [brackets] plus **unclosed and *also unclosed and [broken](url</p>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestLinks_SafeSchemes(t *testing.T) {
	cases := []struct {
		md   string
		want string
	}{
		{"[Site](https://example.com/a?x=1&y=2)", "<p><a href='https://example.com/a?x=1&amp;y=2'>Site</a></p>"},
		{"[HTTP](http://example.com)", "<p><a href='http://example.com'>HTTP</a></p>"},
		{"[Mail](mailto:hi@example.com)", "<p><a href='mailto:hi@example.com'>Mail</a></p>"},
		{"[Call](tel:+56912345678)", "<p><a href='tel:+56912345678'>Call</a></p>"},
		{"[Local](/about)", "<p><a href='/about'>Local</a></p>"},
		{"[Section](#hours)", "<p><a href='#hours'>Section</a></p>"},
		{"[**Bold** link](https://example.com)", "<p><a href='https://example.com'><strong>Bold</strong> link</a></p>"},
	}
	for _, tc := range cases {
		got := renderAll(markdowntext.Elements(tc.md))
		if got != tc.want {
			t.Errorf("input %q:\ngot  %q\nwant %q", tc.md, got, tc.want)
		}
	}
}

func TestSecurity_RawHTMLIsEscaped(t *testing.T) {
	src := `<script>alert(1)</script> and <img src=x onerror=alert(1)>`
	got := renderAll(markdowntext.Elements(src))
	if strings.Contains(got, "<script>") || strings.Contains(got, "<img") {
		t.Fatalf("raw HTML must be escaped, got %q", got)
	}
	if !strings.Contains(got, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("expected escaped script tag, got %q", got)
	}
}

func TestSecurity_UnsafeLinkSchemesRejected(t *testing.T) {
	cases := []string{
		"[Click](javascript:alert(1))",
		"[Click](JAVASCRIPT:alert(1))",
		"[Click](  javascript:alert(1))",
		"[Click](data:text/html,<script>alert(1)</script>)",
		"[Click](vbscript:msgbox(1))",
		"[Click](//evil.example/phish)",
		"[Click](https://example.com/\x00bad)",
	}
	for _, md := range cases {
		got := renderAll(markdowntext.Elements(md))
		if strings.Contains(got, "<a ") || strings.Contains(got, "href=") {
			t.Errorf("unsafe link %q rendered as anchor: %q", md, got)
		}
		if got != "<p>Click</p>" {
			t.Errorf("unsafe link %q: got %q, want %q", md, got, "<p>Click</p>")
		}
	}
}
