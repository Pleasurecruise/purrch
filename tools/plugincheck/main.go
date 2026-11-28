// Plugincheck runs a plugin binary, or a plugin ZIP, against the protocol:
// the handshake errors, every message its capabilities allow, the limits on
// its output, and a clean stop.
//
//	go run ./tools/plugincheck path/to/plugin.zip
//	go run ./tools/plugincheck -manifest plugin.json path/to/binary
package main

import (
	"archive/zip"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

func main() {
	manifestPath := flag.String("manifest", "", "plugin.json, when the argument is a binary")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: plugincheck [-manifest plugin.json] plugin.zip|binary")
	}
	exe, m, cleanup, err := load(flag.Arg(0), *manifestPath)
	if err != nil {
		cleanup()
		log.Fatal(err)
	}
	failed := 0
	for _, c := range checks {
		if err := c.run(exe, m); err != nil {
			failed++
			log.Printf("FAIL %s: %v", c.name, err)
			continue
		}
		log.Printf("ok   %s", c.name)
	}
	cleanup()
	if failed > 0 {
		os.Exit(1)
	}
}

func load(arg, manifestPath string) (string, protocol.Manifest, func(), error) {
	nothing := func() {}
	if filepath.Ext(arg) != ".zip" {
		raw, err := os.ReadFile(manifestPath)
		if err != nil {
			return "", protocol.Manifest{}, nothing, fmt.Errorf("-manifest: %w", err)
		}
		m, err := protocol.ParseManifestFile(raw)
		return arg, m, nothing, err
	}
	zr, err := zip.OpenReader(arg)
	if err != nil {
		return "", protocol.Manifest{}, nothing, err
	}
	defer zr.Close()
	dir, err := os.MkdirTemp("", "plugincheck")
	if err != nil {
		return "", protocol.Manifest{}, nothing, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	var m protocol.Manifest
	for _, f := range zr.File {
		data, err := readEntry(f)
		if err != nil {
			return "", m, cleanup, err
		}
		if f.Name == protocol.ManifestFile {
			if m, err = protocol.ParseManifestFile(data); err != nil {
				return "", m, cleanup, err
			}
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f.Name)), data, f.Mode().Perm()|0o600); err != nil {
			return "", m, cleanup, err
		}
	}
	return filepath.Join(dir, protocol.EntryName(m.Entry, protocol.HostPlatform())), m, cleanup, nil
}

func readEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, 64<<20))
}

type session struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	frames chan frameResult
	seq    uint64
}

type frameResult struct {
	resp protocol.Response
	err  error
}

func open(exe string) (*session, error) {
	cmd := exec.CommandContext(context.Background(), exe)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &session{cmd: cmd, in: in, frames: make(chan frameResult, 16)}
	go func() {
		for {
			var r protocol.Response
			err := protocol.ReadFrame(out, &r)
			s.frames <- frameResult{r, err}
			if err != nil {
				return
			}
		}
	}()
	return s, nil
}

func (s *session) close() {
	_ = s.in.Close()
	done := make(chan struct{})
	go func() { _ = s.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = s.cmd.Process.Kill()
	}
}

func (s *session) call(msg protocol.HostMessage) (protocol.Response, error) {
	s.seq++
	if err := protocol.WriteFrame(s.in, protocol.Request{Sequence: s.seq, Message: msg}); err != nil {
		return protocol.Response{}, err
	}
	deadline := time.After(5 * time.Second)
	for {
		select {
		case f := <-s.frames:
			if f.err != nil {
				return f.resp, f.err
			}
			if f.resp.Sequence == protocol.PushSequence {
				continue
			}
			if f.resp.Sequence != s.seq {
				return f.resp, fmt.Errorf("answered sequence %d, want %d", f.resp.Sequence, s.seq)
			}
			if !f.resp.Failed {
				if err := f.resp.Output.Validate(); err != nil {
					return f.resp, err
				}
			}
			return f.resp, nil
		case <-deadline:
			return protocol.Response{}, errors.New("no answer within 5 s")
		}
	}
}

type check struct {
	name string
	run  func(exe string, m protocol.Manifest) error
}

func expectErr(r protocol.Response, err error, want string) error {
	if err != nil {
		return err
	}
	if !r.Failed || r.Err != want {
		return fmt.Errorf("answered %q, want %q", r.Err, want)
	}
	return nil
}

func withSession(exe string, fn func(*session) error) error {
	s, err := open(exe)
	if err != nil {
		return err
	}
	defer s.close()
	return fn(s)
}

var checks = []check{
	{"message before handshake", func(exe string, _ protocol.Manifest) error {
		return withSession(exe, func(s *session) error {
			r, err := s.call(protocol.Tick{})
			return expectErr(r, err, protocol.ErrHandshakeRequired)
		})
	}},
	{"wrong protocol version", func(exe string, m protocol.Manifest) error {
		return withSession(exe, func(s *session) error {
			r, err := s.call(protocol.Handshake{ProtocolVersion: 2, ID: m.ID})
			return expectErr(r, err, protocol.ErrIncompatibleHandshake)
		})
	}},
	{"wrong id", func(exe string, m protocol.Manifest) error {
		return withSession(exe, func(s *session) error {
			r, err := s.call(protocol.Handshake{ProtocolVersion: 1, ID: m.ID + ".other"})
			return expectErr(r, err, protocol.ErrIncompatibleHandshake)
		})
	}},
	{"session", runSession},
}

func runSession(exe string, m protocol.Manifest) error {
	return withSession(exe, func(s *session) error {
		steps := []protocol.HostMessage{
			protocol.Handshake{ProtocolVersion: 1, ID: m.ID},
			protocol.Start{Config: protocol.Configuration{}},
		}
		if m.Has(protocol.CapabilityLocalizedViews) {
			steps = append(steps, protocol.Locale{Locale: protocol.ChineseLocale}, protocol.Locale{Locale: protocol.DefaultLocale})
		}
		steps = append(steps, protocol.Tick{ElapsedMS: 0}, protocol.Tick{ElapsedMS: 1000})
		if m.Has(protocol.CapabilityInputActivity) {
			steps = append(steps, protocol.InputActivityMessage{ElapsedMS: 1000, Activity: protocol.InputActivity{KeyboardDown: 3, KeyboardUp: 3}})
		}
		if m.Has(protocol.CapabilityInputEvents) {
			steps = append(steps, protocol.InputEvents{Events: []protocol.InputEvent{{Control: protocol.ControlKeyboard, Pressed: true, CapturedMS: 5}}})
		}
		steps = append(steps, protocol.Pause{}, protocol.Resume{}, protocol.Reset{})
		for _, msg := range steps {
			r, err := s.call(msg)
			if err != nil {
				return fmt.Errorf("%s: %w", protocol.MessageType(msg), err)
			}
			if r.Failed {
				return fmt.Errorf("%s: %s", protocol.MessageType(msg), r.Err)
			}
		}
		r, err := s.call(protocol.Handshake{ProtocolVersion: 1, ID: m.ID})
		if err := expectErr(r, err, protocol.ErrIncompatibleHandshake); err != nil {
			return fmt.Errorf("second handshake: %w", err)
		}
		if _, err := s.call(protocol.Stop{}); err != nil {
			return fmt.Errorf("stop: %w", err)
		}
		done := make(chan error, 1)
		go func() { done <- s.cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				return fmt.Errorf("exit after stop: %w", err)
			}
			return nil
		case <-time.After(3 * time.Second):
			return errors.New("did not exit after stop")
		}
	})
}
