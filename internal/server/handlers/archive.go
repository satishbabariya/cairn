package handlers

import (
	"io"
	"net/http"
	"os/exec"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/server/middleware"
)

// Archive handles /{npub}/{repo}/+archive/{filename} where filename is one of
// "<ref>.tar.gz", "<ref>.tgz", or "<ref>.zip".
//
// We shell out to `git archive` because go-git's archive support is
// incomplete and the cairn:full Docker variant already includes git.
// In the cairn:static variant this returns 501 because the binary is absent.
func Archive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		filename := chi.URLParam(r, "filename")

		ref, format, ok := splitArchiveFilename(filename)
		if !ok {
			http.NotFound(w, r)
			return
		}
		hash, err := fac.ResolveRef(ref)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		gitBin, err := exec.LookPath("git")
		if err != nil {
			http.Error(w, "archive requires git binary on PATH", http.StatusNotImplemented)
			return
		}

		var gitFmt, ctype string
		switch format {
		case "tar.gz", "tgz":
			gitFmt, ctype = "tar.gz", "application/gzip"
		case "zip":
			gitFmt, ctype = "zip", "application/zip"
		default:
			http.NotFound(w, r)
			return
		}

		cmd := exec.CommandContext(r.Context(), gitBin,
			"--git-dir", fac.Path,
			"archive", "--format="+gitFmt, hash.String())
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			http.Error(w, "pipe: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := cmd.Start(); err != nil {
			http.Error(w, "start: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
		_, _ = io.Copy(w, stdout)
		_ = stdout.Close()
		_ = cmd.Wait()
	}
}

// splitArchiveFilename parses "<ref>.tar.gz" / ".tgz" / ".zip" into (ref, format).
func splitArchiveFilename(name string) (ref, format string, ok bool) {
	for _, suffix := range []string{".tar.gz", ".tgz", ".zip"} {
		if strings.HasSuffix(name, suffix) {
			return name[:len(name)-len(suffix)], strings.TrimPrefix(suffix, "."), true
		}
	}
	return "", "", false
}
