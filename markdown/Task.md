# Task: typed Event payload と持続接続フレーミング導入

## 背景

高頻度更新を前提にすると、`Event.value string` のみでは拡張性が低く、毎回 `Dial` する通信方式はオーバーヘッドが大きい。
改善案の第 1 段として、イベント表現と通信基盤を先に強化する。

## 目的

* `schema.Event` に型付き `payload` を追加し、既存 `value` と後方互換を維持する。
* Controller -> Renderer を持続接続 + length-prefix フレーミングで送信できるようにする。
* Renderer -> Controller の Event 送信も持続接続 + フレーミングへ移行する。
* 旧方式（接続ごと単発送信）も受信側で継続受理できるようにする。

## 完了条件

* `schema.Event` に `payload` が追加され、`payload.string` を既存 `add_note` で利用できる。
* `counter` / `linechart` モードが持続接続のフレーミング送信へ切り替わる。
* Renderer `UnixSocketServer` がフレーム複数受信と legacy 生 payload の両方を処理できる。
* Renderer `EventForwarder` が持続接続 + フレーミング送信で動作する。
* `swift build --package-path ./renderer` と `go test ./...` が成功する。
