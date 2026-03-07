package ui

import (
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestDocumentBuildsTree(t *testing.T) {
	root := VStack(
		Text("title").ID("title"),
		HStack(
			Button("primary").Action("primary_tap"),
			Button("secondary").Action("secondary_tap"),
		).Spacing(12),
	).ID("root").Spacing(16)

	document := Document(root)
	if document.Type != schema.MessageTypeRender {
		t.Fatalf("unexpected message type: %s", document.Type)
	}

	if document.Root == nil {
		t.Fatal("root should not be nil")
	}

	if document.Root.Kind != schema.ComponentVStack {
		t.Fatalf("unexpected root kind: %s", document.Root.Kind)
	}

	if len(document.Root.Children) != 2 {
		t.Fatalf("unexpected child length: %d", len(document.Root.Children))
	}

	actionRow := document.Root.Children[1]
	if actionRow.Kind != schema.ComponentHStack {
		t.Fatalf("unexpected second child kind: %s", actionRow.Kind)
	}

	if actionRow.Spacing == nil || *actionRow.Spacing != 12 {
		t.Fatalf("unexpected hstack spacing: %+v", actionRow.Spacing)
	}
}

func TestChildIgnoresNilEntries(t *testing.T) {
	root := VStack(nil, Text("safe"))
	if root == nil || root.node == nil {
		t.Fatal("root should not be nil")
	}

	if len(root.node.Children) != 1 {
		t.Fatalf("unexpected child length: %d", len(root.node.Children))
	}
}

func TestTextFieldCarriesPlaceholderAndValue(t *testing.T) {
	field := TextField("hello").Placeholder("input").Action("submit_note")
	if field == nil || field.node == nil {
		t.Fatal("field should not be nil")
	}

	if field.node.Kind != schema.ComponentInput {
		t.Fatalf("unexpected kind: %s", field.node.Kind)
	}

	if field.node.Placeholder != "input" {
		t.Fatalf("unexpected placeholder: %s", field.node.Placeholder)
	}

	if field.node.Value != "hello" {
		t.Fatalf("unexpected value: %s", field.node.Value)
	}

	if field.node.Action != "submit_note" {
		t.Fatalf("unexpected action: %s", field.node.Action)
	}
}

func TestLineChartCarriesValues(t *testing.T) {
	chart := LineChart([]float64{10, 30, 20, 60})
	if chart == nil || chart.node == nil {
		t.Fatal("chart should not be nil")
	}

	if chart.node.Kind != schema.ComponentLine {
		t.Fatalf("unexpected kind: %s", chart.node.Kind)
	}

	if len(chart.node.Values) != 4 {
		t.Fatalf("unexpected values length: %d", len(chart.node.Values))
	}

	if chart.node.Values[3] != 60 {
		t.Fatalf("unexpected last value: %v", chart.node.Values[3])
	}
}

func TestLineChartWithSeriesCarriesExtendedFields(t *testing.T) {
	chart := LineChartWithSeries([]schema.LineChartSeries{
		{Name: "CPU", Values: []float64{40, 60}, Colour: "green"},
		{Name: "Memory", Values: []float64{55, 58}, Colour: "blue"},
	}).ChartRange(0, 100).ChartUnit("%").ChartThresholds([]schema.LineChartThreshold{
		{Value: 80, Label: "High", Colour: "orange"},
	})

	if chart == nil || chart.node == nil {
		t.Fatal("chart should not be nil")
	}

	if chart.node.Min == nil || *chart.node.Min != 0 {
		t.Fatalf("unexpected min: %+v", chart.node.Min)
	}

	if chart.node.Max == nil || *chart.node.Max != 100 {
		t.Fatalf("unexpected max: %+v", chart.node.Max)
	}

	if chart.node.Unit != "%" {
		t.Fatalf("unexpected unit: %s", chart.node.Unit)
	}

	if len(chart.node.Series) != 2 {
		t.Fatalf("unexpected series length: %d", len(chart.node.Series))
	}

	if len(chart.node.Thresholds) != 1 {
		t.Fatalf("unexpected thresholds length: %d", len(chart.node.Thresholds))
	}

	if len(chart.node.Values) != 2 || chart.node.Values[1] != 60 {
		t.Fatalf("unexpected fallback values: %+v", chart.node.Values)
	}
}

func TestChartSeriesCopiesValues(t *testing.T) {
	series := []schema.LineChartSeries{
		{Name: "CPU", Values: []float64{10, 20}, Colour: "green"},
	}

	chart := LineChartWithSeries(series)
	series[0].Values[0] = 99

	if chart.node.Series[0].Values[0] != 10 {
		t.Fatalf("series should be copied: %+v", chart.node.Series[0].Values)
	}
}

func TestNodeStyleProperties(t *testing.T) {
	label := Text("styled").
		Padding(12).
		Alignment("centre").
		Font("bold").
		Colour("blue").
		Size(18)

	if label == nil || label.node == nil {
		t.Fatal("label should not be nil")
	}

	if label.node.Padding == nil || *label.node.Padding != 12 {
		t.Fatalf("unexpected padding: %+v", label.node.Padding)
	}

	if label.node.Alignment != "centre" {
		t.Fatalf("unexpected alignment: %s", label.node.Alignment)
	}

	if label.node.Font != "bold" {
		t.Fatalf("unexpected font: %s", label.node.Font)
	}

	if label.node.Colour != "blue" {
		t.Fatalf("unexpected colour: %s", label.node.Colour)
	}

	if label.node.Size == nil || *label.node.Size != 18 {
		t.Fatalf("unexpected size: %+v", label.node.Size)
	}
}
