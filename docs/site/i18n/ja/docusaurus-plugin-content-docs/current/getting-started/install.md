---
id: install
title: インストール
sidebar_position: 2
---

# インストール

Tasq の CLI と4つのサービスをインストールし、ローカルで起動して Web UI を開きます。標準の設定で始める場合、設定ファイルの作成は不要です。

:::warning すでに Tasq をお使いの方へ

インストーラーを実行する前に、[Tasq を更新する](../guides/update-tasq.md)を確認してください。v0.6.1 以前から移行する場合は、実行中の処理が終わってからサービスを停止し、Tasq のホームディレクトリ全体をバックアップしてから再インストールします。

:::

## 動作環境

- **対応 OS と CPU** — macOS または Linux。Intel・AMD の64ビット CPU（amd64）と、Apple シリコンを含む ARM64 に対応しています。
- **必要なコマンド** — POSIX 対応のシェル、標準的な Unix コマンド、`curl`、`tar`、`shasum` または `sha256sum` を用意します。以下の例ではスクリプトの確認に `less` を使います。

Web UI を開くまでに GitHub や Codex へのログインは不要です。データの保存先を変更したい場合は、インストール前に [`TQ_HOME` を設定](#directories)してください。

## 1. Tasq をインストールする

同名の `install.sh` がないディレクトリでインストーラーをダウンロードします。スクリプトの内容を確認したら、`q` キーで `less` を終了します。

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh
less install.sh
```

インストーラーを実行すると、最新の正式版が入ります。現在のシェルで CLI を使えるようにし、`tq version` でバージョンが表示されることを確認します。

```sh
sh install.sh
export PATH="$HOME/.local/bin:$PATH"
tq version
```

<details>
<summary>新しいターミナルでも tq を使えるようにする</summary>

普段使うシェルの `PATH` に `~/.local/bin` が含まれていない場合は、Zsh なら `~/.zshrc`、対話型の Bash なら `~/.bashrc` に次の1行を追加します。Bash をログインシェルとして使う場合は、ログイン時の設定ファイルから `~/.bashrc` を読み込むようにしてください。

```sh
export PATH="$HOME/.local/bin:$PATH"
```

新しいターミナルを開き、もう一度 `tq version` を実行します。

</details>

## 2. ローカルサービスを起動する {#services}

最初の3つのコマンドで、Issue Tracker、Orchestrator、Agent Service のデータベースを順に準備します。続けてサービスを起動し、状態を確認します。

```sh
tq migrate
tq migrate orchestrator
tq migrate agent
tq service start
tq service status
```

既定のポートが1つでも使用中の場合、Tasq は4サービスすべてに別のポートを提案します。接続先を確認して `y` を入力すると、そのポートで起動します。確認を省く場合は `tq service start -y` を使います。

4行すべてが `running` なら起動完了です。以下は既定のポートで起動した例です。実際のポートは `PORT` 列で確認できます。

```text
SERVICE        STATE    PID    PORT   UPTIME
issue-tracker  running  12001  37651  5s
orchestrator   running  12002  37652  5s
web            running  12003  37653  5s
agent          running  12004  37654  5s
```

## 3. Web UI を開く

```sh
tq web
```

ブラウザでローカルの Web UI が開きます。初回はまだプロジェクトも課題もありません。プロジェクトを登録して課題を作成すると、次のようにカンバンで進捗を確認できます。

![課題のカードが状態ごとに並ぶ Tasq のカンバン](/img/issue-board.png)

## 次のステップ

- **最初の PR を作る** — [エージェントチュートリアル](agent-tutorial.md)に進みます。Git、GitHub アカウント、GitHub CLI を用意し、`gh auth status` でログイン状態を確認してください。Codex を使う場合は [Codex の認証](../guides/codex-setup.md#codex-authentication)も確認します。
- **タスクを定期実行する** — [Codex CLI が 0.179.0 以上であることとログイン状態を確認](../guides/codex-setup.md#codex-authentication)してから、[Agent タスクを設定](../guides/agent-tasks.md)します。

## サービスを管理する

| 操作 | コマンド |
| --- | --- |
| 状態とポートを確認する | `tq service status` |
| 実行中の処理が終わってから全サービスを停止する | `tq service stop` |
| 再び起動する | `tq service start` |

## インストール先とデータの保存先 {#directories}

CLI の `tq` は `~/.local/bin` に入ります。Tasq のホームディレクトリは既定で `~/.tasq` です。変更する場合は、**インストール前に**次のような設定をシェルの起動ファイルに追加し、現在のシェルでも実行してください。

```sh
export TQ_HOME="$HOME/tasq-data"
```

インストール、データベースの準備、サービスの起動には同じ `TQ_HOME` を使います。その下の `system/bin` にサービスの実行ファイル、`system/data` にデータベース、`system/log` にログが保存されます。サービスの操作には `tq service` を使います。

## トラブルシューティング

- **`tq: command not found` と表示される** — `~/.local/bin/tq` があることを確認し、手順1の `PATH` 設定をやり直します。
- **ポートが使用中、または別の画面が開く** — `tq service status` でポートを確認し、ブックマークを使わずに `tq web` を実行します。ブラウザが起動しない場合は、`http://127.0.0.1:37653` のポートを `web` 行の値に置き換えて開きます。
- **サービスが起動しない** — `TQ_HOME` を確認し、該当するサービスのログを読みます。例えば Web UI のログは `tq logs web` で確認できます。未適用のマイグレーションがある場合は、実行中の処理が終わってから `tq service stop` を実行し、[手順2](#services)をやり直します。
