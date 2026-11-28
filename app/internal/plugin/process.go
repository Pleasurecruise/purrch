package plugin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os/exec"
	"sync"
	"time"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// Timeouts for answers. A plugin that misses one is stopped.
const (
	HandshakeTimeout = 5 * time.Second
	CallTimeout      = 2 * time.Second
	StopTimeout      = time.Second
)

// ErrStopped means the plugin is no longer running.
var ErrStopped = errors.New("plugin stopped")

// Process is one running plugin. It speaks only what the manifest's
// capabilities allow and stops the plugin at the first protocol violation.
type Process struct {
	Manifest protocol.Manifest
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	push     func(protocol.PluginOutput)

	writeMu sync.Mutex
	mu      sync.Mutex
	seq     uint64
	waiting map[uint64]chan protocol.Response
	ready   bool
	err     error
	done    chan struct{}
}

// Start runs the executable and does the handshake. push receives outputs
// the plugin publishes on its own (push_output_v1).
func Start(ctx context.Context, exe string, m protocol.Manifest, push func(protocol.PluginOutput)) (*Process, error) {
	cmd := exec.CommandContext(ctx, exe)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = logWriter{id: m.ID}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start plugin %s: %w", m.ID, err)
	}
	p := &Process{
		Manifest: m, cmd: cmd, stdin: stdin, push: push,
		waiting: map[uint64]chan protocol.Response{}, done: make(chan struct{}),
	}
	go p.read(stdout)
	go func() {
		_ = cmd.Wait()
		p.fail(ErrStopped)
		close(p.done)
	}()
	if _, err := p.call(protocol.Handshake{ProtocolVersion: protocol.Version, ID: m.ID}, HandshakeTimeout); err != nil {
		p.Kill()
		return nil, fmt.Errorf("plugin %s handshake: %w", m.ID, err)
	}
	p.mu.Lock()
	p.ready = true
	p.mu.Unlock()
	return p, nil
}

type logWriter struct{ id string }

func (w logWriter) Write(b []byte) (int, error) {
	log.Printf("plugin %s: %s", w.id, b)
	return len(b), nil
}

// Call sends a message the plugin's capabilities allow and waits for the
// output.
func (p *Process) Call(msg protocol.HostMessage) (protocol.PluginOutput, error) {
	if !p.allowed(msg) {
		return protocol.PluginOutput{}, fmt.Errorf("plugin %s did not declare the capability for %s", p.Manifest.ID, protocol.MessageType(msg))
	}
	timeout := CallTimeout
	if _, stop := msg.(protocol.Stop); stop {
		timeout = StopTimeout
	}
	return p.call(msg, timeout)
}

func (p *Process) allowed(msg protocol.HostMessage) bool {
	switch msg.(type) {
	case protocol.InputActivityMessage:
		return p.Manifest.Has(protocol.CapabilityInputActivity)
	case protocol.InputEvents:
		return p.Manifest.Has(protocol.CapabilityInputEvents)
	case protocol.Locale:
		return p.Manifest.Has(protocol.CapabilityLocalizedViews)
	case protocol.Configure:
		return p.Manifest.Has(protocol.CapabilityConfiguration)
	}
	return true
}

func (p *Process) call(msg protocol.HostMessage, timeout time.Duration) (protocol.PluginOutput, error) {
	p.mu.Lock()
	if p.err != nil {
		err := p.err
		p.mu.Unlock()
		return protocol.PluginOutput{}, err
	}
	p.seq++
	seq := p.seq
	ch := make(chan protocol.Response, 1)
	p.waiting[seq] = ch
	p.mu.Unlock()
	p.writeMu.Lock()
	err := protocol.WriteFrame(p.stdin, protocol.Request{Sequence: seq, Message: msg})
	p.writeMu.Unlock()
	if err != nil {
		p.violate(fmt.Errorf("write: %w", err))
		return protocol.PluginOutput{}, err
	}
	select {
	case resp, ok := <-ch:
		if !ok {
			return protocol.PluginOutput{}, p.Err()
		}
		if resp.Failed {
			return protocol.PluginOutput{}, errors.New(resp.Err)
		}
		return resp.Output, nil
	case <-time.After(timeout):
		err := fmt.Errorf("no answer to %s within %v", protocol.MessageType(msg), timeout)
		p.violate(err)
		return protocol.PluginOutput{}, err
	}
}

func (p *Process) read(stdout io.Reader) {
	for {
		var resp protocol.Response
		if err := protocol.ReadFrame(stdout, &resp); err != nil {
			if !errors.Is(err, io.EOF) {
				p.violate(fmt.Errorf("bad frame: %w", err))
			}
			return
		}
		if !resp.Failed {
			if err := p.checkOutput(resp.Output); err != nil {
				p.violate(err)
				return
			}
		}
		if resp.Sequence == protocol.PushSequence {
			p.mu.Lock()
			ok := p.ready && p.Manifest.Has(protocol.CapabilityPushOutput) && !resp.Failed
			p.mu.Unlock()
			if !ok {
				p.violate(errors.New("output pushed without push_output_v1"))
				return
			}
			if p.push != nil {
				p.push(resp.Output)
			}
			continue
		}
		p.mu.Lock()
		ch, ok := p.waiting[resp.Sequence]
		delete(p.waiting, resp.Sequence)
		p.mu.Unlock()
		if !ok {
			p.violate(fmt.Errorf("answer to unknown sequence %d", resp.Sequence))
			return
		}
		ch <- resp
	}
}

func (p *Process) checkOutput(out protocol.PluginOutput) error {
	if err := out.Validate(); err != nil {
		return fmt.Errorf("invalid output: %w", err)
	}
	if out.UsesCapability(protocol.CapabilityModelUI) && !p.Manifest.Has(protocol.CapabilityModelUI) {
		return errors.New("model view without model_ui")
	}
	if out.UsesCapability(protocol.CapabilityIconText) && !p.Manifest.Has(protocol.CapabilityIconText) {
		return errors.New("icon_text without icon_text_v1")
	}
	return nil
}

func (p *Process) violate(err error) {
	log.Printf("plugin %s stopped: %v", p.Manifest.ID, err)
	p.fail(err)
	p.Kill()
}

func (p *Process) fail(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err == nil {
		p.err = err
	}
	for seq, ch := range p.waiting {
		close(ch)
		delete(p.waiting, seq)
	}
}

// Err is why the plugin stopped, or nil while it runs.
func (p *Process) Err() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err
}

// Stop asks the plugin to stop and kills it if it doesn't exit soon.
func (p *Process) Stop() {
	_, _ = p.call(protocol.Stop{}, StopTimeout)
	_ = p.stdin.Close()
	select {
	case <-p.done:
	case <-time.After(StopTimeout):
		p.Kill()
	}
}

// Kill ends the process at once.
func (p *Process) Kill() {
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}

// Done is closed once the process has exited.
func (p *Process) Done() <-chan struct{} { return p.done }
