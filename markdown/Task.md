# Task: linechart 横軸モード分離（伸長 / 固定）

## 背景

現行の `linechart` は系列値を表示できるが、横軸の振る舞いを用途別に切り替えられない。  
監視用途では「サンプル増加に合わせて横軸全体を再スケール」する見せ方と、  
「横軸幅を固定し、データが無い状態から左端で線が生えて伸びる」見せ方を使い分けたい。

## 目的

以下を追加する。

1. `stretch` モード: サンプル数に応じて横軸を伸長させる
2. `fixed` モード: 横軸幅を固定し、サンプル増加に合わせて左端から線を伸ばす
3. Controller / Schema / Renderer で同じモード指定を扱える状態にする

## 完了条件

* `linechart` ノードに横軸モード情報が追加される。
* Controller の `linechart` 実行時に横軸モードを指定できる。
* Renderer が `stretch` と `fixed` の両モードで異なる x 座標計算を行う。
* `MODE=linechart` と `MODE=linechart-fixed` の両方で描画差が確認できる。
* 既存モード（`counter` `dashboard` `workbench`）の後方互換を維持する。
* `go test ./...` と `swift build --package-path ./renderer` が成功する。
