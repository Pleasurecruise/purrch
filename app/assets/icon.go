package assets

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

const hidden = "#spino-sail,#eye-closed,#tongue-layer,#water-bowl{display:none}"

func cat(styleID, viewBox string) (*ui.SVG, error) {
	data, err := Styles.ReadFile("styles/" + styleID + "/idle.svg")
	if err != nil {
		return nil, err
	}
	src := strings.Replace(string(data), `viewBox="0 0 50 50"`, `viewBox="`+viewBox+`"`, 1)
	src = strings.Replace(src, "<style>", "<style>"+hidden, 1)
	return ui.ParseSVG([]byte(src))
}

// TrayIcon is the tray icon as PNG.
func TrayIcon(size int, template bool) ([]byte, error) {
	svg, err := cat("black", "9 9 26 26")
	if err != nil {
		return nil, err
	}
	img := svg.Image(size, size, nil)
	var out image.Image = img
	if template {
		t := image.NewNRGBA(img.Rect)
		for i := 0; i < len(img.Pix); i += 4 {
			t.Pix[i+3] = img.Pix[i+3]
		}
		out = t
	}
	return encode(out)
}

// AppIcon is the 1024 px app icon as PNG.
func AppIcon() ([]byte, error) {
	const size = 1024
	svg, err := cat("cheese", "7 7 30 30")
	if err != nil {
		return nil, err
	}
	tile := image.NewRGBA(image.Rect(0, 0, size, size))
	const margin, radius = 100.0, 180.0
	for y := range size {
		for x := range size {
			dx := math.Max(math.Max(margin+radius-float64(x), float64(x)-(size-margin-radius)), 0)
			dy := math.Max(math.Max(margin+radius-float64(y), float64(y)-(size-margin-radius)), 0)
			if d := math.Hypot(dx, dy); d <= radius {
				t := float64(y) / size
				tile.Set(x, y, color.RGBA{uint8(255 - 10*t), uint8(244 - 30*t), uint8(224 - 50*t), 255})
			}
		}
	}
	draw.Draw(tile, image.Rect(132, 150, 892, 910), svg.Image(760, 760, nil), image.Point{}, draw.Over)
	return encode(tile)
}

func encode(img image.Image) ([]byte, error) {
	if img == nil {
		return nil, errors.New("icon: nothing drawn")
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
