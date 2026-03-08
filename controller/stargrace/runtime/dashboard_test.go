package runtime

import (
	"math/rand"
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestDashboardAppRenderDocument(t *testing.T) {
	app := NewDashboardApp("dashboard")
	document := app.RenderDocument()
	if document.Type != schema.MessageTypeRender {
		t.Fatalf("unexpected type: %s", document.Type)
	}
	if document.Root == nil {
		t.Fatal("root should not be nil")
	}

	metricCards := findNodeByID(document.Root, "metric_cards")
	if metricCards == nil {
		t.Fatal("metric_cards should exist")
	}
	if metricCards.Kind != schema.ComponentHStack {
		t.Fatalf("unexpected metric_cards kind: %s", metricCards.Kind)
	}
}

func TestDashboardAppRenderPatchDocument(t *testing.T) {
	app := NewDashboardApp("dashboard")
	patch := app.RenderPatchDocument()
	if patch.Type != schema.MessageTypePatch {
		t.Fatalf("unexpected patch type: %s", patch.Type)
	}
	if len(patch.Updates) < 3 {
		t.Fatalf("unexpected updates length: %d", len(patch.Updates))
	}

	seen := map[string]bool{}
	for _, update := range patch.Updates {
		seen[update.ID] = true
	}
	if !seen["metric_cards"] || !seen["dashboard_summary"] || !seen["process_list"] {
		t.Fatalf("required updates missing: %+v", seen)
	}
}

func TestDashboardAppUpdateChangesTick(t *testing.T) {
	app := NewDashboardApp("dashboard")
	random := rand.New(rand.NewSource(42))
	app.Update(random)
	app.Update(random)

	document := app.RenderDocument()
	summary := findNodeByID(document.Root, "dashboard_summary")
	if summary == nil {
		t.Fatal("dashboard_summary should exist")
	}
}

func TestProcessStatusColour(t *testing.T) {
	if got := processStatusColour("running"); got != "green" {
		t.Fatalf("unexpected colour: %s", got)
	}
	if got := processStatusColour("warning"); got != "orange" {
		t.Fatalf("unexpected colour: %s", got)
	}
	if got := processStatusColour("critical"); got != "red" {
		t.Fatalf("unexpected colour: %s", got)
	}
}
