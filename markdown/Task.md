# Task: ダッシュボード標準コンポーネント整備

## 背景

ダッシュボード用途で再利用できる UI を素早く組めるようにするため、
`MetricCard` `KeyValueList` `ProcessList` を framework 標準の DSL として提供する。

## 目的

* `ui` パッケージに `MetricCard` `KeyValueList` `ProcessList` を追加する。
* 標準コンポーネントを使った `dashboard` モードを Controller に追加する。
* `dashboard` モードは初回 `render` + 定期 `patch` 更新で動作させる。
* 既存 `counter` `linechart` モードとの後方互換を維持する。

## 完了条件

* `ui` で標準コンポーネント API が公開される。
* `--mode dashboard` でメトリクス/要約/プロセス一覧を表示できる。
* `dashboard` がノード単位 `patch` 更新で継続更新される。
* 既存モードで回帰がない。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
