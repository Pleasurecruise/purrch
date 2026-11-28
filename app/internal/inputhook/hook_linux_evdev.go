//go:build linux

package inputhook

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"sync"
	"time"

	evdev "github.com/holoplot/go-evdev"
)

const rescanEvery = 5 * time.Second

func listenEvdev(ctx context.Context) (<-chan Edge, error) {
	out := make(emitter, bufferSize)
	var wg sync.WaitGroup
	open := map[string]bool{}
	var mu sync.Mutex

	scan := func() (opened int, denied bool) {
		paths, err := evdev.ListDevicePaths()
		if err != nil {
			return 0, false
		}
		for _, p := range paths {
			mu.Lock()
			already := open[p.Path]
			mu.Unlock()
			if already {
				continue
			}
			dev, err := evdev.Open(p.Path)
			if err != nil {
				denied = denied || errors.Is(err, fs.ErrPermission)
				continue
			}
			if !isPointerOrKeyboard(dev) {
				_ = dev.Close()
				continue
			}
			mu.Lock()
			open[p.Path] = true
			mu.Unlock()
			opened++
			wg.Add(1)
			go func() {
				defer wg.Done()
				readDevice(ctx, dev, out)
				mu.Lock()
				delete(open, p.Path)
				mu.Unlock()
			}()
		}
		return opened, denied
	}

	opened, denied := scan()
	if opened == 0 {
		if denied {
			return nil, ErrPermission
		}
		return nil, ErrUnsupported
	}
	go func() {
		t := time.NewTicker(rescanEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				wg.Wait()
				close(out)
				return
			case <-t.C:
				scan()
			}
		}
	}()
	return out, nil
}

func isPointerOrKeyboard(dev *evdev.InputDevice) bool {
	keys := dev.CapableEvents(evdev.EV_KEY)
	return slices.Contains(keys, evdev.KEY_A) || slices.Contains(keys, evdev.BTN_LEFT)
}

func readDevice(ctx context.Context, dev *evdev.InputDevice, out emitter) {
	stop := context.AfterFunc(ctx, func() { _ = dev.Close() })
	defer stop()
	defer dev.Close()
	for {
		ev, err := dev.ReadOne()
		if err != nil {
			return
		}
		out.emit(evdevEdge(uint16(ev.Type), uint16(ev.Code), ev.Value))
	}
}

func evdevEdge(typ, code uint16, value int32) Edge {
	switch typ {
	case uint16(evdev.EV_KEY):
		if button, ok := evdevButton(code); ok {
			switch value {
			case 1:
				return Edge{Kind: ButtonDown, Button: button}
			case 0:
				return Edge{Kind: ButtonUp, Button: button}
			}
			return Edge{}
		}
		switch value {
		case 1:
			return Edge{Kind: KeyDown, Key: evdevKey(code)}
		case 2:
			return Edge{Kind: KeyDown, Key: evdevKey(code), Repeat: true}
		case 0:
			return Edge{Kind: KeyUp, Key: evdevKey(code)}
		}
	case uint16(evdev.EV_REL):
		if code == uint16(evdev.REL_WHEEL) || code == uint16(evdev.REL_HWHEEL) {
			return Edge{Kind: Wheel}
		}
	}
	return Edge{}
}
