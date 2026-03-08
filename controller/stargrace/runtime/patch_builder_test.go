package runtime

import (
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestBuildPatchDocumentDetectsAddUpdateDelete(t *testing.T) {
	previous := schema.Document{
		Type: schema.MessageTypeRender,
		Root: &schema.Node{
			Kind: schema.ComponentVStack,
			ID:   "root",
			Children: []*schema.Node{
				{Kind: schema.ComponentText, ID: "title", Text: "v1"},
				{Kind: schema.ComponentText, ID: "removed", Text: "old"},
			},
		},
	}

	next := schema.Document{
		Type: schema.MessageTypeRender,
		Root: &schema.Node{
			Kind: schema.ComponentVStack,
			ID:   "root",
			Children: []*schema.Node{
				{Kind: schema.ComponentText, ID: "title", Text: "v2"},
				{Kind: schema.ComponentText, ID: "added", Text: "new"},
			},
		},
	}

	patch := BuildPatchDocument(previous, next)
	if patch.Type != schema.MessageTypePatch {
		t.Fatalf("unexpected patch type: %s", patch.Type)
	}
	if len(patch.Updates) != 4 {
		t.Fatalf("unexpected updates length: %d", len(patch.Updates))
	}

	found := map[string]schema.NodePatch{}
	for _, update := range patch.Updates {
		found[update.ID] = update
	}

	if found["added"].Node == nil || found["added"].Node.Text != "new" {
		t.Fatalf("added update is invalid: %+v", found["added"])
	}
	if found["title"].Node == nil || found["title"].Node.Text != "v2" {
		t.Fatalf("title update is invalid: %+v", found["title"])
	}
	if found["removed"].Node != nil {
		t.Fatalf("removed update should be deletion: %+v", found["removed"])
	}
	if found["root"].Node == nil {
		t.Fatalf("root update should exist: %+v", found["root"])
	}
}
