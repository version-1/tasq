---
id: configuration
title: 設定リファレンス
sidebar_position: 3
---

# 設定リファレンス

ローカルの保存先やコメント投稿者は `tq config`、Orchestrator が課題を実行するときの設定は `tq project settings` で確認します。

| 確認したいこと | コマンド |
| --- | --- |
| [ホームディレクトリとローカル設定](#configyaml) | `tq config` |
| [全プロジェクト共通の実行設定](#settings) | `tq project settings --global` |
| [プロジェクトに適用される実行設定](#settings) | `tq project settings --project demo` |
| [稼働中のサービスと実際のポート](#resolution-order) | `tq service status` |

以降の `demo` は `tq project list` に表示されるプロジェクトキーに置き換えてください。

## ローカル設定 {#configyaml}

`tq config` にはバージョン、ビルドプロファイル、`TQ_HOME` の指定値、実際のホーム、`config.yaml` のパスと設定値が表示されます。スクリプトでは `tq --output json config` を使います。JSON の `tqHome` は未指定なら `null`、`home` は実際に使うディレクトリです。

### ホームディレクトリを選ぶ

`TQ_HOME` に空でない値を指定すると、ビルドごとの既定値より優先されます。正式版は `~/.tasq`、開発版（`tqdev`）は `~/.tasq-dev` を使います。両者は分けてください。相対パスは実行時のディレクトリを基準にするため、保存先を固定するには絶対パスを使います。

```sh
export TQ_HOME="$HOME/tasq-data"
```

保存先を変える場合は[インストール前](../getting-started/install.md#directories)に指定し、マイグレーション、起動、CLI 操作にも同じホームを使います。起動時には4サービスすべてにこの値が渡されます。変数を変更しても既存の実行ファイル、データベース、ワークツリーは移動しません。

### `config/config.yaml`

設定ファイルは省略できます。コメントの既定の投稿者を変更するには、`tq config` で確認したホームの下にある `config/config.yaml` を編集します。

```yaml
author: "jiro"
```

コメントの投稿者は次の順で決まります。左側の指定が優先されます。

`tq comment add --author` → `TQ_AUTHOR` → `config.yaml` (`author`) → `$USER`

:::note
YAML の `max_concurrent_agents` は旧設定です。既定値は `10` で、0 以下を指定した場合も `10` になります。`tq config` の **Max concurrent agents** はこのローカル値を表示します。Orchestrator が管理する課題の同時実行数は[実行設定](#settings)で確認・変更してください。
:::

## 実行設定 {#settings}

Issue Tracker がデータベースに保存する設定です。項目ごとに、プロジェクト設定、全体設定、組み込みの既定値の順で優先されます。変更は次に割り当てる作業から反映され、実行中の作業は開始時の設定を使います。

```sh
tq project settings --global
tq project settings --project demo
tq --output json project settings --project demo
```

**Overrides**（`overrides`）には指定した範囲で個別に設定した値、**Effective**（`effective`）には継承した値を含む設定が表示されます。`--global` と `--project` は併用できません。

### 設定を変更する・継承に戻す

例えば `demo` の同時実行数を2件にするには、変更する項目だけを JSON で指定します。ほかの項目は変わりません。全体の上限も同時に適用されるため、全体の空き枠が1件なら新たに開始できるのは最大1件です。

```sh
tq project settings --project demo --patch '{"max_concurrent_agents":2}'
```

上書きを解除するには JSON の `null` を指定します。プロジェクト設定なら全体設定の継承に戻り、全体設定なら組み込みの既定値に戻ります。

```sh
tq project settings --project demo --patch '{"max_concurrent_agents":null}'
```

### 全体設定専用の項目 {#global-settings}

| キー | 既定値 | 型と制約 |
| --- | --- | --- |
| `managed_root` | `$TQ_HOME/projects` | リポジトリとワークツリーの保存先。絶対パスの文字列で指定し、ルートディレクトリは指定不可。 |
| `branch_template` | `tasq/{project_slug}/issue-{issue_id}` | ブランチ名のテンプレート文字列。`{issue_id}` は必須。`{project_slug}` も使用可能。展開後に有効なブランチ名になるように指定。 |
| `retention_days` | `7` | `0`〜`106751` の整数。課題が `done` または `cancelled` になってからワークツリーが削除対象になるまでの日数。`0` なら待機期間なし。 |

### 全体とプロジェクトの両方で指定できる項目 {#project-settings}

| キー | 既定値 | 型と意味 |
| --- | --- | --- |
| `base` | `""` | 新しいワークツリーのベースブランチ。既定ではリモートの既定ブランチ。有効なブランチ名を指定し、解除には `null` を使用。 |
| `model` | `""` | Codex のモデル名。空白以外を含む文字列で指定し、解除には `null` を使用。 |
| `reasoning_effort` | `""` | 推論の強度。`none`、`minimal`、`low`、`medium`、`high`、`xhigh` のいずれか。解除には `null` を使用。 |
| `prompt` | `""` | 課題ごとのプロンプトのテンプレート文字列。空文字列なら組み込みのプロンプトを使用。 |
| `max_concurrent_agents` | `10` | この範囲での同時実行数の上限。正の整数。 |
| `read_timeout_ms` | `5000` | Codex からの読み取りの制限時間。 |
| `turn_timeout_ms` | `3600000` | Codex の1ターンの制限時間。 |
| `stall_timeout_ms` | `300000` | 進捗が止まったと判定するまでの時間。0 以下で検出を無効化。 |
| `hook_timeout_ms` | `60000` | 各フックの制限時間。 |
| `after_create` | `""` | ワークツリーの作成・再作成時に初期化するコマンド。 |
| `before_run` | `""` | 作業の開始・再開前に実行するコマンド。 |
| `after_run` | `""` | 作業の実行後に呼び出すコマンド。 |
| `before_remove` | `""` | ワークツリーの削除前に実行するコマンド。 |

時間はミリ秒単位の整数で、`stall_timeout_ms` 以外は正の値を指定します。フックはコマンド文字列です。継承したフックを無効にするには `""`、再び継承するには `null` を使います。失敗時の挙動と再試行は[ワークフローの設定](../guides/workflow-configuration.md)を参照してください。

<a id="解決順序"></a>

## 接続先と優先順位 {#resolution-order}

左側の指定が優先されます。表のポートは既定値です。起動時にポートが使用中だった場合は、`tq service status` の `PORT` 列で実際の値を確認してください。

| サービス | 既定ポート | CLI が接続先を決める順序 |
| --- | --- | --- |
| Issue Tracker | `37651` | `--api-url` → `TQ_API_URL` → `state.json` (`issue_tracker`) → `http://localhost:37651` |
| Orchestrator | `37652` | `tq tui` と `tq issue auto-merge` では `--orchestrator-url` → 選択中の Issue Tracker と対になる稼働中のローカル Orchestrator。 |
| Web UI | `37653` | `tq web` は `state.json` の `web` を参照。停止中は先に `tq service start` を実行。 |
| Agent Service | `37654` | `tq agent task` では `--agent-url` → `TQ_AGENT_URL` の順。どちらかが必須で、`state.json` からは自動取得しません。 |

例えば `agent` 行が `37654` の場合、次のコマンドで [Agent タスク](../guides/agent-tasks.md)を一覧表示できます。プロジェクトキーの照合には Issue Tracker への接続も必要です。

```sh
export TQ_AGENT_URL=http://127.0.0.1:37654
tq agent task list --project demo
```

## ディレクトリ構成 {#directory-layout}

以下は実際に使用するホームからの相対パスです。`managed_root` は既定値、プロジェクトキーは `demo` の例です。

| パス | 内容 |
| --- | --- |
| `config/config.yaml` | 利用者が編集する任意の設定ファイル。 |
| `system/bin/` | サービスの実行ファイル。CLI 本体の既定の配置先は `~/.local/bin/tq`。 |
| `system/state.json` | サービスの接続情報とプロジェクトの選択状態。 |
| `system/log/` | `issue-tracker.log`、`orchestrator.log`、`agent.log`、`web.log`。`tq logs <service>` で確認。 |
| `system/data/` | `issues.sqlite`、`orchestrator.sqlite`、`agent.sqlite` と添付ファイル用の `attachments/`。 |
| `projects/demo/repo.git` | Tasq が管理する Git リポジトリ。 |
| `projects/demo/worktrees/issue-<id>/` | 課題専用のワークツリー。 |

### 実行状態 {#statejson}

`system/` は Tasq が管理します。`state.json` や SQLite ファイルを直接編集せず、設定の変更やサービスの再起動には CLI を使ってください。

- `issue_tracker`、`orchestrator`、`web`、`agent` にはプロセス ID（`pid`）、接続先（`addr`）、起動時刻（`started_at`）と、該当する場合はデータベースのパス（`db`）が記録されます。`process_started_at` と `executable` はプロセスの識別に使います。
- `selected_project` は `tq project use demo` で保存するプロジェクトキーです。`tq issue create` などは `--project`、管理対象のディレクトリ、Git の `origin` の順で対象を探し、特定できなければこのキーを使います。詳しくは[プロジェクトの管理](../guides/project-management.md)を参照してください。
