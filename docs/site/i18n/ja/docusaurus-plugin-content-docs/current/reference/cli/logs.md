---
id: logs
title: tq logs
---

# tq logs

`$TQ_HOME/system/log/` にあるローカルログを確認します。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq logs` {#logs}

`issue-tracker`（別名 `tracker`）、`orchestrator`、`agent`、`web` から選択します。JSON 出力には対応していません。

**構文**

```text
tq logs <service> [-n <lines>] [-f]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `-n` | int | 任意 | `1000` | 末尾から表示する行数（0以上） |
| `-f` | bool | 任意 | `false` | 中断するまで追記分を表示 |

**使用例**

```sh
tq logs orchestrator -n 50 -f
```
