# Task: linechart 複数系列・しきい値対応

## 背景

通信基盤の持続接続化は完了したため、次はダッシュボード用途に向けて
`linechart` ノードの表現力を拡張する。
単一 `values` 配列だけでは、複数系列表示や運用しきい値表示を表現しづらい。

## 目的

* `schema.Node` の `linechart` に `min/max/unit/series/thresholds` を追加する。
* 既存 `values` は維持し、後方互換を保ったまま段階移行できるようにする。
* Controller `linechart` モードを CPU/Memory の 2 系列送信へ拡張する。
* Renderer の折れ線グラフ描画を複数系列・しきい値線表示へ対応する。

## 完了条件

* Go UI DSL から複数系列・しきい値を設定できる。
* `--mode linechart` が 1 秒ごとに 2 系列を更新し、`linechart` ノードへ送る。
* Renderer で複数線としきい値線、`min/max/unit` ラベルが表示される。
* 既存 `values` のみ送信でも折れ線グラフが表示される。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
