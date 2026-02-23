# Task: Phase 1 PoC「Hello Stargrace」実装開始

## 背景

`project.md` で定義したロードマップの Phase 1 に着手し、Go から SwiftUI へ文字列を送って表示できる最小実装を作る。

## 目的

* Go 側 Controller が UDS 経由で文字列を送信できること。
* Swift 側 Renderer が UDS を待ち受け、受信文字列をウィンドウ上に表示できること。
* Renderer が必要に応じて Controller を子プロセスとして起動できること。

## 完了条件

* `go build ./controller/cmd/stargrace-controller` が成功する。
* `swift build --package-path ./renderer` が成功する。
* `make run-renderer` の実行で、ウィンドウに Go から送信した文字列が表示される実装構造になっている。
