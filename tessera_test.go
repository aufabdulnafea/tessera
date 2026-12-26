package tessera

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	for _, c := range []struct {
		cur, total int
		want       string
	}{
		{1, 0, "[]"},
		{1, 1, "[1]"},
		{4, 7, "[1 2 3 4 5 6 7]"},
		{1, 12, "[1 2 3 4 5 0 12]"},
		{5, 12, "[1 0 4 5 6 0 12]"},
		{6, 12, "[1 0 5 6 7 0 12]"},
		{12, 12, "[1 0 8 9 10 11 12]"},
	} {
		if got := fmt.Sprint(Pages(c.cur, c.total)); got != c.want {
			t.Errorf("Pages(%d, %d) = %s, want %s", c.cur, c.total, got, c.want)
		}
	}
}

// Every icon is well-formed SVG markup, so a typo can't break the page around it.
func TestIcons(t *testing.T) {
	for name := range Icons {
		svg, err := Icon(name)
		if err != nil {
			t.Fatal(err)
		}
		d := xml.NewDecoder(strings.NewReader(string(svg)))
		for {
			if _, err := d.Token(); err != nil {
				if err != io.EOF {
					t.Errorf("icon %s: %v", name, err)
				}
				break
			}
		}
	}
	if _, err := Icon("nope"); err == nil {
		t.Error("unknown icon should fail")
	}
}

// The agent skill lists every icon and every docs example, and no others.
func TestSkill(t *testing.T) {
	b, err := os.ReadFile("skills/tessera/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	var icons, examples []string
	for name := range Icons {
		icons = append(icons, name)
	}
	paths, _ := filepath.Glob("docs/examples/*.html")
	for _, p := range paths {
		examples = append(examples, strings.TrimSuffix(filepath.Base(p), ".html"))
	}
	for _, c := range []struct {
		what, list string
		want       []string
	}{
		{"icons", "Names: `([^`]+)`", icons},
		{"examples", "exact markup for: `([^`]+)`", examples},
	} {
		m := regexp.MustCompile(c.list).FindSubmatch(b)
		if m == nil {
			t.Fatalf("SKILL.md has no list of %s", c.what)
		}
		got := strings.Fields(string(m[1]))
		slices.Sort(got)
		slices.Sort(c.want)
		if !slices.Equal(got, c.want) {
			t.Errorf("SKILL.md %s are out of date\n got %v\nwant %v", c.what, got, c.want)
		}
	}
}
