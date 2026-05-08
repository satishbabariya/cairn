# Code intelligence (Plan 03)

Cairn parses every blob it serves with [tree-sitter](https://tree-sitter.github.io/)
and caches the rendered HTML keyed by the immutable git blob oid.

## Supported languages (v0.0.3)

| Language     | Extensions       |
|--------------|------------------|
| Go           | `.go`            |
| Rust         | `.rs`            |
| Python       | `.py`            |
| Markdown     | `.md`            |

Anything else falls back to plain HTML-escaped monospace.

TypeScript and JavaScript are intentionally excluded for now: the upstream
queries use the `#is-not?` predicate that smacker's bundled tree-sitter
runtime doesn't recognise. Both return in **Plan 03b** alongside a switch to
the official `tree-sitter/go-tree-sitter` bindings.

## What's NOT in Plan 03 (deferred to 03b)

- **Symbol outline rail.** Requires per-language `symbols.scm` queries that
  upstream tree-sitter repos don't ship.
- **Lexical jump-to-def + `/+defs` endpoint.** Requires `locals.scm`; upstream
  tree-sitter-go doesn't ship one and others diverge from one another.
- **Per-line anchors (`#L42`).** Splitting highlighted HTML on newlines breaks
  spans that wrap multi-line tokens (Go raw strings, Python triple strings,
  Markdown code fences). 03b uses CSS counters instead.

## Caching invariants

- The cache key is `(repo_key, blob_oid)`. Blob oids are immutable in git, so
  cache entries never go stale; the only eviction reason is size budget.
- `repo_key` is `<npub>/<name>` for now. Plan 06 swaps this to the
  earliest-unique-commit (EUC) without a structural migration — only the
  column values get rewritten.

## CGO

tree-sitter is a C library. cairn from Plan 03 onward requires a C compiler at
build time and `libc` at runtime. The Plan-01 `cairn:static` distroless image
is gone; only `cairn:full` (Alpine + git + ripgrep) is published. macOS and
Windows release archives are deferred to a later plan that adds a proper
cross-CGO toolchain.
