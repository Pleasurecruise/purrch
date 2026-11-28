package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "reference", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func sampleConfig() Configuration {
	return Configuration{
		"sound": BoolValue(true),
		"count": IntValue(-42),
		"name":  TextValue("猫 <tag> & \"q\" \\   \n\t\x01\x7fé"),
	}
}

func sampleActivity() InputActivity {
	return InputActivity{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18}
}

func strPtr(s string) *string { return &s }

func fullOutput() PluginOutput {
	icon := bytes.Repeat([]byte{0, 0, 0, 128}, 1024)
	return PluginOutput{
		Model: PluginView{Anchor: AnchorBottomLeft, Nodes: []Node{
			TextNode{Text: "12 keys today ✨ <b>"},
			IconTextNode{Icon: StatusIcon{IsBadge: true, Badge: "EN"}, Text: "English"},
			IconTextNode{Icon: StatusIcon{RGBA: icon}, Text: "Icon"},
			ButtonNode{ID: "reset", Label: "Reset", Icon: ActionRestart},
			ButtonNode{ID: "play", Label: "Play", Icon: ActionPlay, Loading: true},
		}},
		Settings: PluginView{Anchor: AnchorTopRight, Nodes: []Node{
			ToggleNode{Key: "enabled", Label: "Enabled"},
			IntegerNode{Key: "goal", Label: "Goal", Value: 5, Min: -1, Max: 9},
			SelectNode{Key: "pack", Label: "Pack", Value: "a", Preview: true, Options: []SelectOption{
				{Value: "a", Label: "A"},
				{Value: "b", Label: "B", Group: strPtr("Group")},
			}},
		}},
		Config: Configuration{"enabled": BoolValue(false)},
		State:  []byte{7, 8, 9},
		Errors: []PluginError{{ID: "audio", Message: "Audio device unavailable"}},
	}
}

var requestFixtures = map[string]Request{
	"request_handshake.bin":   {1, Handshake{ProtocolVersion: 1, ID: "com.example.counter"}},
	"request_start.bin":       {2, Start{Config: sampleConfig(), State: []byte{0, 1, 2, 255}}},
	"request_start_empty.bin": {3, Start{Config: Configuration{}, State: []byte{}}},
	"request_tick.bin":        {4, Tick{ElapsedMS: 18446744073709551615}},
	"request_input_events.bin": {5, InputEvents{Overflow: 3, Events: []InputEvent{
		{ControlKeyboard, true, 10}, {ControlShiftLeft, false, 11}, {ControlMouseRight, true, 12},
	}}},
	"request_input_activity.bin": {6, InputActivityMessage{ElapsedMS: 1500, Activity: sampleActivity()}},
	"request_action.bin":         {7, Action{ID: "reset"}},
	"request_preview.bin":        {8, Preview{Key: "pack", Value: "cherry"}},
	"request_configure.bin":      {9, Configure{Config: sampleConfig()}},
	"request_locale.bin":         {10, Locale{Locale: "zh-CN"}},
	"request_reset.bin":          {11, Reset{}},
	"request_pause.bin":          {12, Pause{}},
	"request_resume.bin":         {13, Resume{}},
	"request_stop.bin":           {14, Stop{}},
}

func responseFixtures() map[string]Response {
	return map[string]Response{
		"response_default.bin": {Sequence: 1},
		"response_error.bin":   {Sequence: 2, Failed: true, Err: ErrHandshakeRequired},
		"response_full.bin":    {Sequence: 3, Output: fullOutput()},
		"response_push.bin": {Sequence: 0, Output: PluginOutput{
			Model: PluginView{Anchor: AnchorTopLeft, Nodes: []Node{TextNode{Text: "pushed"}}},
		}},
	}
}

func frameOf[T Frame](t *testing.T, v T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := WriteFrame(&b, v); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestRequestBytes(t *testing.T) {
	for name, req := range requestFixtures {
		t.Run(name, func(t *testing.T) {
			want := fixture(t, name)
			if got := frameOf(t, req); !bytes.Equal(got, want) {
				t.Errorf("encoded\n%s\nwant\n%s", got[4:], want[4:])
			}
			var back Request
			if err := ReadFrame(bytes.NewReader(want), &back); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(normalizeRequest(back), normalizeRequest(req)) {
				t.Errorf("decoded %#v, want %#v", back, req)
			}
		})
	}
}

func normalizeRequest(r Request) Request {
	if s, ok := r.Message.(Start); ok && len(s.State) == 0 {
		s.State = nil
		r.Message = s
	}
	return r
}

func TestResponseBytes(t *testing.T) {
	for name, resp := range responseFixtures() {
		t.Run(name, func(t *testing.T) {
			want := fixture(t, name)
			if got := frameOf(t, resp); !bytes.Equal(got, want) {
				t.Errorf("encoded\n%s\nwant\n%s", got[4:], want[4:])
			}
			var back Response
			if err := ReadFrame(bytes.NewReader(want), &back); err != nil {
				t.Fatal(err)
			}
			again := frameOf(t, back)
			if !bytes.Equal(again, want) {
				t.Errorf("round trip changed the frame:\n%s", again[4:])
			}
		})
	}
}

func TestManifest(t *testing.T) {
	raw, err := os.ReadFile("../../plugins/counter/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	m, err := ParseManifestFile(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, err := MarshalManifestFile(m)
	if err != nil {
		t.Fatal(err)
	}
	if back, err := ParseManifestFile(again); err != nil || !reflect.DeepEqual(back, m) {
		t.Errorf("round trip: %v\n%+v\nwant\n%+v", err, back, m)
	}
	if name, _ := m.LocalizedCopy("zh-CN"); name != "计数器" {
		t.Errorf("zh-CN name %q", name)
	}
	if name, _ := m.LocalizedCopy("fr-FR"); name != "Counter" {
		t.Errorf("fallback name %q", name)
	}
}

func TestManifestUnknownFields(t *testing.T) {
	base := `{"metadata":{"id":"com.example.counter","name":"Counter","description":"Counts.","version":"1.0.0",` +
		`"app_versions":">=0.1.0","protocol_version":1,"entry":"counter",` +
		`"icon":{"type":"emoji","value":"🔢"},"capabilities":["model_ui"]%s}%s}`
	if _, err := ParseManifestFile([]byte(strings.Replace(strings.Replace(base, "%s", "", 1), "%s", "", 1))); err != nil {
		t.Fatalf("valid manifest refused: %v", err)
	}
	cases := map[string]string{
		"unknown metadata field": strings.Replace(strings.Replace(base, "%s", `,"extra":1`, 1), "%s", "", 1),
		"unknown top field":      strings.Replace(strings.Replace(base, "%s", "", 1), "%s", `,"extra":1`, 1),
		"english localization": strings.Replace(strings.Replace(base, "%s",
			`,"localizations":{"en-US":{"name":"x","description":"y"}}`, 1), "%s", "", 1),
		"unknown capability": strings.Replace(strings.Replace(strings.Replace(base, "model_ui", "mind_control", 1),
			"%s", "", 1), "%s", "", 1),
		"unknown copy field": strings.Replace(strings.Replace(base, "%s",
			`,"localizations":{"zh-CN":{"name":"x","description":"y","z":1}}`, 1), "%s", "", 1),
	}
	for name, doc := range cases {
		if _, err := ParseManifestFile([]byte(doc)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestHostMessageRoundTrip(t *testing.T) {
	for _, req := range requestFixtures {
		raw, err := Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		var back Request
		if err := Unmarshal(raw, &back); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if MessageType(back.Message) != MessageType(req.Message) {
			t.Errorf("type %s, want %s", MessageType(back.Message), MessageType(req.Message))
		}
	}
}

func TestOutputRoundTrip(t *testing.T) {
	out := fullOutput()
	raw, err := Marshal(Response{Sequence: 9, Output: out})
	if err != nil {
		t.Fatal(err)
	}
	var back Response
	if err := Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Output, out) {
		t.Errorf("output changed:\n%#v\n%#v", back.Output, out)
	}
}

func TestFrameLimit(t *testing.T) {
	pad := func(n int) Response {
		base, _ := Marshal(Response{Sequence: 1, Failed: true, Err: ""})
		return Response{Sequence: 1, Failed: true, Err: strings.Repeat("x", n-len(base))}
	}
	if err := WriteFrame(io.Discard, pad(MaxFrameBytes)); err != nil {
		t.Errorf("frame at the limit: %v", err)
	}
	if err := WriteFrame(io.Discard, pad(MaxFrameBytes+1)); !errors.Is(err, ErrFrameTooLarge) {
		t.Errorf("frame over the limit: %v", err)
	}
	header := make([]byte, 4)
	binary.LittleEndian.PutUint32(header, MaxFrameBytes+1)
	if _, err := ReadFrameBytes(bytes.NewReader(header)); !errors.Is(err, ErrFrameTooLarge) {
		t.Errorf("reading an oversized length: %v", err)
	}
	var r Request
	if err := ReadFrame(bytes.NewReader([]byte{4, 0, 0, 0, 1}), &r); err == nil {
		t.Error("truncated frame accepted")
	}
}

func validOutput() PluginOutput { return PluginOutput{} }

func TestOutputLimits(t *testing.T) {
	nodes := func(n int) []Node {
		out := make([]Node, n)
		for i := range out {
			out[i] = TextNode{Text: "x"}
		}
		return out
	}
	config := func(n int) Configuration {
		c := Configuration{}
		for i := range n {
			c["k"+strings.Repeat("a", i)] = BoolValue(true)
		}
		return c
	}
	errs := func(n int) []PluginError {
		out := make([]PluginError, n)
		for i := range out {
			out[i] = PluginError{ID: "e" + strings.Repeat("a", i), Message: "m"}
		}
		return out
	}
	options := func(n int) []SelectOption {
		out := make([]SelectOption, n)
		for i := range out {
			out[i] = SelectOption{Value: "o" + strings.Repeat("a", i), Label: "L"}
		}
		return out
	}
	cases := []struct {
		name string
		at   func(*PluginOutput)
		over func(*PluginOutput)
	}{
		{"nodes", func(o *PluginOutput) { o.Model.Nodes = nodes(16) }, func(o *PluginOutput) { o.Model.Nodes = nodes(17) }},
		{"config entries", func(o *PluginOutput) { o.Config = config(64) }, func(o *PluginOutput) { o.Config = config(65) }},
		{
			"config text", func(o *PluginOutput) { o.Config = Configuration{"t": TextValue(strings.Repeat("x", 4096))} },
			func(o *PluginOutput) { o.Config = Configuration{"t": TextValue(strings.Repeat("x", 4097))} },
		},
		{"state", func(o *PluginOutput) { o.State = make([]byte, 65536) }, func(o *PluginOutput) { o.State = make([]byte, 65537) }},
		{"errors", func(o *PluginOutput) { o.Errors = errs(8) }, func(o *PluginOutput) { o.Errors = errs(9) }},
		{
			"error message", func(o *PluginOutput) { o.Errors = []PluginError{{"e", strings.Repeat("m", 1024)}} },
			func(o *PluginOutput) { o.Errors = []PluginError{{"e", strings.Repeat("m", 1025)}} },
		},
		{
			"text", func(o *PluginOutput) { o.Model.Nodes = []Node{TextNode{strings.Repeat("t", 1024)}} },
			func(o *PluginOutput) { o.Model.Nodes = []Node{TextNode{strings.Repeat("t", 1025)}} },
		},
		{"icon text", func(o *PluginOutput) {
			o.Model.Nodes = []Node{IconTextNode{StatusIcon{IsBadge: true, Badge: "ABC"}, strings.Repeat("t", 512)}}
		}, func(o *PluginOutput) {
			o.Model.Nodes = []Node{IconTextNode{StatusIcon{IsBadge: true, Badge: "ABC"}, strings.Repeat("t", 513)}}
		}},
		{
			"badge", func(o *PluginOutput) {
				o.Model.Nodes = []Node{IconTextNode{StatusIcon{IsBadge: true, Badge: "中文字"}, "t"}}
			},
			func(o *PluginOutput) {
				o.Model.Nodes = []Node{IconTextNode{StatusIcon{IsBadge: true, Badge: "ABCD"}, "t"}}
			},
		},
		{
			"icon pixels", func(o *PluginOutput) { o.Model.Nodes = []Node{IconTextNode{StatusIcon{RGBA: make([]byte, 4096)}, "t"}} },
			func(o *PluginOutput) { o.Model.Nodes = []Node{IconTextNode{StatusIcon{RGBA: make([]byte, 4097)}, "t"}} },
		},
		{
			"label", func(o *PluginOutput) { o.Settings.Nodes = []Node{ToggleNode{"k", strings.Repeat("l", 128), true}} },
			func(o *PluginOutput) { o.Settings.Nodes = []Node{ToggleNode{"k", strings.Repeat("l", 129), true}} },
		},
		{
			"key", func(o *PluginOutput) { o.Settings.Nodes = []Node{ButtonNode{ID: strings.Repeat("k", 128)}} },
			func(o *PluginOutput) { o.Settings.Nodes = []Node{ButtonNode{ID: strings.Repeat("k", 129)}} },
		},
		{
			"select options", func(o *PluginOutput) {
				o.Settings.Nodes = []Node{SelectNode{Key: "s", Value: "o", Options: options(64)}}
			},
			func(o *PluginOutput) {
				o.Settings.Nodes = []Node{SelectNode{Key: "s", Value: "o", Options: options(65)}}
			},
		},
		{
			"integer range", func(o *PluginOutput) { o.Settings.Nodes = []Node{IntegerNode{Key: "i", Value: 3, Min: 3, Max: 3}} },
			func(o *PluginOutput) { o.Settings.Nodes = []Node{IntegerNode{Key: "i", Value: 4, Min: 3, Max: 3}} },
		},
	}
	for _, c := range cases {
		at, over := validOutput(), validOutput()
		c.at(&at)
		c.over(&over)
		if err := at.Validate(); err != nil {
			t.Errorf("%s at the limit: %v", c.name, err)
		}
		if err := over.Validate(); err == nil {
			t.Errorf("%s over the limit passed", c.name)
		}
	}
}

func TestViewRules(t *testing.T) {
	bad := []PluginView{
		{Nodes: []Node{ButtonNode{ID: "a"}, ToggleNode{Key: "a"}}},
		{Nodes: []Node{ButtonNode{ID: "../escape"}}},
		{Nodes: []Node{SelectNode{Key: "s", Value: "z", Options: []SelectOption{{Value: "a"}}}}},
		{Nodes: []Node{SelectNode{Key: "s", Value: "a", Options: []SelectOption{{Value: "a"}, {Value: "a"}}}}},
		{Nodes: []Node{SelectNode{Key: "s", Value: "a"}}},
		{Nodes: []Node{IconTextNode{StatusIcon{IsBadge: true, Badge: "A"}, "line\nbreak"}}},
		{Nodes: []Node{IconTextNode{StatusIcon{IsBadge: true, Badge: " "}, "t"}}},
	}
	for i, v := range bad {
		if v.Validate() == nil {
			t.Errorf("view %d accepted: %#v", i, v)
		}
	}
	if !(StatusIcon{RGBA: bytes.Repeat([]byte{0, 0, 0, 128}, 1024)}).IsTemplate() {
		t.Error("grey icon is not a template")
	}
	if (StatusIcon{RGBA: bytes.Repeat([]byte{255, 0, 0, 128}, 1024)}).IsTemplate() {
		t.Error("red icon is a template")
	}
}

func TestDecoderMalformed(t *testing.T) {
	bad := []string{
		`{"sequence":1}`,
		`{"sequence":1,"message":{"type":"warp"}}`,
		`{"sequence":-1,"message":{"type":"stop"}}`,
		`{"sequence":1,"sequence":2,"message":{"type":"stop"}}`,
		`{"sequence":1,"message":{"type":"start","config":{},"state":"AAE="}}`,
		`{"sequence":1,"message":{"type":"start","config":{},"state":[256]}}`,
		`{"sequence":1,"message":{"type":"input_events","events":[{"control":"letter_a","pressed":true,"captured_ms":1}],"overflow":0}}`,
		`{"sequence":1,"message":{"type":"stop"}} trailing`,
	}
	for _, doc := range bad {
		var r Request
		if err := Unmarshal([]byte(doc), &r); err == nil {
			t.Errorf("accepted %s", doc)
		}
	}
	badResponses := []string{
		`{"sequence":1,"result":{}}`,
		`{"sequence":1,"result":{"Ok":{},"Err":"x"}}`,
		`{"sequence":1,"result":{"Ok":{"model":{"anchor":"middle","nodes":[]},"settings":{"anchor":"top_right","nodes":[]},"config":{},"state":[],"errors":[]}}}`,
		`{"sequence":1,"result":{"Ok":{"model":{"anchor":"top_right","nodes":[{"type":"button","id":"a","label":"b","icon":"rocket","loading":false}]},"settings":{"anchor":"top_right","nodes":[]},"config":{},"state":[],"errors":[]}}}`,
	}
	for _, doc := range badResponses {
		var r Response
		if err := Unmarshal([]byte(doc), &r); err == nil {
			t.Errorf("accepted %s", doc)
		}
	}
}

func TestSemverRanges(t *testing.T) {
	cases := []struct {
		rng, version string
		want         bool
	}{
		{">=0.1.0", "0.1.0", true},
		{">=0.1.0", "0.0.9", false},
		{">=2.3.1", "0.1.0", false},
		{"^1.2", "1.9.0", true},
		{"^1.2", "2.0.0", false},
		{"^0.2.3", "0.2.9", true},
		{"^0.2.3", "0.3.0", false},
		{"~1.2.3", "1.2.9", true},
		{"~1.2.3", "1.3.0", false},
		{">=1.0.0, <2.0.0", "1.5.0", true},
		{">=1.0.0, <2.0.0", "2.0.0", false},
		{"=1.2", "1.2.7", true},
		{"*", "9.9.9", true},
		{">=1.0.0", "1.0.0-beta.1", false},
	}
	for _, c := range cases {
		r, err := ParseRange(c.rng)
		if err != nil {
			t.Fatalf("%s: %v", c.rng, err)
		}
		v, err := ParseVersion(c.version)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Contains(v); got != c.want {
			t.Errorf("%s contains %s = %v, want %v", c.rng, c.version, got, c.want)
		}
	}
	for _, bad := range []string{"1.2", "01.2.3", "1.2.3-", "x"} {
		if _, err := ParseVersion(bad); err == nil {
			t.Errorf("version %q accepted", bad)
		}
	}
}

func TestPluginLocale(t *testing.T) {
	for in, want := range map[string]string{"zh-CN": "zh-CN", "zh_cn": "zh-CN", "zh-Hans": "en-US", "en": "en-US", "": "en-US"} {
		if got := PluginLocale(in); got != want {
			t.Errorf("PluginLocale(%q) = %q, want %q", in, got, want)
		}
	}
}

func FuzzReadFrame(f *testing.F) {
	entries, _ := os.ReadDir(filepath.Join("testdata", "reference"))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".bin") {
			b, _ := os.ReadFile(filepath.Join("testdata", "reference", e.Name()))
			f.Add(b)
		}
	}
	f.Add([]byte{0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{2, 0, 0, 0, '{', '}'})
	f.Fuzz(func(t *testing.T, data []byte) {
		var req Request
		_ = ReadFrame(bytes.NewReader(data), &req)
		var resp Response
		if ReadFrame(bytes.NewReader(data), &resp) == nil {
			_ = resp.Output.Validate()
			if _, err := Marshal(resp); err != nil {
				t.Fatalf("decoded response does not encode: %v", err)
			}
		}
		if len(data) > 4 {
			_, _ = ParseManifestFile(data[4:])
			_, _ = ParseSignedCatalog(data[4:])
		}
	})
}

func TestValidID(t *testing.T) {
	for id, want := range map[string]bool{
		"com.example.counter": true, "a.b": true, "x_y.z-1": true,
		"..": false, ".": false, "com": false, ".com.x": false, "com.x.": false, "com..x": false,
		"com/x.y": false, "": false,
	} {
		if got := ValidID(id); got != want {
			t.Errorf("ValidID(%q) = %v, want %v", id, got, want)
		}
	}
}
