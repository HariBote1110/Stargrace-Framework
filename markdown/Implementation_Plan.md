# Implementation Plan: 開発起動フロー整備（`make dev`）

## 1. スコープ

* 対象: 1 コマンド起動導線、起動パラメータの統一、確認手順の簡略化。
* 非対象: 自動リロード、差分レンダリング、イベント返送。

## 2. 実装方針

### Go Controller

* 既存 `stargrace-controller` はそのまま利用し、起動パラメータを `scripts/dev.sh` から注入する。

### Swift Renderer

* 既存 `swift run` 導線を維持し、環境変数で Controller のモード・メッセージを受け取る。

### 実行補助

* `scripts/dev.sh` を追加する。
* `Makefile` に `dev` ターゲットを追加し、`make dev` を標準開発コマンドにする。
* `run-renderer` は互換性のため `dev` に委譲する。

## 3. 受け入れ検証

* Go ビルド検証: `make build-controller`
* Swift ビルド検証: `make build-renderer`
* 開発起動検証: `make dev`
* テキストフォールバック検証: `make dev-text`
