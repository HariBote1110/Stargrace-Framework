# Walk Through: Phase 4 `.app` 生成と起動

## 前提

* macOS 上で `go` と `swift` が利用可能であること。
* GUI アプリを起動できるセッションであること。

## 手順

1. 依存環境が利用可能かを確認する。

```bash
go version
swift --version
```

2. `.app` バンドルを生成する。

```bash
make bundle-app
```

3. 生成物を確認する。

```bash
ls -la dist/Stargrace.app/Contents/MacOS
```

4. バンドルを起動する。

```bash
make run-app
```

5. 起動後に `+1` `-1` `Reset` をクリックし、`Count` が更新されることを確認する。
6. `TextField` に任意文字列を入力して Enter を押し、`Notes` の `List` に追加されることを確認する。
7. `Event Log` が `ScrollView` 内で更新されることを確認する。
8. メニューバー `Stargrace` から `外観` を切り替え、ライト/ダーク表示が反映されることを確認する。

## 補助確認

署名を省略して生成する場合:

```bash
./scripts/build_app.sh --no-sign
```

バンドル識別子と出力先を変更する場合:

```bash
./scripts/build_app.sh --bundle-id com.example.stargrace --output-dir ./artifacts
```
