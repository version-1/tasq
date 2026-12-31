---
id: update
title: tq update
---

# tq update

CLI とローカルサービスをまとめて更新します。特に v0.6.1 以前から移行する場合は、先に[更新手順](../../guides/update-tasq.md)を確認してください。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq update` {#update}

作業が終わるまで待ち、サービスの停止前に現在と更新先のバージョンを確認します。更新処理はリリースの導入と検証、3つのデータベースの移行、4サービスの起動を行います。

**構文**

```text
tq update [-y] [--tag <tag>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `-y` | bool | 任意 | `false` | 確認だけを省略 |
| `--tag` | string | 任意 | 最新の正式版 | 正式版またはプレリリースのタグ |

利用者のシェルで実行します。Orchestrator の管理下や `tqdev` などビルドプロファイルが空でない場合は使えません。移行に失敗するとサービスは停止したままです。

**使用例**

```sh
tq update
```

更新後は [tq version](../cli-reference.md#version) と [tq service status](service.md#service-status) で確認します。
