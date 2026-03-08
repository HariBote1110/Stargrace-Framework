# Implementation Plan: ダッシュボード標準コンポーネント整備

## 1. スコープ

* 対象: `MetricCard` `KeyValueList` `ProcessList` の DSL 追加、`dashboard` モード追加。
* 非対象: Renderer の新規ノード種別追加、通信方式変更。

## 2. 実装方針

### UI DSL 追加

* `ui` パッケージに dashboard 標準コンポーネントを追加する。
* 既存ノード（`vstack` `hstack` `list` `text`）へ展開して実装し、Renderer 互換を保つ。
* 空データ時のフォールバック表示も含める。

### DashboardApp

* `runtime.DashboardApp` を追加し、メトリクス値・プロセス一覧を保持する。
* `RenderDocument()` と `RenderPatchDocument()` を実装する。
* `PeriodicLoop` で 1 秒更新を行い、`patch` 更新を送信する。

### CLI / 開発導線

* `stargrace-controller --mode` に `dashboard` を追加する。
* `scripts/dev.sh` の mode ヘルプにも `dashboard` を追加する。

### テスト

* `ui` 標準コンポーネントの構造テストを追加する。
* `runtime.DashboardApp` の render/patch テストを追加する。
* 既存テストが引き続き通ることを確認する。

## 3. 受け入れ検証

* テスト検証: `go test ./...`
* ビルド検証: `swift build --package-path ./renderer`
* 実機確認: `MODE=dashboard make dev` でメトリクスとプロセス一覧が更新されること。
* 互換確認: `counter` `linechart` モードを含む既存挙動に回帰がないこと。
