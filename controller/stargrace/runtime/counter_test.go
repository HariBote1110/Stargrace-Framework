package runtime

import "testing"

func TestCounterAppApplyAction(t *testing.T) {
	app := NewCounterApp("counter")
	if app.Count() != 0 {
		t.Fatalf("初期カウントが不正です: %d", app.Count())
	}

	if !app.ApplyAction(ActionIncrement) {
		t.Fatal("increment が適用されませんでした")
	}
	if app.Count() != 1 {
		t.Fatalf("increment 後のカウントが不正です: %d", app.Count())
	}

	if !app.ApplyAction(ActionDecrement) {
		t.Fatal("decrement が適用されませんでした")
	}
	if app.Count() != 0 {
		t.Fatalf("decrement 後のカウントが不正です: %d", app.Count())
	}

	if !app.ApplyAction(ActionIncrement) || !app.ApplyAction(ActionIncrement) {
		t.Fatal("increment が適用されませんでした")
	}
	if !app.ApplyAction(ActionReset) {
		t.Fatal("reset が適用されませんでした")
	}
	if app.Count() != 0 {
		t.Fatalf("reset 後のカウントが不正です: %d", app.Count())
	}
}

func TestCounterAppRejectsUnknownAction(t *testing.T) {
	app := NewCounterApp("counter")
	if app.ApplyAction("unknown") {
		t.Fatal("不明アクションを拒否できていません")
	}
}

func TestRenderDocumentContainsCountText(t *testing.T) {
	app := NewCounterApp("counter")
	app.ApplyAction(ActionIncrement)
	document := app.RenderDocument()

	if document.Root == nil {
		t.Fatal("root が nil です")
	}

	if len(document.Root.Children) < 2 {
		t.Fatalf("子要素数が不正です: %d", len(document.Root.Children))
	}

	countNode := document.Root.Children[1]
	if countNode.Text != "Count: 1" {
		t.Fatalf("カウント表示が不正です: %s", countNode.Text)
	}
}
