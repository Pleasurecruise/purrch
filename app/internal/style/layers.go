package style

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Float returns a number from the layer's data, or def.
func (l *Layer) Float(key string, def float64) float64 {
	if v, err := strconv.ParseFloat(l.Data[key], 64); err == nil {
		return v
	}
	return def
}

// Floats returns the numbers of a data value.
func (l *Layer) Floats(key string) []float64 {
	var out []float64
	for _, f := range strings.Fields(l.Data[key]) {
		if v, err := strconv.ParseFloat(f, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

// Layer returns the layer with an id, or nil when the pose leaves it out.
func (p *Pose) Layer(id string) *Layer { return p.byID[id] }

// Hit reports whether the pose draws something at x, y (pose units), as
// drawn at rest.
func (p *Pose) Hit(x, y float64) bool {
	px := int((x - p.padded.X) * p.scale)
	py := int((y - p.padded.Y) * p.scale)
	if !(image.Point{px, py}).In(p.mask.Rect) {
		return false
	}
	return p.mask.AlphaAt(px, py).A > 24
}

// Bounds is the box of everything the pose draws at rest.
func (p *Pose) Bounds() Box {
	r := alphaBounds(p.mask)
	if r.Empty() {
		return Box{}
	}
	return Box{
		X: p.padded.X + float64(r.Min.X)/p.scale, Y: p.padded.Y + float64(r.Min.Y)/p.scale,
		W: float64(r.Dx()) / p.scale, H: float64(r.Dy()) / p.scale,
	}
}

const maskPixels = 150

func paddedBox(vb ViewBox) Box {
	return Box{X: vb.X - vb.W*0.6, Y: vb.Y - vb.H*0.6, W: vb.W * 2.2, H: vb.H * 3.6}
}

func buildPose(data []byte, colors map[string]string, tint string, files fs.FS) (*Pose, error) {
	root, err := parseSVG(data)
	if err != nil {
		return nil, err
	}
	vbText, _ := root.attr("viewBox")
	vb, err := parseViewBox(vbText)
	if err != nil {
		return nil, err
	}
	ground := vb.Y + vb.H
	if g, ok := root.attr("data-ground"); ok {
		if v, err := strconv.ParseFloat(g, 64); err == nil {
			ground = v
		}
	}
	b := &builder{root: root, padded: paddedBox(vb), scale: maskPixels / vb.W, byID: map[string]*Layer{}, tint: tint, files: files}
	b.outline = rgb(colors["outline"])
	b.rootTag = rootTag(root, colors)
	var defs strings.Builder
	collectDefs(root, &defs)
	b.defs = defs.String()
	b.mask = image.NewAlpha(image.Rect(0, 0, int(b.padded.W*b.scale), int(b.padded.H*b.scale)))

	content := findID(root, "cat-content")
	if content == nil {
		return nil, errors.New("no cat-content layer")
	}
	ancestors := pathTo(root, content)
	layer, err := b.layer(content, ancestors[:len(ancestors)-1], vb)
	if err != nil {
		return nil, err
	}
	return &Pose{ViewBox: vb, Ground: ground, Root: layer, byID: b.byID, mask: b.mask, padded: b.padded, scale: b.scale}, nil
}

func rootTag(root *node, colors map[string]string) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"`)
	style := ""
	for _, a := range root.attrs {
		switch {
		case a.Name.Local == "style":
			style = a.Value
		case a.Name.Space == "xmlns" || a.Name.Local == "xmlns" || a.Name.Local == "viewBox" ||
			a.Name.Local == "width" || a.Name.Local == "height" || a.Name.Local == "id" ||
			strings.HasPrefix(a.Name.Local, "data-"):
		default:
			writeAttr(&b, a)
		}
	}
	for _, slot := range append(Slots, "outline") {
		if c, ok := colors[slot]; ok {
			style += ";--" + slot + ":" + c
		}
	}
	if style != "" {
		b.WriteString(` style="`)
		b.WriteString(strings.TrimPrefix(style, ";"))
		b.WriteString(`"`)
	}
	return b.String()
}

func collectDefs(n *node, b *strings.Builder) {
	for _, c := range n.children {
		if definitions[c.name.Local] {
			c.write(b, false)
			continue
		}
		collectDefs(c, b)
	}
}

func findID(n *node, id string) *node {
	if n.id() == id {
		return n
	}
	for _, c := range n.children {
		if f := findID(c, id); f != nil {
			return f
		}
	}
	return nil
}

func pathTo(root, target *node) []*node {
	var walk func(n *node, trail []*node) []*node
	walk = func(n *node, trail []*node) []*node {
		if n == target {
			return trail
		}
		for _, c := range n.children {
			if found := walk(c, append(trail, c)); found != nil {
				return found
			}
		}
		return nil
	}
	return walk(root, nil)
}

func isLayer(n *node) bool { return n.name.Local == "g" && n.id() != "" }

func (b *builder) layer(n *node, ancestors []*node, vb ViewBox) (*Layer, error) {
	l := &Layer{ID: n.id(), PivotX: vb.X + vb.W/2, PivotY: vb.Y + vb.H/2}
	for _, a := range n.attrs {
		if k, ok := strings.CutPrefix(a.Name.Local, "data-"); ok && k != "pivot" {
			if l.Data == nil {
				l.Data = map[string]string{}
			}
			l.Data[k] = a.Value
		}
	}
	if v, ok := n.attr("data-pivot"); ok {
		f := strings.Fields(strings.ReplaceAll(v, ",", " "))
		if len(f) != 2 {
			return nil, fmt.Errorf("layer %s: bad data-pivot %q", l.ID, v)
		}
		x, err1 := strconv.ParseFloat(f[0], 64)
		y, err2 := strconv.ParseFloat(f[1], 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("layer %s: bad data-pivot %q", l.ID, v)
		}
		l.PivotX, l.PivotY = x, y
	}
	if _, dup := b.byID[l.ID]; dup {
		return nil, fmt.Errorf("duplicate layer id %q", l.ID)
	}
	b.byID[l.ID] = l
	chain := append(append([]*node{}, ancestors...), n)
	if file, ok := n.attr("data-image"); ok {
		piece, ok, err := b.raster(chain, file, vb)
		if err != nil {
			return nil, fmt.Errorf("layer %s: %w", l.ID, err)
		}
		if ok {
			l.Pieces = append(l.Pieces, piece)
		}
	}
	var run []*node
	flush := func() error {
		if len(run) == 0 {
			return nil
		}
		piece, ok, err := b.art(chain, run)
		run = nil
		if err != nil || !ok {
			return err
		}
		l.Pieces = append(l.Pieces, piece)
		return nil
	}
	for _, c := range n.children {
		switch {
		case definitions[c.name.Local]:
		case isLayer(c):
			if err := flush(); err != nil {
				return nil, err
			}
			child, err := b.layer(c, chain, vb)
			if err != nil {
				return nil, err
			}
			l.Pieces = append(l.Pieces, Piece{Layer: child})
		default:
			run = append(run, c)
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return l, nil
}

func (b *builder) art(chain, run []*node) (Piece, bool, error) {
	cat := outlined(chain)
	mode := asDrawn
	if b.tint != "" {
		if !cat {
			return Piece{}, false, nil
		}
		mode = asTint
	}
	img, box, ok, err := b.fragment(chain, run, mode, true)
	if err != nil || !ok {
		return Piece{}, ok, err
	}
	piece := Piece{Art: img, Box: box}
	if cat && mode == asDrawn {
		o, obox, ok, err := b.fragment(chain, run, asOutline, false)
		if err != nil {
			return Piece{}, false, err
		}
		if ok {
			piece.Outline, piece.OutlineBox = o, obox
		}
	}
	return piece, true, nil
}

func (b *builder) fragment(chain, run []*node, mode paint, mask bool) (*ui.SVG, Box, bool, error) {
	body := func(box Box, w, h int) string {
		var s strings.Builder
		s.WriteString(b.rootTag)
		fmt.Fprintf(&s, ` viewBox="%g %g %g %g" width="%d" height="%d">`, box.X, box.Y, box.W, box.H, w, h)
		s.WriteString("<defs>" + b.defs + "</defs>")
		for _, a := range chain {
			a.openTag(&s)
		}
		ink := inherited(chain)
		for _, n := range run {
			if definitions[n.name.Local] {
				continue
			}
			switch mode {
			case asDrawn:
				n.write(&s, true)
			default:
				b.writeSolid(&s, n, mode, ink)
			}
		}
		for i := len(chain) - 1; i >= 0; i-- {
			s.WriteString("</" + chain[i].name.Local + ">")
		}
		s.WriteString("</svg>")
		return s.String()
	}
	pw, ph := int(b.padded.W*b.scale), int(b.padded.H*b.scale)
	whole, err := ui.ParseSVG([]byte(body(b.padded, pw, ph)))
	if err != nil {
		return nil, Box{}, false, err
	}
	img := whole.Image(pw, ph, nil)
	alpha := image.NewAlpha(img.Rect)
	for i := 0; i < len(img.Pix); i += 4 {
		alpha.Pix[i/4] = img.Pix[i+3]
		if a := img.Pix[i+3]; mask && a > b.mask.Pix[i/4] {
			b.mask.Pix[i/4] = a
		}
	}
	r := alphaBounds(alpha)
	if r.Empty() {
		return nil, Box{}, false, nil
	}
	box := Box{
		X: b.padded.X + float64(r.Min.X-1)/b.scale,
		Y: b.padded.Y + float64(r.Min.Y-1)/b.scale,
		W: float64(r.Dx()+2) / b.scale,
		H: float64(r.Dy()+2) / b.scale,
	}
	cropped, err := ui.ParseSVG([]byte(body(box, int(math.Ceil(box.W)), int(math.Ceil(box.H)))))
	if err != nil {
		return nil, Box{}, false, err
	}
	return cropped, box, true, nil
}

func alphaBounds(a *image.Alpha) image.Rectangle {
	minX, minY, maxX, maxY := a.Rect.Max.X, a.Rect.Max.Y, -1, -1
	for y := a.Rect.Min.Y; y < a.Rect.Max.Y; y++ {
		row := a.Pix[(y-a.Rect.Min.Y)*a.Stride:]
		for x := 0; x < a.Rect.Dx(); x++ {
			if row[x] > 2 {
				minX, maxX = min(minX, x), max(maxX, x)
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	if maxX < 0 {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

// LayerBox is the box of the art in a layer and its children, or false when
// the pose has no such layer.
func (p *Pose) LayerBox(id string) (Box, bool) {
	l := p.byID[id]
	if l == nil {
		return Box{}, false
	}
	var b Box
	found := false
	var walk func(*Layer)
	walk = func(l *Layer) {
		for _, piece := range l.Pieces {
			if piece.Layer != nil {
				walk(piece.Layer)
				continue
			}
			if piece.Art == nil {
				continue
			}
			if !found {
				b, found = piece.Box, true
				continue
			}
			x0, y0 := min(b.X, piece.Box.X), min(b.Y, piece.Box.Y)
			x1, y1 := max(b.X+b.W, piece.Box.X+piece.Box.W), max(b.Y+b.H, piece.Box.Y+piece.Box.H)
			b = Box{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
		}
	}
	walk(l)
	return b, found
}
