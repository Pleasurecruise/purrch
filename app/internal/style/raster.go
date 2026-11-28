package style

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
)

func (b *builder) raster(chain []*node, file string, vb ViewBox) (Piece, bool, error) {
	if b.files == nil {
		return Piece{}, false, fmt.Errorf("no folder to read %s from", file)
	}
	f, err := b.files.Open(file)
	if err != nil {
		return Piece{}, false, err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return Piece{}, false, fmt.Errorf("%s: %w", file, err)
	}
	full := image.NewRGBA(src.Bounds().Sub(src.Bounds().Min))
	draw.Draw(full, full.Rect, src, src.Bounds().Min, draw.Src)
	unit := float64(full.Rect.Dx()) / vb.W
	cat := outlined(chain)
	if b.tint != "" && !cat {
		return Piece{}, false, nil
	}
	pad := int(math.Ceil(unit))
	r := alphaBoundsRGBA(full)
	if r.Empty() {
		return Piece{}, false, nil
	}
	r = image.Rect(r.Min.X-pad, r.Min.Y-pad, r.Max.X+pad, r.Max.Y+pad)
	crop := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(crop, crop.Rect, full, r.Min, draw.Src)
	box := Box{X: vb.X + float64(r.Min.X)/unit, Y: vb.Y + float64(r.Min.Y)/unit, W: float64(r.Dx()) / unit, H: float64(r.Dy()) / unit}
	b.markRaster(crop, box)
	if b.tint != "" {
		art := solid(crop, rgb(b.tint))
		return Piece{Art: ui.NewBitmap(art), Box: box, raw: art}, true, nil
	}
	piece := Piece{Art: ui.NewBitmap(crop), Box: box, raw: crop}
	if cat {
		grown := dilate(crop, pad)
		piece.Outline, piece.OutlineBox = ui.NewBitmap(solid(grown, b.outline)), box
	}
	return piece, true, nil
}

func (b *builder) markRaster(img *image.RGBA, box Box) {
	mr := b.mask.Rect
	for my := mr.Min.Y; my < mr.Max.Y; my++ {
		y := b.padded.Y + (float64(my)+0.5)/b.scale
		if y < box.Y || y >= box.Y+box.H {
			continue
		}
		iy := int((y - box.Y) / box.H * float64(img.Rect.Dy()))
		for mx := mr.Min.X; mx < mr.Max.X; mx++ {
			x := b.padded.X + (float64(mx)+0.5)/b.scale
			if x < box.X || x >= box.X+box.W {
				continue
			}
			ix := int((x - box.X) / box.W * float64(img.Rect.Dx()))
			if a := img.RGBAAt(ix, iy).A; a > b.mask.AlphaAt(mx, my).A {
				b.mask.SetAlpha(mx, my, color.Alpha{A: a})
			}
		}
	}
}

func dilate(img *image.RGBA, radius int) *image.RGBA {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	alpha := make([]uint8, w*h)
	for i := range alpha {
		alpha[i] = img.Pix[i*4+3]
	}
	row := make([]uint8, w*h)
	for y := range h {
		for x := range w {
			m := uint8(0)
			for dx := max(0, x-radius); dx <= min(w-1, x+radius); dx++ {
				m = max(m, alpha[y*w+dx])
			}
			row[y*w+x] = m
		}
	}
	out := image.NewRGBA(img.Rect)
	for x := range w {
		for y := range h {
			m := uint8(0)
			for dy := max(0, y-radius); dy <= min(h-1, y+radius); dy++ {
				m = max(m, row[dy*w+x])
			}
			out.Pix[(y*w+x)*4+3] = m
		}
	}
	return out
}

func solid(img *image.RGBA, c color.RGBA) *image.RGBA {
	out := image.NewRGBA(img.Rect)
	for i := 0; i < len(img.Pix); i += 4 {
		a := uint32(img.Pix[i+3])
		out.Pix[i] = uint8(uint32(c.R) * a / 255)
		out.Pix[i+1] = uint8(uint32(c.G) * a / 255)
		out.Pix[i+2] = uint8(uint32(c.B) * a / 255)
		out.Pix[i+3] = uint8(a)
	}
	return out
}

func alphaBoundsRGBA(img *image.RGBA) image.Rectangle {
	a := image.NewAlpha(img.Rect)
	for i := range a.Pix {
		a.Pix[i] = img.Pix[i*4+3]
	}
	return alphaBounds(a)
}

func rgb(hex string) color.RGBA {
	if !colorPattern.MatchString(hex) {
		return color.RGBA{A: 255}
	}
	c := func(i int) uint8 {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		return uint8(v)
	}
	return color.RGBA{R: c(0), G: c(1), B: c(2), A: 255}
}
