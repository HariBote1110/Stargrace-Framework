# Implementation Plan: ノード見た目プロパティ標準化

## 1. スコープ

* 対象: ノード共通スタイル項目追加、Go UI DSL 拡張、Renderer 共通スタイル適用。
* 非対象: 差分更新プロトコル、ダッシュボード新規コンポーネント、通信方式変更。

## 2. 実装方針

### スキーマ拡張（Node 共通）

* `schema.Node` に `padding` `alignment` `font` `colour` `size` を追加する。
* 任意項目として扱い、未指定時は従来挙動を維持する。

### Go UI DSL 拡張

* `Padding()` `Alignment()` `Font()` `Colour()` `Size()` を追加する。
* 既存チェーン API と同様にノードへ直接設定する。

### Renderer 共通適用

* `DynamicNodeView` でノード描画後に共通スタイルを一括適用する。
* `font + size` `colour` `padding` `alignment` の順で適用する。
* `colour` は色名と hex を受け付け、linechart 内色指定と解決ロジックを揃える。

### サンプル反映

* `runtime.LineChartApp` のタイトル/サブタイトル/グラフ周辺で新スタイル項目を利用する。
* 実際のレンダリングで標準化項目の効きを確認できる状態にする。

## 3. 受け入れ検証

* テスト検証: `go test ./...`
* ビルド検証: `swift build --package-path ./renderer`
* 実機確認: `MODE=linechart make dev` で `padding` `alignment` `font/size` `colour` が反映されること。
* 互換確認: スタイル未指定ノードで表示回帰がないこと。
