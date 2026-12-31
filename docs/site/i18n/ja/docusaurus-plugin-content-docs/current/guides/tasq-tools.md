---
id: tasq-tools
title: Tasq Tools のセットアップ
---

# Tasq Tools のセットアップ

Tasq Tools は Codex と Claude Code で使える任意のプラグインです。3つのスキルをまとめて導入できます。実際の課題を操作するには、別途 [tq CLI のインストール](../getting-started/install.md)と[プロジェクトの登録](project-management.md)が必要です。

| スキル | 用途 |
| --- | --- |
| `tasq-cli` | 課題、コメント、状態変更、サービス操作のコマンドを調べる |
| `tasq-issue-planning` | 要件をタスクに分け、依存関係を整理して、依頼に応じて起票する |
| `tasq-permission-check` | `codex execpolicy check` と `jq` で Codex Rules を確認する |

## GitHub からインストールする

Git と利用するクライアントの CLI を用意し、該当するコマンドを実行します。`tasq` が登録済みなら、配布元が `version-1/tasq` であることを確認して[更新手順](#refresh)に進みます。

**Codex**

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tasq-tools@tasq
```

## 動作を確認する

`codex plugin list --json` または `claude plugin list` で `tasq-tools@tasq` が有効か確認します。新しいセッションを開き、次のように依頼してください。

> tasq-issue-planning を使って注文検索機能の課題案と依存関係を整理してください。まだ起票はしないでください。

プラグインを導入してもコマンドの実行権限は変わりません。[Codex の権限設定](codex-permissions.md#verify-command-permission-coverage)で確認できます。

## 登録済みの配布元からインストールする {#refresh}

**Codex**

```sh
codex plugin marketplace upgrade tasq && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace update tasq && claude plugin install tasq-tools@tasq
```
