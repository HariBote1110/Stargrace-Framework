# Implementation Plan: 実用機能強化（第1弾）

## 1. スコープ

* 対象:
  * 画面遷移ノードと Router 状態
  * 入力ノード（toggle / picker / slider / datepicker）
  * 非同期状態ノード（asyncstate）
  * 自動 Diff/Patch 生成ユーティリティ
  * Renderer インスペクター UI
* 非対象:
  * 新規 IPC プロトコル導入
  * 認証・永続化機能

## 2. 実装方針

### 2.1 Schema / DSL

* `schema.ComponentType` に新種別を追加する。
* `schema.Node` に入力系と画面遷移系のフィールドを追加する。
* `ui` パッケージに `NavigationStack` `Screen` `Toggle` `Picker` `Slider` `DatePicker` `AsyncState` を追加する。

### 2.2 Runtime

* `runtime.WorkbenchApp` を追加し、以下を状態管理する。
  * 現在ルート（`home` / `settings` / `jobs`）
  * 入力状態（toggle, picker, slider, date）
  * 非同期ジョブ状態（idle/loading/success/error）
* `--mode workbench` で起動できるように Controller CLI を拡張する。

### 2.3 自動 Diff/Patch

* `runtime.BuildPatchDocument(previous, next)` を実装する。
* ノード ID をキーに、旧新ツリーの差分を抽出して `PatchDocument` を生成する。
* `linechart` `dashboard` `workbench` の更新で共通利用する。

### 2.4 Renderer

* 新ノード種別を `DynamicNodeView` で描画する。
* 入力ノードは `EventMessage` を送信し Controller 側へ値を渡す。
* インスペクター表示（シート）を追加し、以下を表示する。
  * 直近 render/patch の概要
  * 直近イベント送信履歴
  * 最後に受信した payload の簡易 dump

### 2.5 テスト

* `ui` の新 DSL テストを追加する。
* `runtime` の `WorkbenchApp` と diff 生成テストを追加する。
* 既存テストの期待値（patch 件数など）を必要に応じて更新する。

## 3. 受け入れ検証

* `go test ./...`
* `swift build --package-path ./renderer`
* 実行確認:

```bash
MODE=workbench make dev
```

* 確認項目:
  * 画面遷移（home/settings/jobs）
  * Toggle / Picker / Slider / DatePicker の更新反映
  * 非同期状態の loading -> success/error 遷移
  * インスペクターで render/patch/event の履歴確認
