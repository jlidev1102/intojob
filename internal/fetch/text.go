package fetch

import (
	"mime"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// dropped elements never contribute text.
var dropped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Svg: true,
	atom.Template: true, atom.Iframe: true, atom.Object: true, atom.Canvas: true,
}

// blocks start a new line so list items and paragraphs stay separate.
var blocks = map[atom.Atom]bool{
	atom.P: true, atom.Div: true, atom.Br: true, atom.Li: true, atom.Ul: true, atom.Ol: true,
	atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Tr: true, atom.Section: true, atom.Article: true, atom.Header: true, atom.Footer: true,
	atom.Table: true, atom.Blockquote: true, atom.Pre: true, atom.Hr: true, atom.Main: true,
	atom.Title: true, atom.Dt: true, atom.Dd: true, atom.Nav: true, atom.Aside: true,
}

var (
	spaces     = regexp.MustCompile(`[ \t\f\r\x{a0}]+`)
	whitespace = regexp.MustCompile(`\s+`)
	newlines   = regexp.MustCompile(`\n{2,}`)
)

// toText returns the readable text of doc. Plain text is only tidied.
func toText(doc, contentType string) string {
	if mt, _, _ := mime.ParseMediaType(contentType); mt == "text/plain" {
		return tidy(doc)
	}
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return tidy(doc)
	}
	var b strings.Builder
	var ldJSON []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			// Newlines in HTML source are just spaces; block tags make real ones.
			b.WriteString(whitespace.ReplaceAllString(n.Data, " "))
		case html.ElementNode:
			if n.DataAtom == atom.Script && isLDJSON(n) && n.FirstChild != nil {
				ldJSON = append(ldJSON, n.FirstChild.Data)
			}
			if dropped[n.DataAtom] {
				return
			}
			if blocks[n.DataAtom] {
				b.WriteByte('\n')
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
			if blocks[n.DataAtom] {
				b.WriteByte('\n')
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	visible := tidy(b.String())
	// Pages drawn by JavaScript often have an empty body but embed the posting as data.
	if posting := tidy(jobPostings(ldJSON)); posting != "" {
		return tidy(posting + "\n\n" + visible)
	}
	return visible
}

func isLDJSON(n *html.Node) bool {
	for _, a := range n.Attr {
		if a.Key == "type" && strings.EqualFold(strings.TrimSpace(a.Val), "application/ld+json") {
			return true
		}
	}
	return false
}

// tidy collapses runs of spaces, trims each line, and removes blank lines.
func tidy(s string) string {
	s = spaces.ReplaceAllString(s, " ")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	s = strings.Join(lines, "\n")
	s = newlines.ReplaceAllString(s, "\n")
	return strings.TrimSpace(s)
}
