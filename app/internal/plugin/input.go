package plugin

import (
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

func (h *Host) flushInput(id string, r *running) {
	h.mu.Lock()
	now := h.counters
	changed := now != r.sent
	r.sent = now
	edges, overflow := r.edges, r.overflow
	r.edges, r.overflow = nil, 0
	h.mu.Unlock()
	elapsed := uint64(time.Since(h.start).Milliseconds())
	if changed && r.manifest.Has(protocol.CapabilityInputActivity) {
		_ = h.call(id, r, protocol.InputActivityMessage{ElapsedMS: elapsed, Activity: now})
	}
	if (len(edges) > 0 || overflow > 0) && r.manifest.Has(protocol.CapabilityInputEvents) {
		_ = h.call(id, r, protocol.InputEvents{Events: edges, Overflow: overflow})
	}
}

// Input counts an anonymous edge for every plugin.
func (h *Host) Input(f input.Frame) {
	control, counted := controlOf(f)
	if !counted {
		return
	}
	pressed := f.Kind == inputhook.KeyDown || f.Kind == inputhook.ButtonDown
	if f.Repeat {
		return
	}
	h.mu.Lock()
	countEdge(&h.counters, control, pressed)
	ev := protocol.InputEvent{Control: control, Pressed: pressed, CapturedMS: uint64(f.Time.Sub(h.start).Milliseconds())}
	for _, r := range h.plugins {
		if !r.manifest.Has(protocol.CapabilityInputEvents) {
			continue
		}
		if len(r.edges) >= MaxQueued {
			r.overflow++
			continue
		}
		r.edges = append(r.edges, ev)
		select {
		case r.wake <- struct{}{}:
		default:
		}
	}
	h.mu.Unlock()
}

func controlOf(f input.Frame) (protocol.InputControl, bool) {
	switch f.Kind {
	case inputhook.KeyDown, inputhook.KeyUp:
		switch f.Key {
		case inputhook.KeySpace:
			return protocol.ControlSpace, true
		case inputhook.KeyReturn:
			return protocol.ControlEnter, true
		case inputhook.KeyDelete:
			return protocol.ControlBackspace, true
		case inputhook.KeyTab:
			return protocol.ControlTab, true
		case inputhook.KeyShiftLeft:
			return protocol.ControlShiftLeft, true
		case inputhook.KeyShiftRight:
			return protocol.ControlShiftRight, true
		case inputhook.KeyControlLeft:
			return protocol.ControlCtrlLeft, true
		}
		return protocol.ControlKeyboard, true
	case inputhook.ButtonDown, inputhook.ButtonUp:
		switch f.Button {
		case inputhook.ButtonLeft:
			return protocol.ControlMouseLeft, true
		case inputhook.ButtonRight:
			return protocol.ControlMouseRight, true
		}
		return "", false
	}
	return "", false
}

func countEdge(a *protocol.InputActivity, c protocol.InputControl, pressed bool) {
	inc := func(down, up *uint64) {
		if pressed {
			*down++
		} else {
			*up++
		}
	}
	switch c {
	case protocol.ControlMouseLeft, protocol.ControlMouseRight:
		inc(&a.MouseDown, &a.MouseUp)
		return
	}
	inc(&a.KeyboardDown, &a.KeyboardUp)
	switch c {
	case protocol.ControlSpace:
		inc(&a.SpaceDown, &a.SpaceUp)
	case protocol.ControlEnter:
		inc(&a.EnterDown, &a.EnterUp)
	case protocol.ControlBackspace:
		inc(&a.BackspaceDown, &a.BackspaceUp)
	case protocol.ControlTab:
		inc(&a.TabDown, &a.TabUp)
	case protocol.ControlShiftLeft:
		inc(&a.ShiftLeftDown, &a.ShiftLeftUp)
	case protocol.ControlShiftRight:
		inc(&a.ShiftRightDown, &a.ShiftRightUp)
	case protocol.ControlCtrlLeft:
		inc(&a.CtrlLeftDown, &a.CtrlLeftUp)
	}
}
