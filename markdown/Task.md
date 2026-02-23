# Task: Phase 2 SDUI 基礎実装

## 背景

`project.md` で定義したロードマップの Phase 2 に進み、SDUI の最小系として共通スキーマと基本コンポーネント描画を実装する。

## 目的

* Go 側でメソッドチェーン形式の DSL から UI ツリーを組み立てられること。
* 共通スキーマ（JSON）として `render` メッセージを送信できること。
* Swift 側 Renderer が `VStack`, `HStack`, `Button`, `Text` を動的描画できること。

## 完了条件

* `controller/stargrace/schema` と `controller/stargrace/ui` が追加される。
* `stargrace-controller` が DSL で構築した JSON ドキュメントを UDS 経由で送信できる。
* `make run-renderer` で起動したウィンドウに、スタック + テキスト + ボタンが表示される構造になっている。
