# Task: 開発起動フロー整備（`make dev`）

## 背景

実装確認を `npm run dev` / `wails dev` のように 1 コマンドで行える状態にし、反復開発の起点を作る。

## 目的

* `make dev` で Renderer と Controller の起動が完結すること。
* モードやメッセージなどを引数/変数で切り替えられること。
* 開発者が最小手順で動作確認できるドキュメントが整備されること。

## 完了条件

* `scripts/dev.sh` が追加され、ビルドと起動を一括実行できる。
* `Makefile` に `dev` ターゲットが追加される。
* `markdown/Walk_Through.md` で `make dev` の確認手順が示される。
