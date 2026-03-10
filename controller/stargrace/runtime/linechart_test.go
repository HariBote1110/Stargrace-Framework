package runtime

import (
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestLineChartAppPushSampleKeepsLatestWindow(t *testing.T) {
	app := NewLineChartApp("chart", 3)
	app.PushSample(-5)
	app.PushSample(20)
	app.PushSample(130)
	app.PushSample(60)

	got := app.Samples()
	if len(got) != 3 {
		t.Fatalf("unexpected sample length: %d", len(got))
	}

	if got[0] != 20 || got[1] != 100 || got[2] != 60 {
		t.Fatalf("unexpected sample window: %+v", got)
	}
}

func TestLineChartAppRendersLineChartNode(t *testing.T) {
	app := NewLineChartApp("chart", 10)
	app.SetXAxisMode(LineChartXAxisModeFixed)
	app.SetXAxisWindow(20)
	app.PushSamples(map[string]float64{
		"cpu":    12,
		"memory": 44,
	})
	app.PushSamples(map[string]float64{
		"cpu":    88,
		"memory": 67,
	})

	document := app.RenderDocument()
	if document.Root == nil {
		t.Fatal("root should not be nil")
	}

	if document.Root.Padding == nil || *document.Root.Padding != 8 {
		t.Fatalf("unexpected root padding: %+v", document.Root.Padding)
	}

	var chartNodeFound bool
	var titleNodeFound bool
	for _, child := range document.Root.Children {
		if child.ID == "title" {
			titleNodeFound = true
			if child.Font != "bold" {
				t.Fatalf("unexpected title font: %s", child.Font)
			}
			if child.Size == nil || *child.Size != 22 {
				t.Fatalf("unexpected title size: %+v", child.Size)
			}
		}

		if child.ID != "line_chart" {
			continue
		}

		chartNodeFound = true
		if child.Kind != schema.ComponentLine {
			t.Fatalf("unexpected chart kind: %s", child.Kind)
		}

		if len(child.Values) != 2 {
			t.Fatalf("unexpected chart values length: %d", len(child.Values))
		}

		if child.Min == nil || *child.Min != 0 {
			t.Fatalf("unexpected min: %+v", child.Min)
		}

		if child.Max == nil || *child.Max != 100 {
			t.Fatalf("unexpected max: %+v", child.Max)
		}

		if child.Unit != "%" {
			t.Fatalf("unexpected unit: %s", child.Unit)
		}

		if len(child.Series) != 2 {
			t.Fatalf("unexpected series length: %d", len(child.Series))
		}

		if len(child.Thresholds) != 2 {
			t.Fatalf("unexpected thresholds length: %d", len(child.Thresholds))
		}

		if child.ChartXAxisMode != LineChartXAxisModeFixed {
			t.Fatalf("unexpected x axis mode: %s", child.ChartXAxisMode)
		}

		if child.ChartXAxisWindow == nil || *child.ChartXAxisWindow != 20 {
			t.Fatalf("unexpected x axis window: %+v", child.ChartXAxisWindow)
		}
	}

	if !chartNodeFound {
		t.Fatal("line_chart node not found")
	}

	if !titleNodeFound {
		t.Fatal("title node not found")
	}
}

func TestLineChartAppSetXAxisModeFallback(t *testing.T) {
	app := NewLineChartApp("chart", 8)

	if app.XAxisMode() != LineChartXAxisModeStretch {
		t.Fatalf("unexpected default x axis mode: %s", app.XAxisMode())
	}

	app.SetXAxisMode(LineChartXAxisModeFixed)
	if app.XAxisMode() != LineChartXAxisModeFixed {
		t.Fatalf("unexpected fixed x axis mode: %s", app.XAxisMode())
	}

	app.SetXAxisMode("unsupported")
	if app.XAxisMode() != LineChartXAxisModeStretch {
		t.Fatalf("unexpected fallback x axis mode: %s", app.XAxisMode())
	}
}

func TestLineChartAppCustomRangeAndUnit(t *testing.T) {
	app := NewLineChartApp("chart", 5)
	app.SetRange(10, 40)
	app.SetUnit("MB")
	app.PushSample(3)
	app.PushSample(47)

	got := app.Samples()
	if got[0] != 10 || got[1] != 40 {
		t.Fatalf("range clamp failed: %+v", got)
	}

	document := app.RenderDocument()
	if document.Root == nil || len(document.Root.Children) == 0 {
		t.Fatal("root should include children")
	}

	var chart *schema.Node
	for _, child := range document.Root.Children {
		if child.ID == "line_chart" {
			chart = child
			break
		}
	}
	if chart == nil {
		t.Fatal("line_chart node not found")
	}

	if chart.Min == nil || *chart.Min != 10 {
		t.Fatalf("unexpected min: %+v", chart.Min)
	}
	if chart.Max == nil || *chart.Max != 40 {
		t.Fatalf("unexpected max: %+v", chart.Max)
	}
	if chart.Unit != "MB" {
		t.Fatalf("unexpected unit: %s", chart.Unit)
	}
}

func TestLineChartAppRenderPatchDocument(t *testing.T) {
	app := NewLineChartApp("chart", 10)
	app.PushSamples(map[string]float64{
		"cpu":    48,
		"memory": 56,
	})

	patch := app.RenderPatchDocument()
	if patch.Type != schema.MessageTypePatch {
		t.Fatalf("unexpected patch type: %s", patch.Type)
	}
	if len(patch.Updates) < 2 {
		t.Fatalf("unexpected updates length: %d", len(patch.Updates))
	}

	seen := map[string]bool{}
	for _, update := range patch.Updates {
		seen[update.ID] = true
		if update.Node == nil {
			t.Fatalf("node should not be nil: id=%s", update.ID)
		}
	}

	if !seen["line_chart"] || !seen["chart_latest"] {
		t.Fatalf("unexpected update ids: %+v", seen)
	}
}
