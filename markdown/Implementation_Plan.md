# Implementation Plan: 差分更新プロトコル（ノード単位更新）

## 1. スコープ

* 対象: `patch` スキーマ追加、Controller linechart 差分送信、Renderer 差分適用処理。
* 非対象: 任意ノード追加/削除 API の高度化、差分圧縮、通信方式変更。

## 2. 実装方針

### スキーマ拡張

* `MessageType` に `patch` を追加する。
* `PatchDocument` と `NodePatch` を追加する。
* `NodePatch` は `id` と任意 `node` を持ち、ノード単位更新を表現する。

### Controller 送信経路

* `persistentRenderSender` に `SendPatch()` を追加する。
* linechart は初回 `render` 後に `patch` を定期送信する。
* `RenderPatchDocument()` で更新対象ノードのみ抽出して送信する。

### Renderer 受信経路

* `DecodedPayload` に `patch` ケースを追加する。
* `patch` 受信時は既存 `document` ツリーに ID ベースで更新を適用する。
* `render` と `fallback` の既存処理は維持する。

### 安全性

* `patch` 受信時に既存ドキュメントがない場合は無視する。
* 未知 ID の更新は破棄し、描画継続を優先する。

## 3. 受け入れ検証

* テスト検証: `go test ./...`
* ビルド検証: `swift build --package-path ./renderer`
* 実機確認: `MODE=linechart make dev` で初回描画後に差分更新が継続すること。
* 互換確認: `counter` モードの全体 `render` 更新が従来どおり動作すること。
