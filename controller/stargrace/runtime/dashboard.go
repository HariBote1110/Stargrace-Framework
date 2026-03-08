package runtime

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
)

type DashboardApp struct {
	title      string
	tick       int
	cpuUsage   float64
	memUsage   float64
	networkIn  float64
	networkOut float64
	processes  []dashboardProcess
}

type dashboardProcess struct {
	name   string
	cpu    float64
	memory float64
	status string
}

func NewDashboardApp(title string) *DashboardApp {
	if strings.TrimSpace(title) == "" {
		title = "Stargrace Dashboard"
	}

	return &DashboardApp{
		title:      title,
		cpuUsage:   28,
		memUsage:   43,
		networkIn:  5.2,
		networkOut: 1.8,
		processes: []dashboardProcess{
			{name: "WindowServer", cpu: 18.4, memory: 422, status: "running"},
			{name: "StargraceRenderer", cpu: 9.3, memory: 186, status: "running"},
			{name: "stargrace-controller", cpu: 3.1, memory: 72, status: "running"},
		},
	}
}

func (a *DashboardApp) Update(random *rand.Rand) {
	if random == nil {
		random = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	a.tick++
	a.cpuUsage = nextBoundedValue(random, a.cpuUsage, 0, 100, 9)
	a.memUsage = nextBoundedValue(random, a.memUsage, 0, 100, 5)
	a.networkIn = nextBoundedValue(random, a.networkIn, 0.2, 40, 4)
	a.networkOut = nextBoundedValue(random, a.networkOut, 0.1, 25, 3)

	for index := range a.processes {
		process := &a.processes[index]
		process.cpu = nextBoundedValue(random, process.cpu, 0.1, 95, 8)
		process.memory = nextBoundedValue(random, process.memory, 25, 1200, 80)
		switch {
		case process.cpu >= 90:
			process.status = "critical"
		case process.cpu >= 75:
			process.status = "warning"
		default:
			process.status = "running"
		}
	}
}

func (a *DashboardApp) RenderDocument() schema.Document {
	return ui.Document(
		ui.ScrollView(
			ui.VStack(
				ui.Text(a.title).ID("dashboard_title").Font("bold").Size(24),
				ui.HStack(
					ui.MetricCard(ui.MetricCardData{
						Title:       "CPU",
						Value:       FormatValueWithUnit(a.cpuUsage, "%"),
						SubValue:    "system total",
						ValueColour: a.metricColour(a.cpuUsage),
					}).ID("metric_cpu"),
					ui.MetricCard(ui.MetricCardData{
						Title:       "Memory",
						Value:       FormatValueWithUnit(a.memUsage, "%"),
						SubValue:    "used",
						ValueColour: a.metricColour(a.memUsage),
					}).ID("metric_memory"),
					ui.MetricCard(ui.MetricCardData{
						Title:       "Network In",
						Value:       FormatValueWithUnit(a.networkIn, "MB/s"),
						SubValue:    "received",
						ValueColour: "blue",
					}).ID("metric_network_in"),
					ui.MetricCard(ui.MetricCardData{
						Title:       "Network Out",
						Value:       FormatValueWithUnit(a.networkOut, "MB/s"),
						SubValue:    "sent",
						ValueColour: "indigo",
					}).ID("metric_network_out"),
				).ID("metric_cards").Spacing(10),
				ui.Text("Summary").Size(13).Font("medium").Colour("secondary"),
				ui.KeyValueList(a.buildSummaryItems()).ID("dashboard_summary"),
				ui.Text("Processes").Size(13).Font("medium").Colour("secondary"),
				ui.ProcessList(a.buildProcessItems()).ID("process_list"),
			).ID("dashboard_root").Spacing(12).Padding(8),
		).ID("root"),
	)
}

func (a *DashboardApp) RenderPatchDocument() schema.PatchDocument {
	document := a.RenderDocument()
	ids := []string{"metric_cards", "dashboard_summary", "process_list"}
	updates := make([]schema.NodePatch, 0, len(ids))

	for _, id := range ids {
		node := findNodeByID(document.Root, id)
		if node == nil {
			continue
		}

		updates = append(updates, schema.NodePatch{
			ID:   id,
			Node: cloneNode(node),
		})
	}

	return schema.PatchDocument{
		Type:    schema.MessageTypePatch,
		Updates: updates,
	}
}

func (a *DashboardApp) buildSummaryItems() []ui.KeyValueItem {
	activeAlerts := 0
	if a.cpuUsage >= 85 {
		activeAlerts++
	}
	if a.memUsage >= 90 {
		activeAlerts++
	}

	alertColour := "green"
	if activeAlerts > 0 {
		alertColour = "orange"
	}

	return []ui.KeyValueItem{
		{Key: "Ticks", Value: fmt.Sprintf("%d", a.tick)},
		{Key: "Active Alerts", Value: fmt.Sprintf("%d", activeAlerts), ValueColour: alertColour},
		{Key: "Render Mode", Value: "patch + framed"},
	}
}

func (a *DashboardApp) buildProcessItems() []ui.ProcessItem {
	items := make([]ui.ProcessItem, 0, len(a.processes))
	for _, process := range a.processes {
		items = append(items, ui.ProcessItem{
			Name:         process.name,
			CPU:          FormatValueWithUnit(process.cpu, "%"),
			Memory:       FormatValueWithUnit(process.memory, "MB"),
			Status:       process.status,
			StatusColour: processStatusColour(process.status),
		})
	}
	return items
}

func (a *DashboardApp) metricColour(value float64) string {
	switch {
	case value >= 90:
		return "red"
	case value >= 75:
		return "orange"
	default:
		return "green"
	}
}

func processStatusColour(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "critical":
		return "red"
	case "warning":
		return "orange"
	case "running":
		return "green"
	default:
		return "secondary"
	}
}

func nextBoundedValue(random *rand.Rand, current, min, max, maxDelta float64) float64 {
	delta := (random.Float64()*2 - 1) * maxDelta
	next := current + delta
	if next < min {
		return min
	}
	if next > max {
		return max
	}
	return next
}
