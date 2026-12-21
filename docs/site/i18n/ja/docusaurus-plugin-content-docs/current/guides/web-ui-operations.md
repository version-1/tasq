---
id: web-ui-operations
title: Web UI Operations
sidebar_position: 2
---

# Web UI Operations

Web UI は local issue operations の browser surface です。複数 issues の scan、status 変更、Markdown rendering 付きの descriptions と comments の review に特に有用です。

## Local Services を起動する

```sh
tq migrate
tq migrate orchestrator
tq migrate agent
tq service start
tq service status
```

[インストール](../getting-started/install.md)で説明したとおり、既定ポートは `issue-tracker` が `37651`、`web` が `37653` です。

いずれかの既定ポートが使用中の場合、`tq service start` は4サービスすべてに代替ポートを提案します。表示された接続先を確認し、`y` を入力して承認します。確認を省いて承認するには、起動時に `tq service start -y` を使います。

`tq service status` で `issue-tracker` と `web` がともに `running` であることを確認し、`PORT` 列で実際のポートを確認します。以前のブックマークが別のサービスを指している場合があるため、次のコマンドで現在の Web UI を開きます。

```sh
tq web
```

## Runtime Ports

host-only service mode は fixed local ports を使います。ポート表は [インストール](../getting-started/install.md)を参照してください。

Discovery metadata は `$TQ_HOME/system/state.json` に書き込まれ、logs は `$TQ_HOME/system/log/` 配下に書き込まれます。

## Troubleshooting

```mermaid
flowchart TD
  Problem[Web UI does not load] --> Status[Run tq service status]
  Status --> Running{Services running?}
  Running -->|no| Start[Run tq service start]
  Running -->|yes| Logs[Check tq logs web]
  Logs --> Tracker[Check tq logs issue-tracker]
  Tracker --> Migrations{Migration error?}
  Migrations -->|yes| Migrate[Run tq migrate]
  Migrations -->|no| Ports[Confirm local ports are available]
```

Web UI は読み込めるが issue data が missing の場合は、project が登録済みであることと、`tq issue list --project <key>` が期待する issues を返すことを確認してください。
