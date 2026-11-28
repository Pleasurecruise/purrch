package plugin

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"sync"
	"time"

	"aead.dev/minisign"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// Host intervals.
const (
	TickEvery     = time.Second
	ActivityEvery = 50 * time.Millisecond
	MaxQueued     = 256
)

// Host runs installed plugins.
type Host struct {
	dir        string
	key        minisign.PublicKey
	appVersion string
	cb         Callbacks
	start      time.Time

	mu      sync.Mutex
	plugins map[string]*running
	saved   map[string]Saved
	locale  string

	counters protocol.InputActivity
}

type running struct {
	dir      string
	manifest protocol.Manifest
	proc     *Process
	cancel   context.CancelFunc
	edges    []protocol.InputEvent
	overflow uint64
	sent     protocol.InputActivity
	wake     chan struct{}
	err      error
}

// NewHost uses dir for installed plugins. key verifies the catalog.
func NewHost(dir string, key minisign.PublicKey, appVersion string, saved map[string]Saved, cb Callbacks) *Host {
	if saved == nil {
		saved = map[string]Saved{}
	}
	return &Host{
		dir: dir, key: key, appVersion: appVersion, cb: cb, start: time.Now(),
		plugins: map[string]*running{}, saved: saved, locale: protocol.DefaultLocale,
	}
}

// StartEnabled starts every enabled plugin.
func (h *Host) StartEnabled(ctx context.Context) {
	for _, in := range h.List() {
		if in.Err == nil && in.Enabled {
			if err := h.run(ctx, in.Manifest, in.Dir); err != nil {
				log.Print(err)
			}
		}
	}
}

// SetEnabled turns a plugin on or off and remembers it.
func (h *Host) SetEnabled(ctx context.Context, id string, on bool) error {
	h.mu.Lock()
	s := h.saved[id]
	s.Enabled = on
	h.saved[id] = s
	h.mu.Unlock()
	h.save(id)
	if !on {
		h.stop(id)
		return nil
	}
	for _, in := range h.List() {
		if in.Manifest.ID == id {
			return h.run(ctx, in.Manifest, in.Dir)
		}
	}
	return fmt.Errorf("plugin %s is not installed", id)
}

func (h *Host) save(id string) {
	h.mu.Lock()
	s := h.saved[id]
	h.mu.Unlock()
	if h.cb.Save != nil {
		h.cb.Save(id, s)
	}
}

func (h *Host) run(ctx context.Context, m protocol.Manifest, dir string) error {
	h.stop(m.ID)
	if r, err := protocol.ParseRange(m.AppVersions); err != nil {
		return err
	} else if v, err := protocol.ParseVersion(h.appVersion); err == nil && !r.Contains(v) {
		return fmt.Errorf("plugin %s needs app %s", m.ID, m.AppVersions)
	}
	pctx, cancel := context.WithCancel(ctx)
	r := &running{dir: dir, manifest: m, cancel: cancel, wake: make(chan struct{}, 1)}
	exe := filepath.Join(dir, protocol.EntryName(m.Entry, protocol.HostPlatform()))
	proc, err := Start(pctx, exe, m, func(out protocol.PluginOutput) { h.output(m.ID, out, nil) })
	if err != nil {
		cancel()
		h.setErr(m.ID, r, err)
		return err
	}
	r.proc = proc
	h.mu.Lock()
	h.plugins[m.ID] = r
	saved := h.saved[m.ID]
	locale := h.locale
	r.sent = h.counters
	h.mu.Unlock()
	if err := h.call(m.ID, r, protocol.Start{Config: saved.Config, State: saved.State}); err != nil {
		return err
	}
	if m.Has(protocol.CapabilityLocalizedViews) {
		_ = h.call(m.ID, r, protocol.Locale{Locale: m.ViewLocale(locale)})
	}
	go h.loop(pctx, m.ID, r)
	return nil
}

func (h *Host) setErr(id string, r *running, err error) {
	h.mu.Lock()
	r.err = err
	h.plugins[id] = r
	h.mu.Unlock()
	if h.cb.Output != nil {
		h.cb.Output(id, protocol.PluginOutput{}, err)
	}
}

func (h *Host) call(id string, r *running, msg protocol.HostMessage) error {
	if r.proc == nil {
		return ErrStopped
	}
	out, err := r.proc.Call(msg)
	if err != nil {
		if r.proc.Err() != nil {
			h.setErr(id, r, r.proc.Err())
		}
		return err
	}
	h.output(id, out, nil)
	return nil
}

func (h *Host) output(id string, out protocol.PluginOutput, err error) {
	h.mu.Lock()
	r := h.plugins[id]
	if r != nil && r.manifest.Has(protocol.CapabilityPersistentState) {
		s := h.saved[id]
		s.State = out.State
		if r.manifest.Has(protocol.CapabilityConfiguration) && out.Config != nil {
			s.Config = out.Config
		}
		h.saved[id] = s
	}
	h.mu.Unlock()
	if r != nil && r.manifest.Has(protocol.CapabilityPersistentState) {
		h.save(id)
	}
	if h.cb.Output != nil {
		h.cb.Output(id, out, err)
	}
}

func (h *Host) loop(ctx context.Context, id string, r *running) {
	tick := time.NewTicker(TickEvery)
	defer tick.Stop()
	activity := time.NewTicker(ActivityEvery)
	defer activity.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.proc.Done():
			h.setErr(id, r, r.proc.Err())
			return
		case <-tick.C:
			_ = h.call(id, r, protocol.Tick{ElapsedMS: uint64(time.Since(h.start).Milliseconds())})
		case <-activity.C:
			h.flushInput(id, r)
		case <-r.wake:
			h.flushInput(id, r)
		}
	}
}

// Send delivers a user action to a plugin: a button, a preview, a changed
// setting.
func (h *Host) Send(id string, msg protocol.HostMessage) error {
	h.mu.Lock()
	r := h.plugins[id]
	if c, ok := msg.(protocol.Configure); ok {
		s := h.saved[id]
		s.Config = c.Config
		h.saved[id] = s
	}
	h.mu.Unlock()
	if _, ok := msg.(protocol.Configure); ok {
		h.save(id)
	}
	if r == nil {
		return ErrStopped
	}
	return h.call(id, r, msg)
}

// SetLocale sends the resolved locale to plugins that localize.
func (h *Host) SetLocale(appLocale string) {
	h.mu.Lock()
	h.locale = appLocale
	list := make(map[string]*running, len(h.plugins))
	for id, r := range h.plugins {
		list[id] = r
	}
	h.mu.Unlock()
	for id, r := range list {
		if r.manifest.Has(protocol.CapabilityLocalizedViews) {
			_ = h.call(id, r, protocol.Locale{Locale: r.manifest.ViewLocale(appLocale)})
		}
	}
}

// SetPaused pauses or resumes every plugin.
func (h *Host) SetPaused(paused bool) {
	h.mu.Lock()
	list := make(map[string]*running, len(h.plugins))
	for id, r := range h.plugins {
		list[id] = r
	}
	h.mu.Unlock()
	for id, r := range list {
		var msg protocol.HostMessage = protocol.Resume{}
		if paused {
			msg = protocol.Pause{}
		}
		_ = h.call(id, r, msg)
	}
}

func (h *Host) stop(id string) {
	h.mu.Lock()
	r := h.plugins[id]
	delete(h.plugins, id)
	h.mu.Unlock()
	if r == nil {
		return
	}
	if r.proc != nil {
		r.proc.Stop()
	}
	r.cancel()
	if h.cb.Output != nil {
		h.cb.Output(id, protocol.PluginOutput{}, nil)
	}
}

// Close stops every plugin.
func (h *Host) Close() {
	h.mu.Lock()
	ids := make([]string, 0, len(h.plugins))
	for id := range h.plugins {
		ids = append(ids, id)
	}
	h.mu.Unlock()
	for _, id := range ids {
		h.stop(id)
	}
}
