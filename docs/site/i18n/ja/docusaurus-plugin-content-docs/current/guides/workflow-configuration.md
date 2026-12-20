---
id: workflow-configuration
title: Workflow Configuration
sidebar_position: 1
---

# Workflow Configuration

Managed Project の実行設定は項目ごとに組み込みの既定値、DB の全体設定、プロジェクト設定の順で適用します。次の実行から変更が反映されます。実行中のエージェントは開始時の設定を使います。

```sh
tqdev project settings --global
tqdev project settings --project demo
tqdev project settings --project demo --patch '{"before_run":"./scripts/prepare","hook_timeout_ms":30000}'
```

`null` で上位の設定を継承し、空文字列で hook を無効にします。全体とプロジェクトの両方の同時実行数の上限が適用されます。

## フック

フックは課題の作業ツリーで最小限の環境変数を使って実行します。必要な環境は各スクリプトで準備してください。シェルの export は後続プロセスには引き継がれません。macOS では Seatbelt、Linux では Bubblewrap が必要です。

- `after_create` は新規作成・再作成時に実行します。失敗した初期化は同じ作業ツリーで再試行します。正常に初期化した作業ツリーの再利用時は実行しません。
- `before_run` は再開時にも実行します。失敗すると起動を見送り、次のポーリングから再試行します。
- `after_run` と自動・手動削除時の `before_remove` の失敗は警告として記録します。削除前には変更の有無を再確認します。
- タイムアウトも失敗と同じ扱いです。再試行しても安全なスクリプトを用意してください。

## 旧設定

`WORKFLOW.md` は自動生成、読み込み、同期の対象外です。登録時に `.gitignore` や `AGENTS.md` を変更しません。既存の `AGENTS.md` は引き続き利用できます。移行前の DB 設定は保持され、`tqdev workflow show --project demo` で確認できます。未移行のプロジェクトには実行を割り当てません。
