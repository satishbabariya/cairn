package git

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// CommitSummary is the row form used by log views.
type CommitSummary struct {
	Hash        plumbing.Hash
	Subject     string
	Author      string
	AuthorEmail string
	When        time.Time
}

// LogPage is one slice of commits returned by Log.
type LogPage struct {
	Commits    []CommitSummary
	NextCursor string // pass back as `cursor` to fetch the next page; "" when exhausted
}

// Log returns up to limit commits reachable from start, beginning at cursor
// (which is itself a commit hash) when set. cursor == "" means start.
func (f *Facade) Log(start plumbing.Hash, cursor string, limit int) (LogPage, error) {
	if limit <= 0 {
		limit = 50
	}
	from := start
	if cursor != "" {
		from = plumbing.NewHash(cursor)
		if from.IsZero() {
			return LogPage{}, fmt.Errorf("invalid cursor %q", cursor)
		}
	}
	iter, err := f.r.Log(&logFromOptions(from))
	if err != nil {
		return LogPage{}, fmt.Errorf("log: %w", err)
	}
	defer iter.Close()

	out := LogPage{}
	for i := 0; i < limit; i++ {
		c, err := iter.Next()
		if err != nil {
			break
		}
		out.Commits = append(out.Commits, summary(c))
	}
	if next, err := iter.Next(); err == nil {
		out.NextCursor = next.Hash.String()
	}
	return out, nil
}

// CommitFile is one path's contribution to a commit's diff.
type CommitFile struct {
	Path    string
	Added   int
	Deleted int
}

// CommitDetail is the rich form used by the Show view.
type CommitDetail struct {
	Hash    plumbing.Hash
	Subject string
	Body    string
	Author  string
	When    time.Time
	Parents []plumbing.Hash
	Files   []CommitFile
}

// CommitDetail loads metadata + per-file numstat for a single commit.
func (f *Facade) CommitDetail(h plumbing.Hash) (CommitDetail, error) {
	c, err := f.r.CommitObject(h)
	if err != nil {
		return CommitDetail{}, fmt.Errorf("commit %s: %w", h, err)
	}
	subj, body := splitMessage(c.Message)
	d := CommitDetail{
		Hash:    h,
		Subject: subj,
		Body:    body,
		Author:  c.Author.Name,
		When:    c.Author.When,
	}
	for _, p := range c.ParentHashes {
		d.Parents = append(d.Parents, p)
	}

	stats, err := commitStats(c)
	if err != nil {
		return d, err
	}
	d.Files = stats
	return d, nil
}

func splitMessage(m string) (string, string) {
	parts := strings.SplitN(strings.TrimRight(m, "\n"), "\n\n", 2)
	subject := strings.TrimSpace(parts[0])
	if len(parts) == 2 {
		return subject, strings.TrimSpace(parts[1])
	}
	return subject, ""
}

func summary(c *object.Commit) CommitSummary {
	subj, _ := splitMessage(c.Message)
	return CommitSummary{
		Hash:        c.Hash,
		Subject:     subj,
		Author:      c.Author.Name,
		AuthorEmail: c.Author.Email,
		When:        c.Author.When,
	}
}

func commitStats(c *object.Commit) ([]CommitFile, error) {
	stats, err := c.Stats()
	if err != nil {
		return nil, fmt.Errorf("stats: %w", err)
	}
	out := make([]CommitFile, 0, len(stats))
	for _, s := range stats {
		out = append(out, CommitFile{Path: s.Name, Added: s.Addition, Deleted: s.Deletion})
	}
	return out, nil
}
