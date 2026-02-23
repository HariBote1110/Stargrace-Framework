# Schema: Phase 4 双方向 SDUI

## Render メッセージ

```json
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

## Event メッセージ

```json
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

### ノード共通

* `kind`: `vstack` / `hstack` / `list` / `scrollview` / `text` / `textfield` / `button`
* `id`: 任意の識別子
* `spacing`: `vstack` / `hstack` で利用
* `children`: `vstack` / `hstack` の子ノード配列
* `text`: `text` の内容、`button` のラベル
* `placeholder`: `textfield` のプレースホルダー
* `value`: `textfield` の初期値
* `action`: `button` の論理アクション名

### Event

* `type`: `event` 固定。
* `action`: `button` クリック時に送る論理アクション名。
* `value`: `textfield` 送信時の入力値（任意）。

## 方針メモ

* Phase 4 は実装容易性を優先し JSON を採用する。
* Phase 5 以降で MessagePack または Protocol Buffers への置換を検討する。
