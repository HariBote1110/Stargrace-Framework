# Implementation Plan: Task Manager 風サンプル

## 1. スコープ

* 対象:
  * `runtime.TaskManagerApp` の追加
  * `taskmanager` モードの CLI 組み込み
  * 仕様書と検証手順の更新
* 非対象:
  * 実プロセス情報の取得
  * タスク終了などの操作系機能

## 2. 実装方針

### 2.1 Runtime

* `TaskManagerApp` を追加し、以下を保持する。
  * CPU 利用率履歴（固定横軸チャート）
  * CPU/Memory/Disk/Network 指標
  * プロセス/スレッド/ハンドル数などの統計
* 1 秒ごとに擬似メトリクスを更新し、`patch` 差分送信に適した ID 付きノードを構築する。

### 2.2 UI 構成

* ルートは「タイトル + 2 カラム」構成とする。
  * 左: 小型グラフ付きタブ（CPU/Memory/Disk/Ethernet）
  * 右: 選択中タブの大グラフと統計
* `linechart` ノードの `chart_height` を使い、小型/大型グラフの高さを分離する。
* タブ押下イベントを `task_select_*` で扱い、選択状態を切り替える。

### 2.3 CLI

* `stargrace-controller --mode taskmanager` を追加する。
* `taskmanager` は `dashboard` と同様に「初回 render + 定期 patch」方式で送信する。

### 2.4 テスト

* `runtime/taskmanager_test.go` を追加し、以下を確認する。
  * 描画ドキュメントに必須ノードが存在する
  * 小型/大型チャートの設定が期待どおり反映される
  * タブ切替イベントで選択対象が変わる
  * patch 更新で主要ノード ID が含まれる

## 3. 受け入れ検証

* `go test ./...`
* `swift build --package-path ./renderer`
* 実行確認:

```bash
MODE=taskmanager MESSAGE="Task Manager Style" make dev
```

* 確認項目:
  * 左側に小型グラフ付きタブが表示される
  * タブ選択で右側の大型グラフ対象が切り替わる
  * 1 秒ごとに値が更新され続ける
  * 既存モードに回帰がない
