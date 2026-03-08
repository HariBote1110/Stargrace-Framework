# Task: Controller 側ユーティリティ整備

## 背景

差分更新導入後、Controller 側の内部処理を再利用しやすくするために
履歴保持・定期ループ・値フォーマットを共通ユーティリティとして切り出す。

## 目的

* `HistoryBuffer` を導入し、系列履歴の保持ロジックを共通化する。
* `PeriodicLoop` を導入し、定期更新ループを共通化する。
* `FormatValueWithUnit` を導入し、値表示フォーマットを共通化する。
* linechart 実装で上記ユーティリティを実使用する。

## 完了条件

* `HistoryBuffer` の保持件数制御と取り出し API が提供される。
* `PeriodicLoop` で linechart の 1 秒更新が動作する。
* `FormatValueWithUnit` により linechart の最新値表示が統一される。
* 既存の差分更新経路（`patch`）は維持される。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
