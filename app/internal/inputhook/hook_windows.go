//go:build windows

package inputhook

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	whKeyboardLL = 13
	whMouseLL    = 14
	wmQuit       = 0x0012

	wmKeyDown    = 0x0100
	wmKeyUp      = 0x0101
	wmSysKeyDown = 0x0104
	wmSysKeyUp   = 0x0105

	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonDown = 0x0204
	wmRButtonUp   = 0x0205
	wmMButtonDown = 0x0207
	wmMButtonUp   = 0x0208
	wmMouseWheel  = 0x020A
	wmXButtonDown = 0x020B
	wmXButtonUp   = 0x020C
	wmMouseHWheel = 0x020E
)

type kbdllHookStruct struct {
	VKCode    uint32
	ScanCode  uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      [2]int32
}

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	kernel32                = windows.NewLazySystemDLL("kernel32.dll")
	procSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procPostThreadMessageW  = user32.NewProc("PostThreadMessageW")
	procPeekMessageW        = user32.NewProc("PeekMessageW")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procGetCurrentThreadID  = kernel32.NewProc("GetCurrentThreadId")

	callbacksOnce sync.Once
	keyboardProc  uintptr
	mouseProc     uintptr

	active  sync.Mutex
	current emitter
	held    [256]bool
)

func makeCallbacks() {
	keyboardProc = windows.NewCallback(onKeyboard)
	mouseProc = windows.NewCallback(onMouse)
}

func onKeyboard(code int, wparam, lparam uintptr) uintptr {
	if code >= 0 && current != nil {
		k := *(**kbdllHookStruct)(unsafe.Pointer(&lparam))
		current.emit(windowsKeyEdge(uint32(wparam), k.VKCode))
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wparam, lparam)
	return r
}

func windowsKeyEdge(message, vk uint32) Edge {
	vk &= 0xFF
	switch message {
	case wmKeyDown, wmSysKeyDown:
		repeat := held[vk]
		held[vk] = true
		return Edge{Kind: KeyDown, Key: windowsKey(vk), Repeat: repeat}
	case wmKeyUp, wmSysKeyUp:
		held[vk] = false
		return Edge{Kind: KeyUp, Key: windowsKey(vk)}
	}
	return Edge{}
}

func onMouse(code int, wparam, lparam uintptr) uintptr {
	if code >= 0 && current != nil {
		current.emit(windowsMouseEdge(uint32(wparam)))
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wparam, lparam)
	return r
}

func windowsMouseEdge(message uint32) Edge {
	switch message {
	case wmLButtonDown:
		return Edge{Kind: ButtonDown, Button: ButtonLeft}
	case wmLButtonUp:
		return Edge{Kind: ButtonUp, Button: ButtonLeft}
	case wmRButtonDown:
		return Edge{Kind: ButtonDown, Button: ButtonRight}
	case wmRButtonUp:
		return Edge{Kind: ButtonUp, Button: ButtonRight}
	case wmMButtonDown, wmXButtonDown:
		return Edge{Kind: ButtonDown}
	case wmMButtonUp, wmXButtonUp:
		return Edge{Kind: ButtonUp}
	case wmMouseWheel, wmMouseHWheel:
		return Edge{Kind: Wheel}
	}
	return Edge{}
}

func listen(ctx context.Context) (<-chan Edge, error) {
	callbacksOnce.Do(makeCallbacks)
	if !active.TryLock() {
		return nil, errors.New("inputhook: already listening")
	}
	out := make(emitter, bufferSize)
	started := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer active.Unlock()
		defer close(out)
		module, _, _ := procGetModuleHandleW.Call(0)
		current, held = out, [256]bool{}
		kb, _, err := procSetWindowsHookExW.Call(whKeyboardLL, keyboardProc, module, 0)
		if kb == 0 {
			current = nil
			started <- fmt.Errorf("inputhook: keyboard hook: %w", err)
			return
		}
		ms, _, err := procSetWindowsHookExW.Call(whMouseLL, mouseProc, module, 0)
		if ms == 0 {
			_, _, _ = procUnhookWindowsHookEx.Call(kb)
			current = nil
			started <- fmt.Errorf("inputhook: mouse hook: %w", err)
			return
		}
		tid, _, _ := procGetCurrentThreadID.Call()
		var m msg
		_, _, _ = procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 0)
		started <- nil
		stopped := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				_, _, _ = procPostThreadMessageW.Call(tid, wmQuit, 0, 0)
			case <-stopped:
			}
		}()
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
		}
		close(stopped)
		_, _, _ = procUnhookWindowsHookEx.Call(ms)
		_, _, _ = procUnhookWindowsHookEx.Call(kb)
		current = nil
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return out, nil
}
