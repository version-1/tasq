---
id: service
title: tq service
---

# tq service

ローカルの4サービスをまとめて管理します。データベースの準備は[インストール](../../getting-started/install.md#services)を参照してください。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq service start` {#service-start}

Issue Tracker、Orchestrator、Web、Agent を起動します。先に[マイグレーション](migrate.md)を適用します。既定のポートが使用中の場合は4サービス分の代替ポートを確認します。

**構文**

```text
tq service start [-y]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `-y` | bool | 任意 | `false` | 代替ポートを確認なしで承認 |

**使用例**

```sh
tq service start
```

## `tq service status` {#service-status}

各サービスの状態、PID、実際のポート、稼働時間を表示します。`agent` のポートを `TQ_AGENT_URL` に使います。

**構文**

```text
tq service status
```

**使用例**

```sh
tq --output json service status
```

稼働中のサービスの JSON 出力例（抜粋）

```json
[{"name":"agent","state":"running","pid":12004,"port":37654}]
```

## `tq service stop` {#service-stop}

実行中の処理が終わってから、Web、Agent、Orchestrator、Issue Tracker の順に停止します。

**構文**

```text
tq service stop
```

**使用例**

```sh
tq service stop
```
