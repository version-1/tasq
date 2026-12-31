---
id: project-management
title: プロジェクトの管理
---

# プロジェクトの管理

Git リポジトリを登録すると、Orchestrator が作業用のリポジトリを準備し、課題ごとにワークツリーを作成します。元の作業ディレクトリはそのまま使えます。

## リポジトリを登録する {#register}

`tq config` で使用中のホームを確認し、[サービスを起動](../getting-started/install.md#services)します。Orchestrator の実行ユーザーが SSH または HTTPS で対話なしに取得できるようにします。認証には SSH エージェントや認証ヘルパーを使い、URL にトークンを含めないでください。

手元のリポジトリで `origin` を確認してから登録します。以降の `demo` は自分のプロジェクトキーに置き換えてください。キーの既定値はリポジトリ名で、登録後は変更できません。

```sh
git remote get-url origin
tq project add . --slug demo
tq project status demo
```

URL とブランチを直接指定する場合は、代わりに `tq project add git@example.org:team/demo.git --slug demo --base main` のように実行します。`--base` を省略するとリモートの既定ブランチを使います。Web UI の **Add Project** でも Git URL を指定できます。

`pending` や `cloning` の間は `tq project status demo` で進捗を確認します。`ready` になれば課題を実行できます。`failed` の場合は表示された原因を解消し、`tq project retry demo` で再試行します。

## 同期と設定変更

`tq project sync demo` でリモートの最新の参照を取得します。課題を再開するときは、既存のワークツリーをリベースせずに再利用します。同時実行数を変更する前に、継承した設定を確認しましょう。

```sh
tq project settings --global
tq project settings --project demo
tq project settings --project demo --patch '{"max_concurrent_agents":2}'
```

継承に戻すには該当項目に `null` を指定します。プロンプト、フック、全体の上限は[ワークフローの設定](workflow-configuration.md)を参照してください。

## アーカイブと復元

**移行済みのプロジェクト**は `tq project remove demo` でアーカイブし、`tq project restore demo` で復元できます。処理状況は `tq project status demo` で確認します。

:::warning
旧形式のプロジェクトでは remove によってデータが削除されます。残す場合は先に移行してください。`tq project purge demo` はアーカイブ済みのローカルデータと履歴を完全に削除する場合に限って使います。未コミットまたは未プッシュの作業があると削除は保留されます。リモートは変更されません。
:::

## 既存プロジェクトを移行する {#migration}

旧ワーカーを停止し、必要な変更を保存してプッシュします。旧ワークツリーは残りますが、未プッシュの変更は転送されません。元のリポジトリがあるホストで `legacy` を対象のキーに置き換え、移行内容を確認します。

```sh
tq project migrate --dry-run --project legacy
```

ワークフロー設定のうち、移行対象はデータベースに保存された項目だけです。未対応項目の警告を確認し、`origin` が未設定なら修正してから進みます。

```sh
tq project migrate --project legacy
tq project status legacy
tq issue list --project legacy
```

移行前の ID、課題、コメント、履歴と照合します。クローンに失敗したらアクセス設定を修正し、`tq project retry legacy` を実行します。
