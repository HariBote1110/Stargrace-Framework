package ui

import (
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestMetricCardBuildsStyledVStack(t *testing.T) {
	card := MetricCard(MetricCardData{
		Title:       "CPU",
		Value:       "42",
		Unit:        "%",
		SubValue:    "vs last minute +3%",
		ValueColour: "orange",
	})
	if card == nil || card.node == nil {
		t.Fatal("card should not be nil")
	}

	if card.node.Kind != schema.ComponentVStack {
		t.Fatalf("unexpected card kind: %s", card.node.Kind)
	}
	if card.node.Padding == nil || *card.node.Padding != 12 {
		t.Fatalf("unexpected card padding: %+v", card.node.Padding)
	}
	if len(card.node.Children) != 3 {
		t.Fatalf("unexpected children length: %d", len(card.node.Children))
	}
}

func TestKeyValueListBuildsListRows(t *testing.T) {
	list := KeyValueList([]KeyValueItem{
		{Key: "Uptime", Value: "12h 24m"},
		{Key: "Alerts", Value: "2", ValueColour: "orange"},
	})
	if list == nil || list.node == nil {
		t.Fatal("list should not be nil")
	}
	if list.node.Kind != schema.ComponentList {
		t.Fatalf("unexpected kind: %s", list.node.Kind)
	}
	if len(list.node.Children) != 2 {
		t.Fatalf("unexpected rows length: %d", len(list.node.Children))
	}
}

func TestProcessListBuildsHeaderAndRows(t *testing.T) {
	processes := ProcessList([]ProcessItem{
		{Name: "WindowServer", CPU: "18.2%", Memory: "422MB", Status: "running", StatusColour: "green"},
	})
	if processes == nil || processes.node == nil {
		t.Fatal("processes should not be nil")
	}
	if processes.node.Kind != schema.ComponentList {
		t.Fatalf("unexpected kind: %s", processes.node.Kind)
	}
	if len(processes.node.Children) != 2 {
		t.Fatalf("unexpected rows length: %d", len(processes.node.Children))
	}
}
