package render

import "strings"

// splitPath splits a slash-separated path into segments, dropping empties.
func splitPath(p string) []string {
	out := []string{}
	for _, seg := range strings.Split(p, "/") {
		if seg != "" {
			out = append(out, seg)
		}
	}
	return out
}

// joinUpTo returns the first i+1 segments of p joined by /.
func joinUpTo(p string, i int) string {
	segs := splitPath(p)
	if i >= len(segs) {
		i = len(segs) - 1
	}
	return strings.Join(segs[:i+1], "/")
}
