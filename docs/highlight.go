package main

import (
	"html/template"
	"strings"
	"unicode/utf8"
)

// highlight colours HTML + Go template source for the code tabs: template actions, tags, attributes and strings.
// shortcut: a hand-rolled scanner, not a real HTML parser; fine for the docs' own examples, not for arbitrary input.
func highlight(src string) template.HTML {
	var b strings.Builder
	span := func(cls, s string) {
		b.WriteString(`<span class="` + cls + `">` + template.HTMLEscapeString(s) + `</span>`)
	}
	// action returns the {{…}} starting at i, or "" if there is none.
	action := func(s string, i int) string {
		if !strings.HasPrefix(s[i:], "{{") {
			return ""
		}
		if j := strings.Index(s[i:], "}}"); j >= 0 {
			return s[i : i+j+2]
		}
		return ""
	}
	for i := 0; i < len(src); {
		if a := action(src, i); a != "" {
			cls := "tk-tmpl"
			if strings.HasPrefix(a, "{{/*") {
				cls = "tk-com"
			}
			span(cls, a)
			i += len(a)
			continue
		}
		if strings.HasPrefix(src[i:], "<!--") {
			j := strings.Index(src[i:], "-->")
			if j < 0 {
				j = len(src) - i - 3
			}
			span("tk-com", src[i:i+j+3])
			i += j + 3
			continue
		}
		// a tag: <name or </name, then attributes up to >
		if src[i] == '<' && i+1 < len(src) && (isLetter(src[i+1]) || src[i+1] == '/' || src[i+1] == '!') {
			j := i + 1
			for j < len(src) && (isLetter(src[j]) || src[j] == '/' || src[j] == '!' || src[j] == '-' || (src[j] >= '0' && src[j] <= '9')) {
				j++
			}
			span("tk-tag", src[i:j])
			i = j
			for i < len(src) && src[i] != '>' {
				switch c := src[i]; {
				case action(src, i) != "":
					a := action(src, i)
					span("tk-tmpl", a)
					i += len(a)
				case c == '"' || c == '\'':
					k := strings.IndexByte(src[i+1:], c)
					if k < 0 {
						k = len(src) - i - 2
					}
					span("tk-str", src[i:i+k+2])
					i += k + 2
				case c == '/' && i+1 < len(src) && src[i+1] == '>':
					i++ // the '/' of '/>' goes out with the '>' below
					span("tk-tag", "/")
				case isLetter(c) || c == '-' || c == ':' || c == '@' || c == '.':
					k := i
					for k < len(src) && (isLetter(src[k]) || src[k] == '-' || src[k] == ':' || src[k] == '@' || src[k] == '.' || (src[k] >= '0' && src[k] <= '9')) {
						k++
					}
					span("tk-attr", src[i:k])
					i = k
				default:
					_, n := utf8.DecodeRuneInString(src[i:])
					b.WriteString(template.HTMLEscapeString(src[i : i+n]))
					i += n
				}
			}
			if i < len(src) {
				span("tk-tag", ">")
				i++
			}
			continue
		}
		_, n := utf8.DecodeRuneInString(src[i:])
		b.WriteString(template.HTMLEscapeString(src[i : i+n]))
		i += n
	}
	return template.HTML(b.String())
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
