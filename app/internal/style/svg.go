package style

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

func (n *node) attr(local string) (string, bool) {
	for _, a := range n.attrs {
		if a.Name.Local == local && (a.Name.Space == "" || a.Name.Space == "http://www.w3.org/2000/svg") {
			return a.Value, true
		}
	}
	return "", false
}

func (n *node) id() string {
	v, _ := n.attr("id")
	return v
}

func parseSVG(data []byte) (*node, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var stack []*node
	var root *node
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &node{name: t.Name, attrs: t.Copy().Attr}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, n)
			} else if root == nil {
				root = n
			} else {
				return nil, errors.New("more than one root element")
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		}
	}
	if root == nil || root.name.Local != "svg" {
		return nil, errors.New("not an SVG document")
	}
	return root, nil
}

func (n *node) write(b *strings.Builder, skipID bool) {
	b.WriteByte('<')
	b.WriteString(n.name.Local)
	for _, a := range n.attrs {
		if skipID && a.Name.Local == "id" {
			continue
		}
		writeAttr(b, a)
	}
	if len(n.children) == 0 && strings.TrimSpace(n.text) == "" {
		b.WriteString("/>")
		return
	}
	b.WriteByte('>')
	if n.text != "" {
		_ = xml.EscapeText(stringWriter{b}, []byte(n.text))
	}
	for _, c := range n.children {
		c.write(b, false)
	}
	b.WriteString("</")
	b.WriteString(n.name.Local)
	b.WriteByte('>')
}

func writeAttr(b *strings.Builder, a xml.Attr) {
	b.WriteByte(' ')
	switch a.Name.Space {
	case "xmlns":
		b.WriteString("xmlns:" + a.Name.Local)
	case "http://www.w3.org/1999/xlink":
		b.WriteString("xlink:" + a.Name.Local)
	case "http://www.w3.org/XML/1998/namespace":
		b.WriteString("xml:" + a.Name.Local)
	default:
		b.WriteString(a.Name.Local)
	}
	b.WriteString(`="`)
	_ = xml.EscapeText(stringWriter{b}, []byte(a.Value))
	b.WriteByte('"')
}

func (n *node) openTag(b *strings.Builder) {
	b.WriteByte('<')
	b.WriteString(n.name.Local)
	for _, a := range n.attrs {
		if a.Name.Local != "id" {
			writeAttr(b, a)
		}
	}
	b.WriteByte('>')
}

func (w stringWriter) Write(p []byte) (int, error) { return w.b.Write(p) }

var definitions = map[string]bool{
	"defs": true, "style": true, "clipPath": true, "mask": true, "linearGradient": true,
	"radialGradient": true, "symbol": true, "title": true, "desc": true, "metadata": true,
}

var forbidden = map[string]string{
	"text": "text", "tspan": "text", "textPath": "text", "image": "embedded images",
	"pattern": "patterns", "marker": "markers", "filter": "filters", "foreignObject": "foreign objects",
}

var forbiddenAttrs = map[string]string{
	"filter": "filters", "marker-start": "markers", "marker-mid": "markers", "marker-end": "markers",
}

func checkFeatures(n *node) error {
	if what, bad := forbidden[n.name.Local]; bad {
		return fmt.Errorf("uses %s (<%s>)", what, n.name.Local)
	}
	for _, a := range n.attrs {
		if what, bad := forbiddenAttrs[a.Name.Local]; bad && a.Value != "none" {
			return fmt.Errorf("uses %s (%s=%q)", what, a.Name.Local, a.Value)
		}
	}
	for _, c := range n.children {
		if err := checkFeatures(c); err != nil {
			return err
		}
	}
	return nil
}
