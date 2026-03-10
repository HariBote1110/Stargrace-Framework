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

	chart := findNodeByID(document.Root, "tm_cpu_chart")
	if chart == nil {
		t.Fatal("tm_cpu_chart should exist")
	}
	if chart.Kind != schema.ComponentLine {
		t.Fatalf("unexpected chart kind: %s", chart.Kind)
	}
	if chart.ChartXAxisMode != LineChartXAxisModeFixed {
		t.Fatalf("unexpected x axis mode: %s", chart.ChartXAxisMode)
	}
	if chart.ChartXAxisWindow == nil || *chart.ChartXAxisWindow != 30 {
		t.Fatalf("unexpected x axis window: %+v", chart.ChartXAxisWindow)
	}

	sidebarCPU := findNodeByID(document.Root, "tm_sidebar_cpu")
	if sidebarCPU == nil {
		t.Fatal("tm_sidebar_cpu should exist")
	}
	if sidebarCPU.Text == "" {
		t.Fatal("sidebar cpu text should not be empty")
	}
}

func TestTaskManagerAppRenderPatchDocument(t *testing.T) {
	app := NewTaskManagerApp("task manager", 20)
	random := rand.New(rand.NewSource(11))
	app.Update(random)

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

	if !seen["tm_cpu_chart"] || !seen["tm_sidebar"] || !seen["tm_cpu_stats"] {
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
