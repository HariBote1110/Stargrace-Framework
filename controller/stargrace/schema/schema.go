package schema

type MessageType string

const (
	MessageTypeRender MessageType = "render"
	MessageTypeEvent  MessageType = "event"
)

type ComponentType string

const (
	ComponentVStack ComponentType = "vstack"
	ComponentHStack ComponentType = "hstack"
	ComponentText   ComponentType = "text"
	ComponentButton ComponentType = "button"
)

type Document struct {
	Type MessageType `json:"type"`
	Root *Node       `json:"root"`
}

type Event struct {
	Type   MessageType `json:"type"`
	Action string      `json:"action"`
}

type Node struct {
	Kind     ComponentType `json:"kind"`
	ID       string        `json:"id,omitempty"`
	Text     string        `json:"text,omitempty"`
	Action   string        `json:"action,omitempty"`
	Spacing  *float64      `json:"spacing,omitempty"`
	Children []*Node       `json:"children,omitempty"`
}
