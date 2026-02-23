# Implementation Plan: Phase 2 SDUI 基礎実装

## 1. スコープ

* 対象: 共通スキーマ定義、Go DSL、4 基本コンポーネントの描画。
* 非対象: イベントの Go 返送、差分レンダリング、MessagePack 置換。

## 2. 実装方針

### Go Controller

* `controller/stargrace/schema` に送受信 JSON スキーマを定義する。
* `controller/stargrace/ui` にメソッドチェーン型 DSL を実装する。
* `stargrace-controller` は `--mode render` を既定とし、DSL で組んだツリーを JSON 送信する。

### Swift Renderer

* 受信ペイロードを `RenderDocument` としてデコードする。
* `Component Mapper` で `VStack`, `HStack`, `Button`, `Text` を再帰描画する。
* JSON デコードに失敗した場合は Phase 1 互換でテキスト表示にフォールバックする。

### 実行補助

* 既存 `Makefile` の `run-renderer` で Controller 自動起動まで含めて確認する。

## 3. 受け入れ検証

* Go ビルド検証: `make build-controller`
* Swift ビルド検証: `make build-renderer`
* 統合起動検証: `make run-renderer`
* フォールバック検証: `make run-controller SOCKET_PATH=/tmp/stargrace.sock` と `--mode text` の組み合わせでプレーンテキスト表示を確認する。
