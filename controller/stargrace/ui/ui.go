package ui

import (
	"strings"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

type Element struct {
	node *schema.Node
}

func VStack(children ...*Element) *Element {
	return (&Element{
		node: &schema.Node{
			Kind: schema.ComponentVStack,
		},
	}).Child(children...)
}

func HStack(children ...*Element) *Element {
	return (&Element{
		node: &schema.Node{
			Kind: schema.ComponentHStack,
		},
	}).Child(children...)
}

func List(children ...*Element) *Element {
	return (&Element{
		node: &schema.Node{
			Kind: schema.ComponentList,
		},
	}).Child(children...)
}

func ScrollView(children ...*Element) *Element {
	return (&Element{
		node: &schema.Node{
			Kind: schema.ComponentScroll,
		},
	}).Child(children...)
}

func LineChart(values []float64) *Element {
	copied := append([]float64(nil), values...)
	return &Element{
		node: &schema.Node{
			Kind:   schema.ComponentLine,
			Values: copied,
		},
	}
}

func LineChartWithSeries(series []schema.LineChartSeries) *Element {
	element := &Element{
		node: &schema.Node{
			Kind: schema.ComponentLine,
		},
	}
	return element.ChartSeries(series)
}

func Text(value string) *Element {
	return &Element{
		node: &schema.Node{
			Kind: schema.ComponentText,
			Text: value,
		},
	}
}

func TextField(value string) *Element {
	return &Element{
		node: &schema.Node{
			Kind:  schema.ComponentInput,
			Value: value,
		},
	}
}

func Button(label string) *Element {
	return &Element{
		node: &schema.Node{
			Kind: schema.ComponentButton,
			Text: label,
		},
	}
}

func NavigationStack(currentRoute string, screens ...*Element) *Element {
	return (&Element{
		node: &schema.Node{
			Kind:  schema.ComponentNavigationStack,
			Value: currentRoute,
		},
	}).Child(screens...)
}

func Screen(route, title string, children ...*Element) *Element {
	return (&Element{
		node: &schema.Node{
			Kind:  schema.ComponentScreen,
			ID:    route,
			Title: title,
		},
	}).Child(children...)
}

func Toggle(label string, checked bool) *Element {
	return &Element{
		node: &schema.Node{
			Kind: schema.ComponentToggle,
			Text: label,
			Bool: boolPtr(checked),
		},
	}
}

func Picker(label, selected string, options []schema.SelectOption) *Element {
	return &Element{
		node: &schema.Node{
			Kind:    schema.ComponentPicker,
			Text:    label,
			Value:   selected,
			Options: copySelectOptions(options),
		},
	}
}

func Slider(value, min, max, step float64) *Element {
	return &Element{
		node: &schema.Node{
			Kind:   schema.ComponentSlider,
			Number: numberPtr(value),
			Min:    numberPtr(min),
			Max:    numberPtr(max),
			Step:   numberPtr(step),
		},
	}
}

func DatePicker(label, value string) *Element {
	return &Element{
		node: &schema.Node{
			Kind:      schema.ComponentDatePicker,
			Text:      label,
			DateValue: value,
		},
	}
}

func AsyncState(state, message string) *Element {
	return &Element{
		node: &schema.Node{
			Kind:  schema.ComponentAsyncState,
			State: state,
			Text:  message,
		},
	}
}

func ValidationMessage(state, message string) *Element {
	return &Element{
		node: &schema.Node{
			Kind:  schema.ComponentValidation,
			State: state,
			Text:  message,
		},
	}
}

func (e *Element) ID(value string) *Element {
	e.node.ID = value
	return e
}

func (e *Element) Action(value string) *Element {
	e.node.Action = value
	return e
}

func (e *Element) Title(value string) *Element {
	e.node.Title = value
	return e
}

func (e *Element) Placeholder(value string) *Element {
	e.node.Placeholder = value
	return e
}

func (e *Element) Value(value string) *Element {
	e.node.Value = value
	return e
}

func (e *Element) Bool(value bool) *Element {
	e.node.Bool = boolPtr(value)
	return e
}

func (e *Element) Number(value float64) *Element {
	e.node.Number = numberPtr(value)
	return e
}

func (e *Element) Step(value float64) *Element {
	e.node.Step = numberPtr(value)
	return e
}

func (e *Element) DateValue(value string) *Element {
	e.node.DateValue = value
	return e
}

func (e *Element) State(value string) *Element {
	e.node.State = value
	return e
}

func (e *Element) Options(values []schema.SelectOption) *Element {
	e.node.Options = copySelectOptions(values)
	return e
}

func (e *Element) Spacing(value float64) *Element {
	e.node.Spacing = &value
	return e
}

func (e *Element) Padding(value float64) *Element {
	e.node.Padding = &value
	return e
}

func (e *Element) Alignment(value string) *Element {
	e.node.Alignment = value
	return e
}

func (e *Element) Font(value string) *Element {
	e.node.Font = value
	return e
}

func (e *Element) Colour(value string) *Element {
	e.node.Colour = value
	return e
}

func (e *Element) ColourToken(value string) *Element {
	e.node.ColourToken = value
	return e
}

func (e *Element) Size(value float64) *Element {
	e.node.Size = &value
	return e
}

func (e *Element) AccessibilityLabel(value string) *Element {
	e.node.AccessibilityLabel = value
	return e
}

func (e *Element) AccessibilityHint(value string) *Element {
	e.node.AccessibilityHint = value
	return e
}

func (e *Element) AccessibilityValue(value string) *Element {
	e.node.AccessibilityValue = value
	return e
}

func (e *Element) ChartMin(value float64) *Element {
	e.node.Min = &value
	return e
}

func (e *Element) ChartMax(value float64) *Element {
	e.node.Max = &value
	return e
}

func (e *Element) ChartRange(min, max float64) *Element {
	e.node.Min = &min
	e.node.Max = &max
	return e
}

func (e *Element) ChartUnit(value string) *Element {
	e.node.Unit = value
	return e
}

func (e *Element) ChartSeries(series []schema.LineChartSeries) *Element {
	e.node.Series = copyLineChartSeries(series)
	if len(e.node.Values) == 0 && len(e.node.Series) > 0 {
		e.node.Values = append([]float64(nil), e.node.Series[0].Values...)
	}
	return e
}

func (e *Element) ChartThresholds(thresholds []schema.LineChartThreshold) *Element {
	e.node.Thresholds = copyLineChartThresholds(thresholds)
	return e
}

func (e *Element) ChartXAxisMode(value string) *Element {
	e.node.ChartXAxisMode = strings.TrimSpace(value)
	return e
}

func (e *Element) ChartXAxisWindow(value int) *Element {
	if value <= 0 {
		e.node.ChartXAxisWindow = nil
		return e
	}
	copied := value
	e.node.ChartXAxisWindow = &copied
	return e
}

func (e *Element) ChartHeight(value float64) *Element {
	if value <= 0 {
		e.node.ChartHeight = nil
		return e
	}
	copied := value
	e.node.ChartHeight = &copied
	return e
}

func (e *Element) Child(children ...*Element) *Element {
	for _, child := range children {
		if child == nil || child.node == nil {
			continue
		}
		e.node.Children = append(e.node.Children, child.node)
	}
	return e
}

func Document(root *Element) schema.Document {
	var rootNode *schema.Node
	if root != nil {
		rootNode = root.node
	}

	return schema.Document{
		Type: schema.MessageTypeRender,
		Root: rootNode,
	}
}

func copyLineChartSeries(series []schema.LineChartSeries) []schema.LineChartSeries {
	if len(series) == 0 {
		return nil
	}

	copied := make([]schema.LineChartSeries, 0, len(series))
	for _, item := range series {
		copied = append(copied, schema.LineChartSeries{
			Name:   item.Name,
			Values: append([]float64(nil), item.Values...),
			Colour: item.Colour,
		})
	}
	return copied
}

func copyLineChartThresholds(thresholds []schema.LineChartThreshold) []schema.LineChartThreshold {
	if len(thresholds) == 0 {
		return nil
	}

	copied := make([]schema.LineChartThreshold, 0, len(thresholds))
	for _, item := range thresholds {
		copied = append(copied, schema.LineChartThreshold{
			Value:  item.Value,
			Label:  item.Label,
			Colour: item.Colour,
		})
	}
	return copied
}

func copySelectOptions(options []schema.SelectOption) []schema.SelectOption {
	if len(options) == 0 {
		return nil
	}

	copied := make([]schema.SelectOption, 0, len(options))
	for _, option := range options {
		copied = append(copied, schema.SelectOption{
			Value: option.Value,
			Label: option.Label,
		})
	}
	return copied
}

func boolPtr(value bool) *bool {
	copied := value
	return &copied
}

func numberPtr(value float64) *float64 {
	copied := value
	return &copied
}
