---
id: web
title: tq web / tui
---

# tq web / tui

ブラウザで Tasq を開いたり、ターミナルで課題を確認したりできます。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq web` {#web}

サービスの状態ファイルに記録された Web URL を開きます。停止中は先に[サービスを起動](service.md#service-start)します。ブラウザの起動には macOS では `open`、Linux では `xdg-open` が必要です。

**構文**

```text
tq web
```

**使用例**

```sh
tq web
```

## `tq tui` {#tui}

試験提供中の読み取り専用ターミナル UI を開きます。別名は `tq console` と `tq c` です。端末とテキスト出力が必要です。課題、コメント、成果物、取得できる実行状況を表示します。

**構文**

```text
tq tui [--orchestrator-url URL]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--orchestrator-url` | URL | 任意 | ローカルの状態 | リモートの Orchestrator の接続先 |

自動検出には選択した Issue Tracker と一致するローカルの状態情報が必要です。

**使用例**

```sh
tq tui
```
