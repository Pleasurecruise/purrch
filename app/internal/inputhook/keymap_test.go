package inputhook

import "testing"

// Every raw code of every system maps to a plain key edge, except the
// listed special keys.
func TestSpecialKeys(t *testing.T) {
	tables := []struct {
		name string
		key  func(uint32) Key
		max  uint32
		want map[uint32]Key
	}{
		{"macOS", func(c uint32) Key { return macKey(uint16(c)) }, 0xFFFF, map[uint32]Key{
			49: KeySpace, 36: KeyReturn, 76: KeyReturn, 51: KeyDelete, 48: KeyTab,
			56: KeyShiftLeft, 60: KeyShiftRight, 59: KeyControlLeft, 53: KeyEscape,
		}},
		{"Windows", windowsKey, 0xFFFF, map[uint32]Key{
			0x20: KeySpace, 0x0D: KeyReturn, 0x08: KeyDelete, 0x09: KeyTab,
			0xA0: KeyShiftLeft, 0xA1: KeyShiftRight, 0xA2: KeyControlLeft, 0x1B: KeyEscape,
		}},
		{"evdev", func(c uint32) Key { return evdevKey(uint16(c)) }, 0xFFFF, map[uint32]Key{
			57: KeySpace, 28: KeyReturn, 96: KeyReturn, 14: KeyDelete, 15: KeyTab,
			42: KeyShiftLeft, 54: KeyShiftRight, 29: KeyControlLeft, 1: KeyEscape,
		}},
		{"X11", func(c uint32) Key { return x11Key(uint8(c)) }, 0xFF, map[uint32]Key{
			65: KeySpace, 36: KeyReturn, 104: KeyReturn, 22: KeyDelete, 23: KeyTab,
			50: KeyShiftLeft, 62: KeyShiftRight, 37: KeyControlLeft, 9: KeyEscape,
		}},
	}
	for _, tab := range tables {
		for code := uint32(0); code <= tab.max; code++ {
			want := tab.want[code]
			if got := tab.key(code); got != want {
				t.Errorf("%s code %d = %v, want %v", tab.name, code, got, want)
			}
		}
	}
}

func TestButtons(t *testing.T) {
	cases := []struct {
		detail uint8
		button Button
		wheel  bool
	}{{1, ButtonLeft, false}, {2, ButtonOther, false}, {3, ButtonRight, false}, {4, ButtonOther, true}, {7, ButtonOther, true}, {8, ButtonOther, false}}
	for _, c := range cases {
		if b, w := x11Button(c.detail); b != c.button || w != c.wheel {
			t.Errorf("x11 button %d = %v %v", c.detail, b, w)
		}
	}
	for code, want := range map[uint16]Button{0x110: ButtonLeft, 0x111: ButtonRight, 0x112: ButtonOther} {
		if b, ok := evdevButton(code); !ok || b != want {
			t.Errorf("evdev button %#x = %v %v", code, b, ok)
		}
	}
	if _, ok := evdevButton(30); ok {
		t.Error("KEY_A is a button")
	}
}

func TestMacModifierMasks(t *testing.T) {
	for _, code := range []uint16{54, 55, 56, 57, 58, 59, 60, 61, 62, 63} {
		if _, ok := macModifierMask(code); !ok {
			t.Errorf("modifier %d has no mask", code)
		}
	}
	if _, ok := macModifierMask(0); ok {
		t.Error("A is a modifier")
	}
}

func TestEmitterNonBlocking(t *testing.T) {
	e := make(emitter, 1)
	e.emit(Edge{Kind: KeyDown})
	e.emit(Edge{Kind: KeyDown})
	e.emit(Edge{})
	if len(e) != 1 {
		t.Errorf("%d edges buffered", len(e))
	}
}
