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
tq service --help
```

この Next 版の手順は `tq service --help` に4サービスが表示される版が対象です。`main` のインストーラーは最新の正式版を導入します。ヘルプに Agent がなければ、そのリリースの文書を使うか、ホームを分けて[開発版の手順](../guides/agent-tasks.md)に従ってください。

実行前にインストーラーの内容を確認してください。デフォルトでは `tq` を `~/.local/bin` に、`issue-tracker`、`orchestrator`、`agent`、`web` を `$TQ_HOME/system/bin` に配置します。サービスバイナリは `tq service start` が管理するため、直接実行は配布上サポートしません。

## ローカルサービスを起動する {#services}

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

`tq service status` で4行とも `running` であることを確認し、`PORT` 列の実際のポートを使います。`tq web` で記録された Web UI を開きます。定期タスクを実行する前に [Codex のバージョンと認証](setup-guide.md#codex-authentication)を確認してください。

## Tasq を更新する

更新時にはサービスが停止し、マイグレーションが実行されます。実行中の処理が終わってから、[Tasq を更新する](../guides/update-tasq.md)の手順に従ってください。

## チュートリアルへ進む

CLI とローカルサービスの準備ができました。[エージェントチュートリアル](agent-tutorial.md)で、プロジェクトの登録、エージェント用ワークフローの準備、課題から pull request までの流れを体験してください。
