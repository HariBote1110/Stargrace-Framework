# Implementation Plan: linechart 横軸モード分離

## 1. スコープ

* 対象:
  * `linechart` ノードの横軸モード拡張
  * Controller のモード指定導線（CLI）
  * Renderer の x 座標計算分岐
  * 仕様書・検証手順の更新
* 非対象:
  * 新規チャート種別追加（棒/面など）
  * イベント駆動でのチャート操作 UI 追加

## 2. 実装方針

### 2.1 Schema / DSL

* `schema.Node` に以下を追加する。
  * `chart_x_axis_mode`（`stretch` / `fixed`）
  * `chart_x_axis_window`（固定モード時の横軸幅）
* `ui.Element` に以下のチェーン API を追加する。
  * `ChartXAxisMode(string)`
  * `ChartXAxisWindow(int)`

### 2.2 Runtime（Controller）

* `LineChartApp` に横軸モード状態を追加する。
  * 既定値は `stretch`
  * `SetXAxisMode` と `SetXAxisWindow` を追加
* `line_chart` ノード生成時に横軸モード情報を常に埋める。
* サブタイトルへ現在モードを表示し、確認しやすくする。

### 2.3 CLI

* `stargrace-controller` に以下を追加する。
  * `--chart-x-axis-mode`（`stretch` / `fixed`）
  * `--chart-x-axis-window`（整数）
* `--mode` に以下を追加する。
  * `linechart-fixed`
  * `linechart-stretch`

### 2.4 Renderer

* `ComponentNode` に横軸モード情報を追加する。
* `LineChartNodeView` の x 座標計算をモード分岐する。
  * `stretch`: サンプル数に合わせて全幅へ再スケール
  * `fixed`: 指定ウィンドウ幅を分母にして左端から伸長

### 2.5 テスト

* `ui` テストに横軸モードフィールド保持の検証を追加する。
* `runtime` テストにモード設定とノード反映の検証を追加する。
* 既存テストを維持し回帰がないことを確認する。

## 3. 受け入れ検証

* `go test ./...`
* `swift build --package-path ./renderer`
* 実行確認:

```bash
MODE=linechart MESSAGE="Stretch Mode" make dev
MODE=linechart-fixed MESSAGE="Fixed Mode" make dev
```

* 確認項目:
  * `stretch`: サンプル追加ごとに横軸スケールが伸長する
  * `fixed`: 横軸は固定で、左端から線が伸びる
  * 既存モードが従来どおり動作する
