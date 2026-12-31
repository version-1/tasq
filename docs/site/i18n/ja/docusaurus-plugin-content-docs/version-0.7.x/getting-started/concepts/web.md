---
id: web
title: Web
sidebar_position: 4
---

# Web

Web UI は、browser で Tasq issues を表示・更新するための Go-served Vite and React
application です。

hosted multi-tenant product ではなく、local operations surface として設計されています。
server は service startup 中に local loopback Web port で動作し、API calls を local
backends に proxy します。

## 責務

- issue-tracker API を通じて、ブラウザ上で Tasq issue summaries を render・更新する。
- 課題に該当 Artifact がある場合、課題カードと詳細サイドバーにプルリクエストへのリンクを表示する。
- blocked になったセッションを resume するときに Codex thread ID などの run context を
  確認できるよう、issue activity を表示する。

SPA routing と tracker/orchestrator proxy path を含む責務の全リストは [Architecture: web-ui](https://github.com/version-1/tasq/blob/main/docs/design/architecture.ja.md#web-ui) を参照してください。

## リクエスト経路

Web サーバーはボードと実行状況のリクエストを中継します。Agent が設定されている場合は、サービス切り替えメニューから Agent の専用画面を直接開けます。

```mermaid
sequenceDiagram
  participant B as ブラウザ
  participant W as Web
  participant T as Issue Tracker
  participant O as Orchestrator
  participant A as Agent
  B->>W: /tracker/api/v1/summary
  W->>T: /api/v1/summary
  T-->>W: 課題一覧
  W-->>B: ボードのデータ
  B->>W: /orchestrator/api/v1/state
  W->>O: /api/v1/state
  O-->>W: 実行状況
  W-->>B: 実行状況
  B->>A: サービス切り替えメニューから Agent を開く
```

## 概念上の境界

Web UI は persistence を所有しません。issue-tracker API を通じて issue state を提示・
変更し、該当 views が利用可能な場合は Web server proxy を通じて orchestrator
runtime state を inspect できます。Activity と run links は navigation aids であり、
issue-tracker と orchestrator が引き続き authoritative stores です。

Artifact リンクは表示専用です。安全な新しいタブで開き、プルリクエスト Artifact がない課題ではリンク自体を表示しません。
