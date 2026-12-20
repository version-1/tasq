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

`tq update` は Issue Tracker、orchestrator、Web を停止します。リリースの成果物をインストールし、新しい `tq` バイナリを検証した後、Issue Tracker のマイグレーションを適用し、**Issue Tracker と Web だけを起動します**。orchestrator は停止したままです。

ローカルサービスを短時間停止できるときに実行してください。`-y` を指定すると、サービスの停止と自動マイグレーションに関する確認を省略します。

:::

## 更新後にエージェントの実行を再開する

orchestrator の未適用のマイグレーションを適用してから、orchestrator を別途起動します。

```sh
tq migrate orchestrator
tq orchestrator start
```

## 確認を省略する

`-y` を指定すると、同じ更新処理を確認なしで実行できます。

```sh
tq update -y
```

`-y` で省略できるのは確認だけです。エージェントの実行を再開するには、上記の手順で orchestrator を起動してください。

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
