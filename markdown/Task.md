# Task: Phase 3 双方向インタラクション（Counter）

## 背景

`project.md` の Phase 3 として、Swift から Go へイベントを返送し、Go の状態更新に追従して再レンダリングできる最小系を実装する。

## 目的

* Swift の `Button` タップが Go 側 Event Hub に通知されること。
* Go の状態（Counter）更新後に Renderer へ再レンダリングを送信できること。
* `make dev` 1 コマンドで Counter アプリの反復確認ができること。

## 完了条件

* Go 側に Counter 状態管理と Event Hub が追加される。
* Swift 側に Event Forwarder が追加される。
* `make dev` 起動後、`+1/-1/Reset` クリックで `Count` 表示が更新される。
