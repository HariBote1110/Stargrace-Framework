# Schema: Phase 3 双方向 SDUI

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
  "action": "increment"
}
```

## フィールド定義

### Render

* `type`: `render` 固定。
* `root`: ルートコンポーネント。`null` は無効扱い。

### ノード共通

* `kind`: `vstack` / `hstack` / `text` / `button`
* `id`: 任意の識別子
* `spacing`: `vstack` / `hstack` で利用
* `children`: `vstack` / `hstack` の子ノード配列
* `text`: `text` の内容、`button` のラベル
* `action`: `button` の論理アクション名

### Event

* `type`: `event` 固定。
* `action`: `button` クリック時に送る論理アクション名。

## 方針メモ

* Phase 3 は実装容易性を優先し JSON を採用する。
* Phase 4 以降で MessagePack または Protocol Buffers への置換を検討する。
