package runtime

import (
	"fmt"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
)

const (
	ActionIncrement = "increment"
	ActionDecrement = "decrement"
	ActionReset     = "reset"
)

type CounterApp struct {
	title   string
	counter int
}

func NewCounterApp(title string) *CounterApp {
	if title == "" {
		title = "Stargrace Counter"
	}

	return &CounterApp{
		title: title,
	}
}

func (a *CounterApp) ApplyAction(action string) bool {
	switch action {
	case ActionIncrement:
		a.counter++
		return true
	case ActionDecrement:
		a.counter--
		return true
	case ActionReset:
		a.counter = 0
		return true
	default:
		return false
	}
}

func (a *CounterApp) Count() int {
	return a.counter
}

func (a *CounterApp) RenderDocument() schema.Document {
	return ui.Document(
		ui.VStack(
			ui.Text(a.title).ID("title"),
			ui.Text(fmt.Sprintf("Count: %d", a.counter)).ID("count"),
			ui.HStack(
				ui.Button("+1").Action(ActionIncrement),
				ui.Button("-1").Action(ActionDecrement),
				ui.Button("Reset").Action(ActionReset),
			).ID("actions").Spacing(12),
		).ID("root").Spacing(16),
	)
}
