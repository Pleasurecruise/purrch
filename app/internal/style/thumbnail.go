package style

import (
	"fmt"
	"image"
	"image/draw"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/act"
)

var thumbHidden = map[string]bool{"spino-sail": true, "eye-closed": true, "tongue-layer": true, "water-bowl": true}

// Thumbnail is the style's idle cat for the style picker.
func (s *Style) Thumbnail() (ui.ImageSource, error) {
	if s.IsSprite() {
		return s.spriteThumbnail()
	}
	colors := s.Colors()
	root, err := parseSVG(s.sources[PoseIdle])
	if err != nil {
		return nil, err
	}
	prune(root)
	content := findID(root, "cat-content")
	if content == nil {
		return nil, fmt.Errorf("no cat-content layer")
	}
	chain := pathTo(root, content)
	var defs strings.Builder
	collectDefs(root, &defs)
	b := &builder{}
	var out strings.Builder
	out.WriteString(rootTag(root, colors))
	out.WriteString(` viewBox="3 8 44 40" width="132" height="120">`)
	out.WriteString("<defs>" + defs.String() + "</defs>")
	for _, mode := range []paint{asOutline, asDrawn} {
		for _, a := range chain {
			a.openTag(&out)
		}
		for _, n := range content.children {
			switch {
			case definitions[n.name.Local]:
			case mode == asDrawn:
				n.write(&out, false)
			default:
				b.writeSolid(&out, n, asOutline, inherited(chain))
			}
		}
		for i := len(chain) - 1; i >= 0; i-- {
			out.WriteString("</" + chain[i].name.Local + ">")
		}
	}
	out.WriteString("</svg>")
	return ui.ParseSVG([]byte(out.String()))
}

func prune(n *node) {
	kept := n.children[:0]
	for _, c := range n.children {
		if !thumbHidden[c.id()] {
			prune(c)
			kept = append(kept, c)
		}
	}
	n.children = kept
}

func (s *Style) spriteThumbnail() (ui.ImageSource, error) {
	idle := s.Sprite.clip(act.Idle)
	sh, err := s.sheetOf(idle)
	if err != nil {
		return nil, err
	}
	i, row, _ := rowOf(sh.rows, idle.Row)
	c := sh.cell(i, idle.frames(row)[0])
	r := alphaBoundsRGBA(c)
	if r.Empty() {
		return nil, fmt.Errorf("empty idle frame")
	}
	w, h := r.Dx(), r.Dy()
	if w*10 < h*11 {
		w = h * 11 / 10
	} else {
		h = w * 10 / 11
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	at := image.Pt((w-r.Dx())/2, (h-r.Dy())/2)
	draw.Draw(out, image.Rectangle{Min: at, Max: at.Add(r.Size())}, c, r.Min, draw.Src)
	return ui.NewBitmap(out), nil
}
