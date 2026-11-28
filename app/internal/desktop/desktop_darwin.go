//go:build darwin

package desktop

import (
	"context"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// CGWindowListCopyWindowInfo through purego. Bounds, layer, owner PID and
// alpha need no Screen Recording permission; titles would, and are never
// read.

const (
	listOnScreenOnly           = 1 << 0
	listExcludeDesktopElements = 1 << 4
	numberSInt64Type           = 4
	numberDoubleType           = 13
)

var (
	cgWindowListCopyWindowInfo            func(option uint32, relativeTo uint32) uintptr
	cgRectFromDictionary                  func(dict uintptr, rect unsafe.Pointer) bool
	cfArrayGetCount                       func(array uintptr) int
	cfArrayGetValueAtIndex                func(array uintptr, i int) uintptr
	cfDictionaryGetValue                  func(dict, key uintptr) uintptr
	cfNumberGetValue                      func(number uintptr, kind int, out unsafe.Pointer) bool
	cfRelease                             func(ref uintptr)
	keyBounds, keyLayer, keyPID, keyAlpha uintptr

	loadOnce sync.Once
	loadErr  error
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
		purego.RegisterLibFunc(&cgWindowListCopyWindowInfo, cg, "CGWindowListCopyWindowInfo")
		purego.RegisterLibFunc(&cgRectFromDictionary, cg, "CGRectMakeWithDictionaryRepresentation")
		purego.RegisterLibFunc(&cfArrayGetCount, cf, "CFArrayGetCount")
		purego.RegisterLibFunc(&cfArrayGetValueAtIndex, cf, "CFArrayGetValueAtIndex")
		purego.RegisterLibFunc(&cfDictionaryGetValue, cf, "CFDictionaryGetValue")
		purego.RegisterLibFunc(&cfNumberGetValue, cf, "CFNumberGetValue")
		purego.RegisterLibFunc(&cfRelease, cf, "CFRelease")
		for name, dst := range map[string]*uintptr{
			"kCGWindowBounds": &keyBounds, "kCGWindowLayer": &keyLayer,
			"kCGWindowOwnerPID": &keyPID, "kCGWindowAlpha": &keyAlpha,
		} {
			sym, err := purego.Dlsym(cg, name)
			if err != nil {
				loadErr = err
				return
			}
			*dst = **(**uintptr)(unsafe.Pointer(&sym))
		}
	})
	return loadErr
}

func number(dict, key uintptr, kind int) (float64, bool) {
	v := cfDictionaryGetValue(dict, key)
	if v == 0 {
		return 0, false
	}
	if kind == numberDoubleType {
		var f float64
		ok := cfNumberGetValue(v, kind, unsafe.Pointer(&f))
		return f, ok
	}
	var i int64
	ok := cfNumberGetValue(v, kind, unsafe.Pointer(&i))
	return float64(i), ok
}

func listWindows(context.Context) ([]Rect, error) {
	if err := load(); err != nil {
		return nil, err
	}
	list := cgWindowListCopyWindowInfo(listOnScreenOnly|listExcludeDesktopElements, 0)
	if list == 0 {
		return nil, nil
	}
	defer cfRelease(list)
	self := float64(os.Getpid())
	var out []Rect
	for i := range cfArrayGetCount(list) {
		info := cfArrayGetValueAtIndex(list, i)
		if layer, ok := number(info, keyLayer, numberSInt64Type); !ok || layer != 0 {
			continue
		}
		if pid, _ := number(info, keyPID, numberSInt64Type); pid == self {
			continue
		}
		if alpha, ok := number(info, keyAlpha, numberDoubleType); ok && alpha == 0 {
			continue
		}
		bounds := cfDictionaryGetValue(info, keyBounds)
		var r [4]float64
		if bounds == 0 || !cgRectFromDictionary(bounds, unsafe.Pointer(&r)) {
			continue
		}
		if r[2] < minWindowSide || r[3] < minWindowSide {
			continue
		}
		out = append(out, Rect{X: r[0], Y: r[1], W: r[2], H: r[3]})
	}
	return out, nil
}
