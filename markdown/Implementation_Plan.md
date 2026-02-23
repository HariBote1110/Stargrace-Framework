# Implementation Plan: Phase 3 双方向インタラクション

## 1. スコープ

* 対象: Button イベント返送、Go 状態更新、再レンダリング。
* 非対象: 差分レンダリング、MessagePack 置換、永続化。

## 2. 実装方針

### Go Controller

* `counter` モードを既定にし、初回レンダリング後に Event Hub を待受する。
* Event Hub は `event socket` でイベント JSON (`type=event`) を受け取る。
* 受信イベントに応じて Counter 状態を更新し、RenderDocument を再送する。

### Swift Renderer

* `Button` タップ時に Event Forwarder で `event socket` へアクション送信する。
* Go から届いた `render` メッセージを再描画し続ける。

### 実行補助

* `make dev` で render/event の 2 ソケットを同時に配線する。
* `MODE` の既定を `counter` とし、1 コマンドで双方向確認できるようにする。

## 3. 受け入れ検証

* Go ビルド検証: `make build-controller`
* Swift ビルド検証: `make build-renderer`
* テスト検証: `go test ./...`
* 開発起動検証: `make dev`
