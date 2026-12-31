---
id: update-tasq
title: Tasq を更新する
sidebar_position: 5
---

# Tasq を更新する

`tq update` を使うと、インストール済みの Tasq CLI とローカルサービスのバイナリを GitHub Release の成果物で更新できます。既定では最新の正式リリースをインストールします。

:::warning v0.6.1 以前から更新する場合

旧版の `tq update` では Agent がインストールされません。実行中の処理が終わったら `tq service stop` で停止し、`TQ_HOME` 全体をバックアップしてください。同じホームに [Tasq を再インストール](../getting-started/install.md)し、3つのマイグレーションを実行して、4サービスすべてが起動したことを確認します。

:::

## 最新の正式リリースへ更新する

現在のバージョンを確認して更新を実行し、インストール後のバージョンを確認します。

```sh
tq version
tq update
tq version
```

`tq update` は変更を始める前に、現在のバージョンと更新先のバージョンを表示して確認を求めます。

:::warning サービスの一時停止と自動マイグレーション

更新処理は4サービスを停止し、リリースをインストールしてバージョンを確認します。インストールした新しい CLI が Issue Tracker、Orchestrator、Agent の順にデータベースを移行し、サービスを起動します。移行に失敗すると、サービスを停止したまま更新を中断します。エラーの原因を解消し、同じ `TQ_HOME` で `tq migrate`、`tq migrate orchestrator`、`tq migrate agent`、`tq service start` の順に実行してください。

ローカルサービスを短時間停止できるときに実行してください。`-y` を指定すると、サービスの停止と自動マイグレーションに関する確認を省略します。

:::

## 確認を省略する

`-y` を指定すると、同じ更新処理を確認なしで実行できます。

```sh
tq update -y
```

`-y` で省略できるのは確認だけです。

## バージョンを指定してインストールする

4サービスのバイナリを含む正式版またはプレリリースを選びます。`<tag>` を公開済みのタグに置き換え、更新後にバージョンを確認します。

```sh
tq update --tag <tag>
tq version
```

コマンドの全体的な書式は、[CLI リファレンス](../reference/cli-reference.md#runtime-commands)を参照してください。
