package runtime

import (
	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func findNodeByID(root *schema.Node, targetID string) *schema.Node {
	if root == nil || targetID == "" {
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

func cloneDocument(document schema.Document) schema.Document {
	return schema.Document{
		Type: document.Type,
		Root: cloneNode(document.Root),
	}
}

func cloneNode(node *schema.Node) *schema.Node {
	if node == nil {
		return nil
	}

	cloned := &schema.Node{
		Kind:               node.Kind,
		ID:                 node.ID,
		Title:              node.Title,
		Text:               node.Text,
		Placeholder:        node.Placeholder,
		Value:              node.Value,
		DateValue:          node.DateValue,
		State:              node.State,
		Alignment:          node.Alignment,
		Font:               node.Font,
		Colour:             node.Colour,
		ColourToken:        node.ColourToken,
		Unit:               node.Unit,
		ChartXAxisMode:     node.ChartXAxisMode,
		Action:             node.Action,
		AccessibilityLabel: node.AccessibilityLabel,
		AccessibilityHint:  node.AccessibilityHint,
		AccessibilityValue: node.AccessibilityValue,
		Values:             append([]float64(nil), node.Values...),
	}
	if node.Bool != nil {
		value := *node.Bool
		cloned.Bool = &value
	}
	if node.Number != nil {
		value := *node.Number
		cloned.Number = &value
	}
	if node.Step != nil {
		value := *node.Step
		cloned.Step = &value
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
	if node.ChartXAxisWindow != nil {
		value := *node.ChartXAxisWindow
		cloned.ChartXAxisWindow = &value
	}
	if node.ChartHeight != nil {
		value := *node.ChartHeight
		cloned.ChartHeight = &value
	}
	if len(node.Options) > 0 {
		cloned.Options = make([]schema.SelectOption, 0, len(node.Options))
		for _, option := range node.Options {
			cloned.Options = append(cloned.Options, schema.SelectOption{
				Value: option.Value,
				Label: option.Label,
			})
		}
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
