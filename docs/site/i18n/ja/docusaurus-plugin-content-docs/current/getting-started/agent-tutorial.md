---
id: agent-tutorial
title: エージェントチュートリアル
sidebar_position: 3
---

# エージェントチュートリアル

React と TypeScript で作る TODO アプリの計画を10件の課題に分け、最初の2件を実行待ちにします。Codex がアプリの土台を作る間、2件目は待機します。最初のプルリクエスト（PR）をマージして課題を完了すると、2件目が自動で動き出すところまで確認できます。

**計画の確認 → 起票 → 実行待ち → PR のレビュー → 後続課題の開始**

![作業の進み具合に応じて課題が並ぶ Tasq のカンバンの例](/img/issue-board.png)

画面例にはサンプルのプロジェクトを使っています。実際には `tasq-todo` と、手元で発行された課題 ID が表示されます。

## 事前準備

[インストール](install.md)を済ませ、Tasq を起動する環境で次のコマンドを実行します。

```sh
tq service status
codex --version
codex login status
gh auth status
git --version
node --version
npm --version
```

- **Tasq** — 4サービスすべてが `running` なら準備完了です。[サービスの起動](install.md#services)で Orchestrator も起動します。
- **エージェント** — 計画と起票には Codex または Claude Code を使えます。Claude Code で計画した場合も、Orchestrator が実装を依頼するために [Codex CLI の認証](../guides/codex-setup.md#codex-authentication)が必要です。
- **開発ツール** — Git と認証済みの GitHub CLI を用意します。自分のフォークへのプッシュと PR 作成ができることを確認してください。アプリのビルドとテストには Node.js と npm を使います。

## 1. サンプルプロジェクトを登録する

GitHub で [version-1/tasq-todo](https://github.com/version-1/tasq-todo) をフォークし、`<your-account>` を自分の GitHub ユーザー名に置き換えます。

```sh
git clone https://github.com/<your-account>/tasq-todo.git
cd tasq-todo
git remote get-url origin
```

`origin` が自分のフォークを指していることを確認します。Tasq はこの URL を使い、エージェントの作業用に別のリポジトリを準備します。

```sh
tq project add . --slug tasq-todo
tq project status tasq-todo
```

`pending` や `cloning` と表示されたら、しばらく待って状態確認のコマンドだけを再実行します。**プロジェクト**が `ready` になれば、作業用のワークツリーを作れる状態です。個々の**課題**を `ready` にするのは手順4です。

## 2. 開発計画を確認する

クローンしたリポジトリの `docs/plan.md` にある[開発計画](https://github.com/version-1/tasq-todo/blob/main/docs/plan.md)を開きます。T1〜T10 は計画上のタスク番号です。矢印は先に終えるタスクから、それを必要とするタスクに向かっています。

```mermaid
flowchart TD
  T1["T1 · 初期構築"] --> T2["T2 · 状態管理"]
  T1 --> T10["T10 · CI"]
  T2 --> T3["T3 · 追加と一覧表示"]
  T3 --> T4["T4 · 完了の切り替え"]
  T3 --> T5["T5 · 編集"]
  T3 --> T6["T6 · 削除"]
  T3 --> T7["T7 · 絞り込み"]
  T3 --> T9["T9 · スタイル"]
  T2 --> T8["T8 · localStorage"]
  T4 --> T8
  T5 --> T8
  T6 --> T8
```

T1 の完了後は T2 と T10 を並行して進められます。T8 では再読み込み後も変更が残るかテストするため、T2 に加えて T4〜T6 の機能が必要です。実際の同時実行数は空き枠によって変わります。

`tasq-todo` ディレクトリで Codex または Claude Code のプランモードを開き、次のように依頼します。

```text
docs/plan.md を読み、T1〜T10 の直接の依存先と完了条件を一覧にしてください。
まだファイルの編集、課題の作成、実装はしないでください。
```

## 3. エージェントに10件の課題を登録させる

提案された依存関係を図と照らし合わせます。計画を承認したらプランモードを終了し、コマンドを実行できる状態で次のように依頼します。[`tasq-cli` スキル](../guides/tasq-tools.md)の導入は任意です。

```text
tq issue list --project tasq-todo で登録済みの課題を確認し、重複を避けてください。
docs/plan.md の T1〜T10 を tq issue create --project tasq-todo --status backlog で登録してください。
タイトルの先頭にタスク番号を付け、説明に作業範囲と完了条件を含めてください。
依存先から先に作成し、--dependency に実際の Tasq の課題 ID をカンマ区切りで指定してください。
各課題の説明に PR の作成先は私のフォークの main と明記し、実装や ready への変更はしないでください。
タスク番号、課題 ID、依存先の課題 ID を一覧で報告してください。
```

例えば T1 の課題 ID が `101` なら、T2 の起票例は次のようになります。**エージェントが T2 を登録済みなら、このコマンドは実行しません。**

```sh
tq issue create --project tasq-todo --status backlog \
  --title "T2: Todo state logic" --dependency 101 \
  --description "Implement T2 from docs/plan.md with unit tests. Open a PR against main in this fork."
```

10件がすべて `backlog` になっていることを確認し、T1 と T2 の課題 ID を控えます。以下では例として T1 を `101`、T2 を `102` とします。**コマンドを実行する前に、必ず手元の課題 ID に置き換えてください。**

```sh
tq issue list --project tasq-todo
```

## 4. カンバンで T2、T1 の順に実行待ちにする

適用されるプロンプトとフックを確認し、カンバンを開きます。エージェントはファイルの編集、テスト、ブランチのプッシュ、フォークへの PR 作成を行います。事前に[作業範囲](../guides/codex-permissions.md#minimal-codex-permissions)と[コマンドの実行権限](../guides/codex-permissions.md#verify-command-permission-coverage)を確認してください。

```sh
tq project settings --project tasq-todo
tq web
```

**tasq-todo** を選び、**Dependencies** ビューで T2 が T1 に依存し、T1 には依存先がないことを確認します。課題詳細の **Dependencies** 欄でも確認できます。依存先が抜けていたら、ここで修正してください。

![右側に状態と依存先、説明の上に Activity タブがある課題詳細の例](/img/issue-detail.png)

**Board** に戻り、先に T2 の **Ready** を押します。T2 が T1 の完了を待っていることを確認してから、T1 の **Ready** を押します。残り8件は `backlog` のままにします。CLI で操作する場合は、次の順で実行します。

```sh
tq issue ready 102
tq issue ready 101
```

## 5. 最初の実行を追跡する

Orchestrator が T1 を選び、専用の Git ワークツリーを準備します。T1 の **Activity** タブで実行状況を追い、コメントで進捗、テスト結果、PR のリンクを確認します。

| タイミング | T1 | T2 |
| --- | --- | --- |
| 2件を実行待ちにした直後 | `ready` | `ready` |
| Codex がアプリの土台を実装中 | `in_progress` | `ready` |
| 最初の PR がレビュー待ち | `review` | `ready` |
| 後続の実行が開始 | `done` | `in_progress` |

T1 が `review` の間、T2 は待機します。Tasq が依存関係を解決済みとみなす状態は `done`、`cancelled`、`duplicate` です。今回は T1 の PR をマージしてから課題を `done` にします。

## 6. PR をマージし、T2 の開始を確認する

1. T1 から PR を開き、マージ先が**自分のフォークの main ブランチ**であることを確認します。`docs/plan.md` の T1 の完了条件と、変更内容やテスト結果を照らし合わせます。
2. GitHub で PR をマージし、**Merged** と表示されたことを確認します。
3. T1 がまだ `review` なら、次のコマンドで `done` にします。この操作は Tasq の課題を完了するだけで、GitHub の PR はマージされません。

```sh
tq issue approve 101
```

カンバンに戻ります。Orchestrator が次に実行できる課題を確認し、空き枠があれば T2 を開始します。**もう一度 Ready を押さずに T2 が `in_progress` に移れば成功です。** T2 の PR も同じ手順でレビュー、マージし、T2 の ID で課題を完了できます。

## 次のステップ

- [自分のプロジェクトを登録](../guides/project-management.md)し、[ワークフローを設定](../guides/workflow-configuration.md)します。
- 実行を再開する [Auto OK](concepts/issue-tracker.md) と、PR のマージを依頼する [Auto Merge](../guides/web-ui-operations.md#auto-merge) を試します。
- [Software Factory](concepts/software-factory.md) と [Agent Service](concepts/agent-service.md) で、定期的な作業から次の課題を生み出す仕組みを確認します。

## トラブルシューティング

- **プロジェクトの準備に失敗する** — `tq project status tasq-todo` で原因を読み、登録したリモートへのアクセスを確認します。原因を解消したら `tq project retry tasq-todo` を実行します。
- **課題が ready のまま動かない** — 依存先を確認します。T1 の PR がマージ済みなら、課題も `done` になっているか確認します。`tq service status` と `tq logs orchestrator` で起動やワークツリーの準備に問題がないか調べます。
- **実行が blocked になる** — 最新のコメントで停止理由を確認します。手動で再開する前に Auto OK と Activity の実行状況を確認し、[セッションの復旧手順](../guides/recover-blocked-session.md)に従います。
- **PR が見つからない** — 再試行する前に、引き継ぎコメントとフォークの PR 一覧を確認します。エージェントの実行環境で `gh auth status`、プッシュ権限、[コマンドの実行権限](../guides/codex-permissions.md#verify-command-permission-coverage)を確認します。
