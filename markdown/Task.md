# Task: 実用機能強化（画面遷移 / 入力拡張 / 非同期状態 / 自動差分 / インスペクター）

## 背景

Phase 4 時点の Stargrace は単画面中心の実装であり、実アプリへ展開するには
画面遷移、入力 UI の種類、非同期処理状態、差分送信の自動化、可観測性が不足している。

## 目的

以下をこの順で追加する。

1. 画面遷移（Router / Stack）
2. 入力コンポーネント拡張（Toggle / Picker / Slider / DatePicker）
3. 非同期状態モデル（loading / success / error）
4. 汎用 Diff/Patch 自動生成
5. 開発者向けインスペクター（受信 render/patch/event の可視化）

## 完了条件

* Schema と UI DSL に新機能の表現が追加される。
* Controller にサンプルモード（`--mode workbench`）を追加し、画面遷移・入力拡張・非同期状態を確認できる。
* 既存の `linechart` `dashboard` は手書き patch ではなく自動差分生成を使って更新できる。
* Renderer で新ノードの描画とイベント送信が可能になる。
* Renderer 上でインスペクターを開き、直近受信 payload とイベントを確認できる。
* 既存モード（`counter` `linechart` `dashboard`）の後方互換を維持する。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
