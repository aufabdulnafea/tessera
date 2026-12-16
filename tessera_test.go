package tessera

import (
	"encoding/xml"
	"fmt"
	"io"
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
