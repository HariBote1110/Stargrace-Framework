# Schema: Phase 4 双方向 SDUI

## 伝送形式

* SDUI モードでは、Controller -> Renderer、Renderer -> Controller ともに **Binary Property List (binary plist)** を使用する。
* 伝送は **4 byte length-prefix + payload** のフレーム方式を基本とする。
* `counter` / `linechart` / `dashboard` / `workbench` では持続接続上で複数フレームを連続送信できる。
* 後方互換のため、受信側は legacy 形式（接続ごと単発送信）も受理する。
* `embedded` モードではプロセス間通信を使わず、同一プロセス内で同じ論理構造を扱う。
* 下記は **論理構造** を示す（ワイヤ上は JSON ではない）。

## Render メッセージ

```text
{
  "type": "render",
  "root": {
    "kind": "vstack",
    "id": "root",
    "spacing": 16,
    "children": []
  }
}
```

## Patch メッセージ

```text
{
  "type": "patch",
  "updates": [
    {
      "id": "line_chart",
      "node": {
        "kind": "linechart"
      }
    }
  ]
}
```

## Event メッセージ

```text
{
  "type": "event",
  "action": "add_note",
  "value": "my first note"
}
```

## フィールド定義

### Render

* `type`: `render` 固定。
* `root`: ルートコンポーネント。`null` は無効扱い。

### Patch

* `type`: `patch` 固定。
* `updates`: ノード更新エントリ配列（空配列は無効）。

### Patch update

* `id`: 更新対象ノード ID
* `node`: 更新後ノード（省略時は削除意図だが現状未使用）

### ノード共通

* `kind`: `vstack` / `hstack` / `list` / `scrollview` / `linechart` / `text` / `textfield` / `button` / `navigationstack` / `screen` / `toggle` / `picker` / `slider` / `datepicker` / `asyncstate` / `validation`
* `id`: 任意の識別子
* `title`: 画面タイトル（`screen`）
* `spacing`: `vstack` / `hstack` で利用
* `children`: `vstack` / `hstack` の子ノード配列
* `text`: `text` の内容、`button` のラベル
* `placeholder`: `textfield` のプレースホルダー
* `value`: `textfield` の初期値
* `bool`: `toggle` の真偽値
* `number`: `slider` の現在値
* `step`: `slider` の刻み
* `date_value`: `datepicker` の値（`YYYY-MM-DD`）
* `state`: `asyncstate` の状態（`idle` / `loading` / `success` / `error`）
* `options`: `picker` の候補配列（`value` / `label`）
* `action`: `button` の論理アクション名
* `padding`: ノード外周余白（任意）
* `alignment`: ノード配置（例: `leading` `centre` `trailing`）
* `font`: フォントウェイト指定（例: `regular` `medium` `bold`）
* `colour`: 文字色/前景色（色名または `#RRGGBB` / `#AARRGGBB`）
* `colour_token`: テーマトークン（例: `text.primary` `status.error`）
* `accessibility_label`: 補助技術向けラベル
* `accessibility_hint`: 補助技術向けヒント
* `accessibility_value`: 補助技術向け現在値
* `size`: フォントサイズ（任意）

### linechart 拡張フィールド

* `values`: 後方互換用の単一系列値配列
* `min`: Y 軸最小値（任意）
* `max`: Y 軸最大値（任意）
* `unit`: 値表示の単位（例: `%`、`MB`）
* `series`: 複数系列データ配列
* `thresholds`: しきい値線データ配列
* `chart_x_axis_mode`: 横軸モード（`stretch` / `fixed`）
* `chart_x_axis_window`: 横軸固定幅サンプル数（`fixed` 時に使用）
* `chart_height`: グラフの描画高さ

### linechart series

* `name`: 系列名
* `values`: 系列の値配列
* `colour`: 線色名または `#RRGGBB` / `#AARRGGBB`

### linechart thresholds

* `value`: しきい値
* `label`: しきい値ラベル
* `colour`: 線色名または `#RRGGBB` / `#AARRGGBB`

### Event

* `type`: `event` 固定。
* `action`: `button` クリック時に送る論理アクション名。
* `value`: `textfield` 送信時の入力値（任意）。
* `payload`: 型付きペイロード（任意）。

### Event payload

* `string`: 文字列値
* `number`: 数値
* `bool`: 真偽値
* `strings`: 文字列配列
* `numbers`: 数値配列
* `object`: 文字列辞書

### Select option

* `value`: 内部値
* `label`: 表示名（省略時は `value`）

## 方針メモ

* 低遅延化のため、テキスト JSON から binary plist へ移行済み。
* Controller 側 patch はノード ID をキーに旧新 Render を比較して自動生成する。
* 将来的には MessagePack または Protocol Buffers の導入余地を残す。
