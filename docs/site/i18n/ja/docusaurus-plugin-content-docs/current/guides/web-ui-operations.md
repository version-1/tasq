---
id: web-ui-operations
title: Web UI Operations
sidebar_position: 2
---

# Web UI Operations

[4サービスを起動](../getting-started/install.md#services)し、`tq service status` でポートを確認します。以前のブックマークが別のサービスを指している場合があるため、`tq web` で現在の画面を開きます。

## Auto Merge {#auto-merge}

レビュー中（`review`）のカードで **…** を開くと、**Auto OK** の代わりに **Auto Merge** が表示されます。Orchestrator が稼働し、再開可能なセッションがあり、待機中や実行中のタスクがないことが条件です。課題の `pull_request` に GitHub PR を登録してください。操作できない場合は、項目にポインターを合わせるかフォーカスすると理由が表示されます。

オンにすると、その場で1回のマージを依頼します。エージェントはドラフトの解除、競合や CI エラーの修正、プッシュを行い、必要なチェックと承認がそろうとマージできます。

- **Auto Merge Pending** の間は、オフにするか **Cancel** で取り消します。
- **Auto Merging** の間は **Stop** で停止します。**Stopping** の表示が消えるまで待ちます。GitHub に送信済みのマージ要求は撤回できません。
- **マージ結果未確認** の場合は **PR を開く** で GitHub の状態を確認してから再試行します。

CLI では `tq issue auto-merge <id>` で開始します。末尾に `--status` を付けると状態を確認でき、`--stop` を付けると取り消しまたは停止ができます。

## トラブルシューティング

Web が起動しない場合は `tq service status` と `tq logs web` を確認します。未適用のマイグレーションがある場合は実行中の処理が終わるのを待ち、`tq service stop` で停止してから[起動手順](../getting-started/install.md#services)をやり直してください。

画面に課題が表示されない場合は `tq logs issue-tracker` とプロジェクトの登録状況を確認し、`tq issue list --project <key>` の結果と照合してください。
