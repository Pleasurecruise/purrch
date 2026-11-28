package protocol

import (
	"errors"
	"fmt"

	"github.com/go-json-experiment/json"
	"github.com/go-json-experiment/json/jsontext"
)

// JSON v2's defaults already write what serde_json writes: struct members in
// declaration order, nil slices and maps as [] and {}, no HTML escaping, and
// U+2028 and U+2029 as they are. Deterministic sorts map keys, as serde's
// BTreeMap does. Only Rust's enums need code below.
var (
	encodeOptions = json.Deterministic(true)
	strictOptions = json.RejectUnknownMembers(true)
)

func encode(v any) ([]byte, error) { return json.Marshal(v, encodeOptions) }

func tagged(tag string, v any, opts json.Options) (jsontext.Value, error) {
	raw, err := json.Marshal(v, opts)
	if err != nil {
		return nil, err
	}
	head := []byte(`{"type":"` + tag + `"`)
	if len(raw) > 2 {
		head = append(head, ',')
	}
	return append(head, raw[1:]...), nil
}

func decodeAs[T any](raw jsontext.Value) (T, error) {
	var v T
	err := json.Unmarshal(raw, &v)
	return v, err
}

func tagOf(raw jsontext.Value) (string, error) {
	var t struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(raw, &t); err != nil {
		return "", err
	}
	if t.Type == nil {
		return "", errors.New("missing field `type`")
	}
	return *t.Type, nil
}

type adjacent struct {
	Type  string         `json:"type"`
	Value jsontext.Value `json:"value"`
}

// Bytes is a byte vector as serde writes a Vec<u8>: an array of numbers.
type Bytes []byte

// MarshalJSONTo writes the bytes as an array of numbers.
func (b Bytes) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := enc.WriteToken(jsontext.BeginArray); err != nil {
		return err
	}
	for _, c := range b {
		if err := enc.WriteToken(jsontext.Uint(uint64(c))); err != nil {
			return err
		}
	}
	return enc.WriteToken(jsontext.EndArray)
}

// UnmarshalJSONFrom reads an array of numbers from 0 to 255.
func (b *Bytes) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var nums []uint16
	if err := json.UnmarshalDecode(dec, &nums); err != nil {
		return err
	}
	out := make(Bytes, len(nums))
	for i, n := range nums {
		if n > 255 {
			return fmt.Errorf("invalid byte %d", n)
		}
		out[i] = byte(n)
	}
	*b = out
	return nil
}

func unknownVariant(tag string) error { return fmt.Errorf("unknown variant `%s`", tag) }

func oneOf[T ~string](text []byte, known map[T]bool, dst *T) error {
	if !known[T(text)] {
		return unknownVariant(string(text))
	}
	*dst = T(text)
	return nil
}

// UnmarshalText accepts only the capabilities of protocol version 1.
func (c *Capability) UnmarshalText(b []byte) error { return oneOf(b, knownCapabilities, c) }

// UnmarshalText accepts only the controls of input_events_v1.
func (c *InputControl) UnmarshalText(b []byte) error { return oneOf(b, knownControls, c) }

// UnmarshalText accepts only the four anchors.
func (a *Anchor) UnmarshalText(b []byte) error { return oneOf(b, knownAnchors, a) }

// MarshalText writes the zero anchor as top_right, serde's default.
func (a Anchor) MarshalText() ([]byte, error) {
	if a == "" {
		a = AnchorTopRight
	}
	return []byte(a), nil
}

// UnmarshalText accepts only the four button glyphs.
func (a *ActionIcon) UnmarshalText(b []byte) error { return oneOf(b, knownActionIcons, a) }

// UnmarshalText accepts only the three icon kinds.
func (k *IconKind) UnmarshalText(b []byte) error { return oneOf(b, knownIconKinds, k) }

// MarshalJSONTo writes {"type":"boolean","value":true} and the like.
func (v ConfigValue) MarshalJSONTo(enc *jsontext.Encoder) error {
	switch v.Kind {
	case ConfigBoolean:
		return json.MarshalEncode(enc, struct {
			Type  string `json:"type"`
			Value bool   `json:"value"`
		}{"boolean", v.Boolean})
	case ConfigInteger:
		return json.MarshalEncode(enc, struct {
			Type  string `json:"type"`
			Value int64  `json:"value"`
		}{"integer", v.Integer})
	case ConfigText:
		return json.MarshalEncode(enc, struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}{"text", v.Text})
	}
	return fmt.Errorf("unknown config kind %d", v.Kind)
}

// UnmarshalJSONFrom reads a ConfigValue.
func (v *ConfigValue) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var a adjacent
	if err := json.UnmarshalDecode(dec, &a, strictOptions); err != nil {
		return err
	}
	switch a.Type {
	case "boolean":
		*v = ConfigValue{Kind: ConfigBoolean}
		return json.Unmarshal(a.Value, &v.Boolean)
	case "integer":
		*v = ConfigValue{Kind: ConfigInteger}
		return json.Unmarshal(a.Value, &v.Integer)
	case "text":
		*v = ConfigValue{Kind: ConfigText}
		return json.Unmarshal(a.Value, &v.Text)
	}
	return unknownVariant(a.Type)
}

// MarshalJSONTo writes {"type":"rgba","value":[…]} or {"type":"badge","value":"EN"}.
func (s StatusIcon) MarshalJSONTo(enc *jsontext.Encoder) error {
	if s.IsBadge {
		return json.MarshalEncode(enc, struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}{"badge", s.Badge})
	}
	return json.MarshalEncode(enc, struct {
		Type  string `json:"type"`
		Value Bytes  `json:"value"`
	}{"rgba", s.RGBA})
}

// UnmarshalJSONFrom reads a StatusIcon.
func (s *StatusIcon) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var a adjacent
	if err := json.UnmarshalDecode(dec, &a, strictOptions); err != nil {
		return err
	}
	switch a.Type {
	case "rgba":
		var rgba Bytes
		*s = StatusIcon{}
		err := json.Unmarshal(a.Value, &rgba)
		s.RGBA = rgba
		return err
	case "badge":
		*s = StatusIcon{IsBadge: true}
		return json.Unmarshal(a.Value, &s.Badge)
	}
	return unknownVariant(a.Type)
}

var nodeTypes = map[string]func(jsontext.Value) (Node, error){
	"text":      func(r jsontext.Value) (Node, error) { return decodeAs[TextNode](r) },
	"icon_text": func(r jsontext.Value) (Node, error) { return decodeAs[IconTextNode](r) },
	"button":    func(r jsontext.Value) (Node, error) { return decodeAs[ButtonNode](r) },
	"toggle":    func(r jsontext.Value) (Node, error) { return decodeAs[ToggleNode](r) },
	"integer":   func(r jsontext.Value) (Node, error) { return decodeAs[IntegerNode](r) },
	"select":    func(r jsontext.Value) (Node, error) { return decodeAs[SelectNode](r) },
}

// MarshalJSONTo writes {"anchor":…,"nodes":[{"type":…,…}]}.
func (v PluginView) MarshalJSONTo(enc *jsontext.Encoder) error {
	nodes := make([]jsontext.Value, len(v.Nodes))
	for i, n := range v.Nodes {
		raw, err := tagged(n.nodeType(), n, enc.Options())
		if err != nil {
			return err
		}
		nodes[i] = raw
	}
	return json.MarshalEncode(enc, struct {
		Anchor Anchor           `json:"anchor"`
		Nodes  []jsontext.Value `json:"nodes"`
	}{v.Anchor, nodes})
}

// UnmarshalJSONFrom reads a view.
func (v *PluginView) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var raw struct {
		Anchor Anchor           `json:"anchor"`
		Nodes  []jsontext.Value `json:"nodes"`
	}
	if err := json.UnmarshalDecode(dec, &raw); err != nil {
		return err
	}
	*v = PluginView{Anchor: raw.Anchor, Nodes: make([]Node, len(raw.Nodes))}
	for i, item := range raw.Nodes {
		tag, err := tagOf(item)
		if err != nil {
			return err
		}
		decode, ok := nodeTypes[tag]
		if !ok {
			return unknownVariant(tag)
		}
		if v.Nodes[i], err = decode(item); err != nil {
			return err
		}
	}
	return nil
}

var messageTypes = map[string]func(jsontext.Value) (HostMessage, error){
	"handshake":      func(r jsontext.Value) (HostMessage, error) { return decodeAs[Handshake](r) },
	"start":          func(r jsontext.Value) (HostMessage, error) { return decodeAs[Start](r) },
	"tick":           func(r jsontext.Value) (HostMessage, error) { return decodeAs[Tick](r) },
	"input_events":   func(r jsontext.Value) (HostMessage, error) { return decodeAs[InputEvents](r) },
	"input_activity": func(r jsontext.Value) (HostMessage, error) { return decodeAs[InputActivityMessage](r) },
	"action":         func(r jsontext.Value) (HostMessage, error) { return decodeAs[Action](r) },
	"preview":        func(r jsontext.Value) (HostMessage, error) { return decodeAs[Preview](r) },
	"configure":      func(r jsontext.Value) (HostMessage, error) { return decodeAs[Configure](r) },
	"locale":         func(r jsontext.Value) (HostMessage, error) { return decodeAs[Locale](r) },
	"reset":          func(r jsontext.Value) (HostMessage, error) { return decodeAs[Reset](r) },
	"pause":          func(r jsontext.Value) (HostMessage, error) { return decodeAs[Pause](r) },
	"resume":         func(r jsontext.Value) (HostMessage, error) { return decodeAs[Resume](r) },
	"stop":           func(r jsontext.Value) (HostMessage, error) { return decodeAs[Stop](r) },
}

// MarshalJSONTo writes {"sequence":…,"message":{"type":…,…}}.
func (r Request) MarshalJSONTo(enc *jsontext.Encoder) error {
	if r.Message == nil {
		return errors.New("request without a message")
	}
	msg, err := tagged(r.Message.messageType(), r.Message, enc.Options())
	if err != nil {
		return err
	}
	return json.MarshalEncode(enc, struct {
		Sequence uint64         `json:"sequence"`
		Message  jsontext.Value `json:"message"`
	}{r.Sequence, msg})
}

// UnmarshalJSONFrom reads a request.
func (r *Request) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var raw struct {
		Sequence uint64         `json:"sequence"`
		Message  jsontext.Value `json:"message"`
	}
	if err := json.UnmarshalDecode(dec, &raw); err != nil {
		return err
	}
	if raw.Message == nil {
		return errors.New("missing field `message`")
	}
	tag, err := tagOf(raw.Message)
	if err != nil {
		return err
	}
	decode, ok := messageTypes[tag]
	if !ok {
		return unknownVariant(tag)
	}
	m, err := decode(raw.Message)
	if err != nil {
		return err
	}
	*r = Request{Sequence: raw.Sequence, Message: m}
	return nil
}

type result struct {
	Ok  *PluginOutput `json:"Ok,omitzero"`
	Err *string       `json:"Err,omitzero"`
}

// MarshalJSONTo writes {"sequence":…,"result":{"Ok":…}} or {"Err":"…"}.
func (r Response) MarshalJSONTo(enc *jsontext.Encoder) error {
	res := result{Ok: &r.Output}
	if r.Failed {
		res = result{Err: &r.Err}
	}
	return json.MarshalEncode(enc, struct {
		Sequence uint64 `json:"sequence"`
		Result   result `json:"result"`
	}{r.Sequence, res})
}

// UnmarshalJSONFrom reads a response.
func (r *Response) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var raw struct {
		Sequence uint64         `json:"sequence"`
		Result   jsontext.Value `json:"result"`
	}
	if err := json.UnmarshalDecode(dec, &raw); err != nil {
		return err
	}
	var res result
	if err := json.Unmarshal(raw.Result, &res); err != nil {
		return err
	}
	if (res.Ok == nil) == (res.Err == nil) {
		return errors.New("result must be exactly one of Ok and Err")
	}
	*r = Response{Sequence: raw.Sequence}
	if res.Err != nil {
		r.Failed, r.Err = true, *res.Err
	} else {
		r.Output = *res.Ok
	}
	return nil
}
