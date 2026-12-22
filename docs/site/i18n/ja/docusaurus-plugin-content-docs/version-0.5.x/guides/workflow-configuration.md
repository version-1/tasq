---
id: workflow-configuration
title: Workflow Configuration
sidebar_position: 1
---

# Workflow Configuration

## どのワークフローが適用されるか

Tasq は課題を割り当てるたびに、そのプロジェクトのワークフローを次の順で探します。最初に見つかったものを使い、複数の設定を組み合わせることはありません。

1. `file` — 登録したリポジトリのルートにある `WORKFLOW.md`
2. `db` — データベースに保存したプロジェクト固有の上書き設定
3. `global` — Tasq のホームにある `WORKFLOW.md`（既定では `~/.tasq/WORKFLOW.md`、`TQ_HOME` を設定した場合は `$TQ_HOME/WORKFLOW.md`）

選択したワークフローへの変更は次回の割り当てから反映されます。実行中のエージェントは開始時の設定を使い続けます。

## リポジトリで設定する

次の例をリポジトリのルートに `WORKFLOW.md` として保存します。2 行の `---` で囲んだ YAML でフックを設定し、その下の Markdown にエージェント向けのプロンプトテンプレートを書きます。

```yaml
---
hooks:
  before_run: |
    echo "Preparing workspace"
  timeout_ms: 30000
---
Work on issue {{ issue.id }}: {{ issue.title }}.
Run the relevant tests and summarize the results.
```

この例では、各試行の前に課題のワークスペースで `Preparing workspace` を出力します。タイムアウトはフックごとに 30 秒です。`before_run` が失敗するかタイムアウトすると、その試行を中止します。プロンプトを生成するときに、Tasq が課題の ID とタイトルを埋め込みます。

`demo` をプロジェクトキーに置き換えて、選択されたワークフローを確認します。

```sh
tq workflow show --project demo
```

先頭に `# Source: file` とリポジトリ内のファイルのパスが表示され、その後にファイルの内容が続きます。

## プロジェクト固有の上書き設定を保存する

リポジトリに `WORKFLOW.md` がない場合は、上の例を `local-workflow.md` として保存し、次のコマンドを実行します。

```sh
tq workflow add --project demo --file local-workflow.md
tq workflow show --project demo
```

出力の先頭に `# Source: db` と表示されます。後からリポジトリに `WORKFLOW.md` を追加すると、そのファイルが優先されます。保存した上書き設定を削除するには `tq workflow remove --project demo` を実行します。リポジトリにファイルがなければ、削除後の `workflow show` にはホームのファイルがある場合は `# Source: global`、ない場合は `workflow not found` と表示されます。

## フックの実行と失敗時の挙動

Tasq は課題のワークスペースを作業ディレクトリとして、各フックを `bash -lc` で実行します。`hooks.timeout_ms` にはミリ秒単位で正の整数を指定します。既定値は 60,000 ミリ秒です。0 や負の値を指定すると設定の検証に失敗します。

タイムアウトはスクリプトの失敗と同じ扱いです。

| フック | 実行のタイミング | 失敗またはタイムアウト時の処理 |
| --- | --- | --- |
| `after_create` | ワークスペースを新規作成したときのみ | 作成を中止し、作成途中のワークスペースのディレクトリを削除します。 |
| `before_run` | 各試行でエージェントを起動する前 | エージェントを起動せず、今回の試行を中止します。 |
| `after_run` | 各試行の終了後 | 警告を記録し、試行結果はそのままにします。 |
| `before_remove` | ワークスペースのディレクトリが存在する場合、削除する前 | 警告を記録し、削除処理を続けます。 |
