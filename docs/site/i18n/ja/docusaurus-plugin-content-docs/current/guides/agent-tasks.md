---
id: agent-tasks
title: CLI と専用UI で Agent タスクを操作する
---

# CLI と専用UI で Agent タスクを操作する

独立サービスの Agent がタスクの予定、会話、実行履歴を管理します。Issue のワークフローは orchestrator が担当します。
プロジェクト ID は Issue Tracker ごとに割り当てられます。CLI と専用UI で同じ Issue Tracker と Agent に接続してください。

## 開発版を起動する

`tqdev service --help` に4サービスが表示され、`tqdev agent task --help` でタスクの操作を確認できる開発版を使います。
サービスを停止した状態で、利用者のシェルから操作します。マイグレーションの前に対象のホームを確認してください。
開発版の既定は `~/.tasq-dev` で、`TQ_HOME` を指定するとそちらが優先されます。

正式版のホームを指定したシェルを使う場合は、`export TQ_HOME="$HOME/.tasq-dev"` で開発版の既定ホームに切り替えます。`tqdev config` で確認してから進んでください。

```sh
tqdev migrate
tqdev migrate orchestrator
tqdev migrate agent
tqdev service start
tqdev service status
```

4行とも `running` であることを確認します。初回実行前に [Codex のバージョンと認証](../getting-started/setup-guide.md#codex-authentication)を確認し、以下の[既定ポート](../getting-started/install.md#services)を実際の Issue Tracker と Agent のポートに置き換えます。

```sh
export TQ_API_URL=http://127.0.0.1:37651
export TQ_AGENT_URL=http://127.0.0.1:37654
tqdev project list
```

CLI でタスクを操作するには Agent の URL が必要です。操作名と ID の後に `--agent-url` を指定すると環境変数より優先されます。

Issue Tracker でプロジェクトを開き、サイドバー下部のサービス選択から Agent に切り替えます。同じタブでそのプロジェクトのタスクが開きます。Agent からも同じ操作で課題に戻れます。
Agent の URL を直接開くこともできます。タスク詳細は `/projects/:projectId/tasks/:taskId` です。どちらも数値 ID です。同じホームを使えば、既存のタスクと実行履歴は同じ ID で参照できます。

## タスクを試す

登録済みの検証用プロジェクトを使います。`demo`、タスク ID `7`、実行 ID `10` は実際の出力に合わせてください。
編集中に予定時刻を迎えないよう、開始日時を未来に設定して手動で試します。

```sh
tqdev agent task create --project demo --name Report --instruction 'List open issues' --started-at 2099-01-01T00:00:00Z
tqdev agent task list --project demo
```

1. Agent で「demo」を開き、「Report」を選びます。「指示」を変更して「保存」を押し、下の最初のコマンドで保存内容を確認します。
2. 「保存済みの内容で実行」を押します。実行待ちまたは実行中なら「実行を取り消す」で停止できます。「実行履歴」の「更新」を押し、実行 ID、実行時の指示、最終回答またはエラーを照合します。
3. 終了後に「セッションをリセット」を押して確定します。次回から新しい会話が始まり、以前の指示と回答は履歴に残ります。

```sh
tqdev agent task get 7 --project demo
tqdev agent task runs 7 --project demo
tqdev --output json agent task get-run 7 10 --project demo
```

「タスクを追加」で複数の作成先を選びます。新規タスクは既定で無効です。「設定」の「タスクをコピー」は保存済みの設定を使い、別の ID で無効なタスクを作成します。会話と履歴は引き継ぎません。
一部が拒否された場合は「失敗した作成先だけ再試行」を押します。結果が不明な場合は、再作成の前に作成先の一覧を確認します。
一括編集では変更する項目だけを選びます。再試行は表示中の失敗行だけが対象です。

別のプロジェクトに切り替えて、タスク一覧が分かれていることを確認します。検証後は対象のタスクだけを選んで「削除」を押します。
確定すると履歴も削除され、復元できません。CLI での操作は [CLI リファレンス](../reference/cli-reference.md#agent-tasks)を参照してください。

## 時刻と権限

CLI での作成時の既定は有効、単発、サービスの現在時刻に開始です。CLI の日時には RFC 3339 の時差または `Z` を付けます。
「開始日時」はブラウザーの現地時間です。次の例ではサービスの現地時間で毎朝9時に実行します。
開始日時以降で最初に条件に合う時刻が初回です。保存後に「次回予定」を確認してください。

```sh
tqdev agent task create --project demo --name Daily --instruction 'List open issues' --repeat --cron-formula '0 9 * * *'
```

Cron は分・時・日・月・曜日の順です。検証後は `8` を「Daily」の作成時に返された ID に置き換え、定期実行と手動実行の両方を無効にします。

```sh
tqdev agent task update 8 --project demo --enabled=false
```

Agent は Codex の一時スレッドを使います。サンドボックスは読み取り専用でネットワーク接続は無効、承認ポリシーは `never` です。
専用ツールでは対象プロジェクトの参照、Issue の一覧取得・参照・作成・更新、コメントの一覧取得・追加ができます。
読み取り専用の環境でも Issue Tracker には書き込めるため、有効にする前に指示を確認してください。
既定では同時に10件まで、1回につき30分まで実行します。モデルと推論の強度には Codex の設定を使います。
Agent を直接起動する場合は、`-model` と `-reasoning-effort` で個別に上書きできます。

## Tasq の文書を点検・修正する

上記の接続先と登録済みの `tasq` プロジェクトを使い、リポジトリのルートで実行します。
Orchestrator が `ready` の課題を実行できるようにしてください。Agent は未完了の同じ点検がない場合にだけ
`ready` の課題を作成します。Orchestrator が起動した作業エージェントは現行の英日文書を点検し、
根拠のある修正を加え、根拠とビルド・リンク検査の結果を課題に報告します。修正が不要なら差分や PR は作りません。

```sh
tqdev agent task list --project tasq
```

同じ目的のタスクがなければ登録します。手動で実行できるよう、自動実行の開始日時を遠い将来に設定します。

```sh
tqdev agent task create --project tasq --name 'Check Stale Document' --started-at 2099-01-01T00:00:00Z --instruction - < scripts/dev/check-docs.txt
```

`7` は有効なタスクの ID に置き換えます。既存タスクに指示を取り込むときや、指示ファイルの変更を反映するときは
`update` を使います。スケジュールは維持されます。点検のたびに `run` を実行します。

```sh
tqdev agent task update 7 --project tasq --instruction - < scripts/dev/check-docs.txt
tqdev agent task run 7 --project tasq
tqdev agent task runs 7 --project tasq
```

実行履歴の最終回答から課題番号を取得し、`tqdev comment list ISSUE_ID` で点検結果を確認します。
Agent の実行が終わっても、課題の作業はまだ始まっていない場合があります。

## 再起動と障害対応

`tqdev service stop` で停止し、起動し直してポートを再確認します。再開するのは実行待ちの分だけです。
実行中だったものは `interrupted` になります。停止中に過ぎた予定はスキップとして記録され、消化済みの単発予定は再実行されません。
手動で再実行する前に履歴を確認してください。

- **切り替えられない場合**。Web の `-agent-url` と Agent の `-web-url` が実際の接続先と一致するか確認します。Agent 停止中も課題を操作できます。復帰後にサービス選択で再確認します。
- **タスクが見つからない場合や競合した場合**。両方の接続先、プロジェクトキー、各 ID を確認し、最新の状態を取得します。リセットする前に実行の終了を待つか取り消してください。
- **実行が失敗した場合**。`tqdev logs agent` と履歴のエラーを確認します。
  Agent の実行環境で [Codex の確認手順](../getting-started/setup-guide.md#codex-authentication)を再実行してください。
  モデルが未対応の場合は、アカウントで利用できるモデルを選んでください。
  `cannot verify isolated Codex thread` が出たら、エラーにある項目を確認します。
  `cliVersion` の場合は検出値と Agent 実行環境の `codex --version` を照合します。
  Codex CLI 0.179.0 以上が必要です。欠落や形式不正の場合は、Agent が起動する
  app-server を確認します。他の項目では、表示された隔離設定を満たすか確認してから再実行します。
  再起動や切断で一時スレッドが失われた場合、次の実行で自動的に新しい会話を始めます。
  実行履歴は残ります。手動でセッションをリセットする必要はありません。
