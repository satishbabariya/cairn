# Per-repo full-text search (Plan 05)

Cairn's `/<npub>/<repo>/+search` page runs `rg --json` against a per-ref git
worktree materialized on demand. When `rg` is absent (e.g. minimal Docker
images), it falls back to `git grep`. Results are cached only via the
worktree (LRU, default 32 entries); the search itself runs on every request.

## Query syntax

| Token            | Meaning                                                |
|------------------|--------------------------------------------------------|
| `foo bar`        | Literal substring search (case-insensitive by default) |
| `re:^func`       | Regex mode for the rest of the pattern                 |
| `case:Foo`       | Case-sensitive match                                   |
| `path:*.go`      | Restrict to files matching glob (repeatable)           |
| `lang:go`        | Restrict to files of language type (rg --type)         |

Filters compose: `path:*.go re:^func` matches function declarations in Go
files. Multiple `path:` and `lang:` tokens are unioned.

## Endpoints

- `GET /<npub>/<repo>/+search?q=<query>&ref=<ref>` — HTML page.
- `GET /<npub>/<repo>/+search.json?q=<query>&ref=<ref>` — JSON for the
  search-box island. Live updates fire 150 ms after the last keystroke and
  abort any in-flight request.

## Worktree layout

```
$CAIRN_HOME/worktrees/
  <sha256-prefix-of-repo-key>/
    HEAD/                       # checked-out ref
    main/
    feature-foo/                # slashes become dashes
```

Eviction is LRU, capped at 32 by default. Lower the cap if disk pressure is
a concern; raise it for large monorepos with many active branches.

## Operational notes

- `rg` is in the `cairn:full` Docker image. The (since-removed)
  `cairn:static` image lost search support along with archives in Plan 03.
- `git grep` is always available because the same image already needs it for
  archive download. So search degrades gracefully but always works on a
  full deployment.
