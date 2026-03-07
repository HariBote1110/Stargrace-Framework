# Implementation Plan: linechart 複数系列・しきい値対応

## 1. スコープ

* 対象: `linechart` スキーマ拡張、Go UI DSL 拡張、Controller linechart モード拡張、Renderer 描画拡張。
* 非対象: ノード差分更新プロトコル、持続接続以外の通信方式変更、ダッシュボード新規コンポーネント追加。

## 2. 実装方針

### スキーマ拡張

* `schema.Node` に `min` `max` `unit` `series` `thresholds` を追加する。
* 既存 `values` は残し、`series` が未指定のときは従来描画にフォールバックさせる。

### Go UI DSL 拡張

* `LineChartWithSeries()` と `ChartRange()` `ChartUnit()` `ChartSeries()` `ChartThresholds()` を追加する。
* `ChartSeries()` で先頭系列を `values` へ複製し、古い Renderer でも最低限表示可能にする。

### Controller linechart 拡張

* `runtime.LineChartApp` を複数系列対応へ変更する。
* 標準で `CPU` `Memory` の 2 系列を保持し、1 秒ごとに値を更新する。
* デフォルトしきい値（High/Critical）を送信する。

### Renderer 描画拡張

* `linechart` ノードで `series` を優先描画し、未指定時のみ `values` を使用する。
* 複数折れ線としきい値破線を描画し、凡例に最新値を表示する。
* `min/max/unit` を軸ラベルと値フォーマットに反映する。

## 3. 受け入れ検証

* テスト検証: `go test ./...`
* ビルド検証: `swift build --package-path ./renderer`
* 実機確認: `MODE=linechart make dev` で 2 系列としきい値線が 1 秒更新されること。
* 互換確認: `values` のみを送る既存 payload でも描画されること。
