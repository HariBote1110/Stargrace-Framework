# Implementation Plan: Controller 側ユーティリティ整備

## 1. スコープ

* 対象: 履歴バッファ、定期更新ループ、単位付き値フォーマットの共通化。
* 非対象: 通信プロトコル変更、Renderer 描画仕様変更、新規コンポーネント追加。

## 2. 実装方針

### 履歴バッファ

* `HistoryBuffer` を `runtime` に追加する。
* 追加・末尾取得・コピー取得 API を提供する。
* 指定容量を超えた古い値は自動破棄する。

### 定期更新ループ

* `PeriodicLoop` を `runtime` に追加する。
* `Run(context.Context, onTick)` で定期実行を共通化する。
* `linechart` の更新ループを `Ticker` 直書きから置換する。

### 単位付きフォーマット

* `FormatValueWithUnit` を `runtime` に追加する。
* 整数相当は `%.0f`、それ以外は `%.1f` で出力する。
* linechart の最新値表示で同関数を使用する。

### linechart 統合

* 系列ごとの `[]float64` 管理を `HistoryBuffer` へ置き換える。
* summary 生成で `FormatValueWithUnit` を使用する。
* 既存 `render` / `patch` 出力は維持する。

## 3. 受け入れ検証

* テスト検証: `go test ./...`
* ビルド検証: `swift build --package-path ./renderer`
* 実機確認: `MODE=linechart make dev` で 1 秒更新が継続し、表示値が崩れないこと。
* 互換確認: `counter` モードを含む既存挙動に回帰がないこと。
