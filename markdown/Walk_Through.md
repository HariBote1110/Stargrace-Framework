# Walk Through: 開発起動（`make dev`）

## 前提

* macOS 上で `go` と `swift` が利用可能であること。
* GUI アプリを起動できるセッションであること。

## 手順

1. 依存環境が利用可能かを確認する。

```bash
go version
swift --version
```

2. 1 コマンドで開発起動する。

```bash
make dev
```

3. Renderer のウィンドウ内に、次の 4 種類が描画されることを確認する。

* `VStack`
* `HStack`
* `Text`
* `Button`

## 補助確認

## 補助確認

プレーンテキストのフォールバックを確認する場合:

```bash
make dev-text MESSAGE="plain text fallback"
```

任意のメッセージで試す場合:

```bash
make dev MESSAGE="Counter ready"
```
