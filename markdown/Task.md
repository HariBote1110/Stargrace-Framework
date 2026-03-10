# Task: Windows Task Manager 風パフォーマンス画面の追加

## 背景

既存の `linechart` / `dashboard` は汎用サンプルとしては有効だが、  
OS 標準ツールに近い情報密度とレイアウトの参考実装が不足している。

## 目的

以下を追加する。

1. `taskmanager` モード（Windows Task Manager 風のパフォーマンス画面）
2. 左カラムに小型グラフ付きタブ（CPU/Memory/Disk/Ethernet）
3. 右カラムに選択中タブの大きなグラフと詳細統計表示

## 完了条件

* Controller CLI に `taskmanager` モードが追加される。
* 初回 `render` 後、1 秒ごとに `patch` 更新される。
* タブ選択で右側の大グラフ対象が切り替わる。
* 左側に小型グラフ付きタブが表示される。
* 既存モード（`counter` `linechart` `dashboard` `workbench`）の後方互換を維持する。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
