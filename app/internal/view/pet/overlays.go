package pet

import (
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// PluginView is a plugin's view model, as the protocol defines it.
type PluginView = protocol.PluginView

func (p *Pet) bubble(c *ui.Context, pl placement) {
	p.extraRegions = p.extraRegions[:0]
	b := p.snap.Bubble
	if b.Kind == behavior.NoBubble && !p.editing {
		return
	}
	text := b.Text
	if p.opts.BubbleText != nil {
		text = p.opts.BubbleText(b)
	}
	fill, ink := bubbleColors(b.Kind)
	at := p.m.fx.bubble
	cx, top := pl.at(bubbleFoot.x+at.x, bubbleFoot.y+at.y)
	lift := float32(0)
	if p.snap.Action == behavior.Jump {
		d := jumpTime(p.last.Sub(p.snap.ActionSince), p.snap.ActionRuns, p.opts.Tuning)
		_, by := jumpOffset(d)
		lift = float32(by)
	}
	alpha := float32(1)
	if d := p.last.Sub(p.m.bubbleSince); d < bubblePopIn {
		alpha = float32(math.Floor(float64(d)/float64(bubblePopIn)*2) / 2)
	}
	box := ui.Column(c.Key("bubble")).Absolute().Left(cx - 110).Width(220).Bottom(float32(pl.layoutH()) - top + 4 - lift).
		AlignItems(ui.Center).Opacity(alpha)
	box.Children(func() {
		card := ui.Box(c).Padding(6, 8).Radius(0).Background(fill).Border(1, bubbleEdge).MaxWidth(220)
		card.Children(func() {
			if p.editing {
				in := ui.TextInput(c.Key("fixed"), &p.draft).Width(200).Label("Fixed message")
				if in.Submitted() {
					p.editing = false
					if p.opts.EditFixedMessage != nil {
						p.opts.EditFixedMessage(p.draft)
					}
				}
				return
			}
			ui.Text(c, text).FontSize(13).Bold().TextColor(ink)
		})
		if b.Kind == behavior.BubbleFixed && card.DoubleClicked() {
			p.editing, p.draft = true, b.Text
		}
		ui.Box(c).Size(9, 7).Draw(func(pt *ui.Painter, r ui.Rect) {
			var tail ui.Path
			tail.MoveTo(r.X, r.Y-1)
			tail.LineTo(r.X+r.W, r.Y-1)
			tail.LineTo(r.X+r.W/2, r.Y+r.H-1)
			tail.Close()
			pt.FillPath(&tail, bubbleEdge)
			var inner ui.Path
			inner.MoveTo(r.X+1, r.Y-1)
			inner.LineTo(r.X+r.W-1, r.Y-1)
			inner.LineTo(r.X+r.W/2, r.Y+r.H-3)
			inner.Close()
			pt.FillPath(&inner, fill)
		})
	})
	r := box.Bounds()
	if r.W > 0 {
		p.extraRegions = append(p.extraRegions, mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)})
	}
}

var (
	bubbleEdge  = ui.RGBA(0, 0, 0, 1)
	bubbleWhite = ui.RGBA(255, 255, 255, 1)
	bubbleRed   = ui.Hex("#E33B3B")
	bubbleGreen = ui.Hex("#23A35B")
	bubbleInk   = ui.Hex("#111111")
)

func bubbleColors(k behavior.BubbleKind) (fill, ink ui.Color) {
	switch k {
	case behavior.BubbleDone:
		return bubbleGreen, bubbleWhite
	case behavior.BubbleNeedsYou, behavior.BubbleReminder, behavior.BubbleBreakOver:
		return bubbleRed, bubbleWhite
	case behavior.BubbleFocusOver:
		return bubbleWhite, ui.Hex("#0D3D22")
	}
	return bubbleWhite, bubbleInk
}

func (p *Pet) extras(c *ui.Context, pl placement) {
	t := c.Theme()
	if p.name != "" {
		x, y := pl.at(boxW/2, boxH+1)
		ui.Column(c.Key("name")).Absolute().Left(x - 80).Width(160).Top(y).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Padding(2, 8).Radius(8).Background(t.Surface).Children(func() {
				ui.Text(c, p.name).FontSize(11).TextColor(t.TextMuted)
			})
		})
	}
	if p.reminderButton && p.opts.OpenReminders != nil {
		x, y := pl.at(boxW+2, boxH-9)
		btn := ui.Button(c.Key("reminders"), "⏰").Label("Reminders").Absolute().Left(x).Top(y)
		if btn.Clicked() {
			p.opts.OpenReminders()
		}
		if r := btn.Bounds(); r.W > 0 {
			p.extraRegions = append(p.extraRegions, mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)})
		}
	}
}

func (p *Pet) badgeViews(c *ui.Context, pl placement) {
	for _, badge := range p.badges {
		v := badge.View
		if len(v.Nodes) == 0 {
			continue
		}
		col := ui.Column(c.Key(badge.Plugin)).Absolute().Gap(4)
		x0, y0 := pl.at(-2, 4)
		x1, y1 := pl.at(boxW+2, boxH+2)
		switch v.Anchor {
		case protocol.AnchorTopLeft:
			col.Right(float32(pl.layoutW()) - x0).Bottom(float32(pl.layoutH()) - y0 - 60)
		case protocol.AnchorBottomLeft:
			col.Right(float32(pl.layoutW()) - x0).Top(y1 - 40)
		case protocol.AnchorBottomRight:
			col.Left(x1).Top(y1 - 40)
		default:
			col.Left(x1).Bottom(float32(pl.layoutH()) - y0 - 60)
		}
		col.Children(func() {
			for i, n := range v.Nodes {
				p.node(c.Key(i), badge.Plugin, n)
			}
		})
		r := col.Bounds()
		if r.W > 0 {
			p.extraRegions = append(p.extraRegions, mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)})
		}
	}
}

func (p *Pet) node(c *ui.Context, plugin string, n protocol.Node) {
	t := c.Theme()
	chip := func(text string) {
		ui.Box(c).Padding(3, 8).Radius(10).Background(t.Surface).Children(func() {
			ui.Text(c, text).FontSize(11)
		})
	}
	switch x := n.(type) {
	case protocol.TextNode:
		chip(x.Text)
	case protocol.IconTextNode:
		ui.Row(c).Gap(4).Padding(3, 8).Radius(10).Background(t.Surface).Children(func() {
			if x.Icon.IsBadge {
				ui.Text(c, x.Icon.Badge).FontSize(10).Bold()
			} else if bmp := iconBitmap(x.Icon.RGBA); bmp != nil {
				ui.Image(c, bmp).Size(16, 16)
			}
			ui.Text(c, x.Text).FontSize(11)
		})
	case protocol.ButtonNode:
		label := actionGlyph(x.Icon) + " " + x.Label
		if ui.Button(c, label).Disabled(x.Loading).Label(x.Label).Clicked() && p.opts.PluginAction != nil {
			p.opts.PluginAction(plugin, x.ID)
		}
	}
}

func actionGlyph(a protocol.ActionIcon) string {
	switch a {
	case protocol.ActionPlay:
		return "▶"
	case protocol.ActionPause:
		return "⏸"
	case protocol.ActionRestart:
		return "↻"
	case protocol.ActionVolume:
		return "🔊"
	}
	return ""
}
