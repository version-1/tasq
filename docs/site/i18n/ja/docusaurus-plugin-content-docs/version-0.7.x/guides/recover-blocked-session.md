---
id: recover-blocked-session
title: blocked になったセッションを復旧する
sidebar_position: 4
---

# blocked になったセッションを復旧する

Codex が blocked になった場合、ターミナル接続を失った場合、または別のシェルから
続けたい場合は、最初からやり直さず、保存済みセッションを resume します。

## 手動で再開する前に Auto OK を確認する

Web UI の課題カードの操作メニューで [Auto OK](../getting-started/concepts/issue-tracker.md) を確認します。既定ではオフです。

- **自動で再開する場合**は、`blocked` の課題で Auto OK をオンにします。課題はすぐに `ready` になり、順番が来ると Tasq が最新のスレッドに `ok` を送ります。受理されると通常は `in_progress` に移り、`tasq-auto-ok` が進捗コメントを残します。送信待ちや実行中は手動で再開しないでください。
- **手動で再開する場合**は、送信前に Auto OK をオフにして予約を取り消し、課題が `blocked` に戻ったことを確認します。5 回目の受理で自動的にオフになっても、そのターンは実行されます。**Activity** で実行が終了したことを確認してから次の手順に進みます。

管理対象プロジェクトで作業環境の準備に失敗した場合は、Auto OK の予約を保持し、次回以降のポーリングで準備を再試行します。

スレッドの復元、起動、返信の受理に失敗すると、返信回数は増えず、Auto OK はオフになり、課題は `blocked` に戻ります。ブロッカーコメントで原因を確認し、解消してから再開してください。受理後の失敗は通常の実行失敗として扱われ、再び `blocked` になると次の自動返信が予約されることがあります。

## thread ID を確認する

1. Web UI で対象の課題を開きます。
2. **Activity** タブを開きます。
3. 最新の実行行を見つけます。
4. その実行の thread ID をコピーします。

thread ID は、その課題に取り組んでいた Codex セッションを識別します。CLI から
resume するときにこの値を使います。

## CLI から resume する

repository checkout で `codex resume` を実行し、Activity タブでコピーした
thread ID を渡します。

```sh
codex resume <thread id>
```

Web UI に実行の thread ID がない場合は、Codex CLI のセッション選択画面に
fallback します。

```sh
codex resume
```

現在の作業ディレクトリの最新セッションを resume することもできます。

```sh
codex resume --last
```

## セッションを現在の状態に合わせる

resume 後は、blocked 中に変わったことを短く伝える復旧用プロンプトを送ります。

```text
Continue the previous task. First run git status, inspect the latest diff, and
then proceed from the current repository state.
```

resume したセッションは以前の transcript と plan history を保持するため、Codex は
以前のコンテキストを使えます。ただし、編集前には現在の working tree を再確認させて
ください。
