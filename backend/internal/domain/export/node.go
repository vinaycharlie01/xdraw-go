package export

import (
	"strings"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// node is a part of an SVG document: a tag, or text without one.
type node struct {
	tag      string
	attrs    []attr
	text     string
	comment  bool
	children []*node
}

type attr struct{ name, value string }

func tag(name string) *node { return &node{tag: name} }

func textNode(s string) *node { return &node{text: s} }

func comment(s string) *node { return &node{text: " " + s + " ", comment: true} }

// set changes an attribute. Setting it again keeps its place.
func (n *node) set(name, value string) *node {
	for i := range n.attrs {
		if n.attrs[i].name == name {
			n.attrs[i].value = value
			return n
		}
	}
	n.attrs = append(n.attrs, attr{name, value})
	return n
}

// num is set for a number.
func (n *node) num(name string, value float64) *node { return n.set(name, jsnum.String(value)) }

func (n *node) add(children ...*node) *node {
	n.children = append(n.children, children...)
	return n
}

var (
	escapeText = strings.NewReplacer("&", "&amp;", "\u00a0", "&#160;", "<", "&lt;", ">", "&gt;")
	escapeAttr = strings.NewReplacer("&", "&amp;", "\u00a0", "&#160;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
)

func (n *node) write(b *strings.Builder) {
	switch {
	case n.comment:
		b.WriteString("<!--" + n.text + "-->")
		return
	case n.tag == "":
		b.WriteString(escapeText.Replace(n.text))
		return
	}
	b.WriteString("<" + n.tag)
	for _, a := range n.attrs {
		b.WriteString(" " + a.name + `="` + escapeAttr.Replace(a.value) + `"`)
	}
	b.WriteString(">")
	for _, c := range n.children {
		c.write(b)
	}
	b.WriteString("</" + n.tag + ">")
}

func (n *node) String() string {
	var b strings.Builder
	n.write(&b)
	return b.String()
}
