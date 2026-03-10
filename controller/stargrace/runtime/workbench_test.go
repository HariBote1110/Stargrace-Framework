package runtime

import (
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestWorkbenchRenderDocumentIncludesNavigation(t *testing.T) {
	app := NewWorkbenchApp("workbench")
	document := app.RenderDocument()
	if document.Root == nil {
		t.Fatal("root should not be nil")
	}

	navigation := findNodeByID(document.Root, "nav_root")
	if navigation == nil {
		t.Fatal("nav_root should exist")
	}
	if navigation.Kind != schema.ComponentNavigationStack {
		t.Fatalf("unexpected nav kind: %s", navigation.Kind)
	}
	if len(navigation.Children) != 3 {
		t.Fatalf("unexpected screen count: %d", len(navigation.Children))
	}
}

func TestWorkbenchApplyEventUpdatesSettings(t *testing.T) {
	app := NewWorkbenchApp("workbench")

	enabled := false
	if !app.ApplyEvent(schema.Event{Action: ActionSetNotifications, Payload: &schema.EventPayload{Bool: &enabled}}) {
		t.Fatal("set notifications should be applied")
	}
	if !app.ApplyEvent(schema.Event{Action: ActionSetTheme, Value: "dark"}) {
		t.Fatal("set theme should be applied")
	}
	value := 1.4
	if !app.ApplyEvent(schema.Event{Action: ActionSetFontScale, Payload: &schema.EventPayload{Number: &value}}) {
		t.Fatal("set font scale should be applied")
	}
	if !app.ApplyEvent(schema.Event{Action: ActionSetEmail, Value: "hello@example.com"}) {
		t.Fatal("set email should be applied")
	}

	document := app.RenderDocument()
	summary := findNodeByID(document.Root, "settings_summary")
	if summary == nil {
		t.Fatal("settings_summary should exist")
	}
	if summary.Text == "" {
		t.Fatal("summary text should not be empty")
	}

	validation := findNodeByID(document.Root, "email_validation")
	if validation == nil {
		t.Fatal("email_validation should exist")
	}
	if validation.State != "success" {
		t.Fatalf("unexpected validation state: %s", validation.State)
	}
}

func TestWorkbenchPatchUsesAutoDiff(t *testing.T) {
	app := NewWorkbenchApp("workbench")
	_ = app.RenderDocument()

	if !app.ApplyEvent(schema.Event{Action: ActionStartJob}) {
		t.Fatal("start job should be applied")
	}

	patch := app.RenderPatchDocument()
	if patch.Type != schema.MessageTypePatch {
		t.Fatalf("unexpected patch type: %s", patch.Type)
	}
	if len(patch.Updates) == 0 {
		t.Fatal("patch updates should not be empty")
	}

	found := false
	for _, update := range patch.Updates {
		if update.ID == "job_state" {
			found = true
			if update.Node == nil || update.Node.State != AsyncStateLoading {
				t.Fatalf("job_state update is invalid: %+v", update)
			}
		}
	}
	if !found {
		t.Fatal("job_state update should exist")
	}
}

func TestWorkbenchEmailValidationFailure(t *testing.T) {
	app := NewWorkbenchApp("workbench")
	if !app.ApplyEvent(schema.Event{Action: ActionSetEmail, Value: "invalid"}) {
		t.Fatal("set email should be applied")
	}

	document := app.RenderDocument()
	validation := findNodeByID(document.Root, "email_validation")
	if validation == nil {
		t.Fatal("email_validation should exist")
	}
	if validation.State != "error" {
		t.Fatalf("expected error state, got: %s", validation.State)
	}
}
