# Stargrace Framework 利用ガイド (AI Agent 向け)

このドキュメントは Stargrace Framework でアプリケーションを構築する際の手順とAPIリファレンスです。

## クイックスタート: 新しいアプリを作る

### 1. アプリ構造体を定義する

`controller/stargrace/runtime/` に新しいファイルを作成:

```go
package runtime

import "github.com/yuki/stargrace-framework/controller/stargrace/schema"

type MyApp struct {
    title string
    count int
}

func NewMyApp(title string) *MyApp {
    return &MyApp{title: title}
}
```

### 2. イベントハンドラを実装する

```go
func (a *MyApp) ApplyEvent(event schema.Event) bool {
    switch event.Action {
    case "increment":
        a.count++
        return true
    case "set_name":
        // event.Value に文字列値が入る
        // event.Payload.String にも同じ値がポインタで入る
        a.title = event.Value
        return true
    default:
        return false  // 未対応アクションは false を返す
    }
}
```

### 3. UI ツリーを構築する

```go
import "github.com/yuki/stargrace-framework/controller/stargrace/ui"

func (a *MyApp) RenderDocument() schema.Document {
    return ui.Document(
        ui.VStack(
            ui.Text(a.title).ID("title").Font("title"),
            ui.Text(fmt.Sprintf("Count: %d", a.count)).ID("count").Font("largeTitle"),
            ui.HStack(
                ui.Button("+1").Action("increment"),
                ui.Button("-1").Action("decrement"),
            ).ID("actions").Spacing(12),
        ).ID("root").Spacing(16).Padding(20),
    )
}
```

### 4. main.go にモードを登録する

`controller/cmd/stargrace-controller/main.go` の `run()` に case を追加:

```go
case "myapp":
    return runMyAppMode(cfg)
```

### 5. 起動する

```bash
make dev MODE=myapp MESSAGE="My App Title"
```

---

## UI DSL リファレンス

### レイアウトコンポーネント

| 関数 | 用途 | 主要プロパティ |
|------|------|---------------|
| `ui.VStack(children...)` | 縦並びスタック | Spacing, Padding, Alignment |
| `ui.HStack(children...)` | 横並びスタック | Spacing, Padding, Alignment |
| `ui.List(children...)` | スクロール可能リスト | Spacing |
| `ui.ScrollView(children...)` | 自由スクロール領域 | — |
| `ui.NavigationStack(route, screens...)` | タブ/画面切替 | — |
| `ui.Screen(route, title, children...)` | 個別画面 | — |

### 入力コンポーネント

| 関数 | 用途 | 必須プロパティ |
|------|------|---------------|
| `ui.Button(label)` | ボタン | `.Action(name)` |
| `ui.TextField(value)` | テキスト入力 | `.Action(name)`, `.Placeholder(text)` |
| `ui.Toggle(label, checked)` | トグルスイッチ | `.Action(name)` |
| `ui.Picker(label, selected, options)` | ドロップダウン | `.Action(name)` |
| `ui.Slider(value, min, max, step)` | スライダー | `.Action(name)` |
| `ui.DatePicker(label, value)` | 日付選択 | `.Action(name)` |

### 表示コンポーネント

| 関数 | 用途 | 主要プロパティ |
|------|------|---------------|
| `ui.Text(value)` | テキスト表示 | Font, Colour, Size |
| `ui.LineChart(values)` | 単一折れ線グラフ | ChartMin, ChartMax, ChartUnit |
| `ui.LineChartWithSeries(series)` | 複数折れ線グラフ | ChartThresholds, ChartXAxisMode |
| `ui.AsyncState(state, message)` | 読込/エラー状態 | state: "loading"/"success"/"error" |
| `ui.ValidationMessage(state, msg)` | バリデーション結果 | state: "success"/"error" |

### チェーンメソッド一覧

**全コンポーネント共通:**
```
.ID(string)              — 一意識別子 (Patch更新に必須)
.Action(string)          — ユーザー操作時に送信するアクション名
.Padding(float64)        — 内側余白 (pt)
.Alignment(string)       — "leading" / "center" / "trailing"
.AccessibilityLabel(string)
.AccessibilityHint(string)
.AccessibilityValue(string)
```

**テキスト・スタイル:**
```
.Font(string)            — "largeTitle" / "title" / "title2" / "title3"
                           "headline" / "subheadline" / "body"
                           "caption" / "caption2" / "footnote" / "monospaced"
.Colour(string)          — "red" / "blue" / "green" / "#FF6600" 等
.ColourToken(string)     — "text.primary" / "text.secondary" 等
.Size(float64)           — フォントサイズ (pt)
```

**レイアウト:**
```
.Spacing(float64)        — 子要素間の間隔 (pt)
.Child(children...)      — 子要素を追加
```

**チャート専用:**
```
.ChartMin(float64)       — Y軸最小値
.ChartMax(float64)       — Y軸最大値
.ChartRange(min, max)    — Y軸範囲を一括指定
.ChartUnit(string)       — 単位ラベル ("%" / "MB/s" 等)
.ChartSeries([]LineChartSeries)
.ChartThresholds([]LineChartThreshold)
.ChartXAxisMode(string)  — "stretch" (全データ表示) / "fixed" (固定幅)
.ChartXAxisWindow(int)   — fixed モード時のサンプル数
```

---

## イベント処理

### イベント構造

Renderer からの全ユーザー操作は以下の構造で届く:

```go
schema.Event{
    Type:    "event",
    Action:  "increment",          // 必須: Action名
    Value:   "hello",              // 任意: 文字列値
    Payload: &schema.EventPayload{ // 任意: 構造化データ
        String:  ptr("hello"),     // *string
        Number:  ptr(3.14),        // *float64
        Bool:    ptr(true),        // *bool
        Strings: []string{...},
        Numbers: []float64{...},
        Object:  map[string]string{...},
    },
}
```

### イベント値の取得パターン

```go
func (a *MyApp) ApplyEvent(event schema.Event) bool {
    switch event.Action {
    case "set_text":
        // TextField: Value にテキストが入る
        a.text = event.Value
    case "toggle_flag":
        // Toggle: Payload.Bool にチェック状態が入る
        if event.Payload != nil && event.Payload.Bool != nil {
            a.flag = *event.Payload.Bool
        }
    case "set_scale":
        // Slider: Payload.Number に数値が入る
        if event.Payload != nil && event.Payload.Number != nil {
            a.scale = *event.Payload.Number
        }
    case "select_option":
        // Picker: Value に選択値が入る
        a.selected = event.Value
    }
    return true
}
```

---

## レンダリング戦略

### フルレンダー (シンプル、小規模向け)

毎回 UI ツリー全体を送信する:

```go
// イベント受信ごと
if app.ApplyEvent(event) {
    sender.SendDocument(app.RenderDocument())
}
```

### パッチレンダー (効率的、大規模/リアルタイム向け)

変更された要素だけ送信する。**要素に `.ID()` が必要。**

```go
// アプリ内部で前回のドキュメントを保持
func (a *MyApp) RenderPatchDocument() schema.PatchDocument {
    next := a.buildDocument()
    patch := runtime.BuildPatchDocument(a.previous, next)
    a.previous = next
    return patch
}
```

### 定期更新パターン (ダッシュボード、モニタリング向け)

```go
loop := runtime.NewPeriodicLoop(time.Second)
loop.Run(ctx, func() error {
    app.UpdateMetrics()
    return sender.SendPatch(app.RenderPatchDocument())
})
```

---

## 実装例: インタラクティブ + 定期更新

```go
type MonitorApp struct {
    title    string
    cpuValue float64
    paused   bool
    previous schema.Document
}

func NewMonitorApp(title string) *MonitorApp {
    return &MonitorApp{title: title, cpuValue: 50}
}

func (a *MonitorApp) ApplyEvent(event schema.Event) bool {
    switch event.Action {
    case "toggle_pause":
        a.paused = !a.paused
        return true
    default:
        return false
    }
}

func (a *MonitorApp) Update(random *rand.Rand) {
    if !a.paused {
        a.cpuValue = nextMetricValue(random, a.cpuValue, 0, 100, 10)
    }
}

func (a *MonitorApp) RenderDocument() schema.Document {
    doc := a.buildDocument()
    a.previous = doc
    return doc
}

func (a *MonitorApp) RenderPatchDocument() schema.PatchDocument {
    next := a.buildDocument()
    patch := BuildPatchDocument(a.previous, next)
    a.previous = next
    return patch
}

func (a *MonitorApp) buildDocument() schema.Document {
    pauseLabel := "Pause"
    if a.paused {
        pauseLabel = "Resume"
    }
    return ui.Document(
        ui.VStack(
            ui.Text(a.title).ID("title").Font("title"),
            ui.Text(fmt.Sprintf("CPU: %.1f%%", a.cpuValue)).ID("cpu").Font("largeTitle"),
            ui.Button(pauseLabel).ID("pause_btn").Action("toggle_pause"),
        ).ID("root").Spacing(14),
    )
}
```

---

## 色指定

### 名前付き色
`red`, `orange`, `yellow`, `green`, `blue`, `indigo`, `purple`, `pink`, `gray`, `black`, `white`

### Hex色
`#RRGGBB` 形式 (例: `#FF6600`)

### セマンティックトークン
`text.primary`, `text.secondary`, `primary`, `secondary`, `destructive`

---

## SelectOption の作成

Picker に渡すオプションリスト:

```go
options := []schema.SelectOption{
    {Value: "system", Label: "システム"},
    {Value: "light",  Label: "ライト"},
    {Value: "dark",   Label: "ダーク"},
}
ui.Picker("テーマ", currentValue, options).Action("set_theme")
```

---

## LineChart の構築

### 単一シリーズ

```go
ui.LineChart(values).
    ChartRange(0, 100).
    ChartUnit("%")
```

### 複数シリーズ + 閾値

```go
ui.LineChartWithSeries([]schema.LineChartSeries{
    {Name: "CPU",    Values: cpuHistory,    Colour: "blue"},
    {Name: "Memory", Values: memoryHistory, Colour: "green"},
}).
    ChartRange(0, 100).
    ChartUnit("%").
    ChartThresholds([]schema.LineChartThreshold{
        {Value: 80, Label: "Warning", Colour: "orange"},
        {Value: 95, Label: "Critical", Colour: "red"},
    }).
    ChartXAxisMode("fixed").
    ChartXAxisWindow(60)
```

---

## NavigationStack (マルチ画面)

```go
ui.NavigationStack("home",
    ui.Screen("home", "ホーム",
        ui.Text("ホーム画面です"),
        ui.Button("設定へ").Action("navigate"),  // Value = "settings"
    ),
    ui.Screen("settings", "設定",
        ui.Toggle("通知", true).Action("set_notifications"),
    ),
)
```

画面切替: イベント `Action: "navigate"`, `Value: "settings"` を送信。

---

## ダッシュボード用コンポーネント

```go
ui.MetricCard(ui.MetricCardData{
    Title:       "CPU",
    Value:       "45.2",
    Unit:        "%",
    SubValue:    "4 cores active",
    ValueColour: "green",
})

ui.KeyValueList([]ui.KeyValueItem{
    {Key: "Uptime", Value: "3d 14h"},
    {Key: "Load",   Value: "2.4", ValueColour: "orange"},
})

ui.ProcessList([]ui.ProcessItem{
    {Name: "nginx", CPU: "12%", Memory: "128MB", Status: "running", StatusColour: "green"},
})
```

---

## ユーティリティ

```go
// 値を単位付き文字列に変換 (小数第1位または整数)
runtime.FormatValueWithUnit(45.2, "%")  // → "45.2%"
runtime.FormatValueWithUnit(45.0, "%")  // → "45%"

// バリデーション
runtime.ValidateRequired(value, "名前")     // → {State: "error", Message: "名前 は必須です"}
runtime.ValidateEmail("user@example.com")  // → {State: "success", Message: ""}

// 履歴バッファ (固定容量スライディングウィンドウ)
buf := runtime.NewHistoryBuffer(60)
buf.Push(42.0)
values := buf.Values()  // []float64 のコピー
```

---

## ビルドと実行

```bash
# macOS 開発
make dev MODE=counter MESSAGE="My Counter"
make dev MODE=dashboard
make dev MODE=workbench

# TCP モード (Windows レンダラーとの接続テスト)
make dev-tcp MODE=counter TCP_PORT=19800

# ビルドのみ
make build-controller
make build-renderer

# Windows 向けクロスコンパイル
make build-controller-windows
make build-renderer-windows
```
