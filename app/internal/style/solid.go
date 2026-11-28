package style

import (
	"fmt"
	"strconv"
	"strings"
)

func outlined(chain []*node) bool {
	for _, n := range chain {
		if _, ok := n.attr("data-outline"); ok {
			return true
		}
	}
	return false
}

func inherited(chain []*node) ink {
	k := ink{fill: "black", stroke: "none", width: 1}
	for _, n := range chain {
		k = k.from(n)
	}
	return k
}

func (k ink) from(n *node) ink {
	if v, ok := n.attr("fill"); ok {
		k.fill = v
	}
	if v, ok := n.attr("stroke"); ok {
		k.stroke = v
	}
	if v, ok := n.attr("stroke-width"); ok {
		if w, err := strconv.ParseFloat(v, 64); err == nil {
			k.width = w
		}
	}
	return k
}

var shapes = map[string]bool{
	"rect": true, "path": true, "circle": true, "ellipse": true, "polygon": true, "polyline": true, "line": true,
}

var paintAttrs = map[string]bool{
	"fill": true, "stroke": true, "stroke-width": true, "stroke-linejoin": true, "stroke-linecap": true,
	"style": true, "class": true, "opacity": true, "fill-opacity": true, "stroke-opacity": true,
}

func (b *builder) writeSolid(s *strings.Builder, n *node, mode paint, k ink) {
	k = k.from(n)
	color := "var(--outline)"
	if mode == asTint {
		color = b.tint
	}
	s.WriteByte('<')
	s.WriteString(n.name.Local)
	for _, a := range n.attrs {
		if a.Name.Local == "id" || paintAttrs[a.Name.Local] {
			continue
		}
		writeAttr(s, a)
	}
	if shapes[n.name.Local] {
		filled := k.fill != "none" && n.name.Local != "line" && n.name.Local != "polyline"
		stroked := k.stroke != "none"
		if !filled && !stroked {
			s.WriteString(` fill="none"/>`)
			return
		}
		fill, stroke, width := "none", "none", 0.0
		if filled {
			fill = color
		}
		if stroked {
			stroke, width = color, k.width
		}
		if mode == asOutline {
			stroke, width = color, width+2
		}
		fmt.Fprintf(s, ` fill="%s" stroke="%s" stroke-width="%g" stroke-linejoin="miter" stroke-miterlimit="4"/>`,
			fill, stroke, width)
		return
	}
	s.WriteByte('>')
	for _, c := range n.children {
		if definitions[c.name.Local] {
			continue
		}
		b.writeSolid(s, c, mode, k)
	}
	s.WriteString("</" + n.name.Local + ">")
}
