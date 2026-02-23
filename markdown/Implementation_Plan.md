# Implementation Plan: Phase 1 PoC

## 1. スコープ

* 対象: UDS での一方向通信（Go -> Swift）と最小 UI 表示。
* 非対象: 差分レンダリング、双方向イベント、複雑コンポーネント。

## 2. 実装方針

### Go Controller

* `controller/cmd/stargrace-controller/main.go` に単体実行可能な CLI を用意する。
* 引数 `--socket` `--message` を受け取り、UDS に接続して 1 メッセージ送信する。
* Renderer 起動待ちを吸収するため、接続リトライを持たせる。

### Swift Renderer

* `renderer` を Swift Package として構築する。
* `SwiftUI App` 内に UDS サーバーを内包し、受信文字列を `Text` に反映する。
* `STARGRACE_CONTROLLER_PATH` が設定されている場合のみ Go プロセスを起動する。

### 実行補助

* `Makefile` を追加し、ビルドと起動を短いコマンドで実行可能にする。

## 3. 受け入れ検証

* Go ビルド検証: `make build-controller`
* Swift ビルド検証: `make build-renderer`
* 統合起動検証: `make run-renderer`
