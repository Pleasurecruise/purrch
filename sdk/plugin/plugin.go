// Package plugin runs a Purrch plugin: it answers the handshake, hands every later message to the plugin,
// and sends pushed output for plugins with the push_output capability.
package plugin

import (
	"errors"
	"io"
	"os"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// Plugin is what a plugin implements.
type Plugin interface {
	ID() string
	Handle(msg protocol.HostMessage) (protocol.PluginOutput, error)
}

// Pusher is a Plugin that sends output on its own, with push_output. Output
// sent before the handshake waits until it is done.
type Pusher interface {
	Plugin
	Pushes() <-chan protocol.PluginOutput
}

// Run serves p on stdin and stdout until the host sends stop or goes away.
func Run(p Plugin) error { return Serve(os.Stdin, os.Stdout, p) }

// Serve is Run on any reader and writer.
func Serve(r io.Reader, w io.Writer, p Plugin) error {
	requests := make(chan protocol.Request)
	failed := make(chan error, 1)
	go func() {
		for {
			var req protocol.Request
			if err := protocol.ReadFrame(r, &req); err != nil {
				failed <- err
				return
			}
			requests <- req
		}
	}()
	var pushes <-chan protocol.PluginOutput
	ready := false
	for {
		select {
		case err := <-failed:
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		case out := <-pushes:
			if err := protocol.WriteFrame(w, protocol.Response{Output: out}); err != nil {
				return err
			}
		case req := <-requests:
			resp := protocol.Response{Sequence: req.Sequence}
			switch m := req.Message.(type) {
			case protocol.Handshake:
				if ready || m.ProtocolVersion != protocol.Version || m.ID != p.ID() {
					resp.Failed, resp.Err = true, protocol.ErrIncompatibleHandshake
					break
				}
				ready = true
				if pp, ok := p.(Pusher); ok {
					pushes = pp.Pushes()
				}
			default:
				if !ready {
					resp.Failed, resp.Err = true, protocol.ErrHandshakeRequired
					break
				}
				out, err := p.Handle(m)
				if err != nil {
					resp.Failed, resp.Err = true, err.Error()
				}
				resp.Output = out
			}
			if err := protocol.WriteFrame(w, resp); err != nil {
				return err
			}
			if _, stop := req.Message.(protocol.Stop); stop {
				return nil
			}
		}
	}
}
