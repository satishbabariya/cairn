CREATE TABLE parse_cache (
  repo_key        TEXT NOT NULL,
  blob_oid        TEXT NOT NULL,
  language        TEXT NOT NULL,
  symbols_json    TEXT NOT NULL,
  highlights_html TEXT NOT NULL,
  created_at      INTEGER NOT NULL,
  PRIMARY KEY (repo_key, blob_oid)
);

CREATE TABLE defs (
  repo_key TEXT NOT NULL,
  blob_oid TEXT NOT NULL,
  symbol   TEXT NOT NULL,
  kind     TEXT NOT NULL,
  line     INTEGER NOT NULL,
  col      INTEGER NOT NULL
);

CREATE INDEX defs_repo_symbol ON defs(repo_key, symbol);
CREATE INDEX defs_repo_blob   ON defs(repo_key, blob_oid);
