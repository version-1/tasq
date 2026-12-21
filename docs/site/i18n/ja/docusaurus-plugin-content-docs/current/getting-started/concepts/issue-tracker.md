---
id: issue-tracker
title: Issue Tracker
sidebar_position: 3
---

# Issue Tracker

issue-tracker は Tasq work の user-facing source of truth です。

プロジェクト、課題、課題 Artifact、コメント、添付ファイルのメタデータ、サマリーデータを SQLite に保存します。
また、`tq`、Web UI、agents、その他の clients が使う API を提供します。

## 責務

- project、issue、comment、attachment データを保存・validate し、Tasq work の唯一の source of truth となる。
- `tq`、Web UI、agents が使う project、issue、comment、attachment、workflow、summary API を提供する。
- プルリクエスト URL など、課題に関連付ける外部 Artifact を保存する。

責務の全リストと所有境界は [Architecture: issue-tracker](https://github.com/version-1/tasq/blob/main/docs/design/architecture.ja.md#issue-tracker) を参照してください。

## 課題の標準的な状態遷移

次の図は標準的な作業の流れを示します。`PATCH /api/v1/issues/{id}` はステータスが定義済みの値かどうかを検証します。現在の状態から矢印がない状態にも変更できます。

```mermaid
stateDiagram-v2
  [*] --> backlog
  backlog --> ready
  ready --> in_progress
  in_progress --> review
  review --> done
  in_progress --> blocked
  ready --> blocked
  blocked --> ready
  blocked --> in_progress
  in_progress --> failed
  failed --> backlog
  ready --> cancelled
  in_progress --> cancelled
  backlog --> cancelled
  ready --> duplicate
  backlog --> duplicate
```

作業を妨げていた問題が解消したら、`tq issue ready <issue-id>` で課題を `blocked` から `ready` に戻せます。

`GET /api/v1/queue` は `ready` の課題を依存関係に応じて分類します。依存先が `done`、`cancelled`、`duplicate` のいずれかになった場合にのみ、その依存関係が解消します。依存先がないか、すべての依存関係が解消した課題は `queued` に入ります。依存先が 1 件でも `blocked` や `failed` などの未解消の状態なら、後続の課題は `pending` に残ります。

## Auto OK による自動再開

Auto OK は課題ごとの設定で、既定ではオフです。課題カードの操作メニューでオンにすると、
理由を問わず課題が `blocked` になるたびに、Issue Tracker が返信を予約して
`ready` に戻します。すでに `blocked` の課題でオンにすると、すぐに予約されます。

依存関係が解消し、現在の実行が終了して実行枠が空くと、Tasq は保存済みの最新の
スレッドを再開し、1 ターンで `ok` だけを送ります。これは会話への返信であり、
コマンド実行やファイル変更の承認には使われません。

`turn/start` が受理されると返信回数が増え、課題がまだ `ready` なら
`in_progress` に移ります。5 回目のターンは実行されますが、Auto OK はオフになり、
次に停止すると `blocked` のままになります。設定と回数はサービスの再起動後も保持され、
オフからオンに切り替えると回数がリセットされます。

受理前に送信に失敗すると、Auto OK はオフになり、課題は `blocked` に戻ります。
手動で再開する前に[復旧手順](../../guides/recover-blocked-session.md)を確認してください。

## データ構造

各課題はプロジェクト、タイトル、説明、ステータス、優先度、任意の担当者、時刻、コメント、任意の画像添付、`artifacts` 配列を持ちます。初期の Artifact は、各課題に 1 件だけ関連付けられる `pull_request` URL です。Markdown の説明とコメントでは、`attachment://<id>` URL を使ってアップロード済み画像を参照できます。

issue-tracker API は JSON success responses を `{ "data": ..., "meta": {} }` として、
error responses を `{ "error": { "code": "...", "message": "..." }, "meta": {} }` として
返します。
