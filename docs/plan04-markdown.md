# Markdown rendering (Plan 04)

Cairn renders Markdown via [goldmark](https://github.com/yuin/goldmark) with a
small stack of extensions wired by `internal/render/markdown`:

- **GFM** — tables, strikethrough, linkify, task lists
- **Footnotes** — `[^1]` references
- **Auto heading IDs** — every `## Foo` gets `id="foo"`
- **Emoji** — `:rocket:` shortcodes
- **Admonitions** — GHFM `> [!NOTE]` (also TIP, IMPORTANT, WARNING, CAUTION)
- **Repo-relative link rewriting** — `./guide.md` → `/<npub>/<repo>/+/<ref>/<path>/guide.md`
- **Fenced-code highlighting** — ` ```go ` blocks pipe through Plan 03's
  tree-sitter highlighter; `mermaid` blocks become a placeholder; everything
  else becomes a plain `<pre><code>`.
- **Math** — `$$ ... $$` for display, `$ ... $` for inline (with prose-safe
  detection that ignores `$15` etc). Rendered client-side via the KaTeX island.
- **Mermaid** — ` ```mermaid ` blocks become `<pre class="mermaid">`
  placeholders, hydrated by the Mermaid island on first paint.
- **Sanitization** — bluemonday strict policy with explicit allowances for
  the classes/attrs our extensions emit.

Output is rendered on every request. There is no per-(blob, ref, path) cache
in Plan 04; markdown rendering is cheap and the headers carry standard
`Cache-Control` for revalidation.

## What's not yet implemented

- Doc-tree sidebar in the UI. Detection lives in `internal/render/markdown.DetectDocTree`
  but the sidebar is not yet wired into `doc.templ`.
- KaTeX is **client-side**; a server-side path requires either a Node sidecar
  or a (currently nonexistent) pure-Go KaTeX. Out of scope.
- Per-page CSP nonce for the Mermaid SVG output. Sanitizer covers most of it;
  CSP tightening lands in Plan 08.

## Known limitations

- **Math markers inside fenced code blocks are detected as math.** Plan 04's
  math substitution runs as a regex over the rendered HTML, so `$x$` inside
  a ` ```python ` code fence will be rewritten as a math span. A proper fix
  walks paragraph AST nodes instead and skips inline `<code>` and
  `FencedCodeBlock` content; deferred to a small follow-up plan.
