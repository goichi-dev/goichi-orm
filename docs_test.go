package orm

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestDocLinks follows every link between the README and the pages in docs.
func TestDocLinks(t *testing.T) {
	files, err := filepath.Glob("docs/*.md")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, "README.md", "CHANGELOG.md")
	text, anchors := map[string]string{}, map[string]bool{}
	drop := regexp.MustCompile(`[^\p{L}\p{M}\p{N}_\- ]`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		f = filepath.ToSlash(f)
		for i, part := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "```") {
			if i%2 == 1 {
				continue
			}
			text[f] += part
			for line := range strings.Lines(part) {
				if title, ok := strings.CutPrefix(strings.TrimLeft(line, "#"), " "); ok && line[0] == '#' {
					anchors[f+"#"+strings.ReplaceAll(drop.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), ""), " ", "-")] = true
				}
			}
		}
	}
	links := 0
	for f, s := range text {
		for _, m := range regexp.MustCompile(`\]\(((?:\.\./)?(?:docs/)?[\w-]+\.md)?(#[^)\s]+)?\)`).FindAllStringSubmatch(s, -1) {
			to := f
			if m[1] != "" {
				to = filepath.ToSlash(filepath.Join(filepath.Dir(f), m[1]))
			}
			if _, err := os.Stat(to); err != nil || m[2] != "" && !anchors[to+m[2]] {
				t.Errorf("%s links to %s%s, which is not there", f, m[1], m[2])
			}
			links++
		}
	}
	if links < 60 {
		t.Errorf("only %d links found", links)
	}
}
