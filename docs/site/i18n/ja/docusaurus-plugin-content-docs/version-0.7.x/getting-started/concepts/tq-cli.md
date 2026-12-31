---
id: tq-cli
title: tq CLI
sidebar_position: 5
---

# tq CLI

`tq` は、Tasq への安定した local interface を必要とする agents、scripts、developers
のための command-line interface です。

issue-tracker APIs、local service management、project registration、workflow
configuration、migrations、logs、Web UI launch behavior を wrap します。日常的な
Tasq 利用では、`tq` は Codex や Claude Code などのエージェントから実行される場面が
多いコマンドです。そのため、`tq` を `PATH` に置き、`tasq-cli` guide を参照できる
ようにすると、エージェントが適切な command を推測せずに選びやすくなります。

## 設計目標

- common issue operations を scriptable に保ち、default では human-readable output を返し、tools と agents 向けに `--output json` を support する。
- 課題の検索、Artifact、コメント、ステータス遷移のために、エージェントへ 1 つの安定した
  command surface を提供する。
- `tq issue auto-merge` は Orchestrator に、`tq agent task` は Agent に送信する。

API URL の解決順序や service management を含む責務の全リストは [Architecture: tq](https://github.com/version-1/tasq/blob/main/docs/design/architecture.ja.md#tq) を参照してください。

## Issue Tracker API の接続先の決定順序

```mermaid
flowchart TD
  Start[tq command] --> Flag{--api-url set?}
  Flag -->|yes| UseFlag[Use flag value]
  Flag -->|no| Env{TQ_API_URL set?}
  Env -->|yes| UseEnv[Use env value]
  Env -->|no| State{state.json has tracker addr?}
  State -->|yes| UseState[Use discovered local service]
  State -->|no| Default[Use http://localhost:37651]
```

## 主な操作面

`tq issue`、`tq artifact`、`tq comment` は Issue Tracker のデータに対して動作します。`tq project` は
repositories を登録し、workflow setup を validate します。`tq workflow` は project
workflow overrides を管理します。`tq service`、`tq logs`、`tq migrate` は local
runtime state に対して動作します。`tq web` は services が起動している状態で local
Web UI を開きます。
