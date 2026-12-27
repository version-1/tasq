---
id: update-tasq
title: Tasq を更新する
sidebar_position: 5
---

# Tasq を更新する

`tq update` を使うと、インストール済みの Tasq CLI とローカルサービスのバイナリを GitHub Release の成果物で更新できます。既定では最新の正式リリースをインストールします。

## v0.6.x から v0.7.0 に更新する {#auto-merge}

実行中の作業が終わったら、`tq service stop` でサービスを停止し、Tasq ホーム全体をバックアップします。v0.6.x の更新処理が移行するのは Issue Tracker の DB だけです。Orchestrator は起動前に DB を移行してください。

```sh
tq update --tag v0.7.0
tq migrate orchestrator
tq orchestrator start
tq service status
```

GitHub PR と再開可能なセッションがある In Review のカードで、**…** メニューから **Auto Merge** を有効にします。エージェントが CI の失敗を修正して変更をプッシュし、必要なチェックと承認が揃うとマージします。途中で停止しても、GitHub に送信済みのマージ要求は取り消せません。

## v0.5.3 から Managed Projects に移行する {#managed-projects}

実行中の作業が終わったら、`tq service stop` でサービスを停止し、Tasq ホーム全体をバックアップします。各リポジトリの origin にアクセスできるか確認してください。未コミットのファイルや未プッシュのコミットは元の作業場所に残ります。管理用クローンに必要な変更は先にリモートに反映してください。

`tq update` は Tracker の DB を移行し、Tracker と Web を起動します。Orchestrator の DB は別途移行し、プロジェクトの移行内容を確認します。

```sh
tq update --tag v0.6.0
tq migrate orchestrator
tq project migrate --dry-run
```

警告と移行対象外の設定を確認してから進めます。`my-app` を実際のキーに置き換え、各プロジェクトの移行後に Orchestrator を一度起動します。

```sh
tq project migrate --project my-app
tq orchestrator start
tq project status my-app
```

状態が `ready` になったら、作業を開始する前に `tq project settings --project my-app` でプロンプトとフックを確認します。準備に失敗した場合は Git のアクセス設定を直し、`tq project retry my-app` を実行します。

## v0.4.x 以前から v0.5.x に移行する {#migration}

ローカル環境で初めて v0.5.x に移行する際は、以下の手順で先に v0.5.0 をインストールします。旧版の `tq update` では旧版の移行処理が実行されることがあるため、新しい CLI で必要な変更をすべて適用します。

以下の正式版で標準の SQLite スキーマを使っている場合、中間バージョンを経由せずに直接移行できます。

- **v0.1.0 と v0.2.0** には移行履歴がないため、初期マイグレーションも `pending` と表示されます。既存のテーブルはそのまま残し、不足分を作成します。v0.1.0 の `workspaces` テーブルは以後使いません。
- **v0.3.0～v0.3.6 と v0.4.0～v0.4.4** では移行履歴を引き継ぎ、適用済みの変更をスキップします。`tq update` がない v0.3.0 でも以下のインストーラーを使えます。

スキーマを独自に変更した場合や移行履歴を失った場合は、先にコピーで検証してください。既存の列を再度追加しようとすると失敗します。

### 1. 更新前の状態を記録してサービスを停止する

普段のシェルで、移行が終わるまで同じ `TQ_HOME`（既定は `~/.tasq`）を使います。バージョン、プロジェクトキー、代表的な Issue の ID・タイトル・ステータスを控え、実行中の作業が終わってから停止してください。

```sh
export TQ_HOME="${TQ_HOME:-$HOME/.tasq}"
tq version
tq project list
tq issue list
tq service stop
tq service status
```

### 2. バックアップを取る

全サービスが停止し、`$TQ_HOME/system/data/issues.sqlite` があることを確認します。データベース、添付ファイル、設定、ワークフローを含むホーム全体を、その外に新しく作った自分専用のディレクトリにコピーします。旧 CLI とホーム外の設定ファイルも保存し、コピーを確認してから進んでください。

```sh
backup=$(mktemp -d "$HOME/tasq-backup.XXXXXX") &&
cp -a "$TQ_HOME/." "$backup/home" &&
cp "$(command -v tq)" "$backup/tq" &&
ls -l "$backup/home/system/data" "$backup/tq"
```

### 3. v0.5.0 をインストールして Issue Tracker を移行する

空のディレクトリでインストーラーを取得し、内容を確認します。CLI の配置先が `~/.local/bin` 以外なら、先に `TASQ_INSTALL_DIR` にそのディレクトリを指定してください。

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/v0.5.0/scripts/install.sh
less install.sh
TASQ_VERSION=v0.5.0 sh install.sh
tq version
tq migrate status
```

バージョンが v0.5.0 で、表示されたパスが既存のデータベースを指すことを確認します。違っていれば作業を止めてください。未適用の変更を反映し、すべての行が `applied` になったことを確認します。

```sh
tq migrate
tq migrate status
```

### 4. 再起動してデータを確認する

```sh
tq service start
tq service status
tq project list
tq issue list --project my-project
```

`my-project` は控えておいたキーに置き換えます。issue-tracker と Web が稼働していることを確認し、一覧を手順 1 の記録と照合します。Web で既存の添付ファイルを開き、エージェントの実行を再開する前にワークフロー設定も確認してください。

### 5. 必要に応じてエージェントの実行を再開する

v0.5.0 の `tq migrate status` と `tq migrate` の対象は Issue Tracker のみです。Issue Tracker が起動した状態で orchestrator を別途移行し、成功してから起動します。

```sh
tq migrate orchestrator
tq orchestrator start
tq orchestrator status
```

### 移行に失敗した場合の復旧

1. 書き込みを止め、`tq service stop` で全サービスを停止し、停止を確認します。エラー、`$TQ_HOME/system/log` のログ、失敗時のホームを調査用に保管します。一覧が空なら、まず `TQ_HOME` とデータベースのパスを確認してください。
2. 元に戻すには、失敗時のホームを別名に退避し、`$backup/home` を元のパスにコピーします。`$backup/tq` を旧 CLI の場所に戻し、外部設定も復元します。バックアップ後の変更は反映されません。移行後のデータベースを旧版で開かないでください。`tq migrate down` で戻せるのは Issue Tracker の直近の変更 1 件だけで、データが失われることがあります。
3. `tq version` で旧版に戻ったことを確認し、`tq service start` で再起動してプロジェクトと Issue を再度照合します。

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

更新元が v0.5.3 以降の場合、新しくインストールした CLI が同じ `TQ_HOME` で `tq migrate` と `tq service start` を実行します。更新元が v0.7.0 以降の場合は、両コマンドの間に `tq migrate orchestrator` も実行します。移行に失敗するとサービスは停止したままです。原因を解消してから、各コマンドを順に実行してください。

v0.5.2 以前からの更新には旧版の更新処理が使われます。インストール後の起動時に未適用のマイグレーションがあると表示されたら、`~/.local/bin/tq version` を確認し、`~/.local/bin/tq migrate`、`~/.local/bin/tq service start` の順に実行してください。

v0.5.2 からの更新で、新しい CLI のインストール後に非対話環境で代替ポートの確認ができず停止した場合は、インストール済みのバージョンを確認してください。代替ポートを許可するには `~/.local/bin/tq service start -y` を実行します。更新元が v0.5.3 以降なら `tq update -y` の指定がサービス起動にも引き継がれます。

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
tq update --tag v0.5.0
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
