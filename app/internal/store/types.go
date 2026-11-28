package store

import (
	"encoding/json"
	"time"
)

// Settings are what the user chose, in the settings window and the context
// menu.
type Settings struct {
	Style          string                 `json:"style"`
	Size           int                    `json:"size"`
	SoundOn        bool                   `json:"soundOn"`
	Volume         float64                `json:"volume"`
	Wander         bool                   `json:"wander"`
	NotifyInPeek   bool                   `json:"notifyInPeek"`
	StretchEvery   int                    `json:"stretchEvery"`
	UserName       string                 `json:"userName,omitempty"`
	CatName        string                 `json:"catName,omitempty"`
	ShowCatName    bool                   `json:"showCatName"`
	FixedMessage   string                 `json:"fixedMessage,omitempty"`
	ReminderButton bool                   `json:"reminderButton"`
	Reminders      []Reminder             `json:"reminders,omitempty"`
	Pomodoro       PomodoroLengths        `json:"pomodoro"`
	Agents         map[string]bool        `json:"agents,omitempty"`
	Plugins        map[string]PluginState `json:"plugins,omitempty"`
}

// Reminder is one user reminder.
type Reminder struct {
	ID      string `json:"id"`
	Message string `json:"message"`
	Action  string `json:"action"`
	Every   int    `json:"every,omitempty"`
	At      string `json:"at,omitempty"`
	On      bool   `json:"on"`
}

// PomodoroLengths are the focus and break lengths, in minutes.
type PomodoroLengths struct {
	Focus int `json:"focus"`
	Break int `json:"break"`
}

// PluginState is what Purrch keeps for an installed plugin.
type PluginState struct {
	Enabled bool            `json:"enabled"`
	Config  json.RawMessage `json:"config,omitempty"`
	State   []byte          `json:"state,omitempty"`
}

// Defaults are the settings of a first launch.
func Defaults() Settings {
	return Settings{
		Style: "black", Size: 100, SoundOn: true, Volume: 0.6, Wander: true,
		Pomodoro: PomodoroLengths{Focus: 25, Break: 5},
		Agents:   map[string]bool{},
		Plugins:  map[string]PluginState{},
	}
}

// Sizes are the cat sizes the menu steps through, in px.
var Sizes = []int{60, 80, 100, 120, 140, 160, 200, 240}

// State is what Purrch remembers that the user didn't choose.
type State struct {
	FeetX  float64      `json:"feetX"`
	FeetY  float64      `json:"feetY"`
	Placed bool         `json:"placed"`
	Hooks  []HookRecord `json:"hooks,omitempty"`

	SkippedUpdate string `json:"skippedUpdate,omitempty"`
}

// HookRecord is one installed hook entry.
type HookRecord struct {
	Agent   string    `json:"agent"`
	File    string    `json:"file"`
	Events  []string  `json:"events"`
	Marker  int       `json:"marker"`
	Updated time.Time `json:"updated"`
}
