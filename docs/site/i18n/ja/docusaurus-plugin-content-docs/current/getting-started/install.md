---
id: install
title: インストール
sidebar_position: 2
---

# インストール

Tasq をインストールしてローカルサービスを起動します。完了したら、[エージェントチュートリアル](agent-tutorial.md)へ進んでください。

## CLI をインストールする

インストール前に `TQ_HOME` を決めます。インストーラーは公開コマンドの `tq` を `PATH` 上へ配置し、非公開のサービスバイナリは選択した home 配下へ配置します。

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh
less install.sh
export TQ_HOME="${HOME}/.tasq"
TQ_HOME="$TQ_HOME" sh install.sh
export PATH="${HOME}/.local/bin:${PATH}"
tq version
```

実行前にインストーラーの内容を確認してください。デフォルトでは `tq` を `~/.local/bin` に、`issue-tracker`、`orchestrator`、`agent`、`web` を `$TQ_HOME/system/bin` に配置します。サービスバイナリは `tq service start` が管理するため、直接実行は配布上サポートしません。

## ローカルサービスを起動する

Tasq はマシンローカルの実行時データとサービスバイナリを `TQ_HOME` 配下に保存します。インストール時に `TQ_HOME` を指定しなかった場合は `~/.tasq` を使います。サービス起動時にも同じ home を使用してください。

```sh
tq migrate
tq migrate orchestrator
tq migrate agent
tq service start
tq service status
```

`tq service start` は 4 つのサービスをローカル loopback ポートで起動し、検出情報を `$TQ_HOME/system/state.json` に書き込みます。

| サービス | ポート |
| --- | ---: |
| issue-tracker | `37651` |
| orchestrator | `37652` |
| web | `37653` |
| agent | `37654` |

いずれかの既定ポートが使用中の場合、`tq service start` は4サービスすべてに代替ポートを提案します。表示された接続先を確認し、`y` を入力して承認します。確認を省いて承認するには、起動時に `tq service start -y` を使います。

起動後、`tq service status` の `PORT` 列で `issue-tracker` と `web` の実際のポートを確認します。`tq web` は `$TQ_HOME/system/state.json` に記録された接続先で Web UI を開きます。

Issue Tracker の接続先が変わっても、実行中のオーケストレーターは自動で切り替わりません。`tq orchestrator stop`、`tq orchestrator start` の順に実行して、新しい接続先に切り替えてください。

`tq logs agent` でスケジューラーと管理 API のログを確認できます。

## Tasq を更新する

現在のバージョンを確認し、最新の正式リリースへ更新してから、新しいバージョンを確認します。

```sh
tq version
tq update
tq version
```

:::warning サービスの一時停止と自動マイグレーション

`tq update` はローカルサービスを一時停止し、リリースをインストールしてデータベースマイグレーションを適用した後、サービスを再起動します。ローカルサービスを中断できない間は実行しないでください。

:::

確認を省略する方法や、正式リリースまたはプレリリースのバージョンを指定する方法は、[Tasq を更新する](../guides/update-tasq.md)を参照してください。

## チュートリアルへ進む

CLI とローカルサービスの準備ができました。[エージェントチュートリアル](agent-tutorial.md)で、プロジェクトの登録、エージェント用ワークフローの準備、課題から pull request までの流れを体験してください。
