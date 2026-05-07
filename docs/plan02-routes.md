# URL grammar (Plan 02)

| Route                                          | Purpose                                                  |
|-----------------------------------------------|----------------------------------------------------------|
| `GET /`                                       | Home page                                                |
| `GET /<npub>/<repo>`                          | Repo landing page (default ref's tree + README)          |
| `GET /<npub>/<repo>/+refs`                    | Branch and tag listing                                   |
| `GET /<npub>/<repo>/+log/<ref>`               | Commit log; `?cursor=<oid>&n=<count>` for pagination     |
| `GET /<npub>/<repo>/+show/<oid>`              | Single commit detail with diffstat                       |
| `GET /<npub>/<repo>/+/<ref>/<path>`           | Tree (path → directory) or blob (path → file)            |
| `GET /<npub>/<repo>/+raw/<ref>/<path>`        | Raw blob bytes with `Content-Type` from extension        |
| `GET /<npub>/<repo>/+archive/<ref>.tar.gz`    | Tarball via `git archive`                                |
| `GET /<npub>/<repo>/+archive/<ref>.zip`       | Zip via `git archive`                                    |
| `GET /+health/{live,ready}`                   | Health endpoints                                         |
| `GET /+metrics`                               | Prometheus exposition                                    |
| `GET /+static/...`                            | Embedded JS/CSS                                          |

`<ref>` accepts `HEAD`, branch names without slashes, tag names, full 40-char
oids, or oid prefixes ≥ 4 chars. Multi-segment branch names (`feature/foo`) are
not yet supported in URLs; this lifts in Plan 06 alongside Nostr discovery.

Limits in v1:

- Blob view caps at 5 MB; oversize blobs return 413 with a "raw link" hint.
- Log pagination defaults to 50, capped at 200 per page via `?n=`.
