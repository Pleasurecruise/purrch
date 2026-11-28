// Package inputhook reports global keyboard and mouse edges on macOS,
// Windows and Linux, in pure Go.
//
// It is Purrch's input privacy boundary: the OS callback maps each event to an
// anonymous Edge at once and drops the key code. Only the special keys below
// and the left and right buttons keep an identity; letters, symbols and text
// never leave the callback.
package inputhook

import (
	"context"
	"errors"
	"time"
)

// Kind is what happened.
type Kind uint8

// The kinds of edges.
const (
	KeyDown Kind = iota + 1
	KeyUp
	ButtonDown
	ButtonUp
	Wheel
)

// Key is the identity a key edge may carry. Every other key is KeyOther.
type Key uint8

// The keys that keep an identity: those of the plugin protocol, plus Escape,
// which cancels a covering motion.
const (
	KeyOther Key = iota
	KeySpace
	KeyReturn
	KeyDelete
	KeyTab
	KeyShiftLeft
	KeyShiftRight
	KeyControlLeft
	KeyEscape
)

// Button is the identity a button edge may carry.
type Button uint8

// The buttons that keep an identity.
const (
	ButtonOther Button = iota
	ButtonLeft
	ButtonRight
)

// Edge is one anonymous input edge.
type Edge struct {
	Kind   Kind
	Key    Key
	Button Button
	Repeat bool
	Time   time.Time
}

// Errors Listen returns.
var (
	ErrPermission  = errors.New("inputhook: permission denied")
	ErrUnsupported = errors.New("inputhook: unsupported platform")
)

const bufferSize = 256

// Listen reports edges until ctx is done, then closes the channel.
func Listen(ctx context.Context) (<-chan Edge, error) {
	return listen(ctx)
}

type emitter chan Edge

func (e emitter) emit(edge Edge) {
	if edge.Kind == 0 {
		return
	}
	if edge.Time.IsZero() {
		edge.Time = time.Now()
	}
	select {
	case e <- edge:
	default:
	}
}
