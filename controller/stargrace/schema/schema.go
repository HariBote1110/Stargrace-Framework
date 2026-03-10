package schema

type MessageType string

const (
	MessageTypeRender MessageType = "render"
	MessageTypePatch  MessageType = "patch"
	MessageTypeEvent  MessageType = "event"
)

type ComponentType string

const (
	ComponentVStack          ComponentType = "vstack"
	ComponentHStack          ComponentType = "hstack"
	ComponentList            ComponentType = "list"
	ComponentScroll          ComponentType = "scrollview"
	ComponentLine            ComponentType = "linechart"
	ComponentText            ComponentType = "text"
	ComponentInput           ComponentType = "textfield"
	ComponentButton          ComponentType = "button"
	ComponentNavigationStack ComponentType = "navigationstack"
	ComponentScreen          ComponentType = "screen"
	ComponentToggle          ComponentType = "toggle"
	ComponentPicker          ComponentType = "picker"
	ComponentSlider          ComponentType = "slider"
	ComponentDatePicker      ComponentType = "datepicker"
	ComponentAsyncState      ComponentType = "asyncstate"
	ComponentValidation      ComponentType = "validation"
)

type SelectOption struct {
	Value string `json:"value" plist:"value"`
	Label string `json:"label,omitempty" plist:"label,omitempty"`
}

type Document struct {
	Type MessageType `json:"type" plist:"type"`
	Root *Node       `json:"root" plist:"root"`
}

type PatchDocument struct {
	Type    MessageType `json:"type" plist:"type"`
	Updates []NodePatch `json:"updates" plist:"updates"`
}

type NodePatch struct {
	ID   string `json:"id" plist:"id"`
	Node *Node  `json:"node,omitempty" plist:"node,omitempty"`
}

type Event struct {
	Type    MessageType   `json:"type" plist:"type"`
	Action  string        `json:"action" plist:"action"`
	Value   string        `json:"value,omitempty" plist:"value,omitempty"`
	Payload *EventPayload `json:"payload,omitempty" plist:"payload,omitempty"`
}

type EventPayload struct {
	String  *string           `json:"string,omitempty" plist:"string,omitempty"`
	Number  *float64          `json:"number,omitempty" plist:"number,omitempty"`
	Bool    *bool             `json:"bool,omitempty" plist:"bool,omitempty"`
	Strings []string          `json:"strings,omitempty" plist:"strings,omitempty"`
	Numbers []float64         `json:"numbers,omitempty" plist:"numbers,omitempty"`
	Object  map[string]string `json:"object,omitempty" plist:"object,omitempty"`
}

type LineChartSeries struct {
	Name   string    `json:"name,omitempty" plist:"name,omitempty"`
	Values []float64 `json:"values,omitempty" plist:"values,omitempty"`
	Colour string    `json:"colour,omitempty" plist:"colour,omitempty"`
}

type LineChartThreshold struct {
	Value  float64 `json:"value" plist:"value"`
	Label  string  `json:"label,omitempty" plist:"label,omitempty"`
	Colour string  `json:"colour,omitempty" plist:"colour,omitempty"`
}

type Node struct {
	Kind               ComponentType        `json:"kind" plist:"kind"`
	ID                 string               `json:"id,omitempty" plist:"id,omitempty"`
	Title              string               `json:"title,omitempty" plist:"title,omitempty"`
	Text               string               `json:"text,omitempty" plist:"text,omitempty"`
	Placeholder        string               `json:"placeholder,omitempty" plist:"placeholder,omitempty"`
	Value              string               `json:"value,omitempty" plist:"value,omitempty"`
	Bool               *bool                `json:"bool,omitempty" plist:"bool,omitempty"`
	Number             *float64             `json:"number,omitempty" plist:"number,omitempty"`
	Step               *float64             `json:"step,omitempty" plist:"step,omitempty"`
	DateValue          string               `json:"date_value,omitempty" plist:"date_value,omitempty"`
	State              string               `json:"state,omitempty" plist:"state,omitempty"`
	Options            []SelectOption       `json:"options,omitempty" plist:"options,omitempty"`
	Values             []float64            `json:"values,omitempty" plist:"values,omitempty"`
	Padding            *float64             `json:"padding,omitempty" plist:"padding,omitempty"`
	Alignment          string               `json:"alignment,omitempty" plist:"alignment,omitempty"`
	Font               string               `json:"font,omitempty" plist:"font,omitempty"`
	Colour             string               `json:"colour,omitempty" plist:"colour,omitempty"`
	ColourToken        string               `json:"colour_token,omitempty" plist:"colour_token,omitempty"`
	Size               *float64             `json:"size,omitempty" plist:"size,omitempty"`
	Min                *float64             `json:"min,omitempty" plist:"min,omitempty"`
	Max                *float64             `json:"max,omitempty" plist:"max,omitempty"`
	Unit               string               `json:"unit,omitempty" plist:"unit,omitempty"`
	Series             []LineChartSeries    `json:"series,omitempty" plist:"series,omitempty"`
	Thresholds         []LineChartThreshold `json:"thresholds,omitempty" plist:"thresholds,omitempty"`
	ChartXAxisMode     string               `json:"chart_x_axis_mode,omitempty" plist:"chart_x_axis_mode,omitempty"`
	ChartXAxisWindow   *int                 `json:"chart_x_axis_window,omitempty" plist:"chart_x_axis_window,omitempty"`
	ChartHeight        *float64             `json:"chart_height,omitempty" plist:"chart_height,omitempty"`
	Action             string               `json:"action,omitempty" plist:"action,omitempty"`
	Spacing            *float64             `json:"spacing,omitempty" plist:"spacing,omitempty"`
	AccessibilityLabel string               `json:"accessibility_label,omitempty" plist:"accessibility_label,omitempty"`
	AccessibilityHint  string               `json:"accessibility_hint,omitempty" plist:"accessibility_hint,omitempty"`
	AccessibilityValue string               `json:"accessibility_value,omitempty" plist:"accessibility_value,omitempty"`
	Children           []*Node              `json:"children,omitempty" plist:"children,omitempty"`
}
