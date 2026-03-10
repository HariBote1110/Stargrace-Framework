package runtime

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
)

const (
	defaultTaskManagerChartWindow     = 60
	defaultTaskManagerMiniChartHeight = 72
	defaultTaskManagerMainChartHeight = 260
	ActionTaskSelectMetric            = "task_select_metric"
	taskManagerMetricActionPrefix     = "task_select_"
	taskManagerMetricCPU              = "cpu"
	taskManagerMetricMemory           = "memory"
	taskManagerMetricDisk             = "disk"
	taskManagerMetricEthernet         = "ethernet"
)

type TaskManagerApp struct {
	title          string
	chartWindow    int
	selectedMetric string
	metricsOrder   []string
	metrics        map[string]*taskManagerMetricState
	cpuSpeedGHz    float64
	networkSend    float64
	processCount   int
	threadCount    int
	handleCount    int
	uptimeSeconds  int
	lastDoc        schema.Document
}

type taskManagerMetricState struct {
	key     string
	name    string
	unit    string
	colour  string
	min     float64
	max     float64
	current float64
	history *HistoryBuffer
}

func NewTaskManagerApp(title string, chartWindow int) *TaskManagerApp {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		trimmedTitle = "Task Manager"
	}
	if chartWindow <= 1 {
		chartWindow = defaultTaskManagerChartWindow
	}

	app := &TaskManagerApp{
		title:          trimmedTitle,
		chartWindow:    chartWindow,
		selectedMetric: taskManagerMetricCPU,
		metrics:        make(map[string]*taskManagerMetricState),
		cpuSpeedGHz:    2.94,
		networkSend:    0.3,
		processCount:   182,
		threadCount:    2738,
		handleCount:    95844,
	}
	app.registerMetric(taskManagerMetricCPU, "CPU", "%", "#69A84F", 0, 100, 24)
	app.registerMetric(taskManagerMetricMemory, "Memory", "%", "#5B8FF9", 0, 100, 58)
	app.registerMetric(taskManagerMetricDisk, "Disk", "%", "#F6BD16", 0, 100, 7)
	app.registerMetric(taskManagerMetricEthernet, "Ethernet", "Mbps", "#E8684A", 0, 20, 0.9)
	return app
}

func (a *TaskManagerApp) ApplyEvent(event schema.Event) bool {
	action := strings.ToLower(strings.TrimSpace(event.Action))
	if action == "" {
		return false
	}

	if action == ActionTaskSelectMetric {
		key := strings.ToLower(strings.TrimSpace(event.Value))
		if key == "" && event.Payload != nil && event.Payload.String != nil {
			key = strings.ToLower(strings.TrimSpace(*event.Payload.String))
		}
		if _, exists := a.metrics[key]; !exists {
			return false
		}
		a.selectedMetric = key
		return true
	}

	key, ok := taskManagerMetricKeyFromAction(action)
	if !ok {
		return false
	}
	if _, exists := a.metrics[key]; !exists {
		return false
	}
	a.selectedMetric = key
	return true
}

func (a *TaskManagerApp) Update(random *rand.Rand) {
	if random == nil {
		random = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	a.uptimeSeconds += 1
	a.cpuSpeedGHz = nextBoundedValue(random, a.cpuSpeedGHz, 1.2, 5.1, 0.35)
	a.networkSend = nextBoundedValue(random, a.networkSend, 0, 12, 1.7)
	a.processCount = int(nextBoundedValue(random, float64(a.processCount), 120, 260, 4))
	a.threadCount = int(nextBoundedValue(random, float64(a.threadCount), 1800, 4200, 40))
	a.handleCount = int(nextBoundedValue(random, float64(a.handleCount), 70000, 140000, 700))

	a.updateMetric(random, taskManagerMetricCPU, 8)
	a.updateMetric(random, taskManagerMetricMemory, 2.2)
	a.updateMetric(random, taskManagerMetricDisk, 5)
	a.updateMetric(random, taskManagerMetricEthernet, 2.4)
}

func (a *TaskManagerApp) RenderDocument() schema.Document {
	document := a.buildDocument()
	a.lastDoc = cloneDocument(document)
	return document
}

func (a *TaskManagerApp) RenderPatchDocument() schema.PatchDocument {
	nextDocument := a.buildDocument()
	patch := BuildPatchDocument(a.lastDoc, nextDocument)
	a.lastDoc = cloneDocument(nextDocument)
	return patch
}

func (a *TaskManagerApp) buildDocument() schema.Document {
	selected := a.selectedMetricState()
	mainChart := ui.LineChartWithSeries([]schema.LineChartSeries{
		{Name: selected.name, Values: selected.history.Values(), Colour: selected.colour},
	}).
		ID("tm_main_chart").
		ChartRange(selected.min, selected.max).
		ChartUnit(selected.unit).
		ChartXAxisMode(LineChartXAxisModeFixed).
		ChartXAxisWindow(a.chartWindow).
		ChartHeight(defaultTaskManagerMainChartHeight).
		Padding(6)

	if selected.key == taskManagerMetricCPU {
		mainChart.ChartThresholds([]schema.LineChartThreshold{
			{Value: 80, Label: "High", Colour: "orange"},
			{Value: 95, Label: "Critical", Colour: "red"},
		})
	}

	tabItems := make([]*ui.Element, 0, len(a.metricsOrder)+1)
	tabItems = append(tabItems, ui.Text("Performance").ID("tm_tabs_title").Font("medium").Size(13).Colour("secondary"))
	for _, key := range a.metricsOrder {
		metric := a.metrics[key]
		if metric == nil {
			continue
		}
		tabItems = append(tabItems, a.buildMetricTab(metric))
	}

	tabs := ui.VStack(tabItems...).ID("tm_tabs").Spacing(8).Padding(6)

	mainStats := ui.HStack(
		ui.VStack(
			ui.Text(fmt.Sprintf("選択中: %s", selected.name)).ID("tm_main_metric_label").Font("medium").Size(13),
			ui.Text(fmt.Sprintf("値: %s", a.metricSummary(selected))).ID("tm_main_metric_value").Size(12).Colour("secondary"),
			ui.Text(fmt.Sprintf("稼働時間: %s", formatTaskManagerDuration(a.uptimeSeconds))).ID("tm_stat_uptime").Size(12).Colour("secondary"),
		).Spacing(4),
		ui.VStack(
			ui.Text(fmt.Sprintf("速度: %.2f GHz", a.cpuSpeedGHz)).ID("tm_stat_speed").Size(12).Colour("secondary"),
			ui.Text(fmt.Sprintf("プロセス: %d", a.processCount)).ID("tm_stat_processes").Size(12).Colour("secondary"),
			ui.Text(fmt.Sprintf("スレッド: %d / ハンドル: %d", a.threadCount, a.handleCount)).ID("tm_stat_threads_handles").Size(12).Colour("secondary"),
		).Spacing(4),
	).ID("tm_main_stats").Spacing(18)

	mainPanel := ui.VStack(
		ui.Text(selected.name).ID("tm_main_title").Font("bold").Size(26),
		ui.Text("選択中メトリクスのリアルタイム推移").ID("tm_main_subtitle").Colour("secondary").Size(12),
		mainChart,
		mainStats,
	).ID("tm_main").Spacing(10).Padding(10)

	return ui.Document(
		ui.VStack(
			ui.Text(a.title).ID("tm_title").Font("bold").Size(22),
			ui.HStack(tabs, mainPanel).ID("tm_layout").Spacing(12),
		).ID("root").Spacing(10).Padding(8),
	)
}

func (a *TaskManagerApp) buildMetricTab(metric *taskManagerMetricState) *ui.Element {
	selected := metric.key == a.selectedMetric
	prefix := "  "
	if selected {
		prefix = "●"
	}

	button := ui.Button(fmt.Sprintf("%s %s %s", prefix, metric.name, a.metricSummary(metric))).
		ID("tm_tab_button_" + metric.key).
		Action(taskManagerActionForMetric(metric.key))
	if selected {
		button.Font("bold")
	}

	miniChart := ui.LineChartWithSeries([]schema.LineChartSeries{
		{Name: metric.name, Values: metric.history.Values(), Colour: metric.colour},
	}).
		ID("tm_tab_chart_"+metric.key).
		ChartRange(metric.min, metric.max).
		ChartUnit(metric.unit).
		ChartXAxisMode(LineChartXAxisModeFixed).
		ChartXAxisWindow(minInt(a.chartWindow, 30)).
		ChartHeight(defaultTaskManagerMiniChartHeight).
		Padding(4)

	return ui.VStack(button, miniChart).
		ID("tm_tab_" + metric.key).
		Spacing(4).
		Padding(6)
}

func (a *TaskManagerApp) registerMetric(key, name, unit, colour string, min, max, current float64) {
	trimmedKey := strings.ToLower(strings.TrimSpace(key))
	if trimmedKey == "" {
		return
	}
	if _, exists := a.metrics[trimmedKey]; exists {
		return
	}
	if max <= min {
		max = min + 1
	}

	history := NewHistoryBuffer(a.chartWindow)
	history.Push(current)
	a.metricsOrder = append(a.metricsOrder, trimmedKey)
	a.metrics[trimmedKey] = &taskManagerMetricState{
		key:     trimmedKey,
		name:    strings.TrimSpace(name),
		unit:    strings.TrimSpace(unit),
		colour:  strings.TrimSpace(colour),
		min:     min,
		max:     max,
		current: current,
		history: history,
	}
}

func (a *TaskManagerApp) selectedMetricState() *taskManagerMetricState {
	if metric := a.metrics[a.selectedMetric]; metric != nil {
		return metric
	}
	for _, key := range a.metricsOrder {
		if metric := a.metrics[key]; metric != nil {
			a.selectedMetric = key
			return metric
		}
	}

	fallback := &taskManagerMetricState{
		key:     taskManagerMetricCPU,
		name:    "CPU",
		unit:    "%",
		colour:  "green",
		min:     0,
		max:     100,
		current: 0,
		history: NewHistoryBuffer(a.chartWindow),
	}
	fallback.history.Push(0)
	return fallback
}

func (a *TaskManagerApp) updateMetric(random *rand.Rand, key string, maxDelta float64) {
	metric := a.metrics[key]
	if metric == nil {
		return
	}

	metric.current = nextBoundedValue(random, metric.current, metric.min, metric.max, maxDelta)
	metric.history.Push(metric.current)
}

func (a *TaskManagerApp) metricSummary(metric *taskManagerMetricState) string {
	if metric == nil {
		return "--"
	}
	if metric.key == taskManagerMetricEthernet {
		return fmt.Sprintf("↓%s ↑%s", FormatValueWithUnit(metric.current, metric.unit), FormatValueWithUnit(a.networkSend, metric.unit))
	}
	return FormatValueWithUnit(metric.current, metric.unit)
}

func taskManagerActionForMetric(metricKey string) string {
	return taskManagerMetricActionPrefix + strings.ToLower(strings.TrimSpace(metricKey))
}

func taskManagerMetricKeyFromAction(action string) (string, bool) {
	trimmed := strings.ToLower(strings.TrimSpace(action))
	if !strings.HasPrefix(trimmed, taskManagerMetricActionPrefix) {
		return "", false
	}
	key := strings.TrimPrefix(trimmed, taskManagerMetricActionPrefix)
	if key == "" {
		return "", false
	}
	return key, true
}

func formatTaskManagerDuration(totalSeconds int) string {
	if totalSeconds < 0 {
		totalSeconds = 0
	}

	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	seconds := totalSeconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
