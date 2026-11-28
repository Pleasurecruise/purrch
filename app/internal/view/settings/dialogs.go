package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/store"
	"github.com/Pleasurecruise/purrch/app/locales"
)

// Prompt asks for one line of text: a name, the fixed message.
type Prompt struct {
	Label  string
	Hint   string
	Value  string
	Limit  int
	Save   func(string)
	Cancel func()
}

// Build draws the prompt.
func (p *Prompt) Build(c *ui.Context) {
	ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
		in := ui.TextInput(c.Key("value"), &p.Value).Label(p.Label).Placeholder(p.Hint)
		if p.Limit > 0 {
			if r := []rune(p.Value); len(r) > p.Limit {
				p.Value = string(r[:p.Limit])
			}
		}
		ui.Row(c).Gap(8).Children(func() {
			ui.Spacer(c)
			if ui.Button(c, locales.Cancel()).Clicked() {
				p.Cancel()
			}
			if ui.PrimaryButton(c, locales.Save()).Clicked() || in.Submitted() {
				p.Save(p.Value)
			}
		})
	})
}

// Reminders edits the reminder list.
type Reminders struct {
	List    []store.Reminder
	Changed func([]store.Reminder)
	next    int
}

var actionNames = []string{"drink", "stretch", "jump"}

func actionLabel(a string) string {
	switch a {
	case "stretch":
		return locales.ActionStretch()
	case "jump":
		return locales.ActionJump()
	}
	return locales.ActionDrink()
}

// Build draws the list.
func (r *Reminders) Build(c *ui.Context) {
	changed := false
	removed := -1
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			for i := range r.List {
				rem := &r.List[i]
				ui.Column(c.Key(rem.ID)).Gap(6).Padding(10).Radius(8).Background(c.Theme().Surface).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						changed = ui.Switch(c, &rem.On).Label(locales.Enabled()).Changed() || changed
						changed = ui.TextInput(c.Key("msg"), &rem.Message).Label(locales.Message()).Grow(1).Changed() || changed
						if ui.Button(c, locales.Delete()).Clicked() {
							removed = i
						}
					})
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						labels := []string{locales.ActionDrink(), locales.ActionStretch(), locales.ActionJump()}
						current := actionLabel(rem.Action)
						chosen := current
						ui.Select(c.Key("action"), &chosen, labels).Label(locales.Action())
						if chosen != current {
							for j, l := range labels {
								if l == chosen {
									rem.Action, changed = actionNames[j], true
								}
							}
						}
						every := strconv.Itoa(rem.Every)
						if rem.Every == 0 {
							every = ""
						}
						if ui.TextInput(c.Key("every"), &every).Label(locales.EveryMinutes()).Placeholder(locales.EveryMinutes()).Width(120).Changed() {
							n, _ := strconv.Atoi(every)
							rem.Every, changed = max(0, n), true
						}
						if ui.TextInput(c.Key("at"), &rem.At).Label(locales.AtTime()).Placeholder("12:30").Width(120).Changed() {
							changed = true
						}
					})
				})
			}
			if ui.PrimaryButton(c, locales.AddReminder()).Clicked() {
				r.next++
				r.List = append(r.List, store.Reminder{
					ID: "r" + strconv.Itoa(len(r.List)) + "-" + strconv.Itoa(r.next), Action: "drink", Every: 60, On: true,
				})
				changed = true
			}
		})
	})
	if removed >= 0 {
		r.List = append(r.List[:removed], r.List[removed+1:]...)
		changed = true
	}
	if changed && r.Changed != nil {
		r.Changed(append([]store.Reminder(nil), r.List...))
	}
}
