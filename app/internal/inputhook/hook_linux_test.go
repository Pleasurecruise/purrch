//go:build linux

package inputhook

import "testing"

func TestEvdevEdges(t *testing.T) {
	cases := []struct {
		typ, code uint16
		value     int32
		want      Edge
	}{
		{1, 30, 1, Edge{Kind: KeyDown}},
		{1, 30, 2, Edge{Kind: KeyDown, Repeat: true}},
		{1, 57, 0, Edge{Kind: KeyUp, Key: KeySpace}},
		{1, 0x110, 1, Edge{Kind: ButtonDown, Button: ButtonLeft}},
		{1, 0x111, 0, Edge{Kind: ButtonUp, Button: ButtonRight}},
		{2, 8, -1, Edge{Kind: Wheel}},
		{2, 0, 5, Edge{}},
	}
	for _, c := range cases {
		if got := evdevEdge(c.typ, c.code, c.value); got != c.want {
			t.Errorf("evdev %d/%d/%d = %+v, want %+v", c.typ, c.code, c.value, got, c.want)
		}
	}
}

func TestX11Edges(t *testing.T) {
	held := keyRepeats{}
	ev := func(typ, detail byte) []byte { b := make([]byte, 32); b[0], b[1] = typ, detail; return b }
	steps := []struct {
		ev   []byte
		want Edge
	}{
		{ev(2, 38), Edge{Kind: KeyDown}},
		{ev(2, 38), Edge{Kind: KeyDown, Repeat: true}},
		{ev(3, 38), Edge{Kind: KeyUp}},
		{ev(2, 9), Edge{Kind: KeyDown, Key: KeyEscape}},
		{ev(4, 1), Edge{Kind: ButtonDown, Button: ButtonLeft}},
		{ev(5, 3), Edge{Kind: ButtonUp, Button: ButtonRight}},
		{ev(4, 5), Edge{Kind: Wheel}},
		{ev(5, 5), Edge{}},
	}
	for i, s := range steps {
		if got := x11Edge(s.ev, held); got != s.want {
			t.Errorf("step %d = %+v, want %+v", i, got, s.want)
		}
	}
}
