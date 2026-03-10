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

const (
	LineChartXAxisModeStretch = "stretch"
	LineChartXAxisModeFixed   = "fixed"
)

type LineChartApp struct {
	title        string
	maxSamples   int
	minValue     float64
	maxValue     float64
	unit         string
	xAxisMode    string
	xAxisWindow  int
	totalSamples int
	seriesOrder  []string
	series       map[string]*lineSeriesState
	thresholds   []schema.LineChartThreshold
	lastDocument schema.Document
}

type lineSeriesState struct {
	name    string
	colour  string
	history *HistoryBuffer
}

func NewLineChartApp(title string, maxSamples int) *LineChartApp {
	if title == "" {
		title = "Stargrace Line Chart"
	}
	if maxSamples <= 1 {
		maxSamples = defaultLineChartCapacity
	}

	app := &LineChartApp{
		title:       title,
		maxSamples:  maxSamples,
		minValue:    lineChartMinValue,
		maxValue:    lineChartMaxValue,
		unit:        defaultLineChartUnit,
		xAxisMode:   LineChartXAxisModeStretch,
		xAxisWindow: maxSamples,
		series:      make(map[string]*lineSeriesState),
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

func (a *LineChartApp) SetXAxisMode(mode string) {
	switch normaliseLineChartXAxisMode(mode) {
	case LineChartXAxisModeFixed:
		a.xAxisMode = LineChartXAxisModeFixed
	default:
		a.xAxisMode = LineChartXAxisModeStretch
	}
}

func (a *LineChartApp) XAxisMode() string {
	return a.xAxisMode
}

func (a *LineChartApp) SetXAxisWindow(window int) {
	if window <= 1 {
		return
	}
	a.xAxisWindow = window
}

func (a *LineChartApp) XAxisWindow() int {
	if a.xAxisWindow <= 1 {
		return a.maxSamples
	}
	return a.xAxisWindow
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
		state.history.Push(clamped)
	}
	a.totalSamples++
}

func (a *LineChartApp) Samples() []float64 {
	primary := a.ensureSeries(primarySeriesKey)
	return primary.history.Values()
}

func (a *LineChartApp) RenderDocument() schema.Document {
	document := a.buildDocument()
	a.lastDocument = cloneDocument(document)
	return document
}

func (a *LineChartApp) buildDocument() schema.Document {
	chart := ui.LineChartWithSeries(a.snapshotSeries()).
		ID("line_chart").
		ChartRange(a.minValue, a.maxValue).
		ChartUnit(a.unit).
		ChartThresholds(a.thresholds).
		ChartXAxisMode(a.XAxisMode()).
		ChartXAxisWindow(a.XAxisWindow())

	return ui.Document(
		ui.VStack(
			ui.Text(a.title).ID("title").Font("bold").Size(22),
			ui.Text(a.renderSubtitle()).ID("chart_subtitle").Colour("secondary").Size(13),
			chart.Padding(6),
			ui.Text(a.renderLatestSummary()).ID("chart_latest").Colour("secondary").Size(12),
		).ID("root").Spacing(12).Padding(8),
	)
}

func (a *LineChartApp) RenderPatchDocument() schema.PatchDocument {
	nextDocument := a.buildDocument()
	patch := BuildPatchDocument(a.lastDocument, nextDocument)
	a.lastDocument = cloneDocument(nextDocument)
	return patch
}

func (a *LineChartApp) renderLatestSummary() string {
	parts := make([]string, 0, len(a.seriesOrder))
	for _, key := range a.seriesOrder {
		state := a.series[key]
		if state == nil || state.history.Len() == 0 {
			continue
		}
		latest, _ := state.history.Last()
		parts = append(parts, fmt.Sprintf("%s %s", state.name, FormatValueWithUnit(latest, a.unit)))
	}

	latestText := "データ待機中"
	if len(parts) > 0 {
		latestText = strings.Join(parts, " / ")
	}

	return fmt.Sprintf("最新値: %s / サンプル数: %d", latestText, a.totalSamples)
}

func (a *LineChartApp) renderSubtitle() string {
	modeLabel := "横軸伸長"
	if a.XAxisMode() == LineChartXAxisModeFixed {
		modeLabel = "横軸固定"
	}
	return fmt.Sprintf("毎秒ランダム値を更新中 (CPU / Memory) / %s", modeLabel)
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
			Values: state.history.Values(),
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
		name:    trimmedName,
		colour:  strings.TrimSpace(colour),
		history: NewHistoryBuffer(a.maxSamples),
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

func normaliseLineChartXAxisMode(mode string) string {
	trimmed := strings.ToLower(strings.TrimSpace(mode))
	switch trimmed {
	case LineChartXAxisModeFixed:
		return LineChartXAxisModeFixed
	default:
		return LineChartXAxisModeStretch
	}
}
