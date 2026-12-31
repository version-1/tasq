---
id: configuration
title: Configuration
sidebar_position: 3
---

# 設定リファレンス

Tasq は、マシン単位の設定、実行状態、サービスログ、SQLite データを保存するローカルホームディレクトリとして `TQ_HOME` を使います。

既定では `TQ_HOME` は `~/.tasq` です。リポジトリ内で開発する場合は、ワークスペース内のディレクトリを指定してください。

```sh
export TQ_HOME="$PWD/.tasq"
```

ビルドプロファイルが `dev` の場合、既定のホームは `~/.tasq-dev` です。`TQ_HOME` を明示すると常にそちらが優先されます。起動時に決定したホームが4サービスすべてに渡されます。開発版と正式版のホームは分けてください。

## Directory Layout

```text
$TQ_HOME/
├── config/
│   └── config.yaml
└── system/
    ├── state.json
    ├── log/
    │   ├── issue-tracker.log
    │   ├── orchestrator.log
    │   ├── agent.log
    │   └── web.log
    └── data/
        ├── issues.sqlite
        ├── orchestrator.sqlite
        ├── agent.sqlite
        └── attachments/
```

`config/` は利用者が編集します。`system/` は Tasq のプロセスが管理します。

`tq config` を実行すると、バージョン、ビルドプロファイル、`TQ_HOME` の上書き、解決済みホーム、設定ファイルのパス、解決済みの値を確認できます。機械可読な出力には `tq --output json config` を使用します。

## config.yaml

```yaml
author: "jiro"
max_concurrent_agents: 3
```

| Field | Default | Description |
| --- | ---: | --- |
| `author` | `$USER` | `--author` と `TQ_AUTHOR` が未設定の場合の default comment author。 |
| `max_concurrent_agents` | `10` | 旧設定。現在は DB で管理します。 |

## state.json

running services は discovery metadata を `system/state.json` に書き込みます。

```json
{
  "issue_tracker": {
    "pid": 12345,
    "addr": "127.0.0.1:37651",
    "db": "/Users/me/.tasq/system/data/issues.sqlite",
    "started_at": "2026-06-01T10:00:00Z"
  },
  "orchestrator": {
    "pid": 12346,
    "addr": "http://127.0.0.1:37652",
    "db": "/Users/me/.tasq/system/data/orchestrator.sqlite",
    "started_at": "2026-06-01T10:00:01Z"
  },
  "agent": {
    "pid": 12348,
    "addr": "127.0.0.1:37654",
    "db": "/Users/me/.tasq/system/data/agent.sqlite",
    "started_at": "2026-06-01T10:00:03Z"
  },
  "web": {
    "pid": 12347,
    "addr": "127.0.0.1:37653",
    "started_at": "2026-06-01T10:00:02Z"
  }
}
```

## 解決順序

| Value | Resolution |
| --- | --- |
| Issue-tracker API URL | `--api-url`, `TQ_API_URL`, `state.json`, `http://localhost:37651` |
| Web UI URL | `tq web` は `state.json` の `web` 項目から URL を取得します。Web UI が停止している場合、`tq web` はエラーで終了します。`tq service start` を手動で実行してから、もう一度 `tq web` を実行してください。 |
| Comment author | `--author`, `TQ_AUTHOR`, `config.yaml author`, `$USER` |
| Orchestrator concurrency | DB の全体上限とプロジェクト上限 |

Agent タスクの操作には `--agent-url` または `TQ_AGENT_URL` が必要です。[Agent タスク](../guides/agent-tasks.md)を参照してください。
