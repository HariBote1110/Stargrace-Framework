package ui

import (
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestDocumentBuildsTree(t *testing.T) {
	root := VStack(
		Text("title").ID("title"),
		HStack(
			Button("primary").Action("primary_tap"),
			Button("secondary").Action("secondary_tap"),
		).Spacing(12),
	).ID("root").Spacing(16)

	document := Document(root)
	if document.Type != schema.MessageTypeRender {
		t.Fatalf("unexpected message type: %s", document.Type)
	}

	if document.Root == nil {
		t.Fatal("root should not be nil")
	}

	if document.Root.Kind != schema.ComponentVStack {
		t.Fatalf("unexpected root kind: %s", document.Root.Kind)
	}

	if len(document.Root.Children) != 2 {
		t.Fatalf("unexpected child length: %d", len(document.Root.Children))
	}

	actionRow := document.Root.Children[1]
	if actionRow.Kind != schema.ComponentHStack {
		t.Fatalf("unexpected second child kind: %s", actionRow.Kind)
	}

	if actionRow.Spacing == nil || *actionRow.Spacing != 12 {
		t.Fatalf("unexpected hstack spacing: %+v", actionRow.Spacing)
	}
}

func TestChildIgnoresNilEntries(t *testing.T) {
	root := VStack(nil, Text("safe"))
	if root == nil || root.node == nil {
		t.Fatal("root should not be nil")
	}

	if len(root.node.Children) != 1 {
		t.Fatalf("unexpected child length: %d", len(root.node.Children))
	}
}
