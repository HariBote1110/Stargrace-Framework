# Task: 実用機能強化（第2弾: バリデーション / テーマトークン / アクセシビリティ）

## 背景

第1弾で画面遷移、入力拡張、非同期状態、自動差分、インスペクターを追加した。  
実運用向けには、フォーム入力品質、見た目の一貫性、アクセシビリティ対応が引き続き不足している。

## 目的

以下を追加する。

1. フォームバリデーション基盤（required / email の標準検証）
2. テーマトークン（`text.primary` などの意味的 colour 指定）
3. アクセシビリティ属性（label / hint / value）

## 完了条件

* Schema と UI DSL に `validation`、`colour_token`、アクセシビリティ属性が追加される。
* `workbench` の `settings` 画面でメール入力の検証結果を表示できる。
* Renderer がテーマトークンを解決して colour 反映できる。
* Renderer がアクセシビリティ属性を SwiftUI の accessibility 修飾子へ反映できる。
* 既存モード（`counter` `linechart` `dashboard`）の後方互換を維持する。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
