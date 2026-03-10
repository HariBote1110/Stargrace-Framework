package runtime

import (
	"math/rand"
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestTaskManagerAppRenderDocument(t *testing.T) {
	app := NewTaskManagerApp("task manager", 30)
	random := rand.New(rand.NewSource(7))
	app.Update(random)
	app.Update(random)

	document := app.RenderDocument()
	if document.Type != schema.MessageTypeRender {
		t.Fatalf("unexpected type: %s", document.Type)
	}
	if document.Root == nil {
		t.Fatal("root should not be nil")
	}

	mainChart := findNodeByID(document.Root, "tm_main_chart")
	if mainChart == nil {
		t.Fatal("tm_main_chart should exist")
	}
	if mainChart.Kind != schema.ComponentLine {
		t.Fatalf("unexpected chart kind: %s", mainChart.Kind)
	}
	if mainChart.ChartXAxisMode != LineChartXAxisModeFixed {
		t.Fatalf("unexpected x axis mode: %s", mainChart.ChartXAxisMode)
	}
	if mainChart.ChartXAxisWindow == nil || *mainChart.ChartXAxisWindow != 30 {
		t.Fatalf("unexpected x axis window: %+v", mainChart.ChartXAxisWindow)
	}
	if mainChart.ChartHeight == nil || *mainChart.ChartHeight != defaultTaskManagerMainChartHeight {
		t.Fatalf("unexpected chart height: %+v", mainChart.ChartHeight)
	}

	miniChart := findNodeByID(document.Root, "tm_tab_chart_cpu")
	if miniChart == nil {
		t.Fatal("tm_tab_chart_cpu should exist")
	}
	if miniChart.ChartHeight == nil || *miniChart.ChartHeight != defaultTaskManagerMiniChartHeight {
		t.Fatalf("unexpected mini chart height: %+v", miniChart.ChartHeight)
	}
}

func TestTaskManagerAppApplyEventSwitchesMetric(t *testing.T) {
	app := NewTaskManagerApp("task manager", 20)

	if !app.ApplyEvent(schema.Event{Action: "task_select_memory"}) {
		t.Fatal("task_select_memory should be handled")
	}

	document := app.RenderDocument()
	mainTitle := findNodeByID(document.Root, "tm_main_title")
	if mainTitle == nil {
		t.Fatal("tm_main_title should exist")
	}
	if mainTitle.Text != "Memory" {
		t.Fatalf("unexpected main title: %s", mainTitle.Text)
	}

	if !app.ApplyEvent(schema.Event{Action: ActionTaskSelectMetric, Value: "disk"}) {
		t.Fatal("task_select_metric with disk should be handled")
	}
	document = app.RenderDocument()
	mainTitle = findNodeByID(document.Root, "tm_main_title")
	if mainTitle == nil || mainTitle.Text != "Disk" {
		t.Fatalf("unexpected main title after value switch: %+v", mainTitle)
	}
}

func TestTaskManagerAppRenderPatchDocument(t *testing.T) {
	app := NewTaskManagerApp("task manager", 20)
	random := rand.New(rand.NewSource(11))
	app.Update(random)
	_ = app.RenderDocument()

	if !app.ApplyEvent(schema.Event{Action: "task_select_ethernet"}) {
		t.Fatal("task_select_ethernet should be handled")
	}

	patch := app.RenderPatchDocument()
	if patch.Type != schema.MessageTypePatch {
		t.Fatalf("unexpected patch type: %s", patch.Type)
	}
	if len(patch.Updates) == 0 {
		t.Fatal("patch updates should not be empty")
	}

	seen := map[string]bool{}
	for _, update := range patch.Updates {
		seen[update.ID] = true
	}

	if !seen["tm_main_title"] || !seen["tm_main_chart"] || !seen["tm_tab_button_ethernet"] {
		t.Fatalf("required updates missing: %+v", seen)
	}
}

func TestFormatTaskManagerDuration(t *testing.T) {
	if got := formatTaskManagerDuration(3661); got != "01:01:01" {
		t.Fatalf("unexpected duration text: %s", got)
	}
	if got := formatTaskManagerDuration(-10); got != "00:00:00" {
		t.Fatalf("unexpected negative duration text: %s", got)
	}
}
