//go:build windows

package desktop

import (
	"context"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	gwlExStyle         = -20
	wsExToolWindow     = 0x00000080
	dwmwaExtendedFrame = 9
	dwmwaCloaked       = 14
)

var (
	user32                    = windows.NewLazySystemDLL("user32.dll")
	dwmapi                    = windows.NewLazySystemDLL("dwmapi.dll")
	procEnumWindows           = user32.NewProc("EnumWindows")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procIsIconic              = user32.NewProc("IsIconic")
	procGetWindowLongPtrW     = user32.NewProc("GetWindowLongPtrW")
	procGetWindow             = user32.NewProc("GetWindow")
	procGetDpiForWindow       = user32.NewProc("GetDpiForWindow")
	procGetWindowThreadPID    = user32.NewProc("GetWindowThreadProcessId")
	procDwmGetWindowAttribute = dwmapi.NewProc("DwmGetWindowAttribute")

	enumOnce sync.Once
	enumProc uintptr
	enumMu   sync.Mutex
	found    []Rect

	exStyleIndex = signExtended(gwlExStyle)
)

type rect struct{ Left, Top, Right, Bottom int32 }

func onWindow(hwnd, _ uintptr) uintptr {
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return 1
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		return 1
	}
	if owner, _, _ := procGetWindow.Call(hwnd, 4); owner != 0 {
		return 1
	}
	if ex, _, _ := procGetWindowLongPtrW.Call(hwnd, exStyleIndex); ex&wsExToolWindow != 0 {
		return 1
	}
	var pid uint32
	_, _, _ = procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == windows.GetCurrentProcessId() {
		return 1
	}
	var cloaked uint32
	if r, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), 4); r == 0 && cloaked != 0 {
		return 1
	}
	var b rect
	if r, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrame, uintptr(unsafe.Pointer(&b)), unsafe.Sizeof(b)); r != 0 {
		return 1
	}
	scale := 1.0
	if dpi, _, _ := procGetDpiForWindow.Call(hwnd); dpi != 0 {
		scale = float64(dpi) / 96
	}
	w, h := float64(b.Right-b.Left)/scale, float64(b.Bottom-b.Top)/scale
	if w >= minWindowSide && h >= minWindowSide {
		found = append(found, Rect{X: float64(b.Left) / scale, Y: float64(b.Top) / scale, W: w, H: h})
	}
	return 1
}

func listWindows(context.Context) ([]Rect, error) {
	enumOnce.Do(func() { enumProc = windows.NewCallback(onWindow) })
	enumMu.Lock()
	defer enumMu.Unlock()
	found = nil
	if r, _, err := procEnumWindows.Call(enumProc, 0); r == 0 {
		return nil, err
	}
	return found, nil
}

func signExtended(v int32) uintptr { return uintptr(v) }
