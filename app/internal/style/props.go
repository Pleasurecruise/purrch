package style

import (
	"image"
	"image/png"
	"io/fs"
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
)

// LoadProps reads every prop set in fsys: a folder of PNGs, one per prop.
func LoadProps(fsys fs.FS) (map[string]map[string]Prop, error) {
	sets, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]Prop{}
	for _, set := range sets {
		if !set.IsDir() {
			continue
		}
		files, err := fs.Glob(fsys, path.Join(set.Name(), "*.png"))
		if err != nil {
			return nil, err
		}
		props := map[string]Prop{}
		for _, file := range files {
			f, err := fsys.Open(file)
			if err != nil {
				return nil, err
			}
			img, err := png.Decode(f)
			f.Close()
			if err != nil {
				return nil, broken(file, "%v", err)
			}
			b := img.Bounds()
			props[strings.TrimSuffix(path.Base(file), ".png")] = Prop{Art: ui.NewBitmap(img), W: b.Dx(), H: b.Dy(), LowLeft: leansLeft(img)}
		}
		out[set.Name()] = props
	}
	return out, nil
}

func leansLeft(img image.Image) bool {
	b := img.Bounds()
	var sum, n int
	for y := b.Max.Y - b.Dy()/4; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				sum += x - b.Min.X
				n++
			}
		}
	}
	return n > 0 && sum*2 < n*b.Dx()
}
