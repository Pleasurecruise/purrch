package update

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type release struct {
	v         string
	installed int
	fail      error
}

func (r *release) Version() string { return r.v }

func (r *release) Install(context.Context) error { r.installed++; return r.fail }

type source struct {
	r     Release
	err   error
	block chan struct{}
	calls int
	mu    sync.Mutex
}

func (s *source) Check(context.Context) (Release, error) {
	s.mu.Lock()
	s.calls++
	s.mu.Unlock()
	if s.block != nil {
		<-s.block
	}
	return s.r, s.err
}

type prompt struct {
	restart                bool
	ready                  []string
	upToDate, failed, rest int
}

func (p *prompt) Ready(v string) bool { p.ready = append(p.ready, v); return p.restart }
func (p *prompt) UpToDate()           { p.upToDate++ }
func (p *prompt) Failed(error)        { p.failed++ }

func checker(s Source, p *prompt) (*Checker, *string) {
	skipped := ""
	return New(Options{
		Source: s, Prompt: p, Every: time.Hour,
		Restart: func() { p.rest++ },
		Skipped: func() string { return skipped },
		Skip:    func(v string) { skipped = v },
	}), &skipped
}

func TestInstall(t *testing.T) {
	r := &release{v: "1.2.0"}
	p := &prompt{restart: true}
	c, _ := checker(&source{r: r}, p)
	c.Check(context.Background(), false)
	if r.installed != 1 || len(p.ready) != 1 || p.rest != 1 {
		t.Errorf("installed %d, asked %v, restarted %d", r.installed, p.ready, p.rest)
	}
}

func TestSkippedVersion(t *testing.T) {
	r := &release{v: "1.2.0"}
	p := &prompt{}
	c, skipped := checker(&source{r: r}, p)
	c.Check(context.Background(), false)
	if *skipped != "1.2.0" {
		t.Fatalf("declined version not remembered: %q", *skipped)
	}
	c.Check(context.Background(), false)
	if len(p.ready) != 1 {
		t.Errorf("asked again about a declined version: %v", p.ready)
	}
	c.Check(context.Background(), true)
	if len(p.ready) != 2 {
		t.Error("a check from the menu doesn't offer the declined version")
	}
}

func TestQuietAndLoud(t *testing.T) {
	p := &prompt{}
	c, _ := checker(&source{}, p)
	c.Check(context.Background(), false)
	c.Check(context.Background(), true)
	if p.upToDate != 1 {
		t.Errorf("up to date shown %d times, want only for the loud check", p.upToDate)
	}
	c, _ = checker(&source{err: errors.New("offline")}, p)
	c.Check(context.Background(), false)
	c.Check(context.Background(), true)
	if p.failed != 1 {
		t.Errorf("failure shown %d times, want only for the loud check", p.failed)
	}
	r := &release{v: "1.3.0", fail: errors.New("bad signature")}
	c, _ = checker(&source{r: r}, p)
	c.Check(context.Background(), true)
	if p.failed != 2 || len(p.ready) != 0 {
		t.Error("a failed install asks to restart")
	}
}

func TestSingleCheck(t *testing.T) {
	s := &source{block: make(chan struct{})}
	p := &prompt{}
	c, _ := checker(s, p)
	done := make(chan struct{})
	go func() { c.Check(context.Background(), false); close(done) }()
	for {
		s.mu.Lock()
		n := s.calls
		s.mu.Unlock()
		if n == 1 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	c.Check(context.Background(), true)
	close(s.block)
	<-done
	if s.calls != 1 || p.upToDate != 0 {
		t.Errorf("%d checks ran at once", s.calls)
	}
}
