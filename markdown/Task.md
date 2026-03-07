# Task: ノード見た目プロパティ標準化

## 背景

linechart 拡張で描画情報は増えたが、ノード全体に共通して見た目を指定する手段が不足している。
`padding` `alignment` `font` `colour` `size` を共通化し、Controller から一貫して見た目制御できるようにする。

## 目的

* `schema.Node` に共通スタイル項目 `padding/alignment/font/colour/size` を追加する。
* Go UI DSL から同項目をチェーンで設定できるようにする。
* Renderer で同項目を共通適用し、`text` `button` `linechart` を含むノードで反映する。
* 既存ノード（スタイル未指定）は従来描画と互換を保つ。

## 完了条件

* Go 側で `Padding()` `Alignment()` `Font()` `Colour()` `Size()` が利用できる。
* Renderer が `padding` `alignment` `font/size` `colour` を共通適用する。
* `linechart` サンプルで新プロパティを実使用して表示差分を確認できる。
* スタイル未指定ノードで表示回帰がない。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
