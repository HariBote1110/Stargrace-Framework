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

## iOS 表示崩れ緩衝の確認

1. iOS 向け IPA を生成する。

```bash
make bundle-ipa
```

2. 生成した `dist-ios/StargraceRenderer.ipa` を AltStore で再署名して端末へ入れる。
3. iPhone 縦向き（コンパクト幅）で起動し、`Count` 行の操作群が横詰まりせず縦積みになることを確認する。
4. 画面全体を縦スクロールして、`Notes` と `Event Log` まで到達できることを確認する。
5. `TextField` のキーボード送信ラベルが `完了` になっていることを確認する。

## 折れ線グラフサンプルの確認

1. 横軸伸長モード（`stretch`）で開発起動する。

```bash
MODE=linechart MESSAGE="Task Manager Style Graph" make dev
```

2. 初期サンプルが少ない状態から、更新ごとに線が全幅へ再スケールされることを確認する。
3. 次に横軸固定モード（`fixed`）で起動する。

```bash
MODE=linechart-fixed MESSAGE="Task Manager Style Graph (Fixed Axis)" make dev
```

4. データが無い状態から左端で線が生え、更新に合わせて右方向へ伸びることを確認する。
5. `CPU` と `Memory` の 2 系列が 1 秒ごとに更新されることを確認する。
6. しきい値線（`High` / `Critical`）が描画されることを確認する。
7. タイトルが太字・大きめサイズ、サブタイトル/最新値が副次色で表示されることを確認する。
8. ルートやグラフ周辺の余白（`padding`）が適用されていることを確認する。
9. 初回表示後も `line_chart` と `chart_latest` が継続更新されることを確認する（差分更新）。
10. `chart_latest` の値表示が単位付きで安定表示されることを確認する。
11. 反映レート上限を確認したい場合は `STARGRACE_RENDER_MAX_FPS=20` を併用する。

## Task Manager 風サンプルの確認

1. taskmanager モードで開発起動する。

```bash
MODE=taskmanager MESSAGE="Task Manager Style" make dev
```

2. 左カラムに `CPU` `Memory` `Disk` `Ethernet` 指標が表示されることを確認する。
3. 左カラムの `CPU` `Memory` `Disk` `Ethernet` タブに小型グラフが表示されることを確認する。
4. タブを切り替えると、右カラムの大型グラフタイトルと系列が選択項目へ切り替わることを確認する。
5. 稼働時間/プロセス/スレッド/ハンドル値が 1 秒ごとに更新されることを確認する。
6. 初回表示後にタブ群と大型グラフが差分更新され続けることを確認する。

## 通信基盤更新の確認

1. `MODE=counter make dev` で起動する。
2. `TextField` でメモを追加し、`add_note` が従来通り反映されることを確認する。
3. 連続で `+1` `-1` を実行し、操作遅延や送信失敗が増えていないことを確認する。
4. `MODE=linechart make dev` へ切り替え、持続接続で連続更新が継続することを確認する。

## ダッシュボード標準コンポーネントの確認

1. dashboard モードで開発起動する。

```bash
MODE=dashboard MESSAGE="Stargrace Dashboard" make dev
```

2. `MetricCard` 群（CPU/Memory/Network）が表示されることを確認する。
3. `Summary` が `KeyValueList` 表示で更新されることを確認する。
4. `Processes` が `ProcessList` 表示で更新されることを確認する。
5. 初回表示後に `metric_cards` `dashboard_summary` `process_list` が差分更新されることを確認する。

## Workbench 機能統合の確認

1. workbench モードで開発起動する。

```bash
MODE=workbench MESSAGE="Stargrace Workbench" make dev
```

2. `Home` `Settings` `Jobs` を切り替え、画面遷移が反映されることを確認する。
3. `Settings` で `Toggle` `Picker` `Slider` `DatePicker` を操作し、要約表示が更新されることを確認する。
4. `Settings` のメール入力へ無効形式（例: `invalid`）を入れて Enter し、`validation` が `error` になることを確認する。
5. 正しい形式（例: `user@example.com`）で Enter し、`validation` が `success` になることを確認する。
6. `Jobs` で `開始` `失敗` `成功` を押し、`asyncstate` が `loading` / `error` / `success` に遷移することを確認する。

## テーマトークンとアクセシビリティの確認

1. 外観をライト/ダークで切り替え、`text.primary` `text.secondary` 指定テキストの見え方が保たれることを確認する。
2. VoiceOver を有効化し、`Settings` の入力要素で label/hint/value が読み上げられることを確認する。

## インスペクターの確認

1. Renderer 画面上の `Inspector` ボタンを押す。
2. `受信履歴` に `render` / `patch` の履歴が積まれることを確認する。
3. `送信イベント履歴` に入力操作イベントが表示されることを確認する。
4. `最終 payload dump` に受信 payload の hex 表示が出ることを確認する。

## 補助確認

署名を省略して生成する場合:

```bash
./scripts/build_app.sh --no-sign
```

バンドル識別子と出力先を変更する場合:

```bash
./scripts/build_app.sh --bundle-id com.example.stargrace --output-dir ./artifacts
```
