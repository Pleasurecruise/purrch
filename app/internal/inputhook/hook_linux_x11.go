//go:build linux

package inputhook

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/record"
)

const (
	x11KeyPress      = 2
	x11KeyRelease    = 3
	x11ButtonPress   = 4
	x11ButtonRelease = 5
	x11GenericEvent  = 35

	recordFromServer = 0
	recordAllClients = 3
)

func listenX11(ctx context.Context) (<-chan Edge, error) {
	control, err := xgb.NewConn()
	if err != nil {
		return nil, fmt.Errorf("inputhook: x11: %w", err)
	}
	if err := record.Init(control); err != nil {
		control.Close()
		return nil, fmt.Errorf("inputhook: x11 record: %w", err)
	}
	id, err := record.NewContextId(control)
	if err != nil {
		control.Close()
		return nil, err
	}
	ranges := []record.Range{{DeviceEvents: record.Range8{First: x11KeyPress, Last: x11ButtonRelease}}}
	err = record.CreateContextChecked(control, id, 0, 1, 1, []record.ClientSpec{recordAllClients}, ranges).Check()
	if err != nil {
		control.Close()
		return nil, fmt.Errorf("inputhook: x11 record context: %w", err)
	}

	out := make(emitter, bufferSize)
	held := keyRepeats{}
	tap := &recordTap{onData: func(data []byte) {
		for len(data) >= 32 {
			out.emit(x11Edge(data[:32], held))
			data = data[32:]
		}
	}}
	raw, err := dialX11()
	if err != nil {
		control.Close()
		return nil, err
	}
	tap.Conn = raw
	data, err := xgb.NewConnNet(tap)
	if err != nil {
		control.Close()
		return nil, fmt.Errorf("inputhook: x11 data connection: %w", err)
	}
	if err := record.Init(data); err != nil {
		data.Close()
		control.Close()
		return nil, err
	}
	tap.capture()
	record.EnableContextUnchecked(data, id)

	go func() {
		<-ctx.Done()
		_ = record.DisableContextChecked(control, id).Check()
		_ = record.FreeContextChecked(control, id).Check()
		control.Close()
		data.Close()
		tap.wait()
		close(out)
	}()
	return out, nil
}

func x11Edge(ev []byte, held keyRepeats) Edge {
	typ, detail := ev[0]&0x7f, ev[1]
	switch typ {
	case x11KeyPress:
		return Edge{Kind: KeyDown, Key: x11Key(detail), Repeat: held.press(uint16(detail))}
	case x11KeyRelease:
		held.release(uint16(detail))
		return Edge{Kind: KeyUp, Key: x11Key(detail)}
	case x11ButtonPress, x11ButtonRelease:
		button, wheel := x11Button(detail)
		switch {
		case wheel && typ == x11ButtonPress:
			return Edge{Kind: Wheel}
		case wheel:
			return Edge{}
		case typ == x11ButtonPress:
			return Edge{Kind: ButtonDown, Button: button}
		}
		return Edge{Kind: ButtonUp, Button: button}
	}
	return Edge{}
}

func dialX11() (net.Conn, error) {
	display := os.Getenv("DISPLAY")
	host, rest, ok := strings.Cut(display, ":")
	if !ok {
		return nil, fmt.Errorf("inputhook: bad DISPLAY %q", display)
	}
	number, _, _ := strings.Cut(rest, ".")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var d net.Dialer
	if host == "" || host == "unix" {
		return d.DialContext(ctx, "unix", "/tmp/.X11-unix/X"+number) //nolint:gosec // the X server named by DISPLAY
	}
	var port int
	if _, err := fmt.Sscan(number, &port); err != nil {
		return nil, fmt.Errorf("inputhook: bad DISPLAY %q", display)
	}
	return d.DialContext(ctx, "tcp", net.JoinHostPort(host, fmt.Sprint(6000+port))) //nolint:gosec // the X server named by DISPLAY
}

type recordTap struct {
	net.Conn
	onData func([]byte)

	mu        sync.Mutex
	capturing bool
	pending   []byte
	ready     []byte
	done      sync.WaitGroup
	once      sync.Once
}

func (t *recordTap) capture() {
	t.mu.Lock()
	t.capturing = true
	t.mu.Unlock()
	t.once.Do(func() { t.done.Add(1) })
}

func (t *recordTap) wait() {
	t.mu.Lock()
	capturing := t.capturing
	t.mu.Unlock()
	if capturing {
		t.done.Wait()
	}
}

func (t *recordTap) Read(p []byte) (int, error) {
	for {
		t.mu.Lock()
		if len(t.ready) > 0 {
			n := copy(p, t.ready)
			t.ready = t.ready[n:]
			t.mu.Unlock()
			return n, nil
		}
		capturing := t.capturing
		t.mu.Unlock()
		buf := make([]byte, 4096)
		n, err := t.Conn.Read(buf)
		if err != nil {
			if capturing {
				t.done.Done()
			}
			return 0, err
		}
		if !capturing {
			return copy(p, buf[:n]), nil
		}
		t.frame(buf[:n])
	}
}

func (t *recordTap) frame(b []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.pending = append(t.pending, b...)
	for len(t.pending) >= 32 {
		size := 32
		kind := t.pending[0] & 0x7f
		if kind == 1 || kind == x11GenericEvent {
			size += int(binary.LittleEndian.Uint32(t.pending[4:8])) * 4
		}
		if len(t.pending) < size {
			return
		}
		frame := t.pending[:size]
		if kind == 1 {
			if frame[1] == recordFromServer {
				t.onData(frame[32:])
			}
		} else {
			t.ready = append(t.ready, frame...)
		}
		t.pending = t.pending[size:]
	}
}
