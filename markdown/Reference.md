# Stargrace Framework リファレンス

## 1. このドキュメントの位置づけ

本ドキュメントは、**Phase 4 時点**の Stargrace Framework における実装済み仕様をまとめたリファレンスです。  
詳細な背景や計画は `project.md` `Task.md` `Implementation_Plan.md` を参照してください。

## 2. 概要

Stargrace Framework は、Go で UI 構造とイベント処理を記述し、SwiftUI でネイティブ描画する macOS 向け SDUI フレームワークです。

* Controller (Go): UI ドキュメント生成、イベント処理、状態管理
* Renderer (SwiftUI): 動的 View 生成、ユーザー操作のイベント送信
* IPC: Unix Domain Socket (UDS) を利用
* シリアライズ: Binary Property List (binary plist)

## 3. 動作要件

* macOS 13.0 以上
* iOS / iPadOS 16.0 以上（`embedded` モード）
* Go 1.25.0 以上（`go.mod` 基準）
* Swift 6 系（`renderer/Package.swift` 基準）

## 4. クイックスタート

### 4.1 開発起動

```bash
make dev
```

既定値:

* Render Socket: `/tmp/stargrace.sock`
* Event Socket: `/tmp/stargrace-events.sock`
* Mode: `counter`
* Message: `Stargrace Counter`

### 4.2 `.app` バンドル生成

```bash
make bundle-app
```

### 4.3 `.app` 起動

```bash
make run-app
```

### 4.4 検証コマンド

```bash
go test ./...
swift build --package-path ./renderer
```

### 4.5 iOS / iPadOS 用 IPA 生成（未署名）

```bash
make bundle-ipa
```

AltStore で再署名してインストールする前提。

## 5. Controller CLI リファレンス

実行バイナリ: `controller/cmd/stargrace-controller`

### 5.1 フラグ

* `--socket` (default: `/tmp/stargrace.sock`)  
  Render メッセージ送信先 UDS
* `--event-socket` (default: `/tmp/stargrace-events.sock`)  
  Event 受信待受 UDS
* `--message` (default: `Stargrace Counter`)  
  `text`/`render`/`counter`/`linechart*`/`dashboard`/`taskmanager`/`workbench` モードで利用する表示文字列
* `--mode` (default: `counter`)  
  `counter` / `interactive` / `linechart` / `linechart-fixed` / `linechart-stretch` / `dashboard` / `taskmanager` / `workbench` / `render` / `sdui` / `text`
* `--chart-x-axis-mode` (default: `stretch`)  
  `linechart` 系モードで使う横軸モード（`stretch` / `fixed`）
* `--chart-x-axis-window` (default: `60`)  
  `linechart` 系モードで使う横軸サンプル幅
* `--retries` (default: `40`)  
  Render ソケット接続のリトライ回数
* `--retry-interval` (default: `250ms`)  
  Render ソケット接続のリトライ間隔

### 5.2 モード別挙動

* `text`: `--message` のプレーンテキストを送信
* `render` / `sdui`: 固定レイアウトの Render ドキュメントを binary plist で送信
* `counter` / `interactive`: Counter 状態を保持し、イベント受信ごとに再レンダリング
* `linechart`: 初回は全体 `render`、以後は自動差分生成された `patch` を再送（`--chart-x-axis-mode` が有効）
* `linechart-fixed`: `linechart` と同じだが横軸モードを強制 `fixed`
* `linechart-stretch`: `linechart` と同じだが横軸モードを強制 `stretch`
* `dashboard`: 初回は全体 `render`、以後は自動差分生成された `patch` を再送
* `taskmanager`: Task Manager 風レイアウトを初回 `render` + 定期 `patch` で更新
* `workbench`: 画面遷移・入力拡張・非同期状態を持つ統合サンプル

### 5.3 イベント受信仕様

* Event Socket は length-prefix フレームを優先受信
* 持続接続で複数イベントを連続受信可能
* legacy 形式（接続ごと単発送信）も後方互換で受理
* binary plist の `event` を優先解析
* plist 解析失敗時はプレーン文字列を `action` として扱う
* `type` が存在する場合は `event` 以外を拒否

## 6. Renderer リファレンス

実行バイナリ: `renderer` パッケージの `StargraceRenderer`

### 6.1 環境変数

* `STARGRACE_SOCKET_PATH`  
  Render 受信ソケット（default: `/tmp/stargrace.sock`）
* `STARGRACE_EVENT_SOCKET_PATH`  
  Event 送信ソケット（default: `/tmp/stargrace-events.sock`）
* `STARGRACE_CONTROLLER_PATH`  
  起動する Controller バイナリの明示パス
* `STARGRACE_BOOTSTRAP_MODE`  
  Controller 起動モード（default: `counter`）
* `STARGRACE_BOOTSTRAP_MESSAGE`  
  Controller 起動時メッセージ（default: `Stargrace Counter`）
* `STARGRACE_RUNTIME_MODE`  
  `auto` / `socket` / `embedded`（default: `auto`、macOS は `socket`、iOS は `embedded`）
* `STARGRACE_RENDER_MAX_FPS`  
  render 反映上限 FPS（default: `30`、範囲: `1..120`）

### 6.2 Controller 自動検出ルール

1. `STARGRACE_CONTROLLER_PATH` が指定されていればそれを使用
2. 未指定の場合、Renderer 実行ファイルと同じディレクトリにある `stargrace-controller` を探索
3. 見つからない場合、Controller 起動をスキップ

### 6.3 メニュー機能

`CommandMenu("Stargrace")` で以下を提供:

* `+1`（`Cmd+=`）
* `-1`（`Cmd+-`）
* `Reset`（`Cmd+0`）
* 外観切替（`システム` `ライト` `ダーク`）

### 6.4 iOS 表示崩れ緩衝

`iOS` のコンパクト幅では、macOS 前提 UI の崩れを抑えるために Renderer 側で以下を自動適用する。

* ルートビューを `ScrollView` ラップし、縦方向オーバーフローを吸収。
* `hstack` は子要素が多い場合に `vstack` へフォールバック。
* `list` / `scrollview` の高さレンジを縮小して画面圧迫を抑制。
* ボタンスタイルを `bordered` へ切り替えて横方向圧迫を軽減。
* `textfield` に `.submitLabel(.done)` を適用。

### 6.5 リアルタイム更新向け最適化

* 受信 payload は即時反映せず、最新 1 件へ集約（coalescing）して適用。
* payload デコードはバックグラウンドタスクで実行し、MainActor 負荷を削減。
* `STARGRACE_RENDER_MAX_FPS` を超える更新は次回 flush で最新値へ吸収。
* render 受信時の `statusMessage` 更新を抑制し、不要な再描画トリガを減らす。
* Render ソケット受信は framed / legacy の両方式に対応。
* Event 送信は持続接続 + framed 方式で送信し、失敗時は再接続して再送する。
* linechart / dashboard / workbench は初回以降に自動差分 `patch` 更新を使用する。
* Controller 側は共通ユーティリティ（履歴バッファ、定期ループ、単位フォーマット、差分生成）を利用する。

### 6.7 インスペクター

* Renderer 画面の `Inspector` ボタンから確認可能。
* 直近受信 payload の種別サマリ（render / patch / fallback）を保持。
* 送信イベント履歴と、最終 payload の hex dump を表示。

### 6.6 ノード見た目プロパティ標準化

* Node の `padding` `alignment` `font` `colour` `size` を Renderer 側で共通適用。
* `colour` は色名と hex（`#RRGGBB` / `#AARRGGBB`）に対応。
* スタイル未指定時は従来のデフォルト表示を維持。

## 7. SDUI スキーマ

* ワイヤ形式は binary plist（以下は論理構造の例）

### 7.1 Render メッセージ

```text
{
  "type": "render",
  "root": {
    "kind": "vstack",
    "id": "root",
    "spacing": 14,
    "children": []
  }
}
```

### 7.2 Event メッセージ

```text
{
  "type": "event",
  "action": "add_note",
  "value": "my first note",
  "payload": {
    "string": "my first note"
  }
}
```

### 7.3 Patch メッセージ

```text
{
  "type": "patch",
  "updates": [
    {
      "id": "line_chart",
      "node": {
        "kind": "linechart"
      }
    }
  ]
}
```

### 7.4 フィールド

#### Document

* `type`: `render` 固定
* `root`: ルートノード（`null` は無効）

#### PatchDocument

* `type`: `patch` 固定
* `updates`: ノード更新配列

#### NodePatch

* `id`: 更新対象ノード ID
* `node`: 更新後ノード（`nil` は削除意図、現状未使用）

#### Event

* `type`: `event` 固定
* `action`: 実行する論理アクション
* `value`: 補助入力値（任意）
* `payload`: 型付き補助入力（任意）

#### Event payload

* `string`: 文字列値
* `number`: 数値
* `bool`: 真偽値
* `strings`: 文字列配列
* `numbers`: 数値配列
* `object`: 文字列辞書

#### Node 共通

* `kind`: `vstack` / `hstack` / `list` / `scrollview` / `linechart` / `text` / `textfield` / `button` / `navigationstack` / `screen` / `toggle` / `picker` / `slider` / `datepicker` / `asyncstate` / `validation`
* `id`: 任意識別子
* `title`: 画面タイトル（`screen`）
* `text`: `text` 本文、`button` ラベル
* `placeholder`: `textfield` プレースホルダー
* `value`: `textfield` 初期値
* `bool`: `toggle` の真偽値
* `number`: `slider` の現在値
* `step`: `slider` の刻み
* `date_value`: `datepicker` の日付（`YYYY-MM-DD`）
* `state`: `asyncstate` の状態（`idle`/`loading`/`success`/`error`）
* `options`: `picker` の候補配列（`value`/`label`）
* `action`: `button` や `textfield` Submit 時のアクション名
* `spacing`: `vstack` / `hstack` の間隔
* `children`: コンテナノードの子要素
* `padding`: ノード外周余白
* `alignment`: ノード配置（`leading` `centre` `trailing` など）
* `font`: フォントウェイト（`regular` `medium` `bold` など）
* `colour`: 前景色（色名または `#RRGGBB` / `#AARRGGBB`）
* `colour_token`: テーマトークン（例: `text.primary` `status.error`）
* `accessibility_label`: アクセシビリティ用ラベル
* `accessibility_hint`: アクセシビリティ用ヒント
* `accessibility_value`: アクセシビリティ用値
* `size`: フォントサイズ

#### linechart 拡張

* `values`: 後方互換用の単一系列値配列
* `min`: Y 軸最小値
* `max`: Y 軸最大値
* `unit`: 値単位（例: `%` / `MB`）
* `series`: 複数系列データ配列
* `thresholds`: しきい値線データ配列
* `chart_x_axis_mode`: 横軸モード（`stretch` / `fixed`）
* `chart_x_axis_window`: 横軸固定幅サンプル数（`fixed` で利用）
* `chart_height`: グラフ描画高さ

#### linechart series

* `name`: 系列名
* `values`: 系列値配列
* `colour`: 線色（色名または `#RRGGBB` / `#AARRGGBB`）

#### linechart thresholds

* `value`: しきい値
* `label`: ラベル
* `colour`: 線色（色名または `#RRGGBB` / `#AARRGGBB`）

## 8. Go UI DSL リファレンス

パッケージ: `github.com/yuki/stargrace-framework/controller/stargrace/ui`

### 8.1 要素生成関数

* `VStack(children ...*Element) *Element`
* `HStack(children ...*Element) *Element`
* `List(children ...*Element) *Element`
* `ScrollView(children ...*Element) *Element`
* `LineChart(values []float64) *Element`
* `LineChartWithSeries(series []schema.LineChartSeries) *Element`
* `NavigationStack(currentRoute string, screens ...*Element) *Element`
* `Screen(route, title string, children ...*Element) *Element`
* `Toggle(label string, checked bool) *Element`
* `Picker(label, selected string, options []schema.SelectOption) *Element`
* `Slider(value, min, max, step float64) *Element`
* `DatePicker(label, value string) *Element`
* `AsyncState(state, message string) *Element`
* `ValidationMessage(state, message string) *Element`
* `MetricCard(data MetricCardData) *Element`
* `KeyValueList(items []KeyValueItem) *Element`
* `ProcessList(items []ProcessItem) *Element`
* `Text(value string) *Element`
* `TextField(value string) *Element`
* `Button(label string) *Element`
* `Document(root *Element) schema.Document`

### 8.2 チェーンメソッド

* `(*Element).ID(value string) *Element`
* `(*Element).Action(value string) *Element`
* `(*Element).Title(value string) *Element`
* `(*Element).Placeholder(value string) *Element`
* `(*Element).Value(value string) *Element`
* `(*Element).Bool(value bool) *Element`
* `(*Element).Number(value float64) *Element`
* `(*Element).Step(value float64) *Element`
* `(*Element).DateValue(value string) *Element`
* `(*Element).State(value string) *Element`
* `(*Element).Options(values []schema.SelectOption) *Element`
* `(*Element).Spacing(value float64) *Element`
* `(*Element).Padding(value float64) *Element`
* `(*Element).Alignment(value string) *Element`
* `(*Element).Font(value string) *Element`
* `(*Element).Colour(value string) *Element`
* `(*Element).ColourToken(value string) *Element`
* `(*Element).Size(value float64) *Element`
* `(*Element).AccessibilityLabel(value string) *Element`
* `(*Element).AccessibilityHint(value string) *Element`
* `(*Element).AccessibilityValue(value string) *Element`
* `(*Element).ChartMin(value float64) *Element`
* `(*Element).ChartMax(value float64) *Element`
* `(*Element).ChartRange(min, max float64) *Element`
* `(*Element).ChartUnit(value string) *Element`
* `(*Element).ChartSeries(series []schema.LineChartSeries) *Element`
* `(*Element).ChartThresholds(thresholds []schema.LineChartThreshold) *Element`
* `(*Element).ChartXAxisMode(value string) *Element`
* `(*Element).ChartXAxisWindow(value int) *Element`
* `(*Element).ChartHeight(value float64) *Element`
* `(*Element).Child(children ...*Element) *Element`

`Child()` は `nil` 要素を無視して追加します。

### 8.3 サンプル

```go
root := ui.VStack(
	ui.Text("タイトル").ID("title"),
	ui.HStack(
		ui.Button("Primary").Action("primary_tap"),
		ui.Button("Secondary").Action("secondary_tap"),
	).Spacing(12),
).ID("root").Spacing(16)

doc := ui.Document(root)
```

### 8.4 標準コンポーネント用データ型

* `MetricCardData { Title, Value, Unit, SubValue, ValueColour }`
* `KeyValueItem { Key, Value, ValueColour }`
* `ProcessItem { Name, CPU, Memory, Status, StatusColour }`

## 9. 標準 Counter アプリ仕様

`runtime.NewCounterApp(title)` が提供する標準アクション:

* `increment`: カウント +1
* `decrement`: カウント -1
* `reset`: カウントを 0 に戻す
* `add_note`: `value` をメモ一覧に追加（空白のみは無視）

補足:

* Event Log は最大 30 件を保持
* Notes 初期値は `Stargrace Framework` と `Phase 4`
* 未対応アクションは無視（再レンダリングなし）

## 10. 折れ線グラフサンプル仕様

`--mode linechart` が提供する挙動:

* 初回に全体 `render` を送信
* 1 秒ごとに CPU/Memory の 2 系列値を更新
* 自動差分で変更ノードのみ `patch` 更新
* `min/max/unit/series/thresholds/chart_x_axis_mode/chart_x_axis_window` は差分ノード内に含めて送信

横軸モード:

* `stretch`: サンプル数に応じて横軸スケールを再計算する
* `fixed`: 横軸幅を固定し、左端から線が伸びる

内部実装:

* 系列履歴は `HistoryBuffer` で最新 N 件を保持
* 更新ループは `PeriodicLoop` で 1 秒間隔実行
* 値表示は `FormatValueWithUnit` で統一フォーマット

## 11. Task Manager サンプル仕様

`--mode taskmanager` が提供する挙動:

* 初回に全体 `render` を送信
* 1 秒ごとに CPU/Memory/Disk/Network と統計値を更新
* 左カラムに小型グラフ付きタブを表示
* 右カラムに選択中タブの大型グラフを表示
* タブ押下イベント（`task_select_*`）で選択対象を切り替え
* 自動差分で変更ノードのみ `patch` 更新

内部実装:

* `runtime.TaskManagerApp` が疑似メトリクスを生成
* CPU 履歴は `HistoryBuffer` で固定長保持
* レイアウトは「左タブ群 + 右選択グラフ/統計」の 2 カラム

## 12. ダッシュボードサンプル仕様

`--mode dashboard` が提供する挙動:

* 初回に全体 `render` を送信
* 1 秒ごとにメトリクスとプロセス情報を更新
* 自動差分で変更ノードのみ `patch` 更新
* 標準コンポーネント `MetricCard` `KeyValueList` `ProcessList` を利用

## 13. Workbench サンプル仕様

`--mode workbench` が提供する挙動:

* `home` / `settings` / `jobs` の画面遷移を `navigationstack` で切替
* `settings` で `toggle` / `picker` / `slider` / `datepicker` を操作
* `settings` のメール入力で `validation` ノードによる required/email 検証を表示
* `jobs` で `asyncstate` を `idle/loading/success/error` へ遷移
* 入力イベントは typed payload（`bool` / `number` / `string`）を送信

## 14. `.app` バンドル構成

`make bundle-app` 実行時の出力:

```text
dist/
  Stargrace.app/
    Contents/
      Info.plist
      MacOS/
        StargraceRenderer
        stargrace-controller
      Resources/
```

### 13.1 `scripts/build_app.sh` オプション

* `--app-name NAME`
* `--bundle-id ID`
* `--output-dir DIR`
* `--no-sign`（ad-hoc 署名をスキップ）

## 14. 既知の制約（Phase 4+）

* シリアライズ方式は binary plist 固定（MessagePack / Protocol Buffers 未導入）
* 差分更新はノード ID ベース比較で、順序変化に対する最適化は限定的
* notarization / Developer ID 署名は未対応
* インスペクターは開発用途であり、永続保存やフィルタリングは未対応
* iOS / iPadOS は埋め込み Controller 前提で、Renderer からの外部プロセス起動は対象外
