# Stargrace Framework

Go で宣言的に macOS/iOS/Windows ネイティブ UI を構築する SDUI フレームワーク。
WebView を一切使用せず、各プラットフォームのネイティブコンポーネントで描画する。

## アーキテクチャ

```
[Go Controller] ──JSON over TCP/UDS──> [Platform Renderer]
                <──JSON over TCP/UDS── (events)
```

- **Controller (Go)**: UI ツリー生成、状態管理、イベント処理
- **Renderer (Swift/C#)**: ComponentNode ツリーをネイティブ UI に変換

2 ソケット構成:
- Render ソケット: Controller → Renderer (Document/Patch 送信)
- Event ソケット: Renderer → Controller (ユーザーアクション送信)

## ディレクトリ構成

```
controller/
  cmd/stargrace-controller/main.go   # エントリーポイント、全モード管理
  stargrace/
    schema/schema.go                  # 共有型定義 (Node, Document, Event 等)
    ui/                               # Go DSL ビルダー (ui.VStack, ui.Text 等)
    runtime/                          # アプリ実装 (Counter, LineChart, Dashboard, Workbench)
    transport/transport.go            # TCP/UDS リスナー抽象化
renderer/
  Sources/StargraceRenderer/
    StargraceApp.swift                # SwiftUI レンダラー (単一ファイル、約2900行)
renderer-windows/
  StargraceRenderer/                  # WPF レンダラー (.NET 8)
    Protocol/                         # TCP フレーミング、JSON DTO
    Rendering/                        # ComponentNode → WPF 変換
    Runtime/                          # RendererRuntime、ControllerBootstrapper
```

## 通信プロトコル

- **シリアライゼーション**: JSON (`encoding/json` / `JSONEncoder`)
- **フレーミング**: 4 byte big-endian length prefix + JSON payload
- **最大ペイロード**: 16 MB
- **トランスポート**:
  - macOS/iOS: Unix Domain Socket (`/tmp/stargrace.sock`, `/tmp/stargrace-events.sock`)
  - Windows: TCP localhost (`127.0.0.1:19800` render, `:19801` event)
  - `--transport unix|tcp` フラグで切替

## メッセージ型

3 種類のメッセージ:
- `{"type": "render", "root": {...}}` — 完全な UI ツリー
- `{"type": "patch", "updates": [{"id": "...", "node": {...}}]}` — 差分更新
- `{"type": "event", "action": "...", "value": "...", "payload": {...}}` — ユーザーイベント

## ComponentNode 種別

`vstack`, `hstack`, `list`, `scrollview`, `text`, `button`, `textfield`,
`toggle`, `picker`, `slider`, `datepicker`, `linechart`, `navigationstack`,
`screen`, `asyncstate`, `validation`

## Go DSL

```go
ui.Document(
    ui.VStack(
        ui.Text("Title").ID("title").Font("title"),
        ui.Button("+1").Action("increment"),
    ).Spacing(14),
)
```

## ビルド

```bash
make build-controller          # Go controller (macOS/Linux)
make build-controller-windows  # Go controller (Windows cross-compile)
make build-renderer            # Swift renderer (macOS)
make build-renderer-windows    # WPF renderer (Windows, dotnet build)
make dev                       # 開発起動 (UDS, counter mode)
make dev-tcp                   # TCP モードで開発起動
```

## 環境変数

| 変数 | 用途 | デフォルト |
|------|------|-----------|
| `STARGRACE_RUNTIME_MODE` | `socket` / `tcp` / `embedded` / `auto` | `auto` |
| `STARGRACE_SOCKET_PATH` | UDS パス | `/tmp/stargrace.sock` |
| `STARGRACE_EVENT_SOCKET_PATH` | イベント UDS パス | `/tmp/stargrace-events.sock` |
| `STARGRACE_TCP_PORT` | TCP ポート (event は +1) | `19800` |
| `STARGRACE_CONTROLLER_PATH` | Controller バイナリパス | 自動検出 |
| `STARGRACE_BOOTSTRAP_MODE` | 起動モード | `counter` |
| `STARGRACE_BOOTSTRAP_MESSAGE` | 起動時メッセージ | `Stargrace Counter` |
| `STARGRACE_RENDER_MAX_FPS` | レンダリング FPS 上限 | `30` |

## コーディング規約

- Go: 標準フォーマット (`gofmt`)、日本語ログメッセージ
- Swift: 単一ファイル構成 (`StargraceApp.swift`)、`#if os(macOS)` でプラットフォーム分岐
- Schema: `json` タグと `plist` タグを両方保持 (後方互換)
- エラーメッセージ: 日本語
- コミットメッセージ: `feat:` / `fix:` プレフィクス、日本語可

## テスト

```bash
go test ./controller/...    # Go 全パッケージ
swift build --package-path ./renderer  # Swift コンパイルチェック
```

## 重要な設計判断

- WebView/WebKit は使用しない (RAM 消費の理由)
- 各プラットフォームはネイティブレンダラーで対応
- Controller は Go 単体でクロスコンパイル可能
- Patch メカニズムにより差分のみ送信 (帯域最小化)
- Legacy unframed payload にも対応 (後方互換)
