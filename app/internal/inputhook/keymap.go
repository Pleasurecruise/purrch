package inputhook

// The tables from each system's raw codes to Key. They have no build tags so
// that every system's mapping is tested on every system.

func macKey(code uint16) Key {
	switch code {
	case 49:
		return KeySpace
	case 36, 76:
		return KeyReturn
	case 51:
		return KeyDelete
	case 48:
		return KeyTab
	case 56:
		return KeyShiftLeft
	case 60:
		return KeyShiftRight
	case 59:
		return KeyControlLeft
	case 53:
		return KeyEscape
	}
	return KeyOther
}

func macModifierMask(code uint16) (mask uint64, ok bool) {
	switch code {
	case 56:
		return 0x02, true
	case 60:
		return 0x04, true
	case 59:
		return 0x01, true
	case 62:
		return 0x2000, true
	case 58:
		return 0x20, true
	case 61:
		return 0x40, true
	case 55:
		return 0x08, true
	case 54:
		return 0x10, true
	case 57:
		return 0x10000, true
	case 63:
		return 0x800000, true
	}
	return 0, false
}

func windowsKey(vk uint32) Key {
	switch vk {
	case 0x20:
		return KeySpace
	case 0x0D:
		return KeyReturn
	case 0x08:
		return KeyDelete
	case 0x09:
		return KeyTab
	case 0xA0:
		return KeyShiftLeft
	case 0xA1:
		return KeyShiftRight
	case 0xA2:
		return KeyControlLeft
	case 0x1B:
		return KeyEscape
	}
	return KeyOther
}

func evdevKey(code uint16) Key {
	switch code {
	case 57:
		return KeySpace
	case 28, 96:
		return KeyReturn
	case 14:
		return KeyDelete
	case 15:
		return KeyTab
	case 42:
		return KeyShiftLeft
	case 54:
		return KeyShiftRight
	case 29:
		return KeyControlLeft
	case 1:
		return KeyEscape
	}
	return KeyOther
}

func x11Key(keycode uint8) Key {
	if keycode < 8 {
		return KeyOther
	}
	return evdevKey(uint16(keycode) - 8)
}

func evdevButton(code uint16) (Button, bool) {
	switch {
	case code == 0x110:
		return ButtonLeft, true
	case code == 0x111:
		return ButtonRight, true
	case code >= 0x112 && code <= 0x117:
		return ButtonOther, true
	}
	return ButtonOther, false
}

func x11Button(detail uint8) (b Button, wheel bool) {
	switch detail {
	case 1:
		return ButtonLeft, false
	case 3:
		return ButtonRight, false
	case 4, 5, 6, 7:
		return ButtonOther, true
	}
	return ButtonOther, false
}
