---
id: setup-guide
title: セットアップガイド
sidebar_position: 4
---

# セットアップガイド

このガイドでは、Codex を使ったエージェント作業を Tasq で繰り返し実行する前に必要な、
`tq` 外の最小ローカルセットアップを扱います。

これらの設定は信頼済みのローカルプロジェクトに限定してください。Git history、
リモート状態、認証情報、システム設定を変更できるコマンドに広い global permission
を与えることは避けてください。

## Codex 認証 {#codex-authentication}

Agent の定期タスクには Codex CLI **0.179.0 以上**が必要です。`PATH` に追加し、Agent を起動するユーザーで、起動時と同じ `CODEX_HOME`（既定は `$HOME/.codex`）を使って `codex --version` と `codex login status` を確認します。

未認証なら `codex login` を実行し、再度確認します。Agent はこのログイン状態を使うため、認証情報のコピーは不要です。環境変数を変えたら Agent を再起動してください。GitHub の認証は別に行います。ログイン方法は [Codex の認証](https://developers.openai.com/codex/auth)を参照してください。

## エージェントが迷わず `tq` を使えるようにする

`tq` コマンドは、人間が毎回直接入力するよりも、Codex や Claude Code などの
エージェントから使う場面が多いコマンドです。Tasq をインストールして `tq` コマンドを
`PATH` 上で使えるようにしたうえで、エージェント環境に `tasq-cli` agent guide を
インストールするか、参照できるようにしてください。

`tasq-cli` が使える状態だと、エージェントは代表的な `tq` コマンド、課題の確認、
コメント、状態遷移、サービス操作を小さなリファレンスとして参照できます。これにより、
エージェントがタスクを確認したり、進捗を更新したり、作業を戻す前にメモを残したりする
ときの迷いを減らせます。

Tasq をインストールする手順は [インストール](./install) を参照してください。
コマンドの挙動と API 解決の詳細は [tq CLI](./concepts/tq-cli) を参照してください。

## Managed Project を登録する

例では開発用プロファイルを使います。変更前に `tqdev config` で接続先と設定を確認してください。既定のホームは `tqdev` が `~/.tasq-dev`、`tq` が `~/.tasq` です。`TQ_HOME`、API 接続先、グローバル設定の `managed_root` を分けてください。上書きすると両方から同じデータを操作できてしまいます。

[Agent タスク](../guides/agent-tasks.md)の手順で同じプロファイルの4サービスを起動します。Orchestrator の実行ユーザーが SSH または HTTPS で対話なしに fetch できることを確認します。認証情報はホストの SSH エージェントや認証ヘルパーで管理し、URL にトークンを含めないでください。

```sh
tqdev project add git@example.org:team/demo.git --slug demo --base main
tqdev project status demo
```

URL とブランチを実際の値に置き換えます。代わりに checkout で `tqdev project add .` を実行すると、Tasq は `origin` だけを参照します。slug の既定値はリポジトリ名で、登録後は変更できません。`--base` を省略するとリモートの既定ブランチを使います。

`project status` で `pending` → `cloning` → `ready` の順に進むことを確認します。Issue を実行できるのは `ready` のときだけです。`failed` の場合は理由を確認し、アクセスの問題を解消して `tqdev project retry demo` を実行します。Managed Project 対応版の Web UI ではプロジェクト追加時に Git URL を入力し、プロジェクト設定で状態確認や再試行ができます。

## 既存プロジェクトを移行する

先に旧ワーカーを停止します。元の checkout があるホストで `legacy` を対象のキーに置き換え、1 行目だけを実行して警告を確認してから進めます。

```sh
tqdev project migrate --dry-run --project legacy
tqdev project migrate --project legacy
tqdev project status legacy
tqdev issue list --project legacy
```

ID、Issue、コメント、履歴を移行前の記録と照合します。変換対象は DB に保存したワークフロー設定だけで、変換できない項目は警告に表示されます。旧 worktree はそのまま残ります。未コミット・未 push の作業は転送されないため、必要な変更は別途保存して push してください。origin がない場合は修正して再移行し、clone 失敗時は `project retry` を使います。

<a id="最小限の-codex-権限設定"></a>

## 最小限の Codex 権限設定 {#minimal-codex-permissions}

Orchestrator は既定でホーム配下に `projects/demo/repo.git` と `projects/demo/worktrees/issue-<id>` を作成します。書き込み先は対象 Issue の worktree、必要な Git 管理領域、許可済みキャッシュに限定します。別 Issue の worktree、サービスの DB、元の checkout に書き込み権限を追加しないでください。Git の参照とオブジェクトは共有するため、信頼できるリポジトリと hooks を使います。

リポジトリの指示は `AGENTS.md` に記載します。Managed 実行では `WORKFLOW.md` を読みません。設定は項目ごとに既定値、グローバル設定、プロジェクト設定の順に上書きし、`null` で継承に戻せます。hook 失敗時の挙動と再試行は[ワークフロー設定](../guides/workflow-configuration)を参照してください。

```sh
tqdev project settings --global
tqdev project settings --project demo --patch '{"max_concurrent_agents":2}'
tqdev project sync demo
```

sync は最新の参照を取得します。Issue の再開時には既存の worktree を rebase せず再利用します。**Managed 移行済み**なら `tqdev project remove demo` でアーカイブし、`tqdev project restore demo` で再準備できます。未移行の場合は remove でデータが削除されます。アーカイブ後、ローカルデータと履歴を完全に削除する場合に限り `tqdev project purge demo` を使います。未コミット・未 push の作業があると削除は保留されます。要求後に状態を確認してください。リモートは変更されません。

<a id="コマンド権限のカバレッジを確認する"></a>

## コマンド権限のカバレッジを確認する {#verify-command-permission-coverage}

自律実行の前に、リポジトリの `tasq-permission-check` スキルで、設定した Rules
ファイルに対する Tasq ライフサイクルのコマンド許可を確認します。このスキルは
`codex execpolicy check` を使い、列挙したライフサイクルコマンド自体は実行しないため、
project、issue、commit、pull request を作らずに不足している Rule を見つけられます。

エージェントでまだ利用できない場合は、Tasq リポジトリからスキルをインストールします。

```sh
python "${CODEX_HOME:-$HOME/.codex}/skills/.system/skill-installer/scripts/install-skill-from-github.py" \
  --repo version-1/tasq \
  --path .agents/skills/tasq-permission-check
```

次に、プロジェクトで使う Rules ファイルに対して `tasq-permission-check` を実行するよう
Codex に依頼してください。Tasq checkout 内で直接確認する場合は、次を実行します。

```sh
bash .agents/skills/tasq-permission-check/scripts/check-execpolicy.sh \
  --rules codex/rules/tasq-dev.rules
```

`allow` 以外の結果は権限不足です。該当コマンドに必要な最小限の Rule だけを追加してから、
もう一度確認してください。ライフサイクルコマンドの一覧と報告形式は
[スキルの手順](https://github.com/version-1/tasq/blob/main/.agents/skills/tasq-permission-check/SKILL.md)
を参照してください。
