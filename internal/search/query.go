package search

import "strings"

// Query is the structured form of a user search input.
type Query struct {
	Pattern   string   // literal or regex (depends on Regex)
	Regex     bool     // true when "re:..." was the leading token
	Case      bool     // true when any "case:..." token appeared
	Globs     []string // path:*.go globs (rg --glob, git grep --pathspec)
	LangTypes []string // lang:go aliases (rg --type)
}

// ParseQuery splits raw on whitespace and consumes filter tokens prefixed by
// "re:", "case:", "path:", "lang:". Remaining tokens are joined back into
// the search Pattern in original order.
func ParseQuery(raw string) Query {
	var q Query
	var patternParts []string

	for _, tok := range strings.Fields(raw) {
		switch {
		case strings.HasPrefix(tok, "re:"):
			q.Regex = true
			rest := strings.TrimPrefix(tok, "re:")
			if rest != "" {
				patternParts = append(patternParts, rest)
			}
		case strings.HasPrefix(tok, "case:"):
			q.Case = true
			rest := strings.TrimPrefix(tok, "case:")
			if rest != "" {
				patternParts = append(patternParts, rest)
			}
		case strings.HasPrefix(tok, "path:"):
			rest := strings.TrimPrefix(tok, "path:")
			if rest != "" {
				q.Globs = append(q.Globs, rest)
			}
		case strings.HasPrefix(tok, "lang:"):
			rest := strings.TrimPrefix(tok, "lang:")
			if rest != "" {
				q.LangTypes = append(q.LangTypes, rest)
			}
		default:
			patternParts = append(patternParts, tok)
		}
	}
	q.Pattern = strings.Join(patternParts, " ")
	return q
}
