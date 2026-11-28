// Package style loads and checks cat styles, layered or sprite, and builds
// them into poses and clips for the view.
package style

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Slots are the colour slots a style may use.
var Slots = []string{"fur", "eyes", "eye-white"}

var (
	everyPose  = []string{"cat-content", "cat-outline"}
	idleLayers = []string{
		"head", "body", "ear-left", "ear-right", "tail", "legs", "leg-fl", "leg-fr",
		"eyes-gaze", "face-gaze", "body-gaze", "eye-left", "eye-right", "pupil-left", "pupil-right",
		"eye-closed", "whiskers", "breathe", "body-grow", "tail-rise", "tail-sway", "whiskers-flex",
		"ear-twitch-left", "ear-twitch-right", "eye-blink-left", "eye-blink-right", "tongue-layer",
		"tongue", "water-bowl",
	}
	pivoted = []string{"leg-fl", "leg-fr", "leg-rl", "leg-rr", "tail", "ear-left", "ear-right"}
)

var (
	colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	idPattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
)

func (e *ContractError) Error() string { return e.File + ": " + e.Problem }

func broken(file, format string, args ...any) error {
	return &ContractError{File: file, Problem: fmt.Sprintf(format, args...)}
}

// Load reads and checks the style in dir of fsys.
func Load(fsys fs.FS, dir string) (*Style, error) {
	raw, err := fs.ReadFile(fsys, path.Join(dir, "style.json"))
	if err != nil {
		return nil, broken("style.json", "missing")
	}
	var meta Meta
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&meta); err != nil {
		return nil, broken("style.json", "%v", err)
	}
	if err := meta.check(); err != nil {
		return nil, err
	}
	files, _ := fs.Sub(fsys, dir)
	s := &Style{Meta: meta, sources: map[PoseID][]byte{}, files: files}
	if meta.Sprite != nil {
		if err := s.loadSheets(fsys, dir); err != nil {
			return nil, err
		}
		return s, nil
	}
	var viewBox string
	for _, p := range PoseIDs {
		file := string(p) + ".svg"
		data, err := fs.ReadFile(fsys, path.Join(dir, file))
		if err != nil {
			return nil, broken(file, "missing pose")
		}
		vb, err := checkPose(p, file, data)
		if err != nil {
			return nil, err
		}
		if viewBox == "" {
			viewBox = vb
		} else if vb != viewBox {
			return nil, broken(file, "view box %q differs from idle.svg's %q", vb, viewBox)
		}
		s.sources[p] = data
	}
	return s, nil
}

func (m Meta) check() error {
	if !idPattern.MatchString(m.ID) {
		return broken("style.json", "invalid id %q", m.ID)
	}
	if strings.TrimSpace(m.Name) == "" {
		return broken("style.json", "missing name")
	}
	if m.Sprite != nil {
		if len(m.Colors) > 0 {
			return broken("style.json", "a sprite style has no colour slots")
		}
		return m.Sprite.check()
	}
	for slot, c := range m.Colors {
		if !slices.Contains(Slots, slot) {
			return broken("style.json", "unknown colour slot %q", slot)
		}
		if !colorPattern.MatchString(c) {
			return broken("style.json", "colour %s is %q, want #RRGGBB", slot, c)
		}
	}
	return nil
}

func checkPose(p PoseID, file string, data []byte) (viewBox string, err error) {
	root, err := parseSVG(data)
	if err != nil {
		return "", broken(file, "%v", err)
	}
	if err := checkFeatures(root); err != nil {
		return "", broken(file, "%v", err)
	}
	vb, ok := root.attr("viewBox")
	if !ok {
		return "", broken(file, "no viewBox")
	}
	if _, err := parseViewBox(vb); err != nil {
		return "", broken(file, "%v", err)
	}
	ids := map[string]*node{}
	collectIDs(root, ids)
	required := everyPose
	if p == PoseIdle {
		required = append(slices.Clone(everyPose), idleLayers...)
	}
	for _, id := range required {
		if ids[id] == nil {
			return "", broken(file, "missing layer %q", id)
		}
	}
	for _, id := range pivoted {
		if n := ids[id]; n != nil {
			if _, ok := n.attr("data-pivot"); !ok {
				return "", broken(file, "layer %q has no data-pivot", id)
			}
		}
	}
	parsed, err := ui.ParseSVG(data)
	if err != nil {
		return "", broken(file, "%v", err)
	}
	if missing := parsed.Unsupported(); len(missing) > 0 {
		return "", broken(file, "uses what MyGo can't draw: %s", strings.Join(missing, ", "))
	}
	return vb, nil
}

func collectIDs(n *node, ids map[string]*node) {
	if id := n.id(); id != "" {
		ids[id] = n
	}
	for _, c := range n.children {
		collectIDs(c, ids)
	}
}

func parseViewBox(s string) (ViewBox, error) {
	f := strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' })
	if len(f) != 4 {
		return ViewBox{}, fmt.Errorf("bad viewBox %q", s)
	}
	var v [4]float64
	for i, x := range f {
		n, err := strconv.ParseFloat(x, 64)
		if err != nil {
			return ViewBox{}, fmt.Errorf("bad viewBox %q", s)
		}
		v[i] = n
	}
	if v[2] <= 0 || v[3] <= 0 {
		return ViewBox{}, fmt.Errorf("bad viewBox %q", s)
	}
	return ViewBox{v[0], v[1], v[2], v[3]}, nil
}

// Colors returns the style's colours and the outline colour that follows
// the fur's brightness.
func (s *Style) Colors() map[string]string {
	out := maps.Clone(s.Meta.Colors)
	if out == nil {
		out = map[string]string{}
	}
	out["outline"] = OutlineFor(out["fur"])
	return out
}

// Outline colours: black on light cats, white on dark ones.
const (
	OutlineDark  = "#000000"
	OutlineLight = "#FFFFFF"
)

// OutlineFor picks the outline for a fur colour by its luma (0.299 R + 0.587 G + 0.114 B) against one half.
func OutlineFor(fur string) string {
	if Luma(fur) > 0.5 {
		return OutlineDark
	}
	return OutlineLight
}

// Luma is the brightness of #RRGGBB, 0 to 1, with Rec. 601 weights.
func Luma(hex string) float64 {
	if !colorPattern.MatchString(hex) {
		return 1
	}
	c := func(i int) float64 {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		return float64(v) / 255
	}
	return 0.299*c(0) + 0.587*c(1) + 0.114*c(2)
}

// Build splits every pose into layers with the given colours.
func (s *Style) Build(colors map[string]string) (*Set, error) {
	return s.build(colors, "")
}

// BuildTint builds every pose as a one-colour silhouette; a sprite style has none.
func (s *Style) BuildTint(hex string) (*Set, error) {
	if s.IsSprite() {
		return nil, nil
	}
	return s.build(nil, hex)
}

// IsSprite reports whether the style is drawn from a sprite sheet.
func (s *Style) IsSprite() bool { return s.sheets != nil }

func (s *Style) build(colors map[string]string, tint string) (*Set, error) {
	if s.IsSprite() {
		return s.buildSprite()
	}
	set := &Set{Style: s, Poses: map[PoseID]*Pose{}}
	for p, data := range s.sources {
		pose, err := buildPose(data, colors, tint, s.files)
		if err != nil {
			return nil, fmt.Errorf("%s.svg: %w", p, err)
		}
		set.Poses[p] = pose
	}
	return set, nil
}

// LoadAll loads the styles in each folder of fsys. Folders that break the
// contract are returned as errors, keyed by folder.
func LoadAll(fsys fs.FS, builtin bool) ([]*Style, map[string]error) {
	entries, err := fs.ReadDir(fsys, ".")
	failed := map[string]error{}
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			failed["."] = err
		}
		return nil, failed
	}
	var out []*Style
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		s, err := Load(fsys, e.Name())
		if err != nil {
			failed[e.Name()] = err
			continue
		}
		s.Builtin = builtin
		out = append(out, s)
	}
	return out, failed
}
