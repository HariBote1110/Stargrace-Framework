# Implementation Plan: typed Event payload と持続接続フレーミング導入

## 1. スコープ

* 対象: Event payload 拡張、送受信のフレーミング化、持続接続化、後方互換処理。
* 非対象: ノード差分更新、複数系列 linechart プロパティ拡張、新規ダッシュボード部品追加。

## 2. 実装方針

### Event 拡張

* `schema.Event` に `payload` を追加する。
* `payload.string` と `value` の両対応で既存ロジックを壊さない。
* Renderer 送信時は `value` と `payload.string` を併記して段階移行可能にする。

### Controller 側通信

* `counter` / `linechart` は `persistentRenderSender` で接続を維持する。
* 4 byte length-prefix + payload のフレーム送信方式を採用する。
* 書き込み失敗時は接続を再確立して再送する。

### Event 受信互換

* Controller Event 受信側は framed / legacy を両方受理する。
* Renderer Render 受信側も framed / legacy を両方受理する。
* legacy は「最初のヘッダ不正時に接続全体を 1 ペイロード扱い」でフォールバックする。

### Renderer 側 Event 送信

* `EventForwarder` に持続接続を持たせ、フレーム単位で連続送信する。
* 送信失敗時は接続再確立して 1 回リトライする。

## 3. 受け入れ検証

* ビルド検証: `swift build --package-path ./renderer`
* テスト検証: `go test ./...`
* 開発起動検証: `MODE=counter make dev` と `MODE=linechart make dev`
* 互換検証: legacy 形式（単発送信）が受信側で引き続き処理されること。
