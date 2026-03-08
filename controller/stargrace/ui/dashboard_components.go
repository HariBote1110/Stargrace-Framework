package ui

import (
	"fmt"
	"strings"
)

type MetricCardData struct {
	Title       string
	Value       string
	Unit        string
	SubValue    string
	ValueColour string
}

type KeyValueItem struct {
	Key         string
	Value       string
	ValueColour string
}

type ProcessItem struct {
	Name         string
	CPU          string
	Memory       string
	Status       string
	StatusColour string
}

func MetricCard(data MetricCardData) *Element {
	displayValue := strings.TrimSpace(data.Value)
	unit := strings.TrimSpace(data.Unit)
	if unit != "" {
		displayValue += unit
	}

	valueColour := strings.TrimSpace(data.ValueColour)
	if valueColour == "" {
		valueColour = "primary"
	}

	children := []*Element{
		Text(strings.TrimSpace(data.Title)).Size(12).Colour("secondary"),
		Text(displayValue).Font("bold").Size(28).Colour(valueColour),
	}

	if subValue := strings.TrimSpace(data.SubValue); subValue != "" {
		children = append(children, Text(subValue).Size(12).Colour("secondary"))
	}

	return VStack(children...).Spacing(4).Padding(12).Alignment("leading")
}

func KeyValueList(items []KeyValueItem) *Element {
	rows := make([]*Element, 0, len(items))
	for _, item := range items {
		colour := strings.TrimSpace(item.ValueColour)
		if colour == "" {
			colour = "primary"
		}

		row := HStack(
			Text(strings.TrimSpace(item.Key)).Size(13).Colour("secondary"),
			Text(strings.TrimSpace(item.Value)).Size(14).Font("medium").Colour(colour).Alignment("trailing"),
		).Spacing(10)
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		rows = append(rows, Text("表示項目がありません").Size(12).Colour("secondary"))
	}

	return List(rows...).Padding(4)
}

func ProcessList(items []ProcessItem) *Element {
	header := HStack(
		Text("Process").Size(12).Colour("secondary"),
		Text("CPU").Size(12).Colour("secondary").Alignment("trailing"),
		Text("Memory").Size(12).Colour("secondary").Alignment("trailing"),
		Text("Status").Size(12).Colour("secondary").Alignment("trailing"),
	).Spacing(10)

	rows := make([]*Element, 0, len(items)+1)
	rows = append(rows, header)
	for _, item := range items {
		statusColour := strings.TrimSpace(item.StatusColour)
		if statusColour == "" {
			statusColour = "primary"
		}

		row := HStack(
			Text(strings.TrimSpace(item.Name)).Size(13),
			Text(strings.TrimSpace(item.CPU)).Size(13).Alignment("trailing"),
			Text(strings.TrimSpace(item.Memory)).Size(13).Alignment("trailing"),
			Text(strings.TrimSpace(item.Status)).Size(13).Font("medium").Colour(statusColour).Alignment("trailing"),
		).Spacing(10)
		rows = append(rows, row)
	}

	if len(items) == 0 {
		rows = append(rows, Text("プロセスがありません").Size(12).Colour("secondary"))
	}

	return List(rows...).Padding(4)
}

func FormatRate(value float64) string {
	return fmt.Sprintf("%.1f%%", value)
}
