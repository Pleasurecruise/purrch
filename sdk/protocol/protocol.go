// Package protocol is the single definition of Purrch's plugin wire format.
//
// Protocol version 1, tested byte for byte against the recorded frames in
// testdata/reference.
// The host (app/internal/plugin) and the Go plugin SDK (sdk/plugin) both use
// it, so they cannot drift apart.
package protocol

// Limits and constants of protocol version 1.
const (
	Version       = 1
	MaxFrameBytes = 256 * 1024
	DefaultLocale = "en-US"
	ChineseLocale = "zh-CN"

	MaxNodes           = 16
	MaxSelectOptions   = 64
	MaxConfigEntries   = 64
	MaxConfigTextBytes = 4096
	MaxStateBytes      = 64 * 1024
	MaxErrors          = 8
	MaxErrorBytes      = 1024
	MaxTextBytes       = 1024
	MaxIconTextBytes   = 512
	MaxLabelBytes      = 128
	MaxKeyBytes        = 128
	IconPixelBytes     = 32 * 32 * 4
	MaxBadgeRunes      = 3

	PushSequence = 0
)

// Error strings a plugin answers with.
const (
	ErrIncompatibleHandshake = "incompatible plugin handshake"
	ErrHandshakeRequired     = "handshake required"
)

// Capability is something a plugin declares it handles.
type Capability string

// The capabilities of protocol version 1.
const (
	CapabilityModelUI         Capability = "model_ui"
	CapabilityPushOutput      Capability = "push_output_v1"
	CapabilityConfiguration   Capability = "configuration"
	CapabilityPersistentState Capability = "persistent_state"
	CapabilityInputActivity   Capability = "input_activity_v1"
	CapabilityInputEvents     Capability = "input_events_v1"
	CapabilityIconText        Capability = "icon_text_v1"
	CapabilityLocalizedViews  Capability = "localized_views_v1"
)

var knownCapabilities = map[Capability]bool{
	CapabilityModelUI:         true,
	CapabilityPushOutput:      true,
	CapabilityConfiguration:   true,
	CapabilityPersistentState: true,
	CapabilityInputActivity:   true,
	CapabilityInputEvents:     true,
	CapabilityIconText:        true,
	CapabilityLocalizedViews:  true,
}

// InputControl is the identity an input edge may carry. Ordinary keys share
// Keyboard.
type InputControl string

// The controls of input_events_v1.
const (
	ControlKeyboard   InputControl = "keyboard"
	ControlSpace      InputControl = "space"
	ControlEnter      InputControl = "enter"
	ControlBackspace  InputControl = "backspace"
	ControlTab        InputControl = "tab"
	ControlShiftLeft  InputControl = "shift_left"
	ControlShiftRight InputControl = "shift_right"
	ControlCtrlLeft   InputControl = "ctrl_left"
	ControlMouseLeft  InputControl = "mouse_left"
	ControlMouseRight InputControl = "mouse_right"
)

var knownControls = map[InputControl]bool{
	ControlKeyboard: true, ControlSpace: true, ControlEnter: true, ControlBackspace: true,
	ControlTab: true, ControlShiftLeft: true, ControlShiftRight: true, ControlCtrlLeft: true,
	ControlMouseLeft: true, ControlMouseRight: true,
}

// InputEvent is one ordered physical edge.
type InputEvent struct {
	Control    InputControl `json:"control"`
	Pressed    bool         `json:"pressed"`
	CapturedMS uint64       `json:"captured_ms"`
}

// InputActivity holds absolute counters of anonymous input since the host
// started. Every counter is part of the contract.
type InputActivity struct {
	KeyboardDown   uint64 `json:"keyboard_down"`
	KeyboardUp     uint64 `json:"keyboard_up"`
	MouseDown      uint64 `json:"mouse_down"`
	MouseUp        uint64 `json:"mouse_up"`
	SpaceDown      uint64 `json:"space_down"`
	SpaceUp        uint64 `json:"space_up"`
	EnterDown      uint64 `json:"enter_down"`
	EnterUp        uint64 `json:"enter_up"`
	BackspaceDown  uint64 `json:"backspace_down"`
	BackspaceUp    uint64 `json:"backspace_up"`
	TabDown        uint64 `json:"tab_down"`
	TabUp          uint64 `json:"tab_up"`
	ShiftLeftDown  uint64 `json:"shift_left_down"`
	ShiftLeftUp    uint64 `json:"shift_left_up"`
	ShiftRightDown uint64 `json:"shift_right_down"`
	ShiftRightUp   uint64 `json:"shift_right_up"`
	CtrlLeftDown   uint64 `json:"ctrl_left_down"`
	CtrlLeftUp     uint64 `json:"ctrl_left_up"`
}

// ConfigKind is the type of a ConfigValue.
type ConfigKind uint8

// The kinds of configuration values.
const (
	ConfigBoolean ConfigKind = iota
	ConfigInteger
	ConfigText
)

// ConfigValue is one stored setting: a boolean, an integer or a text.
type ConfigValue struct {
	Kind    ConfigKind
	Boolean bool
	Integer int64
	Text    string
}

// BoolValue makes a boolean configuration value.
func BoolValue(v bool) ConfigValue { return ConfigValue{Kind: ConfigBoolean, Boolean: v} }

// IntValue makes an integer configuration value.
func IntValue(v int64) ConfigValue { return ConfigValue{Kind: ConfigInteger, Integer: v} }

// TextValue makes a text configuration value.
func TextValue(v string) ConfigValue { return ConfigValue{Kind: ConfigText, Text: v} }

// Configuration maps setting keys to values; it encodes sorted by key.
type Configuration map[string]ConfigValue

// IconKind is where a plugin's icon comes from.
type IconKind string

// The kinds of plugin icons.
const (
	IconEmoji       IconKind = "emoji"
	IconLocalImage  IconKind = "local_image"
	IconRemoteImage IconKind = "remote_image"
)

var knownIconKinds = map[IconKind]bool{IconEmoji: true, IconLocalImage: true, IconRemoteImage: true}

// PluginIcon is the icon of a plugin's card.
type PluginIcon struct {
	Kind  IconKind `json:"type"`
	Value string   `json:"value"`
}

// PluginCopy is a plugin's name and description in one locale.
type PluginCopy struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Anchor is where a view sits around the pet.
type Anchor string

// The anchors of a view.
const (
	AnchorTopLeft     Anchor = "top_left"
	AnchorTopRight    Anchor = "top_right"
	AnchorBottomLeft  Anchor = "bottom_left"
	AnchorBottomRight Anchor = "bottom_right"
)

var knownAnchors = map[Anchor]bool{
	AnchorTopLeft: true, AnchorTopRight: true, AnchorBottomLeft: true, AnchorBottomRight: true,
}

// ActionIcon is the glyph the host draws on a plugin's button.
type ActionIcon string

// The button glyphs.
const (
	ActionPlay    ActionIcon = "play"
	ActionPause   ActionIcon = "pause"
	ActionRestart ActionIcon = "restart"
	ActionVolume  ActionIcon = "volume"
)

var knownActionIcons = map[ActionIcon]bool{
	ActionPlay: true, ActionPause: true, ActionRestart: true, ActionVolume: true,
}

// StatusIcon is the icon of an icon_text node: 32×32 straight RGBA pixels,
// or a short badge.
type StatusIcon struct {
	RGBA    []byte
	Badge   string
	IsBadge bool
}

// SelectOption is one choice of a select node.
type SelectOption struct {
	Value string  `json:"value"`
	Label string  `json:"label"`
	Group *string `json:"group"`
}

// Node is one element of a PluginView. The concrete types are TextNode,
// IconTextNode, ButtonNode, ToggleNode, IntegerNode and SelectNode.
type Node interface {
	nodeType() string
}

// TextNode is a line of text.
type TextNode struct {
	Text string `json:"text"`
}

// IconTextNode is a read-only status with an inline icon.
type IconTextNode struct {
	Icon StatusIcon `json:"icon"`
	Text string     `json:"text"`
}

// ButtonNode is an action the user can press.
type ButtonNode struct {
	ID      string     `json:"id"`
	Label   string     `json:"label"`
	Icon    ActionIcon `json:"icon"`
	Loading bool       `json:"loading"`
}

// ToggleNode is an on/off setting.
type ToggleNode struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value bool   `json:"value"`
}

// IntegerNode is a number in a range.
type IntegerNode struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value int64  `json:"value"`
	Min   int64  `json:"min"`
	Max   int64  `json:"max"`
}

// SelectNode is one choice out of a list the plugin publishes.
type SelectNode struct {
	Key     string         `json:"key"`
	Label   string         `json:"label"`
	Value   string         `json:"value"`
	Options []SelectOption `json:"options"`
	Preview bool           `json:"preview"`
}

func (TextNode) nodeType() string     { return "text" }
func (IconTextNode) nodeType() string { return "icon_text" }
func (ButtonNode) nodeType() string   { return "button" }
func (ToggleNode) nodeType() string   { return "toggle" }
func (IntegerNode) nodeType() string  { return "integer" }
func (SelectNode) nodeType() string   { return "select" }

// PluginView is what a plugin shows next to the pet or in settings.
type PluginView struct {
	Anchor Anchor
	Nodes  []Node
}

// PluginError is a user-facing failure a plugin reports.
type PluginError struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

// PluginOutput is what every successful response carries.
type PluginOutput struct {
	Model    PluginView    `json:"model"`
	Settings PluginView    `json:"settings"`
	Config   Configuration `json:"config"`
	State    Bytes         `json:"state"`
	Errors   []PluginError `json:"errors"`
}

// HostMessage is a message the host sends. The concrete types are
// Handshake, Start, Tick, InputEvents, InputActivityMessage, Action,
// Preview, Configure, Locale, Reset, Pause, Resume and Stop.
type HostMessage interface {
	messageType() string
}

// Handshake opens the session.
type Handshake struct {
	ProtocolVersion uint32 `json:"protocol_version"`
	ID              string `json:"id"`
}

// Start starts the plugin with its saved configuration and state.
type Start struct {
	Config Configuration `json:"config"`
	State  Bytes         `json:"state"`
}

// Tick is a periodic time step.
type Tick struct {
	ElapsedMS uint64 `json:"elapsed_ms"`
}

// InputEvents carries ordered input edges.
type InputEvents struct {
	Events   []InputEvent `json:"events"`
	Overflow uint64       `json:"overflow"`
}

// InputActivityMessage carries anonymous input counters.
type InputActivityMessage struct {
	ElapsedMS uint64        `json:"elapsed_ms"`
	Activity  InputActivity `json:"activity"`
}

// Action reports a press of a plugin's button.
type Action struct {
	ID string `json:"id"`
}

// Preview asks the plugin to preview a select option.
type Preview struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Configure reports changed configuration.
type Configure struct {
	Config Configuration `json:"config"`
}

// Locale names the resolved locale tag.
type Locale struct {
	Locale string `json:"locale"`
}

// Reset asks the plugin to reset its state.
type Reset struct{}

// Pause tells the plugin the host paused it.
type Pause struct{}

// Resume tells the plugin the host resumed it.
type Resume struct{}

// Stop asks the plugin to answer, then exit.
type Stop struct{}

func (Handshake) messageType() string            { return "handshake" }
func (Start) messageType() string                { return "start" }
func (Tick) messageType() string                 { return "tick" }
func (InputEvents) messageType() string          { return "input_events" }
func (InputActivityMessage) messageType() string { return "input_activity" }
func (Action) messageType() string               { return "action" }
func (Preview) messageType() string              { return "preview" }
func (Configure) messageType() string            { return "configure" }
func (Locale) messageType() string               { return "locale" }
func (Reset) messageType() string                { return "reset" }
func (Pause) messageType() string                { return "pause" }
func (Resume) messageType() string               { return "resume" }
func (Stop) messageType() string                 { return "stop" }

// MessageType returns the wire tag of a host message, such as "tick".
func MessageType(m HostMessage) string { return m.messageType() }

// Request is a host message with its sequence number.
type Request struct {
	Sequence uint64
	Message  HostMessage
}

// Response answers one request: an output, or an error string.
type Response struct {
	Sequence uint64
	Output   PluginOutput
	Err      string
	Failed   bool
}
