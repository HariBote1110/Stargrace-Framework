# Walk Through: Phase 1 の動作確認

## 前提

* macOS 上で `go` と `swift` が利用可能であること。
* GUI アプリを起動できるセッションであること。

## 手順

1. Go Controller をビルドする。

```bash
make build-controller
```

2. Swift Renderer をビルドする。

```bash
make build-renderer
```

3. Renderer を起動し、同時に Controller からメッセージを送る。

```bash
make run-renderer
```

4. Renderer のウィンドウ内に Controller から送信した文字列が表示されることを確認する。

## 補助確認

Controller のみを単体実行する場合:

```bash
make run-controller
```

このコマンドは、指定ソケットで待受中の Renderer に 1 メッセージ送信する。
