//go:build linux

package desktop

import (
	"context"
	"os"
	"slices"
	"strconv"
	"sync"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// _NET_CLIENT_LIST_STACKING and window geometry through xgb (X11 only).
// Under Wayland other clients' windows can't be read.

var (
	connMu sync.Mutex
	conn   *xgb.Conn
	atoms  = map[string]xproto.Atom{}
)

func atom(c *xgb.Conn, name string) xproto.Atom {
	if a, ok := atoms[name]; ok {
		return a
	}
	r, err := xproto.InternAtom(c, true, uint16(len(name)), name).Reply()
	if err != nil || r == nil {
		return 0
	}
	atoms[name] = r.Atom
	return r.Atom
}

func property32(c *xgb.Conn, win xproto.Window, name string) []uint32 {
	r, err := xproto.GetProperty(c, false, win, atom(c, name), xproto.GetPropertyTypeAny, 0, 1024).Reply()
	if err != nil || r == nil || r.Format != 32 {
		return nil
	}
	out := make([]uint32, r.ValueLen)
	for i := range out {
		out[i] = xgb.Get32(r.Value[i*4:])
	}
	return out
}

func listWindows(context.Context) ([]Rect, error) {
	if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("DISPLAY") == "" {
		return nil, ErrUnsupported
	}
	connMu.Lock()
	defer connMu.Unlock()
	if conn == nil {
		c, err := xgb.NewConn()
		if err != nil {
			return nil, err
		}
		conn = c
	}
	c := conn
	root := xproto.Setup(c).DefaultScreen(c).Root
	stacking := property32(c, root, "_NET_CLIENT_LIST_STACKING")
	scale := 1.0
	if s, err := strconv.ParseFloat(os.Getenv("GDK_SCALE"), 64); err == nil && s > 0 {
		scale = s
	}
	self := uint32(os.Getpid())
	normal := uint32(atom(c, "_NET_WM_WINDOW_TYPE_NORMAL"))
	hidden := uint32(atom(c, "_NET_WM_STATE_HIDDEN"))
	var out []Rect
	for _, id := range slices.Backward(stacking) {
		win := xproto.Window(id)
		if pid := property32(c, win, "_NET_WM_PID"); len(pid) == 1 && pid[0] == self {
			continue
		}
		if types := property32(c, win, "_NET_WM_WINDOW_TYPE"); len(types) > 0 && !slices.Contains(types, normal) {
			continue
		}
		if slices.Contains(property32(c, win, "_NET_WM_STATE"), hidden) {
			continue
		}
		geom, err := xproto.GetGeometry(c, xproto.Drawable(win)).Reply()
		if err != nil {
			continue
		}
		pos, err := xproto.TranslateCoordinates(c, win, root, 0, 0).Reply()
		if err != nil {
			continue
		}
		x, y, w, h := float64(pos.DstX), float64(pos.DstY), float64(geom.Width), float64(geom.Height)
		if ext := property32(c, win, "_NET_FRAME_EXTENTS"); len(ext) == 4 {
			x -= float64(ext[0])
			y -= float64(ext[2])
			w += float64(ext[0] + ext[1])
			h += float64(ext[2] + ext[3])
		}
		if w < minWindowSide || h < minWindowSide {
			continue
		}
		out = append(out, Rect{X: x / scale, Y: y / scale, W: w / scale, H: h / scale})
	}
	return out, nil
}
