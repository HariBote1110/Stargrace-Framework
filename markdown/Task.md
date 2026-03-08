# Task: 差分更新プロトコル（ノード単位更新）

## 背景

高頻度更新時に毎回ドキュメント全体を再送すると、送信量とデコード負荷が増える。
`linechart` のような連続更新では、変更ノードだけを送る差分更新が必要。

## 目的

* `render` に加えて `patch` メッセージを定義し、ノード単位更新を表現できるようにする。
* Controller linechart モードで初回のみ全体 `render`、以後は `patch` を送る。
* Renderer が既存ドキュメントへ `patch` を適用できるようにする。
* 従来の `render` 全体更新との後方互換を維持する。

## 完了条件

* `schema.PatchDocument` とノード更新エントリが追加される。
* `linechart` モードで 2 ノード（`line_chart` `chart_latest`）の差分更新が送信される。
* Renderer が `patch` を受信して既存ツリーへ適用し、再描画される。
* `render` のみ送信する既存経路はそのまま動作する。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
