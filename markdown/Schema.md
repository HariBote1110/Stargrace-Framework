# Schema: Phase 2 最小 SDUI

## メッセージ構造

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

## フィールド定義

* `type`: 現在は `render` 固定。
* `root`: ルートコンポーネント。`null` は無効扱い。

### ノード共通

* `kind`: `vstack` / `hstack` / `text` / `button`
* `id`: 任意の識別子
* `spacing`: `vstack` / `hstack` で利用
* `children`: `vstack` / `hstack` の子ノード配列
* `text`: `text` の内容、`button` のラベル
* `action`: `button` の論理アクション名（Phase 2 ではローカル表示のみ）

## 方針メモ

* Phase 2 は実装容易性を優先し JSON を採用する。
* Phase 3 以降で MessagePack または Protocol Buffers への置換を検討する。
