# Tasq Tools

[English](README.md)

1つのプラグインで3スキルをまとめて導入できます。既存の TQ Factory は任意です。

| スキル | 用途 |
| --- | --- |
| `tasq-cli` | トラッカーのコマンド、オプション、操作手順を調べる |
| `tasq-permission-check` | `codex execpolicy check` と `jq` で Codex Rules を検査する |
| `tasq-issue-planning` | 要件を独立してレビューできる Issue に分割し、依頼に応じて起票する |

## GitHub からインストールする

Git と利用するクライアントの CLI を用意します。以下は Tasq Tools を含む版が `main` に公開された後の手順です。すでに同じ配布元の `tasq` を登録している場合は、下の更新手順を使います。別の配布元を同名で登録している場合は登録先を確認してください。

**Codex**

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tasq-tools@tasq
```

## 登録済みのマーケットプレイスから追加する

**Codex**

```sh
codex plugin marketplace upgrade tasq && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace update tasq && claude plugin install tasq-tools@tasq
```

導入後は `codex plugin list --json` または `claude plugin list` で `tasq-tools@tasq` が有効なことを確認します。

新しいセッションで「tasq-issue-planning で注文検索の Issue 案を作って。登録は不要」と依頼します。実際のトラッカー操作には別途 `tq` と接続できるプロジェクトが必要です。インストールしてもコマンドの許可設定は変わりません。

## 配布ファイルを更新する

`.agents/skills` の原本を編集します。起票スキルの原本は `tq-issue-planning` です。新規リソースをステージし、リポジトリのルートで `python3 scripts/sync-tasq-tools.py` を実行します。生成物と原本を一緒にコミットします。CI は同じコマンドに `--check` を付けて検査します。更新のリリース時には3つのプラグイン定義のバージョンを揃えます。
