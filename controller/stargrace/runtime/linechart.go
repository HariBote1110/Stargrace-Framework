package runtime

import (
	"fmt"
	"strings"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
)

const (
	defaultLineChartCapacity = 60
	lineChartMinValue        = 0.0
	lineChartMaxValue        = 100.0
	defaultLineChartUnit     = "%"
	primarySeriesKey         = "cpu"
	memorySeriesKey          = "memory"
)

type LineChartApp struct {
	title        string
	maxSamples   int
	minValue     float64
	maxValue     float64
	unit         string
	totalSamples int
	seriesOrder  []string
	series       map[string]*lineSeriesState
	thresholds   []schema.LineChartThreshold
}

type lineSeriesState struct {
	name   string
	colour string
	values []float64
}

func NewLineChartApp(title string, maxSamples int) *LineChartApp {
	if title == "" {
		title = "Stargrace Line Chart"
	}
	if maxSamples <= 1 {
		maxSamples = defaultLineChartCapacity
	}

	app := &LineChartApp{
		title:      title,
		maxSamples: maxSamples,
		minValue:   lineChartMinValue,
		maxValue:   lineChartMaxValue,
		unit:       defaultLineChartUnit,
		series:     make(map[string]*lineSeriesState),
		thresholds: []schema.LineChartThreshold{
			{Value: 80, Label: "High", Colour: "orange"},
			{Value: 95, Label: "Critical", Colour: "red"},
		},
	}
	app.registerSeries(primarySeriesKey, "CPU", "green")
	app.registerSeries(memorySeriesKey, "Memory", "blue")
	return app
}

func (a *LineChartApp) SetRange(min, max float64) {
	if max <= min {
		return
	}
	a.minValue = min
	a.maxValue = max
}

func (a *LineChartApp) SetUnit(unit string) {
	trimmed := strings.TrimSpace(unit)
	if trimmed == "" {
		return
	}
	a.unit = trimmed
}

func (a *LineChartApp) SetThresholds(thresholds []schema.LineChartThreshold) {
	if len(thresholds) == 0 {
		a.thresholds = nil
		return
	}

	copied := make([]schema.LineChartThreshold, 0, len(thresholds))
	for _, item := range thresholds {
		copied = append(copied, schema.LineChartThreshold{
			Value:  item.Value,
			Label:  item.Label,
			Colour: item.Colour,
		})
	}
	a.thresholds = copied
}

func (a *LineChartApp) PushSample(value float64) {
	a.PushSamples(map[string]float64{
		primarySeriesKey: value,
	})
}

func (a *LineChartApp) PushSeriesSample(seriesKey string, value float64) {
	trimmedKey := strings.TrimSpace(seriesKey)
	if trimmedKey == "" {
		return
	}
	a.PushSamples(map[string]float64{
		trimmedKey: value,
	})
}

func (a *LineChartApp) PushSamples(seriesValues map[string]float64) {
	if len(seriesValues) == 0 {
		return
	}

	for seriesKey, value := range seriesValues {
		state := a.ensureSeries(seriesKey)
		clamped := a.clampValue(value)
		state.values = append(state.values, clamped)
		if len(state.values) > a.maxSamples {
			state.values = state.values[len(state.values)-a.maxSamples:]
		}
	}
	a.totalSamples++
}

func (a *LineChartApp) Samples() []float64 {
	primary := a.ensureSeries(primarySeriesKey)
	return append([]float64(nil), primary.values...)
}

func (a *LineChartApp) RenderDocument() schema.Document {
	chart := ui.LineChartWithSeries(a.snapshotSeries()).
		ID("line_chart").
		ChartRange(a.minValue, a.maxValue).
		ChartUnit(a.unit).
		ChartThresholds(a.thresholds)

	return ui.Document(
		ui.VStack(
			ui.Text(a.title).ID("title").Font("bold").Size(22),
			ui.Text("毎秒ランダム値を更新中 (CPU / Memory)").ID("chart_subtitle").Colour("secondary").Size(13),
			chart.Padding(6),
			ui.Text(a.renderLatestSummary()).ID("chart_latest").Colour("secondary").Size(12),
		).ID("root").Spacing(12).Padding(8),
	)
}

func (a *LineChartApp) RenderPatchDocument() schema.PatchDocument {
	document := a.RenderDocument()
	updates := make([]schema.NodePatch, 0, 2)

	chartNode := findNodeByID(document.Root, "line_chart")
	if chartNode != nil {
		updates = append(updates, schema.NodePatch{
			ID:   "line_chart",
			Node: cloneNode(chartNode),
		})
	}

	latestNode := findNodeByID(document.Root, "chart_latest")
	if latestNode != nil {
		updates = append(updates, schema.NodePatch{
			ID:   "chart_latest",
			Node: cloneNode(latestNode),
		})
	}

	return schema.PatchDocument{
		Type:    schema.MessageTypePatch,
		Updates: updates,
	}
}

func (a *LineChartApp) renderLatestSummary() string {
	parts := make([]string, 0, len(a.seriesOrder))
	for _, key := range a.seriesOrder {
		state := a.series[key]
		if state == nil || len(state.values) == 0 {
			continue
		}
		latest := state.values[len(state.values)-1]
		parts = append(parts, fmt.Sprintf("%s %.0f%s", state.name, latest, a.unit))
	}

	latestText := "データ待機中"
	if len(parts) > 0 {
		latestText = strings.Join(parts, " / ")
	}

	return fmt.Sprintf("最新値: %s / サンプル数: %d", latestText, a.totalSamples)
}

func (a *LineChartApp) snapshotSeries() []schema.LineChartSeries {
	series := make([]schema.LineChartSeries, 0, len(a.seriesOrder))
	for _, key := range a.seriesOrder {
		state := a.series[key]
		if state == nil {
			continue
		}
		series = append(series, schema.LineChartSeries{
			Name:   state.name,
			Values: append([]float64(nil), state.values...),
			Colour: state.colour,
		})
	}
	return series
}

func (a *LineChartApp) registerSeries(seriesKey, name, colour string) {
	trimmedKey := strings.TrimSpace(seriesKey)
	if trimmedKey == "" {
		return
	}
	if _, exists := a.series[trimmedKey]; exists {
		return
	}

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		trimmedName = strings.ToUpper(trimmedKey)
	}

	a.seriesOrder = append(a.seriesOrder, trimmedKey)
	a.series[trimmedKey] = &lineSeriesState{
		name:   trimmedName,
		colour: strings.TrimSpace(colour),
		values: make([]float64, 0, a.maxSamples),
	}
}

func (a *LineChartApp) ensureSeries(seriesKey string) *lineSeriesState {
	trimmedKey := strings.TrimSpace(seriesKey)
	if trimmedKey == "" {
		trimmedKey = primarySeriesKey
	}

	if existing, ok := a.series[trimmedKey]; ok {
		return existing
	}

	a.registerSeries(trimmedKey, strings.ToUpper(trimmedKey), "")
	return a.series[trimmedKey]
}

func (a *LineChartApp) clampValue(value float64) float64 {
	if value < a.minValue {
		return a.minValue
	}
	if value > a.maxValue {
		return a.maxValue
	}
	return value
}

func findNodeByID(root *schema.Node, targetID string) *schema.Node {
	if root == nil || strings.TrimSpace(targetID) == "" {
		return nil
	}
	if root.ID == targetID {
		return root
	}

	for _, child := range root.Children {
		found := findNodeByID(child, targetID)
		if found != nil {
			return found
		}
	}

	return nil
}

func cloneNode(node *schema.Node) *schema.Node {
	if node == nil {
		return nil
	}

	cloned := &schema.Node{
		Kind:        node.Kind,
		ID:          node.ID,
		Text:        node.Text,
		Placeholder: node.Placeholder,
		Value:       node.Value,
		Values:      append([]float64(nil), node.Values...),
		Alignment:   node.Alignment,
		Font:        node.Font,
		Colour:      node.Colour,
		Unit:        node.Unit,
		Series:      append([]schema.LineChartSeries(nil), node.Series...),
		Thresholds:  append([]schema.LineChartThreshold(nil), node.Thresholds...),
		Action:      node.Action,
	}
	if node.Padding != nil {
		value := *node.Padding
		cloned.Padding = &value
	}
	if node.Size != nil {
		value := *node.Size
		cloned.Size = &value
	}
	if node.Min != nil {
		value := *node.Min
		cloned.Min = &value
	}
	if node.Max != nil {
		value := *node.Max
		cloned.Max = &value
	}
	if node.Spacing != nil {
		value := *node.Spacing
		cloned.Spacing = &value
	}
	if len(node.Series) > 0 {
		cloned.Series = make([]schema.LineChartSeries, 0, len(node.Series))
		for _, series := range node.Series {
			cloned.Series = append(cloned.Series, schema.LineChartSeries{
				Name:   series.Name,
				Values: append([]float64(nil), series.Values...),
				Colour: series.Colour,
			})
		}
	}
	if len(node.Thresholds) > 0 {
		cloned.Thresholds = make([]schema.LineChartThreshold, 0, len(node.Thresholds))
		for _, threshold := range node.Thresholds {
			cloned.Thresholds = append(cloned.Thresholds, schema.LineChartThreshold{
				Value:  threshold.Value,
				Label:  threshold.Label,
				Colour: threshold.Colour,
			})
		}
	}
	if len(node.Children) > 0 {
		cloned.Children = make([]*schema.Node, 0, len(node.Children))
		for _, child := range node.Children {
			cloned.Children = append(cloned.Children, cloneNode(child))
		}
	}

	return cloned
}
