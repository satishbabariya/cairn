# Configuration

Cairn reads a single TOML file (default `/etc/cairn/cairn.toml`). Environment
variables prefixed `CAIRN_` and CLI flags overlay the file.

## Plan-01 keys

```toml
mode = "personal"             # personal | gateway | repo
listen = ":8080"
data_dir = "/var/lib/cairn"
external_url = "https://cairn.example.org"

[telemetry]
log_level = "info"            # debug | info | warn | error
log_format = "json"           # text | json
```

## Environment overlays

| Variable                | Maps to                |
|-------------------------|------------------------|
| `CAIRN_MODE`            | `mode`                 |
| `CAIRN_LISTEN`          | `listen`               |
| `CAIRN_DATA_DIR`        | `data_dir`             |
| `CAIRN_EXTERNAL_URL`    | `external_url`         |
| `CAIRN_LOG_LEVEL`       | `telemetry.log_level`  |
| `CAIRN_LOG_FORMAT`      | `telemetry.log_format` |

## CLI flags

| Flag           | Maps to                 |
|----------------|-------------------------|
| `--config`     | path to TOML file       |
| `--mode`       | `mode`                  |
| `--listen`     | `listen`                |
| `--data-dir`   | `data_dir`              |
| `--debug`      | sets `log_level=debug`  |

Later plans add the `[git]`, `[nostr]`, `[gateway]`, `[personal]`, `[repo]`, `[auth]`, `[render]`, and `[overrides]` sections described in the design spec.

## Plan-02 keys

```toml
[[manual_repos]]
npub = "npub1abc"
name = "myproject"
path = "/var/lib/cairn/repos/myproject.git"
```

Each `[[manual_repos]]` entry registers one bare clone on disk under the URL
`/<npub>/<name>`. Plan 06 will replace this static configuration with Nostr
discovery, but the URL grammar will remain stable.

## Plan-03 keys

No new config keys. Tree-sitter highlighting runs unconditionally for every
supported file extension (go/rust/python/markdown).

## Plan-04 keys

The Plan-04 markdown renderer runs unconditionally for every `.md` blob and
for the repo index README. There is no `[render]` config block yet — Plan 04
ships sane defaults and exposes no knobs. A future plan may add toggles for
KaTeX, Mermaid, and admonition syntax.

## Plan-05 keys

No new config keys yet. The worktree LRU defaults to 32 and lives at
`$CAIRN_HOME/worktrees/`. A future plan may surface this and the per-result
limit as `[search]` config keys.
