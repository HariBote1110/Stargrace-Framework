# Task: iOS 表示崩れ緩衝レイヤー

## 背景

macOS 向け前提で組んだ SDUI レイアウトをそのまま iOS で表示すると、横方向の詰まりや縦方向の切れが発生しやすい。
アプリ側で個別調整を強いるのではなく、Renderer 側で一定の自動緩衝を入れる。

## 目的

* iOS のコンパクト幅で、崩れやすい `hstack` を安全側レイアウトへ自動フォールバックする。
* iOS では画面全体をスクロール可能にし、縦方向オーバーフローで UI が欠けないようにする。
* iOS で過密になりやすいメタ情報（ソケットパス表示）を抑制し、主要操作を優先表示する。
* `list` `scrollview` `button` `textfield` の見た目と操作性を iOS 向けに調整する。

## 完了条件

* `renderer/Sources/StargraceRenderer/StargraceApp.swift` に iOS 緩衝ロジックが実装される。
* iOS コンパクト幅で `hstack` が縦積みフォールバックされる。
* iOS で `ScrollView` ラップされ、長い画面でも下部操作へ到達できる。
* `swift build --package-path ./renderer` が成功する。
