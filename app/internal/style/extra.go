package style

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
)

// Extra is Purrch's own art for an extension, grafted into every style.
type Extra struct {
	Name   string
	Poses  []PoseID
	Anchor string
	Front  bool
	groups []*node
}

// LoadExtras reads every SVG in fsys. The root names the poses and the
// anchor layer its groups go into: data-pose (space-separated), data-anchor,
// and data-front to draw them over the anchor's art instead of under it.
func LoadExtras(fsys fs.FS) ([]Extra, error) {
	files, err := fs.Glob(fsys, "*.svg")
	if err != nil {
		return nil, err
	}
	var out []Extra
	for _, file := range files {
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, err
		}
		root, err := parseSVG(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		poses, _ := root.attr("data-pose")
		anchor, _ := root.attr("data-anchor")
		_, front := root.attr("data-front")
		e := Extra{Name: strings.TrimSuffix(path.Base(file), ".svg"), Anchor: anchor, Front: front}
		for _, p := range strings.Fields(poses) {
			if !slices.Contains(PoseIDs, PoseID(p)) {
				return nil, fmt.Errorf("%s: unknown pose %q", file, p)
			}
			e.Poses = append(e.Poses, PoseID(p))
		}
		if len(e.Poses) == 0 || anchor == "" {
			return nil, fmt.Errorf("%s: needs data-pose and data-anchor", file)
		}
		for _, c := range root.children {
			if isLayer(c) {
				e.groups = append(e.groups, c)
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// With is the style with every extra whose anchor layer it has.
func (s *Style) With(extras []Extra) *Style {
	out := &Style{Meta: s.Meta, Builtin: s.Builtin, sources: maps.Clone(s.sources), files: s.files, sheets: s.sheets}
	if s.IsSprite() {
		return out
	}
	for _, e := range extras {
		grafted := true
		for _, p := range e.Poses {
			data, ok := graft(out.sources[p], e)
			if !ok {
				grafted = false
				continue
			}
			out.sources[p] = data
		}
		if grafted {
			out.extras = append(out.extras, e.Name)
		}
	}
	return out
}

func graft(pose []byte, e Extra) ([]byte, bool) {
	root, err := parseSVG(pose)
	if err != nil {
		return pose, false
	}
	anchor := findID(root, e.Anchor)
	if anchor == nil {
		return pose, false
	}
	if e.Front {
		anchor.children = append(anchor.children, e.groups...)
	} else {
		anchor.children = append(slices.Clone(e.groups), anchor.children...)
	}
	var b strings.Builder
	root.write(&b, false)
	return []byte(b.String()), true
}

// HasExtension reports whether the style has the art of an extension.
func (s *Style) HasExtension(name string) bool { return slices.Contains(s.extras, name) }
