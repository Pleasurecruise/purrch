// Counter is Purrch's example plugin: it counts key presses since it was
// last reset and shows the count next to the cat.
package main

import (
	"encoding/binary"
	"fmt"
	"log"

	"github.com/Pleasurecruise/purrch/sdk/plugin"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

type counter struct {
	keys    uint64
	lastRaw uint64
	seen    bool
	locale  string
}

func (*counter) ID() string { return "com.purrch.counter" }

func (c *counter) Handle(msg protocol.HostMessage) (protocol.PluginOutput, error) {
	switch m := msg.(type) {
	case protocol.Start:
		if len(m.State) == 8 {
			c.keys = binary.LittleEndian.Uint64(m.State)
		}
	case protocol.InputActivityMessage:
		if c.seen && m.Activity.KeyboardDown >= c.lastRaw {
			c.keys += m.Activity.KeyboardDown - c.lastRaw
		}
		c.lastRaw, c.seen = m.Activity.KeyboardDown, true
	case protocol.Action:
		if m.ID == "reset" {
			c.keys = 0
		}
	case protocol.Reset:
		c.keys = 0
	case protocol.Locale:
		c.locale = m.Locale
	}
	return c.output(), nil
}

func (c *counter) output() protocol.PluginOutput {
	text, reset := fmt.Sprintf("%d keys", c.keys), "Reset"
	if c.locale == protocol.ChineseLocale {
		text, reset = fmt.Sprintf("%d 次按键", c.keys), "重置"
	}
	return protocol.PluginOutput{
		Model: protocol.PluginView{Anchor: protocol.AnchorTopRight, Nodes: []protocol.Node{
			protocol.TextNode{Text: text},
			protocol.ButtonNode{ID: "reset", Label: reset, Icon: protocol.ActionRestart},
		}},
		State: binary.LittleEndian.AppendUint64(nil, c.keys),
	}
}

func main() {
	if err := plugin.Run(&counter{}); err != nil {
		log.Fatal(err)
	}
}
