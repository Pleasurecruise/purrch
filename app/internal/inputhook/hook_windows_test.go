//go:build windows

package inputhook

import "testing"

func TestWindowsEdges(t *testing.T) {
	held = [256]bool{}
	steps := []struct {
		got  Edge
		want Edge
	}{
		{windowsKeyEdge(wmKeyDown, 0x41), Edge{Kind: KeyDown}},
		{windowsKeyEdge(wmKeyDown, 0x41), Edge{Kind: KeyDown, Repeat: true}},
		{windowsKeyEdge(wmKeyUp, 0x41), Edge{Kind: KeyUp}},
		{windowsKeyEdge(wmSysKeyDown, 0xA2), Edge{Kind: KeyDown, Key: KeyControlLeft}},
		{windowsMouseEdge(wmLButtonDown), Edge{Kind: ButtonDown, Button: ButtonLeft}},
		{windowsMouseEdge(wmRButtonUp), Edge{Kind: ButtonUp, Button: ButtonRight}},
		{windowsMouseEdge(wmMouseWheel), Edge{Kind: Wheel}},
		{windowsMouseEdge(0x0200), Edge{}},
	}
	for i, s := range steps {
		if s.got != s.want {
			t.Errorf("step %d = %+v, want %+v", i, s.got, s.want)
		}
	}
}
