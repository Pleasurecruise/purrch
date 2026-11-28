package shell

import (
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/Pleasurecruise/purrch/app/assets"
	"github.com/Pleasurecruise/purrch/app/internal/style"
	"github.com/Pleasurecruise/purrch/app/locales"
)

func (a *app) loadStyles() {
	builtin, _ := fs.Sub(assets.Styles, "styles")
	a.styles, _ = style.LoadAll(builtin, true)
	userDir := filepath.Join(a.store.Dir(), "styles")
	_ = os.MkdirAll(userDir, 0o755)
	mine, failed := style.LoadAll(os.DirFS(userDir), false)
	a.rejected = nil
	for dir, err := range failed {
		a.rejected = append(a.rejected, locales.StyleRejected(dir, err.Error()))
	}
	props, _ := fs.Sub(assets.Props, "props")
	sets, err := style.LoadProps(props)
	if err != nil {
		log.Printf("props: %v", err)
	}
	a.props = sets
	extensions, _ := fs.Sub(assets.Extensions, "extensions")
	extras, err := style.LoadExtras(extensions)
	if err != nil {
		log.Printf("extensions: %v", err)
	}
	for i, s := range a.styles {
		a.styles[i] = s.With(extras)
	}
	for _, s := range mine {
		s = s.With(extras)
		replaced := false
		for i, b := range a.styles {
			if b.ID == s.ID {
				a.styles[i], replaced = s, true
			}
		}
		if !replaced {
			a.styles = append(a.styles, s)
		}
	}
}

func (a *app) currentStyle() *style.Style {
	for _, s := range a.styles {
		if s.ID == a.set.Style {
			return s
		}
	}
	return a.styles[0]
}

func (a *app) applyStyle() {
	s := a.currentStyle()
	set, err := s.Build(s.Colors())
	if err != nil {
		a.rejected = append(a.rejected, locales.StyleRejected(s.Name, err.Error()))
		return
	}
	heat, _ := s.BuildTint("#DC2828")
	green, _ := s.BuildTint("#3CB45A")
	a.pet.SetStyle(set, heat, green)
	a.pet.SetProps(a.props[s.Props])
	a.pet.SetSize(float64(a.set.Size))
	if a.win != nil {
		a.win.Invalidate()
	}
}
