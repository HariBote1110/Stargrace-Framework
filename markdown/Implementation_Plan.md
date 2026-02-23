# Implementation Plan: Phase 4 `.app` バンドル配布基盤

## 1. スコープ

* 対象: `.app` バンドル生成、同梱バイナリ起動、配布手順の定義、UI コンポーネント拡張、外観・メニューバー対応。
* 非対象: notarization、Developer ID 証明書運用、差分レンダリング。

## 2. 実装方針

### Go Controller

* 既存 Controller バイナリを `Contents/MacOS/stargrace-controller` に同梱する。
* `event.value` を扱える Event Hub に拡張し、`add_note` で `TextField` 入力を状態へ反映する。
* Counter 画面で `List` と `ScrollView` を使うためのデータを RenderDocument に含める。

### Swift Renderer

* `STARGRACE_CONTROLLER_PATH` が未設定の場合でも、実行バイナリの隣にある `stargrace-controller` を検出して起動する。
* `list` `scrollview` `textfield` を `Component Mapper` に追加する。
* `CommandMenu` を追加し、`+1/-1/Reset` と外観切替を提供する。
* `AppearanceMode` を保持し、システム/ライト/ダークを `preferredColorScheme` に反映する。

### 実行補助

* `scripts/build_app.sh` で release ビルド、Info.plist 生成、バンドル組み立て、ad-hoc 署名を一括実施する。
* `Makefile` に `bundle-app` / `run-app` を追加し、配布確認を簡略化する。

## 3. 受け入れ検証

* 生成検証: `make bundle-app`
* 起動検証: `make run-app`
* テスト検証: `go test ./...`
* ビルド検証: `swift build --package-path ./renderer`
* UI 検証: メモ入力で `List` が増えること、`Event Log` が `ScrollView` で表示されること、メニュー外観切替が反映されること。
