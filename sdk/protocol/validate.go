package protocol

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ValidKey reports whether s may be a setting key, a button id, a select
// option value or an error id: 1 to 128 bytes of ASCII letters, digits, '_',
// '-' and '.'.
func ValidKey(s string) bool {
	if s == "" || len(s) > MaxKeyBytes {
		return false
	}
	for i := range len(s) {
		c := s[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !letter && (c < '0' || c > '9') && c != '_' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

// ValidID reports whether s is a plugin id: two or more dot-separated parts, each a
// non-empty run of letters, digits, '_' and '-'. It is also the plugin's folder name.
func ValidID(s string) bool {
	if !ValidKey(s) {
		return false
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
	}
	return true
}

func hasControl(s string) bool {
	return strings.IndexFunc(s, unicode.IsControl) >= 0
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

// Validate checks a status icon: exactly 4096 bytes of pixels, or a badge of
// one to three characters without control characters.
func (s StatusIcon) Validate() error {
	if s.IsBadge {
		if blank(s.Badge) || utf8.RuneCountInString(s.Badge) > MaxBadgeRunes || hasControl(s.Badge) {
			return fmt.Errorf("badge %q must be 1 to %d characters", s.Badge, MaxBadgeRunes)
		}
		return nil
	}
	if len(s.RGBA) != IconPixelBytes {
		return fmt.Errorf("icon has %d bytes, want %d", len(s.RGBA), IconPixelBytes)
	}
	return nil
}

// IsTemplate reports whether an RGBA icon is a single neutral colour on
// transparency, which the host may tint.
func (s StatusIcon) IsTemplate() bool {
	if s.IsBadge || s.Validate() != nil {
		return false
	}
	var base byte
	haveBase := false
	for i := 0; i+3 < len(s.RGBA); i += 4 {
		r, g, b, a := s.RGBA[i], s.RGBA[i+1], s.RGBA[i+2], s.RGBA[i+3]
		if a <= 16 {
			continue
		}
		if !haveBase {
			base, haveBase = r, true
		}
		if absDiff(r, g) > 8 || absDiff(g, b) > 8 || absDiff(base, r) > 16 {
			return false
		}
	}
	return haveBase
}

func absDiff(a, b byte) byte {
	if a > b {
		return a - b
	}
	return b - a
}

// Validate checks a view against the limits of protocol version 1.
func (v PluginView) Validate() error {
	if len(v.Nodes) > MaxNodes {
		return fmt.Errorf("view has %d nodes, at most %d", len(v.Nodes), MaxNodes)
	}
	ids := map[string]bool{}
	claim := func(id string) error {
		if ids[id] {
			return fmt.Errorf("duplicate id %q", id)
		}
		ids[id] = true
		return nil
	}
	for i, n := range v.Nodes {
		if err := validateNode(n, claim); err != nil {
			return fmt.Errorf("node %d: %w", i, err)
		}
	}
	return nil
}

func validateNode(n Node, claim func(string) error) error {
	label := func(l string) error {
		if len(l) > MaxLabelBytes {
			return fmt.Errorf("label longer than %d bytes", MaxLabelBytes)
		}
		return nil
	}
	key := func(k string) error {
		if !ValidKey(k) {
			return fmt.Errorf("invalid key %q", k)
		}
		return claim(k)
	}
	switch x := n.(type) {
	case TextNode:
		if len(x.Text) > MaxTextBytes {
			return fmt.Errorf("text longer than %d bytes", MaxTextBytes)
		}
	case IconTextNode:
		if err := x.Icon.Validate(); err != nil {
			return err
		}
		if blank(x.Text) || len(x.Text) > MaxIconTextBytes || hasControl(x.Text) {
			return fmt.Errorf("icon text must be 1 to %d bytes without control characters", MaxIconTextBytes)
		}
	case ButtonNode:
		if err := key(x.ID); err != nil {
			return err
		}
		return label(x.Label)
	case ToggleNode:
		if err := key(x.Key); err != nil {
			return err
		}
		return label(x.Label)
	case IntegerNode:
		if err := key(x.Key); err != nil {
			return err
		}
		if err := label(x.Label); err != nil {
			return err
		}
		if x.Min > x.Value || x.Value > x.Max {
			return fmt.Errorf("value %d outside %d..%d", x.Value, x.Min, x.Max)
		}
	case SelectNode:
		if err := key(x.Key); err != nil {
			return err
		}
		if err := label(x.Label); err != nil {
			return err
		}
		return validateOptions(x)
	default:
		return fmt.Errorf("unknown node %T", n)
	}
	return nil
}

func validateOptions(s SelectNode) error {
	if len(s.Options) == 0 || len(s.Options) > MaxSelectOptions {
		return fmt.Errorf("select needs 1 to %d options", MaxSelectOptions)
	}
	values := map[string]bool{}
	found := false
	for _, o := range s.Options {
		if values[o.Value] {
			return fmt.Errorf("duplicate option %q", o.Value)
		}
		values[o.Value] = true
		if !ValidKey(o.Value) || len(o.Label) > MaxLabelBytes {
			return fmt.Errorf("invalid option %q", o.Value)
		}
		if o.Group != nil && (blank(*o.Group) || len(*o.Group) > MaxLabelBytes) {
			return fmt.Errorf("invalid group of option %q", o.Value)
		}
		found = found || o.Value == s.Value
	}
	if !found {
		return fmt.Errorf("value %q is not one of the options", s.Value)
	}
	return nil
}

// Validate checks an output against the limits of protocol version 1.
func (o PluginOutput) Validate() error {
	if err := o.Model.Validate(); err != nil {
		return fmt.Errorf("model: %w", err)
	}
	if err := o.Settings.Validate(); err != nil {
		return fmt.Errorf("settings: %w", err)
	}
	if len(o.State) > MaxStateBytes {
		return fmt.Errorf("state has %d bytes, at most %d", len(o.State), MaxStateBytes)
	}
	if len(o.Config) > MaxConfigEntries {
		return fmt.Errorf("config has %d entries, at most %d", len(o.Config), MaxConfigEntries)
	}
	for k, v := range o.Config {
		if !ValidKey(k) {
			return fmt.Errorf("invalid config key %q", k)
		}
		if v.Kind == ConfigText && len(v.Text) > MaxConfigTextBytes {
			return fmt.Errorf("config %q longer than %d bytes", k, MaxConfigTextBytes)
		}
	}
	if len(o.Errors) > MaxErrors {
		return fmt.Errorf("%d errors, at most %d", len(o.Errors), MaxErrors)
	}
	ids := map[string]bool{}
	for _, e := range o.Errors {
		if !ValidKey(e.ID) {
			return fmt.Errorf("invalid error id %q", e.ID)
		}
		if ids[e.ID] {
			return fmt.Errorf("duplicate error id %q", e.ID)
		}
		ids[e.ID] = true
		if blank(e.Message) || len(e.Message) > MaxErrorBytes || hasControl(e.Message) {
			return errors.New("error message must be 1 to 1024 bytes without control characters")
		}
	}
	return nil
}

// UsesCapability reports whether the output needs a capability the plugin
// must have declared: model nodes need model_ui, icon_text nodes
// icon_text_v1.
func (o PluginOutput) UsesCapability(c Capability) bool {
	switch c {
	case CapabilityModelUI:
		return len(o.Model.Nodes) > 0
	case CapabilityIconText:
		for _, v := range []PluginView{o.Model, o.Settings} {
			for _, n := range v.Nodes {
				if _, ok := n.(IconTextNode); ok {
					return true
				}
			}
		}
	}
	return false
}

// PluginLocale resolves an app locale to one protocol version 1 serves.
func PluginLocale(locale string) string {
	if strings.EqualFold(strings.ReplaceAll(locale, "_", "-"), ChineseLocale) {
		return ChineseLocale
	}
	return DefaultLocale
}
