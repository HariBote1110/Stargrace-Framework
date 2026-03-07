# Implementation Plan: iOS 表示崩れ緩衝レイヤー

## 1. スコープ

* 対象: iOS 表示時のレイアウト崩れ緩衝、コンパクト幅の自動フォールバック、操作性を落とさない表示調整。
* 非対象: スキーマ拡張、Controller 側 DSL 仕様変更、差分レンダリング最適化。

## 2. 実装方針

### ContentView のプラットフォーム適応

* iOS では `mainContent` 全体を `ScrollView` でラップし、縦方向で切れない構成にする。
* macOS の `minWidth` `minHeight` 制約は維持し、既存デスクトップ表示は崩さない。
* iOS コンパクト幅ではソケットパス表示を省略し、主要情報（状態・アクション）を優先する。

### DynamicNodeView の自動緩衝

* iOS コンパクト幅で `hstack` 子要素が多い場合は `vstack` に自動フォールバックする。
* `list` と `scrollview` の高さレンジをコンパクト幅向けに縮小し、縦方向圧迫を抑える。
* iOS コンパクト幅では `button` を `bordered` に落として横方向圧迫を軽減する。
* `text` は縦方向の可読性を優先し、行折返しで欠けにくくする。

### 入力体験

* `textfield` は iOS で `.submitLabel(.done)` を適用し、送信操作を明確化する。

## 3. 受け入れ検証

* ビルド検証: `swift build --package-path ./renderer`
* テスト検証: `go test ./...`
* UI 検証 (iOS): コンパクト幅で `hstack` が縦積みへフォールバックし、下部要素までスクロール到達できること。
* UI 検証 (macOS): 既存 Counter 画面の見た目と操作（+1/-1/Reset、メモ追加）が維持されること。
