package style

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/webp"

	"github.com/Pleasurecruise/purrch/app/internal/act"
)

// PropBalloon is the balloon an act can carry; PropOwn marks a clip whose frames already
// draw the act's prop, so the view adds none.
const (
	PropBalloon = "balloon"
	PropOwn     = "own"
)

const (
	cellW, cellH = 192, 208
	sheetCols    = 8
	spriteFit    = 44.0
	spriteGround = 46.0
)

var rowsV1 = []sheetRow{
	{"idle", 6, 220 * time.Millisecond},
	{"running-right", 8, 110 * time.Millisecond},
	{"running-left", 8, 110 * time.Millisecond},
	{"waving", 4, 160 * time.Millisecond},
	{"jumping", 5, 140 * time.Millisecond},
	{"failed", 8, 140 * time.Millisecond},
	{"waiting", 6, 180 * time.Millisecond},
	{"running", 6, 120 * time.Millisecond},
	{"review", 6, 200 * time.Millisecond},
}

var rowsV2 = append([]sheetRow{{"idle", 7, 220 * time.Millisecond}}, append(slices.Clone(rowsV1[1:]),
	sheetRow{"look-right", 8, 160 * time.Millisecond},
	sheetRow{"look-left", 8, 160 * time.Millisecond})...)

var spriteBox = ViewBox{0, 0, 50, 50}

func rowOf(rows []sheetRow, name string) (int, sheetRow, bool) {
	for i, r := range rows {
		if r.name == name {
			return i, r, true
		}
	}
	return 0, sheetRow{}, false
}

func (m *SpriteMeta) check() error {
	if len(m.Sheets) == 0 {
		return broken("style.json", "sprite has no sheets")
	}
	for name, sh := range m.Sheets {
		if sh.File == "" || path.Base(sh.File) != sh.File {
			return broken("style.json", "sheet %s: %q must be a file in the style folder", name, sh.File)
		}
		if sh.Fit < 0 || sh.Fit > spriteBox.W {
			return broken("style.json", "sheet %s: fit %v out of range", name, sh.Fit)
		}
		if sh.Like != "" {
			if like, ok := m.Sheets[sh.Like]; !ok || like.Like != "" {
				return broken("style.json", "sheet %s: like %q must name a sheet that has no like", name, sh.Like)
			}
		}
		seen := map[string]bool{}
		for _, r := range sh.Rows {
			if r.Name == "" || seen[r.Name] || r.Frames < 1 || r.Frames > sheetCols || r.MS <= 0 {
				return broken("style.json", "sheet %s: bad row %q", name, r.Name)
			}
			seen[r.Name] = true
		}
		if sh.Height != 0 && (len(sh.Rows) == 0 || sh.Height < cellH || sh.Height > 3*cellH) {
			return broken("style.json", "sheet %s: height %d needs rows and %d to %d", name, sh.Height, cellH, 3*cellH)
		}
		if sh.Width != 0 && (len(sh.Rows) == 0 || sh.Width < cellW || sh.Width > 3*cellW) {
			return broken("style.json", "sheet %s: width %d needs rows and %d to %d", name, sh.Width, cellW, 3*cellW)
		}
		if sh.Like == "" && len(sh.Rows) > 0 && !seen["idle"] {
			return broken("style.json", "sheet %s: needs an idle row or a like", name)
		}
	}
	var missing []string
	for _, g := range act.Groups {
		for _, a := range g.Acts {
			if _, ok := m.Acts[string(g.Category)][string(a)]; !ok {
				missing = append(missing, string(g.Category)+"."+string(a))
			}
		}
	}
	if len(missing) > 0 {
		return broken("style.json", "acts missing: %s", strings.Join(missing, ", "))
	}
	for cat, acts := range m.Acts {
		for name := range acts {
			if act.CategoryOf(act.Act(name)) != act.Category(cat) {
				return broken("style.json", "unknown act %s.%s", cat, name)
			}
		}
	}
	return nil
}

func (m *SpriteMeta) clip(a act.Act) ClipMeta {
	return m.Acts[string(act.CategoryOf(a))][string(a)]
}

func (s *Style) checkClip(name string, c ClipMeta) error {
	sh, err := s.sheetOf(c)
	if err != nil {
		return broken("style.json", "%s: %v", name, err)
	}
	_, row, ok := rowOf(sh.rows, c.Row)
	if !ok {
		return broken("style.json", "%s: unknown row %q", name, c.Row)
	}
	frames := c.frames(row)
	for _, f := range frames {
		if f < 0 || f >= row.frames {
			return broken("style.json", "%s: row %s has no frame %d", name, c.Row, f)
		}
	}
	if n := len(c.Paw); n > 1 && n != len(frames) {
		return broken("style.json", "%s: paw needs one point or %d", name, len(frames))
	}
	for _, pt := range c.Paw {
		if pt[0] < 0 || pt[1] < 0 || pt[0] > float64(sh.w) || pt[1] > float64(sh.h) {
			return broken("style.json", "%s: paw %v is outside the cell", name, pt)
		}
	}
	if c.Prop != "" && c.Prop != PropBalloon && c.Prop != PropOwn {
		return broken("style.json", "%s: unknown prop %q", name, c.Prop)
	}
	return nil
}

func (c ClipMeta) key(s *Style) string {
	sh, _ := s.sheetOf(c)
	_, row, _ := rowOf(sh.rows, c.Row)
	return fmt.Sprintf("%p %s %v", sh, c.Row, c.frames(row))
}

func (c ClipMeta) frames(row sheetRow) []int {
	switch {
	case c.Frame != nil:
		return []int{*c.Frame}
	case len(c.Frames) > 0:
		return c.Frames
	}
	out := make([]int, row.frames)
	for i := range out {
		out[i] = i
	}
	return out
}

func (s *Style) sheetOf(c ClipMeta) (*sheet, error) {
	name := c.Sheet
	if name == "" && len(s.sheets) == 1 {
		for n := range s.sheets {
			name = n
		}
	}
	sh := s.sheets[name]
	if sh == nil {
		return nil, fmt.Errorf("no sheet %q", name)
	}
	return sh, nil
}

func (s *Style) loadSheets(fsys fs.FS, dir string) error {
	s.sheets = map[string]*sheet{}
	names := make([]string, 0, len(s.Sprite.Sheets))
	for n := range s.Sprite.Sheets {
		names = append(names, n)
	}
	sort.SliceStable(names, func(i, j int) bool {
		li, lj := s.Sprite.Sheets[names[i]].Like != "", s.Sprite.Sheets[names[j]].Like != ""
		return !li && lj || li == lj && names[i] < names[j]
	})
	for _, n := range names {
		meta := s.Sprite.Sheets[n]
		rows := rowsV1
		if len(meta.Rows) > 0 {
			rows = make([]sheetRow, 0, len(meta.Rows))
			for _, r := range meta.Rows {
				rows = append(rows, sheetRow{r.Name, r.Frames, time.Duration(r.MS) * time.Millisecond})
			}
		}
		w, h := cellW, cellH
		if meta.Width != 0 {
			w = meta.Width
		}
		if meta.Height != 0 {
			h = meta.Height
		}
		img, err := loadSheet(fsys, dir, meta.File, len(rows), w, h)
		if err != nil {
			return err
		}
		if len(meta.Rows) == 0 && img.Rect.Dy() >= cellH*len(rowsV2) {
			rows = rowsV2
		}
		sh := &sheet{img: img, rows: rows, w: w, h: h}
		if meta.Like != "" {
			base := s.sheets[meta.Like]
			sh.m = base.m
			sh.m.x0 -= float64(w-base.w) / 2 * sh.m.unit
			sh.m.y0 -= float64(h-base.h) * sh.m.unit
		} else {
			fit := meta.Fit
			if fit == 0 {
				fit = spriteFit
			}
			sh.m = sh.idleMap(fit)
		}
		s.sheets[n] = sh
	}
	used := map[string]act.Act{}
	for _, a := range act.All() {
		c := s.Sprite.clip(a)
		if err := s.checkClip(string(a), c); err != nil {
			return err
		}
		k := c.key(s)
		if other, ok := used[k]; ok {
			return broken("style.json", "%s plays the same frames as %s", a, other)
		}
		used[k] = a
	}
	for i, c := range s.Sprite.Fidgets {
		if err := s.checkClip(fmt.Sprintf("fidget %d", i), c); err != nil {
			return err
		}
	}
	return nil
}

func loadSheet(fsys fs.FS, dir, file string, rows, w, h int) (*image.RGBA, error) {
	f, err := fsys.Open(path.Join(dir, file))
	if err != nil {
		return nil, broken(file, "missing sprite sheet")
	}
	defer f.Close()
	var src image.Image
	switch strings.ToLower(path.Ext(file)) {
	case ".webp":
		src, err = webp.Decode(f)
	case ".png":
		src, err = png.Decode(f)
	default:
		return nil, broken(file, "sprite sheet must be .webp or .png")
	}
	if err != nil {
		return nil, broken(file, "%v", err)
	}
	b := src.Bounds()
	if b.Dx() != w*sheetCols || b.Dy() < h*rows {
		return nil, broken(file, "sheet is %dx%d, want %dx%d or taller", b.Dx(), b.Dy(), w*sheetCols, h*rows)
	}
	img := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(img, img.Rect, src, b.Min, draw.Src)
	return img, nil
}

func (sh *sheet) cell(row, col int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, sh.w, sh.h))
	draw.Draw(out, out.Rect, sh.img, image.Pt(col*sh.w, row*sh.h), draw.Src)
	return out
}

func (sh *sheet) idleMap(fit float64) spriteMap {
	idle, row, _ := rowOf(sh.rows, "idle")
	var r image.Rectangle
	for i := range row.frames {
		r = r.Union(alphaBoundsRGBA(sh.cell(idle, i)))
	}
	if r.Empty() {
		r = image.Rect(0, 0, sh.w, sh.h)
	}
	unit := fit / float64(max(r.Dx(), r.Dy()))
	return spriteMap{
		x0:   spriteBox.W/2 - (float64(r.Min.X)+float64(r.Dx())/2)*unit,
		y0:   spriteGround - float64(r.Max.Y)*unit,
		unit: unit,
	}
}

func (s *Style) buildSprite() (*Set, error) {
	set := &Set{Style: s, Poses: map[PoseID]*Pose{}, Acts: map[act.Act]*Clip{}}
	type key struct {
		sheet    *sheet
		row, col int
	}
	frames := map[key]*Pose{}
	build := func(c ClipMeta) (*Clip, error) {
		sh, err := s.sheetOf(c)
		if err != nil {
			return nil, err
		}
		i, row, _ := rowOf(sh.rows, c.Row)
		clip := &Clip{Step: row.step, Prop: c.Prop}
		for j, col := range c.frames(row) {
			k := key{sh, i, col}
			p := frames[k]
			if p == nil {
				if p, err = spritePose(sh.cell(i, col), sh.m); err != nil {
					return nil, fmt.Errorf("row %s frame %d: %w", c.Row, col, err)
				}
				frames[k] = p
			}
			if len(c.Paw) > 0 {
				pt := c.Paw[min(j, len(c.Paw)-1)]
				p.Paw = &Point{X: sh.m.x0 + pt[0]*sh.m.unit, Y: sh.m.y0 + pt[1]*sh.m.unit}
			}
			clip.Frames = append(clip.Frames, p)
		}
		return clip, nil
	}
	for _, a := range act.All() {
		clip, err := build(s.Sprite.clip(a))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a, err)
		}
		set.Acts[a] = clip
	}
	for _, c := range s.Sprite.Fidgets {
		clip, err := build(c)
		if err != nil {
			return nil, err
		}
		set.Fidgets = append(set.Fidgets, clip)
	}
	set.Poses[PoseIdle] = set.Acts[act.Idle].Frames[0]
	set.Poses[PoseStretchEnd] = set.Acts[act.Held].Frames[0]
	return set, nil
}

func spritePose(c *image.RGBA, m spriteMap) (*Pose, error) {
	r := alphaBoundsRGBA(c)
	if r.Empty() {
		return nil, fmt.Errorf("empty frame")
	}
	crop := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(crop, crop.Rect, c, r.Min, draw.Src)
	box := Box{
		X: m.x0 + float64(r.Min.X)*m.unit, Y: m.y0 + float64(r.Min.Y)*m.unit,
		W: float64(r.Dx()) * m.unit, H: float64(r.Dy()) * m.unit,
	}
	padded := paddedBox(spriteBox)
	b := &builder{padded: padded, scale: maskPixels / spriteBox.W}
	b.mask = image.NewAlpha(image.Rect(0, 0, int(padded.W*b.scale), int(padded.H*b.scale)))
	b.markRaster(crop, box)
	root := &Layer{ID: "sprite", Pieces: []Piece{{Art: ui.NewBitmap(crop), Box: box, raw: crop}}}
	return &Pose{
		ViewBox: spriteBox, Ground: spriteGround, Root: root, byID: map[string]*Layer{"sprite": root},
		mask: b.mask, padded: padded, scale: b.scale,
	}, nil
}
