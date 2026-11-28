//go:build darwin

package inputhook

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	evLeftMouseDown          = 1
	evLeftMouseUp            = 2
	evRightMouseDown         = 3
	evRightMouseUp           = 4
	evKeyDown                = 10
	evKeyUp                  = 11
	evFlagsChanged           = 12
	evScrollWheel            = 22
	evOtherMouseDown         = 25
	evOtherMouseUp           = 26
	evTapDisabledByTimeout   = 0xFFFFFFFE
	evTapDisabledByUserInput = 0xFFFFFFFF

	fieldAutorepeat = 8
	fieldKeycode    = 9

	sessionEventTap = 1
	headInsertTap   = 0
	tapListenOnly   = 1
)

var (
	cgEventTapCreate              func(tap, place, options uint32, mask uint64, callback, user uintptr) uintptr
	cgEventTapEnable              func(tap uintptr, enable bool)
	cgEventGetIntegerValueField   func(event uintptr, field uint32) int64
	cgEventGetFlags               func(event uintptr) uint64
	cgPreflightListenEventAccess  func() bool
	cfMachPortCreateRunLoopSource func(alloc, port uintptr, order int) uintptr
	cfMachPortInvalidate          func(port uintptr)
	cfRunLoopGetCurrent           func() uintptr
	cfRunLoopAddSource            func(loop, source, mode uintptr)
	cfRunLoopRunInMode            func(mode uintptr, seconds float64, returnAfterSource bool) int32
	cfRunLoopStop                 func(loop uintptr)
	cfRelease                     func(ref uintptr)
	commonModes                   uintptr
	defaultMode                   uintptr

	loadOnce sync.Once
	loadErr  error
	callback uintptr

	active   sync.Mutex
	current  emitter
	currentT uintptr
	modFlags uint64
)

func load() error {
	loadOnce.Do(func() {
		cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			loadErr = err
			return
		}
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			loadErr = err
			return
		}
		purego.RegisterLibFunc(&cgEventTapCreate, cg, "CGEventTapCreate")
		purego.RegisterLibFunc(&cgEventTapEnable, cg, "CGEventTapEnable")
		purego.RegisterLibFunc(&cgEventGetIntegerValueField, cg, "CGEventGetIntegerValueField")
		purego.RegisterLibFunc(&cgEventGetFlags, cg, "CGEventGetFlags")
		purego.RegisterLibFunc(&cgPreflightListenEventAccess, cg, "CGPreflightListenEventAccess")
		purego.RegisterLibFunc(&cfMachPortCreateRunLoopSource, cf, "CFMachPortCreateRunLoopSource")
		purego.RegisterLibFunc(&cfMachPortInvalidate, cf, "CFMachPortInvalidate")
		purego.RegisterLibFunc(&cfRunLoopGetCurrent, cf, "CFRunLoopGetCurrent")
		purego.RegisterLibFunc(&cfRunLoopAddSource, cf, "CFRunLoopAddSource")
		purego.RegisterLibFunc(&cfRunLoopRunInMode, cf, "CFRunLoopRunInMode")
		purego.RegisterLibFunc(&cfRunLoopStop, cf, "CFRunLoopStop")
		purego.RegisterLibFunc(&cfRelease, cf, "CFRelease")
		sym, err := purego.Dlsym(cf, "kCFRunLoopCommonModes")
		if err != nil {
			loadErr = err
			return
		}
		commonModes = deref(sym)
		sym, err = purego.Dlsym(cf, "kCFRunLoopDefaultMode")
		if err != nil {
			loadErr = err
			return
		}
		defaultMode = deref(sym)
		callback = purego.NewCallback(onEvent)
	})
	return loadErr
}

func deref(addr uintptr) uintptr {
	return **(**uintptr)(unsafe.Pointer(&addr))
}

func onEvent(_, typ, event, _ uintptr) uintptr {
	typ &= 0xFFFFFFFF
	if typ == evTapDisabledByTimeout || typ == evTapDisabledByUserInput {
		if currentT != 0 {
			cgEventTapEnable(currentT, true)
		}
		return event
	}
	if current == nil {
		return event
	}
	current.emit(darwinEdge(typ, event))
	return event
}

func darwinEdge(typ, event uintptr) Edge {
	switch typ {
	case evKeyDown, evKeyUp:
		code := uint16(cgEventGetIntegerValueField(event, fieldKeycode))
		e := Edge{Kind: KeyDown, Key: macKey(code), Repeat: cgEventGetIntegerValueField(event, fieldAutorepeat) != 0}
		if typ == evKeyUp {
			e.Kind = KeyUp
		}
		return e
	case evFlagsChanged:
		code := uint16(cgEventGetIntegerValueField(event, fieldKeycode))
		mask, ok := macModifierMask(code)
		if !ok {
			return Edge{}
		}
		flags := cgEventGetFlags(event)
		down := flags&mask != 0
		was := modFlags&mask != 0
		modFlags = flags
		if down == was {
			return Edge{}
		}
		e := Edge{Kind: KeyUp, Key: macKey(code)}
		if down {
			e.Kind = KeyDown
		}
		return e
	case evLeftMouseDown:
		return Edge{Kind: ButtonDown, Button: ButtonLeft}
	case evLeftMouseUp:
		return Edge{Kind: ButtonUp, Button: ButtonLeft}
	case evRightMouseDown:
		return Edge{Kind: ButtonDown, Button: ButtonRight}
	case evRightMouseUp:
		return Edge{Kind: ButtonUp, Button: ButtonRight}
	case evOtherMouseDown:
		return Edge{Kind: ButtonDown}
	case evOtherMouseUp:
		return Edge{Kind: ButtonUp}
	case evScrollWheel:
		return Edge{Kind: Wheel}
	}
	return Edge{}
}

func listen(ctx context.Context) (<-chan Edge, error) {
	if err := load(); err != nil {
		return nil, fmt.Errorf("inputhook: load frameworks: %w", err)
	}
	if !active.TryLock() {
		return nil, errors.New("inputhook: already listening")
	}
	if !cgPreflightListenEventAccess() {
		active.Unlock()
		return nil, ErrPermission
	}
	out := make(emitter, bufferSize)
	started := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer active.Unlock()
		defer close(out)
		var mask uint64
		for _, t := range []uint{
			evLeftMouseDown, evLeftMouseUp, evRightMouseDown, evRightMouseUp, evKeyDown, evKeyUp,
			evFlagsChanged, evScrollWheel, evOtherMouseDown, evOtherMouseUp,
		} {
			mask |= 1 << t
		}
		current, modFlags = out, 0
		tap := cgEventTapCreate(sessionEventTap, headInsertTap, tapListenOnly, mask, callback, 0)
		if tap == 0 {
			current = nil
			started <- ErrPermission
			return
		}
		currentT = tap
		source := cfMachPortCreateRunLoopSource(0, tap, 0)
		loop := cfRunLoopGetCurrent()
		cfRunLoopAddSource(loop, source, commonModes)
		cgEventTapEnable(tap, true)
		started <- nil
		stopped := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				cfRunLoopStop(loop)
			case <-stopped:
			}
		}()
		for ctx.Err() == nil {
			cfRunLoopRunInMode(defaultMode, 1, false)
		}
		close(stopped)
		cgEventTapEnable(tap, false)
		current, currentT = nil, 0
		cfMachPortInvalidate(tap)
		cfRelease(source)
		cfRelease(tap)
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return out, nil
}
