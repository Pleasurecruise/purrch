package style

import (
	"encoding/xml"
	"image"
	"image/color"
	"io/fs"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/act"
)

// Layer is a group of a pose the view can move on its own: an element
// <g id="…">. Its pieces are drawn in order: art between its child layers,
// and the child layers.
type Layer struct {
	ID             string
	PivotX, PivotY float64
	Data           map[string]string
	Pieces         []Piece
}

// Piece is either art or a child layer. Art inside the cat-outline layer
// has an outline too: the same art grown by one unit in the outline
// colour, drawn under the whole cat before any art.
type Piece struct {
	Art        ui.ImageSource
	Box        Box
	Outline    ui.ImageSource
	OutlineBox Box
	Layer      *Layer
	raw        *image.RGBA
}

// Box is a rectangle in pose units.
type Box struct{ X, Y, W, H float64 }

// Point is a point in pose units.
type Point struct{ X, Y float64 }

// PoseID names one of the ten pose files of a layered style.
type PoseID string

// Pose is one pose split into layers.
type Pose struct {
	ViewBox ViewBox
	Ground  float64
	Root    *Layer
	byID    map[string]*Layer
	mask    *image.Alpha
	padded  Box
	scale   float64
	head    *Box
	// Paw is where a held prop goes in a sprite frame, from its clip's "paw".
	Paw *Point
}

type builder struct {
	root    *node
	defs    string
	rootTag string
	tint    string
	outline color.RGBA
	files   fs.FS
	padded  Box
	scale   float64
	mask    *image.Alpha
	byID    map[string]*Layer
}

// Meta is style.json.
type Meta struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Colors map[string]string `json:"colors,omitempty"`
	Sprite *SpriteMeta       `json:"sprite,omitempty"`
	Props  string            `json:"props,omitempty"`
}

// Prop is a prop's art and size in pixels.
type Prop struct {
	Art     *ui.Bitmap
	W, H    int
	LowLeft bool
}

// SpriteMeta is the sprite part of style.json.
type SpriteMeta struct {
	Sheets  map[string]SheetMeta           `json:"sheets"`
	Acts    map[string]map[string]ClipMeta `json:"acts"`
	Fidgets []ClipMeta                     `json:"fidgets,omitempty"`
}

// SheetMeta is one sprite sheet of a style. A sheet with Rows has its own named rows
// instead of the standard layout, and may have bigger cells (Width, Height), centred
// and bottom-aligned on the standard ones; Like draws it at the scale of another sheet.
type SheetMeta struct {
	File   string    `json:"file"`
	Fit    float64   `json:"fit,omitempty"`
	Rows   []RowMeta `json:"rows,omitempty"`
	Width  int       `json:"width,omitempty"`
	Height int       `json:"height,omitempty"`
	Like   string    `json:"like,omitempty"`
}

// RowMeta is one named row of a sheet with its own rows.
type RowMeta struct {
	Name   string `json:"name"`
	Frames int    `json:"frames"`
	MS     int    `json:"ms"`
}

// ClipMeta maps an act to a row of a sheet: all of it, one frame, or a list. Paw is the
// paw that holds the act's prop, in cell pixels: one point, or one per frame.
type ClipMeta struct {
	Sheet  string       `json:"sheet,omitempty"`
	Row    string       `json:"row"`
	Frame  *int         `json:"frame,omitempty"`
	Frames []int        `json:"frames,omitempty"`
	Prop   string       `json:"prop,omitempty"`
	Paw    [][2]float64 `json:"paw,omitempty"`
}

// Clip is a built clip.
type Clip struct {
	Frames []*Pose
	Step   time.Duration
	Prop   string
}

type spriteMap struct{ x0, y0, unit float64 }

type sheet struct {
	img  *image.RGBA
	rows []sheetRow
	w, h int
	m    spriteMap
}

type sheetRow struct {
	name   string
	frames int
	step   time.Duration
}

// Style is a loaded, checked style.
type Style struct {
	Meta
	Builtin bool
	sources map[PoseID][]byte
	files   fs.FS
	extras  []string
	sheets  map[string]*sheet
}

// ContractError names the file and the problem of a style that breaks the
// contract.
type ContractError struct {
	File    string
	Problem string
}

// ViewBox is a pose's coordinate box.
type ViewBox struct{ X, Y, W, H float64 }

// Set is a built style, ready to draw.
type Set struct {
	Style   *Style
	Poses   map[PoseID]*Pose
	Acts    map[act.Act]*Clip
	Fidgets []*Clip
}

type node struct {
	name     xml.Name
	attrs    []xml.Attr
	children []*node
	text     string
}

type stringWriter struct{ b *strings.Builder }

type paint int

type ink struct {
	fill, stroke string
	width        float64
}

const (
	asDrawn paint = iota
	asOutline
	asTint
)
