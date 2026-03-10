# Task: Windows Task Manager 風パフォーマンス画面の追加

## 背景

既存の `linechart` / `dashboard` は汎用サンプルとしては有効だが、  
OS 標準ツールに近い情報密度とレイアウトの参考実装が不足している。

## 目的

以下を追加する。

1. `taskmanager` モード（Windows Task Manager 風のパフォーマンス画面）
2. CPU の固定横軸リアルタイムチャート
3. サイド指標（CPU/Memory/Disk/Network）と詳細統計の同時表示

## 完了条件

* Controller CLI に `taskmanager` モードが追加される。
* 初回 `render` 後、1 秒ごとに `patch` 更新される。
* 画面に CPU チャート、サイド指標、詳細統計が表示される。
* 既存モード（`counter` `linechart` `dashboard` `workbench`）の後方互換を維持する。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
