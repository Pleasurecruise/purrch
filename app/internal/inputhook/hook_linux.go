//go:build linux

package inputhook

import (
	"context"
	"os"
)

func listen(ctx context.Context) (<-chan Edge, error) {
	if os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("DISPLAY") != "" {
		if ch, err := listenX11(ctx); err == nil {
			return ch, nil
		}
	}
	return listenEvdev(ctx)
}

type keyRepeats map[uint16]bool

func (h keyRepeats) press(code uint16) (repeat bool) {
	repeat = h[code]
	h[code] = true
	return repeat
}

func (h keyRepeats) release(code uint16) { delete(h, code) }
