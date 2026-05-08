package search

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Result is one match in one file.
type Result struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Snippet string `json:"snippet"`
}

// Runner shells out to ripgrep, falling back to git grep when rg is absent.
type Runner struct{}

// NewRunner returns a Runner.
func NewRunner() *Runner { return &Runner{} }

// Search runs query against worktree and returns up to limit results. The
// runner detects rg at call time so PATH changes between calls take effect.
func (r *Runner) Search(ctx context.Context, worktree string, q Query, limit int) ([]Result, error) {
	if rg, err := exec.LookPath("rg"); err == nil {
		return r.searchRg(ctx, rg, worktree, q, limit)
	}
	if git, err := exec.LookPath("git"); err == nil {
		return r.searchGitGrep(ctx, git, worktree, q, limit)
	}
	return nil, errors.New("search: neither rg nor git available on PATH")
}

func (r *Runner) searchRg(ctx context.Context, rg, worktree string, q Query, limit int) ([]Result, error) {
	if q.Pattern == "" {
		return nil, nil
	}
	args := []string{
		"--json",
		"--no-heading",
		"--max-count", strconv.Itoa(limit),
		"--max-filesize", "2M",
		"-C", "0",
	}
	if !q.Regex {
		args = append(args, "--fixed-strings")
	}
	if !q.Case {
		args = append(args, "-i")
	}
	for _, g := range q.Globs {
		args = append(args, "--glob", g)
	}
	for _, lt := range q.LangTypes {
		args = append(args, "--type", lt)
	}
	args = append(args, "--", q.Pattern, worktree)

	cmd := exec.CommandContext(ctx, rg, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("rg pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("rg start: %w", err)
	}

	var out []Result
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() && len(out) < limit {
		var ev rgEvent
		if err := json.Unmarshal(scanner.Bytes(), &ev); err != nil {
			continue
		}
		if ev.Type != "match" {
			continue
		}
		path := ev.Data.Path.Text
		// rg returns absolute paths when given a directory; trim the worktree
		// prefix so paths are repo-relative.
		path = strings.TrimPrefix(path, worktree)
		path = strings.TrimPrefix(path, "/")
		out = append(out, Result{
			Path:    path,
			Line:    ev.Data.LineNumber,
			Column:  ev.Data.Submatches.firstColumn(),
			Snippet: ev.Data.Lines.Text,
		})
	}
	_ = cmd.Wait()
	if err := scanner.Err(); err != nil {
		return out, fmt.Errorf("rg scan: %w", err)
	}
	return out, nil
}

// rg --json structured event (only the bits we use).
type rgEvent struct {
	Type string `json:"type"`
	Data struct {
		Path struct {
			Text string `json:"text"`
		} `json:"path"`
		Lines struct {
			Text string `json:"text"`
		} `json:"lines"`
		LineNumber int        `json:"line_number"`
		Submatches submatches `json:"submatches"`
	} `json:"data"`
}

type submatches []struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

func (s submatches) firstColumn() int {
	if len(s) == 0 {
		return 0
	}
	return s[0].Start + 1
}

func (r *Runner) searchGitGrep(ctx context.Context, git, worktree string, q Query, limit int) ([]Result, error) {
	if q.Pattern == "" {
		return nil, nil
	}
	args := []string{"-C", worktree, "grep", "--null", "-n"}
	if !q.Regex {
		args = append(args, "--fixed-strings")
	}
	if !q.Case {
		args = append(args, "-i")
	}
	args = append(args, "--", q.Pattern)
	for _, g := range q.Globs {
		args = append(args, ":(glob)"+g)
	}

	cmd := exec.CommandContext(ctx, git, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("git grep pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("git grep start: %w", err)
	}

	var out []Result
	br := bufio.NewReader(stdout)
	for len(out) < limit {
		line, err := br.ReadBytes('\n')
		if len(line) == 0 && err != nil {
			break
		}
		// git grep --null prints "<path>\0<lineno>:<line>".
		nul := bytes.IndexByte(line, 0)
		if nul < 0 {
			continue
		}
		path := string(line[:nul])
		rest := string(bytes.TrimRight(line[nul+1:], "\n"))
		colon := strings.IndexByte(rest, ':')
		if colon < 0 {
			continue
		}
		lineNum, _ := strconv.Atoi(rest[:colon])
		out = append(out, Result{
			Path:    path,
			Line:    lineNum,
			Snippet: rest[colon+1:],
		})
	}
	_ = cmd.Wait()
	return out, nil
}
