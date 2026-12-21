---
id: update-tasq
title: Tasq を更新する
sidebar_position: 5
---

# Tasq を更新する

`tq update` を使うと、インストール済みの Tasq CLI とローカルサービスのバイナリを GitHub Release の成果物で更新できます。既定では最新の正式リリースをインストールします。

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

## agent を含まない旧版からの移行

v0.5.2 を含む旧版の更新処理では agent を配置できません。実行中の処理が終わったら `tq service stop` で停止し、同じ `TQ_HOME` をバックアップしてから、[インストール手順](../getting-started/install.md)に従って最新版を再インストールし、3つのマイグレーションを実行してください。

## 確認を省略する

`-y` を指定すると、同じ更新処理を確認なしで実行できます。

```sh
tq update -y
```

`-y` で省略できるのは確認だけです。

## バージョンを指定してインストールする

正式リリースのタグを `--tag` に渡すと、そのバージョンをインストールできます。

```sh
tq update --tag v0.3.5
```

プレリリースのタグも指定できます。

```sh
tq update --tag v0.4.0-rc.1
```

どちらのコマンドでも、完了後にインストールされたバージョンを確認します。

```sh
tq version
```

コマンドの全体的な書式は、[CLI リファレンス](../reference/cli-reference.md#runtime-commands)を参照してください。
