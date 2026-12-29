# markdowntext
<img src="docs/img/badges.svg">

Isomorphic Markdown-to-`dom.Element` renderer for `webtyp`. Runs the same code in the browser (`goesm`) and on the server, never emits raw HTML, and rejects unsafe link schemes.

```go
import (
	"webtyp.com/html"
	"webtyp.com/markdowntext"
)

container := html.Div()
for _, el := range markdowntext.Elements(body) {
	container.Child(el)
}
```

## Supported subset

| Markdown | Element |
|---|---|
| `## Heading` / `### Heading` | `<h2>` / `<h3>` |
| Paragraphs separated by blank lines | `<p>` (two trailing spaces or `\` → `<br>`) |
| `- item` / `* item` | `<ul><li>…</li></ul>` |
| `1. item` | `<ol><li>…</li></ol>` |
| `**bold**` / `*italic*` | `<strong>` / `<em>` |
| `[label](url)` | `<a href="…">` (only `https://`, `http://`, `mailto:`, `tel:`, `/…`, `#…`) |
| `\*`, `\[`, `\]`, `\(`, `\)`, `\\` | literal character |

Raw HTML in the input is always escaped as text. Links with unsafe schemes (`javascript:`, `data:`, `vbscript:`, `//…`) render their label as plain text without an `<a>` tag.

## Docs

- [Tests](docs/TESTS.md)
