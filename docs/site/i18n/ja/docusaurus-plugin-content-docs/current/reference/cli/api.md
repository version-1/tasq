---
id: api
title: tq api
---

# tq api

専用の CLI コマンドがない操作に [Issue Tracker API](../api.md) を使います。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq api` {#api}

許可されたメソッドとパスの組み合わせだけを使えます。エンコードしていない `/api/v1/...` の絶対パスを指定します。完全な URL、フラグメント、`.` や `..`、空の区間、末尾のスラッシュは使えません。

**構文**

```text
tq api <method> <path> [--query key=value] [--header 'Name: value'] [--data value|@file|-]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--query` | key=value | 任意 | — | 繰り返してパラメーターを追加 |
| `--header` | string | 任意 | — | 複数指定可。通信制御用ヘッダーには制限あり |
| `--data` | string | 任意 | — | 直接指定、`@file`、標準入力の `-`。POST、PUT、PATCH のみ |

書き込みや削除の確認はありません。リダイレクトは追跡せず、10秒でタイムアウトします。応答は `--output` にかかわらずそのまま返します。終了コードは 2xx が `0`、HTTP・通信エラーが `1`、入力不備や許可対象外の経路が `2` です。

**使用例**

```sh
tq api GET /api/v1/issues --query states=ready
```

次の例は JSON ファイルの内容で**課題を作成**します。先にファイルと送信先を確認してください。

```sh
tq api POST /api/v1/issues --header 'X-Request-ID: local-123' --data @request.json
```
