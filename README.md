# cairn

A Nostr-native git repository browser. Single static binary, three deploy modes
(personal / gateway / repo), read-only in v1.

> **Status:** Pre-alpha. Plans 01 (foundation), 02 (git read paths),
> 03 (highlights), 04 (markdown M2), and 05 (search) are implemented.
> READMEs and `.md` blobs render properly; per-repo full-text search via
> `rg` works on `/<npub>/<repo>/+search`. Repos are still registered
> manually via `[[manual_repos]]`; Nostr discovery arrives in Plan 06.

## License

Apache-2.0. See `LICENSE`.
