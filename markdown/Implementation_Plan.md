# Implementation Plan: 実用機能強化（第2弾）

## 1. スコープ

* 対象:
  * 検証ノード（validation）と入力検証ユーティリティ
  * テーマトークン（colour_token）解決
  * アクセシビリティ属性（label / hint / value）
* 非対象:
  * 新規 IPC プロトコル導入
  * 認証・永続化機能

## 2. 実装方針

### 2.1 Schema / DSL

* `schema.ComponentType` に `validation` を追加する。
* `schema.Node` に `colour_token` とアクセシビリティ属性を追加する。
* `ui` パッケージに `ValidationMessage` と関連チェーン API を追加する。

### 2.2 Runtime

* `runtime.ValidateRequired` と `runtime.ValidateEmail` を追加する。
* `runtime.WorkbenchApp` にメール入力状態と検証結果を追加する。
* `settings` 画面へ `TextField` + `ValidationMessage` を組み込み、検証結果を反映する。

### 2.3 Renderer

* `validation` ノードの描画コンポーネントを追加する。
* `colour_token` を `Color` へマッピングし、Node スタイル適用で優先解決する。
* アクセシビリティ属性を `accessibilityLabel` `accessibilityHint` `accessibilityValue` へ反映する。

### 2.4 テスト

* `ui` の新 DSL テストを追加する。
* `runtime` の validation テストと `WorkbenchApp` の検証テストを追加する。
* 既存テストが引き続き成功することを確認する。

## 3. 受け入れ検証

* `go test ./...`
* `swift build --package-path ./renderer`
* 実行確認:

```bash
MODE=workbench make dev
```

* 確認項目:
  * `settings` のメール入力で `validation` が success/error に変化する
  * テーマトークン指定のテキスト colour がライト/ダークで適切に変化する
  * アクセシビリティ属性が適用される
