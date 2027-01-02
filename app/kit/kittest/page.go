package kittest

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// Element is part of a rendered page.
type Element struct {
	t    *testing.T
	node *html.Node
}

// Page requests a page as a browser would and parses it, failing the test if it
// is not served.
func (s *Slice) Page(path string) Element {
	s.t.Helper()
	status, body := s.Get(path)
	if status != http.StatusOK {
		s.t.Fatalf("GET %s: status %d: %s", path, status, body)
	}
	root, err := html.Parse(strings.NewReader(body))
	if err != nil {
		s.t.Fatalf("GET %s: %v", path, err)
	}
	return Element{s.t, root}
}

// TestID returns the one element with this data-testid, failing the test if
// there is not exactly one.
func (e Element) TestID(id string) Element {
	e.t.Helper()
	found := e.AllTestID(id)
	if len(found) != 1 {
		e.t.Fatalf("%d elements with data-testid %q, want 1", len(found), id)
	}
	return found[0]
}

// AllTestID returns the elements with this data-testid.
func (e Element) AllTestID(id string) []Element {
	return e.find(func(n *html.Node) bool { return attr(n, "data-testid") == id })
}

// Attr returns the value of an attribute, or "".
func (e Element) Attr(name string) string { return attr(e.node, name) }

// HasAttr reports whether the element has an attribute, such as "disabled".
func (e Element) HasAttr(name string) bool {
	return slices.ContainsFunc(e.node.Attr, func(a html.Attribute) bool { return a.Key == name })
}

// Text returns the text inside the element, with runs of space collapsed.
func (e Element) Text() string {
	var text strings.Builder
	for n := range e.node.Descendants() {
		if n.Type == html.TextNode {
			text.WriteString(n.Data + " ")
		}
	}
	return strings.Join(strings.Fields(text.String()), " ")
}

func (e Element) find(match func(*html.Node) bool) []Element {
	var found []Element
	for n := range e.node.Descendants() {
		if n.Type == html.ElementNode && match(n) {
			found = append(found, Element{e.t, n})
		}
	}
	return found
}

func attr(n *html.Node, name string) string {
	i := slices.IndexFunc(n.Attr, func(a html.Attribute) bool { return a.Key == name })
	if i < 0 {
		return ""
	}
	return n.Attr[i].Val
}
