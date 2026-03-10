package runtime

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
)

const defaultTaskManagerChartWindow = 60

type TaskManagerApp struct {
	title         string
	chartWindow   int
	tick          int
	cpuUsage      float64
	cpuSpeedGHz   float64
	memoryUsage   float64
	diskUsage     float64
	networkRecv   float64
	networkSend   float64
	processCount  int
	threadCount   int
	handleCount   int
	uptimeSeconds int
	cpuHistory    *HistoryBuffer
	lastDoc       schema.Document
}

func NewTaskManagerApp(title string, chartWindow int) *TaskManagerApp {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		trimmedTitle = "Task Manager"
	}
	if chartWindow <= 1 {
		chartWindow = defaultTaskManagerChartWindow
	}

	return &TaskManagerApp{
		title:        trimmedTitle,
		chartWindow:  chartWindow,
		cpuUsage:     24,
		cpuSpeedGHz:  2.94,
		memoryUsage:  58,
		diskUsage:    7,
		networkRecv:  0.9,
		networkSend:  0.3,
		processCount: 182,
		threadCount:  2738,
		handleCount:  95844,
		cpuHistory:   NewHistoryBuffer(chartWindow),
	}
}

func (a *TaskManagerApp) Update(random *rand.Rand) {
	if random == nil {
		random = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	a.tick++
	a.uptimeSeconds += 1

	a.cpuUsage = nextBoundedValue(random, a.cpuUsage, 1, 100, 8)
	a.cpuSpeedGHz = nextBoundedValue(random, a.cpuSpeedGHz, 1.2, 5.1, 0.35)
	a.memoryUsage = nextBoundedValue(random, a.memoryUsage, 25, 98, 2.2)
	a.diskUsage = nextBoundedValue(random, a.diskUsage, 0, 100, 5)
	a.networkRecv = nextBoundedValue(random, a.networkRecv, 0, 18, 2.4)
	a.networkSend = nextBoundedValue(random, a.networkSend, 0, 12, 1.7)
	a.processCount = int(nextBoundedValue(random, float64(a.processCount), 120, 260, 4))
	a.threadCount = int(nextBoundedValue(random, float64(a.threadCount), 1800, 4200, 40))
	a.handleCount = int(nextBoundedValue(random, float64(a.handleCount), 70000, 140000, 700))

	a.cpuHistory.Push(a.cpuUsage)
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
	cpuChart := ui.LineChartWithSeries([]schema.LineChartSeries{
		{Name: "CPU", Values: a.cpuHistory.Values(), Colour: "#69A84F"},
	}).
		ID("tm_cpu_chart").
		ChartRange(0, 100).
		ChartUnit("%").
		ChartXAxisMode(LineChartXAxisModeFixed).
		ChartXAxisWindow(a.chartWindow).
		Padding(6)

	sidebar := ui.VStack(
		ui.Text("Performance").ID("tm_sidebar_title").Font("medium").Size(13).Colour("secondary"),
		ui.Text(fmt.Sprintf("CPU %s", FormatValueWithUnit(a.cpuUsage, "%"))).ID("tm_sidebar_cpu").Font("medium").Size(14).Colour("green"),
		ui.Text(fmt.Sprintf("Memory %s", FormatValueWithUnit(a.memoryUsage, "%"))).ID("tm_sidebar_memory").Size(13),
		ui.Text(fmt.Sprintf("Disk %s", FormatValueWithUnit(a.diskUsage, "%"))).ID("tm_sidebar_disk").Size(13),
		ui.Text(fmt.Sprintf("Ethernet ↓%s ↑%s", FormatValueWithUnit(a.networkRecv, "Mbps"), FormatValueWithUnit(a.networkSend, "Mbps"))).ID("tm_sidebar_network").Size(12).Colour("secondary"),
	).ID("tm_sidebar").Spacing(8).Padding(10)

	statsLeft := ui.VStack(
		ui.Text(fmt.Sprintf("使用率: %s", FormatValueWithUnit(a.cpuUsage, "%"))).ID("tm_stat_usage").Size(12).Colour("secondary"),
		ui.Text(fmt.Sprintf("速度: %.2f GHz", a.cpuSpeedGHz)).ID("tm_stat_speed").Size(12).Colour("secondary"),
		ui.Text(fmt.Sprintf("稼働時間: %s", formatTaskManagerDuration(a.uptimeSeconds))).ID("tm_stat_uptime").Size(12).Colour("secondary"),
	).Spacing(4)

	statsRight := ui.VStack(
		ui.Text(fmt.Sprintf("プロセス: %d", a.processCount)).ID("tm_stat_processes").Size(12).Colour("secondary"),
		ui.Text(fmt.Sprintf("スレッド: %d", a.threadCount)).ID("tm_stat_threads").Size(12).Colour("secondary"),
		ui.Text(fmt.Sprintf("ハンドル: %d", a.handleCount)).ID("tm_stat_handles").Size(12).Colour("secondary"),
	).Spacing(4)

	mainPanel := ui.VStack(
		ui.Text("CPU").ID("tm_cpu_title").Font("bold").Size(26),
		ui.Text("リアルタイム使用率").ID("tm_cpu_subtitle").Colour("secondary").Size(12),
		cpuChart,
		ui.HStack(statsLeft, statsRight).ID("tm_cpu_stats").Spacing(18),
	).ID("tm_main").Spacing(10).Padding(10)

	return ui.Document(
		ui.VStack(
			ui.Text(a.title).ID("tm_title").Font("bold").Size(22),
			ui.HStack(sidebar, mainPanel).ID("tm_layout").Spacing(12),
		).ID("root").Spacing(10).Padding(8),
	)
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
