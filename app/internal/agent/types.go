// Package agent receives AI coding agent hooks on a local HTTP server,
// watches their session logs, and turns both into Events. It never reads or
// stores conversation content.
package agent

import "encoding/json"

// State is what an agent is doing, as docs/BEHAVIORS.md maps hook events.
type State string

// The agent states.
const (
	StateIdle         State = "idle"
	StateThinking     State = "thinking"
	StateWorking      State = "working"
	StateNotification State = "notification"
	StateComplete     State = "complete"
	StateError        State = "error"
)

// Event is one change of an agent's state.
type Event struct {
	Agent   string
	Session string
	Name    string
	State   State
}

// ConfigFile is an agent's config file that holds hooks.
type ConfigFile struct {
	Agent  string
	Path   string
	Events []string
}

type hookGroup struct {
	Hooks   []hookEntry `json:"hooks"`
	Matcher string      `json:"matcher"`
}

type hookEntry struct {
	Command string `json:"command"`
	Timeout int    `json:"timeout"`
	Type    string `json:"type"`
}

type hookPayload struct {
	SessionID        string `json:"session_id"`
	HookEventName    string `json:"hook_event_name"`
	CWD              string `json:"cwd"`
	NotificationType string `json:"notification_type"`
}

type claudeLine struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionId"`
	Message   struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type string `json:"type"`
		} `json:"content"`
	} `json:"message"`
}

// UnmarshalJSON tolerates a string content, which user prompts have.
func (c *claudeLine) UnmarshalJSON(b []byte) error {
	var raw struct {
		Type      string `json:"type"`
		SessionID string `json:"sessionId"`
		Message   struct {
			StopReason string          `json:"stop_reason"`
			Content    json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	c.Type, c.SessionID, c.Message.StopReason = raw.Type, raw.SessionID, raw.Message.StopReason
	if len(raw.Message.Content) > 0 && raw.Message.Content[0] == '[' {
		_ = json.Unmarshal(raw.Message.Content, &c.Message.Content)
	}
	return nil
}

type codexLine struct {
	Type    string `json:"type"`
	Payload struct {
		Type string `json:"type"`
	} `json:"payload"`
}
