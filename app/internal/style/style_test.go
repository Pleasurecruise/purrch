package style

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Pleasurecruise/purrch/app/assets"
)

func builtins(t *testing.T) fs.FS {
	t.Helper()
	sub, err := fs.Sub(assets.Styles, "styles")
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

func TestBuiltinStyles(t *testing.T) {
	styles, failed := LoadAll(builtins(t), true)
	for dir, err := range failed {
		t.Errorf("%s: %v", dir, err)
	}
	if len(styles) != 4 {
		t.Fatalf("%d built-in styles", len(styles))
	}
	for _, s := range styles {
		if s.IsSprite() {
			continue
		}
		set, err := s.Build(s.Colors())
		if err != nil {
			t.Fatalf("%s: %v", s.ID, err)
		}
		idle := set.Poses[PoseIdle]
		for _, id := range []string{"pupil-left", "eyes-gaze", "face-gaze", "body-gaze", "tail", "eye-closed"} {
			if idle.Layer(id) == nil {
				t.Errorf("%s idle has no %s layer", s.ID, id)
			}
		}
		if l := idle.Layer("leg-fl"); l == nil || l.PivotY == idle.ViewBox.H/2 {
			t.Errorf("%s leg-fl has no pivot", s.ID)
		}
		if !idle.Hit(25, 25) || idle.Hit(1, 1) {
			t.Errorf("%s hit mask: head %v, corner %v", s.ID, idle.Hit(25, 25), idle.Hit(1, 1))
		}
		if b := set.Poses[PoseStretchEnd].Bounds(); b.Y+b.H <= idle.ViewBox.H {
			t.Errorf("%s stretched pose does not hang below the box: %+v", s.ID, b)
		}
	}
}

func copyStyle(t *testing.T) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	err := fs.WalkDir(builtins(t), "black", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(builtins(t), p)
		out["mine/"+strings.TrimPrefix(p, "black/")] = &fstest.MapFile{Data: data}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestUserStyleRejection(t *testing.T) {
	cases := []struct {
		name, file string
		breakIt    func(fstest.MapFS)
	}{
		{"missing pose", "jump-ing.svg", func(m fstest.MapFS) { delete(m, "mine/jump-ing.svg") }},
		{"missing id", "idle.svg", func(m fstest.MapFS) {
			m["mine/idle.svg"].Data = []byte(strings.Replace(string(m["mine/idle.svg"].Data), `id="pupil-left"`, `id="pupil-l"`, 1))
		}},
		{"filter", "idle.svg", func(m fstest.MapFS) {
			m["mine/idle.svg"].Data = []byte(strings.Replace(string(m["mine/idle.svg"].Data), `<g id="tail"`, `<g filter="url(#blur)" id="tail"`, 1))
		}},
		{"text", "press-left.svg", func(m fstest.MapFS) {
			m["mine/press-left.svg"].Data = []byte(strings.Replace(string(m["mine/press-left.svg"].Data), `<g id="tail"`, `<text>hi</text><g id="tail"`, 1))
		}},
		{"view box", "scroll-unroll.svg", func(m fstest.MapFS) {
			m["mine/scroll-unroll.svg"].Data = []byte(strings.Replace(string(m["mine/scroll-unroll.svg"].Data), `viewBox="0 0 50 50"`, `viewBox="0 0 100 100"`, 1))
		}},
		{"bad colour", "style.json", func(m fstest.MapFS) {
			m["mine/style.json"].Data = []byte(strings.Replace(string(m["mine/style.json"].Data), `"#1A1A1A"`, `"orange"`, 1))
		}},
		{"leg without pivot", "idle.svg", func(m fstest.MapFS) {
			m["mine/idle.svg"].Data = []byte(strings.Replace(string(m["mine/idle.svg"].Data), `<g id="leg-fl" data-pivot`, `<g id="leg-fl" data-x`, 1))
		}},
	}
	for _, c := range cases {
		m := copyStyle(t)
		c.breakIt(m)
		_, err := Load(m, "mine")
		var ce *ContractError
		if !errors.As(err, &ce) || ce.File != c.file {
			t.Errorf("%s: %v, want a problem in %s", c.name, err, c.file)
		}
	}
	if _, err := Load(copyStyle(t), "mine"); err != nil {
		t.Errorf("unbroken copy refused: %v", err)
	}
}

func TestColours(t *testing.T) {
	s, err := Load(copyStyle(t), "mine")
	if err != nil {
		t.Fatal(err)
	}
	colors := s.Colors()
	if colors["fur"] != "#1A1A1A" || colors["outline"] != OutlineLight {
		t.Errorf("colours %v", colors)
	}
	if OutlineFor("#FAF7F2") != OutlineDark {
		t.Error("light fur needs a dark outline")
	}
}

func TestOutlineTint(t *testing.T) {
	s, err := Load(copyStyle(t), "mine")
	if err != nil {
		t.Fatal(err)
	}
	set, err := s.Build(s.Colors())
	if err != nil {
		t.Fatal(err)
	}
	idle := set.Poses[PoseIdle]
	head := idle.Layer("head").Pieces[0]
	if head.Outline == nil || head.OutlineBox.W <= head.Box.W {
		t.Errorf("head outline %+v, art %+v", head.OutlineBox, head.Box)
	}
	if bowl := idle.Layer("water-bowl").Pieces; len(bowl) == 0 || bowl[0].Outline != nil {
		t.Error("the water bowl is drawn without an outline")
	}
	tint, err := s.BuildTint("#DC2828")
	if err != nil {
		t.Fatal(err)
	}
	if len(tint.Poses[PoseIdle].Layer("water-bowl").Pieces) != 0 {
		t.Error("the tint covers the cat only")
	}
	if len(tint.Poses[PoseIdle].Layer("head").Pieces) == 0 {
		t.Error("the tint covers the head")
	}
	seg := set.Poses[PoseStretchEnd].Layer("seg-3")
	if seg == nil || len(seg.Floats("stretch")) != 2 {
		t.Error("stretch-end has no chain segments")
	}
}

func TestExtras(t *testing.T) {
	ext, _ := fs.Sub(assets.Extensions, "extensions")
	extras, err := LoadExtras(ext)
	if err != nil || len(extras) == 0 {
		t.Fatalf("extras %v: %v", extras, err)
	}
	styles, _ := LoadAll(builtins(t), true)
	for _, s := range styles {
		s = s.With(extras)
		if s.IsSprite() {
			if s.HasExtension("spinosaurus") {
				t.Errorf("%s: sprite grafted spinosaurus", s.ID)
			}
			continue
		}
		if !s.HasExtension("spinosaurus") {
			t.Errorf("%s: no spinosaurus", s.ID)
			continue
		}
		set, err := s.Build(s.Colors())
		if err != nil {
			t.Fatal(err)
		}
		sail := set.Poses[PoseIdle].Layer("spino-sail")
		if sail == nil || len(sail.Pieces) == 0 || sail.Pieces[0].Outline == nil {
			t.Errorf("%s: the sail is not an outlined layer of idle", s.ID)
		}
	}
	bare := (&Style{sources: map[PoseID][]byte{PoseIdle: []byte(`<svg viewBox="0 0 50 50"/>`)}}).With(extras)
	if bare.HasExtension("spinosaurus") {
		t.Error("a pose without the anchor layer got the sail")
	}
}
