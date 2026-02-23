# Task: Phase 4 `.app` バンドル配布基盤

## 背景

`project.md` の Phase 4 に進み、個人利用を前提とした `.app` バンドル生成導線を整備する。

## 目的

* `make bundle-app` で配布可能な `.app` を生成できること。
* `.app` 内の Renderer が同梱 Controller を自動起動できること。
* `make run-app` で生成済みバンドルをそのまま起動できること。
* `List` `ScrollView` `TextField` を Counter 画面に組み込み、双方向イベントで更新できること。
* ネイティブメニューバーから Counter 操作と外観（システム/ライト/ダーク）切替ができること。

## 完了条件

* `scripts/build_app.sh` が追加される。
* `dist/Stargrace.app/Contents/MacOS/` に `StargraceRenderer` と `stargrace-controller` が配置される。
* 環境変数未設定でも `.app` 起動時に Controller が検出される。
* `TextField` の Enter 送信でメモが `List` に追加される。
* `CommandMenu` から `+1/-1/Reset` と外観切替が機能する。
