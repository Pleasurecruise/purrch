package plugin

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

type echo struct{ pushes chan protocol.PluginOutput }

func (echo) ID() string { return "com.example.echo" }

func (echo) Handle(msg protocol.HostMessage) (protocol.PluginOutput, error) {
	if a, ok := msg.(protocol.Action); ok && a.ID == "fail" {
		return protocol.PluginOutput{}, errors.New("failed on purpose")
	}
	return protocol.PluginOutput{Model: protocol.PluginView{Nodes: []protocol.Node{
		protocol.TextNode{Text: protocol.MessageType(msg)},
	}}}, nil
}

func (e echo) Pushes() <-chan protocol.PluginOutput { return e.pushes }

type session struct {
	in   *io.PipeWriter
	out  *io.PipeReader
	done chan error
	seq  uint64
}

func start(p Plugin) *session {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	s := &session{in: inW, out: outR, done: make(chan error, 1)}
	go func() { s.done <- Serve(inR, outW, p) }()
	return s
}

func (s *session) call(t *testing.T, m protocol.HostMessage) protocol.Response {
	t.Helper()
	s.seq++
	go func() { _ = protocol.WriteFrame(s.in, protocol.Request{Sequence: s.seq, Message: m}) }()
	return s.read(t)
}

func (s *session) read(t *testing.T) protocol.Response {
	t.Helper()
	var r protocol.Response
	if err := protocol.ReadFrame(s.out, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func text(r protocol.Response) string {
	if len(r.Output.Model.Nodes) == 0 {
		return ""
	}
	return r.Output.Model.Nodes[0].(protocol.TextNode).Text
}

func TestHandshake(t *testing.T) {
	s := start(echo{})
	if r := s.call(t, protocol.Tick{}); r.Err != protocol.ErrHandshakeRequired {
		t.Errorf("before handshake: %+v", r)
	}
	if r := s.call(t, protocol.Handshake{ProtocolVersion: 1, ID: "com.example.other"}); r.Err != protocol.ErrIncompatibleHandshake {
		t.Errorf("wrong id: %+v", r)
	}
	if r := s.call(t, protocol.Handshake{ProtocolVersion: 1, ID: "com.example.echo"}); r.Failed {
		t.Errorf("handshake: %+v", r)
	}
	if r := s.call(t, protocol.Handshake{ProtocolVersion: 1, ID: "com.example.echo"}); r.Err != protocol.ErrIncompatibleHandshake {
		t.Errorf("second handshake: %+v", r)
	}
	if r := s.call(t, protocol.Tick{}); r.Sequence != s.seq || text(r) != "tick" {
		t.Errorf("tick: %+v", r)
	}
	if r := s.call(t, protocol.Action{ID: "fail"}); r.Err != "failed on purpose" {
		t.Errorf("handler error: %+v", r)
	}
}

func TestStop(t *testing.T) {
	s := start(echo{})
	s.call(t, protocol.Handshake{ProtocolVersion: 1, ID: "com.example.echo"})
	s.call(t, protocol.Stop{})
	select {
	case err := <-s.done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(time.Second):
		t.Error("stop did not end the loop")
	}
}

func TestPush(t *testing.T) {
	pushes := make(chan protocol.PluginOutput, 1)
	pushes <- protocol.PluginOutput{Model: protocol.PluginView{Nodes: []protocol.Node{protocol.TextNode{Text: "pushed"}}}}
	s := start(echo{pushes: pushes})
	if r := s.call(t, protocol.Tick{}); r.Err != protocol.ErrHandshakeRequired {
		t.Errorf("pushed before the handshake: %+v", r)
	}
	s.call(t, protocol.Handshake{ProtocolVersion: 1, ID: "com.example.echo"})
	if r := s.read(t); r.Sequence != 0 || text(r) != "pushed" {
		t.Errorf("push: %+v", r)
	}
}
