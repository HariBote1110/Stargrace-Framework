# Walk Through: Phase 2 の動作確認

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

3. Renderer を起動し、同時に Controller から SDUI ドキュメントを送る。

```bash
make run-renderer
```

4. Renderer のウィンドウ内に、次の 4 種類が描画されることを確認する。

* `VStack`
* `HStack`
* `Text`
* `Button`

## 補助確認

プレーンテキストのフォールバック確認:

```bash
make build-controller
./bin/stargrace-controller --socket /tmp/stargrace.sock --mode text --message "plain text fallback"
```

このコマンドは、指定ソケットで待受中の Renderer に非 JSON 文字列を送り、テキスト表示へフォールバックさせる。
